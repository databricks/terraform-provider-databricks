// Code generated from OpenAPI specs by Databricks SDK Generator. DO NOT EDIT.

package workspacefilesv2

import (
	"context"
	"net/http"

	"github.com/databricks/databricks-sdk-go/client"
	"github.com/databricks/databricks-sdk-go/listing"
	"github.com/databricks/databricks-sdk-go/useragent"
)

// unexported type that holds implementations of just WorkspaceFilesV2 API methods
type workspaceFilesV2Impl struct {
	client *client.DatabricksClient
}

// Lists the objects in a directory, one page at a time. Objects of all types
// are returned, including dashboards, Genie spaces, and other assets stored in
// the workspace.
func (a *workspaceFilesV2Impl) ListObjects(ctx context.Context, request ListObjectsRequest) listing.Iterator[ObjectInfo] {

	getNextPage := func(ctx context.Context, req ListObjectsRequest) (*ListObjectsResponse, error) {
		ctx = useragent.InContext(ctx, "sdk-feature", "pagination")
		return a.internalListObjects(ctx, req)
	}
	getItems := func(resp *ListObjectsResponse) []ObjectInfo {
		return resp.Objects
	}
	getNextReq := func(resp *ListObjectsResponse) *ListObjectsRequest {
		if resp.NextPageToken == "" {
			return nil
		}
		request.PageToken = resp.NextPageToken
		return &request
	}
	iterator := listing.NewIterator(
		&request,
		getNextPage,
		getItems,
		getNextReq)
	return iterator
}

// Lists the objects in a directory, one page at a time. Objects of all types
// are returned, including dashboards, Genie spaces, and other assets stored in
// the workspace.
func (a *workspaceFilesV2Impl) ListObjectsAll(ctx context.Context, request ListObjectsRequest) ([]ObjectInfo, error) {
	iterator := a.ListObjects(ctx, request)
	return listing.ToSlice[ObjectInfo](ctx, iterator)
}

func (a *workspaceFilesV2Impl) internalListObjects(ctx context.Context, request ListObjectsRequest) (*ListObjectsResponse, error) {
	var listObjectsResponse ListObjectsResponse
	path := "/api/3.0/workspace/list"
	queryParams := make(map[string]any)
	headers := make(map[string]string)
	headers["Accept"] = "application/json"
	cfg := a.client.Config
	if cfg.WorkspaceID != "" {
		headers["X-Databricks-Workspace-Id"] = cfg.WorkspaceID
	}
	err := a.client.Do(ctx, http.MethodGet, path, headers, queryParams, request, &listObjectsResponse)
	return &listObjectsResponse, err
}
