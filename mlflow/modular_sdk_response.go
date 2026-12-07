package mlflow

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/databricks/databricks-sdk-go/common"
	"github.com/databricks/databricks-sdk-go/service/ml"
	"github.com/databricks/sdk-go/modelregistry/v1"
	"github.com/databricks/terraform-provider-databricks/sdk-go-utility"
)

// The classic decoder accepts some responses that the modular decoder rejects.
// Reuse the classic decoder only for those responses; it never resends the call.
func normalizeModelResponse(ctx context.Context, request *http.Request, response common.ResponseWrapper, body []byte) ([]byte, error) {
	var modular, classic any
	switch request.Method + " " + request.URL.Path {
	case "POST /api/2.0/mlflow/registered-models/create":
		modular, classic = &modelregistry.CreateRegisteredModelResponse{}, &ml.CreateModelResponse{}
	case "GET /api/2.0/mlflow/databricks/registered-models/get":
		modular, classic = &modelregistry.GetRegisteredModelDatabricksResponse{}, &ml.GetModelResponse{}
	case "PATCH /api/2.0/mlflow/registered-models/update":
		modular, classic = &modelregistry.UpdateRegisteredModelResponse{}, &ml.UpdateModelResponse{}
	default:
		return body, nil
	}
	if err := json.Unmarshal(body, modular); err == nil {
		return body, nil
	}
	if err := sdkgoutility.DecodeClassicResponse(ctx, response, classic); err != nil {
		return nil, err
	}
	return json.Marshal(classic)
}
