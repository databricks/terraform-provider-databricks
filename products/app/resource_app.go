package app

import (
	"context"
	"fmt"
	"reflect"
	"slices"
	"time"

	"github.com/databricks/databricks-sdk-go"
	"github.com/databricks/databricks-sdk-go/apierr"
	"github.com/databricks/databricks-sdk-go/retries"
	"github.com/databricks/databricks-sdk-go/service/apps"
	"github.com/hashicorp/terraform-plugin-framework-validators/objectvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/databricks/terraform-provider-databricks/common"
	pluginfwcommon "github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/common"
	pluginfwcontext "github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/context"
	"github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/converters"
	"github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/tfschema"
	"github.com/databricks/terraform-provider-databricks/internal/service/apps_tf"
)

const (
	resourceName       = "app"
	resourceNamePlural = "apps"
)

type AppResource struct {
	apps_tf.App
	NoCompute types.Bool `tfsdk:"no_compute"`
	// The thumbnail image can't be read back, so only its path and hash are kept in state.
	ThumbnailPath types.String `tfsdk:"thumbnail_path"`
	ThumbnailMd5  types.String `tfsdk:"thumbnail_md5"`
	tfschema.Namespace
}

func (a AppResource) ApplySchemaCustomizations(s map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	s["no_compute"] = s["no_compute"].SetOptional()
	s["thumbnail_path"] = s["thumbnail_path"].SetOptional()
	s["thumbnail_md5"] = s["thumbnail_md5"].SetComputed()
	s["provider_config"] = s["provider_config"].SetOptional()
	s["provider_config"] = s["provider_config"].SetComputed()
	s["provider_config"] = s["provider_config"].(tfschema.SingleNestedAttributeBuilder).AddPlanModifier(tfschema.ProviderConfigPlanModifier{})
	// Override workspace_id inside provider_config to Optional+Computed.
	// ProviderConfig.ApplySchemaCustomizations sets it to Required (for migrated
	// SDKv2 resources), but PF-native resources need Optional+Computed so the
	// provider can populate it during apply when the user omits provider_config.
	pcBuilder := s["provider_config"].(tfschema.SingleNestedAttributeBuilder)
	pcBuilder.Attributes["workspace_id"] = pcBuilder.Attributes["workspace_id"].SetOptional()
	pcBuilder.Attributes["workspace_id"] = pcBuilder.Attributes["workspace_id"].SetComputed()
	s["provider_config"] = pcBuilder
	s["compute_size"] = s["compute_size"].SetComputed()
	s = apps_tf.App{}.ApplySchemaCustomizations(s)
	s["forward_user_access_token"] = s["forward_user_access_token"].SetComputed()

	// git_source is input_only at the app level: the Apps API accepts it on write but never
	// echoes it on read (the read-back is the separate OUTPUT_ONLY default_git_source). Its
	// descendants (git_repository, resolved_commit, and the grandchild
	// git_repository.caller_credential_id) are generated as Computed because GitSource and
	// GitRepository are shared messages reused in output contexts; left Computed, a
	// user-configured git_source carries unknown-after-apply values and the apply fails. Drop
	// Computed across the whole git_source subtree so a configured value is fully known;
	// SyncFields then round-trips it across reads.
	if gs, ok := s["git_source"].(tfschema.SingleNestedAttributeBuilder); ok {
		gs.Attributes["git_repository"] = clearComputed(gs.Attributes["git_repository"])
		gs.Attributes["resolved_commit"] = clearComputed(gs.Attributes["resolved_commit"])
		s["git_source"] = gs
	}
	return s
}

// clearComputed recursively drops the Computed flag (and its now-moot UseStateForUnknown plan
// modifiers) from an input_only attribute's descendants, turning each into a plain optional.
// git_source is input_only — SyncFields copies the whole subtree from the plan on every read —
// so any Computed descendant is left unknown after apply and fails. Recursion reaches
// grandchildren such as git_repository.caller_credential_id; Required descendants
// (git_repository url/provider) have Computed unset already and are left as-is.
func clearComputed(b tfschema.AttributeBuilder) tfschema.AttributeBuilder {
	switch nb := b.(type) {
	case tfschema.SingleNestedAttributeBuilder:
		if nb.Computed {
			nb.Computed, nb.Optional, nb.PlanModifiers = false, true, nil
		}
		cleared := make(map[string]tfschema.AttributeBuilder, len(nb.Attributes))
		for k, child := range nb.Attributes {
			cleared[k] = clearComputed(child)
		}
		nb.Attributes = cleared
		return nb
	case tfschema.StringAttributeBuilder:
		if nb.Computed {
			nb.Computed, nb.Optional, nb.PlanModifiers = false, true, nil
		}
		return nb
	case tfschema.Int64AttributeBuilder:
		if nb.Computed {
			nb.Computed, nb.Optional, nb.PlanModifiers = false, true, nil
		}
		return nb
	case tfschema.BoolAttributeBuilder:
		if nb.Computed {
			nb.Computed, nb.Optional, nb.PlanModifiers = false, true, nil
		}
		return nb
	}
	return b
}

