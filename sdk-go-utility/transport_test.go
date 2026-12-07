package sdkgoutility

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/databricks/databricks-sdk-go/apierr"
	"github.com/databricks/databricks-sdk-go/config"
	"github.com/databricks/databricks-sdk-go/config/credentials"
	"github.com/databricks/databricks-sdk-go/httpclient"
	"github.com/google/go-cmp/cmp"
)

type noConfigLoader struct{}

func (noConfigLoader) Name() string                   { return "test" }
func (noConfigLoader) Configure(*config.Config) error { return nil }

// Rotating credentials show that the classic client authenticates each attempt.
type rotatingCredentials struct{ attempts *atomic.Int32 }

func (rotatingCredentials) Name() string { return "test" }
func (c rotatingCredentials) Configure(context.Context, *config.Config) (credentials.CredentialsProvider, error) {
	return credentials.CredentialsProviderFn(func(r *http.Request) error {
		r.Header.Set("Authorization", fmt.Sprintf("Bearer token-%d", c.attempts.Add(1)))
		return nil
	}), nil
}

func testConfig(host string, attempts *atomic.Int32) *config.Config {
	return &config.Config{
		Host:                host,
		WorkspaceID:         "12345",
		Credentials:         rotatingCredentials{attempts: attempts},
		Loaders:             []config.Loader{noConfigLoader{}},
		RetryTimeoutSeconds: 5,
		HostMetadataResolver: func(context.Context, string) (*config.HostMetadata, error) {
			return nil, nil
		},
	}
}

type recordedRequest struct {
	Method           string
	URI              string
	Body             string
	Auth             string
	UserAgentMatches bool
	Accept           string
	WorkspaceID      string
	ContentType      string
	Traceparent      bool
}

func TestTransportRetriesAndHeaders(t *testing.T) {
	first := recordedRequest{
		Method: "POST", URI: "/api?name=a+b", Body: `{"name":"model"}`, Auth: "Bearer token-1",
		UserAgentMatches: true, Accept: "application/json", WorkspaceID: "12345", ContentType: "application/json", Traceparent: true,
	}
	second := recordedRequest{
		Method: "POST", URI: "/api?name=a+b", Body: `{"name":"model"}`, Auth: "Bearer token-2",
		UserAgentMatches: true, Accept: "application/json", WorkspaceID: "12345", ContentType: "application/json", Traceparent: true,
	}
	cases := []struct {
		name         string
		status       int
		body         string
		wantRequests []recordedRequest
		wantBody     string
		wantError    string
	}{
		{name: "success", status: 200, wantRequests: []recordedRequest{first}, wantBody: `{"ok":true}`},
		{name: "429", status: 429, body: `{"error_code":"RESOURCE_EXHAUSTED","message":"retry"}`, wantRequests: []recordedRequest{first, second}, wantBody: `{"ok":true}`},
		{name: "503", status: 503, body: `{"error_code":"UNAVAILABLE","message":"retry"}`, wantRequests: []recordedRequest{first, second}, wantBody: `{"ok":true}`},
		{name: "rate limit code on 400", status: 400, body: `{"error_code":"REQUEST_LIMIT_EXCEEDED","message":"retry"}`, wantRequests: []recordedRequest{first, second}, wantBody: `{"ok":true}`},
		{name: "non-retriable 400", status: 400, body: `{"error_code":"INVALID_PARAMETER_VALUE","message":"invalid"}`, wantRequests: []recordedRequest{first}, wantError: "invalid"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var mu sync.Mutex
			var requests []recordedRequest
			var baselineUserAgent string
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				defer r.Body.Close()
				body, err := io.ReadAll(r.Body)
				if err != nil {
					t.Error(err)
					return
				}
				if r.URL.Path == "/baseline" {
					mu.Lock()
					baselineUserAgent = r.Header.Get("User-Agent")
					mu.Unlock()
					_, _ = io.WriteString(w, "{}")
					return
				}
				mu.Lock()
				agents := r.Header.Values("User-Agent")
				requests = append(requests, recordedRequest{
					Method: r.Method, URI: r.URL.RequestURI(), Body: string(body), Auth: r.Header.Get("Authorization"),
					UserAgentMatches: len(agents) == 1 && baselineUserAgent != "" && agents[0] == baselineUserAgent,
					Accept:           r.Header.Get("Accept"), WorkspaceID: r.Header.Get("X-Databricks-Workspace-Id"),
					ContentType: r.Header.Get("Content-Type"), Traceparent: r.Header.Get("traceparent") != "",
				})
				count := len(requests)
				mu.Unlock()
				w.Header().Set("Retry-After", "3600")
				if count == 1 && tc.status != 200 {
					w.WriteHeader(tc.status)
					_, _ = io.WriteString(w, tc.body)
					return
				}
				_, _ = io.WriteString(w, `{"ok":true}`)
			}))
			t.Cleanup(server.Close)
			var attempts atomic.Int32
			cfg := testConfig(server.URL, &attempts)
			factory := &ClientFactory{}
			classic, err := factory.classicClient(cfg)
			if err != nil {
				t.Fatal(err)
			}
			var baseline []byte
			if err := classic.Do(context.Background(), "GET", "/baseline", httpclient.WithResponseUnmarshal(&baseline)); err != nil {
				t.Fatal(err)
			}
			attempts.Store(0)
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			request, err := http.NewRequestWithContext(ctx, "POST", "https://ignored.example.com/api?name=a+b", strings.NewReader(`{"name":"model"}`))
			if err != nil {
				t.Fatal(err)
			}
			request.Header.Set("User-Agent", "modular-user-agent")
			request.Header.Set("Authorization", "modular-credentials")
			request.Header.Set("Content-Type", "application/json")
			request.Header.Set("X-Databricks-Workspace-Id", "12345")
			response, err := (&http.Client{Transport: &transport{client: classic}}).Do(request)
			var responseBody string
			if response != nil {
				body, readErr := io.ReadAll(response.Body)
				if readErr != nil {
					t.Fatal(readErr)
				}
				response.Body.Close()
				responseBody = string(body)
			}
			var errorText string
			if err != nil {
				errorText = ClassicError(err).Error()
			}
			mu.Lock()
			observedRequests := append([]recordedRequest(nil), requests...)
			mu.Unlock()
			got := struct {
				Requests []recordedRequest
				Body     string
				Error    string
			}{observedRequests, responseBody, errorText}
			want := struct {
				Requests []recordedRequest
				Body     string
				Error    string
			}{tc.wantRequests, tc.wantBody, tc.wantError}
			if diff := cmp.Diff(want, got); diff != "" {
				t.Errorf("classic bridge mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestClassicError(t *testing.T) {
	cases := []struct {
		name    string
		code    string
		status  int
		missing bool
	}{
		{name: "missing resource", code: "RESOURCE_DOES_NOT_EXIST", status: 404, missing: true},
		{name: "invalid parameter at 404", code: "INVALID_PARAMETER_VALUE", status: 404, missing: false},
		{name: "permission denied", code: "PERMISSION_DENIED", status: 403, missing: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			original := &apierr.APIError{ErrorCode: tc.code, StatusCode: tc.status, Message: "service message"}
			wrapped := &url.Error{Op: "Get", URL: "https://example.com", Err: original}
			got := ClassicError(wrapped)
			want := struct {
				Same    bool
				Missing bool
				Message string
			}{true, tc.missing, "service message"}
			actual := struct {
				Same    bool
				Missing bool
				Message string
			}{got == original, apierr.IsMissing(got), got.Error()}
			if diff := cmp.Diff(want, actual); diff != "" {
				t.Errorf("ClassicError() mismatch (-want +got):\n%s", diff)
			}
		})
	}
	if got := ClassicError(context.Canceled); !errors.Is(got, context.Canceled) {
		t.Errorf("ClassicError(context.Canceled) = %v, want context.Canceled", got)
	}
}

