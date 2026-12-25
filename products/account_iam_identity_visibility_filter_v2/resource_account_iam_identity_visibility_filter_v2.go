// Code generated from OpenAPI specs by Databricks SDK Generator. DO NOT EDIT.

package account_iam_identity_visibility_filter_v2

import (
	"context"
	"fmt"
	"reflect"
	"strings"

	"github.com/databricks/databricks-sdk-go/apierr"
	"github.com/databricks/databricks-sdk-go/service/iamv2"
	"github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/autogen"
	pluginfwcommon "github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/common"
	pluginfwcontext "github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/context"
	"github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/converters"
	"github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/declarative"
	"github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/tfschema"
	"github.com/databricks/terraform-provider-databricks/internal/service/iamv2_tf"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/objectplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
)

const resourceName = "account_iam_identity_visibility_filter_v2"

var _ resource.ResourceWithConfigure = &IdentityVisibilityFilterResource{}

func ResourceIdentityVisibilityFilter() resource.Resource {
	return &IdentityVisibilityFilterResource{}
}

type IdentityVisibilityFilterResource struct {
	Client *autogen.DatabricksClient
}

// IdentityVisibilityFilter extends the main model with additional fields.
type IdentityVisibilityFilter struct {
	// Matches a group by its ID in your IdP.
	Exact types.Object `tfsdk:"exact"`
	// The ID to give the filter, which becomes the last part of its resource
	// name. If you leave it empty, Databricks generates one. It can't contain
	// `/`.
	IdentityVisibilityFilterId types.String `tfsdk:"identity_visibility_filter_id"`
	// The resource name of the filter, in the format
	// `accounts/{account_id}/identity-visibility-filters/{identity_visibility_filter_id}`.
	Name types.String `tfsdk:"name"`
	// The resource name of the account, in the format `accounts/{account_id}`.
	Parent types.String `tfsdk:"parent"`
	// Matches groups whose display name starts with a prefix.
	Prefix types.Object `tfsdk:"prefix"`
	// The type of principal the filter applies to. Set it to `GROUP`. Other
	// types aren't supported.
	PrincipalType types.String `tfsdk:"principal_type"`
	// Matches groups whose display name matches a regular expression.
	Regex types.Object `tfsdk:"regex"`
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in the extended
// IdentityVisibilityFilter struct. Container types (types.Map, types.List, types.Set) and
// object types (types.Object) do not carry the type information of their elements in the Go
// type system. This function provides a way to retrieve the type information of the elements in
// complex fields at runtime. The values of the map are the reflected types of the contained elements.
// They must be either primitive values from the plugin framework type system
// (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF SDK values.
func (m IdentityVisibilityFilter) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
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
// interfere with how the plugin framework retrieves and sets values in state. Thus, IdentityVisibilityFilter
// only implements ToObjectValue() and Type().
func (m IdentityVisibilityFilter) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{"exact": m.Exact,
			"identity_visibility_filter_id": m.IdentityVisibilityFilterId,
			"name":                          m.Name,
			"parent":                        m.Parent,
			"prefix":                        m.Prefix,
			"principal_type":                m.PrincipalType,
			"regex":                         m.Regex,
		},
	)
}

// Type returns the object type with attributes from both the embedded TFSDK model
// and contains additional fields.
func (m IdentityVisibilityFilter) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{"exact": iamv2_tf.ExactMatchRule{}.Type(ctx),
			"identity_visibility_filter_id": types.StringType,
			"name":                          types.StringType,
			"parent":                        types.StringType,
			"prefix":                        iamv2_tf.PrefixMatchRule{}.Type(ctx),
			"principal_type":                types.StringType,
			"regex":                         iamv2_tf.RegexMatchRule{}.Type(ctx),
		},
	}
}

