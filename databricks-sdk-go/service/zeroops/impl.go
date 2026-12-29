// Code generated from OpenAPI specs by Databricks SDK Generator. DO NOT EDIT.

package zeroops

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
)

// unexported type that holds implementations of just ZeroOps API methods
type zeroOpsImpl struct {
	client *client.DatabricksClient
}

func (a *zeroOpsImpl) CreateZeroOpsAgent(ctx context.Context, request CreateZeroOpsAgentRequest) (*ZeroOpsAgent, error) {
	var zeroOpsAgent ZeroOpsAgent
	path := "/api/zero-ops/v1/agents"
	queryParams := make(map[string]any)

	if request.ZeroOpsAgentId != "" || slices.Contains(request.ForceSendFields, "ZeroOpsAgentId") {
		queryParams["zero_ops_agent_id"] = request.ZeroOpsAgentId
	}
	headers := make(map[string]string)
	headers["Accept"] = "application/json"
	headers["Content-Type"] = "application/json"
	cfg := a.client.Config
	if cfg.WorkspaceID != "" {
		headers["X-Databricks-Workspace-Id"] = cfg.WorkspaceID
	}
	err := a.client.Do(ctx, http.MethodPost, path, headers, queryParams, request.ZeroOpsAgent, &zeroOpsAgent)
	return &zeroOpsAgent, err
}

