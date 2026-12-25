// Code generated from OpenAPI specs by Databricks SDK Generator. DO NOT EDIT.
/*
These generated types are for terraform plugin framework to interact with the terraform state conveniently.

These types follow the same structure as the types in go-sdk.
The only difference is that the primitive types are no longer using the go-native types, but with tfsdk types.
Plus the json tags get converted into tfsdk tags.
We use go-native types for lists and maps intentionally for the ease for converting these types into the go-sdk types.
*/

package disasterrecovery_tf

import (
	"context"
	"reflect"

	pluginfwcommon "github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/common"
	"github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/tfschema"

	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
)

type CreateFailoverGroupRequest_SdkV2 struct {
	// The failover group to create.
	FailoverGroup types.List `tfsdk:"failover_group"`
	// Client-provided identifier for the failover group. Used to construct the
	// resource name as {parent}/failover-groups/{failover_group_id}.
	FailoverGroupId types.String `tfsdk:"-"`
	// The parent resource. Format: accounts/{account_id}.
	Parent types.String `tfsdk:"-"`
	// When true, validates the request without creating the failover group.
	ValidateOnly types.Bool `tfsdk:"-"`
}

func (to *CreateFailoverGroupRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from CreateFailoverGroupRequest_SdkV2) {
	if !from.FailoverGroup.IsNull() && !from.FailoverGroup.IsUnknown() {
		if toFailoverGroup, ok := to.GetFailoverGroup(ctx); ok {
			if fromFailoverGroup, ok := from.GetFailoverGroup(ctx); ok {
				// Recursively sync the fields of FailoverGroup
				toFailoverGroup.SyncFieldsDuringCreateOrUpdate(ctx, fromFailoverGroup)
				to.SetFailoverGroup(ctx, toFailoverGroup)
			}
		}
	}
}

func (to *CreateFailoverGroupRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from CreateFailoverGroupRequest_SdkV2) {
	if !from.FailoverGroup.IsNull() && !from.FailoverGroup.IsUnknown() {
		if toFailoverGroup, ok := to.GetFailoverGroup(ctx); ok {
			if fromFailoverGroup, ok := from.GetFailoverGroup(ctx); ok {
				toFailoverGroup.SyncFieldsDuringRead(ctx, fromFailoverGroup)
				to.SetFailoverGroup(ctx, toFailoverGroup)
			}
		}
	}
}

func (m CreateFailoverGroupRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["failover_group"] = attrs["failover_group"].SetRequired()
	attrs["failover_group"] = attrs["failover_group"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["parent"] = attrs["parent"].SetRequired()
	attrs["validate_only"] = attrs["validate_only"].SetOptional()
	attrs["failover_group_id"] = attrs["failover_group_id"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in CreateFailoverGroupRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m CreateFailoverGroupRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"failover_group": reflect.TypeFor[FailoverGroup_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, CreateFailoverGroupRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m CreateFailoverGroupRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"failover_group":    m.FailoverGroup,
			"failover_group_id": m.FailoverGroupId,
			"parent":            m.Parent,
			"validate_only":     m.ValidateOnly,
		})
}

// Type implements basetypes.ObjectValuable.
func (m CreateFailoverGroupRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"failover_group": basetypes.ListType{
				ElemType: FailoverGroup_SdkV2{}.Type(ctx),
			},
			"failover_group_id": types.StringType,
			"parent":            types.StringType,
			"validate_only":     types.BoolType,
		},
	}
}

// GetFailoverGroup returns the value of the FailoverGroup field in CreateFailoverGroupRequest_SdkV2 as
// a FailoverGroup_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *CreateFailoverGroupRequest_SdkV2) GetFailoverGroup(ctx context.Context) (FailoverGroup_SdkV2, bool) {
	var e FailoverGroup_SdkV2
	if m.FailoverGroup.IsNull() || m.FailoverGroup.IsUnknown() {
		return e, false
	}
	var v []FailoverGroup_SdkV2
	d := m.FailoverGroup.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetFailoverGroup sets the value of the FailoverGroup field in CreateFailoverGroupRequest_SdkV2.
func (m *CreateFailoverGroupRequest_SdkV2) SetFailoverGroup(ctx context.Context, v FailoverGroup_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["failover_group"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.FailoverGroup = types.ListValueMust(t, vs)
}

type CreateStableUrlRequest_SdkV2 struct {
	// The parent resource. Format: accounts/{account_id}.
	Parent types.String `tfsdk:"-"`
	// The stable URL to create.
	StableUrl types.List `tfsdk:"stable_url"`
	// Client-provided identifier for the stable URL. Used to construct the
	// resource name as {parent}/stable-urls/{stable_url_id}.
	StableUrlId types.String `tfsdk:"-"`
	// When true, validates the request without creating the stable URL. The
	// response previews the stable URL that would be created; for Private Link
	// workspaces `url` is empty because the hostname is assigned only on
	// creation.
	ValidateOnly types.Bool `tfsdk:"-"`
}

func (to *CreateStableUrlRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from CreateStableUrlRequest_SdkV2) {
	if !from.StableUrl.IsNull() && !from.StableUrl.IsUnknown() {
		if toStableUrl, ok := to.GetStableUrl(ctx); ok {
			if fromStableUrl, ok := from.GetStableUrl(ctx); ok {
				// Recursively sync the fields of StableUrl
				toStableUrl.SyncFieldsDuringCreateOrUpdate(ctx, fromStableUrl)
				to.SetStableUrl(ctx, toStableUrl)
			}
		}
	}
}

func (to *CreateStableUrlRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from CreateStableUrlRequest_SdkV2) {
	if !from.StableUrl.IsNull() && !from.StableUrl.IsUnknown() {
		if toStableUrl, ok := to.GetStableUrl(ctx); ok {
			if fromStableUrl, ok := from.GetStableUrl(ctx); ok {
				toStableUrl.SyncFieldsDuringRead(ctx, fromStableUrl)
				to.SetStableUrl(ctx, toStableUrl)
			}
		}
	}
}

func (m CreateStableUrlRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["stable_url"] = attrs["stable_url"].SetRequired()
	attrs["stable_url"] = attrs["stable_url"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["parent"] = attrs["parent"].SetRequired()
	attrs["validate_only"] = attrs["validate_only"].SetOptional()
	attrs["stable_url_id"] = attrs["stable_url_id"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in CreateStableUrlRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m CreateStableUrlRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"stable_url": reflect.TypeFor[StableUrl_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, CreateStableUrlRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m CreateStableUrlRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"parent":        m.Parent,
			"stable_url":    m.StableUrl,
			"stable_url_id": m.StableUrlId,
			"validate_only": m.ValidateOnly,
		})
}

// Type implements basetypes.ObjectValuable.
func (m CreateStableUrlRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"parent": types.StringType,
			"stable_url": basetypes.ListType{
				ElemType: StableUrl_SdkV2{}.Type(ctx),
			},
			"stable_url_id": types.StringType,
			"validate_only": types.BoolType,
		},
	}
}

// GetStableUrl returns the value of the StableUrl field in CreateStableUrlRequest_SdkV2 as
// a StableUrl_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *CreateStableUrlRequest_SdkV2) GetStableUrl(ctx context.Context) (StableUrl_SdkV2, bool) {
	var e StableUrl_SdkV2
	if m.StableUrl.IsNull() || m.StableUrl.IsUnknown() {
		return e, false
	}
	var v []StableUrl_SdkV2
	d := m.StableUrl.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetStableUrl sets the value of the StableUrl field in CreateStableUrlRequest_SdkV2.
func (m *CreateStableUrlRequest_SdkV2) SetStableUrl(ctx context.Context, v StableUrl_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["stable_url"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.StableUrl = types.ListValueMust(t, vs)
}

type DeleteFailoverGroupRequest_SdkV2 struct {
	// Opaque version string for optimistic locking. If provided, must match the
	// current etag. If omitted, the delete proceeds without an etag check.
	Etag types.String `tfsdk:"-"`
	// The fully qualified resource name of the failover group to delete.
	// Format: accounts/{account_id}/failover-groups/{failover_group_id}.
	Name types.String `tfsdk:"-"`
}

func (to *DeleteFailoverGroupRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from DeleteFailoverGroupRequest_SdkV2) {
}

func (to *DeleteFailoverGroupRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from DeleteFailoverGroupRequest_SdkV2) {
}

func (m DeleteFailoverGroupRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["name"] = attrs["name"].SetRequired()
	attrs["etag"] = attrs["etag"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in DeleteFailoverGroupRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m DeleteFailoverGroupRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, DeleteFailoverGroupRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m DeleteFailoverGroupRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"etag": m.Etag,
			"name": m.Name,
		})
}

