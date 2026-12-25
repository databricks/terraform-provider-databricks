// Code generated from OpenAPI specs by Databricks SDK Generator. DO NOT EDIT.
/*
These generated types are for terraform plugin framework to interact with the terraform state conveniently.

These types follow the same structure as the types in go-sdk.
The only difference is that the primitive types are no longer using the go-native types, but with tfsdk types.
Plus the json tags get converted into tfsdk tags.
We use go-native types for lists and maps intentionally for the ease for converting these types into the go-sdk types.
*/

package marketplace_tf

import (
	"context"
	"reflect"

	pluginfwcommon "github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/common"
	"github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/tfschema"

	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
)

type AddExchangeForListingRequest_SdkV2 struct {
	ExchangeId types.String `tfsdk:"exchange_id"`

	ListingId types.String `tfsdk:"listing_id"`
}

func (to *AddExchangeForListingRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from AddExchangeForListingRequest_SdkV2) {
}

func (to *AddExchangeForListingRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from AddExchangeForListingRequest_SdkV2) {
}

func (m AddExchangeForListingRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["exchange_id"] = attrs["exchange_id"].SetRequired()
	attrs["listing_id"] = attrs["listing_id"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in AddExchangeForListingRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m AddExchangeForListingRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, AddExchangeForListingRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m AddExchangeForListingRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"exchange_id": m.ExchangeId,
			"listing_id":  m.ListingId,
		})
}

// Type implements basetypes.ObjectValuable.
func (m AddExchangeForListingRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"exchange_id": types.StringType,
			"listing_id":  types.StringType,
		},
	}
}

type AddExchangeForListingResponse_SdkV2 struct {
	ExchangeForListing types.List `tfsdk:"exchange_for_listing"`
}

func (to *AddExchangeForListingResponse_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from AddExchangeForListingResponse_SdkV2) {
	if !from.ExchangeForListing.IsNull() && !from.ExchangeForListing.IsUnknown() {
		if toExchangeForListing, ok := to.GetExchangeForListing(ctx); ok {
			if fromExchangeForListing, ok := from.GetExchangeForListing(ctx); ok {
				// Recursively sync the fields of ExchangeForListing
				toExchangeForListing.SyncFieldsDuringCreateOrUpdate(ctx, fromExchangeForListing)
				to.SetExchangeForListing(ctx, toExchangeForListing)
			}
		}
	}
}

func (to *AddExchangeForListingResponse_SdkV2) SyncFieldsDuringRead(ctx context.Context, from AddExchangeForListingResponse_SdkV2) {
	if !from.ExchangeForListing.IsNull() && !from.ExchangeForListing.IsUnknown() {
		if toExchangeForListing, ok := to.GetExchangeForListing(ctx); ok {
			if fromExchangeForListing, ok := from.GetExchangeForListing(ctx); ok {
				toExchangeForListing.SyncFieldsDuringRead(ctx, fromExchangeForListing)
				to.SetExchangeForListing(ctx, toExchangeForListing)
			}
		}
	}
}

func (m AddExchangeForListingResponse_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["exchange_for_listing"] = attrs["exchange_for_listing"].SetOptional()
	attrs["exchange_for_listing"] = attrs["exchange_for_listing"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in AddExchangeForListingResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m AddExchangeForListingResponse_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"exchange_for_listing": reflect.TypeFor[ExchangeListing_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, AddExchangeForListingResponse_SdkV2
// only implements ToObjectValue() and Type().
func (m AddExchangeForListingResponse_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"exchange_for_listing": m.ExchangeForListing,
		})
}

// Type implements basetypes.ObjectValuable.
func (m AddExchangeForListingResponse_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"exchange_for_listing": basetypes.ListType{
				ElemType: ExchangeListing_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetExchangeForListing returns the value of the ExchangeForListing field in AddExchangeForListingResponse_SdkV2 as
// a ExchangeListing_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *AddExchangeForListingResponse_SdkV2) GetExchangeForListing(ctx context.Context) (ExchangeListing_SdkV2, bool) {
	var e ExchangeListing_SdkV2
	if m.ExchangeForListing.IsNull() || m.ExchangeForListing.IsUnknown() {
		return e, false
	}
	var v []ExchangeListing_SdkV2
	d := m.ExchangeForListing.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetExchangeForListing sets the value of the ExchangeForListing field in AddExchangeForListingResponse_SdkV2.
func (m *AddExchangeForListingResponse_SdkV2) SetExchangeForListing(ctx context.Context, v ExchangeListing_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["exchange_for_listing"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.ExchangeForListing = types.ListValueMust(t, vs)
}

type BatchGetListingsRequest_SdkV2 struct {
	Ids types.List `tfsdk:"-"`
}

func (to *BatchGetListingsRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from BatchGetListingsRequest_SdkV2) {
	if !from.Ids.IsNull() && !from.Ids.IsUnknown() && to.Ids.IsNull() && len(from.Ids.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Ids, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Ids = from.Ids
	}
}

func (to *BatchGetListingsRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from BatchGetListingsRequest_SdkV2) {
	if !from.Ids.IsNull() && !from.Ids.IsUnknown() && to.Ids.IsNull() && len(from.Ids.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Ids, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Ids = from.Ids
	}
}

func (m BatchGetListingsRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["ids"] = attrs["ids"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in BatchGetListingsRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m BatchGetListingsRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"ids": reflect.TypeFor[types.String](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, BatchGetListingsRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m BatchGetListingsRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"ids": m.Ids,
		})
}

// Type implements basetypes.ObjectValuable.
func (m BatchGetListingsRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"ids": basetypes.ListType{
				ElemType: types.StringType,
			},
		},
	}
}

// GetIds returns the value of the Ids field in BatchGetListingsRequest_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *BatchGetListingsRequest_SdkV2) GetIds(ctx context.Context) ([]types.String, bool) {
	if m.Ids.IsNull() || m.Ids.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.Ids.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetIds sets the value of the Ids field in BatchGetListingsRequest_SdkV2.
func (m *BatchGetListingsRequest_SdkV2) SetIds(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["ids"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Ids = types.ListValueMust(t, vs)
}

type BatchGetListingsResponse_SdkV2 struct {
	Listings types.List `tfsdk:"listings"`
}

func (to *BatchGetListingsResponse_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from BatchGetListingsResponse_SdkV2) {
	if !from.Listings.IsNull() && !from.Listings.IsUnknown() && to.Listings.IsNull() && len(from.Listings.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Listings, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Listings = from.Listings
	}
	if !from.Listings.IsNull() && !from.Listings.IsUnknown() {
		if toListings, ok := to.GetListings(ctx); ok {
			if fromListings, ok := from.GetListings(ctx); ok {
				// Recursively sync the fields of each Listings element by position.
				for i := range toListings {
					if i < len(fromListings) {
						toListings[i].SyncFieldsDuringCreateOrUpdate(ctx, fromListings[i])
					}
				}
				to.SetListings(ctx, toListings)
			}
		}
	}
}

func (to *BatchGetListingsResponse_SdkV2) SyncFieldsDuringRead(ctx context.Context, from BatchGetListingsResponse_SdkV2) {
	if !from.Listings.IsNull() && !from.Listings.IsUnknown() && to.Listings.IsNull() && len(from.Listings.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Listings, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Listings = from.Listings
	}
	if !from.Listings.IsNull() && !from.Listings.IsUnknown() {
		if toListings, ok := to.GetListings(ctx); ok {
			if fromListings, ok := from.GetListings(ctx); ok {
				for i := range toListings {
					if i < len(fromListings) {
						toListings[i].SyncFieldsDuringRead(ctx, fromListings[i])
					}
				}
				to.SetListings(ctx, toListings)
			}
		}
	}
}

func (m BatchGetListingsResponse_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["listings"] = attrs["listings"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in BatchGetListingsResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m BatchGetListingsResponse_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"listings": reflect.TypeFor[Listing_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, BatchGetListingsResponse_SdkV2
// only implements ToObjectValue() and Type().
func (m BatchGetListingsResponse_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"listings": m.Listings,
		})
}

// Type implements basetypes.ObjectValuable.
func (m BatchGetListingsResponse_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"listings": basetypes.ListType{
				ElemType: Listing_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetListings returns the value of the Listings field in BatchGetListingsResponse_SdkV2 as
// a slice of Listing_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *BatchGetListingsResponse_SdkV2) GetListings(ctx context.Context) ([]Listing_SdkV2, bool) {
	if m.Listings.IsNull() || m.Listings.IsUnknown() {
		return nil, false
	}
	var v []Listing_SdkV2
	d := m.Listings.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetListings sets the value of the Listings field in BatchGetListingsResponse_SdkV2.
func (m *BatchGetListingsResponse_SdkV2) SetListings(ctx context.Context, v []Listing_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["listings"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Listings = types.ListValueMust(t, vs)
}

type BatchGetProvidersRequest_SdkV2 struct {
	Ids types.List `tfsdk:"-"`
}

func (to *BatchGetProvidersRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from BatchGetProvidersRequest_SdkV2) {
	if !from.Ids.IsNull() && !from.Ids.IsUnknown() && to.Ids.IsNull() && len(from.Ids.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Ids, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Ids = from.Ids
	}
}

func (to *BatchGetProvidersRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from BatchGetProvidersRequest_SdkV2) {
	if !from.Ids.IsNull() && !from.Ids.IsUnknown() && to.Ids.IsNull() && len(from.Ids.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Ids, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Ids = from.Ids
	}
}

func (m BatchGetProvidersRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["ids"] = attrs["ids"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in BatchGetProvidersRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m BatchGetProvidersRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"ids": reflect.TypeFor[types.String](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, BatchGetProvidersRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m BatchGetProvidersRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"ids": m.Ids,
		})
}

// Type implements basetypes.ObjectValuable.
func (m BatchGetProvidersRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"ids": basetypes.ListType{
				ElemType: types.StringType,
			},
		},
	}
}

// GetIds returns the value of the Ids field in BatchGetProvidersRequest_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *BatchGetProvidersRequest_SdkV2) GetIds(ctx context.Context) ([]types.String, bool) {
	if m.Ids.IsNull() || m.Ids.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.Ids.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetIds sets the value of the Ids field in BatchGetProvidersRequest_SdkV2.
func (m *BatchGetProvidersRequest_SdkV2) SetIds(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["ids"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Ids = types.ListValueMust(t, vs)
}

type BatchGetProvidersResponse_SdkV2 struct {
	Providers types.List `tfsdk:"providers"`
}

func (to *BatchGetProvidersResponse_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from BatchGetProvidersResponse_SdkV2) {
	if !from.Providers.IsNull() && !from.Providers.IsUnknown() && to.Providers.IsNull() && len(from.Providers.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Providers, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Providers = from.Providers
	}
	if !from.Providers.IsNull() && !from.Providers.IsUnknown() {
		if toProviders, ok := to.GetProviders(ctx); ok {
			if fromProviders, ok := from.GetProviders(ctx); ok {
				// Recursively sync the fields of each Providers element by position.
				for i := range toProviders {
					if i < len(fromProviders) {
						toProviders[i].SyncFieldsDuringCreateOrUpdate(ctx, fromProviders[i])
					}
				}
				to.SetProviders(ctx, toProviders)
			}
		}
	}
}

func (to *BatchGetProvidersResponse_SdkV2) SyncFieldsDuringRead(ctx context.Context, from BatchGetProvidersResponse_SdkV2) {
	if !from.Providers.IsNull() && !from.Providers.IsUnknown() && to.Providers.IsNull() && len(from.Providers.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Providers, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Providers = from.Providers
	}
	if !from.Providers.IsNull() && !from.Providers.IsUnknown() {
		if toProviders, ok := to.GetProviders(ctx); ok {
			if fromProviders, ok := from.GetProviders(ctx); ok {
				for i := range toProviders {
					if i < len(fromProviders) {
						toProviders[i].SyncFieldsDuringRead(ctx, fromProviders[i])
					}
				}
				to.SetProviders(ctx, toProviders)
			}
		}
	}
}

func (m BatchGetProvidersResponse_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["providers"] = attrs["providers"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in BatchGetProvidersResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m BatchGetProvidersResponse_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"providers": reflect.TypeFor[ProviderInfo_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, BatchGetProvidersResponse_SdkV2
// only implements ToObjectValue() and Type().
func (m BatchGetProvidersResponse_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"providers": m.Providers,
		})
}

// Type implements basetypes.ObjectValuable.
func (m BatchGetProvidersResponse_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"providers": basetypes.ListType{
				ElemType: ProviderInfo_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetProviders returns the value of the Providers field in BatchGetProvidersResponse_SdkV2 as
// a slice of ProviderInfo_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *BatchGetProvidersResponse_SdkV2) GetProviders(ctx context.Context) ([]ProviderInfo_SdkV2, bool) {
	if m.Providers.IsNull() || m.Providers.IsUnknown() {
		return nil, false
	}
	var v []ProviderInfo_SdkV2
	d := m.Providers.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetProviders sets the value of the Providers field in BatchGetProvidersResponse_SdkV2.
func (m *BatchGetProvidersResponse_SdkV2) SetProviders(ctx context.Context, v []ProviderInfo_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["providers"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Providers = types.ListValueMust(t, vs)
}

type ConsumerTerms_SdkV2 struct {
	Version types.String `tfsdk:"version"`
}

func (to *ConsumerTerms_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ConsumerTerms_SdkV2) {
}

func (to *ConsumerTerms_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ConsumerTerms_SdkV2) {
}

func (m ConsumerTerms_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["version"] = attrs["version"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ConsumerTerms.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ConsumerTerms_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ConsumerTerms_SdkV2
// only implements ToObjectValue() and Type().
func (m ConsumerTerms_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"version": m.Version,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ConsumerTerms_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"version": types.StringType,
		},
	}
}

// contact info for the consumer requesting data or performing a listing
// installation
type ContactInfo_SdkV2 struct {
	// Company of the consumer contact.
	Company types.String `tfsdk:"company"`
	// Email address of the consumer contact.
	Email types.String `tfsdk:"email"`
	// First name of the consumer contact.
	FirstName types.String `tfsdk:"first_name"`
	// Last name of the consumer contact.
	LastName types.String `tfsdk:"last_name"`
}

func (to *ContactInfo_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ContactInfo_SdkV2) {
}

func (to *ContactInfo_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ContactInfo_SdkV2) {
}

func (m ContactInfo_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["company"] = attrs["company"].SetOptional()
	attrs["email"] = attrs["email"].SetOptional()
	attrs["first_name"] = attrs["first_name"].SetOptional()
	attrs["last_name"] = attrs["last_name"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ContactInfo.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ContactInfo_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ContactInfo_SdkV2
// only implements ToObjectValue() and Type().
func (m ContactInfo_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"company":    m.Company,
			"email":      m.Email,
			"first_name": m.FirstName,
			"last_name":  m.LastName,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ContactInfo_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"company":    types.StringType,
			"email":      types.StringType,
			"first_name": types.StringType,
			"last_name":  types.StringType,
		},
	}
}

type CreateExchangeFilterRequest_SdkV2 struct {
	Filter types.List `tfsdk:"filter"`
}

func (to *CreateExchangeFilterRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from CreateExchangeFilterRequest_SdkV2) {
	if !from.Filter.IsNull() && !from.Filter.IsUnknown() {
		if toFilter, ok := to.GetFilter(ctx); ok {
			if fromFilter, ok := from.GetFilter(ctx); ok {
				// Recursively sync the fields of Filter
				toFilter.SyncFieldsDuringCreateOrUpdate(ctx, fromFilter)
				to.SetFilter(ctx, toFilter)
			}
		}
	}
}

func (to *CreateExchangeFilterRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from CreateExchangeFilterRequest_SdkV2) {
	if !from.Filter.IsNull() && !from.Filter.IsUnknown() {
		if toFilter, ok := to.GetFilter(ctx); ok {
			if fromFilter, ok := from.GetFilter(ctx); ok {
				toFilter.SyncFieldsDuringRead(ctx, fromFilter)
				to.SetFilter(ctx, toFilter)
			}
		}
	}
}

func (m CreateExchangeFilterRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["filter"] = attrs["filter"].SetRequired()
	attrs["filter"] = attrs["filter"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in CreateExchangeFilterRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m CreateExchangeFilterRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"filter": reflect.TypeFor[ExchangeFilter_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, CreateExchangeFilterRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m CreateExchangeFilterRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"filter": m.Filter,
		})
}

// Type implements basetypes.ObjectValuable.
func (m CreateExchangeFilterRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"filter": basetypes.ListType{
				ElemType: ExchangeFilter_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetFilter returns the value of the Filter field in CreateExchangeFilterRequest_SdkV2 as
// a ExchangeFilter_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *CreateExchangeFilterRequest_SdkV2) GetFilter(ctx context.Context) (ExchangeFilter_SdkV2, bool) {
	var e ExchangeFilter_SdkV2
	if m.Filter.IsNull() || m.Filter.IsUnknown() {
		return e, false
	}
	var v []ExchangeFilter_SdkV2
	d := m.Filter.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetFilter sets the value of the Filter field in CreateExchangeFilterRequest_SdkV2.
func (m *CreateExchangeFilterRequest_SdkV2) SetFilter(ctx context.Context, v ExchangeFilter_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["filter"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Filter = types.ListValueMust(t, vs)
}

type CreateExchangeFilterResponse_SdkV2 struct {
	FilterId types.String `tfsdk:"filter_id"`
}

func (to *CreateExchangeFilterResponse_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from CreateExchangeFilterResponse_SdkV2) {
}

func (to *CreateExchangeFilterResponse_SdkV2) SyncFieldsDuringRead(ctx context.Context, from CreateExchangeFilterResponse_SdkV2) {
}

func (m CreateExchangeFilterResponse_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["filter_id"] = attrs["filter_id"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in CreateExchangeFilterResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m CreateExchangeFilterResponse_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, CreateExchangeFilterResponse_SdkV2
// only implements ToObjectValue() and Type().
func (m CreateExchangeFilterResponse_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"filter_id": m.FilterId,
		})
}

// Type implements basetypes.ObjectValuable.
func (m CreateExchangeFilterResponse_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"filter_id": types.StringType,
		},
	}
}

type CreateExchangeRequest_SdkV2 struct {
	Exchange types.List `tfsdk:"exchange"`
}

func (to *CreateExchangeRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from CreateExchangeRequest_SdkV2) {
	if !from.Exchange.IsNull() && !from.Exchange.IsUnknown() {
		if toExchange, ok := to.GetExchange(ctx); ok {
			if fromExchange, ok := from.GetExchange(ctx); ok {
				// Recursively sync the fields of Exchange
				toExchange.SyncFieldsDuringCreateOrUpdate(ctx, fromExchange)
				to.SetExchange(ctx, toExchange)
			}
		}
	}
}

func (to *CreateExchangeRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from CreateExchangeRequest_SdkV2) {
	if !from.Exchange.IsNull() && !from.Exchange.IsUnknown() {
		if toExchange, ok := to.GetExchange(ctx); ok {
			if fromExchange, ok := from.GetExchange(ctx); ok {
				toExchange.SyncFieldsDuringRead(ctx, fromExchange)
				to.SetExchange(ctx, toExchange)
			}
		}
	}
}

func (m CreateExchangeRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["exchange"] = attrs["exchange"].SetRequired()
	attrs["exchange"] = attrs["exchange"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in CreateExchangeRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m CreateExchangeRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"exchange": reflect.TypeFor[Exchange_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, CreateExchangeRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m CreateExchangeRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"exchange": m.Exchange,
		})
}

// Type implements basetypes.ObjectValuable.
func (m CreateExchangeRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"exchange": basetypes.ListType{
				ElemType: Exchange_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetExchange returns the value of the Exchange field in CreateExchangeRequest_SdkV2 as
// a Exchange_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *CreateExchangeRequest_SdkV2) GetExchange(ctx context.Context) (Exchange_SdkV2, bool) {
	var e Exchange_SdkV2
	if m.Exchange.IsNull() || m.Exchange.IsUnknown() {
		return e, false
	}
	var v []Exchange_SdkV2
	d := m.Exchange.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetExchange sets the value of the Exchange field in CreateExchangeRequest_SdkV2.
func (m *CreateExchangeRequest_SdkV2) SetExchange(ctx context.Context, v Exchange_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["exchange"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Exchange = types.ListValueMust(t, vs)
}

type CreateExchangeResponse_SdkV2 struct {
	ExchangeId types.String `tfsdk:"exchange_id"`
}

func (to *CreateExchangeResponse_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from CreateExchangeResponse_SdkV2) {
}

func (to *CreateExchangeResponse_SdkV2) SyncFieldsDuringRead(ctx context.Context, from CreateExchangeResponse_SdkV2) {
}

func (m CreateExchangeResponse_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["exchange_id"] = attrs["exchange_id"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in CreateExchangeResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m CreateExchangeResponse_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, CreateExchangeResponse_SdkV2
// only implements ToObjectValue() and Type().
func (m CreateExchangeResponse_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"exchange_id": m.ExchangeId,
		})
}

// Type implements basetypes.ObjectValuable.
func (m CreateExchangeResponse_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"exchange_id": types.StringType,
		},
	}
}

type CreateFileRequest_SdkV2 struct {
	// Name shown to consumers for the file, for example a notebook title. At
	// most 255 characters.
	DisplayName types.String `tfsdk:"display_name"`
	// Provider profile or listing to attach the file to.
	FileParent types.List `tfsdk:"file_parent"`
	// Purpose of the file. PROVIDER_ICON requires a PROVIDER parent;
	// EMBEDDED_NOTEBOOK requires a LISTING parent.
	MarketplaceFileType types.String `tfsdk:"marketplace_file_type"`
	// MIME type of the file content: text/html for notebooks; image/png,
	// image/jpeg or image/svg+xml for icons.
	MimeType types.String `tfsdk:"mime_type"`
}

func (to *CreateFileRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from CreateFileRequest_SdkV2) {
	if !from.FileParent.IsNull() && !from.FileParent.IsUnknown() {
		if toFileParent, ok := to.GetFileParent(ctx); ok {
			if fromFileParent, ok := from.GetFileParent(ctx); ok {
				// Recursively sync the fields of FileParent
				toFileParent.SyncFieldsDuringCreateOrUpdate(ctx, fromFileParent)
				to.SetFileParent(ctx, toFileParent)
			}
		}
	}
}

func (to *CreateFileRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from CreateFileRequest_SdkV2) {
	if !from.FileParent.IsNull() && !from.FileParent.IsUnknown() {
		if toFileParent, ok := to.GetFileParent(ctx); ok {
			if fromFileParent, ok := from.GetFileParent(ctx); ok {
				toFileParent.SyncFieldsDuringRead(ctx, fromFileParent)
				to.SetFileParent(ctx, toFileParent)
			}
		}
	}
}

func (m CreateFileRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["display_name"] = attrs["display_name"].SetOptional()
	attrs["file_parent"] = attrs["file_parent"].SetRequired()
	attrs["file_parent"] = attrs["file_parent"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["marketplace_file_type"] = attrs["marketplace_file_type"].SetRequired()
	attrs["mime_type"] = attrs["mime_type"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in CreateFileRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m CreateFileRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"file_parent": reflect.TypeFor[FileParent_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, CreateFileRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m CreateFileRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"display_name":          m.DisplayName,
			"file_parent":           m.FileParent,
			"marketplace_file_type": m.MarketplaceFileType,
			"mime_type":             m.MimeType,
		})
}

// Type implements basetypes.ObjectValuable.
func (m CreateFileRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"display_name": types.StringType,
			"file_parent": basetypes.ListType{
				ElemType: FileParent_SdkV2{}.Type(ctx),
			},
			"marketplace_file_type": types.StringType,
			"mime_type":             types.StringType,
		},
	}
}

// GetFileParent returns the value of the FileParent field in CreateFileRequest_SdkV2 as
// a FileParent_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *CreateFileRequest_SdkV2) GetFileParent(ctx context.Context) (FileParent_SdkV2, bool) {
	var e FileParent_SdkV2
	if m.FileParent.IsNull() || m.FileParent.IsUnknown() {
		return e, false
	}
	var v []FileParent_SdkV2
	d := m.FileParent.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetFileParent sets the value of the FileParent field in CreateFileRequest_SdkV2.
func (m *CreateFileRequest_SdkV2) SetFileParent(ctx context.Context, v FileParent_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["file_parent"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.FileParent = types.ListValueMust(t, vs)
}

type CreateFileResponse_SdkV2 struct {
	// Metadata of the created file.
	FileInfo types.List `tfsdk:"file_info"`
	// Short-lived URL for uploading the file content with an HTTP PUT request.
	UploadUrl types.String `tfsdk:"upload_url"`
}

func (to *CreateFileResponse_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from CreateFileResponse_SdkV2) {
	if !from.FileInfo.IsNull() && !from.FileInfo.IsUnknown() {
		if toFileInfo, ok := to.GetFileInfo(ctx); ok {
			if fromFileInfo, ok := from.GetFileInfo(ctx); ok {
				// Recursively sync the fields of FileInfo
				toFileInfo.SyncFieldsDuringCreateOrUpdate(ctx, fromFileInfo)
				to.SetFileInfo(ctx, toFileInfo)
			}
		}
	}
}

func (to *CreateFileResponse_SdkV2) SyncFieldsDuringRead(ctx context.Context, from CreateFileResponse_SdkV2) {
	if !from.FileInfo.IsNull() && !from.FileInfo.IsUnknown() {
		if toFileInfo, ok := to.GetFileInfo(ctx); ok {
			if fromFileInfo, ok := from.GetFileInfo(ctx); ok {
				toFileInfo.SyncFieldsDuringRead(ctx, fromFileInfo)
				to.SetFileInfo(ctx, toFileInfo)
			}
		}
	}
}

func (m CreateFileResponse_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["file_info"] = attrs["file_info"].SetOptional()
	attrs["file_info"] = attrs["file_info"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["upload_url"] = attrs["upload_url"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in CreateFileResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m CreateFileResponse_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"file_info": reflect.TypeFor[FileInfo_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, CreateFileResponse_SdkV2
// only implements ToObjectValue() and Type().
func (m CreateFileResponse_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"file_info":  m.FileInfo,
			"upload_url": m.UploadUrl,
		})
}

// Type implements basetypes.ObjectValuable.
func (m CreateFileResponse_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"file_info": basetypes.ListType{
				ElemType: FileInfo_SdkV2{}.Type(ctx),
			},
			"upload_url": types.StringType,
		},
	}
}

// GetFileInfo returns the value of the FileInfo field in CreateFileResponse_SdkV2 as
// a FileInfo_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *CreateFileResponse_SdkV2) GetFileInfo(ctx context.Context) (FileInfo_SdkV2, bool) {
	var e FileInfo_SdkV2
	if m.FileInfo.IsNull() || m.FileInfo.IsUnknown() {
		return e, false
	}
	var v []FileInfo_SdkV2
	d := m.FileInfo.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetFileInfo sets the value of the FileInfo field in CreateFileResponse_SdkV2.
func (m *CreateFileResponse_SdkV2) SetFileInfo(ctx context.Context, v FileInfo_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["file_info"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.FileInfo = types.ListValueMust(t, vs)
}

type CreateInstallationRequest_SdkV2 struct {
	AcceptedConsumerTerms types.List `tfsdk:"accepted_consumer_terms"`

	CatalogName types.String `tfsdk:"catalog_name"`

	ListingId types.String `tfsdk:"-"`

	RecipientType types.String `tfsdk:"recipient_type"`
	// for git repo installations
	RepoDetail types.List `tfsdk:"repo_detail"`

	ShareName types.String `tfsdk:"share_name"`
}

func (to *CreateInstallationRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from CreateInstallationRequest_SdkV2) {
	if !from.AcceptedConsumerTerms.IsNull() && !from.AcceptedConsumerTerms.IsUnknown() {
		if toAcceptedConsumerTerms, ok := to.GetAcceptedConsumerTerms(ctx); ok {
			if fromAcceptedConsumerTerms, ok := from.GetAcceptedConsumerTerms(ctx); ok {
				// Recursively sync the fields of AcceptedConsumerTerms
				toAcceptedConsumerTerms.SyncFieldsDuringCreateOrUpdate(ctx, fromAcceptedConsumerTerms)
				to.SetAcceptedConsumerTerms(ctx, toAcceptedConsumerTerms)
			}
		}
	}
	if !from.RepoDetail.IsNull() && !from.RepoDetail.IsUnknown() {
		if toRepoDetail, ok := to.GetRepoDetail(ctx); ok {
			if fromRepoDetail, ok := from.GetRepoDetail(ctx); ok {
				// Recursively sync the fields of RepoDetail
				toRepoDetail.SyncFieldsDuringCreateOrUpdate(ctx, fromRepoDetail)
				to.SetRepoDetail(ctx, toRepoDetail)
			}
		}
	}
}

func (to *CreateInstallationRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from CreateInstallationRequest_SdkV2) {
	if !from.AcceptedConsumerTerms.IsNull() && !from.AcceptedConsumerTerms.IsUnknown() {
		if toAcceptedConsumerTerms, ok := to.GetAcceptedConsumerTerms(ctx); ok {
			if fromAcceptedConsumerTerms, ok := from.GetAcceptedConsumerTerms(ctx); ok {
				toAcceptedConsumerTerms.SyncFieldsDuringRead(ctx, fromAcceptedConsumerTerms)
				to.SetAcceptedConsumerTerms(ctx, toAcceptedConsumerTerms)
			}
		}
	}
	if !from.RepoDetail.IsNull() && !from.RepoDetail.IsUnknown() {
		if toRepoDetail, ok := to.GetRepoDetail(ctx); ok {
			if fromRepoDetail, ok := from.GetRepoDetail(ctx); ok {
				toRepoDetail.SyncFieldsDuringRead(ctx, fromRepoDetail)
				to.SetRepoDetail(ctx, toRepoDetail)
			}
		}
	}
}

func (m CreateInstallationRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["accepted_consumer_terms"] = attrs["accepted_consumer_terms"].SetOptional()
	attrs["accepted_consumer_terms"] = attrs["accepted_consumer_terms"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["catalog_name"] = attrs["catalog_name"].SetOptional()
	attrs["recipient_type"] = attrs["recipient_type"].SetOptional()
	attrs["repo_detail"] = attrs["repo_detail"].SetOptional()
	attrs["repo_detail"] = attrs["repo_detail"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["share_name"] = attrs["share_name"].SetOptional()
	attrs["listing_id"] = attrs["listing_id"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in CreateInstallationRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m CreateInstallationRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"accepted_consumer_terms": reflect.TypeFor[ConsumerTerms_SdkV2](),
		"repo_detail":             reflect.TypeFor[RepoInstallation_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, CreateInstallationRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m CreateInstallationRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"accepted_consumer_terms": m.AcceptedConsumerTerms,
			"catalog_name":            m.CatalogName,
			"listing_id":              m.ListingId,
			"recipient_type":          m.RecipientType,
			"repo_detail":             m.RepoDetail,
			"share_name":              m.ShareName,
		})
}

// Type implements basetypes.ObjectValuable.
func (m CreateInstallationRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"accepted_consumer_terms": basetypes.ListType{
				ElemType: ConsumerTerms_SdkV2{}.Type(ctx),
			},
			"catalog_name":   types.StringType,
			"listing_id":     types.StringType,
			"recipient_type": types.StringType,
			"repo_detail": basetypes.ListType{
				ElemType: RepoInstallation_SdkV2{}.Type(ctx),
			},
			"share_name": types.StringType,
		},
	}
}

// GetAcceptedConsumerTerms returns the value of the AcceptedConsumerTerms field in CreateInstallationRequest_SdkV2 as
// a ConsumerTerms_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *CreateInstallationRequest_SdkV2) GetAcceptedConsumerTerms(ctx context.Context) (ConsumerTerms_SdkV2, bool) {
	var e ConsumerTerms_SdkV2
	if m.AcceptedConsumerTerms.IsNull() || m.AcceptedConsumerTerms.IsUnknown() {
		return e, false
	}
	var v []ConsumerTerms_SdkV2
	d := m.AcceptedConsumerTerms.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetAcceptedConsumerTerms sets the value of the AcceptedConsumerTerms field in CreateInstallationRequest_SdkV2.
func (m *CreateInstallationRequest_SdkV2) SetAcceptedConsumerTerms(ctx context.Context, v ConsumerTerms_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["accepted_consumer_terms"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.AcceptedConsumerTerms = types.ListValueMust(t, vs)
}

// GetRepoDetail returns the value of the RepoDetail field in CreateInstallationRequest_SdkV2 as
// a RepoInstallation_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *CreateInstallationRequest_SdkV2) GetRepoDetail(ctx context.Context) (RepoInstallation_SdkV2, bool) {
	var e RepoInstallation_SdkV2
	if m.RepoDetail.IsNull() || m.RepoDetail.IsUnknown() {
		return e, false
	}
	var v []RepoInstallation_SdkV2
	d := m.RepoDetail.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetRepoDetail sets the value of the RepoDetail field in CreateInstallationRequest_SdkV2.
func (m *CreateInstallationRequest_SdkV2) SetRepoDetail(ctx context.Context, v RepoInstallation_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["repo_detail"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.RepoDetail = types.ListValueMust(t, vs)
}

type CreateListingRequest_SdkV2 struct {
	// Listing to create.
	Listing types.List `tfsdk:"listing"`
}

func (to *CreateListingRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from CreateListingRequest_SdkV2) {
	if !from.Listing.IsNull() && !from.Listing.IsUnknown() {
		if toListing, ok := to.GetListing(ctx); ok {
			if fromListing, ok := from.GetListing(ctx); ok {
				// Recursively sync the fields of Listing
				toListing.SyncFieldsDuringCreateOrUpdate(ctx, fromListing)
				to.SetListing(ctx, toListing)
			}
		}
	}
}

func (to *CreateListingRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from CreateListingRequest_SdkV2) {
	if !from.Listing.IsNull() && !from.Listing.IsUnknown() {
		if toListing, ok := to.GetListing(ctx); ok {
			if fromListing, ok := from.GetListing(ctx); ok {
				toListing.SyncFieldsDuringRead(ctx, fromListing)
				to.SetListing(ctx, toListing)
			}
		}
	}
}

func (m CreateListingRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["listing"] = attrs["listing"].SetRequired()
	attrs["listing"] = attrs["listing"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in CreateListingRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m CreateListingRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"listing": reflect.TypeFor[Listing_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, CreateListingRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m CreateListingRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"listing": m.Listing,
		})
}

// Type implements basetypes.ObjectValuable.
func (m CreateListingRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"listing": basetypes.ListType{
				ElemType: Listing_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetListing returns the value of the Listing field in CreateListingRequest_SdkV2 as
// a Listing_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *CreateListingRequest_SdkV2) GetListing(ctx context.Context) (Listing_SdkV2, bool) {
	var e Listing_SdkV2
	if m.Listing.IsNull() || m.Listing.IsUnknown() {
		return e, false
	}
	var v []Listing_SdkV2
	d := m.Listing.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetListing sets the value of the Listing field in CreateListingRequest_SdkV2.
func (m *CreateListingRequest_SdkV2) SetListing(ctx context.Context, v Listing_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["listing"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Listing = types.ListValueMust(t, vs)
}

type CreateListingResponse_SdkV2 struct {
	// ID of the created listing.
	ListingId types.String `tfsdk:"listing_id"`
}

func (to *CreateListingResponse_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from CreateListingResponse_SdkV2) {
}

func (to *CreateListingResponse_SdkV2) SyncFieldsDuringRead(ctx context.Context, from CreateListingResponse_SdkV2) {
}

func (m CreateListingResponse_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["listing_id"] = attrs["listing_id"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in CreateListingResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m CreateListingResponse_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, CreateListingResponse_SdkV2
// only implements ToObjectValue() and Type().
func (m CreateListingResponse_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"listing_id": m.ListingId,
		})
}

// Type implements basetypes.ObjectValuable.
func (m CreateListingResponse_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"listing_id": types.StringType,
		},
	}
}

// Data request messages also creates a lead (maybe)
type CreatePersonalizationRequest_SdkV2 struct {
	AcceptedConsumerTerms types.List `tfsdk:"accepted_consumer_terms"`

	Comment types.String `tfsdk:"comment"`

	Company types.String `tfsdk:"company"`

	FirstName types.String `tfsdk:"first_name"`

	IntendedUse types.String `tfsdk:"intended_use"`

	IsFromLighthouse types.Bool `tfsdk:"is_from_lighthouse"`

	LastName types.String `tfsdk:"last_name"`

	ListingId types.String `tfsdk:"-"`

	RecipientType types.String `tfsdk:"recipient_type"`
}

func (to *CreatePersonalizationRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from CreatePersonalizationRequest_SdkV2) {
	if !from.AcceptedConsumerTerms.IsNull() && !from.AcceptedConsumerTerms.IsUnknown() {
		if toAcceptedConsumerTerms, ok := to.GetAcceptedConsumerTerms(ctx); ok {
			if fromAcceptedConsumerTerms, ok := from.GetAcceptedConsumerTerms(ctx); ok {
				// Recursively sync the fields of AcceptedConsumerTerms
				toAcceptedConsumerTerms.SyncFieldsDuringCreateOrUpdate(ctx, fromAcceptedConsumerTerms)
				to.SetAcceptedConsumerTerms(ctx, toAcceptedConsumerTerms)
			}
		}
	}
}

func (to *CreatePersonalizationRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from CreatePersonalizationRequest_SdkV2) {
	if !from.AcceptedConsumerTerms.IsNull() && !from.AcceptedConsumerTerms.IsUnknown() {
		if toAcceptedConsumerTerms, ok := to.GetAcceptedConsumerTerms(ctx); ok {
			if fromAcceptedConsumerTerms, ok := from.GetAcceptedConsumerTerms(ctx); ok {
				toAcceptedConsumerTerms.SyncFieldsDuringRead(ctx, fromAcceptedConsumerTerms)
				to.SetAcceptedConsumerTerms(ctx, toAcceptedConsumerTerms)
			}
		}
	}
}

func (m CreatePersonalizationRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["accepted_consumer_terms"] = attrs["accepted_consumer_terms"].SetRequired()
	attrs["accepted_consumer_terms"] = attrs["accepted_consumer_terms"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["comment"] = attrs["comment"].SetOptional()
	attrs["company"] = attrs["company"].SetOptional()
	attrs["first_name"] = attrs["first_name"].SetOptional()
	attrs["intended_use"] = attrs["intended_use"].SetRequired()
	attrs["is_from_lighthouse"] = attrs["is_from_lighthouse"].SetOptional()
	attrs["last_name"] = attrs["last_name"].SetOptional()
	attrs["recipient_type"] = attrs["recipient_type"].SetOptional()
	attrs["listing_id"] = attrs["listing_id"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in CreatePersonalizationRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m CreatePersonalizationRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"accepted_consumer_terms": reflect.TypeFor[ConsumerTerms_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, CreatePersonalizationRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m CreatePersonalizationRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"accepted_consumer_terms": m.AcceptedConsumerTerms,
			"comment":                 m.Comment,
			"company":                 m.Company,
			"first_name":              m.FirstName,
			"intended_use":            m.IntendedUse,
			"is_from_lighthouse":      m.IsFromLighthouse,
			"last_name":               m.LastName,
			"listing_id":              m.ListingId,
			"recipient_type":          m.RecipientType,
		})
}

// Type implements basetypes.ObjectValuable.
func (m CreatePersonalizationRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"accepted_consumer_terms": basetypes.ListType{
				ElemType: ConsumerTerms_SdkV2{}.Type(ctx),
			},
			"comment":            types.StringType,
			"company":            types.StringType,
			"first_name":         types.StringType,
			"intended_use":       types.StringType,
			"is_from_lighthouse": types.BoolType,
			"last_name":          types.StringType,
			"listing_id":         types.StringType,
			"recipient_type":     types.StringType,
		},
	}
}

// GetAcceptedConsumerTerms returns the value of the AcceptedConsumerTerms field in CreatePersonalizationRequest_SdkV2 as
// a ConsumerTerms_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *CreatePersonalizationRequest_SdkV2) GetAcceptedConsumerTerms(ctx context.Context) (ConsumerTerms_SdkV2, bool) {
	var e ConsumerTerms_SdkV2
	if m.AcceptedConsumerTerms.IsNull() || m.AcceptedConsumerTerms.IsUnknown() {
		return e, false
	}
	var v []ConsumerTerms_SdkV2
	d := m.AcceptedConsumerTerms.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetAcceptedConsumerTerms sets the value of the AcceptedConsumerTerms field in CreatePersonalizationRequest_SdkV2.
func (m *CreatePersonalizationRequest_SdkV2) SetAcceptedConsumerTerms(ctx context.Context, v ConsumerTerms_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["accepted_consumer_terms"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.AcceptedConsumerTerms = types.ListValueMust(t, vs)
}

type CreatePersonalizationRequestResponse_SdkV2 struct {
	Id types.String `tfsdk:"id"`
}

func (to *CreatePersonalizationRequestResponse_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from CreatePersonalizationRequestResponse_SdkV2) {
}

func (to *CreatePersonalizationRequestResponse_SdkV2) SyncFieldsDuringRead(ctx context.Context, from CreatePersonalizationRequestResponse_SdkV2) {
}

func (m CreatePersonalizationRequestResponse_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["id"] = attrs["id"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in CreatePersonalizationRequestResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m CreatePersonalizationRequestResponse_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, CreatePersonalizationRequestResponse_SdkV2
// only implements ToObjectValue() and Type().
func (m CreatePersonalizationRequestResponse_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"id": m.Id,
		})
}

// Type implements basetypes.ObjectValuable.
func (m CreatePersonalizationRequestResponse_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"id": types.StringType,
		},
	}
}

type CreateProviderAnalyticsDashboardRequest_SdkV2 struct {
}

func (to *CreateProviderAnalyticsDashboardRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from CreateProviderAnalyticsDashboardRequest_SdkV2) {
}

func (to *CreateProviderAnalyticsDashboardRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from CreateProviderAnalyticsDashboardRequest_SdkV2) {
}

func (m CreateProviderAnalyticsDashboardRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in CreateProviderAnalyticsDashboardRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m CreateProviderAnalyticsDashboardRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, CreateProviderAnalyticsDashboardRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m CreateProviderAnalyticsDashboardRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{})
}

// Type implements basetypes.ObjectValuable.
func (m CreateProviderAnalyticsDashboardRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{},
	}
}

type CreateProviderRequest_SdkV2 struct {
	// Provider profile to create.
	Provider types.List `tfsdk:"provider"`
}

func (to *CreateProviderRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from CreateProviderRequest_SdkV2) {
	if !from.Provider.IsNull() && !from.Provider.IsUnknown() {
		if toProvider, ok := to.GetProvider(ctx); ok {
			if fromProvider, ok := from.GetProvider(ctx); ok {
				// Recursively sync the fields of Provider
				toProvider.SyncFieldsDuringCreateOrUpdate(ctx, fromProvider)
				to.SetProvider(ctx, toProvider)
			}
		}
	}
}

func (to *CreateProviderRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from CreateProviderRequest_SdkV2) {
	if !from.Provider.IsNull() && !from.Provider.IsUnknown() {
		if toProvider, ok := to.GetProvider(ctx); ok {
			if fromProvider, ok := from.GetProvider(ctx); ok {
				toProvider.SyncFieldsDuringRead(ctx, fromProvider)
				to.SetProvider(ctx, toProvider)
			}
		}
	}
}

func (m CreateProviderRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["provider"] = attrs["provider"].SetRequired()
	attrs["provider"] = attrs["provider"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in CreateProviderRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m CreateProviderRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"provider": reflect.TypeFor[ProviderInfo_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, CreateProviderRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m CreateProviderRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"provider": m.Provider,
		})
}

// Type implements basetypes.ObjectValuable.
func (m CreateProviderRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"provider": basetypes.ListType{
				ElemType: ProviderInfo_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetProvider returns the value of the Provider field in CreateProviderRequest_SdkV2 as
// a ProviderInfo_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *CreateProviderRequest_SdkV2) GetProvider(ctx context.Context) (ProviderInfo_SdkV2, bool) {
	var e ProviderInfo_SdkV2
	if m.Provider.IsNull() || m.Provider.IsUnknown() {
		return e, false
	}
	var v []ProviderInfo_SdkV2
	d := m.Provider.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetProvider sets the value of the Provider field in CreateProviderRequest_SdkV2.
func (m *CreateProviderRequest_SdkV2) SetProvider(ctx context.Context, v ProviderInfo_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["provider"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Provider = types.ListValueMust(t, vs)
}

type CreateProviderResponse_SdkV2 struct {
	// ID of the created provider profile.
	Id types.String `tfsdk:"id"`
}

func (to *CreateProviderResponse_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from CreateProviderResponse_SdkV2) {
}

func (to *CreateProviderResponse_SdkV2) SyncFieldsDuringRead(ctx context.Context, from CreateProviderResponse_SdkV2) {
}

func (m CreateProviderResponse_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["id"] = attrs["id"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in CreateProviderResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m CreateProviderResponse_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, CreateProviderResponse_SdkV2
// only implements ToObjectValue() and Type().
func (m CreateProviderResponse_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"id": m.Id,
		})
}

// Type implements basetypes.ObjectValuable.
func (m CreateProviderResponse_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"id": types.StringType,
		},
	}
}

type DataRefreshInfo_SdkV2 struct {
	// Number of time units. Must be greater than zero.
	Interval types.Int64 `tfsdk:"interval"`
	// Time unit that the interval is expressed in.
	Unit types.String `tfsdk:"unit"`
}

func (to *DataRefreshInfo_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from DataRefreshInfo_SdkV2) {
}

func (to *DataRefreshInfo_SdkV2) SyncFieldsDuringRead(ctx context.Context, from DataRefreshInfo_SdkV2) {
}

func (m DataRefreshInfo_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["interval"] = attrs["interval"].SetRequired()
	attrs["unit"] = attrs["unit"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in DataRefreshInfo.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m DataRefreshInfo_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, DataRefreshInfo_SdkV2
// only implements ToObjectValue() and Type().
func (m DataRefreshInfo_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"interval": m.Interval,
			"unit":     m.Unit,
		})
}

// Type implements basetypes.ObjectValuable.
func (m DataRefreshInfo_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"interval": types.Int64Type,
			"unit":     types.StringType,
		},
	}
}

type DeleteExchangeFilterRequest_SdkV2 struct {
	Id types.String `tfsdk:"-"`
}

func (to *DeleteExchangeFilterRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from DeleteExchangeFilterRequest_SdkV2) {
}

func (to *DeleteExchangeFilterRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from DeleteExchangeFilterRequest_SdkV2) {
}

func (m DeleteExchangeFilterRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["id"] = attrs["id"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in DeleteExchangeFilterRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m DeleteExchangeFilterRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, DeleteExchangeFilterRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m DeleteExchangeFilterRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"id": m.Id,
		})
}

// Type implements basetypes.ObjectValuable.
func (m DeleteExchangeFilterRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"id": types.StringType,
		},
	}
}

type DeleteExchangeFilterResponse_SdkV2 struct {
}

func (to *DeleteExchangeFilterResponse_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from DeleteExchangeFilterResponse_SdkV2) {
}

func (to *DeleteExchangeFilterResponse_SdkV2) SyncFieldsDuringRead(ctx context.Context, from DeleteExchangeFilterResponse_SdkV2) {
}

func (m DeleteExchangeFilterResponse_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in DeleteExchangeFilterResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m DeleteExchangeFilterResponse_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, DeleteExchangeFilterResponse_SdkV2
// only implements ToObjectValue() and Type().
func (m DeleteExchangeFilterResponse_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{})
}

// Type implements basetypes.ObjectValuable.
func (m DeleteExchangeFilterResponse_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{},
	}
}

type DeleteExchangeRequest_SdkV2 struct {
	Id types.String `tfsdk:"-"`
}

func (to *DeleteExchangeRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from DeleteExchangeRequest_SdkV2) {
}

func (to *DeleteExchangeRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from DeleteExchangeRequest_SdkV2) {
}

func (m DeleteExchangeRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["id"] = attrs["id"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in DeleteExchangeRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m DeleteExchangeRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, DeleteExchangeRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m DeleteExchangeRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"id": m.Id,
		})
}

// Type implements basetypes.ObjectValuable.
func (m DeleteExchangeRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"id": types.StringType,
		},
	}
}

type DeleteExchangeResponse_SdkV2 struct {
}

func (to *DeleteExchangeResponse_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from DeleteExchangeResponse_SdkV2) {
}

func (to *DeleteExchangeResponse_SdkV2) SyncFieldsDuringRead(ctx context.Context, from DeleteExchangeResponse_SdkV2) {
}

func (m DeleteExchangeResponse_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in DeleteExchangeResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m DeleteExchangeResponse_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, DeleteExchangeResponse_SdkV2
// only implements ToObjectValue() and Type().
func (m DeleteExchangeResponse_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{})
}

// Type implements basetypes.ObjectValuable.
func (m DeleteExchangeResponse_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{},
	}
}

type DeleteFileRequest_SdkV2 struct {
	// ID of the file to delete.
	FileId types.String `tfsdk:"-"`
}

func (to *DeleteFileRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from DeleteFileRequest_SdkV2) {
}

func (to *DeleteFileRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from DeleteFileRequest_SdkV2) {
}

func (m DeleteFileRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["file_id"] = attrs["file_id"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in DeleteFileRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m DeleteFileRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, DeleteFileRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m DeleteFileRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"file_id": m.FileId,
		})
}

// Type implements basetypes.ObjectValuable.
func (m DeleteFileRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"file_id": types.StringType,
		},
	}
}

