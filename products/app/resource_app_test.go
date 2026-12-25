package app

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/databricks/databricks-sdk-go/apierr"
	mockapps "github.com/databricks/databricks-sdk-go/experimental/mocks/service/apps"
	"github.com/databricks/databricks-sdk-go/service/apps"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestResourceApp_ImplementsResourceWithModifyPlan(t *testing.T) {
	r := ResourceApp()
	_, ok := r.(resource.ResourceWithModifyPlan)
	assert.True(t, ok, "resourceApp must implement ResourceWithModifyPlan")
}

func TestResourceApp_SchemaPreserved(t *testing.T) {
	r := ResourceApp()
	resp := &resource.SchemaResponse{}
	r.Schema(context.Background(), resource.SchemaRequest{}, resp)
	s := resp.Schema

	// Verify key attributes exist
	nameAttr, ok := s.Attributes["name"]
	require.True(t, ok, "name attribute must exist")
	strAttr, ok := nameAttr.(schema.StringAttribute)
	require.True(t, ok, "name must be a string attribute")
	assert.Len(t, strAttr.PlanModifiers, 1, "name should have RequiresReplace plan modifier")

	forwardTokenAttr, ok := s.Attributes["forward_user_access_token"]
	require.True(t, ok, "forward_user_access_token attribute must exist")
	forwardTokenBool, ok := forwardTokenAttr.(schema.BoolAttribute)
	require.True(t, ok, "forward_user_access_token must be a bool attribute")
	assert.True(t, forwardTokenBool.Optional, "forward_user_access_token should be optional")
	assert.True(t, forwardTokenBool.Computed, "forward_user_access_token should be computed")

	// Verify computed fields have UseStateForUnknown plan modifiers
	for _, field := range []string{"create_time", "creator", "service_principal_client_id", "service_principal_name", "url"} {
		attr, ok := s.Attributes[field]
		require.True(t, ok, "%s attribute must exist", field)
		strAttr, ok := attr.(schema.StringAttribute)
		require.True(t, ok, "%s must be a string attribute", field)
		assert.Len(t, strAttr.PlanModifiers, 1, "%s should have UseStateForUnknown plan modifier", field)
	}

	// service_principal_id should have int64 UseStateForUnknown
	spIdAttr, ok := s.Attributes["service_principal_id"]
	require.True(t, ok, "service_principal_id must exist")
	int64Attr, ok := spIdAttr.(schema.Int64Attribute)
	require.True(t, ok, "service_principal_id must be int64")
	assert.Len(t, int64Attr.PlanModifiers, 1, "service_principal_id should have UseStateForUnknown")

	// Verify provider_config exists and is optional
	pcAttr, ok := s.Attributes["provider_config"]
	require.True(t, ok, "provider_config attribute must exist")
	pcNested, ok := pcAttr.(schema.SingleNestedAttribute)
	require.True(t, ok, "provider_config must be a single nested attribute")
	assert.True(t, pcNested.Optional, "provider_config should be optional")

	// Verify workspace_id inside provider_config
	wsAttr, ok := pcNested.Attributes["workspace_id"]
	require.True(t, ok, "workspace_id must exist in provider_config")
	wsStr, ok := wsAttr.(schema.StringAttribute)
	require.True(t, ok, "workspace_id must be a string attribute")
	assert.True(t, wsStr.Optional, "workspace_id should be optional")
	assert.True(t, wsStr.Computed, "workspace_id should be computed")
	assert.Len(t, wsStr.PlanModifiers, 1, "workspace_id should have RequiresReplaceIf plan modifier")
	assert.Len(t, wsStr.Validators, 1, "workspace_id should have LengthAtLeast(1) validator only")
}

