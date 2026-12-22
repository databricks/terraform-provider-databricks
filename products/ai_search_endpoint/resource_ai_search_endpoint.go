// Code generated from OpenAPI specs by Databricks SDK Generator. DO NOT EDIT.

package ai_search_endpoint

import (
	"context"
	"fmt"
	"reflect"
	"strings"

	"github.com/databricks/databricks-sdk-go/apierr"
	"github.com/databricks/databricks-sdk-go/common/types/fieldmask"
	"github.com/databricks/databricks-sdk-go/service/aisearch"
	"github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/autogen"
	pluginfwcommon "github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/common"
	pluginfwcontext "github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/context"
	"github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/converters"
	"github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/declarative"
	"github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/tfschema"
	"github.com/databricks/terraform-provider-databricks/internal/service/aisearch_tf"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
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

const resourceName = "ai_search_endpoint"

var _ resource.ResourceWithConfigure = &EndpointResource{}
var _ resource.ResourceWithModifyPlan = &EndpointResource{}
var _ resource.ResourceWithIdentity = &EndpointResource{}

func ResourceEndpoint() resource.Resource {
	return &EndpointResource{}
}

type EndpointResource struct {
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

// Endpoint extends the main model with additional fields.
type Endpoint struct {
	// ID of the serverless budget policy to apply to the endpoint. The caller
	// must have permission to use the policy. Set either this field or
	// `usage_policy_id`, not both. Responses do not echo this field; they
	// report the applied policy in `effective_budget_policy_id`.
	BudgetPolicyId types.String `tfsdk:"budget_policy_id"`
	// Time the endpoint was created.
	CreateTime timetypes.RFC3339 `tfsdk:"create_time"`
	// User name of the principal that created the endpoint. For a user, it is
	// the user's email address; for any other principal, it is the principal's
	// unique name.
	Creator types.String `tfsdk:"creator"`
	// Custom tags assigned to the endpoint. On update, the list replaces all of
	// the endpoint's existing tags.
	CustomTags types.List `tfsdk:"custom_tags"`
	// ID of the budget policy that is currently applied to the endpoint.
	EffectiveBudgetPolicyId types.String `tfsdk:"effective_budget_policy_id"`
	// Short name of the endpoint, which becomes the last segment of `name`. The
	// server rejects a request without it. The name can have at most 50
	// characters, can contain only lowercase letters, digits, hyphens, periods,
	// and underscores, and must start and end with a letter or digit.
	EndpointId types.String `tfsdk:"endpoint_id"`
	// Current lifecycle state of the endpoint, with an optional message that
	// explains it.
	EndpointStatus types.Object `tfsdk:"endpoint_status"`
	// Type of endpoint. Required on create and immutable thereafter.
	EndpointType types.String `tfsdk:"endpoint_type"`
	// Guidance for this endpoint: the guidance types that can apply to it, when
	// Target QPS was last changed and, when the `GetEndpoint` request sets
	// `include_target_qps_recommendation`, Target QPS recommendations. Returned
	// by `GetEndpoint` and `UpdateEndpoint` when endpoint guidance is available
	// in the workspace; unset otherwise.
	Guidance types.Object `tfsdk:"guidance"`
	// System-generated UUID that uniquely identifies the endpoint.
	Id types.String `tfsdk:"id"`
	// Number of indexes on the endpoint
	IndexCount types.Int64 `tfsdk:"index_count"`
	// User name of the principal that last updated the endpoint, in the same
	// format as `creator`.
	LastUpdatedUser types.String `tfsdk:"last_updated_user"`
	// Full resource name of the endpoint, in the form
	// `workspaces/{workspace_id}/endpoints/{endpoint_id}`. On create, the
	// server composes it from `parent` and `endpoint_id` and ignores any value
	// supplied in the request body.
	Name types.String `tfsdk:"name"`
	// The Workspace where this Endpoint will be created. Format:
	// `workspaces/{workspace_id}`
	Parent types.String `tfsdk:"parent"`
	// Deprecated: use `target_qps` to size the endpoint by query throughput
	// instead. The client-supplied desired number of replicas for the endpoint,
	// applied at create/update time. Mutually exclusive with `target_qps`.
	ReplicaCount types.Int64 `tfsdk:"replica_count"`
	// Scaling information for the endpoint
	ScalingInfo types.Object `tfsdk:"scaling_info"`
	// Target QPS for the endpoint. Mutually exclusive with `replica_count`.
	// Best-effort; the system does not guarantee this QPS will be achieved.
	// Responses report the requested value in
	// `scaling_info.requested_target_qps`.
	TargetQps types.Int64 `tfsdk:"target_qps"`
	// Throughput information for the endpoint
	ThroughputInfo types.Object `tfsdk:"throughput_info"`
	// Time the endpoint was last updated.
	UpdateTime timetypes.RFC3339 `tfsdk:"update_time"`
	// ID of the usage policy to apply to the endpoint. The server treats it as
	// the same setting as `budget_policy_id`, so set only one of the two.
	UsagePolicyId types.String `tfsdk:"usage_policy_id"`
	// Advisory warnings about the endpoint's indexes that can limit its query
	// throughput, covering only the indexes the caller can access. Returned
	// only by `GetEndpoint` when the request sets `include_warnings`, and only
	// for a Standard endpoint with a Target QPS set. Can be empty.
	Warnings       types.List   `tfsdk:"warnings"`
	ProviderConfig types.Object `tfsdk:"provider_config"`
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in the extended
// Endpoint struct. Container types (types.Map, types.List, types.Set) and
// object types (types.Object) do not carry the type information of their elements in the Go
// type system. This function provides a way to retrieve the type information of the elements in
// complex fields at runtime. The values of the map are the reflected types of the contained elements.
// They must be either primitive values from the plugin framework type system
// (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF SDK values.
func (m Endpoint) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"custom_tags":     reflect.TypeFor[aisearch_tf.CustomTag](),
		"endpoint_status": reflect.TypeFor[aisearch_tf.EndpointStatus](),
		"guidance":        reflect.TypeFor[aisearch_tf.EndpointGuidance](),
		"scaling_info":    reflect.TypeFor[aisearch_tf.EndpointScalingInfo](),
		"throughput_info": reflect.TypeFor[aisearch_tf.EndpointThroughputInfo](),
		"warnings":        reflect.TypeFor[aisearch_tf.EndpointWarning](),
		"provider_config": reflect.TypeFor[ProviderConfig](),
	}
}

// ToObjectValue returns the object value for the resource, combining attributes from the
// embedded TFSDK model and contains additional fields.
//
// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, Endpoint
// only implements ToObjectValue() and Type().
func (m Endpoint) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{"budget_policy_id": m.BudgetPolicyId,
			"create_time":                m.CreateTime,
			"creator":                    m.Creator,
			"custom_tags":                m.CustomTags,
			"effective_budget_policy_id": m.EffectiveBudgetPolicyId,
			"endpoint_id":                m.EndpointId,
			"endpoint_status":            m.EndpointStatus,
			"endpoint_type":              m.EndpointType,
			"guidance":                   m.Guidance,
			"id":                         m.Id,
			"index_count":                m.IndexCount,
			"last_updated_user":          m.LastUpdatedUser,
			"name":                       m.Name,
			"parent":                     m.Parent,
			"replica_count":              m.ReplicaCount,
			"scaling_info":               m.ScalingInfo,
			"target_qps":                 m.TargetQps,
			"throughput_info":            m.ThroughputInfo,
			"update_time":                m.UpdateTime,
			"usage_policy_id":            m.UsagePolicyId,
			"warnings":                   m.Warnings,

			"provider_config": m.ProviderConfig,
		},
	)
}

