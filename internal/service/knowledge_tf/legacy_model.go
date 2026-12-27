// Code generated from OpenAPI specs by Databricks SDK Generator. DO NOT EDIT.
/*
These generated types are for terraform plugin framework to interact with the terraform state conveniently.

These types follow the same structure as the types in go-sdk.
The only difference is that the primitive types are no longer using the go-native types, but with tfsdk types.
Plus the json tags get converted into tfsdk tags.
We use go-native types for lists and maps intentionally for the ease for converting these types into the go-sdk types.
*/

package knowledge_tf

import (
	"context"
	"reflect"

	pluginfwcommon "github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/common"
	"github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/tfschema"

	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
)

// A reference or provenance link from a page to an asset. Links are immutable;
// to change the target, delete and re-create the link.
type AssetLink_SdkV2 struct {
	// Target identifier within `asset_scope_id`. Required on create. The
	// accepted format depends on `asset_type`; see the identifier rules on each
	// AssetType. For Databricks assets, pass the bare identifier rather than a
	// resource name such as `pages/{page_id}` or `queries/{query_id}`. External
	// assets use the full URL. Create and Get return table FQNs, app UUIDs,
	// query UUIDs, and native Genie space IDs.
	AssetId types.String `tfsdk:"asset_id"`
	// Containing scope of the asset. Required on create for every asset type: -
	// UC table: metastore UUID. - Workspace asset: decimal workspace ID string.
	// - Account page or external URL: the calling account UUID. Pass the bare
	// ID, without a resource-name prefix. Query and Genie links, dashboard UUID
	// inputs, and app-name inputs require this scope to match the caller's
	// workspace.
	AssetScopeId types.String `tfsdk:"asset_scope_id"`
	// Kind of asset this link points to. Required on create;
	// `ASSET_TYPE_UNSPECIFIED` is not a valid target type.
	AssetType types.String `tfsdk:"asset_type"`
	// Server-assigned creation time, formatted as an RFC 3339 timestamp in
	// JSON.
	CreateTime timetypes.RFC3339 `tfsdk:"create_time"`
	// Resource name of the link. Server-assigned on create, immutable
	// thereafter. Format:
	// `pages/{page_id}/asset-link-categories/{category}/asset-links/{link_id}`,
	// where `category` is `SOURCE` or `RELATED_ASSETS` and `link_id` is a
	// server-generated UUID. Omit on create; use the returned name for
	// Get/Delete.
	Name types.String `tfsdk:"name"`
}

func (to *AssetLink_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from AssetLink_SdkV2) {
}

func (to *AssetLink_SdkV2) SyncFieldsDuringRead(ctx context.Context, from AssetLink_SdkV2) {
}

func (m AssetLink_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["asset_id"] = attrs["asset_id"].SetRequired()
	attrs["asset_scope_id"] = attrs["asset_scope_id"].SetRequired()
	attrs["asset_type"] = attrs["asset_type"].SetRequired()
	attrs["create_time"] = attrs["create_time"].SetComputed()
	attrs["name"] = attrs["name"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in AssetLink.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m AssetLink_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, AssetLink_SdkV2
// only implements ToObjectValue() and Type().
func (m AssetLink_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"asset_id":       m.AssetId,
			"asset_scope_id": m.AssetScopeId,
			"asset_type":     m.AssetType,
			"create_time":    m.CreateTime,
			"name":           m.Name,
		})
}

// Type implements basetypes.ObjectValuable.
func (m AssetLink_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"asset_id":       types.StringType,
			"asset_scope_id": types.StringType,
			"asset_type":     types.StringType,
			"create_time":    timetypes.RFC3339{}.Type(ctx),
			"name":           types.StringType,
		},
	}
}

type CreateAssetLinkRequest_SdkV2 struct {
	// The link to create. `asset_type`, `asset_scope_id`, and `asset_id` are
	// required. The server assigns `name` and `create_time`; the path supplies
	// the page and category. A duplicate target in that category returns the
	// existing link.
	AssetLink types.List `tfsdk:"asset_link"`
	// Category collection on the page in which to create the link. Format:
	// `pages/{page_id}/asset-link-categories/{category}`, where `{category}` is
	// a `LinkCategory` value (`SOURCE` or `RELATED_ASSETS`).
	Parent types.String `tfsdk:"-"`
}

