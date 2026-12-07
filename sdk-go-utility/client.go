// Package sdkgoutility connects modular SDK clients to the provider's existing
// authentication and HTTP behavior.
package sdkgoutility

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"slices"
	"sync"

	"github.com/databricks/databricks-sdk-go/common"
	"github.com/databricks/databricks-sdk-go/config"
	"github.com/databricks/databricks-sdk-go/httpclient"
	"github.com/databricks/sdk-go/auth"
	"github.com/databricks/sdk-go/options/client"
)

// ResponseAdapter can normalize a successful response before modular decoding.
// The wrapper holds the original request and response metadata for diagnostics.
// An adapter must be concurrency-safe and must not read the consumed response body.
type ResponseAdapter func(context.Context, *http.Request, common.ResponseWrapper, []byte) ([]byte, error)

// ClientFactory caches a classic client and its rate limiter per configuration.
// Other classic clients, including the workspace client, have their own limiters.
// It is safe for concurrent use.
type ClientFactory struct {
	mu      sync.Mutex
	clients map[*config.Config]*httpclient.ApiClient
}

// Options returns modular client options that send requests through the
// classic SDK. The factory retains cfg for its lifetime. If adaptResponse is
// non-nil, it can normalize a successful response before the modular decoder.
func (f *ClientFactory) Options(cfg *config.Config, adaptResponse ResponseAdapter) ([]client.Option, error) {
	apiClient, err := f.classicClient(cfg)
	if err != nil {
		return nil, err
	}
	// Only the request URI reaches the classic client, which resolves the host.
	options := []client.Option{
		client.WithoutEnv(),
		client.WithoutConfigFile(),
		client.WithCredentials(classicCredentials{}),
		client.WithHTTPClient(&http.Client{Transport: &transport{client: apiClient, config: cfg, adaptResponse: adaptResponse}}),
		client.WithTimeout(0),
		client.WithLogger(slog.New(slog.NewTextHandler(io.Discard, nil))),
	}
	return options, nil
}

func (f *ClientFactory) classicClient(cfg *config.Config) (*httpclient.ApiClient, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if c := f.clients[cfg]; c != nil {
		return c, nil
	}
	clientConfig, err := config.HTTPClientConfigFromConfig(cfg)
	if err != nil {
		return nil, err
	}
	// ApiClient.Do appends request visitors, so it must not reuse this shared
	// backing slice across concurrent calls.
	clientConfig.Visitors = slices.Clip(clientConfig.Visitors)
	clientConfig.ErrorMapper = captureSuccessfulResponse(clientConfig.ErrorMapper)
	c := httpclient.NewApiClient(clientConfig)
	if f.clients == nil {
		f.clients = make(map[*config.Config]*httpclient.ApiClient)
	}
	f.clients[cfg] = c
	return c, nil
}

// Authentication happens inside the classic client's retry loop, where it can
// sign each actual request rather than a synthetic request.
type classicCredentials struct{}

func (classicCredentials) Name() string { return "classic" }

func (classicCredentials) AuthHeaders(context.Context) ([]auth.Header, error) {
	return nil, nil
}