// Type returns the object type with attributes from both the embedded TFSDK model
// and contains additional fields.
func (m Endpoint) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{"budget_policy_id": types.StringType,
			"create_time": timetypes.RFC3339{}.Type(ctx),
			"creator":     types.StringType,
			"custom_tags": basetypes.ListType{
				ElemType: aisearch_tf.CustomTag{}.Type(ctx),
			},
			"effective_budget_policy_id": types.StringType,
			"endpoint_id":                types.StringType,
			"endpoint_status":            aisearch_tf.EndpointStatus{}.Type(ctx),
			"endpoint_type":              types.StringType,
			"guidance":                   aisearch_tf.EndpointGuidance{}.Type(ctx),
			"id":                         types.StringType,
			"index_count":                types.Int64Type,
			"last_updated_user":          types.StringType,
			"name":                       types.StringType,
			"parent":                     types.StringType,
			"replica_count":              types.Int64Type,
			"scaling_info":               aisearch_tf.EndpointScalingInfo{}.Type(ctx),
			"target_qps":                 types.Int64Type,
			"throughput_info":            aisearch_tf.EndpointThroughputInfo{}.Type(ctx),
			"update_time":                timetypes.RFC3339{}.Type(ctx),
			"usage_policy_id":            types.StringType,
			"warnings": basetypes.ListType{
				ElemType: aisearch_tf.EndpointWarning{}.Type(ctx),
			},

			"provider_config": ProviderConfig{}.Type(ctx),
		},
	}
}