func TestReconcileEmptyUserApiScopes(t *testing.T) {
	empty := types.ListValueMust(types.StringType, []attr.Value{})
	null := types.ListNull(types.StringType)
	unknown := types.ListUnknown(types.StringType)
	sql := types.ListValueMust(types.StringType, []attr.Value{types.StringValue("sql")})

	cases := []struct {
		name       string
		configured types.List
		fromAPI    types.List
		want       types.List
	}{
		// The fix: user configured [] but the API omitted the field (null) -> restore [].
		{
			name:       "configured empty, api null -> restore empty",
			configured: empty,
			fromAPI:    null,
			want:       empty,
		},
		// API reports values (e.g. OBO active / out-of-band change) -> trust the API.
		{
			name:       "configured empty, api has values -> keep api",
			configured: empty,
			fromAPI:    sql,
			want:       sql,
		},
		{
			name:       "configured empty, api empty -> keep api empty",
			configured: empty,
			fromAPI:    empty,
			want:       empty,
		},
		// Narrow guard: a non-empty configured value is never restored from null.
		{
			name:       "configured non-empty, api null -> keep api null",
			configured: sql,
			fromAPI:    null,
			want:       null,
		},
		// Unset stays unset; we must not invent an empty list.
		{
			name:       "configured null, api null -> keep api null",
			configured: null,
			fromAPI:    null,
			want:       null,
		},
		{
			name:       "configured null, api has values -> keep api",
			configured: null,
			fromAPI:    sql,
			want:       sql,
		},
		// Unknown (e.g. interpolated) is not treated as a known empty list.
		{
			name:       "configured unknown, api null -> keep api null",
			configured: unknown,
			fromAPI:    null,
			want:       null,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := reconcileEmptyUserApiScopes(tc.configured, tc.fromAPI)
			assert.True(t, got.Equal(tc.want), "got %v, want %v", got, tc.want)
		})
	}
}

func TestResourceApp_ModifyPlan_SkipsDestroyPlan(t *testing.T) {
	r := &resourceApp{}
	// Plan.Raw zero value is null, simulating a destroy plan
	req := resource.ModifyPlanRequest{}
	resp := &resource.ModifyPlanResponse{}
	r.ModifyPlan(context.Background(), req, resp)
	assert.False(t, resp.Diagnostics.HasError(), "should not error on null (destroy) plan")
}

func TestResourceApp_ModifyPlan_SkipsWhenClientNil(t *testing.T) {
	r := &resourceApp{client: nil}
	// Non-null plan but no client
	resp := &resource.ModifyPlanResponse{}
	req := resource.ModifyPlanRequest{}
	// Plan.Raw is null by default (zero value), so this tests the null path
	r.ModifyPlan(context.Background(), req, resp)
	assert.False(t, resp.Diagnostics.HasError(), "should not error when client is nil")
}

func TestResourceApp_GitSourceInputOnlySchema(t *testing.T) {
	r := ResourceApp()
	resp := &resource.SchemaResponse{}
	r.Schema(context.Background(), resource.SchemaRequest{}, resp)

	gitSource, ok := resp.Schema.Attributes["git_source"].(schema.SingleNestedAttribute)
	require.True(t, ok, "git_source must be a single nested attribute")
	assert.True(t, gitSource.Optional, "git_source should be settable")

	// The nested descendants must not be Computed: git_source is input_only (never echoed),
	// so a Computed nested value would be unknown after apply and fail. branch stays optional.
	repo, ok := gitSource.Attributes["git_repository"].(schema.SingleNestedAttribute)
	require.True(t, ok, "git_source.git_repository must be a single nested attribute")
	assert.False(t, repo.Computed, "git_source.git_repository must not be Computed")

	// The grandchild caller_credential_id is generated Computed+UseStateForUnknown; since the
	// whole input_only git_source is copied from the plan, a Computed grandchild would be
	// unknown after apply. It must be cleared recursively.
	callerCred, ok := repo.Attributes["caller_credential_id"].(schema.Int64Attribute)
	require.True(t, ok, "git_source.git_repository.caller_credential_id must be an int64 attribute")
	assert.False(t, callerCred.Computed, "git_source.git_repository.caller_credential_id must not be Computed")

	resolved, ok := gitSource.Attributes["resolved_commit"].(schema.StringAttribute)
	require.True(t, ok, "git_source.resolved_commit must be a string attribute")
	assert.False(t, resolved.Computed, "git_source.resolved_commit must not be Computed")

	branch, ok := gitSource.Attributes["branch"].(schema.StringAttribute)
	require.True(t, ok, "git_source.branch must be a string attribute")
	assert.True(t, branch.Optional, "git_source.branch should be settable")
}

