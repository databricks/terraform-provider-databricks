// Code generated from OpenAPI specs by Databricks SDK Generator. DO NOT EDIT.

package postgres_project

import (
	"context"
	"fmt"
	"reflect"
	"strings"

	"github.com/databricks/databricks-sdk-go/apierr"
	"github.com/databricks/databricks-sdk-go/common/types/fieldmask"
	"github.com/databricks/databricks-sdk-go/service/postgres"
	"github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/autogen"
	pluginfwcommon "github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/common"
	pluginfwcontext "github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/context"
	"github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/converters"
	"github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/declarative"
	"github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/tfschema"
	"github.com/databricks/terraform-provider-databricks/internal/service/postgres_tf"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/objectplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
)

const resourceName = "postgres_project"

var _ resource.ResourceWithConfigure = &ProjectResource{}
var _ resource.ResourceWithModifyPlan = &ProjectResource{}
var _ resource.ResourceWithIdentity = &ProjectResource{}

func ResourceProject() resource.Resource {
	return &ProjectResource{}
}

type ProjectResource struct {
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

// Project extends the main model with additional fields.
type Project struct {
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
	// If true, permanently deletes the project and all of its data immediately.
	// If false or unset, the project is soft-deleted: it stops accepting
	// connections and is retained for 7 days, during which it can be restored
	// with Undelete, and is then permanently deleted. Deleting an already
	// soft-deleted project with `purge` set to true removes it immediately. See
	// https://docs.databricks.com/aws/en/oltp/projects/manage-projects for
	// details.
	PurgeOnDelete types.Bool `tfsdk:"purge_on_delete"`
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
	UpdateTime     timetypes.RFC3339 `tfsdk:"update_time"`
	ProviderConfig types.Object      `tfsdk:"provider_config"`
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in the extended
// Project struct. Container types (types.Map, types.List, types.Set) and
// object types (types.Object) do not carry the type information of their elements in the Go
// type system. This function provides a way to retrieve the type information of the elements in
// complex fields at runtime. The values of the map are the reflected types of the contained elements.
// They must be either primitive values from the plugin framework type system
// (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF SDK values.
func (m Project) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"initial_branch_spec":   reflect.TypeFor[postgres_tf.InitialBranchSpec](),
		"initial_endpoint_spec": reflect.TypeFor[postgres_tf.InitialEndpointSpec](),
		"spec":                  reflect.TypeFor[postgres_tf.ProjectSpec](),
		"status":                reflect.TypeFor[postgres_tf.ProjectStatus](),
		"provider_config":       reflect.TypeFor[ProviderConfig](),
	}
}

// ToObjectValue returns the object value for the resource, combining attributes from the
// embedded TFSDK model and contains additional fields.
//
// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, Project
// only implements ToObjectValue() and Type().
func (m Project) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{"create_time": m.CreateTime,
			"delete_time":           m.DeleteTime,
			"initial_branch_spec":   m.InitialBranchSpec,
			"initial_endpoint_spec": m.InitialEndpointSpec,
			"name":                  m.Name,
			"project_id":            m.ProjectId,
			"purge_on_delete":       m.PurgeOnDelete,
			"purge_time":            m.PurgeTime,
			"spec":                  m.Spec,
			"status":                m.Status,
			"uid":                   m.Uid,
			"update_time":           m.UpdateTime,

			"provider_config": m.ProviderConfig,
		},
	)
}

// Type returns the object type with attributes from both the embedded TFSDK model
// and contains additional fields.
func (m Project) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{"create_time": timetypes.RFC3339{}.Type(ctx),
			"delete_time":           timetypes.RFC3339{}.Type(ctx),
			"initial_branch_spec":   postgres_tf.InitialBranchSpec{}.Type(ctx),
			"initial_endpoint_spec": postgres_tf.InitialEndpointSpec{}.Type(ctx),
			"name":                  types.StringType,
			"project_id":            types.StringType,
			"purge_on_delete":       types.BoolType,
			"purge_time":            timetypes.RFC3339{}.Type(ctx),
			"spec":                  postgres_tf.ProjectSpec{}.Type(ctx),
			"status":                postgres_tf.ProjectStatus{}.Type(ctx),
			"uid":                   types.StringType,
			"update_time":           timetypes.RFC3339{}.Type(ctx),

			"provider_config": ProviderConfig{}.Type(ctx),
		},
	}
}

