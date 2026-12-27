// Code generated from OpenAPI specs by Databricks SDK Generator. DO NOT EDIT.
/*
These generated types are for terraform plugin framework to interact with the terraform state conveniently.

These types follow the same structure as the types in go-sdk.
The only difference is that the primitive types are no longer using the go-native types, but with tfsdk types.
Plus the json tags get converted into tfsdk tags.
We use go-native types for lists and maps intentionally for the ease for converting these types into the go-sdk types.
*/

package tags_tf

import (
	"context"
	"reflect"

	pluginfwcommon "github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/common"
	"github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/tfschema"

	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
)

type CreateTagAssignmentRequest_SdkV2 struct {
	TagAssignment types.List `tfsdk:"tag_assignment"`
}

func (to *CreateTagAssignmentRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from CreateTagAssignmentRequest_SdkV2) {
	if !from.TagAssignment.IsNull() && !from.TagAssignment.IsUnknown() {
		if toTagAssignment, ok := to.GetTagAssignment(ctx); ok {
			if fromTagAssignment, ok := from.GetTagAssignment(ctx); ok {
				// Recursively sync the fields of TagAssignment
				toTagAssignment.SyncFieldsDuringCreateOrUpdate(ctx, fromTagAssignment)
				to.SetTagAssignment(ctx, toTagAssignment)
			}
		}
	}
}

func (to *CreateTagAssignmentRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from CreateTagAssignmentRequest_SdkV2) {
	if !from.TagAssignment.IsNull() && !from.TagAssignment.IsUnknown() {
		if toTagAssignment, ok := to.GetTagAssignment(ctx); ok {
			if fromTagAssignment, ok := from.GetTagAssignment(ctx); ok {
				toTagAssignment.SyncFieldsDuringRead(ctx, fromTagAssignment)
				to.SetTagAssignment(ctx, toTagAssignment)
			}
		}
	}
}

func (m CreateTagAssignmentRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["tag_assignment"] = attrs["tag_assignment"].SetRequired()
	attrs["tag_assignment"] = attrs["tag_assignment"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in CreateTagAssignmentRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m CreateTagAssignmentRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"tag_assignment": reflect.TypeFor[TagAssignment_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, CreateTagAssignmentRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m CreateTagAssignmentRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"tag_assignment": m.TagAssignment,
		})
}

