// Code generated from OpenAPI specs by Databricks SDK Generator. DO NOT EDIT.

package policy_info

import (
	"context"
	"fmt"
	"reflect"
	"strings"

	"github.com/databricks/databricks-sdk-go/apierr"
	"github.com/databricks/databricks-sdk-go/service/catalog"
	"github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/autogen"
	pluginfwcommon "github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/common"
	pluginfwcontext "github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/context"
	"github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/converters"
	"github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/declarative"
	"github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/tfschema"
	"github.com/databricks/terraform-provider-databricks/internal/service/catalog_tf"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
)

const resourceName = "policy_info"

var _ resource.ResourceWithConfigure = &PolicyInfoResource{}
var _ resource.ResourceWithModifyPlan = &PolicyInfoResource{}
var _ resource.ResourceWithIdentity = &PolicyInfoResource{}

func ResourcePolicyInfo() resource.Resource {
	return &PolicyInfoResource{}
}

type PolicyInfoResource struct {
	Client *autogen.DatabricksClient
}

// ProviderConfig contains the fields to configure the provider.
type ProviderConfig struct {
	WorkspaceID types.String `tfsdk:"workspace_id"`
}

// ApplySchemaCustomizations applies the schema customizations to the ProviderConfig type.
func (r ProviderConfig) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["workspace_id"] = attrs["workspace_id"].SetOptional()
	attrs["workspace_id"] = attrs["workspace_id"].SetComputed()
	attrs["workspace_id"] = attrs["workspace_id"].(tfschema.StringAttributeBuilder).AddPlanModifier(
		stringplanmodifier.RequiresReplaceIf(ProviderConfigWorkspaceIDPlanModifier, "", ""))
	attrs["workspace_id"] = attrs["workspace_id"].(tfschema.StringAttributeBuilder).AddValidator(stringvalidator.LengthAtLeast(1))
	return attrs
}

// ProviderConfigWorkspaceIDPlanModifier is plan modifier for the workspace_id field.
// Resource requires replacement if the workspace_id changes from one non-empty value to another.
func ProviderConfigWorkspaceIDPlanModifier(ctx context.Context, req planmodifier.StringRequest, resp *stringplanmodifier.RequiresReplaceIfFuncResponse) {
	// Require replacement if workspace_id changes from one non-empty value to another
	oldValue := req.StateValue.ValueString()
	newValue := req.PlanValue.ValueString()

	if oldValue != "" && newValue != "" && oldValue != newValue {
		resp.RequiresReplace = true
	}
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in the extended
// ProviderConfig struct. Container types (types.Map, types.List, types.Set) and
// object types (types.Object) do not carry the type information of their elements in the Go
// type system. This function provides a way to retrieve the type information of the elements in
// complex fields at runtime. The values of the map are the reflected types of the contained elements.
// They must be either primitive values from the plugin framework type system
// (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF SDK values.
func (r ProviderConfig) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// ToObjectValue returns the object value for the resource, combining attributes from the
// embedded TFSDK model and contains additional fields.
//
// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ProviderConfig
// only implements ToObjectValue() and Type().
func (r ProviderConfig) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		r.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"workspace_id": r.WorkspaceID,
		},
	)
}

// Type returns the object type with attributes from both the embedded TFSDK model
// and contains additional fields.
func (r ProviderConfig) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"workspace_id": types.StringType,
		},
	}
}

