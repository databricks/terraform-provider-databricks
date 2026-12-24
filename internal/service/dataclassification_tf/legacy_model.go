// Code generated from OpenAPI specs by Databricks SDK Generator. DO NOT EDIT.
/*
These generated types are for terraform plugin framework to interact with the terraform state conveniently.

These types follow the same structure as the types in go-sdk.
The only difference is that the primitive types are no longer using the go-native types, but with tfsdk types.
Plus the json tags get converted into tfsdk tags.
We use go-native types for lists and maps intentionally for the ease for converting these types into the go-sdk types.
*/

package dataclassification_tf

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

// Auto-tagging configuration for a classification tag. When enabled, detected
// columns are automatically tagged with Unity Catalog tags.
type AutoTaggingConfig_SdkV2 struct {
	// Whether auto-tagging is enabled or disabled for this classification tag.
	AutoTaggingMode types.String `tfsdk:"auto_tagging_mode"`
	// The tag key that auto-tagging applies. A built-in class uses its system
	// tag (e.g., "class.name", "class.location") unless its classifier sets
	// another key; a custom class uses a governance tag key. The built-in tags
	// are listed at
	// https://docs.databricks.com/aws/en/data-governance/unity-catalog/data-classification-tags.
	ClassificationTag types.String `tfsdk:"classification_tag"`
}

func (to *AutoTaggingConfig_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from AutoTaggingConfig_SdkV2) {
}

func (to *AutoTaggingConfig_SdkV2) SyncFieldsDuringRead(ctx context.Context, from AutoTaggingConfig_SdkV2) {
}

func (m AutoTaggingConfig_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["auto_tagging_mode"] = attrs["auto_tagging_mode"].SetRequired()
	attrs["classification_tag"] = attrs["classification_tag"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in AutoTaggingConfig.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m AutoTaggingConfig_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, AutoTaggingConfig_SdkV2
// only implements ToObjectValue() and Type().
func (m AutoTaggingConfig_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"auto_tagging_mode":  m.AutoTaggingMode,
			"classification_tag": m.ClassificationTag,
		})
}

// Type implements basetypes.ObjectValuable.
func (m AutoTaggingConfig_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"auto_tagging_mode":  types.StringType,
			"classification_tag": types.StringType,
		},
	}
}

// Data Classification configuration for a Unity Catalog catalog. This message
// follows the "At Most One Resource" pattern: at most one CatalogConfig exists
// per catalog. - Full CRUD operations are supported: Create enables Data
// Classification, Delete disables it - It has no unique identifier of its own
// and uses its parent catalog's identifier (catalog_name)
type CatalogConfig_SdkV2 struct {
	// Auto-tagging configurations that apply to this catalog. Each entry
	// overrides the metastore-level auto-tagging setting for its classification
	// tag; tags without an entry inherit the metastore-level setting.
	AutoTagConfigs types.List `tfsdk:"auto_tag_configs"`
	// Schemas to exclude from the scan, each named relative to the parent
	// catalog. If specified, all schemas except the specified ones will be
	// scanned, including schemas created later. Mutually exclusive with
	// `included_schemas`: only one may be set per request. If neither
	// `included_schemas` nor `excluded_schemas` is set, all schemas are
	// scanned.
	ExcludedSchemas types.List `tfsdk:"excluded_schemas"`
	// Schemas to include in the scan, each named relative to the parent
	// catalog. If specified, only listed schemas will be scanned. Schemas
	// created later are not scanned until you add them to the list. Mutually
	// exclusive with `excluded_schemas`: only one may be set per request. If
	// neither `included_schemas` nor `excluded_schemas` is set, all schemas are
	// scanned.
	IncludedSchemas types.List `tfsdk:"included_schemas"`
	// Resource name in the format: catalogs/{catalog_name}/config.
	Name types.String `tfsdk:"name"`
}