// SyncFieldsDuringCreateOrUpdate copies values from the plan into the receiver,
// including both embedded model fields and additional fields. This method is called
// during create and update.
func (to *Project) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from Project) {
	if !from.InitialBranchSpec.IsUnknown() && !from.InitialBranchSpec.IsNull() {
		// InitialBranchSpec is an input only field and not returned by the service, so we keep the value from the prior state.
		to.InitialBranchSpec = from.InitialBranchSpec
	}
	if !from.InitialBranchSpec.IsNull() && !from.InitialBranchSpec.IsUnknown() {
		if toInitialBranchSpec, ok := to.GetInitialBranchSpec(ctx); ok {
			if fromInitialBranchSpec, ok := from.GetInitialBranchSpec(ctx); ok {
				// Recursively sync the fields of InitialBranchSpec
				toInitialBranchSpec.SyncFieldsDuringCreateOrUpdate(ctx, fromInitialBranchSpec)
				to.SetInitialBranchSpec(ctx, toInitialBranchSpec)
			}
		}
	}
	if !from.InitialEndpointSpec.IsUnknown() && !from.InitialEndpointSpec.IsNull() {
		// InitialEndpointSpec is an input only field and not returned by the service, so we keep the value from the prior state.
		to.InitialEndpointSpec = from.InitialEndpointSpec
	}
	if !from.InitialEndpointSpec.IsNull() && !from.InitialEndpointSpec.IsUnknown() {
		if toInitialEndpointSpec, ok := to.GetInitialEndpointSpec(ctx); ok {
			if fromInitialEndpointSpec, ok := from.GetInitialEndpointSpec(ctx); ok {
				// Recursively sync the fields of InitialEndpointSpec
				toInitialEndpointSpec.SyncFieldsDuringCreateOrUpdate(ctx, fromInitialEndpointSpec)
				to.SetInitialEndpointSpec(ctx, toInitialEndpointSpec)
			}
		}
	}
	if !from.PurgeOnDelete.IsUnknown() {
		to.PurgeOnDelete = from.PurgeOnDelete
	}
	if !from.Spec.IsNull() && !from.Spec.IsUnknown() {
		if toSpec, ok := to.GetSpec(ctx); ok {
			if fromSpec, ok := from.GetSpec(ctx); ok {
				// Recursively sync the fields of Spec
				toSpec.SyncFieldsDuringCreateOrUpdate(ctx, fromSpec)
				to.SetSpec(ctx, toSpec)
			}
		}
	}
	if !from.Status.IsNull() && !from.Status.IsUnknown() {
		if toStatus, ok := to.GetStatus(ctx); ok {
			if fromStatus, ok := from.GetStatus(ctx); ok {
				// Recursively sync the fields of Status
				toStatus.SyncFieldsDuringCreateOrUpdate(ctx, fromStatus)
				to.SetStatus(ctx, toStatus)
			}
		}
	}
	to.ProviderConfig = from.ProviderConfig

}

