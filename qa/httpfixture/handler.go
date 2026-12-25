// Package httpfixture replays HTTP exchanges without simulating remote state.
package httpfixture

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"math/big"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"
)

// Request defines a complete signature; only listed headers are compared. Host
// names the host the request must reach; empty means the handler's default host.
type Request struct {
	Method   string              `yaml:"method"`
	Host     string              `yaml:"host,omitempty"`
	Path     string              `yaml:"path"`
	Query    map[string][]string `yaml:"query,omitempty"`
	Headers  map[string]string   `yaml:"headers,omitempty"`
	Body     *Body               `yaml:"body"`
	Matchers Matchers            `yaml:"matchers,omitempty"`
}

// Response defines the HTTP reply, with an optional JSON, text, or binary body.
type Response struct {
	Status  int               `yaml:"status,omitempty"`
	Headers map[string]string `yaml:"headers,omitempty"`
	Body    *Body             `yaml:"body"`
	// Delay is a Go duration, such as 2s, to wait before writing anything. The
	// wait ends early when the client closes the connection.
	Delay string `yaml:"delay,omitempty"`
	// Fault breaks the connection. Reset and close omit status, headers and body.
	Fault Fault `yaml:"fault,omitempty"`
	// StatusLine is the literal status line, such as HTTP/1.1 404 without a
	// reason phrase. Its code must equal Status.
	StatusLine string `yaml:"status_line,omitempty"`
}

// Call pairs a request signature with its response.
type Call struct {
	Request  Request  `yaml:"request"`
	Response Response `yaml:"response"`
}

type exchange struct {
	call         Call
	host         string
	expectedBody any
	matchers     compiledMatchers
	responseBody []byte
	delay        time.Duration
	bodyKind     string
	used         bool
}

// Handler permits independent requests to interleave and consumes identical
// request signatures FIFO. A mutex keeps matching and consumption atomic.
type Handler struct {
	mu               sync.Mutex
	label            string
	calls            []exchange
	reusable         []exchange
	failures         []error
	enforceCallOrder bool
	hosts            hostNames
}

// hostNames maps request Host headers to host names. Calls without a host
// expect defaultName, which is empty for requests to an unnamed host.
type hostNames struct {
	byAuthority map[string]string
	defaultName string
}

// SetHosts names the hosts requests may reach: hosts maps each name to the
// authority (host or host:port) a request carries in its Host header. Requests
// to other authorities belong to no named host. Calls without a host match
// defaultHost, or requests to an unnamed host when defaultHost is empty. Set
// hosts before installing fixtures that name them; invalid hosts leave the
// previous set intact.
func (h *Handler) SetHosts(hosts map[string]string, defaultHost string) error {
	names := hostNames{byAuthority: map[string]string{}, defaultName: defaultHost}
	for name, authority := range hosts {
		if name == "" || authority == "" {
			return fmt.Errorf("host %q: expected a nonempty name and authority", name)
		}
		if other, duplicate := names.byAuthority[authority]; duplicate {
			return fmt.Errorf("hosts %q and %q have the same authority %s",
				min(name, other), max(name, other), authority)
		}
		names.byAuthority[authority] = name
	}
	if _, known := hosts[defaultHost]; defaultHost != "" && !known {
		return fmt.Errorf("default host %q is not a named host", defaultHost)
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	h.hosts = names
	return nil
}

// callHost resolves a call's host name, rejecting names SetHosts did not define.
func (n hostNames) callHost(name string) (string, error) {
	if name == "" {
		return n.defaultName, nil
	}
	for _, known := range n.byAuthority {
		if known == name {
			return name, nil
		}
	}
	return "", fmt.Errorf("host %q is not a named host", name)
}

// onHost describes a named host in messages; unnamed hosts add nothing.
func onHost(name string) string {
	if name == "" {
		return ""
	}
	return fmt.Sprintf(" on host %q", name)
}

// signature describes the expected request in messages.
func (e *exchange) signature() string {
	return e.call.Request.Method + " " + e.call.Request.Path + onHost(e.host)
}

// NewHandler returns an empty handler; fixture sets are configured separately.
func NewHandler() *Handler {
	return &Handler{}
}

// SetEnforceCallOrder requires consumable calls in fixture order when enabled.
// Reusable fallbacks remain unordered. Changing this setting preserves the
// current step's consumption and failures.
func (h *Handler) SetEnforceCallOrder(enabled bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.enforceCallOrder = enabled
}

// SetReusableFixtures replaces test-wide fallback exchanges, such as metadata.
// They survive step transitions, may be matched repeatedly, and need not be
// consumed. Invalid fixtures leave the previous set intact.
func (h *Handler) SetReusableFixtures(calls []Call) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	compiled, err := compileCalls(calls, h.hosts)
	if err != nil {
		return err
	}
	h.reusable = compiled
	return nil
}