func (a AppResource) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	attrs := a.App.GetComplexFieldTypes(ctx)
	attrs["provider_config"] = reflect.TypeOf(tfschema.ProviderConfig{})
	return attrs
}

func ResourceApp() resource.Resource {
	return &resourceApp{}
}

type resourceApp struct {
	client *common.DatabricksClient
}

func (a resourceApp) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = pluginfwcommon.GetDatabricksProductionName(resourceName)
}

func (a resourceApp) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = tfschema.ResourceStructToSchema(ctx, AppResource{}, func(cs tfschema.CustomizableSchema) tfschema.CustomizableSchema {
		cs.AddPlanModifier(stringplanmodifier.RequiresReplace(), "name")
		exclusiveFields := []string{}
		t := reflect.TypeOf(apps_tf.AppResource{})
		for i := 0; i < t.NumField(); i++ {
			f := t.Field(i)
			if f.Tag != "" {
				tag := f.Tag.Get("tfsdk")
				if !slices.Contains([]string{"name", "description"}, tag) {
					exclusiveFields = append(exclusiveFields, tag)
				}
			}
		}
		paths := path.Expressions{}
		for _, field := range exclusiveFields[1:] {
			paths = append(paths, path.MatchRelative().AtParent().AtName(field))
		}
		cs.AddValidator(objectvalidator.ExactlyOneOf(paths...), "resources", exclusiveFields[0])
		for _, field := range []string{
			"create_time",
			"creator",
			"service_principal_client_id",
			"service_principal_name",
			"url",
		} {
			cs.AddPlanModifier(stringplanmodifier.UseStateForUnknown(), field)
		}
		cs.AddPlanModifier(int64planmodifier.UseStateForUnknown(), "service_principal_id")
		return cs
	})
}

func (a *resourceApp) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if a.client == nil && req.ProviderData != nil {
		a.client = pluginfwcommon.ConfigureResource(req, resp)
	}
}

func (a *resourceApp) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	// Skip entirely on destroy (no plan state).
	if req.Plan.Raw.IsNull() {
		return
	}
	planThumbnailMd5(ctx, req, resp)
	if a.client == nil {
		return
	}
	tfschema.WorkspaceDriftDetection(ctx, a.client, req, resp)
}

// reconcileEmptyUserApiScopes preserves a user-configured empty user_api_scopes list
// when the Apps API omits the field from its response. The API only echoes
// user_api_scopes back while OBO authorization is active, so an app created or updated
// with `user_api_scopes = []` (to disable OBO) deserializes back to a null list.
// Terraform treats a known empty list and null as distinct values, so without this the
// provider reports "inconsistent result after apply" (and then a perpetual diff). An
// empty list is indistinguishable from "unset" on the wire, so we only restore when the
// configured value is a known, non-null, empty list. This mirrors the SyncFields
// reconciliation generated for databricks_app_space.
func reconcileEmptyUserApiScopes(configured, fromAPI types.List) types.List {
	if !configured.IsNull() && !configured.IsUnknown() && fromAPI.IsNull() && len(configured.Elements()) == 0 {
		return configured
	}
	return fromAPI
}