// SyncFieldsDuringRead copies values from the existing state into the receiver,
// including both embedded model fields and additional fields. This method is called
// during read.
func (to *Project) SyncFieldsDuringRead(ctx context.Context, from Project) {
	if !from.InitialBranchSpec.IsUnknown() && !from.InitialBranchSpec.IsNull() {
		// InitialBranchSpec is an input only field and not returned by the service, so we keep the value from the prior state.
		to.InitialBranchSpec = from.InitialBranchSpec
	}
	if !from.InitialBranchSpec.IsNull() && !from.InitialBranchSpec.IsUnknown() {
		if toInitialBranchSpec, ok := to.GetInitialBranchSpec(ctx); ok {
			if fromInitialBranchSpec, ok := from.GetInitialBranchSpec(ctx); ok {
				toInitialBranchSpec.SyncFieldsDuringRead(ctx, fromInitialBranchSpec)
				to.SetInitialBranchSpec(ctx, toInitialBranchSpec)
			}
		}
	}
	if !from.InitialEndpointSpec.IsUnknown() && !from.InitialEndpointSpec.IsNull() {
		// InitialEndpointSpec is an input only field and not returned by the service, so we keep the value from the prior state.
		to.InitialEndpointSpec = from.InitialEndpointSpec
	}
	if !from.InitialEndpointSpec.IsNull() && !from.InitialEndpointSpec.IsUnknown() {
		if toInitialEndpointSpec, ok := to.GetInitialEndpointSpec(ctx); ok {
			if fromInitialEndpointSpec, ok := from.GetInitialEndpointSpec(ctx); ok {
				toInitialEndpointSpec.SyncFieldsDuringRead(ctx, fromInitialEndpointSpec)
				to.SetInitialEndpointSpec(ctx, toInitialEndpointSpec)
			}
		}
	}
	if !from.PurgeOnDelete.IsUnknown() {
		to.PurgeOnDelete = from.PurgeOnDelete
	}
	if !from.Spec.IsNull() && !from.Spec.IsUnknown() {
		if toSpec, ok := to.GetSpec(ctx); ok {
			if fromSpec, ok := from.GetSpec(ctx); ok {
				toSpec.SyncFieldsDuringRead(ctx, fromSpec)
				to.SetSpec(ctx, toSpec)
			}
		}
	}
	if !from.Status.IsNull() && !from.Status.IsUnknown() {
		if toStatus, ok := to.GetStatus(ctx); ok {
			if fromStatus, ok := from.GetStatus(ctx); ok {
				toStatus.SyncFieldsDuringRead(ctx, fromStatus)
				to.SetStatus(ctx, toStatus)
			}
		}
	}
	to.ProviderConfig = from.ProviderConfig

}

func (m Project) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["create_time"] = attrs["create_time"].SetComputed()
	attrs["delete_time"] = attrs["delete_time"].SetComputed()
	attrs["initial_branch_spec"] = attrs["initial_branch_spec"].SetOptional()
	attrs["initial_branch_spec"] = attrs["initial_branch_spec"].SetComputed()
	attrs["initial_branch_spec"] = attrs["initial_branch_spec"].(tfschema.SingleNestedAttributeBuilder).AddPlanModifier(objectplanmodifier.UseStateForUnknown()).(tfschema.AttributeBuilder)
	attrs["initial_endpoint_spec"] = attrs["initial_endpoint_spec"].SetOptional()
	attrs["initial_endpoint_spec"] = attrs["initial_endpoint_spec"].SetComputed()
	attrs["initial_endpoint_spec"] = attrs["initial_endpoint_spec"].(tfschema.SingleNestedAttributeBuilder).AddPlanModifier(objectplanmodifier.UseStateForUnknown()).(tfschema.AttributeBuilder)
	attrs["name"] = attrs["name"].SetComputed()
	attrs["project_id"] = attrs["project_id"].SetRequired()
	attrs["project_id"] = attrs["project_id"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.UseStateForUnknown()).(tfschema.AttributeBuilder)
	attrs["project_id"] = attrs["project_id"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.RequiresReplaceIf(tfschema.RequiresReplaceIfKnownChange, "", "")).(tfschema.AttributeBuilder)
	attrs["purge_time"] = attrs["purge_time"].SetComputed()
	attrs["spec"] = attrs["spec"].SetOptional()
	attrs["status"] = attrs["status"].SetComputed()
	attrs["uid"] = attrs["uid"].SetComputed()
	attrs["update_time"] = attrs["update_time"].SetComputed()
	attrs["purge_on_delete"] = attrs["purge_on_delete"].SetOptional()

	attrs["name"] = attrs["name"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.UseStateForUnknown()).(tfschema.AttributeBuilder)
	attrs["provider_config"] = attrs["provider_config"].SetOptional()
	attrs["provider_config"] = attrs["provider_config"].SetComputed()
	attrs["provider_config"] = attrs["provider_config"].(tfschema.SingleNestedAttributeBuilder).AddPlanModifier(tfschema.ProviderConfigPlanModifier{})

	return attrs
}