// SyncFieldsDuringCreateOrUpdate copies values from the plan into the receiver,
// including both embedded model fields and additional fields. This method is called
// during create and update.
func (to *Endpoint) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from Endpoint) {
	if !from.CustomTags.IsNull() && !from.CustomTags.IsUnknown() && to.CustomTags.IsNull() && len(from.CustomTags.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for CustomTags, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.CustomTags = from.CustomTags
	}
	if !from.CustomTags.IsNull() && !from.CustomTags.IsUnknown() {
		if toCustomTags, ok := to.GetCustomTags(ctx); ok {
			if fromCustomTags, ok := from.GetCustomTags(ctx); ok {
				// Recursively sync the fields of each CustomTags element by position.
				for i := range toCustomTags {
					if i < len(fromCustomTags) {
						toCustomTags[i].SyncFieldsDuringCreateOrUpdate(ctx, fromCustomTags[i])
					}
				}
				to.SetCustomTags(ctx, toCustomTags)
			}
		}
	}
	if !from.EndpointId.IsUnknown() {
		to.EndpointId = from.EndpointId
	}
	if !from.EndpointStatus.IsNull() && !from.EndpointStatus.IsUnknown() {
		if toEndpointStatus, ok := to.GetEndpointStatus(ctx); ok {
			if fromEndpointStatus, ok := from.GetEndpointStatus(ctx); ok {
				// Recursively sync the fields of EndpointStatus
				toEndpointStatus.SyncFieldsDuringCreateOrUpdate(ctx, fromEndpointStatus)
				to.SetEndpointStatus(ctx, toEndpointStatus)
			}
		}
	}
	if !from.Guidance.IsNull() && !from.Guidance.IsUnknown() {
		if toGuidance, ok := to.GetGuidance(ctx); ok {
			if fromGuidance, ok := from.GetGuidance(ctx); ok {
				// Recursively sync the fields of Guidance
				toGuidance.SyncFieldsDuringCreateOrUpdate(ctx, fromGuidance)
				to.SetGuidance(ctx, toGuidance)
			}
		}
	}
	if !from.Parent.IsUnknown() {
		to.Parent = from.Parent
	}
	if !from.ScalingInfo.IsNull() && !from.ScalingInfo.IsUnknown() {
		if toScalingInfo, ok := to.GetScalingInfo(ctx); ok {
			if fromScalingInfo, ok := from.GetScalingInfo(ctx); ok {
				// Recursively sync the fields of ScalingInfo
				toScalingInfo.SyncFieldsDuringCreateOrUpdate(ctx, fromScalingInfo)
				to.SetScalingInfo(ctx, toScalingInfo)
			}
		}
	}
	if !from.ThroughputInfo.IsNull() && !from.ThroughputInfo.IsUnknown() {
		if toThroughputInfo, ok := to.GetThroughputInfo(ctx); ok {
			if fromThroughputInfo, ok := from.GetThroughputInfo(ctx); ok {
				// Recursively sync the fields of ThroughputInfo
				toThroughputInfo.SyncFieldsDuringCreateOrUpdate(ctx, fromThroughputInfo)
				to.SetThroughputInfo(ctx, toThroughputInfo)
			}
		}
	}
	if !from.Warnings.IsNull() && !from.Warnings.IsUnknown() && to.Warnings.IsNull() && len(from.Warnings.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Warnings, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Warnings = from.Warnings
	}
	if !from.Warnings.IsNull() && !from.Warnings.IsUnknown() {
		if toWarnings, ok := to.GetWarnings(ctx); ok {
			if fromWarnings, ok := from.GetWarnings(ctx); ok {
				// Recursively sync the fields of each Warnings element by position.
				for i := range toWarnings {
					if i < len(fromWarnings) {
						toWarnings[i].SyncFieldsDuringCreateOrUpdate(ctx, fromWarnings[i])
					}
				}
				to.SetWarnings(ctx, toWarnings)
			}
		}
	}
	to.ProviderConfig = from.ProviderConfig

}