type DeleteFileResponse_SdkV2 struct {
}

func (to *DeleteFileResponse_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from DeleteFileResponse_SdkV2) {
}

func (to *DeleteFileResponse_SdkV2) SyncFieldsDuringRead(ctx context.Context, from DeleteFileResponse_SdkV2) {
}

func (m DeleteFileResponse_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in DeleteFileResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m DeleteFileResponse_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, DeleteFileResponse_SdkV2
// only implements ToObjectValue() and Type().
func (m DeleteFileResponse_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{})
}

// Type implements basetypes.ObjectValuable.
func (m DeleteFileResponse_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{},
	}
}

type DeleteInstallationRequest_SdkV2 struct {
	InstallationId types.String `tfsdk:"-"`

	ListingId types.String `tfsdk:"-"`
}

func (to *DeleteInstallationRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from DeleteInstallationRequest_SdkV2) {
}

func (to *DeleteInstallationRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from DeleteInstallationRequest_SdkV2) {
}

func (m DeleteInstallationRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["listing_id"] = attrs["listing_id"].SetRequired()
	attrs["installation_id"] = attrs["installation_id"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in DeleteInstallationRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m DeleteInstallationRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, DeleteInstallationRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m DeleteInstallationRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"installation_id": m.InstallationId,
			"listing_id":      m.ListingId,
		})
}

// Type implements basetypes.ObjectValuable.
func (m DeleteInstallationRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"installation_id": types.StringType,
			"listing_id":      types.StringType,
		},
	}
}

type DeleteInstallationResponse_SdkV2 struct {
}

func (to *DeleteInstallationResponse_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from DeleteInstallationResponse_SdkV2) {
}

func (to *DeleteInstallationResponse_SdkV2) SyncFieldsDuringRead(ctx context.Context, from DeleteInstallationResponse_SdkV2) {
}

func (m DeleteInstallationResponse_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in DeleteInstallationResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m DeleteInstallationResponse_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, DeleteInstallationResponse_SdkV2
// only implements ToObjectValue() and Type().
func (m DeleteInstallationResponse_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{})
}

// Type implements basetypes.ObjectValuable.
func (m DeleteInstallationResponse_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{},
	}
}

type DeleteListingRequest_SdkV2 struct {
	// ID of the listing to delete.
	Id types.String `tfsdk:"-"`
}

func (to *DeleteListingRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from DeleteListingRequest_SdkV2) {
}

func (to *DeleteListingRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from DeleteListingRequest_SdkV2) {
}

func (m DeleteListingRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["id"] = attrs["id"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in DeleteListingRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m DeleteListingRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, DeleteListingRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m DeleteListingRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"id": m.Id,
		})
}

// Type implements basetypes.ObjectValuable.
func (m DeleteListingRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"id": types.StringType,
		},
	}
}

type DeleteListingResponse_SdkV2 struct {
}

func (to *DeleteListingResponse_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from DeleteListingResponse_SdkV2) {
}

func (to *DeleteListingResponse_SdkV2) SyncFieldsDuringRead(ctx context.Context, from DeleteListingResponse_SdkV2) {
}

func (m DeleteListingResponse_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in DeleteListingResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m DeleteListingResponse_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, DeleteListingResponse_SdkV2
// only implements ToObjectValue() and Type().
func (m DeleteListingResponse_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{})
}

// Type implements basetypes.ObjectValuable.
func (m DeleteListingResponse_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{},
	}
}

type DeleteProviderRequest_SdkV2 struct {
	// ID of the provider profile to delete.
	Id types.String `tfsdk:"-"`
}

func (to *DeleteProviderRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from DeleteProviderRequest_SdkV2) {
}

func (to *DeleteProviderRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from DeleteProviderRequest_SdkV2) {
}

func (m DeleteProviderRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["id"] = attrs["id"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in DeleteProviderRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m DeleteProviderRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, DeleteProviderRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m DeleteProviderRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"id": m.Id,
		})
}

// Type implements basetypes.ObjectValuable.
func (m DeleteProviderRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"id": types.StringType,
		},
	}
}

type DeleteProviderResponse_SdkV2 struct {
}

func (to *DeleteProviderResponse_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from DeleteProviderResponse_SdkV2) {
}

func (to *DeleteProviderResponse_SdkV2) SyncFieldsDuringRead(ctx context.Context, from DeleteProviderResponse_SdkV2) {
}

func (m DeleteProviderResponse_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in DeleteProviderResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m DeleteProviderResponse_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, DeleteProviderResponse_SdkV2
// only implements ToObjectValue() and Type().
func (m DeleteProviderResponse_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{})
}

// Type implements basetypes.ObjectValuable.
func (m DeleteProviderResponse_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{},
	}
}

type Exchange_SdkV2 struct {
	Comment types.String `tfsdk:"comment"`

	CreatedAt types.Int64 `tfsdk:"created_at"`

	CreatedBy types.String `tfsdk:"created_by"`

	Filters types.List `tfsdk:"filters"`

	Id types.String `tfsdk:"id"`

	LinkedListings types.List `tfsdk:"linked_listings"`

	Name types.String `tfsdk:"name"`

	UpdatedAt types.Int64 `tfsdk:"updated_at"`

	UpdatedBy types.String `tfsdk:"updated_by"`
}

func (to *Exchange_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from Exchange_SdkV2) {
	if !from.Filters.IsNull() && !from.Filters.IsUnknown() && to.Filters.IsNull() && len(from.Filters.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Filters, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Filters = from.Filters
	}
	if !from.Filters.IsNull() && !from.Filters.IsUnknown() {
		if toFilters, ok := to.GetFilters(ctx); ok {
			if fromFilters, ok := from.GetFilters(ctx); ok {
				// Recursively sync the fields of each Filters element by position.
				for i := range toFilters {
					if i < len(fromFilters) {
						toFilters[i].SyncFieldsDuringCreateOrUpdate(ctx, fromFilters[i])
					}
				}
				to.SetFilters(ctx, toFilters)
			}
		}
	}
	if !from.LinkedListings.IsNull() && !from.LinkedListings.IsUnknown() && to.LinkedListings.IsNull() && len(from.LinkedListings.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for LinkedListings, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.LinkedListings = from.LinkedListings
	}
	if !from.LinkedListings.IsNull() && !from.LinkedListings.IsUnknown() {
		if toLinkedListings, ok := to.GetLinkedListings(ctx); ok {
			if fromLinkedListings, ok := from.GetLinkedListings(ctx); ok {
				// Recursively sync the fields of each LinkedListings element by position.
				for i := range toLinkedListings {
					if i < len(fromLinkedListings) {
						toLinkedListings[i].SyncFieldsDuringCreateOrUpdate(ctx, fromLinkedListings[i])
					}
				}
				to.SetLinkedListings(ctx, toLinkedListings)
			}
		}
	}
}

func (to *Exchange_SdkV2) SyncFieldsDuringRead(ctx context.Context, from Exchange_SdkV2) {
	if !from.Filters.IsNull() && !from.Filters.IsUnknown() && to.Filters.IsNull() && len(from.Filters.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Filters, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Filters = from.Filters
	}
	if !from.Filters.IsNull() && !from.Filters.IsUnknown() {
		if toFilters, ok := to.GetFilters(ctx); ok {
			if fromFilters, ok := from.GetFilters(ctx); ok {
				for i := range toFilters {
					if i < len(fromFilters) {
						toFilters[i].SyncFieldsDuringRead(ctx, fromFilters[i])
					}
				}
				to.SetFilters(ctx, toFilters)
			}
		}
	}
	if !from.LinkedListings.IsNull() && !from.LinkedListings.IsUnknown() && to.LinkedListings.IsNull() && len(from.LinkedListings.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for LinkedListings, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.LinkedListings = from.LinkedListings
	}
	if !from.LinkedListings.IsNull() && !from.LinkedListings.IsUnknown() {
		if toLinkedListings, ok := to.GetLinkedListings(ctx); ok {
			if fromLinkedListings, ok := from.GetLinkedListings(ctx); ok {
				for i := range toLinkedListings {
					if i < len(fromLinkedListings) {
						toLinkedListings[i].SyncFieldsDuringRead(ctx, fromLinkedListings[i])
					}
				}
				to.SetLinkedListings(ctx, toLinkedListings)
			}
		}
	}
}

func (m Exchange_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["comment"] = attrs["comment"].SetOptional()
	attrs["created_at"] = attrs["created_at"].SetOptional()
	attrs["created_by"] = attrs["created_by"].SetOptional()
	attrs["filters"] = attrs["filters"].SetOptional()
	attrs["id"] = attrs["id"].SetOptional()
	attrs["linked_listings"] = attrs["linked_listings"].SetOptional()
	attrs["name"] = attrs["name"].SetRequired()
	attrs["updated_at"] = attrs["updated_at"].SetOptional()
	attrs["updated_by"] = attrs["updated_by"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in Exchange.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m Exchange_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"filters":         reflect.TypeFor[ExchangeFilter_SdkV2](),
		"linked_listings": reflect.TypeFor[ExchangeListing_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, Exchange_SdkV2
// only implements ToObjectValue() and Type().
func (m Exchange_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"comment":         m.Comment,
			"created_at":      m.CreatedAt,
			"created_by":      m.CreatedBy,
			"filters":         m.Filters,
			"id":              m.Id,
			"linked_listings": m.LinkedListings,
			"name":            m.Name,
			"updated_at":      m.UpdatedAt,
			"updated_by":      m.UpdatedBy,
		})
}

// Type implements basetypes.ObjectValuable.
func (m Exchange_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"comment":    types.StringType,
			"created_at": types.Int64Type,
			"created_by": types.StringType,
			"filters": basetypes.ListType{
				ElemType: ExchangeFilter_SdkV2{}.Type(ctx),
			},
			"id": types.StringType,
			"linked_listings": basetypes.ListType{
				ElemType: ExchangeListing_SdkV2{}.Type(ctx),
			},
			"name":       types.StringType,
			"updated_at": types.Int64Type,
			"updated_by": types.StringType,
		},
	}
}

// GetFilters returns the value of the Filters field in Exchange_SdkV2 as
// a slice of ExchangeFilter_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *Exchange_SdkV2) GetFilters(ctx context.Context) ([]ExchangeFilter_SdkV2, bool) {
	if m.Filters.IsNull() || m.Filters.IsUnknown() {
		return nil, false
	}
	var v []ExchangeFilter_SdkV2
	d := m.Filters.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetFilters sets the value of the Filters field in Exchange_SdkV2.
func (m *Exchange_SdkV2) SetFilters(ctx context.Context, v []ExchangeFilter_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["filters"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Filters = types.ListValueMust(t, vs)
}

// GetLinkedListings returns the value of the LinkedListings field in Exchange_SdkV2 as
// a slice of ExchangeListing_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *Exchange_SdkV2) GetLinkedListings(ctx context.Context) ([]ExchangeListing_SdkV2, bool) {
	if m.LinkedListings.IsNull() || m.LinkedListings.IsUnknown() {
		return nil, false
	}
	var v []ExchangeListing_SdkV2
	d := m.LinkedListings.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetLinkedListings sets the value of the LinkedListings field in Exchange_SdkV2.
func (m *Exchange_SdkV2) SetLinkedListings(ctx context.Context, v []ExchangeListing_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["linked_listings"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.LinkedListings = types.ListValueMust(t, vs)
}

type ExchangeFilter_SdkV2 struct {
	CreatedAt types.Int64 `tfsdk:"created_at"`

	CreatedBy types.String `tfsdk:"created_by"`

	ExchangeId types.String `tfsdk:"exchange_id"`

	FilterType types.String `tfsdk:"filter_type"`

	FilterValue types.String `tfsdk:"filter_value"`

	Id types.String `tfsdk:"id"`

	Name types.String `tfsdk:"name"`

	UpdatedAt types.Int64 `tfsdk:"updated_at"`

	UpdatedBy types.String `tfsdk:"updated_by"`
}

func (to *ExchangeFilter_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ExchangeFilter_SdkV2) {
}

func (to *ExchangeFilter_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ExchangeFilter_SdkV2) {
}

func (m ExchangeFilter_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["created_at"] = attrs["created_at"].SetOptional()
	attrs["created_by"] = attrs["created_by"].SetOptional()
	attrs["exchange_id"] = attrs["exchange_id"].SetRequired()
	attrs["filter_type"] = attrs["filter_type"].SetRequired()
	attrs["filter_value"] = attrs["filter_value"].SetRequired()
	attrs["id"] = attrs["id"].SetOptional()
	attrs["name"] = attrs["name"].SetOptional()
	attrs["updated_at"] = attrs["updated_at"].SetOptional()
	attrs["updated_by"] = attrs["updated_by"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ExchangeFilter.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ExchangeFilter_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ExchangeFilter_SdkV2
// only implements ToObjectValue() and Type().
func (m ExchangeFilter_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"created_at":   m.CreatedAt,
			"created_by":   m.CreatedBy,
			"exchange_id":  m.ExchangeId,
			"filter_type":  m.FilterType,
			"filter_value": m.FilterValue,
			"id":           m.Id,
			"name":         m.Name,
			"updated_at":   m.UpdatedAt,
			"updated_by":   m.UpdatedBy,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ExchangeFilter_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"created_at":   types.Int64Type,
			"created_by":   types.StringType,
			"exchange_id":  types.StringType,
			"filter_type":  types.StringType,
			"filter_value": types.StringType,
			"id":           types.StringType,
			"name":         types.StringType,
			"updated_at":   types.Int64Type,
			"updated_by":   types.StringType,
		},
	}
}

type ExchangeListing_SdkV2 struct {
	CreatedAt types.Int64 `tfsdk:"created_at"`

	CreatedBy types.String `tfsdk:"created_by"`

	ExchangeId types.String `tfsdk:"exchange_id"`

	ExchangeName types.String `tfsdk:"exchange_name"`

	Id types.String `tfsdk:"id"`

	ListingId types.String `tfsdk:"listing_id"`

	ListingName types.String `tfsdk:"listing_name"`
}

func (to *ExchangeListing_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ExchangeListing_SdkV2) {
}

func (to *ExchangeListing_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ExchangeListing_SdkV2) {
}

func (m ExchangeListing_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["created_at"] = attrs["created_at"].SetOptional()
	attrs["created_by"] = attrs["created_by"].SetOptional()
	attrs["exchange_id"] = attrs["exchange_id"].SetOptional()
	attrs["exchange_name"] = attrs["exchange_name"].SetOptional()
	attrs["id"] = attrs["id"].SetOptional()
	attrs["listing_id"] = attrs["listing_id"].SetOptional()
	attrs["listing_name"] = attrs["listing_name"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ExchangeListing.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ExchangeListing_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ExchangeListing_SdkV2
// only implements ToObjectValue() and Type().
func (m ExchangeListing_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"created_at":    m.CreatedAt,
			"created_by":    m.CreatedBy,
			"exchange_id":   m.ExchangeId,
			"exchange_name": m.ExchangeName,
			"id":            m.Id,
			"listing_id":    m.ListingId,
			"listing_name":  m.ListingName,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ExchangeListing_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"created_at":    types.Int64Type,
			"created_by":    types.StringType,
			"exchange_id":   types.StringType,
			"exchange_name": types.StringType,
			"id":            types.StringType,
			"listing_id":    types.StringType,
			"listing_name":  types.StringType,
		},
	}
}

type FileInfo_SdkV2 struct {
	// Time the file was created, in epoch milliseconds.
	CreatedAt types.Int64 `tfsdk:"created_at"`
	// Name displayed to users for applicable files, e.g. embedded notebooks
	DisplayName types.String `tfsdk:"display_name"`
	// Short-lived URL for downloading the file content.
	DownloadLink types.String `tfsdk:"download_link"`
	// Provider or listing that the file belongs to.
	FileParent types.List `tfsdk:"file_parent"`
	// ID of the file.
	Id types.String `tfsdk:"id"`
	// Purpose of the file, such as a provider icon or a notebook attached to a
	// listing.
	MarketplaceFileType types.String `tfsdk:"marketplace_file_type"`
	// MIME type of the file content, for example text/html for notebooks or
	// image/png for icons.
	MimeType types.String `tfsdk:"mime_type"`
	// Processing status of the file. New files start in FILE_STATUS_STAGING and
	// become FILE_STATUS_PUBLISHED after Databricks has sanitized them.
	Status types.String `tfsdk:"status"`
	// Populated if status is in a failed state with more information on reason
	// for the failure.
	StatusMessage types.String `tfsdk:"status_message"`
	// Time the file was last updated, in epoch milliseconds.
	UpdatedAt types.Int64 `tfsdk:"updated_at"`
}

func (to *FileInfo_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from FileInfo_SdkV2) {
	if !from.FileParent.IsNull() && !from.FileParent.IsUnknown() {
		if toFileParent, ok := to.GetFileParent(ctx); ok {
			if fromFileParent, ok := from.GetFileParent(ctx); ok {
				// Recursively sync the fields of FileParent
				toFileParent.SyncFieldsDuringCreateOrUpdate(ctx, fromFileParent)
				to.SetFileParent(ctx, toFileParent)
			}
		}
	}
}

func (to *FileInfo_SdkV2) SyncFieldsDuringRead(ctx context.Context, from FileInfo_SdkV2) {
	if !from.FileParent.IsNull() && !from.FileParent.IsUnknown() {
		if toFileParent, ok := to.GetFileParent(ctx); ok {
			if fromFileParent, ok := from.GetFileParent(ctx); ok {
				toFileParent.SyncFieldsDuringRead(ctx, fromFileParent)
				to.SetFileParent(ctx, toFileParent)
			}
		}
	}
}

func (m FileInfo_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["created_at"] = attrs["created_at"].SetOptional()
	attrs["display_name"] = attrs["display_name"].SetOptional()
	attrs["download_link"] = attrs["download_link"].SetOptional()
	attrs["file_parent"] = attrs["file_parent"].SetOptional()
	attrs["file_parent"] = attrs["file_parent"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["id"] = attrs["id"].SetOptional()
	attrs["marketplace_file_type"] = attrs["marketplace_file_type"].SetOptional()
	attrs["mime_type"] = attrs["mime_type"].SetOptional()
	attrs["status"] = attrs["status"].SetOptional()
	attrs["status_message"] = attrs["status_message"].SetOptional()
	attrs["updated_at"] = attrs["updated_at"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in FileInfo.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m FileInfo_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"file_parent": reflect.TypeFor[FileParent_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, FileInfo_SdkV2
// only implements ToObjectValue() and Type().
func (m FileInfo_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"created_at":            m.CreatedAt,
			"display_name":          m.DisplayName,
			"download_link":         m.DownloadLink,
			"file_parent":           m.FileParent,
			"id":                    m.Id,
			"marketplace_file_type": m.MarketplaceFileType,
			"mime_type":             m.MimeType,
			"status":                m.Status,
			"status_message":        m.StatusMessage,
			"updated_at":            m.UpdatedAt,
		})
}

// Type implements basetypes.ObjectValuable.
func (m FileInfo_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"created_at":    types.Int64Type,
			"display_name":  types.StringType,
			"download_link": types.StringType,
			"file_parent": basetypes.ListType{
				ElemType: FileParent_SdkV2{}.Type(ctx),
			},
			"id":                    types.StringType,
			"marketplace_file_type": types.StringType,
			"mime_type":             types.StringType,
			"status":                types.StringType,
			"status_message":        types.StringType,
			"updated_at":            types.Int64Type,
		},
	}
}

// GetFileParent returns the value of the FileParent field in FileInfo_SdkV2 as
// a FileParent_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *FileInfo_SdkV2) GetFileParent(ctx context.Context) (FileParent_SdkV2, bool) {
	var e FileParent_SdkV2
	if m.FileParent.IsNull() || m.FileParent.IsUnknown() {
		return e, false
	}
	var v []FileParent_SdkV2
	d := m.FileParent.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetFileParent sets the value of the FileParent field in FileInfo_SdkV2.
func (m *FileInfo_SdkV2) SetFileParent(ctx context.Context, v FileParent_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["file_parent"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.FileParent = types.ListValueMust(t, vs)
}

type FileParent_SdkV2 struct {
	// Type of the parent: PROVIDER for provider icons, LISTING for notebooks
	// attached to a listing.
	FileParentType types.String `tfsdk:"file_parent_type"`
	// ID of the provider or listing that the file belongs to.
	ParentId types.String `tfsdk:"parent_id"`
}

func (to *FileParent_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from FileParent_SdkV2) {
}

func (to *FileParent_SdkV2) SyncFieldsDuringRead(ctx context.Context, from FileParent_SdkV2) {
}

func (m FileParent_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["file_parent_type"] = attrs["file_parent_type"].SetOptional()
	attrs["parent_id"] = attrs["parent_id"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in FileParent.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m FileParent_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, FileParent_SdkV2
// only implements ToObjectValue() and Type().
func (m FileParent_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"file_parent_type": m.FileParentType,
			"parent_id":        m.ParentId,
		})
}

// Type implements basetypes.ObjectValuable.
func (m FileParent_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"file_parent_type": types.StringType,
			"parent_id":        types.StringType,
		},
	}
}

type GetExchangeRequest_SdkV2 struct {
	Id types.String `tfsdk:"-"`
}

func (to *GetExchangeRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from GetExchangeRequest_SdkV2) {
}

func (to *GetExchangeRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from GetExchangeRequest_SdkV2) {
}

func (m GetExchangeRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["id"] = attrs["id"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in GetExchangeRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m GetExchangeRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, GetExchangeRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m GetExchangeRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"id": m.Id,
		})
}

