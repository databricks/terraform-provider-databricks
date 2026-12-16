// Code generated from OpenAPI specs by Databricks SDK Generator. DO NOT EDIT.

package lakewatch_content_library_rule

import (
	"context"
	"reflect"

	"github.com/databricks/databricks-sdk-go/service/lakewatch"
	"github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/autogen"
	pluginfwcontext "github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/context"
	"github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/converters"
	"github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/tfschema"
	"github.com/databricks/terraform-provider-databricks/internal/service/lakewatch_tf"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
)

const dataSourceName = "lakewatch_content_library_rule"

var _ datasource.DataSourceWithConfigure = &ContentLibraryRuleDataSource{}

func DataSourceContentLibraryRule() datasource.DataSource {
	return &ContentLibraryRuleDataSource{}
}

type ContentLibraryRuleDataSource struct {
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

// ContentLibraryRuleData extends the main model with additional fields.
type ContentLibraryRuleData struct {
	// The immutable UUID identifies the authored rule.
	ContentResourceId types.String `tfsdk:"content_resource_id"`
	// Name shown in the library.
	DisplayName types.String `tfsdk:"display_name"`
	// MITRE ATT&CK tactics. An independent flattened list, not paired with
	// technique IDs; use `template.mitre` for the authored groupings.
	MitreTactics types.List `tfsdk:"mitre_tactics"`
	// MITRE ATT&CK technique IDs, such as `T1078`. They are flattened
	// independently of `mitre_tactics`.
	MitreTechniqueIds types.List `tfsdk:"mitre_technique_ids"`
	// Published MITRE ATT&CK technique names. The list is flattened
	// independently from the authored mappings and is not paired by position
	// with `mitre_technique_ids`. Names can be present without IDs. Empty when
	// the publisher indexed no technique names.
	MitreTechniques types.List `tfsdk:"mitre_techniques"`
	// Resource name. Format: `content-library/rules/{content_resource_id}`.
	Name types.String `tfsdk:"name"`
	// Parser IDs the rule uses. Flat union of the parser IDs in
	// `template.table_parameters`.
	ParserIds types.List `tfsdk:"parser_ids"`
	// Release notes for `revision`, when the publisher wrote them. Set by
	// GetContentLibraryRule; List omits it.
	ReleaseNotes types.String `tfsdk:"release_notes"`
	// The rule's authored name in the Content Library. A rule created from it
	// may have a different name.
	Resource types.String `tfsdk:"resource"`
	// The rule's own revision in the Content Library. It goes up only when this
	// rule's published content changes. Set by GetContentLibraryRule; List
	// omits it.
	Revision types.Int64 `tfsdk:"revision"`
	// How the rule runs: on a schedule or on a stream. List includes this field
	// but omits `template.streaming`.
	RuleType types.String `tfsdk:"rule_type"`
	// Free-form severity label. Unset when no severity is provided.
	Severity types.String `tfsdk:"severity"`
	// Template for creating a rule. List omits it; GetContentLibraryRule always
	// returns it.
	Template           types.Object `tfsdk:"template"`
	ProviderConfigData types.Object `tfsdk:"provider_config"`
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in the extended
// ContentLibraryRuleData struct. Container types (types.Map, types.List, types.Set) and
// object types (types.Object) do not carry the type information of their elements in the Go
// type system. This function provides a way to retrieve the type information of the elements in
// complex fields at runtime. The values of the map are the reflected types of the contained elements.
// They must be either primitive values from the plugin framework type system
// (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF SDK values.
func (m ContentLibraryRuleData) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"mitre_tactics":       reflect.TypeFor[types.String](),
		"mitre_technique_ids": reflect.TypeFor[types.String](),
		"mitre_techniques":    reflect.TypeFor[types.String](),
		"parser_ids":          reflect.TypeFor[types.String](),
		"template":            reflect.TypeFor[lakewatch_tf.ContentLibraryRuleTemplate](),
		"provider_config":     reflect.TypeFor[ProviderConfigData](),
	}
}

