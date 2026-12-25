// Code generated from OpenAPI specs by Databricks SDK Generator. DO NOT EDIT.

package workspacefilesv2

import (
	"context"
)

// Lists the objects in a workspace directory, one page at a time.
//
// Deprecated: Do not use this interface, it will be removed in a future version of the SDK.
type WorkspaceFilesV2Service interface {

	// Lists the objects in a directory, one page at a time. Objects of all
	// types are returned, including dashboards, Genie spaces, and other assets
	// stored in the workspace.
	ListObjects(ctx context.Context, request ListObjectsRequest) (*ListObjectsResponse, error)
}
