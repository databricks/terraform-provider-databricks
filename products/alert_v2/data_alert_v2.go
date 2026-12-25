// Code generated from OpenAPI specs by Databricks SDK Generator. DO NOT EDIT.

package alert_v2

import (
	"context"
	"reflect"

	"github.com/databricks/databricks-sdk-go/service/sql"
	"github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/autogen"
	pluginfwcontext "github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/context"
	"github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/converters"
	"github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/tfschema"
	"github.com/databricks/terraform-provider-databricks/internal/service/sql_tf"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
)

const dataSourceName = "alert_v2"

var _ datasource.DataSourceWithConfigure = &AlertV2DataSource{}

func DataSourceAlertV2() datasource.DataSource {
	return &AlertV2DataSource{}
}

type AlertV2DataSource struct {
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

// AlertV2Data extends the main model with additional fields.
type AlertV2Data struct {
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
	WarehouseId        types.String `tfsdk:"warehouse_id"`
	ProviderConfigData types.Object `tfsdk:"provider_config"`
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in the extended
// AlertV2Data struct. Container types (types.Map, types.List, types.Set) and
// object types (types.Object) do not carry the type information of their elements in the Go
// type system. This function provides a way to retrieve the type information of the elements in
// complex fields at runtime. The values of the map are the reflected types of the contained elements.
// They must be either primitive values from the plugin framework type system
// (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF SDK values.
func (m AlertV2Data) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"effective_run_as": reflect.TypeFor[sql_tf.AlertV2RunAs](),
		"evaluation":       reflect.TypeFor[sql_tf.AlertV2Evaluation](),
		"parameters":       reflect.TypeFor[sql_tf.AlertStatementParameter](),
		"run_as":           reflect.TypeFor[sql_tf.AlertV2RunAs](),
		"schedule":         reflect.TypeFor[sql_tf.CronSchedule](),
		"provider_config":  reflect.TypeFor[ProviderConfigData](),
	}
}

// ToObjectValue returns the object value for the resource, combining attributes from the
// embedded TFSDK model and contains additional fields.
//
// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, AlertV2Data
// only implements ToObjectValue() and Type().
func (m AlertV2Data) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"create_time":            m.CreateTime,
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
			"query_text":             m.QueryText,
			"run_as":                 m.RunAs,
			"run_as_user_name":       m.RunAsUserName,
			"schedule":               m.Schedule,
			"update_time":            m.UpdateTime,
			"warehouse_id":           m.WarehouseId,

			"provider_config": m.ProviderConfigData,
		},
	)
}

// Type returns the object type with attributes from both the embedded TFSDK model
// and contains additional fields.
func (m AlertV2Data) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"create_time":            types.StringType,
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
			"query_text":       types.StringType,
			"run_as":           sql_tf.AlertV2RunAs{}.Type(ctx),
			"run_as_user_name": types.StringType,
			"schedule":         sql_tf.CronSchedule{}.Type(ctx),
			"update_time":      types.StringType,
			"warehouse_id":     types.StringType,

			"provider_config": ProviderConfigData{}.Type(ctx),
		},
	}
}

func (m AlertV2Data) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["create_time"] = attrs["create_time"].SetComputed()
	attrs["custom_description"] = attrs["custom_description"].SetComputed()
	attrs["custom_summary"] = attrs["custom_summary"].SetComputed()
	attrs["custom_template_format"] = attrs["custom_template_format"].SetComputed()
	attrs["display_name"] = attrs["display_name"].SetComputed()
	attrs["effective_run_as"] = attrs["effective_run_as"].SetComputed()
	attrs["evaluation"] = attrs["evaluation"].SetComputed()
	attrs["id"] = attrs["id"].SetRequired()
	attrs["lifecycle_state"] = attrs["lifecycle_state"].SetComputed()
	attrs["owner_user_name"] = attrs["owner_user_name"].SetComputed()
	attrs["parameters"] = attrs["parameters"].SetComputed()
	attrs["parent_path"] = attrs["parent_path"].SetComputed()
	attrs["query_text"] = attrs["query_text"].SetComputed()
	attrs["run_as"] = attrs["run_as"].SetComputed()
	attrs["run_as_user_name"] = attrs["run_as_user_name"].SetComputed()
	attrs["schedule"] = attrs["schedule"].SetComputed()
	attrs["update_time"] = attrs["update_time"].SetComputed()
	attrs["warehouse_id"] = attrs["warehouse_id"].SetComputed()

	attrs["provider_config"] = attrs["provider_config"].SetOptional()

	return attrs
}

func (r *AlertV2DataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = autogen.GetDatabricksProductionName(dataSourceName)
}

func (r *AlertV2DataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	attrs, blocks := tfschema.DataSourceStructToSchemaMap(ctx, AlertV2Data{}, nil)
	resp.Schema = schema.Schema{
		Description: "Terraform schema for Databricks AlertV2",
		Attributes:  attrs,
		Blocks:      blocks,
	}
}

func (r *AlertV2DataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	r.Client = autogen.ConfigureDataSource(req, resp)
}

func (r *AlertV2DataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	ctx = pluginfwcontext.SetUserAgentInDataSourceContext(ctx, dataSourceName)

	var config AlertV2Data
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var readRequest sql.GetAlertV2Request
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

	response, err := client.AlertsV2.GetAlert(ctx, readRequest)
	if err != nil {
		resp.Diagnostics.AddError("failed to get alert_v2", err.Error())
		return
	}

	var newState AlertV2Data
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