// Type implements basetypes.ObjectValuable.
func (m CreateTagAssignmentRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"tag_assignment": basetypes.ListType{
				ElemType: TagAssignment_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetTagAssignment returns the value of the TagAssignment field in CreateTagAssignmentRequest_SdkV2 as
// a TagAssignment_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *CreateTagAssignmentRequest_SdkV2) GetTagAssignment(ctx context.Context) (TagAssignment_SdkV2, bool) {
	var e TagAssignment_SdkV2
	if m.TagAssignment.IsNull() || m.TagAssignment.IsUnknown() {
		return e, false
	}
	var v []TagAssignment_SdkV2
	d := m.TagAssignment.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetTagAssignment sets the value of the TagAssignment field in CreateTagAssignmentRequest_SdkV2.
func (m *CreateTagAssignmentRequest_SdkV2) SetTagAssignment(ctx context.Context, v TagAssignment_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["tag_assignment"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.TagAssignment = types.ListValueMust(t, vs)
}

type CreateTagPolicyRequest_SdkV2 struct {
	TagPolicy types.List `tfsdk:"tag_policy"`
}

func (to *CreateTagPolicyRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from CreateTagPolicyRequest_SdkV2) {
	if !from.TagPolicy.IsNull() && !from.TagPolicy.IsUnknown() {
		if toTagPolicy, ok := to.GetTagPolicy(ctx); ok {
			if fromTagPolicy, ok := from.GetTagPolicy(ctx); ok {
				// Recursively sync the fields of TagPolicy
				toTagPolicy.SyncFieldsDuringCreateOrUpdate(ctx, fromTagPolicy)
				to.SetTagPolicy(ctx, toTagPolicy)
			}
		}
	}
}

func (to *CreateTagPolicyRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from CreateTagPolicyRequest_SdkV2) {
	if !from.TagPolicy.IsNull() && !from.TagPolicy.IsUnknown() {
		if toTagPolicy, ok := to.GetTagPolicy(ctx); ok {
			if fromTagPolicy, ok := from.GetTagPolicy(ctx); ok {
				toTagPolicy.SyncFieldsDuringRead(ctx, fromTagPolicy)
				to.SetTagPolicy(ctx, toTagPolicy)
			}
		}
	}
}

func (m CreateTagPolicyRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["tag_policy"] = attrs["tag_policy"].SetRequired()
	attrs["tag_policy"] = attrs["tag_policy"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in CreateTagPolicyRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m CreateTagPolicyRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"tag_policy": reflect.TypeFor[TagPolicy_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, CreateTagPolicyRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m CreateTagPolicyRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"tag_policy": m.TagPolicy,
		})
}

// Type implements basetypes.ObjectValuable.
func (m CreateTagPolicyRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"tag_policy": basetypes.ListType{
				ElemType: TagPolicy_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetTagPolicy returns the value of the TagPolicy field in CreateTagPolicyRequest_SdkV2 as
// a TagPolicy_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *CreateTagPolicyRequest_SdkV2) GetTagPolicy(ctx context.Context) (TagPolicy_SdkV2, bool) {
	var e TagPolicy_SdkV2
	if m.TagPolicy.IsNull() || m.TagPolicy.IsUnknown() {
		return e, false
	}
	var v []TagPolicy_SdkV2
	d := m.TagPolicy.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetTagPolicy sets the value of the TagPolicy field in CreateTagPolicyRequest_SdkV2.
func (m *CreateTagPolicyRequest_SdkV2) SetTagPolicy(ctx context.Context, v TagPolicy_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["tag_policy"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.TagPolicy = types.ListValueMust(t, vs)
}

type DeleteTagAssignmentRequest_SdkV2 struct {
	// The identifier of the entity to which the tag is assigned. For apps, the
	// entity_id is the app name
	EntityId types.String `tfsdk:"-"`
	// The type of entity to which the tag is assigned. Allowed values are apps,
	// dashboards, geniespaces, notebooks
	EntityType types.String `tfsdk:"-"`
	// The key of the tag. The characters , . : / - = and leading/trailing
	// spaces are not allowed
	TagKey types.String `tfsdk:"-"`
}

func (to *DeleteTagAssignmentRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from DeleteTagAssignmentRequest_SdkV2) {
}

func (to *DeleteTagAssignmentRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from DeleteTagAssignmentRequest_SdkV2) {
}

func (m DeleteTagAssignmentRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["entity_type"] = attrs["entity_type"].SetRequired()
	attrs["entity_id"] = attrs["entity_id"].SetRequired()
	attrs["tag_key"] = attrs["tag_key"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in DeleteTagAssignmentRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m DeleteTagAssignmentRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, DeleteTagAssignmentRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m DeleteTagAssignmentRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"entity_id":   m.EntityId,
			"entity_type": m.EntityType,
			"tag_key":     m.TagKey,
		})
}

// Type implements basetypes.ObjectValuable.
func (m DeleteTagAssignmentRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"entity_id":   types.StringType,
			"entity_type": types.StringType,
			"tag_key":     types.StringType,
		},
	}
}

type DeleteTagPolicyRequest_SdkV2 struct {
	// The key of the governed tag whose policy to delete.
	TagKey types.String `tfsdk:"-"`
}

func (to *DeleteTagPolicyRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from DeleteTagPolicyRequest_SdkV2) {
}

func (to *DeleteTagPolicyRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from DeleteTagPolicyRequest_SdkV2) {
}

func (m DeleteTagPolicyRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["tag_key"] = attrs["tag_key"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in DeleteTagPolicyRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m DeleteTagPolicyRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, DeleteTagPolicyRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m DeleteTagPolicyRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"tag_key": m.TagKey,
		})
}

// Type implements basetypes.ObjectValuable.
func (m DeleteTagPolicyRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"tag_key": types.StringType,
		},
	}
}

type GetTagAssignmentRequest_SdkV2 struct {
	// The identifier of the entity to which the tag is assigned. For apps, the
	// entity_id is the app name
	EntityId types.String `tfsdk:"-"`
	// The type of entity to which the tag is assigned. Allowed values are apps,
	// dashboards, geniespaces, notebooks
	EntityType types.String `tfsdk:"-"`
	// The key of the tag. The characters , . : / - = and leading/trailing
	// spaces are not allowed
	TagKey types.String `tfsdk:"-"`
}