// SyncFieldsDuringRead copies values from the existing state into the receiver,
// including both embedded model fields and additional fields. This method is called
// during read.
func (to *Endpoint) SyncFieldsDuringRead(ctx context.Context, from Endpoint) {
	if !from.CustomTags.IsNull() && !from.CustomTags.IsUnknown() && to.CustomTags.IsNull() && len(from.CustomTags.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for CustomTags, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.CustomTags = from.CustomTags
	}
	if !from.CustomTags.IsNull() && !from.CustomTags.IsUnknown() {
		if toCustomTags, ok := to.GetCustomTags(ctx); ok {
			if fromCustomTags, ok := from.GetCustomTags(ctx); ok {
				for i := range toCustomTags {
					if i < len(fromCustomTags) {
						toCustomTags[i].SyncFieldsDuringRead(ctx, fromCustomTags[i])
					}
				}
				to.SetCustomTags(ctx, toCustomTags)
			}
		}
	}
	if !from.EndpointId.IsUnknown() {
		to.EndpointId = from.EndpointId
	}
	if !from.EndpointStatus.IsNull() && !from.EndpointStatus.IsUnknown() {
		if toEndpointStatus, ok := to.GetEndpointStatus(ctx); ok {
			if fromEndpointStatus, ok := from.GetEndpointStatus(ctx); ok {
				toEndpointStatus.SyncFieldsDuringRead(ctx, fromEndpointStatus)
				to.SetEndpointStatus(ctx, toEndpointStatus)
			}
		}
	}
	if !from.Guidance.IsNull() && !from.Guidance.IsUnknown() {
		if toGuidance, ok := to.GetGuidance(ctx); ok {
			if fromGuidance, ok := from.GetGuidance(ctx); ok {
				toGuidance.SyncFieldsDuringRead(ctx, fromGuidance)
				to.SetGuidance(ctx, toGuidance)
			}
		}
	}
	if !from.Parent.IsUnknown() {
		to.Parent = from.Parent
	}
	if !from.ScalingInfo.IsNull() && !from.ScalingInfo.IsUnknown() {
		if toScalingInfo, ok := to.GetScalingInfo(ctx); ok {
			if fromScalingInfo, ok := from.GetScalingInfo(ctx); ok {
				toScalingInfo.SyncFieldsDuringRead(ctx, fromScalingInfo)
				to.SetScalingInfo(ctx, toScalingInfo)
			}
		}
	}
	if !from.ThroughputInfo.IsNull() && !from.ThroughputInfo.IsUnknown() {
		if toThroughputInfo, ok := to.GetThroughputInfo(ctx); ok {
			if fromThroughputInfo, ok := from.GetThroughputInfo(ctx); ok {
				toThroughputInfo.SyncFieldsDuringRead(ctx, fromThroughputInfo)
				to.SetThroughputInfo(ctx, toThroughputInfo)
			}
		}
	}
	if !from.Warnings.IsNull() && !from.Warnings.IsUnknown() && to.Warnings.IsNull() && len(from.Warnings.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Warnings, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Warnings = from.Warnings
	}
	if !from.Warnings.IsNull() && !from.Warnings.IsUnknown() {
		if toWarnings, ok := to.GetWarnings(ctx); ok {
			if fromWarnings, ok := from.GetWarnings(ctx); ok {
				for i := range toWarnings {
					if i < len(fromWarnings) {
						toWarnings[i].SyncFieldsDuringRead(ctx, fromWarnings[i])
					}
				}
				to.SetWarnings(ctx, toWarnings)
			}
		}
	}
	to.ProviderConfig = from.ProviderConfig

}

