package sdkgoutility

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"slices"

	"github.com/databricks/databricks-sdk-go/apierr"
	"github.com/databricks/databricks-sdk-go/common"
	"github.com/databricks/databricks-sdk-go/config"
	"github.com/databricks/databricks-sdk-go/httpclient"
)

type transport struct {
	client        *httpclient.ApiClient
	config        *config.Config
	adaptResponse ResponseAdapter
}

type responseCaptureKey struct{}

type responseCapture struct {
	response common.ResponseWrapper
}

func captureSuccessfulResponse(mapper func(context.Context, common.ResponseWrapper) error) func(context.Context, common.ResponseWrapper) error {
	if mapper == nil {
		mapper = httpclient.DefaultErrorMapper
	}
	return func(ctx context.Context, response common.ResponseWrapper) error {
		if err := mapper(ctx, response); err != nil {
			return err
		}
		if capture, ok := ctx.Value(responseCaptureKey{}).(*responseCapture); ok {
			capture.response = response
		}
		return nil
	}
}

// RoundTrip keeps retries, authentication, logging and user-agent construction
// with the classic client. Only the request URI is passed to that client so it
// uses its own resolved host.
func (t *transport) RoundTrip(request *http.Request) (*http.Response, error) {
	var body []byte
	if request.Body != nil {
		defer request.Body.Close()
		var err error
		body, err = io.ReadAll(request.Body)
		if err != nil {
			return nil, err
		}
	}

	var responseBody []byte
	options := classicRequestOptions(request, body, &responseBody)
	if t.config != nil {
		// The classic client authenticates before running request visitors.
		options = append(options, httpclient.WithRequestVisitor(func(r *http.Request) error {
			if workspaceID := t.config.WorkspaceID; workspaceID != "" {
				r.Header.Set("X-Databricks-Workspace-Id", workspaceID)
			}
			return nil
		}))
	}
	capture := &responseCapture{}
	ctx := context.WithValue(request.Context(), responseCaptureKey{}, capture)
	if err := t.client.Do(ctx, request.Method, request.URL.RequestURI(), options...); err != nil {
		var apiError *apierr.APIError
		if errors.As(err, &apiError) {
			return nil, apiError
		}
		return nil, &classicWrappedError{err: err}
	}
	// The classic decoder accepts an empty successful body as an empty object.
	if len(responseBody) == 0 {
		responseBody = []byte("{}")
	}
	if t.adaptResponse != nil {
		var err error
		responseBody, err = t.adaptResponse(request.Context(), request, capture.response, responseBody)
		if err != nil {
			return nil, err
		}
	}
	return &http.Response{
		StatusCode: http.StatusOK,
		Status:     "200 OK",
		Header:     http.Header{"Content-Type": {"application/json"}},
		Body:       io.NopCloser(bytes.NewReader(responseBody)),
		Request:    request,
	}, nil
}

type classicWrappedError struct{ err error }

func (e *classicWrappedError) Error() string { return e.err.Error() }
func (e *classicWrappedError) Unwrap() error { return e.err }

func classicRequestOptions(request *http.Request, body []byte, responseBody *[]byte) []httpclient.DoOption {
	options := []httpclient.DoOption{
		httpclient.WithRequestVisitor(func(r *http.Request) error {
			for key, values := range request.Header {
				switch http.CanonicalHeaderKey(key) {
				case "User-Agent", "Authorization", "Traceparent":
					continue
				}
				r.Header[http.CanonicalHeaderKey(key)] = slices.Clone(values)
			}
			r.Header.Set("Accept", "application/json")
			return nil
		}),
		httpclient.WithResponseUnmarshal(responseBody),
	}
	if len(body) != 0 {
		options = append(options, httpclient.WithRequestData(json.RawMessage(body)))
	}
	return options
}

// ClassicError returns classic SDK errors without transport wrapping so their
// messages and missing-resource classification remain unchanged.
func ClassicError(err error) error {
	var apiError *apierr.APIError
	if errors.As(err, &apiError) {
		return apiError
	}
	if errors.Is(err, httpclient.ErrHTMLContent) {
		return httpclient.ErrHTMLContent
	}
	var wrapped *classicWrappedError
	if errors.As(err, &wrapped) {
		return wrapped.err
	}
	return err
}