func (to *GetTagAssignmentRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from GetTagAssignmentRequest_SdkV2) {
}

func (to *GetTagAssignmentRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from GetTagAssignmentRequest_SdkV2) {
}

func (m GetTagAssignmentRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["entity_type"] = attrs["entity_type"].SetRequired()
	attrs["entity_id"] = attrs["entity_id"].SetRequired()
	attrs["tag_key"] = attrs["tag_key"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in GetTagAssignmentRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m GetTagAssignmentRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, GetTagAssignmentRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m GetTagAssignmentRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"entity_id":   m.EntityId,
			"entity_type": m.EntityType,
			"tag_key":     m.TagKey,
		})
}

// Type implements basetypes.ObjectValuable.
func (m GetTagAssignmentRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"entity_id":   types.StringType,
			"entity_type": types.StringType,
			"tag_key":     types.StringType,
		},
	}
}

type GetTagPolicyRequest_SdkV2 struct {
	// The key of the governed tag whose policy to get.
	TagKey types.String `tfsdk:"-"`
}

func (to *GetTagPolicyRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from GetTagPolicyRequest_SdkV2) {
}

func (to *GetTagPolicyRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from GetTagPolicyRequest_SdkV2) {
}

func (m GetTagPolicyRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["tag_key"] = attrs["tag_key"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in GetTagPolicyRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m GetTagPolicyRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, GetTagPolicyRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m GetTagPolicyRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"tag_key": m.TagKey,
		})
}

// Type implements basetypes.ObjectValuable.
func (m GetTagPolicyRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"tag_key": types.StringType,
		},
	}
}

type ListTagAssignmentsRequest_SdkV2 struct {
	// The identifier of the entity to which the tag is assigned. For apps, the
	// entity_id is the app name
	EntityId types.String `tfsdk:"-"`
	// The type of entity to which the tag is assigned. Allowed values are apps,
	// dashboards, geniespaces, notebooks
	EntityType types.String `tfsdk:"-"`
	// Optional. Maximum number of tag assignments to return in a single page
	PageSize types.Int64 `tfsdk:"-"`
	// Pagination token to go to the next page of tag assignments. Requests
	// first page if absent.
	PageToken types.String `tfsdk:"-"`
}

func (to *ListTagAssignmentsRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListTagAssignmentsRequest_SdkV2) {
}

func (to *ListTagAssignmentsRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ListTagAssignmentsRequest_SdkV2) {
}

func (m ListTagAssignmentsRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["entity_type"] = attrs["entity_type"].SetRequired()
	attrs["entity_id"] = attrs["entity_id"].SetRequired()
	attrs["page_size"] = attrs["page_size"].SetOptional()
	attrs["page_token"] = attrs["page_token"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListTagAssignmentsRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListTagAssignmentsRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListTagAssignmentsRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m ListTagAssignmentsRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"entity_id":   m.EntityId,
			"entity_type": m.EntityType,
			"page_size":   m.PageSize,
			"page_token":  m.PageToken,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListTagAssignmentsRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"entity_id":   types.StringType,
			"entity_type": types.StringType,
			"page_size":   types.Int64Type,
			"page_token":  types.StringType,
		},
	}
}

type ListTagAssignmentsResponse_SdkV2 struct {
	// Pagination token to request the next page of tag assignments
	NextPageToken types.String `tfsdk:"next_page_token"`

	TagAssignments types.List `tfsdk:"tag_assignments"`
}

func (to *ListTagAssignmentsResponse_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListTagAssignmentsResponse_SdkV2) {
	if !from.TagAssignments.IsNull() && !from.TagAssignments.IsUnknown() && to.TagAssignments.IsNull() && len(from.TagAssignments.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for TagAssignments, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.TagAssignments = from.TagAssignments
	}
	if !from.TagAssignments.IsNull() && !from.TagAssignments.IsUnknown() {
		if toTagAssignments, ok := to.GetTagAssignments(ctx); ok {
			if fromTagAssignments, ok := from.GetTagAssignments(ctx); ok {
				// Recursively sync the fields of each TagAssignments element by position.
				for i := range toTagAssignments {
					if i < len(fromTagAssignments) {
						toTagAssignments[i].SyncFieldsDuringCreateOrUpdate(ctx, fromTagAssignments[i])
					}
				}
				to.SetTagAssignments(ctx, toTagAssignments)
			}
		}
	}
}

