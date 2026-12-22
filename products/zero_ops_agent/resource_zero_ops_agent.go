// Code generated from OpenAPI specs by Databricks SDK Generator. DO NOT EDIT.

package zero_ops_agent

import (
	"context"
	"fmt"
	"reflect"
	"strings"

	"github.com/databricks/databricks-sdk-go/apierr"
	"github.com/databricks/databricks-sdk-go/common/types/fieldmask"
	"github.com/databricks/databricks-sdk-go/service/zeroops"
	"github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/autogen"
	pluginfwcommon "github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/common"
	pluginfwcontext "github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/context"
	"github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/converters"
	"github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/declarative"
	"github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/tfschema"
	"github.com/databricks/terraform-provider-databricks/internal/service/zeroops_tf"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
)

const resourceName = "zero_ops_agent"

var _ resource.ResourceWithConfigure = &ZeroOpsAgentResource{}
var _ resource.ResourceWithModifyPlan = &ZeroOpsAgentResource{}
var _ resource.ResourceWithIdentity = &ZeroOpsAgentResource{}

func ResourceZeroOpsAgent() resource.Resource {
	return &ZeroOpsAgentResource{}
}

type ZeroOpsAgentResource struct {
	Client *autogen.DatabricksClient
}

// ProviderConfig contains the fields to configure the provider.
type ProviderConfig struct {
	WorkspaceID types.String `tfsdk:"workspace_id"`
}

// ApplySchemaCustomizations applies the schema customizations to the ProviderConfig type.
func (r ProviderConfig) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["workspace_id"] = attrs["workspace_id"].SetOptional()
	attrs["workspace_id"] = attrs["workspace_id"].SetComputed()
	attrs["workspace_id"] = attrs["workspace_id"].(tfschema.StringAttributeBuilder).AddPlanModifier(
		stringplanmodifier.RequiresReplaceIf(ProviderConfigWorkspaceIDPlanModifier, "", ""))
	attrs["workspace_id"] = attrs["workspace_id"].(tfschema.StringAttributeBuilder).AddValidator(stringvalidator.LengthAtLeast(1))
	return attrs
}

// ProviderConfigWorkspaceIDPlanModifier is plan modifier for the workspace_id field.
// Resource requires replacement if the workspace_id changes from one non-empty value to another.
func ProviderConfigWorkspaceIDPlanModifier(ctx context.Context, req planmodifier.StringRequest, resp *stringplanmodifier.RequiresReplaceIfFuncResponse) {
	// Require replacement if workspace_id changes from one non-empty value to another
	oldValue := req.StateValue.ValueString()
	newValue := req.PlanValue.ValueString()

	if oldValue != "" && newValue != "" && oldValue != newValue {
		resp.RequiresReplace = true
	}
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in the extended
// ProviderConfig struct. Container types (types.Map, types.List, types.Set) and
// object types (types.Object) do not carry the type information of their elements in the Go
// type system. This function provides a way to retrieve the type information of the elements in
// complex fields at runtime. The values of the map are the reflected types of the contained elements.
// They must be either primitive values from the plugin framework type system
// (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF SDK values.
func (r ProviderConfig) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// ToObjectValue returns the object value for the resource, combining attributes from the
// embedded TFSDK model and contains additional fields.
//
// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ProviderConfig
// only implements ToObjectValue() and Type().
func (r ProviderConfig) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		r.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"workspace_id": r.WorkspaceID,
		},
	)
}

// Type returns the object type with attributes from both the embedded TFSDK model
// and contains additional fields.
func (r ProviderConfig) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"workspace_id": types.StringType,
		},
	}
}

