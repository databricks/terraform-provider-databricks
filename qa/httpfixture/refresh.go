package httpfixture

import (
	"fmt"
	"net/http"
	"net/url"
	"slices"
)

// PreserveMatchers carries author-selected volatility annotations to refreshed
// calls using the existing matching rules, never call indices. Interleaving and
// extra reads therefore cannot attach an annotation to another operation.
// Unmatched annotations fail refresh instead of being silently lost.
// It also carries absence checks, as preserveAbsenceChecks describes.
func PreserveMatchers(calls, previous []Call) error {
	compiled, err := compileCalls(previous, hostNames{})
	if err != nil {
		return err
	}
	retained := make([]bool, len(previous))
	captured := make([]capturedCall, len(calls))
	for i := range calls {
		req, body, err := capturedRequest(calls[i].Request)
		if err != nil {
			return err
		}
		selected, keep := refreshedAnnotation(req, body, compiled, retained)
		captured[i] = capturedCall{req: req, body: body, matcherSource: selected}
		if selected != -1 {
			calls[i].Request.Matchers = previous[selected].Request.Matchers
			retained[selected] = true
			for key := range previous[selected].Request.Matchers.Headers {
				keep[http.CanonicalHeaderKey(key)] = true
			}
		}
		for key := range calls[i].Request.Headers {
			if !keep[http.CanonicalHeaderKey(key)] {
				delete(calls[i].Request.Headers, key)
			}
		}
	}
	if err := preserveAbsenceChecks(calls, captured, compiled); err != nil {
		return err
	}
	for i, call := range previous {
		if hasMatchers(call.Request.Matchers) && !retained[i] {
			return fmt.Errorf("call %d: could not preserve request matchers; adjust the old signature before recording", i+1)
		}
	}
	return nil
}

func refreshedAnnotation(req *http.Request, body requestBody, previous []exchange, retained []bool) (int, map[string]bool) {
	keep := map[string]bool{"Content-Type": true}
	selected := -1
	for j := range previous {
		old := &previous[j]
		if old.call.Request.Method != req.Method || old.call.Request.Path != req.URL.EscapedPath() {
			continue
		}
		for key := range old.call.Request.Headers {
			keep[http.CanonicalHeaderKey(key)] = true
		}
		// Recording rejects named hosts, so every refreshed call is on the unnamed host.
		if hasMatchers(old.call.Request.Matchers) && old.matches(req, "", body) &&
			(selected == -1 || retained[selected] && !retained[j]) {
			selected = j
		}
	}
	return selected, keep
}

type capturedCall struct {
	req  *http.Request
	body requestBody
	// matcherSource is the old call whose matchers the new call took, or -1.
	matcherSource int
}

// absenceSource is the old call whose absence checks a new call takes.
type absenceSource struct {
	call   int
	absent []string
}

// preserveAbsenceChecks copies the empty-valued (absence) header expectations
// of each new call's old call into it, because a capture never holds a header
// the provider omits. A capture that sends such a header fails refresh.
func preserveAbsenceChecks(calls []Call, captured []capturedCall, previous []exchange) error {
	for i, source := range absenceSources(captured, previous) {
		for _, key := range source.absent {
			if len(captured[i].req.Header.Values(key)) != 0 {
				return &absentHeaderSentError{call: i + 1, method: calls[i].Request.Method, path: calls[i].Request.Path,
					header: key, oldCall: source.call + 1}
			}
			if calls[i].Request.Headers == nil {
				calls[i].Request.Headers = map[string]string{}
			}
			calls[i].Request.Headers[key] = ""
		}
	}
	return nil
}

// absentHeaderSentError fails a refresh whose capture sends a header that the
// paired old call requires absent. Both call positions count from 1.
type absentHeaderSentError struct {
	call                 int
	method, path, header string
	oldCall              int
}

func (e *absentHeaderSentError) Error() string {
	return fmt.Sprintf("refreshed call %d (%s %s): sends request header %q, which old call %d requires absent",
		e.call, e.method, e.path, e.header, e.oldCall)
}