// Type implements basetypes.ObjectValuable.
func (m DeleteFailoverGroupRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"etag": types.StringType,
			"name": types.StringType,
		},
	}
}

type DeleteStableUrlRequest_SdkV2 struct {
	// The fully qualified resource name. Format:
	// accounts/{account_id}/stable-urls/{stable_url_id}.
	Name types.String `tfsdk:"-"`
}

func (to *DeleteStableUrlRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from DeleteStableUrlRequest_SdkV2) {
}

func (to *DeleteStableUrlRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from DeleteStableUrlRequest_SdkV2) {
}

func (m DeleteStableUrlRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["name"] = attrs["name"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in DeleteStableUrlRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m DeleteStableUrlRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, DeleteStableUrlRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m DeleteStableUrlRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"name": m.Name,
		})
}

// Type implements basetypes.ObjectValuable.
func (m DeleteStableUrlRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"name": types.StringType,
		},
	}
}

// Request to failover a failover group to a new primary region.
type FailoverFailoverGroupRequest_SdkV2 struct {
	// Opaque version string for optimistic locking. If provided, must match the
	// current etag. If omitted, the failover proceeds regardless of current
	// state.
	Etag types.String `tfsdk:"etag"`
	// The type of failover to perform. FORCED is the only supported type.
	FailoverType types.String `tfsdk:"failover_type"`
	// The fully qualified resource name of the failover group to failover.
	// Format: accounts/{account_id}/failover-groups/{failover_group_id}.
	Name types.String `tfsdk:"-"`
	// The target primary region. Must be one of the participating regions and
	// different from the current effective_primary_region. Serves as an
	// idempotency check.
	TargetPrimaryRegion types.String `tfsdk:"target_primary_region"`
}

func (to *FailoverFailoverGroupRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from FailoverFailoverGroupRequest_SdkV2) {
}

func (to *FailoverFailoverGroupRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from FailoverFailoverGroupRequest_SdkV2) {
}

func (m FailoverFailoverGroupRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["etag"] = attrs["etag"].SetOptional()
	attrs["failover_type"] = attrs["failover_type"].SetRequired()
	attrs["target_primary_region"] = attrs["target_primary_region"].SetRequired()
	attrs["name"] = attrs["name"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in FailoverFailoverGroupRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m FailoverFailoverGroupRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, FailoverFailoverGroupRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m FailoverFailoverGroupRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"etag":                  m.Etag,
			"failover_type":         m.FailoverType,
			"name":                  m.Name,
			"target_primary_region": m.TargetPrimaryRegion,
		})
}

// Type implements basetypes.ObjectValuable.
func (m FailoverFailoverGroupRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"etag":                  types.StringType,
			"failover_type":         types.StringType,
			"name":                  types.StringType,
			"target_primary_region": types.StringType,
		},
	}
}

// A failover group manages Databricks Managed Disaster Recovery for a pair of
// workspaces in two regions. It continuously replicates the selected Unity
// Catalog catalogs and workspace assets from the primary region to the
// secondary region and lets you fail over to the secondary region; at least one
// of the two replication types must be enabled. See
// https://docs.databricks.com/aws/en/admin/managed-disaster-recovery for the
// product documentation.
type FailoverGroup_SdkV2 struct {
	// Time at which this failover group was created.
	CreateTime timetypes.RFC3339 `tfsdk:"create_time"`
	// Current effective primary region. Replication flows FROM workspaces in
	// this region. Changes after a successful failover.
	EffectivePrimaryRegion types.String `tfsdk:"effective_primary_region"`
	// Opaque version string for optimistic locking. Server-generated and
	// returned in responses.
	Etag types.String `tfsdk:"etag"`
	// True when replication errors are preventing the replication point from
	// advancing. Populated only while the failover group is INITIAL_REPLICATION
	// or ACTIVE; the blocking errors are listed in the
	// system.replication.states system table.
	HasReplicationPointBlockingErrors types.Bool `tfsdk:"has_replication_point_blocking_errors"`
	// Initial primary region. Used only in Create requests to set the starting
	// primary region, and must be one of the regions in `regions`. Not returned
	// in responses.
	InitialPrimaryRegion types.String `tfsdk:"initial_primary_region"`
	// Initial replication progress of all in-scope assets. Set only when the
	// FailoverGroup is in INITIAL_REPLICATION state.
	InitialReplicationProgress types.List `tfsdk:"initial_replication_progress"`
	// Fully qualified resource name in the format
	// accounts/{account_id}/failover-groups/{failover_group_id}.
	Name types.String `tfsdk:"name"`
	// The two cloud regions that participate in this failover group, the
	// primary and the secondary. Each workspace set contains one workspace in
	// each region.
	Regions types.List `tfsdk:"regions"`
	// The most recent point in time up to which all in-scope assets have been
	// replicated to the secondary region. Data written after this point might
	// not exist in the secondary yet and can be lost in an unplanned failover.
	// When both Unity Catalog and workspace assets are replicated, this is the
	// older of the two replication points. Not populated until the first
	// replication point exists, and not populated in ListFailoverGroups
	// responses.
	ReplicationPoint timetypes.RFC3339 `tfsdk:"replication_point"`
	// Aggregate state of the failover group across Unity Catalog and workspace
	// asset replication. The group is INITIAL_REPLICATION until it has a
	// replication point, ACTIVE while replication is in steady state and
	// failover is available, and FAILING_OVER while a failover is in progress;
	// the `*_FAILED` values mean that the last operation did not complete. Not
	// populated in ListFailoverGroups responses.
	State types.String `tfsdk:"state"`
	// Unity Catalog replication configuration: the catalogs to replicate and
	// the storage location mappings for their data. Omit it to replicate
	// workspace assets only.
	UnityCatalogAssets types.List `tfsdk:"unity_catalog_assets"`
	// Time at which this failover group was last modified.
	UpdateTime timetypes.RFC3339 `tfsdk:"update_time"`
	// Workspace sets, each containing workspaces that replicate to each other.
	// A failover group currently supports exactly one workspace set.
	WorkspaceSets types.List `tfsdk:"workspace_sets"`
}

func (to *FailoverGroup_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from FailoverGroup_SdkV2) {
	if !from.InitialPrimaryRegion.IsUnknown() && !from.InitialPrimaryRegion.IsNull() {
		// InitialPrimaryRegion is an input only field and not returned by the service, so we keep the value from the prior state.
		to.InitialPrimaryRegion = from.InitialPrimaryRegion
	}
	if !from.InitialReplicationProgress.IsNull() && !from.InitialReplicationProgress.IsUnknown() {
		if toInitialReplicationProgress, ok := to.GetInitialReplicationProgress(ctx); ok {
			if fromInitialReplicationProgress, ok := from.GetInitialReplicationProgress(ctx); ok {
				// Recursively sync the fields of InitialReplicationProgress
				toInitialReplicationProgress.SyncFieldsDuringCreateOrUpdate(ctx, fromInitialReplicationProgress)
				to.SetInitialReplicationProgress(ctx, toInitialReplicationProgress)
			}
		}
	}
	if !from.UnityCatalogAssets.IsNull() && !from.UnityCatalogAssets.IsUnknown() {
		if toUnityCatalogAssets, ok := to.GetUnityCatalogAssets(ctx); ok {
			if fromUnityCatalogAssets, ok := from.GetUnityCatalogAssets(ctx); ok {
				// Recursively sync the fields of UnityCatalogAssets
				toUnityCatalogAssets.SyncFieldsDuringCreateOrUpdate(ctx, fromUnityCatalogAssets)
				to.SetUnityCatalogAssets(ctx, toUnityCatalogAssets)
			}
		}
	}
	if !from.WorkspaceSets.IsNull() && !from.WorkspaceSets.IsUnknown() {
		if toWorkspaceSets, ok := to.GetWorkspaceSets(ctx); ok {
			if fromWorkspaceSets, ok := from.GetWorkspaceSets(ctx); ok {
				// Recursively sync the fields of each WorkspaceSets element by position.
				for i := range toWorkspaceSets {
					if i < len(fromWorkspaceSets) {
						toWorkspaceSets[i].SyncFieldsDuringCreateOrUpdate(ctx, fromWorkspaceSets[i])
					}
				}
				to.SetWorkspaceSets(ctx, toWorkspaceSets)
			}
		}
	}
}