func (a *resourceApp) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	ctx = pluginfwcontext.SetUserAgentInResourceContext(ctx, resourceName)

	var app AppResource
	resp.Diagnostics.Append(req.Plan.Get(ctx, &app)...)
	if resp.Diagnostics.HasError() {
		return
	}

	workspaceID, diags := tfschema.GetWorkspaceIDResource(ctx, app.ProviderConfig)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	w, diags := a.client.GetWorkspaceClientForUnifiedProviderWithDiagnostics(ctx, workspaceID)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	var appGoSdk apps.App
	resp.Diagnostics.Append(converters.TfSdkToGoSdkStruct(ctx, app, &appGoSdk)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Create the app
	var forceSendFields []string
	if !app.NoCompute.IsNull() {
		forceSendFields = append(forceSendFields, "NoCompute")
	}
	waiter, err := w.Apps.Create(ctx, apps.CreateAppRequest{
		App:             appGoSdk,
		NoCompute:       app.NoCompute.ValueBool(),
		ForceSendFields: forceSendFields,
	})
	if err != nil {
		resp.Diagnostics.AddError("failed to create app", err.Error())
		return
	}

	// Store the initial version of the app in state
	var newApp AppResource
	resp.Diagnostics.Append(converters.GoSdkToTfSdkStruct(ctx, waiter.Response, &newApp)...)
	if resp.Diagnostics.HasError() {
		return
	}
	newApp.NoCompute = app.NoCompute
	newApp.ThumbnailPath = app.ThumbnailPath
	newApp.ProviderConfig = app.ProviderConfig
	newApp.App.SyncFieldsDuringCreateOrUpdate(ctx, app.App)
	resp.Diagnostics.Append(resp.State.Set(ctx, newApp)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Wait for the app to be created. If no_compute is specified, the terminal state is
	// STOPPED, otherwise it is ACTIVE.
	finalApp, err := a.waitForApp(ctx, w, appGoSdk.Name)
	if err != nil {
		resp.Diagnostics.AddError("error waiting for app to be active or stopped", err.Error())
		return
	}
	// The thumbnail is set once the app is created, since setting it needs the app's permissions.
	newApp.ThumbnailMd5, err = syncThumbnail(ctx, w.Apps, appGoSdk.Name, app.ThumbnailPath, types.StringNull())
	if err != nil {
		resp.Diagnostics.AddError("failed to update app thumbnail", err.Error())
		return
	}
	if !newApp.ThumbnailMd5.IsNull() {
		// Read the app again for the thumbnail_url the upload created.
		if finalApp, err = w.Apps.GetByName(ctx, appGoSdk.Name); err != nil {
			resp.Diagnostics.AddError("failed to read app after updating its thumbnail", err.Error())
			return
		}
	}
	// Store the final version of the app in state
	resp.Diagnostics.Append(converters.GoSdkToTfSdkStruct(ctx, finalApp, &newApp)...)
	if resp.Diagnostics.HasError() {
		return
	}
	newApp.ProviderConfig = app.ProviderConfig
	newApp.App.SyncFieldsDuringCreateOrUpdate(ctx, app.App)
	resp.Diagnostics.Append(resp.State.Set(ctx, newApp)...)
	if resp.Diagnostics.HasError() {
		return
	}
	// Populate provider_config in state after Create.
	// If the user set provider_config.workspace_id, it's already copied above.
	// If the user relies on the provider-level workspace_id, this resolves the
	// unknown value to the effective workspace ID.
	resp.Diagnostics.Append(tfschema.PopulateProviderConfigInState(ctx, a.client, app.ProviderConfig, &resp.State)...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(tfschema.SetResourceIdentity(ctx, resp.Identity, app.Name.ValueString())...)
}

// This is copied from the retries package of the databricks-sdk-go. It should be made public,
// but for now, I'm copying it here.
func shouldRetry(err error) bool {
	if err == nil {
		return false
	}
	e := err.(*retries.Err)
	if e == nil {
		return false
	}
	return !e.Halt
}

// waitForApp waits for the app to reach the target state. The target state is either ACTIVE or STOPPED.
// Apps with no_compute set to true will reach the STOPPED state, otherwise they will reach the ACTIVE state.
func (a *resourceApp) waitForApp(ctx context.Context, w *databricks.WorkspaceClient, name string) (*apps.App, error) {
	retrier := retries.New[apps.App](retries.WithTimeout(-1), retries.WithRetryFunc(shouldRetry))
	return retrier.Run(ctx, func(ctx context.Context) (*apps.App, error) {
		app, err := w.Apps.GetByName(ctx, name)
		if err != nil {
			return nil, retries.Halt(err)
		}
		status := app.ComputeStatus.State
		statusMessage := app.ComputeStatus.Message
		switch status {
		case apps.ComputeStateActive, apps.ComputeStateStopped:
			return app, nil
		case apps.ComputeStateError:
			err := fmt.Errorf("failed to reach %s or %s, got %s: %s",
				apps.ComputeStateActive, apps.ComputeStateStopped, status, statusMessage)
			return nil, retries.Halt(err)
		default:
			return nil, retries.Continues(statusMessage)
		}
	})
}

func (a *resourceApp) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	ctx = pluginfwcontext.SetUserAgentInResourceContext(ctx, resourceName)

	var app AppResource
	resp.Diagnostics.Append(req.State.Get(ctx, &app)...)
	if resp.Diagnostics.HasError() {
		return
	}

	workspaceID, diags := tfschema.GetWorkspaceIDResource(ctx, app.ProviderConfig)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	w, diags := a.client.GetWorkspaceClientForUnifiedProviderWithDiagnostics(ctx, workspaceID)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	appGoSdk, err := w.Apps.GetByName(ctx, app.Name.ValueString())
	if err != nil {
		if apierr.IsMissing(err) {
			// Terraform requires an identity even when the resource is gone, and
			// state written before identity support has none.
			resp.Diagnostics.Append(tfschema.SetResourceIdentity(ctx, resp.Identity, app.Name.ValueString())...)
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("failed to read app", err.Error())
		return
	}

	var newApp AppResource
	resp.Diagnostics.Append(converters.GoSdkToTfSdkStruct(ctx, appGoSdk, &newApp)...)
	if resp.Diagnostics.HasError() {
		return
	}
	newApp.NoCompute = app.NoCompute
	newApp.ThumbnailPath = app.ThumbnailPath
	newApp.ThumbnailMd5 = app.ThumbnailMd5
	newApp.ProviderConfig = app.ProviderConfig
	newApp.App.SyncFieldsDuringRead(ctx, app.App)
	// SyncFieldsDuringRead reconciles the input_only fields (git_source, source_code_path,
	// git_repository.caller_credential_id) but omits user_api_scopes, so restore it here.
	newApp.UserApiScopes = reconcileEmptyUserApiScopes(app.UserApiScopes, newApp.UserApiScopes)
	resp.Diagnostics.Append(resp.State.Set(ctx, newApp)...)
	if resp.Diagnostics.HasError() {
		return
	}
	// Populate provider_config in state after Read.
	// During normal refresh, provider_config is in prior state and was copied above.
	// During import (no prior state), this resolves the effective workspace ID.
	resp.Diagnostics.Append(tfschema.PopulateProviderConfigInState(ctx, a.client, app.ProviderConfig, &resp.State)...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(tfschema.SetResourceIdentity(ctx, resp.Identity, app.Name.ValueString())...)
}

func (a *resourceApp) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	ctx = pluginfwcontext.SetUserAgentInResourceContext(ctx, resourceName)

	var app AppResource
	resp.Diagnostics.Append(req.Plan.Get(ctx, &app)...)
	if resp.Diagnostics.HasError() {
		return
	}

	workspaceID, diags := tfschema.GetWorkspaceIDResource(ctx, app.ProviderConfig)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	w, diags := a.client.GetWorkspaceClientForUnifiedProviderWithDiagnostics(ctx, workspaceID)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	needsAppUpdate, err := appUpdateRequired(req)
	if err != nil {
		resp.Diagnostics.AddError("failed to compare the plan with the state", err.Error())
		return
	}
	if needsAppUpdate {
		var appGoSdk apps.App
		resp.Diagnostics.Append(converters.TfSdkToGoSdkStruct(ctx, app, &appGoSdk)...)
		if resp.Diagnostics.HasError() {
			return
		}
		updateWaiter, err := w.Apps.CreateUpdate(ctx, apps.AsyncUpdateAppRequest{
			App:     &appGoSdk,
			AppName: app.Name.ValueString(),
			// The backend expands "*" to every updatable field, so fields it adds later are applied
			// without a provider change. Unset fields are cleared or reset to their backend default.
			UpdateMask: "*",
		})
		if err != nil {
			resp.Diagnostics.AddError("failed to update app", err.Error())
			return
		}
		if _, err := updateWaiter.Get(); err != nil {
			resp.Diagnostics.AddError("error waiting for app update to succeed", err.Error())
			return
		}
	}
	var priorThumbnailMd5 types.String
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("thumbnail_md5"), &priorThumbnailMd5)...)
	if resp.Diagnostics.HasError() {
		return
	}
	// On error the prior state, with its thumbnail_md5, is kept, so the next apply retries.
	thumbnailMd5, err := syncThumbnail(ctx, w.Apps, app.Name.ValueString(), app.ThumbnailPath, priorThumbnailMd5)
	if err != nil {
		resp.Diagnostics.AddError("failed to update app thumbnail", err.Error())
		return
	}
	response, err := w.Apps.GetByName(ctx, app.Name.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("failed to read app after update", err.Error())
		return
	}

	// Store the updated version of the app in state
	var newApp AppResource
	resp.Diagnostics.Append(converters.GoSdkToTfSdkStruct(ctx, response, &newApp)...)
	if resp.Diagnostics.HasError() {
		return
	}
	// Modifying no_compute after creation has no effect.
	newApp.NoCompute = app.NoCompute
	newApp.ThumbnailPath = app.ThumbnailPath
	newApp.ThumbnailMd5 = thumbnailMd5
	newApp.ProviderConfig = app.ProviderConfig
	newApp.App.SyncFieldsDuringCreateOrUpdate(ctx, app.App)
	resp.Diagnostics.Append(resp.State.Set(ctx, newApp)...)
	// No PopulateProviderConfigInState needed for Update: provider_config.workspace_id
	// is already in state from a previous Create, and if the workspace ID had changed,
	// ModifyPlan would have triggered RequiresReplace (destroy+create), so Update only
	// runs when it's unchanged.
	if resp.Diagnostics.HasError() {
		return
	}
	// State written before identity support has no identity, and Terraform
	// rejects an update that returns none.
	resp.Diagnostics.Append(tfschema.SetResourceIdentity(ctx, resp.Identity, app.Name.ValueString())...)
}

