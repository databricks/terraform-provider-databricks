// Code generated from OpenAPI specs by Databricks SDK Generator. DO NOT EDIT.

package postgres_project

import (
	"context"
	"reflect"

	"github.com/databricks/databricks-sdk-go/service/postgres"
	"github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/autogen"
	pluginfwcontext "github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/context"
	"github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/converters"
	"github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/tfschema"
	"github.com/databricks/terraform-provider-databricks/internal/service/postgres_tf"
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

const dataSourceName = "postgres_project"

var _ datasource.DataSourceWithConfigure = &ProjectDataSource{}

func DataSourceProject() datasource.DataSource {
	return &ProjectDataSource{}
}

type ProjectDataSource struct {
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

// ProjectData extends the main model with additional fields.
type ProjectData struct {
	// A timestamp indicating when the project was created.
	CreateTime timetypes.RFC3339 `tfsdk:"create_time"`
	// A timestamp indicating when the project was soft-deleted. Empty if the
	// project is not deleted, otherwise set to a timestamp in the past.
	DeleteTime timetypes.RFC3339 `tfsdk:"delete_time"`
	// Configuration for the initial default branch created as part of project
	// creation. Allows overriding branch protection. These settings only apply
	// at creation time and do not affect resources created after project
	// creation.
	InitialBranchSpec types.Object `tfsdk:"initial_branch_spec"`
	// Configuration settings for the initial Read/Write endpoint created inside
	// the initial branch for a newly created project. If omitted, the initial
	// endpoint created will have default settings, without high availability
	// configured. This field does not apply to any endpoints created after
	// project creation. Use spec.default_endpoint_settings to configure default
	// settings for endpoints created after project creation.
	InitialEndpointSpec types.Object `tfsdk:"initial_endpoint_spec"`
	// Output only. The full resource path of the project. Format:
	// projects/{project_id}
	Name types.String `tfsdk:"name"`
	// The project ID chosen when the project was created. It is the final
	// segment of `name`.
	ProjectId types.String `tfsdk:"project_id"`
	// A timestamp indicating when the project is scheduled for permanent
	// deletion. Empty if the project is not deleted, otherwise set to a
	// timestamp in the future.
	PurgeTime timetypes.RFC3339 `tfsdk:"purge_time"`
	// The desired configuration of the project. The fields under `spec` are the
	// ones that can be changed after creation, except `pg_version`, which is
	// fixed when the project is created. See `status` for the configuration
	// that is currently in effect.
	//
	// Read the resource's current values from `status`, rather than `spec`.
	// `spec` tracks field ownership for infrastructure-as-code tools and may
	// omit unmanaged fields.
	Spec types.Object `tfsdk:"spec"`
	// The configuration and state of the project that are currently in effect,
	// as reported by the system.
	Status types.Object `tfsdk:"status"`
	// A system-generated UUID that identifies the project. Unlike `name`, it is
	// not derived from the user-chosen project ID.
	Uid types.String `tfsdk:"uid"`
	// A timestamp indicating when the project was last updated.
	UpdateTime         timetypes.RFC3339 `tfsdk:"update_time"`
	ProviderConfigData types.Object      `tfsdk:"provider_config"`
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in the extended
// ProjectData struct. Container types (types.Map, types.List, types.Set) and
// object types (types.Object) do not carry the type information of their elements in the Go
// type system. This function provides a way to retrieve the type information of the elements in
// complex fields at runtime. The values of the map are the reflected types of the contained elements.
// They must be either primitive values from the plugin framework type system
// (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF SDK values.
func (m ProjectData) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"initial_branch_spec":   reflect.TypeFor[postgres_tf.InitialBranchSpec](),
		"initial_endpoint_spec": reflect.TypeFor[postgres_tf.InitialEndpointSpec](),
		"spec":                  reflect.TypeFor[postgres_tf.ProjectSpec](),
		"status":                reflect.TypeFor[postgres_tf.ProjectStatus](),
		"provider_config":       reflect.TypeFor[ProviderConfigData](),
	}
}

// ToObjectValue returns the object value for the resource, combining attributes from the
// embedded TFSDK model and contains additional fields.
//
// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ProjectData
// only implements ToObjectValue() and Type().
func (m ProjectData) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"create_time":           m.CreateTime,
			"delete_time":           m.DeleteTime,
			"initial_branch_spec":   m.InitialBranchSpec,
			"initial_endpoint_spec": m.InitialEndpointSpec,
			"name":                  m.Name,
			"project_id":            m.ProjectId,
			"purge_time":            m.PurgeTime,
			"spec":                  m.Spec,
			"status":                m.Status,
			"uid":                   m.Uid,
			"update_time":           m.UpdateTime,

			"provider_config": m.ProviderConfigData,
		},
	)
}

// Type returns the object type with attributes from both the embedded TFSDK model
// and contains additional fields.
func (m ProjectData) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"create_time":           timetypes.RFC3339{}.Type(ctx),
			"delete_time":           timetypes.RFC3339{}.Type(ctx),
			"initial_branch_spec":   postgres_tf.InitialBranchSpec{}.Type(ctx),
			"initial_endpoint_spec": postgres_tf.InitialEndpointSpec{}.Type(ctx),
			"name":                  types.StringType,
			"project_id":            types.StringType,
			"purge_time":            timetypes.RFC3339{}.Type(ctx),
			"spec":                  postgres_tf.ProjectSpec{}.Type(ctx),
			"status":                postgres_tf.ProjectStatus{}.Type(ctx),
			"uid":                   types.StringType,
			"update_time":           timetypes.RFC3339{}.Type(ctx),

			"provider_config": ProviderConfigData{}.Type(ctx),
		},
	}
}

func (m ProjectData) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["create_time"] = attrs["create_time"].SetComputed()
	attrs["delete_time"] = attrs["delete_time"].SetComputed()
	attrs["initial_branch_spec"] = attrs["initial_branch_spec"].SetComputed()
	attrs["initial_endpoint_spec"] = attrs["initial_endpoint_spec"].SetComputed()
	attrs["name"] = attrs["name"].SetRequired()
	attrs["project_id"] = attrs["project_id"].SetComputed()
	attrs["purge_time"] = attrs["purge_time"].SetComputed()
	attrs["spec"] = attrs["spec"].SetComputed()
	attrs["status"] = attrs["status"].SetComputed()
	attrs["uid"] = attrs["uid"].SetComputed()
	attrs["update_time"] = attrs["update_time"].SetComputed()

	attrs["provider_config"] = attrs["provider_config"].SetOptional()

	return attrs
}

func (r *ProjectDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = autogen.GetDatabricksProductionName(dataSourceName)
}

func (r *ProjectDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	attrs, blocks := tfschema.DataSourceStructToSchemaMap(ctx, ProjectData{}, nil)
	resp.Schema = schema.Schema{
		Description: "Terraform schema for Databricks Project",
		Attributes:  attrs,
		Blocks:      blocks,
	}
}

func (r *ProjectDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	r.Client = autogen.ConfigureDataSource(req, resp)
}

func (r *ProjectDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	ctx = pluginfwcontext.SetUserAgentInDataSourceContext(ctx, dataSourceName)

	var config ProjectData
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var readRequest postgres.GetProjectRequest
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

	response, err := client.Postgres.GetProject(ctx, readRequest)
	if err != nil {
		resp.Diagnostics.AddError("failed to get postgres_project", err.Error())
		return
	}

	var newState ProjectData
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