func (to *FailoverGroup_SdkV2) SyncFieldsDuringRead(ctx context.Context, from FailoverGroup_SdkV2) {
	if !from.InitialPrimaryRegion.IsUnknown() && !from.InitialPrimaryRegion.IsNull() {
		// InitialPrimaryRegion is an input only field and not returned by the service, so we keep the value from the prior state.
		to.InitialPrimaryRegion = from.InitialPrimaryRegion
	}
	if !from.InitialReplicationProgress.IsNull() && !from.InitialReplicationProgress.IsUnknown() {
		if toInitialReplicationProgress, ok := to.GetInitialReplicationProgress(ctx); ok {
			if fromInitialReplicationProgress, ok := from.GetInitialReplicationProgress(ctx); ok {
				toInitialReplicationProgress.SyncFieldsDuringRead(ctx, fromInitialReplicationProgress)
				to.SetInitialReplicationProgress(ctx, toInitialReplicationProgress)
			}
		}
	}
	if !from.UnityCatalogAssets.IsNull() && !from.UnityCatalogAssets.IsUnknown() {
		if toUnityCatalogAssets, ok := to.GetUnityCatalogAssets(ctx); ok {
			if fromUnityCatalogAssets, ok := from.GetUnityCatalogAssets(ctx); ok {
				toUnityCatalogAssets.SyncFieldsDuringRead(ctx, fromUnityCatalogAssets)
				to.SetUnityCatalogAssets(ctx, toUnityCatalogAssets)
			}
		}
	}
	if !from.WorkspaceSets.IsNull() && !from.WorkspaceSets.IsUnknown() {
		if toWorkspaceSets, ok := to.GetWorkspaceSets(ctx); ok {
			if fromWorkspaceSets, ok := from.GetWorkspaceSets(ctx); ok {
				for i := range toWorkspaceSets {
					if i < len(fromWorkspaceSets) {
						toWorkspaceSets[i].SyncFieldsDuringRead(ctx, fromWorkspaceSets[i])
					}
				}
				to.SetWorkspaceSets(ctx, toWorkspaceSets)
			}
		}
	}
}

func (m FailoverGroup_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["create_time"] = attrs["create_time"].SetComputed()
	attrs["effective_primary_region"] = attrs["effective_primary_region"].SetComputed()
	attrs["etag"] = attrs["etag"].SetComputed()
	attrs["has_replication_point_blocking_errors"] = attrs["has_replication_point_blocking_errors"].SetComputed()
	attrs["initial_primary_region"] = attrs["initial_primary_region"].SetRequired()
	attrs["initial_primary_region"] = attrs["initial_primary_region"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.RequiresReplace()).(tfschema.AttributeBuilder)
	attrs["initial_replication_progress"] = attrs["initial_replication_progress"].SetComputed()
	attrs["initial_replication_progress"] = attrs["initial_replication_progress"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["name"] = attrs["name"].SetOptional()
	attrs["name"] = attrs["name"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.RequiresReplace()).(tfschema.AttributeBuilder)
	attrs["regions"] = attrs["regions"].SetRequired()
	attrs["regions"] = attrs["regions"].(tfschema.ListAttributeBuilder).AddPlanModifier(listplanmodifier.RequiresReplace()).(tfschema.AttributeBuilder)
	attrs["replication_point"] = attrs["replication_point"].SetComputed()
	attrs["state"] = attrs["state"].SetComputed()
	attrs["unity_catalog_assets"] = attrs["unity_catalog_assets"].SetOptional()
	attrs["unity_catalog_assets"] = attrs["unity_catalog_assets"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["update_time"] = attrs["update_time"].SetComputed()
	attrs["workspace_sets"] = attrs["workspace_sets"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in FailoverGroup.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m FailoverGroup_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"initial_replication_progress": reflect.TypeFor[InitialReplicationProgress_SdkV2](),
		"regions":                      reflect.TypeFor[types.String](),
		"unity_catalog_assets":         reflect.TypeFor[UcReplicationConfig_SdkV2](),
		"workspace_sets":               reflect.TypeFor[WorkspaceSet_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, FailoverGroup_SdkV2
// only implements ToObjectValue() and Type().
func (m FailoverGroup_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"create_time":                           m.CreateTime,
			"effective_primary_region":              m.EffectivePrimaryRegion,
			"etag":                                  m.Etag,
			"has_replication_point_blocking_errors": m.HasReplicationPointBlockingErrors,
			"initial_primary_region":                m.InitialPrimaryRegion,
			"initial_replication_progress":          m.InitialReplicationProgress,
			"name":                                  m.Name,
			"regions":                               m.Regions,
			"replication_point":                     m.ReplicationPoint,
			"state":                                 m.State,
			"unity_catalog_assets":                  m.UnityCatalogAssets,
			"update_time":                           m.UpdateTime,
			"workspace_sets":                        m.WorkspaceSets,
		})
}

// Type implements basetypes.ObjectValuable.
func (m FailoverGroup_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"create_time":                           timetypes.RFC3339{}.Type(ctx),
			"effective_primary_region":              types.StringType,
			"etag":                                  types.StringType,
			"has_replication_point_blocking_errors": types.BoolType,
			"initial_primary_region":                types.StringType,
			"initial_replication_progress": basetypes.ListType{
				ElemType: InitialReplicationProgress_SdkV2{}.Type(ctx),
			},
			"name": types.StringType,
			"regions": basetypes.ListType{
				ElemType: types.StringType,
			},
			"replication_point": timetypes.RFC3339{}.Type(ctx),
			"state":             types.StringType,
			"unity_catalog_assets": basetypes.ListType{
				ElemType: UcReplicationConfig_SdkV2{}.Type(ctx),
			},
			"update_time": timetypes.RFC3339{}.Type(ctx),
			"workspace_sets": basetypes.ListType{
				ElemType: WorkspaceSet_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetInitialReplicationProgress returns the value of the InitialReplicationProgress field in FailoverGroup_SdkV2 as
// a InitialReplicationProgress_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *FailoverGroup_SdkV2) GetInitialReplicationProgress(ctx context.Context) (InitialReplicationProgress_SdkV2, bool) {
	var e InitialReplicationProgress_SdkV2
	if m.InitialReplicationProgress.IsNull() || m.InitialReplicationProgress.IsUnknown() {
		return e, false
	}
	var v []InitialReplicationProgress_SdkV2
	d := m.InitialReplicationProgress.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetInitialReplicationProgress sets the value of the InitialReplicationProgress field in FailoverGroup_SdkV2.
func (m *FailoverGroup_SdkV2) SetInitialReplicationProgress(ctx context.Context, v InitialReplicationProgress_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["initial_replication_progress"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.InitialReplicationProgress = types.ListValueMust(t, vs)
}

// GetRegions returns the value of the Regions field in FailoverGroup_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *FailoverGroup_SdkV2) GetRegions(ctx context.Context) ([]types.String, bool) {
	if m.Regions.IsNull() || m.Regions.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.Regions.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetRegions sets the value of the Regions field in FailoverGroup_SdkV2.
func (m *FailoverGroup_SdkV2) SetRegions(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["regions"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Regions = types.ListValueMust(t, vs)
}

// GetUnityCatalogAssets returns the value of the UnityCatalogAssets field in FailoverGroup_SdkV2 as
// a UcReplicationConfig_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *FailoverGroup_SdkV2) GetUnityCatalogAssets(ctx context.Context) (UcReplicationConfig_SdkV2, bool) {
	var e UcReplicationConfig_SdkV2
	if m.UnityCatalogAssets.IsNull() || m.UnityCatalogAssets.IsUnknown() {
		return e, false
	}
	var v []UcReplicationConfig_SdkV2
	d := m.UnityCatalogAssets.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetUnityCatalogAssets sets the value of the UnityCatalogAssets field in FailoverGroup_SdkV2.
func (m *FailoverGroup_SdkV2) SetUnityCatalogAssets(ctx context.Context, v UcReplicationConfig_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["unity_catalog_assets"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.UnityCatalogAssets = types.ListValueMust(t, vs)
}

// GetWorkspaceSets returns the value of the WorkspaceSets field in FailoverGroup_SdkV2 as
// a slice of WorkspaceSet_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *FailoverGroup_SdkV2) GetWorkspaceSets(ctx context.Context) ([]WorkspaceSet_SdkV2, bool) {
	if m.WorkspaceSets.IsNull() || m.WorkspaceSets.IsUnknown() {
		return nil, false
	}
	var v []WorkspaceSet_SdkV2
	d := m.WorkspaceSets.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetWorkspaceSets sets the value of the WorkspaceSets field in FailoverGroup_SdkV2.
func (m *FailoverGroup_SdkV2) SetWorkspaceSets(ctx context.Context, v []WorkspaceSet_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["workspace_sets"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.WorkspaceSets = types.ListValueMust(t, vs)
}

type GetFailoverGroupRequest_SdkV2 struct {
	// The fully qualified resource name of the failover group. Format:
	// accounts/{account_id}/failover-groups/{failover_group_id}.
	Name types.String `tfsdk:"-"`
}

func (to *GetFailoverGroupRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from GetFailoverGroupRequest_SdkV2) {
}

func (to *GetFailoverGroupRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from GetFailoverGroupRequest_SdkV2) {
}

func (m GetFailoverGroupRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["name"] = attrs["name"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in GetFailoverGroupRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m GetFailoverGroupRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, GetFailoverGroupRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m GetFailoverGroupRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"name": m.Name,
		})
}

// Type implements basetypes.ObjectValuable.
func (m GetFailoverGroupRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"name": types.StringType,
		},
	}
}

type GetStableUrlRequest_SdkV2 struct {
	// The fully qualified resource name. Format:
	// accounts/{account_id}/stable-urls/{stable_url_id}.
	Name types.String `tfsdk:"-"`
}

func (to *GetStableUrlRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from GetStableUrlRequest_SdkV2) {
}

func (to *GetStableUrlRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from GetStableUrlRequest_SdkV2) {
}

func (m GetStableUrlRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["name"] = attrs["name"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in GetStableUrlRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m GetStableUrlRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, GetStableUrlRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m GetStableUrlRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"name": m.Name,
		})
}

// Type implements basetypes.ObjectValuable.
func (m GetStableUrlRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"name": types.StringType,
		},
	}
}

// Progress of the initial replication of all in-scope assets (Unity Catalog and
// workspace assets) of a FailoverGroup. Populated only while the FailoverGroup
// is in INITIAL_REPLICATION.
type InitialReplicationProgress_SdkV2 struct {
	// Percentage of in-scope assets replicated so far, from 0 to 100. Stays
	// below 100 while errors block the first replication point.
	Completed types.Int64 `tfsdk:"completed"`
}

func (to *InitialReplicationProgress_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from InitialReplicationProgress_SdkV2) {
}

func (to *InitialReplicationProgress_SdkV2) SyncFieldsDuringRead(ctx context.Context, from InitialReplicationProgress_SdkV2) {
}

func (m InitialReplicationProgress_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["completed"] = attrs["completed"].SetComputed()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in InitialReplicationProgress.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m InitialReplicationProgress_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, InitialReplicationProgress_SdkV2
// only implements ToObjectValue() and Type().
func (m InitialReplicationProgress_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"completed": m.Completed,
		})
}

// Type implements basetypes.ObjectValuable.
func (m InitialReplicationProgress_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"completed": types.Int64Type,
		},
	}
}

