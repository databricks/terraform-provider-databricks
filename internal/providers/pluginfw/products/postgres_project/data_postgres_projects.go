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
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
)

const dataSourcesName = "postgres_projects"

var _ datasource.DataSourceWithConfigure = &ProjectsDataSource{}

func DataSourceProjects() datasource.DataSource {
	return &ProjectsDataSource{}
}

// ProjectsData extends the main model with additional fields.
type ProjectsData struct {
	Postgres types.List `tfsdk:"projects"`
	// The requested number of projects in one page. Cannot be negative. If not
	// set or 0, the default is 10. A value above 100 is lowered to 100 without
	// an error. A page can contain fewer projects, or none, while
	// `next_page_token` is set; keep reading pages until `next_page_token` is
	// empty. A page can contain more projects than this number when several
	// projects were created at the same time.
	PageSize types.Int64 `tfsdk:"page_size"`
	// Whether to include soft-deleted projects in the response. When true,
	// soft-deleted projects are included alongside active projects.
	// Hard-deleted and already-purged projects are never returned.
	ShowDeleted        types.Bool   `tfsdk:"show_deleted"`
	ProviderConfigData types.Object `tfsdk:"provider_config"`
}

func (ProjectsData) GetComplexFieldTypes(context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"projects":        reflect.TypeFor[ProjectData](),
		"provider_config": reflect.TypeFor[ProviderConfigData](),
	}
}

func (m ProjectsData) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["page_size"] = attrs["page_size"].SetOptional()
	attrs["show_deleted"] = attrs["show_deleted"].SetOptional()

	attrs["projects"] = attrs["projects"].SetComputed()
	attrs["provider_config"] = attrs["provider_config"].SetOptional()

	return attrs
}

type ProjectsDataSource struct {
	Client *autogen.DatabricksClient
}

func (r *ProjectsDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = autogen.GetDatabricksProductionName(dataSourcesName)
}

func (r *ProjectsDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	attrs, blocks := tfschema.DataSourceStructToSchemaMap(ctx, ProjectsData{}, nil)
	resp.Schema = schema.Schema{
		Description: "Terraform schema for Databricks Project",
		Attributes:  attrs,
		Blocks:      blocks,
	}
}

func (r *ProjectsDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	r.Client = autogen.ConfigureDataSource(req, resp)
}

func (r *ProjectsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	ctx = pluginfwcontext.SetUserAgentInDataSourceContext(ctx, dataSourcesName)

	var config ProjectsData
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var listRequest postgres.ListProjectsRequest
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

	response, err := client.Postgres.ListProjectsAll(ctx, listRequest)
	if err != nil {
		resp.Diagnostics.AddError("failed to list postgres_projects", err.Error())
		return
	}

	var results = []attr.Value{}
	for _, item := range response {
		var project ProjectData
		resp.Diagnostics.Append(converters.GoSdkToTfSdkStruct(ctx, item, &project)...)
		if resp.Diagnostics.HasError() {
			return
		}
		project.ProviderConfigData = config.ProviderConfigData

		results = append(results, project.ToObjectValue(ctx))
	}

	config.Postgres = types.ListValueMust(ProjectData{}.Type(ctx), results)
	resp.Diagnostics.Append(resp.State.Set(ctx, config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(tfschema.PopulateProviderConfigInStateForDataSource(ctx, r.Client, config.ProviderConfigData, &resp.State)...)
}