// absenceSources pairs new calls with old calls the way replay consumes them.
// A new call that took an old call's matchers takes its absence checks too,
// so both kinds of check come from one signature. Then each other new call
// takes the first old call that no other took and that it matches as sent, so
// an extra identical read leaves a later call's checks to that call. A new
// call left over then takes an old call that it matches once that call's
// absence checks are ignored, which names a header it sends, else an old call
// it matches as sent, each first among old calls that no other took. With no
// match, because a body or query changed, it keeps the absence checks that
// every old call with its method and path shares.
func absenceSources(captured []capturedCall, previous []exchange) []absenceSource {
	sources := make([]absenceSource, len(captured))
	taken := make([]bool, len(previous))
	assign := func(i, j int) {
		sources[i], taken[j] = absenceSource{call: j, absent: previous[j].absentHeaders()}, true
	}
	for i, c := range captured {
		sources[i].call = -1
		if c.matcherSource != -1 {
			assign(i, c.matcherSource)
		}
	}
	for i, c := range captured {
		if sources[i].call != -1 {
			continue
		}
		if j := firstMatch(previous, taken, c, false); j != -1 {
			assign(i, j)
		}
	}
	for i, c := range captured {
		if sources[i].call != -1 {
			continue
		}
		j := firstMatch(previous, taken, c, true)
		if j == -1 {
			j = firstMatch(previous, nil, c, false)
		}
		if j == -1 {
			j = firstMatch(previous, nil, c, true)
		}
		if j != -1 {
			assign(i, j)
			continue
		}
		sources[i] = sharedAbsence(previous, c.req)
	}
	return sources
}

// firstMatch returns the first old call that taken doesn't mark and that
// matches c, ignoring its absence checks when relaxed; a nil taken marks none.
func firstMatch(previous []exchange, taken []bool, c capturedCall, relaxed bool) int {
	for j := range previous {
		if (taken == nil || !taken[j]) && previous[j].matchesCaptured(c, relaxed) {
			return j
		}
	}
	return -1
}

func (e *exchange) matchesCaptured(c capturedCall, relaxed bool) bool {
	// capturedRequest leaves a multipart body's bytes empty, which a bodyless
	// signature would otherwise accept.
	if e.call.Request.Body == nil && len(c.body.parts) != 0 {
		return false
	}
	req := c.req
	if relaxed {
		copied := *req
		copied.Header = req.Header.Clone()
		for _, key := range e.absentHeaders() {
			copied.Header.Del(key)
		}
		req = &copied
	}
	return e.matches(req, "", c.body)
}

// sharedAbsence keeps the absence checks of every old call with the request's
// method and path, naming the first of them as their source.
func sharedAbsence(previous []exchange, req *http.Request) absenceSource {
	source := absenceSource{call: -1}
	for j := range previous {
		old := &previous[j]
		if old.call.Request.Method != req.Method || old.call.Request.Path != req.URL.EscapedPath() {
			continue
		}
		if source.call == -1 {
			source = absenceSource{call: j, absent: old.absentHeaders()}
			continue
		}
		absent := old.absentHeaders()
		source.absent = slices.DeleteFunc(source.absent, func(key string) bool { return !slices.Contains(absent, key) })
	}
	return source
}

// absentHeaders lists, canonical and sorted, the headers this call requires
// absent: those with an empty value that no matcher overrides.
func (e *exchange) absentHeaders() []string {
	var keys []string
	for key, value := range e.call.Request.Headers {
		key = http.CanonicalHeaderKey(key)
		if _, overridden := e.matchers.headers[key]; value == "" && !overridden {
			keys = append(keys, key)
		}
	}
	slices.Sort(keys)
	return keys
}

func hasMatchers(m Matchers) bool { return len(m.Headers)+len(m.Query)+len(m.JSON) != 0 }

func capturedRequest(request Request) (*http.Request, requestBody, error) {
	u, err := url.Parse(request.Path)
	if err != nil {
		return nil, requestBody{}, err
	}
	u.RawQuery = url.Values(request.Query).Encode()
	req := &http.Request{Method: request.Method, URL: u, Header: http.Header{}}
	for name, value := range request.Headers {
		req.Header.Set(name, value)
	}
	var body requestBody
	if request.Body != nil {
		kind, err := request.Body.kind()
		if err != nil {
			return nil, body, err
		}
		if kind == "multipart" {
			body.parts = request.Body.Multipart
		} else {
			body.raw, err = request.Body.literalBytes()
			if err != nil {
				return nil, body, err
			}
			body.json, err = decodeJSON(body.raw)
			body.jsonValid = err == nil
		}
	}
	return req, body, nil
}