func (to *CatalogConfig_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from CatalogConfig_SdkV2) {
	if !from.AutoTagConfigs.IsNull() && !from.AutoTagConfigs.IsUnknown() && to.AutoTagConfigs.IsNull() && len(from.AutoTagConfigs.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for AutoTagConfigs, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.AutoTagConfigs = from.AutoTagConfigs
	}
	if !from.AutoTagConfigs.IsNull() && !from.AutoTagConfigs.IsUnknown() {
		if toAutoTagConfigs, ok := to.GetAutoTagConfigs(ctx); ok {
			if fromAutoTagConfigs, ok := from.GetAutoTagConfigs(ctx); ok {
				// Recursively sync the fields of each AutoTagConfigs element by position.
				for i := range toAutoTagConfigs {
					if i < len(fromAutoTagConfigs) {
						toAutoTagConfigs[i].SyncFieldsDuringCreateOrUpdate(ctx, fromAutoTagConfigs[i])
					}
				}
				to.SetAutoTagConfigs(ctx, toAutoTagConfigs)
			}
		}
	}
	if !from.ExcludedSchemas.IsNull() && !from.ExcludedSchemas.IsUnknown() {
		if toExcludedSchemas, ok := to.GetExcludedSchemas(ctx); ok {
			if fromExcludedSchemas, ok := from.GetExcludedSchemas(ctx); ok {
				// Recursively sync the fields of ExcludedSchemas
				toExcludedSchemas.SyncFieldsDuringCreateOrUpdate(ctx, fromExcludedSchemas)
				to.SetExcludedSchemas(ctx, toExcludedSchemas)
			}
		}
	}
	if !from.IncludedSchemas.IsNull() && !from.IncludedSchemas.IsUnknown() {
		if toIncludedSchemas, ok := to.GetIncludedSchemas(ctx); ok {
			if fromIncludedSchemas, ok := from.GetIncludedSchemas(ctx); ok {
				// Recursively sync the fields of IncludedSchemas
				toIncludedSchemas.SyncFieldsDuringCreateOrUpdate(ctx, fromIncludedSchemas)
				to.SetIncludedSchemas(ctx, toIncludedSchemas)
			}
		}
	}
}

func (to *CatalogConfig_SdkV2) SyncFieldsDuringRead(ctx context.Context, from CatalogConfig_SdkV2) {
	if !from.AutoTagConfigs.IsNull() && !from.AutoTagConfigs.IsUnknown() && to.AutoTagConfigs.IsNull() && len(from.AutoTagConfigs.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for AutoTagConfigs, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.AutoTagConfigs = from.AutoTagConfigs
	}
	if !from.AutoTagConfigs.IsNull() && !from.AutoTagConfigs.IsUnknown() {
		if toAutoTagConfigs, ok := to.GetAutoTagConfigs(ctx); ok {
			if fromAutoTagConfigs, ok := from.GetAutoTagConfigs(ctx); ok {
				for i := range toAutoTagConfigs {
					if i < len(fromAutoTagConfigs) {
						toAutoTagConfigs[i].SyncFieldsDuringRead(ctx, fromAutoTagConfigs[i])
					}
				}
				to.SetAutoTagConfigs(ctx, toAutoTagConfigs)
			}
		}
	}
	if !from.ExcludedSchemas.IsNull() && !from.ExcludedSchemas.IsUnknown() {
		if toExcludedSchemas, ok := to.GetExcludedSchemas(ctx); ok {
			if fromExcludedSchemas, ok := from.GetExcludedSchemas(ctx); ok {
				toExcludedSchemas.SyncFieldsDuringRead(ctx, fromExcludedSchemas)
				to.SetExcludedSchemas(ctx, toExcludedSchemas)
			}
		}
	}
	if !from.IncludedSchemas.IsNull() && !from.IncludedSchemas.IsUnknown() {
		if toIncludedSchemas, ok := to.GetIncludedSchemas(ctx); ok {
			if fromIncludedSchemas, ok := from.GetIncludedSchemas(ctx); ok {
				toIncludedSchemas.SyncFieldsDuringRead(ctx, fromIncludedSchemas)
				to.SetIncludedSchemas(ctx, toIncludedSchemas)
			}
		}
	}
}