// StartStep reports the previous step's failures and installs the next exchanges.
// Installing them even after failure allows the runner to attempt cleanup.
func (h *Handler) StartStep(label string, calls []Call) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	compiled, err := compileCalls(calls, h.hosts)
	if err != nil {
		return fmt.Errorf("%s: %w", label, err)
	}
	err = h.verify()
	h.label, h.calls, h.failures = label, compiled, nil
	return err
}

// compileCalls validates and encodes the entire set before it can replace an
// active fixture set, so invalid input never installs only some of the calls.
func compileCalls(calls []Call, hosts hostNames) ([]exchange, error) {
	result := make([]exchange, len(calls))
	for i, call := range calls {
		if err := validateRequest(call.Request); err != nil {
			return nil, fmt.Errorf("call %d: %w", i+1, err)
		}
		if call.Response.writesStatus() && (call.Response.Status < 100 || call.Response.Status > 599) {
			return nil, fmt.Errorf("call %d: invalid response status %d", i+1, call.Response.Status)
		}
		host, err := hosts.callHost(call.Request.Host)
		if err != nil {
			return nil, fmt.Errorf("call %d: %w", i+1, err)
		}
		e := exchange{call: call, host: host}
		if call.Request.Body != nil {
			e.bodyKind, err = call.Request.Body.kind()
			if err == nil {
				switch e.bodyKind {
				case "json":
					e.expectedBody, err = normalizedValue(call.Request.Body.JSON)
				case "multipart":
					err = compileMultipart(call.Request.Body.Multipart)
				default:
					e.expectedBody, err = call.Request.Body.literalBytes()
				}
			}
			if err != nil {
				return nil, fmt.Errorf("call %d request: %w", i+1, err)
			}
		}
		e.matchers, e.expectedBody, err = compileMatchers(call.Request.Matchers,
			call.Request.Headers, e.expectedBody, e.bodyKind == "json")
		if err != nil {
			return nil, fmt.Errorf("call %d request matchers: %w", i+1, err)
		}
		if err := compileResponse(&e, call.Response); err != nil {
			return nil, fmt.Errorf("call %d response: %w", i+1, err)
		}
		result[i] = e
	}
	return result, nil
}

// validateRequest rejects signatures that no served request can match.
func validateRequest(r Request) error {
	if r.Method == "" || !strings.HasPrefix(r.Path, "/") {
		return errors.New("requires a method and absolute path")
	}
	if strings.ContainsAny(r.Path, "?#") {
		return errors.New("query parameters must use query")
	}
	for _, key := range slices.Concat(slices.Collect(maps.Keys(r.Headers)), slices.Collect(maps.Keys(r.Matchers.Headers))) {
		// net/http moves these out of Request.Header, so the handler never sees
		// them and an empty expectation would pass even when they are sent.
		switch http.CanonicalHeaderKey(key) {
		case "Host", "Transfer-Encoding", "Trailer":
			return fmt.Errorf("request header %q cannot be matched", key)
		}
	}
	return nil
}

// normalizedValue gives YAML fixture values the same representation as HTTP JSON.
func normalizedValue(value any) (any, error) {
	body, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}
	return decodeJSON(body)
}

// decodeJSON preserves large numeric IDs and rejects trailing JSON values.
func decodeJSON(body []byte) (any, error) {
	decoder := json.NewDecoder(strings.NewReader(string(body)))
	decoder.UseNumber()
	var value any
	if err := decoder.Decode(&value); err != nil {
		return nil, err
	}
	var trailing any
	if err := decoder.Decode(&trailing); err != io.EOF {
		return nil, errors.New("body must contain exactly one JSON value")
	}
	return normalizeNumbers(value), nil
}

// normalizeNumbers equates spellings such as 1 and 1.0 without float64 rounding.
func normalizeNumbers(value any) any {
	switch v := value.(type) {
	case json.Number:
		n, _ := new(big.Rat).SetString(string(v))
		return n
	case map[string]any:
		for key, item := range v {
			v[key] = normalizeNumbers(item)
		}
	case []any:
		for i, item := range v {
			v[i] = normalizeNumbers(item)
		}
	}
	return value
}