func TestTransportCancellationAndClientCache(t *testing.T) {
	var attempts atomic.Int32
	cfg := testConfig("https://example.com", &attempts)
	factory := &ClientFactory{}
	first, err := factory.classicClient(cfg)
	if err != nil {
		t.Fatal(err)
	}
	second, err := factory.classicClient(cfg)
	if err != nil {
		t.Fatal(err)
	}
	other, err := factory.classicClient(testConfig("https://example.com", &attempts))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	request, err := http.NewRequestWithContext(ctx, "GET", "https://example.com/api", nil)
	if err != nil {
		t.Fatal(err)
	}
	_, err = (&http.Client{Transport: &transport{client: first}}).Do(request)
	want := struct {
		SameConfig     bool
		DistinctConfig bool
		Cancelled      bool
		Attempts       int32
	}{true, true, true, 0}
	got := struct {
		SameConfig     bool
		DistinctConfig bool
		Cancelled      bool
		Attempts       int32
	}{first == second, first != other, errors.Is(err, context.Canceled), attempts.Load()}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("client cache and cancellation mismatch (-want +got):\n%s", diff)
	}
}

func TestConcurrentBridgeRequestsKeepHeaders(t *testing.T) {
	const workers, rounds = 32, 8
	var attempts, calls, mismatches, failures atomic.Int32
	cfg := testConfig("https://workspace.example.com", &attempts)
	cfg.RateLimitPerSecond = 10000
	cfg.Headers = func(*http.Request) error { return nil }
	cfg.HTTPTransport = roundTripperFunc(func(request *http.Request) (*http.Response, error) {
		calls.Add(1)
		values := request.Header.Values("X-Request-Id")
		if len(values) != 1 || values[0] != request.URL.Query().Get("id") {
			mismatches.Add(1)
		}
		return &http.Response{
			StatusCode: 200, Status: "200 OK", Proto: "HTTP/1.1",
			Header: http.Header{"Content-Type": {"application/json"}},
			Body:   io.NopCloser(strings.NewReader(`{}`)), Request: request,
		}, nil
	})
	classic, err := (&ClientFactory{}).classicClient(cfg)
	if err != nil {
		t.Fatal(err)
	}
	client := &http.Client{Transport: &transport{client: classic}}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	start := make(chan struct{})
	var wg sync.WaitGroup
	for worker := range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			for round := range rounds {
				id := fmt.Sprintf("%d-%d", worker, round)
				request, err := http.NewRequestWithContext(ctx, "GET", "https://ignored.example.com/api?id="+id, nil)
				if err != nil {
					failures.Add(1)
					continue
				}
				request.Header.Set("X-Request-Id", id)
				response, err := client.Do(request)
				if err != nil {
					failures.Add(1)
					continue
				}
				response.Body.Close()
			}
		}()
	}
	close(start)
	wg.Wait()
	got := struct {
		Calls, Mismatches, Errors int32
	}{calls.Load(), mismatches.Load(), failures.Load()}
	want := struct {
		Calls, Mismatches, Errors int32
	}{256, 0, 0}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("concurrent bridge requests mismatch (-want +got):\n%s", diff)
	}
}
