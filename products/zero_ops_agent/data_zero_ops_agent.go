// Code generated from OpenAPI specs by Databricks SDK Generator. DO NOT EDIT.

package zero_ops_agent

import (
	"context"
	"reflect"

	"github.com/databricks/databricks-sdk-go/service/zeroops"
	"github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/autogen"
	pluginfwcontext "github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/context"
	"github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/converters"
	"github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/tfschema"
	"github.com/databricks/terraform-provider-databricks/internal/service/zeroops_tf"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
)

const dataSourceName = "zero_ops_agent"

var _ datasource.DataSourceWithConfigure = &ZeroOpsAgentDataSource{}

func DataSourceZeroOpsAgent() datasource.DataSource {
	return &ZeroOpsAgentDataSource{}
}

type ZeroOpsAgentDataSource struct {
	Client *autogen.DatabricksClient
}

// ProviderConfigData contains the fields to configure the provider.
type ProviderConfigData struct {
	WorkspaceID types.String `tfsdk:"workspace_id"`
}

// ApplySchemaCustomizations applies the schema customizations to the ProviderConfig type.
func (r ProviderConfigData) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["workspace_id"] = attrs["workspace_id"].SetOptional()
	attrs["workspace_id"] = attrs["workspace_id"].SetComputed()

	attrs["workspace_id"] = attrs["workspace_id"].(tfschema.StringAttributeBuilder).AddValidator(stringvalidator.LengthAtLeast(1))
	return attrs
}

// ProviderConfigDataWorkspaceIDPlanModifier is plan modifier for the workspace_id field.
// Resource requires replacement if the workspace_id changes from one non-empty value to another.
func ProviderConfigDataWorkspaceIDPlanModifier(ctx context.Context, req planmodifier.StringRequest, resp *stringplanmodifier.RequiresReplaceIfFuncResponse) {
	// Require replacement if workspace_id changes from one non-empty value to another
	oldValue := req.StateValue.ValueString()
	newValue := req.PlanValue.ValueString()

	if oldValue != "" && newValue != "" && oldValue != newValue {
		resp.RequiresReplace = true
	}
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in the extended
// ProviderConfigData struct. Container types (types.Map, types.List, types.Set) and
// object types (types.Object) do not carry the type information of their elements in the Go
// type system. This function provides a way to retrieve the type information of the elements in
// complex fields at runtime. The values of the map are the reflected types of the contained elements.
// They must be either primitive values from the plugin framework type system
// (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF SDK values.
func (r ProviderConfigData) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// ToObjectValue returns the object value for the resource, combining attributes from the
// embedded TFSDK model and contains additional fields.
//
// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ProviderConfigData
// only implements ToObjectValue() and Type().
func (r ProviderConfigData) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		r.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"workspace_id": r.WorkspaceID,
		},
	)
}

// Type returns the object type with attributes from both the embedded TFSDK model
// and contains additional fields.
func (r ProviderConfigData) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"workspace_id": types.StringType,
		},
	}
}

// ZeroOpsAgentData extends the main model with additional fields.
type ZeroOpsAgentData struct {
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
	UpdateTime         timetypes.RFC3339 `tfsdk:"update_time"`
	ProviderConfigData types.Object      `tfsdk:"provider_config"`
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in the extended
// ZeroOpsAgentData struct. Container types (types.Map, types.List, types.Set) and
// object types (types.Object) do not carry the type information of their elements in the Go
// type system. This function provides a way to retrieve the type information of the elements in
// complex fields at runtime. The values of the map are the reflected types of the contained elements.
// They must be either primitive values from the plugin framework type system
// (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF SDK values.
func (m ZeroOpsAgentData) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"automatic_maintenance": reflect.TypeFor[zeroops_tf.ZeroOpsAgentAutomaticMaintenance](),
		"run_as":                reflect.TypeFor[zeroops_tf.ExecutionIdentity](),
		"scope":                 reflect.TypeFor[zeroops_tf.ZeroOpsAgentScope](),
		"provider_config":       reflect.TypeFor[ProviderConfigData](),
	}
}

