// Code generated from OpenAPI specs by Databricks SDK Generator. DO NOT EDIT.

package account_iam_identity_visibility_filter_v2

import (
	"context"
	"reflect"

	"github.com/databricks/databricks-sdk-go/service/iamv2"
	"github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/autogen"
	pluginfwcontext "github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/context"
	"github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/converters"
	"github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/tfschema"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const dataSourcesName = "account_iam_identity_visibility_filters_v2"

var _ datasource.DataSourceWithConfigure = &IdentityVisibilityFiltersDataSource{}

func DataSourceIdentityVisibilityFilters() datasource.DataSource {
	return &IdentityVisibilityFiltersDataSource{}
}

// IdentityVisibilityFiltersData extends the main model with additional fields.
type IdentityVisibilityFiltersData struct {
	AccountIamV2 types.List `tfsdk:"identity_visibility_filters"`
	// The maximum number of filters to return, up to 1000. The default is 100.
	// A page can contain fewer filters.
	PageSize types.Int64 `tfsdk:"page_size"`
	// The resource name of the account, in the format `accounts/{account_id}`.
	Parent types.String `tfsdk:"parent"`
}

func (IdentityVisibilityFiltersData) GetComplexFieldTypes(context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"identity_visibility_filters": reflect.TypeFor[IdentityVisibilityFilterData](),
	}
}

func (m IdentityVisibilityFiltersData) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["parent"] = attrs["parent"].SetRequired()
	attrs["page_size"] = attrs["page_size"].SetOptional()

	attrs["identity_visibility_filters"] = attrs["identity_visibility_filters"].SetComputed()
	return attrs
}

type IdentityVisibilityFiltersDataSource struct {
	Client *autogen.DatabricksClient
}

func (r *IdentityVisibilityFiltersDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = autogen.GetDatabricksProductionName(dataSourcesName)
}

func (r *IdentityVisibilityFiltersDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	attrs, blocks := tfschema.DataSourceStructToSchemaMap(ctx, IdentityVisibilityFiltersData{}, nil)
	resp.Schema = schema.Schema{
		Description: "Terraform schema for Databricks IdentityVisibilityFilter",
		Attributes:  attrs,
		Blocks:      blocks,
	}
}

func (r *IdentityVisibilityFiltersDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	r.Client = autogen.ConfigureDataSource(req, resp)
}

func (r *IdentityVisibilityFiltersDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	ctx = pluginfwcontext.SetUserAgentInDataSourceContext(ctx, dataSourcesName)

	var config IdentityVisibilityFiltersData
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var listRequest iamv2.ListIdentityVisibilityFiltersRequest
	resp.Diagnostics.Append(converters.TfSdkToGoSdkStruct(ctx, config, &listRequest)...)
	if resp.Diagnostics.HasError() {
		return
	}

	client, clientDiags := r.Client.GetAccountClient()

	resp.Diagnostics.Append(clientDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	response, err := client.IamV2.ListIdentityVisibilityFiltersAll(ctx, listRequest)
	if err != nil {
		resp.Diagnostics.AddError("failed to list account_iam_identity_visibility_filters_v2", err.Error())
		return
	}

	var results = []attr.Value{}
	for _, item := range response {
		var identity_visibility_filter IdentityVisibilityFilterData
		resp.Diagnostics.Append(converters.GoSdkToTfSdkStruct(ctx, item, &identity_visibility_filter)...)
		if resp.Diagnostics.HasError() {
			return
		}
		results = append(results, identity_visibility_filter.ToObjectValue(ctx))
	}

	config.AccountIamV2 = types.ListValueMust(IdentityVisibilityFilterData{}.Type(ctx), results)
	resp.Diagnostics.Append(resp.State.Set(ctx, config)...)
}