type ListFailoverGroupsRequest_SdkV2 struct {
	// Maximum number of failover groups to return per page: - when set to a
	// value greater than 0, the page length is the minimum of this value and a
	// server configured value; - when set to 0 or unset, the page length is set
	// to a server configured value (recommended); - when set to a value less
	// than 0, an invalid parameter error is returned.
	PageSize types.Int64 `tfsdk:"-"`
	// Page token received from a previous ListFailoverGroups call. Provide this
	// to retrieve the subsequent page.
	PageToken types.String `tfsdk:"-"`
	// The parent resource. Format: accounts/{account_id}.
	Parent types.String `tfsdk:"-"`
}

func (to *ListFailoverGroupsRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListFailoverGroupsRequest_SdkV2) {
}

func (to *ListFailoverGroupsRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ListFailoverGroupsRequest_SdkV2) {
}

func (m ListFailoverGroupsRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["parent"] = attrs["parent"].SetRequired()
	attrs["page_size"] = attrs["page_size"].SetOptional()
	attrs["page_token"] = attrs["page_token"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListFailoverGroupsRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListFailoverGroupsRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListFailoverGroupsRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m ListFailoverGroupsRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"page_size":  m.PageSize,
			"page_token": m.PageToken,
			"parent":     m.Parent,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListFailoverGroupsRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"page_size":  types.Int64Type,
			"page_token": types.StringType,
			"parent":     types.StringType,
		},
	}
}

// Response for listing failover groups.
type ListFailoverGroupsResponse_SdkV2 struct {
	// The failover groups for this account.
	FailoverGroups types.List `tfsdk:"failover_groups"`
	// A token that can be sent as page_token to retrieve the next page. If
	// omitted, there are no subsequent pages.
	NextPageToken types.String `tfsdk:"next_page_token"`
}

func (to *ListFailoverGroupsResponse_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListFailoverGroupsResponse_SdkV2) {
	if !from.FailoverGroups.IsNull() && !from.FailoverGroups.IsUnknown() && to.FailoverGroups.IsNull() && len(from.FailoverGroups.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for FailoverGroups, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.FailoverGroups = from.FailoverGroups
	}
	if !from.FailoverGroups.IsNull() && !from.FailoverGroups.IsUnknown() {
		if toFailoverGroups, ok := to.GetFailoverGroups(ctx); ok {
			if fromFailoverGroups, ok := from.GetFailoverGroups(ctx); ok {
				// Recursively sync the fields of each FailoverGroups element by position.
				for i := range toFailoverGroups {
					if i < len(fromFailoverGroups) {
						toFailoverGroups[i].SyncFieldsDuringCreateOrUpdate(ctx, fromFailoverGroups[i])
					}
				}
				to.SetFailoverGroups(ctx, toFailoverGroups)
			}
		}
	}
}

func (to *ListFailoverGroupsResponse_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ListFailoverGroupsResponse_SdkV2) {
	if !from.FailoverGroups.IsNull() && !from.FailoverGroups.IsUnknown() && to.FailoverGroups.IsNull() && len(from.FailoverGroups.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for FailoverGroups, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.FailoverGroups = from.FailoverGroups
	}
	if !from.FailoverGroups.IsNull() && !from.FailoverGroups.IsUnknown() {
		if toFailoverGroups, ok := to.GetFailoverGroups(ctx); ok {
			if fromFailoverGroups, ok := from.GetFailoverGroups(ctx); ok {
				for i := range toFailoverGroups {
					if i < len(fromFailoverGroups) {
						toFailoverGroups[i].SyncFieldsDuringRead(ctx, fromFailoverGroups[i])
					}
				}
				to.SetFailoverGroups(ctx, toFailoverGroups)
			}
		}
	}
}