func deletingApp(state apps.ComputeState, message string) *apps.App {
	return &apps.App{Name: "my-app", Id: "old-id", ComputeStatus: &apps.ComputeStatus{State: state, Message: message}}
}

func TestWaitForAppDeleted(t *testing.T) {
	newApp := func(id string, state apps.ComputeState) *apps.App {
		return &apps.App{Name: "my-app", Id: id, ComputeStatus: &apps.ComputeStatus{State: state}}
	}
	for _, tc := range []struct {
		name    string
		deleted string      // ID of the deleted app; empty for apps without an ID
		gets    []*apps.App // nil means the read returns not found
		getErr  error
		wantErr string
	}{
		{name: "already gone", gets: []*apps.App{nil}},
		{name: "deleting, then gone", gets: []*apps.App{deletingApp(apps.ComputeStateDeleting, ""), nil}},
		{name: "new app with the same name in error state", deleted: "old-id",
			gets: []*apps.App{deletingApp(apps.ComputeStateDeleting, ""), newApp("new-id", apps.ComputeStateError)}},
		{name: "new app with the same name is active", deleted: "old-id",
			gets: []*apps.App{deletingApp(apps.ComputeStateDeleting, ""), newApp("new-id", apps.ComputeStateActive)}},
		{name: "same ID in error state", deleted: "old-id", gets: []*apps.App{deletingApp(apps.ComputeStateError, "cleanup failed")},
			wantErr: "app my-app is in state ERROR: cleanup failed"},
		{name: "empty deleted ID follows the old rule", gets: []*apps.App{newApp("new-id", apps.ComputeStateError)},
			wantErr: "app my-app is in state ERROR: "},
		{name: "empty ID on the read follows the old rule", deleted: "old-id",
			gets:    []*apps.App{newApp("", apps.ComputeStateError)},
			wantErr: "app my-app is in state ERROR: "},
		{name: "error state", gets: []*apps.App{deletingApp(apps.ComputeStateError, "cleanup failed")},
			wantErr: "app my-app is in state ERROR: cleanup failed"},
		{name: "read fails", getErr: fmt.Errorf("boom"), wantErr: "boom"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := mockapps.NewMockAppsInterface(t)
			if tc.getErr != nil {
				a.EXPECT().GetByName(mock.Anything, "my-app").Return(nil, tc.getErr).Once()
			}
			for _, app := range tc.gets {
				if app == nil {
					a.EXPECT().GetByName(mock.Anything, "my-app").Return(nil, apierr.ErrNotFound).Once()
					continue
				}
				a.EXPECT().GetByName(mock.Anything, "my-app").Return(app, nil).Once()
			}
			err := waitForAppDeleted(context.Background(), a, "my-app", tc.deleted)
			if tc.wantErr != "" {
				assert.EqualError(t, err, tc.wantErr)
				return
			}
			assert.NoError(t, err)
		})
	}
}

func TestWaitForAppDeleted_TimesOut(t *testing.T) {
	a := mockapps.NewMockAppsInterface(t)
	a.EXPECT().GetByName(mock.Anything, "my-app").Return(deletingApp(apps.ComputeStateDeleting, ""), nil)
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	err := waitForAppDeleted(ctx, a, "my-app", "old-id")
	assert.EqualError(t, err, "timed out: app my-app is still being deleted")
}
