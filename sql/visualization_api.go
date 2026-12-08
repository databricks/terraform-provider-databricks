package sql

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/databricks/databricks-sdk-go/apierr"
	"github.com/databricks/terraform-provider-databricks/common"
	"github.com/databricks/terraform-provider-databricks/sql/api"
)

// NewVisualizationAPI ...
func NewVisualizationAPI(ctx context.Context, m any) VisualizationAPI {
	return VisualizationAPI{m.(*common.DatabricksClient), ctx}
}

// VisualizationAPI ...
type VisualizationAPI struct {
	client  *common.DatabricksClient
	context context.Context
}

// Create ...
func (a VisualizationAPI) Create(v *api.Visualization) error {
	return a.client.Post(a.context, "/preview/sql/visualizations", v, &v, a.client.AddWorkspaceIdHeader)
}

// Read ...
func (a VisualizationAPI) Read(queryID, visualizationID string) (*api.Visualization, error) {
	q, err := NewQueryAPI(a.context, a.client).Read(queryID)
	if err != nil {
		return nil, err
	}

	// Look for matching visualization ID.
	for _, vp := range q.Visualizations {
		var vnew api.Visualization
		err = json.Unmarshal(vp, &vnew)
		if err != nil {
			return nil, err
		}

		if vnew.ID.String() == visualizationID {
			// Include query ID in returned object.
			// It's not part of the API response.
			vnew.QueryID = queryID
			return &vnew, nil
		}
	}

	return nil, &apierr.APIError{
		ErrorCode:  "NOT_FOUND",
		StatusCode: 404,
		Message:    fmt.Sprintf("Cannot find visualization %s attached to query %s", visualizationID, queryID),
	}
}

// Update ...
func (a VisualizationAPI) Update(visualizationID string, v *api.Visualization) error {
	return a.client.Post(a.context, fmt.Sprintf("/preview/sql/visualizations/%s", visualizationID), &v, nil, a.client.AddWorkspaceIdHeader)
}

// Delete ...
func (a VisualizationAPI) Delete(visualizationID string) error {
	return a.client.Delete(a.context, fmt.Sprintf("/preview/sql/visualizations/%s", visualizationID), nil, a.client.AddWorkspaceIdHeader)
}
