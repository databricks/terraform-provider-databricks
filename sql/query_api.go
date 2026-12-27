package sql

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/databricks/terraform-provider-databricks/common"
	"github.com/databricks/terraform-provider-databricks/sql/api"
)

// NewQueryAPI ...
func NewQueryAPI(ctx context.Context, m any) QueryAPI {
	return QueryAPI{m.(*common.DatabricksClient), ctx}
}

// QueryAPI ...
type QueryAPI struct {
	client  *common.DatabricksClient
	context context.Context
}

// Create ...
func (a QueryAPI) Create(q *api.Query) error {
	err := a.client.Post(a.context, "/preview/sql/queries", q, &q, a.client.AddWorkspaceIdHeader)
	if err != nil {
		return err
	}

	// New queries are created with a table visualization by default.
	// We don't manage that visualization here, so immediately remove it.
	for _, rv := range q.Visualizations {
		var v api.Visualization
		err = json.Unmarshal(rv, &v)
		if err != nil {
			return err
		}
		// This is a best effort -- don't fail if it doesn't work.
		err = NewVisualizationAPI(a.context, a.client).Delete(v.ID.String())
		if err != nil {
			log.Printf("[WARN] Unable to delete automatically created visualization for query %s (%s)", q.ID, v.ID)
		}
	}
	q.Visualizations = []json.RawMessage{}
	return nil
}

// Read ...
func (a QueryAPI) Read(queryID string) (*api.Query, error) {
	var q api.Query
	err := a.client.Get(a.context, fmt.Sprintf("/preview/sql/queries/%s", queryID), nil, &q, a.client.AddWorkspaceIdHeader)
	if err != nil {
		return nil, err
	}

	return &q, nil
}

// Update ...
func (a QueryAPI) Update(queryID string, q *api.Query) error {
	return a.client.Post(a.context, fmt.Sprintf("/preview/sql/queries/%s", queryID), q, nil, a.client.AddWorkspaceIdHeader)
}

// Delete ...
func (a QueryAPI) Delete(queryID string) error {
	return a.client.Delete(a.context, fmt.Sprintf("/preview/sql/queries/%s", queryID), nil, a.client.AddWorkspaceIdHeader)
}