// ToObjectValue returns the object value for the resource, combining attributes from the
// embedded TFSDK model and contains additional fields.
//
// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ZeroOpsAgentData
// only implements ToObjectValue() and Type().
func (m ZeroOpsAgentData) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"automatic_maintenance":    m.AutomaticMaintenance,
			"create_time":              m.CreateTime,
			"custom_instructions_path": m.CustomInstructionsPath,
			"description":              m.Description,
			"display_name":             m.DisplayName,
			"name":                     m.Name,
			"pause_status":             m.PauseStatus,
			"run_as":                   m.RunAs,
			"scope":                    m.Scope,
			"update_time":              m.UpdateTime,

			"provider_config": m.ProviderConfigData,
		},
	)
}

// Type returns the object type with attributes from both the embedded TFSDK model
// and contains additional fields.
func (m ZeroOpsAgentData) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"automatic_maintenance":    zeroops_tf.ZeroOpsAgentAutomaticMaintenance{}.Type(ctx),
			"create_time":              timetypes.RFC3339{}.Type(ctx),
			"custom_instructions_path": types.StringType,
			"description":              types.StringType,
			"display_name":             types.StringType,
			"name":                     types.StringType,
			"pause_status":             types.StringType,
			"run_as":                   zeroops_tf.ExecutionIdentity{}.Type(ctx),
			"scope":                    zeroops_tf.ZeroOpsAgentScope{}.Type(ctx),
			"update_time":              timetypes.RFC3339{}.Type(ctx),

			"provider_config": ProviderConfigData{}.Type(ctx),
		},
	}
}

func (m ZeroOpsAgentData) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["automatic_maintenance"] = attrs["automatic_maintenance"].SetComputed()
	attrs["create_time"] = attrs["create_time"].SetComputed()
	attrs["custom_instructions_path"] = attrs["custom_instructions_path"].SetComputed()
	attrs["description"] = attrs["description"].SetComputed()
	attrs["display_name"] = attrs["display_name"].SetComputed()
	attrs["name"] = attrs["name"].SetRequired()
	attrs["pause_status"] = attrs["pause_status"].SetComputed()
	attrs["run_as"] = attrs["run_as"].SetComputed()
	attrs["scope"] = attrs["scope"].SetComputed()
	attrs["update_time"] = attrs["update_time"].SetComputed()

	attrs["provider_config"] = attrs["provider_config"].SetOptional()

	return attrs
}

func (r *ZeroOpsAgentDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = autogen.GetDatabricksProductionName(dataSourceName)
}

func (r *ZeroOpsAgentDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	attrs, blocks := tfschema.DataSourceStructToSchemaMap(ctx, ZeroOpsAgentData{}, nil)
	resp.Schema = schema.Schema{
		Description: "Terraform schema for Databricks ZeroOpsAgent",
		Attributes:  attrs,
		Blocks:      blocks,
	}
}

func (r *ZeroOpsAgentDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	r.Client = autogen.ConfigureDataSource(req, resp)
}

func (r *ZeroOpsAgentDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	ctx = pluginfwcontext.SetUserAgentInDataSourceContext(ctx, dataSourceName)

	var config ZeroOpsAgentData
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var readRequest zeroops.GetZeroOpsAgentRequest
	resp.Diagnostics.Append(converters.TfSdkToGoSdkStruct(ctx, config, &readRequest)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var namespace ProviderConfigData
	resp.Diagnostics.Append(config.ProviderConfigData.As(ctx, &namespace, basetypes.ObjectAsOptions{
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
		resp.Diagnostics.AddError("failed to get zero_ops_agent", err.Error())
		return
	}

	var newState ZeroOpsAgentData
	resp.Diagnostics.Append(converters.GoSdkToTfSdkStruct(ctx, response, &newState)...)
	if resp.Diagnostics.HasError() {
		return
	}
	// Preserve provider_config from config so state.Set has the correct type info
	newState.ProviderConfigData = config.ProviderConfigData

	resp.Diagnostics.Append(resp.State.Set(ctx, newState)...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(tfschema.PopulateProviderConfigInStateForDataSource(ctx, r.Client, config.ProviderConfigData, &resp.State)...)
}
