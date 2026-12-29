// Code generated from OpenAPI specs by Databricks SDK Generator. DO NOT EDIT.

package knowledge

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"

	"github.com/databricks/databricks-sdk-go/client"
	"github.com/databricks/databricks-sdk-go/listing"
	"github.com/databricks/databricks-sdk-go/useragent"
	"github.com/google/uuid"
)

// unexported type that holds implementations of just Knowledge API methods
type knowledgeImpl struct {
	client *client.DatabricksClient
}

func (a *knowledgeImpl) CreateAssetLink(ctx context.Context, request CreateAssetLinkRequest) (*AssetLink, error) {
	var assetLink AssetLink
	path := fmt.Sprintf("/api/2.0/knowledge/%v/asset-links", request.Parent)
	queryParams := make(map[string]any)
	headers := make(map[string]string)
	headers["Accept"] = "application/json"
	headers["Content-Type"] = "application/json"
	cfg := a.client.Config
	if cfg.WorkspaceID != "" {
		headers["X-Databricks-Workspace-Id"] = cfg.WorkspaceID
	}
	err := a.client.Do(ctx, http.MethodPost, path, headers, queryParams, request.AssetLink, &assetLink)
	return &assetLink, err
}

func (a *knowledgeImpl) CreatePage(ctx context.Context, request CreatePageRequest) (*Page, error) {
	var page Page
	if request.RequestId == "" {
		request.RequestId = uuid.New().String()
	}
	path := "/api/2.0/knowledge/pages"
	queryParams := make(map[string]any)

	if request.RequestId != "" || slices.Contains(request.ForceSendFields, "RequestId") {
		queryParams["request_id"] = request.RequestId
	}
	headers := make(map[string]string)
	headers["Accept"] = "application/json"
	headers["Content-Type"] = "application/json"
	cfg := a.client.Config
	if cfg.WorkspaceID != "" {
		headers["X-Databricks-Workspace-Id"] = cfg.WorkspaceID
	}
	err := a.client.Do(ctx, http.MethodPost, path, headers, queryParams, request.Page, &page)
	return &page, err
}

func (a *knowledgeImpl) DeleteAssetLink(ctx context.Context, request DeleteAssetLinkRequest) error {
	path := fmt.Sprintf("/api/2.0/knowledge/%v", request.Name)
	queryParams := make(map[string]any)
	headers := make(map[string]string)
	headers["Accept"] = "application/json"
	cfg := a.client.Config
	if cfg.WorkspaceID != "" {
		headers["X-Databricks-Workspace-Id"] = cfg.WorkspaceID
	}
	err := a.client.Do(ctx, http.MethodDelete, path, headers, queryParams, request, nil)
	return err
}

func (a *knowledgeImpl) DeletePage(ctx context.Context, request DeletePageRequest) error {
	path := fmt.Sprintf("/api/2.0/knowledge/%v", request.Name)
	queryParams := make(map[string]any)
	headers := make(map[string]string)
	headers["Accept"] = "application/json"
	cfg := a.client.Config
	if cfg.WorkspaceID != "" {
		headers["X-Databricks-Workspace-Id"] = cfg.WorkspaceID
	}
	err := a.client.Do(ctx, http.MethodDelete, path, headers, queryParams, request, nil)
	return err
}

func (a *knowledgeImpl) GetAssetLink(ctx context.Context, request GetAssetLinkRequest) (*AssetLink, error) {
	var assetLink AssetLink
	path := fmt.Sprintf("/api/2.0/knowledge/%v", request.Name)
	queryParams := make(map[string]any)
	headers := make(map[string]string)
	headers["Accept"] = "application/json"
	cfg := a.client.Config
	if cfg.WorkspaceID != "" {
		headers["X-Databricks-Workspace-Id"] = cfg.WorkspaceID
	}
	err := a.client.Do(ctx, http.MethodGet, path, headers, queryParams, request, &assetLink)
	return &assetLink, err
}

func (a *knowledgeImpl) GetPage(ctx context.Context, request GetPageRequest) (*Page, error) {
	var page Page
	path := fmt.Sprintf("/api/2.0/knowledge/%v", request.Name)
	queryParams := make(map[string]any)
	headers := make(map[string]string)
	headers["Accept"] = "application/json"
	cfg := a.client.Config
	if cfg.WorkspaceID != "" {
		headers["X-Databricks-Workspace-Id"] = cfg.WorkspaceID
	}
	err := a.client.Do(ctx, http.MethodGet, path, headers, queryParams, request, &page)
	return &page, err
}

// List visible knowledge pages in the account, optionally narrowed by `domain`
// and `state`. With a domain filter, the caller must administer that domain,
// including through inherited grants. Without a domain filter, including when
// filtering only by state, account-wide Manage Discover or Account Admin
// permission is required. List returns page metadata.
func (a *knowledgeImpl) ListPages(ctx context.Context, request ListPagesRequest) listing.Iterator[Page] {

	getNextPage := func(ctx context.Context, req ListPagesRequest) (*ListPagesResponse, error) {
		ctx = useragent.InContext(ctx, "sdk-feature", "pagination")
		return a.internalListPages(ctx, req)
	}
	getItems := func(resp *ListPagesResponse) []Page {
		return resp.Pages
	}
	getNextReq := func(resp *ListPagesResponse) *ListPagesRequest {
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

// List visible knowledge pages in the account, optionally narrowed by `domain`
// and `state`. With a domain filter, the caller must administer that domain,
// including through inherited grants. Without a domain filter, including when
// filtering only by state, account-wide Manage Discover or Account Admin
// permission is required. List returns page metadata.
func (a *knowledgeImpl) ListPagesAll(ctx context.Context, request ListPagesRequest) ([]Page, error) {
	iterator := a.ListPages(ctx, request)
	return listing.ToSlice[Page](ctx, iterator)
}

func (a *knowledgeImpl) internalListPages(ctx context.Context, request ListPagesRequest) (*ListPagesResponse, error) {
	var listPagesResponse ListPagesResponse
	path := "/api/2.0/knowledge/pages"
	queryParams := make(map[string]any)
	headers := make(map[string]string)
	headers["Accept"] = "application/json"
	cfg := a.client.Config
	if cfg.WorkspaceID != "" {
		headers["X-Databricks-Workspace-Id"] = cfg.WorkspaceID
	}
	err := a.client.Do(ctx, http.MethodGet, path, headers, queryParams, request, &listPagesResponse)
	return &listPagesResponse, err
}

func (a *knowledgeImpl) UpdatePage(ctx context.Context, request UpdatePageRequest) (*Page, error) {
	var page Page
	path := fmt.Sprintf("/api/2.0/knowledge/%v", request.Name)
	queryParams := make(map[string]any)

	updateMaskJson, updateMaskMarshallError := json.Marshal(request.UpdateMask)
	if updateMaskMarshallError != nil {
		return nil, updateMaskMarshallError
	}

	queryParams["update_mask"] = strings.Trim(string(updateMaskJson), `"`)
	headers := make(map[string]string)
	headers["Accept"] = "application/json"
	headers["Content-Type"] = "application/json"
	cfg := a.client.Config
	if cfg.WorkspaceID != "" {
		headers["X-Databricks-Workspace-Id"] = cfg.WorkspaceID
	}
	err := a.client.Do(ctx, http.MethodPatch, path, headers, queryParams, request.Page, &page)
	return &page, err
}
