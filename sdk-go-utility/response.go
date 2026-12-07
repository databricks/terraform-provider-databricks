package sdkgoutility

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/databricks/databricks-sdk-go/common"
	"github.com/databricks/databricks-sdk-go/httpclient"
	"github.com/databricks/databricks-sdk-go/logger"
)

// DecodeClassicResponse decodes a captured JSON response into a classic SDK
// response pointer without sending another request. It preserves classic
// diagnostics when the modular decoder rejects a response.
func DecodeClassicResponse(ctx context.Context, response common.ResponseWrapper, target any) error {
	if response.Response == nil || response.Response.Request == nil {
		return errors.New("classic response metadata is unavailable")
	}
	request := response.Response.Request
	api := httpclient.NewApiClient(httpclient.ClientConfig{
		Transport:    &responseReplay{response: response.Response, body: response.DebugBytes},
		RetryTimeout: -time.Second,
		ErrorMapper: func(context.Context, common.ResponseWrapper) error {
			return nil
		},
	})
	options := []httpclient.DoOption{
		httpclient.WithRequestHeader("Accept", "application/json"),
		httpclient.WithResponseUnmarshal(target),
	}
	method := request.Method
	if len(response.RequestBody.DebugBytes) != 0 {
		options = append(options, httpclient.WithRequestData(json.RawMessage(response.RequestBody.DebugBytes)))
		// A redirect can change the final method to GET while the diagnostic
		// still includes the original write body.
		if method == http.MethodGet || method == http.MethodDelete || method == http.MethodHead {
			method = http.MethodPost
		}
	}
	// This local replay is only a decoder; it must not emit a second request log.
	ctx = logger.NewContext(context.WithoutCancel(ctx), &logger.SimpleLogger{Level: logger.LevelError + 1})
	if err := api.Do(ctx, method, request.URL.String(), options...); err != nil {
		return &classicWrappedError{err: err}
	}
	return nil
}

type responseReplay struct {
	response *http.Response
	body     []byte
}

func (t *responseReplay) RoundTrip(request *http.Request) (*http.Response, error) {
	if request.Body != nil {
		defer request.Body.Close()
	}
	response := *t.response
	response.Header = t.response.Header.Clone()
	response.Body = io.NopCloser(bytes.NewReader(t.body))
	return &response, nil
}