// ZeroOpsAgent extends the main model with additional fields.
type ZeroOpsAgent struct {
	// Configures automatic maintenance. This field must be explicitly set.
	//
	// Automatic maintenance is coming soon. `BASIC_RETRY_ONLY` will not trigger
	// retries yet.
	AutomaticMaintenance types.Object `tfsdk:"automatic_maintenance"`
	// Time the agent was created, in UTC.
	CreateTime timetypes.RFC3339 `tfsdk:"create_time"`
	// Path to a workspace file containing custom instructions for the agent.
	//
	// Custom instructions may contain guidance for the agent, such as "Treat
	// failures in development jobs as low priority."
	//
	// Paths must start with `/Workspace/`, for example,
	// `/Workspace/Shared/zero_ops`. Backslashes and `.` or `..` path segments
	// are not supported.
	CustomInstructionsPath types.String `tfsdk:"custom_instructions_path"`
	// User-provided description of the agent, at most 1,024 Unicode characters.
	// May be empty.
	Description types.String `tfsdk:"description"`
	// User-provided display name for the agent, between 1 and 63 Unicode
	// characters. Must not be blank. Does not need to be unique. May be unset
	// on existing agents.
	DisplayName types.String `tfsdk:"display_name"`
	// The agent's immutable resource name, in the format
	// `agents/{zero_ops_agent_id}`. Ignored when creating an agent; identifies
	// the agent when updating it.
	Name types.String `tfsdk:"name"`
	// Controls whether the agent investigates new issues. When unspecified, the
	// behavior defaults to `UNPAUSED`. If the agent was previously unpaused,
	// pausing it does not automatically disable data quality monitoring for
	// referenced schemas.
	PauseStatus types.String `tfsdk:"pause_status"`
	// The identity used to investigate issues. Create requests and update
	// requests that change this field must set it to the caller or to a service
	// principal for which the caller has the `CAN_USE` permission. Update
	// requests that resend the unchanged identity don't require this
	// permission.
	//
	// The agent can monitor assets and query data only if the `run_as` identity
	// can access them.
	RunAs types.Object `tfsdk:"run_as"`
	// Rules defining which assets the agent monitors. If the scope is omitted
	// or its inclusion list is empty, the agent does not monitor any assets.
	// When determining the scope, all "include" rules are applied first, and
	// then all "exclude" rules are applied afterwards.
	Scope types.Object `tfsdk:"scope"`
	// Time the agent configuration last changed, in UTC.
	UpdateTime timetypes.RFC3339 `tfsdk:"update_time"`
	// Optional client-chosen ID: 1-63 lowercase ASCII letters, digits, or
	// hyphens; for example, `daily-monitor` produces `agents/daily-monitor`. If
	// you omit the ID, the server generates one. If the ID is already in use,
	// the API returns either `ALREADY_EXISTS` or `RESOURCE_ALREADY_EXISTS`.
	ZeroOpsAgentId types.String `tfsdk:"zero_ops_agent_id"`
	ProviderConfig types.Object `tfsdk:"provider_config"`
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in the extended
// ZeroOpsAgent struct. Container types (types.Map, types.List, types.Set) and
// object types (types.Object) do not carry the type information of their elements in the Go
// type system. This function provides a way to retrieve the type information of the elements in
// complex fields at runtime. The values of the map are the reflected types of the contained elements.
// They must be either primitive values from the plugin framework type system
// (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF SDK values.
func (m ZeroOpsAgent) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"automatic_maintenance": reflect.TypeFor[zeroops_tf.ZeroOpsAgentAutomaticMaintenance](),
		"run_as":                reflect.TypeFor[zeroops_tf.ExecutionIdentity](),
		"scope":                 reflect.TypeFor[zeroops_tf.ZeroOpsAgentScope](),
		"provider_config":       reflect.TypeFor[ProviderConfig](),
	}
}

// ToObjectValue returns the object value for the resource, combining attributes from the
// embedded TFSDK model and contains additional fields.
//
// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ZeroOpsAgent
// only implements ToObjectValue() and Type().
func (m ZeroOpsAgent) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{"automatic_maintenance": m.AutomaticMaintenance,
			"create_time":              m.CreateTime,
			"custom_instructions_path": m.CustomInstructionsPath,
			"description":              m.Description,
			"display_name":             m.DisplayName,
			"name":                     m.Name,
			"pause_status":             m.PauseStatus,
			"run_as":                   m.RunAs,
			"scope":                    m.Scope,
			"update_time":              m.UpdateTime,
			"zero_ops_agent_id":        m.ZeroOpsAgentId,

			"provider_config": m.ProviderConfig,
		},
	)
}