func (to *CreateAssetLinkRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from CreateAssetLinkRequest_SdkV2) {
	if !from.AssetLink.IsNull() && !from.AssetLink.IsUnknown() {
		if toAssetLink, ok := to.GetAssetLink(ctx); ok {
			if fromAssetLink, ok := from.GetAssetLink(ctx); ok {
				// Recursively sync the fields of AssetLink
				toAssetLink.SyncFieldsDuringCreateOrUpdate(ctx, fromAssetLink)
				to.SetAssetLink(ctx, toAssetLink)
			}
		}
	}
}

func (to *CreateAssetLinkRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from CreateAssetLinkRequest_SdkV2) {
	if !from.AssetLink.IsNull() && !from.AssetLink.IsUnknown() {
		if toAssetLink, ok := to.GetAssetLink(ctx); ok {
			if fromAssetLink, ok := from.GetAssetLink(ctx); ok {
				toAssetLink.SyncFieldsDuringRead(ctx, fromAssetLink)
				to.SetAssetLink(ctx, toAssetLink)
			}
		}
	}
}

func (m CreateAssetLinkRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["asset_link"] = attrs["asset_link"].SetRequired()
	attrs["asset_link"] = attrs["asset_link"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["parent"] = attrs["parent"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in CreateAssetLinkRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m CreateAssetLinkRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"asset_link": reflect.TypeFor[AssetLink_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, CreateAssetLinkRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m CreateAssetLinkRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"asset_link": m.AssetLink,
			"parent":     m.Parent,
		})
}

// Type implements basetypes.ObjectValuable.
func (m CreateAssetLinkRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"asset_link": basetypes.ListType{
				ElemType: AssetLink_SdkV2{}.Type(ctx),
			},
			"parent": types.StringType,
		},
	}
}

// GetAssetLink returns the value of the AssetLink field in CreateAssetLinkRequest_SdkV2 as
// a AssetLink_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *CreateAssetLinkRequest_SdkV2) GetAssetLink(ctx context.Context) (AssetLink_SdkV2, bool) {
	var e AssetLink_SdkV2
	if m.AssetLink.IsNull() || m.AssetLink.IsUnknown() {
		return e, false
	}
	var v []AssetLink_SdkV2
	d := m.AssetLink.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetAssetLink sets the value of the AssetLink field in CreateAssetLinkRequest_SdkV2.
func (m *CreateAssetLinkRequest_SdkV2) SetAssetLink(ctx context.Context, v AssetLink_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["asset_link"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.AssetLink = types.ListValueMust(t, vs)
}

type CreatePageRequest_SdkV2 struct {
	// The page to create. `domain` and `display_name` are required; the server
	// assigns `name`, `create_time`, and `update_time`. Other fields follow the
	// defaults and format requirements documented on Page.
	Page types.List `tfsdk:"page"`
	// Optional UUIDv4 scoped to the account and caller. Retries return the
	// current page without applying retry payload changes. Every retry must
	// pass request validation and current create permissions, plus view
	// permission on the returned page. Deletion releases the token; later
	// retries may create a new page.
	RequestId types.String `tfsdk:"-"`
}

func (to *CreatePageRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from CreatePageRequest_SdkV2) {
	if !from.Page.IsNull() && !from.Page.IsUnknown() {
		if toPage, ok := to.GetPage(ctx); ok {
			if fromPage, ok := from.GetPage(ctx); ok {
				// Recursively sync the fields of Page
				toPage.SyncFieldsDuringCreateOrUpdate(ctx, fromPage)
				to.SetPage(ctx, toPage)
			}
		}
	}
}

func (to *CreatePageRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from CreatePageRequest_SdkV2) {
	if !from.Page.IsNull() && !from.Page.IsUnknown() {
		if toPage, ok := to.GetPage(ctx); ok {
			if fromPage, ok := from.GetPage(ctx); ok {
				toPage.SyncFieldsDuringRead(ctx, fromPage)
				to.SetPage(ctx, toPage)
			}
		}
	}
}

func (m CreatePageRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["page"] = attrs["page"].SetRequired()
	attrs["page"] = attrs["page"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["request_id"] = attrs["request_id"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in CreatePageRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m CreatePageRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"page": reflect.TypeFor[Page_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, CreatePageRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m CreatePageRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"page":       m.Page,
			"request_id": m.RequestId,
		})
}

// Type implements basetypes.ObjectValuable.
func (m CreatePageRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"page": basetypes.ListType{
				ElemType: Page_SdkV2{}.Type(ctx),
			},
			"request_id": types.StringType,
		},
	}
}

