// Code generated from OpenAPI specs by Databricks SDK Generator. DO NOT EDIT.

package disaster_recovery_stable_url

import (
	"context"
	"reflect"

	"github.com/databricks/databricks-sdk-go/service/disasterrecovery"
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

const dataSourceName = "disaster_recovery_stable_url"

var _ datasource.DataSourceWithConfigure = &StableUrlDataSource{}

func DataSourceStableUrl() datasource.DataSource {
	return &StableUrlDataSource{}
}

type StableUrlDataSource struct {
	Client *autogen.DatabricksClient
}

// StableUrlData extends the main model with additional fields.
type StableUrlData struct {
	// The workspace this stable URL currently routes to. Set to
	// `initial_workspace_id` at creation, advanced to the failover group's
	// primary while attached (including across a failover), and preserved when
	// the stable URL is detached from its failover group. Read this to see
	// where an unattached stable URL points: after a failover followed by a
	// detach it reflects the post-failover primary, not `initial_workspace_id`.
	EffectiveWorkspaceId types.String `tfsdk:"effective_workspace_id"`
	// Fully qualified resource name of the FailoverGroup this stable URL is
	// currently linked to, in the format
	// `accounts/{account_id}/failover-groups/{failover_group_id}`. Empty when
	// the stable URL is not attached to any failover group.
	FailoverGroupName types.String `tfsdk:"failover_group_name"`
	// The workspace this stable URL is initially bound to. Used only in Create
	// requests to associate the stable URL with a workspace. Not returned in
	// responses.
	InitialWorkspaceId types.String `tfsdk:"initial_workspace_id"`
	// Fully qualified resource name. Format:
	// accounts/{account_id}/stable-urls/{stable_url_id}. The server builds the
	// name from `stable_url_id` on create and ignores any value set in the
	// create request.
	Name types.String `tfsdk:"name"`
	// The stable workspace ID for this stable URL. Generated on creation and
	// immutable thereafter; identifies the URL across failovers and is the same
	// value embedded in the `url` (as the `w=` query parameter for SPOG URLs,
	// or in the `conn-<id>` hostname for Private-Link URLs).
	StableWorkspaceId types.String `tfsdk:"stable_workspace_id"`
	// The stable URL endpoint. Generated on creation and immutable thereafter.
	// For non-Private-Link workspaces this is
	// `https://<spog_host>/?w=<connection_id>`. For Private-Link workspaces
	// this is the per-connection hostname.
	Url types.String `tfsdk:"url"`
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in the extended
// StableUrlData struct. Container types (types.Map, types.List, types.Set) and
// object types (types.Object) do not carry the type information of their elements in the Go
// type system. This function provides a way to retrieve the type information of the elements in
// complex fields at runtime. The values of the map are the reflected types of the contained elements.
// They must be either primitive values from the plugin framework type system
// (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF SDK values.
func (m StableUrlData) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// ToObjectValue returns the object value for the resource, combining attributes from the
// embedded TFSDK model and contains additional fields.
//
// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, StableUrlData
// only implements ToObjectValue() and Type().
func (m StableUrlData) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"effective_workspace_id": m.EffectiveWorkspaceId,
			"failover_group_name":    m.FailoverGroupName,
			"initial_workspace_id":   m.InitialWorkspaceId,
			"name":                   m.Name,
			"stable_workspace_id":    m.StableWorkspaceId,
			"url":                    m.Url,
		},
	)
}

// Type returns the object type with attributes from both the embedded TFSDK model
// and contains additional fields.
func (m StableUrlData) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"effective_workspace_id": types.StringType,
			"failover_group_name":    types.StringType,
			"initial_workspace_id":   types.StringType,
			"name":                   types.StringType,
			"stable_workspace_id":    types.StringType,
			"url":                    types.StringType,
		},
	}
}

func (m StableUrlData) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["effective_workspace_id"] = attrs["effective_workspace_id"].SetComputed()
	attrs["failover_group_name"] = attrs["failover_group_name"].SetComputed()
	attrs["initial_workspace_id"] = attrs["initial_workspace_id"].SetComputed()
	attrs["name"] = attrs["name"].SetRequired()
	attrs["stable_workspace_id"] = attrs["stable_workspace_id"].SetComputed()
	attrs["url"] = attrs["url"].SetComputed()

	return attrs
}

func (r *StableUrlDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = autogen.GetDatabricksProductionName(dataSourceName)
}

func (r *StableUrlDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	attrs, blocks := tfschema.DataSourceStructToSchemaMap(ctx, StableUrlData{}, nil)
	resp.Schema = schema.Schema{
		Description: "Terraform schema for Databricks StableUrl",
		Attributes:  attrs,
		Blocks:      blocks,
	}
}

func (r *StableUrlDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	r.Client = autogen.ConfigureDataSource(req, resp)
}

func (r *StableUrlDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	ctx = pluginfwcontext.SetUserAgentInDataSourceContext(ctx, dataSourceName)

	var config StableUrlData
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var readRequest disasterrecovery.GetStableUrlRequest
	resp.Diagnostics.Append(converters.TfSdkToGoSdkStruct(ctx, config, &readRequest)...)
	if resp.Diagnostics.HasError() {
		return
	}

	client, clientDiags := r.Client.GetAccountClient()

	resp.Diagnostics.Append(clientDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	response, err := client.DisasterRecovery.GetStableUrl(ctx, readRequest)
	if err != nil {
		resp.Diagnostics.AddError("failed to get disaster_recovery_stable_url", err.Error())
		return
	}

	var newState StableUrlData
	resp.Diagnostics.Append(converters.GoSdkToTfSdkStruct(ctx, response, &newState)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, newState)...)
}
