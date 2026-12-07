package mlflow

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/databricks/databricks-sdk-go/config"
	"github.com/databricks/databricks-sdk-go/httpclient"
	"github.com/databricks/sdk-go/core/ops"
	"github.com/databricks/sdk-go/modelregistry/v1"
	"github.com/databricks/sdk-go/options/call"
	"github.com/databricks/terraform-provider-databricks/sdk-go-utility"
	"github.com/google/go-cmp/cmp"
)

type resetAfterRetryTransport struct{ calls atomic.Int32 }

func (t *resetAfterRetryTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	if t.calls.Add(1) == 2 {
		<-request.Context().Done()
	}
	return nil, syscall.ECONNRESET
}

type retryOnce struct{ used bool }

func (r *retryOnce) IsRetriable(error) (time.Duration, bool) {
	if r.used {
		return 0, false
	}
	r.used = true
	return 0, true
}

func retryTestConfig(transport http.RoundTripper) *config.Config {
	return &config.Config{
		Host: "https://workspace.example.com", Token: "test-token", Credentials: config.PatCredentials{},
		Loaders: []config.Loader{dispatchLoader{}}, HTTPTransport: transport,
		RetryTimeoutSeconds: 4, HTTPTimeoutSeconds: 1,
		HostMetadataResolver: func(context.Context, string) (*config.HostMetadata, error) { return nil, nil },
	}
}

func TestModularCreateDoesNotRetryAfterClassicExhaustion(t *testing.T) {
	const path = "/api/2.0/mlflow/registered-models/create"
	baselineTransport := &resetAfterRetryTransport{}
	classicConfig, err := config.HTTPClientConfigFromConfig(retryTestConfig(baselineTransport))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	var response []byte
	classicErr := httpclient.NewApiClient(classicConfig).Do(ctx, http.MethodPost, path,
		httpclient.WithRequestData(json.RawMessage(`{"name":"model"}`)),
		httpclient.WithResponseUnmarshal(&response))
	if classicErr == nil {
		t.Fatal("classic create unexpectedly succeeded")
	}

	modularTransport := &resetAfterRetryTransport{}
	options, err := (&sdkgoutility.ClientFactory{}).Options(retryTestConfig(modularTransport), nil)
	if err != nil {
		t.Fatal(err)
	}
	registry, err := modelregistry.NewClient(ctx, options...)
	if err != nil {
		t.Fatal(err)
	}
	var retriers atomic.Int32
	_, modularErr := registry.CreateRegisteredModel(ctx, modelregistry.CreateRegisteredModelRequest{Name: new("model")},
		call.WithRetrier(func() ops.Retrier {
			retriers.Add(1)
			return &retryOnce{}
		}), disableModularRetries())
	if modularErr == nil {
		t.Fatal("modular create unexpectedly succeeded")
	}
	classicModularErr := sdkgoutility.ClassicError(modularErr)
	type observation struct {
		ClassicCalls, ModularCalls, ModularRetriers int32
		ClassicError, ModularError                  string
		ClassicReset, ModularReset                  bool
	}
	got := observation{
		baselineTransport.calls.Load(), modularTransport.calls.Load(), retriers.Load(),
		classicErr.Error(), classicModularErr.Error(),
		errors.Is(classicErr, syscall.ECONNRESET), errors.Is(classicModularErr, syscall.ECONNRESET),
	}
	want := observation{2, 2, 0, classicErr.Error(), classicErr.Error(), true, true}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("retry and error parity mismatch (-want +got):\n%s", diff)
	}
}