// GetPage returns the value of the Page field in CreatePageRequest_SdkV2 as
// a Page_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *CreatePageRequest_SdkV2) GetPage(ctx context.Context) (Page_SdkV2, bool) {
	var e Page_SdkV2
	if m.Page.IsNull() || m.Page.IsUnknown() {
		return e, false
	}
	var v []Page_SdkV2
	d := m.Page.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetPage sets the value of the Page field in CreatePageRequest_SdkV2.
func (m *CreatePageRequest_SdkV2) SetPage(ctx context.Context, v Page_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["page"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Page = types.ListValueMust(t, vs)
}

type DeleteAssetLinkRequest_SdkV2 struct {
	// Resource name of the link to delete. Format:
	// `pages/{page_id}/asset-link-categories/{category}/asset-links/{link_id}`
	Name types.String `tfsdk:"-"`
}

func (to *DeleteAssetLinkRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from DeleteAssetLinkRequest_SdkV2) {
}

func (to *DeleteAssetLinkRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from DeleteAssetLinkRequest_SdkV2) {
}

func (m DeleteAssetLinkRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["name"] = attrs["name"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in DeleteAssetLinkRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m DeleteAssetLinkRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, DeleteAssetLinkRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m DeleteAssetLinkRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"name": m.Name,
		})
}

// Type implements basetypes.ObjectValuable.
func (m DeleteAssetLinkRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"name": types.StringType,
		},
	}
}

type DeletePageRequest_SdkV2 struct {
	// Resource name of the page to delete. Format: `pages/{page_id}`
	Name types.String `tfsdk:"-"`
}

func (to *DeletePageRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from DeletePageRequest_SdkV2) {
}

func (to *DeletePageRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from DeletePageRequest_SdkV2) {
}

func (m DeletePageRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["name"] = attrs["name"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in DeletePageRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m DeletePageRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, DeletePageRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m DeletePageRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"name": m.Name,
		})
}

// Type implements basetypes.ObjectValuable.
func (m DeletePageRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"name": types.StringType,
		},
	}
}

type GetAssetLinkRequest_SdkV2 struct {
	// Resource name of the link to retrieve. Format:
	// `pages/{page_id}/asset-link-categories/{category}/asset-links/{link_id}`
	Name types.String `tfsdk:"-"`
}

func (to *GetAssetLinkRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from GetAssetLinkRequest_SdkV2) {
}

func (to *GetAssetLinkRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from GetAssetLinkRequest_SdkV2) {
}

func (m GetAssetLinkRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["name"] = attrs["name"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in GetAssetLinkRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m GetAssetLinkRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, GetAssetLinkRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m GetAssetLinkRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"name": m.Name,
		})
}

// Type implements basetypes.ObjectValuable.
func (m GetAssetLinkRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"name": types.StringType,
		},
	}
}

type GetPageRequest_SdkV2 struct {
	// Resource name of the page to retrieve. Format: `pages/{page_id}`
	Name types.String `tfsdk:"-"`
}

func (to *GetPageRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from GetPageRequest_SdkV2) {
}

func (to *GetPageRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from GetPageRequest_SdkV2) {
}

func (m GetPageRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["name"] = attrs["name"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in GetPageRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m GetPageRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, GetPageRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m GetPageRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"name": m.Name,
		})
}

// Type implements basetypes.ObjectValuable.
func (m GetPageRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"name": types.StringType,
		},
	}
}

type ListPagesRequest_SdkV2 struct {
	// Filter clauses with double-quoted values, joined by uppercase `AND`. Each
	// field may appear once: - `domain = "domains/{domain_id}"` includes that
	// domain and its subdomains. - `state = "DRAFT"` or `state = "PUBLISHED"`
	// matches that state exactly. For example: `domain = "domains/{domain_id}"
	// AND state = "PUBLISHED"`. Other fields and operators are not supported.
	// An omitted or blank filter lists visible pages across the account,
	// subject to ListPages permissions.
	Filter types.String `tfsdk:"-"`
	// Maximum number of pages to return, from 1 to 100. Defaults to 50 when
	// omitted. The server may return fewer.
	PageSize types.Int64 `tfsdk:"-"`
	// Opaque `next_page_token` from a previous ListPages response. Omit on the
	// first request; pass it unchanged and keep the same filter when
	// continuing.
	PageToken types.String `tfsdk:"-"`
}

