package mlflow

import (
	"context"
	"net/http"
	"net/url"
	"testing"

	"github.com/databricks/databricks-sdk-go/common"
	"github.com/databricks/databricks-sdk-go/httpclient"
	"github.com/google/go-cmp/cmp"
)

func TestNormalizeModelResponse(t *testing.T) {
	const createPath = "/api/2.0/mlflow/registered-models/create"
	const getPath = "/api/2.0/mlflow/databricks/registered-models/get"
	cases := []struct {
		name      string
		method    string
		path      string
		body      string
		wantBody  string
		wantError string
	}{
		{name: "ordinary response", method: "GET", path: getPath, body: `{"registered_model_databricks":{"name":"model"}}`, wantBody: `{"registered_model_databricks":{"name":"model"}}`},
		{name: "numeric name", method: "POST", path: createPath, body: `{"registered_model":{"name":42}}`, wantBody: `{"registered_model":{"name":"42"}}`},
		{name: "numeric id", method: "GET", path: getPath, body: `{"registered_model_databricks":{"name":"model","id":123}}`, wantBody: `{"registered_model_databricks":{"id":"123","name":"model"}}`},
		{name: "tag values", method: "GET", path: getPath, body: `{"registered_model_databricks":{"tags":[{"key":1,"value":true}]}}`, wantBody: `{"registered_model_databricks":{"tags":[{"key":"1","value":"true"}]}}`},
		{name: "null unchanged", method: "GET", path: getPath, body: `{"registered_model_databricks":{"name":null}}`, wantBody: `{"registered_model_databricks":{"name":null}}`},
		{name: "html response", method: "GET", path: getPath, body: `<html>sign in</html>`, wantError: httpclient.ErrHTMLContent.Error()},
		{name: "delete ignores html", method: "DELETE", path: "/api/2.0/mlflow/registered-models/delete", body: `<html>sign in</html>`, wantBody: `<html>sign in</html>`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			request := &http.Request{
				Method: tc.method, URL: &url.URL{Scheme: "http", Host: "example.com", Path: tc.path},
				Header: http.Header{"Accept": {"application/json"}}, Host: "example.com",
			}
			response := common.ResponseWrapper{
				Response:   &http.Response{StatusCode: 200, Status: "200 OK", Proto: "HTTP/1.1", Header: http.Header{}, Request: request},
				DebugBytes: []byte(tc.body),
			}
			body, err := normalizeModelResponse(context.Background(), request, response, []byte(tc.body))
			var errorText string
			if err != nil {
				errorText = err.Error()
			}
			got := struct {
				Body  string
				Error string
			}{string(body), errorText}
			want := struct {
				Body  string
				Error string
			}{tc.wantBody, tc.wantError}
			if diff := cmp.Diff(want, got); diff != "" {
				t.Errorf("normalizeModelResponse() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