func (m CatalogConfig_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["auto_tag_configs"] = attrs["auto_tag_configs"].SetOptional()
	attrs["excluded_schemas"] = attrs["excluded_schemas"].SetOptional()
	attrs["excluded_schemas"] = attrs["excluded_schemas"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["included_schemas"] = attrs["included_schemas"].SetOptional()
	attrs["included_schemas"] = attrs["included_schemas"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["name"] = attrs["name"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in CatalogConfig.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m CatalogConfig_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"auto_tag_configs": reflect.TypeFor[AutoTaggingConfig_SdkV2](),
		"excluded_schemas": reflect.TypeFor[CatalogConfigSchemaNames_SdkV2](),
		"included_schemas": reflect.TypeFor[CatalogConfigSchemaNames_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, CatalogConfig_SdkV2
// only implements ToObjectValue() and Type().
func (m CatalogConfig_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"auto_tag_configs": m.AutoTagConfigs,
			"excluded_schemas": m.ExcludedSchemas,
			"included_schemas": m.IncludedSchemas,
			"name":             m.Name,
		})
}

// Type implements basetypes.ObjectValuable.
func (m CatalogConfig_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"auto_tag_configs": basetypes.ListType{
				ElemType: AutoTaggingConfig_SdkV2{}.Type(ctx),
			},
			"excluded_schemas": basetypes.ListType{
				ElemType: CatalogConfigSchemaNames_SdkV2{}.Type(ctx),
			},
			"included_schemas": basetypes.ListType{
				ElemType: CatalogConfigSchemaNames_SdkV2{}.Type(ctx),
			},
			"name": types.StringType,
		},
	}
}

// GetAutoTagConfigs returns the value of the AutoTagConfigs field in CatalogConfig_SdkV2 as
// a slice of AutoTaggingConfig_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *CatalogConfig_SdkV2) GetAutoTagConfigs(ctx context.Context) ([]AutoTaggingConfig_SdkV2, bool) {
	if m.AutoTagConfigs.IsNull() || m.AutoTagConfigs.IsUnknown() {
		return nil, false
	}
	var v []AutoTaggingConfig_SdkV2
	d := m.AutoTagConfigs.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetAutoTagConfigs sets the value of the AutoTagConfigs field in CatalogConfig_SdkV2.
func (m *CatalogConfig_SdkV2) SetAutoTagConfigs(ctx context.Context, v []AutoTaggingConfig_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["auto_tag_configs"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.AutoTagConfigs = types.ListValueMust(t, vs)
}

// GetExcludedSchemas returns the value of the ExcludedSchemas field in CatalogConfig_SdkV2 as
// a CatalogConfigSchemaNames_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *CatalogConfig_SdkV2) GetExcludedSchemas(ctx context.Context) (CatalogConfigSchemaNames_SdkV2, bool) {
	var e CatalogConfigSchemaNames_SdkV2
	if m.ExcludedSchemas.IsNull() || m.ExcludedSchemas.IsUnknown() {
		return e, false
	}
	var v []CatalogConfigSchemaNames_SdkV2
	d := m.ExcludedSchemas.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetExcludedSchemas sets the value of the ExcludedSchemas field in CatalogConfig_SdkV2.
func (m *CatalogConfig_SdkV2) SetExcludedSchemas(ctx context.Context, v CatalogConfigSchemaNames_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["excluded_schemas"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.ExcludedSchemas = types.ListValueMust(t, vs)
}

// GetIncludedSchemas returns the value of the IncludedSchemas field in CatalogConfig_SdkV2 as
// a CatalogConfigSchemaNames_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *CatalogConfig_SdkV2) GetIncludedSchemas(ctx context.Context) (CatalogConfigSchemaNames_SdkV2, bool) {
	var e CatalogConfigSchemaNames_SdkV2
	if m.IncludedSchemas.IsNull() || m.IncludedSchemas.IsUnknown() {
		return e, false
	}
	var v []CatalogConfigSchemaNames_SdkV2
	d := m.IncludedSchemas.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetIncludedSchemas sets the value of the IncludedSchemas field in CatalogConfig_SdkV2.
func (m *CatalogConfig_SdkV2) SetIncludedSchemas(ctx context.Context, v CatalogConfigSchemaNames_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["included_schemas"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.IncludedSchemas = types.ListValueMust(t, vs)
}

// Wrapper message for a list of schema names.
type CatalogConfigSchemaNames_SdkV2 struct {
	// Schema names, each relative to the parent catalog. Must not be empty.
	Names types.List `tfsdk:"names"`
}

func (to *CatalogConfigSchemaNames_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from CatalogConfigSchemaNames_SdkV2) {
}

func (to *CatalogConfigSchemaNames_SdkV2) SyncFieldsDuringRead(ctx context.Context, from CatalogConfigSchemaNames_SdkV2) {
}

func (m CatalogConfigSchemaNames_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["names"] = attrs["names"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in CatalogConfigSchemaNames.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m CatalogConfigSchemaNames_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"names": reflect.TypeFor[types.String](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, CatalogConfigSchemaNames_SdkV2
// only implements ToObjectValue() and Type().
func (m CatalogConfigSchemaNames_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"names": m.Names,
		})
}

// Type implements basetypes.ObjectValuable.
func (m CatalogConfigSchemaNames_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"names": basetypes.ListType{
				ElemType: types.StringType,
			},
		},
	}
}

// GetNames returns the value of the Names field in CatalogConfigSchemaNames_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *CatalogConfigSchemaNames_SdkV2) GetNames(ctx context.Context) ([]types.String, bool) {
	if m.Names.IsNull() || m.Names.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.Names.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetNames sets the value of the Names field in CatalogConfigSchemaNames_SdkV2.
func (m *CatalogConfigSchemaNames_SdkV2) SetNames(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["names"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Names = types.ListValueMust(t, vs)
}

type CreateCatalogConfigRequest_SdkV2 struct {
	// The configuration to create.
	CatalogConfig types.List `tfsdk:"catalog_config"`
	// Name of the catalog to enable, in the format catalogs/{catalog_name}.
	Parent types.String `tfsdk:"-"`
}

func (to *CreateCatalogConfigRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from CreateCatalogConfigRequest_SdkV2) {
	if !from.CatalogConfig.IsNull() && !from.CatalogConfig.IsUnknown() {
		if toCatalogConfig, ok := to.GetCatalogConfig(ctx); ok {
			if fromCatalogConfig, ok := from.GetCatalogConfig(ctx); ok {
				// Recursively sync the fields of CatalogConfig
				toCatalogConfig.SyncFieldsDuringCreateOrUpdate(ctx, fromCatalogConfig)
				to.SetCatalogConfig(ctx, toCatalogConfig)
			}
		}
	}
}

func (to *CreateCatalogConfigRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from CreateCatalogConfigRequest_SdkV2) {
	if !from.CatalogConfig.IsNull() && !from.CatalogConfig.IsUnknown() {
		if toCatalogConfig, ok := to.GetCatalogConfig(ctx); ok {
			if fromCatalogConfig, ok := from.GetCatalogConfig(ctx); ok {
				toCatalogConfig.SyncFieldsDuringRead(ctx, fromCatalogConfig)
				to.SetCatalogConfig(ctx, toCatalogConfig)
			}
		}
	}
}

func (m CreateCatalogConfigRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["catalog_config"] = attrs["catalog_config"].SetRequired()
	attrs["catalog_config"] = attrs["catalog_config"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["parent"] = attrs["parent"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in CreateCatalogConfigRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m CreateCatalogConfigRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"catalog_config": reflect.TypeFor[CatalogConfig_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, CreateCatalogConfigRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m CreateCatalogConfigRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"catalog_config": m.CatalogConfig,
			"parent":         m.Parent,
		})
}

// Type implements basetypes.ObjectValuable.
func (m CreateCatalogConfigRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"catalog_config": basetypes.ListType{
				ElemType: CatalogConfig_SdkV2{}.Type(ctx),
			},
			"parent": types.StringType,
		},
	}
}

// GetCatalogConfig returns the value of the CatalogConfig field in CreateCatalogConfigRequest_SdkV2 as
// a CatalogConfig_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *CreateCatalogConfigRequest_SdkV2) GetCatalogConfig(ctx context.Context) (CatalogConfig_SdkV2, bool) {
	var e CatalogConfig_SdkV2
	if m.CatalogConfig.IsNull() || m.CatalogConfig.IsUnknown() {
		return e, false
	}
	var v []CatalogConfig_SdkV2
	d := m.CatalogConfig.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetCatalogConfig sets the value of the CatalogConfig field in CreateCatalogConfigRequest_SdkV2.
func (m *CreateCatalogConfigRequest_SdkV2) SetCatalogConfig(ctx context.Context, v CatalogConfig_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["catalog_config"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.CatalogConfig = types.ListValueMust(t, vs)
}

type DeleteCatalogConfigRequest_SdkV2 struct {
	// Resource name of the config, in the format
	// catalogs/{catalog_name}/config.
	Name types.String `tfsdk:"-"`
}

func (to *DeleteCatalogConfigRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from DeleteCatalogConfigRequest_SdkV2) {
}

func (to *DeleteCatalogConfigRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from DeleteCatalogConfigRequest_SdkV2) {
}

func (m DeleteCatalogConfigRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["name"] = attrs["name"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in DeleteCatalogConfigRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m DeleteCatalogConfigRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, DeleteCatalogConfigRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m DeleteCatalogConfigRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"name": m.Name,
		})
}

// Type implements basetypes.ObjectValuable.
func (m DeleteCatalogConfigRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"name": types.StringType,
		},
	}
}

type GetCatalogConfigRequest_SdkV2 struct {
	// Resource name of the config, in the format
	// catalogs/{catalog_name}/config.
	Name types.String `tfsdk:"-"`
}

func (to *GetCatalogConfigRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from GetCatalogConfigRequest_SdkV2) {
}

func (to *GetCatalogConfigRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from GetCatalogConfigRequest_SdkV2) {
}

func (m GetCatalogConfigRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["name"] = attrs["name"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in GetCatalogConfigRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m GetCatalogConfigRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, GetCatalogConfigRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m GetCatalogConfigRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"name": m.Name,
		})
}