// Type implements basetypes.ObjectValuable.
func (m GetExchangeRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"id": types.StringType,
		},
	}
}

type GetExchangeResponse_SdkV2 struct {
	Exchange types.List `tfsdk:"exchange"`
}

func (to *GetExchangeResponse_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from GetExchangeResponse_SdkV2) {
	if !from.Exchange.IsNull() && !from.Exchange.IsUnknown() {
		if toExchange, ok := to.GetExchange(ctx); ok {
			if fromExchange, ok := from.GetExchange(ctx); ok {
				// Recursively sync the fields of Exchange
				toExchange.SyncFieldsDuringCreateOrUpdate(ctx, fromExchange)
				to.SetExchange(ctx, toExchange)
			}
		}
	}
}

func (to *GetExchangeResponse_SdkV2) SyncFieldsDuringRead(ctx context.Context, from GetExchangeResponse_SdkV2) {
	if !from.Exchange.IsNull() && !from.Exchange.IsUnknown() {
		if toExchange, ok := to.GetExchange(ctx); ok {
			if fromExchange, ok := from.GetExchange(ctx); ok {
				toExchange.SyncFieldsDuringRead(ctx, fromExchange)
				to.SetExchange(ctx, toExchange)
			}
		}
	}
}

func (m GetExchangeResponse_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["exchange"] = attrs["exchange"].SetOptional()
	attrs["exchange"] = attrs["exchange"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in GetExchangeResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m GetExchangeResponse_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"exchange": reflect.TypeFor[Exchange_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, GetExchangeResponse_SdkV2
// only implements ToObjectValue() and Type().
func (m GetExchangeResponse_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"exchange": m.Exchange,
		})
}

// Type implements basetypes.ObjectValuable.
func (m GetExchangeResponse_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"exchange": basetypes.ListType{
				ElemType: Exchange_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetExchange returns the value of the Exchange field in GetExchangeResponse_SdkV2 as
// a Exchange_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *GetExchangeResponse_SdkV2) GetExchange(ctx context.Context) (Exchange_SdkV2, bool) {
	var e Exchange_SdkV2
	if m.Exchange.IsNull() || m.Exchange.IsUnknown() {
		return e, false
	}
	var v []Exchange_SdkV2
	d := m.Exchange.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetExchange sets the value of the Exchange field in GetExchangeResponse_SdkV2.
func (m *GetExchangeResponse_SdkV2) SetExchange(ctx context.Context, v Exchange_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["exchange"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Exchange = types.ListValueMust(t, vs)
}

type GetFileRequest_SdkV2 struct {
	// ID of the file.
	FileId types.String `tfsdk:"-"`
}

func (to *GetFileRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from GetFileRequest_SdkV2) {
}

func (to *GetFileRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from GetFileRequest_SdkV2) {
}

func (m GetFileRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["file_id"] = attrs["file_id"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in GetFileRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m GetFileRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, GetFileRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m GetFileRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"file_id": m.FileId,
		})
}

// Type implements basetypes.ObjectValuable.
func (m GetFileRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"file_id": types.StringType,
		},
	}
}

type GetFileResponse_SdkV2 struct {
	// Metadata of the file.
	FileInfo types.List `tfsdk:"file_info"`
}

func (to *GetFileResponse_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from GetFileResponse_SdkV2) {
	if !from.FileInfo.IsNull() && !from.FileInfo.IsUnknown() {
		if toFileInfo, ok := to.GetFileInfo(ctx); ok {
			if fromFileInfo, ok := from.GetFileInfo(ctx); ok {
				// Recursively sync the fields of FileInfo
				toFileInfo.SyncFieldsDuringCreateOrUpdate(ctx, fromFileInfo)
				to.SetFileInfo(ctx, toFileInfo)
			}
		}
	}
}

func (to *GetFileResponse_SdkV2) SyncFieldsDuringRead(ctx context.Context, from GetFileResponse_SdkV2) {
	if !from.FileInfo.IsNull() && !from.FileInfo.IsUnknown() {
		if toFileInfo, ok := to.GetFileInfo(ctx); ok {
			if fromFileInfo, ok := from.GetFileInfo(ctx); ok {
				toFileInfo.SyncFieldsDuringRead(ctx, fromFileInfo)
				to.SetFileInfo(ctx, toFileInfo)
			}
		}
	}
}

func (m GetFileResponse_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["file_info"] = attrs["file_info"].SetOptional()
	attrs["file_info"] = attrs["file_info"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in GetFileResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m GetFileResponse_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"file_info": reflect.TypeFor[FileInfo_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, GetFileResponse_SdkV2
// only implements ToObjectValue() and Type().
func (m GetFileResponse_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"file_info": m.FileInfo,
		})
}

// Type implements basetypes.ObjectValuable.
func (m GetFileResponse_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"file_info": basetypes.ListType{
				ElemType: FileInfo_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetFileInfo returns the value of the FileInfo field in GetFileResponse_SdkV2 as
// a FileInfo_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *GetFileResponse_SdkV2) GetFileInfo(ctx context.Context) (FileInfo_SdkV2, bool) {
	var e FileInfo_SdkV2
	if m.FileInfo.IsNull() || m.FileInfo.IsUnknown() {
		return e, false
	}
	var v []FileInfo_SdkV2
	d := m.FileInfo.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetFileInfo sets the value of the FileInfo field in GetFileResponse_SdkV2.
func (m *GetFileResponse_SdkV2) SetFileInfo(ctx context.Context, v FileInfo_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["file_info"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.FileInfo = types.ListValueMust(t, vs)
}

type GetLatestVersionProviderAnalyticsDashboardRequest_SdkV2 struct {
}

func (to *GetLatestVersionProviderAnalyticsDashboardRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from GetLatestVersionProviderAnalyticsDashboardRequest_SdkV2) {
}

func (to *GetLatestVersionProviderAnalyticsDashboardRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from GetLatestVersionProviderAnalyticsDashboardRequest_SdkV2) {
}

func (m GetLatestVersionProviderAnalyticsDashboardRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in GetLatestVersionProviderAnalyticsDashboardRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m GetLatestVersionProviderAnalyticsDashboardRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, GetLatestVersionProviderAnalyticsDashboardRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m GetLatestVersionProviderAnalyticsDashboardRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{})
}

// Type implements basetypes.ObjectValuable.
func (m GetLatestVersionProviderAnalyticsDashboardRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{},
	}
}

type GetLatestVersionProviderAnalyticsDashboardResponse_SdkV2 struct {
	// Latest available version of the dashboard template.
	Version types.Int64 `tfsdk:"version"`
}

func (to *GetLatestVersionProviderAnalyticsDashboardResponse_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from GetLatestVersionProviderAnalyticsDashboardResponse_SdkV2) {
}

func (to *GetLatestVersionProviderAnalyticsDashboardResponse_SdkV2) SyncFieldsDuringRead(ctx context.Context, from GetLatestVersionProviderAnalyticsDashboardResponse_SdkV2) {
}

func (m GetLatestVersionProviderAnalyticsDashboardResponse_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["version"] = attrs["version"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in GetLatestVersionProviderAnalyticsDashboardResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m GetLatestVersionProviderAnalyticsDashboardResponse_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, GetLatestVersionProviderAnalyticsDashboardResponse_SdkV2
// only implements ToObjectValue() and Type().
func (m GetLatestVersionProviderAnalyticsDashboardResponse_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"version": m.Version,
		})
}

// Type implements basetypes.ObjectValuable.
func (m GetLatestVersionProviderAnalyticsDashboardResponse_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"version": types.Int64Type,
		},
	}
}

type GetListingContentMetadataRequest_SdkV2 struct {
	ListingId types.String `tfsdk:"-"`

	PageSize types.Int64 `tfsdk:"-"`

	PageToken types.String `tfsdk:"-"`
}

func (to *GetListingContentMetadataRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from GetListingContentMetadataRequest_SdkV2) {
}

func (to *GetListingContentMetadataRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from GetListingContentMetadataRequest_SdkV2) {
}

func (m GetListingContentMetadataRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["listing_id"] = attrs["listing_id"].SetRequired()
	attrs["page_token"] = attrs["page_token"].SetOptional()
	attrs["page_size"] = attrs["page_size"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in GetListingContentMetadataRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m GetListingContentMetadataRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, GetListingContentMetadataRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m GetListingContentMetadataRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"listing_id": m.ListingId,
			"page_size":  m.PageSize,
			"page_token": m.PageToken,
		})
}

// Type implements basetypes.ObjectValuable.
func (m GetListingContentMetadataRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"listing_id": types.StringType,
			"page_size":  types.Int64Type,
			"page_token": types.StringType,
		},
	}
}

type GetListingContentMetadataResponse_SdkV2 struct {
	NextPageToken types.String `tfsdk:"next_page_token"`

	SharedDataObjects types.List `tfsdk:"shared_data_objects"`
}

func (to *GetListingContentMetadataResponse_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from GetListingContentMetadataResponse_SdkV2) {
	if !from.SharedDataObjects.IsNull() && !from.SharedDataObjects.IsUnknown() && to.SharedDataObjects.IsNull() && len(from.SharedDataObjects.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for SharedDataObjects, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.SharedDataObjects = from.SharedDataObjects
	}
	if !from.SharedDataObjects.IsNull() && !from.SharedDataObjects.IsUnknown() {
		if toSharedDataObjects, ok := to.GetSharedDataObjects(ctx); ok {
			if fromSharedDataObjects, ok := from.GetSharedDataObjects(ctx); ok {
				// Recursively sync the fields of each SharedDataObjects element by position.
				for i := range toSharedDataObjects {
					if i < len(fromSharedDataObjects) {
						toSharedDataObjects[i].SyncFieldsDuringCreateOrUpdate(ctx, fromSharedDataObjects[i])
					}
				}
				to.SetSharedDataObjects(ctx, toSharedDataObjects)
			}
		}
	}
}

func (to *GetListingContentMetadataResponse_SdkV2) SyncFieldsDuringRead(ctx context.Context, from GetListingContentMetadataResponse_SdkV2) {
	if !from.SharedDataObjects.IsNull() && !from.SharedDataObjects.IsUnknown() && to.SharedDataObjects.IsNull() && len(from.SharedDataObjects.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for SharedDataObjects, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.SharedDataObjects = from.SharedDataObjects
	}
	if !from.SharedDataObjects.IsNull() && !from.SharedDataObjects.IsUnknown() {
		if toSharedDataObjects, ok := to.GetSharedDataObjects(ctx); ok {
			if fromSharedDataObjects, ok := from.GetSharedDataObjects(ctx); ok {
				for i := range toSharedDataObjects {
					if i < len(fromSharedDataObjects) {
						toSharedDataObjects[i].SyncFieldsDuringRead(ctx, fromSharedDataObjects[i])
					}
				}
				to.SetSharedDataObjects(ctx, toSharedDataObjects)
			}
		}
	}
}

func (m GetListingContentMetadataResponse_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["next_page_token"] = attrs["next_page_token"].SetOptional()
	attrs["shared_data_objects"] = attrs["shared_data_objects"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in GetListingContentMetadataResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m GetListingContentMetadataResponse_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"shared_data_objects": reflect.TypeFor[SharedDataObject_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, GetListingContentMetadataResponse_SdkV2
// only implements ToObjectValue() and Type().
func (m GetListingContentMetadataResponse_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"next_page_token":     m.NextPageToken,
			"shared_data_objects": m.SharedDataObjects,
		})
}

// Type implements basetypes.ObjectValuable.
func (m GetListingContentMetadataResponse_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"next_page_token": types.StringType,
			"shared_data_objects": basetypes.ListType{
				ElemType: SharedDataObject_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetSharedDataObjects returns the value of the SharedDataObjects field in GetListingContentMetadataResponse_SdkV2 as
// a slice of SharedDataObject_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *GetListingContentMetadataResponse_SdkV2) GetSharedDataObjects(ctx context.Context) ([]SharedDataObject_SdkV2, bool) {
	if m.SharedDataObjects.IsNull() || m.SharedDataObjects.IsUnknown() {
		return nil, false
	}
	var v []SharedDataObject_SdkV2
	d := m.SharedDataObjects.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetSharedDataObjects sets the value of the SharedDataObjects field in GetListingContentMetadataResponse_SdkV2.
func (m *GetListingContentMetadataResponse_SdkV2) SetSharedDataObjects(ctx context.Context, v []SharedDataObject_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["shared_data_objects"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.SharedDataObjects = types.ListValueMust(t, vs)
}

type GetListingRequest_SdkV2 struct {
	Id types.String `tfsdk:"-"`
}

func (to *GetListingRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from GetListingRequest_SdkV2) {
}

func (to *GetListingRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from GetListingRequest_SdkV2) {
}

func (m GetListingRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["id"] = attrs["id"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in GetListingRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m GetListingRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, GetListingRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m GetListingRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"id": m.Id,
		})
}

// Type implements basetypes.ObjectValuable.
func (m GetListingRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"id": types.StringType,
		},
	}
}

type GetListingResponse_SdkV2 struct {
	// The requested listing.
	Listing types.List `tfsdk:"listing"`
}

func (to *GetListingResponse_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from GetListingResponse_SdkV2) {
	if !from.Listing.IsNull() && !from.Listing.IsUnknown() {
		if toListing, ok := to.GetListing(ctx); ok {
			if fromListing, ok := from.GetListing(ctx); ok {
				// Recursively sync the fields of Listing
				toListing.SyncFieldsDuringCreateOrUpdate(ctx, fromListing)
				to.SetListing(ctx, toListing)
			}
		}
	}
}

func (to *GetListingResponse_SdkV2) SyncFieldsDuringRead(ctx context.Context, from GetListingResponse_SdkV2) {
	if !from.Listing.IsNull() && !from.Listing.IsUnknown() {
		if toListing, ok := to.GetListing(ctx); ok {
			if fromListing, ok := from.GetListing(ctx); ok {
				toListing.SyncFieldsDuringRead(ctx, fromListing)
				to.SetListing(ctx, toListing)
			}
		}
	}
}

func (m GetListingResponse_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["listing"] = attrs["listing"].SetOptional()
	attrs["listing"] = attrs["listing"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in GetListingResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m GetListingResponse_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"listing": reflect.TypeFor[Listing_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, GetListingResponse_SdkV2
// only implements ToObjectValue() and Type().
func (m GetListingResponse_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"listing": m.Listing,
		})
}

// Type implements basetypes.ObjectValuable.
func (m GetListingResponse_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"listing": basetypes.ListType{
				ElemType: Listing_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetListing returns the value of the Listing field in GetListingResponse_SdkV2 as
// a Listing_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *GetListingResponse_SdkV2) GetListing(ctx context.Context) (Listing_SdkV2, bool) {
	var e Listing_SdkV2
	if m.Listing.IsNull() || m.Listing.IsUnknown() {
		return e, false
	}
	var v []Listing_SdkV2
	d := m.Listing.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetListing sets the value of the Listing field in GetListingResponse_SdkV2.
func (m *GetListingResponse_SdkV2) SetListing(ctx context.Context, v Listing_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["listing"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Listing = types.ListValueMust(t, vs)
}

type GetListingsRequest_SdkV2 struct {
	// Maximum number of results to return per page.
	PageSize types.Int64 `tfsdk:"-"`
	// Token from the next_page_token field of a previous response. Omit to get
	// the first page.
	PageToken types.String `tfsdk:"-"`
}

func (to *GetListingsRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from GetListingsRequest_SdkV2) {
}

func (to *GetListingsRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from GetListingsRequest_SdkV2) {
}

func (m GetListingsRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["page_token"] = attrs["page_token"].SetOptional()
	attrs["page_size"] = attrs["page_size"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in GetListingsRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m GetListingsRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, GetListingsRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m GetListingsRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"page_size":  m.PageSize,
			"page_token": m.PageToken,
		})
}

// Type implements basetypes.ObjectValuable.
func (m GetListingsRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"page_size":  types.Int64Type,
			"page_token": types.StringType,
		},
	}
}

type GetListingsResponse_SdkV2 struct {
	// Listings on this page.
	Listings types.List `tfsdk:"listings"`
	// Token for the next page. Not set when there are no more results.
	NextPageToken types.String `tfsdk:"next_page_token"`
}

func (to *GetListingsResponse_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from GetListingsResponse_SdkV2) {
	if !from.Listings.IsNull() && !from.Listings.IsUnknown() && to.Listings.IsNull() && len(from.Listings.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Listings, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Listings = from.Listings
	}
	if !from.Listings.IsNull() && !from.Listings.IsUnknown() {
		if toListings, ok := to.GetListings(ctx); ok {
			if fromListings, ok := from.GetListings(ctx); ok {
				// Recursively sync the fields of each Listings element by position.
				for i := range toListings {
					if i < len(fromListings) {
						toListings[i].SyncFieldsDuringCreateOrUpdate(ctx, fromListings[i])
					}
				}
				to.SetListings(ctx, toListings)
			}
		}
	}
}

func (to *GetListingsResponse_SdkV2) SyncFieldsDuringRead(ctx context.Context, from GetListingsResponse_SdkV2) {
	if !from.Listings.IsNull() && !from.Listings.IsUnknown() && to.Listings.IsNull() && len(from.Listings.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Listings, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Listings = from.Listings
	}
	if !from.Listings.IsNull() && !from.Listings.IsUnknown() {
		if toListings, ok := to.GetListings(ctx); ok {
			if fromListings, ok := from.GetListings(ctx); ok {
				for i := range toListings {
					if i < len(fromListings) {
						toListings[i].SyncFieldsDuringRead(ctx, fromListings[i])
					}
				}
				to.SetListings(ctx, toListings)
			}
		}
	}
}

func (m GetListingsResponse_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["listings"] = attrs["listings"].SetOptional()
	attrs["next_page_token"] = attrs["next_page_token"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in GetListingsResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m GetListingsResponse_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"listings": reflect.TypeFor[Listing_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, GetListingsResponse_SdkV2
// only implements ToObjectValue() and Type().
func (m GetListingsResponse_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"listings":        m.Listings,
			"next_page_token": m.NextPageToken,
		})
}

// Type implements basetypes.ObjectValuable.
func (m GetListingsResponse_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"listings": basetypes.ListType{
				ElemType: Listing_SdkV2{}.Type(ctx),
			},
			"next_page_token": types.StringType,
		},
	}
}

// GetListings returns the value of the Listings field in GetListingsResponse_SdkV2 as
// a slice of Listing_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *GetListingsResponse_SdkV2) GetListings(ctx context.Context) ([]Listing_SdkV2, bool) {
	if m.Listings.IsNull() || m.Listings.IsUnknown() {
		return nil, false
	}
	var v []Listing_SdkV2
	d := m.Listings.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetListings sets the value of the Listings field in GetListingsResponse_SdkV2.
func (m *GetListingsResponse_SdkV2) SetListings(ctx context.Context, v []Listing_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["listings"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Listings = types.ListValueMust(t, vs)
}

type GetPersonalizationRequestRequest_SdkV2 struct {
	ListingId types.String `tfsdk:"-"`
}

func (to *GetPersonalizationRequestRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from GetPersonalizationRequestRequest_SdkV2) {
}

func (to *GetPersonalizationRequestRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from GetPersonalizationRequestRequest_SdkV2) {
}

func (m GetPersonalizationRequestRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["listing_id"] = attrs["listing_id"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in GetPersonalizationRequestRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m GetPersonalizationRequestRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, GetPersonalizationRequestRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m GetPersonalizationRequestRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"listing_id": m.ListingId,
		})
}

// Type implements basetypes.ObjectValuable.
func (m GetPersonalizationRequestRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"listing_id": types.StringType,
		},
	}
}

type GetPersonalizationRequestResponse_SdkV2 struct {
	PersonalizationRequests types.List `tfsdk:"personalization_requests"`
}

func (to *GetPersonalizationRequestResponse_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from GetPersonalizationRequestResponse_SdkV2) {
	if !from.PersonalizationRequests.IsNull() && !from.PersonalizationRequests.IsUnknown() && to.PersonalizationRequests.IsNull() && len(from.PersonalizationRequests.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for PersonalizationRequests, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.PersonalizationRequests = from.PersonalizationRequests
	}
	if !from.PersonalizationRequests.IsNull() && !from.PersonalizationRequests.IsUnknown() {
		if toPersonalizationRequests, ok := to.GetPersonalizationRequests(ctx); ok {
			if fromPersonalizationRequests, ok := from.GetPersonalizationRequests(ctx); ok {
				// Recursively sync the fields of each PersonalizationRequests element by position.
				for i := range toPersonalizationRequests {
					if i < len(fromPersonalizationRequests) {
						toPersonalizationRequests[i].SyncFieldsDuringCreateOrUpdate(ctx, fromPersonalizationRequests[i])
					}
				}
				to.SetPersonalizationRequests(ctx, toPersonalizationRequests)
			}
		}
	}
}

func (to *GetPersonalizationRequestResponse_SdkV2) SyncFieldsDuringRead(ctx context.Context, from GetPersonalizationRequestResponse_SdkV2) {
	if !from.PersonalizationRequests.IsNull() && !from.PersonalizationRequests.IsUnknown() && to.PersonalizationRequests.IsNull() && len(from.PersonalizationRequests.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for PersonalizationRequests, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.PersonalizationRequests = from.PersonalizationRequests
	}
	if !from.PersonalizationRequests.IsNull() && !from.PersonalizationRequests.IsUnknown() {
		if toPersonalizationRequests, ok := to.GetPersonalizationRequests(ctx); ok {
			if fromPersonalizationRequests, ok := from.GetPersonalizationRequests(ctx); ok {
				for i := range toPersonalizationRequests {
					if i < len(fromPersonalizationRequests) {
						toPersonalizationRequests[i].SyncFieldsDuringRead(ctx, fromPersonalizationRequests[i])
					}
				}
				to.SetPersonalizationRequests(ctx, toPersonalizationRequests)
			}
		}
	}
}