func (m ListFailoverGroupsResponse_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["failover_groups"] = attrs["failover_groups"].SetOptional()
	attrs["next_page_token"] = attrs["next_page_token"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListFailoverGroupsResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListFailoverGroupsResponse_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"failover_groups": reflect.TypeFor[FailoverGroup_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListFailoverGroupsResponse_SdkV2
// only implements ToObjectValue() and Type().
func (m ListFailoverGroupsResponse_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"failover_groups": m.FailoverGroups,
			"next_page_token": m.NextPageToken,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListFailoverGroupsResponse_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"failover_groups": basetypes.ListType{
				ElemType: FailoverGroup_SdkV2{}.Type(ctx),
			},
			"next_page_token": types.StringType,
		},
	}
}

// GetFailoverGroups returns the value of the FailoverGroups field in ListFailoverGroupsResponse_SdkV2 as
// a slice of FailoverGroup_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *ListFailoverGroupsResponse_SdkV2) GetFailoverGroups(ctx context.Context) ([]FailoverGroup_SdkV2, bool) {
	if m.FailoverGroups.IsNull() || m.FailoverGroups.IsUnknown() {
		return nil, false
	}
	var v []FailoverGroup_SdkV2
	d := m.FailoverGroups.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetFailoverGroups sets the value of the FailoverGroups field in ListFailoverGroupsResponse_SdkV2.
func (m *ListFailoverGroupsResponse_SdkV2) SetFailoverGroups(ctx context.Context, v []FailoverGroup_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["failover_groups"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.FailoverGroups = types.ListValueMust(t, vs)
}

type ListStableUrlsRequest_SdkV2 struct {
	// Maximum number of stable URLs to return per page: - when set to a value
	// greater than 0, the page length is the minimum of this value and a server
	// configured value; - when set to 0 or unset, the page length is set to a
	// server configured value (recommended); - when set to a value less than 0,
	// an invalid parameter error is returned.
	PageSize types.Int64 `tfsdk:"-"`
	// Page token received from a previous ListStableUrls call. Provide this to
	// retrieve the subsequent page.
	PageToken types.String `tfsdk:"-"`
	// The parent resource. Format: accounts/{account_id}.
	Parent types.String `tfsdk:"-"`
}

func (to *ListStableUrlsRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListStableUrlsRequest_SdkV2) {
}

func (to *ListStableUrlsRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ListStableUrlsRequest_SdkV2) {
}

func (m ListStableUrlsRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["parent"] = attrs["parent"].SetRequired()
	attrs["page_size"] = attrs["page_size"].SetOptional()
	attrs["page_token"] = attrs["page_token"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListStableUrlsRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListStableUrlsRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListStableUrlsRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m ListStableUrlsRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"page_size":  m.PageSize,
			"page_token": m.PageToken,
			"parent":     m.Parent,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListStableUrlsRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"page_size":  types.Int64Type,
			"page_token": types.StringType,
			"parent":     types.StringType,
		},
	}
}

// Response for listing stable URLs.
type ListStableUrlsResponse_SdkV2 struct {
	// A token that can be sent as page_token to retrieve the next page. If
	// omitted, there are no subsequent pages.
	NextPageToken types.String `tfsdk:"next_page_token"`
	// The stable URLs for this account.
	StableUrls types.List `tfsdk:"stable_urls"`
}

func (to *ListStableUrlsResponse_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListStableUrlsResponse_SdkV2) {
	if !from.StableUrls.IsNull() && !from.StableUrls.IsUnknown() && to.StableUrls.IsNull() && len(from.StableUrls.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for StableUrls, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.StableUrls = from.StableUrls
	}
	if !from.StableUrls.IsNull() && !from.StableUrls.IsUnknown() {
		if toStableUrls, ok := to.GetStableUrls(ctx); ok {
			if fromStableUrls, ok := from.GetStableUrls(ctx); ok {
				// Recursively sync the fields of each StableUrls element by position.
				for i := range toStableUrls {
					if i < len(fromStableUrls) {
						toStableUrls[i].SyncFieldsDuringCreateOrUpdate(ctx, fromStableUrls[i])
					}
				}
				to.SetStableUrls(ctx, toStableUrls)
			}
		}
	}
}

func (to *ListStableUrlsResponse_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ListStableUrlsResponse_SdkV2) {
	if !from.StableUrls.IsNull() && !from.StableUrls.IsUnknown() && to.StableUrls.IsNull() && len(from.StableUrls.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for StableUrls, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.StableUrls = from.StableUrls
	}
	if !from.StableUrls.IsNull() && !from.StableUrls.IsUnknown() {
		if toStableUrls, ok := to.GetStableUrls(ctx); ok {
			if fromStableUrls, ok := from.GetStableUrls(ctx); ok {
				for i := range toStableUrls {
					if i < len(fromStableUrls) {
						toStableUrls[i].SyncFieldsDuringRead(ctx, fromStableUrls[i])
					}
				}
				to.SetStableUrls(ctx, toStableUrls)
			}
		}
	}
}

func (m ListStableUrlsResponse_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["next_page_token"] = attrs["next_page_token"].SetOptional()
	attrs["stable_urls"] = attrs["stable_urls"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListStableUrlsResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListStableUrlsResponse_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"stable_urls": reflect.TypeFor[StableUrl_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListStableUrlsResponse_SdkV2
// only implements ToObjectValue() and Type().
func (m ListStableUrlsResponse_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"next_page_token": m.NextPageToken,
			"stable_urls":     m.StableUrls,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListStableUrlsResponse_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"next_page_token": types.StringType,
			"stable_urls": basetypes.ListType{
				ElemType: StableUrl_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetStableUrls returns the value of the StableUrls field in ListStableUrlsResponse_SdkV2 as
// a slice of StableUrl_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *ListStableUrlsResponse_SdkV2) GetStableUrls(ctx context.Context) ([]StableUrl_SdkV2, bool) {
	if m.StableUrls.IsNull() || m.StableUrls.IsUnknown() {
		return nil, false
	}
	var v []StableUrl_SdkV2
	d := m.StableUrls.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetStableUrls sets the value of the StableUrls field in ListStableUrlsResponse_SdkV2.
func (m *ListStableUrlsResponse_SdkV2) SetStableUrls(ctx context.Context, v []StableUrl_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["stable_urls"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.StableUrls = types.ListValueMust(t, vs)
}

// A location mapping identified by a name, with URIs per region. The system
// derives replication direction from effective_primary_region.
type LocationMapping_SdkV2 struct {
	// Identifier of this location mapping, unique within the failover group.
	Name types.String `tfsdk:"name"`
	// The storage URI of this location in each region, with exactly one entry
	// per region of the failover group.
	UriByRegion types.List `tfsdk:"uri_by_region"`
}

func (to *LocationMapping_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from LocationMapping_SdkV2) {
	if !from.UriByRegion.IsNull() && !from.UriByRegion.IsUnknown() {
		if toUriByRegion, ok := to.GetUriByRegion(ctx); ok {
			if fromUriByRegion, ok := from.GetUriByRegion(ctx); ok {
				// Recursively sync the fields of each UriByRegion element by position.
				for i := range toUriByRegion {
					if i < len(fromUriByRegion) {
						toUriByRegion[i].SyncFieldsDuringCreateOrUpdate(ctx, fromUriByRegion[i])
					}
				}
				to.SetUriByRegion(ctx, toUriByRegion)
			}
		}
	}
}

func (to *LocationMapping_SdkV2) SyncFieldsDuringRead(ctx context.Context, from LocationMapping_SdkV2) {
	if !from.UriByRegion.IsNull() && !from.UriByRegion.IsUnknown() {
		if toUriByRegion, ok := to.GetUriByRegion(ctx); ok {
			if fromUriByRegion, ok := from.GetUriByRegion(ctx); ok {
				for i := range toUriByRegion {
					if i < len(fromUriByRegion) {
						toUriByRegion[i].SyncFieldsDuringRead(ctx, fromUriByRegion[i])
					}
				}
				to.SetUriByRegion(ctx, toUriByRegion)
			}
		}
	}
}

func (m LocationMapping_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["name"] = attrs["name"].SetRequired()
	attrs["uri_by_region"] = attrs["uri_by_region"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in LocationMapping.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m LocationMapping_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"uri_by_region": reflect.TypeFor[LocationMappingEntry_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, LocationMapping_SdkV2
// only implements ToObjectValue() and Type().
func (m LocationMapping_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"name":          m.Name,
			"uri_by_region": m.UriByRegion,
		})
}

// Type implements basetypes.ObjectValuable.
func (m LocationMapping_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"name": types.StringType,
			"uri_by_region": basetypes.ListType{
				ElemType: LocationMappingEntry_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetUriByRegion returns the value of the UriByRegion field in LocationMapping_SdkV2 as
// a slice of LocationMappingEntry_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *LocationMapping_SdkV2) GetUriByRegion(ctx context.Context) ([]LocationMappingEntry_SdkV2, bool) {
	if m.UriByRegion.IsNull() || m.UriByRegion.IsUnknown() {
		return nil, false
	}
	var v []LocationMappingEntry_SdkV2
	d := m.UriByRegion.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetUriByRegion sets the value of the UriByRegion field in LocationMapping_SdkV2.
func (m *LocationMapping_SdkV2) SetUriByRegion(ctx context.Context, v []LocationMappingEntry_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["uri_by_region"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.UriByRegion = types.ListValueMust(t, vs)
}

// A single entry in a location mapping, mapping a region to a storage URI. Used
// instead of map<string, string> for proto2 compatibility.
type LocationMappingEntry_SdkV2 struct {
	// Cloud region this URI applies to. Must be one of the failover group's
	// regions.
	Region types.String `tfsdk:"region"`
	// Cloud storage URI of the location in this region. End the URI with `/*`
	// to map every path under it as a prefix; within one mapping, either all
	// URIs or none carry the `/*` suffix.
	Uri types.String `tfsdk:"uri"`
}

func (to *LocationMappingEntry_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from LocationMappingEntry_SdkV2) {
}

func (to *LocationMappingEntry_SdkV2) SyncFieldsDuringRead(ctx context.Context, from LocationMappingEntry_SdkV2) {
}

func (m LocationMappingEntry_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["region"] = attrs["region"].SetRequired()
	attrs["uri"] = attrs["uri"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in LocationMappingEntry.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m LocationMappingEntry_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, LocationMappingEntry_SdkV2
// only implements ToObjectValue() and Type().
func (m LocationMappingEntry_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"region": m.Region,
			"uri":    m.Uri,
		})
}

// Type implements basetypes.ObjectValuable.
func (m LocationMappingEntry_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"region": types.StringType,
			"uri":    types.StringType,
		},
	}
}

// Request to add the default asset types that a failover group doesn't have
// yet.
type RefreshAssetReplicationConfigRequest_SdkV2 struct {
	// The fully qualified resource name of the failover group to refresh.
	// Format: accounts/{account_id}/failover-groups/{failover_group_id}.
	Name types.String `tfsdk:"-"`
	// When true, checks the request without applying the change.
	ValidateOnly types.Bool `tfsdk:"validate_only"`
}

func (to *RefreshAssetReplicationConfigRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from RefreshAssetReplicationConfigRequest_SdkV2) {
}

func (to *RefreshAssetReplicationConfigRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from RefreshAssetReplicationConfigRequest_SdkV2) {
}

func (m RefreshAssetReplicationConfigRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["validate_only"] = attrs["validate_only"].SetOptional()
	attrs["name"] = attrs["name"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in RefreshAssetReplicationConfigRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m RefreshAssetReplicationConfigRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, RefreshAssetReplicationConfigRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m RefreshAssetReplicationConfigRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"name":          m.Name,
			"validate_only": m.ValidateOnly,
		})
}

// Type implements basetypes.ObjectValuable.
func (m RefreshAssetReplicationConfigRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"name":          types.StringType,
			"validate_only": types.BoolType,
		},
	}
}

// The result of RefreshAssetReplicationConfig.
type RefreshAssetReplicationConfigResponse_SdkV2 struct {
	// The failover group after the call. With validate_only, the group as it is
	// now.
	FailoverGroup types.List `tfsdk:"failover_group"`
}

func (to *RefreshAssetReplicationConfigResponse_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from RefreshAssetReplicationConfigResponse_SdkV2) {
	if !from.FailoverGroup.IsNull() && !from.FailoverGroup.IsUnknown() {
		if toFailoverGroup, ok := to.GetFailoverGroup(ctx); ok {
			if fromFailoverGroup, ok := from.GetFailoverGroup(ctx); ok {
				// Recursively sync the fields of FailoverGroup
				toFailoverGroup.SyncFieldsDuringCreateOrUpdate(ctx, fromFailoverGroup)
				to.SetFailoverGroup(ctx, toFailoverGroup)
			}
		}
	}
}

func (to *RefreshAssetReplicationConfigResponse_SdkV2) SyncFieldsDuringRead(ctx context.Context, from RefreshAssetReplicationConfigResponse_SdkV2) {
	if !from.FailoverGroup.IsNull() && !from.FailoverGroup.IsUnknown() {
		if toFailoverGroup, ok := to.GetFailoverGroup(ctx); ok {
			if fromFailoverGroup, ok := from.GetFailoverGroup(ctx); ok {
				toFailoverGroup.SyncFieldsDuringRead(ctx, fromFailoverGroup)
				to.SetFailoverGroup(ctx, toFailoverGroup)
			}
		}
	}
}

func (m RefreshAssetReplicationConfigResponse_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["failover_group"] = attrs["failover_group"].SetOptional()
	attrs["failover_group"] = attrs["failover_group"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in RefreshAssetReplicationConfigResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m RefreshAssetReplicationConfigResponse_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"failover_group": reflect.TypeFor[FailoverGroup_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, RefreshAssetReplicationConfigResponse_SdkV2
// only implements ToObjectValue() and Type().
func (m RefreshAssetReplicationConfigResponse_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"failover_group": m.FailoverGroup,
		})
}

// Type implements basetypes.ObjectValuable.
func (m RefreshAssetReplicationConfigResponse_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"failover_group": basetypes.ListType{
				ElemType: FailoverGroup_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetFailoverGroup returns the value of the FailoverGroup field in RefreshAssetReplicationConfigResponse_SdkV2 as
// a FailoverGroup_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *RefreshAssetReplicationConfigResponse_SdkV2) GetFailoverGroup(ctx context.Context) (FailoverGroup_SdkV2, bool) {
	var e FailoverGroup_SdkV2
	if m.FailoverGroup.IsNull() || m.FailoverGroup.IsUnknown() {
		return e, false
	}
	var v []FailoverGroup_SdkV2
	d := m.FailoverGroup.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetFailoverGroup sets the value of the FailoverGroup field in RefreshAssetReplicationConfigResponse_SdkV2.
func (m *RefreshAssetReplicationConfigResponse_SdkV2) SetFailoverGroup(ctx context.Context, v FailoverGroup_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["failover_group"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.FailoverGroup = types.ListValueMust(t, vs)
}

// A stable URL provides a failover-aware endpoint for accessing a workspace.
// Its lifecycle is independent of any failover group.
type StableUrl_SdkV2 struct {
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

func (to *StableUrl_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from StableUrl_SdkV2) {
	if !from.InitialWorkspaceId.IsUnknown() && !from.InitialWorkspaceId.IsNull() {
		// InitialWorkspaceId is an input only field and not returned by the service, so we keep the value from the prior state.
		to.InitialWorkspaceId = from.InitialWorkspaceId
	}
}

func (to *StableUrl_SdkV2) SyncFieldsDuringRead(ctx context.Context, from StableUrl_SdkV2) {
	if !from.InitialWorkspaceId.IsUnknown() && !from.InitialWorkspaceId.IsNull() {
		// InitialWorkspaceId is an input only field and not returned by the service, so we keep the value from the prior state.
		to.InitialWorkspaceId = from.InitialWorkspaceId
	}
}

func (m StableUrl_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["effective_workspace_id"] = attrs["effective_workspace_id"].SetComputed()
	attrs["failover_group_name"] = attrs["failover_group_name"].SetComputed()
	attrs["initial_workspace_id"] = attrs["initial_workspace_id"].SetRequired()
	attrs["initial_workspace_id"] = attrs["initial_workspace_id"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.RequiresReplace()).(tfschema.AttributeBuilder)
	attrs["name"] = attrs["name"].SetOptional()
	attrs["name"] = attrs["name"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.RequiresReplace()).(tfschema.AttributeBuilder)
	attrs["stable_workspace_id"] = attrs["stable_workspace_id"].SetComputed()
	attrs["stable_workspace_id"] = attrs["stable_workspace_id"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.UseStateForUnknown()).(tfschema.AttributeBuilder)
	attrs["url"] = attrs["url"].SetComputed()
	attrs["url"] = attrs["url"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.UseStateForUnknown()).(tfschema.AttributeBuilder)

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in StableUrl.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m StableUrl_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, StableUrl_SdkV2
// only implements ToObjectValue() and Type().
func (m StableUrl_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"effective_workspace_id": m.EffectiveWorkspaceId,
			"failover_group_name":    m.FailoverGroupName,
			"initial_workspace_id":   m.InitialWorkspaceId,
			"name":                   m.Name,
			"stable_workspace_id":    m.StableWorkspaceId,
			"url":                    m.Url,
		})
}

// Type implements basetypes.ObjectValuable.
func (m StableUrl_SdkV2) Type(ctx context.Context) attr.Type {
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

// A Unity Catalog catalog to replicate.
type UcCatalog_SdkV2 struct {
	// Name of the Unity Catalog catalog to replicate.
	Name types.String `tfsdk:"name"`
}

func (to *UcCatalog_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from UcCatalog_SdkV2) {
}

func (to *UcCatalog_SdkV2) SyncFieldsDuringRead(ctx context.Context, from UcCatalog_SdkV2) {
}

func (m UcCatalog_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["name"] = attrs["name"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in UcCatalog.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m UcCatalog_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, UcCatalog_SdkV2
// only implements ToObjectValue() and Type().
func (m UcCatalog_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"name": m.Name,
		})
}

// Type implements basetypes.ObjectValuable.
func (m UcCatalog_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"name": types.StringType,
		},
	}
}

// Unity Catalog replication configuration (top-level, not per-set).
type UcReplicationConfig_SdkV2 struct {
	// Unity Catalog catalogs to replicate, including their metadata and managed
	// table data. Adding a catalog to an existing failover group returns the
	// group to INITIAL_REPLICATION until the catalog has been replicated.
	Catalogs types.List `tfsdk:"catalogs"`
	// Name of the workspace set whose workspaces run the data replication for
	// the catalogs' underlying storage. Must match the name of a workspace set
	// in this failover group.
	DataReplicationWorkspaceSet types.String `tfsdk:"data_replication_workspace_set"`
	// Storage location mappings. Each mapping pairs a storage path used by the
	// replicated catalogs in one region with the corresponding path in the
	// other region, so that replicated data is written to the matching storage
	// in the secondary region.
	LocationMappings types.List `tfsdk:"location_mappings"`
}

func (to *UcReplicationConfig_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from UcReplicationConfig_SdkV2) {
	if !from.Catalogs.IsNull() && !from.Catalogs.IsUnknown() {
		if toCatalogs, ok := to.GetCatalogs(ctx); ok {
			if fromCatalogs, ok := from.GetCatalogs(ctx); ok {
				// Recursively sync the fields of each Catalogs element by position.
				for i := range toCatalogs {
					if i < len(fromCatalogs) {
						toCatalogs[i].SyncFieldsDuringCreateOrUpdate(ctx, fromCatalogs[i])
					}
				}
				to.SetCatalogs(ctx, toCatalogs)
			}
		}
	}
	if !from.LocationMappings.IsNull() && !from.LocationMappings.IsUnknown() && to.LocationMappings.IsNull() && len(from.LocationMappings.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for LocationMappings, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.LocationMappings = from.LocationMappings
	}
	if !from.LocationMappings.IsNull() && !from.LocationMappings.IsUnknown() {
		if toLocationMappings, ok := to.GetLocationMappings(ctx); ok {
			if fromLocationMappings, ok := from.GetLocationMappings(ctx); ok {
				// Recursively sync the fields of each LocationMappings element by position.
				for i := range toLocationMappings {
					if i < len(fromLocationMappings) {
						toLocationMappings[i].SyncFieldsDuringCreateOrUpdate(ctx, fromLocationMappings[i])
					}
				}
				to.SetLocationMappings(ctx, toLocationMappings)
			}
		}
	}
}

func (to *UcReplicationConfig_SdkV2) SyncFieldsDuringRead(ctx context.Context, from UcReplicationConfig_SdkV2) {
	if !from.Catalogs.IsNull() && !from.Catalogs.IsUnknown() {
		if toCatalogs, ok := to.GetCatalogs(ctx); ok {
			if fromCatalogs, ok := from.GetCatalogs(ctx); ok {
				for i := range toCatalogs {
					if i < len(fromCatalogs) {
						toCatalogs[i].SyncFieldsDuringRead(ctx, fromCatalogs[i])
					}
				}
				to.SetCatalogs(ctx, toCatalogs)
			}
		}
	}
	if !from.LocationMappings.IsNull() && !from.LocationMappings.IsUnknown() && to.LocationMappings.IsNull() && len(from.LocationMappings.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for LocationMappings, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.LocationMappings = from.LocationMappings
	}
	if !from.LocationMappings.IsNull() && !from.LocationMappings.IsUnknown() {
		if toLocationMappings, ok := to.GetLocationMappings(ctx); ok {
			if fromLocationMappings, ok := from.GetLocationMappings(ctx); ok {
				for i := range toLocationMappings {
					if i < len(fromLocationMappings) {
						toLocationMappings[i].SyncFieldsDuringRead(ctx, fromLocationMappings[i])
					}
				}
				to.SetLocationMappings(ctx, toLocationMappings)
			}
		}
	}
}

func (m UcReplicationConfig_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["catalogs"] = attrs["catalogs"].SetRequired()
	attrs["data_replication_workspace_set"] = attrs["data_replication_workspace_set"].SetRequired()
	attrs["location_mappings"] = attrs["location_mappings"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in UcReplicationConfig.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m UcReplicationConfig_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"catalogs":          reflect.TypeFor[UcCatalog_SdkV2](),
		"location_mappings": reflect.TypeFor[LocationMapping_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, UcReplicationConfig_SdkV2
// only implements ToObjectValue() and Type().
func (m UcReplicationConfig_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"catalogs":                       m.Catalogs,
			"data_replication_workspace_set": m.DataReplicationWorkspaceSet,
			"location_mappings":              m.LocationMappings,
		})
}

// Type implements basetypes.ObjectValuable.
func (m UcReplicationConfig_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"catalogs": basetypes.ListType{
				ElemType: UcCatalog_SdkV2{}.Type(ctx),
			},
			"data_replication_workspace_set": types.StringType,
			"location_mappings": basetypes.ListType{
				ElemType: LocationMapping_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetCatalogs returns the value of the Catalogs field in UcReplicationConfig_SdkV2 as
// a slice of UcCatalog_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *UcReplicationConfig_SdkV2) GetCatalogs(ctx context.Context) ([]UcCatalog_SdkV2, bool) {
	if m.Catalogs.IsNull() || m.Catalogs.IsUnknown() {
		return nil, false
	}
	var v []UcCatalog_SdkV2
	d := m.Catalogs.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetCatalogs sets the value of the Catalogs field in UcReplicationConfig_SdkV2.
func (m *UcReplicationConfig_SdkV2) SetCatalogs(ctx context.Context, v []UcCatalog_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["catalogs"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Catalogs = types.ListValueMust(t, vs)
}

// GetLocationMappings returns the value of the LocationMappings field in UcReplicationConfig_SdkV2 as
// a slice of LocationMapping_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *UcReplicationConfig_SdkV2) GetLocationMappings(ctx context.Context) ([]LocationMapping_SdkV2, bool) {
	if m.LocationMappings.IsNull() || m.LocationMappings.IsUnknown() {
		return nil, false
	}
	var v []LocationMapping_SdkV2
	d := m.LocationMappings.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetLocationMappings sets the value of the LocationMappings field in UcReplicationConfig_SdkV2.
func (m *UcReplicationConfig_SdkV2) SetLocationMappings(ctx context.Context, v []LocationMapping_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["location_mappings"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.LocationMappings = types.ListValueMust(t, vs)
}

type UpdateFailoverGroupRequest_SdkV2 struct {
	// Optional opaque version string for optimistic locking, obtained from a
	// prior read of the failover group. If provided, the update is rejected
	// unless it matches the failover group's current etag. If omitted, the
	// update proceeds without an optimistic-lock check.
	Etag types.String `tfsdk:"-"`
	// The failover group with updated fields. The name field identifies the
	// resource and is populated from the URL path.
	FailoverGroup types.List `tfsdk:"failover_group"`
	// Fully qualified resource name in the format
	// accounts/{account_id}/failover-groups/{failover_group_id}.
	Name types.String `tfsdk:"-"`
	// Comma-separated list of the fields to update. The supported paths are
	// `workspace_sets`, `unity_catalog_assets`, `unity_catalog_assets.catalogs`
	// and `unity_catalog_assets.location_mappings`; any other path is rejected.
	UpdateMask types.String `tfsdk:"-"`
}

func (to *UpdateFailoverGroupRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from UpdateFailoverGroupRequest_SdkV2) {
	if !from.FailoverGroup.IsNull() && !from.FailoverGroup.IsUnknown() {
		if toFailoverGroup, ok := to.GetFailoverGroup(ctx); ok {
			if fromFailoverGroup, ok := from.GetFailoverGroup(ctx); ok {
				// Recursively sync the fields of FailoverGroup
				toFailoverGroup.SyncFieldsDuringCreateOrUpdate(ctx, fromFailoverGroup)
				to.SetFailoverGroup(ctx, toFailoverGroup)
			}
		}
	}
}

func (to *UpdateFailoverGroupRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from UpdateFailoverGroupRequest_SdkV2) {
	if !from.FailoverGroup.IsNull() && !from.FailoverGroup.IsUnknown() {
		if toFailoverGroup, ok := to.GetFailoverGroup(ctx); ok {
			if fromFailoverGroup, ok := from.GetFailoverGroup(ctx); ok {
				toFailoverGroup.SyncFieldsDuringRead(ctx, fromFailoverGroup)
				to.SetFailoverGroup(ctx, toFailoverGroup)
			}
		}
	}
}

func (m UpdateFailoverGroupRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["failover_group"] = attrs["failover_group"].SetRequired()
	attrs["failover_group"] = attrs["failover_group"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["name"] = attrs["name"].SetRequired()
	attrs["name"] = attrs["name"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.RequiresReplace()).(tfschema.AttributeBuilder)
	attrs["update_mask"] = attrs["update_mask"].SetRequired()
	attrs["etag"] = attrs["etag"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in UpdateFailoverGroupRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m UpdateFailoverGroupRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"failover_group": reflect.TypeFor[FailoverGroup_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, UpdateFailoverGroupRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m UpdateFailoverGroupRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"etag":           m.Etag,
			"failover_group": m.FailoverGroup,
			"name":           m.Name,
			"update_mask":    m.UpdateMask,
		})
}

// Type implements basetypes.ObjectValuable.
func (m UpdateFailoverGroupRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"etag": types.StringType,
			"failover_group": basetypes.ListType{
				ElemType: FailoverGroup_SdkV2{}.Type(ctx),
			},
			"name":        types.StringType,
			"update_mask": types.StringType,
		},
	}
}

// GetFailoverGroup returns the value of the FailoverGroup field in UpdateFailoverGroupRequest_SdkV2 as
// a FailoverGroup_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *UpdateFailoverGroupRequest_SdkV2) GetFailoverGroup(ctx context.Context) (FailoverGroup_SdkV2, bool) {
	var e FailoverGroup_SdkV2
	if m.FailoverGroup.IsNull() || m.FailoverGroup.IsUnknown() {
		return e, false
	}
	var v []FailoverGroup_SdkV2
	d := m.FailoverGroup.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetFailoverGroup sets the value of the FailoverGroup field in UpdateFailoverGroupRequest_SdkV2.
func (m *UpdateFailoverGroupRequest_SdkV2) SetFailoverGroup(ctx context.Context, v FailoverGroup_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["failover_group"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.FailoverGroup = types.ListValueMust(t, vs)
}

// A set of workspaces that replicate to each other across regions.
type WorkspaceSet_SdkV2 struct {
	// Identifier of the workspace set, unique within the failover group and
	// referenced by unity_catalog_assets.data_replication_workspace_set. Cannot
	// be changed after creation.
	Name types.String `tfsdk:"name"`
	// Whether to replicate workspace assets (notebooks, jobs, clusters, SQL
	// warehouses and so on) and their ACLs for this set. Defaults to false. Can
	// be turned on or off with UpdateFailoverGroup.
	ReplicateWorkspaceAssets types.Bool `tfsdk:"replicate_workspace_assets"`
	// Resource names of stable URLs associated with this workspace set. Format:
	// accounts/{account_id}/stable-urls/{stable_url_id}. The referenced stable
	// URLs must already exist (via CreateStableUrl), and the list can only be
	// set when replicate_workspace_assets is true. While workspace asset
	// replication stays enabled, an update can attach or detach one stable URL
	// at a time.
	StableUrlNames types.List `tfsdk:"stable_url_names"`
	// IDs of the two workspaces in this set, one in each of the failover
	// group's regions. The system derives and validates each workspace's
	// region. Both workspaces must belong to the account and have the Mission
	// Critical add-on enabled, and they cannot be changed after creation.
	WorkspaceIds types.List `tfsdk:"workspace_ids"`
}

func (to *WorkspaceSet_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from WorkspaceSet_SdkV2) {
	if !from.StableUrlNames.IsNull() && !from.StableUrlNames.IsUnknown() && to.StableUrlNames.IsNull() && len(from.StableUrlNames.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for StableUrlNames, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.StableUrlNames = from.StableUrlNames
	}
}

func (to *WorkspaceSet_SdkV2) SyncFieldsDuringRead(ctx context.Context, from WorkspaceSet_SdkV2) {
	if !from.StableUrlNames.IsNull() && !from.StableUrlNames.IsUnknown() && to.StableUrlNames.IsNull() && len(from.StableUrlNames.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for StableUrlNames, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.StableUrlNames = from.StableUrlNames
	}
}

func (m WorkspaceSet_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["name"] = attrs["name"].SetRequired()
	attrs["replicate_workspace_assets"] = attrs["replicate_workspace_assets"].SetOptional()
	attrs["stable_url_names"] = attrs["stable_url_names"].SetOptional()
	attrs["workspace_ids"] = attrs["workspace_ids"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in WorkspaceSet.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m WorkspaceSet_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"stable_url_names": reflect.TypeFor[types.String](),
		"workspace_ids":    reflect.TypeFor[types.String](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, WorkspaceSet_SdkV2
// only implements ToObjectValue() and Type().
func (m WorkspaceSet_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"name":                       m.Name,
			"replicate_workspace_assets": m.ReplicateWorkspaceAssets,
			"stable_url_names":           m.StableUrlNames,
			"workspace_ids":              m.WorkspaceIds,
		})
}

// Type implements basetypes.ObjectValuable.
func (m WorkspaceSet_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"name":                       types.StringType,
			"replicate_workspace_assets": types.BoolType,
			"stable_url_names": basetypes.ListType{
				ElemType: types.StringType,
			},
			"workspace_ids": basetypes.ListType{
				ElemType: types.StringType,
			},
		},
	}
}

// GetStableUrlNames returns the value of the StableUrlNames field in WorkspaceSet_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *WorkspaceSet_SdkV2) GetStableUrlNames(ctx context.Context) ([]types.String, bool) {
	if m.StableUrlNames.IsNull() || m.StableUrlNames.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.StableUrlNames.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetStableUrlNames sets the value of the StableUrlNames field in WorkspaceSet_SdkV2.
func (m *WorkspaceSet_SdkV2) SetStableUrlNames(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["stable_url_names"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.StableUrlNames = types.ListValueMust(t, vs)
}

// GetWorkspaceIds returns the value of the WorkspaceIds field in WorkspaceSet_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *WorkspaceSet_SdkV2) GetWorkspaceIds(ctx context.Context) ([]types.String, bool) {
	if m.WorkspaceIds.IsNull() || m.WorkspaceIds.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.WorkspaceIds.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetWorkspaceIds sets the value of the WorkspaceIds field in WorkspaceSet_SdkV2.
func (m *WorkspaceSet_SdkV2) SetWorkspaceIds(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["workspace_ids"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.WorkspaceIds = types.ListValueMust(t, vs)
}