// Type implements basetypes.ObjectValuable.
func (m GetCatalogConfigRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"name": types.StringType,
		},
	}
}

// Request to rescan a catalog that has Data Classification enabled.
type RescanCatalogRequest_SdkV2 struct {
	// Resource name of the catalog, in the format: catalogs/{catalog_name}.
	Name types.String `tfsdk:"-"`
}

func (to *RescanCatalogRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from RescanCatalogRequest_SdkV2) {
}

func (to *RescanCatalogRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from RescanCatalogRequest_SdkV2) {
}

func (m RescanCatalogRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["name"] = attrs["name"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in RescanCatalogRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m RescanCatalogRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, RescanCatalogRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m RescanCatalogRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"name": m.Name,
		})
}

// Type implements basetypes.ObjectValuable.
func (m RescanCatalogRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"name": types.StringType,
		},
	}
}

// Response for RescanCatalog. Empty for now; a named message lets later
// versions add fields.
type RescanCatalogResponse_SdkV2 struct {
}

func (to *RescanCatalogResponse_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from RescanCatalogResponse_SdkV2) {
}

func (to *RescanCatalogResponse_SdkV2) SyncFieldsDuringRead(ctx context.Context, from RescanCatalogResponse_SdkV2) {
}

func (m RescanCatalogResponse_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in RescanCatalogResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m RescanCatalogResponse_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, RescanCatalogResponse_SdkV2
// only implements ToObjectValue() and Type().
func (m RescanCatalogResponse_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{})
}

