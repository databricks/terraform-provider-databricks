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
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
)

const dataSourcesName = "lakewatch_content_library_rules"

var _ datasource.DataSourceWithConfigure = &ContentLibraryRulesDataSource{}

func DataSourceContentLibraryRules() datasource.DataSource {
	return &ContentLibraryRulesDataSource{}
}

// ContentLibraryRulesData extends the main model with additional fields.
type ContentLibraryRulesData struct {
	Lakewatch types.List `tfsdk:"content_library_rules"`
	// Maximum number of rules to return. 0 uses the server default, and a value
	// above 1000 is coerced to 1000. The server may return fewer.
	PageSize           types.Int64  `tfsdk:"page_size"`
	ProviderConfigData types.Object `tfsdk:"provider_config"`
}

func (ContentLibraryRulesData) GetComplexFieldTypes(context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"content_library_rules": reflect.TypeFor[ContentLibraryRuleData](),
		"provider_config":       reflect.TypeFor[ProviderConfigData](),
	}
}

func (m ContentLibraryRulesData) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["page_size"] = attrs["page_size"].SetOptional()

	attrs["content_library_rules"] = attrs["content_library_rules"].SetComputed()
	attrs["provider_config"] = attrs["provider_config"].SetOptional()

	return attrs
}

type ContentLibraryRulesDataSource struct {
	Client *autogen.DatabricksClient
}

func (r *ContentLibraryRulesDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = autogen.GetDatabricksProductionName(dataSourcesName)
}

func (r *ContentLibraryRulesDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	attrs, blocks := tfschema.DataSourceStructToSchemaMap(ctx, ContentLibraryRulesData{}, nil)
	resp.Schema = schema.Schema{
		Description: "Terraform schema for Databricks ContentLibraryRule",
		Attributes:  attrs,
		Blocks:      blocks,
	}
}

func (r *ContentLibraryRulesDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	r.Client = autogen.ConfigureDataSource(req, resp)
}

func (r *ContentLibraryRulesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	ctx = pluginfwcontext.SetUserAgentInDataSourceContext(ctx, dataSourcesName)

	var config ContentLibraryRulesData
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var listRequest lakewatch.ListContentLibraryRulesRequest
	resp.Diagnostics.Append(converters.TfSdkToGoSdkStruct(ctx, config, &listRequest)...)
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

	response, err := client.Lakewatch.ListContentLibraryRulesAll(ctx, listRequest)
	if err != nil {
		resp.Diagnostics.AddError("failed to list lakewatch_content_library_rules", err.Error())
		return
	}

	var results = []attr.Value{}
	for _, item := range response {
		var content_library_rule ContentLibraryRuleData
		resp.Diagnostics.Append(converters.GoSdkToTfSdkStruct(ctx, item, &content_library_rule)...)
		if resp.Diagnostics.HasError() {
			return
		}
		content_library_rule.ProviderConfigData = config.ProviderConfigData

		results = append(results, content_library_rule.ToObjectValue(ctx))
	}

	config.Lakewatch = types.ListValueMust(ContentLibraryRuleData{}.Type(ctx), results)
	resp.Diagnostics.Append(resp.State.Set(ctx, config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(tfschema.PopulateProviderConfigInStateForDataSource(ctx, r.Client, config.ProviderConfigData, &resp.State)...)
}
