package sdkgoutility

import (
	"context"
	"io"
	"net/http"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/databricks/databricks-sdk-go/config"
	"github.com/databricks/databricks-sdk-go/config/credentials"
	"github.com/databricks/sdk-go/modelregistry/v1"
)

type raceConfigLoader struct{}

func (raceConfigLoader) Name() string                   { return "test" }
func (raceConfigLoader) Configure(*config.Config) error { return nil }

type raceCredentials struct {
	started chan struct{}
	release chan struct{}
	host    string
}

func (*raceCredentials) Name() string { return "test" }
func (c *raceCredentials) Configure(_ context.Context, cfg *config.Config) (credentials.CredentialsProvider, error) {
	close(c.started)
	<-c.release
	if c.host != "" {
		cfg.Host = c.host
	}
	return credentials.CredentialsProviderFn(func(r *http.Request) error {
		r.Header.Set("Authorization", "Bearer test-token")
		return nil
	}), nil
}

type raceRequest struct {
	host, uri, workspaceID string
}

type raceTransport struct{ requests chan raceRequest }

func (rt raceTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	rt.requests <- raceRequest{r.URL.Host, r.URL.RequestURI(), r.Header.Get("X-Databricks-Workspace-Id")}
	return &http.Response{
		StatusCode: http.StatusOK,
		Status:     "200 OK",
		Header:     http.Header{"Content-Type": {"application/json"}},
		Body:       io.NopCloser(strings.NewReader(`{"registered_model_databricks":{"name":"model"}}`)),
		Request:    r,
	}, nil
}

func TestOptionsConcurrentWithFirstAuthentication(t *testing.T) {
	cases := []struct {
		name, host, credentialHost, workspaceID, wantWorkspaceID string
		metadata                                                 *config.HostMetadata
	}{
		{name: "host metadata", host: "https://workspace.example.com", metadata: &config.HostMetadata{WorkspaceID: "12345"}, wantWorkspaceID: "12345"},
		{name: "lazy host query", credentialHost: "https://workspace.example.com?o=12345", wantWorkspaceID: "12345"},
		{name: "explicit workspace wins", credentialHost: "https://workspace.example.com?o=12345", workspaceID: "67890", wantWorkspaceID: "67890"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			auth := &raceCredentials{started: make(chan struct{}), release: make(chan struct{}), host: tc.credentialHost}
			requests := make(chan raceRequest, 1)
			cfg := &config.Config{
				Host: tc.host, WorkspaceID: tc.workspaceID, Credentials: auth,
				Loaders: []config.Loader{raceConfigLoader{}}, HTTPTransport: raceTransport{requests},
				HostMetadataResolver: func(context.Context, string) (*config.HostMetadata, error) { return tc.metadata, nil },
			}
			factory := &ClientFactory{}
			options, err := factory.Options(cfg, nil)
			if err != nil {
				t.Fatal(err)
			}
			registry, err := modelregistry.NewClient(context.Background(), options...)
			if err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			defer cancel()
			requestDone := make(chan error, 1)
			go func() {
				_, err := registry.GetRegisteredModelDatabricks(ctx, modelregistry.GetRegisteredModelDatabricksRequest{Name: new("model")})
				requestDone <- err
			}()
			select {
			case <-auth.started:
			case <-ctx.Done():
				t.Fatal(ctx.Err())
			}
			var failures atomic.Int32
			concurrently(t, auth.release, func() {
				if _, err := factory.Options(cfg, nil); err != nil {
					failures.Add(1)
				}
			})
			if err := <-requestDone; err != nil {
				t.Fatal(err)
			}
			got := struct {
				request  raceRequest
				failures int32
			}{<-requests, failures.Load()}
			want := struct {
				request  raceRequest
				failures int32
			}{raceRequest{"workspace.example.com", "/api/2.0/mlflow/databricks/registered-models/get?name=model", tc.wantWorkspaceID}, 0}
			if got != want {
				t.Errorf("request and options failures = %+v, want %+v", got, want)
			}
		})
	}
}

func concurrently(t *testing.T, release chan struct{}, operation func()) {
	t.Helper()
	const workers, rounds = 16, 3000
	var ready, active, done sync.WaitGroup
	ready.Add(workers)
	active.Add(workers)
	done.Add(workers)
	start := make(chan struct{})
	for range workers {
		go func() {
			defer done.Done()
			ready.Done()
			<-start
			active.Done()
			for range rounds {
				operation()
				runtime.Gosched()
			}
		}()
	}
	ready.Wait()
	close(start)
	active.Wait()
	close(release)
	done.Wait()
}