// PolicyInfo extends the main model with additional fields.
type PolicyInfo struct {
	// Options for column mask policies. Valid only if `policy_type` is
	// `POLICY_TYPE_COLUMN_MASK`. Required on create and optional on update.
	// When specified on update, the new options will replace the existing
	// options as a whole.
	ColumnMask types.Object `tfsdk:"column_mask"`
	// Optional description of the policy.
	Comment types.String `tfsdk:"comment"`
	// Time at which the policy was created, in epoch milliseconds. Output only.
	CreatedAt types.Int64 `tfsdk:"created_at"`
	// Username of the user who created the policy. Output only.
	CreatedBy types.String `tfsdk:"created_by"`
	// Options for deny policies. Valid only if `policy_type` is
	// `POLICY_TYPE_DENY`. Required on create and optional on update. When
	// specified on update, the new options will replace the existing options as
	// a whole.
	Deny types.Object `tfsdk:"deny"`
	// Optional list of user or group names that should be excluded from the
	// policy.
	ExceptPrincipals types.List `tfsdk:"except_principals"`
	// Type of securables that the policy should take effect on. Required on
	// create and optional on update.
	ForSecurableType types.String `tfsdk:"for_securable_type"`
	// Governed tag keys and values referenced by this policy's conditions and
	// function arguments. Output only.
	GovernedTags types.List `tfsdk:"governed_tags"`
	// Options for grant policies. Valid only if `policy_type` is
	// `POLICY_TYPE_GRANT`. Required on create and optional on update. When
	// specified on update, the new options will replace the existing options as
	// a whole.
	Grant types.Object `tfsdk:"grant"`
	// Unique identifier of the policy. This field is output only and is
	// generated by the system.
	Id types.String `tfsdk:"id"`
	// Optional list of condition expressions used to match table columns. Only
	// valid when `for_securable_type` is `TABLE`. When specified, the policy
	// only applies to tables whose columns satisfy all match conditions.
	MatchColumns types.List `tfsdk:"match_columns"`
	// Name of the policy. Required on create and optional on update. To rename
	// the policy, set `name` to a different value on update.
	Name types.String `tfsdk:"name"`
	// Full name of the securable on which the policy is defined. Required on
	// create.
	OnSecurableFullname types.String `tfsdk:"on_securable_fullname"`
	// Type of the securable on which the policy is defined. Supported types
	// depend on `policy_type`: - Row filter and column mask policies support
	// `METASTORE`, `CATALOG`, `SCHEMA` and `TABLE`. - Grant and deny policies
	// support `METASTORE`, `CATALOG`, `SCHEMA`, `MODEL`, `MODEL_SERVICE`,
	// `MODEL_PROVIDER_SERVICE`, `MCP_SERVICE`, `AGENT_SERVICE` and `SKILL`. -
	// Service policies support `METASTORE`, `CATALOG`, `SCHEMA`,
	// `MODEL_SERVICE`, `MODEL_PROVIDER_SERVICE` and `MCP_SERVICE`. Required on
	// create.
	OnSecurableType types.String `tfsdk:"on_securable_type"`
	// Type of the policy. Required on create.
	PolicyType types.String `tfsdk:"policy_type"`
	// Options for row filter policies. Valid only if `policy_type` is
	// `POLICY_TYPE_ROW_FILTER`. Required on create and optional on update. When
	// specified on update, the new options will replace the existing options as
	// a whole.
	RowFilter types.Object `tfsdk:"row_filter"`
	// Options for service policies. Valid only if `policy_type` is
	// `POLICY_TYPE_SERVICE`. Required on create and optional on update. When
	// specified on update, the new options will replace the existing options as
	// a whole.
	Service types.Object `tfsdk:"service"`
	// List of user or group names that the policy applies to. Required on
	// create and optional on update.
	ToPrincipals types.List `tfsdk:"to_principals"`
	// Time at which the policy was last modified, in epoch milliseconds. Output
	// only.
	UpdatedAt types.Int64 `tfsdk:"updated_at"`
	// Username of the user who last modified the policy. Output only.
	UpdatedBy types.String `tfsdk:"updated_by"`
	// Optional condition when the policy should take effect.
	WhenCondition  types.String `tfsdk:"when_condition"`
	ProviderConfig types.Object `tfsdk:"provider_config"`
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in the extended
// PolicyInfo struct. Container types (types.Map, types.List, types.Set) and
// object types (types.Object) do not carry the type information of their elements in the Go
// type system. This function provides a way to retrieve the type information of the elements in
// complex fields at runtime. The values of the map are the reflected types of the contained elements.
// They must be either primitive values from the plugin framework type system
// (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF SDK values.
func (m PolicyInfo) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"column_mask":       reflect.TypeFor[catalog_tf.ColumnMaskOptions](),
		"deny":              reflect.TypeFor[catalog_tf.DenyOptions](),
		"except_principals": reflect.TypeFor[types.String](),
		"governed_tags":     reflect.TypeFor[catalog_tf.GovernedTagReference](),
		"grant":             reflect.TypeFor[catalog_tf.GrantOptions](),
		"match_columns":     reflect.TypeFor[catalog_tf.MatchColumn](),
		"row_filter":        reflect.TypeFor[catalog_tf.RowFilterOptions](),
		"service":           reflect.TypeFor[catalog_tf.ServiceOptions](),
		"to_principals":     reflect.TypeFor[types.String](),
		"provider_config":   reflect.TypeFor[ProviderConfig](),
	}
}

// ToObjectValue returns the object value for the resource, combining attributes from the
// embedded TFSDK model and contains additional fields.
//
// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, PolicyInfo
// only implements ToObjectValue() and Type().
func (m PolicyInfo) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{"column_mask": m.ColumnMask,
			"comment":               m.Comment,
			"created_at":            m.CreatedAt,
			"created_by":            m.CreatedBy,
			"deny":                  m.Deny,
			"except_principals":     m.ExceptPrincipals,
			"for_securable_type":    m.ForSecurableType,
			"governed_tags":         m.GovernedTags,
			"grant":                 m.Grant,
			"id":                    m.Id,
			"match_columns":         m.MatchColumns,
			"name":                  m.Name,
			"on_securable_fullname": m.OnSecurableFullname,
			"on_securable_type":     m.OnSecurableType,
			"policy_type":           m.PolicyType,
			"row_filter":            m.RowFilter,
			"service":               m.Service,
			"to_principals":         m.ToPrincipals,
			"updated_at":            m.UpdatedAt,
			"updated_by":            m.UpdatedBy,
			"when_condition":        m.WhenCondition,

			"provider_config": m.ProviderConfig,
		},
	)
}

