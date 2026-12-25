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
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
)

const dataSourcesName = "zero_ops_agents"

var _ datasource.DataSourceWithConfigure = &ZeroOpsAgentsDataSource{}

func DataSourceZeroOpsAgents() datasource.DataSource {
	return &ZeroOpsAgentsDataSource{}
}

// ZeroOpsAgentsData extends the main model with additional fields.
type ZeroOpsAgentsData struct {
	ZeroOps types.List `tfsdk:"zero_ops_agents"`
	// Maximum number of agents to return. If `page_size` is omitted or set to
	// 0, the default is 20. Values greater than 20 are reduced to 20; negative
	// values return `INVALID_PARAMETER_VALUE`. The service may return fewer
	// results, including zero, with a next-page token.
	PageSize           types.Int64  `tfsdk:"page_size"`
	ProviderConfigData types.Object `tfsdk:"provider_config"`
}

func (ZeroOpsAgentsData) GetComplexFieldTypes(context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"zero_ops_agents": reflect.TypeFor[ZeroOpsAgentData](),
		"provider_config": reflect.TypeFor[ProviderConfigData](),
	}
}

func (m ZeroOpsAgentsData) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["page_size"] = attrs["page_size"].SetOptional()

	attrs["zero_ops_agents"] = attrs["zero_ops_agents"].SetComputed()
	attrs["provider_config"] = attrs["provider_config"].SetOptional()

	return attrs
}

type ZeroOpsAgentsDataSource struct {
	Client *autogen.DatabricksClient
}

func (r *ZeroOpsAgentsDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = autogen.GetDatabricksProductionName(dataSourcesName)
}

func (r *ZeroOpsAgentsDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	attrs, blocks := tfschema.DataSourceStructToSchemaMap(ctx, ZeroOpsAgentsData{}, nil)
	resp.Schema = schema.Schema{
		Description: "Terraform schema for Databricks ZeroOpsAgent",
		Attributes:  attrs,
		Blocks:      blocks,
	}
}

func (r *ZeroOpsAgentsDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	r.Client = autogen.ConfigureDataSource(req, resp)
}

func (r *ZeroOpsAgentsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	ctx = pluginfwcontext.SetUserAgentInDataSourceContext(ctx, dataSourcesName)

	var config ZeroOpsAgentsData
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var listRequest zeroops.ListZeroOpsAgentsRequest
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

	response, err := client.ZeroOps.ListZeroOpsAgentsAll(ctx, listRequest)
	if err != nil {
		resp.Diagnostics.AddError("failed to list zero_ops_agents", err.Error())
		return
	}

	var results = []attr.Value{}
	for _, item := range response {
		var zero_ops_agent ZeroOpsAgentData
		resp.Diagnostics.Append(converters.GoSdkToTfSdkStruct(ctx, item, &zero_ops_agent)...)
		if resp.Diagnostics.HasError() {
			return
		}
		zero_ops_agent.ProviderConfigData = config.ProviderConfigData

		results = append(results, zero_ops_agent.ToObjectValue(ctx))
	}

	config.ZeroOps = types.ListValueMust(ZeroOpsAgentData{}.Type(ctx), results)
	resp.Diagnostics.Append(resp.State.Set(ctx, config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(tfschema.PopulateProviderConfigInStateForDataSource(ctx, r.Client, config.ProviderConfigData, &resp.State)...)
}