func (to *ListTagAssignmentsResponse_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ListTagAssignmentsResponse_SdkV2) {
	if !from.TagAssignments.IsNull() && !from.TagAssignments.IsUnknown() && to.TagAssignments.IsNull() && len(from.TagAssignments.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for TagAssignments, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.TagAssignments = from.TagAssignments
	}
	if !from.TagAssignments.IsNull() && !from.TagAssignments.IsUnknown() {
		if toTagAssignments, ok := to.GetTagAssignments(ctx); ok {
			if fromTagAssignments, ok := from.GetTagAssignments(ctx); ok {
				for i := range toTagAssignments {
					if i < len(fromTagAssignments) {
						toTagAssignments[i].SyncFieldsDuringRead(ctx, fromTagAssignments[i])
					}
				}
				to.SetTagAssignments(ctx, toTagAssignments)
			}
		}
	}
}

func (m ListTagAssignmentsResponse_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["next_page_token"] = attrs["next_page_token"].SetOptional()
	attrs["tag_assignments"] = attrs["tag_assignments"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListTagAssignmentsResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListTagAssignmentsResponse_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"tag_assignments": reflect.TypeFor[TagAssignment_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListTagAssignmentsResponse_SdkV2
// only implements ToObjectValue() and Type().
func (m ListTagAssignmentsResponse_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"next_page_token": m.NextPageToken,
			"tag_assignments": m.TagAssignments,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListTagAssignmentsResponse_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"next_page_token": types.StringType,
			"tag_assignments": basetypes.ListType{
				ElemType: TagAssignment_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetTagAssignments returns the value of the TagAssignments field in ListTagAssignmentsResponse_SdkV2 as
// a slice of TagAssignment_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *ListTagAssignmentsResponse_SdkV2) GetTagAssignments(ctx context.Context) ([]TagAssignment_SdkV2, bool) {
	if m.TagAssignments.IsNull() || m.TagAssignments.IsUnknown() {
		return nil, false
	}
	var v []TagAssignment_SdkV2
	d := m.TagAssignments.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetTagAssignments sets the value of the TagAssignments field in ListTagAssignmentsResponse_SdkV2.
func (m *ListTagAssignmentsResponse_SdkV2) SetTagAssignments(ctx context.Context, v []TagAssignment_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["tag_assignments"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.TagAssignments = types.ListValueMust(t, vs)
}

type ListTagPoliciesRequest_SdkV2 struct {
	// The maximum number of results to return in this request. Fewer results
	// may be returned than requested. If unspecified or set to 0, this defaults
	// to 1000. The maximum value is 1000; values above 1000 will be coerced
	// down to 1000.
	PageSize types.Int64 `tfsdk:"-"`
	// An optional page token received from a previous list tag policies call.
	PageToken types.String `tfsdk:"-"`
}

func (to *ListTagPoliciesRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListTagPoliciesRequest_SdkV2) {
}

func (to *ListTagPoliciesRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ListTagPoliciesRequest_SdkV2) {
}

func (m ListTagPoliciesRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["page_size"] = attrs["page_size"].SetOptional()
	attrs["page_token"] = attrs["page_token"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListTagPoliciesRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListTagPoliciesRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListTagPoliciesRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m ListTagPoliciesRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"page_size":  m.PageSize,
			"page_token": m.PageToken,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListTagPoliciesRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"page_size":  types.Int64Type,
			"page_token": types.StringType,
		},
	}
}

type ListTagPoliciesResponse_SdkV2 struct {
	NextPageToken types.String `tfsdk:"next_page_token"`

	TagPolicies types.List `tfsdk:"tag_policies"`
}

func (to *ListTagPoliciesResponse_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListTagPoliciesResponse_SdkV2) {
	if !from.TagPolicies.IsNull() && !from.TagPolicies.IsUnknown() && to.TagPolicies.IsNull() && len(from.TagPolicies.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for TagPolicies, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.TagPolicies = from.TagPolicies
	}
	if !from.TagPolicies.IsNull() && !from.TagPolicies.IsUnknown() {
		if toTagPolicies, ok := to.GetTagPolicies(ctx); ok {
			if fromTagPolicies, ok := from.GetTagPolicies(ctx); ok {
				// Recursively sync the fields of each TagPolicies element by position.
				for i := range toTagPolicies {
					if i < len(fromTagPolicies) {
						toTagPolicies[i].SyncFieldsDuringCreateOrUpdate(ctx, fromTagPolicies[i])
					}
				}
				to.SetTagPolicies(ctx, toTagPolicies)
			}
		}
	}
}

func (to *ListTagPoliciesResponse_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ListTagPoliciesResponse_SdkV2) {
	if !from.TagPolicies.IsNull() && !from.TagPolicies.IsUnknown() && to.TagPolicies.IsNull() && len(from.TagPolicies.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for TagPolicies, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.TagPolicies = from.TagPolicies
	}
	if !from.TagPolicies.IsNull() && !from.TagPolicies.IsUnknown() {
		if toTagPolicies, ok := to.GetTagPolicies(ctx); ok {
			if fromTagPolicies, ok := from.GetTagPolicies(ctx); ok {
				for i := range toTagPolicies {
					if i < len(fromTagPolicies) {
						toTagPolicies[i].SyncFieldsDuringRead(ctx, fromTagPolicies[i])
					}
				}
				to.SetTagPolicies(ctx, toTagPolicies)
			}
		}
	}
}

func (m ListTagPoliciesResponse_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["next_page_token"] = attrs["next_page_token"].SetOptional()
	attrs["tag_policies"] = attrs["tag_policies"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListTagPoliciesResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListTagPoliciesResponse_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"tag_policies": reflect.TypeFor[TagPolicy_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListTagPoliciesResponse_SdkV2
// only implements ToObjectValue() and Type().
func (m ListTagPoliciesResponse_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"next_page_token": m.NextPageToken,
			"tag_policies":    m.TagPolicies,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListTagPoliciesResponse_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"next_page_token": types.StringType,
			"tag_policies": basetypes.ListType{
				ElemType: TagPolicy_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetTagPolicies returns the value of the TagPolicies field in ListTagPoliciesResponse_SdkV2 as
// a slice of TagPolicy_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *ListTagPoliciesResponse_SdkV2) GetTagPolicies(ctx context.Context) ([]TagPolicy_SdkV2, bool) {
	if m.TagPolicies.IsNull() || m.TagPolicies.IsUnknown() {
		return nil, false
	}
	var v []TagPolicy_SdkV2
	d := m.TagPolicies.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetTagPolicies sets the value of the TagPolicies field in ListTagPoliciesResponse_SdkV2.
func (m *ListTagPoliciesResponse_SdkV2) SetTagPolicies(ctx context.Context, v []TagPolicy_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["tag_policies"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.TagPolicies = types.ListValueMust(t, vs)
}

// A tag assignment attaches a tag, which is a key with an optional value, to a
// workspace object such as a dashboard, notebook, Genie space or app. An object
// can have at most one assignment for each tag key. If the key belongs to a
// governed tag, the caller needs the ASSIGN permission on that governed tag,
// and the value must be one of its allowed values. See
// https://docs.databricks.com/aws/en/admin/governed-tags/.
type TagAssignment_SdkV2 struct {
	// The identifier of the entity to which the tag is assigned. For apps, the
	// entity_id is the app name
	EntityId types.String `tfsdk:"entity_id"`
	// The type of entity to which the tag is assigned. Allowed values are apps,
	// dashboards, geniespaces, notebooks
	EntityType types.String `tfsdk:"entity_type"`
	// The key of the tag. The characters , . : / - = and leading/trailing
	// spaces are not allowed
	TagKey types.String `tfsdk:"tag_key"`
	// The value of the tag. If the value is omitted, the tag is assigned with
	// its key only.
	TagValue types.String `tfsdk:"tag_value"`
}

func (to *TagAssignment_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from TagAssignment_SdkV2) {
}

func (to *TagAssignment_SdkV2) SyncFieldsDuringRead(ctx context.Context, from TagAssignment_SdkV2) {
}

func (m TagAssignment_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["entity_id"] = attrs["entity_id"].SetRequired()
	attrs["entity_id"] = attrs["entity_id"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.RequiresReplace()).(tfschema.AttributeBuilder)
	attrs["entity_type"] = attrs["entity_type"].SetRequired()
	attrs["entity_type"] = attrs["entity_type"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.RequiresReplace()).(tfschema.AttributeBuilder)
	attrs["tag_key"] = attrs["tag_key"].SetRequired()
	attrs["tag_key"] = attrs["tag_key"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.RequiresReplace()).(tfschema.AttributeBuilder)
	attrs["tag_value"] = attrs["tag_value"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in TagAssignment.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m TagAssignment_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, TagAssignment_SdkV2
// only implements ToObjectValue() and Type().
func (m TagAssignment_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"entity_id":   m.EntityId,
			"entity_type": m.EntityType,
			"tag_key":     m.TagKey,
			"tag_value":   m.TagValue,
		})
}

// Type implements basetypes.ObjectValuable.
func (m TagAssignment_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"entity_id":   types.StringType,
			"entity_type": types.StringType,
			"tag_key":     types.StringType,
			"tag_value":   types.StringType,
		},
	}
}

// A tag policy makes a tag key governed and defines the values that can be
// assigned to it. Governed tags are enforced across all workspaces in the
// account, and only users with the ASSIGN permission on the governed tag can
// assign it. See https://docs.databricks.com/aws/en/admin/governed-tags/.
type TagPolicy_SdkV2 struct {
	// Timestamp when the tag policy was created
	CreateTime types.String `tfsdk:"create_time"`
	// A description of the governed tag, such as its purpose or the meaning of
	// its values.
	Description types.String `tfsdk:"description"`
	// The unique identifier of the tag policy, generated when the policy is
	// created.
	Id types.String `tfsdk:"id"`
	// The tag key that this policy governs. Tag keys are case-sensitive.
	TagKey types.String `tfsdk:"tag_key"`
	// Timestamp when the tag policy was last updated
	UpdateTime types.String `tfsdk:"update_time"`
	// The allowed values of the governed tag. Only these values can be assigned
	// to the tag key, and each value must be unique. A policy without values
	// defines a key-only governed tag.
	Values types.Set `tfsdk:"values"`
}

func (to *TagPolicy_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from TagPolicy_SdkV2) {
	if !from.Values.IsNull() && !from.Values.IsUnknown() && to.Values.IsNull() && len(from.Values.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Values, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Values = from.Values
	}
}

func (to *TagPolicy_SdkV2) SyncFieldsDuringRead(ctx context.Context, from TagPolicy_SdkV2) {
	if !from.Values.IsNull() && !from.Values.IsUnknown() && to.Values.IsNull() && len(from.Values.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Values, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Values = from.Values
	}
}

func (m TagPolicy_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["create_time"] = attrs["create_time"].SetComputed()
	attrs["create_time"] = attrs["create_time"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.UseStateForUnknown()).(tfschema.AttributeBuilder)
	attrs["description"] = attrs["description"].SetOptional()
	attrs["id"] = attrs["id"].SetComputed()
	attrs["id"] = attrs["id"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.UseStateForUnknown()).(tfschema.AttributeBuilder)
	attrs["tag_key"] = attrs["tag_key"].SetRequired()
	attrs["tag_key"] = attrs["tag_key"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.RequiresReplace()).(tfschema.AttributeBuilder)
	attrs["update_time"] = attrs["update_time"].SetComputed()
	attrs["values"] = attrs["values"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in TagPolicy.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m TagPolicy_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"values": reflect.TypeFor[Value_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, TagPolicy_SdkV2
// only implements ToObjectValue() and Type().
func (m TagPolicy_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"create_time": m.CreateTime,
			"description": m.Description,
			"id":          m.Id,
			"tag_key":     m.TagKey,
			"update_time": m.UpdateTime,
			"values":      m.Values,
		})
}

// Type implements basetypes.ObjectValuable.
func (m TagPolicy_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"create_time": types.StringType,
			"description": types.StringType,
			"id":          types.StringType,
			"tag_key":     types.StringType,
			"update_time": types.StringType,
			"values": basetypes.SetType{
				ElemType: Value_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetValues returns the value of the Values field in TagPolicy_SdkV2 as
// a slice of Value_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *TagPolicy_SdkV2) GetValues(ctx context.Context) ([]Value_SdkV2, bool) {
	if m.Values.IsNull() || m.Values.IsUnknown() {
		return nil, false
	}
	var v []Value_SdkV2
	d := m.Values.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetValues sets the value of the Values field in TagPolicy_SdkV2.
func (m *TagPolicy_SdkV2) SetValues(ctx context.Context, v []Value_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["values"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Values = types.SetValueMust(t, vs)
}

type UpdateTagAssignmentRequest_SdkV2 struct {
	// The identifier of the entity to which the tag is assigned. For apps, the
	// entity_id is the app name
	EntityId types.String `tfsdk:"-"`
	// The type of entity to which the tag is assigned. Allowed values are apps,
	// dashboards, geniespaces, notebooks
	EntityType types.String `tfsdk:"-"`

	TagAssignment types.List `tfsdk:"tag_assignment"`
	// The key of the tag. The characters , . : / - = and leading/trailing
	// spaces are not allowed
	TagKey types.String `tfsdk:"-"`
	// The comma-separated list of fields to update. Only `tag_value` can be
	// updated, because the entity type, entity ID and tag key identify the tag
	// assignment.
	UpdateMask types.String `tfsdk:"-"`
}

func (to *UpdateTagAssignmentRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from UpdateTagAssignmentRequest_SdkV2) {
	if !from.TagAssignment.IsNull() && !from.TagAssignment.IsUnknown() {
		if toTagAssignment, ok := to.GetTagAssignment(ctx); ok {
			if fromTagAssignment, ok := from.GetTagAssignment(ctx); ok {
				// Recursively sync the fields of TagAssignment
				toTagAssignment.SyncFieldsDuringCreateOrUpdate(ctx, fromTagAssignment)
				to.SetTagAssignment(ctx, toTagAssignment)
			}
		}
	}
}

func (to *UpdateTagAssignmentRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from UpdateTagAssignmentRequest_SdkV2) {
	if !from.TagAssignment.IsNull() && !from.TagAssignment.IsUnknown() {
		if toTagAssignment, ok := to.GetTagAssignment(ctx); ok {
			if fromTagAssignment, ok := from.GetTagAssignment(ctx); ok {
				toTagAssignment.SyncFieldsDuringRead(ctx, fromTagAssignment)
				to.SetTagAssignment(ctx, toTagAssignment)
			}
		}
	}
}

func (m UpdateTagAssignmentRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["tag_assignment"] = attrs["tag_assignment"].SetRequired()
	attrs["tag_assignment"] = attrs["tag_assignment"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["entity_type"] = attrs["entity_type"].SetRequired()
	attrs["entity_type"] = attrs["entity_type"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.RequiresReplace()).(tfschema.AttributeBuilder)
	attrs["entity_id"] = attrs["entity_id"].SetRequired()
	attrs["entity_id"] = attrs["entity_id"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.RequiresReplace()).(tfschema.AttributeBuilder)
	attrs["tag_key"] = attrs["tag_key"].SetRequired()
	attrs["tag_key"] = attrs["tag_key"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.RequiresReplace()).(tfschema.AttributeBuilder)
	attrs["update_mask"] = attrs["update_mask"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in UpdateTagAssignmentRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m UpdateTagAssignmentRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"tag_assignment": reflect.TypeFor[TagAssignment_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, UpdateTagAssignmentRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m UpdateTagAssignmentRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"entity_id":      m.EntityId,
			"entity_type":    m.EntityType,
			"tag_assignment": m.TagAssignment,
			"tag_key":        m.TagKey,
			"update_mask":    m.UpdateMask,
		})
}

// Type implements basetypes.ObjectValuable.
func (m UpdateTagAssignmentRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"entity_id":   types.StringType,
			"entity_type": types.StringType,
			"tag_assignment": basetypes.ListType{
				ElemType: TagAssignment_SdkV2{}.Type(ctx),
			},
			"tag_key":     types.StringType,
			"update_mask": types.StringType,
		},
	}
}

// GetTagAssignment returns the value of the TagAssignment field in UpdateTagAssignmentRequest_SdkV2 as
// a TagAssignment_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *UpdateTagAssignmentRequest_SdkV2) GetTagAssignment(ctx context.Context) (TagAssignment_SdkV2, bool) {
	var e TagAssignment_SdkV2
	if m.TagAssignment.IsNull() || m.TagAssignment.IsUnknown() {
		return e, false
	}
	var v []TagAssignment_SdkV2
	d := m.TagAssignment.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetTagAssignment sets the value of the TagAssignment field in UpdateTagAssignmentRequest_SdkV2.
func (m *UpdateTagAssignmentRequest_SdkV2) SetTagAssignment(ctx context.Context, v TagAssignment_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["tag_assignment"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.TagAssignment = types.ListValueMust(t, vs)
}

type UpdateTagPolicyRequest_SdkV2 struct {
	// The tag key that this policy governs. Tag keys are case-sensitive.
	TagKey types.String `tfsdk:"-"`

	TagPolicy types.List `tfsdk:"tag_policy"`
	// The comma-separated list of tag policy fields to update. When the mask
	// includes `values`, the values in the request replace all existing allowed
	// values.
	UpdateMask types.String `tfsdk:"-"`
}

func (to *UpdateTagPolicyRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from UpdateTagPolicyRequest_SdkV2) {
	if !from.TagPolicy.IsNull() && !from.TagPolicy.IsUnknown() {
		if toTagPolicy, ok := to.GetTagPolicy(ctx); ok {
			if fromTagPolicy, ok := from.GetTagPolicy(ctx); ok {
				// Recursively sync the fields of TagPolicy
				toTagPolicy.SyncFieldsDuringCreateOrUpdate(ctx, fromTagPolicy)
				to.SetTagPolicy(ctx, toTagPolicy)
			}
		}
	}
}

func (to *UpdateTagPolicyRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from UpdateTagPolicyRequest_SdkV2) {
	if !from.TagPolicy.IsNull() && !from.TagPolicy.IsUnknown() {
		if toTagPolicy, ok := to.GetTagPolicy(ctx); ok {
			if fromTagPolicy, ok := from.GetTagPolicy(ctx); ok {
				toTagPolicy.SyncFieldsDuringRead(ctx, fromTagPolicy)
				to.SetTagPolicy(ctx, toTagPolicy)
			}
		}
	}
}

func (m UpdateTagPolicyRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["tag_policy"] = attrs["tag_policy"].SetRequired()
	attrs["tag_policy"] = attrs["tag_policy"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["tag_key"] = attrs["tag_key"].SetRequired()
	attrs["tag_key"] = attrs["tag_key"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.RequiresReplace()).(tfschema.AttributeBuilder)
	attrs["update_mask"] = attrs["update_mask"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in UpdateTagPolicyRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m UpdateTagPolicyRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"tag_policy": reflect.TypeFor[TagPolicy_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, UpdateTagPolicyRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m UpdateTagPolicyRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"tag_key":     m.TagKey,
			"tag_policy":  m.TagPolicy,
			"update_mask": m.UpdateMask,
		})
}

// Type implements basetypes.ObjectValuable.
func (m UpdateTagPolicyRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"tag_key": types.StringType,
			"tag_policy": basetypes.ListType{
				ElemType: TagPolicy_SdkV2{}.Type(ctx),
			},
			"update_mask": types.StringType,
		},
	}
}

// GetTagPolicy returns the value of the TagPolicy field in UpdateTagPolicyRequest_SdkV2 as
// a TagPolicy_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *UpdateTagPolicyRequest_SdkV2) GetTagPolicy(ctx context.Context) (TagPolicy_SdkV2, bool) {
	var e TagPolicy_SdkV2
	if m.TagPolicy.IsNull() || m.TagPolicy.IsUnknown() {
		return e, false
	}
	var v []TagPolicy_SdkV2
	d := m.TagPolicy.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetTagPolicy sets the value of the TagPolicy field in UpdateTagPolicyRequest_SdkV2.
func (m *UpdateTagPolicyRequest_SdkV2) SetTagPolicy(ctx context.Context, v TagPolicy_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["tag_policy"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.TagPolicy = types.ListValueMust(t, vs)
}

// An allowed value of a governed tag.
type Value_SdkV2 struct {
	// The value that can be assigned to the tag key. Values are case-sensitive.
	Name types.String `tfsdk:"name"`
}

func (to *Value_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from Value_SdkV2) {
}

func (to *Value_SdkV2) SyncFieldsDuringRead(ctx context.Context, from Value_SdkV2) {
}

func (m Value_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["name"] = attrs["name"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in Value.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m Value_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, Value_SdkV2
// only implements ToObjectValue() and Type().
func (m Value_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"name": m.Name,
		})
}

// Type implements basetypes.ObjectValuable.
func (m Value_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"name": types.StringType,
		},
	}
}