// Type returns the object type with attributes from both the embedded TFSDK model
// and contains additional fields.
func (m PolicyInfo) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{"column_mask": catalog_tf.ColumnMaskOptions{}.Type(ctx),
			"comment":    types.StringType,
			"created_at": types.Int64Type,
			"created_by": types.StringType,
			"deny":       catalog_tf.DenyOptions{}.Type(ctx),
			"except_principals": basetypes.ListType{
				ElemType: types.StringType,
			},
			"for_securable_type": types.StringType,
			"governed_tags": basetypes.ListType{
				ElemType: catalog_tf.GovernedTagReference{}.Type(ctx),
			},
			"grant": catalog_tf.GrantOptions{}.Type(ctx),
			"id":    types.StringType,
			"match_columns": basetypes.ListType{
				ElemType: catalog_tf.MatchColumn{}.Type(ctx),
			},
			"name":                  types.StringType,
			"on_securable_fullname": types.StringType,
			"on_securable_type":     types.StringType,
			"policy_type":           types.StringType,
			"row_filter":            catalog_tf.RowFilterOptions{}.Type(ctx),
			"service":               catalog_tf.ServiceOptions{}.Type(ctx),
			"to_principals": basetypes.ListType{
				ElemType: types.StringType,
			},
			"updated_at":     types.Int64Type,
			"updated_by":     types.StringType,
			"when_condition": types.StringType,

			"provider_config": ProviderConfig{}.Type(ctx),
		},
	}
}

// SyncFieldsDuringCreateOrUpdate copies values from the plan into the receiver,
// including both embedded model fields and additional fields. This method is called
// during create and update.
func (to *PolicyInfo) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from PolicyInfo) {
	if !from.ColumnMask.IsNull() && !from.ColumnMask.IsUnknown() {
		if toColumnMask, ok := to.GetColumnMask(ctx); ok {
			if fromColumnMask, ok := from.GetColumnMask(ctx); ok {
				// Recursively sync the fields of ColumnMask
				toColumnMask.SyncFieldsDuringCreateOrUpdate(ctx, fromColumnMask)
				to.SetColumnMask(ctx, toColumnMask)
			}
		}
	}
	if !from.Deny.IsNull() && !from.Deny.IsUnknown() {
		if toDeny, ok := to.GetDeny(ctx); ok {
			if fromDeny, ok := from.GetDeny(ctx); ok {
				// Recursively sync the fields of Deny
				toDeny.SyncFieldsDuringCreateOrUpdate(ctx, fromDeny)
				to.SetDeny(ctx, toDeny)
			}
		}
	}
	if !from.ExceptPrincipals.IsNull() && !from.ExceptPrincipals.IsUnknown() && to.ExceptPrincipals.IsNull() && len(from.ExceptPrincipals.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for ExceptPrincipals, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.ExceptPrincipals = from.ExceptPrincipals
	}
	if !from.GovernedTags.IsNull() && !from.GovernedTags.IsUnknown() && to.GovernedTags.IsNull() && len(from.GovernedTags.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for GovernedTags, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.GovernedTags = from.GovernedTags
	}
	if !from.GovernedTags.IsNull() && !from.GovernedTags.IsUnknown() {
		if toGovernedTags, ok := to.GetGovernedTags(ctx); ok {
			if fromGovernedTags, ok := from.GetGovernedTags(ctx); ok {
				// Recursively sync the fields of each GovernedTags element by position.
				for i := range toGovernedTags {
					if i < len(fromGovernedTags) {
						toGovernedTags[i].SyncFieldsDuringCreateOrUpdate(ctx, fromGovernedTags[i])
					}
				}
				to.SetGovernedTags(ctx, toGovernedTags)
			}
		}
	}
	if !from.Grant.IsNull() && !from.Grant.IsUnknown() {
		if toGrant, ok := to.GetGrant(ctx); ok {
			if fromGrant, ok := from.GetGrant(ctx); ok {
				// Recursively sync the fields of Grant
				toGrant.SyncFieldsDuringCreateOrUpdate(ctx, fromGrant)
				to.SetGrant(ctx, toGrant)
			}
		}
	}
	if !from.MatchColumns.IsNull() && !from.MatchColumns.IsUnknown() && to.MatchColumns.IsNull() && len(from.MatchColumns.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for MatchColumns, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.MatchColumns = from.MatchColumns
	}
	if !from.MatchColumns.IsNull() && !from.MatchColumns.IsUnknown() {
		if toMatchColumns, ok := to.GetMatchColumns(ctx); ok {
			if fromMatchColumns, ok := from.GetMatchColumns(ctx); ok {
				// Recursively sync the fields of each MatchColumns element by position.
				for i := range toMatchColumns {
					if i < len(fromMatchColumns) {
						toMatchColumns[i].SyncFieldsDuringCreateOrUpdate(ctx, fromMatchColumns[i])
					}
				}
				to.SetMatchColumns(ctx, toMatchColumns)
			}
		}
	}
	if !from.RowFilter.IsNull() && !from.RowFilter.IsUnknown() {
		if toRowFilter, ok := to.GetRowFilter(ctx); ok {
			if fromRowFilter, ok := from.GetRowFilter(ctx); ok {
				// Recursively sync the fields of RowFilter
				toRowFilter.SyncFieldsDuringCreateOrUpdate(ctx, fromRowFilter)
				to.SetRowFilter(ctx, toRowFilter)
			}
		}
	}
	if !from.Service.IsNull() && !from.Service.IsUnknown() {
		if toService, ok := to.GetService(ctx); ok {
			if fromService, ok := from.GetService(ctx); ok {
				// Recursively sync the fields of Service
				toService.SyncFieldsDuringCreateOrUpdate(ctx, fromService)
				to.SetService(ctx, toService)
			}
		}
	}
	to.ProviderConfig = from.ProviderConfig

}