// SyncFieldsDuringCreateOrUpdate copies values from the plan into the receiver,
// including both embedded model fields and additional fields. This method is called
// during create and update.
func (to *IdentityVisibilityFilter) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from IdentityVisibilityFilter) {
	if !from.Exact.IsNull() && !from.Exact.IsUnknown() {
		if toExact, ok := to.GetExact(ctx); ok {
			if fromExact, ok := from.GetExact(ctx); ok {
				// Recursively sync the fields of Exact
				toExact.SyncFieldsDuringCreateOrUpdate(ctx, fromExact)
				to.SetExact(ctx, toExact)
			}
		}
	}
	if !from.IdentityVisibilityFilterId.IsUnknown() {
		to.IdentityVisibilityFilterId = from.IdentityVisibilityFilterId
	}
	if !from.Parent.IsUnknown() {
		to.Parent = from.Parent
	}
	if !from.Prefix.IsNull() && !from.Prefix.IsUnknown() {
		if toPrefix, ok := to.GetPrefix(ctx); ok {
			if fromPrefix, ok := from.GetPrefix(ctx); ok {
				// Recursively sync the fields of Prefix
				toPrefix.SyncFieldsDuringCreateOrUpdate(ctx, fromPrefix)
				to.SetPrefix(ctx, toPrefix)
			}
		}
	}
	if !from.Regex.IsNull() && !from.Regex.IsUnknown() {
		if toRegex, ok := to.GetRegex(ctx); ok {
			if fromRegex, ok := from.GetRegex(ctx); ok {
				// Recursively sync the fields of Regex
				toRegex.SyncFieldsDuringCreateOrUpdate(ctx, fromRegex)
				to.SetRegex(ctx, toRegex)
			}
		}
	}
}

// SyncFieldsDuringRead copies values from the existing state into the receiver,
// including both embedded model fields and additional fields. This method is called
// during read.
func (to *IdentityVisibilityFilter) SyncFieldsDuringRead(ctx context.Context, from IdentityVisibilityFilter) {
	if !from.Exact.IsNull() && !from.Exact.IsUnknown() {
		if toExact, ok := to.GetExact(ctx); ok {
			if fromExact, ok := from.GetExact(ctx); ok {
				toExact.SyncFieldsDuringRead(ctx, fromExact)
				to.SetExact(ctx, toExact)
			}
		}
	}
	if !from.IdentityVisibilityFilterId.IsUnknown() {
		to.IdentityVisibilityFilterId = from.IdentityVisibilityFilterId
	}
	if !from.Parent.IsUnknown() {
		to.Parent = from.Parent
	}
	if !from.Prefix.IsNull() && !from.Prefix.IsUnknown() {
		if toPrefix, ok := to.GetPrefix(ctx); ok {
			if fromPrefix, ok := from.GetPrefix(ctx); ok {
				toPrefix.SyncFieldsDuringRead(ctx, fromPrefix)
				to.SetPrefix(ctx, toPrefix)
			}
		}
	}
	if !from.Regex.IsNull() && !from.Regex.IsUnknown() {
		if toRegex, ok := to.GetRegex(ctx); ok {
			if fromRegex, ok := from.GetRegex(ctx); ok {
				toRegex.SyncFieldsDuringRead(ctx, fromRegex)
				to.SetRegex(ctx, toRegex)
			}
		}
	}
}

func (m IdentityVisibilityFilter) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["exact"] = attrs["exact"].SetOptional()
	attrs["exact"] = attrs["exact"].(tfschema.SingleNestedAttributeBuilder).AddPlanModifier(objectplanmodifier.RequiresReplace()).(tfschema.AttributeBuilder)
	attrs["name"] = attrs["name"].SetComputed()
	attrs["name"] = attrs["name"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.UseStateForUnknown()).(tfschema.AttributeBuilder)
	attrs["prefix"] = attrs["prefix"].SetOptional()
	attrs["prefix"] = attrs["prefix"].(tfschema.SingleNestedAttributeBuilder).AddPlanModifier(objectplanmodifier.RequiresReplace()).(tfschema.AttributeBuilder)
	attrs["principal_type"] = attrs["principal_type"].SetRequired()
	attrs["principal_type"] = attrs["principal_type"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.RequiresReplace()).(tfschema.AttributeBuilder)
	attrs["regex"] = attrs["regex"].SetOptional()
	attrs["regex"] = attrs["regex"].(tfschema.SingleNestedAttributeBuilder).AddPlanModifier(objectplanmodifier.RequiresReplace()).(tfschema.AttributeBuilder)
	attrs["identity_visibility_filter_id"] = attrs["identity_visibility_filter_id"].SetComputed()
	attrs["identity_visibility_filter_id"] = attrs["identity_visibility_filter_id"].SetOptional()
	attrs["identity_visibility_filter_id"] = attrs["identity_visibility_filter_id"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.UseStateForUnknown()).(tfschema.AttributeBuilder)
	attrs["identity_visibility_filter_id"] = attrs["identity_visibility_filter_id"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.RequiresReplaceIf(tfschema.RequiresReplaceIfKnownChange, "", "")).(tfschema.AttributeBuilder)
	attrs["parent"] = attrs["parent"].SetRequired()
	attrs["parent"] = attrs["parent"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.UseStateForUnknown()).(tfschema.AttributeBuilder)
	attrs["parent"] = attrs["parent"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.RequiresReplaceIf(tfschema.RequiresReplaceIfKnownChange, "", "")).(tfschema.AttributeBuilder)

	attrs["name"] = attrs["name"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.UseStateForUnknown()).(tfschema.AttributeBuilder)
	return attrs
}