// Type returns the object type with attributes from both the embedded TFSDK model
// and contains additional fields.
func (m ZeroOpsAgent) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{"automatic_maintenance": zeroops_tf.ZeroOpsAgentAutomaticMaintenance{}.Type(ctx),
			"create_time":              timetypes.RFC3339{}.Type(ctx),
			"custom_instructions_path": types.StringType,
			"description":              types.StringType,
			"display_name":             types.StringType,
			"name":                     types.StringType,
			"pause_status":             types.StringType,
			"run_as":                   zeroops_tf.ExecutionIdentity{}.Type(ctx),
			"scope":                    zeroops_tf.ZeroOpsAgentScope{}.Type(ctx),
			"update_time":              timetypes.RFC3339{}.Type(ctx),
			"zero_ops_agent_id":        types.StringType,

			"provider_config": ProviderConfig{}.Type(ctx),
		},
	}
}

// SyncFieldsDuringCreateOrUpdate copies values from the plan into the receiver,
// including both embedded model fields and additional fields. This method is called
// during create and update.
func (to *ZeroOpsAgent) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ZeroOpsAgent) {
	if !from.AutomaticMaintenance.IsNull() && !from.AutomaticMaintenance.IsUnknown() {
		if toAutomaticMaintenance, ok := to.GetAutomaticMaintenance(ctx); ok {
			if fromAutomaticMaintenance, ok := from.GetAutomaticMaintenance(ctx); ok {
				// Recursively sync the fields of AutomaticMaintenance
				toAutomaticMaintenance.SyncFieldsDuringCreateOrUpdate(ctx, fromAutomaticMaintenance)
				to.SetAutomaticMaintenance(ctx, toAutomaticMaintenance)
			}
		}
	}
	if !from.RunAs.IsNull() && !from.RunAs.IsUnknown() {
		if toRunAs, ok := to.GetRunAs(ctx); ok {
			if fromRunAs, ok := from.GetRunAs(ctx); ok {
				// Recursively sync the fields of RunAs
				toRunAs.SyncFieldsDuringCreateOrUpdate(ctx, fromRunAs)
				to.SetRunAs(ctx, toRunAs)
			}
		}
	}
	if !from.Scope.IsNull() && !from.Scope.IsUnknown() {
		if toScope, ok := to.GetScope(ctx); ok {
			if fromScope, ok := from.GetScope(ctx); ok {
				// Recursively sync the fields of Scope
				toScope.SyncFieldsDuringCreateOrUpdate(ctx, fromScope)
				to.SetScope(ctx, toScope)
			}
		}
	}
	if !from.ZeroOpsAgentId.IsUnknown() {
		to.ZeroOpsAgentId = from.ZeroOpsAgentId
	}
	to.ProviderConfig = from.ProviderConfig

}