// SyncFieldsDuringRead copies values from the existing state into the receiver,
// including both embedded model fields and additional fields. This method is called
// during read.
func (to *PolicyInfo) SyncFieldsDuringRead(ctx context.Context, from PolicyInfo) {
	if !from.ColumnMask.IsNull() && !from.ColumnMask.IsUnknown() {
		if toColumnMask, ok := to.GetColumnMask(ctx); ok {
			if fromColumnMask, ok := from.GetColumnMask(ctx); ok {
				toColumnMask.SyncFieldsDuringRead(ctx, fromColumnMask)
				to.SetColumnMask(ctx, toColumnMask)
			}
		}
	}
	if !from.Deny.IsNull() && !from.Deny.IsUnknown() {
		if toDeny, ok := to.GetDeny(ctx); ok {
			if fromDeny, ok := from.GetDeny(ctx); ok {
				toDeny.SyncFieldsDuringRead(ctx, fromDeny)
				to.SetDeny(ctx, toDeny)
			}
		}
	}
	if !from.ExceptPrincipals.IsNull() && !from.ExceptPrincipals.IsUnknown() && to.ExceptPrincipals.IsNull() && len(from.ExceptPrincipals.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for ExceptPrincipals, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.ExceptPrincipals = from.ExceptPrincipals
	}
	if !from.GovernedTags.IsNull() && !from.GovernedTags.IsUnknown() && to.GovernedTags.IsNull() && len(from.GovernedTags.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for GovernedTags, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.GovernedTags = from.GovernedTags
	}
	if !from.GovernedTags.IsNull() && !from.GovernedTags.IsUnknown() {
		if toGovernedTags, ok := to.GetGovernedTags(ctx); ok {
			if fromGovernedTags, ok := from.GetGovernedTags(ctx); ok {
				for i := range toGovernedTags {
					if i < len(fromGovernedTags) {
						toGovernedTags[i].SyncFieldsDuringRead(ctx, fromGovernedTags[i])
					}
				}
				to.SetGovernedTags(ctx, toGovernedTags)
			}
		}
	}
	if !from.Grant.IsNull() && !from.Grant.IsUnknown() {
		if toGrant, ok := to.GetGrant(ctx); ok {
			if fromGrant, ok := from.GetGrant(ctx); ok {
				toGrant.SyncFieldsDuringRead(ctx, fromGrant)
				to.SetGrant(ctx, toGrant)
			}
		}
	}
	if !from.MatchColumns.IsNull() && !from.MatchColumns.IsUnknown() && to.MatchColumns.IsNull() && len(from.MatchColumns.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for MatchColumns, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.MatchColumns = from.MatchColumns
	}
	if !from.MatchColumns.IsNull() && !from.MatchColumns.IsUnknown() {
		if toMatchColumns, ok := to.GetMatchColumns(ctx); ok {
			if fromMatchColumns, ok := from.GetMatchColumns(ctx); ok {
				for i := range toMatchColumns {
					if i < len(fromMatchColumns) {
						toMatchColumns[i].SyncFieldsDuringRead(ctx, fromMatchColumns[i])
					}
				}
				to.SetMatchColumns(ctx, toMatchColumns)
			}
		}
	}
	if !from.RowFilter.IsNull() && !from.RowFilter.IsUnknown() {
		if toRowFilter, ok := to.GetRowFilter(ctx); ok {
			if fromRowFilter, ok := from.GetRowFilter(ctx); ok {
				toRowFilter.SyncFieldsDuringRead(ctx, fromRowFilter)
				to.SetRowFilter(ctx, toRowFilter)
			}
		}
	}
	if !from.Service.IsNull() && !from.Service.IsUnknown() {
		if toService, ok := to.GetService(ctx); ok {
			if fromService, ok := from.GetService(ctx); ok {
				toService.SyncFieldsDuringRead(ctx, fromService)
				to.SetService(ctx, toService)
			}
		}
	}
	to.ProviderConfig = from.ProviderConfig

}

