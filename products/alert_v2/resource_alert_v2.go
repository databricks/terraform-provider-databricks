// Code generated from OpenAPI specs by Databricks SDK Generator. DO NOT EDIT.

package alert_v2

import (
	"context"
	"fmt"
	"reflect"
	"strings"

	"github.com/databricks/databricks-sdk-go/apierr"
	"github.com/databricks/databricks-sdk-go/service/sql"
	"github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/autogen"
	pluginfwcommon "github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/common"
	pluginfwcontext "github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/context"
	"github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/converters"
	"github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/declarative"
	"github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/tfschema"
	"github.com/databricks/terraform-provider-databricks/internal/service/sql_tf"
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

const resourceName = "alert_v2"

var _ resource.ResourceWithConfigure = &AlertV2Resource{}
var _ resource.ResourceWithModifyPlan = &AlertV2Resource{}
var _ resource.ResourceWithIdentity = &AlertV2Resource{}

func ResourceAlertV2() resource.Resource {
	return &AlertV2Resource{}
}

type AlertV2Resource struct {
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

// AlertV2 extends the main model with additional fields.
type AlertV2 struct {
	// The timestamp indicating when the alert was created.
	CreateTime types.String `tfsdk:"create_time"`
	// Custom description for the alert, used as the notification body.
	// Interpreted according to `custom_template_format`. The available template
	// variables are listed at
	// https://docs.databricks.com/aws/en/sql/user/alerts/create#notification-templates.
	CustomDescription types.String `tfsdk:"custom_description"`
	// Custom summary for the alert, used as the notification subject.
	// Interpreted according to `custom_template_format`.
	CustomSummary types.String `tfsdk:"custom_summary"`
	// The format used to interpret the `custom_summary` and
	// `custom_description` templates.
	//
	// `HTML` treats both templates as HTML with Mustache `{{VARIABLE_NAME}}`
	// placeholders. `MARKDOWN` treats them as Markdown with allowlisted
	// `@VARIABLE_NAME` placeholders and converts them to the format each
	// notification destination expects, so a single template renders correctly
	// in email, Slack, and Microsoft Teams.
	//
	// When unset, the API applies no default. Responses omit the field unless a
	// format is stored, and a template with no format is rendered as HTML.
	CustomTemplateFormat types.String `tfsdk:"custom_template_format"`
	// The display name of the alert.
	DisplayName types.String `tfsdk:"display_name"`
	// The actual identity that will be used to execute the alert. This is an
	// output-only field that shows the resolved run-as identity after applying
	// permissions and defaults.
	EffectiveRunAs types.Object `tfsdk:"effective_run_as"`
	// Condition evaluated against the query result, and who is notified when it
	// is met.
	Evaluation types.Object `tfsdk:"evaluation"`
	// The canonical identifier of the alert to retrieve information about.
	Id types.String `tfsdk:"id"`
	// Indicates whether the alert is active (`ACTIVE`) or has been moved to the
	// trash (`DELETED`).
	LifecycleState types.String `tfsdk:"lifecycle_state"`
	// The owner's username. This field is set to "Unavailable" if the user has
	// been deleted.
	OwnerUserName types.String `tfsdk:"owner_user_name"`
	// A list of parameters to pass into the alert SQL query statement
	// containing parameter markers. Static values only.
	//
	// Reference a parameter in the query text as `:name`. Each parameter must
	// have a unique, non-empty name. Each parameter consists of a name, a
	// value, and optionally a type. To represent a NULL value, the `value`
	// field may be omitted or set to `null` explicitly. If the `type` field is
	// omitted, the value is interpreted as a string.
	//
	// If the type is given, parameters will be checked for type correctness
	// according to the given type. A value is correct if the provided string
	// can be converted to the requested type using the `cast` function. The
	// exact semantics are described in the section [`cast` function] of the SQL
	// language reference.
	//
	// [`cast` function]: https://docs.databricks.com/sql/language-manual/functions/cast.html
	Parameters types.Set `tfsdk:"parameters"`
	// The workspace path of the folder containing the alert. Can only be set on
	// create, and cannot be updated.
	ParentPath types.String `tfsdk:"parent_path"`
	// Whether to permanently delete the alert. If not set, the alert will only
	// be soft deleted.
	PurgeOnDelete types.Bool `tfsdk:"purge_on_delete"`
	// Text of the query to be run.
	QueryText types.String `tfsdk:"query_text"`
	// Specifies the identity that will be used to run the alert. This field
	// allows you to configure alerts to run as a specific user or service
	// principal. - For user identity: Set `user_name` to the email of an active
	// workspace user. Users can only set this to their own email. - For service
	// principal: Set `service_principal_name` to the application ID. Requires
	// the `servicePrincipal/user` role. If not specified, the alert will run as
	// the request user.
	RunAs types.Object `tfsdk:"run_as"`
	// Deprecated: Use `run_as` field instead. This field will be removed in a
	// future release. The run as username or application ID of service
	// principal. On Create and Update, this field can be set to application ID
	// of an active service principal. Setting this field requires the
	// servicePrincipal/user role.
	RunAsUserName types.String `tfsdk:"run_as_user_name"`
	// Schedule on which the alert runs its query and evaluates the condition.
	Schedule types.Object `tfsdk:"schedule"`
	// The timestamp indicating when the alert was updated.
	UpdateTime types.String `tfsdk:"update_time"`
	// ID of the SQL warehouse attached to the alert.
	WarehouseId    types.String `tfsdk:"warehouse_id"`
	ProviderConfig types.Object `tfsdk:"provider_config"`
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in the extended
// AlertV2 struct. Container types (types.Map, types.List, types.Set) and
// object types (types.Object) do not carry the type information of their elements in the Go
// type system. This function provides a way to retrieve the type information of the elements in
// complex fields at runtime. The values of the map are the reflected types of the contained elements.
// They must be either primitive values from the plugin framework type system
// (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF SDK values.
func (m AlertV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"effective_run_as": reflect.TypeFor[sql_tf.AlertV2RunAs](),
		"evaluation":       reflect.TypeFor[sql_tf.AlertV2Evaluation](),
		"parameters":       reflect.TypeFor[sql_tf.AlertStatementParameter](),
		"run_as":           reflect.TypeFor[sql_tf.AlertV2RunAs](),
		"schedule":         reflect.TypeFor[sql_tf.CronSchedule](),
		"provider_config":  reflect.TypeFor[ProviderConfig](),
	}
}

// ToObjectValue returns the object value for the resource, combining attributes from the
// embedded TFSDK model and contains additional fields.
//
// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, AlertV2
// only implements ToObjectValue() and Type().
func (m AlertV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{"create_time": m.CreateTime,
			"custom_description":     m.CustomDescription,
			"custom_summary":         m.CustomSummary,
			"custom_template_format": m.CustomTemplateFormat,
			"display_name":           m.DisplayName,
			"effective_run_as":       m.EffectiveRunAs,
			"evaluation":             m.Evaluation,
			"id":                     m.Id,
			"lifecycle_state":        m.LifecycleState,
			"owner_user_name":        m.OwnerUserName,
			"parameters":             m.Parameters,
			"parent_path":            m.ParentPath,
			"purge_on_delete":        m.PurgeOnDelete,
			"query_text":             m.QueryText,
			"run_as":                 m.RunAs,
			"run_as_user_name":       m.RunAsUserName,
			"schedule":               m.Schedule,
			"update_time":            m.UpdateTime,
			"warehouse_id":           m.WarehouseId,

			"provider_config": m.ProviderConfig,
		},
	)
}

// Type returns the object type with attributes from both the embedded TFSDK model
// and contains additional fields.
func (m AlertV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{"create_time": types.StringType,
			"custom_description":     types.StringType,
			"custom_summary":         types.StringType,
			"custom_template_format": types.StringType,
			"display_name":           types.StringType,
			"effective_run_as":       sql_tf.AlertV2RunAs{}.Type(ctx),
			"evaluation":             sql_tf.AlertV2Evaluation{}.Type(ctx),
			"id":                     types.StringType,
			"lifecycle_state":        types.StringType,
			"owner_user_name":        types.StringType,
			"parameters": basetypes.SetType{
				ElemType: sql_tf.AlertStatementParameter{}.Type(ctx),
			},
			"parent_path":      types.StringType,
			"purge_on_delete":  types.BoolType,
			"query_text":       types.StringType,
			"run_as":           sql_tf.AlertV2RunAs{}.Type(ctx),
			"run_as_user_name": types.StringType,
			"schedule":         sql_tf.CronSchedule{}.Type(ctx),
			"update_time":      types.StringType,
			"warehouse_id":     types.StringType,

			"provider_config": ProviderConfig{}.Type(ctx),
		},
	}
}