// SyncFieldsDuringRead copies values from the existing state into the receiver,
// including both embedded model fields and additional fields. This method is called
// during read.
func (to *ZeroOpsAgent) SyncFieldsDuringRead(ctx context.Context, from ZeroOpsAgent) {
	if !from.AutomaticMaintenance.IsNull() && !from.AutomaticMaintenance.IsUnknown() {
		if toAutomaticMaintenance, ok := to.GetAutomaticMaintenance(ctx); ok {
			if fromAutomaticMaintenance, ok := from.GetAutomaticMaintenance(ctx); ok {
				toAutomaticMaintenance.SyncFieldsDuringRead(ctx, fromAutomaticMaintenance)
				to.SetAutomaticMaintenance(ctx, toAutomaticMaintenance)
			}
		}
	}
	if !from.RunAs.IsNull() && !from.RunAs.IsUnknown() {
		if toRunAs, ok := to.GetRunAs(ctx); ok {
			if fromRunAs, ok := from.GetRunAs(ctx); ok {
				toRunAs.SyncFieldsDuringRead(ctx, fromRunAs)
				to.SetRunAs(ctx, toRunAs)
			}
		}
	}
	if !from.Scope.IsNull() && !from.Scope.IsUnknown() {
		if toScope, ok := to.GetScope(ctx); ok {
			if fromScope, ok := from.GetScope(ctx); ok {
				toScope.SyncFieldsDuringRead(ctx, fromScope)
				to.SetScope(ctx, toScope)
			}
		}
	}
	if !from.ZeroOpsAgentId.IsUnknown() {
		to.ZeroOpsAgentId = from.ZeroOpsAgentId
	}
	to.ProviderConfig = from.ProviderConfig

}

func (m ZeroOpsAgent) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["automatic_maintenance"] = attrs["automatic_maintenance"].SetOptional()
	attrs["create_time"] = attrs["create_time"].SetComputed()
	attrs["custom_instructions_path"] = attrs["custom_instructions_path"].SetOptional()
	attrs["description"] = attrs["description"].SetOptional()
	attrs["display_name"] = attrs["display_name"].SetRequired()
	attrs["name"] = attrs["name"].SetComputed()
	attrs["pause_status"] = attrs["pause_status"].SetOptional()
	attrs["run_as"] = attrs["run_as"].SetOptional()
	attrs["scope"] = attrs["scope"].SetOptional()
	attrs["update_time"] = attrs["update_time"].SetComputed()
	attrs["zero_ops_agent_id"] = attrs["zero_ops_agent_id"].SetComputed()
	attrs["zero_ops_agent_id"] = attrs["zero_ops_agent_id"].SetOptional()
	attrs["zero_ops_agent_id"] = attrs["zero_ops_agent_id"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.UseStateForUnknown()).(tfschema.AttributeBuilder)
	attrs["zero_ops_agent_id"] = attrs["zero_ops_agent_id"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.RequiresReplaceIf(tfschema.RequiresReplaceIfKnownChange, "", "")).(tfschema.AttributeBuilder)

	attrs["name"] = attrs["name"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.UseStateForUnknown()).(tfschema.AttributeBuilder)
	attrs["provider_config"] = attrs["provider_config"].SetOptional()
	attrs["provider_config"] = attrs["provider_config"].SetComputed()
	attrs["provider_config"] = attrs["provider_config"].(tfschema.SingleNestedAttributeBuilder).AddPlanModifier(tfschema.ProviderConfigPlanModifier{})

	return attrs
}