func (m PolicyInfo) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["column_mask"] = attrs["column_mask"].SetOptional()
	attrs["comment"] = attrs["comment"].SetOptional()
	attrs["created_at"] = attrs["created_at"].SetComputed()
	attrs["created_by"] = attrs["created_by"].SetComputed()
	attrs["deny"] = attrs["deny"].SetOptional()
	attrs["except_principals"] = attrs["except_principals"].SetOptional()
	attrs["for_securable_type"] = attrs["for_securable_type"].SetRequired()
	attrs["governed_tags"] = attrs["governed_tags"].SetComputed()
	attrs["grant"] = attrs["grant"].SetOptional()
	attrs["id"] = attrs["id"].SetComputed()
	attrs["match_columns"] = attrs["match_columns"].SetOptional()
	attrs["name"] = attrs["name"].SetOptional()
	attrs["on_securable_fullname"] = attrs["on_securable_fullname"].SetOptional()
	attrs["on_securable_type"] = attrs["on_securable_type"].SetOptional()
	attrs["policy_type"] = attrs["policy_type"].SetRequired()
	attrs["row_filter"] = attrs["row_filter"].SetOptional()
	attrs["service"] = attrs["service"].SetOptional()
	attrs["to_principals"] = attrs["to_principals"].SetRequired()
	attrs["updated_at"] = attrs["updated_at"].SetComputed()
	attrs["updated_by"] = attrs["updated_by"].SetComputed()
	attrs["when_condition"] = attrs["when_condition"].SetOptional()

	attrs["on_securable_type"] = attrs["on_securable_type"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.UseStateForUnknown()).(tfschema.AttributeBuilder)
	attrs["on_securable_fullname"] = attrs["on_securable_fullname"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.UseStateForUnknown()).(tfschema.AttributeBuilder)
	attrs["name"] = attrs["name"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.UseStateForUnknown()).(tfschema.AttributeBuilder)
	attrs["provider_config"] = attrs["provider_config"].SetOptional()
	attrs["provider_config"] = attrs["provider_config"].SetComputed()
	attrs["provider_config"] = attrs["provider_config"].(tfschema.SingleNestedAttributeBuilder).AddPlanModifier(tfschema.ProviderConfigPlanModifier{})

	return attrs
}