// matches checks the whole signature, including the request's host name,
// without consuming the exchange.
func (e *exchange) matches(req *http.Request, host string, body requestBody) bool {
	expected := e.call.Request
	if e.used || e.host != host || expected.Method != req.Method ||
		expected.Path != req.URL.EscapedPath() {
		return false
	}
	if !matchesQuery(expected.Query, e.matchers.query, req.URL.Query()) ||
		!matchesHeaders(expected.Headers, e.matchers.headers, req.Header) {
		return false
	}
	if expected.Body == nil {
		return len(body.raw) == 0
	}
	switch e.bodyKind {
	case "json":
		return body.jsonValid && matchesJSON(e.expectedBody, body.json)
	case "multipart":
		return matchesMultipart(expected.Body.Multipart, body.parts)
	default:
		return bytes.Equal(e.expectedBody.([]byte), body.raw)
	}
}

// ServeHTTP prefers consumable step fixtures over reusable fallbacks.
func (h *Handler) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	e, label := h.consume(w, req)
	if e == nil {
		return
	}
	if err := respond(w, req, e); err != nil {
		h.mu.Lock()
		defer h.mu.Unlock()
		h.failures = append(h.failures, fmt.Errorf("%s: %s %s: %w", label, req.Method, req.URL.RequestURI(), err))
	}
}

// consume matches and consumes a fixture under the lock, so concurrent requests
// cannot consume a call twice. It returns nil after reporting a failure.
func (h *Handler) consume(w http.ResponseWriter, req *http.Request) (*exchange, string) {
	body, err := parseRequestBody(req)
	h.mu.Lock()
	defer h.mu.Unlock()
	host := h.hosts.byAuthority[req.Host]
	request := req.Method + " " + req.URL.RequestURI() + onHost(host)
	if err != nil {
		h.fail(w, fmt.Errorf("%s: %s: invalid request body: %w", h.label, request, err))
		return nil, ""
	}
	next := -1
	for i := range h.calls {
		if next == -1 && !h.calls[i].used {
			next = i
		}
		if h.calls[i].matches(req, host, body) {
			if h.enforceCallOrder && i != next {
				h.fail(w, fmt.Errorf("%s: out-of-order HTTP call: %s body=%s matched "+
					"call %d; next expected call %d: %s", h.label, request, body.raw, i+1,
					next+1, h.calls[next].signature()))
				return nil, ""
			}
			h.calls[i].used = true
			return &h.calls[i], h.label
		}
	}
	for i := range h.reusable {
		if h.reusable[i].matches(req, host, body) {
			return &h.reusable[i], h.label
		}
	}
	h.fail(w, fmt.Errorf("%s: unexpected HTTP call: %s body=%s",
		h.label, request, body.raw))
	return nil, ""
}

func writeResponse(w http.ResponseWriter, e *exchange) {
	setResponseHeaders(w.Header(), e)
	w.WriteHeader(e.call.Response.Status)
	_, _ = w.Write(e.responseBody)
}

// setResponseHeaders applies the explicit headers, then the body's default type.
func setResponseHeaders(header http.Header, e *exchange) {
	for key, value := range e.call.Response.Headers {
		header.Set(key, value)
	}
	if e.call.Response.Body != nil && header.Get("Content-Type") == "" {
		kind, _ := e.call.Response.Body.kind()
		contentType := map[string]string{"json": "application/json", "text": "text/plain; charset=utf-8", "base64": "application/octet-stream"}
		header.Set("Content-Type", contentType[kind])
	}
}

func (h *Handler) fail(w http.ResponseWriter, err error) {
	h.failures = append(h.failures, err)
	// A non-retryable error keeps missing fixtures from becoming long SDK retries.
	http.Error(w, err.Error(), http.StatusBadRequest)
}

// Verify reports unexpected requests and unconsumed step exchanges without
// clearing failures. Reusable fixtures are excluded from consumption checks.
func (h *Handler) Verify() error {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.verify()
}

// verify requires h.mu to be held.
func (h *Handler) verify() error {
	failures := append([]error(nil), h.failures...)
	for i, e := range h.calls {
		if !e.used {
			failures = append(failures, fmt.Errorf("%s: unconsumed call %d: %s",
				h.label, i+1, e.signature()))
		}
	}
	return errors.Join(failures...)
}