func (to *ListPagesRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListPagesRequest_SdkV2) {
}

func (to *ListPagesRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ListPagesRequest_SdkV2) {
}

func (m ListPagesRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["page_size"] = attrs["page_size"].SetOptional()
	attrs["page_token"] = attrs["page_token"].SetOptional()
	attrs["filter"] = attrs["filter"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListPagesRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListPagesRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListPagesRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m ListPagesRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"filter":     m.Filter,
			"page_size":  m.PageSize,
			"page_token": m.PageToken,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListPagesRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"filter":     types.StringType,
			"page_size":  types.Int64Type,
			"page_token": types.StringType,
		},
	}
}

// Response for ListPages.
type ListPagesResponse_SdkV2 struct {
	// Opaque continuation token. Pass as `page_token` to continue, even if this
	// response contains fewer than `page_size` pages or no pages. An absent or
	// empty token means there are no more results.
	NextPageToken types.String `tfsdk:"next_page_token"`
	// The requested pages. Each page includes only `name`, `display_name`,
	// `domain`, `state`, and `update_time`. Use GetPage for the full resource.
	// The list can be empty even when `next_page_token` is present.
	Pages types.List `tfsdk:"pages"`
}

func (to *ListPagesResponse_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListPagesResponse_SdkV2) {
	if !from.Pages.IsNull() && !from.Pages.IsUnknown() && to.Pages.IsNull() && len(from.Pages.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Pages, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Pages = from.Pages
	}
	if !from.Pages.IsNull() && !from.Pages.IsUnknown() {
		if toPages, ok := to.GetPages(ctx); ok {
			if fromPages, ok := from.GetPages(ctx); ok {
				// Recursively sync the fields of each Pages element by position.
				for i := range toPages {
					if i < len(fromPages) {
						toPages[i].SyncFieldsDuringCreateOrUpdate(ctx, fromPages[i])
					}
				}
				to.SetPages(ctx, toPages)
			}
		}
	}
}

func (to *ListPagesResponse_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ListPagesResponse_SdkV2) {
	if !from.Pages.IsNull() && !from.Pages.IsUnknown() && to.Pages.IsNull() && len(from.Pages.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Pages, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Pages = from.Pages
	}
	if !from.Pages.IsNull() && !from.Pages.IsUnknown() {
		if toPages, ok := to.GetPages(ctx); ok {
			if fromPages, ok := from.GetPages(ctx); ok {
				for i := range toPages {
					if i < len(fromPages) {
						toPages[i].SyncFieldsDuringRead(ctx, fromPages[i])
					}
				}
				to.SetPages(ctx, toPages)
			}
		}
	}
}