// GetInitialBranchSpec returns the value of the InitialBranchSpec field in Project as
// a postgres_tf.InitialBranchSpec value.
// If the field is unknown or null, the boolean return value is false.
func (m *Project) GetInitialBranchSpec(ctx context.Context) (postgres_tf.InitialBranchSpec, bool) {
	var e postgres_tf.InitialBranchSpec
	if m.InitialBranchSpec.IsNull() || m.InitialBranchSpec.IsUnknown() {
		return e, false
	}
	var v postgres_tf.InitialBranchSpec
	d := m.InitialBranchSpec.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetInitialBranchSpec sets the value of the InitialBranchSpec field in Project.
func (m *Project) SetInitialBranchSpec(ctx context.Context, v postgres_tf.InitialBranchSpec) {
	vs := v.ToObjectValue(ctx)
	m.InitialBranchSpec = vs
}

// GetInitialEndpointSpec returns the value of the InitialEndpointSpec field in Project as
// a postgres_tf.InitialEndpointSpec value.
// If the field is unknown or null, the boolean return value is false.
func (m *Project) GetInitialEndpointSpec(ctx context.Context) (postgres_tf.InitialEndpointSpec, bool) {
	var e postgres_tf.InitialEndpointSpec
	if m.InitialEndpointSpec.IsNull() || m.InitialEndpointSpec.IsUnknown() {
		return e, false
	}
	var v postgres_tf.InitialEndpointSpec
	d := m.InitialEndpointSpec.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetInitialEndpointSpec sets the value of the InitialEndpointSpec field in Project.
func (m *Project) SetInitialEndpointSpec(ctx context.Context, v postgres_tf.InitialEndpointSpec) {
	vs := v.ToObjectValue(ctx)
	m.InitialEndpointSpec = vs
}

// GetSpec returns the value of the Spec field in Project as
// a postgres_tf.ProjectSpec value.
// If the field is unknown or null, the boolean return value is false.
func (m *Project) GetSpec(ctx context.Context) (postgres_tf.ProjectSpec, bool) {
	var e postgres_tf.ProjectSpec
	if m.Spec.IsNull() || m.Spec.IsUnknown() {
		return e, false
	}
	var v postgres_tf.ProjectSpec
	d := m.Spec.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetSpec sets the value of the Spec field in Project.
func (m *Project) SetSpec(ctx context.Context, v postgres_tf.ProjectSpec) {
	vs := v.ToObjectValue(ctx)
	m.Spec = vs
}

// GetStatus returns the value of the Status field in Project as
// a postgres_tf.ProjectStatus value.
// If the field is unknown or null, the boolean return value is false.
func (m *Project) GetStatus(ctx context.Context) (postgres_tf.ProjectStatus, bool) {
	var e postgres_tf.ProjectStatus
	if m.Status.IsNull() || m.Status.IsUnknown() {
		return e, false
	}
	var v postgres_tf.ProjectStatus
	d := m.Status.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetStatus sets the value of the Status field in Project.
func (m *Project) SetStatus(ctx context.Context, v postgres_tf.ProjectStatus) {
	vs := v.ToObjectValue(ctx)
	m.Status = vs
}

func (r *ProjectResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = autogen.GetDatabricksProductionName(resourceName)
	// The identity id holds the import ID fields, and some of those can change
	// in place. MutableIdentity turns off the framework check that the identity
	// never changes, see
	// https://developer.hashicorp.com/terraform/plugin/framework/resources/identity#mutable-identities
	resp.ResourceBehavior.MutableIdentity = true
}

func (r *ProjectResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	attrs, blocks := tfschema.ResourceStructToSchemaMap(ctx, Project{}, nil)
	resp.Schema = schema.Schema{
		Description: "Terraform schema for Databricks postgres_project",
		Attributes:  attrs,
		Blocks:      blocks,
	}
}

func (r *ProjectResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.Client = autogen.ConfigureResource(req, resp)
}

func (r *ProjectResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	// Skip entirely on destroy (no plan state).
	if req.Plan.Raw.IsNull() {
		return
	}
	if r.Client == nil {
		return
	}
	tfschema.WorkspaceDriftDetection(ctx, r.Client, req, resp)
}

func (r *ProjectResource) IdentitySchema(ctx context.Context, req resource.IdentitySchemaRequest, resp *resource.IdentitySchemaResponse) {
	resp.IdentitySchema = tfschema.WorkspaceResourceIdentitySchema()
}

// setIdentity sets the identity id from the import ID fields in state, in the
// import ID format.
func (r *ProjectResource) setIdentity(ctx context.Context, state tfsdk.State, identity *tfsdk.ResourceIdentity) diag.Diagnostics {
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

func (r *ProjectResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	ctx = pluginfwcontext.SetUserAgentInResourceContext(ctx, resourceName)

	var plan Project
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var project postgres.Project

	resp.Diagnostics.Append(converters.TfSdkToGoSdkStruct(ctx, plan, &project)...)
	if resp.Diagnostics.HasError() {
		return
	}

	createRequest := postgres.CreateProjectRequest{
		Project:   project,
		ProjectId: plan.ProjectId.ValueString(),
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

	response, err := client.Postgres.CreateProject(ctx, createRequest)
	if err != nil {
		resp.Diagnostics.AddError("failed to create postgres_project", err.Error())
		return
	}

	var newState Project

	waitResponse, err := response.Wait(ctx)
	if err != nil {
		resp.Diagnostics.AddError("error waiting for postgres_project to be ready", err.Error())
		return
	}

	resp.Diagnostics.Append(converters.GoSdkToTfSdkStruct(ctx, waitResponse, &newState)...)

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

func (r *ProjectResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	ctx = pluginfwcontext.SetUserAgentInResourceContext(ctx, resourceName)

	var existingState Project
	resp.Diagnostics.Append(req.State.Get(ctx, &existingState)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var readRequest postgres.GetProjectRequest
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
	response, err := client.Postgres.GetProject(ctx, readRequest)
	if err != nil {
		if apierr.IsMissing(err) {
			// Terraform requires an identity even when the resource is gone, and
			// state written before identity support has none.
			resp.Diagnostics.Append(r.setIdentity(ctx, req.State, resp.Identity)...)
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("failed to get postgres_project", err.Error())
		return
	}

	var newState Project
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

func (r *ProjectResource) update(ctx context.Context, plan Project, diags *diag.Diagnostics, state *tfsdk.State) {
	var project postgres.Project

	diags.Append(converters.TfSdkToGoSdkStruct(ctx, plan, &project)...)
	if diags.HasError() {
		return
	}

	updateRequest := postgres.UpdateProjectRequest{
		Project:    project,
		Name:       plan.Name.ValueString(),
		UpdateMask: *fieldmask.New(strings.Split("initial_branch_spec,initial_endpoint_spec,spec", ",")),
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
	response, err := client.Postgres.UpdateProject(ctx, updateRequest)
	if err != nil {
		diags.AddError("failed to update postgres_project", err.Error())
		return
	}

	var newState Project

	waitResponse, err := response.Wait(ctx)
	if err != nil {
		diags.AddError("error waiting for postgres_project update", err.Error())
		return
	}

	diags.Append(converters.GoSdkToTfSdkStruct(ctx, waitResponse, &newState)...)

	if diags.HasError() {
		return
	}

	newState.SyncFieldsDuringCreateOrUpdate(ctx, plan)
	diags.Append(state.Set(ctx, newState)...)
}

func (r *ProjectResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	ctx = pluginfwcontext.SetUserAgentInResourceContext(ctx, resourceName)

	var plan Project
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

func (r *ProjectResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	ctx = pluginfwcontext.SetUserAgentInResourceContext(ctx, resourceName)

	var state Project
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var deleteRequest postgres.DeleteProjectRequest
	resp.Diagnostics.Append(converters.TfSdkToGoSdkStruct(ctx, state, &deleteRequest)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if !state.PurgeOnDelete.IsNull() && !state.PurgeOnDelete.IsUnknown() {
		deleteRequest.Purge = state.PurgeOnDelete.ValueBool()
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

	response, err := client.Postgres.DeleteProject(ctx, deleteRequest)
	if !declarative.IsDeleteError(err) {
		err = nil
	}
	if err != nil {
		resp.Diagnostics.AddError("failed to delete postgres_project", err.Error())
		return
	}
	if response == nil {
		// MANAGED_BY_PARENT suppressed the initial Delete: skip Wait
		// to avoid a nil-deref on response.Wait(ctx).
		return
	}

	err = response.Wait(ctx)
	if !declarative.IsDeleteError(err) {
		err = nil
	}
	if err != nil && !apierr.IsMissing(err) {
		resp.Diagnostics.AddError("error waiting for postgres_project delete", err.Error())
		return
	}

}

var _ resource.ResourceWithImportState = &ProjectResource{}

func (r *ProjectResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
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