// Type implements basetypes.ObjectValuable.
func (m RescanCatalogResponse_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{},
	}
}

type UpdateCatalogConfigRequest_SdkV2 struct {
	// The configuration to apply to the catalog. The name field in
	// catalog_config identifies which resource to update.
	CatalogConfig types.List `tfsdk:"catalog_config"`
	// Resource name in the format: catalogs/{catalog_name}/config.
	Name types.String `tfsdk:"-"`
	// Comma-separated list of the fields of catalog_config to update, for
	// example `included_schemas`, `auto_tag_configs`, or `mode`.
	UpdateMask types.String `tfsdk:"-"`
}

func (to *UpdateCatalogConfigRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from UpdateCatalogConfigRequest_SdkV2) {
	if !from.CatalogConfig.IsNull() && !from.CatalogConfig.IsUnknown() {
		if toCatalogConfig, ok := to.GetCatalogConfig(ctx); ok {
			if fromCatalogConfig, ok := from.GetCatalogConfig(ctx); ok {
				// Recursively sync the fields of CatalogConfig
				toCatalogConfig.SyncFieldsDuringCreateOrUpdate(ctx, fromCatalogConfig)
				to.SetCatalogConfig(ctx, toCatalogConfig)
			}
		}
	}
}

func (to *UpdateCatalogConfigRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from UpdateCatalogConfigRequest_SdkV2) {
	if !from.CatalogConfig.IsNull() && !from.CatalogConfig.IsUnknown() {
		if toCatalogConfig, ok := to.GetCatalogConfig(ctx); ok {
			if fromCatalogConfig, ok := from.GetCatalogConfig(ctx); ok {
				toCatalogConfig.SyncFieldsDuringRead(ctx, fromCatalogConfig)
				to.SetCatalogConfig(ctx, toCatalogConfig)
			}
		}
	}
}

