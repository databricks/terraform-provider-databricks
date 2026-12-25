// Code generated from OpenAPI specs by Databricks SDK Generator. DO NOT EDIT.
/*
These generated types are for terraform plugin framework to interact with the terraform state conveniently.

These types follow the same structure as the types in go-sdk.
The only difference is that the primitive types are no longer using the go-native types, but with tfsdk types.
Plus the json tags get converted into tfsdk tags.
We use go-native types for lists and maps intentionally for the ease for converting these types into the go-sdk types.
*/

package sharing_tf

import (
	"context"
	"reflect"

	pluginfwcommon "github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/common"
	"github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/tfschema"

	"github.com/databricks/terraform-provider-databricks/internal/service/catalog_tf" // .tmpl
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
)

// Global distribution freshness of one shared asset in one region.
type AssetGlobalDistributionStatus_SdkV2 struct {
	// Type of the shared asset, for example "TABLE" or "VIEW".
	DataObjectType types.String `tfsdk:"data_object_type"`
	// Completion time of the last successful copy to the region; unset if the
	// asset has never been fully copied there. For a view, the oldest
	// last_replicated_time among its base tables, and unset if any base table
	// has never been copied or the view reads no tables. The view's base tables
	// are copied independently, so this is a lower bound rather than a
	// consistent snapshot.
	LastReplicatedTime timetypes.RFC3339 `tfsdk:"last_replicated_time"`
	// Delta version of the table copy in the region after the last successful
	// copy. Set only for tables; unset for views and other assets without a
	// Delta version.
	ReplicaTableVersion types.Int64 `tfsdk:"replica_table_version"`
	// The name the asset is shared as within the share, for example
	// "schema.table".
	SharedAs types.String `tfsdk:"shared_as"`
	// Where the asset stands in Global Distribution for the region.
	State types.String `tfsdk:"state"`
}

func (to *AssetGlobalDistributionStatus_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from AssetGlobalDistributionStatus_SdkV2) {
}

func (to *AssetGlobalDistributionStatus_SdkV2) SyncFieldsDuringRead(ctx context.Context, from AssetGlobalDistributionStatus_SdkV2) {
}

func (m AssetGlobalDistributionStatus_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["data_object_type"] = attrs["data_object_type"].SetComputed()
	attrs["last_replicated_time"] = attrs["last_replicated_time"].SetComputed()
	attrs["replica_table_version"] = attrs["replica_table_version"].SetComputed()
	attrs["shared_as"] = attrs["shared_as"].SetComputed()
	attrs["state"] = attrs["state"].SetComputed()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in AssetGlobalDistributionStatus.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m AssetGlobalDistributionStatus_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, AssetGlobalDistributionStatus_SdkV2
// only implements ToObjectValue() and Type().
func (m AssetGlobalDistributionStatus_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"data_object_type":      m.DataObjectType,
			"last_replicated_time":  m.LastReplicatedTime,
			"replica_table_version": m.ReplicaTableVersion,
			"shared_as":             m.SharedAs,
			"state":                 m.State,
		})
}

// Type implements basetypes.ObjectValuable.
func (m AssetGlobalDistributionStatus_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"data_object_type":      types.StringType,
			"last_replicated_time":  timetypes.RFC3339{}.Type(ctx),
			"replica_table_version": types.Int64Type,
			"shared_as":             types.StringType,
			"state":                 types.StringType,
		},
	}
}

type CreateFederationPolicyRequest_SdkV2 struct {
	// Name of the policy. This is the name of the policy to be created.
	Policy types.List `tfsdk:"policy"`
	// Name of the recipient. This is the name of the recipient for which the
	// policy is being created.
	RecipientName types.String `tfsdk:"-"`
}

func (to *CreateFederationPolicyRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from CreateFederationPolicyRequest_SdkV2) {
	if !from.Policy.IsNull() && !from.Policy.IsUnknown() {
		if toPolicy, ok := to.GetPolicy(ctx); ok {
			if fromPolicy, ok := from.GetPolicy(ctx); ok {
				// Recursively sync the fields of Policy
				toPolicy.SyncFieldsDuringCreateOrUpdate(ctx, fromPolicy)
				to.SetPolicy(ctx, toPolicy)
			}
		}
	}
}

func (to *CreateFederationPolicyRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from CreateFederationPolicyRequest_SdkV2) {
	if !from.Policy.IsNull() && !from.Policy.IsUnknown() {
		if toPolicy, ok := to.GetPolicy(ctx); ok {
			if fromPolicy, ok := from.GetPolicy(ctx); ok {
				toPolicy.SyncFieldsDuringRead(ctx, fromPolicy)
				to.SetPolicy(ctx, toPolicy)
			}
		}
	}
}

func (m CreateFederationPolicyRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["policy"] = attrs["policy"].SetRequired()
	attrs["policy"] = attrs["policy"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["recipient_name"] = attrs["recipient_name"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in CreateFederationPolicyRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m CreateFederationPolicyRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"policy": reflect.TypeFor[FederationPolicy_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, CreateFederationPolicyRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m CreateFederationPolicyRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"policy":         m.Policy,
			"recipient_name": m.RecipientName,
		})
}

// Type implements basetypes.ObjectValuable.
func (m CreateFederationPolicyRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"policy": basetypes.ListType{
				ElemType: FederationPolicy_SdkV2{}.Type(ctx),
			},
			"recipient_name": types.StringType,
		},
	}
}

// GetPolicy returns the value of the Policy field in CreateFederationPolicyRequest_SdkV2 as
// a FederationPolicy_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *CreateFederationPolicyRequest_SdkV2) GetPolicy(ctx context.Context) (FederationPolicy_SdkV2, bool) {
	var e FederationPolicy_SdkV2
	if m.Policy.IsNull() || m.Policy.IsUnknown() {
		return e, false
	}
	var v []FederationPolicy_SdkV2
	d := m.Policy.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetPolicy sets the value of the Policy field in CreateFederationPolicyRequest_SdkV2.
func (m *CreateFederationPolicyRequest_SdkV2) SetPolicy(ctx context.Context, v FederationPolicy_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["policy"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Policy = types.ListValueMust(t, vs)
}

type CreateProvider_SdkV2 struct {
	AuthenticationType types.String `tfsdk:"authentication_type"`
	// Description about the provider.
	Comment types.String `tfsdk:"comment"`
	// The name of the Provider.
	Name types.String `tfsdk:"name"`
	// This field is required when the __authentication_type__ is **TOKEN**,
	// **OAUTH_CLIENT_CREDENTIALS** or not provided.
	RecipientProfileStr types.String `tfsdk:"recipient_profile_str"`
}

func (to *CreateProvider_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from CreateProvider_SdkV2) {
}

func (to *CreateProvider_SdkV2) SyncFieldsDuringRead(ctx context.Context, from CreateProvider_SdkV2) {
}

func (m CreateProvider_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["authentication_type"] = attrs["authentication_type"].SetRequired()
	attrs["comment"] = attrs["comment"].SetOptional()
	attrs["name"] = attrs["name"].SetRequired()
	attrs["recipient_profile_str"] = attrs["recipient_profile_str"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in CreateProvider.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m CreateProvider_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, CreateProvider_SdkV2
// only implements ToObjectValue() and Type().
func (m CreateProvider_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"authentication_type":   m.AuthenticationType,
			"comment":               m.Comment,
			"name":                  m.Name,
			"recipient_profile_str": m.RecipientProfileStr,
		})
}

// Type implements basetypes.ObjectValuable.
func (m CreateProvider_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"authentication_type":   types.StringType,
			"comment":               types.StringType,
			"name":                  types.StringType,
			"recipient_profile_str": types.StringType,
		},
	}
}

type CreateRecipient_SdkV2 struct {
	// Authentication types the invitee may choose from when activating. Each
	// value must be **TOKEN** or **DATABRICKS**. Empty allows both. This field
	// is only present when the __authentication_type__ is **EMAIL**.
	AllowedAcceptanceTypes types.List `tfsdk:"allowed_acceptance_types"`
	// Optional allowlist of the data recipient's global metastore IDs permitted
	// to accept the invite with the DATABRICKS acceptance type. Each ID is of
	// the form __cloud__:__region__:__metastore-uuid__. Empty means any
	// metastore is allowed. It has no effect when __allowed_acceptance_types__
	// doesn't allow **DATABRICKS**. This field is only present when the
	// __authentication_type__ is **EMAIL**.
	AllowedDataRecipientGlobalMetastoreIds types.List `tfsdk:"allowed_data_recipient_global_metastore_ids"`
	// Authentication type that the recipient uses to access shared data. The
	// type is set when the recipient is created and cannot be changed
	// afterwards.
	AuthenticationType types.String `tfsdk:"authentication_type"`
	// Description about the recipient.
	Comment types.String `tfsdk:"comment"`
	// The global Unity Catalog metastore id provided by the data recipient.
	// This field is only present when the __authentication_type__ is
	// **DATABRICKS**. The identifier is of format
	// __cloud__:__region__:__metastore-uuid__.
	DataRecipientGlobalMetastoreId types.String `tfsdk:"data_recipient_global_metastore_id"`
	// The invited email address. Required when the __authentication_type__ is
	// **EMAIL**, and only present for those recipients.
	Email types.String `tfsdk:"email"`
	// Expiration timestamp of the token, in epoch milliseconds.
	ExpirationTime types.Int64 `tfsdk:"expiration_time"`
	// Unique identifier of the recipient.
	Id types.String `tfsdk:"id"`
	// IP addresses from which a recipient with the **TOKEN** or
	// **OIDC_FEDERATION** authentication type can access shared data. For a
	// **TOKEN** recipient, the list also restricts where the token can be
	// activated. Access is allowed from any IP address when the list is not
	// set. On update, the provided list replaces the existing one, and an empty
	// list removes the restriction. The list cannot be set when the
	// __authentication_type__ is **DATABRICKS**.
	IpAccessList types.List `tfsdk:"ip_access_list"`
	// Name of Recipient.
	Name types.String `tfsdk:"name"`
	// Username of the recipient owner. When omitted on create, the caller
	// becomes the owner.
	Owner types.String `tfsdk:"owner"`
	// Recipient properties as map of string key-value pairs. When provided in
	// update request, the specified properties will override the existing
	// properties. To add and remove properties, one would need to perform a
	// read-modify-write.
	PropertiesKvpairs types.List `tfsdk:"properties_kvpairs"`
	// The recipient-level SecureConnect setting. Share-level settings can
	// override it. If unset at creation and the metastore's
	// `delta_sharing_secure_connect_enablement` is `NEW_RECIPIENTS_ENABLED`, it
	// is set to `ENABLED`; otherwise it stays unset, which means disabled.
	// Clean room recipients are created without it and follow the metastore's
	// `clean_room_secure_connect_enablement`; setting `ENABLED` later opts a
	// clean room recipient in, but `DISABLED` does not opt it out. Has no
	// effect, and is returned unset, for accounts where this setting is not
	// supported.
	SecureConnectEnablement types.String `tfsdk:"secure_connect_enablement"`
	// The one-time sharing code provided by the data recipient. This field is
	// only present when the __authentication_type__ is **DATABRICKS**.
	SharingCode types.String `tfsdk:"sharing_code"`
}

func (to *CreateRecipient_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from CreateRecipient_SdkV2) {
	if !from.AllowedAcceptanceTypes.IsNull() && !from.AllowedAcceptanceTypes.IsUnknown() && to.AllowedAcceptanceTypes.IsNull() && len(from.AllowedAcceptanceTypes.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for AllowedAcceptanceTypes, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.AllowedAcceptanceTypes = from.AllowedAcceptanceTypes
	}
	if !from.AllowedDataRecipientGlobalMetastoreIds.IsNull() && !from.AllowedDataRecipientGlobalMetastoreIds.IsUnknown() && to.AllowedDataRecipientGlobalMetastoreIds.IsNull() && len(from.AllowedDataRecipientGlobalMetastoreIds.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for AllowedDataRecipientGlobalMetastoreIds, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.AllowedDataRecipientGlobalMetastoreIds = from.AllowedDataRecipientGlobalMetastoreIds
	}
	if !from.IpAccessList.IsNull() && !from.IpAccessList.IsUnknown() {
		if toIpAccessList, ok := to.GetIpAccessList(ctx); ok {
			if fromIpAccessList, ok := from.GetIpAccessList(ctx); ok {
				// Recursively sync the fields of IpAccessList
				toIpAccessList.SyncFieldsDuringCreateOrUpdate(ctx, fromIpAccessList)
				to.SetIpAccessList(ctx, toIpAccessList)
			}
		}
	}
	if !from.PropertiesKvpairs.IsNull() && !from.PropertiesKvpairs.IsUnknown() {
		if toPropertiesKvpairs, ok := to.GetPropertiesKvpairs(ctx); ok {
			if fromPropertiesKvpairs, ok := from.GetPropertiesKvpairs(ctx); ok {
				// Recursively sync the fields of PropertiesKvpairs
				toPropertiesKvpairs.SyncFieldsDuringCreateOrUpdate(ctx, fromPropertiesKvpairs)
				to.SetPropertiesKvpairs(ctx, toPropertiesKvpairs)
			}
		}
	}
}

func (to *CreateRecipient_SdkV2) SyncFieldsDuringRead(ctx context.Context, from CreateRecipient_SdkV2) {
	if !from.AllowedAcceptanceTypes.IsNull() && !from.AllowedAcceptanceTypes.IsUnknown() && to.AllowedAcceptanceTypes.IsNull() && len(from.AllowedAcceptanceTypes.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for AllowedAcceptanceTypes, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.AllowedAcceptanceTypes = from.AllowedAcceptanceTypes
	}
	if !from.AllowedDataRecipientGlobalMetastoreIds.IsNull() && !from.AllowedDataRecipientGlobalMetastoreIds.IsUnknown() && to.AllowedDataRecipientGlobalMetastoreIds.IsNull() && len(from.AllowedDataRecipientGlobalMetastoreIds.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for AllowedDataRecipientGlobalMetastoreIds, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.AllowedDataRecipientGlobalMetastoreIds = from.AllowedDataRecipientGlobalMetastoreIds
	}
	if !from.IpAccessList.IsNull() && !from.IpAccessList.IsUnknown() {
		if toIpAccessList, ok := to.GetIpAccessList(ctx); ok {
			if fromIpAccessList, ok := from.GetIpAccessList(ctx); ok {
				toIpAccessList.SyncFieldsDuringRead(ctx, fromIpAccessList)
				to.SetIpAccessList(ctx, toIpAccessList)
			}
		}
	}
	if !from.PropertiesKvpairs.IsNull() && !from.PropertiesKvpairs.IsUnknown() {
		if toPropertiesKvpairs, ok := to.GetPropertiesKvpairs(ctx); ok {
			if fromPropertiesKvpairs, ok := from.GetPropertiesKvpairs(ctx); ok {
				toPropertiesKvpairs.SyncFieldsDuringRead(ctx, fromPropertiesKvpairs)
				to.SetPropertiesKvpairs(ctx, toPropertiesKvpairs)
			}
		}
	}
}

func (m CreateRecipient_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["allowed_acceptance_types"] = attrs["allowed_acceptance_types"].SetOptional()
	attrs["allowed_acceptance_types"] = attrs["allowed_acceptance_types"].(tfschema.ListAttributeBuilder).AddPlanModifier(listplanmodifier.RequiresReplace()).(tfschema.AttributeBuilder)
	attrs["allowed_data_recipient_global_metastore_ids"] = attrs["allowed_data_recipient_global_metastore_ids"].SetOptional()
	attrs["allowed_data_recipient_global_metastore_ids"] = attrs["allowed_data_recipient_global_metastore_ids"].(tfschema.ListAttributeBuilder).AddPlanModifier(listplanmodifier.RequiresReplace()).(tfschema.AttributeBuilder)
	attrs["authentication_type"] = attrs["authentication_type"].SetRequired()
	attrs["comment"] = attrs["comment"].SetOptional()
	attrs["data_recipient_global_metastore_id"] = attrs["data_recipient_global_metastore_id"].SetOptional()
	attrs["email"] = attrs["email"].SetOptional()
	attrs["email"] = attrs["email"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.RequiresReplace()).(tfschema.AttributeBuilder)
	attrs["expiration_time"] = attrs["expiration_time"].SetOptional()
	attrs["id"] = attrs["id"].SetComputed()
	attrs["ip_access_list"] = attrs["ip_access_list"].SetOptional()
	attrs["ip_access_list"] = attrs["ip_access_list"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["name"] = attrs["name"].SetRequired()
	attrs["owner"] = attrs["owner"].SetOptional()
	attrs["properties_kvpairs"] = attrs["properties_kvpairs"].SetOptional()
	attrs["properties_kvpairs"] = attrs["properties_kvpairs"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["secure_connect_enablement"] = attrs["secure_connect_enablement"].SetOptional()
	attrs["sharing_code"] = attrs["sharing_code"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in CreateRecipient.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m CreateRecipient_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"allowed_acceptance_types":                    reflect.TypeFor[types.String](),
		"allowed_data_recipient_global_metastore_ids": reflect.TypeFor[types.String](),
		"ip_access_list":                              reflect.TypeFor[IpAccessList_SdkV2](),
		"properties_kvpairs":                          reflect.TypeFor[SecurablePropertiesKvPairs_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, CreateRecipient_SdkV2
// only implements ToObjectValue() and Type().
func (m CreateRecipient_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"allowed_acceptance_types":                    m.AllowedAcceptanceTypes,
			"allowed_data_recipient_global_metastore_ids": m.AllowedDataRecipientGlobalMetastoreIds,
			"authentication_type":                         m.AuthenticationType,
			"comment":                                     m.Comment,
			"data_recipient_global_metastore_id":          m.DataRecipientGlobalMetastoreId,
			"email":                                       m.Email,
			"expiration_time":                             m.ExpirationTime,
			"id":                                          m.Id,
			"ip_access_list":                              m.IpAccessList,
			"name":                                        m.Name,
			"owner":                                       m.Owner,
			"properties_kvpairs":                          m.PropertiesKvpairs,
			"secure_connect_enablement":                   m.SecureConnectEnablement,
			"sharing_code":                                m.SharingCode,
		})
}

// Type implements basetypes.ObjectValuable.
func (m CreateRecipient_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"allowed_acceptance_types": basetypes.ListType{
				ElemType: types.StringType,
			},
			"allowed_data_recipient_global_metastore_ids": basetypes.ListType{
				ElemType: types.StringType,
			},
			"authentication_type":                types.StringType,
			"comment":                            types.StringType,
			"data_recipient_global_metastore_id": types.StringType,
			"email":                              types.StringType,
			"expiration_time":                    types.Int64Type,
			"id":                                 types.StringType,
			"ip_access_list": basetypes.ListType{
				ElemType: IpAccessList_SdkV2{}.Type(ctx),
			},
			"name":  types.StringType,
			"owner": types.StringType,
			"properties_kvpairs": basetypes.ListType{
				ElemType: SecurablePropertiesKvPairs_SdkV2{}.Type(ctx),
			},
			"secure_connect_enablement": types.StringType,
			"sharing_code":              types.StringType,
		},
	}
}

// GetAllowedAcceptanceTypes returns the value of the AllowedAcceptanceTypes field in CreateRecipient_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *CreateRecipient_SdkV2) GetAllowedAcceptanceTypes(ctx context.Context) ([]types.String, bool) {
	if m.AllowedAcceptanceTypes.IsNull() || m.AllowedAcceptanceTypes.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.AllowedAcceptanceTypes.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetAllowedAcceptanceTypes sets the value of the AllowedAcceptanceTypes field in CreateRecipient_SdkV2.
func (m *CreateRecipient_SdkV2) SetAllowedAcceptanceTypes(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["allowed_acceptance_types"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.AllowedAcceptanceTypes = types.ListValueMust(t, vs)
}

// GetAllowedDataRecipientGlobalMetastoreIds returns the value of the AllowedDataRecipientGlobalMetastoreIds field in CreateRecipient_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *CreateRecipient_SdkV2) GetAllowedDataRecipientGlobalMetastoreIds(ctx context.Context) ([]types.String, bool) {
	if m.AllowedDataRecipientGlobalMetastoreIds.IsNull() || m.AllowedDataRecipientGlobalMetastoreIds.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.AllowedDataRecipientGlobalMetastoreIds.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetAllowedDataRecipientGlobalMetastoreIds sets the value of the AllowedDataRecipientGlobalMetastoreIds field in CreateRecipient_SdkV2.
func (m *CreateRecipient_SdkV2) SetAllowedDataRecipientGlobalMetastoreIds(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["allowed_data_recipient_global_metastore_ids"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.AllowedDataRecipientGlobalMetastoreIds = types.ListValueMust(t, vs)
}

// GetIpAccessList returns the value of the IpAccessList field in CreateRecipient_SdkV2 as
// a IpAccessList_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *CreateRecipient_SdkV2) GetIpAccessList(ctx context.Context) (IpAccessList_SdkV2, bool) {
	var e IpAccessList_SdkV2
	if m.IpAccessList.IsNull() || m.IpAccessList.IsUnknown() {
		return e, false
	}
	var v []IpAccessList_SdkV2
	d := m.IpAccessList.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetIpAccessList sets the value of the IpAccessList field in CreateRecipient_SdkV2.
func (m *CreateRecipient_SdkV2) SetIpAccessList(ctx context.Context, v IpAccessList_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["ip_access_list"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.IpAccessList = types.ListValueMust(t, vs)
}

// GetPropertiesKvpairs returns the value of the PropertiesKvpairs field in CreateRecipient_SdkV2 as
// a SecurablePropertiesKvPairs_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *CreateRecipient_SdkV2) GetPropertiesKvpairs(ctx context.Context) (SecurablePropertiesKvPairs_SdkV2, bool) {
	var e SecurablePropertiesKvPairs_SdkV2
	if m.PropertiesKvpairs.IsNull() || m.PropertiesKvpairs.IsUnknown() {
		return e, false
	}
	var v []SecurablePropertiesKvPairs_SdkV2
	d := m.PropertiesKvpairs.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetPropertiesKvpairs sets the value of the PropertiesKvpairs field in CreateRecipient_SdkV2.
func (m *CreateRecipient_SdkV2) SetPropertiesKvpairs(ctx context.Context, v SecurablePropertiesKvPairs_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["properties_kvpairs"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.PropertiesKvpairs = types.ListValueMust(t, vs)
}

type CreateShare_SdkV2 struct {
	// User-provided free-form text description.
	Comment types.String `tfsdk:"comment"`
	// Name of the share.
	Name types.String `tfsdk:"name"`
	// Cloud storage path, within an external location, under which the share
	// stores the notebook files added to it. When unset, notebook files are
	// stored under the metastore root storage location.
	StorageRoot types.String `tfsdk:"storage_root"`
}

func (to *CreateShare_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from CreateShare_SdkV2) {
}

func (to *CreateShare_SdkV2) SyncFieldsDuringRead(ctx context.Context, from CreateShare_SdkV2) {
}

func (m CreateShare_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["comment"] = attrs["comment"].SetOptional()
	attrs["name"] = attrs["name"].SetRequired()
	attrs["storage_root"] = attrs["storage_root"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in CreateShare.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m CreateShare_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, CreateShare_SdkV2
// only implements ToObjectValue() and Type().
func (m CreateShare_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"comment":      m.Comment,
			"name":         m.Name,
			"storage_root": m.StorageRoot,
		})
}

// Type implements basetypes.ObjectValuable.
func (m CreateShare_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"comment":      types.StringType,
			"name":         types.StringType,
			"storage_root": types.StringType,
		},
	}
}

type DeleteFederationPolicyRequest_SdkV2 struct {
	// Name of the policy. This is the name of the policy to be deleted.
	Name types.String `tfsdk:"-"`
	// Name of the recipient. This is the name of the recipient for which the
	// policy is being deleted.
	RecipientName types.String `tfsdk:"-"`
}

func (to *DeleteFederationPolicyRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from DeleteFederationPolicyRequest_SdkV2) {
}

func (to *DeleteFederationPolicyRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from DeleteFederationPolicyRequest_SdkV2) {
}

func (m DeleteFederationPolicyRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["recipient_name"] = attrs["recipient_name"].SetRequired()
	attrs["name"] = attrs["name"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in DeleteFederationPolicyRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m DeleteFederationPolicyRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, DeleteFederationPolicyRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m DeleteFederationPolicyRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"name":           m.Name,
			"recipient_name": m.RecipientName,
		})
}

// Type implements basetypes.ObjectValuable.
func (m DeleteFederationPolicyRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"name":           types.StringType,
			"recipient_name": types.StringType,
		},
	}
}

type DeleteProviderRequest_SdkV2 struct {
	// Name of the provider.
	Name types.String `tfsdk:"-"`
}

func (to *DeleteProviderRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from DeleteProviderRequest_SdkV2) {
}

func (to *DeleteProviderRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from DeleteProviderRequest_SdkV2) {
}

func (m DeleteProviderRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["name"] = attrs["name"].SetRequired()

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
			"name": m.Name,
		})
}

// Type implements basetypes.ObjectValuable.
func (m DeleteProviderRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"name": types.StringType,
		},
	}
}

type DeleteRecipientRequest_SdkV2 struct {
	// Name of the recipient.
	Name types.String `tfsdk:"-"`
}

func (to *DeleteRecipientRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from DeleteRecipientRequest_SdkV2) {
}

func (to *DeleteRecipientRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from DeleteRecipientRequest_SdkV2) {
}

func (m DeleteRecipientRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["name"] = attrs["name"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in DeleteRecipientRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m DeleteRecipientRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, DeleteRecipientRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m DeleteRecipientRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"name": m.Name,
		})
}

// Type implements basetypes.ObjectValuable.
func (m DeleteRecipientRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"name": types.StringType,
		},
	}
}

type DeleteShareRequest_SdkV2 struct {
	// The name of the share.
	Name types.String `tfsdk:"-"`
}

func (to *DeleteShareRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from DeleteShareRequest_SdkV2) {
}

func (to *DeleteShareRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from DeleteShareRequest_SdkV2) {
}

func (m DeleteShareRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["name"] = attrs["name"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in DeleteShareRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m DeleteShareRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, DeleteShareRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m DeleteShareRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"name": m.Name,
		})
}

// Type implements basetypes.ObjectValuable.
func (m DeleteShareRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"name": types.StringType,
		},
	}
}

// Represents a UC dependency.
type DeltaSharingDependency_SdkV2 struct {
	Function types.List `tfsdk:"function"`

	Table types.List `tfsdk:"table"`
}

func (to *DeltaSharingDependency_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from DeltaSharingDependency_SdkV2) {
	if !from.Function.IsNull() && !from.Function.IsUnknown() {
		if toFunction, ok := to.GetFunction(ctx); ok {
			if fromFunction, ok := from.GetFunction(ctx); ok {
				// Recursively sync the fields of Function
				toFunction.SyncFieldsDuringCreateOrUpdate(ctx, fromFunction)
				to.SetFunction(ctx, toFunction)
			}
		}
	}
	if !from.Table.IsNull() && !from.Table.IsUnknown() {
		if toTable, ok := to.GetTable(ctx); ok {
			if fromTable, ok := from.GetTable(ctx); ok {
				// Recursively sync the fields of Table
				toTable.SyncFieldsDuringCreateOrUpdate(ctx, fromTable)
				to.SetTable(ctx, toTable)
			}
		}
	}
}

func (to *DeltaSharingDependency_SdkV2) SyncFieldsDuringRead(ctx context.Context, from DeltaSharingDependency_SdkV2) {
	if !from.Function.IsNull() && !from.Function.IsUnknown() {
		if toFunction, ok := to.GetFunction(ctx); ok {
			if fromFunction, ok := from.GetFunction(ctx); ok {
				toFunction.SyncFieldsDuringRead(ctx, fromFunction)
				to.SetFunction(ctx, toFunction)
			}
		}
	}
	if !from.Table.IsNull() && !from.Table.IsUnknown() {
		if toTable, ok := to.GetTable(ctx); ok {
			if fromTable, ok := from.GetTable(ctx); ok {
				toTable.SyncFieldsDuringRead(ctx, fromTable)
				to.SetTable(ctx, toTable)
			}
		}
	}
}