// GetColumnMask returns the value of the ColumnMask field in PolicyInfo as
// a catalog_tf.ColumnMaskOptions value.
// If the field is unknown or null, the boolean return value is false.
func (m *PolicyInfo) GetColumnMask(ctx context.Context) (catalog_tf.ColumnMaskOptions, bool) {
	var e catalog_tf.ColumnMaskOptions
	if m.ColumnMask.IsNull() || m.ColumnMask.IsUnknown() {
		return e, false
	}
	var v catalog_tf.ColumnMaskOptions
	d := m.ColumnMask.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetColumnMask sets the value of the ColumnMask field in PolicyInfo.
func (m *PolicyInfo) SetColumnMask(ctx context.Context, v catalog_tf.ColumnMaskOptions) {
	vs := v.ToObjectValue(ctx)
	m.ColumnMask = vs
}

// GetDeny returns the value of the Deny field in PolicyInfo as
// a catalog_tf.DenyOptions value.
// If the field is unknown or null, the boolean return value is false.
func (m *PolicyInfo) GetDeny(ctx context.Context) (catalog_tf.DenyOptions, bool) {
	var e catalog_tf.DenyOptions
	if m.Deny.IsNull() || m.Deny.IsUnknown() {
		return e, false
	}
	var v catalog_tf.DenyOptions
	d := m.Deny.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetDeny sets the value of the Deny field in PolicyInfo.
func (m *PolicyInfo) SetDeny(ctx context.Context, v catalog_tf.DenyOptions) {
	vs := v.ToObjectValue(ctx)
	m.Deny = vs
}

// GetExceptPrincipals returns the value of the ExceptPrincipals field in PolicyInfo as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *PolicyInfo) GetExceptPrincipals(ctx context.Context) ([]types.String, bool) {
	if m.ExceptPrincipals.IsNull() || m.ExceptPrincipals.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.ExceptPrincipals.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetExceptPrincipals sets the value of the ExceptPrincipals field in PolicyInfo.
func (m *PolicyInfo) SetExceptPrincipals(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["except_principals"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.ExceptPrincipals = types.ListValueMust(t, vs)
}

// GetGovernedTags returns the value of the GovernedTags field in PolicyInfo as
// a slice of catalog_tf.GovernedTagReference values.
// If the field is unknown or null, the boolean return value is false.
func (m *PolicyInfo) GetGovernedTags(ctx context.Context) ([]catalog_tf.GovernedTagReference, bool) {
	if m.GovernedTags.IsNull() || m.GovernedTags.IsUnknown() {
		return nil, false
	}
	var v []catalog_tf.GovernedTagReference
	d := m.GovernedTags.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetGovernedTags sets the value of the GovernedTags field in PolicyInfo.
func (m *PolicyInfo) SetGovernedTags(ctx context.Context, v []catalog_tf.GovernedTagReference) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["governed_tags"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.GovernedTags = types.ListValueMust(t, vs)
}

// GetGrant returns the value of the Grant field in PolicyInfo as
// a catalog_tf.GrantOptions value.
// If the field is unknown or null, the boolean return value is false.
func (m *PolicyInfo) GetGrant(ctx context.Context) (catalog_tf.GrantOptions, bool) {
	var e catalog_tf.GrantOptions
	if m.Grant.IsNull() || m.Grant.IsUnknown() {
		return e, false
	}
	var v catalog_tf.GrantOptions
	d := m.Grant.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetGrant sets the value of the Grant field in PolicyInfo.
func (m *PolicyInfo) SetGrant(ctx context.Context, v catalog_tf.GrantOptions) {
	vs := v.ToObjectValue(ctx)
	m.Grant = vs
}

// GetMatchColumns returns the value of the MatchColumns field in PolicyInfo as
// a slice of catalog_tf.MatchColumn values.
// If the field is unknown or null, the boolean return value is false.
func (m *PolicyInfo) GetMatchColumns(ctx context.Context) ([]catalog_tf.MatchColumn, bool) {
	if m.MatchColumns.IsNull() || m.MatchColumns.IsUnknown() {
		return nil, false
	}
	var v []catalog_tf.MatchColumn
	d := m.MatchColumns.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetMatchColumns sets the value of the MatchColumns field in PolicyInfo.
func (m *PolicyInfo) SetMatchColumns(ctx context.Context, v []catalog_tf.MatchColumn) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["match_columns"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.MatchColumns = types.ListValueMust(t, vs)
}

// GetRowFilter returns the value of the RowFilter field in PolicyInfo as
// a catalog_tf.RowFilterOptions value.
// If the field is unknown or null, the boolean return value is false.
func (m *PolicyInfo) GetRowFilter(ctx context.Context) (catalog_tf.RowFilterOptions, bool) {
	var e catalog_tf.RowFilterOptions
	if m.RowFilter.IsNull() || m.RowFilter.IsUnknown() {
		return e, false
	}
	var v catalog_tf.RowFilterOptions
	d := m.RowFilter.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetRowFilter sets the value of the RowFilter field in PolicyInfo.
func (m *PolicyInfo) SetRowFilter(ctx context.Context, v catalog_tf.RowFilterOptions) {
	vs := v.ToObjectValue(ctx)
	m.RowFilter = vs
}

// GetService returns the value of the Service field in PolicyInfo as
// a catalog_tf.ServiceOptions value.
// If the field is unknown or null, the boolean return value is false.
func (m *PolicyInfo) GetService(ctx context.Context) (catalog_tf.ServiceOptions, bool) {
	var e catalog_tf.ServiceOptions
	if m.Service.IsNull() || m.Service.IsUnknown() {
		return e, false
	}
	var v catalog_tf.ServiceOptions
	d := m.Service.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetService sets the value of the Service field in PolicyInfo.
func (m *PolicyInfo) SetService(ctx context.Context, v catalog_tf.ServiceOptions) {
	vs := v.ToObjectValue(ctx)
	m.Service = vs
}

// GetToPrincipals returns the value of the ToPrincipals field in PolicyInfo as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *PolicyInfo) GetToPrincipals(ctx context.Context) ([]types.String, bool) {
	if m.ToPrincipals.IsNull() || m.ToPrincipals.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.ToPrincipals.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetToPrincipals sets the value of the ToPrincipals field in PolicyInfo.
func (m *PolicyInfo) SetToPrincipals(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["to_principals"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.ToPrincipals = types.ListValueMust(t, vs)
}

func (r *PolicyInfoResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = autogen.GetDatabricksProductionName(resourceName)
	// The identity id holds the import ID fields, and some of those can change
	// in place. MutableIdentity turns off the framework check that the identity
	// never changes, see
	// https://developer.hashicorp.com/terraform/plugin/framework/resources/identity#mutable-identities
	resp.ResourceBehavior.MutableIdentity = true
}

func (r *PolicyInfoResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	attrs, blocks := tfschema.ResourceStructToSchemaMap(ctx, PolicyInfo{}, nil)
	resp.Schema = schema.Schema{
		Description: "Terraform schema for Databricks policy_info",
		Attributes:  attrs,
		Blocks:      blocks,
	}
}

func (r *PolicyInfoResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.Client = autogen.ConfigureResource(req, resp)
}

func (r *PolicyInfoResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	// Skip entirely on destroy (no plan state).
	if req.Plan.Raw.IsNull() {
		return
	}
	if r.Client == nil {
		return
	}
	tfschema.WorkspaceDriftDetection(ctx, r.Client, req, resp)
}

func (r *PolicyInfoResource) IdentitySchema(ctx context.Context, req resource.IdentitySchemaRequest, resp *resource.IdentitySchemaResponse) {
	resp.IdentitySchema = tfschema.WorkspaceResourceIdentitySchema()
}

// setIdentity sets the identity id from the import ID fields in state, in the
// import ID format.
func (r *PolicyInfoResource) setIdentity(ctx context.Context, state tfsdk.State, identity *tfsdk.ResourceIdentity) diag.Diagnostics {
	var diags diag.Diagnostics
	var importIDParts []string

	var onSecurableType types.String
	diags.Append(state.GetAttribute(ctx, path.Root("on_securable_type"), &onSecurableType)...)
	importIDParts = append(importIDParts, onSecurableType.ValueString())

	var onSecurableFullname types.String
	diags.Append(state.GetAttribute(ctx, path.Root("on_securable_fullname"), &onSecurableFullname)...)
	importIDParts = append(importIDParts, onSecurableFullname.ValueString())

	var name types.String
	diags.Append(state.GetAttribute(ctx, path.Root("name"), &name)...)
	importIDParts = append(importIDParts, name.ValueString())

	if diags.HasError() {
		return diags
	}
	diags.Append(tfschema.SetResourceIdentity(ctx, identity, strings.Join(importIDParts, ","))...)
	return diags
}

func (r *PolicyInfoResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	ctx = pluginfwcontext.SetUserAgentInResourceContext(ctx, resourceName)

	var plan PolicyInfo
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var policy_info catalog.PolicyInfo

	resp.Diagnostics.Append(converters.TfSdkToGoSdkStruct(ctx, plan, &policy_info)...)
	if resp.Diagnostics.HasError() {
		return
	}

	createRequest := catalog.CreatePolicyRequest{
		PolicyInfo: policy_info,
	}

	var namespace ProviderConfig
	resp.Diagnostics.Append(plan.ProviderConfig.As(ctx, &namespace, basetypes.ObjectAsOptions{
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

	response, err := client.Policies.CreatePolicy(ctx, createRequest)
	if err != nil {
		resp.Diagnostics.AddError("failed to create policy_info", err.Error())
		return
	}

	var newState PolicyInfo

	resp.Diagnostics.Append(converters.GoSdkToTfSdkStruct(ctx, response, &newState)...)

	if resp.Diagnostics.HasError() {
		return
	}

	newState.SyncFieldsDuringCreateOrUpdate(ctx, plan)

	resp.Diagnostics.Append(resp.State.Set(ctx, newState)...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(tfschema.PopulateProviderConfigInState(ctx, r.Client, plan.ProviderConfig, &resp.State)...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(r.setIdentity(ctx, resp.State, resp.Identity)...)
}

func (r *PolicyInfoResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	ctx = pluginfwcontext.SetUserAgentInResourceContext(ctx, resourceName)

	var existingState PolicyInfo
	resp.Diagnostics.Append(req.State.Get(ctx, &existingState)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var readRequest catalog.GetPolicyRequest
	resp.Diagnostics.Append(converters.TfSdkToGoSdkStruct(ctx, existingState, &readRequest)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var namespace ProviderConfig
	resp.Diagnostics.Append(existingState.ProviderConfig.As(ctx, &namespace, basetypes.ObjectAsOptions{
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
	response, err := client.Policies.GetPolicy(ctx, readRequest)
	if err != nil {
		if apierr.IsMissing(err) {
			// Terraform requires an identity even when the resource is gone, and
			// state written before identity support has none.
			resp.Diagnostics.Append(r.setIdentity(ctx, req.State, resp.Identity)...)
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("failed to get policy_info", err.Error())
		return
	}

	var newState PolicyInfo
	resp.Diagnostics.Append(converters.GoSdkToTfSdkStruct(ctx, response, &newState)...)
	if resp.Diagnostics.HasError() {
		return
	}

	newState.SyncFieldsDuringRead(ctx, existingState)

	resp.Diagnostics.Append(resp.State.Set(ctx, newState)...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(tfschema.PopulateProviderConfigInState(ctx, r.Client, existingState.ProviderConfig, &resp.State)...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(r.setIdentity(ctx, resp.State, resp.Identity)...)
}

func (r *PolicyInfoResource) update(ctx context.Context, plan PolicyInfo, diags *diag.Diagnostics, state *tfsdk.State) {
	var policy_info catalog.PolicyInfo

	diags.Append(converters.TfSdkToGoSdkStruct(ctx, plan, &policy_info)...)
	if diags.HasError() {
		return
	}

	updateRequest := catalog.UpdatePolicyRequest{
		PolicyInfo:          policy_info,
		Name:                plan.Name.ValueString(),
		OnSecurableFullname: plan.OnSecurableFullname.ValueString(),
		OnSecurableType:     plan.OnSecurableType.ValueString(),
		UpdateMask:          "column_mask,comment,deny,except_principals,for_securable_type,grant,match_columns,policy_type,row_filter,service,to_principals,when_condition",
	}

	var namespace ProviderConfig
	diags.Append(plan.ProviderConfig.As(ctx, &namespace, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})...)
	if diags.HasError() {
		return
	}
	client, clientDiags := r.Client.GetWorkspaceClientForUnifiedProviderWithDiagnostics(ctx, namespace.WorkspaceID.ValueString())

	diags.Append(clientDiags...)
	if diags.HasError() {
		return
	}
	response, err := client.Policies.UpdatePolicy(ctx, updateRequest)
	if err != nil {
		diags.AddError("failed to update policy_info", err.Error())
		return
	}

	var newState PolicyInfo

	diags.Append(converters.GoSdkToTfSdkStruct(ctx, response, &newState)...)

	if diags.HasError() {
		return
	}

	newState.SyncFieldsDuringCreateOrUpdate(ctx, plan)
	diags.Append(state.Set(ctx, newState)...)
}

func (r *PolicyInfoResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	ctx = pluginfwcontext.SetUserAgentInResourceContext(ctx, resourceName)

	var plan PolicyInfo
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	r.update(ctx, plan, &resp.Diagnostics, &resp.State)
	if resp.Diagnostics.HasError() {
		return
	}
	// State written before identity support has no identity, and Terraform
	// rejects an update that returns none.
	resp.Diagnostics.Append(r.setIdentity(ctx, resp.State, resp.Identity)...)
}

func (r *PolicyInfoResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	ctx = pluginfwcontext.SetUserAgentInResourceContext(ctx, resourceName)

	var state PolicyInfo
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var deleteRequest catalog.DeletePolicyRequest
	resp.Diagnostics.Append(converters.TfSdkToGoSdkStruct(ctx, state, &deleteRequest)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var namespace ProviderConfig
	resp.Diagnostics.Append(state.ProviderConfig.As(ctx, &namespace, basetypes.ObjectAsOptions{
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

	_, err := client.Policies.DeletePolicy(ctx, deleteRequest)
	if !declarative.IsDeleteError(err) {
		err = nil
	}
	if err != nil && !apierr.IsMissing(err) {
		resp.Diagnostics.AddError("failed to delete policy_info", err.Error())
		return
	}

}

var _ resource.ResourceWithImportState = &PolicyInfoResource{}

func (r *PolicyInfoResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	importID, workspaceID, identityDiags := tfschema.ResolveImportIdentity(ctx, req)
	resp.Diagnostics.Append(identityDiags...)
	if resp.Diagnostics.HasError() {
		return
	}
	parts := strings.Split(importID, ",")

	if len(parts) != 3 || parts[0] == "" || parts[1] == "" || parts[2] == "" {
		resp.Diagnostics.AddError(
			"Unexpected Import Identifier",
			fmt.Sprintf(
				"Expected import identifier with format: on_securable_type,on_securable_fullname,name. Got: %q",
				importID,
			),
		)
		return
	}

	onSecurableType := parts[0]
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("on_securable_type"), onSecurableType)...)
	onSecurableFullname := parts[1]
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("on_securable_fullname"), onSecurableFullname)...)
	name := parts[2]
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("name"), name)...)

	resp.Diagnostics.Append(tfschema.SetImportWorkspaceID(ctx, &resp.State, workspaceID)...)
}