func (m UpdateCatalogConfigRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["catalog_config"] = attrs["catalog_config"].SetRequired()
	attrs["catalog_config"] = attrs["catalog_config"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["name"] = attrs["name"].SetRequired()
	attrs["update_mask"] = attrs["update_mask"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in UpdateCatalogConfigRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m UpdateCatalogConfigRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"catalog_config": reflect.TypeFor[CatalogConfig_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, UpdateCatalogConfigRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m UpdateCatalogConfigRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"catalog_config": m.CatalogConfig,
			"name":           m.Name,
			"update_mask":    m.UpdateMask,
		})
}

// Type implements basetypes.ObjectValuable.
func (m UpdateCatalogConfigRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"catalog_config": basetypes.ListType{
				ElemType: CatalogConfig_SdkV2{}.Type(ctx),
			},
			"name":        types.StringType,
			"update_mask": types.StringType,
		},
	}
}

// GetCatalogConfig returns the value of the CatalogConfig field in UpdateCatalogConfigRequest_SdkV2 as
// a CatalogConfig_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *UpdateCatalogConfigRequest_SdkV2) GetCatalogConfig(ctx context.Context) (CatalogConfig_SdkV2, bool) {
	var e CatalogConfig_SdkV2
	if m.CatalogConfig.IsNull() || m.CatalogConfig.IsUnknown() {
		return e, false
	}
	var v []CatalogConfig_SdkV2
	d := m.CatalogConfig.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetCatalogConfig sets the value of the CatalogConfig field in UpdateCatalogConfigRequest_SdkV2.
func (m *UpdateCatalogConfigRequest_SdkV2) SetCatalogConfig(ctx context.Context, v CatalogConfig_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["catalog_config"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.CatalogConfig = types.ListValueMust(t, vs)
}
