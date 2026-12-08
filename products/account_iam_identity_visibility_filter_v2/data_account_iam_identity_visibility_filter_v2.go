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
	"github.com/databricks/terraform-provider-databricks/internal/service/iamv2_tf"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
)

const dataSourceName = "account_iam_identity_visibility_filter_v2"

var _ datasource.DataSourceWithConfigure = &IdentityVisibilityFilterDataSource{}

func DataSourceIdentityVisibilityFilter() datasource.DataSource {
	return &IdentityVisibilityFilterDataSource{}
}

type IdentityVisibilityFilterDataSource struct {
	Client *autogen.DatabricksClient
}

// IdentityVisibilityFilterData extends the main model with additional fields.
type IdentityVisibilityFilterData struct {
	// Matches a group by its ID in your IdP.
	Exact types.Object `tfsdk:"exact"`
	// The resource name of the filter, in the format
	// `accounts/{account_id}/identity-visibility-filters/{identity_visibility_filter_id}`.
	Name types.String `tfsdk:"name"`
	// Matches groups whose display name starts with a prefix.
	Prefix types.Object `tfsdk:"prefix"`
	// The type of principal the filter applies to. Set it to `GROUP`. Other
	// types aren't supported.
	PrincipalType types.String `tfsdk:"principal_type"`
	// Matches groups whose display name matches a regular expression.
	Regex types.Object `tfsdk:"regex"`
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in the extended
// IdentityVisibilityFilterData struct. Container types (types.Map, types.List, types.Set) and
// object types (types.Object) do not carry the type information of their elements in the Go
// type system. This function provides a way to retrieve the type information of the elements in
// complex fields at runtime. The values of the map are the reflected types of the contained elements.
// They must be either primitive values from the plugin framework type system
// (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF SDK values.
func (m IdentityVisibilityFilterData) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"exact":  reflect.TypeFor[iamv2_tf.ExactMatchRule](),
		"prefix": reflect.TypeFor[iamv2_tf.PrefixMatchRule](),
		"regex":  reflect.TypeFor[iamv2_tf.RegexMatchRule](),
	}
}

// ToObjectValue returns the object value for the resource, combining attributes from the
// embedded TFSDK model and contains additional fields.
//
// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, IdentityVisibilityFilterData
// only implements ToObjectValue() and Type().
func (m IdentityVisibilityFilterData) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"exact":          m.Exact,
			"name":           m.Name,
			"prefix":         m.Prefix,
			"principal_type": m.PrincipalType,
			"regex":          m.Regex,
		},
	)
}

// Type returns the object type with attributes from both the embedded TFSDK model
// and contains additional fields.
func (m IdentityVisibilityFilterData) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"exact":          iamv2_tf.ExactMatchRule{}.Type(ctx),
			"name":           types.StringType,
			"prefix":         iamv2_tf.PrefixMatchRule{}.Type(ctx),
			"principal_type": types.StringType,
			"regex":          iamv2_tf.RegexMatchRule{}.Type(ctx),
		},
	}
}

func (m IdentityVisibilityFilterData) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["exact"] = attrs["exact"].SetComputed()
	attrs["name"] = attrs["name"].SetRequired()
	attrs["prefix"] = attrs["prefix"].SetComputed()
	attrs["principal_type"] = attrs["principal_type"].SetComputed()
	attrs["regex"] = attrs["regex"].SetComputed()

	return attrs
}

func (r *IdentityVisibilityFilterDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = autogen.GetDatabricksProductionName(dataSourceName)
}

func (r *IdentityVisibilityFilterDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	attrs, blocks := tfschema.DataSourceStructToSchemaMap(ctx, IdentityVisibilityFilterData{}, nil)
	resp.Schema = schema.Schema{
		Description: "Terraform schema for Databricks IdentityVisibilityFilter",
		Attributes:  attrs,
		Blocks:      blocks,
	}
}

func (r *IdentityVisibilityFilterDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	r.Client = autogen.ConfigureDataSource(req, resp)
}

func (r *IdentityVisibilityFilterDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	ctx = pluginfwcontext.SetUserAgentInDataSourceContext(ctx, dataSourceName)

	var config IdentityVisibilityFilterData
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var readRequest iamv2.GetIdentityVisibilityFilterRequest
	resp.Diagnostics.Append(converters.TfSdkToGoSdkStruct(ctx, config, &readRequest)...)
	if resp.Diagnostics.HasError() {
		return
	}

	client, clientDiags := r.Client.GetAccountClient()

	resp.Diagnostics.Append(clientDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	response, err := client.IamV2.GetIdentityVisibilityFilter(ctx, readRequest)
	if err != nil {
		resp.Diagnostics.AddError("failed to get account_iam_identity_visibility_filter_v2", err.Error())
		return
	}

	var newState IdentityVisibilityFilterData
	resp.Diagnostics.Append(converters.GoSdkToTfSdkStruct(ctx, response, &newState)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, newState)...)
}