func (m Endpoint) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["budget_policy_id"] = attrs["budget_policy_id"].SetOptional()
	attrs["create_time"] = attrs["create_time"].SetComputed()
	attrs["creator"] = attrs["creator"].SetComputed()
	attrs["custom_tags"] = attrs["custom_tags"].SetOptional()
	attrs["effective_budget_policy_id"] = attrs["effective_budget_policy_id"].SetComputed()
	attrs["endpoint_status"] = attrs["endpoint_status"].SetComputed()
	attrs["endpoint_type"] = attrs["endpoint_type"].SetRequired()
	attrs["endpoint_type"] = attrs["endpoint_type"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.RequiresReplace()).(tfschema.AttributeBuilder)
	attrs["guidance"] = attrs["guidance"].SetComputed()
	attrs["id"] = attrs["id"].SetComputed()
	attrs["index_count"] = attrs["index_count"].SetComputed()
	attrs["last_updated_user"] = attrs["last_updated_user"].SetComputed()
	attrs["name"] = attrs["name"].SetComputed()
	attrs["replica_count"] = attrs["replica_count"].SetOptional()
	attrs["scaling_info"] = attrs["scaling_info"].SetComputed()
	attrs["target_qps"] = attrs["target_qps"].SetOptional()
	attrs["throughput_info"] = attrs["throughput_info"].SetComputed()
	attrs["update_time"] = attrs["update_time"].SetComputed()
	attrs["usage_policy_id"] = attrs["usage_policy_id"].SetOptional()
	attrs["warnings"] = attrs["warnings"].SetComputed()
	attrs["endpoint_id"] = attrs["endpoint_id"].SetComputed()
	attrs["endpoint_id"] = attrs["endpoint_id"].SetOptional()
	attrs["endpoint_id"] = attrs["endpoint_id"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.UseStateForUnknown()).(tfschema.AttributeBuilder)
	attrs["endpoint_id"] = attrs["endpoint_id"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.RequiresReplaceIf(tfschema.RequiresReplaceIfKnownChange, "", "")).(tfschema.AttributeBuilder)
	attrs["parent"] = attrs["parent"].SetRequired()
	attrs["parent"] = attrs["parent"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.UseStateForUnknown()).(tfschema.AttributeBuilder)
	attrs["parent"] = attrs["parent"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.RequiresReplaceIf(tfschema.RequiresReplaceIfKnownChange, "", "")).(tfschema.AttributeBuilder)

	attrs["name"] = attrs["name"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.UseStateForUnknown()).(tfschema.AttributeBuilder)
	attrs["provider_config"] = attrs["provider_config"].SetOptional()
	attrs["provider_config"] = attrs["provider_config"].SetComputed()
	attrs["provider_config"] = attrs["provider_config"].(tfschema.SingleNestedAttributeBuilder).AddPlanModifier(tfschema.ProviderConfigPlanModifier{})

	return attrs
}

