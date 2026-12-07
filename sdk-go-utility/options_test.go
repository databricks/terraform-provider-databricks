package sdkgoutility

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/databricks/databricks-sdk-go/apierr"
	"github.com/databricks/databricks-sdk-go/config"
	"github.com/databricks/databricks-sdk-go/config/credentials"
	"github.com/databricks/databricks-sdk-go/httpclient"
	"github.com/databricks/databricks-sdk-go/service/ml"
	"github.com/databricks/sdk-go/modelregistry/v1"
	"github.com/google/go-cmp/cmp"
)

type roundTripperFunc func(*http.Request) (*http.Response, error)

func (f roundTripperFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestOptionsUseResolvedConfigWithoutModularDeadline(t *testing.T) {
	t.Setenv("DATABRICKS_HOST", "https://ambient.example.com")
	t.Setenv("DATABRICKS_WORKSPACE_ID", "ambient-workspace")
	t.Setenv("DATABRICKS_CONFIG_FILE", "/nonexistent-profile")
	var attempts atomic.Int32
	cfg := testConfig("https://workspace.example.com", &attempts)
	cfg.RetryTimeoutSeconds = -1
	cfg.Headers = func(request *http.Request) error {
		request.Header.Set("Accept", "text/plain")
		request.Header.Set("X-Custom", "from-config")
		return nil
	}
	type observation struct {
		Host        string
		WorkspaceID []string
		Accept      []string
		Auth        []string
		Custom      []string
		Deadline    bool
	}
	var observed observation
	cfg.HTTPTransport = roundTripperFunc(func(request *http.Request) (*http.Response, error) {
		_, deadline := request.Context().Deadline()
		observed = observation{
			Host: request.URL.Host, WorkspaceID: request.Header.Values("X-Databricks-Workspace-Id"),
			Accept: request.Header.Values("Accept"), Auth: request.Header.Values("Authorization"),
			Custom: request.Header.Values("X-Custom"), Deadline: deadline,
		}
		return &http.Response{
			StatusCode: 200, Status: "200 OK", Header: http.Header{"Content-Type": {"application/json"}},
			Body: io.NopCloser(strings.NewReader(`{"registered_model_databricks":{"name":"model"}}`)), Request: request,
		}, nil
	})
	options, err := (&ClientFactory{}).Options(cfg, nil)
	if err != nil {
		t.Fatal(err)
	}
	registry, err := modelregistry.NewClient(context.Background(), options...)
	if err != nil {
		t.Fatal(err)
	}
	response, err := registry.GetRegisteredModelDatabricks(context.Background(), modelregistry.GetRegisteredModelDatabricksRequest{Name: new("model")})
	if err != nil {
		t.Fatal(err)
	}
	got := struct {
		Request  observation
		Response *modelregistry.GetRegisteredModelDatabricksResponse
	}{observed, response}
	want := struct {
		Request  observation
		Response *modelregistry.GetRegisteredModelDatabricksResponse
	}{
		Request: observation{
			Host: "workspace.example.com", WorkspaceID: []string{"12345"},
			Accept: []string{"application/json"}, Auth: []string{"Bearer token-1"}, Custom: []string{"from-config"},
		},
		Response: &modelregistry.GetRegisteredModelDatabricksResponse{RegisteredModelDatabricks: &modelregistry.RegisteredModelDatabricks{Name: new("model")}},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("modular client options mismatch (-want +got):\n%s", diff)
	}
}

func TestTransportReturnsClassicAPIErrors(t *testing.T) {
	cases := []struct {
		name    string
		status  int
		code    string
		message string
		missing bool
	}{
		{name: "missing resource", status: 404, code: "RESOURCE_DOES_NOT_EXIST", message: "missing", missing: true},
		{name: "invalid parameter at 404", status: 404, code: "INVALID_PARAMETER_VALUE", message: "invalid"},
		{name: "permission denied", status: 403, code: "PERMISSION_DENIED", message: "forbidden"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var requests atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests.Add(1)
				w.WriteHeader(tc.status)
				_, _ = fmt.Fprintf(w, `{"error_code":%q,"message":%q}`, tc.code, tc.message)
			}))
			t.Cleanup(server.Close)
			var attempts atomic.Int32
			options, err := (&ClientFactory{}).Options(testConfig(server.URL, &attempts), nil)
			if err != nil {
				t.Fatal(err)
			}
			registry, err := modelregistry.NewClient(context.Background(), options...)
			if err != nil {
				t.Fatal(err)
			}
			_, err = registry.GetRegisteredModelDatabricks(context.Background(), modelregistry.GetRegisteredModelDatabricksRequest{Name: new("model")})
			var original *apierr.APIError
			found := errors.As(err, &original)
			unwrapped := ClassicError(err)
			var message, code string
			var status int
			if original != nil {
				message, code, status = original.Message, original.ErrorCode, original.StatusCode
			}
			got := struct {
				Found, Same, Missing bool
				Message, Code        string
				Status               int
				Requests             int32
			}{found, unwrapped == original, apierr.IsMissing(unwrapped), message, code, status, requests.Load()}
			want := struct {
				Found, Same, Missing bool
				Message, Code        string
				Status               int
				Requests             int32
			}{true, true, tc.missing, tc.message, tc.code, tc.status, 1}
			if diff := cmp.Diff(want, got); diff != "" {
				t.Errorf("classic API error mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestClassicResponseDecodeReusesOriginalDiagnostics(t *testing.T) {
	cases := []struct {
		name     string
		redirect bool
		requests int32
	}{
		{name: "direct response", requests: 1},
		{name: "redirect changes method", redirect: true, requests: 2},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var requests atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests.Add(1)
				if tc.redirect && r.URL.Path == "/api/model" {
					w.Header().Set("Location", "/redirected")
					w.WriteHeader(http.StatusSeeOther)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				w.Header().Set("X-Example", "returned")
				w.WriteHeader(http.StatusAccepted)
				_, _ = io.WriteString(w, `[]`)
			}))
			t.Cleanup(server.Close)
			var attempts atomic.Int32
			classic, err := (&ClientFactory{}).classicClient(testConfig(server.URL, &attempts))
			if err != nil {
				t.Fatal(err)
			}
			capture := &responseCapture{}
			ctx := context.WithValue(context.Background(), responseCaptureKey{}, capture)
			var original ml.UpdateModelResponse
			originalErr := classic.Do(ctx, "PATCH", "/api/model?name=model",
				httpclient.WithRequestHeader("Accept", "application/json"),
				httpclient.WithRequestData(json.RawMessage(`{"name":"model"}`)),
				httpclient.WithResponseUnmarshal(&original))
			if originalErr == nil {
				t.Fatal("classic decoder accepted an array response")
			}
			var replayed ml.UpdateModelResponse
			replayErr := DecodeClassicResponse(context.Background(), capture.response, &replayed)
			if replayErr == nil {
				t.Fatal("offline decoder accepted an array response")
			}
			got := struct {
				Message  string
				Status   string
				Requests int32
			}{replayErr.Error(), capture.response.Response.Status, requests.Load()}
			want := struct {
				Message  string
				Status   string
				Requests int32
			}{originalErr.Error(), "202 Accepted", tc.requests}
			if diff := cmp.Diff(want, got); diff != "" {
				t.Errorf("offline classic decode mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

type failingCredentials struct{ err error }

func (f failingCredentials) Name() string { return "failure" }
func (f failingCredentials) Configure(context.Context, *config.Config) (credentials.CredentialsProvider, error) {
	return nil, f.err
}

func TestTransportPreservesClassicNonAPIErrors(t *testing.T) {
	authError := errors.New("test authentication error")
	cases := []struct {
		name      string
		cancelled bool
		wantCause error
	}{
		{name: "authentication error", wantCause: authError},
		{name: "cancelled before sending", cancelled: true, wantCause: context.Canceled},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var attempts, requests atomic.Int32
			cfg := testConfig("https://workspace.example.com", &attempts)
			cfg.Credentials = failingCredentials{err: authError}
			cfg.HTTPTransport = roundTripperFunc(func(*http.Request) (*http.Response, error) {
				requests.Add(1)
				return nil, errors.New("unexpected network request")
			})
			factory := &ClientFactory{}
			classic, err := factory.classicClient(cfg)
			if err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			if tc.cancelled {
				cancel()
			}
			var body []byte
			original := classic.Do(ctx, "GET", "/api/2.0/mlflow/databricks/registered-models/get?name=model", httpclient.WithResponseUnmarshal(&body))
			if original == nil {
				t.Fatal("classic request unexpectedly succeeded")
			}
			options, err := factory.Options(cfg, nil)
			if err != nil {
				t.Fatal(err)
			}
			registry, err := modelregistry.NewClient(ctx, options...)
			if err != nil {
				t.Fatal(err)
			}
			_, err = registry.GetRegisteredModelDatabricks(ctx, modelregistry.GetRegisteredModelDatabricksRequest{Name: new("model")})
			gotErr := ClassicError(err)
			var message string
			if gotErr != nil {
				message = gotErr.Error()
			}
			got := struct {
				Message  string
				Cause    bool
				Requests int32
			}{message, errors.Is(gotErr, tc.wantCause), requests.Load()}
			want := struct {
				Message  string
				Cause    bool
				Requests int32
			}{original.Error(), true, 0}
			if diff := cmp.Diff(want, got); diff != "" {
				t.Errorf("classic transport error mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

// This credential simulates host discovery without contacting an external identity service.
type lazyHostCredentials struct{ host string }

func (lazyHostCredentials) Name() string { return "lazy" }
func (c lazyHostCredentials) Configure(_ context.Context, cfg *config.Config) (credentials.CredentialsProvider, error) {
	cfg.Host = c.host
	return credentials.CredentialsProviderFn(func(request *http.Request) error {
		request.Header.Set("Authorization", "Bearer lazy-token")
		return nil
	}), nil
}

func TestOptionsAllowClassicLazyHostResolution(t *testing.T) {
	type observation struct {
		Request string
		Auth    []string
	}
	requests := make(chan observation, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, request *http.Request) {
		requests <- observation{request.Method + " " + request.URL.RequestURI(), request.Header.Values("Authorization")}
		_, _ = io.WriteString(w, `{"registered_model_databricks":{"name":"model","id":"id"}}`)
	}))
	t.Cleanup(server.Close)
	var attempts atomic.Int32
	cfg := testConfig("", &attempts)
	cfg.WorkspaceID = ""
	cfg.Credentials = lazyHostCredentials{host: server.URL}
	options, err := (&ClientFactory{}).Options(cfg, nil)
	if err != nil {
		t.Fatal(err)
	}
	registry, err := modelregistry.NewClient(context.Background(), options...)
	if err != nil {
		t.Fatal(err)
	}
	response, err := registry.GetRegisteredModelDatabricks(context.Background(), modelregistry.GetRegisteredModelDatabricksRequest{Name: new("model")})
	if err != nil {
		t.Fatal(err)
	}
	got := struct {
		Host     string
		Request  observation
		Response *modelregistry.GetRegisteredModelDatabricksResponse
	}{cfg.Host, <-requests, response}
	want := struct {
		Host     string
		Request  observation
		Response *modelregistry.GetRegisteredModelDatabricksResponse
	}{
		Host: server.URL,
		Request: observation{
			Request: "GET /api/2.0/mlflow/databricks/registered-models/get?name=model", Auth: []string{"Bearer lazy-token"},
		},
		Response: &modelregistry.GetRegisteredModelDatabricksResponse{RegisteredModelDatabricks: &modelregistry.RegisteredModelDatabricks{Name: new("model"), Id: new("id")}},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("lazy host resolution mismatch (-want +got):\n%s", diff)
	}
}
