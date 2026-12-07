package mlflow

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/databricks/databricks-sdk-go"
	"github.com/databricks/databricks-sdk-go/client"
	"github.com/databricks/databricks-sdk-go/config"
	"github.com/databricks/databricks-sdk-go/service/ml"
	"github.com/databricks/terraform-provider-databricks/common"
	"github.com/google/go-cmp/cmp"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

type dispatchLoader struct{}

func (dispatchLoader) Name() string                   { return "test" }
func (dispatchLoader) Configure(*config.Config) error { return nil }

// The recorder distinguishes classic calls from the modular path's HTTP calls.
// The embedded interface supplies unrelated registry methods.
type classicRegistryRecorder struct {
	ml.ModelRegistryInterface
	calls []string
}

func (r *classicRegistryRecorder) CreateModel(_ context.Context, req ml.CreateModelRequest) (*ml.CreateModelResponse, error) {
	r.calls = append(r.calls, "create:"+req.Name)
	return &ml.CreateModelResponse{RegisteredModel: &ml.Model{Name: "model"}}, nil
}
func (r *classicRegistryRecorder) GetModel(_ context.Context, req ml.GetModelRequest) (*ml.GetModelResponse, error) {
	r.calls = append(r.calls, "read:"+req.Name)
	return &ml.GetModelResponse{RegisteredModelDatabricks: &ml.ModelDatabricks{Name: "model", Id: "classic-id", Description: "description"}}, nil
}
func (r *classicRegistryRecorder) UpdateModel(_ context.Context, req ml.UpdateModelRequest) (*ml.UpdateModelResponse, error) {
	r.calls = append(r.calls, "update:"+req.Name)
	return &ml.UpdateModelResponse{}, nil
}
func (r *classicRegistryRecorder) DeleteModel(_ context.Context, req ml.DeleteModelRequest) error {
	r.calls = append(r.calls, "delete:"+req.Name)
	return nil
}

func TestModelSDKDispatchIsFixedAtConstruction(t *testing.T) {
	cases := []struct {
		name         string
		initial      string
		after        string
		classicCalls []string
		httpCalls    []string
		modelID      string
	}{
		{
			name: "classic stays classic", initial: "", after: "databricks_mlflow_model",
			classicCalls: []string{"create:model", "read:model", "update:model", "delete:model"}, modelID: "classic-id",
		},
		{
			name: "modular stays modular", initial: "other, databricks_mlflow_model", after: "",
			httpCalls: []string{
				"POST /api/2.0/mlflow/registered-models/create",
				"GET /api/2.0/mlflow/databricks/registered-models/get?name=model",
				"PATCH /api/2.0/mlflow/registered-models/update",
				"DELETE /api/2.0/mlflow/registered-models/delete?name=model",
			},
			modelID: "modular-id",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("DATABRICKS_TF_MODULAR_SDK_RESOURCES", tc.initial)
			resource := ResourceMlflowModel()
			t.Setenv("DATABRICKS_TF_MODULAR_SDK_RESOURCES", tc.after)
			var mu sync.Mutex
			var calls []string
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				mu.Lock()
				calls = append(calls, r.Method+" "+r.URL.RequestURI())
				mu.Unlock()
				switch r.Method {
				case "POST":
					_, _ = io.WriteString(w, `{"registered_model":{"name":"model"}}`)
				case "GET":
					_, _ = io.WriteString(w, `{"registered_model_databricks":{"name":"model","id":"modular-id","description":"description"}}`)
				default:
					_, _ = io.WriteString(w, `{}`)
				}
			}))
			t.Cleanup(server.Close)
			cfg := &config.Config{
				Host: server.URL, Token: "test-token", Credentials: config.PatCredentials{},
				Loaders:              []config.Loader{dispatchLoader{}},
				HostMetadataResolver: func(context.Context, string) (*config.HostMetadata, error) { return nil, nil },
			}
			classic := &classicRegistryRecorder{}
			workspace := &databricks.WorkspaceClient{Config: cfg, ModelRegistry: classic}
			providerClient := &common.DatabricksClient{DatabricksClient: &client.DatabricksClient{Config: cfg}}
			providerClient.SetWorkspaceClient(workspace)
			data := schema.TestResourceDataRaw(t, resource.Schema, map[string]any{"name": "model", "description": "description"})
			operations := []struct {
				name string
				call func(context.Context, *schema.ResourceData, *common.DatabricksClient) error
			}{
				{"create", resource.Create}, {"read", resource.Read}, {"update", resource.Update}, {"delete", resource.Delete},
			}
			for _, operation := range operations {
				if err := operation.call(context.Background(), data, providerClient); err != nil {
					t.Fatal(fmt.Errorf("%s: %w", operation.name, err))
				}
			}
			mu.Lock()
			observedCalls := append([]string(nil), calls...)
			mu.Unlock()
			got := struct {
				ClassicCalls []string
				HTTPCalls    []string
				ID           string
				ModelID      any
			}{classic.calls, observedCalls, data.Id(), data.Get("registered_model_id")}
			want := struct {
				ClassicCalls []string
				HTTPCalls    []string
				ID           string
				ModelID      any
			}{tc.classicCalls, tc.httpCalls, "model", tc.modelID}
			if diff := cmp.Diff(want, got); diff != "" {
				t.Errorf("resource dispatch mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestModularCreateErrorDoesNotFallBack(t *testing.T) {
	t.Setenv("DATABRICKS_TF_MODULAR_SDK_RESOURCES", "databricks_mlflow_model")
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		w.WriteHeader(http.StatusBadRequest)
		_, _ = io.WriteString(w, `{"error_code":"RESOURCE_ALREADY_EXISTS","message":"already exists"}`)
	}))
	t.Cleanup(server.Close)
	cfg := &config.Config{
		Host: server.URL, Token: "test-token", Credentials: config.PatCredentials{},
		Loaders:              []config.Loader{dispatchLoader{}},
		HostMetadataResolver: func(context.Context, string) (*config.HostMetadata, error) { return nil, nil },
	}
	classic := &classicRegistryRecorder{}
	providerClient := &common.DatabricksClient{DatabricksClient: &client.DatabricksClient{Config: cfg}}
	providerClient.SetWorkspaceClient(&databricks.WorkspaceClient{Config: cfg, ModelRegistry: classic})
	resource := ResourceMlflowModel()
	data := schema.TestResourceDataRaw(t, resource.Schema, map[string]any{"name": "model"})
	err := resource.Create(context.Background(), data, providerClient)
	var message string
	if err != nil {
		message = err.Error()
	}
	got := struct {
		Error        string
		ID           string
		ClassicCalls []string
		Requests     int32
	}{message, data.Id(), classic.calls, requests.Load()}
	want := struct {
		Error        string
		ID           string
		ClassicCalls []string
		Requests     int32
	}{Error: "already exists", Requests: 1}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("failed modular create mismatch (-want +got):\n%s", diff)
	}
}