// ToObjectValue returns the object value for the resource, combining attributes from the
// embedded TFSDK model and contains additional fields.
//
// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ContentLibraryRuleData
// only implements ToObjectValue() and Type().
func (m ContentLibraryRuleData) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"content_resource_id": m.ContentResourceId,
			"display_name":        m.DisplayName,
			"mitre_tactics":       m.MitreTactics,
			"mitre_technique_ids": m.MitreTechniqueIds,
			"mitre_techniques":    m.MitreTechniques,
			"name":                m.Name,
			"parser_ids":          m.ParserIds,
			"release_notes":       m.ReleaseNotes,
			"resource":            m.Resource,
			"revision":            m.Revision,
			"rule_type":           m.RuleType,
			"severity":            m.Severity,
			"template":            m.Template,

			"provider_config": m.ProviderConfigData,
		},
	)
}

// Type returns the object type with attributes from both the embedded TFSDK model
// and contains additional fields.
func (m ContentLibraryRuleData) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"content_resource_id": types.StringType,
			"display_name":        types.StringType,
			"mitre_tactics": basetypes.ListType{
				ElemType: types.StringType,
			},
			"mitre_technique_ids": basetypes.ListType{
				ElemType: types.StringType,
			},
			"mitre_techniques": basetypes.ListType{
				ElemType: types.StringType,
			},
			"name": types.StringType,
			"parser_ids": basetypes.ListType{
				ElemType: types.StringType,
			},
			"release_notes": types.StringType,
			"resource":      types.StringType,
			"revision":      types.Int64Type,
			"rule_type":     types.StringType,
			"severity":      types.StringType,
			"template":      lakewatch_tf.ContentLibraryRuleTemplate{}.Type(ctx),

			"provider_config": ProviderConfigData{}.Type(ctx),
		},
	}
}

func (m ContentLibraryRuleData) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["content_resource_id"] = attrs["content_resource_id"].SetComputed()
	attrs["display_name"] = attrs["display_name"].SetComputed()
	attrs["mitre_tactics"] = attrs["mitre_tactics"].SetComputed()
	attrs["mitre_technique_ids"] = attrs["mitre_technique_ids"].SetComputed()
	attrs["mitre_techniques"] = attrs["mitre_techniques"].SetComputed()
	attrs["name"] = attrs["name"].SetRequired()
	attrs["parser_ids"] = attrs["parser_ids"].SetComputed()
	attrs["release_notes"] = attrs["release_notes"].SetComputed()
	attrs["resource"] = attrs["resource"].SetComputed()
	attrs["revision"] = attrs["revision"].SetComputed()
	attrs["rule_type"] = attrs["rule_type"].SetComputed()
	attrs["severity"] = attrs["severity"].SetComputed()
	attrs["template"] = attrs["template"].SetComputed()

	attrs["provider_config"] = attrs["provider_config"].SetOptional()

	return attrs
}

func (r *ContentLibraryRuleDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = autogen.GetDatabricksProductionName(dataSourceName)
}

func (r *ContentLibraryRuleDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	attrs, blocks := tfschema.DataSourceStructToSchemaMap(ctx, ContentLibraryRuleData{}, nil)
	resp.Schema = schema.Schema{
		Description: "Terraform schema for Databricks ContentLibraryRule",
		Attributes:  attrs,
		Blocks:      blocks,
	}
}

func (r *ContentLibraryRuleDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	r.Client = autogen.ConfigureDataSource(req, resp)
}

func (r *ContentLibraryRuleDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	ctx = pluginfwcontext.SetUserAgentInDataSourceContext(ctx, dataSourceName)

	var config ContentLibraryRuleData
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var readRequest lakewatch.GetContentLibraryRuleRequest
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

	response, err := client.Lakewatch.GetContentLibraryRule(ctx, readRequest)
	if err != nil {
		resp.Diagnostics.AddError("failed to get lakewatch_content_library_rule", err.Error())
		return
	}

	var newState ContentLibraryRuleData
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
