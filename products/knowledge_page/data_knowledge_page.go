// Code generated from OpenAPI specs by Databricks SDK Generator. DO NOT EDIT.

package knowledge_page

import (
	"context"
	"reflect"

	"github.com/databricks/databricks-sdk-go/service/knowledge"
	"github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/autogen"
	pluginfwcontext "github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/context"
	"github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/converters"
	"github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/tfschema"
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

const dataSourceName = "knowledge_page"

var _ datasource.DataSourceWithConfigure = &PageDataSource{}

func DataSourcePage() datasource.DataSource {
	return &PageDataSource{}
}

type PageDataSource struct {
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

// PageData extends the main model with additional fields.
type PageData struct {
	// Page body as Markdown text. An update replaces the entire body when
	// `body` is selected by `update_mask`.
	Body types.String `tfsdk:"body"`
	// Server-assigned creation time, formatted as an RFC 3339 timestamp in
	// JSON.
	CreateTime timetypes.RFC3339 `tfsdk:"create_time"`
	// Short description of the page. An update replaces the description when
	// `description` is selected by `update_mask`.
	Description types.String `tfsdk:"description"`
	// Human-readable title, 1 to 200 characters. Required on create and when
	// selected by `update_mask`. Published titles must be unique within the
	// domain.
	DisplayName types.String `tfsdk:"display_name"`
	// Resource name of the domain this page belongs to; format
	// `domains/{domain_id}`. Required on create and when selected by
	// `update_mask`. Use the full resource name rather than a bare domain ID.
	Domain types.String `tfsdk:"domain"`
	// Resource name in the form `pages/{page_id}`, where `page_id` is a
	// server-generated UUID. Omit on create; required to identify the page on
	// update. Get and Delete also address pages by this full resource name.
	Name types.String `tfsdk:"name"`
	// Decimal principal ID strings for the page's single owner: a user, group,
	// or service principal. Use principal IDs rather than email addresses or
	// service-principal application UUIDs. On create, an omitted or empty list
	// defaults to the caller; at most one ID may be supplied. An update
	// selecting `owner_ids` in `update_mask` must supply exactly one ID to
	// replace the owner.
	OwnerIds types.List `tfsdk:"owner_ids"`
	// Lifecycle state. Omitting it on create defaults to `DRAFT`. Set
	// `PUBLISHED` to publish or `DRAFT` to unpublish. An update selecting
	// `state` in `update_mask` must explicitly supply `DRAFT` or `PUBLISHED`.
	State types.String `tfsdk:"state"`
	// Alternate names or abbreviations. Accepts at most 50 entries, each 1 to
	// 200 characters. Values are trimmed, deduplicated, and sorted. An update
	// replaces the entire list when `synonyms` is selected by `update_mask`; an
	// empty list clears it.
	Synonyms types.List `tfsdk:"synonyms"`
	// Server-assigned last-update time, formatted as an RFC 3339 timestamp in
	// JSON.
	UpdateTime         timetypes.RFC3339 `tfsdk:"update_time"`
	ProviderConfigData types.Object      `tfsdk:"provider_config"`
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in the extended
// PageData struct. Container types (types.Map, types.List, types.Set) and
// object types (types.Object) do not carry the type information of their elements in the Go
// type system. This function provides a way to retrieve the type information of the elements in
// complex fields at runtime. The values of the map are the reflected types of the contained elements.
// They must be either primitive values from the plugin framework type system
// (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF SDK values.
func (m PageData) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"owner_ids":       reflect.TypeFor[types.String](),
		"synonyms":        reflect.TypeFor[types.String](),
		"provider_config": reflect.TypeFor[ProviderConfigData](),
	}
}

// ToObjectValue returns the object value for the resource, combining attributes from the
// embedded TFSDK model and contains additional fields.
//
// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, PageData
// only implements ToObjectValue() and Type().
func (m PageData) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"body":         m.Body,
			"create_time":  m.CreateTime,
			"description":  m.Description,
			"display_name": m.DisplayName,
			"domain":       m.Domain,
			"name":         m.Name,
			"owner_ids":    m.OwnerIds,
			"state":        m.State,
			"synonyms":     m.Synonyms,
			"update_time":  m.UpdateTime,

			"provider_config": m.ProviderConfigData,
		},
	)
}

// Type returns the object type with attributes from both the embedded TFSDK model
// and contains additional fields.
func (m PageData) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"body":         types.StringType,
			"create_time":  timetypes.RFC3339{}.Type(ctx),
			"description":  types.StringType,
			"display_name": types.StringType,
			"domain":       types.StringType,
			"name":         types.StringType,
			"owner_ids": basetypes.ListType{
				ElemType: types.StringType,
			},
			"state": types.StringType,
			"synonyms": basetypes.ListType{
				ElemType: types.StringType,
			},
			"update_time": timetypes.RFC3339{}.Type(ctx),

			"provider_config": ProviderConfigData{}.Type(ctx),
		},
	}
}

func (m PageData) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["body"] = attrs["body"].SetComputed()
	attrs["create_time"] = attrs["create_time"].SetComputed()
	attrs["description"] = attrs["description"].SetComputed()
	attrs["display_name"] = attrs["display_name"].SetComputed()
	attrs["domain"] = attrs["domain"].SetComputed()
	attrs["name"] = attrs["name"].SetRequired()
	attrs["owner_ids"] = attrs["owner_ids"].SetComputed()
	attrs["state"] = attrs["state"].SetComputed()
	attrs["synonyms"] = attrs["synonyms"].SetComputed()
	attrs["update_time"] = attrs["update_time"].SetComputed()

	attrs["provider_config"] = attrs["provider_config"].SetOptional()

	return attrs
}

func (r *PageDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = autogen.GetDatabricksProductionName(dataSourceName)
}

func (r *PageDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	attrs, blocks := tfschema.DataSourceStructToSchemaMap(ctx, PageData{}, nil)
	resp.Schema = schema.Schema{
		Description: "Terraform schema for Databricks Page",
		Attributes:  attrs,
		Blocks:      blocks,
	}
}

func (r *PageDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	r.Client = autogen.ConfigureDataSource(req, resp)
}

func (r *PageDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	ctx = pluginfwcontext.SetUserAgentInDataSourceContext(ctx, dataSourceName)

	var config PageData
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var readRequest knowledge.GetPageRequest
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

	response, err := client.Knowledge.GetPage(ctx, readRequest)
	if err != nil {
		resp.Diagnostics.AddError("failed to get knowledge_page", err.Error())
		return
	}

	var newState PageData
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
