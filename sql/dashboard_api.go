package sql

import (
	"context"
	"fmt"

	"github.com/databricks/terraform-provider-databricks/common"
	"github.com/databricks/terraform-provider-databricks/sql/api"
)

// NewDashboardAPI ...
func NewDashboardAPI(ctx context.Context, m any) DashboardAPI {
	return DashboardAPI{m.(*common.DatabricksClient), ctx}
}

// DashboardAPI ...
type DashboardAPI struct {
	client  *common.DatabricksClient
	context context.Context
}

// Create ...
func (a DashboardAPI) Create(d *api.Dashboard) error {
	return a.client.Post(a.context, "/preview/sql/dashboards", d, &d, a.client.AddWorkspaceIdHeader)
}

// Read ...
func (a DashboardAPI) Read(dashboardID string) (*api.Dashboard, error) {
	var d api.Dashboard
	err := a.client.Get(a.context, fmt.Sprintf("/preview/sql/dashboards/%s", dashboardID), nil, &d, a.client.AddWorkspaceIdHeader)
	if err != nil {
		return nil, err
	}

	return &d, nil
}

// Update ...
func (a DashboardAPI) Update(dashboardID string, d *api.Dashboard) error {
	return a.client.Post(a.context, fmt.Sprintf("/preview/sql/dashboards/%s", dashboardID), d, nil, a.client.AddWorkspaceIdHeader)
}

// Delete ...
func (a DashboardAPI) Delete(dashboardID string) error {
	return a.client.Delete(a.context, fmt.Sprintf("/preview/sql/dashboards/%s", dashboardID), nil, a.client.AddWorkspaceIdHeader)
}