// SyncFieldsDuringCreateOrUpdate copies values from the plan into the receiver,
// including both embedded model fields and additional fields. This method is called
// during create and update.
func (to *AlertV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from AlertV2) {
	if !from.EffectiveRunAs.IsNull() && !from.EffectiveRunAs.IsUnknown() {
		if toEffectiveRunAs, ok := to.GetEffectiveRunAs(ctx); ok {
			if fromEffectiveRunAs, ok := from.GetEffectiveRunAs(ctx); ok {
				// Recursively sync the fields of EffectiveRunAs
				toEffectiveRunAs.SyncFieldsDuringCreateOrUpdate(ctx, fromEffectiveRunAs)
				to.SetEffectiveRunAs(ctx, toEffectiveRunAs)
			}
		}
	}
	if !from.Evaluation.IsNull() && !from.Evaluation.IsUnknown() {
		if toEvaluation, ok := to.GetEvaluation(ctx); ok {
			if fromEvaluation, ok := from.GetEvaluation(ctx); ok {
				// Recursively sync the fields of Evaluation
				toEvaluation.SyncFieldsDuringCreateOrUpdate(ctx, fromEvaluation)
				to.SetEvaluation(ctx, toEvaluation)
			}
		}
	}
	if !from.Parameters.IsNull() && !from.Parameters.IsUnknown() && to.Parameters.IsNull() && len(from.Parameters.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Parameters, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Parameters = from.Parameters
	}
	if !from.PurgeOnDelete.IsUnknown() {
		to.PurgeOnDelete = from.PurgeOnDelete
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
	if !from.Schedule.IsNull() && !from.Schedule.IsUnknown() {
		if toSchedule, ok := to.GetSchedule(ctx); ok {
			if fromSchedule, ok := from.GetSchedule(ctx); ok {
				// Recursively sync the fields of Schedule
				toSchedule.SyncFieldsDuringCreateOrUpdate(ctx, fromSchedule)
				to.SetSchedule(ctx, toSchedule)
			}
		}
	}
	to.ProviderConfig = from.ProviderConfig

}

// SyncFieldsDuringRead copies values from the existing state into the receiver,
// including both embedded model fields and additional fields. This method is called
// during read.
func (to *AlertV2) SyncFieldsDuringRead(ctx context.Context, from AlertV2) {
	if !from.EffectiveRunAs.IsNull() && !from.EffectiveRunAs.IsUnknown() {
		if toEffectiveRunAs, ok := to.GetEffectiveRunAs(ctx); ok {
			if fromEffectiveRunAs, ok := from.GetEffectiveRunAs(ctx); ok {
				toEffectiveRunAs.SyncFieldsDuringRead(ctx, fromEffectiveRunAs)
				to.SetEffectiveRunAs(ctx, toEffectiveRunAs)
			}
		}
	}
	if !from.Evaluation.IsNull() && !from.Evaluation.IsUnknown() {
		if toEvaluation, ok := to.GetEvaluation(ctx); ok {
			if fromEvaluation, ok := from.GetEvaluation(ctx); ok {
				toEvaluation.SyncFieldsDuringRead(ctx, fromEvaluation)
				to.SetEvaluation(ctx, toEvaluation)
			}
		}
	}
	if !from.Parameters.IsNull() && !from.Parameters.IsUnknown() && to.Parameters.IsNull() && len(from.Parameters.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Parameters, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Parameters = from.Parameters
	}
	if !from.PurgeOnDelete.IsUnknown() {
		to.PurgeOnDelete = from.PurgeOnDelete
	}
	if !from.RunAs.IsNull() && !from.RunAs.IsUnknown() {
		if toRunAs, ok := to.GetRunAs(ctx); ok {
			if fromRunAs, ok := from.GetRunAs(ctx); ok {
				toRunAs.SyncFieldsDuringRead(ctx, fromRunAs)
				to.SetRunAs(ctx, toRunAs)
			}
		}
	}
	if !from.Schedule.IsNull() && !from.Schedule.IsUnknown() {
		if toSchedule, ok := to.GetSchedule(ctx); ok {
			if fromSchedule, ok := from.GetSchedule(ctx); ok {
				toSchedule.SyncFieldsDuringRead(ctx, fromSchedule)
				to.SetSchedule(ctx, toSchedule)
			}
		}
	}
	to.ProviderConfig = from.ProviderConfig

}

func (m AlertV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["create_time"] = attrs["create_time"].SetComputed()
	attrs["custom_description"] = attrs["custom_description"].SetOptional()
	attrs["custom_summary"] = attrs["custom_summary"].SetOptional()
	attrs["custom_template_format"] = attrs["custom_template_format"].SetOptional()
	attrs["display_name"] = attrs["display_name"].SetRequired()
	attrs["effective_run_as"] = attrs["effective_run_as"].SetComputed()
	attrs["evaluation"] = attrs["evaluation"].SetRequired()
	attrs["id"] = attrs["id"].SetComputed()
	attrs["lifecycle_state"] = attrs["lifecycle_state"].SetComputed()
	attrs["owner_user_name"] = attrs["owner_user_name"].SetComputed()
	attrs["parameters"] = attrs["parameters"].SetOptional()
	attrs["parent_path"] = attrs["parent_path"].SetOptional()
	attrs["query_text"] = attrs["query_text"].SetRequired()
	attrs["run_as"] = attrs["run_as"].SetOptional()
	attrs["run_as_user_name"] = attrs["run_as_user_name"].SetOptional()
	attrs["schedule"] = attrs["schedule"].SetRequired()
	attrs["update_time"] = attrs["update_time"].SetComputed()
	attrs["warehouse_id"] = attrs["warehouse_id"].SetRequired()
	attrs["purge_on_delete"] = attrs["purge_on_delete"].SetOptional()

	attrs["id"] = attrs["id"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.UseStateForUnknown()).(tfschema.AttributeBuilder)
	attrs["provider_config"] = attrs["provider_config"].SetOptional()
	attrs["provider_config"] = attrs["provider_config"].SetComputed()
	attrs["provider_config"] = attrs["provider_config"].(tfschema.SingleNestedAttributeBuilder).AddPlanModifier(tfschema.ProviderConfigPlanModifier{})

	return attrs
}

// GetEffectiveRunAs returns the value of the EffectiveRunAs field in AlertV2 as
// a sql_tf.AlertV2RunAs value.
// If the field is unknown or null, the boolean return value is false.
func (m *AlertV2) GetEffectiveRunAs(ctx context.Context) (sql_tf.AlertV2RunAs, bool) {
	var e sql_tf.AlertV2RunAs
	if m.EffectiveRunAs.IsNull() || m.EffectiveRunAs.IsUnknown() {
		return e, false
	}
	var v sql_tf.AlertV2RunAs
	d := m.EffectiveRunAs.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetEffectiveRunAs sets the value of the EffectiveRunAs field in AlertV2.
func (m *AlertV2) SetEffectiveRunAs(ctx context.Context, v sql_tf.AlertV2RunAs) {
	vs := v.ToObjectValue(ctx)
	m.EffectiveRunAs = vs
}

// GetEvaluation returns the value of the Evaluation field in AlertV2 as
// a sql_tf.AlertV2Evaluation value.
// If the field is unknown or null, the boolean return value is false.
func (m *AlertV2) GetEvaluation(ctx context.Context) (sql_tf.AlertV2Evaluation, bool) {
	var e sql_tf.AlertV2Evaluation
	if m.Evaluation.IsNull() || m.Evaluation.IsUnknown() {
		return e, false
	}
	var v sql_tf.AlertV2Evaluation
	d := m.Evaluation.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetEvaluation sets the value of the Evaluation field in AlertV2.
func (m *AlertV2) SetEvaluation(ctx context.Context, v sql_tf.AlertV2Evaluation) {
	vs := v.ToObjectValue(ctx)
	m.Evaluation = vs
}

// GetParameters returns the value of the Parameters field in AlertV2 as
// a slice of sql_tf.AlertStatementParameter values.
// If the field is unknown or null, the boolean return value is false.
func (m *AlertV2) GetParameters(ctx context.Context) ([]sql_tf.AlertStatementParameter, bool) {
	if m.Parameters.IsNull() || m.Parameters.IsUnknown() {
		return nil, false
	}
	var v []sql_tf.AlertStatementParameter
	d := m.Parameters.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetParameters sets the value of the Parameters field in AlertV2.
func (m *AlertV2) SetParameters(ctx context.Context, v []sql_tf.AlertStatementParameter) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["parameters"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Parameters = types.SetValueMust(t, vs)
}

// GetRunAs returns the value of the RunAs field in AlertV2 as
// a sql_tf.AlertV2RunAs value.
// If the field is unknown or null, the boolean return value is false.
func (m *AlertV2) GetRunAs(ctx context.Context) (sql_tf.AlertV2RunAs, bool) {
	var e sql_tf.AlertV2RunAs
	if m.RunAs.IsNull() || m.RunAs.IsUnknown() {
		return e, false
	}
	var v sql_tf.AlertV2RunAs
	d := m.RunAs.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetRunAs sets the value of the RunAs field in AlertV2.
func (m *AlertV2) SetRunAs(ctx context.Context, v sql_tf.AlertV2RunAs) {
	vs := v.ToObjectValue(ctx)
	m.RunAs = vs
}

// GetSchedule returns the value of the Schedule field in AlertV2 as
// a sql_tf.CronSchedule value.
// If the field is unknown or null, the boolean return value is false.
func (m *AlertV2) GetSchedule(ctx context.Context) (sql_tf.CronSchedule, bool) {
	var e sql_tf.CronSchedule
	if m.Schedule.IsNull() || m.Schedule.IsUnknown() {
		return e, false
	}
	var v sql_tf.CronSchedule
	d := m.Schedule.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetSchedule sets the value of the Schedule field in AlertV2.
func (m *AlertV2) SetSchedule(ctx context.Context, v sql_tf.CronSchedule) {
	vs := v.ToObjectValue(ctx)
	m.Schedule = vs
}

func (r *AlertV2Resource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = autogen.GetDatabricksProductionName(resourceName)
	// The identity id holds the import ID fields, and some of those can change
	// in place. MutableIdentity turns off the framework check that the identity
	// never changes, see
	// https://developer.hashicorp.com/terraform/plugin/framework/resources/identity#mutable-identities
	resp.ResourceBehavior.MutableIdentity = true
}

func (r *AlertV2Resource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	attrs, blocks := tfschema.ResourceStructToSchemaMap(ctx, AlertV2{}, nil)
	resp.Schema = schema.Schema{
		Description: "Terraform schema for Databricks alert_v2",
		Attributes:  attrs,
		Blocks:      blocks,
	}
}

func (r *AlertV2Resource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.Client = autogen.ConfigureResource(req, resp)
}

func (r *AlertV2Resource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	// Skip entirely on destroy (no plan state).
	if req.Plan.Raw.IsNull() {
		return
	}
	if r.Client == nil {
		return
	}
	tfschema.WorkspaceDriftDetection(ctx, r.Client, req, resp)
}

func (r *AlertV2Resource) IdentitySchema(ctx context.Context, req resource.IdentitySchemaRequest, resp *resource.IdentitySchemaResponse) {
	resp.IdentitySchema = tfschema.WorkspaceResourceIdentitySchema()
}

// setIdentity sets the identity id from the import ID fields in state, in the
// import ID format.
func (r *AlertV2Resource) setIdentity(ctx context.Context, state tfsdk.State, identity *tfsdk.ResourceIdentity) diag.Diagnostics {
	var diags diag.Diagnostics
	var importIDParts []string

	var id types.String
	diags.Append(state.GetAttribute(ctx, path.Root("id"), &id)...)
	importIDParts = append(importIDParts, id.ValueString())

	if diags.HasError() {
		return diags
	}
	diags.Append(tfschema.SetResourceIdentity(ctx, identity, strings.Join(importIDParts, ","))...)
	return diags
}

func (r *AlertV2Resource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	ctx = pluginfwcontext.SetUserAgentInResourceContext(ctx, resourceName)

	var plan AlertV2
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var alert_v2 sql.AlertV2

	resp.Diagnostics.Append(converters.TfSdkToGoSdkStruct(ctx, plan, &alert_v2)...)
	if resp.Diagnostics.HasError() {
		return
	}

	createRequest := sql.CreateAlertV2Request{
		Alert: alert_v2,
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

	response, err := client.AlertsV2.CreateAlert(ctx, createRequest)
	if err != nil {
		resp.Diagnostics.AddError("failed to create alert_v2", err.Error())
		return
	}

	var newState AlertV2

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
}

func (r *AlertV2Resource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	ctx = pluginfwcontext.SetUserAgentInResourceContext(ctx, resourceName)

	var existingState AlertV2
	resp.Diagnostics.Append(req.State.Get(ctx, &existingState)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var readRequest sql.GetAlertV2Request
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
	response, err := client.AlertsV2.GetAlert(ctx, readRequest)
	if err != nil {
		if apierr.IsMissing(err) {
			// Terraform requires an identity even when the resource is gone, and
			// state written before identity support has none.
			resp.Diagnostics.Append(r.setIdentity(ctx, req.State, resp.Identity)...)
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("failed to get alert_v2", err.Error())
		return
	}

	var newState AlertV2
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

func (r *AlertV2Resource) update(ctx context.Context, plan AlertV2, diags *diag.Diagnostics, state *tfsdk.State) {
	var alert_v2 sql.AlertV2

	diags.Append(converters.TfSdkToGoSdkStruct(ctx, plan, &alert_v2)...)
	if diags.HasError() {
		return
	}

	updateRequest := sql.UpdateAlertV2Request{
		Alert:      alert_v2,
		Id:         plan.Id.ValueString(),
		UpdateMask: "custom_description,custom_summary,custom_template_format,display_name,evaluation,parameters,parent_path,query_text,run_as,run_as_user_name,schedule,warehouse_id",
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
	response, err := client.AlertsV2.UpdateAlert(ctx, updateRequest)
	if err != nil {
		diags.AddError("failed to update alert_v2", err.Error())
		return
	}

	var newState AlertV2

	diags.Append(converters.GoSdkToTfSdkStruct(ctx, response, &newState)...)

	if diags.HasError() {
		return
	}

	newState.SyncFieldsDuringCreateOrUpdate(ctx, plan)
	diags.Append(state.Set(ctx, newState)...)
}

func (r *AlertV2Resource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	ctx = pluginfwcontext.SetUserAgentInResourceContext(ctx, resourceName)

	var plan AlertV2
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
}

func (r *AlertV2Resource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	ctx = pluginfwcontext.SetUserAgentInResourceContext(ctx, resourceName)

	var state AlertV2
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var deleteRequest sql.TrashAlertV2Request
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

	err := client.AlertsV2.TrashAlert(ctx, deleteRequest)
	if !declarative.IsDeleteError(err) {
		err = nil
	}
	if err != nil && !apierr.IsMissing(err) {
		resp.Diagnostics.AddError("failed to delete alert_v2", err.Error())
		return
	}

}

var _ resource.ResourceWithImportState = &AlertV2Resource{}

func (r *AlertV2Resource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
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
				"Expected import identifier with format: id. Got: %q",
				importID,
			),
		)
		return
	}

	id := parts[0]
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), id)...)

	resp.Diagnostics.Append(tfschema.SetImportWorkspaceID(ctx, &resp.State, workspaceID)...)
}