// GetAutomaticMaintenance returns the value of the AutomaticMaintenance field in ZeroOpsAgent as
// a zeroops_tf.ZeroOpsAgentAutomaticMaintenance value.
// If the field is unknown or null, the boolean return value is false.
func (m *ZeroOpsAgent) GetAutomaticMaintenance(ctx context.Context) (zeroops_tf.ZeroOpsAgentAutomaticMaintenance, bool) {
	var e zeroops_tf.ZeroOpsAgentAutomaticMaintenance
	if m.AutomaticMaintenance.IsNull() || m.AutomaticMaintenance.IsUnknown() {
		return e, false
	}
	var v zeroops_tf.ZeroOpsAgentAutomaticMaintenance
	d := m.AutomaticMaintenance.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetAutomaticMaintenance sets the value of the AutomaticMaintenance field in ZeroOpsAgent.
func (m *ZeroOpsAgent) SetAutomaticMaintenance(ctx context.Context, v zeroops_tf.ZeroOpsAgentAutomaticMaintenance) {
	vs := v.ToObjectValue(ctx)
	m.AutomaticMaintenance = vs
}

// GetRunAs returns the value of the RunAs field in ZeroOpsAgent as
// a zeroops_tf.ExecutionIdentity value.
// If the field is unknown or null, the boolean return value is false.
func (m *ZeroOpsAgent) GetRunAs(ctx context.Context) (zeroops_tf.ExecutionIdentity, bool) {
	var e zeroops_tf.ExecutionIdentity
	if m.RunAs.IsNull() || m.RunAs.IsUnknown() {
		return e, false
	}
	var v zeroops_tf.ExecutionIdentity
	d := m.RunAs.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetRunAs sets the value of the RunAs field in ZeroOpsAgent.
func (m *ZeroOpsAgent) SetRunAs(ctx context.Context, v zeroops_tf.ExecutionIdentity) {
	vs := v.ToObjectValue(ctx)
	m.RunAs = vs
}

// GetScope returns the value of the Scope field in ZeroOpsAgent as
// a zeroops_tf.ZeroOpsAgentScope value.
// If the field is unknown or null, the boolean return value is false.
func (m *ZeroOpsAgent) GetScope(ctx context.Context) (zeroops_tf.ZeroOpsAgentScope, bool) {
	var e zeroops_tf.ZeroOpsAgentScope
	if m.Scope.IsNull() || m.Scope.IsUnknown() {
		return e, false
	}
	var v zeroops_tf.ZeroOpsAgentScope
	d := m.Scope.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetScope sets the value of the Scope field in ZeroOpsAgent.
func (m *ZeroOpsAgent) SetScope(ctx context.Context, v zeroops_tf.ZeroOpsAgentScope) {
	vs := v.ToObjectValue(ctx)
	m.Scope = vs
}

func (r *ZeroOpsAgentResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = autogen.GetDatabricksProductionName(resourceName)
	// The identity id holds the import ID fields, and some of those can change
	// in place. MutableIdentity turns off the framework check that the identity
	// never changes, see
	// https://developer.hashicorp.com/terraform/plugin/framework/resources/identity#mutable-identities
	resp.ResourceBehavior.MutableIdentity = true
}

func (r *ZeroOpsAgentResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	attrs, blocks := tfschema.ResourceStructToSchemaMap(ctx, ZeroOpsAgent{}, nil)
	resp.Schema = schema.Schema{
		Description: "Terraform schema for Databricks zero_ops_agent",
		Attributes:  attrs,
		Blocks:      blocks,
	}
}

func (r *ZeroOpsAgentResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.Client = autogen.ConfigureResource(req, resp)
}

func (r *ZeroOpsAgentResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	// Skip entirely on destroy (no plan state).
	if req.Plan.Raw.IsNull() {
		return
	}
	if r.Client == nil {
		return
	}
	tfschema.WorkspaceDriftDetection(ctx, r.Client, req, resp)
}

func (r *ZeroOpsAgentResource) IdentitySchema(ctx context.Context, req resource.IdentitySchemaRequest, resp *resource.IdentitySchemaResponse) {
	resp.IdentitySchema = tfschema.WorkspaceResourceIdentitySchema()
}

// setIdentity sets the identity id from the import ID fields in state, in the
// import ID format.
func (r *ZeroOpsAgentResource) setIdentity(ctx context.Context, state tfsdk.State, identity *tfsdk.ResourceIdentity) diag.Diagnostics {
	var diags diag.Diagnostics
	var importIDParts []string

	var name types.String
	diags.Append(state.GetAttribute(ctx, path.Root("name"), &name)...)
	importIDParts = append(importIDParts, name.ValueString())

	if diags.HasError() {
		return diags
	}
	diags.Append(tfschema.SetResourceIdentity(ctx, identity, strings.Join(importIDParts, ","))...)
	return diags
}

func (r *ZeroOpsAgentResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	ctx = pluginfwcontext.SetUserAgentInResourceContext(ctx, resourceName)

	var plan ZeroOpsAgent
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var zero_ops_agent zeroops.ZeroOpsAgent

	resp.Diagnostics.Append(converters.TfSdkToGoSdkStruct(ctx, plan, &zero_ops_agent)...)
	if resp.Diagnostics.HasError() {
		return
	}

	createRequest := zeroops.CreateZeroOpsAgentRequest{
		ZeroOpsAgent:   zero_ops_agent,
		ZeroOpsAgentId: plan.ZeroOpsAgentId.ValueString(),
	}

	var namespace ProviderConfig
	resp.Diagnostics.Append(plan.ProviderConfig.As(ctx, &namespace, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})...)
	if resp.Diagnostics.HasError() {
		return
	}
	client, clientDiags := r.Client.GetWorkspaceClientForUnifiedProviderWithDiagnostics(ctx, namespace.WorkspaceID.ValueString())

	resp.Diagnostics.Append(clientDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	response, err := client.ZeroOps.CreateZeroOpsAgent(ctx, createRequest)
	if err != nil {
		resp.Diagnostics.AddError("failed to create zero_ops_agent", err.Error())
		return
	}

	var newState ZeroOpsAgent

	resp.Diagnostics.Append(converters.GoSdkToTfSdkStruct(ctx, response, &newState)...)

	if resp.Diagnostics.HasError() {
		return
	}

	newState.SyncFieldsDuringCreateOrUpdate(ctx, plan)

	resp.Diagnostics.Append(resp.State.Set(ctx, newState)...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(tfschema.PopulateProviderConfigInState(ctx, r.Client, plan.ProviderConfig, &resp.State)...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(r.setIdentity(ctx, resp.State, resp.Identity)...)
	if !resp.Diagnostics.HasError() {
		resp.Diagnostics.Append(resp.Private.SetKey(ctx, tfschema.CreationInputsAppliedKey, []byte("true"))...)
	}
}

func (r *ZeroOpsAgentResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	ctx = pluginfwcontext.SetUserAgentInResourceContext(ctx, resourceName)

	var existingState ZeroOpsAgent
	resp.Diagnostics.Append(req.State.Get(ctx, &existingState)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var readRequest zeroops.GetZeroOpsAgentRequest
	resp.Diagnostics.Append(converters.TfSdkToGoSdkStruct(ctx, existingState, &readRequest)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var namespace ProviderConfig
	resp.Diagnostics.Append(existingState.ProviderConfig.As(ctx, &namespace, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})...)
	if resp.Diagnostics.HasError() {
		return
	}
	client, clientDiags := r.Client.GetWorkspaceClientForUnifiedProviderWithDiagnostics(ctx, namespace.WorkspaceID.ValueString())

	resp.Diagnostics.Append(clientDiags...)
	if resp.Diagnostics.HasError() {
		return
	}
	response, err := client.ZeroOps.GetZeroOpsAgent(ctx, readRequest)
	if err != nil {
		if apierr.IsMissing(err) {
			// Terraform requires an identity even when the resource is gone, and
			// state written before identity support has none.
			resp.Diagnostics.Append(r.setIdentity(ctx, req.State, resp.Identity)...)
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("failed to get zero_ops_agent", err.Error())
		return
	}

	var newState ZeroOpsAgent
	resp.Diagnostics.Append(converters.GoSdkToTfSdkStruct(ctx, response, &newState)...)
	if resp.Diagnostics.HasError() {
		return
	}

	newState.SyncFieldsDuringRead(ctx, existingState)

	resp.Diagnostics.Append(resp.State.Set(ctx, newState)...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(tfschema.PopulateProviderConfigInState(ctx, r.Client, existingState.ProviderConfig, &resp.State)...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(r.setIdentity(ctx, resp.State, resp.Identity)...)
}

func (r *ZeroOpsAgentResource) update(ctx context.Context, plan ZeroOpsAgent, diags *diag.Diagnostics, state *tfsdk.State) {
	var zero_ops_agent zeroops.ZeroOpsAgent

	diags.Append(converters.TfSdkToGoSdkStruct(ctx, plan, &zero_ops_agent)...)
	if diags.HasError() {
		return
	}

	updateRequest := zeroops.UpdateZeroOpsAgentRequest{
		ZeroOpsAgent: zero_ops_agent,
		Name:         plan.Name.ValueString(),
		UpdateMask:   *fieldmask.New(strings.Split("automatic_maintenance,custom_instructions_path,description,display_name,pause_status,run_as,scope", ",")),
	}

	var namespace ProviderConfig
	diags.Append(plan.ProviderConfig.As(ctx, &namespace, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})...)
	if diags.HasError() {
		return
	}
	client, clientDiags := r.Client.GetWorkspaceClientForUnifiedProviderWithDiagnostics(ctx, namespace.WorkspaceID.ValueString())

	diags.Append(clientDiags...)
	if diags.HasError() {
		return
	}
	response, err := client.ZeroOps.UpdateZeroOpsAgent(ctx, updateRequest)
	if err != nil {
		diags.AddError("failed to update zero_ops_agent", err.Error())
		return
	}

	var newState ZeroOpsAgent

	diags.Append(converters.GoSdkToTfSdkStruct(ctx, response, &newState)...)

	if diags.HasError() {
		return
	}

	newState.SyncFieldsDuringCreateOrUpdate(ctx, plan)
	diags.Append(state.Set(ctx, newState)...)
}

func (r *ZeroOpsAgentResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	ctx = pluginfwcontext.SetUserAgentInResourceContext(ctx, resourceName)

	var plan ZeroOpsAgent
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	r.update(ctx, plan, &resp.Diagnostics, &resp.State)
	if resp.Diagnostics.HasError() {
		return
	}
	// State written before identity support has no identity, and Terraform
	// rejects an update that returns none.
	resp.Diagnostics.Append(r.setIdentity(ctx, resp.State, resp.Identity)...)
	if !resp.Diagnostics.HasError() {
		resp.Diagnostics.Append(resp.Private.SetKey(ctx, tfschema.CreationInputsAppliedKey, []byte("true"))...)
	}
}

func (r *ZeroOpsAgentResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	ctx = pluginfwcontext.SetUserAgentInResourceContext(ctx, resourceName)

	var state ZeroOpsAgent
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var deleteRequest zeroops.DeleteZeroOpsAgentRequest
	resp.Diagnostics.Append(converters.TfSdkToGoSdkStruct(ctx, state, &deleteRequest)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var namespace ProviderConfig
	resp.Diagnostics.Append(state.ProviderConfig.As(ctx, &namespace, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})...)
	if resp.Diagnostics.HasError() {
		return
	}
	client, clientDiags := r.Client.GetWorkspaceClientForUnifiedProviderWithDiagnostics(ctx, namespace.WorkspaceID.ValueString())

	resp.Diagnostics.Append(clientDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	err := client.ZeroOps.DeleteZeroOpsAgent(ctx, deleteRequest)
	if !declarative.IsDeleteError(err) {
		err = nil
	}
	if err != nil && !apierr.IsMissing(err) {
		resp.Diagnostics.AddError("failed to delete zero_ops_agent", err.Error())
		return
	}

}

var _ resource.ResourceWithImportState = &ZeroOpsAgentResource{}

func (r *ZeroOpsAgentResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	importID, workspaceID, identityDiags := tfschema.ResolveImportIdentity(ctx, req)
	resp.Diagnostics.Append(identityDiags...)
	if resp.Diagnostics.HasError() {
		return
	}
	parts := strings.Split(importID, ",")

	if len(parts) != 1 || parts[0] == "" {
		resp.Diagnostics.AddError(
			"Unexpected Import Identifier",
			fmt.Sprintf(
				"Expected import identifier with format: name. Got: %q",
				importID,
			),
		)
		return
	}

	name := parts[0]
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("name"), name)...)

	resp.Diagnostics.Append(tfschema.SetImportWorkspaceID(ctx, &resp.State, workspaceID)...)
}
