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
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
)

const dataSourcesName = "knowledge_pages"

var _ datasource.DataSourceWithConfigure = &PagesDataSource{}

func DataSourcePages() datasource.DataSource {
	return &PagesDataSource{}
}

// PagesData extends the main model with additional fields.
type PagesData struct {
	Knowledge types.List `tfsdk:"pages"`
	// Filter clauses with double-quoted values, joined by uppercase `AND`. Each
	// field may appear once: - `domain = "domains/{domain_id}"` includes that
	// domain and its subdomains. - `state = "DRAFT"` or `state = "PUBLISHED"`
	// matches that state exactly. For example: `domain = "domains/{domain_id}"
	// AND state = "PUBLISHED"`. Other fields and operators are not supported.
	// An omitted or blank filter lists visible pages across the account,
	// subject to ListPages permissions.
	Filter types.String `tfsdk:"filter"`
	// Maximum number of pages to return, from 1 to 100. Defaults to 50 when
	// omitted. The server may return fewer.
	PageSize           types.Int64  `tfsdk:"page_size"`
	ProviderConfigData types.Object `tfsdk:"provider_config"`
}

func (PagesData) GetComplexFieldTypes(context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"pages":           reflect.TypeFor[PageData](),
		"provider_config": reflect.TypeFor[ProviderConfigData](),
	}
}

func (m PagesData) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["page_size"] = attrs["page_size"].SetOptional()
	attrs["filter"] = attrs["filter"].SetOptional()

	attrs["pages"] = attrs["pages"].SetComputed()
	attrs["provider_config"] = attrs["provider_config"].SetOptional()

	return attrs
}

type PagesDataSource struct {
	Client *autogen.DatabricksClient
}

func (r *PagesDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = autogen.GetDatabricksProductionName(dataSourcesName)
}

func (r *PagesDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	attrs, blocks := tfschema.DataSourceStructToSchemaMap(ctx, PagesData{}, nil)
	resp.Schema = schema.Schema{
		Description: "Terraform schema for Databricks Page",
		Attributes:  attrs,
		Blocks:      blocks,
	}
}

func (r *PagesDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	r.Client = autogen.ConfigureDataSource(req, resp)
}

func (r *PagesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	ctx = pluginfwcontext.SetUserAgentInDataSourceContext(ctx, dataSourcesName)

	var config PagesData
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var listRequest knowledge.ListPagesRequest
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

	response, err := client.Knowledge.ListPagesAll(ctx, listRequest)
	if err != nil {
		resp.Diagnostics.AddError("failed to list knowledge_pages", err.Error())
		return
	}

	var results = []attr.Value{}
	for _, item := range response {
		var page PageData
		resp.Diagnostics.Append(converters.GoSdkToTfSdkStruct(ctx, item, &page)...)
		if resp.Diagnostics.HasError() {
			return
		}
		page.ProviderConfigData = config.ProviderConfigData

		results = append(results, page.ToObjectValue(ctx))
	}

	config.Knowledge = types.ListValueMust(PageData{}.Type(ctx), results)
	resp.Diagnostics.Append(resp.State.Set(ctx, config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(tfschema.PopulateProviderConfigInStateForDataSource(ctx, r.Client, config.ProviderConfigData, &resp.State)...)
}