func (a *zeroOpsImpl) DeleteZeroOpsAgent(ctx context.Context, request DeleteZeroOpsAgentRequest) error {
	path := fmt.Sprintf("/api/zero-ops/v1/%v", request.Name)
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

func (a *zeroOpsImpl) GetPermissionLevels(ctx context.Context, request GetZeroOpsAgentPermissionLevelsRequest) (*GetZeroOpsAgentPermissionLevelsResponse, error) {
	var getZeroOpsAgentPermissionLevelsResponse GetZeroOpsAgentPermissionLevelsResponse
	path := fmt.Sprintf("/api/2.0/permissions/zero-ops-agents/%v/permissionLevels", request.AgentId)
	queryParams := make(map[string]any)
	headers := make(map[string]string)
	headers["Accept"] = "application/json"
	cfg := a.client.Config
	if cfg.WorkspaceID != "" {
		headers["X-Databricks-Workspace-Id"] = cfg.WorkspaceID
	}
	err := a.client.Do(ctx, http.MethodGet, path, headers, queryParams, request, &getZeroOpsAgentPermissionLevelsResponse)
	return &getZeroOpsAgentPermissionLevelsResponse, err
}

func (a *zeroOpsImpl) GetPermissions(ctx context.Context, request GetZeroOpsAgentPermissionsRequest) (*ZeroOpsAgentPermissions, error) {
	var zeroOpsAgentPermissions ZeroOpsAgentPermissions
	path := fmt.Sprintf("/api/2.0/permissions/zero-ops-agents/%v", request.AgentId)
	queryParams := make(map[string]any)
	headers := make(map[string]string)
	headers["Accept"] = "application/json"
	cfg := a.client.Config
	if cfg.WorkspaceID != "" {
		headers["X-Databricks-Workspace-Id"] = cfg.WorkspaceID
	}
	err := a.client.Do(ctx, http.MethodGet, path, headers, queryParams, request, &zeroOpsAgentPermissions)
	return &zeroOpsAgentPermissions, err
}

func (a *zeroOpsImpl) GetZeroOpsAgent(ctx context.Context, request GetZeroOpsAgentRequest) (*ZeroOpsAgent, error) {
	var zeroOpsAgent ZeroOpsAgent
	path := fmt.Sprintf("/api/zero-ops/v1/%v", request.Name)
	queryParams := make(map[string]any)
	headers := make(map[string]string)
	headers["Accept"] = "application/json"
	cfg := a.client.Config
	if cfg.WorkspaceID != "" {
		headers["X-Databricks-Workspace-Id"] = cfg.WorkspaceID
	}
	err := a.client.Do(ctx, http.MethodGet, path, headers, queryParams, request, &zeroOpsAgent)
	return &zeroOpsAgent, err
}

func (a *zeroOpsImpl) GetZeroOpsAgentNotificationSubscription(ctx context.Context, request GetZeroOpsAgentNotificationSubscriptionRequest) (*ZeroOpsAgentNotificationSubscription, error) {
	var zeroOpsAgentNotificationSubscription ZeroOpsAgentNotificationSubscription
	path := fmt.Sprintf("/api/zero-ops/v1/%v", request.Name)
	queryParams := make(map[string]any)
	headers := make(map[string]string)
	headers["Accept"] = "application/json"
	cfg := a.client.Config
	if cfg.WorkspaceID != "" {
		headers["X-Databricks-Workspace-Id"] = cfg.WorkspaceID
	}
	err := a.client.Do(ctx, http.MethodGet, path, headers, queryParams, request, &zeroOpsAgentNotificationSubscription)
	return &zeroOpsAgentNotificationSubscription, err
}

// Lists ZeroOps Agents the caller can view (`CAN_VIEW` permission level or
// higher). Result order may vary between listings. Following `next_page_token`
// through all pages returns every agent that remains visible throughout the
// listing.
func (a *zeroOpsImpl) ListZeroOpsAgents(ctx context.Context, request ListZeroOpsAgentsRequest) listing.Iterator[ZeroOpsAgent] {

	getNextPage := func(ctx context.Context, req ListZeroOpsAgentsRequest) (*ListZeroOpsAgentsResponse, error) {
		ctx = useragent.InContext(ctx, "sdk-feature", "pagination")
		return a.internalListZeroOpsAgents(ctx, req)
	}
	getItems := func(resp *ListZeroOpsAgentsResponse) []ZeroOpsAgent {
		return resp.ZeroOpsAgents
	}
	getNextReq := func(resp *ListZeroOpsAgentsResponse) *ListZeroOpsAgentsRequest {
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

// Lists ZeroOps Agents the caller can view (`CAN_VIEW` permission level or
// higher). Result order may vary between listings. Following `next_page_token`
// through all pages returns every agent that remains visible throughout the
// listing.
func (a *zeroOpsImpl) ListZeroOpsAgentsAll(ctx context.Context, request ListZeroOpsAgentsRequest) ([]ZeroOpsAgent, error) {
	iterator := a.ListZeroOpsAgents(ctx, request)
	return listing.ToSlice[ZeroOpsAgent](ctx, iterator)
}

func (a *zeroOpsImpl) internalListZeroOpsAgents(ctx context.Context, request ListZeroOpsAgentsRequest) (*ListZeroOpsAgentsResponse, error) {
	var listZeroOpsAgentsResponse ListZeroOpsAgentsResponse
	path := "/api/zero-ops/v1/agents"
	queryParams := make(map[string]any)
	headers := make(map[string]string)
	headers["Accept"] = "application/json"
	cfg := a.client.Config
	if cfg.WorkspaceID != "" {
		headers["X-Databricks-Workspace-Id"] = cfg.WorkspaceID
	}
	err := a.client.Do(ctx, http.MethodGet, path, headers, queryParams, request, &listZeroOpsAgentsResponse)
	return &listZeroOpsAgentsResponse, err
}

func (a *zeroOpsImpl) SetPermissions(ctx context.Context, request ZeroOpsAgentPermissionsRequest) (*ZeroOpsAgentPermissions, error) {
	var zeroOpsAgentPermissions ZeroOpsAgentPermissions
	path := fmt.Sprintf("/api/2.0/permissions/zero-ops-agents/%v", request.AgentId)
	queryParams := make(map[string]any)
	headers := make(map[string]string)
	headers["Accept"] = "application/json"
	headers["Content-Type"] = "application/json"
	cfg := a.client.Config
	if cfg.WorkspaceID != "" {
		headers["X-Databricks-Workspace-Id"] = cfg.WorkspaceID
	}
	err := a.client.Do(ctx, http.MethodPut, path, headers, queryParams, request, &zeroOpsAgentPermissions)
	return &zeroOpsAgentPermissions, err
}

func (a *zeroOpsImpl) UpdatePermissions(ctx context.Context, request ZeroOpsAgentPermissionsRequest) (*ZeroOpsAgentPermissions, error) {
	var zeroOpsAgentPermissions ZeroOpsAgentPermissions
	path := fmt.Sprintf("/api/2.0/permissions/zero-ops-agents/%v", request.AgentId)
	queryParams := make(map[string]any)
	headers := make(map[string]string)
	headers["Accept"] = "application/json"
	headers["Content-Type"] = "application/json"
	cfg := a.client.Config
	if cfg.WorkspaceID != "" {
		headers["X-Databricks-Workspace-Id"] = cfg.WorkspaceID
	}
	err := a.client.Do(ctx, http.MethodPatch, path, headers, queryParams, request, &zeroOpsAgentPermissions)
	return &zeroOpsAgentPermissions, err
}

func (a *zeroOpsImpl) UpdateZeroOpsAgent(ctx context.Context, request UpdateZeroOpsAgentRequest) (*ZeroOpsAgent, error) {
	var zeroOpsAgent ZeroOpsAgent
	path := fmt.Sprintf("/api/zero-ops/v1/%v", request.Name)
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
	err := a.client.Do(ctx, http.MethodPatch, path, headers, queryParams, request.ZeroOpsAgent, &zeroOpsAgent)
	return &zeroOpsAgent, err
}

func (a *zeroOpsImpl) UpdateZeroOpsAgentNotificationSubscription(ctx context.Context, request UpdateZeroOpsAgentNotificationSubscriptionRequest) (*ZeroOpsAgentNotificationSubscription, error) {
	var zeroOpsAgentNotificationSubscription ZeroOpsAgentNotificationSubscription
	path := fmt.Sprintf("/api/zero-ops/v1/%v", request.Name)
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
	err := a.client.Do(ctx, http.MethodPatch, path, headers, queryParams, request.ZeroOpsAgentNotificationSubscription, &zeroOpsAgentNotificationSubscription)
	return &zeroOpsAgentNotificationSubscription, err
}