func (m ListPagesResponse_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["next_page_token"] = attrs["next_page_token"].SetOptional()
	attrs["pages"] = attrs["pages"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListPagesResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListPagesResponse_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"pages": reflect.TypeFor[Page_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListPagesResponse_SdkV2
// only implements ToObjectValue() and Type().
func (m ListPagesResponse_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"next_page_token": m.NextPageToken,
			"pages":           m.Pages,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListPagesResponse_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"next_page_token": types.StringType,
			"pages": basetypes.ListType{
				ElemType: Page_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetPages returns the value of the Pages field in ListPagesResponse_SdkV2 as
// a slice of Page_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *ListPagesResponse_SdkV2) GetPages(ctx context.Context) ([]Page_SdkV2, bool) {
	if m.Pages.IsNull() || m.Pages.IsUnknown() {
		return nil, false
	}
	var v []Page_SdkV2
	d := m.Pages.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetPages sets the value of the Pages field in ListPagesResponse_SdkV2.
func (m *ListPagesResponse_SdkV2) SetPages(ctx context.Context, v []Page_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["pages"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Pages = types.ListValueMust(t, vs)
}

// A knowledge page: a domain-scoped governance document describing a concept or
// term in the account.
type Page_SdkV2 struct {
	// Page body as Markdown text. An update replaces the entire body when
	// `body` is selected by `update_mask`.
	Body types.String `tfsdk:"body"`
	// Server-assigned creation time, formatted as an RFC 3339 timestamp in
	// JSON.
	CreateTime timetypes.RFC3339 `tfsdk:"create_time"`
	// Short description of the page. An update replaces the description when
	// `description` is selected by `update_mask`.
	Description types.String `tfsdk:"description"`
	// Human-readable title, 1 to 200 characters. Required on create and when
	// selected by `update_mask`. Published titles must be unique within the
	// domain.
	DisplayName types.String `tfsdk:"display_name"`
	// Resource name of the domain this page belongs to; format
	// `domains/{domain_id}`. Required on create and when selected by
	// `update_mask`. Use the full resource name rather than a bare domain ID.
	Domain types.String `tfsdk:"domain"`
	// Resource name in the form `pages/{page_id}`, where `page_id` is a
	// server-generated UUID. Omit on create; required to identify the page on
	// update. Get and Delete also address pages by this full resource name.
	Name types.String `tfsdk:"name"`
	// Decimal principal ID strings for the page's single owner: a user, group,
	// or service principal. Use principal IDs rather than email addresses or
	// service-principal application UUIDs. On create, an omitted or empty list
	// defaults to the caller; at most one ID may be supplied. An update
	// selecting `owner_ids` in `update_mask` must supply exactly one ID to
	// replace the owner.
	OwnerIds types.List `tfsdk:"owner_ids"`
	// Lifecycle state. Omitting it on create defaults to `DRAFT`. Set
	// `PUBLISHED` to publish or `DRAFT` to unpublish. An update selecting
	// `state` in `update_mask` must explicitly supply `DRAFT` or `PUBLISHED`.
	State types.String `tfsdk:"state"`
	// Alternate names or abbreviations. Accepts at most 50 entries, each 1 to
	// 200 characters. Values are trimmed, deduplicated, and sorted. An update
	// replaces the entire list when `synonyms` is selected by `update_mask`; an
	// empty list clears it.
	Synonyms types.List `tfsdk:"synonyms"`
	// Server-assigned last-update time, formatted as an RFC 3339 timestamp in
	// JSON.
	UpdateTime timetypes.RFC3339 `tfsdk:"update_time"`
}

func (to *Page_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from Page_SdkV2) {
	if !from.OwnerIds.IsNull() && !from.OwnerIds.IsUnknown() && to.OwnerIds.IsNull() && len(from.OwnerIds.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for OwnerIds, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.OwnerIds = from.OwnerIds
	}
	if !from.Synonyms.IsNull() && !from.Synonyms.IsUnknown() && to.Synonyms.IsNull() && len(from.Synonyms.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Synonyms, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Synonyms = from.Synonyms
	}
}

func (to *Page_SdkV2) SyncFieldsDuringRead(ctx context.Context, from Page_SdkV2) {
	if !from.OwnerIds.IsNull() && !from.OwnerIds.IsUnknown() && to.OwnerIds.IsNull() && len(from.OwnerIds.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for OwnerIds, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.OwnerIds = from.OwnerIds
	}
	if !from.Synonyms.IsNull() && !from.Synonyms.IsUnknown() && to.Synonyms.IsNull() && len(from.Synonyms.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Synonyms, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Synonyms = from.Synonyms
	}
}

func (m Page_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["body"] = attrs["body"].SetOptional()
	attrs["create_time"] = attrs["create_time"].SetComputed()
	attrs["description"] = attrs["description"].SetOptional()
	attrs["display_name"] = attrs["display_name"].SetOptional()
	attrs["domain"] = attrs["domain"].SetOptional()
	attrs["name"] = attrs["name"].SetOptional()
	attrs["owner_ids"] = attrs["owner_ids"].SetOptional()
	attrs["state"] = attrs["state"].SetOptional()
	attrs["synonyms"] = attrs["synonyms"].SetOptional()
	attrs["update_time"] = attrs["update_time"].SetComputed()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in Page.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m Page_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"owner_ids": reflect.TypeFor[types.String](),
		"synonyms":  reflect.TypeFor[types.String](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, Page_SdkV2
// only implements ToObjectValue() and Type().
func (m Page_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"body":         m.Body,
			"create_time":  m.CreateTime,
			"description":  m.Description,
			"display_name": m.DisplayName,
			"domain":       m.Domain,
			"name":         m.Name,
			"owner_ids":    m.OwnerIds,
			"state":        m.State,
			"synonyms":     m.Synonyms,
			"update_time":  m.UpdateTime,
		})
}

// Type implements basetypes.ObjectValuable.
func (m Page_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"body":         types.StringType,
			"create_time":  timetypes.RFC3339{}.Type(ctx),
			"description":  types.StringType,
			"display_name": types.StringType,
			"domain":       types.StringType,
			"name":         types.StringType,
			"owner_ids": basetypes.ListType{
				ElemType: types.StringType,
			},
			"state": types.StringType,
			"synonyms": basetypes.ListType{
				ElemType: types.StringType,
			},
			"update_time": timetypes.RFC3339{}.Type(ctx),
		},
	}
}

// GetOwnerIds returns the value of the OwnerIds field in Page_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *Page_SdkV2) GetOwnerIds(ctx context.Context) ([]types.String, bool) {
	if m.OwnerIds.IsNull() || m.OwnerIds.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.OwnerIds.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetOwnerIds sets the value of the OwnerIds field in Page_SdkV2.
func (m *Page_SdkV2) SetOwnerIds(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["owner_ids"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.OwnerIds = types.ListValueMust(t, vs)
}

// GetSynonyms returns the value of the Synonyms field in Page_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *Page_SdkV2) GetSynonyms(ctx context.Context) ([]types.String, bool) {
	if m.Synonyms.IsNull() || m.Synonyms.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.Synonyms.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetSynonyms sets the value of the Synonyms field in Page_SdkV2.
func (m *Page_SdkV2) SetSynonyms(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["synonyms"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Synonyms = types.ListValueMust(t, vs)
}

type UpdatePageRequest_SdkV2 struct {
	// Resource name in the form `pages/{page_id}`, where `page_id` is a
	// server-generated UUID. Omit on create; required to identify the page on
	// update. Get and Delete also address pages by this full resource name.
	Name types.String `tfsdk:"-"`
	// The page to update. `name` is required in the form `pages/{page_id}`.
	// Only fields selected by `update_mask` are written.
	Page types.List `tfsdk:"page"`
	// Nonempty set of Page fields to update. Supported paths are `domain`,
	// `display_name`, `body`, `synonyms`, `description`, `state`, and
	// `owner_ids`, without a `page.` prefix. Wildcards and server-assigned
	// fields are not supported. In REST requests, pass a comma-separated query
	// parameter, for example `update_mask=display_name,body`. There is no
	// implicit update of all fields.
	UpdateMask types.String `tfsdk:"-"`
}

func (to *UpdatePageRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from UpdatePageRequest_SdkV2) {
	if !from.Page.IsNull() && !from.Page.IsUnknown() {
		if toPage, ok := to.GetPage(ctx); ok {
			if fromPage, ok := from.GetPage(ctx); ok {
				// Recursively sync the fields of Page
				toPage.SyncFieldsDuringCreateOrUpdate(ctx, fromPage)
				to.SetPage(ctx, toPage)
			}
		}
	}
}

func (to *UpdatePageRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from UpdatePageRequest_SdkV2) {
	if !from.Page.IsNull() && !from.Page.IsUnknown() {
		if toPage, ok := to.GetPage(ctx); ok {
			if fromPage, ok := from.GetPage(ctx); ok {
				toPage.SyncFieldsDuringRead(ctx, fromPage)
				to.SetPage(ctx, toPage)
			}
		}
	}
}

func (m UpdatePageRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["page"] = attrs["page"].SetRequired()
	attrs["page"] = attrs["page"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["name"] = attrs["name"].SetRequired()
	attrs["update_mask"] = attrs["update_mask"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in UpdatePageRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m UpdatePageRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"page": reflect.TypeFor[Page_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, UpdatePageRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m UpdatePageRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"name":        m.Name,
			"page":        m.Page,
			"update_mask": m.UpdateMask,
		})
}

// Type implements basetypes.ObjectValuable.
func (m UpdatePageRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"name": types.StringType,
			"page": basetypes.ListType{
				ElemType: Page_SdkV2{}.Type(ctx),
			},
			"update_mask": types.StringType,
		},
	}
}

// GetPage returns the value of the Page field in UpdatePageRequest_SdkV2 as
// a Page_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *UpdatePageRequest_SdkV2) GetPage(ctx context.Context) (Page_SdkV2, bool) {
	var e Page_SdkV2
	if m.Page.IsNull() || m.Page.IsUnknown() {
		return e, false
	}
	var v []Page_SdkV2
	d := m.Page.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetPage sets the value of the Page field in UpdatePageRequest_SdkV2.
func (m *UpdatePageRequest_SdkV2) SetPage(ctx context.Context, v Page_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["page"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Page = types.ListValueMust(t, vs)
}