// GetExact returns the value of the Exact field in IdentityVisibilityFilter as
// a iamv2_tf.ExactMatchRule value.
// If the field is unknown or null, the boolean return value is false.
func (m *IdentityVisibilityFilter) GetExact(ctx context.Context) (iamv2_tf.ExactMatchRule, bool) {
	var e iamv2_tf.ExactMatchRule
	if m.Exact.IsNull() || m.Exact.IsUnknown() {
		return e, false
	}
	var v iamv2_tf.ExactMatchRule
	d := m.Exact.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetExact sets the value of the Exact field in IdentityVisibilityFilter.
func (m *IdentityVisibilityFilter) SetExact(ctx context.Context, v iamv2_tf.ExactMatchRule) {
	vs := v.ToObjectValue(ctx)
	m.Exact = vs
}

// GetPrefix returns the value of the Prefix field in IdentityVisibilityFilter as
// a iamv2_tf.PrefixMatchRule value.
// If the field is unknown or null, the boolean return value is false.
func (m *IdentityVisibilityFilter) GetPrefix(ctx context.Context) (iamv2_tf.PrefixMatchRule, bool) {
	var e iamv2_tf.PrefixMatchRule
	if m.Prefix.IsNull() || m.Prefix.IsUnknown() {
		return e, false
	}
	var v iamv2_tf.PrefixMatchRule
	d := m.Prefix.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetPrefix sets the value of the Prefix field in IdentityVisibilityFilter.
func (m *IdentityVisibilityFilter) SetPrefix(ctx context.Context, v iamv2_tf.PrefixMatchRule) {
	vs := v.ToObjectValue(ctx)
	m.Prefix = vs
}

// GetRegex returns the value of the Regex field in IdentityVisibilityFilter as
// a iamv2_tf.RegexMatchRule value.
// If the field is unknown or null, the boolean return value is false.
func (m *IdentityVisibilityFilter) GetRegex(ctx context.Context) (iamv2_tf.RegexMatchRule, bool) {
	var e iamv2_tf.RegexMatchRule
	if m.Regex.IsNull() || m.Regex.IsUnknown() {
		return e, false
	}
	var v iamv2_tf.RegexMatchRule
	d := m.Regex.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetRegex sets the value of the Regex field in IdentityVisibilityFilter.
func (m *IdentityVisibilityFilter) SetRegex(ctx context.Context, v iamv2_tf.RegexMatchRule) {
	vs := v.ToObjectValue(ctx)
	m.Regex = vs
}

func (r *IdentityVisibilityFilterResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = autogen.GetDatabricksProductionName(resourceName)
}

func (r *IdentityVisibilityFilterResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	attrs, blocks := tfschema.ResourceStructToSchemaMap(ctx, IdentityVisibilityFilter{}, nil)
	resp.Schema = schema.Schema{
		Description: "Terraform schema for Databricks account_iam_identity_visibility_filter_v2",
		Attributes:  attrs,
		Blocks:      blocks,
	}
}

func (r *IdentityVisibilityFilterResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.Client = autogen.ConfigureResource(req, resp)
}

func (r *IdentityVisibilityFilterResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	ctx = pluginfwcontext.SetUserAgentInResourceContext(ctx, resourceName)

	var plan IdentityVisibilityFilter
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var identity_visibility_filter iamv2.IdentityVisibilityFilter

	resp.Diagnostics.Append(converters.TfSdkToGoSdkStruct(ctx, plan, &identity_visibility_filter)...)
	if resp.Diagnostics.HasError() {
		return
	}

	createRequest := iamv2.CreateIdentityVisibilityFilterRequest{
		IdentityVisibilityFilter:   identity_visibility_filter,
		Parent:                     plan.Parent.ValueString(),
		IdentityVisibilityFilterId: plan.IdentityVisibilityFilterId.ValueString(),
	}

	client, clientDiags := r.Client.GetAccountClient()

	resp.Diagnostics.Append(clientDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	response, err := client.IamV2.CreateIdentityVisibilityFilter(ctx, createRequest)
	if err != nil {
		resp.Diagnostics.AddError("failed to create account_iam_identity_visibility_filter_v2", err.Error())
		return
	}

	var newState IdentityVisibilityFilter

	resp.Diagnostics.Append(converters.GoSdkToTfSdkStruct(ctx, response, &newState)...)

	if resp.Diagnostics.HasError() {
		return
	}

	newState.SyncFieldsDuringCreateOrUpdate(ctx, plan)

	resp.Diagnostics.Append(resp.State.Set(ctx, newState)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if !resp.Diagnostics.HasError() {
		resp.Diagnostics.Append(resp.Private.SetKey(ctx, tfschema.CreationInputsAppliedKey, []byte("true"))...)
	}
}

func (r *IdentityVisibilityFilterResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	ctx = pluginfwcontext.SetUserAgentInResourceContext(ctx, resourceName)

	var existingState IdentityVisibilityFilter
	resp.Diagnostics.Append(req.State.Get(ctx, &existingState)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var readRequest iamv2.GetIdentityVisibilityFilterRequest
	resp.Diagnostics.Append(converters.TfSdkToGoSdkStruct(ctx, existingState, &readRequest)...)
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
		if apierr.IsMissing(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("failed to get account_iam_identity_visibility_filter_v2", err.Error())
		return
	}

	var newState IdentityVisibilityFilter
	resp.Diagnostics.Append(converters.GoSdkToTfSdkStruct(ctx, response, &newState)...)
	if resp.Diagnostics.HasError() {
		return
	}

	newState.SyncFieldsDuringRead(ctx, existingState)

	resp.Diagnostics.Append(resp.State.Set(ctx, newState)...)
}

func (r *IdentityVisibilityFilterResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	if tfschema.AdoptImportedCreateFields(ctx, req, resp, "identity_visibility_filter_id", "parent") {
		if !resp.Diagnostics.HasError() {
			resp.Diagnostics.Append(resp.Private.SetKey(ctx, tfschema.CreationInputsAppliedKey, []byte("true"))...)
		}
		return
	}
	// VARIANT_IMMUTABLE resources do not support updates - all changes require replacement.
	resp.Diagnostics.AddError("Update not supported", "This resource does not support updates. All changes require replacement.")
}

func (r *IdentityVisibilityFilterResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	ctx = pluginfwcontext.SetUserAgentInResourceContext(ctx, resourceName)

	var state IdentityVisibilityFilter
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var deleteRequest iamv2.DeleteIdentityVisibilityFilterRequest
	resp.Diagnostics.Append(converters.TfSdkToGoSdkStruct(ctx, state, &deleteRequest)...)
	if resp.Diagnostics.HasError() {
		return
	}

	client, clientDiags := r.Client.GetAccountClient()

	resp.Diagnostics.Append(clientDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	err := client.IamV2.DeleteIdentityVisibilityFilter(ctx, deleteRequest)
	if !declarative.IsDeleteError(err) {
		err = nil
	}
	if err != nil && !apierr.IsMissing(err) {
		resp.Diagnostics.AddError("failed to delete account_iam_identity_visibility_filter_v2", err.Error())
		return
	}

}

var _ resource.ResourceWithImportState = &IdentityVisibilityFilterResource{}

func (r *IdentityVisibilityFilterResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts := strings.Split(req.ID, ",")

	if len(parts) != 1 || parts[0] == "" {
		resp.Diagnostics.AddError(
			"Unexpected Import Identifier",
			fmt.Sprintf(
				"Expected import identifier with format: name. Got: %q",
				req.ID,
			),
		)
		return
	}

	name := parts[0]
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("name"), name)...)
}