func (a *resourceApp) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	ctx = pluginfwcontext.SetUserAgentInResourceContext(ctx, resourceName)

	var app AppResource
	resp.Diagnostics.Append(req.State.Get(ctx, &app)...)
	if resp.Diagnostics.HasError() {
		return
	}

	workspaceID, diags := tfschema.GetWorkspaceIDResource(ctx, app.ProviderConfig)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	w, diags := a.client.GetWorkspaceClientForUnifiedProviderWithDiagnostics(ctx, workspaceID)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	deleted, err := w.Apps.DeleteByName(ctx, app.Name.ValueString())
	if apierr.IsMissing(err) {
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("failed to delete app", err.Error())
		return
	}
	deletedID := ""
	if deleted != nil {
		deletedID = deleted.Id
	}
	if err := waitForAppDeleted(ctx, w.Apps, app.Name.ValueString(), deletedID); err != nil {
		resp.Diagnostics.AddError("error waiting for app to be deleted", err.Error())
	}
}

// deleteTimeout caps how long Delete waits for the app to be gone. The delete API returns while
// the app is still DELETING, and objects that contain the app, such as its space, can't be
// deleted until it is gone. Deletion usually takes seconds to a few minutes.
const deleteTimeout = 20 * time.Minute

// waitForAppDeleted waits until reading the app returns not found, or returns an app with a
// different ID, which is a new app created later with the same name. The ID check is skipped
// when deletedID is empty (older apps have no ID).
func waitForAppDeleted(ctx context.Context, a apps.AppsInterface, name, deletedID string) error {
	retrier := retries.New[struct{}](retries.WithTimeout(deleteTimeout), retries.WithRetryFunc(shouldRetry))
	return retrier.Wait(ctx, func(ctx context.Context) error {
		app, err := a.GetByName(ctx, name)
		if apierr.IsMissing(err) {
			return nil
		}
		if err != nil {
			return retries.Halt(err)
		}
		if deletedID != "" && app.Id != "" && app.Id != deletedID {
			return nil
		}
		if app.ComputeStatus != nil && app.ComputeStatus.State == apps.ComputeStateError {
			return retries.Halt(fmt.Errorf("app %s is in state %s: %s",
				name, app.ComputeStatus.State, app.ComputeStatus.Message))
		}
		return retries.Continues(fmt.Sprintf("app %s is still being deleted", name))
	})
}

func (a *resourceApp) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	importID, workspaceID, diags := tfschema.ResolveImportIdentity(ctx, req)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("name"), importID)...)
	resp.Diagnostics.Append(tfschema.SetImportWorkspaceID(ctx, &resp.State, workspaceID)...)
}

// The identity lets an app be imported through an account-level or
// unified-host provider by passing the workspace ID.
func (a *resourceApp) IdentitySchema(ctx context.Context, req resource.IdentitySchemaRequest, resp *resource.IdentitySchemaResponse) {
	resp.IdentitySchema = tfschema.WorkspaceResourceIdentitySchema()
}

var _ resource.ResourceWithConfigure = &resourceApp{}
var _ resource.ResourceWithImportState = &resourceApp{}
var _ resource.ResourceWithIdentity = &resourceApp{}