func (m GetPersonalizationRequestResponse_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["personalization_requests"] = attrs["personalization_requests"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in GetPersonalizationRequestResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m GetPersonalizationRequestResponse_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"personalization_requests": reflect.TypeFor[PersonalizationRequest_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, GetPersonalizationRequestResponse_SdkV2
// only implements ToObjectValue() and Type().
func (m GetPersonalizationRequestResponse_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"personalization_requests": m.PersonalizationRequests,
		})
}

// Type implements basetypes.ObjectValuable.
func (m GetPersonalizationRequestResponse_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"personalization_requests": basetypes.ListType{
				ElemType: PersonalizationRequest_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetPersonalizationRequests returns the value of the PersonalizationRequests field in GetPersonalizationRequestResponse_SdkV2 as
// a slice of PersonalizationRequest_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *GetPersonalizationRequestResponse_SdkV2) GetPersonalizationRequests(ctx context.Context) ([]PersonalizationRequest_SdkV2, bool) {
	if m.PersonalizationRequests.IsNull() || m.PersonalizationRequests.IsUnknown() {
		return nil, false
	}
	var v []PersonalizationRequest_SdkV2
	d := m.PersonalizationRequests.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetPersonalizationRequests sets the value of the PersonalizationRequests field in GetPersonalizationRequestResponse_SdkV2.
func (m *GetPersonalizationRequestResponse_SdkV2) SetPersonalizationRequests(ctx context.Context, v []PersonalizationRequest_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["personalization_requests"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.PersonalizationRequests = types.ListValueMust(t, vs)
}

type GetProviderRequest_SdkV2 struct {
	Id types.String `tfsdk:"-"`
}

func (to *GetProviderRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from GetProviderRequest_SdkV2) {
}

func (to *GetProviderRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from GetProviderRequest_SdkV2) {
}

func (m GetProviderRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["id"] = attrs["id"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in GetProviderRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m GetProviderRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, GetProviderRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m GetProviderRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"id": m.Id,
		})
}

// Type implements basetypes.ObjectValuable.
func (m GetProviderRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"id": types.StringType,
		},
	}
}

type GetProviderResponse_SdkV2 struct {
	// The requested provider profile.
	Provider types.List `tfsdk:"provider"`
}

func (to *GetProviderResponse_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from GetProviderResponse_SdkV2) {
	if !from.Provider.IsNull() && !from.Provider.IsUnknown() {
		if toProvider, ok := to.GetProvider(ctx); ok {
			if fromProvider, ok := from.GetProvider(ctx); ok {
				// Recursively sync the fields of Provider
				toProvider.SyncFieldsDuringCreateOrUpdate(ctx, fromProvider)
				to.SetProvider(ctx, toProvider)
			}
		}
	}
}

func (to *GetProviderResponse_SdkV2) SyncFieldsDuringRead(ctx context.Context, from GetProviderResponse_SdkV2) {
	if !from.Provider.IsNull() && !from.Provider.IsUnknown() {
		if toProvider, ok := to.GetProvider(ctx); ok {
			if fromProvider, ok := from.GetProvider(ctx); ok {
				toProvider.SyncFieldsDuringRead(ctx, fromProvider)
				to.SetProvider(ctx, toProvider)
			}
		}
	}
}

func (m GetProviderResponse_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["provider"] = attrs["provider"].SetOptional()
	attrs["provider"] = attrs["provider"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in GetProviderResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m GetProviderResponse_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"provider": reflect.TypeFor[ProviderInfo_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, GetProviderResponse_SdkV2
// only implements ToObjectValue() and Type().
func (m GetProviderResponse_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"provider": m.Provider,
		})
}

// Type implements basetypes.ObjectValuable.
func (m GetProviderResponse_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"provider": basetypes.ListType{
				ElemType: ProviderInfo_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetProvider returns the value of the Provider field in GetProviderResponse_SdkV2 as
// a ProviderInfo_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *GetProviderResponse_SdkV2) GetProvider(ctx context.Context) (ProviderInfo_SdkV2, bool) {
	var e ProviderInfo_SdkV2
	if m.Provider.IsNull() || m.Provider.IsUnknown() {
		return e, false
	}
	var v []ProviderInfo_SdkV2
	d := m.Provider.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetProvider sets the value of the Provider field in GetProviderResponse_SdkV2.
func (m *GetProviderResponse_SdkV2) SetProvider(ctx context.Context, v ProviderInfo_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["provider"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Provider = types.ListValueMust(t, vs)
}

type Installation_SdkV2 struct {
	Installation types.List `tfsdk:"installation"`
}

func (to *Installation_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from Installation_SdkV2) {
	if !from.Installation.IsNull() && !from.Installation.IsUnknown() {
		if toInstallation, ok := to.GetInstallation(ctx); ok {
			if fromInstallation, ok := from.GetInstallation(ctx); ok {
				// Recursively sync the fields of Installation
				toInstallation.SyncFieldsDuringCreateOrUpdate(ctx, fromInstallation)
				to.SetInstallation(ctx, toInstallation)
			}
		}
	}
}

func (to *Installation_SdkV2) SyncFieldsDuringRead(ctx context.Context, from Installation_SdkV2) {
	if !from.Installation.IsNull() && !from.Installation.IsUnknown() {
		if toInstallation, ok := to.GetInstallation(ctx); ok {
			if fromInstallation, ok := from.GetInstallation(ctx); ok {
				toInstallation.SyncFieldsDuringRead(ctx, fromInstallation)
				to.SetInstallation(ctx, toInstallation)
			}
		}
	}
}

func (m Installation_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["installation"] = attrs["installation"].SetOptional()
	attrs["installation"] = attrs["installation"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in Installation.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m Installation_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"installation": reflect.TypeFor[InstallationDetail_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, Installation_SdkV2
// only implements ToObjectValue() and Type().
func (m Installation_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"installation": m.Installation,
		})
}

// Type implements basetypes.ObjectValuable.
func (m Installation_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"installation": basetypes.ListType{
				ElemType: InstallationDetail_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetInstallation returns the value of the Installation field in Installation_SdkV2 as
// a InstallationDetail_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *Installation_SdkV2) GetInstallation(ctx context.Context) (InstallationDetail_SdkV2, bool) {
	var e InstallationDetail_SdkV2
	if m.Installation.IsNull() || m.Installation.IsUnknown() {
		return e, false
	}
	var v []InstallationDetail_SdkV2
	d := m.Installation.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetInstallation sets the value of the Installation field in Installation_SdkV2.
func (m *Installation_SdkV2) SetInstallation(ctx context.Context, v InstallationDetail_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["installation"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Installation = types.ListValueMust(t, vs)
}

type InstallationDetail_SdkV2 struct {
	CatalogName types.String `tfsdk:"catalog_name"`

	ErrorMessage types.String `tfsdk:"error_message"`

	Id types.String `tfsdk:"id"`

	InstalledOn types.Int64 `tfsdk:"installed_on"`

	ListingId types.String `tfsdk:"listing_id"`

	ListingName types.String `tfsdk:"listing_name"`

	RecipientType types.String `tfsdk:"recipient_type"`

	RepoName types.String `tfsdk:"repo_name"`

	RepoPath types.String `tfsdk:"repo_path"`

	ShareName types.String `tfsdk:"share_name"`

	Status types.String `tfsdk:"status"`

	TokenDetail types.List `tfsdk:"token_detail"`

	Tokens types.List `tfsdk:"tokens"`
}

func (to *InstallationDetail_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from InstallationDetail_SdkV2) {
	if !from.TokenDetail.IsNull() && !from.TokenDetail.IsUnknown() {
		if toTokenDetail, ok := to.GetTokenDetail(ctx); ok {
			if fromTokenDetail, ok := from.GetTokenDetail(ctx); ok {
				// Recursively sync the fields of TokenDetail
				toTokenDetail.SyncFieldsDuringCreateOrUpdate(ctx, fromTokenDetail)
				to.SetTokenDetail(ctx, toTokenDetail)
			}
		}
	}
	if !from.Tokens.IsNull() && !from.Tokens.IsUnknown() && to.Tokens.IsNull() && len(from.Tokens.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Tokens, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Tokens = from.Tokens
	}
	if !from.Tokens.IsNull() && !from.Tokens.IsUnknown() {
		if toTokens, ok := to.GetTokens(ctx); ok {
			if fromTokens, ok := from.GetTokens(ctx); ok {
				// Recursively sync the fields of each Tokens element by position.
				for i := range toTokens {
					if i < len(fromTokens) {
						toTokens[i].SyncFieldsDuringCreateOrUpdate(ctx, fromTokens[i])
					}
				}
				to.SetTokens(ctx, toTokens)
			}
		}
	}
}

func (to *InstallationDetail_SdkV2) SyncFieldsDuringRead(ctx context.Context, from InstallationDetail_SdkV2) {
	if !from.TokenDetail.IsNull() && !from.TokenDetail.IsUnknown() {
		if toTokenDetail, ok := to.GetTokenDetail(ctx); ok {
			if fromTokenDetail, ok := from.GetTokenDetail(ctx); ok {
				toTokenDetail.SyncFieldsDuringRead(ctx, fromTokenDetail)
				to.SetTokenDetail(ctx, toTokenDetail)
			}
		}
	}
	if !from.Tokens.IsNull() && !from.Tokens.IsUnknown() && to.Tokens.IsNull() && len(from.Tokens.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Tokens, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Tokens = from.Tokens
	}
	if !from.Tokens.IsNull() && !from.Tokens.IsUnknown() {
		if toTokens, ok := to.GetTokens(ctx); ok {
			if fromTokens, ok := from.GetTokens(ctx); ok {
				for i := range toTokens {
					if i < len(fromTokens) {
						toTokens[i].SyncFieldsDuringRead(ctx, fromTokens[i])
					}
				}
				to.SetTokens(ctx, toTokens)
			}
		}
	}
}

func (m InstallationDetail_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["catalog_name"] = attrs["catalog_name"].SetOptional()
	attrs["error_message"] = attrs["error_message"].SetOptional()
	attrs["id"] = attrs["id"].SetOptional()
	attrs["installed_on"] = attrs["installed_on"].SetOptional()
	attrs["listing_id"] = attrs["listing_id"].SetOptional()
	attrs["listing_name"] = attrs["listing_name"].SetOptional()
	attrs["recipient_type"] = attrs["recipient_type"].SetOptional()
	attrs["repo_name"] = attrs["repo_name"].SetOptional()
	attrs["repo_path"] = attrs["repo_path"].SetOptional()
	attrs["share_name"] = attrs["share_name"].SetOptional()
	attrs["status"] = attrs["status"].SetOptional()
	attrs["token_detail"] = attrs["token_detail"].SetOptional()
	attrs["token_detail"] = attrs["token_detail"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["tokens"] = attrs["tokens"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in InstallationDetail.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m InstallationDetail_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"token_detail": reflect.TypeFor[TokenDetail_SdkV2](),
		"tokens":       reflect.TypeFor[TokenInfo_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, InstallationDetail_SdkV2
// only implements ToObjectValue() and Type().
func (m InstallationDetail_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"catalog_name":   m.CatalogName,
			"error_message":  m.ErrorMessage,
			"id":             m.Id,
			"installed_on":   m.InstalledOn,
			"listing_id":     m.ListingId,
			"listing_name":   m.ListingName,
			"recipient_type": m.RecipientType,
			"repo_name":      m.RepoName,
			"repo_path":      m.RepoPath,
			"share_name":     m.ShareName,
			"status":         m.Status,
			"token_detail":   m.TokenDetail,
			"tokens":         m.Tokens,
		})
}

// Type implements basetypes.ObjectValuable.
func (m InstallationDetail_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"catalog_name":   types.StringType,
			"error_message":  types.StringType,
			"id":             types.StringType,
			"installed_on":   types.Int64Type,
			"listing_id":     types.StringType,
			"listing_name":   types.StringType,
			"recipient_type": types.StringType,
			"repo_name":      types.StringType,
			"repo_path":      types.StringType,
			"share_name":     types.StringType,
			"status":         types.StringType,
			"token_detail": basetypes.ListType{
				ElemType: TokenDetail_SdkV2{}.Type(ctx),
			},
			"tokens": basetypes.ListType{
				ElemType: TokenInfo_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetTokenDetail returns the value of the TokenDetail field in InstallationDetail_SdkV2 as
// a TokenDetail_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *InstallationDetail_SdkV2) GetTokenDetail(ctx context.Context) (TokenDetail_SdkV2, bool) {
	var e TokenDetail_SdkV2
	if m.TokenDetail.IsNull() || m.TokenDetail.IsUnknown() {
		return e, false
	}
	var v []TokenDetail_SdkV2
	d := m.TokenDetail.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetTokenDetail sets the value of the TokenDetail field in InstallationDetail_SdkV2.
func (m *InstallationDetail_SdkV2) SetTokenDetail(ctx context.Context, v TokenDetail_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["token_detail"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.TokenDetail = types.ListValueMust(t, vs)
}

// GetTokens returns the value of the Tokens field in InstallationDetail_SdkV2 as
// a slice of TokenInfo_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *InstallationDetail_SdkV2) GetTokens(ctx context.Context) ([]TokenInfo_SdkV2, bool) {
	if m.Tokens.IsNull() || m.Tokens.IsUnknown() {
		return nil, false
	}
	var v []TokenInfo_SdkV2
	d := m.Tokens.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetTokens sets the value of the Tokens field in InstallationDetail_SdkV2.
func (m *InstallationDetail_SdkV2) SetTokens(ctx context.Context, v []TokenInfo_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["tokens"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Tokens = types.ListValueMust(t, vs)
}

type ListAllInstallationsRequest_SdkV2 struct {
	PageSize types.Int64 `tfsdk:"-"`

	PageToken types.String `tfsdk:"-"`
}

func (to *ListAllInstallationsRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListAllInstallationsRequest_SdkV2) {
}

func (to *ListAllInstallationsRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ListAllInstallationsRequest_SdkV2) {
}

func (m ListAllInstallationsRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["page_token"] = attrs["page_token"].SetOptional()
	attrs["page_size"] = attrs["page_size"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListAllInstallationsRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListAllInstallationsRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListAllInstallationsRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m ListAllInstallationsRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"page_size":  m.PageSize,
			"page_token": m.PageToken,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListAllInstallationsRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"page_size":  types.Int64Type,
			"page_token": types.StringType,
		},
	}
}

type ListAllInstallationsResponse_SdkV2 struct {
	Installations types.List `tfsdk:"installations"`

	NextPageToken types.String `tfsdk:"next_page_token"`
}

func (to *ListAllInstallationsResponse_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListAllInstallationsResponse_SdkV2) {
	if !from.Installations.IsNull() && !from.Installations.IsUnknown() && to.Installations.IsNull() && len(from.Installations.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Installations, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Installations = from.Installations
	}
	if !from.Installations.IsNull() && !from.Installations.IsUnknown() {
		if toInstallations, ok := to.GetInstallations(ctx); ok {
			if fromInstallations, ok := from.GetInstallations(ctx); ok {
				// Recursively sync the fields of each Installations element by position.
				for i := range toInstallations {
					if i < len(fromInstallations) {
						toInstallations[i].SyncFieldsDuringCreateOrUpdate(ctx, fromInstallations[i])
					}
				}
				to.SetInstallations(ctx, toInstallations)
			}
		}
	}
}

func (to *ListAllInstallationsResponse_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ListAllInstallationsResponse_SdkV2) {
	if !from.Installations.IsNull() && !from.Installations.IsUnknown() && to.Installations.IsNull() && len(from.Installations.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Installations, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Installations = from.Installations
	}
	if !from.Installations.IsNull() && !from.Installations.IsUnknown() {
		if toInstallations, ok := to.GetInstallations(ctx); ok {
			if fromInstallations, ok := from.GetInstallations(ctx); ok {
				for i := range toInstallations {
					if i < len(fromInstallations) {
						toInstallations[i].SyncFieldsDuringRead(ctx, fromInstallations[i])
					}
				}
				to.SetInstallations(ctx, toInstallations)
			}
		}
	}
}

func (m ListAllInstallationsResponse_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["installations"] = attrs["installations"].SetOptional()
	attrs["next_page_token"] = attrs["next_page_token"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListAllInstallationsResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListAllInstallationsResponse_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"installations": reflect.TypeFor[InstallationDetail_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListAllInstallationsResponse_SdkV2
// only implements ToObjectValue() and Type().
func (m ListAllInstallationsResponse_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"installations":   m.Installations,
			"next_page_token": m.NextPageToken,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListAllInstallationsResponse_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"installations": basetypes.ListType{
				ElemType: InstallationDetail_SdkV2{}.Type(ctx),
			},
			"next_page_token": types.StringType,
		},
	}
}

// GetInstallations returns the value of the Installations field in ListAllInstallationsResponse_SdkV2 as
// a slice of InstallationDetail_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *ListAllInstallationsResponse_SdkV2) GetInstallations(ctx context.Context) ([]InstallationDetail_SdkV2, bool) {
	if m.Installations.IsNull() || m.Installations.IsUnknown() {
		return nil, false
	}
	var v []InstallationDetail_SdkV2
	d := m.Installations.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetInstallations sets the value of the Installations field in ListAllInstallationsResponse_SdkV2.
func (m *ListAllInstallationsResponse_SdkV2) SetInstallations(ctx context.Context, v []InstallationDetail_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["installations"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Installations = types.ListValueMust(t, vs)
}

type ListAllPersonalizationRequestsRequest_SdkV2 struct {
	PageSize types.Int64 `tfsdk:"-"`

	PageToken types.String `tfsdk:"-"`
}

func (to *ListAllPersonalizationRequestsRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListAllPersonalizationRequestsRequest_SdkV2) {
}

func (to *ListAllPersonalizationRequestsRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ListAllPersonalizationRequestsRequest_SdkV2) {
}

func (m ListAllPersonalizationRequestsRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["page_token"] = attrs["page_token"].SetOptional()
	attrs["page_size"] = attrs["page_size"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListAllPersonalizationRequestsRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListAllPersonalizationRequestsRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListAllPersonalizationRequestsRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m ListAllPersonalizationRequestsRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"page_size":  m.PageSize,
			"page_token": m.PageToken,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListAllPersonalizationRequestsRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"page_size":  types.Int64Type,
			"page_token": types.StringType,
		},
	}
}

type ListAllPersonalizationRequestsResponse_SdkV2 struct {
	// Token for the next page. Not set when there are no more results.
	NextPageToken types.String `tfsdk:"next_page_token"`
	// Personalization requests on this page.
	PersonalizationRequests types.List `tfsdk:"personalization_requests"`
}

func (to *ListAllPersonalizationRequestsResponse_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListAllPersonalizationRequestsResponse_SdkV2) {
	if !from.PersonalizationRequests.IsNull() && !from.PersonalizationRequests.IsUnknown() && to.PersonalizationRequests.IsNull() && len(from.PersonalizationRequests.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for PersonalizationRequests, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.PersonalizationRequests = from.PersonalizationRequests
	}
	if !from.PersonalizationRequests.IsNull() && !from.PersonalizationRequests.IsUnknown() {
		if toPersonalizationRequests, ok := to.GetPersonalizationRequests(ctx); ok {
			if fromPersonalizationRequests, ok := from.GetPersonalizationRequests(ctx); ok {
				// Recursively sync the fields of each PersonalizationRequests element by position.
				for i := range toPersonalizationRequests {
					if i < len(fromPersonalizationRequests) {
						toPersonalizationRequests[i].SyncFieldsDuringCreateOrUpdate(ctx, fromPersonalizationRequests[i])
					}
				}
				to.SetPersonalizationRequests(ctx, toPersonalizationRequests)
			}
		}
	}
}

func (to *ListAllPersonalizationRequestsResponse_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ListAllPersonalizationRequestsResponse_SdkV2) {
	if !from.PersonalizationRequests.IsNull() && !from.PersonalizationRequests.IsUnknown() && to.PersonalizationRequests.IsNull() && len(from.PersonalizationRequests.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for PersonalizationRequests, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.PersonalizationRequests = from.PersonalizationRequests
	}
	if !from.PersonalizationRequests.IsNull() && !from.PersonalizationRequests.IsUnknown() {
		if toPersonalizationRequests, ok := to.GetPersonalizationRequests(ctx); ok {
			if fromPersonalizationRequests, ok := from.GetPersonalizationRequests(ctx); ok {
				for i := range toPersonalizationRequests {
					if i < len(fromPersonalizationRequests) {
						toPersonalizationRequests[i].SyncFieldsDuringRead(ctx, fromPersonalizationRequests[i])
					}
				}
				to.SetPersonalizationRequests(ctx, toPersonalizationRequests)
			}
		}
	}
}

func (m ListAllPersonalizationRequestsResponse_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["next_page_token"] = attrs["next_page_token"].SetOptional()
	attrs["personalization_requests"] = attrs["personalization_requests"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListAllPersonalizationRequestsResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListAllPersonalizationRequestsResponse_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"personalization_requests": reflect.TypeFor[PersonalizationRequest_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListAllPersonalizationRequestsResponse_SdkV2
// only implements ToObjectValue() and Type().
func (m ListAllPersonalizationRequestsResponse_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"next_page_token":          m.NextPageToken,
			"personalization_requests": m.PersonalizationRequests,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListAllPersonalizationRequestsResponse_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"next_page_token": types.StringType,
			"personalization_requests": basetypes.ListType{
				ElemType: PersonalizationRequest_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetPersonalizationRequests returns the value of the PersonalizationRequests field in ListAllPersonalizationRequestsResponse_SdkV2 as
// a slice of PersonalizationRequest_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *ListAllPersonalizationRequestsResponse_SdkV2) GetPersonalizationRequests(ctx context.Context) ([]PersonalizationRequest_SdkV2, bool) {
	if m.PersonalizationRequests.IsNull() || m.PersonalizationRequests.IsUnknown() {
		return nil, false
	}
	var v []PersonalizationRequest_SdkV2
	d := m.PersonalizationRequests.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetPersonalizationRequests sets the value of the PersonalizationRequests field in ListAllPersonalizationRequestsResponse_SdkV2.
func (m *ListAllPersonalizationRequestsResponse_SdkV2) SetPersonalizationRequests(ctx context.Context, v []PersonalizationRequest_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["personalization_requests"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.PersonalizationRequests = types.ListValueMust(t, vs)
}

type ListConsumerProvidersRequest_SdkV2 struct {
	IsFeatured types.Bool `tfsdk:"-"`

	PageSize types.Int64 `tfsdk:"-"`

	PageToken types.String `tfsdk:"-"`
}

func (to *ListConsumerProvidersRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListConsumerProvidersRequest_SdkV2) {
}

func (to *ListConsumerProvidersRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ListConsumerProvidersRequest_SdkV2) {
}

func (m ListConsumerProvidersRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["page_token"] = attrs["page_token"].SetOptional()
	attrs["page_size"] = attrs["page_size"].SetOptional()
	attrs["is_featured"] = attrs["is_featured"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListConsumerProvidersRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListConsumerProvidersRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListConsumerProvidersRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m ListConsumerProvidersRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"is_featured": m.IsFeatured,
			"page_size":   m.PageSize,
			"page_token":  m.PageToken,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListConsumerProvidersRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"is_featured": types.BoolType,
			"page_size":   types.Int64Type,
			"page_token":  types.StringType,
		},
	}
}

type ListExchangeFiltersRequest_SdkV2 struct {
	ExchangeId types.String `tfsdk:"-"`

	PageSize types.Int64 `tfsdk:"-"`

	PageToken types.String `tfsdk:"-"`
}

func (to *ListExchangeFiltersRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListExchangeFiltersRequest_SdkV2) {
}

func (to *ListExchangeFiltersRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ListExchangeFiltersRequest_SdkV2) {
}

func (m ListExchangeFiltersRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["exchange_id"] = attrs["exchange_id"].SetRequired()
	attrs["page_token"] = attrs["page_token"].SetOptional()
	attrs["page_size"] = attrs["page_size"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListExchangeFiltersRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListExchangeFiltersRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListExchangeFiltersRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m ListExchangeFiltersRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"exchange_id": m.ExchangeId,
			"page_size":   m.PageSize,
			"page_token":  m.PageToken,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListExchangeFiltersRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"exchange_id": types.StringType,
			"page_size":   types.Int64Type,
			"page_token":  types.StringType,
		},
	}
}

type ListExchangeFiltersResponse_SdkV2 struct {
	Filters types.List `tfsdk:"filters"`

	NextPageToken types.String `tfsdk:"next_page_token"`
}

func (to *ListExchangeFiltersResponse_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListExchangeFiltersResponse_SdkV2) {
	if !from.Filters.IsNull() && !from.Filters.IsUnknown() && to.Filters.IsNull() && len(from.Filters.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Filters, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Filters = from.Filters
	}
	if !from.Filters.IsNull() && !from.Filters.IsUnknown() {
		if toFilters, ok := to.GetFilters(ctx); ok {
			if fromFilters, ok := from.GetFilters(ctx); ok {
				// Recursively sync the fields of each Filters element by position.
				for i := range toFilters {
					if i < len(fromFilters) {
						toFilters[i].SyncFieldsDuringCreateOrUpdate(ctx, fromFilters[i])
					}
				}
				to.SetFilters(ctx, toFilters)
			}
		}
	}
}

func (to *ListExchangeFiltersResponse_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ListExchangeFiltersResponse_SdkV2) {
	if !from.Filters.IsNull() && !from.Filters.IsUnknown() && to.Filters.IsNull() && len(from.Filters.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Filters, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Filters = from.Filters
	}
	if !from.Filters.IsNull() && !from.Filters.IsUnknown() {
		if toFilters, ok := to.GetFilters(ctx); ok {
			if fromFilters, ok := from.GetFilters(ctx); ok {
				for i := range toFilters {
					if i < len(fromFilters) {
						toFilters[i].SyncFieldsDuringRead(ctx, fromFilters[i])
					}
				}
				to.SetFilters(ctx, toFilters)
			}
		}
	}
}

func (m ListExchangeFiltersResponse_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["filters"] = attrs["filters"].SetOptional()
	attrs["next_page_token"] = attrs["next_page_token"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListExchangeFiltersResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListExchangeFiltersResponse_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"filters": reflect.TypeFor[ExchangeFilter_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListExchangeFiltersResponse_SdkV2
// only implements ToObjectValue() and Type().
func (m ListExchangeFiltersResponse_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"filters":         m.Filters,
			"next_page_token": m.NextPageToken,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListExchangeFiltersResponse_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"filters": basetypes.ListType{
				ElemType: ExchangeFilter_SdkV2{}.Type(ctx),
			},
			"next_page_token": types.StringType,
		},
	}
}

// GetFilters returns the value of the Filters field in ListExchangeFiltersResponse_SdkV2 as
// a slice of ExchangeFilter_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *ListExchangeFiltersResponse_SdkV2) GetFilters(ctx context.Context) ([]ExchangeFilter_SdkV2, bool) {
	if m.Filters.IsNull() || m.Filters.IsUnknown() {
		return nil, false
	}
	var v []ExchangeFilter_SdkV2
	d := m.Filters.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetFilters sets the value of the Filters field in ListExchangeFiltersResponse_SdkV2.
func (m *ListExchangeFiltersResponse_SdkV2) SetFilters(ctx context.Context, v []ExchangeFilter_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["filters"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Filters = types.ListValueMust(t, vs)
}

type ListExchangesForListingRequest_SdkV2 struct {
	ListingId types.String `tfsdk:"-"`

	PageSize types.Int64 `tfsdk:"-"`

	PageToken types.String `tfsdk:"-"`
}

func (to *ListExchangesForListingRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListExchangesForListingRequest_SdkV2) {
}

func (to *ListExchangesForListingRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ListExchangesForListingRequest_SdkV2) {
}

func (m ListExchangesForListingRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["listing_id"] = attrs["listing_id"].SetRequired()
	attrs["page_token"] = attrs["page_token"].SetOptional()
	attrs["page_size"] = attrs["page_size"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListExchangesForListingRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListExchangesForListingRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListExchangesForListingRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m ListExchangesForListingRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"listing_id": m.ListingId,
			"page_size":  m.PageSize,
			"page_token": m.PageToken,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListExchangesForListingRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"listing_id": types.StringType,
			"page_size":  types.Int64Type,
			"page_token": types.StringType,
		},
	}
}

type ListExchangesForListingResponse_SdkV2 struct {
	ExchangeListing types.List `tfsdk:"exchange_listing"`

	NextPageToken types.String `tfsdk:"next_page_token"`
}

func (to *ListExchangesForListingResponse_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListExchangesForListingResponse_SdkV2) {
	if !from.ExchangeListing.IsNull() && !from.ExchangeListing.IsUnknown() && to.ExchangeListing.IsNull() && len(from.ExchangeListing.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for ExchangeListing, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.ExchangeListing = from.ExchangeListing
	}
	if !from.ExchangeListing.IsNull() && !from.ExchangeListing.IsUnknown() {
		if toExchangeListing, ok := to.GetExchangeListing(ctx); ok {
			if fromExchangeListing, ok := from.GetExchangeListing(ctx); ok {
				// Recursively sync the fields of each ExchangeListing element by position.
				for i := range toExchangeListing {
					if i < len(fromExchangeListing) {
						toExchangeListing[i].SyncFieldsDuringCreateOrUpdate(ctx, fromExchangeListing[i])
					}
				}
				to.SetExchangeListing(ctx, toExchangeListing)
			}
		}
	}
}

func (to *ListExchangesForListingResponse_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ListExchangesForListingResponse_SdkV2) {
	if !from.ExchangeListing.IsNull() && !from.ExchangeListing.IsUnknown() && to.ExchangeListing.IsNull() && len(from.ExchangeListing.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for ExchangeListing, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.ExchangeListing = from.ExchangeListing
	}
	if !from.ExchangeListing.IsNull() && !from.ExchangeListing.IsUnknown() {
		if toExchangeListing, ok := to.GetExchangeListing(ctx); ok {
			if fromExchangeListing, ok := from.GetExchangeListing(ctx); ok {
				for i := range toExchangeListing {
					if i < len(fromExchangeListing) {
						toExchangeListing[i].SyncFieldsDuringRead(ctx, fromExchangeListing[i])
					}
				}
				to.SetExchangeListing(ctx, toExchangeListing)
			}
		}
	}
}

func (m ListExchangesForListingResponse_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["exchange_listing"] = attrs["exchange_listing"].SetOptional()
	attrs["next_page_token"] = attrs["next_page_token"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListExchangesForListingResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListExchangesForListingResponse_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"exchange_listing": reflect.TypeFor[ExchangeListing_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListExchangesForListingResponse_SdkV2
// only implements ToObjectValue() and Type().
func (m ListExchangesForListingResponse_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"exchange_listing": m.ExchangeListing,
			"next_page_token":  m.NextPageToken,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListExchangesForListingResponse_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"exchange_listing": basetypes.ListType{
				ElemType: ExchangeListing_SdkV2{}.Type(ctx),
			},
			"next_page_token": types.StringType,
		},
	}
}

// GetExchangeListing returns the value of the ExchangeListing field in ListExchangesForListingResponse_SdkV2 as
// a slice of ExchangeListing_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *ListExchangesForListingResponse_SdkV2) GetExchangeListing(ctx context.Context) ([]ExchangeListing_SdkV2, bool) {
	if m.ExchangeListing.IsNull() || m.ExchangeListing.IsUnknown() {
		return nil, false
	}
	var v []ExchangeListing_SdkV2
	d := m.ExchangeListing.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetExchangeListing sets the value of the ExchangeListing field in ListExchangesForListingResponse_SdkV2.
func (m *ListExchangesForListingResponse_SdkV2) SetExchangeListing(ctx context.Context, v []ExchangeListing_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["exchange_listing"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.ExchangeListing = types.ListValueMust(t, vs)
}

type ListExchangesRequest_SdkV2 struct {
	PageSize types.Int64 `tfsdk:"-"`

	PageToken types.String `tfsdk:"-"`
}

func (to *ListExchangesRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListExchangesRequest_SdkV2) {
}

func (to *ListExchangesRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ListExchangesRequest_SdkV2) {
}

func (m ListExchangesRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["page_token"] = attrs["page_token"].SetOptional()
	attrs["page_size"] = attrs["page_size"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListExchangesRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListExchangesRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListExchangesRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m ListExchangesRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"page_size":  m.PageSize,
			"page_token": m.PageToken,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListExchangesRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"page_size":  types.Int64Type,
			"page_token": types.StringType,
		},
	}
}

type ListExchangesResponse_SdkV2 struct {
	Exchanges types.List `tfsdk:"exchanges"`

	NextPageToken types.String `tfsdk:"next_page_token"`
}

func (to *ListExchangesResponse_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListExchangesResponse_SdkV2) {
	if !from.Exchanges.IsNull() && !from.Exchanges.IsUnknown() && to.Exchanges.IsNull() && len(from.Exchanges.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Exchanges, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Exchanges = from.Exchanges
	}
	if !from.Exchanges.IsNull() && !from.Exchanges.IsUnknown() {
		if toExchanges, ok := to.GetExchanges(ctx); ok {
			if fromExchanges, ok := from.GetExchanges(ctx); ok {
				// Recursively sync the fields of each Exchanges element by position.
				for i := range toExchanges {
					if i < len(fromExchanges) {
						toExchanges[i].SyncFieldsDuringCreateOrUpdate(ctx, fromExchanges[i])
					}
				}
				to.SetExchanges(ctx, toExchanges)
			}
		}
	}
}

func (to *ListExchangesResponse_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ListExchangesResponse_SdkV2) {
	if !from.Exchanges.IsNull() && !from.Exchanges.IsUnknown() && to.Exchanges.IsNull() && len(from.Exchanges.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Exchanges, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Exchanges = from.Exchanges
	}
	if !from.Exchanges.IsNull() && !from.Exchanges.IsUnknown() {
		if toExchanges, ok := to.GetExchanges(ctx); ok {
			if fromExchanges, ok := from.GetExchanges(ctx); ok {
				for i := range toExchanges {
					if i < len(fromExchanges) {
						toExchanges[i].SyncFieldsDuringRead(ctx, fromExchanges[i])
					}
				}
				to.SetExchanges(ctx, toExchanges)
			}
		}
	}
}

func (m ListExchangesResponse_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["exchanges"] = attrs["exchanges"].SetOptional()
	attrs["next_page_token"] = attrs["next_page_token"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListExchangesResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListExchangesResponse_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"exchanges": reflect.TypeFor[Exchange_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListExchangesResponse_SdkV2
// only implements ToObjectValue() and Type().
func (m ListExchangesResponse_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"exchanges":       m.Exchanges,
			"next_page_token": m.NextPageToken,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListExchangesResponse_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"exchanges": basetypes.ListType{
				ElemType: Exchange_SdkV2{}.Type(ctx),
			},
			"next_page_token": types.StringType,
		},
	}
}

// GetExchanges returns the value of the Exchanges field in ListExchangesResponse_SdkV2 as
// a slice of Exchange_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *ListExchangesResponse_SdkV2) GetExchanges(ctx context.Context) ([]Exchange_SdkV2, bool) {
	if m.Exchanges.IsNull() || m.Exchanges.IsUnknown() {
		return nil, false
	}
	var v []Exchange_SdkV2
	d := m.Exchanges.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetExchanges sets the value of the Exchanges field in ListExchangesResponse_SdkV2.
func (m *ListExchangesResponse_SdkV2) SetExchanges(ctx context.Context, v []Exchange_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["exchanges"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Exchanges = types.ListValueMust(t, vs)
}

type ListFilesRequest_SdkV2 struct {
	// Provider profile or listing whose files to list.
	FileParent types.List `tfsdk:"-"`
	// Maximum number of results to return per page.
	PageSize types.Int64 `tfsdk:"-"`
	// Token from the next_page_token field of a previous response. Omit to get
	// the first page.
	PageToken types.String `tfsdk:"-"`
}

func (to *ListFilesRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListFilesRequest_SdkV2) {
	if !from.FileParent.IsNull() && !from.FileParent.IsUnknown() {
		if toFileParent, ok := to.GetFileParent(ctx); ok {
			if fromFileParent, ok := from.GetFileParent(ctx); ok {
				// Recursively sync the fields of FileParent
				toFileParent.SyncFieldsDuringCreateOrUpdate(ctx, fromFileParent)
				to.SetFileParent(ctx, toFileParent)
			}
		}
	}
}

func (to *ListFilesRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ListFilesRequest_SdkV2) {
	if !from.FileParent.IsNull() && !from.FileParent.IsUnknown() {
		if toFileParent, ok := to.GetFileParent(ctx); ok {
			if fromFileParent, ok := from.GetFileParent(ctx); ok {
				toFileParent.SyncFieldsDuringRead(ctx, fromFileParent)
				to.SetFileParent(ctx, toFileParent)
			}
		}
	}
}

func (m ListFilesRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["file_parent"] = attrs["file_parent"].SetRequired()
	attrs["file_parent"] = attrs["file_parent"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["page_token"] = attrs["page_token"].SetOptional()
	attrs["page_size"] = attrs["page_size"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListFilesRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListFilesRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"file_parent": reflect.TypeFor[FileParent_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListFilesRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m ListFilesRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"file_parent": m.FileParent,
			"page_size":   m.PageSize,
			"page_token":  m.PageToken,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListFilesRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"file_parent": basetypes.ListType{
				ElemType: FileParent_SdkV2{}.Type(ctx),
			},
			"page_size":  types.Int64Type,
			"page_token": types.StringType,
		},
	}
}

// GetFileParent returns the value of the FileParent field in ListFilesRequest_SdkV2 as
// a FileParent_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *ListFilesRequest_SdkV2) GetFileParent(ctx context.Context) (FileParent_SdkV2, bool) {
	var e FileParent_SdkV2
	if m.FileParent.IsNull() || m.FileParent.IsUnknown() {
		return e, false
	}
	var v []FileParent_SdkV2
	d := m.FileParent.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetFileParent sets the value of the FileParent field in ListFilesRequest_SdkV2.
func (m *ListFilesRequest_SdkV2) SetFileParent(ctx context.Context, v FileParent_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["file_parent"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.FileParent = types.ListValueMust(t, vs)
}

type ListFilesResponse_SdkV2 struct {
	// Files on this page.
	FileInfos types.List `tfsdk:"file_infos"`
	// Token for the next page. Not set when there are no more results.
	NextPageToken types.String `tfsdk:"next_page_token"`
}

func (to *ListFilesResponse_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListFilesResponse_SdkV2) {
	if !from.FileInfos.IsNull() && !from.FileInfos.IsUnknown() && to.FileInfos.IsNull() && len(from.FileInfos.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for FileInfos, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.FileInfos = from.FileInfos
	}
	if !from.FileInfos.IsNull() && !from.FileInfos.IsUnknown() {
		if toFileInfos, ok := to.GetFileInfos(ctx); ok {
			if fromFileInfos, ok := from.GetFileInfos(ctx); ok {
				// Recursively sync the fields of each FileInfos element by position.
				for i := range toFileInfos {
					if i < len(fromFileInfos) {
						toFileInfos[i].SyncFieldsDuringCreateOrUpdate(ctx, fromFileInfos[i])
					}
				}
				to.SetFileInfos(ctx, toFileInfos)
			}
		}
	}
}

func (to *ListFilesResponse_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ListFilesResponse_SdkV2) {
	if !from.FileInfos.IsNull() && !from.FileInfos.IsUnknown() && to.FileInfos.IsNull() && len(from.FileInfos.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for FileInfos, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.FileInfos = from.FileInfos
	}
	if !from.FileInfos.IsNull() && !from.FileInfos.IsUnknown() {
		if toFileInfos, ok := to.GetFileInfos(ctx); ok {
			if fromFileInfos, ok := from.GetFileInfos(ctx); ok {
				for i := range toFileInfos {
					if i < len(fromFileInfos) {
						toFileInfos[i].SyncFieldsDuringRead(ctx, fromFileInfos[i])
					}
				}
				to.SetFileInfos(ctx, toFileInfos)
			}
		}
	}
}

func (m ListFilesResponse_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["file_infos"] = attrs["file_infos"].SetOptional()
	attrs["next_page_token"] = attrs["next_page_token"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListFilesResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListFilesResponse_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"file_infos": reflect.TypeFor[FileInfo_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListFilesResponse_SdkV2
// only implements ToObjectValue() and Type().
func (m ListFilesResponse_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"file_infos":      m.FileInfos,
			"next_page_token": m.NextPageToken,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListFilesResponse_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"file_infos": basetypes.ListType{
				ElemType: FileInfo_SdkV2{}.Type(ctx),
			},
			"next_page_token": types.StringType,
		},
	}
}

// GetFileInfos returns the value of the FileInfos field in ListFilesResponse_SdkV2 as
// a slice of FileInfo_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *ListFilesResponse_SdkV2) GetFileInfos(ctx context.Context) ([]FileInfo_SdkV2, bool) {
	if m.FileInfos.IsNull() || m.FileInfos.IsUnknown() {
		return nil, false
	}
	var v []FileInfo_SdkV2
	d := m.FileInfos.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetFileInfos sets the value of the FileInfos field in ListFilesResponse_SdkV2.
func (m *ListFilesResponse_SdkV2) SetFileInfos(ctx context.Context, v []FileInfo_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["file_infos"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.FileInfos = types.ListValueMust(t, vs)
}

type ListFulfillmentsRequest_SdkV2 struct {
	ListingId types.String `tfsdk:"-"`

	PageSize types.Int64 `tfsdk:"-"`

	PageToken types.String `tfsdk:"-"`
}

func (to *ListFulfillmentsRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListFulfillmentsRequest_SdkV2) {
}

func (to *ListFulfillmentsRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ListFulfillmentsRequest_SdkV2) {
}

func (m ListFulfillmentsRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["listing_id"] = attrs["listing_id"].SetRequired()
	attrs["page_token"] = attrs["page_token"].SetOptional()
	attrs["page_size"] = attrs["page_size"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListFulfillmentsRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListFulfillmentsRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListFulfillmentsRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m ListFulfillmentsRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"listing_id": m.ListingId,
			"page_size":  m.PageSize,
			"page_token": m.PageToken,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListFulfillmentsRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"listing_id": types.StringType,
			"page_size":  types.Int64Type,
			"page_token": types.StringType,
		},
	}
}

type ListFulfillmentsResponse_SdkV2 struct {
	Fulfillments types.List `tfsdk:"fulfillments"`

	NextPageToken types.String `tfsdk:"next_page_token"`
}

func (to *ListFulfillmentsResponse_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListFulfillmentsResponse_SdkV2) {
	if !from.Fulfillments.IsNull() && !from.Fulfillments.IsUnknown() && to.Fulfillments.IsNull() && len(from.Fulfillments.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Fulfillments, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Fulfillments = from.Fulfillments
	}
	if !from.Fulfillments.IsNull() && !from.Fulfillments.IsUnknown() {
		if toFulfillments, ok := to.GetFulfillments(ctx); ok {
			if fromFulfillments, ok := from.GetFulfillments(ctx); ok {
				// Recursively sync the fields of each Fulfillments element by position.
				for i := range toFulfillments {
					if i < len(fromFulfillments) {
						toFulfillments[i].SyncFieldsDuringCreateOrUpdate(ctx, fromFulfillments[i])
					}
				}
				to.SetFulfillments(ctx, toFulfillments)
			}
		}
	}
}

func (to *ListFulfillmentsResponse_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ListFulfillmentsResponse_SdkV2) {
	if !from.Fulfillments.IsNull() && !from.Fulfillments.IsUnknown() && to.Fulfillments.IsNull() && len(from.Fulfillments.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Fulfillments, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Fulfillments = from.Fulfillments
	}
	if !from.Fulfillments.IsNull() && !from.Fulfillments.IsUnknown() {
		if toFulfillments, ok := to.GetFulfillments(ctx); ok {
			if fromFulfillments, ok := from.GetFulfillments(ctx); ok {
				for i := range toFulfillments {
					if i < len(fromFulfillments) {
						toFulfillments[i].SyncFieldsDuringRead(ctx, fromFulfillments[i])
					}
				}
				to.SetFulfillments(ctx, toFulfillments)
			}
		}
	}
}

func (m ListFulfillmentsResponse_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["fulfillments"] = attrs["fulfillments"].SetOptional()
	attrs["next_page_token"] = attrs["next_page_token"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListFulfillmentsResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListFulfillmentsResponse_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"fulfillments": reflect.TypeFor[ListingFulfillment_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListFulfillmentsResponse_SdkV2
// only implements ToObjectValue() and Type().
func (m ListFulfillmentsResponse_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"fulfillments":    m.Fulfillments,
			"next_page_token": m.NextPageToken,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListFulfillmentsResponse_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"fulfillments": basetypes.ListType{
				ElemType: ListingFulfillment_SdkV2{}.Type(ctx),
			},
			"next_page_token": types.StringType,
		},
	}
}

// GetFulfillments returns the value of the Fulfillments field in ListFulfillmentsResponse_SdkV2 as
// a slice of ListingFulfillment_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *ListFulfillmentsResponse_SdkV2) GetFulfillments(ctx context.Context) ([]ListingFulfillment_SdkV2, bool) {
	if m.Fulfillments.IsNull() || m.Fulfillments.IsUnknown() {
		return nil, false
	}
	var v []ListingFulfillment_SdkV2
	d := m.Fulfillments.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetFulfillments sets the value of the Fulfillments field in ListFulfillmentsResponse_SdkV2.
func (m *ListFulfillmentsResponse_SdkV2) SetFulfillments(ctx context.Context, v []ListingFulfillment_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["fulfillments"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Fulfillments = types.ListValueMust(t, vs)
}

type ListInstallationsRequest_SdkV2 struct {
	ListingId types.String `tfsdk:"-"`

	PageSize types.Int64 `tfsdk:"-"`

	PageToken types.String `tfsdk:"-"`
}

func (to *ListInstallationsRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListInstallationsRequest_SdkV2) {
}

func (to *ListInstallationsRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ListInstallationsRequest_SdkV2) {
}

func (m ListInstallationsRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["listing_id"] = attrs["listing_id"].SetRequired()
	attrs["page_token"] = attrs["page_token"].SetOptional()
	attrs["page_size"] = attrs["page_size"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListInstallationsRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListInstallationsRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListInstallationsRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m ListInstallationsRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"listing_id": m.ListingId,
			"page_size":  m.PageSize,
			"page_token": m.PageToken,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListInstallationsRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"listing_id": types.StringType,
			"page_size":  types.Int64Type,
			"page_token": types.StringType,
		},
	}
}

type ListInstallationsResponse_SdkV2 struct {
	Installations types.List `tfsdk:"installations"`

	NextPageToken types.String `tfsdk:"next_page_token"`
}

func (to *ListInstallationsResponse_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListInstallationsResponse_SdkV2) {
	if !from.Installations.IsNull() && !from.Installations.IsUnknown() && to.Installations.IsNull() && len(from.Installations.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Installations, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Installations = from.Installations
	}
	if !from.Installations.IsNull() && !from.Installations.IsUnknown() {
		if toInstallations, ok := to.GetInstallations(ctx); ok {
			if fromInstallations, ok := from.GetInstallations(ctx); ok {
				// Recursively sync the fields of each Installations element by position.
				for i := range toInstallations {
					if i < len(fromInstallations) {
						toInstallations[i].SyncFieldsDuringCreateOrUpdate(ctx, fromInstallations[i])
					}
				}
				to.SetInstallations(ctx, toInstallations)
			}
		}
	}
}

func (to *ListInstallationsResponse_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ListInstallationsResponse_SdkV2) {
	if !from.Installations.IsNull() && !from.Installations.IsUnknown() && to.Installations.IsNull() && len(from.Installations.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Installations, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Installations = from.Installations
	}
	if !from.Installations.IsNull() && !from.Installations.IsUnknown() {
		if toInstallations, ok := to.GetInstallations(ctx); ok {
			if fromInstallations, ok := from.GetInstallations(ctx); ok {
				for i := range toInstallations {
					if i < len(fromInstallations) {
						toInstallations[i].SyncFieldsDuringRead(ctx, fromInstallations[i])
					}
				}
				to.SetInstallations(ctx, toInstallations)
			}
		}
	}
}

func (m ListInstallationsResponse_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["installations"] = attrs["installations"].SetOptional()
	attrs["next_page_token"] = attrs["next_page_token"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListInstallationsResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListInstallationsResponse_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"installations": reflect.TypeFor[InstallationDetail_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListInstallationsResponse_SdkV2
// only implements ToObjectValue() and Type().
func (m ListInstallationsResponse_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"installations":   m.Installations,
			"next_page_token": m.NextPageToken,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListInstallationsResponse_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"installations": basetypes.ListType{
				ElemType: InstallationDetail_SdkV2{}.Type(ctx),
			},
			"next_page_token": types.StringType,
		},
	}
}

// GetInstallations returns the value of the Installations field in ListInstallationsResponse_SdkV2 as
// a slice of InstallationDetail_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *ListInstallationsResponse_SdkV2) GetInstallations(ctx context.Context) ([]InstallationDetail_SdkV2, bool) {
	if m.Installations.IsNull() || m.Installations.IsUnknown() {
		return nil, false
	}
	var v []InstallationDetail_SdkV2
	d := m.Installations.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetInstallations sets the value of the Installations field in ListInstallationsResponse_SdkV2.
func (m *ListInstallationsResponse_SdkV2) SetInstallations(ctx context.Context, v []InstallationDetail_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["installations"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Installations = types.ListValueMust(t, vs)
}

type ListListingsForExchangeRequest_SdkV2 struct {
	ExchangeId types.String `tfsdk:"-"`

	PageSize types.Int64 `tfsdk:"-"`

	PageToken types.String `tfsdk:"-"`
}

func (to *ListListingsForExchangeRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListListingsForExchangeRequest_SdkV2) {
}

func (to *ListListingsForExchangeRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ListListingsForExchangeRequest_SdkV2) {
}

func (m ListListingsForExchangeRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["exchange_id"] = attrs["exchange_id"].SetRequired()
	attrs["page_token"] = attrs["page_token"].SetOptional()
	attrs["page_size"] = attrs["page_size"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListListingsForExchangeRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListListingsForExchangeRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListListingsForExchangeRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m ListListingsForExchangeRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"exchange_id": m.ExchangeId,
			"page_size":   m.PageSize,
			"page_token":  m.PageToken,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListListingsForExchangeRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"exchange_id": types.StringType,
			"page_size":   types.Int64Type,
			"page_token":  types.StringType,
		},
	}
}

type ListListingsForExchangeResponse_SdkV2 struct {
	ExchangeListings types.List `tfsdk:"exchange_listings"`

	NextPageToken types.String `tfsdk:"next_page_token"`
}

func (to *ListListingsForExchangeResponse_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListListingsForExchangeResponse_SdkV2) {
	if !from.ExchangeListings.IsNull() && !from.ExchangeListings.IsUnknown() && to.ExchangeListings.IsNull() && len(from.ExchangeListings.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for ExchangeListings, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.ExchangeListings = from.ExchangeListings
	}
	if !from.ExchangeListings.IsNull() && !from.ExchangeListings.IsUnknown() {
		if toExchangeListings, ok := to.GetExchangeListings(ctx); ok {
			if fromExchangeListings, ok := from.GetExchangeListings(ctx); ok {
				// Recursively sync the fields of each ExchangeListings element by position.
				for i := range toExchangeListings {
					if i < len(fromExchangeListings) {
						toExchangeListings[i].SyncFieldsDuringCreateOrUpdate(ctx, fromExchangeListings[i])
					}
				}
				to.SetExchangeListings(ctx, toExchangeListings)
			}
		}
	}
}

func (to *ListListingsForExchangeResponse_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ListListingsForExchangeResponse_SdkV2) {
	if !from.ExchangeListings.IsNull() && !from.ExchangeListings.IsUnknown() && to.ExchangeListings.IsNull() && len(from.ExchangeListings.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for ExchangeListings, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.ExchangeListings = from.ExchangeListings
	}
	if !from.ExchangeListings.IsNull() && !from.ExchangeListings.IsUnknown() {
		if toExchangeListings, ok := to.GetExchangeListings(ctx); ok {
			if fromExchangeListings, ok := from.GetExchangeListings(ctx); ok {
				for i := range toExchangeListings {
					if i < len(fromExchangeListings) {
						toExchangeListings[i].SyncFieldsDuringRead(ctx, fromExchangeListings[i])
					}
				}
				to.SetExchangeListings(ctx, toExchangeListings)
			}
		}
	}
}

func (m ListListingsForExchangeResponse_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["exchange_listings"] = attrs["exchange_listings"].SetOptional()
	attrs["next_page_token"] = attrs["next_page_token"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListListingsForExchangeResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListListingsForExchangeResponse_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"exchange_listings": reflect.TypeFor[ExchangeListing_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListListingsForExchangeResponse_SdkV2
// only implements ToObjectValue() and Type().
func (m ListListingsForExchangeResponse_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"exchange_listings": m.ExchangeListings,
			"next_page_token":   m.NextPageToken,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListListingsForExchangeResponse_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"exchange_listings": basetypes.ListType{
				ElemType: ExchangeListing_SdkV2{}.Type(ctx),
			},
			"next_page_token": types.StringType,
		},
	}
}

// GetExchangeListings returns the value of the ExchangeListings field in ListListingsForExchangeResponse_SdkV2 as
// a slice of ExchangeListing_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *ListListingsForExchangeResponse_SdkV2) GetExchangeListings(ctx context.Context) ([]ExchangeListing_SdkV2, bool) {
	if m.ExchangeListings.IsNull() || m.ExchangeListings.IsUnknown() {
		return nil, false
	}
	var v []ExchangeListing_SdkV2
	d := m.ExchangeListings.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetExchangeListings sets the value of the ExchangeListings field in ListListingsForExchangeResponse_SdkV2.
func (m *ListListingsForExchangeResponse_SdkV2) SetExchangeListings(ctx context.Context, v []ExchangeListing_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["exchange_listings"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.ExchangeListings = types.ListValueMust(t, vs)
}

type ListListingsRequest_SdkV2 struct {
	// Matches any of the following asset types
	Assets types.List `tfsdk:"-"`
	// Matches any of the following categories
	Categories types.List `tfsdk:"-"`
	// Filters each listing based on if it is free.
	IsFree types.Bool `tfsdk:"-"`
	// Filters each listing based on if it is a private exchange.
	IsPrivateExchange types.Bool `tfsdk:"-"`
	// Filters each listing based on whether it is a staff pick.
	IsStaffPick types.Bool `tfsdk:"-"`

	PageSize types.Int64 `tfsdk:"-"`

	PageToken types.String `tfsdk:"-"`
	// Matches any of the following provider ids
	ProviderIds types.List `tfsdk:"-"`
	// Matches listings with this tag
	Tags types.List `tfsdk:"-"`
}

func (to *ListListingsRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListListingsRequest_SdkV2) {
	if !from.Assets.IsNull() && !from.Assets.IsUnknown() && to.Assets.IsNull() && len(from.Assets.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Assets, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Assets = from.Assets
	}
	if !from.Categories.IsNull() && !from.Categories.IsUnknown() && to.Categories.IsNull() && len(from.Categories.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Categories, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Categories = from.Categories
	}
	if !from.ProviderIds.IsNull() && !from.ProviderIds.IsUnknown() && to.ProviderIds.IsNull() && len(from.ProviderIds.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for ProviderIds, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.ProviderIds = from.ProviderIds
	}
	if !from.Tags.IsNull() && !from.Tags.IsUnknown() {
		if toTags, ok := to.GetTags(ctx); ok {
			if fromTags, ok := from.GetTags(ctx); ok {
				// Recursively sync the fields of Tags
				toTags.SyncFieldsDuringCreateOrUpdate(ctx, fromTags)
				to.SetTags(ctx, toTags)
			}
		}
	}
}

func (to *ListListingsRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ListListingsRequest_SdkV2) {
	if !from.Assets.IsNull() && !from.Assets.IsUnknown() && to.Assets.IsNull() && len(from.Assets.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Assets, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Assets = from.Assets
	}
	if !from.Categories.IsNull() && !from.Categories.IsUnknown() && to.Categories.IsNull() && len(from.Categories.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Categories, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Categories = from.Categories
	}
	if !from.ProviderIds.IsNull() && !from.ProviderIds.IsUnknown() && to.ProviderIds.IsNull() && len(from.ProviderIds.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for ProviderIds, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.ProviderIds = from.ProviderIds
	}
	if !from.Tags.IsNull() && !from.Tags.IsUnknown() {
		if toTags, ok := to.GetTags(ctx); ok {
			if fromTags, ok := from.GetTags(ctx); ok {
				toTags.SyncFieldsDuringRead(ctx, fromTags)
				to.SetTags(ctx, toTags)
			}
		}
	}
}

func (m ListListingsRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["page_token"] = attrs["page_token"].SetOptional()
	attrs["page_size"] = attrs["page_size"].SetOptional()
	attrs["assets"] = attrs["assets"].SetOptional()
	attrs["categories"] = attrs["categories"].SetOptional()
	attrs["tags"] = attrs["tags"].SetOptional()
	attrs["tags"] = attrs["tags"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["is_free"] = attrs["is_free"].SetOptional()
	attrs["is_private_exchange"] = attrs["is_private_exchange"].SetOptional()
	attrs["is_staff_pick"] = attrs["is_staff_pick"].SetOptional()
	attrs["provider_ids"] = attrs["provider_ids"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListListingsRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListListingsRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"assets":       reflect.TypeFor[types.String](),
		"categories":   reflect.TypeFor[types.String](),
		"provider_ids": reflect.TypeFor[types.String](),
		"tags":         reflect.TypeFor[ListingTag_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListListingsRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m ListListingsRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"assets":              m.Assets,
			"categories":          m.Categories,
			"is_free":             m.IsFree,
			"is_private_exchange": m.IsPrivateExchange,
			"is_staff_pick":       m.IsStaffPick,
			"page_size":           m.PageSize,
			"page_token":          m.PageToken,
			"provider_ids":        m.ProviderIds,
			"tags":                m.Tags,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListListingsRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"assets": basetypes.ListType{
				ElemType: types.StringType,
			},
			"categories": basetypes.ListType{
				ElemType: types.StringType,
			},
			"is_free":             types.BoolType,
			"is_private_exchange": types.BoolType,
			"is_staff_pick":       types.BoolType,
			"page_size":           types.Int64Type,
			"page_token":          types.StringType,
			"provider_ids": basetypes.ListType{
				ElemType: types.StringType,
			},
			"tags": basetypes.ListType{
				ElemType: ListingTag_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetAssets returns the value of the Assets field in ListListingsRequest_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *ListListingsRequest_SdkV2) GetAssets(ctx context.Context) ([]types.String, bool) {
	if m.Assets.IsNull() || m.Assets.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.Assets.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetAssets sets the value of the Assets field in ListListingsRequest_SdkV2.
func (m *ListListingsRequest_SdkV2) SetAssets(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["assets"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Assets = types.ListValueMust(t, vs)
}

// GetCategories returns the value of the Categories field in ListListingsRequest_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *ListListingsRequest_SdkV2) GetCategories(ctx context.Context) ([]types.String, bool) {
	if m.Categories.IsNull() || m.Categories.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.Categories.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetCategories sets the value of the Categories field in ListListingsRequest_SdkV2.
func (m *ListListingsRequest_SdkV2) SetCategories(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["categories"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Categories = types.ListValueMust(t, vs)
}

// GetProviderIds returns the value of the ProviderIds field in ListListingsRequest_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *ListListingsRequest_SdkV2) GetProviderIds(ctx context.Context) ([]types.String, bool) {
	if m.ProviderIds.IsNull() || m.ProviderIds.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.ProviderIds.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetProviderIds sets the value of the ProviderIds field in ListListingsRequest_SdkV2.
func (m *ListListingsRequest_SdkV2) SetProviderIds(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["provider_ids"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.ProviderIds = types.ListValueMust(t, vs)
}

// GetTags returns the value of the Tags field in ListListingsRequest_SdkV2 as
// a ListingTag_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *ListListingsRequest_SdkV2) GetTags(ctx context.Context) (ListingTag_SdkV2, bool) {
	var e ListingTag_SdkV2
	if m.Tags.IsNull() || m.Tags.IsUnknown() {
		return e, false
	}
	var v []ListingTag_SdkV2
	d := m.Tags.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetTags sets the value of the Tags field in ListListingsRequest_SdkV2.
func (m *ListListingsRequest_SdkV2) SetTags(ctx context.Context, v ListingTag_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["tags"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Tags = types.ListValueMust(t, vs)
}

type ListListingsResponse_SdkV2 struct {
	Listings types.List `tfsdk:"listings"`

	NextPageToken types.String `tfsdk:"next_page_token"`
}

func (to *ListListingsResponse_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListListingsResponse_SdkV2) {
	if !from.Listings.IsNull() && !from.Listings.IsUnknown() && to.Listings.IsNull() && len(from.Listings.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Listings, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Listings = from.Listings
	}
	if !from.Listings.IsNull() && !from.Listings.IsUnknown() {
		if toListings, ok := to.GetListings(ctx); ok {
			if fromListings, ok := from.GetListings(ctx); ok {
				// Recursively sync the fields of each Listings element by position.
				for i := range toListings {
					if i < len(fromListings) {
						toListings[i].SyncFieldsDuringCreateOrUpdate(ctx, fromListings[i])
					}
				}
				to.SetListings(ctx, toListings)
			}
		}
	}
}

func (to *ListListingsResponse_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ListListingsResponse_SdkV2) {
	if !from.Listings.IsNull() && !from.Listings.IsUnknown() && to.Listings.IsNull() && len(from.Listings.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Listings, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Listings = from.Listings
	}
	if !from.Listings.IsNull() && !from.Listings.IsUnknown() {
		if toListings, ok := to.GetListings(ctx); ok {
			if fromListings, ok := from.GetListings(ctx); ok {
				for i := range toListings {
					if i < len(fromListings) {
						toListings[i].SyncFieldsDuringRead(ctx, fromListings[i])
					}
				}
				to.SetListings(ctx, toListings)
			}
		}
	}
}

func (m ListListingsResponse_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["listings"] = attrs["listings"].SetOptional()
	attrs["next_page_token"] = attrs["next_page_token"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListListingsResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListListingsResponse_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"listings": reflect.TypeFor[Listing_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListListingsResponse_SdkV2
// only implements ToObjectValue() and Type().
func (m ListListingsResponse_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"listings":        m.Listings,
			"next_page_token": m.NextPageToken,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListListingsResponse_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"listings": basetypes.ListType{
				ElemType: Listing_SdkV2{}.Type(ctx),
			},
			"next_page_token": types.StringType,
		},
	}
}

// GetListings returns the value of the Listings field in ListListingsResponse_SdkV2 as
// a slice of Listing_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *ListListingsResponse_SdkV2) GetListings(ctx context.Context) ([]Listing_SdkV2, bool) {
	if m.Listings.IsNull() || m.Listings.IsUnknown() {
		return nil, false
	}
	var v []Listing_SdkV2
	d := m.Listings.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetListings sets the value of the Listings field in ListListingsResponse_SdkV2.
func (m *ListListingsResponse_SdkV2) SetListings(ctx context.Context, v []Listing_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["listings"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Listings = types.ListValueMust(t, vs)
}

type ListProviderAnalyticsDashboardRequest_SdkV2 struct {
}

func (to *ListProviderAnalyticsDashboardRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListProviderAnalyticsDashboardRequest_SdkV2) {
}

func (to *ListProviderAnalyticsDashboardRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ListProviderAnalyticsDashboardRequest_SdkV2) {
}

func (m ListProviderAnalyticsDashboardRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListProviderAnalyticsDashboardRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListProviderAnalyticsDashboardRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListProviderAnalyticsDashboardRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m ListProviderAnalyticsDashboardRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{})
}

// Type implements basetypes.ObjectValuable.
func (m ListProviderAnalyticsDashboardRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{},
	}
}

type ListProviderAnalyticsDashboardResponse_SdkV2 struct {
	// ID of the AI/BI dashboard in the workspace. Use it to open the dashboard.
	DashboardId types.String `tfsdk:"dashboard_id"`
	// Marketplace-specific ID of the dashboard record. Use it as the `id` when
	// updating the dashboard.
	Id types.String `tfsdk:"id"`
	// Version of the dashboard template that the dashboard was created or last
	// updated from.
	Version types.Int64 `tfsdk:"version"`
}

func (to *ListProviderAnalyticsDashboardResponse_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListProviderAnalyticsDashboardResponse_SdkV2) {
}

func (to *ListProviderAnalyticsDashboardResponse_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ListProviderAnalyticsDashboardResponse_SdkV2) {
}

func (m ListProviderAnalyticsDashboardResponse_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["dashboard_id"] = attrs["dashboard_id"].SetRequired()
	attrs["id"] = attrs["id"].SetRequired()
	attrs["version"] = attrs["version"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListProviderAnalyticsDashboardResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListProviderAnalyticsDashboardResponse_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListProviderAnalyticsDashboardResponse_SdkV2
// only implements ToObjectValue() and Type().
func (m ListProviderAnalyticsDashboardResponse_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"dashboard_id": m.DashboardId,
			"id":           m.Id,
			"version":      m.Version,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListProviderAnalyticsDashboardResponse_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"dashboard_id": types.StringType,
			"id":           types.StringType,
			"version":      types.Int64Type,
		},
	}
}

type ListProvidersRequest_SdkV2 struct {
	// Maximum number of results to return per page.
	PageSize types.Int64 `tfsdk:"-"`
	// Token from the next_page_token field of a previous response. Omit to get
	// the first page.
	PageToken types.String `tfsdk:"-"`
}

func (to *ListProvidersRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListProvidersRequest_SdkV2) {
}

func (to *ListProvidersRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ListProvidersRequest_SdkV2) {
}

func (m ListProvidersRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["page_token"] = attrs["page_token"].SetOptional()
	attrs["page_size"] = attrs["page_size"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListProvidersRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListProvidersRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListProvidersRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m ListProvidersRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"page_size":  m.PageSize,
			"page_token": m.PageToken,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListProvidersRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"page_size":  types.Int64Type,
			"page_token": types.StringType,
		},
	}
}

type ListProvidersResponse_SdkV2 struct {
	// Token for the next page. Not set when there are no more results.
	NextPageToken types.String `tfsdk:"next_page_token"`
	// Provider profiles on this page.
	Providers types.List `tfsdk:"providers"`
}

func (to *ListProvidersResponse_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListProvidersResponse_SdkV2) {
	if !from.Providers.IsNull() && !from.Providers.IsUnknown() && to.Providers.IsNull() && len(from.Providers.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Providers, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Providers = from.Providers
	}
	if !from.Providers.IsNull() && !from.Providers.IsUnknown() {
		if toProviders, ok := to.GetProviders(ctx); ok {
			if fromProviders, ok := from.GetProviders(ctx); ok {
				// Recursively sync the fields of each Providers element by position.
				for i := range toProviders {
					if i < len(fromProviders) {
						toProviders[i].SyncFieldsDuringCreateOrUpdate(ctx, fromProviders[i])
					}
				}
				to.SetProviders(ctx, toProviders)
			}
		}
	}
}

func (to *ListProvidersResponse_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ListProvidersResponse_SdkV2) {
	if !from.Providers.IsNull() && !from.Providers.IsUnknown() && to.Providers.IsNull() && len(from.Providers.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Providers, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Providers = from.Providers
	}
	if !from.Providers.IsNull() && !from.Providers.IsUnknown() {
		if toProviders, ok := to.GetProviders(ctx); ok {
			if fromProviders, ok := from.GetProviders(ctx); ok {
				for i := range toProviders {
					if i < len(fromProviders) {
						toProviders[i].SyncFieldsDuringRead(ctx, fromProviders[i])
					}
				}
				to.SetProviders(ctx, toProviders)
			}
		}
	}
}

func (m ListProvidersResponse_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["next_page_token"] = attrs["next_page_token"].SetOptional()
	attrs["providers"] = attrs["providers"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListProvidersResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListProvidersResponse_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"providers": reflect.TypeFor[ProviderInfo_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListProvidersResponse_SdkV2
// only implements ToObjectValue() and Type().
func (m ListProvidersResponse_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"next_page_token": m.NextPageToken,
			"providers":       m.Providers,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListProvidersResponse_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"next_page_token": types.StringType,
			"providers": basetypes.ListType{
				ElemType: ProviderInfo_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetProviders returns the value of the Providers field in ListProvidersResponse_SdkV2 as
// a slice of ProviderInfo_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *ListProvidersResponse_SdkV2) GetProviders(ctx context.Context) ([]ProviderInfo_SdkV2, bool) {
	if m.Providers.IsNull() || m.Providers.IsUnknown() {
		return nil, false
	}
	var v []ProviderInfo_SdkV2
	d := m.Providers.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetProviders sets the value of the Providers field in ListProvidersResponse_SdkV2.
func (m *ListProvidersResponse_SdkV2) SetProviders(ctx context.Context, v []ProviderInfo_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["providers"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Providers = types.ListValueMust(t, vs)
}

// A Marketplace listing: a data product that a provider offers to consumers.
// The summary holds the listing's identity, status and sharing configuration,
// and the detail holds the descriptive content that consumers see on the
// listing page.
type Listing_SdkV2 struct {
	// Descriptive content shown to consumers on the listing page, such as the
	// description, links and data attributes.
	Detail types.List `tfsdk:"detail"`
	// ID of the listing. Assigned by the server; not allowed in create
	// requests.
	Id types.String `tfsdk:"id"`
	// Identity, status and sharing configuration of the listing.
	Summary types.List `tfsdk:"summary"`
}

func (to *Listing_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from Listing_SdkV2) {
	if !from.Detail.IsNull() && !from.Detail.IsUnknown() {
		if toDetail, ok := to.GetDetail(ctx); ok {
			if fromDetail, ok := from.GetDetail(ctx); ok {
				// Recursively sync the fields of Detail
				toDetail.SyncFieldsDuringCreateOrUpdate(ctx, fromDetail)
				to.SetDetail(ctx, toDetail)
			}
		}
	}
	if !from.Summary.IsNull() && !from.Summary.IsUnknown() {
		if toSummary, ok := to.GetSummary(ctx); ok {
			if fromSummary, ok := from.GetSummary(ctx); ok {
				// Recursively sync the fields of Summary
				toSummary.SyncFieldsDuringCreateOrUpdate(ctx, fromSummary)
				to.SetSummary(ctx, toSummary)
			}
		}
	}
}

func (to *Listing_SdkV2) SyncFieldsDuringRead(ctx context.Context, from Listing_SdkV2) {
	if !from.Detail.IsNull() && !from.Detail.IsUnknown() {
		if toDetail, ok := to.GetDetail(ctx); ok {
			if fromDetail, ok := from.GetDetail(ctx); ok {
				toDetail.SyncFieldsDuringRead(ctx, fromDetail)
				to.SetDetail(ctx, toDetail)
			}
		}
	}
	if !from.Summary.IsNull() && !from.Summary.IsUnknown() {
		if toSummary, ok := to.GetSummary(ctx); ok {
			if fromSummary, ok := from.GetSummary(ctx); ok {
				toSummary.SyncFieldsDuringRead(ctx, fromSummary)
				to.SetSummary(ctx, toSummary)
			}
		}
	}
}

func (m Listing_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["detail"] = attrs["detail"].SetOptional()
	attrs["detail"] = attrs["detail"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["id"] = attrs["id"].SetOptional()
	attrs["summary"] = attrs["summary"].SetRequired()
	attrs["summary"] = attrs["summary"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in Listing.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m Listing_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"detail":  reflect.TypeFor[ListingDetail_SdkV2](),
		"summary": reflect.TypeFor[ListingSummary_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, Listing_SdkV2
// only implements ToObjectValue() and Type().
func (m Listing_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"detail":  m.Detail,
			"id":      m.Id,
			"summary": m.Summary,
		})
}

// Type implements basetypes.ObjectValuable.
func (m Listing_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"detail": basetypes.ListType{
				ElemType: ListingDetail_SdkV2{}.Type(ctx),
			},
			"id": types.StringType,
			"summary": basetypes.ListType{
				ElemType: ListingSummary_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetDetail returns the value of the Detail field in Listing_SdkV2 as
// a ListingDetail_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *Listing_SdkV2) GetDetail(ctx context.Context) (ListingDetail_SdkV2, bool) {
	var e ListingDetail_SdkV2
	if m.Detail.IsNull() || m.Detail.IsUnknown() {
		return e, false
	}
	var v []ListingDetail_SdkV2
	d := m.Detail.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetDetail sets the value of the Detail field in Listing_SdkV2.
func (m *Listing_SdkV2) SetDetail(ctx context.Context, v ListingDetail_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["detail"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Detail = types.ListValueMust(t, vs)
}

// GetSummary returns the value of the Summary field in Listing_SdkV2 as
// a ListingSummary_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *Listing_SdkV2) GetSummary(ctx context.Context) (ListingSummary_SdkV2, bool) {
	var e ListingSummary_SdkV2
	if m.Summary.IsNull() || m.Summary.IsUnknown() {
		return e, false
	}
	var v []ListingSummary_SdkV2
	d := m.Summary.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetSummary sets the value of the Summary field in Listing_SdkV2.
func (m *Listing_SdkV2) SetSummary(ctx context.Context, v ListingSummary_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["summary"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Summary = types.ListValueMust(t, vs)
}

type ListingDetail_SdkV2 struct {
	// Types of assets included in the listing. At least one is required unless
	// the listing is a DRAFT. Duplicate values are ignored.
	Assets types.List `tfsdk:"assets"`
	// The ending date timestamp for when the data spans
	CollectionDateEnd types.Int64 `tfsdk:"collection_date_end"`
	// The starting date timestamp for when the data spans
	CollectionDateStart types.Int64 `tfsdk:"collection_date_start"`
	// Smallest unit of time in the dataset
	CollectionGranularity types.List `tfsdk:"collection_granularity"`
	// Whether the dataset is free or paid
	Cost types.String `tfsdk:"cost"`
	// Where/how the data is sourced
	DataSource types.String `tfsdk:"data_source"`
	// Detailed description of the data product. Supports basic Markdown
	// formatting such as bold, italics and lists.
	Description types.String `tfsdk:"description"`
	// URL of documentation that helps consumers use the data product.
	DocumentationLink types.String `tfsdk:"documentation_link"`
	// Sample notebooks attached to the listing. Create each notebook with
	// createFile, using the EMBEDDED_NOTEBOOK file type and the listing as the
	// parent, and reference it here.
	EmbeddedNotebookFileInfos types.List `tfsdk:"embedded_notebook_file_infos"`

	FileIds types.List `tfsdk:"file_ids"`
	// Which geo region the listing data is collected from
	GeographicalCoverage types.String `tfsdk:"geographical_coverage"`
	// License of the data asset. Required for listings with model-based assets.
	License types.String `tfsdk:"license"`
	// What the pricing model is (e.g. paid, subscription, paid upfront); should
	// only be present if cost is paid
	PricingModel types.String `tfsdk:"pricing_model"`
	// URL of the privacy policy for the listing. Defaults to the provider
	// profile's privacy policy link when empty.
	PrivacyPolicyLink types.String `tfsdk:"privacy_policy_link"`
	// size of the dataset in GB
	Size types.Float64 `tfsdk:"size"`
	// URL where consumers can get support for the listing.
	SupportLink types.String `tfsdk:"support_link"`
	// Tags that annotate the listing with fixed, low-cardinality values, such
	// as supported languages or tasks.
	Tags types.List `tfsdk:"tags"`
	// URL of the terms of service for the listing. Defaults to the provider
	// profile's terms of service link when empty.
	TermsOfService types.String `tfsdk:"terms_of_service"`
	// How often data is updated
	UpdateFrequency types.List `tfsdk:"update_frequency"`
}

func (to *ListingDetail_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListingDetail_SdkV2) {
	if !from.Assets.IsNull() && !from.Assets.IsUnknown() && to.Assets.IsNull() && len(from.Assets.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Assets, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Assets = from.Assets
	}
	if !from.CollectionGranularity.IsNull() && !from.CollectionGranularity.IsUnknown() {
		if toCollectionGranularity, ok := to.GetCollectionGranularity(ctx); ok {
			if fromCollectionGranularity, ok := from.GetCollectionGranularity(ctx); ok {
				// Recursively sync the fields of CollectionGranularity
				toCollectionGranularity.SyncFieldsDuringCreateOrUpdate(ctx, fromCollectionGranularity)
				to.SetCollectionGranularity(ctx, toCollectionGranularity)
			}
		}
	}
	if !from.EmbeddedNotebookFileInfos.IsNull() && !from.EmbeddedNotebookFileInfos.IsUnknown() && to.EmbeddedNotebookFileInfos.IsNull() && len(from.EmbeddedNotebookFileInfos.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for EmbeddedNotebookFileInfos, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.EmbeddedNotebookFileInfos = from.EmbeddedNotebookFileInfos
	}
	if !from.EmbeddedNotebookFileInfos.IsNull() && !from.EmbeddedNotebookFileInfos.IsUnknown() {
		if toEmbeddedNotebookFileInfos, ok := to.GetEmbeddedNotebookFileInfos(ctx); ok {
			if fromEmbeddedNotebookFileInfos, ok := from.GetEmbeddedNotebookFileInfos(ctx); ok {
				// Recursively sync the fields of each EmbeddedNotebookFileInfos element by position.
				for i := range toEmbeddedNotebookFileInfos {
					if i < len(fromEmbeddedNotebookFileInfos) {
						toEmbeddedNotebookFileInfos[i].SyncFieldsDuringCreateOrUpdate(ctx, fromEmbeddedNotebookFileInfos[i])
					}
				}
				to.SetEmbeddedNotebookFileInfos(ctx, toEmbeddedNotebookFileInfos)
			}
		}
	}
	if !from.FileIds.IsNull() && !from.FileIds.IsUnknown() && to.FileIds.IsNull() && len(from.FileIds.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for FileIds, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.FileIds = from.FileIds
	}
	if !from.Tags.IsNull() && !from.Tags.IsUnknown() && to.Tags.IsNull() && len(from.Tags.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Tags, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Tags = from.Tags
	}
	if !from.Tags.IsNull() && !from.Tags.IsUnknown() {
		if toTags, ok := to.GetTags(ctx); ok {
			if fromTags, ok := from.GetTags(ctx); ok {
				// Recursively sync the fields of each Tags element by position.
				for i := range toTags {
					if i < len(fromTags) {
						toTags[i].SyncFieldsDuringCreateOrUpdate(ctx, fromTags[i])
					}
				}
				to.SetTags(ctx, toTags)
			}
		}
	}
	if !from.UpdateFrequency.IsNull() && !from.UpdateFrequency.IsUnknown() {
		if toUpdateFrequency, ok := to.GetUpdateFrequency(ctx); ok {
			if fromUpdateFrequency, ok := from.GetUpdateFrequency(ctx); ok {
				// Recursively sync the fields of UpdateFrequency
				toUpdateFrequency.SyncFieldsDuringCreateOrUpdate(ctx, fromUpdateFrequency)
				to.SetUpdateFrequency(ctx, toUpdateFrequency)
			}
		}
	}
}

func (to *ListingDetail_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ListingDetail_SdkV2) {
	if !from.Assets.IsNull() && !from.Assets.IsUnknown() && to.Assets.IsNull() && len(from.Assets.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Assets, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Assets = from.Assets
	}
	if !from.CollectionGranularity.IsNull() && !from.CollectionGranularity.IsUnknown() {
		if toCollectionGranularity, ok := to.GetCollectionGranularity(ctx); ok {
			if fromCollectionGranularity, ok := from.GetCollectionGranularity(ctx); ok {
				toCollectionGranularity.SyncFieldsDuringRead(ctx, fromCollectionGranularity)
				to.SetCollectionGranularity(ctx, toCollectionGranularity)
			}
		}
	}
	if !from.EmbeddedNotebookFileInfos.IsNull() && !from.EmbeddedNotebookFileInfos.IsUnknown() && to.EmbeddedNotebookFileInfos.IsNull() && len(from.EmbeddedNotebookFileInfos.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for EmbeddedNotebookFileInfos, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.EmbeddedNotebookFileInfos = from.EmbeddedNotebookFileInfos
	}
	if !from.EmbeddedNotebookFileInfos.IsNull() && !from.EmbeddedNotebookFileInfos.IsUnknown() {
		if toEmbeddedNotebookFileInfos, ok := to.GetEmbeddedNotebookFileInfos(ctx); ok {
			if fromEmbeddedNotebookFileInfos, ok := from.GetEmbeddedNotebookFileInfos(ctx); ok {
				for i := range toEmbeddedNotebookFileInfos {
					if i < len(fromEmbeddedNotebookFileInfos) {
						toEmbeddedNotebookFileInfos[i].SyncFieldsDuringRead(ctx, fromEmbeddedNotebookFileInfos[i])
					}
				}
				to.SetEmbeddedNotebookFileInfos(ctx, toEmbeddedNotebookFileInfos)
			}
		}
	}
	if !from.FileIds.IsNull() && !from.FileIds.IsUnknown() && to.FileIds.IsNull() && len(from.FileIds.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for FileIds, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.FileIds = from.FileIds
	}
	if !from.Tags.IsNull() && !from.Tags.IsUnknown() && to.Tags.IsNull() && len(from.Tags.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Tags, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Tags = from.Tags
	}
	if !from.Tags.IsNull() && !from.Tags.IsUnknown() {
		if toTags, ok := to.GetTags(ctx); ok {
			if fromTags, ok := from.GetTags(ctx); ok {
				for i := range toTags {
					if i < len(fromTags) {
						toTags[i].SyncFieldsDuringRead(ctx, fromTags[i])
					}
				}
				to.SetTags(ctx, toTags)
			}
		}
	}
	if !from.UpdateFrequency.IsNull() && !from.UpdateFrequency.IsUnknown() {
		if toUpdateFrequency, ok := to.GetUpdateFrequency(ctx); ok {
			if fromUpdateFrequency, ok := from.GetUpdateFrequency(ctx); ok {
				toUpdateFrequency.SyncFieldsDuringRead(ctx, fromUpdateFrequency)
				to.SetUpdateFrequency(ctx, toUpdateFrequency)
			}
		}
	}
}

func (m ListingDetail_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["assets"] = attrs["assets"].SetOptional()
	attrs["collection_date_end"] = attrs["collection_date_end"].SetOptional()
	attrs["collection_date_start"] = attrs["collection_date_start"].SetOptional()
	attrs["collection_granularity"] = attrs["collection_granularity"].SetOptional()
	attrs["collection_granularity"] = attrs["collection_granularity"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["cost"] = attrs["cost"].SetOptional()
	attrs["data_source"] = attrs["data_source"].SetOptional()
	attrs["description"] = attrs["description"].SetOptional()
	attrs["documentation_link"] = attrs["documentation_link"].SetOptional()
	attrs["embedded_notebook_file_infos"] = attrs["embedded_notebook_file_infos"].SetOptional()
	attrs["file_ids"] = attrs["file_ids"].SetOptional()
	attrs["geographical_coverage"] = attrs["geographical_coverage"].SetOptional()
	attrs["license"] = attrs["license"].SetOptional()
	attrs["pricing_model"] = attrs["pricing_model"].SetOptional()
	attrs["privacy_policy_link"] = attrs["privacy_policy_link"].SetOptional()
	attrs["size"] = attrs["size"].SetOptional()
	attrs["support_link"] = attrs["support_link"].SetOptional()
	attrs["tags"] = attrs["tags"].SetOptional()
	attrs["terms_of_service"] = attrs["terms_of_service"].SetOptional()
	attrs["update_frequency"] = attrs["update_frequency"].SetOptional()
	attrs["update_frequency"] = attrs["update_frequency"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListingDetail.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListingDetail_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"assets":                       reflect.TypeFor[types.String](),
		"collection_granularity":       reflect.TypeFor[DataRefreshInfo_SdkV2](),
		"embedded_notebook_file_infos": reflect.TypeFor[FileInfo_SdkV2](),
		"file_ids":                     reflect.TypeFor[types.String](),
		"tags":                         reflect.TypeFor[ListingTag_SdkV2](),
		"update_frequency":             reflect.TypeFor[DataRefreshInfo_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListingDetail_SdkV2
// only implements ToObjectValue() and Type().
func (m ListingDetail_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"assets":                       m.Assets,
			"collection_date_end":          m.CollectionDateEnd,
			"collection_date_start":        m.CollectionDateStart,
			"collection_granularity":       m.CollectionGranularity,
			"cost":                         m.Cost,
			"data_source":                  m.DataSource,
			"description":                  m.Description,
			"documentation_link":           m.DocumentationLink,
			"embedded_notebook_file_infos": m.EmbeddedNotebookFileInfos,
			"file_ids":                     m.FileIds,
			"geographical_coverage":        m.GeographicalCoverage,
			"license":                      m.License,
			"pricing_model":                m.PricingModel,
			"privacy_policy_link":          m.PrivacyPolicyLink,
			"size":                         m.Size,
			"support_link":                 m.SupportLink,
			"tags":                         m.Tags,
			"terms_of_service":             m.TermsOfService,
			"update_frequency":             m.UpdateFrequency,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListingDetail_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"assets": basetypes.ListType{
				ElemType: types.StringType,
			},
			"collection_date_end":   types.Int64Type,
			"collection_date_start": types.Int64Type,
			"collection_granularity": basetypes.ListType{
				ElemType: DataRefreshInfo_SdkV2{}.Type(ctx),
			},
			"cost":               types.StringType,
			"data_source":        types.StringType,
			"description":        types.StringType,
			"documentation_link": types.StringType,
			"embedded_notebook_file_infos": basetypes.ListType{
				ElemType: FileInfo_SdkV2{}.Type(ctx),
			},
			"file_ids": basetypes.ListType{
				ElemType: types.StringType,
			},
			"geographical_coverage": types.StringType,
			"license":               types.StringType,
			"pricing_model":         types.StringType,
			"privacy_policy_link":   types.StringType,
			"size":                  types.Float64Type,
			"support_link":          types.StringType,
			"tags": basetypes.ListType{
				ElemType: ListingTag_SdkV2{}.Type(ctx),
			},
			"terms_of_service": types.StringType,
			"update_frequency": basetypes.ListType{
				ElemType: DataRefreshInfo_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetAssets returns the value of the Assets field in ListingDetail_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *ListingDetail_SdkV2) GetAssets(ctx context.Context) ([]types.String, bool) {
	if m.Assets.IsNull() || m.Assets.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.Assets.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetAssets sets the value of the Assets field in ListingDetail_SdkV2.
func (m *ListingDetail_SdkV2) SetAssets(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["assets"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Assets = types.ListValueMust(t, vs)
}

// GetCollectionGranularity returns the value of the CollectionGranularity field in ListingDetail_SdkV2 as
// a DataRefreshInfo_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *ListingDetail_SdkV2) GetCollectionGranularity(ctx context.Context) (DataRefreshInfo_SdkV2, bool) {
	var e DataRefreshInfo_SdkV2
	if m.CollectionGranularity.IsNull() || m.CollectionGranularity.IsUnknown() {
		return e, false
	}
	var v []DataRefreshInfo_SdkV2
	d := m.CollectionGranularity.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetCollectionGranularity sets the value of the CollectionGranularity field in ListingDetail_SdkV2.
func (m *ListingDetail_SdkV2) SetCollectionGranularity(ctx context.Context, v DataRefreshInfo_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["collection_granularity"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.CollectionGranularity = types.ListValueMust(t, vs)
}

// GetEmbeddedNotebookFileInfos returns the value of the EmbeddedNotebookFileInfos field in ListingDetail_SdkV2 as
// a slice of FileInfo_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *ListingDetail_SdkV2) GetEmbeddedNotebookFileInfos(ctx context.Context) ([]FileInfo_SdkV2, bool) {
	if m.EmbeddedNotebookFileInfos.IsNull() || m.EmbeddedNotebookFileInfos.IsUnknown() {
		return nil, false
	}
	var v []FileInfo_SdkV2
	d := m.EmbeddedNotebookFileInfos.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetEmbeddedNotebookFileInfos sets the value of the EmbeddedNotebookFileInfos field in ListingDetail_SdkV2.
func (m *ListingDetail_SdkV2) SetEmbeddedNotebookFileInfos(ctx context.Context, v []FileInfo_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["embedded_notebook_file_infos"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.EmbeddedNotebookFileInfos = types.ListValueMust(t, vs)
}

// GetFileIds returns the value of the FileIds field in ListingDetail_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *ListingDetail_SdkV2) GetFileIds(ctx context.Context) ([]types.String, bool) {
	if m.FileIds.IsNull() || m.FileIds.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.FileIds.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetFileIds sets the value of the FileIds field in ListingDetail_SdkV2.
func (m *ListingDetail_SdkV2) SetFileIds(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["file_ids"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.FileIds = types.ListValueMust(t, vs)
}

// GetTags returns the value of the Tags field in ListingDetail_SdkV2 as
// a slice of ListingTag_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *ListingDetail_SdkV2) GetTags(ctx context.Context) ([]ListingTag_SdkV2, bool) {
	if m.Tags.IsNull() || m.Tags.IsUnknown() {
		return nil, false
	}
	var v []ListingTag_SdkV2
	d := m.Tags.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetTags sets the value of the Tags field in ListingDetail_SdkV2.
func (m *ListingDetail_SdkV2) SetTags(ctx context.Context, v []ListingTag_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["tags"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Tags = types.ListValueMust(t, vs)
}

// GetUpdateFrequency returns the value of the UpdateFrequency field in ListingDetail_SdkV2 as
// a DataRefreshInfo_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *ListingDetail_SdkV2) GetUpdateFrequency(ctx context.Context) (DataRefreshInfo_SdkV2, bool) {
	var e DataRefreshInfo_SdkV2
	if m.UpdateFrequency.IsNull() || m.UpdateFrequency.IsUnknown() {
		return e, false
	}
	var v []DataRefreshInfo_SdkV2
	d := m.UpdateFrequency.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetUpdateFrequency sets the value of the UpdateFrequency field in ListingDetail_SdkV2.
func (m *ListingDetail_SdkV2) SetUpdateFrequency(ctx context.Context, v DataRefreshInfo_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["update_frequency"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.UpdateFrequency = types.ListValueMust(t, vs)
}

type ListingFulfillment_SdkV2 struct {
	FulfillmentType types.String `tfsdk:"fulfillment_type"`

	ListingId types.String `tfsdk:"listing_id"`

	RecipientType types.String `tfsdk:"recipient_type"`

	RepoInfo types.List `tfsdk:"repo_info"`

	ShareInfo types.List `tfsdk:"share_info"`
}

func (to *ListingFulfillment_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListingFulfillment_SdkV2) {
	if !from.RepoInfo.IsNull() && !from.RepoInfo.IsUnknown() {
		if toRepoInfo, ok := to.GetRepoInfo(ctx); ok {
			if fromRepoInfo, ok := from.GetRepoInfo(ctx); ok {
				// Recursively sync the fields of RepoInfo
				toRepoInfo.SyncFieldsDuringCreateOrUpdate(ctx, fromRepoInfo)
				to.SetRepoInfo(ctx, toRepoInfo)
			}
		}
	}
	if !from.ShareInfo.IsNull() && !from.ShareInfo.IsUnknown() {
		if toShareInfo, ok := to.GetShareInfo(ctx); ok {
			if fromShareInfo, ok := from.GetShareInfo(ctx); ok {
				// Recursively sync the fields of ShareInfo
				toShareInfo.SyncFieldsDuringCreateOrUpdate(ctx, fromShareInfo)
				to.SetShareInfo(ctx, toShareInfo)
			}
		}
	}
}

func (to *ListingFulfillment_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ListingFulfillment_SdkV2) {
	if !from.RepoInfo.IsNull() && !from.RepoInfo.IsUnknown() {
		if toRepoInfo, ok := to.GetRepoInfo(ctx); ok {
			if fromRepoInfo, ok := from.GetRepoInfo(ctx); ok {
				toRepoInfo.SyncFieldsDuringRead(ctx, fromRepoInfo)
				to.SetRepoInfo(ctx, toRepoInfo)
			}
		}
	}
	if !from.ShareInfo.IsNull() && !from.ShareInfo.IsUnknown() {
		if toShareInfo, ok := to.GetShareInfo(ctx); ok {
			if fromShareInfo, ok := from.GetShareInfo(ctx); ok {
				toShareInfo.SyncFieldsDuringRead(ctx, fromShareInfo)
				to.SetShareInfo(ctx, toShareInfo)
			}
		}
	}
}

func (m ListingFulfillment_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["fulfillment_type"] = attrs["fulfillment_type"].SetOptional()
	attrs["listing_id"] = attrs["listing_id"].SetRequired()
	attrs["recipient_type"] = attrs["recipient_type"].SetOptional()
	attrs["repo_info"] = attrs["repo_info"].SetOptional()
	attrs["repo_info"] = attrs["repo_info"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["share_info"] = attrs["share_info"].SetOptional()
	attrs["share_info"] = attrs["share_info"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListingFulfillment.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListingFulfillment_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"repo_info":  reflect.TypeFor[RepoInfo_SdkV2](),
		"share_info": reflect.TypeFor[ShareInfo_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListingFulfillment_SdkV2
// only implements ToObjectValue() and Type().
func (m ListingFulfillment_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"fulfillment_type": m.FulfillmentType,
			"listing_id":       m.ListingId,
			"recipient_type":   m.RecipientType,
			"repo_info":        m.RepoInfo,
			"share_info":       m.ShareInfo,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListingFulfillment_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"fulfillment_type": types.StringType,
			"listing_id":       types.StringType,
			"recipient_type":   types.StringType,
			"repo_info": basetypes.ListType{
				ElemType: RepoInfo_SdkV2{}.Type(ctx),
			},
			"share_info": basetypes.ListType{
				ElemType: ShareInfo_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetRepoInfo returns the value of the RepoInfo field in ListingFulfillment_SdkV2 as
// a RepoInfo_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *ListingFulfillment_SdkV2) GetRepoInfo(ctx context.Context) (RepoInfo_SdkV2, bool) {
	var e RepoInfo_SdkV2
	if m.RepoInfo.IsNull() || m.RepoInfo.IsUnknown() {
		return e, false
	}
	var v []RepoInfo_SdkV2
	d := m.RepoInfo.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetRepoInfo sets the value of the RepoInfo field in ListingFulfillment_SdkV2.
func (m *ListingFulfillment_SdkV2) SetRepoInfo(ctx context.Context, v RepoInfo_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["repo_info"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.RepoInfo = types.ListValueMust(t, vs)
}

// GetShareInfo returns the value of the ShareInfo field in ListingFulfillment_SdkV2 as
// a ShareInfo_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *ListingFulfillment_SdkV2) GetShareInfo(ctx context.Context) (ShareInfo_SdkV2, bool) {
	var e ShareInfo_SdkV2
	if m.ShareInfo.IsNull() || m.ShareInfo.IsUnknown() {
		return e, false
	}
	var v []ShareInfo_SdkV2
	d := m.ShareInfo.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetShareInfo sets the value of the ShareInfo field in ListingFulfillment_SdkV2.
func (m *ListingFulfillment_SdkV2) SetShareInfo(ctx context.Context, v ShareInfo_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["share_info"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.ShareInfo = types.ListValueMust(t, vs)
}

type ListingSetting_SdkV2 struct {
	// PUBLIC listings are visible to all consumers in the Marketplace. PRIVATE
	// listings are visible only to members of the private exchanges that they
	// are shared in.
	Visibility types.String `tfsdk:"visibility"`
}

func (to *ListingSetting_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListingSetting_SdkV2) {
}

func (to *ListingSetting_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ListingSetting_SdkV2) {
}

func (m ListingSetting_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["visibility"] = attrs["visibility"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListingSetting.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListingSetting_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListingSetting_SdkV2
// only implements ToObjectValue() and Type().
func (m ListingSetting_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"visibility": m.Visibility,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListingSetting_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"visibility": types.StringType,
		},
	}
}

type ListingSummary_SdkV2 struct {
	// Categories that consumers can use to filter listings. They also appear as
	// tags on the listing tile and detail page.
	Categories types.List `tfsdk:"categories"`
	// Time the listing was created, in epoch milliseconds.
	CreatedAt types.Int64 `tfsdk:"created_at"`
	// Name of the user who created the listing.
	CreatedBy types.String `tfsdk:"created_by"`
	// ID of the user who created the listing.
	CreatedById types.Int64 `tfsdk:"created_by_id"`
	// IDs of the private exchanges that the listing is shared in. A listing can
	// be linked to at most 10 exchanges.
	ExchangeIds types.List `tfsdk:"exchange_ids"`
	// Git repository that holds the listing's assets, used instead of a share
	// for notebook and Git repo listings. A listing cannot have both a share
	// and a Git repo.
	GitRepo types.List `tfsdk:"git_repo"`
	// How consumers get access to the listing. STANDARD listings are instantly
	// available; PERSONALIZED listings require the provider to approve each
	// consumer request. Cannot be changed after the listing is created.
	ListingType types.String `tfsdk:"listing_type"`
	// Display name of the listing. Must start with a letter or digit and be at
	// most 100 characters.
	Name types.String `tfsdk:"name"`
	// ID of the provider profile that owns the listing.
	ProviderId types.String `tfsdk:"provider_id"`
	// Cloud and region of the provider's Unity Catalog metastore. Not allowed
	// in create requests.
	ProviderRegion types.List `tfsdk:"provider_region"`

	PublishedAt types.Int64 `tfsdk:"published_at"`

	PublishedBy types.String `tfsdk:"published_by"`
	// Listing settings, such as whether the listing is visible in the public
	// Marketplace or only in private exchanges.
	Setting types.List `tfsdk:"setting"`
	// Delta Sharing share that holds the listing's data assets. Required to
	// publish a STANDARD listing, except for app and MCP server listings;
	// notebook and Git repo listings can use git_repo instead. The caller must
	// have access to the share.
	Share types.List `tfsdk:"share"`
	// Publication status of the listing. Only PUBLISHED listings are visible to
	// consumers; create a listing as DRAFT and set the status to PUBLISHED when
	// it is ready.
	Status types.String `tfsdk:"status"`
	// One-line subtitle shown with the listing name.
	Subtitle types.String `tfsdk:"subtitle"`
	// Time the listing was last updated, in epoch milliseconds.
	UpdatedAt types.Int64 `tfsdk:"updated_at"`
	// Name of the user who last updated the listing.
	UpdatedBy types.String `tfsdk:"updated_by"`
	// ID of the user who last updated the listing.
	UpdatedById types.Int64 `tfsdk:"updated_by_id"`
}

func (to *ListingSummary_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListingSummary_SdkV2) {
	if !from.Categories.IsNull() && !from.Categories.IsUnknown() && to.Categories.IsNull() && len(from.Categories.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Categories, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Categories = from.Categories
	}
	if !from.ExchangeIds.IsNull() && !from.ExchangeIds.IsUnknown() && to.ExchangeIds.IsNull() && len(from.ExchangeIds.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for ExchangeIds, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.ExchangeIds = from.ExchangeIds
	}
	if !from.GitRepo.IsNull() && !from.GitRepo.IsUnknown() {
		if toGitRepo, ok := to.GetGitRepo(ctx); ok {
			if fromGitRepo, ok := from.GetGitRepo(ctx); ok {
				// Recursively sync the fields of GitRepo
				toGitRepo.SyncFieldsDuringCreateOrUpdate(ctx, fromGitRepo)
				to.SetGitRepo(ctx, toGitRepo)
			}
		}
	}
	if !from.ProviderRegion.IsNull() && !from.ProviderRegion.IsUnknown() {
		if toProviderRegion, ok := to.GetProviderRegion(ctx); ok {
			if fromProviderRegion, ok := from.GetProviderRegion(ctx); ok {
				// Recursively sync the fields of ProviderRegion
				toProviderRegion.SyncFieldsDuringCreateOrUpdate(ctx, fromProviderRegion)
				to.SetProviderRegion(ctx, toProviderRegion)
			}
		}
	}
	if !from.Setting.IsNull() && !from.Setting.IsUnknown() {
		if toSetting, ok := to.GetSetting(ctx); ok {
			if fromSetting, ok := from.GetSetting(ctx); ok {
				// Recursively sync the fields of Setting
				toSetting.SyncFieldsDuringCreateOrUpdate(ctx, fromSetting)
				to.SetSetting(ctx, toSetting)
			}
		}
	}
	if !from.Share.IsNull() && !from.Share.IsUnknown() {
		if toShare, ok := to.GetShare(ctx); ok {
			if fromShare, ok := from.GetShare(ctx); ok {
				// Recursively sync the fields of Share
				toShare.SyncFieldsDuringCreateOrUpdate(ctx, fromShare)
				to.SetShare(ctx, toShare)
			}
		}
	}
}

func (to *ListingSummary_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ListingSummary_SdkV2) {
	if !from.Categories.IsNull() && !from.Categories.IsUnknown() && to.Categories.IsNull() && len(from.Categories.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Categories, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Categories = from.Categories
	}
	if !from.ExchangeIds.IsNull() && !from.ExchangeIds.IsUnknown() && to.ExchangeIds.IsNull() && len(from.ExchangeIds.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for ExchangeIds, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.ExchangeIds = from.ExchangeIds
	}
	if !from.GitRepo.IsNull() && !from.GitRepo.IsUnknown() {
		if toGitRepo, ok := to.GetGitRepo(ctx); ok {
			if fromGitRepo, ok := from.GetGitRepo(ctx); ok {
				toGitRepo.SyncFieldsDuringRead(ctx, fromGitRepo)
				to.SetGitRepo(ctx, toGitRepo)
			}
		}
	}
	if !from.ProviderRegion.IsNull() && !from.ProviderRegion.IsUnknown() {
		if toProviderRegion, ok := to.GetProviderRegion(ctx); ok {
			if fromProviderRegion, ok := from.GetProviderRegion(ctx); ok {
				toProviderRegion.SyncFieldsDuringRead(ctx, fromProviderRegion)
				to.SetProviderRegion(ctx, toProviderRegion)
			}
		}
	}
	if !from.Setting.IsNull() && !from.Setting.IsUnknown() {
		if toSetting, ok := to.GetSetting(ctx); ok {
			if fromSetting, ok := from.GetSetting(ctx); ok {
				toSetting.SyncFieldsDuringRead(ctx, fromSetting)
				to.SetSetting(ctx, toSetting)
			}
		}
	}
	if !from.Share.IsNull() && !from.Share.IsUnknown() {
		if toShare, ok := to.GetShare(ctx); ok {
			if fromShare, ok := from.GetShare(ctx); ok {
				toShare.SyncFieldsDuringRead(ctx, fromShare)
				to.SetShare(ctx, toShare)
			}
		}
	}
}

func (m ListingSummary_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["categories"] = attrs["categories"].SetOptional()
	attrs["created_at"] = attrs["created_at"].SetOptional()
	attrs["created_by"] = attrs["created_by"].SetOptional()
	attrs["created_by_id"] = attrs["created_by_id"].SetOptional()
	attrs["exchange_ids"] = attrs["exchange_ids"].SetOptional()
	attrs["git_repo"] = attrs["git_repo"].SetOptional()
	attrs["git_repo"] = attrs["git_repo"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["listing_type"] = attrs["listing_type"].SetRequired()
	attrs["name"] = attrs["name"].SetRequired()
	attrs["provider_id"] = attrs["provider_id"].SetOptional()
	attrs["provider_region"] = attrs["provider_region"].SetOptional()
	attrs["provider_region"] = attrs["provider_region"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["published_at"] = attrs["published_at"].SetOptional()
	attrs["published_by"] = attrs["published_by"].SetOptional()
	attrs["setting"] = attrs["setting"].SetOptional()
	attrs["setting"] = attrs["setting"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["share"] = attrs["share"].SetOptional()
	attrs["share"] = attrs["share"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["status"] = attrs["status"].SetOptional()
	attrs["subtitle"] = attrs["subtitle"].SetOptional()
	attrs["updated_at"] = attrs["updated_at"].SetOptional()
	attrs["updated_by"] = attrs["updated_by"].SetOptional()
	attrs["updated_by_id"] = attrs["updated_by_id"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListingSummary.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListingSummary_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"categories":      reflect.TypeFor[types.String](),
		"exchange_ids":    reflect.TypeFor[types.String](),
		"git_repo":        reflect.TypeFor[RepoInfo_SdkV2](),
		"provider_region": reflect.TypeFor[RegionInfo_SdkV2](),
		"setting":         reflect.TypeFor[ListingSetting_SdkV2](),
		"share":           reflect.TypeFor[ShareInfo_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListingSummary_SdkV2
// only implements ToObjectValue() and Type().
func (m ListingSummary_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"categories":      m.Categories,
			"created_at":      m.CreatedAt,
			"created_by":      m.CreatedBy,
			"created_by_id":   m.CreatedById,
			"exchange_ids":    m.ExchangeIds,
			"git_repo":        m.GitRepo,
			"listing_type":    m.ListingType,
			"name":            m.Name,
			"provider_id":     m.ProviderId,
			"provider_region": m.ProviderRegion,
			"published_at":    m.PublishedAt,
			"published_by":    m.PublishedBy,
			"setting":         m.Setting,
			"share":           m.Share,
			"status":          m.Status,
			"subtitle":        m.Subtitle,
			"updated_at":      m.UpdatedAt,
			"updated_by":      m.UpdatedBy,
			"updated_by_id":   m.UpdatedById,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListingSummary_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"categories": basetypes.ListType{
				ElemType: types.StringType,
			},
			"created_at":    types.Int64Type,
			"created_by":    types.StringType,
			"created_by_id": types.Int64Type,
			"exchange_ids": basetypes.ListType{
				ElemType: types.StringType,
			},
			"git_repo": basetypes.ListType{
				ElemType: RepoInfo_SdkV2{}.Type(ctx),
			},
			"listing_type": types.StringType,
			"name":         types.StringType,
			"provider_id":  types.StringType,
			"provider_region": basetypes.ListType{
				ElemType: RegionInfo_SdkV2{}.Type(ctx),
			},
			"published_at": types.Int64Type,
			"published_by": types.StringType,
			"setting": basetypes.ListType{
				ElemType: ListingSetting_SdkV2{}.Type(ctx),
			},
			"share": basetypes.ListType{
				ElemType: ShareInfo_SdkV2{}.Type(ctx),
			},
			"status":        types.StringType,
			"subtitle":      types.StringType,
			"updated_at":    types.Int64Type,
			"updated_by":    types.StringType,
			"updated_by_id": types.Int64Type,
		},
	}
}

// GetCategories returns the value of the Categories field in ListingSummary_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *ListingSummary_SdkV2) GetCategories(ctx context.Context) ([]types.String, bool) {
	if m.Categories.IsNull() || m.Categories.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.Categories.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetCategories sets the value of the Categories field in ListingSummary_SdkV2.
func (m *ListingSummary_SdkV2) SetCategories(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["categories"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Categories = types.ListValueMust(t, vs)
}

// GetExchangeIds returns the value of the ExchangeIds field in ListingSummary_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *ListingSummary_SdkV2) GetExchangeIds(ctx context.Context) ([]types.String, bool) {
	if m.ExchangeIds.IsNull() || m.ExchangeIds.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.ExchangeIds.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetExchangeIds sets the value of the ExchangeIds field in ListingSummary_SdkV2.
func (m *ListingSummary_SdkV2) SetExchangeIds(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["exchange_ids"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.ExchangeIds = types.ListValueMust(t, vs)
}

// GetGitRepo returns the value of the GitRepo field in ListingSummary_SdkV2 as
// a RepoInfo_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *ListingSummary_SdkV2) GetGitRepo(ctx context.Context) (RepoInfo_SdkV2, bool) {
	var e RepoInfo_SdkV2
	if m.GitRepo.IsNull() || m.GitRepo.IsUnknown() {
		return e, false
	}
	var v []RepoInfo_SdkV2
	d := m.GitRepo.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetGitRepo sets the value of the GitRepo field in ListingSummary_SdkV2.
func (m *ListingSummary_SdkV2) SetGitRepo(ctx context.Context, v RepoInfo_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["git_repo"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.GitRepo = types.ListValueMust(t, vs)
}

// GetProviderRegion returns the value of the ProviderRegion field in ListingSummary_SdkV2 as
// a RegionInfo_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *ListingSummary_SdkV2) GetProviderRegion(ctx context.Context) (RegionInfo_SdkV2, bool) {
	var e RegionInfo_SdkV2
	if m.ProviderRegion.IsNull() || m.ProviderRegion.IsUnknown() {
		return e, false
	}
	var v []RegionInfo_SdkV2
	d := m.ProviderRegion.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetProviderRegion sets the value of the ProviderRegion field in ListingSummary_SdkV2.
func (m *ListingSummary_SdkV2) SetProviderRegion(ctx context.Context, v RegionInfo_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["provider_region"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.ProviderRegion = types.ListValueMust(t, vs)
}

// GetSetting returns the value of the Setting field in ListingSummary_SdkV2 as
// a ListingSetting_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *ListingSummary_SdkV2) GetSetting(ctx context.Context) (ListingSetting_SdkV2, bool) {
	var e ListingSetting_SdkV2
	if m.Setting.IsNull() || m.Setting.IsUnknown() {
		return e, false
	}
	var v []ListingSetting_SdkV2
	d := m.Setting.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetSetting sets the value of the Setting field in ListingSummary_SdkV2.
func (m *ListingSummary_SdkV2) SetSetting(ctx context.Context, v ListingSetting_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["setting"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Setting = types.ListValueMust(t, vs)
}

// GetShare returns the value of the Share field in ListingSummary_SdkV2 as
// a ShareInfo_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *ListingSummary_SdkV2) GetShare(ctx context.Context) (ShareInfo_SdkV2, bool) {
	var e ShareInfo_SdkV2
	if m.Share.IsNull() || m.Share.IsUnknown() {
		return e, false
	}
	var v []ShareInfo_SdkV2
	d := m.Share.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetShare sets the value of the Share field in ListingSummary_SdkV2.
func (m *ListingSummary_SdkV2) SetShare(ctx context.Context, v ShareInfo_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["share"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Share = types.ListValueMust(t, vs)
}

type ListingTag_SdkV2 struct {
	// Tag name (enum)
	TagName types.String `tfsdk:"tag_name"`
	// String representation of the tag value. Values should be string literals
	// (no complex types)
	TagValues types.List `tfsdk:"tag_values"`
}

func (to *ListingTag_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListingTag_SdkV2) {
	if !from.TagValues.IsNull() && !from.TagValues.IsUnknown() && to.TagValues.IsNull() && len(from.TagValues.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for TagValues, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.TagValues = from.TagValues
	}
}

func (to *ListingTag_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ListingTag_SdkV2) {
	if !from.TagValues.IsNull() && !from.TagValues.IsUnknown() && to.TagValues.IsNull() && len(from.TagValues.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for TagValues, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.TagValues = from.TagValues
	}
}

func (m ListingTag_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["tag_name"] = attrs["tag_name"].SetOptional()
	attrs["tag_values"] = attrs["tag_values"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListingTag.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListingTag_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"tag_values": reflect.TypeFor[types.String](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListingTag_SdkV2
// only implements ToObjectValue() and Type().
func (m ListingTag_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"tag_name":   m.TagName,
			"tag_values": m.TagValues,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListingTag_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"tag_name": types.StringType,
			"tag_values": basetypes.ListType{
				ElemType: types.StringType,
			},
		},
	}
}

// GetTagValues returns the value of the TagValues field in ListingTag_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *ListingTag_SdkV2) GetTagValues(ctx context.Context) ([]types.String, bool) {
	if m.TagValues.IsNull() || m.TagValues.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.TagValues.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetTagValues sets the value of the TagValues field in ListingTag_SdkV2.
func (m *ListingTag_SdkV2) SetTagValues(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["tag_values"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.TagValues = types.ListValueMust(t, vs)
}

type PersonalizationRequest_SdkV2 struct {
	// Comment that the consumer entered with the request.
	Comment types.String `tfsdk:"comment"`
	// Cloud and region of the consumer's Unity Catalog metastore.
	ConsumerRegion types.List `tfsdk:"consumer_region"`
	// Contact details that the consumer entered with the request.
	ContactInfo types.List `tfsdk:"contact_info"`
	// Time the request was created, in epoch milliseconds.
	CreatedAt types.Int64 `tfsdk:"created_at"`
	// ID of the personalization request.
	Id types.String `tfsdk:"id"`
	// How the consumer intends to use the data product, as entered with the
	// request.
	IntendedUse types.String `tfsdk:"intended_use"`

	IsFromLighthouse types.Bool `tfsdk:"is_from_lighthouse"`
	// ID of the listing that the request was made for.
	ListingId types.String `tfsdk:"listing_id"`
	// Name of the listing that the request was made for.
	ListingName types.String `tfsdk:"listing_name"`
	// ID of the consumer's Unity Catalog metastore.
	MetastoreId types.String `tfsdk:"metastore_id"`
	// ID of the provider profile that owns the listing.
	ProviderId types.String `tfsdk:"provider_id"`
	// How the consumer receives the shared data:
	// DELTA_SHARING_RECIPIENT_TYPE_DATABRICKS for a consumer on a Databricks
	// workspace, DELTA_SHARING_RECIPIENT_TYPE_OPEN for a consumer on another
	// platform who uses a credential file.
	RecipientType types.String `tfsdk:"recipient_type"`
	// Share information is required for data listings but should be
	// empty/ignored for non-data listings (MCP and App).
	Share types.List `tfsdk:"share"`
	// Current status of the request.
	Status types.String `tfsdk:"status"`
	// Reason that the provider gave in the most recent status update.
	StatusMessage types.String `tfsdk:"status_message"`
	// Time the request was last updated, in epoch milliseconds.
	UpdatedAt types.Int64 `tfsdk:"updated_at"`
}

func (to *PersonalizationRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from PersonalizationRequest_SdkV2) {
	if !from.ConsumerRegion.IsNull() && !from.ConsumerRegion.IsUnknown() {
		if toConsumerRegion, ok := to.GetConsumerRegion(ctx); ok {
			if fromConsumerRegion, ok := from.GetConsumerRegion(ctx); ok {
				// Recursively sync the fields of ConsumerRegion
				toConsumerRegion.SyncFieldsDuringCreateOrUpdate(ctx, fromConsumerRegion)
				to.SetConsumerRegion(ctx, toConsumerRegion)
			}
		}
	}
	if !from.ContactInfo.IsNull() && !from.ContactInfo.IsUnknown() {
		if toContactInfo, ok := to.GetContactInfo(ctx); ok {
			if fromContactInfo, ok := from.GetContactInfo(ctx); ok {
				// Recursively sync the fields of ContactInfo
				toContactInfo.SyncFieldsDuringCreateOrUpdate(ctx, fromContactInfo)
				to.SetContactInfo(ctx, toContactInfo)
			}
		}
	}
	if !from.Share.IsNull() && !from.Share.IsUnknown() {
		if toShare, ok := to.GetShare(ctx); ok {
			if fromShare, ok := from.GetShare(ctx); ok {
				// Recursively sync the fields of Share
				toShare.SyncFieldsDuringCreateOrUpdate(ctx, fromShare)
				to.SetShare(ctx, toShare)
			}
		}
	}
}

func (to *PersonalizationRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from PersonalizationRequest_SdkV2) {
	if !from.ConsumerRegion.IsNull() && !from.ConsumerRegion.IsUnknown() {
		if toConsumerRegion, ok := to.GetConsumerRegion(ctx); ok {
			if fromConsumerRegion, ok := from.GetConsumerRegion(ctx); ok {
				toConsumerRegion.SyncFieldsDuringRead(ctx, fromConsumerRegion)
				to.SetConsumerRegion(ctx, toConsumerRegion)
			}
		}
	}
	if !from.ContactInfo.IsNull() && !from.ContactInfo.IsUnknown() {
		if toContactInfo, ok := to.GetContactInfo(ctx); ok {
			if fromContactInfo, ok := from.GetContactInfo(ctx); ok {
				toContactInfo.SyncFieldsDuringRead(ctx, fromContactInfo)
				to.SetContactInfo(ctx, toContactInfo)
			}
		}
	}
	if !from.Share.IsNull() && !from.Share.IsUnknown() {
		if toShare, ok := to.GetShare(ctx); ok {
			if fromShare, ok := from.GetShare(ctx); ok {
				toShare.SyncFieldsDuringRead(ctx, fromShare)
				to.SetShare(ctx, toShare)
			}
		}
	}
}

func (m PersonalizationRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["comment"] = attrs["comment"].SetOptional()
	attrs["consumer_region"] = attrs["consumer_region"].SetRequired()
	attrs["consumer_region"] = attrs["consumer_region"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["contact_info"] = attrs["contact_info"].SetOptional()
	attrs["contact_info"] = attrs["contact_info"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["created_at"] = attrs["created_at"].SetOptional()
	attrs["id"] = attrs["id"].SetOptional()
	attrs["intended_use"] = attrs["intended_use"].SetOptional()
	attrs["is_from_lighthouse"] = attrs["is_from_lighthouse"].SetOptional()
	attrs["listing_id"] = attrs["listing_id"].SetOptional()
	attrs["listing_name"] = attrs["listing_name"].SetOptional()
	attrs["metastore_id"] = attrs["metastore_id"].SetOptional()
	attrs["provider_id"] = attrs["provider_id"].SetOptional()
	attrs["recipient_type"] = attrs["recipient_type"].SetOptional()
	attrs["share"] = attrs["share"].SetOptional()
	attrs["share"] = attrs["share"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["status"] = attrs["status"].SetOptional()
	attrs["status_message"] = attrs["status_message"].SetOptional()
	attrs["updated_at"] = attrs["updated_at"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in PersonalizationRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m PersonalizationRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"consumer_region": reflect.TypeFor[RegionInfo_SdkV2](),
		"contact_info":    reflect.TypeFor[ContactInfo_SdkV2](),
		"share":           reflect.TypeFor[ShareInfo_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, PersonalizationRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m PersonalizationRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"comment":            m.Comment,
			"consumer_region":    m.ConsumerRegion,
			"contact_info":       m.ContactInfo,
			"created_at":         m.CreatedAt,
			"id":                 m.Id,
			"intended_use":       m.IntendedUse,
			"is_from_lighthouse": m.IsFromLighthouse,
			"listing_id":         m.ListingId,
			"listing_name":       m.ListingName,
			"metastore_id":       m.MetastoreId,
			"provider_id":        m.ProviderId,
			"recipient_type":     m.RecipientType,
			"share":              m.Share,
			"status":             m.Status,
			"status_message":     m.StatusMessage,
			"updated_at":         m.UpdatedAt,
		})
}

// Type implements basetypes.ObjectValuable.
func (m PersonalizationRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"comment": types.StringType,
			"consumer_region": basetypes.ListType{
				ElemType: RegionInfo_SdkV2{}.Type(ctx),
			},
			"contact_info": basetypes.ListType{
				ElemType: ContactInfo_SdkV2{}.Type(ctx),
			},
			"created_at":         types.Int64Type,
			"id":                 types.StringType,
			"intended_use":       types.StringType,
			"is_from_lighthouse": types.BoolType,
			"listing_id":         types.StringType,
			"listing_name":       types.StringType,
			"metastore_id":       types.StringType,
			"provider_id":        types.StringType,
			"recipient_type":     types.StringType,
			"share": basetypes.ListType{
				ElemType: ShareInfo_SdkV2{}.Type(ctx),
			},
			"status":         types.StringType,
			"status_message": types.StringType,
			"updated_at":     types.Int64Type,
		},
	}
}

// GetConsumerRegion returns the value of the ConsumerRegion field in PersonalizationRequest_SdkV2 as
// a RegionInfo_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *PersonalizationRequest_SdkV2) GetConsumerRegion(ctx context.Context) (RegionInfo_SdkV2, bool) {
	var e RegionInfo_SdkV2
	if m.ConsumerRegion.IsNull() || m.ConsumerRegion.IsUnknown() {
		return e, false
	}
	var v []RegionInfo_SdkV2
	d := m.ConsumerRegion.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetConsumerRegion sets the value of the ConsumerRegion field in PersonalizationRequest_SdkV2.
func (m *PersonalizationRequest_SdkV2) SetConsumerRegion(ctx context.Context, v RegionInfo_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["consumer_region"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.ConsumerRegion = types.ListValueMust(t, vs)
}

// GetContactInfo returns the value of the ContactInfo field in PersonalizationRequest_SdkV2 as
// a ContactInfo_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *PersonalizationRequest_SdkV2) GetContactInfo(ctx context.Context) (ContactInfo_SdkV2, bool) {
	var e ContactInfo_SdkV2
	if m.ContactInfo.IsNull() || m.ContactInfo.IsUnknown() {
		return e, false
	}
	var v []ContactInfo_SdkV2
	d := m.ContactInfo.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetContactInfo sets the value of the ContactInfo field in PersonalizationRequest_SdkV2.
func (m *PersonalizationRequest_SdkV2) SetContactInfo(ctx context.Context, v ContactInfo_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["contact_info"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.ContactInfo = types.ListValueMust(t, vs)
}

// GetShare returns the value of the Share field in PersonalizationRequest_SdkV2 as
// a ShareInfo_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *PersonalizationRequest_SdkV2) GetShare(ctx context.Context) (ShareInfo_SdkV2, bool) {
	var e ShareInfo_SdkV2
	if m.Share.IsNull() || m.Share.IsUnknown() {
		return e, false
	}
	var v []ShareInfo_SdkV2
	d := m.Share.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetShare sets the value of the Share field in PersonalizationRequest_SdkV2.
func (m *PersonalizationRequest_SdkV2) SetShare(ctx context.Context, v ShareInfo_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["share"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Share = types.ListValueMust(t, vs)
}

type ProviderAnalyticsDashboard_SdkV2 struct {
	// Marketplace-specific ID of the dashboard record, distinct from the AI/BI
	// dashboard ID.
	Id types.String `tfsdk:"id"`
}

func (to *ProviderAnalyticsDashboard_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ProviderAnalyticsDashboard_SdkV2) {
}

func (to *ProviderAnalyticsDashboard_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ProviderAnalyticsDashboard_SdkV2) {
}

func (m ProviderAnalyticsDashboard_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["id"] = attrs["id"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ProviderAnalyticsDashboard.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ProviderAnalyticsDashboard_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ProviderAnalyticsDashboard_SdkV2
// only implements ToObjectValue() and Type().
func (m ProviderAnalyticsDashboard_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"id": m.Id,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ProviderAnalyticsDashboard_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"id": types.StringType,
		},
	}
}

type ProviderInfo_SdkV2 struct {
	// Email address that Databricks uses to contact the provider. Not shown to
	// consumers.
	BusinessContactEmail types.String `tfsdk:"business_contact_email"`
	// URL of the provider's website. Shown on all of the provider's listings.
	CompanyWebsiteLink types.String `tfsdk:"company_website_link"`
	// ID of the provider icon file used in dark mode, created with createFile
	// using the PROVIDER_ICON file type.
	DarkModeIconFileId types.String `tfsdk:"dark_mode_icon_file_id"`
	// URL for downloading the dark mode provider icon. Populated by the server
	// from dark_mode_icon_file_id.
	DarkModeIconFilePath types.String `tfsdk:"dark_mode_icon_file_path"`
	// Description of the provider organization, shown on the provider profile
	// and on all of its listings.
	Description types.String `tfsdk:"description"`
	// ID of the provider icon file, created with createFile using the
	// PROVIDER_ICON file type.
	IconFileId types.String `tfsdk:"icon_file_id"`
	// URL for downloading the provider icon. Populated by the server from
	// icon_file_id.
	IconFilePath types.String `tfsdk:"icon_file_path"`
	// ID of the provider profile. Assigned by the server; not allowed in create
	// or update requests.
	Id types.String `tfsdk:"id"`
	// Whether Databricks features the provider in the Marketplace. Set by
	// Databricks; not allowed in create or update requests.
	IsFeatured types.Bool `tfsdk:"is_featured"`
	// Display name of the provider. Consumers can filter listings by provider
	// name.
	Name types.String `tfsdk:"name"`
	// URL of the provider's privacy policy. Shown on all of the provider's
	// listings unless a listing sets its own privacy policy.
	PrivacyPolicyLink types.String `tfsdk:"privacy_policy_link"`
	// published_by is only applicable to data aggregators (e.g. Crux)
	PublishedBy types.String `tfsdk:"published_by"`
	// Email address that consumers can use to request support. Shown on all of
	// the provider's listings.
	SupportContactEmail types.String `tfsdk:"support_contact_email"`
	// URL of the provider's terms of service. Shown on all of the provider's
	// listings unless a listing sets its own terms of service.
	TermOfServiceLink types.String `tfsdk:"term_of_service_link"`
}

func (to *ProviderInfo_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ProviderInfo_SdkV2) {
}

func (to *ProviderInfo_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ProviderInfo_SdkV2) {
}

func (m ProviderInfo_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["business_contact_email"] = attrs["business_contact_email"].SetRequired()
	attrs["company_website_link"] = attrs["company_website_link"].SetOptional()
	attrs["dark_mode_icon_file_id"] = attrs["dark_mode_icon_file_id"].SetOptional()
	attrs["dark_mode_icon_file_path"] = attrs["dark_mode_icon_file_path"].SetOptional()
	attrs["description"] = attrs["description"].SetOptional()
	attrs["icon_file_id"] = attrs["icon_file_id"].SetOptional()
	attrs["icon_file_path"] = attrs["icon_file_path"].SetOptional()
	attrs["id"] = attrs["id"].SetOptional()
	attrs["is_featured"] = attrs["is_featured"].SetOptional()
	attrs["name"] = attrs["name"].SetRequired()
	attrs["privacy_policy_link"] = attrs["privacy_policy_link"].SetRequired()
	attrs["published_by"] = attrs["published_by"].SetOptional()
	attrs["support_contact_email"] = attrs["support_contact_email"].SetOptional()
	attrs["term_of_service_link"] = attrs["term_of_service_link"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ProviderInfo.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ProviderInfo_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ProviderInfo_SdkV2
// only implements ToObjectValue() and Type().
func (m ProviderInfo_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"business_contact_email":   m.BusinessContactEmail,
			"company_website_link":     m.CompanyWebsiteLink,
			"dark_mode_icon_file_id":   m.DarkModeIconFileId,
			"dark_mode_icon_file_path": m.DarkModeIconFilePath,
			"description":              m.Description,
			"icon_file_id":             m.IconFileId,
			"icon_file_path":           m.IconFilePath,
			"id":                       m.Id,
			"is_featured":              m.IsFeatured,
			"name":                     m.Name,
			"privacy_policy_link":      m.PrivacyPolicyLink,
			"published_by":             m.PublishedBy,
			"support_contact_email":    m.SupportContactEmail,
			"term_of_service_link":     m.TermOfServiceLink,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ProviderInfo_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"business_contact_email":   types.StringType,
			"company_website_link":     types.StringType,
			"dark_mode_icon_file_id":   types.StringType,
			"dark_mode_icon_file_path": types.StringType,
			"description":              types.StringType,
			"icon_file_id":             types.StringType,
			"icon_file_path":           types.StringType,
			"id":                       types.StringType,
			"is_featured":              types.BoolType,
			"name":                     types.StringType,
			"privacy_policy_link":      types.StringType,
			"published_by":             types.StringType,
			"support_contact_email":    types.StringType,
			"term_of_service_link":     types.StringType,
		},
	}
}

type RegionInfo_SdkV2 struct {
	// Cloud provider: aws, azure or gcp.
	Cloud types.String `tfsdk:"cloud"`
	// Cloud region, for example us-west-2.
	Region types.String `tfsdk:"region"`
}

func (to *RegionInfo_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from RegionInfo_SdkV2) {
}

func (to *RegionInfo_SdkV2) SyncFieldsDuringRead(ctx context.Context, from RegionInfo_SdkV2) {
}

func (m RegionInfo_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["cloud"] = attrs["cloud"].SetOptional()
	attrs["region"] = attrs["region"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in RegionInfo.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m RegionInfo_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, RegionInfo_SdkV2
// only implements ToObjectValue() and Type().
func (m RegionInfo_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"cloud":  m.Cloud,
			"region": m.Region,
		})
}

// Type implements basetypes.ObjectValuable.
func (m RegionInfo_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"cloud":  types.StringType,
			"region": types.StringType,
		},
	}
}

type RemoveExchangeForListingRequest_SdkV2 struct {
	Id types.String `tfsdk:"-"`
}

func (to *RemoveExchangeForListingRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from RemoveExchangeForListingRequest_SdkV2) {
}

func (to *RemoveExchangeForListingRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from RemoveExchangeForListingRequest_SdkV2) {
}

func (m RemoveExchangeForListingRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["id"] = attrs["id"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in RemoveExchangeForListingRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m RemoveExchangeForListingRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, RemoveExchangeForListingRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m RemoveExchangeForListingRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"id": m.Id,
		})
}

// Type implements basetypes.ObjectValuable.
func (m RemoveExchangeForListingRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"id": types.StringType,
		},
	}
}

type RemoveExchangeForListingResponse_SdkV2 struct {
}

func (to *RemoveExchangeForListingResponse_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from RemoveExchangeForListingResponse_SdkV2) {
}

func (to *RemoveExchangeForListingResponse_SdkV2) SyncFieldsDuringRead(ctx context.Context, from RemoveExchangeForListingResponse_SdkV2) {
}

func (m RemoveExchangeForListingResponse_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in RemoveExchangeForListingResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m RemoveExchangeForListingResponse_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, RemoveExchangeForListingResponse_SdkV2
// only implements ToObjectValue() and Type().
func (m RemoveExchangeForListingResponse_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{})
}

// Type implements basetypes.ObjectValuable.
func (m RemoveExchangeForListingResponse_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{},
	}
}

type RepoInfo_SdkV2 struct {
	// the git repo url e.g. https://github.com/databrickslabs/dolly.git
	GitRepoUrl types.String `tfsdk:"git_repo_url"`
}

func (to *RepoInfo_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from RepoInfo_SdkV2) {
}

func (to *RepoInfo_SdkV2) SyncFieldsDuringRead(ctx context.Context, from RepoInfo_SdkV2) {
}

func (m RepoInfo_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["git_repo_url"] = attrs["git_repo_url"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in RepoInfo.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m RepoInfo_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, RepoInfo_SdkV2
// only implements ToObjectValue() and Type().
func (m RepoInfo_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"git_repo_url": m.GitRepoUrl,
		})
}

// Type implements basetypes.ObjectValuable.
func (m RepoInfo_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"git_repo_url": types.StringType,
		},
	}
}

type RepoInstallation_SdkV2 struct {
	// the user-specified repo name for their installed git repo listing
	RepoName types.String `tfsdk:"repo_name"`
	// refers to the full url file path that navigates the user to the repo's
	// entrypoint (e.g. a README.md file, or the repo file view in the unified
	// UI) should just be a relative path
	RepoPath types.String `tfsdk:"repo_path"`
}

func (to *RepoInstallation_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from RepoInstallation_SdkV2) {
}

func (to *RepoInstallation_SdkV2) SyncFieldsDuringRead(ctx context.Context, from RepoInstallation_SdkV2) {
}

func (m RepoInstallation_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["repo_name"] = attrs["repo_name"].SetRequired()
	attrs["repo_path"] = attrs["repo_path"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in RepoInstallation.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m RepoInstallation_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, RepoInstallation_SdkV2
// only implements ToObjectValue() and Type().
func (m RepoInstallation_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"repo_name": m.RepoName,
			"repo_path": m.RepoPath,
		})
}

// Type implements basetypes.ObjectValuable.
func (m RepoInstallation_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"repo_name": types.StringType,
			"repo_path": types.StringType,
		},
	}
}

type SearchListingsRequest_SdkV2 struct {
	// Matches any of the following asset types
	Assets types.List `tfsdk:"-"`
	// Matches any of the following categories
	Categories types.List `tfsdk:"-"`

	IsFree types.Bool `tfsdk:"-"`

	IsPrivateExchange types.Bool `tfsdk:"-"`

	PageSize types.Int64 `tfsdk:"-"`

	PageToken types.String `tfsdk:"-"`
	// Matches any of the following provider ids
	ProviderIds types.List `tfsdk:"-"`
	// Fuzzy matches query
	Query types.String `tfsdk:"-"`
}

func (to *SearchListingsRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from SearchListingsRequest_SdkV2) {
	if !from.Assets.IsNull() && !from.Assets.IsUnknown() && to.Assets.IsNull() && len(from.Assets.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Assets, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Assets = from.Assets
	}
	if !from.Categories.IsNull() && !from.Categories.IsUnknown() && to.Categories.IsNull() && len(from.Categories.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Categories, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Categories = from.Categories
	}
	if !from.ProviderIds.IsNull() && !from.ProviderIds.IsUnknown() && to.ProviderIds.IsNull() && len(from.ProviderIds.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for ProviderIds, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.ProviderIds = from.ProviderIds
	}
}

func (to *SearchListingsRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from SearchListingsRequest_SdkV2) {
	if !from.Assets.IsNull() && !from.Assets.IsUnknown() && to.Assets.IsNull() && len(from.Assets.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Assets, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Assets = from.Assets
	}
	if !from.Categories.IsNull() && !from.Categories.IsUnknown() && to.Categories.IsNull() && len(from.Categories.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Categories, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Categories = from.Categories
	}
	if !from.ProviderIds.IsNull() && !from.ProviderIds.IsUnknown() && to.ProviderIds.IsNull() && len(from.ProviderIds.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for ProviderIds, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.ProviderIds = from.ProviderIds
	}
}

func (m SearchListingsRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["query"] = attrs["query"].SetRequired()
	attrs["is_free"] = attrs["is_free"].SetOptional()
	attrs["is_private_exchange"] = attrs["is_private_exchange"].SetOptional()
	attrs["provider_ids"] = attrs["provider_ids"].SetOptional()
	attrs["categories"] = attrs["categories"].SetOptional()
	attrs["assets"] = attrs["assets"].SetOptional()
	attrs["page_token"] = attrs["page_token"].SetOptional()
	attrs["page_size"] = attrs["page_size"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in SearchListingsRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m SearchListingsRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"assets":       reflect.TypeFor[types.String](),
		"categories":   reflect.TypeFor[types.String](),
		"provider_ids": reflect.TypeFor[types.String](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, SearchListingsRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m SearchListingsRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"assets":              m.Assets,
			"categories":          m.Categories,
			"is_free":             m.IsFree,
			"is_private_exchange": m.IsPrivateExchange,
			"page_size":           m.PageSize,
			"page_token":          m.PageToken,
			"provider_ids":        m.ProviderIds,
			"query":               m.Query,
		})
}

// Type implements basetypes.ObjectValuable.
func (m SearchListingsRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"assets": basetypes.ListType{
				ElemType: types.StringType,
			},
			"categories": basetypes.ListType{
				ElemType: types.StringType,
			},
			"is_free":             types.BoolType,
			"is_private_exchange": types.BoolType,
			"page_size":           types.Int64Type,
			"page_token":          types.StringType,
			"provider_ids": basetypes.ListType{
				ElemType: types.StringType,
			},
			"query": types.StringType,
		},
	}
}

// GetAssets returns the value of the Assets field in SearchListingsRequest_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *SearchListingsRequest_SdkV2) GetAssets(ctx context.Context) ([]types.String, bool) {
	if m.Assets.IsNull() || m.Assets.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.Assets.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetAssets sets the value of the Assets field in SearchListingsRequest_SdkV2.
func (m *SearchListingsRequest_SdkV2) SetAssets(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["assets"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Assets = types.ListValueMust(t, vs)
}

// GetCategories returns the value of the Categories field in SearchListingsRequest_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *SearchListingsRequest_SdkV2) GetCategories(ctx context.Context) ([]types.String, bool) {
	if m.Categories.IsNull() || m.Categories.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.Categories.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetCategories sets the value of the Categories field in SearchListingsRequest_SdkV2.
func (m *SearchListingsRequest_SdkV2) SetCategories(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["categories"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Categories = types.ListValueMust(t, vs)
}

// GetProviderIds returns the value of the ProviderIds field in SearchListingsRequest_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *SearchListingsRequest_SdkV2) GetProviderIds(ctx context.Context) ([]types.String, bool) {
	if m.ProviderIds.IsNull() || m.ProviderIds.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.ProviderIds.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetProviderIds sets the value of the ProviderIds field in SearchListingsRequest_SdkV2.
func (m *SearchListingsRequest_SdkV2) SetProviderIds(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["provider_ids"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.ProviderIds = types.ListValueMust(t, vs)
}

type SearchListingsResponse_SdkV2 struct {
	Listings types.List `tfsdk:"listings"`

	NextPageToken types.String `tfsdk:"next_page_token"`
}

func (to *SearchListingsResponse_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from SearchListingsResponse_SdkV2) {
	if !from.Listings.IsNull() && !from.Listings.IsUnknown() && to.Listings.IsNull() && len(from.Listings.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Listings, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Listings = from.Listings
	}
	if !from.Listings.IsNull() && !from.Listings.IsUnknown() {
		if toListings, ok := to.GetListings(ctx); ok {
			if fromListings, ok := from.GetListings(ctx); ok {
				// Recursively sync the fields of each Listings element by position.
				for i := range toListings {
					if i < len(fromListings) {
						toListings[i].SyncFieldsDuringCreateOrUpdate(ctx, fromListings[i])
					}
				}
				to.SetListings(ctx, toListings)
			}
		}
	}
}

func (to *SearchListingsResponse_SdkV2) SyncFieldsDuringRead(ctx context.Context, from SearchListingsResponse_SdkV2) {
	if !from.Listings.IsNull() && !from.Listings.IsUnknown() && to.Listings.IsNull() && len(from.Listings.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Listings, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Listings = from.Listings
	}
	if !from.Listings.IsNull() && !from.Listings.IsUnknown() {
		if toListings, ok := to.GetListings(ctx); ok {
			if fromListings, ok := from.GetListings(ctx); ok {
				for i := range toListings {
					if i < len(fromListings) {
						toListings[i].SyncFieldsDuringRead(ctx, fromListings[i])
					}
				}
				to.SetListings(ctx, toListings)
			}
		}
	}
}

func (m SearchListingsResponse_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["listings"] = attrs["listings"].SetOptional()
	attrs["next_page_token"] = attrs["next_page_token"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in SearchListingsResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m SearchListingsResponse_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"listings": reflect.TypeFor[Listing_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, SearchListingsResponse_SdkV2
// only implements ToObjectValue() and Type().
func (m SearchListingsResponse_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"listings":        m.Listings,
			"next_page_token": m.NextPageToken,
		})
}

// Type implements basetypes.ObjectValuable.
func (m SearchListingsResponse_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"listings": basetypes.ListType{
				ElemType: Listing_SdkV2{}.Type(ctx),
			},
			"next_page_token": types.StringType,
		},
	}
}

// GetListings returns the value of the Listings field in SearchListingsResponse_SdkV2 as
// a slice of Listing_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *SearchListingsResponse_SdkV2) GetListings(ctx context.Context) ([]Listing_SdkV2, bool) {
	if m.Listings.IsNull() || m.Listings.IsUnknown() {
		return nil, false
	}
	var v []Listing_SdkV2
	d := m.Listings.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetListings sets the value of the Listings field in SearchListingsResponse_SdkV2.
func (m *SearchListingsResponse_SdkV2) SetListings(ctx context.Context, v []Listing_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["listings"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Listings = types.ListValueMust(t, vs)
}

type ShareInfo_SdkV2 struct {
	// Name of the Delta Sharing share in the provider's Unity Catalog
	// metastore.
	Name types.String `tfsdk:"name"`

	Type_ types.String `tfsdk:"type"`
}

func (to *ShareInfo_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ShareInfo_SdkV2) {
}

func (to *ShareInfo_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ShareInfo_SdkV2) {
}

func (m ShareInfo_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["name"] = attrs["name"].SetRequired()
	attrs["type"] = attrs["type"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ShareInfo.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ShareInfo_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ShareInfo_SdkV2
// only implements ToObjectValue() and Type().
func (m ShareInfo_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"name": m.Name,
			"type": m.Type_,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ShareInfo_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"name": types.StringType,
			"type": types.StringType,
		},
	}
}

type SharedDataObject_SdkV2 struct {
	// The type of the data object. Could be one of: TABLE, SCHEMA,
	// NOTEBOOK_FILE, MODEL, VOLUME
	DataObjectType types.String `tfsdk:"data_object_type"`
	// Name of the shared object
	Name types.String `tfsdk:"name"`
}

func (to *SharedDataObject_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from SharedDataObject_SdkV2) {
}

func (to *SharedDataObject_SdkV2) SyncFieldsDuringRead(ctx context.Context, from SharedDataObject_SdkV2) {
}

func (m SharedDataObject_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["data_object_type"] = attrs["data_object_type"].SetOptional()
	attrs["name"] = attrs["name"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in SharedDataObject.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m SharedDataObject_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, SharedDataObject_SdkV2
// only implements ToObjectValue() and Type().
func (m SharedDataObject_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"data_object_type": m.DataObjectType,
			"name":             m.Name,
		})
}

// Type implements basetypes.ObjectValuable.
func (m SharedDataObject_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"data_object_type": types.StringType,
			"name":             types.StringType,
		},
	}
}

type TokenDetail_SdkV2 struct {
	BearerToken types.String `tfsdk:"bearer_token"`

	Endpoint types.String `tfsdk:"endpoint"`

	ExpirationTime types.String `tfsdk:"expiration_time"`
	// These field names must follow the delta sharing protocol. Original
	// message: RetrieveToken.Response in
	// managed-catalog/api/messages/recipient.proto
	ShareCredentialsVersion types.Int64 `tfsdk:"share_credentials_version"`
}

func (to *TokenDetail_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from TokenDetail_SdkV2) {
}

func (to *TokenDetail_SdkV2) SyncFieldsDuringRead(ctx context.Context, from TokenDetail_SdkV2) {
}

func (m TokenDetail_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["bearer_token"] = attrs["bearer_token"].SetOptional()
	attrs["endpoint"] = attrs["endpoint"].SetOptional()
	attrs["expiration_time"] = attrs["expiration_time"].SetOptional()
	attrs["share_credentials_version"] = attrs["share_credentials_version"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in TokenDetail.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m TokenDetail_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, TokenDetail_SdkV2
// only implements ToObjectValue() and Type().
func (m TokenDetail_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"bearer_token":              m.BearerToken,
			"endpoint":                  m.Endpoint,
			"expiration_time":           m.ExpirationTime,
			"share_credentials_version": m.ShareCredentialsVersion,
		})
}

// Type implements basetypes.ObjectValuable.
func (m TokenDetail_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"bearer_token":              types.StringType,
			"endpoint":                  types.StringType,
			"expiration_time":           types.StringType,
			"share_credentials_version": types.Int64Type,
		},
	}
}

type TokenInfo_SdkV2 struct {
	// Full activation url to retrieve the access token. It will be empty if the
	// token is already retrieved.
	ActivationUrl types.String `tfsdk:"activation_url"`
	// Time at which this Recipient Token was created, in epoch milliseconds.
	CreatedAt types.Int64 `tfsdk:"created_at"`
	// Username of Recipient Token creator.
	CreatedBy types.String `tfsdk:"created_by"`
	// Expiration timestamp of the token in epoch milliseconds.
	ExpirationTime types.Int64 `tfsdk:"expiration_time"`
	// Unique id of the Recipient Token.
	Id types.String `tfsdk:"id"`
	// Time at which this Recipient Token was updated, in epoch milliseconds.
	UpdatedAt types.Int64 `tfsdk:"updated_at"`
	// Username of Recipient Token updater.
	UpdatedBy types.String `tfsdk:"updated_by"`
}

func (to *TokenInfo_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from TokenInfo_SdkV2) {
}

func (to *TokenInfo_SdkV2) SyncFieldsDuringRead(ctx context.Context, from TokenInfo_SdkV2) {
}

func (m TokenInfo_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["activation_url"] = attrs["activation_url"].SetOptional()
	attrs["created_at"] = attrs["created_at"].SetOptional()
	attrs["created_by"] = attrs["created_by"].SetOptional()
	attrs["expiration_time"] = attrs["expiration_time"].SetOptional()
	attrs["id"] = attrs["id"].SetOptional()
	attrs["updated_at"] = attrs["updated_at"].SetOptional()
	attrs["updated_by"] = attrs["updated_by"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in TokenInfo.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m TokenInfo_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, TokenInfo_SdkV2
// only implements ToObjectValue() and Type().
func (m TokenInfo_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"activation_url":  m.ActivationUrl,
			"created_at":      m.CreatedAt,
			"created_by":      m.CreatedBy,
			"expiration_time": m.ExpirationTime,
			"id":              m.Id,
			"updated_at":      m.UpdatedAt,
			"updated_by":      m.UpdatedBy,
		})
}

// Type implements basetypes.ObjectValuable.
func (m TokenInfo_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"activation_url":  types.StringType,
			"created_at":      types.Int64Type,
			"created_by":      types.StringType,
			"expiration_time": types.Int64Type,
			"id":              types.StringType,
			"updated_at":      types.Int64Type,
			"updated_by":      types.StringType,
		},
	}
}

type UpdateExchangeFilterRequest_SdkV2 struct {
	Filter types.List `tfsdk:"filter"`

	Id types.String `tfsdk:"-"`
}

func (to *UpdateExchangeFilterRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from UpdateExchangeFilterRequest_SdkV2) {
	if !from.Filter.IsNull() && !from.Filter.IsUnknown() {
		if toFilter, ok := to.GetFilter(ctx); ok {
			if fromFilter, ok := from.GetFilter(ctx); ok {
				// Recursively sync the fields of Filter
				toFilter.SyncFieldsDuringCreateOrUpdate(ctx, fromFilter)
				to.SetFilter(ctx, toFilter)
			}
		}
	}
}

func (to *UpdateExchangeFilterRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from UpdateExchangeFilterRequest_SdkV2) {
	if !from.Filter.IsNull() && !from.Filter.IsUnknown() {
		if toFilter, ok := to.GetFilter(ctx); ok {
			if fromFilter, ok := from.GetFilter(ctx); ok {
				toFilter.SyncFieldsDuringRead(ctx, fromFilter)
				to.SetFilter(ctx, toFilter)
			}
		}
	}
}

func (m UpdateExchangeFilterRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["filter"] = attrs["filter"].SetRequired()
	attrs["filter"] = attrs["filter"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["id"] = attrs["id"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in UpdateExchangeFilterRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m UpdateExchangeFilterRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"filter": reflect.TypeFor[ExchangeFilter_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, UpdateExchangeFilterRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m UpdateExchangeFilterRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"filter": m.Filter,
			"id":     m.Id,
		})
}

// Type implements basetypes.ObjectValuable.
func (m UpdateExchangeFilterRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"filter": basetypes.ListType{
				ElemType: ExchangeFilter_SdkV2{}.Type(ctx),
			},
			"id": types.StringType,
		},
	}
}

// GetFilter returns the value of the Filter field in UpdateExchangeFilterRequest_SdkV2 as
// a ExchangeFilter_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *UpdateExchangeFilterRequest_SdkV2) GetFilter(ctx context.Context) (ExchangeFilter_SdkV2, bool) {
	var e ExchangeFilter_SdkV2
	if m.Filter.IsNull() || m.Filter.IsUnknown() {
		return e, false
	}
	var v []ExchangeFilter_SdkV2
	d := m.Filter.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetFilter sets the value of the Filter field in UpdateExchangeFilterRequest_SdkV2.
func (m *UpdateExchangeFilterRequest_SdkV2) SetFilter(ctx context.Context, v ExchangeFilter_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["filter"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Filter = types.ListValueMust(t, vs)
}

type UpdateExchangeFilterResponse_SdkV2 struct {
	Filter types.List `tfsdk:"filter"`
}

func (to *UpdateExchangeFilterResponse_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from UpdateExchangeFilterResponse_SdkV2) {
	if !from.Filter.IsNull() && !from.Filter.IsUnknown() {
		if toFilter, ok := to.GetFilter(ctx); ok {
			if fromFilter, ok := from.GetFilter(ctx); ok {
				// Recursively sync the fields of Filter
				toFilter.SyncFieldsDuringCreateOrUpdate(ctx, fromFilter)
				to.SetFilter(ctx, toFilter)
			}
		}
	}
}

func (to *UpdateExchangeFilterResponse_SdkV2) SyncFieldsDuringRead(ctx context.Context, from UpdateExchangeFilterResponse_SdkV2) {
	if !from.Filter.IsNull() && !from.Filter.IsUnknown() {
		if toFilter, ok := to.GetFilter(ctx); ok {
			if fromFilter, ok := from.GetFilter(ctx); ok {
				toFilter.SyncFieldsDuringRead(ctx, fromFilter)
				to.SetFilter(ctx, toFilter)
			}
		}
	}
}

func (m UpdateExchangeFilterResponse_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["filter"] = attrs["filter"].SetOptional()
	attrs["filter"] = attrs["filter"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in UpdateExchangeFilterResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m UpdateExchangeFilterResponse_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"filter": reflect.TypeFor[ExchangeFilter_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, UpdateExchangeFilterResponse_SdkV2
// only implements ToObjectValue() and Type().
func (m UpdateExchangeFilterResponse_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"filter": m.Filter,
		})
}

// Type implements basetypes.ObjectValuable.
func (m UpdateExchangeFilterResponse_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"filter": basetypes.ListType{
				ElemType: ExchangeFilter_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetFilter returns the value of the Filter field in UpdateExchangeFilterResponse_SdkV2 as
// a ExchangeFilter_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *UpdateExchangeFilterResponse_SdkV2) GetFilter(ctx context.Context) (ExchangeFilter_SdkV2, bool) {
	var e ExchangeFilter_SdkV2
	if m.Filter.IsNull() || m.Filter.IsUnknown() {
		return e, false
	}
	var v []ExchangeFilter_SdkV2
	d := m.Filter.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetFilter sets the value of the Filter field in UpdateExchangeFilterResponse_SdkV2.
func (m *UpdateExchangeFilterResponse_SdkV2) SetFilter(ctx context.Context, v ExchangeFilter_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["filter"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Filter = types.ListValueMust(t, vs)
}

type UpdateExchangeRequest_SdkV2 struct {
	Exchange types.List `tfsdk:"exchange"`

	Id types.String `tfsdk:"-"`
}

func (to *UpdateExchangeRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from UpdateExchangeRequest_SdkV2) {
	if !from.Exchange.IsNull() && !from.Exchange.IsUnknown() {
		if toExchange, ok := to.GetExchange(ctx); ok {
			if fromExchange, ok := from.GetExchange(ctx); ok {
				// Recursively sync the fields of Exchange
				toExchange.SyncFieldsDuringCreateOrUpdate(ctx, fromExchange)
				to.SetExchange(ctx, toExchange)
			}
		}
	}
}

func (to *UpdateExchangeRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from UpdateExchangeRequest_SdkV2) {
	if !from.Exchange.IsNull() && !from.Exchange.IsUnknown() {
		if toExchange, ok := to.GetExchange(ctx); ok {
			if fromExchange, ok := from.GetExchange(ctx); ok {
				toExchange.SyncFieldsDuringRead(ctx, fromExchange)
				to.SetExchange(ctx, toExchange)
			}
		}
	}
}

func (m UpdateExchangeRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["exchange"] = attrs["exchange"].SetRequired()
	attrs["exchange"] = attrs["exchange"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["id"] = attrs["id"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in UpdateExchangeRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m UpdateExchangeRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"exchange": reflect.TypeFor[Exchange_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, UpdateExchangeRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m UpdateExchangeRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"exchange": m.Exchange,
			"id":       m.Id,
		})
}

// Type implements basetypes.ObjectValuable.
func (m UpdateExchangeRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"exchange": basetypes.ListType{
				ElemType: Exchange_SdkV2{}.Type(ctx),
			},
			"id": types.StringType,
		},
	}
}

// GetExchange returns the value of the Exchange field in UpdateExchangeRequest_SdkV2 as
// a Exchange_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *UpdateExchangeRequest_SdkV2) GetExchange(ctx context.Context) (Exchange_SdkV2, bool) {
	var e Exchange_SdkV2
	if m.Exchange.IsNull() || m.Exchange.IsUnknown() {
		return e, false
	}
	var v []Exchange_SdkV2
	d := m.Exchange.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetExchange sets the value of the Exchange field in UpdateExchangeRequest_SdkV2.
func (m *UpdateExchangeRequest_SdkV2) SetExchange(ctx context.Context, v Exchange_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["exchange"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Exchange = types.ListValueMust(t, vs)
}

type UpdateExchangeResponse_SdkV2 struct {
	Exchange types.List `tfsdk:"exchange"`
}

func (to *UpdateExchangeResponse_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from UpdateExchangeResponse_SdkV2) {
	if !from.Exchange.IsNull() && !from.Exchange.IsUnknown() {
		if toExchange, ok := to.GetExchange(ctx); ok {
			if fromExchange, ok := from.GetExchange(ctx); ok {
				// Recursively sync the fields of Exchange
				toExchange.SyncFieldsDuringCreateOrUpdate(ctx, fromExchange)
				to.SetExchange(ctx, toExchange)
			}
		}
	}
}

func (to *UpdateExchangeResponse_SdkV2) SyncFieldsDuringRead(ctx context.Context, from UpdateExchangeResponse_SdkV2) {
	if !from.Exchange.IsNull() && !from.Exchange.IsUnknown() {
		if toExchange, ok := to.GetExchange(ctx); ok {
			if fromExchange, ok := from.GetExchange(ctx); ok {
				toExchange.SyncFieldsDuringRead(ctx, fromExchange)
				to.SetExchange(ctx, toExchange)
			}
		}
	}
}

func (m UpdateExchangeResponse_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["exchange"] = attrs["exchange"].SetOptional()
	attrs["exchange"] = attrs["exchange"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in UpdateExchangeResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m UpdateExchangeResponse_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"exchange": reflect.TypeFor[Exchange_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, UpdateExchangeResponse_SdkV2
// only implements ToObjectValue() and Type().
func (m UpdateExchangeResponse_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"exchange": m.Exchange,
		})
}

// Type implements basetypes.ObjectValuable.
func (m UpdateExchangeResponse_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"exchange": basetypes.ListType{
				ElemType: Exchange_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetExchange returns the value of the Exchange field in UpdateExchangeResponse_SdkV2 as
// a Exchange_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *UpdateExchangeResponse_SdkV2) GetExchange(ctx context.Context) (Exchange_SdkV2, bool) {
	var e Exchange_SdkV2
	if m.Exchange.IsNull() || m.Exchange.IsUnknown() {
		return e, false
	}
	var v []Exchange_SdkV2
	d := m.Exchange.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetExchange sets the value of the Exchange field in UpdateExchangeResponse_SdkV2.
func (m *UpdateExchangeResponse_SdkV2) SetExchange(ctx context.Context, v Exchange_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["exchange"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Exchange = types.ListValueMust(t, vs)
}

type UpdateInstallationRequest_SdkV2 struct {
	Installation types.List `tfsdk:"installation"`

	InstallationId types.String `tfsdk:"-"`

	ListingId types.String `tfsdk:"-"`

	RotateToken types.Bool `tfsdk:"rotate_token"`
}

func (to *UpdateInstallationRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from UpdateInstallationRequest_SdkV2) {
	if !from.Installation.IsNull() && !from.Installation.IsUnknown() {
		if toInstallation, ok := to.GetInstallation(ctx); ok {
			if fromInstallation, ok := from.GetInstallation(ctx); ok {
				// Recursively sync the fields of Installation
				toInstallation.SyncFieldsDuringCreateOrUpdate(ctx, fromInstallation)
				to.SetInstallation(ctx, toInstallation)
			}
		}
	}
}

func (to *UpdateInstallationRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from UpdateInstallationRequest_SdkV2) {
	if !from.Installation.IsNull() && !from.Installation.IsUnknown() {
		if toInstallation, ok := to.GetInstallation(ctx); ok {
			if fromInstallation, ok := from.GetInstallation(ctx); ok {
				toInstallation.SyncFieldsDuringRead(ctx, fromInstallation)
				to.SetInstallation(ctx, toInstallation)
			}
		}
	}
}

func (m UpdateInstallationRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["installation"] = attrs["installation"].SetRequired()
	attrs["installation"] = attrs["installation"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["rotate_token"] = attrs["rotate_token"].SetOptional()
	attrs["listing_id"] = attrs["listing_id"].SetRequired()
	attrs["installation_id"] = attrs["installation_id"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in UpdateInstallationRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m UpdateInstallationRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"installation": reflect.TypeFor[InstallationDetail_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, UpdateInstallationRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m UpdateInstallationRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"installation":    m.Installation,
			"installation_id": m.InstallationId,
			"listing_id":      m.ListingId,
			"rotate_token":    m.RotateToken,
		})
}

// Type implements basetypes.ObjectValuable.
func (m UpdateInstallationRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"installation": basetypes.ListType{
				ElemType: InstallationDetail_SdkV2{}.Type(ctx),
			},
			"installation_id": types.StringType,
			"listing_id":      types.StringType,
			"rotate_token":    types.BoolType,
		},
	}
}

// GetInstallation returns the value of the Installation field in UpdateInstallationRequest_SdkV2 as
// a InstallationDetail_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *UpdateInstallationRequest_SdkV2) GetInstallation(ctx context.Context) (InstallationDetail_SdkV2, bool) {
	var e InstallationDetail_SdkV2
	if m.Installation.IsNull() || m.Installation.IsUnknown() {
		return e, false
	}
	var v []InstallationDetail_SdkV2
	d := m.Installation.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetInstallation sets the value of the Installation field in UpdateInstallationRequest_SdkV2.
func (m *UpdateInstallationRequest_SdkV2) SetInstallation(ctx context.Context, v InstallationDetail_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["installation"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Installation = types.ListValueMust(t, vs)
}

type UpdateInstallationResponse_SdkV2 struct {
	Installation types.List `tfsdk:"installation"`
}

func (to *UpdateInstallationResponse_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from UpdateInstallationResponse_SdkV2) {
	if !from.Installation.IsNull() && !from.Installation.IsUnknown() {
		if toInstallation, ok := to.GetInstallation(ctx); ok {
			if fromInstallation, ok := from.GetInstallation(ctx); ok {
				// Recursively sync the fields of Installation
				toInstallation.SyncFieldsDuringCreateOrUpdate(ctx, fromInstallation)
				to.SetInstallation(ctx, toInstallation)
			}
		}
	}
}

func (to *UpdateInstallationResponse_SdkV2) SyncFieldsDuringRead(ctx context.Context, from UpdateInstallationResponse_SdkV2) {
	if !from.Installation.IsNull() && !from.Installation.IsUnknown() {
		if toInstallation, ok := to.GetInstallation(ctx); ok {
			if fromInstallation, ok := from.GetInstallation(ctx); ok {
				toInstallation.SyncFieldsDuringRead(ctx, fromInstallation)
				to.SetInstallation(ctx, toInstallation)
			}
		}
	}
}

func (m UpdateInstallationResponse_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["installation"] = attrs["installation"].SetOptional()
	attrs["installation"] = attrs["installation"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in UpdateInstallationResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m UpdateInstallationResponse_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"installation": reflect.TypeFor[InstallationDetail_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, UpdateInstallationResponse_SdkV2
// only implements ToObjectValue() and Type().
func (m UpdateInstallationResponse_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"installation": m.Installation,
		})
}

// Type implements basetypes.ObjectValuable.
func (m UpdateInstallationResponse_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"installation": basetypes.ListType{
				ElemType: InstallationDetail_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetInstallation returns the value of the Installation field in UpdateInstallationResponse_SdkV2 as
// a InstallationDetail_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *UpdateInstallationResponse_SdkV2) GetInstallation(ctx context.Context) (InstallationDetail_SdkV2, bool) {
	var e InstallationDetail_SdkV2
	if m.Installation.IsNull() || m.Installation.IsUnknown() {
		return e, false
	}
	var v []InstallationDetail_SdkV2
	d := m.Installation.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetInstallation sets the value of the Installation field in UpdateInstallationResponse_SdkV2.
func (m *UpdateInstallationResponse_SdkV2) SetInstallation(ctx context.Context, v InstallationDetail_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["installation"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Installation = types.ListValueMust(t, vs)
}

type UpdateListingRequest_SdkV2 struct {
	// ID of the listing to update.
	Id types.String `tfsdk:"-"`
	// Full definition of the listing, including the fields that are not
	// changing.
	Listing types.List `tfsdk:"listing"`
}

func (to *UpdateListingRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from UpdateListingRequest_SdkV2) {
	if !from.Listing.IsNull() && !from.Listing.IsUnknown() {
		if toListing, ok := to.GetListing(ctx); ok {
			if fromListing, ok := from.GetListing(ctx); ok {
				// Recursively sync the fields of Listing
				toListing.SyncFieldsDuringCreateOrUpdate(ctx, fromListing)
				to.SetListing(ctx, toListing)
			}
		}
	}
}

func (to *UpdateListingRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from UpdateListingRequest_SdkV2) {
	if !from.Listing.IsNull() && !from.Listing.IsUnknown() {
		if toListing, ok := to.GetListing(ctx); ok {
			if fromListing, ok := from.GetListing(ctx); ok {
				toListing.SyncFieldsDuringRead(ctx, fromListing)
				to.SetListing(ctx, toListing)
			}
		}
	}
}

func (m UpdateListingRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["listing"] = attrs["listing"].SetRequired()
	attrs["listing"] = attrs["listing"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["id"] = attrs["id"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in UpdateListingRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m UpdateListingRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"listing": reflect.TypeFor[Listing_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, UpdateListingRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m UpdateListingRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"id":      m.Id,
			"listing": m.Listing,
		})
}

// Type implements basetypes.ObjectValuable.
func (m UpdateListingRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"id": types.StringType,
			"listing": basetypes.ListType{
				ElemType: Listing_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetListing returns the value of the Listing field in UpdateListingRequest_SdkV2 as
// a Listing_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *UpdateListingRequest_SdkV2) GetListing(ctx context.Context) (Listing_SdkV2, bool) {
	var e Listing_SdkV2
	if m.Listing.IsNull() || m.Listing.IsUnknown() {
		return e, false
	}
	var v []Listing_SdkV2
	d := m.Listing.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetListing sets the value of the Listing field in UpdateListingRequest_SdkV2.
func (m *UpdateListingRequest_SdkV2) SetListing(ctx context.Context, v Listing_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["listing"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Listing = types.ListValueMust(t, vs)
}

type UpdateListingResponse_SdkV2 struct {
	// The updated listing.
	Listing types.List `tfsdk:"listing"`
}

func (to *UpdateListingResponse_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from UpdateListingResponse_SdkV2) {
	if !from.Listing.IsNull() && !from.Listing.IsUnknown() {
		if toListing, ok := to.GetListing(ctx); ok {
			if fromListing, ok := from.GetListing(ctx); ok {
				// Recursively sync the fields of Listing
				toListing.SyncFieldsDuringCreateOrUpdate(ctx, fromListing)
				to.SetListing(ctx, toListing)
			}
		}
	}
}

func (to *UpdateListingResponse_SdkV2) SyncFieldsDuringRead(ctx context.Context, from UpdateListingResponse_SdkV2) {
	if !from.Listing.IsNull() && !from.Listing.IsUnknown() {
		if toListing, ok := to.GetListing(ctx); ok {
			if fromListing, ok := from.GetListing(ctx); ok {
				toListing.SyncFieldsDuringRead(ctx, fromListing)
				to.SetListing(ctx, toListing)
			}
		}
	}
}

func (m UpdateListingResponse_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["listing"] = attrs["listing"].SetOptional()
	attrs["listing"] = attrs["listing"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in UpdateListingResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m UpdateListingResponse_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"listing": reflect.TypeFor[Listing_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, UpdateListingResponse_SdkV2
// only implements ToObjectValue() and Type().
func (m UpdateListingResponse_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"listing": m.Listing,
		})
}

// Type implements basetypes.ObjectValuable.
func (m UpdateListingResponse_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"listing": basetypes.ListType{
				ElemType: Listing_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetListing returns the value of the Listing field in UpdateListingResponse_SdkV2 as
// a Listing_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *UpdateListingResponse_SdkV2) GetListing(ctx context.Context) (Listing_SdkV2, bool) {
	var e Listing_SdkV2
	if m.Listing.IsNull() || m.Listing.IsUnknown() {
		return e, false
	}
	var v []Listing_SdkV2
	d := m.Listing.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetListing sets the value of the Listing field in UpdateListingResponse_SdkV2.
func (m *UpdateListingResponse_SdkV2) SetListing(ctx context.Context, v Listing_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["listing"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Listing = types.ListValueMust(t, vs)
}

type UpdatePersonalizationRequestRequest_SdkV2 struct {
	// ID of the listing that the request was made for.
	ListingId types.String `tfsdk:"-"`
	// Message for the consumer that explains the status change, at most 255
	// characters.
	Reason types.String `tfsdk:"reason"`
	// ID of the personalization request.
	RequestId types.String `tfsdk:"-"`
	// Share to grant the consumer access to. Required when fulfilling a request
	// for a listing with data assets and not allowed with other statuses.
	// Ignored for app and MCP server listings.
	Share types.List `tfsdk:"share"`
	// New status of the request. Allowed transitions: NEW or REQUEST_PENDING to
	// REQUEST_PENDING, FULFILLED or DENIED; FULFILLED to DENIED; DENIED to
	// REQUEST_PENDING.
	Status types.String `tfsdk:"status"`
}

func (to *UpdatePersonalizationRequestRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from UpdatePersonalizationRequestRequest_SdkV2) {
	if !from.Share.IsNull() && !from.Share.IsUnknown() {
		if toShare, ok := to.GetShare(ctx); ok {
			if fromShare, ok := from.GetShare(ctx); ok {
				// Recursively sync the fields of Share
				toShare.SyncFieldsDuringCreateOrUpdate(ctx, fromShare)
				to.SetShare(ctx, toShare)
			}
		}
	}
}

func (to *UpdatePersonalizationRequestRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from UpdatePersonalizationRequestRequest_SdkV2) {
	if !from.Share.IsNull() && !from.Share.IsUnknown() {
		if toShare, ok := to.GetShare(ctx); ok {
			if fromShare, ok := from.GetShare(ctx); ok {
				toShare.SyncFieldsDuringRead(ctx, fromShare)
				to.SetShare(ctx, toShare)
			}
		}
	}
}

func (m UpdatePersonalizationRequestRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["reason"] = attrs["reason"].SetOptional()
	attrs["share"] = attrs["share"].SetOptional()
	attrs["share"] = attrs["share"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["status"] = attrs["status"].SetRequired()
	attrs["listing_id"] = attrs["listing_id"].SetRequired()
	attrs["request_id"] = attrs["request_id"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in UpdatePersonalizationRequestRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m UpdatePersonalizationRequestRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"share": reflect.TypeFor[ShareInfo_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, UpdatePersonalizationRequestRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m UpdatePersonalizationRequestRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"listing_id": m.ListingId,
			"reason":     m.Reason,
			"request_id": m.RequestId,
			"share":      m.Share,
			"status":     m.Status,
		})
}

// Type implements basetypes.ObjectValuable.
func (m UpdatePersonalizationRequestRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"listing_id": types.StringType,
			"reason":     types.StringType,
			"request_id": types.StringType,
			"share": basetypes.ListType{
				ElemType: ShareInfo_SdkV2{}.Type(ctx),
			},
			"status": types.StringType,
		},
	}
}

// GetShare returns the value of the Share field in UpdatePersonalizationRequestRequest_SdkV2 as
// a ShareInfo_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *UpdatePersonalizationRequestRequest_SdkV2) GetShare(ctx context.Context) (ShareInfo_SdkV2, bool) {
	var e ShareInfo_SdkV2
	if m.Share.IsNull() || m.Share.IsUnknown() {
		return e, false
	}
	var v []ShareInfo_SdkV2
	d := m.Share.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetShare sets the value of the Share field in UpdatePersonalizationRequestRequest_SdkV2.
func (m *UpdatePersonalizationRequestRequest_SdkV2) SetShare(ctx context.Context, v ShareInfo_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["share"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Share = types.ListValueMust(t, vs)
}

type UpdatePersonalizationRequestResponse_SdkV2 struct {
	// The updated personalization request.
	Request types.List `tfsdk:"request"`
}

func (to *UpdatePersonalizationRequestResponse_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from UpdatePersonalizationRequestResponse_SdkV2) {
	if !from.Request.IsNull() && !from.Request.IsUnknown() {
		if toRequest, ok := to.GetRequest(ctx); ok {
			if fromRequest, ok := from.GetRequest(ctx); ok {
				// Recursively sync the fields of Request
				toRequest.SyncFieldsDuringCreateOrUpdate(ctx, fromRequest)
				to.SetRequest(ctx, toRequest)
			}
		}
	}
}

func (to *UpdatePersonalizationRequestResponse_SdkV2) SyncFieldsDuringRead(ctx context.Context, from UpdatePersonalizationRequestResponse_SdkV2) {
	if !from.Request.IsNull() && !from.Request.IsUnknown() {
		if toRequest, ok := to.GetRequest(ctx); ok {
			if fromRequest, ok := from.GetRequest(ctx); ok {
				toRequest.SyncFieldsDuringRead(ctx, fromRequest)
				to.SetRequest(ctx, toRequest)
			}
		}
	}
}

func (m UpdatePersonalizationRequestResponse_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["request"] = attrs["request"].SetOptional()
	attrs["request"] = attrs["request"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in UpdatePersonalizationRequestResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m UpdatePersonalizationRequestResponse_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"request": reflect.TypeFor[PersonalizationRequest_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, UpdatePersonalizationRequestResponse_SdkV2
// only implements ToObjectValue() and Type().
func (m UpdatePersonalizationRequestResponse_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"request": m.Request,
		})
}

// Type implements basetypes.ObjectValuable.
func (m UpdatePersonalizationRequestResponse_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"request": basetypes.ListType{
				ElemType: PersonalizationRequest_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetRequest returns the value of the Request field in UpdatePersonalizationRequestResponse_SdkV2 as
// a PersonalizationRequest_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *UpdatePersonalizationRequestResponse_SdkV2) GetRequest(ctx context.Context) (PersonalizationRequest_SdkV2, bool) {
	var e PersonalizationRequest_SdkV2
	if m.Request.IsNull() || m.Request.IsUnknown() {
		return e, false
	}
	var v []PersonalizationRequest_SdkV2
	d := m.Request.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetRequest sets the value of the Request field in UpdatePersonalizationRequestResponse_SdkV2.
func (m *UpdatePersonalizationRequestResponse_SdkV2) SetRequest(ctx context.Context, v PersonalizationRequest_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["request"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Request = types.ListValueMust(t, vs)
}

type UpdateProviderAnalyticsDashboardRequest_SdkV2 struct {
	// Marketplace-specific ID of the dashboard record, as returned when the
	// dashboard was created or retrieved.
	Id types.String `tfsdk:"-"`
	// Version of the dashboard template to update to. Must be newer than the
	// version that the dashboard currently uses; use the version returned by
	// getLatestVersionProviderAnalyticsDashboard.
	Version types.Int64 `tfsdk:"version"`
}

func (to *UpdateProviderAnalyticsDashboardRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from UpdateProviderAnalyticsDashboardRequest_SdkV2) {
}

func (to *UpdateProviderAnalyticsDashboardRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from UpdateProviderAnalyticsDashboardRequest_SdkV2) {
}

func (m UpdateProviderAnalyticsDashboardRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["version"] = attrs["version"].SetOptional()
	attrs["id"] = attrs["id"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in UpdateProviderAnalyticsDashboardRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m UpdateProviderAnalyticsDashboardRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, UpdateProviderAnalyticsDashboardRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m UpdateProviderAnalyticsDashboardRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"id":      m.Id,
			"version": m.Version,
		})
}

// Type implements basetypes.ObjectValuable.
func (m UpdateProviderAnalyticsDashboardRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"id":      types.StringType,
			"version": types.Int64Type,
		},
	}
}

type UpdateProviderAnalyticsDashboardResponse_SdkV2 struct {
	// ID of the AI/BI dashboard that now contains the updated template.
	DashboardId types.String `tfsdk:"dashboard_id"`
	// Marketplace-specific ID of the dashboard record, the same as in the
	// request.
	Id types.String `tfsdk:"id"`
	// Version of the dashboard template that the dashboard now uses.
	Version types.Int64 `tfsdk:"version"`
}

func (to *UpdateProviderAnalyticsDashboardResponse_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from UpdateProviderAnalyticsDashboardResponse_SdkV2) {
}

func (to *UpdateProviderAnalyticsDashboardResponse_SdkV2) SyncFieldsDuringRead(ctx context.Context, from UpdateProviderAnalyticsDashboardResponse_SdkV2) {
}

func (m UpdateProviderAnalyticsDashboardResponse_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["dashboard_id"] = attrs["dashboard_id"].SetRequired()
	attrs["id"] = attrs["id"].SetRequired()
	attrs["version"] = attrs["version"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in UpdateProviderAnalyticsDashboardResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m UpdateProviderAnalyticsDashboardResponse_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, UpdateProviderAnalyticsDashboardResponse_SdkV2
// only implements ToObjectValue() and Type().
func (m UpdateProviderAnalyticsDashboardResponse_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"dashboard_id": m.DashboardId,
			"id":           m.Id,
			"version":      m.Version,
		})
}

// Type implements basetypes.ObjectValuable.
func (m UpdateProviderAnalyticsDashboardResponse_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"dashboard_id": types.StringType,
			"id":           types.StringType,
			"version":      types.Int64Type,
		},
	}
}

type UpdateProviderRequest_SdkV2 struct {
	// ID of the provider profile to update.
	Id types.String `tfsdk:"-"`
	// Full definition of the provider profile, including the fields that are
	// not changing.
	Provider types.List `tfsdk:"provider"`
}

func (to *UpdateProviderRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from UpdateProviderRequest_SdkV2) {
	if !from.Provider.IsNull() && !from.Provider.IsUnknown() {
		if toProvider, ok := to.GetProvider(ctx); ok {
			if fromProvider, ok := from.GetProvider(ctx); ok {
				// Recursively sync the fields of Provider
				toProvider.SyncFieldsDuringCreateOrUpdate(ctx, fromProvider)
				to.SetProvider(ctx, toProvider)
			}
		}
	}
}

func (to *UpdateProviderRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from UpdateProviderRequest_SdkV2) {
	if !from.Provider.IsNull() && !from.Provider.IsUnknown() {
		if toProvider, ok := to.GetProvider(ctx); ok {
			if fromProvider, ok := from.GetProvider(ctx); ok {
				toProvider.SyncFieldsDuringRead(ctx, fromProvider)
				to.SetProvider(ctx, toProvider)
			}
		}
	}
}

func (m UpdateProviderRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["provider"] = attrs["provider"].SetRequired()
	attrs["provider"] = attrs["provider"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["id"] = attrs["id"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in UpdateProviderRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m UpdateProviderRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"provider": reflect.TypeFor[ProviderInfo_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, UpdateProviderRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m UpdateProviderRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"id":       m.Id,
			"provider": m.Provider,
		})
}

// Type implements basetypes.ObjectValuable.
func (m UpdateProviderRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"id": types.StringType,
			"provider": basetypes.ListType{
				ElemType: ProviderInfo_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetProvider returns the value of the Provider field in UpdateProviderRequest_SdkV2 as
// a ProviderInfo_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *UpdateProviderRequest_SdkV2) GetProvider(ctx context.Context) (ProviderInfo_SdkV2, bool) {
	var e ProviderInfo_SdkV2
	if m.Provider.IsNull() || m.Provider.IsUnknown() {
		return e, false
	}
	var v []ProviderInfo_SdkV2
	d := m.Provider.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetProvider sets the value of the Provider field in UpdateProviderRequest_SdkV2.
func (m *UpdateProviderRequest_SdkV2) SetProvider(ctx context.Context, v ProviderInfo_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["provider"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Provider = types.ListValueMust(t, vs)
}

type UpdateProviderResponse_SdkV2 struct {
	// The updated provider profile.
	Provider types.List `tfsdk:"provider"`
}

func (to *UpdateProviderResponse_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from UpdateProviderResponse_SdkV2) {
	if !from.Provider.IsNull() && !from.Provider.IsUnknown() {
		if toProvider, ok := to.GetProvider(ctx); ok {
			if fromProvider, ok := from.GetProvider(ctx); ok {
				// Recursively sync the fields of Provider
				toProvider.SyncFieldsDuringCreateOrUpdate(ctx, fromProvider)
				to.SetProvider(ctx, toProvider)
			}
		}
	}
}

func (to *UpdateProviderResponse_SdkV2) SyncFieldsDuringRead(ctx context.Context, from UpdateProviderResponse_SdkV2) {
	if !from.Provider.IsNull() && !from.Provider.IsUnknown() {
		if toProvider, ok := to.GetProvider(ctx); ok {
			if fromProvider, ok := from.GetProvider(ctx); ok {
				toProvider.SyncFieldsDuringRead(ctx, fromProvider)
				to.SetProvider(ctx, toProvider)
			}
		}
	}
}

func (m UpdateProviderResponse_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["provider"] = attrs["provider"].SetOptional()
	attrs["provider"] = attrs["provider"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in UpdateProviderResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m UpdateProviderResponse_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"provider": reflect.TypeFor[ProviderInfo_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, UpdateProviderResponse_SdkV2
// only implements ToObjectValue() and Type().
func (m UpdateProviderResponse_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"provider": m.Provider,
		})
}

// Type implements basetypes.ObjectValuable.
func (m UpdateProviderResponse_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"provider": basetypes.ListType{
				ElemType: ProviderInfo_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetProvider returns the value of the Provider field in UpdateProviderResponse_SdkV2 as
// a ProviderInfo_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *UpdateProviderResponse_SdkV2) GetProvider(ctx context.Context) (ProviderInfo_SdkV2, bool) {
	var e ProviderInfo_SdkV2
	if m.Provider.IsNull() || m.Provider.IsUnknown() {
		return e, false
	}
	var v []ProviderInfo_SdkV2
	d := m.Provider.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetProvider sets the value of the Provider field in UpdateProviderResponse_SdkV2.
func (m *UpdateProviderResponse_SdkV2) SetProvider(ctx context.Context, v ProviderInfo_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["provider"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Provider = types.ListValueMust(t, vs)
}