// GetCustomTags returns the value of the CustomTags field in Endpoint as
// a slice of aisearch_tf.CustomTag values.
// If the field is unknown or null, the boolean return value is false.
func (m *Endpoint) GetCustomTags(ctx context.Context) ([]aisearch_tf.CustomTag, bool) {
	if m.CustomTags.IsNull() || m.CustomTags.IsUnknown() {
		return nil, false
	}
	var v []aisearch_tf.CustomTag
	d := m.CustomTags.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetCustomTags sets the value of the CustomTags field in Endpoint.
func (m *Endpoint) SetCustomTags(ctx context.Context, v []aisearch_tf.CustomTag) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["custom_tags"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.CustomTags = types.ListValueMust(t, vs)
}

// GetEndpointStatus returns the value of the EndpointStatus field in Endpoint as
// a aisearch_tf.EndpointStatus value.
// If the field is unknown or null, the boolean return value is false.
func (m *Endpoint) GetEndpointStatus(ctx context.Context) (aisearch_tf.EndpointStatus, bool) {
	var e aisearch_tf.EndpointStatus
	if m.EndpointStatus.IsNull() || m.EndpointStatus.IsUnknown() {
		return e, false
	}
	var v aisearch_tf.EndpointStatus
	d := m.EndpointStatus.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetEndpointStatus sets the value of the EndpointStatus field in Endpoint.
func (m *Endpoint) SetEndpointStatus(ctx context.Context, v aisearch_tf.EndpointStatus) {
	vs := v.ToObjectValue(ctx)
	m.EndpointStatus = vs
}

// GetGuidance returns the value of the Guidance field in Endpoint as
// a aisearch_tf.EndpointGuidance value.
// If the field is unknown or null, the boolean return value is false.
func (m *Endpoint) GetGuidance(ctx context.Context) (aisearch_tf.EndpointGuidance, bool) {
	var e aisearch_tf.EndpointGuidance
	if m.Guidance.IsNull() || m.Guidance.IsUnknown() {
		return e, false
	}
	var v aisearch_tf.EndpointGuidance
	d := m.Guidance.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetGuidance sets the value of the Guidance field in Endpoint.
func (m *Endpoint) SetGuidance(ctx context.Context, v aisearch_tf.EndpointGuidance) {
	vs := v.ToObjectValue(ctx)
	m.Guidance = vs
}

// GetScalingInfo returns the value of the ScalingInfo field in Endpoint as
// a aisearch_tf.EndpointScalingInfo value.
// If the field is unknown or null, the boolean return value is false.
func (m *Endpoint) GetScalingInfo(ctx context.Context) (aisearch_tf.EndpointScalingInfo, bool) {
	var e aisearch_tf.EndpointScalingInfo
	if m.ScalingInfo.IsNull() || m.ScalingInfo.IsUnknown() {
		return e, false
	}
	var v aisearch_tf.EndpointScalingInfo
	d := m.ScalingInfo.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetScalingInfo sets the value of the ScalingInfo field in Endpoint.
func (m *Endpoint) SetScalingInfo(ctx context.Context, v aisearch_tf.EndpointScalingInfo) {
	vs := v.ToObjectValue(ctx)
	m.ScalingInfo = vs
}

// GetThroughputInfo returns the value of the ThroughputInfo field in Endpoint as
// a aisearch_tf.EndpointThroughputInfo value.
// If the field is unknown or null, the boolean return value is false.
func (m *Endpoint) GetThroughputInfo(ctx context.Context) (aisearch_tf.EndpointThroughputInfo, bool) {
	var e aisearch_tf.EndpointThroughputInfo
	if m.ThroughputInfo.IsNull() || m.ThroughputInfo.IsUnknown() {
		return e, false
	}
	var v aisearch_tf.EndpointThroughputInfo
	d := m.ThroughputInfo.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetThroughputInfo sets the value of the ThroughputInfo field in Endpoint.
func (m *Endpoint) SetThroughputInfo(ctx context.Context, v aisearch_tf.EndpointThroughputInfo) {
	vs := v.ToObjectValue(ctx)
	m.ThroughputInfo = vs
}

// GetWarnings returns the value of the Warnings field in Endpoint as
// a slice of aisearch_tf.EndpointWarning values.
// If the field is unknown or null, the boolean return value is false.
func (m *Endpoint) GetWarnings(ctx context.Context) ([]aisearch_tf.EndpointWarning, bool) {
	if m.Warnings.IsNull() || m.Warnings.IsUnknown() {
		return nil, false
	}
	var v []aisearch_tf.EndpointWarning
	d := m.Warnings.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetWarnings sets the value of the Warnings field in Endpoint.
func (m *Endpoint) SetWarnings(ctx context.Context, v []aisearch_tf.EndpointWarning) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["warnings"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Warnings = types.ListValueMust(t, vs)
}

func (r *EndpointResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = autogen.GetDatabricksProductionName(resourceName)
	// The identity id holds the import ID fields, and some of those can change
	// in place. MutableIdentity turns off the framework check that the identity
	// never changes, see
	// https://developer.hashicorp.com/terraform/plugin/framework/resources/identity#mutable-identities
	resp.ResourceBehavior.MutableIdentity = true
}

func (r *EndpointResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	attrs, blocks := tfschema.ResourceStructToSchemaMap(ctx, Endpoint{}, nil)
	resp.Schema = schema.Schema{
		Description: "Terraform schema for Databricks ai_search_endpoint",
		Attributes:  attrs,
		Blocks:      blocks,
	}
}

func (r *EndpointResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.Client = autogen.ConfigureResource(req, resp)
}

func (r *EndpointResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	// Skip entirely on destroy (no plan state).
	if req.Plan.Raw.IsNull() {
		return
	}
	if r.Client == nil {
		return
	}
	tfschema.WorkspaceDriftDetection(ctx, r.Client, req, resp)
}

func (r *EndpointResource) IdentitySchema(ctx context.Context, req resource.IdentitySchemaRequest, resp *resource.IdentitySchemaResponse) {
	resp.IdentitySchema = tfschema.WorkspaceResourceIdentitySchema()
}

// setIdentity sets the identity id from the import ID fields in state, in the
// import ID format.
func (r *EndpointResource) setIdentity(ctx context.Context, state tfsdk.State, identity *tfsdk.ResourceIdentity) diag.Diagnostics {
	var diags diag.Diagnostics
	var importIDParts []string

	var name types.String
	diags.Append(state.GetAttribute(ctx, path.Root("name"), &name)...)
	importIDParts = append(importIDParts, name.ValueString())

	if diags.HasError() {
		return diags
	}
	diags.Append(tfschema.SetResourceIdentity(ctx, identity, strings.Join(importIDParts, ","))...)
	return diags
}

func (r *EndpointResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	ctx = pluginfwcontext.SetUserAgentInResourceContext(ctx, resourceName)

	var plan Endpoint
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var endpoint aisearch.Endpoint

	resp.Diagnostics.Append(converters.TfSdkToGoSdkStruct(ctx, plan, &endpoint)...)
	if resp.Diagnostics.HasError() {
		return
	}

	createRequest := aisearch.CreateEndpointRequest{
		Endpoint:   endpoint,
		Parent:     plan.Parent.ValueString(),
		EndpointId: plan.EndpointId.ValueString(),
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

	response, err := client.AiSearch.CreateEndpoint(ctx, createRequest)
	if err != nil {
		resp.Diagnostics.AddError("failed to create ai_search_endpoint", err.Error())
		return
	}

	var newState Endpoint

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
	if !resp.Diagnostics.HasError() {
		resp.Diagnostics.Append(resp.Private.SetKey(ctx, tfschema.CreationInputsAppliedKey, []byte("true"))...)
	}
}

func (r *EndpointResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	ctx = pluginfwcontext.SetUserAgentInResourceContext(ctx, resourceName)

	var existingState Endpoint
	resp.Diagnostics.Append(req.State.Get(ctx, &existingState)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var readRequest aisearch.GetEndpointRequest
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
	response, err := client.AiSearch.GetEndpoint(ctx, readRequest)
	if err != nil {
		if apierr.IsMissing(err) {
			// Terraform requires an identity even when the resource is gone, and
			// state written before identity support has none.
			resp.Diagnostics.Append(r.setIdentity(ctx, req.State, resp.Identity)...)
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("failed to get ai_search_endpoint", err.Error())
		return
	}

	var newState Endpoint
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

func (r *EndpointResource) update(ctx context.Context, plan Endpoint, diags *diag.Diagnostics, state *tfsdk.State) {
	var endpoint aisearch.Endpoint

	diags.Append(converters.TfSdkToGoSdkStruct(ctx, plan, &endpoint)...)
	if diags.HasError() {
		return
	}

	updateRequest := aisearch.UpdateEndpointRequest{
		Endpoint:   endpoint,
		Name:       plan.Name.ValueString(),
		UpdateMask: *fieldmask.New(strings.Split("budget_policy_id,custom_tags,replica_count,target_qps,usage_policy_id", ",")),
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
	response, err := client.AiSearch.UpdateEndpoint(ctx, updateRequest)
	if err != nil {
		diags.AddError("failed to update ai_search_endpoint", err.Error())
		return
	}

	var newState Endpoint

	diags.Append(converters.GoSdkToTfSdkStruct(ctx, response, &newState)...)

	if diags.HasError() {
		return
	}

	newState.SyncFieldsDuringCreateOrUpdate(ctx, plan)
	diags.Append(state.Set(ctx, newState)...)
}

func (r *EndpointResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	ctx = pluginfwcontext.SetUserAgentInResourceContext(ctx, resourceName)

	var plan Endpoint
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
	if !resp.Diagnostics.HasError() {
		resp.Diagnostics.Append(resp.Private.SetKey(ctx, tfschema.CreationInputsAppliedKey, []byte("true"))...)
	}
}

func (r *EndpointResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	ctx = pluginfwcontext.SetUserAgentInResourceContext(ctx, resourceName)

	var state Endpoint
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var deleteRequest aisearch.DeleteEndpointRequest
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

	err := client.AiSearch.DeleteEndpoint(ctx, deleteRequest)
	if !declarative.IsDeleteError(err) {
		err = nil
	}
	if err != nil && !apierr.IsMissing(err) {
		resp.Diagnostics.AddError("failed to delete ai_search_endpoint", err.Error())
		return
	}

}

var _ resource.ResourceWithImportState = &EndpointResource{}

func (r *EndpointResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	importID, workspaceID, identityDiags := tfschema.ResolveImportIdentity(ctx, req)
	resp.Diagnostics.Append(identityDiags...)
	if resp.Diagnostics.HasError() {
		return
	}
	parts := strings.Split(importID, ",")

	if len(parts) != 1 || parts[0] == "" {
		resp.Diagnostics.AddError(
			"Unexpected Import Identifier",
			fmt.Sprintf(
				"Expected import identifier with format: name. Got: %q",
				importID,
			),
		)
		return
	}

	name := parts[0]
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("name"), name)...)

	resp.Diagnostics.Append(tfschema.SetImportWorkspaceID(ctx, &resp.State, workspaceID)...)
}