func (m DeltaSharingDependency_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["function"] = attrs["function"].SetOptional()
	attrs["function"] = attrs["function"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["table"] = attrs["table"].SetOptional()
	attrs["table"] = attrs["table"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in DeltaSharingDependency.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m DeltaSharingDependency_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"function": reflect.TypeFor[DeltaSharingFunctionDependency_SdkV2](),
		"table":    reflect.TypeFor[DeltaSharingTableDependency_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, DeltaSharingDependency_SdkV2
// only implements ToObjectValue() and Type().
func (m DeltaSharingDependency_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"function": m.Function,
			"table":    m.Table,
		})
}

// Type implements basetypes.ObjectValuable.
func (m DeltaSharingDependency_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"function": basetypes.ListType{
				ElemType: DeltaSharingFunctionDependency_SdkV2{}.Type(ctx),
			},
			"table": basetypes.ListType{
				ElemType: DeltaSharingTableDependency_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetFunction returns the value of the Function field in DeltaSharingDependency_SdkV2 as
// a DeltaSharingFunctionDependency_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *DeltaSharingDependency_SdkV2) GetFunction(ctx context.Context) (DeltaSharingFunctionDependency_SdkV2, bool) {
	var e DeltaSharingFunctionDependency_SdkV2
	if m.Function.IsNull() || m.Function.IsUnknown() {
		return e, false
	}
	var v []DeltaSharingFunctionDependency_SdkV2
	d := m.Function.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetFunction sets the value of the Function field in DeltaSharingDependency_SdkV2.
func (m *DeltaSharingDependency_SdkV2) SetFunction(ctx context.Context, v DeltaSharingFunctionDependency_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["function"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Function = types.ListValueMust(t, vs)
}

// GetTable returns the value of the Table field in DeltaSharingDependency_SdkV2 as
// a DeltaSharingTableDependency_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *DeltaSharingDependency_SdkV2) GetTable(ctx context.Context) (DeltaSharingTableDependency_SdkV2, bool) {
	var e DeltaSharingTableDependency_SdkV2
	if m.Table.IsNull() || m.Table.IsUnknown() {
		return e, false
	}
	var v []DeltaSharingTableDependency_SdkV2
	d := m.Table.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetTable sets the value of the Table field in DeltaSharingDependency_SdkV2.
func (m *DeltaSharingDependency_SdkV2) SetTable(ctx context.Context, v DeltaSharingTableDependency_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["table"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Table = types.ListValueMust(t, vs)
}

// Represents a list of dependencies.
type DeltaSharingDependencyList_SdkV2 struct {
	// An array of Dependency.
	Dependencies types.List `tfsdk:"dependencies"`
}

func (to *DeltaSharingDependencyList_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from DeltaSharingDependencyList_SdkV2) {
	if !from.Dependencies.IsNull() && !from.Dependencies.IsUnknown() && to.Dependencies.IsNull() && len(from.Dependencies.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Dependencies, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Dependencies = from.Dependencies
	}
	if !from.Dependencies.IsNull() && !from.Dependencies.IsUnknown() {
		if toDependencies, ok := to.GetDependencies(ctx); ok {
			if fromDependencies, ok := from.GetDependencies(ctx); ok {
				// Recursively sync the fields of each Dependencies element by position.
				for i := range toDependencies {
					if i < len(fromDependencies) {
						toDependencies[i].SyncFieldsDuringCreateOrUpdate(ctx, fromDependencies[i])
					}
				}
				to.SetDependencies(ctx, toDependencies)
			}
		}
	}
}

func (to *DeltaSharingDependencyList_SdkV2) SyncFieldsDuringRead(ctx context.Context, from DeltaSharingDependencyList_SdkV2) {
	if !from.Dependencies.IsNull() && !from.Dependencies.IsUnknown() && to.Dependencies.IsNull() && len(from.Dependencies.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Dependencies, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Dependencies = from.Dependencies
	}
	if !from.Dependencies.IsNull() && !from.Dependencies.IsUnknown() {
		if toDependencies, ok := to.GetDependencies(ctx); ok {
			if fromDependencies, ok := from.GetDependencies(ctx); ok {
				for i := range toDependencies {
					if i < len(fromDependencies) {
						toDependencies[i].SyncFieldsDuringRead(ctx, fromDependencies[i])
					}
				}
				to.SetDependencies(ctx, toDependencies)
			}
		}
	}
}

func (m DeltaSharingDependencyList_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["dependencies"] = attrs["dependencies"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in DeltaSharingDependencyList.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m DeltaSharingDependencyList_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"dependencies": reflect.TypeFor[DeltaSharingDependency_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, DeltaSharingDependencyList_SdkV2
// only implements ToObjectValue() and Type().
func (m DeltaSharingDependencyList_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"dependencies": m.Dependencies,
		})
}

// Type implements basetypes.ObjectValuable.
func (m DeltaSharingDependencyList_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"dependencies": basetypes.ListType{
				ElemType: DeltaSharingDependency_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetDependencies returns the value of the Dependencies field in DeltaSharingDependencyList_SdkV2 as
// a slice of DeltaSharingDependency_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *DeltaSharingDependencyList_SdkV2) GetDependencies(ctx context.Context) ([]DeltaSharingDependency_SdkV2, bool) {
	if m.Dependencies.IsNull() || m.Dependencies.IsUnknown() {
		return nil, false
	}
	var v []DeltaSharingDependency_SdkV2
	d := m.Dependencies.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetDependencies sets the value of the Dependencies field in DeltaSharingDependencyList_SdkV2.
func (m *DeltaSharingDependencyList_SdkV2) SetDependencies(ctx context.Context, v []DeltaSharingDependency_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["dependencies"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Dependencies = types.ListValueMust(t, vs)
}

type DeltaSharingFunction_SdkV2 struct {
	// The aliass of registered model.
	Aliases types.List `tfsdk:"aliases"`
	// The comment of the function.
	Comment types.String `tfsdk:"comment"`
	// The data type of the function.
	DataType types.String `tfsdk:"data_type"`
	// The dependency list of the function.
	DependencyList types.List `tfsdk:"dependency_list"`
	// The full data type of the function.
	FullDataType types.String `tfsdk:"full_data_type"`
	// The id of the function.
	Id types.String `tfsdk:"id"`
	// The function parameter information.
	InputParams types.List `tfsdk:"input_params"`
	// The name of the function.
	Name types.String `tfsdk:"name"`
	// The properties of the function.
	Properties types.String `tfsdk:"properties"`
	// The routine definition of the function.
	RoutineDefinition types.String `tfsdk:"routine_definition"`
	// The name of the schema that the function belongs to.
	Schema types.String `tfsdk:"schema"`
	// The securable kind of the function.
	SecurableKind types.String `tfsdk:"securable_kind"`
	// The name of the share that the function belongs to.
	Share types.String `tfsdk:"share"`
	// The id of the share that the function belongs to.
	ShareId types.String `tfsdk:"share_id"`
	// The storage location of the function.
	StorageLocation types.String `tfsdk:"storage_location"`
	// The tags of the function.
	Tags types.List `tfsdk:"tags"`
}

func (to *DeltaSharingFunction_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from DeltaSharingFunction_SdkV2) {
	if !from.Aliases.IsNull() && !from.Aliases.IsUnknown() && to.Aliases.IsNull() && len(from.Aliases.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Aliases, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Aliases = from.Aliases
	}
	if !from.Aliases.IsNull() && !from.Aliases.IsUnknown() {
		if toAliases, ok := to.GetAliases(ctx); ok {
			if fromAliases, ok := from.GetAliases(ctx); ok {
				// Recursively sync the fields of each Aliases element by position.
				for i := range toAliases {
					if i < len(fromAliases) {
						toAliases[i].SyncFieldsDuringCreateOrUpdate(ctx, fromAliases[i])
					}
				}
				to.SetAliases(ctx, toAliases)
			}
		}
	}
	if !from.DependencyList.IsNull() && !from.DependencyList.IsUnknown() {
		if toDependencyList, ok := to.GetDependencyList(ctx); ok {
			if fromDependencyList, ok := from.GetDependencyList(ctx); ok {
				// Recursively sync the fields of DependencyList
				toDependencyList.SyncFieldsDuringCreateOrUpdate(ctx, fromDependencyList)
				to.SetDependencyList(ctx, toDependencyList)
			}
		}
	}
	if !from.InputParams.IsNull() && !from.InputParams.IsUnknown() {
		if toInputParams, ok := to.GetInputParams(ctx); ok {
			if fromInputParams, ok := from.GetInputParams(ctx); ok {
				// Recursively sync the fields of InputParams
				toInputParams.SyncFieldsDuringCreateOrUpdate(ctx, fromInputParams)
				to.SetInputParams(ctx, toInputParams)
			}
		}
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
}

func (to *DeltaSharingFunction_SdkV2) SyncFieldsDuringRead(ctx context.Context, from DeltaSharingFunction_SdkV2) {
	if !from.Aliases.IsNull() && !from.Aliases.IsUnknown() && to.Aliases.IsNull() && len(from.Aliases.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Aliases, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Aliases = from.Aliases
	}
	if !from.Aliases.IsNull() && !from.Aliases.IsUnknown() {
		if toAliases, ok := to.GetAliases(ctx); ok {
			if fromAliases, ok := from.GetAliases(ctx); ok {
				for i := range toAliases {
					if i < len(fromAliases) {
						toAliases[i].SyncFieldsDuringRead(ctx, fromAliases[i])
					}
				}
				to.SetAliases(ctx, toAliases)
			}
		}
	}
	if !from.DependencyList.IsNull() && !from.DependencyList.IsUnknown() {
		if toDependencyList, ok := to.GetDependencyList(ctx); ok {
			if fromDependencyList, ok := from.GetDependencyList(ctx); ok {
				toDependencyList.SyncFieldsDuringRead(ctx, fromDependencyList)
				to.SetDependencyList(ctx, toDependencyList)
			}
		}
	}
	if !from.InputParams.IsNull() && !from.InputParams.IsUnknown() {
		if toInputParams, ok := to.GetInputParams(ctx); ok {
			if fromInputParams, ok := from.GetInputParams(ctx); ok {
				toInputParams.SyncFieldsDuringRead(ctx, fromInputParams)
				to.SetInputParams(ctx, toInputParams)
			}
		}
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
}

func (m DeltaSharingFunction_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["aliases"] = attrs["aliases"].SetOptional()
	attrs["comment"] = attrs["comment"].SetOptional()
	attrs["data_type"] = attrs["data_type"].SetOptional()
	attrs["dependency_list"] = attrs["dependency_list"].SetOptional()
	attrs["dependency_list"] = attrs["dependency_list"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["full_data_type"] = attrs["full_data_type"].SetOptional()
	attrs["id"] = attrs["id"].SetOptional()
	attrs["input_params"] = attrs["input_params"].SetOptional()
	attrs["input_params"] = attrs["input_params"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["name"] = attrs["name"].SetOptional()
	attrs["properties"] = attrs["properties"].SetOptional()
	attrs["routine_definition"] = attrs["routine_definition"].SetOptional()
	attrs["schema"] = attrs["schema"].SetOptional()
	attrs["securable_kind"] = attrs["securable_kind"].SetOptional()
	attrs["share"] = attrs["share"].SetOptional()
	attrs["share_id"] = attrs["share_id"].SetOptional()
	attrs["storage_location"] = attrs["storage_location"].SetOptional()
	attrs["tags"] = attrs["tags"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in DeltaSharingFunction.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m DeltaSharingFunction_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"aliases":         reflect.TypeFor[RegisteredModelAlias_SdkV2](),
		"dependency_list": reflect.TypeFor[DeltaSharingDependencyList_SdkV2](),
		"input_params":    reflect.TypeFor[FunctionParameterInfos_SdkV2](),
		"tags":            reflect.TypeFor[catalog_tf.TagKeyValue_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, DeltaSharingFunction_SdkV2
// only implements ToObjectValue() and Type().
func (m DeltaSharingFunction_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"aliases":            m.Aliases,
			"comment":            m.Comment,
			"data_type":          m.DataType,
			"dependency_list":    m.DependencyList,
			"full_data_type":     m.FullDataType,
			"id":                 m.Id,
			"input_params":       m.InputParams,
			"name":               m.Name,
			"properties":         m.Properties,
			"routine_definition": m.RoutineDefinition,
			"schema":             m.Schema,
			"securable_kind":     m.SecurableKind,
			"share":              m.Share,
			"share_id":           m.ShareId,
			"storage_location":   m.StorageLocation,
			"tags":               m.Tags,
		})
}

// Type implements basetypes.ObjectValuable.
func (m DeltaSharingFunction_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"aliases": basetypes.ListType{
				ElemType: RegisteredModelAlias_SdkV2{}.Type(ctx),
			},
			"comment":   types.StringType,
			"data_type": types.StringType,
			"dependency_list": basetypes.ListType{
				ElemType: DeltaSharingDependencyList_SdkV2{}.Type(ctx),
			},
			"full_data_type": types.StringType,
			"id":             types.StringType,
			"input_params": basetypes.ListType{
				ElemType: FunctionParameterInfos_SdkV2{}.Type(ctx),
			},
			"name":               types.StringType,
			"properties":         types.StringType,
			"routine_definition": types.StringType,
			"schema":             types.StringType,
			"securable_kind":     types.StringType,
			"share":              types.StringType,
			"share_id":           types.StringType,
			"storage_location":   types.StringType,
			"tags": basetypes.ListType{
				ElemType: catalog_tf.TagKeyValue_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetAliases returns the value of the Aliases field in DeltaSharingFunction_SdkV2 as
// a slice of RegisteredModelAlias_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *DeltaSharingFunction_SdkV2) GetAliases(ctx context.Context) ([]RegisteredModelAlias_SdkV2, bool) {
	if m.Aliases.IsNull() || m.Aliases.IsUnknown() {
		return nil, false
	}
	var v []RegisteredModelAlias_SdkV2
	d := m.Aliases.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetAliases sets the value of the Aliases field in DeltaSharingFunction_SdkV2.
func (m *DeltaSharingFunction_SdkV2) SetAliases(ctx context.Context, v []RegisteredModelAlias_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["aliases"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Aliases = types.ListValueMust(t, vs)
}

// GetDependencyList returns the value of the DependencyList field in DeltaSharingFunction_SdkV2 as
// a DeltaSharingDependencyList_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *DeltaSharingFunction_SdkV2) GetDependencyList(ctx context.Context) (DeltaSharingDependencyList_SdkV2, bool) {
	var e DeltaSharingDependencyList_SdkV2
	if m.DependencyList.IsNull() || m.DependencyList.IsUnknown() {
		return e, false
	}
	var v []DeltaSharingDependencyList_SdkV2
	d := m.DependencyList.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetDependencyList sets the value of the DependencyList field in DeltaSharingFunction_SdkV2.
func (m *DeltaSharingFunction_SdkV2) SetDependencyList(ctx context.Context, v DeltaSharingDependencyList_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["dependency_list"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.DependencyList = types.ListValueMust(t, vs)
}

// GetInputParams returns the value of the InputParams field in DeltaSharingFunction_SdkV2 as
// a FunctionParameterInfos_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *DeltaSharingFunction_SdkV2) GetInputParams(ctx context.Context) (FunctionParameterInfos_SdkV2, bool) {
	var e FunctionParameterInfos_SdkV2
	if m.InputParams.IsNull() || m.InputParams.IsUnknown() {
		return e, false
	}
	var v []FunctionParameterInfos_SdkV2
	d := m.InputParams.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetInputParams sets the value of the InputParams field in DeltaSharingFunction_SdkV2.
func (m *DeltaSharingFunction_SdkV2) SetInputParams(ctx context.Context, v FunctionParameterInfos_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["input_params"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.InputParams = types.ListValueMust(t, vs)
}

// GetTags returns the value of the Tags field in DeltaSharingFunction_SdkV2 as
// a slice of catalog_tf.TagKeyValue_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *DeltaSharingFunction_SdkV2) GetTags(ctx context.Context) ([]catalog_tf.TagKeyValue_SdkV2, bool) {
	if m.Tags.IsNull() || m.Tags.IsUnknown() {
		return nil, false
	}
	var v []catalog_tf.TagKeyValue_SdkV2
	d := m.Tags.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetTags sets the value of the Tags field in DeltaSharingFunction_SdkV2.
func (m *DeltaSharingFunction_SdkV2) SetTags(ctx context.Context, v []catalog_tf.TagKeyValue_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["tags"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Tags = types.ListValueMust(t, vs)
}

// A Function in UC as a dependency.
type DeltaSharingFunctionDependency_SdkV2 struct {
	FunctionName types.String `tfsdk:"function_name"`

	SchemaName types.String `tfsdk:"schema_name"`
}

func (to *DeltaSharingFunctionDependency_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from DeltaSharingFunctionDependency_SdkV2) {
}

func (to *DeltaSharingFunctionDependency_SdkV2) SyncFieldsDuringRead(ctx context.Context, from DeltaSharingFunctionDependency_SdkV2) {
}

func (m DeltaSharingFunctionDependency_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["function_name"] = attrs["function_name"].SetOptional()
	attrs["schema_name"] = attrs["schema_name"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in DeltaSharingFunctionDependency.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m DeltaSharingFunctionDependency_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, DeltaSharingFunctionDependency_SdkV2
// only implements ToObjectValue() and Type().
func (m DeltaSharingFunctionDependency_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"function_name": m.FunctionName,
			"schema_name":   m.SchemaName,
		})
}

// Type implements basetypes.ObjectValuable.
func (m DeltaSharingFunctionDependency_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"function_name": types.StringType,
			"schema_name":   types.StringType,
		},
	}
}

// A Table in UC as a dependency.
type DeltaSharingTableDependency_SdkV2 struct {
	SchemaName types.String `tfsdk:"schema_name"`

	TableName types.String `tfsdk:"table_name"`
}

func (to *DeltaSharingTableDependency_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from DeltaSharingTableDependency_SdkV2) {
}

func (to *DeltaSharingTableDependency_SdkV2) SyncFieldsDuringRead(ctx context.Context, from DeltaSharingTableDependency_SdkV2) {
}

func (m DeltaSharingTableDependency_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["schema_name"] = attrs["schema_name"].SetOptional()
	attrs["table_name"] = attrs["table_name"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in DeltaSharingTableDependency.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m DeltaSharingTableDependency_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, DeltaSharingTableDependency_SdkV2
// only implements ToObjectValue() and Type().
func (m DeltaSharingTableDependency_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"schema_name": m.SchemaName,
			"table_name":  m.TableName,
		})
}

// Type implements basetypes.ObjectValuable.
func (m DeltaSharingTableDependency_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"schema_name": types.StringType,
			"table_name":  types.StringType,
		},
	}
}

type FederationPolicy_SdkV2 struct {
	// Description of the policy. This is a user-provided description.
	Comment types.String `tfsdk:"comment"`
	// System-generated timestamp indicating when the policy was created.
	CreateTime types.String `tfsdk:"create_time"`
	// Unique, immutable system-generated identifier for the federation policy.
	Id types.String `tfsdk:"id"`
	// Name of the federation policy. A recipient can have multiple policies
	// with different names. The name must contain only lowercase alphanumeric
	// characters, numbers, and hyphens.
	Name types.String `tfsdk:"name"`
	// Specifies the policy to use for validating OIDC claims in the federated
	// tokens.
	OidcPolicy types.List `tfsdk:"oidc_policy"`
	// System-generated timestamp indicating when the policy was last updated.
	UpdateTime types.String `tfsdk:"update_time"`
}

func (to *FederationPolicy_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from FederationPolicy_SdkV2) {
	if !from.OidcPolicy.IsNull() && !from.OidcPolicy.IsUnknown() {
		if toOidcPolicy, ok := to.GetOidcPolicy(ctx); ok {
			if fromOidcPolicy, ok := from.GetOidcPolicy(ctx); ok {
				// Recursively sync the fields of OidcPolicy
				toOidcPolicy.SyncFieldsDuringCreateOrUpdate(ctx, fromOidcPolicy)
				to.SetOidcPolicy(ctx, toOidcPolicy)
			}
		}
	}
}

func (to *FederationPolicy_SdkV2) SyncFieldsDuringRead(ctx context.Context, from FederationPolicy_SdkV2) {
	if !from.OidcPolicy.IsNull() && !from.OidcPolicy.IsUnknown() {
		if toOidcPolicy, ok := to.GetOidcPolicy(ctx); ok {
			if fromOidcPolicy, ok := from.GetOidcPolicy(ctx); ok {
				toOidcPolicy.SyncFieldsDuringRead(ctx, fromOidcPolicy)
				to.SetOidcPolicy(ctx, toOidcPolicy)
			}
		}
	}
}

func (m FederationPolicy_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["comment"] = attrs["comment"].SetOptional()
	attrs["create_time"] = attrs["create_time"].SetComputed()
	attrs["create_time"] = attrs["create_time"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.UseStateForUnknown()).(tfschema.AttributeBuilder)
	attrs["id"] = attrs["id"].SetComputed()
	attrs["id"] = attrs["id"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.UseStateForUnknown()).(tfschema.AttributeBuilder)
	attrs["name"] = attrs["name"].SetOptional()
	attrs["oidc_policy"] = attrs["oidc_policy"].SetOptional()
	attrs["oidc_policy"] = attrs["oidc_policy"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["update_time"] = attrs["update_time"].SetComputed()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in FederationPolicy.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m FederationPolicy_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"oidc_policy": reflect.TypeFor[OidcFederationPolicy_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, FederationPolicy_SdkV2
// only implements ToObjectValue() and Type().
func (m FederationPolicy_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"comment":     m.Comment,
			"create_time": m.CreateTime,
			"id":          m.Id,
			"name":        m.Name,
			"oidc_policy": m.OidcPolicy,
			"update_time": m.UpdateTime,
		})
}

// Type implements basetypes.ObjectValuable.
func (m FederationPolicy_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"comment":     types.StringType,
			"create_time": types.StringType,
			"id":          types.StringType,
			"name":        types.StringType,
			"oidc_policy": basetypes.ListType{
				ElemType: OidcFederationPolicy_SdkV2{}.Type(ctx),
			},
			"update_time": types.StringType,
		},
	}
}

// GetOidcPolicy returns the value of the OidcPolicy field in FederationPolicy_SdkV2 as
// a OidcFederationPolicy_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *FederationPolicy_SdkV2) GetOidcPolicy(ctx context.Context) (OidcFederationPolicy_SdkV2, bool) {
	var e OidcFederationPolicy_SdkV2
	if m.OidcPolicy.IsNull() || m.OidcPolicy.IsUnknown() {
		return e, false
	}
	var v []OidcFederationPolicy_SdkV2
	d := m.OidcPolicy.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetOidcPolicy sets the value of the OidcPolicy field in FederationPolicy_SdkV2.
func (m *FederationPolicy_SdkV2) SetOidcPolicy(ctx context.Context, v OidcFederationPolicy_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["oidc_policy"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.OidcPolicy = types.ListValueMust(t, vs)
}

// Represents a parameter of a function. The same message is used for both input
// and output columns.
type FunctionParameterInfo_SdkV2 struct {
	// The comment of the parameter.
	Comment types.String `tfsdk:"comment"`
	// The name of the parameter.
	Name types.String `tfsdk:"name"`
	// The default value of the parameter.
	ParameterDefault types.String `tfsdk:"parameter_default"`
	// The mode of the function parameter.
	ParameterMode types.String `tfsdk:"parameter_mode"`
	// The type of the function parameter.
	ParameterType types.String `tfsdk:"parameter_type"`
	// The position of the parameter.
	Position types.Int64 `tfsdk:"position"`
	// The interval type of the parameter type.
	TypeIntervalType types.String `tfsdk:"type_interval_type"`
	// The type of the parameter in JSON format.
	TypeJson types.String `tfsdk:"type_json"`
	// The type of the parameter in Enum format.
	TypeName types.String `tfsdk:"type_name"`
	// The precision of the parameter type.
	TypePrecision types.Int64 `tfsdk:"type_precision"`
	// The scale of the parameter type.
	TypeScale types.Int64 `tfsdk:"type_scale"`
	// The type of the parameter in text format.
	TypeText types.String `tfsdk:"type_text"`
}

func (to *FunctionParameterInfo_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from FunctionParameterInfo_SdkV2) {
}

func (to *FunctionParameterInfo_SdkV2) SyncFieldsDuringRead(ctx context.Context, from FunctionParameterInfo_SdkV2) {
}

func (m FunctionParameterInfo_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["comment"] = attrs["comment"].SetOptional()
	attrs["name"] = attrs["name"].SetOptional()
	attrs["parameter_default"] = attrs["parameter_default"].SetOptional()
	attrs["parameter_mode"] = attrs["parameter_mode"].SetOptional()
	attrs["parameter_type"] = attrs["parameter_type"].SetOptional()
	attrs["position"] = attrs["position"].SetOptional()
	attrs["type_interval_type"] = attrs["type_interval_type"].SetOptional()
	attrs["type_json"] = attrs["type_json"].SetOptional()
	attrs["type_name"] = attrs["type_name"].SetOptional()
	attrs["type_precision"] = attrs["type_precision"].SetOptional()
	attrs["type_scale"] = attrs["type_scale"].SetOptional()
	attrs["type_text"] = attrs["type_text"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in FunctionParameterInfo.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m FunctionParameterInfo_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, FunctionParameterInfo_SdkV2
// only implements ToObjectValue() and Type().
func (m FunctionParameterInfo_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"comment":            m.Comment,
			"name":               m.Name,
			"parameter_default":  m.ParameterDefault,
			"parameter_mode":     m.ParameterMode,
			"parameter_type":     m.ParameterType,
			"position":           m.Position,
			"type_interval_type": m.TypeIntervalType,
			"type_json":          m.TypeJson,
			"type_name":          m.TypeName,
			"type_precision":     m.TypePrecision,
			"type_scale":         m.TypeScale,
			"type_text":          m.TypeText,
		})
}

// Type implements basetypes.ObjectValuable.
func (m FunctionParameterInfo_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"comment":            types.StringType,
			"name":               types.StringType,
			"parameter_default":  types.StringType,
			"parameter_mode":     types.StringType,
			"parameter_type":     types.StringType,
			"position":           types.Int64Type,
			"type_interval_type": types.StringType,
			"type_json":          types.StringType,
			"type_name":          types.StringType,
			"type_precision":     types.Int64Type,
			"type_scale":         types.Int64Type,
			"type_text":          types.StringType,
		},
	}
}

type FunctionParameterInfos_SdkV2 struct {
	// The list of parameters of the function.
	Parameters types.List `tfsdk:"parameters"`
}

func (to *FunctionParameterInfos_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from FunctionParameterInfos_SdkV2) {
	if !from.Parameters.IsNull() && !from.Parameters.IsUnknown() && to.Parameters.IsNull() && len(from.Parameters.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Parameters, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Parameters = from.Parameters
	}
	if !from.Parameters.IsNull() && !from.Parameters.IsUnknown() {
		if toParameters, ok := to.GetParameters(ctx); ok {
			if fromParameters, ok := from.GetParameters(ctx); ok {
				// Recursively sync the fields of each Parameters element by position.
				for i := range toParameters {
					if i < len(fromParameters) {
						toParameters[i].SyncFieldsDuringCreateOrUpdate(ctx, fromParameters[i])
					}
				}
				to.SetParameters(ctx, toParameters)
			}
		}
	}
}

func (to *FunctionParameterInfos_SdkV2) SyncFieldsDuringRead(ctx context.Context, from FunctionParameterInfos_SdkV2) {
	if !from.Parameters.IsNull() && !from.Parameters.IsUnknown() && to.Parameters.IsNull() && len(from.Parameters.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Parameters, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Parameters = from.Parameters
	}
	if !from.Parameters.IsNull() && !from.Parameters.IsUnknown() {
		if toParameters, ok := to.GetParameters(ctx); ok {
			if fromParameters, ok := from.GetParameters(ctx); ok {
				for i := range toParameters {
					if i < len(fromParameters) {
						toParameters[i].SyncFieldsDuringRead(ctx, fromParameters[i])
					}
				}
				to.SetParameters(ctx, toParameters)
			}
		}
	}
}

func (m FunctionParameterInfos_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["parameters"] = attrs["parameters"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in FunctionParameterInfos.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m FunctionParameterInfos_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"parameters": reflect.TypeFor[FunctionParameterInfo_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, FunctionParameterInfos_SdkV2
// only implements ToObjectValue() and Type().
func (m FunctionParameterInfos_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"parameters": m.Parameters,
		})
}

// Type implements basetypes.ObjectValuable.
func (m FunctionParameterInfos_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"parameters": basetypes.ListType{
				ElemType: FunctionParameterInfo_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetParameters returns the value of the Parameters field in FunctionParameterInfos_SdkV2 as
// a slice of FunctionParameterInfo_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *FunctionParameterInfos_SdkV2) GetParameters(ctx context.Context) ([]FunctionParameterInfo_SdkV2, bool) {
	if m.Parameters.IsNull() || m.Parameters.IsUnknown() {
		return nil, false
	}
	var v []FunctionParameterInfo_SdkV2
	d := m.Parameters.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetParameters sets the value of the Parameters field in FunctionParameterInfos_SdkV2.
func (m *FunctionParameterInfos_SdkV2) SetParameters(ctx context.Context, v []FunctionParameterInfo_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["parameters"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Parameters = types.ListValueMust(t, vs)
}

type GetActivationUrlInfoRequest_SdkV2 struct {
	// The one time activation url. It also accepts activation token.
	ActivationUrl types.String `tfsdk:"-"`
}

func (to *GetActivationUrlInfoRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from GetActivationUrlInfoRequest_SdkV2) {
}

func (to *GetActivationUrlInfoRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from GetActivationUrlInfoRequest_SdkV2) {
}

func (m GetActivationUrlInfoRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["activation_url"] = attrs["activation_url"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in GetActivationUrlInfoRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m GetActivationUrlInfoRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, GetActivationUrlInfoRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m GetActivationUrlInfoRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"activation_url": m.ActivationUrl,
		})
}

// Type implements basetypes.ObjectValuable.
func (m GetActivationUrlInfoRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"activation_url": types.StringType,
		},
	}
}

type GetActivationUrlInfoResponse_SdkV2 struct {
}

func (to *GetActivationUrlInfoResponse_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from GetActivationUrlInfoResponse_SdkV2) {
}

func (to *GetActivationUrlInfoResponse_SdkV2) SyncFieldsDuringRead(ctx context.Context, from GetActivationUrlInfoResponse_SdkV2) {
}

func (m GetActivationUrlInfoResponse_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in GetActivationUrlInfoResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m GetActivationUrlInfoResponse_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, GetActivationUrlInfoResponse_SdkV2
// only implements ToObjectValue() and Type().
func (m GetActivationUrlInfoResponse_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{})
}

// Type implements basetypes.ObjectValuable.
func (m GetActivationUrlInfoResponse_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{},
	}
}

type GetFederationPolicyRequest_SdkV2 struct {
	// Name of the policy. This is the name of the policy to be retrieved.
	Name types.String `tfsdk:"-"`
	// Name of the recipient. This is the name of the recipient for which the
	// policy is being retrieved.
	RecipientName types.String `tfsdk:"-"`
}

func (to *GetFederationPolicyRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from GetFederationPolicyRequest_SdkV2) {
}

func (to *GetFederationPolicyRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from GetFederationPolicyRequest_SdkV2) {
}

func (m GetFederationPolicyRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["recipient_name"] = attrs["recipient_name"].SetRequired()
	attrs["name"] = attrs["name"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in GetFederationPolicyRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m GetFederationPolicyRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, GetFederationPolicyRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m GetFederationPolicyRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"name":           m.Name,
			"recipient_name": m.RecipientName,
		})
}

// Type implements basetypes.ObjectValuable.
func (m GetFederationPolicyRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"name":           types.StringType,
			"recipient_name": types.StringType,
		},
	}
}

type GetProviderRequest_SdkV2 struct {
	// Name of the provider.
	Name types.String `tfsdk:"-"`
}

func (to *GetProviderRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from GetProviderRequest_SdkV2) {
}

func (to *GetProviderRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from GetProviderRequest_SdkV2) {
}

func (m GetProviderRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["name"] = attrs["name"].SetRequired()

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
			"name": m.Name,
		})
}

// Type implements basetypes.ObjectValuable.
func (m GetProviderRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"name": types.StringType,
		},
	}
}

type GetRecipientRequest_SdkV2 struct {
	// Name of the recipient.
	Name types.String `tfsdk:"-"`
}

func (to *GetRecipientRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from GetRecipientRequest_SdkV2) {
}

func (to *GetRecipientRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from GetRecipientRequest_SdkV2) {
}

func (m GetRecipientRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["name"] = attrs["name"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in GetRecipientRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m GetRecipientRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, GetRecipientRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m GetRecipientRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"name": m.Name,
		})
}

// Type implements basetypes.ObjectValuable.
func (m GetRecipientRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"name": types.StringType,
		},
	}
}

type GetRecipientSharePermissionsResponse_SdkV2 struct {
	// Opaque token to retrieve the next page of results. Absent if there are no
	// more pages. __page_token__ should be set to this value for the next
	// request (for the next page of results).
	NextPageToken types.String `tfsdk:"next_page_token"`
	// An array of data share permissions for a recipient.
	PermissionsOut types.List `tfsdk:"permissions_out"`
}

func (to *GetRecipientSharePermissionsResponse_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from GetRecipientSharePermissionsResponse_SdkV2) {
	if !from.PermissionsOut.IsNull() && !from.PermissionsOut.IsUnknown() && to.PermissionsOut.IsNull() && len(from.PermissionsOut.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for PermissionsOut, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.PermissionsOut = from.PermissionsOut
	}
	if !from.PermissionsOut.IsNull() && !from.PermissionsOut.IsUnknown() {
		if toPermissionsOut, ok := to.GetPermissionsOut(ctx); ok {
			if fromPermissionsOut, ok := from.GetPermissionsOut(ctx); ok {
				// Recursively sync the fields of each PermissionsOut element by position.
				for i := range toPermissionsOut {
					if i < len(fromPermissionsOut) {
						toPermissionsOut[i].SyncFieldsDuringCreateOrUpdate(ctx, fromPermissionsOut[i])
					}
				}
				to.SetPermissionsOut(ctx, toPermissionsOut)
			}
		}
	}
}

func (to *GetRecipientSharePermissionsResponse_SdkV2) SyncFieldsDuringRead(ctx context.Context, from GetRecipientSharePermissionsResponse_SdkV2) {
	if !from.PermissionsOut.IsNull() && !from.PermissionsOut.IsUnknown() && to.PermissionsOut.IsNull() && len(from.PermissionsOut.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for PermissionsOut, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.PermissionsOut = from.PermissionsOut
	}
	if !from.PermissionsOut.IsNull() && !from.PermissionsOut.IsUnknown() {
		if toPermissionsOut, ok := to.GetPermissionsOut(ctx); ok {
			if fromPermissionsOut, ok := from.GetPermissionsOut(ctx); ok {
				for i := range toPermissionsOut {
					if i < len(fromPermissionsOut) {
						toPermissionsOut[i].SyncFieldsDuringRead(ctx, fromPermissionsOut[i])
					}
				}
				to.SetPermissionsOut(ctx, toPermissionsOut)
			}
		}
	}
}

func (m GetRecipientSharePermissionsResponse_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["next_page_token"] = attrs["next_page_token"].SetOptional()
	attrs["permissions_out"] = attrs["permissions_out"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in GetRecipientSharePermissionsResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m GetRecipientSharePermissionsResponse_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"permissions_out": reflect.TypeFor[ShareToPrivilegeAssignment_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, GetRecipientSharePermissionsResponse_SdkV2
// only implements ToObjectValue() and Type().
func (m GetRecipientSharePermissionsResponse_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"next_page_token": m.NextPageToken,
			"permissions_out": m.PermissionsOut,
		})
}

// Type implements basetypes.ObjectValuable.
func (m GetRecipientSharePermissionsResponse_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"next_page_token": types.StringType,
			"permissions_out": basetypes.ListType{
				ElemType: ShareToPrivilegeAssignment_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetPermissionsOut returns the value of the PermissionsOut field in GetRecipientSharePermissionsResponse_SdkV2 as
// a slice of ShareToPrivilegeAssignment_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *GetRecipientSharePermissionsResponse_SdkV2) GetPermissionsOut(ctx context.Context) ([]ShareToPrivilegeAssignment_SdkV2, bool) {
	if m.PermissionsOut.IsNull() || m.PermissionsOut.IsUnknown() {
		return nil, false
	}
	var v []ShareToPrivilegeAssignment_SdkV2
	d := m.PermissionsOut.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetPermissionsOut sets the value of the PermissionsOut field in GetRecipientSharePermissionsResponse_SdkV2.
func (m *GetRecipientSharePermissionsResponse_SdkV2) SetPermissionsOut(ctx context.Context, v []ShareToPrivilegeAssignment_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["permissions_out"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.PermissionsOut = types.ListValueMust(t, vs)
}

type GetSharePermissionsResponse_SdkV2 struct {
	// Opaque token to retrieve the next page of results. Absent if there are no
	// more pages. __page_token__ should be set to this value for the next
	// request (for the next page of results).
	NextPageToken types.String `tfsdk:"next_page_token"`
	// The privileges assigned to each principal
	PrivilegeAssignments types.List `tfsdk:"privilege_assignments"`
}

func (to *GetSharePermissionsResponse_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from GetSharePermissionsResponse_SdkV2) {
	if !from.PrivilegeAssignments.IsNull() && !from.PrivilegeAssignments.IsUnknown() && to.PrivilegeAssignments.IsNull() && len(from.PrivilegeAssignments.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for PrivilegeAssignments, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.PrivilegeAssignments = from.PrivilegeAssignments
	}
	if !from.PrivilegeAssignments.IsNull() && !from.PrivilegeAssignments.IsUnknown() {
		if toPrivilegeAssignments, ok := to.GetPrivilegeAssignments(ctx); ok {
			if fromPrivilegeAssignments, ok := from.GetPrivilegeAssignments(ctx); ok {
				// Recursively sync the fields of each PrivilegeAssignments element by position.
				for i := range toPrivilegeAssignments {
					if i < len(fromPrivilegeAssignments) {
						toPrivilegeAssignments[i].SyncFieldsDuringCreateOrUpdate(ctx, fromPrivilegeAssignments[i])
					}
				}
				to.SetPrivilegeAssignments(ctx, toPrivilegeAssignments)
			}
		}
	}
}

func (to *GetSharePermissionsResponse_SdkV2) SyncFieldsDuringRead(ctx context.Context, from GetSharePermissionsResponse_SdkV2) {
	if !from.PrivilegeAssignments.IsNull() && !from.PrivilegeAssignments.IsUnknown() && to.PrivilegeAssignments.IsNull() && len(from.PrivilegeAssignments.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for PrivilegeAssignments, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.PrivilegeAssignments = from.PrivilegeAssignments
	}
	if !from.PrivilegeAssignments.IsNull() && !from.PrivilegeAssignments.IsUnknown() {
		if toPrivilegeAssignments, ok := to.GetPrivilegeAssignments(ctx); ok {
			if fromPrivilegeAssignments, ok := from.GetPrivilegeAssignments(ctx); ok {
				for i := range toPrivilegeAssignments {
					if i < len(fromPrivilegeAssignments) {
						toPrivilegeAssignments[i].SyncFieldsDuringRead(ctx, fromPrivilegeAssignments[i])
					}
				}
				to.SetPrivilegeAssignments(ctx, toPrivilegeAssignments)
			}
		}
	}
}

func (m GetSharePermissionsResponse_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["next_page_token"] = attrs["next_page_token"].SetOptional()
	attrs["privilege_assignments"] = attrs["privilege_assignments"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in GetSharePermissionsResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m GetSharePermissionsResponse_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"privilege_assignments": reflect.TypeFor[PrivilegeAssignment_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, GetSharePermissionsResponse_SdkV2
// only implements ToObjectValue() and Type().
func (m GetSharePermissionsResponse_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"next_page_token":       m.NextPageToken,
			"privilege_assignments": m.PrivilegeAssignments,
		})
}

// Type implements basetypes.ObjectValuable.
func (m GetSharePermissionsResponse_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"next_page_token": types.StringType,
			"privilege_assignments": basetypes.ListType{
				ElemType: PrivilegeAssignment_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetPrivilegeAssignments returns the value of the PrivilegeAssignments field in GetSharePermissionsResponse_SdkV2 as
// a slice of PrivilegeAssignment_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *GetSharePermissionsResponse_SdkV2) GetPrivilegeAssignments(ctx context.Context) ([]PrivilegeAssignment_SdkV2, bool) {
	if m.PrivilegeAssignments.IsNull() || m.PrivilegeAssignments.IsUnknown() {
		return nil, false
	}
	var v []PrivilegeAssignment_SdkV2
	d := m.PrivilegeAssignments.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetPrivilegeAssignments sets the value of the PrivilegeAssignments field in GetSharePermissionsResponse_SdkV2.
func (m *GetSharePermissionsResponse_SdkV2) SetPrivilegeAssignments(ctx context.Context, v []PrivilegeAssignment_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["privilege_assignments"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.PrivilegeAssignments = types.ListValueMust(t, vs)
}

type GetShareRequest_SdkV2 struct {
	// Whether to include the share's data objects in the response. When false
	// or omitted, the response omits `objects`.
	IncludeSharedData types.Bool `tfsdk:"-"`
	// The name of the share.
	Name types.String `tfsdk:"-"`
}

func (to *GetShareRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from GetShareRequest_SdkV2) {
}

func (to *GetShareRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from GetShareRequest_SdkV2) {
}

func (m GetShareRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["name"] = attrs["name"].SetRequired()
	attrs["include_shared_data"] = attrs["include_shared_data"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in GetShareRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m GetShareRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, GetShareRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m GetShareRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"include_shared_data": m.IncludeSharedData,
			"name":                m.Name,
		})
}

// Type implements basetypes.ObjectValuable.
func (m GetShareRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"include_shared_data": types.BoolType,
			"name":                types.StringType,
		},
	}
}

type IpAccessList_SdkV2 struct {
	// Allowed IP Addresses in CIDR notation. Limit of 100.
	AllowedIpAddresses types.List `tfsdk:"allowed_ip_addresses"`
}

func (to *IpAccessList_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from IpAccessList_SdkV2) {
	if !from.AllowedIpAddresses.IsNull() && !from.AllowedIpAddresses.IsUnknown() && to.AllowedIpAddresses.IsNull() && len(from.AllowedIpAddresses.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for AllowedIpAddresses, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.AllowedIpAddresses = from.AllowedIpAddresses
	}
}

func (to *IpAccessList_SdkV2) SyncFieldsDuringRead(ctx context.Context, from IpAccessList_SdkV2) {
	if !from.AllowedIpAddresses.IsNull() && !from.AllowedIpAddresses.IsUnknown() && to.AllowedIpAddresses.IsNull() && len(from.AllowedIpAddresses.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for AllowedIpAddresses, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.AllowedIpAddresses = from.AllowedIpAddresses
	}
}

func (m IpAccessList_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["allowed_ip_addresses"] = attrs["allowed_ip_addresses"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in IpAccessList.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m IpAccessList_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"allowed_ip_addresses": reflect.TypeFor[types.String](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, IpAccessList_SdkV2
// only implements ToObjectValue() and Type().
func (m IpAccessList_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"allowed_ip_addresses": m.AllowedIpAddresses,
		})
}

// Type implements basetypes.ObjectValuable.
func (m IpAccessList_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"allowed_ip_addresses": basetypes.ListType{
				ElemType: types.StringType,
			},
		},
	}
}

// GetAllowedIpAddresses returns the value of the AllowedIpAddresses field in IpAccessList_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *IpAccessList_SdkV2) GetAllowedIpAddresses(ctx context.Context) ([]types.String, bool) {
	if m.AllowedIpAddresses.IsNull() || m.AllowedIpAddresses.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.AllowedIpAddresses.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetAllowedIpAddresses sets the value of the AllowedIpAddresses field in IpAccessList_SdkV2.
func (m *IpAccessList_SdkV2) SetAllowedIpAddresses(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["allowed_ip_addresses"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.AllowedIpAddresses = types.ListValueMust(t, vs)
}

type ListAssetGlobalDistributionStatusesRequest_SdkV2 struct {
	// Cloud of the global distribution region: one of "aws", "azure", or "gcp".
	// Case-insensitive.
	Cloud types.String `tfsdk:"-"`
	// Maximum number of statuses to return, at most 100. If unset or 0, the
	// server uses 100.
	PageSize types.Int64 `tfsdk:"-"`
	// Token from a previous response's next_page_token, used to fetch the next
	// page.
	PageToken types.String `tfsdk:"-"`
	// Cloud region the share is distributed to, for example "us-west-2".
	// Case-insensitive.
	Region types.String `tfsdk:"-"`
	// Name of the share.
	ShareName types.String `tfsdk:"-"`
}

func (to *ListAssetGlobalDistributionStatusesRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListAssetGlobalDistributionStatusesRequest_SdkV2) {
}

func (to *ListAssetGlobalDistributionStatusesRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ListAssetGlobalDistributionStatusesRequest_SdkV2) {
}

func (m ListAssetGlobalDistributionStatusesRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["share_name"] = attrs["share_name"].SetRequired()
	attrs["cloud"] = attrs["cloud"].SetRequired()
	attrs["region"] = attrs["region"].SetRequired()
	attrs["page_size"] = attrs["page_size"].SetOptional()
	attrs["page_token"] = attrs["page_token"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListAssetGlobalDistributionStatusesRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListAssetGlobalDistributionStatusesRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListAssetGlobalDistributionStatusesRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m ListAssetGlobalDistributionStatusesRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"cloud":      m.Cloud,
			"page_size":  m.PageSize,
			"page_token": m.PageToken,
			"region":     m.Region,
			"share_name": m.ShareName,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListAssetGlobalDistributionStatusesRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"cloud":      types.StringType,
			"page_size":  types.Int64Type,
			"page_token": types.StringType,
			"region":     types.StringType,
			"share_name": types.StringType,
		},
	}
}

// One page of asset global distribution statuses.
type ListAssetGlobalDistributionStatusesResponse_SdkV2 struct {
	// One status per asset in the share, ordered by shared_as then
	// data_object_type. Assets not yet copied to the region have no
	// last_replicated_time; a page may be short even with a token.
	AssetGlobalDistributionStatuses types.List `tfsdk:"asset_global_distribution_statuses"`
	// Token to pass as page_token to fetch the next page. Absent if there are
	// no more pages.
	NextPageToken types.String `tfsdk:"next_page_token"`
}

func (to *ListAssetGlobalDistributionStatusesResponse_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListAssetGlobalDistributionStatusesResponse_SdkV2) {
	if !from.AssetGlobalDistributionStatuses.IsNull() && !from.AssetGlobalDistributionStatuses.IsUnknown() && to.AssetGlobalDistributionStatuses.IsNull() && len(from.AssetGlobalDistributionStatuses.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for AssetGlobalDistributionStatuses, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.AssetGlobalDistributionStatuses = from.AssetGlobalDistributionStatuses
	}
	if !from.AssetGlobalDistributionStatuses.IsNull() && !from.AssetGlobalDistributionStatuses.IsUnknown() {
		if toAssetGlobalDistributionStatuses, ok := to.GetAssetGlobalDistributionStatuses(ctx); ok {
			if fromAssetGlobalDistributionStatuses, ok := from.GetAssetGlobalDistributionStatuses(ctx); ok {
				// Recursively sync the fields of each AssetGlobalDistributionStatuses element by position.
				for i := range toAssetGlobalDistributionStatuses {
					if i < len(fromAssetGlobalDistributionStatuses) {
						toAssetGlobalDistributionStatuses[i].SyncFieldsDuringCreateOrUpdate(ctx, fromAssetGlobalDistributionStatuses[i])
					}
				}
				to.SetAssetGlobalDistributionStatuses(ctx, toAssetGlobalDistributionStatuses)
			}
		}
	}
}

func (to *ListAssetGlobalDistributionStatusesResponse_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ListAssetGlobalDistributionStatusesResponse_SdkV2) {
	if !from.AssetGlobalDistributionStatuses.IsNull() && !from.AssetGlobalDistributionStatuses.IsUnknown() && to.AssetGlobalDistributionStatuses.IsNull() && len(from.AssetGlobalDistributionStatuses.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for AssetGlobalDistributionStatuses, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.AssetGlobalDistributionStatuses = from.AssetGlobalDistributionStatuses
	}
	if !from.AssetGlobalDistributionStatuses.IsNull() && !from.AssetGlobalDistributionStatuses.IsUnknown() {
		if toAssetGlobalDistributionStatuses, ok := to.GetAssetGlobalDistributionStatuses(ctx); ok {
			if fromAssetGlobalDistributionStatuses, ok := from.GetAssetGlobalDistributionStatuses(ctx); ok {
				for i := range toAssetGlobalDistributionStatuses {
					if i < len(fromAssetGlobalDistributionStatuses) {
						toAssetGlobalDistributionStatuses[i].SyncFieldsDuringRead(ctx, fromAssetGlobalDistributionStatuses[i])
					}
				}
				to.SetAssetGlobalDistributionStatuses(ctx, toAssetGlobalDistributionStatuses)
			}
		}
	}
}

func (m ListAssetGlobalDistributionStatusesResponse_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["asset_global_distribution_statuses"] = attrs["asset_global_distribution_statuses"].SetOptional()
	attrs["next_page_token"] = attrs["next_page_token"].SetComputed()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListAssetGlobalDistributionStatusesResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListAssetGlobalDistributionStatusesResponse_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"asset_global_distribution_statuses": reflect.TypeFor[AssetGlobalDistributionStatus_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListAssetGlobalDistributionStatusesResponse_SdkV2
// only implements ToObjectValue() and Type().
func (m ListAssetGlobalDistributionStatusesResponse_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"asset_global_distribution_statuses": m.AssetGlobalDistributionStatuses,
			"next_page_token":                    m.NextPageToken,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListAssetGlobalDistributionStatusesResponse_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"asset_global_distribution_statuses": basetypes.ListType{
				ElemType: AssetGlobalDistributionStatus_SdkV2{}.Type(ctx),
			},
			"next_page_token": types.StringType,
		},
	}
}

// GetAssetGlobalDistributionStatuses returns the value of the AssetGlobalDistributionStatuses field in ListAssetGlobalDistributionStatusesResponse_SdkV2 as
// a slice of AssetGlobalDistributionStatus_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *ListAssetGlobalDistributionStatusesResponse_SdkV2) GetAssetGlobalDistributionStatuses(ctx context.Context) ([]AssetGlobalDistributionStatus_SdkV2, bool) {
	if m.AssetGlobalDistributionStatuses.IsNull() || m.AssetGlobalDistributionStatuses.IsUnknown() {
		return nil, false
	}
	var v []AssetGlobalDistributionStatus_SdkV2
	d := m.AssetGlobalDistributionStatuses.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetAssetGlobalDistributionStatuses sets the value of the AssetGlobalDistributionStatuses field in ListAssetGlobalDistributionStatusesResponse_SdkV2.
func (m *ListAssetGlobalDistributionStatusesResponse_SdkV2) SetAssetGlobalDistributionStatuses(ctx context.Context, v []AssetGlobalDistributionStatus_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["asset_global_distribution_statuses"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.AssetGlobalDistributionStatuses = types.ListValueMust(t, vs)
}

type ListFederationPoliciesRequest_SdkV2 struct {
	MaxResults types.Int64 `tfsdk:"-"`

	PageToken types.String `tfsdk:"-"`
	// Name of the recipient. This is the name of the recipient for which the
	// policies are being listed.
	RecipientName types.String `tfsdk:"-"`
}

func (to *ListFederationPoliciesRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListFederationPoliciesRequest_SdkV2) {
}

func (to *ListFederationPoliciesRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ListFederationPoliciesRequest_SdkV2) {
}

func (m ListFederationPoliciesRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["recipient_name"] = attrs["recipient_name"].SetRequired()
	attrs["max_results"] = attrs["max_results"].SetOptional()
	attrs["page_token"] = attrs["page_token"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListFederationPoliciesRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListFederationPoliciesRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListFederationPoliciesRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m ListFederationPoliciesRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"max_results":    m.MaxResults,
			"page_token":     m.PageToken,
			"recipient_name": m.RecipientName,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListFederationPoliciesRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"max_results":    types.Int64Type,
			"page_token":     types.StringType,
			"recipient_name": types.StringType,
		},
	}
}

type ListFederationPoliciesResponse_SdkV2 struct {
	NextPageToken types.String `tfsdk:"next_page_token"`

	Policies types.List `tfsdk:"policies"`
}

func (to *ListFederationPoliciesResponse_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListFederationPoliciesResponse_SdkV2) {
	if !from.Policies.IsNull() && !from.Policies.IsUnknown() && to.Policies.IsNull() && len(from.Policies.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Policies, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Policies = from.Policies
	}
	if !from.Policies.IsNull() && !from.Policies.IsUnknown() {
		if toPolicies, ok := to.GetPolicies(ctx); ok {
			if fromPolicies, ok := from.GetPolicies(ctx); ok {
				// Recursively sync the fields of each Policies element by position.
				for i := range toPolicies {
					if i < len(fromPolicies) {
						toPolicies[i].SyncFieldsDuringCreateOrUpdate(ctx, fromPolicies[i])
					}
				}
				to.SetPolicies(ctx, toPolicies)
			}
		}
	}
}

func (to *ListFederationPoliciesResponse_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ListFederationPoliciesResponse_SdkV2) {
	if !from.Policies.IsNull() && !from.Policies.IsUnknown() && to.Policies.IsNull() && len(from.Policies.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Policies, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Policies = from.Policies
	}
	if !from.Policies.IsNull() && !from.Policies.IsUnknown() {
		if toPolicies, ok := to.GetPolicies(ctx); ok {
			if fromPolicies, ok := from.GetPolicies(ctx); ok {
				for i := range toPolicies {
					if i < len(fromPolicies) {
						toPolicies[i].SyncFieldsDuringRead(ctx, fromPolicies[i])
					}
				}
				to.SetPolicies(ctx, toPolicies)
			}
		}
	}
}

func (m ListFederationPoliciesResponse_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["next_page_token"] = attrs["next_page_token"].SetOptional()
	attrs["policies"] = attrs["policies"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListFederationPoliciesResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListFederationPoliciesResponse_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"policies": reflect.TypeFor[FederationPolicy_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListFederationPoliciesResponse_SdkV2
// only implements ToObjectValue() and Type().
func (m ListFederationPoliciesResponse_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"next_page_token": m.NextPageToken,
			"policies":        m.Policies,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListFederationPoliciesResponse_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"next_page_token": types.StringType,
			"policies": basetypes.ListType{
				ElemType: FederationPolicy_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetPolicies returns the value of the Policies field in ListFederationPoliciesResponse_SdkV2 as
// a slice of FederationPolicy_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *ListFederationPoliciesResponse_SdkV2) GetPolicies(ctx context.Context) ([]FederationPolicy_SdkV2, bool) {
	if m.Policies.IsNull() || m.Policies.IsUnknown() {
		return nil, false
	}
	var v []FederationPolicy_SdkV2
	d := m.Policies.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetPolicies sets the value of the Policies field in ListFederationPoliciesResponse_SdkV2.
func (m *ListFederationPoliciesResponse_SdkV2) SetPolicies(ctx context.Context, v []FederationPolicy_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["policies"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Policies = types.ListValueMust(t, vs)
}

type ListProviderShareAssetGlobalDistributionStatusesRequest_SdkV2 struct {
	// Maximum number of statuses to return, at most 100. If unset or 0, the
	// server uses 100.
	PageSize types.Int64 `tfsdk:"-"`
	// Token from a previous response's next_page_token, used to fetch the next
	// page.
	PageToken types.String `tfsdk:"-"`
	// Name of the provider that shares the share.
	ProviderName types.String `tfsdk:"-"`
	// Name of the share.
	ShareName types.String `tfsdk:"-"`
}

func (to *ListProviderShareAssetGlobalDistributionStatusesRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListProviderShareAssetGlobalDistributionStatusesRequest_SdkV2) {
}

func (to *ListProviderShareAssetGlobalDistributionStatusesRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ListProviderShareAssetGlobalDistributionStatusesRequest_SdkV2) {
}

func (m ListProviderShareAssetGlobalDistributionStatusesRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["provider_name"] = attrs["provider_name"].SetRequired()
	attrs["share_name"] = attrs["share_name"].SetRequired()
	attrs["page_size"] = attrs["page_size"].SetOptional()
	attrs["page_token"] = attrs["page_token"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListProviderShareAssetGlobalDistributionStatusesRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListProviderShareAssetGlobalDistributionStatusesRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListProviderShareAssetGlobalDistributionStatusesRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m ListProviderShareAssetGlobalDistributionStatusesRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"page_size":     m.PageSize,
			"page_token":    m.PageToken,
			"provider_name": m.ProviderName,
			"share_name":    m.ShareName,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListProviderShareAssetGlobalDistributionStatusesRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"page_size":     types.Int64Type,
			"page_token":    types.StringType,
			"provider_name": types.StringType,
			"share_name":    types.StringType,
		},
	}
}

// One page of asset global distribution statuses for a received share.
type ListProviderShareAssetGlobalDistributionStatusesResponse_SdkV2 struct {
	// One status per table or view in the share that has been copied to the
	// caller's region, has nothing to copy, or is a table whose first copy is
	// pending, ordered by shared_as then data_object_type. Other assets are
	// omitted, so a page may be short or empty even with a token. Empty when
	// the share isn't globally distributed to the region.
	AssetGlobalDistributionStatuses types.List `tfsdk:"asset_global_distribution_statuses"`
	// Whether the share is globally distributed to the caller's region. True
	// means every status on this page is conclusive, so assets missing from
	// asset_global_distribution_statuses haven't been copied yet; false means
	// the share isn't distributed there. Unset when nothing can be concluded:
	// the provider couldn't say whether the share is distributed, its copy in
	// the region is still being provisioned, an asset has no id to look up, or
	// some view statuses couldn't be determined, so a missing asset may still
	// be copied.
	GlobalDistributionEnabled types.Bool `tfsdk:"global_distribution_enabled"`
	// Token to pass as page_token to fetch the next page. Absent if there are
	// no more pages.
	NextPageToken types.String `tfsdk:"next_page_token"`
}

func (to *ListProviderShareAssetGlobalDistributionStatusesResponse_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListProviderShareAssetGlobalDistributionStatusesResponse_SdkV2) {
	if !from.AssetGlobalDistributionStatuses.IsNull() && !from.AssetGlobalDistributionStatuses.IsUnknown() && to.AssetGlobalDistributionStatuses.IsNull() && len(from.AssetGlobalDistributionStatuses.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for AssetGlobalDistributionStatuses, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.AssetGlobalDistributionStatuses = from.AssetGlobalDistributionStatuses
	}
	if !from.AssetGlobalDistributionStatuses.IsNull() && !from.AssetGlobalDistributionStatuses.IsUnknown() {
		if toAssetGlobalDistributionStatuses, ok := to.GetAssetGlobalDistributionStatuses(ctx); ok {
			if fromAssetGlobalDistributionStatuses, ok := from.GetAssetGlobalDistributionStatuses(ctx); ok {
				// Recursively sync the fields of each AssetGlobalDistributionStatuses element by position.
				for i := range toAssetGlobalDistributionStatuses {
					if i < len(fromAssetGlobalDistributionStatuses) {
						toAssetGlobalDistributionStatuses[i].SyncFieldsDuringCreateOrUpdate(ctx, fromAssetGlobalDistributionStatuses[i])
					}
				}
				to.SetAssetGlobalDistributionStatuses(ctx, toAssetGlobalDistributionStatuses)
			}
		}
	}
}

func (to *ListProviderShareAssetGlobalDistributionStatusesResponse_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ListProviderShareAssetGlobalDistributionStatusesResponse_SdkV2) {
	if !from.AssetGlobalDistributionStatuses.IsNull() && !from.AssetGlobalDistributionStatuses.IsUnknown() && to.AssetGlobalDistributionStatuses.IsNull() && len(from.AssetGlobalDistributionStatuses.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for AssetGlobalDistributionStatuses, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.AssetGlobalDistributionStatuses = from.AssetGlobalDistributionStatuses
	}
	if !from.AssetGlobalDistributionStatuses.IsNull() && !from.AssetGlobalDistributionStatuses.IsUnknown() {
		if toAssetGlobalDistributionStatuses, ok := to.GetAssetGlobalDistributionStatuses(ctx); ok {
			if fromAssetGlobalDistributionStatuses, ok := from.GetAssetGlobalDistributionStatuses(ctx); ok {
				for i := range toAssetGlobalDistributionStatuses {
					if i < len(fromAssetGlobalDistributionStatuses) {
						toAssetGlobalDistributionStatuses[i].SyncFieldsDuringRead(ctx, fromAssetGlobalDistributionStatuses[i])
					}
				}
				to.SetAssetGlobalDistributionStatuses(ctx, toAssetGlobalDistributionStatuses)
			}
		}
	}
}

func (m ListProviderShareAssetGlobalDistributionStatusesResponse_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["asset_global_distribution_statuses"] = attrs["asset_global_distribution_statuses"].SetOptional()
	attrs["global_distribution_enabled"] = attrs["global_distribution_enabled"].SetComputed()
	attrs["next_page_token"] = attrs["next_page_token"].SetComputed()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListProviderShareAssetGlobalDistributionStatusesResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListProviderShareAssetGlobalDistributionStatusesResponse_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"asset_global_distribution_statuses": reflect.TypeFor[ProviderShareAssetGlobalDistributionStatus_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListProviderShareAssetGlobalDistributionStatusesResponse_SdkV2
// only implements ToObjectValue() and Type().
func (m ListProviderShareAssetGlobalDistributionStatusesResponse_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"asset_global_distribution_statuses": m.AssetGlobalDistributionStatuses,
			"global_distribution_enabled":        m.GlobalDistributionEnabled,
			"next_page_token":                    m.NextPageToken,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListProviderShareAssetGlobalDistributionStatusesResponse_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"asset_global_distribution_statuses": basetypes.ListType{
				ElemType: ProviderShareAssetGlobalDistributionStatus_SdkV2{}.Type(ctx),
			},
			"global_distribution_enabled": types.BoolType,
			"next_page_token":             types.StringType,
		},
	}
}

// GetAssetGlobalDistributionStatuses returns the value of the AssetGlobalDistributionStatuses field in ListProviderShareAssetGlobalDistributionStatusesResponse_SdkV2 as
// a slice of ProviderShareAssetGlobalDistributionStatus_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *ListProviderShareAssetGlobalDistributionStatusesResponse_SdkV2) GetAssetGlobalDistributionStatuses(ctx context.Context) ([]ProviderShareAssetGlobalDistributionStatus_SdkV2, bool) {
	if m.AssetGlobalDistributionStatuses.IsNull() || m.AssetGlobalDistributionStatuses.IsUnknown() {
		return nil, false
	}
	var v []ProviderShareAssetGlobalDistributionStatus_SdkV2
	d := m.AssetGlobalDistributionStatuses.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetAssetGlobalDistributionStatuses sets the value of the AssetGlobalDistributionStatuses field in ListProviderShareAssetGlobalDistributionStatusesResponse_SdkV2.
func (m *ListProviderShareAssetGlobalDistributionStatusesResponse_SdkV2) SetAssetGlobalDistributionStatuses(ctx context.Context, v []ProviderShareAssetGlobalDistributionStatus_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["asset_global_distribution_statuses"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.AssetGlobalDistributionStatuses = types.ListValueMust(t, vs)
}

type ListProviderShareAssetsRequest_SdkV2 struct {
	// Maximum number of functions to return.
	FunctionMaxResults types.Int64 `tfsdk:"-"`
	// Maximum number of notebooks to return.
	NotebookMaxResults types.Int64 `tfsdk:"-"`
	// The name of the provider who owns the share.
	ProviderName types.String `tfsdk:"-"`
	// The name of the share.
	ShareName types.String `tfsdk:"-"`
	// Maximum number of skills to return.
	SkillMaxResults types.Int64 `tfsdk:"-"`
	// Maximum number of tables to return.
	TableMaxResults types.Int64 `tfsdk:"-"`
	// Maximum number of volumes to return.
	VolumeMaxResults types.Int64 `tfsdk:"-"`
}

func (to *ListProviderShareAssetsRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListProviderShareAssetsRequest_SdkV2) {
}

func (to *ListProviderShareAssetsRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ListProviderShareAssetsRequest_SdkV2) {
}

func (m ListProviderShareAssetsRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["provider_name"] = attrs["provider_name"].SetRequired()
	attrs["share_name"] = attrs["share_name"].SetRequired()
	attrs["table_max_results"] = attrs["table_max_results"].SetOptional()
	attrs["function_max_results"] = attrs["function_max_results"].SetOptional()
	attrs["volume_max_results"] = attrs["volume_max_results"].SetOptional()
	attrs["notebook_max_results"] = attrs["notebook_max_results"].SetOptional()
	attrs["skill_max_results"] = attrs["skill_max_results"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListProviderShareAssetsRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListProviderShareAssetsRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListProviderShareAssetsRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m ListProviderShareAssetsRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"function_max_results": m.FunctionMaxResults,
			"notebook_max_results": m.NotebookMaxResults,
			"provider_name":        m.ProviderName,
			"share_name":           m.ShareName,
			"skill_max_results":    m.SkillMaxResults,
			"table_max_results":    m.TableMaxResults,
			"volume_max_results":   m.VolumeMaxResults,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListProviderShareAssetsRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"function_max_results": types.Int64Type,
			"notebook_max_results": types.Int64Type,
			"provider_name":        types.StringType,
			"share_name":           types.StringType,
			"skill_max_results":    types.Int64Type,
			"table_max_results":    types.Int64Type,
			"volume_max_results":   types.Int64Type,
		},
	}
}

// Response to ListProviderShareAssets, which contains the list of assets of a
// share.
type ListProviderShareAssetsResponse_SdkV2 struct {
	// The list of functions in the share.
	Functions types.List `tfsdk:"functions"`
	// The list of notebooks in the share.
	Notebooks types.List `tfsdk:"notebooks"`
	// The metadata of the share.
	Share types.List `tfsdk:"share"`
	// The list of skills in the share.
	Skills types.List `tfsdk:"skills"`
	// The list of tables in the share.
	Tables types.List `tfsdk:"tables"`
	// The list of volumes in the share.
	Volumes types.List `tfsdk:"volumes"`
}

func (to *ListProviderShareAssetsResponse_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListProviderShareAssetsResponse_SdkV2) {
	if !from.Functions.IsNull() && !from.Functions.IsUnknown() && to.Functions.IsNull() && len(from.Functions.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Functions, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Functions = from.Functions
	}
	if !from.Functions.IsNull() && !from.Functions.IsUnknown() {
		if toFunctions, ok := to.GetFunctions(ctx); ok {
			if fromFunctions, ok := from.GetFunctions(ctx); ok {
				// Recursively sync the fields of each Functions element by position.
				for i := range toFunctions {
					if i < len(fromFunctions) {
						toFunctions[i].SyncFieldsDuringCreateOrUpdate(ctx, fromFunctions[i])
					}
				}
				to.SetFunctions(ctx, toFunctions)
			}
		}
	}
	if !from.Notebooks.IsNull() && !from.Notebooks.IsUnknown() && to.Notebooks.IsNull() && len(from.Notebooks.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Notebooks, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Notebooks = from.Notebooks
	}
	if !from.Notebooks.IsNull() && !from.Notebooks.IsUnknown() {
		if toNotebooks, ok := to.GetNotebooks(ctx); ok {
			if fromNotebooks, ok := from.GetNotebooks(ctx); ok {
				// Recursively sync the fields of each Notebooks element by position.
				for i := range toNotebooks {
					if i < len(fromNotebooks) {
						toNotebooks[i].SyncFieldsDuringCreateOrUpdate(ctx, fromNotebooks[i])
					}
				}
				to.SetNotebooks(ctx, toNotebooks)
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
	if !from.Skills.IsNull() && !from.Skills.IsUnknown() && to.Skills.IsNull() && len(from.Skills.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Skills, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Skills = from.Skills
	}
	if !from.Skills.IsNull() && !from.Skills.IsUnknown() {
		if toSkills, ok := to.GetSkills(ctx); ok {
			if fromSkills, ok := from.GetSkills(ctx); ok {
				// Recursively sync the fields of each Skills element by position.
				for i := range toSkills {
					if i < len(fromSkills) {
						toSkills[i].SyncFieldsDuringCreateOrUpdate(ctx, fromSkills[i])
					}
				}
				to.SetSkills(ctx, toSkills)
			}
		}
	}
	if !from.Tables.IsNull() && !from.Tables.IsUnknown() && to.Tables.IsNull() && len(from.Tables.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Tables, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Tables = from.Tables
	}
	if !from.Tables.IsNull() && !from.Tables.IsUnknown() {
		if toTables, ok := to.GetTables(ctx); ok {
			if fromTables, ok := from.GetTables(ctx); ok {
				// Recursively sync the fields of each Tables element by position.
				for i := range toTables {
					if i < len(fromTables) {
						toTables[i].SyncFieldsDuringCreateOrUpdate(ctx, fromTables[i])
					}
				}
				to.SetTables(ctx, toTables)
			}
		}
	}
	if !from.Volumes.IsNull() && !from.Volumes.IsUnknown() && to.Volumes.IsNull() && len(from.Volumes.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Volumes, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Volumes = from.Volumes
	}
	if !from.Volumes.IsNull() && !from.Volumes.IsUnknown() {
		if toVolumes, ok := to.GetVolumes(ctx); ok {
			if fromVolumes, ok := from.GetVolumes(ctx); ok {
				// Recursively sync the fields of each Volumes element by position.
				for i := range toVolumes {
					if i < len(fromVolumes) {
						toVolumes[i].SyncFieldsDuringCreateOrUpdate(ctx, fromVolumes[i])
					}
				}
				to.SetVolumes(ctx, toVolumes)
			}
		}
	}
}

func (to *ListProviderShareAssetsResponse_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ListProviderShareAssetsResponse_SdkV2) {
	if !from.Functions.IsNull() && !from.Functions.IsUnknown() && to.Functions.IsNull() && len(from.Functions.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Functions, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Functions = from.Functions
	}
	if !from.Functions.IsNull() && !from.Functions.IsUnknown() {
		if toFunctions, ok := to.GetFunctions(ctx); ok {
			if fromFunctions, ok := from.GetFunctions(ctx); ok {
				for i := range toFunctions {
					if i < len(fromFunctions) {
						toFunctions[i].SyncFieldsDuringRead(ctx, fromFunctions[i])
					}
				}
				to.SetFunctions(ctx, toFunctions)
			}
		}
	}
	if !from.Notebooks.IsNull() && !from.Notebooks.IsUnknown() && to.Notebooks.IsNull() && len(from.Notebooks.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Notebooks, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Notebooks = from.Notebooks
	}
	if !from.Notebooks.IsNull() && !from.Notebooks.IsUnknown() {
		if toNotebooks, ok := to.GetNotebooks(ctx); ok {
			if fromNotebooks, ok := from.GetNotebooks(ctx); ok {
				for i := range toNotebooks {
					if i < len(fromNotebooks) {
						toNotebooks[i].SyncFieldsDuringRead(ctx, fromNotebooks[i])
					}
				}
				to.SetNotebooks(ctx, toNotebooks)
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
	if !from.Skills.IsNull() && !from.Skills.IsUnknown() && to.Skills.IsNull() && len(from.Skills.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Skills, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Skills = from.Skills
	}
	if !from.Skills.IsNull() && !from.Skills.IsUnknown() {
		if toSkills, ok := to.GetSkills(ctx); ok {
			if fromSkills, ok := from.GetSkills(ctx); ok {
				for i := range toSkills {
					if i < len(fromSkills) {
						toSkills[i].SyncFieldsDuringRead(ctx, fromSkills[i])
					}
				}
				to.SetSkills(ctx, toSkills)
			}
		}
	}
	if !from.Tables.IsNull() && !from.Tables.IsUnknown() && to.Tables.IsNull() && len(from.Tables.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Tables, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Tables = from.Tables
	}
	if !from.Tables.IsNull() && !from.Tables.IsUnknown() {
		if toTables, ok := to.GetTables(ctx); ok {
			if fromTables, ok := from.GetTables(ctx); ok {
				for i := range toTables {
					if i < len(fromTables) {
						toTables[i].SyncFieldsDuringRead(ctx, fromTables[i])
					}
				}
				to.SetTables(ctx, toTables)
			}
		}
	}
	if !from.Volumes.IsNull() && !from.Volumes.IsUnknown() && to.Volumes.IsNull() && len(from.Volumes.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Volumes, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Volumes = from.Volumes
	}
	if !from.Volumes.IsNull() && !from.Volumes.IsUnknown() {
		if toVolumes, ok := to.GetVolumes(ctx); ok {
			if fromVolumes, ok := from.GetVolumes(ctx); ok {
				for i := range toVolumes {
					if i < len(fromVolumes) {
						toVolumes[i].SyncFieldsDuringRead(ctx, fromVolumes[i])
					}
				}
				to.SetVolumes(ctx, toVolumes)
			}
		}
	}
}

func (m ListProviderShareAssetsResponse_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["functions"] = attrs["functions"].SetOptional()
	attrs["notebooks"] = attrs["notebooks"].SetOptional()
	attrs["share"] = attrs["share"].SetOptional()
	attrs["share"] = attrs["share"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["skills"] = attrs["skills"].SetOptional()
	attrs["tables"] = attrs["tables"].SetOptional()
	attrs["volumes"] = attrs["volumes"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListProviderShareAssetsResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListProviderShareAssetsResponse_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"functions": reflect.TypeFor[DeltaSharingFunction_SdkV2](),
		"notebooks": reflect.TypeFor[NotebookFile_SdkV2](),
		"share":     reflect.TypeFor[Share_SdkV2](),
		"skills":    reflect.TypeFor[Skill_SdkV2](),
		"tables":    reflect.TypeFor[Table_SdkV2](),
		"volumes":   reflect.TypeFor[Volume_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListProviderShareAssetsResponse_SdkV2
// only implements ToObjectValue() and Type().
func (m ListProviderShareAssetsResponse_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"functions": m.Functions,
			"notebooks": m.Notebooks,
			"share":     m.Share,
			"skills":    m.Skills,
			"tables":    m.Tables,
			"volumes":   m.Volumes,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListProviderShareAssetsResponse_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"functions": basetypes.ListType{
				ElemType: DeltaSharingFunction_SdkV2{}.Type(ctx),
			},
			"notebooks": basetypes.ListType{
				ElemType: NotebookFile_SdkV2{}.Type(ctx),
			},
			"share": basetypes.ListType{
				ElemType: Share_SdkV2{}.Type(ctx),
			},
			"skills": basetypes.ListType{
				ElemType: Skill_SdkV2{}.Type(ctx),
			},
			"tables": basetypes.ListType{
				ElemType: Table_SdkV2{}.Type(ctx),
			},
			"volumes": basetypes.ListType{
				ElemType: Volume_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetFunctions returns the value of the Functions field in ListProviderShareAssetsResponse_SdkV2 as
// a slice of DeltaSharingFunction_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *ListProviderShareAssetsResponse_SdkV2) GetFunctions(ctx context.Context) ([]DeltaSharingFunction_SdkV2, bool) {
	if m.Functions.IsNull() || m.Functions.IsUnknown() {
		return nil, false
	}
	var v []DeltaSharingFunction_SdkV2
	d := m.Functions.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetFunctions sets the value of the Functions field in ListProviderShareAssetsResponse_SdkV2.
func (m *ListProviderShareAssetsResponse_SdkV2) SetFunctions(ctx context.Context, v []DeltaSharingFunction_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["functions"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Functions = types.ListValueMust(t, vs)
}

// GetNotebooks returns the value of the Notebooks field in ListProviderShareAssetsResponse_SdkV2 as
// a slice of NotebookFile_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *ListProviderShareAssetsResponse_SdkV2) GetNotebooks(ctx context.Context) ([]NotebookFile_SdkV2, bool) {
	if m.Notebooks.IsNull() || m.Notebooks.IsUnknown() {
		return nil, false
	}
	var v []NotebookFile_SdkV2
	d := m.Notebooks.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetNotebooks sets the value of the Notebooks field in ListProviderShareAssetsResponse_SdkV2.
func (m *ListProviderShareAssetsResponse_SdkV2) SetNotebooks(ctx context.Context, v []NotebookFile_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["notebooks"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Notebooks = types.ListValueMust(t, vs)
}

// GetShare returns the value of the Share field in ListProviderShareAssetsResponse_SdkV2 as
// a Share_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *ListProviderShareAssetsResponse_SdkV2) GetShare(ctx context.Context) (Share_SdkV2, bool) {
	var e Share_SdkV2
	if m.Share.IsNull() || m.Share.IsUnknown() {
		return e, false
	}
	var v []Share_SdkV2
	d := m.Share.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetShare sets the value of the Share field in ListProviderShareAssetsResponse_SdkV2.
func (m *ListProviderShareAssetsResponse_SdkV2) SetShare(ctx context.Context, v Share_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["share"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Share = types.ListValueMust(t, vs)
}

// GetSkills returns the value of the Skills field in ListProviderShareAssetsResponse_SdkV2 as
// a slice of Skill_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *ListProviderShareAssetsResponse_SdkV2) GetSkills(ctx context.Context) ([]Skill_SdkV2, bool) {
	if m.Skills.IsNull() || m.Skills.IsUnknown() {
		return nil, false
	}
	var v []Skill_SdkV2
	d := m.Skills.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetSkills sets the value of the Skills field in ListProviderShareAssetsResponse_SdkV2.
func (m *ListProviderShareAssetsResponse_SdkV2) SetSkills(ctx context.Context, v []Skill_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["skills"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Skills = types.ListValueMust(t, vs)
}

// GetTables returns the value of the Tables field in ListProviderShareAssetsResponse_SdkV2 as
// a slice of Table_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *ListProviderShareAssetsResponse_SdkV2) GetTables(ctx context.Context) ([]Table_SdkV2, bool) {
	if m.Tables.IsNull() || m.Tables.IsUnknown() {
		return nil, false
	}
	var v []Table_SdkV2
	d := m.Tables.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetTables sets the value of the Tables field in ListProviderShareAssetsResponse_SdkV2.
func (m *ListProviderShareAssetsResponse_SdkV2) SetTables(ctx context.Context, v []Table_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["tables"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Tables = types.ListValueMust(t, vs)
}

// GetVolumes returns the value of the Volumes field in ListProviderShareAssetsResponse_SdkV2 as
// a slice of Volume_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *ListProviderShareAssetsResponse_SdkV2) GetVolumes(ctx context.Context) ([]Volume_SdkV2, bool) {
	if m.Volumes.IsNull() || m.Volumes.IsUnknown() {
		return nil, false
	}
	var v []Volume_SdkV2
	d := m.Volumes.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetVolumes sets the value of the Volumes field in ListProviderShareAssetsResponse_SdkV2.
func (m *ListProviderShareAssetsResponse_SdkV2) SetVolumes(ctx context.Context, v []Volume_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["volumes"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Volumes = types.ListValueMust(t, vs)
}

type ListProviderSharesResponse_SdkV2 struct {
	// Opaque token to retrieve the next page of results. Absent if there are no
	// more pages. __page_token__ should be set to this value for the next
	// request (for the next page of results).
	NextPageToken types.String `tfsdk:"next_page_token"`
	// An array of provider shares.
	Shares types.List `tfsdk:"shares"`
}

func (to *ListProviderSharesResponse_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListProviderSharesResponse_SdkV2) {
	if !from.Shares.IsNull() && !from.Shares.IsUnknown() && to.Shares.IsNull() && len(from.Shares.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Shares, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Shares = from.Shares
	}
	if !from.Shares.IsNull() && !from.Shares.IsUnknown() {
		if toShares, ok := to.GetShares(ctx); ok {
			if fromShares, ok := from.GetShares(ctx); ok {
				// Recursively sync the fields of each Shares element by position.
				for i := range toShares {
					if i < len(fromShares) {
						toShares[i].SyncFieldsDuringCreateOrUpdate(ctx, fromShares[i])
					}
				}
				to.SetShares(ctx, toShares)
			}
		}
	}
}

func (to *ListProviderSharesResponse_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ListProviderSharesResponse_SdkV2) {
	if !from.Shares.IsNull() && !from.Shares.IsUnknown() && to.Shares.IsNull() && len(from.Shares.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Shares, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Shares = from.Shares
	}
	if !from.Shares.IsNull() && !from.Shares.IsUnknown() {
		if toShares, ok := to.GetShares(ctx); ok {
			if fromShares, ok := from.GetShares(ctx); ok {
				for i := range toShares {
					if i < len(fromShares) {
						toShares[i].SyncFieldsDuringRead(ctx, fromShares[i])
					}
				}
				to.SetShares(ctx, toShares)
			}
		}
	}
}

func (m ListProviderSharesResponse_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["next_page_token"] = attrs["next_page_token"].SetOptional()
	attrs["shares"] = attrs["shares"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListProviderSharesResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListProviderSharesResponse_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"shares": reflect.TypeFor[ProviderShare_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListProviderSharesResponse_SdkV2
// only implements ToObjectValue() and Type().
func (m ListProviderSharesResponse_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"next_page_token": m.NextPageToken,
			"shares":          m.Shares,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListProviderSharesResponse_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"next_page_token": types.StringType,
			"shares": basetypes.ListType{
				ElemType: ProviderShare_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetShares returns the value of the Shares field in ListProviderSharesResponse_SdkV2 as
// a slice of ProviderShare_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *ListProviderSharesResponse_SdkV2) GetShares(ctx context.Context) ([]ProviderShare_SdkV2, bool) {
	if m.Shares.IsNull() || m.Shares.IsUnknown() {
		return nil, false
	}
	var v []ProviderShare_SdkV2
	d := m.Shares.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetShares sets the value of the Shares field in ListProviderSharesResponse_SdkV2.
func (m *ListProviderSharesResponse_SdkV2) SetShares(ctx context.Context, v []ProviderShare_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["shares"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Shares = types.ListValueMust(t, vs)
}

type ListProvidersRequest_SdkV2 struct {
	// If not provided, all providers will be returned. If no providers exist
	// with this ID, no results will be returned.
	DataProviderGlobalMetastoreId types.String `tfsdk:"-"`
	// Maximum number of providers to return. - when set to 0, the page length
	// is set to a server configured value (recommended); - when set to a value
	// greater than 0, the page length is the minimum of this value and a server
	// configured value; - when set to a value less than 0, an invalid parameter
	// error is returned; - If not set, all valid providers are returned (not
	// recommended). - Note: The number of returned providers might be less than
	// the specified max_results size, even zero. The only definitive indication
	// that no further providers can be fetched is when the next_page_token is
	// unset from the response.
	MaxResults types.Int64 `tfsdk:"-"`
	// Opaque pagination token to go to next page based on previous query.
	PageToken types.String `tfsdk:"-"`
}

func (to *ListProvidersRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListProvidersRequest_SdkV2) {
}

func (to *ListProvidersRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ListProvidersRequest_SdkV2) {
}

func (m ListProvidersRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["data_provider_global_metastore_id"] = attrs["data_provider_global_metastore_id"].SetOptional()
	attrs["max_results"] = attrs["max_results"].SetOptional()
	attrs["page_token"] = attrs["page_token"].SetOptional()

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
			"data_provider_global_metastore_id": m.DataProviderGlobalMetastoreId,
			"max_results":                       m.MaxResults,
			"page_token":                        m.PageToken,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListProvidersRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"data_provider_global_metastore_id": types.StringType,
			"max_results":                       types.Int64Type,
			"page_token":                        types.StringType,
		},
	}
}

type ListProvidersResponse_SdkV2 struct {
	// Opaque token to retrieve the next page of results. Absent if there are no
	// more pages. __page_token__ should be set to this value for the next
	// request (for the next page of results).
	NextPageToken types.String `tfsdk:"next_page_token"`
	// An array of provider information objects.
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

type ListRecipientsRequest_SdkV2 struct {
	// Global Unity Catalog metastore ID of a **DATABRICKS** recipient to filter
	// by. If not provided, all recipients will be returned. If no recipients
	// exist with this ID, no results will be returned.
	DataRecipientGlobalMetastoreId types.String `tfsdk:"-"`
	// Maximum number of recipients to return. - when set to 0, the page length
	// is set to a server configured value (recommended); - when set to a value
	// greater than 0, the page length is the minimum of this value and a server
	// configured value; - when set to a value less than 0, an invalid parameter
	// error is returned; - If not set, all valid recipients are returned (not
	// recommended). - Note: The number of returned recipients might be less
	// than the specified max_results size, even zero. The only definitive
	// indication that no further recipients can be fetched is when the
	// next_page_token is unset from the response.
	MaxResults types.Int64 `tfsdk:"-"`
	// Opaque pagination token to go to next page based on previous query.
	PageToken types.String `tfsdk:"-"`
	// If set, the response is scoped to the child recipients of the named
	// parent recipient. Child recipients are otherwise hidden from the default
	// list response. Only applicable to email recipient parents — non-email
	// recipients have no children to scope to.
	ParentRecipientName types.String `tfsdk:"-"`
}

func (to *ListRecipientsRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListRecipientsRequest_SdkV2) {
}

func (to *ListRecipientsRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ListRecipientsRequest_SdkV2) {
}

func (m ListRecipientsRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["data_recipient_global_metastore_id"] = attrs["data_recipient_global_metastore_id"].SetOptional()
	attrs["max_results"] = attrs["max_results"].SetOptional()
	attrs["page_token"] = attrs["page_token"].SetOptional()
	attrs["parent_recipient_name"] = attrs["parent_recipient_name"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListRecipientsRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListRecipientsRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListRecipientsRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m ListRecipientsRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"data_recipient_global_metastore_id": m.DataRecipientGlobalMetastoreId,
			"max_results":                        m.MaxResults,
			"page_token":                         m.PageToken,
			"parent_recipient_name":              m.ParentRecipientName,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListRecipientsRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"data_recipient_global_metastore_id": types.StringType,
			"max_results":                        types.Int64Type,
			"page_token":                         types.StringType,
			"parent_recipient_name":              types.StringType,
		},
	}
}

type ListRecipientsResponse_SdkV2 struct {
	// Opaque token to retrieve the next page of results. Absent if there are no
	// more pages. __page_token__ should be set to this value for the next
	// request (for the next page of results).
	NextPageToken types.String `tfsdk:"next_page_token"`
	// An array of recipient information objects.
	Recipients types.List `tfsdk:"recipients"`
}

func (to *ListRecipientsResponse_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListRecipientsResponse_SdkV2) {
	if !from.Recipients.IsNull() && !from.Recipients.IsUnknown() && to.Recipients.IsNull() && len(from.Recipients.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Recipients, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Recipients = from.Recipients
	}
	if !from.Recipients.IsNull() && !from.Recipients.IsUnknown() {
		if toRecipients, ok := to.GetRecipients(ctx); ok {
			if fromRecipients, ok := from.GetRecipients(ctx); ok {
				// Recursively sync the fields of each Recipients element by position.
				for i := range toRecipients {
					if i < len(fromRecipients) {
						toRecipients[i].SyncFieldsDuringCreateOrUpdate(ctx, fromRecipients[i])
					}
				}
				to.SetRecipients(ctx, toRecipients)
			}
		}
	}
}

func (to *ListRecipientsResponse_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ListRecipientsResponse_SdkV2) {
	if !from.Recipients.IsNull() && !from.Recipients.IsUnknown() && to.Recipients.IsNull() && len(from.Recipients.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Recipients, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Recipients = from.Recipients
	}
	if !from.Recipients.IsNull() && !from.Recipients.IsUnknown() {
		if toRecipients, ok := to.GetRecipients(ctx); ok {
			if fromRecipients, ok := from.GetRecipients(ctx); ok {
				for i := range toRecipients {
					if i < len(fromRecipients) {
						toRecipients[i].SyncFieldsDuringRead(ctx, fromRecipients[i])
					}
				}
				to.SetRecipients(ctx, toRecipients)
			}
		}
	}
}

func (m ListRecipientsResponse_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["next_page_token"] = attrs["next_page_token"].SetOptional()
	attrs["recipients"] = attrs["recipients"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListRecipientsResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListRecipientsResponse_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"recipients": reflect.TypeFor[RecipientInfo_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListRecipientsResponse_SdkV2
// only implements ToObjectValue() and Type().
func (m ListRecipientsResponse_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"next_page_token": m.NextPageToken,
			"recipients":      m.Recipients,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListRecipientsResponse_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"next_page_token": types.StringType,
			"recipients": basetypes.ListType{
				ElemType: RecipientInfo_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetRecipients returns the value of the Recipients field in ListRecipientsResponse_SdkV2 as
// a slice of RecipientInfo_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *ListRecipientsResponse_SdkV2) GetRecipients(ctx context.Context) ([]RecipientInfo_SdkV2, bool) {
	if m.Recipients.IsNull() || m.Recipients.IsUnknown() {
		return nil, false
	}
	var v []RecipientInfo_SdkV2
	d := m.Recipients.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetRecipients sets the value of the Recipients field in ListRecipientsResponse_SdkV2.
func (m *ListRecipientsResponse_SdkV2) SetRecipients(ctx context.Context, v []RecipientInfo_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["recipients"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Recipients = types.ListValueMust(t, vs)
}

type ListShareGlobalDistributionRegionsRequest_SdkV2 struct {
	// Maximum number of regions to return, at most 100. If unset or 0, the
	// server uses 100.
	PageSize types.Int64 `tfsdk:"-"`
	// Token from a previous response's next_page_token, used to fetch the next
	// page.
	PageToken types.String `tfsdk:"-"`
	// Name of the share.
	ShareName types.String `tfsdk:"-"`
}

func (to *ListShareGlobalDistributionRegionsRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListShareGlobalDistributionRegionsRequest_SdkV2) {
}

func (to *ListShareGlobalDistributionRegionsRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ListShareGlobalDistributionRegionsRequest_SdkV2) {
}

func (m ListShareGlobalDistributionRegionsRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["share_name"] = attrs["share_name"].SetRequired()
	attrs["page_size"] = attrs["page_size"].SetOptional()
	attrs["page_token"] = attrs["page_token"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListShareGlobalDistributionRegionsRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListShareGlobalDistributionRegionsRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListShareGlobalDistributionRegionsRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m ListShareGlobalDistributionRegionsRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"page_size":  m.PageSize,
			"page_token": m.PageToken,
			"share_name": m.ShareName,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListShareGlobalDistributionRegionsRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"page_size":  types.Int64Type,
			"page_token": types.StringType,
			"share_name": types.StringType,
		},
	}
}

// One page of ready regions a share is distributed to.
type ListShareGlobalDistributionRegionsResponse_SdkV2 struct {
	// Token to pass as page_token to fetch the next page. Absent if there are
	// no more pages.
	NextPageToken types.String `tfsdk:"next_page_token"`
	// Ready regions the share is distributed to, sorted by cloud then region. A
	// region still being set up is not listed.
	ShareGlobalDistributionRegions types.List `tfsdk:"share_global_distribution_regions"`
}

func (to *ListShareGlobalDistributionRegionsResponse_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListShareGlobalDistributionRegionsResponse_SdkV2) {
	if !from.ShareGlobalDistributionRegions.IsNull() && !from.ShareGlobalDistributionRegions.IsUnknown() && to.ShareGlobalDistributionRegions.IsNull() && len(from.ShareGlobalDistributionRegions.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for ShareGlobalDistributionRegions, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.ShareGlobalDistributionRegions = from.ShareGlobalDistributionRegions
	}
	if !from.ShareGlobalDistributionRegions.IsNull() && !from.ShareGlobalDistributionRegions.IsUnknown() {
		if toShareGlobalDistributionRegions, ok := to.GetShareGlobalDistributionRegions(ctx); ok {
			if fromShareGlobalDistributionRegions, ok := from.GetShareGlobalDistributionRegions(ctx); ok {
				// Recursively sync the fields of each ShareGlobalDistributionRegions element by position.
				for i := range toShareGlobalDistributionRegions {
					if i < len(fromShareGlobalDistributionRegions) {
						toShareGlobalDistributionRegions[i].SyncFieldsDuringCreateOrUpdate(ctx, fromShareGlobalDistributionRegions[i])
					}
				}
				to.SetShareGlobalDistributionRegions(ctx, toShareGlobalDistributionRegions)
			}
		}
	}
}

func (to *ListShareGlobalDistributionRegionsResponse_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ListShareGlobalDistributionRegionsResponse_SdkV2) {
	if !from.ShareGlobalDistributionRegions.IsNull() && !from.ShareGlobalDistributionRegions.IsUnknown() && to.ShareGlobalDistributionRegions.IsNull() && len(from.ShareGlobalDistributionRegions.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for ShareGlobalDistributionRegions, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.ShareGlobalDistributionRegions = from.ShareGlobalDistributionRegions
	}
	if !from.ShareGlobalDistributionRegions.IsNull() && !from.ShareGlobalDistributionRegions.IsUnknown() {
		if toShareGlobalDistributionRegions, ok := to.GetShareGlobalDistributionRegions(ctx); ok {
			if fromShareGlobalDistributionRegions, ok := from.GetShareGlobalDistributionRegions(ctx); ok {
				for i := range toShareGlobalDistributionRegions {
					if i < len(fromShareGlobalDistributionRegions) {
						toShareGlobalDistributionRegions[i].SyncFieldsDuringRead(ctx, fromShareGlobalDistributionRegions[i])
					}
				}
				to.SetShareGlobalDistributionRegions(ctx, toShareGlobalDistributionRegions)
			}
		}
	}
}

func (m ListShareGlobalDistributionRegionsResponse_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["next_page_token"] = attrs["next_page_token"].SetComputed()
	attrs["share_global_distribution_regions"] = attrs["share_global_distribution_regions"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListShareGlobalDistributionRegionsResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListShareGlobalDistributionRegionsResponse_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"share_global_distribution_regions": reflect.TypeFor[ShareGlobalDistributionRegion_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListShareGlobalDistributionRegionsResponse_SdkV2
// only implements ToObjectValue() and Type().
func (m ListShareGlobalDistributionRegionsResponse_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"next_page_token":                   m.NextPageToken,
			"share_global_distribution_regions": m.ShareGlobalDistributionRegions,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListShareGlobalDistributionRegionsResponse_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"next_page_token": types.StringType,
			"share_global_distribution_regions": basetypes.ListType{
				ElemType: ShareGlobalDistributionRegion_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetShareGlobalDistributionRegions returns the value of the ShareGlobalDistributionRegions field in ListShareGlobalDistributionRegionsResponse_SdkV2 as
// a slice of ShareGlobalDistributionRegion_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *ListShareGlobalDistributionRegionsResponse_SdkV2) GetShareGlobalDistributionRegions(ctx context.Context) ([]ShareGlobalDistributionRegion_SdkV2, bool) {
	if m.ShareGlobalDistributionRegions.IsNull() || m.ShareGlobalDistributionRegions.IsUnknown() {
		return nil, false
	}
	var v []ShareGlobalDistributionRegion_SdkV2
	d := m.ShareGlobalDistributionRegions.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetShareGlobalDistributionRegions sets the value of the ShareGlobalDistributionRegions field in ListShareGlobalDistributionRegionsResponse_SdkV2.
func (m *ListShareGlobalDistributionRegionsResponse_SdkV2) SetShareGlobalDistributionRegions(ctx context.Context, v []ShareGlobalDistributionRegion_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["share_global_distribution_regions"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.ShareGlobalDistributionRegions = types.ListValueMust(t, vs)
}

type ListSharesRequest_SdkV2 struct {
	// Maximum number of shares to return. - when set to 0, the page length is
	// set to a server configured value (recommended); - when set to a value
	// greater than 0, the page length is the minimum of this value and a server
	// configured value; - when set to a value less than 0, an invalid parameter
	// error is returned; - If not set, all valid shares are returned (not
	// recommended). - Note: The number of returned shares might be less than
	// the specified max_results size, even zero. The only definitive indication
	// that no further shares can be fetched is when the next_page_token is
	// unset from the response.
	MaxResults types.Int64 `tfsdk:"-"`
	// Name of the provider in which to list shares.
	Name types.String `tfsdk:"-"`
	// Opaque pagination token to go to next page based on previous query.
	PageToken types.String `tfsdk:"-"`
}

func (to *ListSharesRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListSharesRequest_SdkV2) {
}

func (to *ListSharesRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ListSharesRequest_SdkV2) {
}

func (m ListSharesRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["name"] = attrs["name"].SetRequired()
	attrs["max_results"] = attrs["max_results"].SetOptional()
	attrs["page_token"] = attrs["page_token"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListSharesRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListSharesRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListSharesRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m ListSharesRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"max_results": m.MaxResults,
			"name":        m.Name,
			"page_token":  m.PageToken,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListSharesRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"max_results": types.Int64Type,
			"name":        types.StringType,
			"page_token":  types.StringType,
		},
	}
}

type ListSharesResponse_SdkV2 struct {
	// Opaque token to retrieve the next page of results. Absent if there are no
	// more pages. __page_token__ should be set to this value for the next
	// request (for the next page of results).
	NextPageToken types.String `tfsdk:"next_page_token"`
	// An array of data share information objects.
	Shares types.List `tfsdk:"shares"`
}

func (to *ListSharesResponse_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListSharesResponse_SdkV2) {
	if !from.Shares.IsNull() && !from.Shares.IsUnknown() && to.Shares.IsNull() && len(from.Shares.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Shares, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Shares = from.Shares
	}
	if !from.Shares.IsNull() && !from.Shares.IsUnknown() {
		if toShares, ok := to.GetShares(ctx); ok {
			if fromShares, ok := from.GetShares(ctx); ok {
				// Recursively sync the fields of each Shares element by position.
				for i := range toShares {
					if i < len(fromShares) {
						toShares[i].SyncFieldsDuringCreateOrUpdate(ctx, fromShares[i])
					}
				}
				to.SetShares(ctx, toShares)
			}
		}
	}
}

func (to *ListSharesResponse_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ListSharesResponse_SdkV2) {
	if !from.Shares.IsNull() && !from.Shares.IsUnknown() && to.Shares.IsNull() && len(from.Shares.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Shares, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Shares = from.Shares
	}
	if !from.Shares.IsNull() && !from.Shares.IsUnknown() {
		if toShares, ok := to.GetShares(ctx); ok {
			if fromShares, ok := from.GetShares(ctx); ok {
				for i := range toShares {
					if i < len(fromShares) {
						toShares[i].SyncFieldsDuringRead(ctx, fromShares[i])
					}
				}
				to.SetShares(ctx, toShares)
			}
		}
	}
}

func (m ListSharesResponse_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["next_page_token"] = attrs["next_page_token"].SetOptional()
	attrs["shares"] = attrs["shares"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListSharesResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListSharesResponse_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"shares": reflect.TypeFor[ShareInfo_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListSharesResponse_SdkV2
// only implements ToObjectValue() and Type().
func (m ListSharesResponse_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"next_page_token": m.NextPageToken,
			"shares":          m.Shares,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListSharesResponse_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"next_page_token": types.StringType,
			"shares": basetypes.ListType{
				ElemType: ShareInfo_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetShares returns the value of the Shares field in ListSharesResponse_SdkV2 as
// a slice of ShareInfo_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *ListSharesResponse_SdkV2) GetShares(ctx context.Context) ([]ShareInfo_SdkV2, bool) {
	if m.Shares.IsNull() || m.Shares.IsUnknown() {
		return nil, false
	}
	var v []ShareInfo_SdkV2
	d := m.Shares.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetShares sets the value of the Shares field in ListSharesResponse_SdkV2.
func (m *ListSharesResponse_SdkV2) SetShares(ctx context.Context, v []ShareInfo_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["shares"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Shares = types.ListValueMust(t, vs)
}

type NotebookFile_SdkV2 struct {
	// The comment of the notebook file.
	Comment types.String `tfsdk:"comment"`
	// The id of the notebook file.
	Id types.String `tfsdk:"id"`
	// Name of the notebook file.
	Name types.String `tfsdk:"name"`
	// The name of the share that the notebook file belongs to.
	Share types.String `tfsdk:"share"`
	// The id of the share that the notebook file belongs to.
	ShareId types.String `tfsdk:"share_id"`
	// The tags of the notebook file.
	Tags types.List `tfsdk:"tags"`
}

func (to *NotebookFile_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from NotebookFile_SdkV2) {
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
}

func (to *NotebookFile_SdkV2) SyncFieldsDuringRead(ctx context.Context, from NotebookFile_SdkV2) {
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
}

func (m NotebookFile_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["comment"] = attrs["comment"].SetOptional()
	attrs["id"] = attrs["id"].SetOptional()
	attrs["name"] = attrs["name"].SetOptional()
	attrs["share"] = attrs["share"].SetOptional()
	attrs["share_id"] = attrs["share_id"].SetOptional()
	attrs["tags"] = attrs["tags"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in NotebookFile.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m NotebookFile_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"tags": reflect.TypeFor[catalog_tf.TagKeyValue_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, NotebookFile_SdkV2
// only implements ToObjectValue() and Type().
func (m NotebookFile_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"comment":  m.Comment,
			"id":       m.Id,
			"name":     m.Name,
			"share":    m.Share,
			"share_id": m.ShareId,
			"tags":     m.Tags,
		})
}

// Type implements basetypes.ObjectValuable.
func (m NotebookFile_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"comment":  types.StringType,
			"id":       types.StringType,
			"name":     types.StringType,
			"share":    types.StringType,
			"share_id": types.StringType,
			"tags": basetypes.ListType{
				ElemType: catalog_tf.TagKeyValue_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetTags returns the value of the Tags field in NotebookFile_SdkV2 as
// a slice of catalog_tf.TagKeyValue_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *NotebookFile_SdkV2) GetTags(ctx context.Context) ([]catalog_tf.TagKeyValue_SdkV2, bool) {
	if m.Tags.IsNull() || m.Tags.IsUnknown() {
		return nil, false
	}
	var v []catalog_tf.TagKeyValue_SdkV2
	d := m.Tags.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetTags sets the value of the Tags field in NotebookFile_SdkV2.
func (m *NotebookFile_SdkV2) SetTags(ctx context.Context, v []catalog_tf.TagKeyValue_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["tags"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Tags = types.ListValueMust(t, vs)
}

// Specifies the policy to use for validating OIDC claims in your federated
// tokens from Delta Sharing Clients. Refer to
// https://docs.databricks.com/en/delta-sharing/create-recipient-oidc-fed for
// more details.
type OidcFederationPolicy_SdkV2 struct {
	// The allowed token audiences, as specified in the 'aud' claim of federated
	// tokens. The audience identifier is intended to represent the recipient of
	// the token. Can be any non-empty string value. As long as the audience in
	// the token matches at least one audience in the policy,
	Audiences types.List `tfsdk:"audiences"`
	// The required token issuer, as specified in the 'iss' claim of federated
	// tokens.
	Issuer types.String `tfsdk:"issuer"`
	// The required token subject, as specified in the subject claim of
	// federated tokens. The subject claim identifies the identity of the user
	// or machine accessing the resource. Examples for Entra ID (AAD): - U2M
	// flow (group access): If the subject claim is `groups`, this must be the
	// Object ID of the group in Entra ID. - U2M flow (user access): If the
	// subject claim is `oid`, this must be the Object ID of the user in Entra
	// ID. - M2M flow (OAuth App access): If the subject claim is `azp`, this
	// must be the client ID of the OAuth app registered in Entra ID.
	Subject types.String `tfsdk:"subject"`
	// The claim that contains the subject of the token. Depending on the
	// identity provider and the use case (U2M or M2M), this can vary: - For
	// Entra ID (AAD): * U2M flow (group access): Use `groups`. * U2M flow (user
	// access): Use `oid`. * M2M flow (OAuth App access): Use `azp`. - For other
	// IdPs, refer to the specific IdP documentation.
	//
	// Supported `subject_claim` values are: - `oid`: Object ID of the user. -
	// `azp`: Client ID of the OAuth app. - `groups`: Object ID of the group. -
	// `sub`: Subject identifier for other use cases.
	SubjectClaim types.String `tfsdk:"subject_claim"`
}

func (to *OidcFederationPolicy_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from OidcFederationPolicy_SdkV2) {
	if !from.Audiences.IsNull() && !from.Audiences.IsUnknown() && to.Audiences.IsNull() && len(from.Audiences.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Audiences, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Audiences = from.Audiences
	}
}

func (to *OidcFederationPolicy_SdkV2) SyncFieldsDuringRead(ctx context.Context, from OidcFederationPolicy_SdkV2) {
	if !from.Audiences.IsNull() && !from.Audiences.IsUnknown() && to.Audiences.IsNull() && len(from.Audiences.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Audiences, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Audiences = from.Audiences
	}
}

func (m OidcFederationPolicy_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["audiences"] = attrs["audiences"].SetOptional()
	attrs["issuer"] = attrs["issuer"].SetRequired()
	attrs["subject"] = attrs["subject"].SetRequired()
	attrs["subject_claim"] = attrs["subject_claim"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in OidcFederationPolicy.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m OidcFederationPolicy_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"audiences": reflect.TypeFor[types.String](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, OidcFederationPolicy_SdkV2
// only implements ToObjectValue() and Type().
func (m OidcFederationPolicy_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"audiences":     m.Audiences,
			"issuer":        m.Issuer,
			"subject":       m.Subject,
			"subject_claim": m.SubjectClaim,
		})
}

// Type implements basetypes.ObjectValuable.
func (m OidcFederationPolicy_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"audiences": basetypes.ListType{
				ElemType: types.StringType,
			},
			"issuer":        types.StringType,
			"subject":       types.StringType,
			"subject_claim": types.StringType,
		},
	}
}

// GetAudiences returns the value of the Audiences field in OidcFederationPolicy_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *OidcFederationPolicy_SdkV2) GetAudiences(ctx context.Context) ([]types.String, bool) {
	if m.Audiences.IsNull() || m.Audiences.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.Audiences.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetAudiences sets the value of the Audiences field in OidcFederationPolicy_SdkV2.
func (m *OidcFederationPolicy_SdkV2) SetAudiences(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["audiences"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Audiences = types.ListValueMust(t, vs)
}

type Partition_SdkV2 struct {
	// An array of partition values. A row belongs to the partition when it
	// matches every value in the array, and each `name` must appear at most
	// once in the array.
	Values types.List `tfsdk:"value"`
}

func (to *Partition_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from Partition_SdkV2) {
	if !from.Values.IsNull() && !from.Values.IsUnknown() && to.Values.IsNull() && len(from.Values.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Values, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Values = from.Values
	}
	if !from.Values.IsNull() && !from.Values.IsUnknown() {
		if toValues, ok := to.GetValues(ctx); ok {
			if fromValues, ok := from.GetValues(ctx); ok {
				// Recursively sync the fields of each Values element by position.
				for i := range toValues {
					if i < len(fromValues) {
						toValues[i].SyncFieldsDuringCreateOrUpdate(ctx, fromValues[i])
					}
				}
				to.SetValues(ctx, toValues)
			}
		}
	}
}

func (to *Partition_SdkV2) SyncFieldsDuringRead(ctx context.Context, from Partition_SdkV2) {
	if !from.Values.IsNull() && !from.Values.IsUnknown() && to.Values.IsNull() && len(from.Values.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Values, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Values = from.Values
	}
	if !from.Values.IsNull() && !from.Values.IsUnknown() {
		if toValues, ok := to.GetValues(ctx); ok {
			if fromValues, ok := from.GetValues(ctx); ok {
				for i := range toValues {
					if i < len(fromValues) {
						toValues[i].SyncFieldsDuringRead(ctx, fromValues[i])
					}
				}
				to.SetValues(ctx, toValues)
			}
		}
	}
}

func (m Partition_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["value"] = attrs["value"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in Partition.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m Partition_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"value": reflect.TypeFor[PartitionValue_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, Partition_SdkV2
// only implements ToObjectValue() and Type().
func (m Partition_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"value": m.Values,
		})
}

// Type implements basetypes.ObjectValuable.
func (m Partition_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"value": basetypes.ListType{
				ElemType: PartitionValue_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetValues returns the value of the Values field in Partition_SdkV2 as
// a slice of PartitionValue_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *Partition_SdkV2) GetValues(ctx context.Context) ([]PartitionValue_SdkV2, bool) {
	if m.Values.IsNull() || m.Values.IsUnknown() {
		return nil, false
	}
	var v []PartitionValue_SdkV2
	d := m.Values.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetValues sets the value of the Values field in Partition_SdkV2.
func (m *Partition_SdkV2) SetValues(ctx context.Context, v []PartitionValue_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["value"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Values = types.ListValueMust(t, vs)
}

type PartitionValue_SdkV2 struct {
	// The name of the partition column.
	Name types.String `tfsdk:"name"`
	// The operator to apply for the value. **EQUAL** matches the partition
	// value exactly; **LIKE** matches it against a SQL `LIKE` pattern; **IN**
	// matches any of `in_values`.
	Op types.String `tfsdk:"op"`
	// The key of a Delta Sharing recipient's property. For example
	// "databricks-account-id". When this field is set, fields `value` and
	// `in_values` can not be set.
	RecipientPropertyKey types.String `tfsdk:"recipient_property_key"`
	// The value of the partition column. For **EQUAL** and **LIKE**, an unset
	// value means `null`. When this field is set, fields
	// `recipient_property_key` and `in_values` can not be set.
	Value types.String `tfsdk:"value"`
}

func (to *PartitionValue_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from PartitionValue_SdkV2) {
}

func (to *PartitionValue_SdkV2) SyncFieldsDuringRead(ctx context.Context, from PartitionValue_SdkV2) {
}

func (m PartitionValue_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["name"] = attrs["name"].SetOptional()
	attrs["op"] = attrs["op"].SetOptional()
	attrs["recipient_property_key"] = attrs["recipient_property_key"].SetOptional()
	attrs["value"] = attrs["value"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in PartitionValue.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m PartitionValue_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, PartitionValue_SdkV2
// only implements ToObjectValue() and Type().
func (m PartitionValue_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"name":                   m.Name,
			"op":                     m.Op,
			"recipient_property_key": m.RecipientPropertyKey,
			"value":                  m.Value,
		})
}

// Type implements basetypes.ObjectValuable.
func (m PartitionValue_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"name":                   types.StringType,
			"op":                     types.StringType,
			"recipient_property_key": types.StringType,
			"value":                  types.StringType,
		},
	}
}

type PermissionsChange_SdkV2 struct {
	// The set of privileges to add.
	Add types.List `tfsdk:"add"`
	// The principal whose privileges we are changing.
	Principal types.String `tfsdk:"principal"`
	// The set of privileges to remove.
	Remove types.List `tfsdk:"remove"`
}

func (to *PermissionsChange_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from PermissionsChange_SdkV2) {
	if !from.Add.IsNull() && !from.Add.IsUnknown() && to.Add.IsNull() && len(from.Add.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Add, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Add = from.Add
	}
	if !from.Remove.IsNull() && !from.Remove.IsUnknown() && to.Remove.IsNull() && len(from.Remove.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Remove, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Remove = from.Remove
	}
}

func (to *PermissionsChange_SdkV2) SyncFieldsDuringRead(ctx context.Context, from PermissionsChange_SdkV2) {
	if !from.Add.IsNull() && !from.Add.IsUnknown() && to.Add.IsNull() && len(from.Add.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Add, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Add = from.Add
	}
	if !from.Remove.IsNull() && !from.Remove.IsUnknown() && to.Remove.IsNull() && len(from.Remove.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Remove, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Remove = from.Remove
	}
}

func (m PermissionsChange_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["add"] = attrs["add"].SetOptional()
	attrs["principal"] = attrs["principal"].SetOptional()
	attrs["remove"] = attrs["remove"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in PermissionsChange.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m PermissionsChange_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"add":    reflect.TypeFor[types.String](),
		"remove": reflect.TypeFor[types.String](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, PermissionsChange_SdkV2
// only implements ToObjectValue() and Type().
func (m PermissionsChange_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"add":       m.Add,
			"principal": m.Principal,
			"remove":    m.Remove,
		})
}

// Type implements basetypes.ObjectValuable.
func (m PermissionsChange_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"add": basetypes.ListType{
				ElemType: types.StringType,
			},
			"principal": types.StringType,
			"remove": basetypes.ListType{
				ElemType: types.StringType,
			},
		},
	}
}

// GetAdd returns the value of the Add field in PermissionsChange_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *PermissionsChange_SdkV2) GetAdd(ctx context.Context) ([]types.String, bool) {
	if m.Add.IsNull() || m.Add.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.Add.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetAdd sets the value of the Add field in PermissionsChange_SdkV2.
func (m *PermissionsChange_SdkV2) SetAdd(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["add"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Add = types.ListValueMust(t, vs)
}

// GetRemove returns the value of the Remove field in PermissionsChange_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *PermissionsChange_SdkV2) GetRemove(ctx context.Context) ([]types.String, bool) {
	if m.Remove.IsNull() || m.Remove.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.Remove.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetRemove sets the value of the Remove field in PermissionsChange_SdkV2.
func (m *PermissionsChange_SdkV2) SetRemove(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["remove"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Remove = types.ListValueMust(t, vs)
}

type PrivilegeAssignment_SdkV2 struct {
	// The principal (user email address or group name).
	Principal types.String `tfsdk:"principal"`
	// The privileges assigned to the principal.
	Privileges types.List `tfsdk:"privileges"`
}

func (to *PrivilegeAssignment_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from PrivilegeAssignment_SdkV2) {
	if !from.Privileges.IsNull() && !from.Privileges.IsUnknown() && to.Privileges.IsNull() && len(from.Privileges.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Privileges, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Privileges = from.Privileges
	}
}

func (to *PrivilegeAssignment_SdkV2) SyncFieldsDuringRead(ctx context.Context, from PrivilegeAssignment_SdkV2) {
	if !from.Privileges.IsNull() && !from.Privileges.IsUnknown() && to.Privileges.IsNull() && len(from.Privileges.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Privileges, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Privileges = from.Privileges
	}
}

func (m PrivilegeAssignment_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["principal"] = attrs["principal"].SetOptional()
	attrs["privileges"] = attrs["privileges"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in PrivilegeAssignment.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m PrivilegeAssignment_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"privileges": reflect.TypeFor[types.String](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, PrivilegeAssignment_SdkV2
// only implements ToObjectValue() and Type().
func (m PrivilegeAssignment_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"principal":  m.Principal,
			"privileges": m.Privileges,
		})
}

// Type implements basetypes.ObjectValuable.
func (m PrivilegeAssignment_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"principal": types.StringType,
			"privileges": basetypes.ListType{
				ElemType: types.StringType,
			},
		},
	}
}

// GetPrivileges returns the value of the Privileges field in PrivilegeAssignment_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *PrivilegeAssignment_SdkV2) GetPrivileges(ctx context.Context) ([]types.String, bool) {
	if m.Privileges.IsNull() || m.Privileges.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.Privileges.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetPrivileges sets the value of the Privileges field in PrivilegeAssignment_SdkV2.
func (m *PrivilegeAssignment_SdkV2) SetPrivileges(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["privileges"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Privileges = types.ListValueMust(t, vs)
}

type ProviderInfo_SdkV2 struct {
	AuthenticationType types.String `tfsdk:"authentication_type"`
	// Cloud vendor of the provider's UC metastore. This field is only present
	// when the __authentication_type__ is **DATABRICKS**.
	Cloud types.String `tfsdk:"cloud"`
	// Description about the provider.
	Comment types.String `tfsdk:"comment"`
	// Time at which this Provider was created, in epoch milliseconds.
	CreatedAt types.Int64 `tfsdk:"created_at"`
	// Username of Provider creator.
	CreatedBy types.String `tfsdk:"created_by"`
	// The global UC metastore id of the data provider. This field is only
	// present when the __authentication_type__ is **DATABRICKS**. The
	// identifier is of format __cloud__:__region__:__metastore-uuid__.
	DataProviderGlobalMetastoreId types.String `tfsdk:"data_provider_global_metastore_id"`
	// Provider-level SecureConnect status for this recipient, from the last
	// asynchronous computation of the provider's settings. Share- and
	// table-level settings are not reflected. May lag provider-side changes.
	// Set only for Databricks-to-Databricks providers, and unset until first
	// computed.
	EffectiveSecureConnectEnablement types.String `tfsdk:"effective_secure_connect_enablement"`
	// UUID of the provider's UC metastore. This field is only present when the
	// __authentication_type__ is **DATABRICKS**.
	MetastoreId types.String `tfsdk:"metastore_id"`
	// The name of the Provider.
	Name types.String `tfsdk:"name"`
	// Username of Provider owner.
	Owner types.String `tfsdk:"owner"`
	// The recipient profile. This field is only present when the
	// authentication_type is `TOKEN` or `OAUTH_CLIENT_CREDENTIALS`.
	RecipientProfile types.List `tfsdk:"recipient_profile"`
	// This field is required when the __authentication_type__ is **TOKEN**,
	// **OAUTH_CLIENT_CREDENTIALS** or not provided.
	RecipientProfileStr types.String `tfsdk:"recipient_profile_str"`
	// Cloud region of the provider's UC metastore. This field is only present
	// when the __authentication_type__ is **DATABRICKS**.
	Region types.String `tfsdk:"region"`
	// Time at which this Provider was created, in epoch milliseconds.
	UpdatedAt types.Int64 `tfsdk:"updated_at"`
	// Username of user who last modified Provider.
	UpdatedBy types.String `tfsdk:"updated_by"`
}

func (to *ProviderInfo_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ProviderInfo_SdkV2) {
	if !from.RecipientProfile.IsNull() && !from.RecipientProfile.IsUnknown() {
		if toRecipientProfile, ok := to.GetRecipientProfile(ctx); ok {
			if fromRecipientProfile, ok := from.GetRecipientProfile(ctx); ok {
				// Recursively sync the fields of RecipientProfile
				toRecipientProfile.SyncFieldsDuringCreateOrUpdate(ctx, fromRecipientProfile)
				to.SetRecipientProfile(ctx, toRecipientProfile)
			}
		}
	}
}

func (to *ProviderInfo_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ProviderInfo_SdkV2) {
	if !from.RecipientProfile.IsNull() && !from.RecipientProfile.IsUnknown() {
		if toRecipientProfile, ok := to.GetRecipientProfile(ctx); ok {
			if fromRecipientProfile, ok := from.GetRecipientProfile(ctx); ok {
				toRecipientProfile.SyncFieldsDuringRead(ctx, fromRecipientProfile)
				to.SetRecipientProfile(ctx, toRecipientProfile)
			}
		}
	}
}

func (m ProviderInfo_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["authentication_type"] = attrs["authentication_type"].SetOptional()
	attrs["cloud"] = attrs["cloud"].SetComputed()
	attrs["comment"] = attrs["comment"].SetOptional()
	attrs["created_at"] = attrs["created_at"].SetComputed()
	attrs["created_by"] = attrs["created_by"].SetComputed()
	attrs["data_provider_global_metastore_id"] = attrs["data_provider_global_metastore_id"].SetOptional()
	attrs["effective_secure_connect_enablement"] = attrs["effective_secure_connect_enablement"].SetComputed()
	attrs["metastore_id"] = attrs["metastore_id"].SetComputed()
	attrs["name"] = attrs["name"].SetOptional()
	attrs["owner"] = attrs["owner"].SetOptional()
	attrs["recipient_profile"] = attrs["recipient_profile"].SetOptional()
	attrs["recipient_profile"] = attrs["recipient_profile"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["recipient_profile_str"] = attrs["recipient_profile_str"].SetOptional()
	attrs["region"] = attrs["region"].SetComputed()
	attrs["updated_at"] = attrs["updated_at"].SetComputed()
	attrs["updated_by"] = attrs["updated_by"].SetComputed()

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
	return map[string]reflect.Type{
		"recipient_profile": reflect.TypeFor[RecipientProfile_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ProviderInfo_SdkV2
// only implements ToObjectValue() and Type().
func (m ProviderInfo_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"authentication_type":                 m.AuthenticationType,
			"cloud":                               m.Cloud,
			"comment":                             m.Comment,
			"created_at":                          m.CreatedAt,
			"created_by":                          m.CreatedBy,
			"data_provider_global_metastore_id":   m.DataProviderGlobalMetastoreId,
			"effective_secure_connect_enablement": m.EffectiveSecureConnectEnablement,
			"metastore_id":                        m.MetastoreId,
			"name":                                m.Name,
			"owner":                               m.Owner,
			"recipient_profile":                   m.RecipientProfile,
			"recipient_profile_str":               m.RecipientProfileStr,
			"region":                              m.Region,
			"updated_at":                          m.UpdatedAt,
			"updated_by":                          m.UpdatedBy,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ProviderInfo_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"authentication_type":                 types.StringType,
			"cloud":                               types.StringType,
			"comment":                             types.StringType,
			"created_at":                          types.Int64Type,
			"created_by":                          types.StringType,
			"data_provider_global_metastore_id":   types.StringType,
			"effective_secure_connect_enablement": types.StringType,
			"metastore_id":                        types.StringType,
			"name":                                types.StringType,
			"owner":                               types.StringType,
			"recipient_profile": basetypes.ListType{
				ElemType: RecipientProfile_SdkV2{}.Type(ctx),
			},
			"recipient_profile_str": types.StringType,
			"region":                types.StringType,
			"updated_at":            types.Int64Type,
			"updated_by":            types.StringType,
		},
	}
}

// GetRecipientProfile returns the value of the RecipientProfile field in ProviderInfo_SdkV2 as
// a RecipientProfile_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *ProviderInfo_SdkV2) GetRecipientProfile(ctx context.Context) (RecipientProfile_SdkV2, bool) {
	var e RecipientProfile_SdkV2
	if m.RecipientProfile.IsNull() || m.RecipientProfile.IsUnknown() {
		return e, false
	}
	var v []RecipientProfile_SdkV2
	d := m.RecipientProfile.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetRecipientProfile sets the value of the RecipientProfile field in ProviderInfo_SdkV2.
func (m *ProviderInfo_SdkV2) SetRecipientProfile(ctx context.Context, v RecipientProfile_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["recipient_profile"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.RecipientProfile = types.ListValueMust(t, vs)
}

type ProviderShare_SdkV2 struct {
	// The name of the Provider Share.
	Name types.String `tfsdk:"name"`
}

func (to *ProviderShare_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ProviderShare_SdkV2) {
}

func (to *ProviderShare_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ProviderShare_SdkV2) {
}

func (m ProviderShare_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["name"] = attrs["name"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ProviderShare.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ProviderShare_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ProviderShare_SdkV2
// only implements ToObjectValue() and Type().
func (m ProviderShare_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"name": m.Name,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ProviderShare_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"name": types.StringType,
		},
	}
}

// Global distribution freshness of one received asset in the caller's metastore
// region.
type ProviderShareAssetGlobalDistributionStatus_SdkV2 struct {
	// Type of the shared asset, for example "TABLE" or "VIEW".
	DataObjectType types.String `tfsdk:"data_object_type"`
	// Completion time of the last successful copy to the region; unset for a
	// view that reads no tables. For a view, the oldest last_replicated_time
	// among its base tables, which are copied independently, so this is a lower
	// bound rather than a consistent snapshot.
	LastReplicatedTime timetypes.RFC3339 `tfsdk:"last_replicated_time"`
	// The name the asset is shared as within the share, for example
	// "schema.table".
	SharedAs types.String `tfsdk:"shared_as"`
	// Where the asset stands in Global Distribution for the caller's region.
	State types.String `tfsdk:"state"`
}

func (to *ProviderShareAssetGlobalDistributionStatus_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ProviderShareAssetGlobalDistributionStatus_SdkV2) {
}

func (to *ProviderShareAssetGlobalDistributionStatus_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ProviderShareAssetGlobalDistributionStatus_SdkV2) {
}

func (m ProviderShareAssetGlobalDistributionStatus_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["data_object_type"] = attrs["data_object_type"].SetComputed()
	attrs["last_replicated_time"] = attrs["last_replicated_time"].SetComputed()
	attrs["shared_as"] = attrs["shared_as"].SetComputed()
	attrs["state"] = attrs["state"].SetComputed()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ProviderShareAssetGlobalDistributionStatus.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ProviderShareAssetGlobalDistributionStatus_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ProviderShareAssetGlobalDistributionStatus_SdkV2
// only implements ToObjectValue() and Type().
func (m ProviderShareAssetGlobalDistributionStatus_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"data_object_type":     m.DataObjectType,
			"last_replicated_time": m.LastReplicatedTime,
			"shared_as":            m.SharedAs,
			"state":                m.State,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ProviderShareAssetGlobalDistributionStatus_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"data_object_type":     types.StringType,
			"last_replicated_time": timetypes.RFC3339{}.Type(ctx),
			"shared_as":            types.StringType,
			"state":                types.StringType,
		},
	}
}

// A recipient is the party that a provider shares data with through Delta
// Sharing. A recipient with the **DATABRICKS** authentication type is
// identified by the global metastore ID of its Unity Catalog metastore
// (Databricks-to-Databricks sharing). A recipient with the **TOKEN**
// authentication type receives an activation link to download a credential file
// with a bearer token (open sharing). A recipient with the **OIDC_FEDERATION**
// authentication type authenticates with short-lived OIDC tokens from its own
// identity provider, validated by the recipient's federation policies (open
// sharing).
type RecipientInfo_SdkV2 struct {
	// A boolean status field showing whether the Recipient's activation URL has
	// been exercised or not.
	Activated types.Bool `tfsdk:"activated"`
	// Full activation url to retrieve the access token. It will be empty if the
	// token is already retrieved.
	ActivationUrl types.String `tfsdk:"activation_url"`
	// Authentication types the invitee may choose from when activating. Each
	// value must be **TOKEN** or **DATABRICKS**. Empty allows both. This field
	// is only present when the __authentication_type__ is **EMAIL**.
	AllowedAcceptanceTypes types.List `tfsdk:"allowed_acceptance_types"`
	// Optional allowlist of the data recipient's global metastore IDs permitted
	// to accept the invite with the DATABRICKS acceptance type. Each ID is of
	// the form __cloud__:__region__:__metastore-uuid__. Empty means any
	// metastore is allowed. It has no effect when __allowed_acceptance_types__
	// doesn't allow **DATABRICKS**. This field is only present when the
	// __authentication_type__ is **EMAIL**.
	AllowedDataRecipientGlobalMetastoreIds types.List `tfsdk:"allowed_data_recipient_global_metastore_ids"`
	// Authentication type that the recipient uses to access shared data. The
	// type is set when the recipient is created and cannot be changed
	// afterwards.
	AuthenticationType types.String `tfsdk:"authentication_type"`
	// Cloud vendor of the recipient's Unity Catalog Metastore. This field is
	// only present when the __authentication_type__ is **DATABRICKS**.
	Cloud types.String `tfsdk:"cloud"`
	// Description about the recipient.
	Comment types.String `tfsdk:"comment"`
	// Time at which this recipient was created, in epoch milliseconds.
	CreatedAt types.Int64 `tfsdk:"created_at"`
	// Username of recipient creator.
	CreatedBy types.String `tfsdk:"created_by"`
	// The global Unity Catalog metastore id provided by the data recipient.
	// This field is only present when the __authentication_type__ is
	// **DATABRICKS**. The identifier is of format
	// __cloud__:__region__:__metastore-uuid__.
	DataRecipientGlobalMetastoreId types.String `tfsdk:"data_recipient_global_metastore_id"`
	// The invited email address. Required when the __authentication_type__ is
	// **EMAIL**, and only present for those recipients.
	Email types.String `tfsdk:"email"`
	// Expiration timestamp of the token, in epoch milliseconds.
	ExpirationTime types.Int64 `tfsdk:"expiration_time"`
	// Unique identifier of the recipient.
	Id types.String `tfsdk:"id"`
	// IP addresses from which a recipient with the **TOKEN** or
	// **OIDC_FEDERATION** authentication type can access shared data. For a
	// **TOKEN** recipient, the list also restricts where the token can be
	// activated. Access is allowed from any IP address when the list is not
	// set. On update, the provided list replaces the existing one, and an empty
	// list removes the restriction. The list cannot be set when the
	// __authentication_type__ is **DATABRICKS**.
	IpAccessList types.List `tfsdk:"ip_access_list"`
	// Unique identifier of recipient's Unity Catalog Metastore. This field is
	// only present when the __authentication_type__ is **DATABRICKS**.
	MetastoreId types.String `tfsdk:"metastore_id"`
	// Name of Recipient.
	Name types.String `tfsdk:"name"`
	// Username of the recipient owner. When omitted on create, the caller
	// becomes the owner.
	Owner types.String `tfsdk:"owner"`
	// Recipient properties as map of string key-value pairs. When provided in
	// update request, the specified properties will override the existing
	// properties. To add and remove properties, one would need to perform a
	// read-modify-write.
	PropertiesKvpairs types.List `tfsdk:"properties_kvpairs"`
	// Cloud region of the recipient's Unity Catalog Metastore. This field is
	// only present when the __authentication_type__ is **DATABRICKS**.
	Region types.String `tfsdk:"region"`
	// The recipient-level SecureConnect setting. Share-level settings can
	// override it. If unset at creation and the metastore's
	// `delta_sharing_secure_connect_enablement` is `NEW_RECIPIENTS_ENABLED`, it
	// is set to `ENABLED`; otherwise it stays unset, which means disabled.
	// Clean room recipients are created without it and follow the metastore's
	// `clean_room_secure_connect_enablement`; setting `ENABLED` later opts a
	// clean room recipient in, but `DISABLED` does not opt it out. Has no
	// effect, and is returned unset, for accounts where this setting is not
	// supported.
	SecureConnectEnablement types.String `tfsdk:"secure_connect_enablement"`
	// The one-time sharing code provided by the data recipient. This field is
	// only present when the __authentication_type__ is **DATABRICKS**.
	SharingCode types.String `tfsdk:"sharing_code"`
	// Bearer tokens issued to the recipient. This field is only present when
	// the __authentication_type__ is **TOKEN**.
	Tokens types.List `tfsdk:"tokens"`
	// Time at which the recipient was updated, in epoch milliseconds.
	UpdatedAt types.Int64 `tfsdk:"updated_at"`
	// Username of recipient updater.
	UpdatedBy types.String `tfsdk:"updated_by"`
}

func (to *RecipientInfo_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from RecipientInfo_SdkV2) {
	if !from.AllowedAcceptanceTypes.IsNull() && !from.AllowedAcceptanceTypes.IsUnknown() && to.AllowedAcceptanceTypes.IsNull() && len(from.AllowedAcceptanceTypes.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for AllowedAcceptanceTypes, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.AllowedAcceptanceTypes = from.AllowedAcceptanceTypes
	}
	if !from.AllowedDataRecipientGlobalMetastoreIds.IsNull() && !from.AllowedDataRecipientGlobalMetastoreIds.IsUnknown() && to.AllowedDataRecipientGlobalMetastoreIds.IsNull() && len(from.AllowedDataRecipientGlobalMetastoreIds.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for AllowedDataRecipientGlobalMetastoreIds, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.AllowedDataRecipientGlobalMetastoreIds = from.AllowedDataRecipientGlobalMetastoreIds
	}
	if !from.IpAccessList.IsNull() && !from.IpAccessList.IsUnknown() {
		if toIpAccessList, ok := to.GetIpAccessList(ctx); ok {
			if fromIpAccessList, ok := from.GetIpAccessList(ctx); ok {
				// Recursively sync the fields of IpAccessList
				toIpAccessList.SyncFieldsDuringCreateOrUpdate(ctx, fromIpAccessList)
				to.SetIpAccessList(ctx, toIpAccessList)
			}
		}
	}
	if !from.PropertiesKvpairs.IsNull() && !from.PropertiesKvpairs.IsUnknown() {
		if toPropertiesKvpairs, ok := to.GetPropertiesKvpairs(ctx); ok {
			if fromPropertiesKvpairs, ok := from.GetPropertiesKvpairs(ctx); ok {
				// Recursively sync the fields of PropertiesKvpairs
				toPropertiesKvpairs.SyncFieldsDuringCreateOrUpdate(ctx, fromPropertiesKvpairs)
				to.SetPropertiesKvpairs(ctx, toPropertiesKvpairs)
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

func (to *RecipientInfo_SdkV2) SyncFieldsDuringRead(ctx context.Context, from RecipientInfo_SdkV2) {
	if !from.AllowedAcceptanceTypes.IsNull() && !from.AllowedAcceptanceTypes.IsUnknown() && to.AllowedAcceptanceTypes.IsNull() && len(from.AllowedAcceptanceTypes.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for AllowedAcceptanceTypes, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.AllowedAcceptanceTypes = from.AllowedAcceptanceTypes
	}
	if !from.AllowedDataRecipientGlobalMetastoreIds.IsNull() && !from.AllowedDataRecipientGlobalMetastoreIds.IsUnknown() && to.AllowedDataRecipientGlobalMetastoreIds.IsNull() && len(from.AllowedDataRecipientGlobalMetastoreIds.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for AllowedDataRecipientGlobalMetastoreIds, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.AllowedDataRecipientGlobalMetastoreIds = from.AllowedDataRecipientGlobalMetastoreIds
	}
	if !from.IpAccessList.IsNull() && !from.IpAccessList.IsUnknown() {
		if toIpAccessList, ok := to.GetIpAccessList(ctx); ok {
			if fromIpAccessList, ok := from.GetIpAccessList(ctx); ok {
				toIpAccessList.SyncFieldsDuringRead(ctx, fromIpAccessList)
				to.SetIpAccessList(ctx, toIpAccessList)
			}
		}
	}
	if !from.PropertiesKvpairs.IsNull() && !from.PropertiesKvpairs.IsUnknown() {
		if toPropertiesKvpairs, ok := to.GetPropertiesKvpairs(ctx); ok {
			if fromPropertiesKvpairs, ok := from.GetPropertiesKvpairs(ctx); ok {
				toPropertiesKvpairs.SyncFieldsDuringRead(ctx, fromPropertiesKvpairs)
				to.SetPropertiesKvpairs(ctx, toPropertiesKvpairs)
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

func (m RecipientInfo_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["activated"] = attrs["activated"].SetComputed()
	attrs["activation_url"] = attrs["activation_url"].SetComputed()
	attrs["allowed_acceptance_types"] = attrs["allowed_acceptance_types"].SetOptional()
	attrs["allowed_acceptance_types"] = attrs["allowed_acceptance_types"].(tfschema.ListAttributeBuilder).AddPlanModifier(listplanmodifier.RequiresReplace()).(tfschema.AttributeBuilder)
	attrs["allowed_data_recipient_global_metastore_ids"] = attrs["allowed_data_recipient_global_metastore_ids"].SetOptional()
	attrs["allowed_data_recipient_global_metastore_ids"] = attrs["allowed_data_recipient_global_metastore_ids"].(tfschema.ListAttributeBuilder).AddPlanModifier(listplanmodifier.RequiresReplace()).(tfschema.AttributeBuilder)
	attrs["authentication_type"] = attrs["authentication_type"].SetOptional()
	attrs["cloud"] = attrs["cloud"].SetComputed()
	attrs["comment"] = attrs["comment"].SetOptional()
	attrs["created_at"] = attrs["created_at"].SetComputed()
	attrs["created_by"] = attrs["created_by"].SetComputed()
	attrs["data_recipient_global_metastore_id"] = attrs["data_recipient_global_metastore_id"].SetOptional()
	attrs["email"] = attrs["email"].SetOptional()
	attrs["email"] = attrs["email"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.RequiresReplace()).(tfschema.AttributeBuilder)
	attrs["expiration_time"] = attrs["expiration_time"].SetOptional()
	attrs["id"] = attrs["id"].SetComputed()
	attrs["ip_access_list"] = attrs["ip_access_list"].SetOptional()
	attrs["ip_access_list"] = attrs["ip_access_list"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["metastore_id"] = attrs["metastore_id"].SetComputed()
	attrs["name"] = attrs["name"].SetOptional()
	attrs["owner"] = attrs["owner"].SetOptional()
	attrs["properties_kvpairs"] = attrs["properties_kvpairs"].SetOptional()
	attrs["properties_kvpairs"] = attrs["properties_kvpairs"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["region"] = attrs["region"].SetComputed()
	attrs["secure_connect_enablement"] = attrs["secure_connect_enablement"].SetOptional()
	attrs["sharing_code"] = attrs["sharing_code"].SetOptional()
	attrs["tokens"] = attrs["tokens"].SetComputed()
	attrs["updated_at"] = attrs["updated_at"].SetComputed()
	attrs["updated_by"] = attrs["updated_by"].SetComputed()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in RecipientInfo.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m RecipientInfo_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"allowed_acceptance_types":                    reflect.TypeFor[types.String](),
		"allowed_data_recipient_global_metastore_ids": reflect.TypeFor[types.String](),
		"ip_access_list":                              reflect.TypeFor[IpAccessList_SdkV2](),
		"properties_kvpairs":                          reflect.TypeFor[SecurablePropertiesKvPairs_SdkV2](),
		"tokens":                                      reflect.TypeFor[RecipientTokenInfo_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, RecipientInfo_SdkV2
// only implements ToObjectValue() and Type().
func (m RecipientInfo_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"activated":                m.Activated,
			"activation_url":           m.ActivationUrl,
			"allowed_acceptance_types": m.AllowedAcceptanceTypes,
			"allowed_data_recipient_global_metastore_ids": m.AllowedDataRecipientGlobalMetastoreIds,
			"authentication_type":                         m.AuthenticationType,
			"cloud":                                       m.Cloud,
			"comment":                                     m.Comment,
			"created_at":                                  m.CreatedAt,
			"created_by":                                  m.CreatedBy,
			"data_recipient_global_metastore_id":          m.DataRecipientGlobalMetastoreId,
			"email":                                       m.Email,
			"expiration_time":                             m.ExpirationTime,
			"id":                                          m.Id,
			"ip_access_list":                              m.IpAccessList,
			"metastore_id":                                m.MetastoreId,
			"name":                                        m.Name,
			"owner":                                       m.Owner,
			"properties_kvpairs":                          m.PropertiesKvpairs,
			"region":                                      m.Region,
			"secure_connect_enablement":                   m.SecureConnectEnablement,
			"sharing_code":                                m.SharingCode,
			"tokens":                                      m.Tokens,
			"updated_at":                                  m.UpdatedAt,
			"updated_by":                                  m.UpdatedBy,
		})
}

// Type implements basetypes.ObjectValuable.
func (m RecipientInfo_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"activated":      types.BoolType,
			"activation_url": types.StringType,
			"allowed_acceptance_types": basetypes.ListType{
				ElemType: types.StringType,
			},
			"allowed_data_recipient_global_metastore_ids": basetypes.ListType{
				ElemType: types.StringType,
			},
			"authentication_type":                types.StringType,
			"cloud":                              types.StringType,
			"comment":                            types.StringType,
			"created_at":                         types.Int64Type,
			"created_by":                         types.StringType,
			"data_recipient_global_metastore_id": types.StringType,
			"email":                              types.StringType,
			"expiration_time":                    types.Int64Type,
			"id":                                 types.StringType,
			"ip_access_list": basetypes.ListType{
				ElemType: IpAccessList_SdkV2{}.Type(ctx),
			},
			"metastore_id": types.StringType,
			"name":         types.StringType,
			"owner":        types.StringType,
			"properties_kvpairs": basetypes.ListType{
				ElemType: SecurablePropertiesKvPairs_SdkV2{}.Type(ctx),
			},
			"region":                    types.StringType,
			"secure_connect_enablement": types.StringType,
			"sharing_code":              types.StringType,
			"tokens": basetypes.ListType{
				ElemType: RecipientTokenInfo_SdkV2{}.Type(ctx),
			},
			"updated_at": types.Int64Type,
			"updated_by": types.StringType,
		},
	}
}

// GetAllowedAcceptanceTypes returns the value of the AllowedAcceptanceTypes field in RecipientInfo_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *RecipientInfo_SdkV2) GetAllowedAcceptanceTypes(ctx context.Context) ([]types.String, bool) {
	if m.AllowedAcceptanceTypes.IsNull() || m.AllowedAcceptanceTypes.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.AllowedAcceptanceTypes.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetAllowedAcceptanceTypes sets the value of the AllowedAcceptanceTypes field in RecipientInfo_SdkV2.
func (m *RecipientInfo_SdkV2) SetAllowedAcceptanceTypes(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["allowed_acceptance_types"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.AllowedAcceptanceTypes = types.ListValueMust(t, vs)
}

// GetAllowedDataRecipientGlobalMetastoreIds returns the value of the AllowedDataRecipientGlobalMetastoreIds field in RecipientInfo_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *RecipientInfo_SdkV2) GetAllowedDataRecipientGlobalMetastoreIds(ctx context.Context) ([]types.String, bool) {
	if m.AllowedDataRecipientGlobalMetastoreIds.IsNull() || m.AllowedDataRecipientGlobalMetastoreIds.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.AllowedDataRecipientGlobalMetastoreIds.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetAllowedDataRecipientGlobalMetastoreIds sets the value of the AllowedDataRecipientGlobalMetastoreIds field in RecipientInfo_SdkV2.
func (m *RecipientInfo_SdkV2) SetAllowedDataRecipientGlobalMetastoreIds(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["allowed_data_recipient_global_metastore_ids"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.AllowedDataRecipientGlobalMetastoreIds = types.ListValueMust(t, vs)
}

// GetIpAccessList returns the value of the IpAccessList field in RecipientInfo_SdkV2 as
// a IpAccessList_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *RecipientInfo_SdkV2) GetIpAccessList(ctx context.Context) (IpAccessList_SdkV2, bool) {
	var e IpAccessList_SdkV2
	if m.IpAccessList.IsNull() || m.IpAccessList.IsUnknown() {
		return e, false
	}
	var v []IpAccessList_SdkV2
	d := m.IpAccessList.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetIpAccessList sets the value of the IpAccessList field in RecipientInfo_SdkV2.
func (m *RecipientInfo_SdkV2) SetIpAccessList(ctx context.Context, v IpAccessList_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["ip_access_list"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.IpAccessList = types.ListValueMust(t, vs)
}

// GetPropertiesKvpairs returns the value of the PropertiesKvpairs field in RecipientInfo_SdkV2 as
// a SecurablePropertiesKvPairs_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *RecipientInfo_SdkV2) GetPropertiesKvpairs(ctx context.Context) (SecurablePropertiesKvPairs_SdkV2, bool) {
	var e SecurablePropertiesKvPairs_SdkV2
	if m.PropertiesKvpairs.IsNull() || m.PropertiesKvpairs.IsUnknown() {
		return e, false
	}
	var v []SecurablePropertiesKvPairs_SdkV2
	d := m.PropertiesKvpairs.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetPropertiesKvpairs sets the value of the PropertiesKvpairs field in RecipientInfo_SdkV2.
func (m *RecipientInfo_SdkV2) SetPropertiesKvpairs(ctx context.Context, v SecurablePropertiesKvPairs_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["properties_kvpairs"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.PropertiesKvpairs = types.ListValueMust(t, vs)
}

// GetTokens returns the value of the Tokens field in RecipientInfo_SdkV2 as
// a slice of RecipientTokenInfo_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *RecipientInfo_SdkV2) GetTokens(ctx context.Context) ([]RecipientTokenInfo_SdkV2, bool) {
	if m.Tokens.IsNull() || m.Tokens.IsUnknown() {
		return nil, false
	}
	var v []RecipientTokenInfo_SdkV2
	d := m.Tokens.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetTokens sets the value of the Tokens field in RecipientInfo_SdkV2.
func (m *RecipientInfo_SdkV2) SetTokens(ctx context.Context, v []RecipientTokenInfo_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["tokens"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Tokens = types.ListValueMust(t, vs)
}

type RecipientProfile_SdkV2 struct {
	// The token used to authorize the recipient.
	BearerToken types.String `tfsdk:"bearer_token"`
	// The endpoint for the share to be used by the recipient.
	Endpoint types.String `tfsdk:"endpoint"`
	// The version number of the recipient's credentials on a share.
	ShareCredentialsVersion types.Int64 `tfsdk:"share_credentials_version"`
}

func (to *RecipientProfile_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from RecipientProfile_SdkV2) {
}

func (to *RecipientProfile_SdkV2) SyncFieldsDuringRead(ctx context.Context, from RecipientProfile_SdkV2) {
}

func (m RecipientProfile_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["bearer_token"] = attrs["bearer_token"].SetOptional()
	attrs["endpoint"] = attrs["endpoint"].SetOptional()
	attrs["share_credentials_version"] = attrs["share_credentials_version"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in RecipientProfile.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m RecipientProfile_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, RecipientProfile_SdkV2
// only implements ToObjectValue() and Type().
func (m RecipientProfile_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"bearer_token":              m.BearerToken,
			"endpoint":                  m.Endpoint,
			"share_credentials_version": m.ShareCredentialsVersion,
		})
}

// Type implements basetypes.ObjectValuable.
func (m RecipientProfile_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"bearer_token":              types.StringType,
			"endpoint":                  types.StringType,
			"share_credentials_version": types.Int64Type,
		},
	}
}

type RecipientTokenInfo_SdkV2 struct {
	// Full activation URL to retrieve the access token. It will be empty if the
	// token is already retrieved.
	ActivationUrl types.String `tfsdk:"activation_url"`
	// Time at which this recipient token was created, in epoch milliseconds.
	CreatedAt types.Int64 `tfsdk:"created_at"`
	// Username of recipient token creator.
	CreatedBy types.String `tfsdk:"created_by"`
	// Expiration timestamp of the token in epoch milliseconds.
	ExpirationTime types.Int64 `tfsdk:"expiration_time"`
	// Unique ID of the recipient token.
	Id types.String `tfsdk:"id"`
	// Time at which this recipient token was updated, in epoch milliseconds.
	UpdatedAt types.Int64 `tfsdk:"updated_at"`
	// Username of recipient token updater.
	UpdatedBy types.String `tfsdk:"updated_by"`
}

func (to *RecipientTokenInfo_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from RecipientTokenInfo_SdkV2) {
}

func (to *RecipientTokenInfo_SdkV2) SyncFieldsDuringRead(ctx context.Context, from RecipientTokenInfo_SdkV2) {
}

func (m RecipientTokenInfo_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["activation_url"] = attrs["activation_url"].SetComputed()
	attrs["created_at"] = attrs["created_at"].SetComputed()
	attrs["created_by"] = attrs["created_by"].SetComputed()
	attrs["expiration_time"] = attrs["expiration_time"].SetComputed()
	attrs["id"] = attrs["id"].SetComputed()
	attrs["updated_at"] = attrs["updated_at"].SetComputed()
	attrs["updated_by"] = attrs["updated_by"].SetComputed()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in RecipientTokenInfo.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m RecipientTokenInfo_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, RecipientTokenInfo_SdkV2
// only implements ToObjectValue() and Type().
func (m RecipientTokenInfo_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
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
func (m RecipientTokenInfo_SdkV2) Type(ctx context.Context) attr.Type {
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

// Requests an on-demand Global Distribution refresh for a share the caller can
// update. Returns after acceptance without waiting for the refresh to finish.
// Rate limited per share.
type RefreshShareGlobalDistributionRequest_SdkV2 struct {
	// The resource name of the share, in the format shares/{share_name}.
	Name types.String `tfsdk:"-"`
}

func (to *RefreshShareGlobalDistributionRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from RefreshShareGlobalDistributionRequest_SdkV2) {
}

func (to *RefreshShareGlobalDistributionRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from RefreshShareGlobalDistributionRequest_SdkV2) {
}

func (m RefreshShareGlobalDistributionRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["name"] = attrs["name"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in RefreshShareGlobalDistributionRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m RefreshShareGlobalDistributionRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, RefreshShareGlobalDistributionRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m RefreshShareGlobalDistributionRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"name": m.Name,
		})
}

// Type implements basetypes.ObjectValuable.
func (m RefreshShareGlobalDistributionRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"name": types.StringType,
		},
	}
}

// Acknowledges submission of an asynchronous Global Distribution refresh.
type RefreshShareGlobalDistributionResponse_SdkV2 struct {
	// Whether the refresh was accepted. The refresh runs asynchronously in the
	// background; this response carries no per-region or per-table result.
	Accepted types.Bool `tfsdk:"accepted"`
}

func (to *RefreshShareGlobalDistributionResponse_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from RefreshShareGlobalDistributionResponse_SdkV2) {
}

func (to *RefreshShareGlobalDistributionResponse_SdkV2) SyncFieldsDuringRead(ctx context.Context, from RefreshShareGlobalDistributionResponse_SdkV2) {
}

func (m RefreshShareGlobalDistributionResponse_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["accepted"] = attrs["accepted"].SetComputed()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in RefreshShareGlobalDistributionResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m RefreshShareGlobalDistributionResponse_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, RefreshShareGlobalDistributionResponse_SdkV2
// only implements ToObjectValue() and Type().
func (m RefreshShareGlobalDistributionResponse_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"accepted": m.Accepted,
		})
}

// Type implements basetypes.ObjectValuable.
func (m RefreshShareGlobalDistributionResponse_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"accepted": types.BoolType,
		},
	}
}

type RegisteredModelAlias_SdkV2 struct {
	// Name of the alias.
	AliasName types.String `tfsdk:"alias_name"`
	// Numeric model version that alias will reference.
	VersionNum types.Int64 `tfsdk:"version_num"`
}

func (to *RegisteredModelAlias_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from RegisteredModelAlias_SdkV2) {
}

func (to *RegisteredModelAlias_SdkV2) SyncFieldsDuringRead(ctx context.Context, from RegisteredModelAlias_SdkV2) {
}

func (m RegisteredModelAlias_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["alias_name"] = attrs["alias_name"].SetOptional()
	attrs["version_num"] = attrs["version_num"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in RegisteredModelAlias.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m RegisteredModelAlias_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, RegisteredModelAlias_SdkV2
// only implements ToObjectValue() and Type().
func (m RegisteredModelAlias_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"alias_name":  m.AliasName,
			"version_num": m.VersionNum,
		})
}

// Type implements basetypes.ObjectValuable.
func (m RegisteredModelAlias_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"alias_name":  types.StringType,
			"version_num": types.Int64Type,
		},
	}
}

type RetrieveTokenRequest_SdkV2 struct {
	// The one time activation url. It also accepts activation token.
	ActivationUrl types.String `tfsdk:"-"`
}

func (to *RetrieveTokenRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from RetrieveTokenRequest_SdkV2) {
}

func (to *RetrieveTokenRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from RetrieveTokenRequest_SdkV2) {
}

func (m RetrieveTokenRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["activation_url"] = attrs["activation_url"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in RetrieveTokenRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m RetrieveTokenRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, RetrieveTokenRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m RetrieveTokenRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"activation_url": m.ActivationUrl,
		})
}

// Type implements basetypes.ObjectValuable.
func (m RetrieveTokenRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"activation_url": types.StringType,
		},
	}
}

type RetrieveTokenResponse_SdkV2 struct {
	// The token used to authorize the recipient.
	BearerToken types.String `tfsdk:"bearer_token"`
	// The endpoint for the share to be used by the recipient.
	Endpoint types.String `tfsdk:"endpoint"`
	// Expiration timestamp of the token in epoch milliseconds.
	ExpirationTime types.String `tfsdk:"expiration_time"`
	// These field names must follow the delta sharing protocol.
	ShareCredentialsVersion types.Int64 `tfsdk:"share_credentials_version"`
}

func (to *RetrieveTokenResponse_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from RetrieveTokenResponse_SdkV2) {
}

func (to *RetrieveTokenResponse_SdkV2) SyncFieldsDuringRead(ctx context.Context, from RetrieveTokenResponse_SdkV2) {
}

func (m RetrieveTokenResponse_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["bearer_token"] = attrs["bearer_token"].SetComputed()
	attrs["endpoint"] = attrs["endpoint"].SetComputed()
	attrs["expiration_time"] = attrs["expiration_time"].SetComputed()
	attrs["share_credentials_version"] = attrs["share_credentials_version"].SetComputed()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in RetrieveTokenResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m RetrieveTokenResponse_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, RetrieveTokenResponse_SdkV2
// only implements ToObjectValue() and Type().
func (m RetrieveTokenResponse_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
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
func (m RetrieveTokenResponse_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"bearer_token":              types.StringType,
			"endpoint":                  types.StringType,
			"expiration_time":           types.StringType,
			"share_credentials_version": types.Int64Type,
		},
	}
}

type RotateRecipientToken_SdkV2 struct {
	// Number of seconds from now after which the existing bearer token expires.
	// The rotation can only move the expiration_time of the existing token
	// earlier, and a value that would extend it returns an error. Use 0 to
	// expire the existing token immediately. A negative number returns an
	// error.
	ExistingTokenExpireInSeconds types.Int64 `tfsdk:"existing_token_expire_in_seconds"`
	// The name of the Recipient.
	Name types.String `tfsdk:"-"`
}

func (to *RotateRecipientToken_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from RotateRecipientToken_SdkV2) {
}

func (to *RotateRecipientToken_SdkV2) SyncFieldsDuringRead(ctx context.Context, from RotateRecipientToken_SdkV2) {
}

func (m RotateRecipientToken_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["existing_token_expire_in_seconds"] = attrs["existing_token_expire_in_seconds"].SetRequired()
	attrs["name"] = attrs["name"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in RotateRecipientToken.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m RotateRecipientToken_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, RotateRecipientToken_SdkV2
// only implements ToObjectValue() and Type().
func (m RotateRecipientToken_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"existing_token_expire_in_seconds": m.ExistingTokenExpireInSeconds,
			"name":                             m.Name,
		})
}

// Type implements basetypes.ObjectValuable.
func (m RotateRecipientToken_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"existing_token_expire_in_seconds": types.Int64Type,
			"name":                             types.StringType,
		},
	}
}

// An object with __properties__ containing map of key-value properties attached
// to the securable.
type SecurablePropertiesKvPairs_SdkV2 struct {
	// A map of key-value properties attached to the securable.
	Properties types.Map `tfsdk:"properties"`
}

func (to *SecurablePropertiesKvPairs_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from SecurablePropertiesKvPairs_SdkV2) {
}

func (to *SecurablePropertiesKvPairs_SdkV2) SyncFieldsDuringRead(ctx context.Context, from SecurablePropertiesKvPairs_SdkV2) {
}

func (m SecurablePropertiesKvPairs_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["properties"] = attrs["properties"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in SecurablePropertiesKvPairs.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m SecurablePropertiesKvPairs_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"properties": reflect.TypeFor[types.String](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, SecurablePropertiesKvPairs_SdkV2
// only implements ToObjectValue() and Type().
func (m SecurablePropertiesKvPairs_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"properties": m.Properties,
		})
}

// Type implements basetypes.ObjectValuable.
func (m SecurablePropertiesKvPairs_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"properties": basetypes.MapType{
				ElemType: types.StringType,
			},
		},
	}
}

// GetProperties returns the value of the Properties field in SecurablePropertiesKvPairs_SdkV2 as
// a map of string to types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *SecurablePropertiesKvPairs_SdkV2) GetProperties(ctx context.Context) (map[string]types.String, bool) {
	if m.Properties.IsNull() || m.Properties.IsUnknown() {
		return nil, false
	}
	var v map[string]types.String
	d := m.Properties.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetProperties sets the value of the Properties field in SecurablePropertiesKvPairs_SdkV2.
func (m *SecurablePropertiesKvPairs_SdkV2) SetProperties(ctx context.Context, v map[string]types.String) {
	vs := make(map[string]attr.Value, len(v))
	for k, e := range v {
		vs[k] = e
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["properties"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Properties = types.MapValueMust(t, vs)
}

type Share_SdkV2 struct {
	Id types.String `tfsdk:"id"`

	Name types.String `tfsdk:"name"`
}

func (to *Share_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from Share_SdkV2) {
}

func (to *Share_SdkV2) SyncFieldsDuringRead(ctx context.Context, from Share_SdkV2) {
}

func (m Share_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["id"] = attrs["id"].SetOptional()
	attrs["name"] = attrs["name"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in Share.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m Share_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, Share_SdkV2
// only implements ToObjectValue() and Type().
func (m Share_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"id":   m.Id,
			"name": m.Name,
		})
}

// Type implements basetypes.ObjectValuable.
func (m Share_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"id":   types.StringType,
			"name": types.StringType,
		},
	}
}

// One cloud region the share is distributed to.
type ShareGlobalDistributionRegion_SdkV2 struct {
	// Cloud of the region, for example "aws".
	Cloud types.String `tfsdk:"cloud"`
	// Cloud region, for example "us-west-2".
	Region types.String `tfsdk:"region"`
}

func (to *ShareGlobalDistributionRegion_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ShareGlobalDistributionRegion_SdkV2) {
}

func (to *ShareGlobalDistributionRegion_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ShareGlobalDistributionRegion_SdkV2) {
}

func (m ShareGlobalDistributionRegion_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["cloud"] = attrs["cloud"].SetComputed()
	attrs["region"] = attrs["region"].SetComputed()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ShareGlobalDistributionRegion.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ShareGlobalDistributionRegion_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ShareGlobalDistributionRegion_SdkV2
// only implements ToObjectValue() and Type().
func (m ShareGlobalDistributionRegion_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"cloud":  m.Cloud,
			"region": m.Region,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ShareGlobalDistributionRegion_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"cloud":  types.StringType,
			"region": types.StringType,
		},
	}
}

// A share is a named collection of data and AI assets from a single Unity
// Catalog metastore that a provider makes available to recipients through Delta
// Sharing. A share is created empty; tables, views, volumes, models, notebook
// files, or whole schemas are added to it with **update**, and recipients are
// granted access to it through share permissions.
type ShareInfo_SdkV2 struct {
	// User-provided free-form text description.
	Comment types.String `tfsdk:"comment"`
	// Time at which this share was created, in epoch milliseconds.
	CreatedAt types.Int64 `tfsdk:"created_at"`
	// Username of share creator.
	CreatedBy types.String `tfsdk:"created_by"`
	// Name of the share.
	Name types.String `tfsdk:"name"`
	// A list of shared data objects within the share.
	Objects types.List `tfsdk:"object"`
	// Username of current owner of share.
	Owner          types.String `tfsdk:"owner"`
	EffectiveOwner types.String `tfsdk:"effective_owner"`
	// Full storage path, derived from `storage_root`, where the share's
	// notebook files are stored.
	StorageLocation types.String `tfsdk:"storage_location"`
	// Cloud storage path, within an external location, under which the share
	// stores the notebook files added to it. When unset, notebook files are
	// stored under the metastore root storage location.
	StorageRoot types.String `tfsdk:"storage_root"`
	// Time at which this share was updated, in epoch milliseconds.
	UpdatedAt types.Int64 `tfsdk:"updated_at"`
	// Username of share updater.
	UpdatedBy types.String `tfsdk:"updated_by"`
}

func (to *ShareInfo_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ShareInfo_SdkV2) {
	if !from.Objects.IsNull() && !from.Objects.IsUnknown() && to.Objects.IsNull() && len(from.Objects.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Objects, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Objects = from.Objects
	}
	if !from.Objects.IsNull() && !from.Objects.IsUnknown() {
		if toObjects, ok := to.GetObjects(ctx); ok {
			if fromObjects, ok := from.GetObjects(ctx); ok {
				// Recursively sync the fields of each Objects element by position.
				for i := range toObjects {
					if i < len(fromObjects) {
						toObjects[i].SyncFieldsDuringCreateOrUpdate(ctx, fromObjects[i])
					}
				}
				to.SetObjects(ctx, toObjects)
			}
		}
	}
	to.EffectiveOwner = to.Owner
	to.Owner = from.Owner
}

func (to *ShareInfo_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ShareInfo_SdkV2) {
	if !from.Objects.IsNull() && !from.Objects.IsUnknown() && to.Objects.IsNull() && len(from.Objects.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Objects, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Objects = from.Objects
	}
	if !from.Objects.IsNull() && !from.Objects.IsUnknown() {
		if toObjects, ok := to.GetObjects(ctx); ok {
			if fromObjects, ok := from.GetObjects(ctx); ok {
				for i := range toObjects {
					if i < len(fromObjects) {
						toObjects[i].SyncFieldsDuringRead(ctx, fromObjects[i])
					}
				}
				to.SetObjects(ctx, toObjects)
			}
		}
	}
	to.EffectiveOwner = from.EffectiveOwner
	if from.EffectiveOwner.ValueString() == to.Owner.ValueString() {
		to.Owner = from.Owner
	}
}

func (m ShareInfo_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["comment"] = attrs["comment"].SetOptional()
	attrs["created_at"] = attrs["created_at"].SetComputed()
	attrs["created_by"] = attrs["created_by"].SetComputed()
	attrs["name"] = attrs["name"].SetOptional()
	attrs["object"] = attrs["object"].SetOptional()
	attrs["effective_owner"] = attrs["effective_owner"].SetComputed()
	attrs["owner"] = attrs["owner"].SetOptional()
	attrs["storage_location"] = attrs["storage_location"].SetComputed()
	attrs["storage_root"] = attrs["storage_root"].SetOptional()
	attrs["updated_at"] = attrs["updated_at"].SetComputed()
	attrs["updated_by"] = attrs["updated_by"].SetComputed()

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
	return map[string]reflect.Type{
		"object": reflect.TypeFor[SharedDataObject_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ShareInfo_SdkV2
// only implements ToObjectValue() and Type().
func (m ShareInfo_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"comment":    m.Comment,
			"created_at": m.CreatedAt,
			"created_by": m.CreatedBy,
			"name":       m.Name,
			"object":     m.Objects,
			"owner":      m.Owner, "effective_owner": m.EffectiveOwner,
			"storage_location": m.StorageLocation,
			"storage_root":     m.StorageRoot,
			"updated_at":       m.UpdatedAt,
			"updated_by":       m.UpdatedBy,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ShareInfo_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"comment":    types.StringType,
			"created_at": types.Int64Type,
			"created_by": types.StringType,
			"name":       types.StringType,
			"object": basetypes.ListType{
				ElemType: SharedDataObject_SdkV2{}.Type(ctx),
			},
			"owner":            types.StringType,
			"effective_owner":  types.StringType,
			"storage_location": types.StringType,
			"storage_root":     types.StringType,
			"updated_at":       types.Int64Type,
			"updated_by":       types.StringType,
		},
	}
}

// GetObjects returns the value of the Objects field in ShareInfo_SdkV2 as
// a slice of SharedDataObject_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *ShareInfo_SdkV2) GetObjects(ctx context.Context) ([]SharedDataObject_SdkV2, bool) {
	if m.Objects.IsNull() || m.Objects.IsUnknown() {
		return nil, false
	}
	var v []SharedDataObject_SdkV2
	d := m.Objects.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetObjects sets the value of the Objects field in ShareInfo_SdkV2.
func (m *ShareInfo_SdkV2) SetObjects(ctx context.Context, v []SharedDataObject_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["object"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Objects = types.ListValueMust(t, vs)
}

type SharePermissionsRequest_SdkV2 struct {
	// Maximum number of permissions to return. - when set to 0, the page length
	// is set to a server configured value (recommended); - when set to a value
	// greater than 0, the page length is the minimum of this value and a server
	// configured value; - when set to a value less than 0, an invalid parameter
	// error is returned; - If not set, all valid permissions are returned (not
	// recommended). - Note: The number of returned permissions might be less
	// than the specified max_results size, even zero. The only definitive
	// indication that no further permissions can be fetched is when the
	// next_page_token is unset from the response.
	MaxResults types.Int64 `tfsdk:"-"`
	// The name of the Recipient.
	Name types.String `tfsdk:"-"`
	// Opaque pagination token to go to next page based on previous query.
	PageToken types.String `tfsdk:"-"`
}

func (to *SharePermissionsRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from SharePermissionsRequest_SdkV2) {
}

func (to *SharePermissionsRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from SharePermissionsRequest_SdkV2) {
}

func (m SharePermissionsRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["name"] = attrs["name"].SetRequired()
	attrs["max_results"] = attrs["max_results"].SetOptional()
	attrs["page_token"] = attrs["page_token"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in SharePermissionsRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m SharePermissionsRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, SharePermissionsRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m SharePermissionsRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"max_results": m.MaxResults,
			"name":        m.Name,
			"page_token":  m.PageToken,
		})
}

// Type implements basetypes.ObjectValuable.
func (m SharePermissionsRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"max_results": types.Int64Type,
			"name":        types.StringType,
			"page_token":  types.StringType,
		},
	}
}

type ShareToPrivilegeAssignment_SdkV2 struct {
	// The privileges assigned to the principal.
	PrivilegeAssignments types.List `tfsdk:"privilege_assignments"`
	// The share name.
	ShareName types.String `tfsdk:"share_name"`
}

func (to *ShareToPrivilegeAssignment_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ShareToPrivilegeAssignment_SdkV2) {
	if !from.PrivilegeAssignments.IsNull() && !from.PrivilegeAssignments.IsUnknown() && to.PrivilegeAssignments.IsNull() && len(from.PrivilegeAssignments.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for PrivilegeAssignments, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.PrivilegeAssignments = from.PrivilegeAssignments
	}
	if !from.PrivilegeAssignments.IsNull() && !from.PrivilegeAssignments.IsUnknown() {
		if toPrivilegeAssignments, ok := to.GetPrivilegeAssignments(ctx); ok {
			if fromPrivilegeAssignments, ok := from.GetPrivilegeAssignments(ctx); ok {
				// Recursively sync the fields of each PrivilegeAssignments element by position.
				for i := range toPrivilegeAssignments {
					if i < len(fromPrivilegeAssignments) {
						toPrivilegeAssignments[i].SyncFieldsDuringCreateOrUpdate(ctx, fromPrivilegeAssignments[i])
					}
				}
				to.SetPrivilegeAssignments(ctx, toPrivilegeAssignments)
			}
		}
	}
}

func (to *ShareToPrivilegeAssignment_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ShareToPrivilegeAssignment_SdkV2) {
	if !from.PrivilegeAssignments.IsNull() && !from.PrivilegeAssignments.IsUnknown() && to.PrivilegeAssignments.IsNull() && len(from.PrivilegeAssignments.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for PrivilegeAssignments, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.PrivilegeAssignments = from.PrivilegeAssignments
	}
	if !from.PrivilegeAssignments.IsNull() && !from.PrivilegeAssignments.IsUnknown() {
		if toPrivilegeAssignments, ok := to.GetPrivilegeAssignments(ctx); ok {
			if fromPrivilegeAssignments, ok := from.GetPrivilegeAssignments(ctx); ok {
				for i := range toPrivilegeAssignments {
					if i < len(fromPrivilegeAssignments) {
						toPrivilegeAssignments[i].SyncFieldsDuringRead(ctx, fromPrivilegeAssignments[i])
					}
				}
				to.SetPrivilegeAssignments(ctx, toPrivilegeAssignments)
			}
		}
	}
}

func (m ShareToPrivilegeAssignment_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["privilege_assignments"] = attrs["privilege_assignments"].SetOptional()
	attrs["share_name"] = attrs["share_name"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ShareToPrivilegeAssignment.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ShareToPrivilegeAssignment_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"privilege_assignments": reflect.TypeFor[PrivilegeAssignment_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ShareToPrivilegeAssignment_SdkV2
// only implements ToObjectValue() and Type().
func (m ShareToPrivilegeAssignment_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"privilege_assignments": m.PrivilegeAssignments,
			"share_name":            m.ShareName,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ShareToPrivilegeAssignment_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"privilege_assignments": basetypes.ListType{
				ElemType: PrivilegeAssignment_SdkV2{}.Type(ctx),
			},
			"share_name": types.StringType,
		},
	}
}

// GetPrivilegeAssignments returns the value of the PrivilegeAssignments field in ShareToPrivilegeAssignment_SdkV2 as
// a slice of PrivilegeAssignment_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *ShareToPrivilegeAssignment_SdkV2) GetPrivilegeAssignments(ctx context.Context) ([]PrivilegeAssignment_SdkV2, bool) {
	if m.PrivilegeAssignments.IsNull() || m.PrivilegeAssignments.IsUnknown() {
		return nil, false
	}
	var v []PrivilegeAssignment_SdkV2
	d := m.PrivilegeAssignments.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetPrivilegeAssignments sets the value of the PrivilegeAssignments field in ShareToPrivilegeAssignment_SdkV2.
func (m *ShareToPrivilegeAssignment_SdkV2) SetPrivilegeAssignments(ctx context.Context, v []PrivilegeAssignment_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["privilege_assignments"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.PrivilegeAssignments = types.ListValueMust(t, vs)
}

type SharedDataObject_SdkV2 struct {
	// The time when this data object is added to the share, in epoch
	// milliseconds.
	AddedAt types.Int64 `tfsdk:"added_at"`
	// Username of the sharer.
	AddedBy types.String `tfsdk:"added_by"`
	// Whether to share the table's change data feed (CDF) with recipients.
	// Requires change data feed to be enabled on the source table, and
	// implicitly enables history sharing. Only applies to tables.
	CdfEnabled          types.Bool `tfsdk:"cdf_enabled"`
	EffectiveCdfEnabled types.Bool `tfsdk:"effective_cdf_enabled"`
	// A user-provided comment when adding the data object to the share.
	Comment types.String `tfsdk:"comment"`
	// The content of the notebook file when the data object type is
	// NOTEBOOK_FILE. This should be base64 encoded. Required for adding a
	// NOTEBOOK_FILE, optional for updating, ignored for other types.
	Content types.String `tfsdk:"content"`
	// The type of the data object. One of **TABLE**, **VIEW**,
	// **MATERIALIZED_VIEW**, **STREAMING_TABLE**, **FOREIGN_TABLE**,
	// **SCHEMA**, **VOLUME**, **MODEL**, **FUNCTION**, **FEATURE_SPEC**, or
	// **NOTEBOOK_FILE**. Defaults to **TABLE** when omitted.
	DataObjectType types.String `tfsdk:"data_object_type"`
	// Whether to share the table's history, which lets recipients run time
	// travel queries and streaming reads against it. When a **TABLE** is added
	// without this field or `cdf_enabled`, history sharing is **ENABLED** by
	// default; otherwise the default is **DISABLED**.
	HistoryDataSharingStatus          types.String `tfsdk:"history_data_sharing_status"`
	EffectiveHistoryDataSharingStatus types.String `tfsdk:"effective_history_data_sharing_status"`
	// A fully qualified name that uniquely identifies a data object. For
	// example, a table's fully qualified name is in the format of
	// `<catalog>.<schema>.<table>`, a schema's is `<catalog>.<schema>`, a
	// volume's, model's, or function's is `<catalog>.<schema>.<object_name>`,
	// and a notebook file's is its workspace path.
	Name types.String `tfsdk:"name"`
	// Array of partitions for the shared data. Only rows that belong to at
	// least one of the listed partitions are shared. Only applies to tables.
	Partitions types.List `tfsdk:"partition"`
	// A user-provided alias name for table-like data objects within the share.
	//
	// Use this field for table-like objects (for example: TABLE, VIEW,
	// MATERIALIZED_VIEW, STREAMING_TABLE, FOREIGN_TABLE). For non-table objects
	// (for example: VOLUME, MODEL, NOTEBOOK_FILE, FUNCTION), use
	// `string_shared_as` instead.
	//
	// Important: For non-table objects, this field must be omitted entirely.
	//
	// Format: Must be a 2-part name `<schema_name>.<table_name>` (e.g.,
	// "sales_schema.orders_table") - Both schema and table names must contain
	// only alphanumeric characters and underscores - No periods, spaces,
	// forward slashes, or control characters are allowed within each part - Do
	// not include the catalog name (use 2 parts, not 3)
	//
	// Behavior: - If not provided, the service automatically generates the
	// alias as `<schema>.<table>` from the object's original name - If you
	// don't want to specify this field, omit it entirely from the request (do
	// not pass an empty string) - The `shared_as` name must be unique within
	// the share
	//
	// Examples: - Valid: "analytics_schema.customer_view" - Invalid:
	// "catalog.analytics_schema.customer_view" (3 parts not allowed) - Invalid:
	// "analytics-schema.customer-view" (hyphens not allowed)
	SharedAs          types.String `tfsdk:"shared_as"`
	EffectiveSharedAs types.String `tfsdk:"effective_shared_as"`
	// The start version associated with the object. This allows data providers
	// to control the lowest object version that is accessible by clients. If
	// specified, clients can query snapshots or changes for versions >=
	// start_version. If not specified, clients can only query starting from the
	// version of the object at the time it was added to the share.
	//
	// NOTE: The start_version should be <= the `current` version of the object.
	StartVersion          types.Int64 `tfsdk:"start_version"`
	EffectiveStartVersion types.Int64 `tfsdk:"effective_start_version"`
	// Sharing status of the data object. **ACTIVE** means the object is being
	// shared with recipients without issues; **PERMISSION_DENIED** means the
	// share owner has lost access to the object, so it is not being shared with
	// recipients.
	Status types.String `tfsdk:"status"`
	// A user-provided alias name for non-table data objects within the share.
	//
	// Use this field for non-table objects (for example: VOLUME, MODEL,
	// NOTEBOOK_FILE, FUNCTION).
	//
	// For table-like objects (for example: TABLE, VIEW, MATERIALIZED_VIEW,
	// STREAMING_TABLE, FOREIGN_TABLE), use `shared_as` instead.
	//
	// Important: For table-like objects, this field must be omitted entirely.
	//
	// Format: - For VOLUME: Must be a 2-part name `<schema_name>.<volume_name>`
	// (e.g., "data_schema.ml_models") - For FUNCTION: Must be a 2-part name
	// `<schema_name>.<function_name>` (e.g., "udf_schema.calculate_tax") - For
	// MODEL: Must be a 2-part name `<schema_name>.<model_name>` (e.g.,
	// "models.prediction_model") - For NOTEBOOK_FILE: Should be the notebook
	// file name (e.g., "analysis_notebook.py")
	//
	// - All names must contain only alphanumeric characters and underscores -
	// No periods, spaces, forward slashes, or control characters are allowed
	// within each part
	//
	// Behavior: - If not provided, the service automatically generates the
	// alias from the object's original name - If you don't want to specify this
	// field, omit it entirely from the request (do not pass an empty string) -
	// The `string_shared_as` name must be unique for objects of the same type
	// within the share
	//
	// Examples: - Valid for VOLUME: "data_schema.training_data" - Valid for
	// FUNCTION: "analytics.calculate_revenue"
	//
	// - Invalid: "catalog.data_schema.training_data" (3 parts not allowed for
	// volumes) - Invalid: "data-schema.training-data" (hyphens not allowed)
	StringSharedAs          types.String `tfsdk:"string_shared_as"`
	EffectiveStringSharedAs types.String `tfsdk:"effective_string_shared_as"`
}

func (to *SharedDataObject_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from SharedDataObject_SdkV2) {
	to.EffectiveCdfEnabled = to.CdfEnabled
	to.CdfEnabled = from.CdfEnabled
	to.EffectiveHistoryDataSharingStatus = to.HistoryDataSharingStatus
	to.HistoryDataSharingStatus = from.HistoryDataSharingStatus
	if !from.Partitions.IsNull() && !from.Partitions.IsUnknown() && to.Partitions.IsNull() && len(from.Partitions.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Partitions, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Partitions = from.Partitions
	}
	if !from.Partitions.IsNull() && !from.Partitions.IsUnknown() {
		if toPartitions, ok := to.GetPartitions(ctx); ok {
			if fromPartitions, ok := from.GetPartitions(ctx); ok {
				// Recursively sync the fields of each Partitions element by position.
				for i := range toPartitions {
					if i < len(fromPartitions) {
						toPartitions[i].SyncFieldsDuringCreateOrUpdate(ctx, fromPartitions[i])
					}
				}
				to.SetPartitions(ctx, toPartitions)
			}
		}
	}
	to.EffectiveSharedAs = to.SharedAs
	to.SharedAs = from.SharedAs
	to.EffectiveStartVersion = to.StartVersion
	to.StartVersion = from.StartVersion
	to.EffectiveStringSharedAs = to.StringSharedAs
	to.StringSharedAs = from.StringSharedAs
}

func (to *SharedDataObject_SdkV2) SyncFieldsDuringRead(ctx context.Context, from SharedDataObject_SdkV2) {
	to.EffectiveCdfEnabled = from.EffectiveCdfEnabled
	if from.EffectiveCdfEnabled.ValueBool() == to.CdfEnabled.ValueBool() {
		to.CdfEnabled = from.CdfEnabled
	}
	to.EffectiveHistoryDataSharingStatus = from.EffectiveHistoryDataSharingStatus
	if from.EffectiveHistoryDataSharingStatus.ValueString() == to.HistoryDataSharingStatus.ValueString() {
		to.HistoryDataSharingStatus = from.HistoryDataSharingStatus
	}
	if !from.Partitions.IsNull() && !from.Partitions.IsUnknown() && to.Partitions.IsNull() && len(from.Partitions.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Partitions, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Partitions = from.Partitions
	}
	if !from.Partitions.IsNull() && !from.Partitions.IsUnknown() {
		if toPartitions, ok := to.GetPartitions(ctx); ok {
			if fromPartitions, ok := from.GetPartitions(ctx); ok {
				for i := range toPartitions {
					if i < len(fromPartitions) {
						toPartitions[i].SyncFieldsDuringRead(ctx, fromPartitions[i])
					}
				}
				to.SetPartitions(ctx, toPartitions)
			}
		}
	}
	to.EffectiveSharedAs = from.EffectiveSharedAs
	if from.EffectiveSharedAs.ValueString() == to.SharedAs.ValueString() {
		to.SharedAs = from.SharedAs
	}
	to.EffectiveStartVersion = from.EffectiveStartVersion
	if from.EffectiveStartVersion.ValueInt64() == to.StartVersion.ValueInt64() {
		to.StartVersion = from.StartVersion
	}
	to.EffectiveStringSharedAs = from.EffectiveStringSharedAs
	if from.EffectiveStringSharedAs.ValueString() == to.StringSharedAs.ValueString() {
		to.StringSharedAs = from.StringSharedAs
	}
}

func (m SharedDataObject_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["added_at"] = attrs["added_at"].SetComputed()
	attrs["added_by"] = attrs["added_by"].SetComputed()
	attrs["effective_cdf_enabled"] = attrs["effective_cdf_enabled"].SetComputed()
	attrs["cdf_enabled"] = attrs["cdf_enabled"].SetOptional()
	attrs["comment"] = attrs["comment"].SetOptional()
	attrs["content"] = attrs["content"].SetOptional()
	attrs["data_object_type"] = attrs["data_object_type"].SetOptional()
	attrs["effective_history_data_sharing_status"] = attrs["effective_history_data_sharing_status"].SetComputed()
	attrs["history_data_sharing_status"] = attrs["history_data_sharing_status"].SetOptional()
	attrs["name"] = attrs["name"].SetRequired()
	attrs["partition"] = attrs["partition"].SetOptional()
	attrs["effective_shared_as"] = attrs["effective_shared_as"].SetComputed()
	attrs["shared_as"] = attrs["shared_as"].SetOptional()
	attrs["effective_start_version"] = attrs["effective_start_version"].SetComputed()
	attrs["start_version"] = attrs["start_version"].SetOptional()
	attrs["status"] = attrs["status"].SetComputed()
	attrs["effective_string_shared_as"] = attrs["effective_string_shared_as"].SetComputed()
	attrs["string_shared_as"] = attrs["string_shared_as"].SetOptional()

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
	return map[string]reflect.Type{
		"partition": reflect.TypeFor[Partition_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, SharedDataObject_SdkV2
// only implements ToObjectValue() and Type().
func (m SharedDataObject_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"added_at":    m.AddedAt,
			"added_by":    m.AddedBy,
			"cdf_enabled": m.CdfEnabled, "effective_cdf_enabled": m.EffectiveCdfEnabled,
			"comment":                     m.Comment,
			"content":                     m.Content,
			"data_object_type":            m.DataObjectType,
			"history_data_sharing_status": m.HistoryDataSharingStatus, "effective_history_data_sharing_status": m.EffectiveHistoryDataSharingStatus,
			"name":      m.Name,
			"partition": m.Partitions,
			"shared_as": m.SharedAs, "effective_shared_as": m.EffectiveSharedAs,
			"start_version": m.StartVersion, "effective_start_version": m.EffectiveStartVersion,
			"status":           m.Status,
			"string_shared_as": m.StringSharedAs, "effective_string_shared_as": m.EffectiveStringSharedAs,
		})
}

// Type implements basetypes.ObjectValuable.
func (m SharedDataObject_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"added_at":                              types.Int64Type,
			"added_by":                              types.StringType,
			"cdf_enabled":                           types.BoolType,
			"effective_cdf_enabled":                 types.BoolType,
			"comment":                               types.StringType,
			"content":                               types.StringType,
			"data_object_type":                      types.StringType,
			"history_data_sharing_status":           types.StringType,
			"effective_history_data_sharing_status": types.StringType,
			"name":                                  types.StringType,
			"partition": basetypes.ListType{
				ElemType: Partition_SdkV2{}.Type(ctx),
			},
			"shared_as":                  types.StringType,
			"effective_shared_as":        types.StringType,
			"start_version":              types.Int64Type,
			"effective_start_version":    types.Int64Type,
			"status":                     types.StringType,
			"string_shared_as":           types.StringType,
			"effective_string_shared_as": types.StringType,
		},
	}
}

// GetPartitions returns the value of the Partitions field in SharedDataObject_SdkV2 as
// a slice of Partition_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *SharedDataObject_SdkV2) GetPartitions(ctx context.Context) ([]Partition_SdkV2, bool) {
	if m.Partitions.IsNull() || m.Partitions.IsUnknown() {
		return nil, false
	}
	var v []Partition_SdkV2
	d := m.Partitions.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetPartitions sets the value of the Partitions field in SharedDataObject_SdkV2.
func (m *SharedDataObject_SdkV2) SetPartitions(ctx context.Context, v []Partition_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["partition"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Partitions = types.ListValueMust(t, vs)
}

type SharedDataObjectUpdate_SdkV2 struct {
	// One of: **ADD**, **REMOVE**, **UPDATE**. **ADD** adds the data object to
	// the share, **REMOVE** removes it, and **UPDATE** changes the properties
	// of a data object that is already in the share.
	Action types.String `tfsdk:"action"`
	// The data object that is being added, removed, or updated.
	DataObject types.List `tfsdk:"data_object"`
}

func (to *SharedDataObjectUpdate_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from SharedDataObjectUpdate_SdkV2) {
	if !from.DataObject.IsNull() && !from.DataObject.IsUnknown() {
		if toDataObject, ok := to.GetDataObject(ctx); ok {
			if fromDataObject, ok := from.GetDataObject(ctx); ok {
				// Recursively sync the fields of DataObject
				toDataObject.SyncFieldsDuringCreateOrUpdate(ctx, fromDataObject)
				to.SetDataObject(ctx, toDataObject)
			}
		}
	}
}

func (to *SharedDataObjectUpdate_SdkV2) SyncFieldsDuringRead(ctx context.Context, from SharedDataObjectUpdate_SdkV2) {
	if !from.DataObject.IsNull() && !from.DataObject.IsUnknown() {
		if toDataObject, ok := to.GetDataObject(ctx); ok {
			if fromDataObject, ok := from.GetDataObject(ctx); ok {
				toDataObject.SyncFieldsDuringRead(ctx, fromDataObject)
				to.SetDataObject(ctx, toDataObject)
			}
		}
	}
}

func (m SharedDataObjectUpdate_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["action"] = attrs["action"].SetOptional()
	attrs["data_object"] = attrs["data_object"].SetOptional()
	attrs["data_object"] = attrs["data_object"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in SharedDataObjectUpdate.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m SharedDataObjectUpdate_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"data_object": reflect.TypeFor[SharedDataObject_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, SharedDataObjectUpdate_SdkV2
// only implements ToObjectValue() and Type().
func (m SharedDataObjectUpdate_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"action":      m.Action,
			"data_object": m.DataObject,
		})
}

// Type implements basetypes.ObjectValuable.
func (m SharedDataObjectUpdate_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"action": types.StringType,
			"data_object": basetypes.ListType{
				ElemType: SharedDataObject_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetDataObject returns the value of the DataObject field in SharedDataObjectUpdate_SdkV2 as
// a SharedDataObject_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *SharedDataObjectUpdate_SdkV2) GetDataObject(ctx context.Context) (SharedDataObject_SdkV2, bool) {
	var e SharedDataObject_SdkV2
	if m.DataObject.IsNull() || m.DataObject.IsUnknown() {
		return e, false
	}
	var v []SharedDataObject_SdkV2
	d := m.DataObject.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetDataObject sets the value of the DataObject field in SharedDataObjectUpdate_SdkV2.
func (m *SharedDataObjectUpdate_SdkV2) SetDataObject(ctx context.Context, v SharedDataObject_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["data_object"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.DataObject = types.ListValueMust(t, vs)
}

type SharesListRequest_SdkV2 struct {
	// Maximum number of shares to return. - when set to 0, the page length is
	// set to a server configured value (recommended); - when set to a value
	// greater than 0, the page length is the minimum of this value and a server
	// configured value; - when set to a value less than 0, an invalid parameter
	// error is returned; - If not set, all valid shares are returned (not
	// recommended). - Note: The number of returned shares might be less than
	// the specified max_results size, even zero. The only definitive indication
	// that no further shares can be fetched is when the next_page_token is
	// unset from the response.
	MaxResults types.Int64 `tfsdk:"-"`
	// Opaque pagination token to go to next page based on previous query.
	PageToken types.String `tfsdk:"-"`
}

func (to *SharesListRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from SharesListRequest_SdkV2) {
}

func (to *SharesListRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from SharesListRequest_SdkV2) {
}

func (m SharesListRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["max_results"] = attrs["max_results"].SetOptional()
	attrs["page_token"] = attrs["page_token"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in SharesListRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m SharesListRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, SharesListRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m SharesListRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"max_results": m.MaxResults,
			"page_token":  m.PageToken,
		})
}

// Type implements basetypes.ObjectValuable.
func (m SharesListRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"max_results": types.Int64Type,
			"page_token":  types.StringType,
		},
	}
}

// An agent skill shared through a Delta Sharing share, as served to a
// recipient.
type Skill_SdkV2 struct {
	// The name from the skill bundle frontmatter, which may differ from the
	// resource name.
	BundleName types.String `tfsdk:"bundle_name"`
	// The comment of the skill.
	Comment types.String `tfsdk:"comment"`
	// The bundle description parsed from the skill bundle's SKILL.md
	// frontmatter.
	Description types.String `tfsdk:"description"`
	// The shared-object ID that recipients match replicas on. For a skill
	// shared through its schema, which has no shared-object row, this is
	// derived from the shared schema and the skill.
	Id types.String `tfsdk:"id"`
	// The name of the skill.
	Name types.String `tfsdk:"name"`
	// The name of the schema that the skill belongs to.
	Schema types.String `tfsdk:"schema"`
	// The name of the share that the skill belongs to.
	Share types.String `tfsdk:"share"`
	// The id of the share that the skill belongs to.
	ShareId types.String `tfsdk:"share_id"`
}

func (to *Skill_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from Skill_SdkV2) {
}

func (to *Skill_SdkV2) SyncFieldsDuringRead(ctx context.Context, from Skill_SdkV2) {
}

func (m Skill_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["bundle_name"] = attrs["bundle_name"].SetOptional()
	attrs["comment"] = attrs["comment"].SetOptional()
	attrs["description"] = attrs["description"].SetOptional()
	attrs["id"] = attrs["id"].SetOptional()
	attrs["name"] = attrs["name"].SetOptional()
	attrs["schema"] = attrs["schema"].SetOptional()
	attrs["share"] = attrs["share"].SetOptional()
	attrs["share_id"] = attrs["share_id"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in Skill.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m Skill_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, Skill_SdkV2
// only implements ToObjectValue() and Type().
func (m Skill_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"bundle_name": m.BundleName,
			"comment":     m.Comment,
			"description": m.Description,
			"id":          m.Id,
			"name":        m.Name,
			"schema":      m.Schema,
			"share":       m.Share,
			"share_id":    m.ShareId,
		})
}

// Type implements basetypes.ObjectValuable.
func (m Skill_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"bundle_name": types.StringType,
			"comment":     types.StringType,
			"description": types.StringType,
			"id":          types.StringType,
			"name":        types.StringType,
			"schema":      types.StringType,
			"share":       types.StringType,
			"share_id":    types.StringType,
		},
	}
}

type Table_SdkV2 struct {
	// The comment of the table.
	Comment types.String `tfsdk:"comment"`
	// The id of the table.
	Id types.String `tfsdk:"id"`
	// The catalog and schema of the materialized table
	MaterializationNamespace types.String `tfsdk:"materialization_namespace"`
	// The name of a materialized table.
	MaterializedTableName types.String `tfsdk:"materialized_table_name"`
	// The name of the table.
	Name types.String `tfsdk:"name"`
	// The name of the schema that the table belongs to.
	Schema types.String `tfsdk:"schema"`
	// The name of the share that the table belongs to.
	Share types.String `tfsdk:"share"`
	// The id of the share that the table belongs to.
	ShareId types.String `tfsdk:"share_id"`
	// The Tags of the table.
	Tags types.List `tfsdk:"tags"`
}

func (to *Table_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from Table_SdkV2) {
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
}

func (to *Table_SdkV2) SyncFieldsDuringRead(ctx context.Context, from Table_SdkV2) {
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
}

func (m Table_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["comment"] = attrs["comment"].SetOptional()
	attrs["id"] = attrs["id"].SetOptional()
	attrs["materialization_namespace"] = attrs["materialization_namespace"].SetOptional()
	attrs["materialized_table_name"] = attrs["materialized_table_name"].SetOptional()
	attrs["name"] = attrs["name"].SetOptional()
	attrs["schema"] = attrs["schema"].SetOptional()
	attrs["share"] = attrs["share"].SetOptional()
	attrs["share_id"] = attrs["share_id"].SetOptional()
	attrs["tags"] = attrs["tags"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in Table.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m Table_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"tags": reflect.TypeFor[catalog_tf.TagKeyValue_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, Table_SdkV2
// only implements ToObjectValue() and Type().
func (m Table_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"comment":                   m.Comment,
			"id":                        m.Id,
			"materialization_namespace": m.MaterializationNamespace,
			"materialized_table_name":   m.MaterializedTableName,
			"name":                      m.Name,
			"schema":                    m.Schema,
			"share":                     m.Share,
			"share_id":                  m.ShareId,
			"tags":                      m.Tags,
		})
}

// Type implements basetypes.ObjectValuable.
func (m Table_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"comment":                   types.StringType,
			"id":                        types.StringType,
			"materialization_namespace": types.StringType,
			"materialized_table_name":   types.StringType,
			"name":                      types.StringType,
			"schema":                    types.StringType,
			"share":                     types.StringType,
			"share_id":                  types.StringType,
			"tags": basetypes.ListType{
				ElemType: catalog_tf.TagKeyValue_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetTags returns the value of the Tags field in Table_SdkV2 as
// a slice of catalog_tf.TagKeyValue_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *Table_SdkV2) GetTags(ctx context.Context) ([]catalog_tf.TagKeyValue_SdkV2, bool) {
	if m.Tags.IsNull() || m.Tags.IsUnknown() {
		return nil, false
	}
	var v []catalog_tf.TagKeyValue_SdkV2
	d := m.Tags.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetTags sets the value of the Tags field in Table_SdkV2.
func (m *Table_SdkV2) SetTags(ctx context.Context, v []catalog_tf.TagKeyValue_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["tags"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Tags = types.ListValueMust(t, vs)
}

type UpdateProvider_SdkV2 struct {
	// Description about the provider.
	Comment types.String `tfsdk:"comment"`
	// Name of the provider.
	Name types.String `tfsdk:"-"`
	// New name for the provider.
	NewName types.String `tfsdk:"new_name"`
	// Username of Provider owner.
	Owner types.String `tfsdk:"owner"`
	// This field is required when the __authentication_type__ is **TOKEN**,
	// **OAUTH_CLIENT_CREDENTIALS** or not provided.
	RecipientProfileStr types.String `tfsdk:"recipient_profile_str"`
}

func (to *UpdateProvider_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from UpdateProvider_SdkV2) {
}

func (to *UpdateProvider_SdkV2) SyncFieldsDuringRead(ctx context.Context, from UpdateProvider_SdkV2) {
}

func (m UpdateProvider_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["comment"] = attrs["comment"].SetOptional()
	attrs["new_name"] = attrs["new_name"].SetOptional()
	attrs["owner"] = attrs["owner"].SetOptional()
	attrs["recipient_profile_str"] = attrs["recipient_profile_str"].SetOptional()
	attrs["name"] = attrs["name"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in UpdateProvider.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m UpdateProvider_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, UpdateProvider_SdkV2
// only implements ToObjectValue() and Type().
func (m UpdateProvider_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"comment":               m.Comment,
			"name":                  m.Name,
			"new_name":              m.NewName,
			"owner":                 m.Owner,
			"recipient_profile_str": m.RecipientProfileStr,
		})
}

// Type implements basetypes.ObjectValuable.
func (m UpdateProvider_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"comment":               types.StringType,
			"name":                  types.StringType,
			"new_name":              types.StringType,
			"owner":                 types.StringType,
			"recipient_profile_str": types.StringType,
		},
	}
}

type UpdateRecipient_SdkV2 struct {
	// Description about the recipient.
	Comment types.String `tfsdk:"comment"`
	// Expiration timestamp of the token, in epoch milliseconds.
	ExpirationTime types.Int64 `tfsdk:"expiration_time"`
	// Unique identifier of the recipient.
	Id types.String `tfsdk:"id"`
	// IP addresses from which a recipient with the **TOKEN** or
	// **OIDC_FEDERATION** authentication type can access shared data. For a
	// **TOKEN** recipient, the list also restricts where the token can be
	// activated. Access is allowed from any IP address when the list is not
	// set. On update, the provided list replaces the existing one, and an empty
	// list removes the restriction. The list cannot be set when the
	// __authentication_type__ is **DATABRICKS**.
	IpAccessList types.List `tfsdk:"ip_access_list"`
	// Name of the recipient.
	Name types.String `tfsdk:"-"`
	// New name for the recipient. .
	NewName types.String `tfsdk:"new_name"`
	// Username of the recipient owner. When omitted on create, the caller
	// becomes the owner.
	Owner types.String `tfsdk:"owner"`
	// Recipient properties as map of string key-value pairs. When provided in
	// update request, the specified properties will override the existing
	// properties. To add and remove properties, one would need to perform a
	// read-modify-write.
	PropertiesKvpairs types.List `tfsdk:"properties_kvpairs"`
	// The recipient-level SecureConnect setting. Share-level settings can
	// override it. If unset at creation and the metastore's
	// `delta_sharing_secure_connect_enablement` is `NEW_RECIPIENTS_ENABLED`, it
	// is set to `ENABLED`; otherwise it stays unset, which means disabled.
	// Clean room recipients are created without it and follow the metastore's
	// `clean_room_secure_connect_enablement`; setting `ENABLED` later opts a
	// clean room recipient in, but `DISABLED` does not opt it out. Has no
	// effect, and is returned unset, for accounts where this setting is not
	// supported.
	SecureConnectEnablement types.String `tfsdk:"secure_connect_enablement"`
}

func (to *UpdateRecipient_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from UpdateRecipient_SdkV2) {
	if !from.IpAccessList.IsNull() && !from.IpAccessList.IsUnknown() {
		if toIpAccessList, ok := to.GetIpAccessList(ctx); ok {
			if fromIpAccessList, ok := from.GetIpAccessList(ctx); ok {
				// Recursively sync the fields of IpAccessList
				toIpAccessList.SyncFieldsDuringCreateOrUpdate(ctx, fromIpAccessList)
				to.SetIpAccessList(ctx, toIpAccessList)
			}
		}
	}
	if !from.PropertiesKvpairs.IsNull() && !from.PropertiesKvpairs.IsUnknown() {
		if toPropertiesKvpairs, ok := to.GetPropertiesKvpairs(ctx); ok {
			if fromPropertiesKvpairs, ok := from.GetPropertiesKvpairs(ctx); ok {
				// Recursively sync the fields of PropertiesKvpairs
				toPropertiesKvpairs.SyncFieldsDuringCreateOrUpdate(ctx, fromPropertiesKvpairs)
				to.SetPropertiesKvpairs(ctx, toPropertiesKvpairs)
			}
		}
	}
}

func (to *UpdateRecipient_SdkV2) SyncFieldsDuringRead(ctx context.Context, from UpdateRecipient_SdkV2) {
	if !from.IpAccessList.IsNull() && !from.IpAccessList.IsUnknown() {
		if toIpAccessList, ok := to.GetIpAccessList(ctx); ok {
			if fromIpAccessList, ok := from.GetIpAccessList(ctx); ok {
				toIpAccessList.SyncFieldsDuringRead(ctx, fromIpAccessList)
				to.SetIpAccessList(ctx, toIpAccessList)
			}
		}
	}
	if !from.PropertiesKvpairs.IsNull() && !from.PropertiesKvpairs.IsUnknown() {
		if toPropertiesKvpairs, ok := to.GetPropertiesKvpairs(ctx); ok {
			if fromPropertiesKvpairs, ok := from.GetPropertiesKvpairs(ctx); ok {
				toPropertiesKvpairs.SyncFieldsDuringRead(ctx, fromPropertiesKvpairs)
				to.SetPropertiesKvpairs(ctx, toPropertiesKvpairs)
			}
		}
	}
}

func (m UpdateRecipient_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["comment"] = attrs["comment"].SetOptional()
	attrs["expiration_time"] = attrs["expiration_time"].SetOptional()
	attrs["id"] = attrs["id"].SetComputed()
	attrs["ip_access_list"] = attrs["ip_access_list"].SetOptional()
	attrs["ip_access_list"] = attrs["ip_access_list"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["new_name"] = attrs["new_name"].SetOptional()
	attrs["owner"] = attrs["owner"].SetOptional()
	attrs["properties_kvpairs"] = attrs["properties_kvpairs"].SetOptional()
	attrs["properties_kvpairs"] = attrs["properties_kvpairs"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["secure_connect_enablement"] = attrs["secure_connect_enablement"].SetOptional()
	attrs["name"] = attrs["name"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in UpdateRecipient.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m UpdateRecipient_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"ip_access_list":     reflect.TypeFor[IpAccessList_SdkV2](),
		"properties_kvpairs": reflect.TypeFor[SecurablePropertiesKvPairs_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, UpdateRecipient_SdkV2
// only implements ToObjectValue() and Type().
func (m UpdateRecipient_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"comment":                   m.Comment,
			"expiration_time":           m.ExpirationTime,
			"id":                        m.Id,
			"ip_access_list":            m.IpAccessList,
			"name":                      m.Name,
			"new_name":                  m.NewName,
			"owner":                     m.Owner,
			"properties_kvpairs":        m.PropertiesKvpairs,
			"secure_connect_enablement": m.SecureConnectEnablement,
		})
}

// Type implements basetypes.ObjectValuable.
func (m UpdateRecipient_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"comment":         types.StringType,
			"expiration_time": types.Int64Type,
			"id":              types.StringType,
			"ip_access_list": basetypes.ListType{
				ElemType: IpAccessList_SdkV2{}.Type(ctx),
			},
			"name":     types.StringType,
			"new_name": types.StringType,
			"owner":    types.StringType,
			"properties_kvpairs": basetypes.ListType{
				ElemType: SecurablePropertiesKvPairs_SdkV2{}.Type(ctx),
			},
			"secure_connect_enablement": types.StringType,
		},
	}
}

// GetIpAccessList returns the value of the IpAccessList field in UpdateRecipient_SdkV2 as
// a IpAccessList_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *UpdateRecipient_SdkV2) GetIpAccessList(ctx context.Context) (IpAccessList_SdkV2, bool) {
	var e IpAccessList_SdkV2
	if m.IpAccessList.IsNull() || m.IpAccessList.IsUnknown() {
		return e, false
	}
	var v []IpAccessList_SdkV2
	d := m.IpAccessList.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetIpAccessList sets the value of the IpAccessList field in UpdateRecipient_SdkV2.
func (m *UpdateRecipient_SdkV2) SetIpAccessList(ctx context.Context, v IpAccessList_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["ip_access_list"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.IpAccessList = types.ListValueMust(t, vs)
}

// GetPropertiesKvpairs returns the value of the PropertiesKvpairs field in UpdateRecipient_SdkV2 as
// a SecurablePropertiesKvPairs_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *UpdateRecipient_SdkV2) GetPropertiesKvpairs(ctx context.Context) (SecurablePropertiesKvPairs_SdkV2, bool) {
	var e SecurablePropertiesKvPairs_SdkV2
	if m.PropertiesKvpairs.IsNull() || m.PropertiesKvpairs.IsUnknown() {
		return e, false
	}
	var v []SecurablePropertiesKvPairs_SdkV2
	d := m.PropertiesKvpairs.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetPropertiesKvpairs sets the value of the PropertiesKvpairs field in UpdateRecipient_SdkV2.
func (m *UpdateRecipient_SdkV2) SetPropertiesKvpairs(ctx context.Context, v SecurablePropertiesKvPairs_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["properties_kvpairs"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.PropertiesKvpairs = types.ListValueMust(t, vs)
}

type UpdateShare_SdkV2 struct {
	// User-provided free-form text description.
	Comment types.String `tfsdk:"comment"`
	// The name of the share.
	Name types.String `tfsdk:"-"`
	// New name for the share.
	NewName types.String `tfsdk:"new_name"`
	// Username of current owner of share.
	Owner          types.String `tfsdk:"owner"`
	EffectiveOwner types.String `tfsdk:"effective_owner"`
	// Cloud storage path, within an external location, under which the share
	// stores the notebook files added to it. When unset, notebook files are
	// stored under the metastore root storage location.
	StorageRoot types.String `tfsdk:"storage_root"`
	// Array of shared data object updates. The server limits how many updates a
	// single request can contain.
	Updates types.List `tfsdk:"updates"`
}

func (to *UpdateShare_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from UpdateShare_SdkV2) {
	to.EffectiveOwner = to.Owner
	to.Owner = from.Owner
	if !from.Updates.IsNull() && !from.Updates.IsUnknown() && to.Updates.IsNull() && len(from.Updates.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Updates, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Updates = from.Updates
	}
	if !from.Updates.IsNull() && !from.Updates.IsUnknown() {
		if toUpdates, ok := to.GetUpdates(ctx); ok {
			if fromUpdates, ok := from.GetUpdates(ctx); ok {
				// Recursively sync the fields of each Updates element by position.
				for i := range toUpdates {
					if i < len(fromUpdates) {
						toUpdates[i].SyncFieldsDuringCreateOrUpdate(ctx, fromUpdates[i])
					}
				}
				to.SetUpdates(ctx, toUpdates)
			}
		}
	}
}

func (to *UpdateShare_SdkV2) SyncFieldsDuringRead(ctx context.Context, from UpdateShare_SdkV2) {
	to.EffectiveOwner = from.EffectiveOwner
	if from.EffectiveOwner.ValueString() == to.Owner.ValueString() {
		to.Owner = from.Owner
	}
	if !from.Updates.IsNull() && !from.Updates.IsUnknown() && to.Updates.IsNull() && len(from.Updates.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Updates, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Updates = from.Updates
	}
	if !from.Updates.IsNull() && !from.Updates.IsUnknown() {
		if toUpdates, ok := to.GetUpdates(ctx); ok {
			if fromUpdates, ok := from.GetUpdates(ctx); ok {
				for i := range toUpdates {
					if i < len(fromUpdates) {
						toUpdates[i].SyncFieldsDuringRead(ctx, fromUpdates[i])
					}
				}
				to.SetUpdates(ctx, toUpdates)
			}
		}
	}
}

func (m UpdateShare_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["comment"] = attrs["comment"].SetOptional()
	attrs["new_name"] = attrs["new_name"].SetOptional()
	attrs["effective_owner"] = attrs["effective_owner"].SetComputed()
	attrs["owner"] = attrs["owner"].SetOptional()
	attrs["storage_root"] = attrs["storage_root"].SetOptional()
	attrs["updates"] = attrs["updates"].SetOptional()
	attrs["name"] = attrs["name"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in UpdateShare.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m UpdateShare_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"updates": reflect.TypeFor[SharedDataObjectUpdate_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, UpdateShare_SdkV2
// only implements ToObjectValue() and Type().
func (m UpdateShare_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"comment":  m.Comment,
			"name":     m.Name,
			"new_name": m.NewName,
			"owner":    m.Owner, "effective_owner": m.EffectiveOwner,
			"storage_root": m.StorageRoot,
			"updates":      m.Updates,
		})
}

// Type implements basetypes.ObjectValuable.
func (m UpdateShare_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"comment":         types.StringType,
			"name":            types.StringType,
			"new_name":        types.StringType,
			"owner":           types.StringType,
			"effective_owner": types.StringType,
			"storage_root":    types.StringType,
			"updates": basetypes.ListType{
				ElemType: SharedDataObjectUpdate_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetUpdates returns the value of the Updates field in UpdateShare_SdkV2 as
// a slice of SharedDataObjectUpdate_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *UpdateShare_SdkV2) GetUpdates(ctx context.Context) ([]SharedDataObjectUpdate_SdkV2, bool) {
	if m.Updates.IsNull() || m.Updates.IsUnknown() {
		return nil, false
	}
	var v []SharedDataObjectUpdate_SdkV2
	d := m.Updates.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetUpdates sets the value of the Updates field in UpdateShare_SdkV2.
func (m *UpdateShare_SdkV2) SetUpdates(ctx context.Context, v []SharedDataObjectUpdate_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["updates"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Updates = types.ListValueMust(t, vs)
}

type UpdateSharePermissions_SdkV2 struct {
	// Array of permissions change objects.
	Changes types.List `tfsdk:"changes"`
	// The name of the share.
	Name types.String `tfsdk:"-"`
	// Optional. Whether to return the latest permissions list of the share in
	// the response.
	OmitPermissionsList types.Bool `tfsdk:"omit_permissions_list"`
}

func (to *UpdateSharePermissions_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from UpdateSharePermissions_SdkV2) {
	if !from.Changes.IsNull() && !from.Changes.IsUnknown() && to.Changes.IsNull() && len(from.Changes.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Changes, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Changes = from.Changes
	}
	if !from.Changes.IsNull() && !from.Changes.IsUnknown() {
		if toChanges, ok := to.GetChanges(ctx); ok {
			if fromChanges, ok := from.GetChanges(ctx); ok {
				// Recursively sync the fields of each Changes element by position.
				for i := range toChanges {
					if i < len(fromChanges) {
						toChanges[i].SyncFieldsDuringCreateOrUpdate(ctx, fromChanges[i])
					}
				}
				to.SetChanges(ctx, toChanges)
			}
		}
	}
}

func (to *UpdateSharePermissions_SdkV2) SyncFieldsDuringRead(ctx context.Context, from UpdateSharePermissions_SdkV2) {
	if !from.Changes.IsNull() && !from.Changes.IsUnknown() && to.Changes.IsNull() && len(from.Changes.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Changes, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Changes = from.Changes
	}
	if !from.Changes.IsNull() && !from.Changes.IsUnknown() {
		if toChanges, ok := to.GetChanges(ctx); ok {
			if fromChanges, ok := from.GetChanges(ctx); ok {
				for i := range toChanges {
					if i < len(fromChanges) {
						toChanges[i].SyncFieldsDuringRead(ctx, fromChanges[i])
					}
				}
				to.SetChanges(ctx, toChanges)
			}
		}
	}
}

func (m UpdateSharePermissions_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["changes"] = attrs["changes"].SetOptional()
	attrs["omit_permissions_list"] = attrs["omit_permissions_list"].SetOptional()
	attrs["name"] = attrs["name"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in UpdateSharePermissions.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m UpdateSharePermissions_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"changes": reflect.TypeFor[PermissionsChange_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, UpdateSharePermissions_SdkV2
// only implements ToObjectValue() and Type().
func (m UpdateSharePermissions_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"changes":               m.Changes,
			"name":                  m.Name,
			"omit_permissions_list": m.OmitPermissionsList,
		})
}

// Type implements basetypes.ObjectValuable.
func (m UpdateSharePermissions_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"changes": basetypes.ListType{
				ElemType: PermissionsChange_SdkV2{}.Type(ctx),
			},
			"name":                  types.StringType,
			"omit_permissions_list": types.BoolType,
		},
	}
}

// GetChanges returns the value of the Changes field in UpdateSharePermissions_SdkV2 as
// a slice of PermissionsChange_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *UpdateSharePermissions_SdkV2) GetChanges(ctx context.Context) ([]PermissionsChange_SdkV2, bool) {
	if m.Changes.IsNull() || m.Changes.IsUnknown() {
		return nil, false
	}
	var v []PermissionsChange_SdkV2
	d := m.Changes.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetChanges sets the value of the Changes field in UpdateSharePermissions_SdkV2.
func (m *UpdateSharePermissions_SdkV2) SetChanges(ctx context.Context, v []PermissionsChange_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["changes"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Changes = types.ListValueMust(t, vs)
}

type UpdateSharePermissionsResponse_SdkV2 struct {
	// The privileges assigned to each principal
	PrivilegeAssignments types.List `tfsdk:"privilege_assignments"`
}

func (to *UpdateSharePermissionsResponse_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from UpdateSharePermissionsResponse_SdkV2) {
	if !from.PrivilegeAssignments.IsNull() && !from.PrivilegeAssignments.IsUnknown() && to.PrivilegeAssignments.IsNull() && len(from.PrivilegeAssignments.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for PrivilegeAssignments, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.PrivilegeAssignments = from.PrivilegeAssignments
	}
	if !from.PrivilegeAssignments.IsNull() && !from.PrivilegeAssignments.IsUnknown() {
		if toPrivilegeAssignments, ok := to.GetPrivilegeAssignments(ctx); ok {
			if fromPrivilegeAssignments, ok := from.GetPrivilegeAssignments(ctx); ok {
				// Recursively sync the fields of each PrivilegeAssignments element by position.
				for i := range toPrivilegeAssignments {
					if i < len(fromPrivilegeAssignments) {
						toPrivilegeAssignments[i].SyncFieldsDuringCreateOrUpdate(ctx, fromPrivilegeAssignments[i])
					}
				}
				to.SetPrivilegeAssignments(ctx, toPrivilegeAssignments)
			}
		}
	}
}

func (to *UpdateSharePermissionsResponse_SdkV2) SyncFieldsDuringRead(ctx context.Context, from UpdateSharePermissionsResponse_SdkV2) {
	if !from.PrivilegeAssignments.IsNull() && !from.PrivilegeAssignments.IsUnknown() && to.PrivilegeAssignments.IsNull() && len(from.PrivilegeAssignments.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for PrivilegeAssignments, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.PrivilegeAssignments = from.PrivilegeAssignments
	}
	if !from.PrivilegeAssignments.IsNull() && !from.PrivilegeAssignments.IsUnknown() {
		if toPrivilegeAssignments, ok := to.GetPrivilegeAssignments(ctx); ok {
			if fromPrivilegeAssignments, ok := from.GetPrivilegeAssignments(ctx); ok {
				for i := range toPrivilegeAssignments {
					if i < len(fromPrivilegeAssignments) {
						toPrivilegeAssignments[i].SyncFieldsDuringRead(ctx, fromPrivilegeAssignments[i])
					}
				}
				to.SetPrivilegeAssignments(ctx, toPrivilegeAssignments)
			}
		}
	}
}

func (m UpdateSharePermissionsResponse_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["privilege_assignments"] = attrs["privilege_assignments"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in UpdateSharePermissionsResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m UpdateSharePermissionsResponse_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"privilege_assignments": reflect.TypeFor[PrivilegeAssignment_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, UpdateSharePermissionsResponse_SdkV2
// only implements ToObjectValue() and Type().
func (m UpdateSharePermissionsResponse_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"privilege_assignments": m.PrivilegeAssignments,
		})
}

// Type implements basetypes.ObjectValuable.
func (m UpdateSharePermissionsResponse_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"privilege_assignments": basetypes.ListType{
				ElemType: PrivilegeAssignment_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetPrivilegeAssignments returns the value of the PrivilegeAssignments field in UpdateSharePermissionsResponse_SdkV2 as
// a slice of PrivilegeAssignment_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *UpdateSharePermissionsResponse_SdkV2) GetPrivilegeAssignments(ctx context.Context) ([]PrivilegeAssignment_SdkV2, bool) {
	if m.PrivilegeAssignments.IsNull() || m.PrivilegeAssignments.IsUnknown() {
		return nil, false
	}
	var v []PrivilegeAssignment_SdkV2
	d := m.PrivilegeAssignments.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetPrivilegeAssignments sets the value of the PrivilegeAssignments field in UpdateSharePermissionsResponse_SdkV2.
func (m *UpdateSharePermissionsResponse_SdkV2) SetPrivilegeAssignments(ctx context.Context, v []PrivilegeAssignment_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["privilege_assignments"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.PrivilegeAssignments = types.ListValueMust(t, vs)
}

type Volume_SdkV2 struct {
	// The comment of the volume.
	Comment types.String `tfsdk:"comment"`
	// This id maps to the shared_volume_id in database Recipient needs
	// shared_volume_id for recon to check if this volume is already in
	// recipient's DB or not.
	Id types.String `tfsdk:"id"`
	// The name of the volume.
	Name types.String `tfsdk:"name"`
	// The name of the schema that the volume belongs to.
	Schema types.String `tfsdk:"schema"`
	// The name of the share that the volume belongs to.
	Share types.String `tfsdk:"share"`
	// / The id of the share that the volume belongs to.
	ShareId types.String `tfsdk:"share_id"`
	// The tags of the volume.
	Tags types.List `tfsdk:"tags"`
}

func (to *Volume_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from Volume_SdkV2) {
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
}

func (to *Volume_SdkV2) SyncFieldsDuringRead(ctx context.Context, from Volume_SdkV2) {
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
}

func (m Volume_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["comment"] = attrs["comment"].SetOptional()
	attrs["id"] = attrs["id"].SetOptional()
	attrs["name"] = attrs["name"].SetOptional()
	attrs["schema"] = attrs["schema"].SetOptional()
	attrs["share"] = attrs["share"].SetOptional()
	attrs["share_id"] = attrs["share_id"].SetOptional()
	attrs["tags"] = attrs["tags"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in Volume.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m Volume_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"tags": reflect.TypeFor[catalog_tf.TagKeyValue_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, Volume_SdkV2
// only implements ToObjectValue() and Type().
func (m Volume_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"comment":  m.Comment,
			"id":       m.Id,
			"name":     m.Name,
			"schema":   m.Schema,
			"share":    m.Share,
			"share_id": m.ShareId,
			"tags":     m.Tags,
		})
}

// Type implements basetypes.ObjectValuable.
func (m Volume_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"comment":  types.StringType,
			"id":       types.StringType,
			"name":     types.StringType,
			"schema":   types.StringType,
			"share":    types.StringType,
			"share_id": types.StringType,
			"tags": basetypes.ListType{
				ElemType: catalog_tf.TagKeyValue_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetTags returns the value of the Tags field in Volume_SdkV2 as
// a slice of catalog_tf.TagKeyValue_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *Volume_SdkV2) GetTags(ctx context.Context) ([]catalog_tf.TagKeyValue_SdkV2, bool) {
	if m.Tags.IsNull() || m.Tags.IsUnknown() {
		return nil, false
	}
	var v []catalog_tf.TagKeyValue_SdkV2
	d := m.Tags.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetTags sets the value of the Tags field in Volume_SdkV2.
func (m *Volume_SdkV2) SetTags(ctx context.Context, v []catalog_tf.TagKeyValue_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["tags"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Tags = types.ListValueMust(t, vs)
}
