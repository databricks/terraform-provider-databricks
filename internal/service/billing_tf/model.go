// Code generated from OpenAPI specs by Databricks SDK Generator. DO NOT EDIT.
/*
These generated types are for terraform plugin framework to interact with the terraform state conveniently.

These types follow the same structure as the types in go-sdk.
The only difference is that the primitive types are no longer using the go-native types, but with tfsdk types.
Plus the json tags get converted into tfsdk tags.
We use go-native types for lists and maps intentionally for the ease for converting these types into the go-sdk types.
*/

package billing_tf

import (
	"context"
	"reflect"

	pluginfwcommon "github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/common"
	"github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/tfschema"

	"github.com/databricks/terraform-provider-databricks/internal/service/compute_tf" // .tmpl
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
)

type ActionConfiguration struct {
	// Databricks action configuration ID.
	ActionConfigurationId types.String `tfsdk:"action_configuration_id"`
	// The action to take when the alert enters a triggered state.
	// `EMAIL_NOTIFICATION` sends an email and `BLOCK_USAGE` blocks further
	// usage. `BLOCK_USAGE` is only supported on Unity AI Gateway budgets, with
	// `resource_type` set to `BUDGET_RESOURCE_TYPE_UNITY_AI_GATEWAY`.
	ActionType types.String `tfsdk:"action_type"`
	// Target of the action. For `EMAIL_NOTIFICATION`, the email address that
	// receives the alert, up to 256 characters. Must be omitted for
	// `BLOCK_USAGE`.
	Target types.String `tfsdk:"target"`
}

func (to *ActionConfiguration) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ActionConfiguration) {
}

func (to *ActionConfiguration) SyncFieldsDuringRead(ctx context.Context, from ActionConfiguration) {
}

func (m ActionConfiguration) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["action_configuration_id"] = attrs["action_configuration_id"].SetOptional()
	attrs["action_type"] = attrs["action_type"].SetOptional()
	attrs["target"] = attrs["target"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ActionConfiguration.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ActionConfiguration) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ActionConfiguration
// only implements ToObjectValue() and Type().
func (m ActionConfiguration) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"action_configuration_id": m.ActionConfigurationId,
			"action_type":             m.ActionType,
			"target":                  m.Target,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ActionConfiguration) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"action_configuration_id": types.StringType,
			"action_type":             types.StringType,
			"target":                  types.StringType,
		},
	}
}

type AlertConfiguration struct {
	// Configured actions for this alert. These define what happens when an
	// alert enters a triggered state. An alert can have up to 10 actions.
	ActionConfigurations types.List `tfsdk:"action_configurations"`
	// Databricks alert configuration ID.
	AlertConfigurationId types.String `tfsdk:"alert_configuration_id"`
	// Per-principal threshold overrides for this alert. Only applies to
	// per-user alerts (`scope_type` =
	// `ALERT_CONFIGURATION_SCOPE_TYPE_PER_USER`); ignored for shared alerts.
	PrincipalOverrides types.List `tfsdk:"principal_overrides"`
	// The threshold for the budget alert to determine if it is in a triggered
	// state. The number is evaluated based on `quantity_type`. A decimal number
	// passed as a string, from 0 to 1,000,000,000.
	QuantityThreshold types.String `tfsdk:"quantity_threshold"`
	// The unit `quantity_threshold` is measured in. `LIST_PRICE_DOLLARS_USD`
	// means US dollars, for budgets of any `pricing_basis`: the budget's
	// `pricing_basis` determines whether spend is calculated at list or
	// contract prices.
	QuantityType types.String `tfsdk:"quantity_type"`
	// How the alert threshold is evaluated. Determines whether spend is tracked
	// in aggregate or per individual user.
	ScopeType types.String `tfsdk:"scope_type"`
	// The time window of usage data for the budget.
	TimePeriod types.String `tfsdk:"time_period"`
	// The evaluation method to determine when this budget alert is in a
	// triggered state.
	TriggerType types.String `tfsdk:"trigger_type"`
}

func (to *AlertConfiguration) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from AlertConfiguration) {
	if !from.ActionConfigurations.IsNull() && !from.ActionConfigurations.IsUnknown() && to.ActionConfigurations.IsNull() && len(from.ActionConfigurations.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for ActionConfigurations, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.ActionConfigurations = from.ActionConfigurations
	}
	if !from.ActionConfigurations.IsNull() && !from.ActionConfigurations.IsUnknown() {
		if toActionConfigurations, ok := to.GetActionConfigurations(ctx); ok {
			if fromActionConfigurations, ok := from.GetActionConfigurations(ctx); ok {
				// Recursively sync the fields of each ActionConfigurations element by position.
				for i := range toActionConfigurations {
					if i < len(fromActionConfigurations) {
						toActionConfigurations[i].SyncFieldsDuringCreateOrUpdate(ctx, fromActionConfigurations[i])
					}
				}
				to.SetActionConfigurations(ctx, toActionConfigurations)
			}
		}
	}
	if !from.PrincipalOverrides.IsNull() && !from.PrincipalOverrides.IsUnknown() && to.PrincipalOverrides.IsNull() && len(from.PrincipalOverrides.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for PrincipalOverrides, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.PrincipalOverrides = from.PrincipalOverrides
	}
	if !from.PrincipalOverrides.IsNull() && !from.PrincipalOverrides.IsUnknown() {
		if toPrincipalOverrides, ok := to.GetPrincipalOverrides(ctx); ok {
			if fromPrincipalOverrides, ok := from.GetPrincipalOverrides(ctx); ok {
				// Recursively sync the fields of each PrincipalOverrides element by position.
				for i := range toPrincipalOverrides {
					if i < len(fromPrincipalOverrides) {
						toPrincipalOverrides[i].SyncFieldsDuringCreateOrUpdate(ctx, fromPrincipalOverrides[i])
					}
				}
				to.SetPrincipalOverrides(ctx, toPrincipalOverrides)
			}
		}
	}
}

func (to *AlertConfiguration) SyncFieldsDuringRead(ctx context.Context, from AlertConfiguration) {
	if !from.ActionConfigurations.IsNull() && !from.ActionConfigurations.IsUnknown() && to.ActionConfigurations.IsNull() && len(from.ActionConfigurations.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for ActionConfigurations, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.ActionConfigurations = from.ActionConfigurations
	}
	if !from.ActionConfigurations.IsNull() && !from.ActionConfigurations.IsUnknown() {
		if toActionConfigurations, ok := to.GetActionConfigurations(ctx); ok {
			if fromActionConfigurations, ok := from.GetActionConfigurations(ctx); ok {
				for i := range toActionConfigurations {
					if i < len(fromActionConfigurations) {
						toActionConfigurations[i].SyncFieldsDuringRead(ctx, fromActionConfigurations[i])
					}
				}
				to.SetActionConfigurations(ctx, toActionConfigurations)
			}
		}
	}
	if !from.PrincipalOverrides.IsNull() && !from.PrincipalOverrides.IsUnknown() && to.PrincipalOverrides.IsNull() && len(from.PrincipalOverrides.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for PrincipalOverrides, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.PrincipalOverrides = from.PrincipalOverrides
	}
	if !from.PrincipalOverrides.IsNull() && !from.PrincipalOverrides.IsUnknown() {
		if toPrincipalOverrides, ok := to.GetPrincipalOverrides(ctx); ok {
			if fromPrincipalOverrides, ok := from.GetPrincipalOverrides(ctx); ok {
				for i := range toPrincipalOverrides {
					if i < len(fromPrincipalOverrides) {
						toPrincipalOverrides[i].SyncFieldsDuringRead(ctx, fromPrincipalOverrides[i])
					}
				}
				to.SetPrincipalOverrides(ctx, toPrincipalOverrides)
			}
		}
	}
}

func (m AlertConfiguration) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["action_configurations"] = attrs["action_configurations"].SetOptional()
	attrs["alert_configuration_id"] = attrs["alert_configuration_id"].SetOptional()
	attrs["principal_overrides"] = attrs["principal_overrides"].SetOptional()
	attrs["quantity_threshold"] = attrs["quantity_threshold"].SetOptional()
	attrs["quantity_type"] = attrs["quantity_type"].SetOptional()
	attrs["scope_type"] = attrs["scope_type"].SetOptional()
	attrs["time_period"] = attrs["time_period"].SetOptional()
	attrs["trigger_type"] = attrs["trigger_type"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in AlertConfiguration.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m AlertConfiguration) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"action_configurations": reflect.TypeFor[ActionConfiguration](),
		"principal_overrides":   reflect.TypeFor[PrincipalOverride](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, AlertConfiguration
// only implements ToObjectValue() and Type().
func (m AlertConfiguration) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"action_configurations":  m.ActionConfigurations,
			"alert_configuration_id": m.AlertConfigurationId,
			"principal_overrides":    m.PrincipalOverrides,
			"quantity_threshold":     m.QuantityThreshold,
			"quantity_type":          m.QuantityType,
			"scope_type":             m.ScopeType,
			"time_period":            m.TimePeriod,
			"trigger_type":           m.TriggerType,
		})
}

// Type implements basetypes.ObjectValuable.
func (m AlertConfiguration) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"action_configurations": basetypes.ListType{
				ElemType: ActionConfiguration{}.Type(ctx),
			},
			"alert_configuration_id": types.StringType,
			"principal_overrides": basetypes.ListType{
				ElemType: PrincipalOverride{}.Type(ctx),
			},
			"quantity_threshold": types.StringType,
			"quantity_type":      types.StringType,
			"scope_type":         types.StringType,
			"time_period":        types.StringType,
			"trigger_type":       types.StringType,
		},
	}
}

// GetActionConfigurations returns the value of the ActionConfigurations field in AlertConfiguration as
// a slice of ActionConfiguration values.
// If the field is unknown or null, the boolean return value is false.
func (m *AlertConfiguration) GetActionConfigurations(ctx context.Context) ([]ActionConfiguration, bool) {
	if m.ActionConfigurations.IsNull() || m.ActionConfigurations.IsUnknown() {
		return nil, false
	}
	var v []ActionConfiguration
	d := m.ActionConfigurations.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetActionConfigurations sets the value of the ActionConfigurations field in AlertConfiguration.
func (m *AlertConfiguration) SetActionConfigurations(ctx context.Context, v []ActionConfiguration) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["action_configurations"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.ActionConfigurations = types.ListValueMust(t, vs)
}

// GetPrincipalOverrides returns the value of the PrincipalOverrides field in AlertConfiguration as
// a slice of PrincipalOverride values.
// If the field is unknown or null, the boolean return value is false.
func (m *AlertConfiguration) GetPrincipalOverrides(ctx context.Context) ([]PrincipalOverride, bool) {
	if m.PrincipalOverrides.IsNull() || m.PrincipalOverrides.IsUnknown() {
		return nil, false
	}
	var v []PrincipalOverride
	d := m.PrincipalOverrides.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetPrincipalOverrides sets the value of the PrincipalOverrides field in AlertConfiguration.
func (m *AlertConfiguration) SetPrincipalOverrides(ctx context.Context, v []PrincipalOverride) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["principal_overrides"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.PrincipalOverrides = types.ListValueMust(t, vs)
}

// The calling user's spend against a single blocking threshold. Values may be
// omitted if live spend or threshold data is temporarily unavailable.
type AlertSpendStatus struct {
	// Percentage of the threshold consumed, as a decimal string rounded down to
	// one decimal place (for example, "68.4" means 68.4%). May exceed 100 when
	// spend is over the threshold. Returns "0.0" if there's no spend, except
	// that a $0 threshold always returns "100.0". For shared thresholds, this
	// is the only value returned; the absolute `spend` and `threshold` dollar
	// amounts are withheld.
	PercentConsumed types.String `tfsdk:"percent_consumed"`
	// Whether the threshold is evaluated per individual user
	// (`ALERT_CONFIGURATION_SCOPE_TYPE_PER_USER`) or on the shared spend across
	// all users (`ALERT_CONFIGURATION_SCOPE_TYPE_SHARED`).
	ScopeType types.String `tfsdk:"scope_type"`
	// The calling user's live spend against this threshold, in USD at list
	// price. Returns "0" if the caller has no usage. Omitted for shared
	// thresholds, where only `percent_consumed` is returned.
	Spend types.String `tfsdk:"spend"`
	// The calling user's effective threshold, in USD at list price. The
	// effective threshold is the actual threshold amount that applies to the
	// user, after adjusting for any user or group overrides. Omitted for shared
	// thresholds, where only `percent_consumed` is returned.
	Threshold types.String `tfsdk:"threshold"`
	// The time window the threshold applies to, for example `MONTH`.
	TimePeriod types.String `tfsdk:"time_period"`
}

func (to *AlertSpendStatus) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from AlertSpendStatus) {
}

func (to *AlertSpendStatus) SyncFieldsDuringRead(ctx context.Context, from AlertSpendStatus) {
}

func (m AlertSpendStatus) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["percent_consumed"] = attrs["percent_consumed"].SetOptional()
	attrs["scope_type"] = attrs["scope_type"].SetOptional()
	attrs["spend"] = attrs["spend"].SetOptional()
	attrs["threshold"] = attrs["threshold"].SetOptional()
	attrs["time_period"] = attrs["time_period"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in AlertSpendStatus.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m AlertSpendStatus) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, AlertSpendStatus
// only implements ToObjectValue() and Type().
func (m AlertSpendStatus) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"percent_consumed": m.PercentConsumed,
			"scope_type":       m.ScopeType,
			"spend":            m.Spend,
			"threshold":        m.Threshold,
			"time_period":      m.TimePeriod,
		})
}

// Type implements basetypes.ObjectValuable.
func (m AlertSpendStatus) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"percent_consumed": types.StringType,
			"scope_type":       types.StringType,
			"spend":            types.StringType,
			"threshold":        types.StringType,
			"time_period":      types.StringType,
		},
	}
}

// A budget tracks the spend of your account, or of the workspaces and custom
// tags selected by its filter, against one or more alert thresholds. Spend is
// measured in US dollars at list price. For an overview, see
// https://docs.databricks.com/en/admin/account-settings/budgets.html.
type BudgetConfiguration struct {
	// Databricks account ID.
	AccountId types.String `tfsdk:"account_id"`
	// Alerts to configure when this budget is in a triggered state. Budgets
	// must have at least one alert configuration. A budget can have up to four
	// shared alerts per time period, each with a unique `quantity_threshold`.
	// Budgets with `resource_type` set to
	// `BUDGET_RESOURCE_TYPE_UNITY_AI_GATEWAY` can also use per-user alerts,
	// with optional `principal_overrides`. These budgets can have at most one
	// per-user alert per time period, and can use shared alerts, a per-user
	// alert, or both. The `BLOCK_USAGE` action is only supported on budgets
	// with `resource_type` set to `BUDGET_RESOURCE_TYPE_UNITY_AI_GATEWAY`. At
	// most one shared alert per time period can have a `BLOCK_USAGE` action,
	// and it must be the shared alert with the highest threshold in that
	// period.
	AlertConfigurations types.List `tfsdk:"alert_configurations"`
	// Databricks budget configuration ID.
	BudgetConfigurationId types.String `tfsdk:"budget_configuration_id"`
	// Creation time of this budget configuration, in milliseconds since the
	// Unix epoch.
	CreateTime types.Int64 `tfsdk:"create_time"`
	// Human-readable name of budget configuration. Max Length: 128
	DisplayName types.String `tfsdk:"display_name"`
	// Configured filters for this budget. These are applied to your account's
	// usage to limit the scope of what is considered for this budget. Leave
	// empty to include all usage for this account. All provided filters must be
	// matched for usage to be included. The filter cannot be changed after the
	// budget is created. To change it, delete the budget and create a new one.
	Filter types.Object `tfsdk:"filter"`
	// Whether this budget tracks external pass-through spend (third-party costs
	// billed through a Databricks product) in addition to internal Databricks
	// spend. Only applicable to Unity Gateway budgets, i.e. when
	// `resource_type` is `BUDGET_RESOURCE_TYPE_UNITY_AI_GATEWAY`. This field is
	// immutable after create.
	IncludeExternalSpend types.Bool `tfsdk:"include_external_spend"`
	// The resource scope for this budget. Determines whether the budget tracks
	// all resources or a specific resource.
	ResourceType types.String `tfsdk:"resource_type"`
	// Time of the most recent update to this budget configuration, in
	// milliseconds since the Unix epoch.
	UpdateTime types.Int64 `tfsdk:"update_time"`
}

func (to *BudgetConfiguration) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from BudgetConfiguration) {
	if !from.AlertConfigurations.IsNull() && !from.AlertConfigurations.IsUnknown() && to.AlertConfigurations.IsNull() && len(from.AlertConfigurations.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for AlertConfigurations, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.AlertConfigurations = from.AlertConfigurations
	}
	if !from.AlertConfigurations.IsNull() && !from.AlertConfigurations.IsUnknown() {
		if toAlertConfigurations, ok := to.GetAlertConfigurations(ctx); ok {
			if fromAlertConfigurations, ok := from.GetAlertConfigurations(ctx); ok {
				// Recursively sync the fields of each AlertConfigurations element by position.
				for i := range toAlertConfigurations {
					if i < len(fromAlertConfigurations) {
						toAlertConfigurations[i].SyncFieldsDuringCreateOrUpdate(ctx, fromAlertConfigurations[i])
					}
				}
				to.SetAlertConfigurations(ctx, toAlertConfigurations)
			}
		}
	}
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

func (to *BudgetConfiguration) SyncFieldsDuringRead(ctx context.Context, from BudgetConfiguration) {
	if !from.AlertConfigurations.IsNull() && !from.AlertConfigurations.IsUnknown() && to.AlertConfigurations.IsNull() && len(from.AlertConfigurations.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for AlertConfigurations, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.AlertConfigurations = from.AlertConfigurations
	}
	if !from.AlertConfigurations.IsNull() && !from.AlertConfigurations.IsUnknown() {
		if toAlertConfigurations, ok := to.GetAlertConfigurations(ctx); ok {
			if fromAlertConfigurations, ok := from.GetAlertConfigurations(ctx); ok {
				for i := range toAlertConfigurations {
					if i < len(fromAlertConfigurations) {
						toAlertConfigurations[i].SyncFieldsDuringRead(ctx, fromAlertConfigurations[i])
					}
				}
				to.SetAlertConfigurations(ctx, toAlertConfigurations)
			}
		}
	}
	if !from.Filter.IsNull() && !from.Filter.IsUnknown() {
		if toFilter, ok := to.GetFilter(ctx); ok {
			if fromFilter, ok := from.GetFilter(ctx); ok {
				toFilter.SyncFieldsDuringRead(ctx, fromFilter)
				to.SetFilter(ctx, toFilter)
			}
		}
	}
}

func (m BudgetConfiguration) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["account_id"] = attrs["account_id"].SetOptional()
	attrs["alert_configurations"] = attrs["alert_configurations"].SetOptional()
	attrs["budget_configuration_id"] = attrs["budget_configuration_id"].SetOptional()
	attrs["create_time"] = attrs["create_time"].SetOptional()
	attrs["display_name"] = attrs["display_name"].SetOptional()
	attrs["filter"] = attrs["filter"].SetOptional()
	attrs["include_external_spend"] = attrs["include_external_spend"].SetOptional()
	attrs["resource_type"] = attrs["resource_type"].SetOptional()
	attrs["update_time"] = attrs["update_time"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in BudgetConfiguration.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m BudgetConfiguration) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"alert_configurations": reflect.TypeFor[AlertConfiguration](),
		"filter":               reflect.TypeFor[BudgetConfigurationFilter](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, BudgetConfiguration
// only implements ToObjectValue() and Type().
func (m BudgetConfiguration) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"account_id":              m.AccountId,
			"alert_configurations":    m.AlertConfigurations,
			"budget_configuration_id": m.BudgetConfigurationId,
			"create_time":             m.CreateTime,
			"display_name":            m.DisplayName,
			"filter":                  m.Filter,
			"include_external_spend":  m.IncludeExternalSpend,
			"resource_type":           m.ResourceType,
			"update_time":             m.UpdateTime,
		})
}

// Type implements basetypes.ObjectValuable.
func (m BudgetConfiguration) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"account_id": types.StringType,
			"alert_configurations": basetypes.ListType{
				ElemType: AlertConfiguration{}.Type(ctx),
			},
			"budget_configuration_id": types.StringType,
			"create_time":             types.Int64Type,
			"display_name":            types.StringType,
			"filter":                  BudgetConfigurationFilter{}.Type(ctx),
			"include_external_spend":  types.BoolType,
			"resource_type":           types.StringType,
			"update_time":             types.Int64Type,
		},
	}
}

// GetAlertConfigurations returns the value of the AlertConfigurations field in BudgetConfiguration as
// a slice of AlertConfiguration values.
// If the field is unknown or null, the boolean return value is false.
func (m *BudgetConfiguration) GetAlertConfigurations(ctx context.Context) ([]AlertConfiguration, bool) {
	if m.AlertConfigurations.IsNull() || m.AlertConfigurations.IsUnknown() {
		return nil, false
	}
	var v []AlertConfiguration
	d := m.AlertConfigurations.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetAlertConfigurations sets the value of the AlertConfigurations field in BudgetConfiguration.
func (m *BudgetConfiguration) SetAlertConfigurations(ctx context.Context, v []AlertConfiguration) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["alert_configurations"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.AlertConfigurations = types.ListValueMust(t, vs)
}

// GetFilter returns the value of the Filter field in BudgetConfiguration as
// a BudgetConfigurationFilter value.
// If the field is unknown or null, the boolean return value is false.
func (m *BudgetConfiguration) GetFilter(ctx context.Context) (BudgetConfigurationFilter, bool) {
	var e BudgetConfigurationFilter
	if m.Filter.IsNull() || m.Filter.IsUnknown() {
		return e, false
	}
	var v BudgetConfigurationFilter
	d := m.Filter.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetFilter sets the value of the Filter field in BudgetConfiguration.
func (m *BudgetConfiguration) SetFilter(ctx context.Context, v BudgetConfigurationFilter) {
	vs := v.ToObjectValue(ctx)
	m.Filter = vs
}

type BudgetConfigurationFilter struct {
	// A list of tag keys and values that will limit the budget to usage that
	// includes those specific custom tags. Tags are case-sensitive and should
	// be entered exactly as they appear in your usage data.
	Tags types.List `tfsdk:"tags"`
	// If provided, usage must match with the provided Databricks workspace IDs.
	WorkspaceId types.Object `tfsdk:"workspace_id"`
}

func (to *BudgetConfigurationFilter) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from BudgetConfigurationFilter) {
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
	if !from.WorkspaceId.IsNull() && !from.WorkspaceId.IsUnknown() {
		if toWorkspaceId, ok := to.GetWorkspaceId(ctx); ok {
			if fromWorkspaceId, ok := from.GetWorkspaceId(ctx); ok {
				// Recursively sync the fields of WorkspaceId
				toWorkspaceId.SyncFieldsDuringCreateOrUpdate(ctx, fromWorkspaceId)
				to.SetWorkspaceId(ctx, toWorkspaceId)
			}
		}
	}
}

func (to *BudgetConfigurationFilter) SyncFieldsDuringRead(ctx context.Context, from BudgetConfigurationFilter) {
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
	if !from.WorkspaceId.IsNull() && !from.WorkspaceId.IsUnknown() {
		if toWorkspaceId, ok := to.GetWorkspaceId(ctx); ok {
			if fromWorkspaceId, ok := from.GetWorkspaceId(ctx); ok {
				toWorkspaceId.SyncFieldsDuringRead(ctx, fromWorkspaceId)
				to.SetWorkspaceId(ctx, toWorkspaceId)
			}
		}
	}
}

func (m BudgetConfigurationFilter) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["tags"] = attrs["tags"].SetOptional()
	attrs["workspace_id"] = attrs["workspace_id"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in BudgetConfigurationFilter.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m BudgetConfigurationFilter) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"tags":         reflect.TypeFor[BudgetConfigurationFilterTagClause](),
		"workspace_id": reflect.TypeFor[BudgetConfigurationFilterWorkspaceIdClause](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, BudgetConfigurationFilter
// only implements ToObjectValue() and Type().
func (m BudgetConfigurationFilter) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"tags":         m.Tags,
			"workspace_id": m.WorkspaceId,
		})
}

// Type implements basetypes.ObjectValuable.
func (m BudgetConfigurationFilter) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"tags": basetypes.ListType{
				ElemType: BudgetConfigurationFilterTagClause{}.Type(ctx),
			},
			"workspace_id": BudgetConfigurationFilterWorkspaceIdClause{}.Type(ctx),
		},
	}
}

// GetTags returns the value of the Tags field in BudgetConfigurationFilter as
// a slice of BudgetConfigurationFilterTagClause values.
// If the field is unknown or null, the boolean return value is false.
func (m *BudgetConfigurationFilter) GetTags(ctx context.Context) ([]BudgetConfigurationFilterTagClause, bool) {
	if m.Tags.IsNull() || m.Tags.IsUnknown() {
		return nil, false
	}
	var v []BudgetConfigurationFilterTagClause
	d := m.Tags.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetTags sets the value of the Tags field in BudgetConfigurationFilter.
func (m *BudgetConfigurationFilter) SetTags(ctx context.Context, v []BudgetConfigurationFilterTagClause) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["tags"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Tags = types.ListValueMust(t, vs)
}

// GetWorkspaceId returns the value of the WorkspaceId field in BudgetConfigurationFilter as
// a BudgetConfigurationFilterWorkspaceIdClause value.
// If the field is unknown or null, the boolean return value is false.
func (m *BudgetConfigurationFilter) GetWorkspaceId(ctx context.Context) (BudgetConfigurationFilterWorkspaceIdClause, bool) {
	var e BudgetConfigurationFilterWorkspaceIdClause
	if m.WorkspaceId.IsNull() || m.WorkspaceId.IsUnknown() {
		return e, false
	}
	var v BudgetConfigurationFilterWorkspaceIdClause
	d := m.WorkspaceId.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetWorkspaceId sets the value of the WorkspaceId field in BudgetConfigurationFilter.
func (m *BudgetConfigurationFilter) SetWorkspaceId(ctx context.Context, v BudgetConfigurationFilterWorkspaceIdClause) {
	vs := v.ToObjectValue(ctx)
	m.WorkspaceId = vs
}

type BudgetConfigurationFilterClause struct {
	// How usage is compared with `values`. `IN` matches usage whose value is
	// one of `values`.
	Operator types.String `tfsdk:"operator"`
	// Values to match. A clause can list up to 30 values.
	Values types.List `tfsdk:"values"`
}

func (to *BudgetConfigurationFilterClause) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from BudgetConfigurationFilterClause) {
	if !from.Values.IsNull() && !from.Values.IsUnknown() && to.Values.IsNull() && len(from.Values.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Values, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Values = from.Values
	}
}

func (to *BudgetConfigurationFilterClause) SyncFieldsDuringRead(ctx context.Context, from BudgetConfigurationFilterClause) {
	if !from.Values.IsNull() && !from.Values.IsUnknown() && to.Values.IsNull() && len(from.Values.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Values, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Values = from.Values
	}
}

func (m BudgetConfigurationFilterClause) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["operator"] = attrs["operator"].SetOptional()
	attrs["values"] = attrs["values"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in BudgetConfigurationFilterClause.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m BudgetConfigurationFilterClause) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"values": reflect.TypeFor[types.String](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, BudgetConfigurationFilterClause
// only implements ToObjectValue() and Type().
func (m BudgetConfigurationFilterClause) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"operator": m.Operator,
			"values":   m.Values,
		})
}

// Type implements basetypes.ObjectValuable.
func (m BudgetConfigurationFilterClause) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"operator": types.StringType,
			"values": basetypes.ListType{
				ElemType: types.StringType,
			},
		},
	}
}

// GetValues returns the value of the Values field in BudgetConfigurationFilterClause as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *BudgetConfigurationFilterClause) GetValues(ctx context.Context) ([]types.String, bool) {
	if m.Values.IsNull() || m.Values.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.Values.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetValues sets the value of the Values field in BudgetConfigurationFilterClause.
func (m *BudgetConfigurationFilterClause) SetValues(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["values"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Values = types.ListValueMust(t, vs)
}

type BudgetConfigurationFilterTagClause struct {
	// The custom tag key to match, exactly as it appears in your usage data. A
	// key can appear in at most one clause per operator.
	Key types.String `tfsdk:"key"`
	// The tag values to match for `key`. Usage is included when its value for
	// `key` is one of the listed values.
	Value types.Object `tfsdk:"value"`
}

func (to *BudgetConfigurationFilterTagClause) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from BudgetConfigurationFilterTagClause) {
	if !from.Value.IsNull() && !from.Value.IsUnknown() {
		if toValue, ok := to.GetValue(ctx); ok {
			if fromValue, ok := from.GetValue(ctx); ok {
				// Recursively sync the fields of Value
				toValue.SyncFieldsDuringCreateOrUpdate(ctx, fromValue)
				to.SetValue(ctx, toValue)
			}
		}
	}
}

func (to *BudgetConfigurationFilterTagClause) SyncFieldsDuringRead(ctx context.Context, from BudgetConfigurationFilterTagClause) {
	if !from.Value.IsNull() && !from.Value.IsUnknown() {
		if toValue, ok := to.GetValue(ctx); ok {
			if fromValue, ok := from.GetValue(ctx); ok {
				toValue.SyncFieldsDuringRead(ctx, fromValue)
				to.SetValue(ctx, toValue)
			}
		}
	}
}

func (m BudgetConfigurationFilterTagClause) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["key"] = attrs["key"].SetOptional()
	attrs["value"] = attrs["value"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in BudgetConfigurationFilterTagClause.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m BudgetConfigurationFilterTagClause) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"value": reflect.TypeFor[BudgetConfigurationFilterClause](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, BudgetConfigurationFilterTagClause
// only implements ToObjectValue() and Type().
func (m BudgetConfigurationFilterTagClause) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"key":   m.Key,
			"value": m.Value,
		})
}

// Type implements basetypes.ObjectValuable.
func (m BudgetConfigurationFilterTagClause) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"key":   types.StringType,
			"value": BudgetConfigurationFilterClause{}.Type(ctx),
		},
	}
}

// GetValue returns the value of the Value field in BudgetConfigurationFilterTagClause as
// a BudgetConfigurationFilterClause value.
// If the field is unknown or null, the boolean return value is false.
func (m *BudgetConfigurationFilterTagClause) GetValue(ctx context.Context) (BudgetConfigurationFilterClause, bool) {
	var e BudgetConfigurationFilterClause
	if m.Value.IsNull() || m.Value.IsUnknown() {
		return e, false
	}
	var v BudgetConfigurationFilterClause
	d := m.Value.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetValue sets the value of the Value field in BudgetConfigurationFilterTagClause.
func (m *BudgetConfigurationFilterTagClause) SetValue(ctx context.Context, v BudgetConfigurationFilterClause) {
	vs := v.ToObjectValue(ctx)
	m.Value = vs
}

type BudgetConfigurationFilterWorkspaceIdClause struct {
	// How usage is compared with `values`. `IN` matches usage from any of the
	// listed workspaces.
	Operator types.String `tfsdk:"operator"`
	// IDs of the workspaces whose usage is included. A clause can list up to 30
	// workspaces, all of which must belong to this account.
	Values types.List `tfsdk:"values"`
}

func (to *BudgetConfigurationFilterWorkspaceIdClause) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from BudgetConfigurationFilterWorkspaceIdClause) {
	if !from.Values.IsNull() && !from.Values.IsUnknown() && to.Values.IsNull() && len(from.Values.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Values, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Values = from.Values
	}
}

func (to *BudgetConfigurationFilterWorkspaceIdClause) SyncFieldsDuringRead(ctx context.Context, from BudgetConfigurationFilterWorkspaceIdClause) {
	if !from.Values.IsNull() && !from.Values.IsUnknown() && to.Values.IsNull() && len(from.Values.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Values, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Values = from.Values
	}
}

func (m BudgetConfigurationFilterWorkspaceIdClause) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["operator"] = attrs["operator"].SetOptional()
	attrs["values"] = attrs["values"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in BudgetConfigurationFilterWorkspaceIdClause.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m BudgetConfigurationFilterWorkspaceIdClause) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"values": reflect.TypeFor[types.Int64](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, BudgetConfigurationFilterWorkspaceIdClause
// only implements ToObjectValue() and Type().
func (m BudgetConfigurationFilterWorkspaceIdClause) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"operator": m.Operator,
			"values":   m.Values,
		})
}

// Type implements basetypes.ObjectValuable.
func (m BudgetConfigurationFilterWorkspaceIdClause) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"operator": types.StringType,
			"values": basetypes.ListType{
				ElemType: types.Int64Type,
			},
		},
	}
}

// GetValues returns the value of the Values field in BudgetConfigurationFilterWorkspaceIdClause as
// a slice of types.Int64 values.
// If the field is unknown or null, the boolean return value is false.
func (m *BudgetConfigurationFilterWorkspaceIdClause) GetValues(ctx context.Context) ([]types.Int64, bool) {
	if m.Values.IsNull() || m.Values.IsUnknown() {
		return nil, false
	}
	var v []types.Int64
	d := m.Values.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetValues sets the value of the Values field in BudgetConfigurationFilterWorkspaceIdClause.
func (m *BudgetConfigurationFilterWorkspaceIdClause) SetValues(ctx context.Context, v []types.Int64) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["values"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Values = types.ListValueMust(t, vs)
}

// A serverless usage policy is a set of tags that are applied to the serverless
// usage of the workloads that use the policy. Each usage record in the billable
// usage system table carries the policy ID and these tags, so that serverless
// usage can be attributed to the policy.
type BudgetPolicy struct {
	// List of workspaces that this budget policy will be exclusively bound to.
	// An empty binding implies that this budget policy is open to any workspace
	// in the account.
	BindingWorkspaceIds types.List `tfsdk:"binding_workspace_ids"`
	// A list of tags defined by the customer. At most 20 entries are allowed
	// per policy.
	CustomTags types.List `tfsdk:"custom_tags"`
	// The Id of the policy. This field is generated by Databricks and globally
	// unique.
	PolicyId types.String `tfsdk:"policy_id"`
	// The name of the policy. - Must be unique among active policies. - Can
	// contain only characters from the ISO 8859-1 (latin1) set. - Can't start
	// with reserved keywords such as `databricks:default-policy`.
	PolicyName types.String `tfsdk:"policy_name"`
}

func (to *BudgetPolicy) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from BudgetPolicy) {
	if !from.BindingWorkspaceIds.IsNull() && !from.BindingWorkspaceIds.IsUnknown() && to.BindingWorkspaceIds.IsNull() && len(from.BindingWorkspaceIds.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for BindingWorkspaceIds, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.BindingWorkspaceIds = from.BindingWorkspaceIds
	}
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
}

func (to *BudgetPolicy) SyncFieldsDuringRead(ctx context.Context, from BudgetPolicy) {
	if !from.BindingWorkspaceIds.IsNull() && !from.BindingWorkspaceIds.IsUnknown() && to.BindingWorkspaceIds.IsNull() && len(from.BindingWorkspaceIds.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for BindingWorkspaceIds, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.BindingWorkspaceIds = from.BindingWorkspaceIds
	}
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
}

func (m BudgetPolicy) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["binding_workspace_ids"] = attrs["binding_workspace_ids"].SetOptional()
	attrs["custom_tags"] = attrs["custom_tags"].SetOptional()
	attrs["policy_id"] = attrs["policy_id"].SetComputed()
	attrs["policy_name"] = attrs["policy_name"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in BudgetPolicy.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m BudgetPolicy) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"binding_workspace_ids": reflect.TypeFor[types.Int64](),
		"custom_tags":           reflect.TypeFor[compute_tf.CustomPolicyTag](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, BudgetPolicy
// only implements ToObjectValue() and Type().
func (m BudgetPolicy) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"binding_workspace_ids": m.BindingWorkspaceIds,
			"custom_tags":           m.CustomTags,
			"policy_id":             m.PolicyId,
			"policy_name":           m.PolicyName,
		})
}

// Type implements basetypes.ObjectValuable.
func (m BudgetPolicy) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"binding_workspace_ids": basetypes.ListType{
				ElemType: types.Int64Type,
			},
			"custom_tags": basetypes.ListType{
				ElemType: compute_tf.CustomPolicyTag{}.Type(ctx),
			},
			"policy_id":   types.StringType,
			"policy_name": types.StringType,
		},
	}
}

// GetBindingWorkspaceIds returns the value of the BindingWorkspaceIds field in BudgetPolicy as
// a slice of types.Int64 values.
// If the field is unknown or null, the boolean return value is false.
func (m *BudgetPolicy) GetBindingWorkspaceIds(ctx context.Context) ([]types.Int64, bool) {
	if m.BindingWorkspaceIds.IsNull() || m.BindingWorkspaceIds.IsUnknown() {
		return nil, false
	}
	var v []types.Int64
	d := m.BindingWorkspaceIds.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetBindingWorkspaceIds sets the value of the BindingWorkspaceIds field in BudgetPolicy.
func (m *BudgetPolicy) SetBindingWorkspaceIds(ctx context.Context, v []types.Int64) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["binding_workspace_ids"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.BindingWorkspaceIds = types.ListValueMust(t, vs)
}

// GetCustomTags returns the value of the CustomTags field in BudgetPolicy as
// a slice of compute_tf.CustomPolicyTag values.
// If the field is unknown or null, the boolean return value is false.
func (m *BudgetPolicy) GetCustomTags(ctx context.Context) ([]compute_tf.CustomPolicyTag, bool) {
	if m.CustomTags.IsNull() || m.CustomTags.IsUnknown() {
		return nil, false
	}
	var v []compute_tf.CustomPolicyTag
	d := m.CustomTags.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetCustomTags sets the value of the CustomTags field in BudgetPolicy.
func (m *BudgetPolicy) SetCustomTags(ctx context.Context, v []compute_tf.CustomPolicyTag) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["custom_tags"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.CustomTags = types.ListValueMust(t, vs)
}

// The calling user's live spend against the blocking thresholds of a single
// budget.
type BudgetSpendStatus struct {
	// The calling user's spend against each blocking threshold on this budget,
	// one entry per scope type and time period. A blocking threshold is a
	// threshold that, once reached, blocks further requests through Unity
	// Gateway.
	AlertSpendStatuses types.List `tfsdk:"alert_spend_statuses"`
	// The resource name of this budget spend status, of the form
	// `accounts/{account_id}/budget-spend-statuses/{budget_id}`.
	Name types.String `tfsdk:"name"`
}

func (to *BudgetSpendStatus) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from BudgetSpendStatus) {
	if !from.AlertSpendStatuses.IsNull() && !from.AlertSpendStatuses.IsUnknown() && to.AlertSpendStatuses.IsNull() && len(from.AlertSpendStatuses.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for AlertSpendStatuses, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.AlertSpendStatuses = from.AlertSpendStatuses
	}
	if !from.AlertSpendStatuses.IsNull() && !from.AlertSpendStatuses.IsUnknown() {
		if toAlertSpendStatuses, ok := to.GetAlertSpendStatuses(ctx); ok {
			if fromAlertSpendStatuses, ok := from.GetAlertSpendStatuses(ctx); ok {
				// Recursively sync the fields of each AlertSpendStatuses element by position.
				for i := range toAlertSpendStatuses {
					if i < len(fromAlertSpendStatuses) {
						toAlertSpendStatuses[i].SyncFieldsDuringCreateOrUpdate(ctx, fromAlertSpendStatuses[i])
					}
				}
				to.SetAlertSpendStatuses(ctx, toAlertSpendStatuses)
			}
		}
	}
}

func (to *BudgetSpendStatus) SyncFieldsDuringRead(ctx context.Context, from BudgetSpendStatus) {
	if !from.AlertSpendStatuses.IsNull() && !from.AlertSpendStatuses.IsUnknown() && to.AlertSpendStatuses.IsNull() && len(from.AlertSpendStatuses.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for AlertSpendStatuses, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.AlertSpendStatuses = from.AlertSpendStatuses
	}
	if !from.AlertSpendStatuses.IsNull() && !from.AlertSpendStatuses.IsUnknown() {
		if toAlertSpendStatuses, ok := to.GetAlertSpendStatuses(ctx); ok {
			if fromAlertSpendStatuses, ok := from.GetAlertSpendStatuses(ctx); ok {
				for i := range toAlertSpendStatuses {
					if i < len(fromAlertSpendStatuses) {
						toAlertSpendStatuses[i].SyncFieldsDuringRead(ctx, fromAlertSpendStatuses[i])
					}
				}
				to.SetAlertSpendStatuses(ctx, toAlertSpendStatuses)
			}
		}
	}
}

func (m BudgetSpendStatus) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["alert_spend_statuses"] = attrs["alert_spend_statuses"].SetOptional()
	attrs["name"] = attrs["name"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in BudgetSpendStatus.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m BudgetSpendStatus) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"alert_spend_statuses": reflect.TypeFor[AlertSpendStatus](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, BudgetSpendStatus
// only implements ToObjectValue() and Type().
func (m BudgetSpendStatus) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"alert_spend_statuses": m.AlertSpendStatuses,
			"name":                 m.Name,
		})
}

// Type implements basetypes.ObjectValuable.
func (m BudgetSpendStatus) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"alert_spend_statuses": basetypes.ListType{
				ElemType: AlertSpendStatus{}.Type(ctx),
			},
			"name": types.StringType,
		},
	}
}

// GetAlertSpendStatuses returns the value of the AlertSpendStatuses field in BudgetSpendStatus as
// a slice of AlertSpendStatus values.
// If the field is unknown or null, the boolean return value is false.
func (m *BudgetSpendStatus) GetAlertSpendStatuses(ctx context.Context) ([]AlertSpendStatus, bool) {
	if m.AlertSpendStatuses.IsNull() || m.AlertSpendStatuses.IsUnknown() {
		return nil, false
	}
	var v []AlertSpendStatus
	d := m.AlertSpendStatuses.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetAlertSpendStatuses sets the value of the AlertSpendStatuses field in BudgetSpendStatus.
func (m *BudgetSpendStatus) SetAlertSpendStatuses(ctx context.Context, v []AlertSpendStatus) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["alert_spend_statuses"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.AlertSpendStatuses = types.ListValueMust(t, vs)
}

type CreateBillingUsageDashboardRequest struct {
	// Workspace level usage dashboard shows usage data for the specified
	// workspace ID. Global level usage dashboard shows usage data for all
	// workspaces in the account. The request fails if the type is not set.
	DashboardType types.String `tfsdk:"dashboard_type"`
	// The major version of the usage dashboard template to import. Version 2
	// adds cost forecasting and object-level cost drill-down.
	MajorVersion types.String `tfsdk:"major_version"`
	// The ID of the workspace to import the usage dashboard into. The workspace
	// must be running, belong to the account, and not be a disaster recovery
	// secondary.
	WorkspaceId types.Int64 `tfsdk:"workspace_id"`
}

func (to *CreateBillingUsageDashboardRequest) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from CreateBillingUsageDashboardRequest) {
}

func (to *CreateBillingUsageDashboardRequest) SyncFieldsDuringRead(ctx context.Context, from CreateBillingUsageDashboardRequest) {
}

func (m CreateBillingUsageDashboardRequest) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["dashboard_type"] = attrs["dashboard_type"].SetOptional()
	attrs["major_version"] = attrs["major_version"].SetOptional()
	attrs["workspace_id"] = attrs["workspace_id"].SetOptional()
	attrs["account_id"] = attrs["account_id"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in CreateBillingUsageDashboardRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m CreateBillingUsageDashboardRequest) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, CreateBillingUsageDashboardRequest
// only implements ToObjectValue() and Type().
func (m CreateBillingUsageDashboardRequest) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"dashboard_type": m.DashboardType,
			"major_version":  m.MajorVersion,
			"workspace_id":   m.WorkspaceId,
		})
}

// Type implements basetypes.ObjectValuable.
func (m CreateBillingUsageDashboardRequest) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"dashboard_type": types.StringType,
			"major_version":  types.StringType,
			"workspace_id":   types.Int64Type,
		},
	}
}

type CreateBillingUsageDashboardResponse struct {
	// The ID of the AI/BI dashboard that was created.
	DashboardId types.String `tfsdk:"dashboard_id"`
}

func (to *CreateBillingUsageDashboardResponse) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from CreateBillingUsageDashboardResponse) {
}

func (to *CreateBillingUsageDashboardResponse) SyncFieldsDuringRead(ctx context.Context, from CreateBillingUsageDashboardResponse) {
}

func (m CreateBillingUsageDashboardResponse) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["dashboard_id"] = attrs["dashboard_id"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in CreateBillingUsageDashboardResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m CreateBillingUsageDashboardResponse) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, CreateBillingUsageDashboardResponse
// only implements ToObjectValue() and Type().
func (m CreateBillingUsageDashboardResponse) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"dashboard_id": m.DashboardId,
		})
}

// Type implements basetypes.ObjectValuable.
func (m CreateBillingUsageDashboardResponse) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"dashboard_id": types.StringType,
		},
	}
}

// A budget tracks the spend of your account, or of the workspaces and custom
// tags selected by its filter, against one or more alert thresholds. Spend is
// measured in US dollars at list price. For an overview, see
// https://docs.databricks.com/en/admin/account-settings/budgets.html.
type CreateBudgetConfigurationBudget struct {
	// Databricks account ID.
	AccountId types.String `tfsdk:"account_id"`
	// Alerts to configure when this budget is in a triggered state. Budgets
	// must have at least one alert configuration. A budget can have up to four
	// shared alerts per time period, each with a unique `quantity_threshold`.
	// Budgets with `resource_type` set to
	// `BUDGET_RESOURCE_TYPE_UNITY_AI_GATEWAY` can also use per-user alerts,
	// with optional `principal_overrides`. These budgets can have at most one
	// per-user alert per time period, and can use shared alerts, a per-user
	// alert, or both. The `BLOCK_USAGE` action is only supported on budgets
	// with `resource_type` set to `BUDGET_RESOURCE_TYPE_UNITY_AI_GATEWAY`. At
	// most one shared alert per time period can have a `BLOCK_USAGE` action,
	// and it must be the shared alert with the highest threshold in that
	// period.
	AlertConfigurations types.List `tfsdk:"alert_configurations"`
	// Human-readable name of budget configuration. Max Length: 128
	DisplayName types.String `tfsdk:"display_name"`
	// Configured filters for this budget. These are applied to your account's
	// usage to limit the scope of what is considered for this budget. Leave
	// empty to include all usage for this account. All provided filters must be
	// matched for usage to be included. The filter cannot be changed after the
	// budget is created. To change it, delete the budget and create a new one.
	Filter types.Object `tfsdk:"filter"`
	// Whether this budget tracks external pass-through spend (third-party costs
	// billed through a Databricks product) in addition to internal Databricks
	// spend. Only applicable to Unity Gateway budgets, i.e. when
	// `resource_type` is `BUDGET_RESOURCE_TYPE_UNITY_AI_GATEWAY`. This field is
	// immutable after create.
	IncludeExternalSpend types.Bool `tfsdk:"include_external_spend"`
	// The resource scope for this budget. Determines whether the budget tracks
	// all resources or a specific resource.
	ResourceType types.String `tfsdk:"resource_type"`
}

func (to *CreateBudgetConfigurationBudget) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from CreateBudgetConfigurationBudget) {
	if !from.AlertConfigurations.IsNull() && !from.AlertConfigurations.IsUnknown() && to.AlertConfigurations.IsNull() && len(from.AlertConfigurations.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for AlertConfigurations, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.AlertConfigurations = from.AlertConfigurations
	}
	if !from.AlertConfigurations.IsNull() && !from.AlertConfigurations.IsUnknown() {
		if toAlertConfigurations, ok := to.GetAlertConfigurations(ctx); ok {
			if fromAlertConfigurations, ok := from.GetAlertConfigurations(ctx); ok {
				// Recursively sync the fields of each AlertConfigurations element by position.
				for i := range toAlertConfigurations {
					if i < len(fromAlertConfigurations) {
						toAlertConfigurations[i].SyncFieldsDuringCreateOrUpdate(ctx, fromAlertConfigurations[i])
					}
				}
				to.SetAlertConfigurations(ctx, toAlertConfigurations)
			}
		}
	}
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

func (to *CreateBudgetConfigurationBudget) SyncFieldsDuringRead(ctx context.Context, from CreateBudgetConfigurationBudget) {
	if !from.AlertConfigurations.IsNull() && !from.AlertConfigurations.IsUnknown() && to.AlertConfigurations.IsNull() && len(from.AlertConfigurations.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for AlertConfigurations, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.AlertConfigurations = from.AlertConfigurations
	}
	if !from.AlertConfigurations.IsNull() && !from.AlertConfigurations.IsUnknown() {
		if toAlertConfigurations, ok := to.GetAlertConfigurations(ctx); ok {
			if fromAlertConfigurations, ok := from.GetAlertConfigurations(ctx); ok {
				for i := range toAlertConfigurations {
					if i < len(fromAlertConfigurations) {
						toAlertConfigurations[i].SyncFieldsDuringRead(ctx, fromAlertConfigurations[i])
					}
				}
				to.SetAlertConfigurations(ctx, toAlertConfigurations)
			}
		}
	}
	if !from.Filter.IsNull() && !from.Filter.IsUnknown() {
		if toFilter, ok := to.GetFilter(ctx); ok {
			if fromFilter, ok := from.GetFilter(ctx); ok {
				toFilter.SyncFieldsDuringRead(ctx, fromFilter)
				to.SetFilter(ctx, toFilter)
			}
		}
	}
}

func (m CreateBudgetConfigurationBudget) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["account_id"] = attrs["account_id"].SetOptional()
	attrs["alert_configurations"] = attrs["alert_configurations"].SetOptional()
	attrs["display_name"] = attrs["display_name"].SetOptional()
	attrs["filter"] = attrs["filter"].SetOptional()
	attrs["include_external_spend"] = attrs["include_external_spend"].SetOptional()
	attrs["resource_type"] = attrs["resource_type"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in CreateBudgetConfigurationBudget.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m CreateBudgetConfigurationBudget) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"alert_configurations": reflect.TypeFor[CreateBudgetConfigurationBudgetAlertConfigurations](),
		"filter":               reflect.TypeFor[BudgetConfigurationFilter](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, CreateBudgetConfigurationBudget
// only implements ToObjectValue() and Type().
func (m CreateBudgetConfigurationBudget) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"account_id":             m.AccountId,
			"alert_configurations":   m.AlertConfigurations,
			"display_name":           m.DisplayName,
			"filter":                 m.Filter,
			"include_external_spend": m.IncludeExternalSpend,
			"resource_type":          m.ResourceType,
		})
}

// Type implements basetypes.ObjectValuable.
func (m CreateBudgetConfigurationBudget) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"account_id": types.StringType,
			"alert_configurations": basetypes.ListType{
				ElemType: CreateBudgetConfigurationBudgetAlertConfigurations{}.Type(ctx),
			},
			"display_name":           types.StringType,
			"filter":                 BudgetConfigurationFilter{}.Type(ctx),
			"include_external_spend": types.BoolType,
			"resource_type":          types.StringType,
		},
	}
}

// GetAlertConfigurations returns the value of the AlertConfigurations field in CreateBudgetConfigurationBudget as
// a slice of CreateBudgetConfigurationBudgetAlertConfigurations values.
// If the field is unknown or null, the boolean return value is false.
func (m *CreateBudgetConfigurationBudget) GetAlertConfigurations(ctx context.Context) ([]CreateBudgetConfigurationBudgetAlertConfigurations, bool) {
	if m.AlertConfigurations.IsNull() || m.AlertConfigurations.IsUnknown() {
		return nil, false
	}
	var v []CreateBudgetConfigurationBudgetAlertConfigurations
	d := m.AlertConfigurations.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetAlertConfigurations sets the value of the AlertConfigurations field in CreateBudgetConfigurationBudget.
func (m *CreateBudgetConfigurationBudget) SetAlertConfigurations(ctx context.Context, v []CreateBudgetConfigurationBudgetAlertConfigurations) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["alert_configurations"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.AlertConfigurations = types.ListValueMust(t, vs)
}

// GetFilter returns the value of the Filter field in CreateBudgetConfigurationBudget as
// a BudgetConfigurationFilter value.
// If the field is unknown or null, the boolean return value is false.
func (m *CreateBudgetConfigurationBudget) GetFilter(ctx context.Context) (BudgetConfigurationFilter, bool) {
	var e BudgetConfigurationFilter
	if m.Filter.IsNull() || m.Filter.IsUnknown() {
		return e, false
	}
	var v BudgetConfigurationFilter
	d := m.Filter.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetFilter sets the value of the Filter field in CreateBudgetConfigurationBudget.
func (m *CreateBudgetConfigurationBudget) SetFilter(ctx context.Context, v BudgetConfigurationFilter) {
	vs := v.ToObjectValue(ctx)
	m.Filter = vs
}

type CreateBudgetConfigurationBudgetActionConfigurations struct {
	// The action to take when the alert enters a triggered state.
	// `EMAIL_NOTIFICATION` sends an email and `BLOCK_USAGE` blocks further
	// usage. `BLOCK_USAGE` is only supported on Unity AI Gateway budgets, with
	// `resource_type` set to `BUDGET_RESOURCE_TYPE_UNITY_AI_GATEWAY`.
	ActionType types.String `tfsdk:"action_type"`
	// Target of the action. For `EMAIL_NOTIFICATION`, the email address that
	// receives the alert, up to 256 characters. Must be omitted for
	// `BLOCK_USAGE`.
	Target types.String `tfsdk:"target"`
}

func (to *CreateBudgetConfigurationBudgetActionConfigurations) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from CreateBudgetConfigurationBudgetActionConfigurations) {
}

func (to *CreateBudgetConfigurationBudgetActionConfigurations) SyncFieldsDuringRead(ctx context.Context, from CreateBudgetConfigurationBudgetActionConfigurations) {
}

func (m CreateBudgetConfigurationBudgetActionConfigurations) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["action_type"] = attrs["action_type"].SetOptional()
	attrs["target"] = attrs["target"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in CreateBudgetConfigurationBudgetActionConfigurations.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m CreateBudgetConfigurationBudgetActionConfigurations) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, CreateBudgetConfigurationBudgetActionConfigurations
// only implements ToObjectValue() and Type().
func (m CreateBudgetConfigurationBudgetActionConfigurations) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"action_type": m.ActionType,
			"target":      m.Target,
		})
}

// Type implements basetypes.ObjectValuable.
func (m CreateBudgetConfigurationBudgetActionConfigurations) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"action_type": types.StringType,
			"target":      types.StringType,
		},
	}
}

type CreateBudgetConfigurationBudgetAlertConfigurations struct {
	// Configured actions for this alert. These define what happens when an
	// alert enters a triggered state. An alert can have up to 10 actions.
	ActionConfigurations types.List `tfsdk:"action_configurations"`
	// Per-principal threshold overrides for this alert. Only applies to
	// per-user alerts (`scope_type` =
	// `ALERT_CONFIGURATION_SCOPE_TYPE_PER_USER`); ignored for shared alerts.
	PrincipalOverrides types.List `tfsdk:"principal_overrides"`
	// The threshold for the budget alert to determine if it is in a triggered
	// state. The number is evaluated based on `quantity_type`. A decimal number
	// passed as a string, from 0 to 1,000,000,000.
	QuantityThreshold types.String `tfsdk:"quantity_threshold"`
	// The unit `quantity_threshold` is measured in. `LIST_PRICE_DOLLARS_USD`
	// means US dollars, for budgets of any `pricing_basis`: the budget's
	// `pricing_basis` determines whether spend is calculated at list or
	// contract prices.
	QuantityType types.String `tfsdk:"quantity_type"`
	// How the alert threshold is evaluated. Determines whether spend is tracked
	// in aggregate or per individual user.
	ScopeType types.String `tfsdk:"scope_type"`
	// The time window of usage data for the budget.
	TimePeriod types.String `tfsdk:"time_period"`
	// The evaluation method to determine when this budget alert is in a
	// triggered state.
	TriggerType types.String `tfsdk:"trigger_type"`
}

func (to *CreateBudgetConfigurationBudgetAlertConfigurations) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from CreateBudgetConfigurationBudgetAlertConfigurations) {
	if !from.ActionConfigurations.IsNull() && !from.ActionConfigurations.IsUnknown() && to.ActionConfigurations.IsNull() && len(from.ActionConfigurations.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for ActionConfigurations, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.ActionConfigurations = from.ActionConfigurations
	}
	if !from.ActionConfigurations.IsNull() && !from.ActionConfigurations.IsUnknown() {
		if toActionConfigurations, ok := to.GetActionConfigurations(ctx); ok {
			if fromActionConfigurations, ok := from.GetActionConfigurations(ctx); ok {
				// Recursively sync the fields of each ActionConfigurations element by position.
				for i := range toActionConfigurations {
					if i < len(fromActionConfigurations) {
						toActionConfigurations[i].SyncFieldsDuringCreateOrUpdate(ctx, fromActionConfigurations[i])
					}
				}
				to.SetActionConfigurations(ctx, toActionConfigurations)
			}
		}
	}
	if !from.PrincipalOverrides.IsNull() && !from.PrincipalOverrides.IsUnknown() && to.PrincipalOverrides.IsNull() && len(from.PrincipalOverrides.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for PrincipalOverrides, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.PrincipalOverrides = from.PrincipalOverrides
	}
	if !from.PrincipalOverrides.IsNull() && !from.PrincipalOverrides.IsUnknown() {
		if toPrincipalOverrides, ok := to.GetPrincipalOverrides(ctx); ok {
			if fromPrincipalOverrides, ok := from.GetPrincipalOverrides(ctx); ok {
				// Recursively sync the fields of each PrincipalOverrides element by position.
				for i := range toPrincipalOverrides {
					if i < len(fromPrincipalOverrides) {
						toPrincipalOverrides[i].SyncFieldsDuringCreateOrUpdate(ctx, fromPrincipalOverrides[i])
					}
				}
				to.SetPrincipalOverrides(ctx, toPrincipalOverrides)
			}
		}
	}
}

func (to *CreateBudgetConfigurationBudgetAlertConfigurations) SyncFieldsDuringRead(ctx context.Context, from CreateBudgetConfigurationBudgetAlertConfigurations) {
	if !from.ActionConfigurations.IsNull() && !from.ActionConfigurations.IsUnknown() && to.ActionConfigurations.IsNull() && len(from.ActionConfigurations.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for ActionConfigurations, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.ActionConfigurations = from.ActionConfigurations
	}
	if !from.ActionConfigurations.IsNull() && !from.ActionConfigurations.IsUnknown() {
		if toActionConfigurations, ok := to.GetActionConfigurations(ctx); ok {
			if fromActionConfigurations, ok := from.GetActionConfigurations(ctx); ok {
				for i := range toActionConfigurations {
					if i < len(fromActionConfigurations) {
						toActionConfigurations[i].SyncFieldsDuringRead(ctx, fromActionConfigurations[i])
					}
				}
				to.SetActionConfigurations(ctx, toActionConfigurations)
			}
		}
	}
	if !from.PrincipalOverrides.IsNull() && !from.PrincipalOverrides.IsUnknown() && to.PrincipalOverrides.IsNull() && len(from.PrincipalOverrides.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for PrincipalOverrides, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.PrincipalOverrides = from.PrincipalOverrides
	}
	if !from.PrincipalOverrides.IsNull() && !from.PrincipalOverrides.IsUnknown() {
		if toPrincipalOverrides, ok := to.GetPrincipalOverrides(ctx); ok {
			if fromPrincipalOverrides, ok := from.GetPrincipalOverrides(ctx); ok {
				for i := range toPrincipalOverrides {
					if i < len(fromPrincipalOverrides) {
						toPrincipalOverrides[i].SyncFieldsDuringRead(ctx, fromPrincipalOverrides[i])
					}
				}
				to.SetPrincipalOverrides(ctx, toPrincipalOverrides)
			}
		}
	}
}

func (m CreateBudgetConfigurationBudgetAlertConfigurations) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["action_configurations"] = attrs["action_configurations"].SetOptional()
	attrs["principal_overrides"] = attrs["principal_overrides"].SetOptional()
	attrs["quantity_threshold"] = attrs["quantity_threshold"].SetOptional()
	attrs["quantity_type"] = attrs["quantity_type"].SetOptional()
	attrs["scope_type"] = attrs["scope_type"].SetOptional()
	attrs["time_period"] = attrs["time_period"].SetOptional()
	attrs["trigger_type"] = attrs["trigger_type"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in CreateBudgetConfigurationBudgetAlertConfigurations.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m CreateBudgetConfigurationBudgetAlertConfigurations) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"action_configurations": reflect.TypeFor[CreateBudgetConfigurationBudgetActionConfigurations](),
		"principal_overrides":   reflect.TypeFor[PrincipalOverride](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, CreateBudgetConfigurationBudgetAlertConfigurations
// only implements ToObjectValue() and Type().
func (m CreateBudgetConfigurationBudgetAlertConfigurations) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"action_configurations": m.ActionConfigurations,
			"principal_overrides":   m.PrincipalOverrides,
			"quantity_threshold":    m.QuantityThreshold,
			"quantity_type":         m.QuantityType,
			"scope_type":            m.ScopeType,
			"time_period":           m.TimePeriod,
			"trigger_type":          m.TriggerType,
		})
}

// Type implements basetypes.ObjectValuable.
func (m CreateBudgetConfigurationBudgetAlertConfigurations) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"action_configurations": basetypes.ListType{
				ElemType: CreateBudgetConfigurationBudgetActionConfigurations{}.Type(ctx),
			},
			"principal_overrides": basetypes.ListType{
				ElemType: PrincipalOverride{}.Type(ctx),
			},
			"quantity_threshold": types.StringType,
			"quantity_type":      types.StringType,
			"scope_type":         types.StringType,
			"time_period":        types.StringType,
			"trigger_type":       types.StringType,
		},
	}
}

// GetActionConfigurations returns the value of the ActionConfigurations field in CreateBudgetConfigurationBudgetAlertConfigurations as
// a slice of CreateBudgetConfigurationBudgetActionConfigurations values.
// If the field is unknown or null, the boolean return value is false.
func (m *CreateBudgetConfigurationBudgetAlertConfigurations) GetActionConfigurations(ctx context.Context) ([]CreateBudgetConfigurationBudgetActionConfigurations, bool) {
	if m.ActionConfigurations.IsNull() || m.ActionConfigurations.IsUnknown() {
		return nil, false
	}
	var v []CreateBudgetConfigurationBudgetActionConfigurations
	d := m.ActionConfigurations.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetActionConfigurations sets the value of the ActionConfigurations field in CreateBudgetConfigurationBudgetAlertConfigurations.
func (m *CreateBudgetConfigurationBudgetAlertConfigurations) SetActionConfigurations(ctx context.Context, v []CreateBudgetConfigurationBudgetActionConfigurations) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["action_configurations"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.ActionConfigurations = types.ListValueMust(t, vs)
}

// GetPrincipalOverrides returns the value of the PrincipalOverrides field in CreateBudgetConfigurationBudgetAlertConfigurations as
// a slice of PrincipalOverride values.
// If the field is unknown or null, the boolean return value is false.
func (m *CreateBudgetConfigurationBudgetAlertConfigurations) GetPrincipalOverrides(ctx context.Context) ([]PrincipalOverride, bool) {
	if m.PrincipalOverrides.IsNull() || m.PrincipalOverrides.IsUnknown() {
		return nil, false
	}
	var v []PrincipalOverride
	d := m.PrincipalOverrides.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetPrincipalOverrides sets the value of the PrincipalOverrides field in CreateBudgetConfigurationBudgetAlertConfigurations.
func (m *CreateBudgetConfigurationBudgetAlertConfigurations) SetPrincipalOverrides(ctx context.Context, v []PrincipalOverride) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["principal_overrides"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.PrincipalOverrides = types.ListValueMust(t, vs)
}

type CreateBudgetConfigurationRequest struct {
	// Properties of the new budget configuration.
	Budget types.Object `tfsdk:"budget"`
}

func (to *CreateBudgetConfigurationRequest) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from CreateBudgetConfigurationRequest) {
	if !from.Budget.IsNull() && !from.Budget.IsUnknown() {
		if toBudget, ok := to.GetBudget(ctx); ok {
			if fromBudget, ok := from.GetBudget(ctx); ok {
				// Recursively sync the fields of Budget
				toBudget.SyncFieldsDuringCreateOrUpdate(ctx, fromBudget)
				to.SetBudget(ctx, toBudget)
			}
		}
	}
}

func (to *CreateBudgetConfigurationRequest) SyncFieldsDuringRead(ctx context.Context, from CreateBudgetConfigurationRequest) {
	if !from.Budget.IsNull() && !from.Budget.IsUnknown() {
		if toBudget, ok := to.GetBudget(ctx); ok {
			if fromBudget, ok := from.GetBudget(ctx); ok {
				toBudget.SyncFieldsDuringRead(ctx, fromBudget)
				to.SetBudget(ctx, toBudget)
			}
		}
	}
}

func (m CreateBudgetConfigurationRequest) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["budget"] = attrs["budget"].SetRequired()
	attrs["account_id"] = attrs["account_id"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in CreateBudgetConfigurationRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m CreateBudgetConfigurationRequest) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"budget": reflect.TypeFor[CreateBudgetConfigurationBudget](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, CreateBudgetConfigurationRequest
// only implements ToObjectValue() and Type().
func (m CreateBudgetConfigurationRequest) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"budget": m.Budget,
		})
}

// Type implements basetypes.ObjectValuable.
func (m CreateBudgetConfigurationRequest) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"budget": CreateBudgetConfigurationBudget{}.Type(ctx),
		},
	}
}

// GetBudget returns the value of the Budget field in CreateBudgetConfigurationRequest as
// a CreateBudgetConfigurationBudget value.
// If the field is unknown or null, the boolean return value is false.
func (m *CreateBudgetConfigurationRequest) GetBudget(ctx context.Context) (CreateBudgetConfigurationBudget, bool) {
	var e CreateBudgetConfigurationBudget
	if m.Budget.IsNull() || m.Budget.IsUnknown() {
		return e, false
	}
	var v CreateBudgetConfigurationBudget
	d := m.Budget.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetBudget sets the value of the Budget field in CreateBudgetConfigurationRequest.
func (m *CreateBudgetConfigurationRequest) SetBudget(ctx context.Context, v CreateBudgetConfigurationBudget) {
	vs := v.ToObjectValue(ctx)
	m.Budget = vs
}

type CreateBudgetConfigurationResponse struct {
	// The created budget configuration.
	Budget types.Object `tfsdk:"budget"`
}

func (to *CreateBudgetConfigurationResponse) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from CreateBudgetConfigurationResponse) {
	if !from.Budget.IsNull() && !from.Budget.IsUnknown() {
		if toBudget, ok := to.GetBudget(ctx); ok {
			if fromBudget, ok := from.GetBudget(ctx); ok {
				// Recursively sync the fields of Budget
				toBudget.SyncFieldsDuringCreateOrUpdate(ctx, fromBudget)
				to.SetBudget(ctx, toBudget)
			}
		}
	}
}

func (to *CreateBudgetConfigurationResponse) SyncFieldsDuringRead(ctx context.Context, from CreateBudgetConfigurationResponse) {
	if !from.Budget.IsNull() && !from.Budget.IsUnknown() {
		if toBudget, ok := to.GetBudget(ctx); ok {
			if fromBudget, ok := from.GetBudget(ctx); ok {
				toBudget.SyncFieldsDuringRead(ctx, fromBudget)
				to.SetBudget(ctx, toBudget)
			}
		}
	}
}

func (m CreateBudgetConfigurationResponse) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["budget"] = attrs["budget"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in CreateBudgetConfigurationResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m CreateBudgetConfigurationResponse) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"budget": reflect.TypeFor[BudgetConfiguration](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, CreateBudgetConfigurationResponse
// only implements ToObjectValue() and Type().
func (m CreateBudgetConfigurationResponse) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"budget": m.Budget,
		})
}

// Type implements basetypes.ObjectValuable.
func (m CreateBudgetConfigurationResponse) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"budget": BudgetConfiguration{}.Type(ctx),
		},
	}
}

// GetBudget returns the value of the Budget field in CreateBudgetConfigurationResponse as
// a BudgetConfiguration value.
// If the field is unknown or null, the boolean return value is false.
func (m *CreateBudgetConfigurationResponse) GetBudget(ctx context.Context) (BudgetConfiguration, bool) {
	var e BudgetConfiguration
	if m.Budget.IsNull() || m.Budget.IsUnknown() {
		return e, false
	}
	var v BudgetConfiguration
	d := m.Budget.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetBudget sets the value of the Budget field in CreateBudgetConfigurationResponse.
func (m *CreateBudgetConfigurationResponse) SetBudget(ctx context.Context, v BudgetConfiguration) {
	vs := v.ToObjectValue(ctx)
	m.Budget = vs
}

// A request to create a BudgetPolicy.
type CreateBudgetPolicyRequest struct {
	// The policy to create. `policy_name` must be provided, and `custom_tags`
	// may be required depending on the cloud provider. Leave `policy_id` empty
	// because Databricks generates it. All other fields are optional.
	Policy types.Object `tfsdk:"policy"`
	// A unique identifier for this request. Restricted to 36 ASCII characters.
	// A random UUID is recommended. This request is only idempotent if a
	// `request_id` is provided.
	RequestId types.String `tfsdk:"request_id"`
}

func (to *CreateBudgetPolicyRequest) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from CreateBudgetPolicyRequest) {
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

func (to *CreateBudgetPolicyRequest) SyncFieldsDuringRead(ctx context.Context, from CreateBudgetPolicyRequest) {
	if !from.Policy.IsNull() && !from.Policy.IsUnknown() {
		if toPolicy, ok := to.GetPolicy(ctx); ok {
			if fromPolicy, ok := from.GetPolicy(ctx); ok {
				toPolicy.SyncFieldsDuringRead(ctx, fromPolicy)
				to.SetPolicy(ctx, toPolicy)
			}
		}
	}
}

func (m CreateBudgetPolicyRequest) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["policy"] = attrs["policy"].SetOptional()
	attrs["request_id"] = attrs["request_id"].SetOptional()
	attrs["account_id"] = attrs["account_id"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in CreateBudgetPolicyRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m CreateBudgetPolicyRequest) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"policy": reflect.TypeFor[BudgetPolicy](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, CreateBudgetPolicyRequest
// only implements ToObjectValue() and Type().
func (m CreateBudgetPolicyRequest) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"policy":     m.Policy,
			"request_id": m.RequestId,
		})
}

// Type implements basetypes.ObjectValuable.
func (m CreateBudgetPolicyRequest) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"policy":     BudgetPolicy{}.Type(ctx),
			"request_id": types.StringType,
		},
	}
}

// GetPolicy returns the value of the Policy field in CreateBudgetPolicyRequest as
// a BudgetPolicy value.
// If the field is unknown or null, the boolean return value is false.
func (m *CreateBudgetPolicyRequest) GetPolicy(ctx context.Context) (BudgetPolicy, bool) {
	var e BudgetPolicy
	if m.Policy.IsNull() || m.Policy.IsUnknown() {
		return e, false
	}
	var v BudgetPolicy
	d := m.Policy.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetPolicy sets the value of the Policy field in CreateBudgetPolicyRequest.
func (m *CreateBudgetPolicyRequest) SetPolicy(ctx context.Context, v BudgetPolicy) {
	vs := v.ToObjectValue(ctx)
	m.Policy = vs
}

// * Log Delivery Configuration
type CreateLogDeliveryConfigurationParams struct {
	// The optional human-readable name of the log delivery configuration.
	// Defaults to empty.
	ConfigName types.String `tfsdk:"config_name"`
	// The ID for a method:credentials/create that represents the AWS IAM role
	// with policy and trust relationship as described in the main billable
	// usage documentation page. See [Configure billable usage delivery].
	//
	// [Configure billable usage delivery]: https://docs.databricks.com/administration-guide/account-settings/billable-usage-delivery.html
	CredentialsId types.String `tfsdk:"credentials_id"`
	// The optional delivery path prefix within Amazon S3 storage. Defaults to
	// empty, which means that logs are delivered to the root of the bucket.
	// This must be a valid S3 object key. This must not start or end with a
	// slash character.
	DeliveryPathPrefix types.String `tfsdk:"delivery_path_prefix"`
	// This field applies only if log_type is BILLABLE_USAGE. This is the
	// optional start month and year for delivery, specified in YYYY-MM format.
	// Defaults to current year and month. BILLABLE_USAGE logs are not available
	// for usage before March 2019 (2019-03).
	DeliveryStartTime types.String `tfsdk:"delivery_start_time"`
	// Log delivery type. Supported values are: * `BILLABLE_USAGE` — Configure
	// [billable usage log delivery]. For the CSV schema, see the [View billable
	// usage]. * `AUDIT_LOGS` — Configure [audit log delivery]. For the JSON
	// schema, see [Configure audit logging]
	//
	// [Configure audit logging]: https://docs.databricks.com/administration-guide/account-settings/audit-logs.html
	// [View billable usage]: https://docs.databricks.com/administration-guide/account-settings/usage.html
	// [audit log delivery]: https://docs.databricks.com/administration-guide/account-settings/audit-logs.html
	// [billable usage log delivery]: https://docs.databricks.com/administration-guide/account-settings/billable-usage-delivery.html
	LogType types.String `tfsdk:"log_type"`
	// The file type of log delivery. * If `log_type` is `BILLABLE_USAGE`, this
	// value must be `CSV`. Only the CSV (comma-separated values) format is
	// supported. For the schema, see the [View billable usage] * If `log_type`
	// is `AUDIT_LOGS`, this value must be `JSON`. Only the JSON (JavaScript
	// Object Notation) format is supported. For the schema, see the
	// [Configuring audit logs].
	//
	// [Configuring audit logs]: https://docs.databricks.com/administration-guide/account-settings/audit-logs.html
	// [View billable usage]: https://docs.databricks.com/administration-guide/account-settings/usage.html
	OutputFormat types.String `tfsdk:"output_format"`
	// Status of log delivery configuration. Set to `ENABLED` (enabled) or
	// `DISABLED` (disabled). Defaults to `ENABLED`. You can [enable or disable
	// the configuration](#operation/patch-log-delivery-config-status) later.
	// Deletion of a configuration is not supported, so disable a log delivery
	// configuration that is no longer needed.
	Status types.String `tfsdk:"status"`
	// The ID for a method:storage/create that represents the S3 bucket with
	// bucket policy as described in the main billable usage documentation page.
	// See [Configure billable usage delivery].
	//
	// [Configure billable usage delivery]: https://docs.databricks.com/administration-guide/account-settings/billable-usage-delivery.html
	StorageConfigurationId types.String `tfsdk:"storage_configuration_id"`
	// Optional filter that specifies workspace IDs to deliver logs for. By
	// default the workspace filter is empty and log delivery applies at the
	// account level, delivering workspace-level logs for all workspaces in your
	// account, plus account level logs. You can optionally set this field to an
	// array of workspace IDs (each one is an `int64`) to which log delivery
	// should apply, in which case only workspace-level logs relating to the
	// specified workspaces are delivered. If you plan to use different log
	// delivery configurations for different workspaces, set this field
	// explicitly. Be aware that delivery configurations mentioning specific
	// workspaces won't apply to new workspaces created in the future, and
	// delivery won't include account level logs. For some types of Databricks
	// deployments there is only one workspace per account ID, so this field is
	// unnecessary.
	WorkspaceIdsFilter types.List `tfsdk:"workspace_ids_filter"`
}

func (to *CreateLogDeliveryConfigurationParams) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from CreateLogDeliveryConfigurationParams) {
	if !from.WorkspaceIdsFilter.IsNull() && !from.WorkspaceIdsFilter.IsUnknown() && to.WorkspaceIdsFilter.IsNull() && len(from.WorkspaceIdsFilter.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for WorkspaceIdsFilter, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.WorkspaceIdsFilter = from.WorkspaceIdsFilter
	}
}

func (to *CreateLogDeliveryConfigurationParams) SyncFieldsDuringRead(ctx context.Context, from CreateLogDeliveryConfigurationParams) {
	if !from.WorkspaceIdsFilter.IsNull() && !from.WorkspaceIdsFilter.IsUnknown() && to.WorkspaceIdsFilter.IsNull() && len(from.WorkspaceIdsFilter.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for WorkspaceIdsFilter, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.WorkspaceIdsFilter = from.WorkspaceIdsFilter
	}
}

func (m CreateLogDeliveryConfigurationParams) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["config_name"] = attrs["config_name"].SetOptional()
	attrs["credentials_id"] = attrs["credentials_id"].SetRequired()
	attrs["delivery_path_prefix"] = attrs["delivery_path_prefix"].SetOptional()
	attrs["delivery_start_time"] = attrs["delivery_start_time"].SetOptional()
	attrs["log_type"] = attrs["log_type"].SetRequired()
	attrs["output_format"] = attrs["output_format"].SetRequired()
	attrs["status"] = attrs["status"].SetOptional()
	attrs["storage_configuration_id"] = attrs["storage_configuration_id"].SetRequired()
	attrs["workspace_ids_filter"] = attrs["workspace_ids_filter"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in CreateLogDeliveryConfigurationParams.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m CreateLogDeliveryConfigurationParams) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"workspace_ids_filter": reflect.TypeFor[types.Int64](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, CreateLogDeliveryConfigurationParams
// only implements ToObjectValue() and Type().
func (m CreateLogDeliveryConfigurationParams) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"config_name":              m.ConfigName,
			"credentials_id":           m.CredentialsId,
			"delivery_path_prefix":     m.DeliveryPathPrefix,
			"delivery_start_time":      m.DeliveryStartTime,
			"log_type":                 m.LogType,
			"output_format":            m.OutputFormat,
			"status":                   m.Status,
			"storage_configuration_id": m.StorageConfigurationId,
			"workspace_ids_filter":     m.WorkspaceIdsFilter,
		})
}

// Type implements basetypes.ObjectValuable.
func (m CreateLogDeliveryConfigurationParams) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"config_name":              types.StringType,
			"credentials_id":           types.StringType,
			"delivery_path_prefix":     types.StringType,
			"delivery_start_time":      types.StringType,
			"log_type":                 types.StringType,
			"output_format":            types.StringType,
			"status":                   types.StringType,
			"storage_configuration_id": types.StringType,
			"workspace_ids_filter": basetypes.ListType{
				ElemType: types.Int64Type,
			},
		},
	}
}

// GetWorkspaceIdsFilter returns the value of the WorkspaceIdsFilter field in CreateLogDeliveryConfigurationParams as
// a slice of types.Int64 values.
// If the field is unknown or null, the boolean return value is false.
func (m *CreateLogDeliveryConfigurationParams) GetWorkspaceIdsFilter(ctx context.Context) ([]types.Int64, bool) {
	if m.WorkspaceIdsFilter.IsNull() || m.WorkspaceIdsFilter.IsUnknown() {
		return nil, false
	}
	var v []types.Int64
	d := m.WorkspaceIdsFilter.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetWorkspaceIdsFilter sets the value of the WorkspaceIdsFilter field in CreateLogDeliveryConfigurationParams.
func (m *CreateLogDeliveryConfigurationParams) SetWorkspaceIdsFilter(ctx context.Context, v []types.Int64) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["workspace_ids_filter"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.WorkspaceIdsFilter = types.ListValueMust(t, vs)
}

type DeleteBudgetConfigurationRequest struct {
	// The Databricks budget configuration ID.
	BudgetId types.String `tfsdk:"-"`
}

func (to *DeleteBudgetConfigurationRequest) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from DeleteBudgetConfigurationRequest) {
}

func (to *DeleteBudgetConfigurationRequest) SyncFieldsDuringRead(ctx context.Context, from DeleteBudgetConfigurationRequest) {
}

func (m DeleteBudgetConfigurationRequest) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["account_id"] = attrs["account_id"].SetRequired()
	attrs["budget_id"] = attrs["budget_id"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in DeleteBudgetConfigurationRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m DeleteBudgetConfigurationRequest) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, DeleteBudgetConfigurationRequest
// only implements ToObjectValue() and Type().
func (m DeleteBudgetConfigurationRequest) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"budget_id": m.BudgetId,
		})
}

// Type implements basetypes.ObjectValuable.
func (m DeleteBudgetConfigurationRequest) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"budget_id": types.StringType,
		},
	}
}

type DeleteBudgetConfigurationResponse struct {
}

func (to *DeleteBudgetConfigurationResponse) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from DeleteBudgetConfigurationResponse) {
}

func (to *DeleteBudgetConfigurationResponse) SyncFieldsDuringRead(ctx context.Context, from DeleteBudgetConfigurationResponse) {
}

func (m DeleteBudgetConfigurationResponse) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in DeleteBudgetConfigurationResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m DeleteBudgetConfigurationResponse) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, DeleteBudgetConfigurationResponse
// only implements ToObjectValue() and Type().
func (m DeleteBudgetConfigurationResponse) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{})
}

// Type implements basetypes.ObjectValuable.
func (m DeleteBudgetConfigurationResponse) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{},
	}
}

type DeleteBudgetPolicyRequest struct {
	// The Id of the policy.
	PolicyId types.String `tfsdk:"-"`
}

func (to *DeleteBudgetPolicyRequest) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from DeleteBudgetPolicyRequest) {
}

func (to *DeleteBudgetPolicyRequest) SyncFieldsDuringRead(ctx context.Context, from DeleteBudgetPolicyRequest) {
}

func (m DeleteBudgetPolicyRequest) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["account_id"] = attrs["account_id"].SetRequired()
	attrs["policy_id"] = attrs["policy_id"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in DeleteBudgetPolicyRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m DeleteBudgetPolicyRequest) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, DeleteBudgetPolicyRequest
// only implements ToObjectValue() and Type().
func (m DeleteBudgetPolicyRequest) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"policy_id": m.PolicyId,
		})
}

// Type implements basetypes.ObjectValuable.
func (m DeleteBudgetPolicyRequest) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"policy_id": types.StringType,
		},
	}
}

type DownloadRequest struct {
	// Format: `YYYY-MM`. Last month to return billable usage logs for. This
	// field is required.
	EndMonth types.String `tfsdk:"-"`
	// Specify whether to include personally identifiable information in the
	// billable usage logs, for example the email addresses of cluster creators.
	// Handle this information with care. Defaults to false.
	PersonalData types.Bool `tfsdk:"-"`
	// Format specification for month in the format `YYYY-MM`. This is used to
	// specify billable usage `start_month` and `end_month` properties.
	// **Note**: Billable usage logs are unavailable before March 2019
	// (`2019-03`).
	StartMonth types.String `tfsdk:"-"`
}

func (to *DownloadRequest) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from DownloadRequest) {
}

func (to *DownloadRequest) SyncFieldsDuringRead(ctx context.Context, from DownloadRequest) {
}

func (m DownloadRequest) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["account_id"] = attrs["account_id"].SetRequired()
	attrs["start_month"] = attrs["start_month"].SetRequired()
	attrs["end_month"] = attrs["end_month"].SetRequired()
	attrs["personal_data"] = attrs["personal_data"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in DownloadRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m DownloadRequest) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, DownloadRequest
// only implements ToObjectValue() and Type().
func (m DownloadRequest) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"end_month":     m.EndMonth,
			"personal_data": m.PersonalData,
			"start_month":   m.StartMonth,
		})
}

// Type implements basetypes.ObjectValuable.
func (m DownloadRequest) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"end_month":     types.StringType,
			"personal_data": types.BoolType,
			"start_month":   types.StringType,
		},
	}
}

type DownloadResponse struct {
	Contents types.Object `tfsdk:"-"`
}

func (to *DownloadResponse) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from DownloadResponse) {
}

func (to *DownloadResponse) SyncFieldsDuringRead(ctx context.Context, from DownloadResponse) {
}

func (m DownloadResponse) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["contents"] = attrs["contents"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in DownloadResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m DownloadResponse) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, DownloadResponse
// only implements ToObjectValue() and Type().
func (m DownloadResponse) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"contents": m.Contents,
		})
}

// Type implements basetypes.ObjectValuable.
func (m DownloadResponse) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"contents": types.ObjectType{},
		},
	}
}

// Structured representation of a filter to be applied to a list of policies.
// All specified filters will be applied in conjunction.
type Filter struct {
	// Deprecated: This field is ignored. Creator filtering will be removed in a
	// future version.
	CreatorUserId types.Int64 `tfsdk:"creator_user_id"`
	// Deprecated: Do not use this field in new integrations. Creator filtering
	// will be removed in a future version. The policy creator user name to be
	// filtered on. If unspecified, all policies will be returned.
	CreatorUserName types.String `tfsdk:"creator_user_name"`
	// Only policies whose name contains this string are returned. Matching is
	// case-insensitive. If unspecified, all policies are returned.
	PolicyName types.String `tfsdk:"policy_name"`
}

func (to *Filter) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from Filter) {
}

func (to *Filter) SyncFieldsDuringRead(ctx context.Context, from Filter) {
}

func (m Filter) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["creator_user_id"] = attrs["creator_user_id"].SetOptional()
	attrs["creator_user_name"] = attrs["creator_user_name"].SetOptional()
	attrs["policy_name"] = attrs["policy_name"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in Filter.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m Filter) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, Filter
// only implements ToObjectValue() and Type().
func (m Filter) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"creator_user_id":   m.CreatorUserId,
			"creator_user_name": m.CreatorUserName,
			"policy_name":       m.PolicyName,
		})
}

// Type implements basetypes.ObjectValuable.
func (m Filter) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"creator_user_id":   types.Int64Type,
			"creator_user_name": types.StringType,
			"policy_name":       types.StringType,
		},
	}
}

type GetBillingUsageDashboardRequest struct {
	// Workspace level usage dashboard shows usage data for the specified
	// workspace ID. Global level usage dashboard shows usage data for all
	// workspaces in the account. The request fails if the type is not set.
	DashboardType types.String `tfsdk:"-"`
	// The ID of the workspace that contains the usage dashboard. If omitted,
	// the most recently created dashboard of the given type across all
	// workspaces in the account is returned.
	WorkspaceId types.Int64 `tfsdk:"-"`
}

func (to *GetBillingUsageDashboardRequest) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from GetBillingUsageDashboardRequest) {
}

func (to *GetBillingUsageDashboardRequest) SyncFieldsDuringRead(ctx context.Context, from GetBillingUsageDashboardRequest) {
}

func (m GetBillingUsageDashboardRequest) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["account_id"] = attrs["account_id"].SetRequired()
	attrs["workspace_id"] = attrs["workspace_id"].SetOptional()
	attrs["dashboard_type"] = attrs["dashboard_type"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in GetBillingUsageDashboardRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m GetBillingUsageDashboardRequest) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, GetBillingUsageDashboardRequest
// only implements ToObjectValue() and Type().
func (m GetBillingUsageDashboardRequest) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"dashboard_type": m.DashboardType,
			"workspace_id":   m.WorkspaceId,
		})
}

// Type implements basetypes.ObjectValuable.
func (m GetBillingUsageDashboardRequest) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"dashboard_type": types.StringType,
			"workspace_id":   types.Int64Type,
		},
	}
}

type GetBillingUsageDashboardResponse struct {
	// The ID of the AI/BI dashboard. The ID is empty if no matching dashboard
	// is found.
	DashboardId types.String `tfsdk:"dashboard_id"`
	// The URL of the dashboard in its workspace. The URL is empty if no
	// matching dashboard is found.
	DashboardUrl types.String `tfsdk:"dashboard_url"`
}

func (to *GetBillingUsageDashboardResponse) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from GetBillingUsageDashboardResponse) {
}

func (to *GetBillingUsageDashboardResponse) SyncFieldsDuringRead(ctx context.Context, from GetBillingUsageDashboardResponse) {
}

func (m GetBillingUsageDashboardResponse) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["dashboard_id"] = attrs["dashboard_id"].SetOptional()
	attrs["dashboard_url"] = attrs["dashboard_url"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in GetBillingUsageDashboardResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m GetBillingUsageDashboardResponse) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, GetBillingUsageDashboardResponse
// only implements ToObjectValue() and Type().
func (m GetBillingUsageDashboardResponse) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"dashboard_id":  m.DashboardId,
			"dashboard_url": m.DashboardUrl,
		})
}

// Type implements basetypes.ObjectValuable.
func (m GetBillingUsageDashboardResponse) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"dashboard_id":  types.StringType,
			"dashboard_url": types.StringType,
		},
	}
}

type GetBudgetConfigurationRequest struct {
	// The budget configuration ID
	BudgetId types.String `tfsdk:"-"`
}

func (to *GetBudgetConfigurationRequest) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from GetBudgetConfigurationRequest) {
}

func (to *GetBudgetConfigurationRequest) SyncFieldsDuringRead(ctx context.Context, from GetBudgetConfigurationRequest) {
}

func (m GetBudgetConfigurationRequest) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["account_id"] = attrs["account_id"].SetRequired()
	attrs["budget_id"] = attrs["budget_id"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in GetBudgetConfigurationRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m GetBudgetConfigurationRequest) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, GetBudgetConfigurationRequest
// only implements ToObjectValue() and Type().
func (m GetBudgetConfigurationRequest) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"budget_id": m.BudgetId,
		})
}

// Type implements basetypes.ObjectValuable.
func (m GetBudgetConfigurationRequest) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"budget_id": types.StringType,
		},
	}
}

type GetBudgetConfigurationResponse struct {
	// The requested budget configuration.
	Budget types.Object `tfsdk:"budget"`
}

func (to *GetBudgetConfigurationResponse) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from GetBudgetConfigurationResponse) {
	if !from.Budget.IsNull() && !from.Budget.IsUnknown() {
		if toBudget, ok := to.GetBudget(ctx); ok {
			if fromBudget, ok := from.GetBudget(ctx); ok {
				// Recursively sync the fields of Budget
				toBudget.SyncFieldsDuringCreateOrUpdate(ctx, fromBudget)
				to.SetBudget(ctx, toBudget)
			}
		}
	}
}

func (to *GetBudgetConfigurationResponse) SyncFieldsDuringRead(ctx context.Context, from GetBudgetConfigurationResponse) {
	if !from.Budget.IsNull() && !from.Budget.IsUnknown() {
		if toBudget, ok := to.GetBudget(ctx); ok {
			if fromBudget, ok := from.GetBudget(ctx); ok {
				toBudget.SyncFieldsDuringRead(ctx, fromBudget)
				to.SetBudget(ctx, toBudget)
			}
		}
	}
}

func (m GetBudgetConfigurationResponse) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["budget"] = attrs["budget"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in GetBudgetConfigurationResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m GetBudgetConfigurationResponse) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"budget": reflect.TypeFor[BudgetConfiguration](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, GetBudgetConfigurationResponse
// only implements ToObjectValue() and Type().
func (m GetBudgetConfigurationResponse) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"budget": m.Budget,
		})
}

// Type implements basetypes.ObjectValuable.
func (m GetBudgetConfigurationResponse) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"budget": BudgetConfiguration{}.Type(ctx),
		},
	}
}

// GetBudget returns the value of the Budget field in GetBudgetConfigurationResponse as
// a BudgetConfiguration value.
// If the field is unknown or null, the boolean return value is false.
func (m *GetBudgetConfigurationResponse) GetBudget(ctx context.Context) (BudgetConfiguration, bool) {
	var e BudgetConfiguration
	if m.Budget.IsNull() || m.Budget.IsUnknown() {
		return e, false
	}
	var v BudgetConfiguration
	d := m.Budget.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetBudget sets the value of the Budget field in GetBudgetConfigurationResponse.
func (m *GetBudgetConfigurationResponse) SetBudget(ctx context.Context, v BudgetConfiguration) {
	vs := v.ToObjectValue(ctx)
	m.Budget = vs
}

type GetBudgetPolicyRequest struct {
	// The Id of the policy.
	PolicyId types.String `tfsdk:"-"`
}

func (to *GetBudgetPolicyRequest) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from GetBudgetPolicyRequest) {
}

func (to *GetBudgetPolicyRequest) SyncFieldsDuringRead(ctx context.Context, from GetBudgetPolicyRequest) {
}

func (m GetBudgetPolicyRequest) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["account_id"] = attrs["account_id"].SetRequired()
	attrs["policy_id"] = attrs["policy_id"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in GetBudgetPolicyRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m GetBudgetPolicyRequest) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, GetBudgetPolicyRequest
// only implements ToObjectValue() and Type().
func (m GetBudgetPolicyRequest) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"policy_id": m.PolicyId,
		})
}

// Type implements basetypes.ObjectValuable.
func (m GetBudgetPolicyRequest) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"policy_id": types.StringType,
		},
	}
}

type GetBudgetSpendStatusRequest struct {
	// The resource name of the budget spend status to read, of the form
	// `accounts/{account_id}/budget-spend-statuses/{budget_id}`. A `budget_id`
	// that isn't a valid UUID fails with INVALID_PARAMETER_VALUE.
	Name types.String `tfsdk:"-"`
}

func (to *GetBudgetSpendStatusRequest) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from GetBudgetSpendStatusRequest) {
}

func (to *GetBudgetSpendStatusRequest) SyncFieldsDuringRead(ctx context.Context, from GetBudgetSpendStatusRequest) {
}

func (m GetBudgetSpendStatusRequest) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["name"] = attrs["name"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in GetBudgetSpendStatusRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m GetBudgetSpendStatusRequest) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, GetBudgetSpendStatusRequest
// only implements ToObjectValue() and Type().
func (m GetBudgetSpendStatusRequest) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"name": m.Name,
		})
}

// Type implements basetypes.ObjectValuable.
func (m GetBudgetSpendStatusRequest) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"name": types.StringType,
		},
	}
}

type GetLogDeliveryConfigurationResponse struct {
	// The fetched log delivery configuration
	LogDeliveryConfiguration types.Object `tfsdk:"log_delivery_configuration"`
}

func (to *GetLogDeliveryConfigurationResponse) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from GetLogDeliveryConfigurationResponse) {
	if !from.LogDeliveryConfiguration.IsNull() && !from.LogDeliveryConfiguration.IsUnknown() {
		if toLogDeliveryConfiguration, ok := to.GetLogDeliveryConfiguration(ctx); ok {
			if fromLogDeliveryConfiguration, ok := from.GetLogDeliveryConfiguration(ctx); ok {
				// Recursively sync the fields of LogDeliveryConfiguration
				toLogDeliveryConfiguration.SyncFieldsDuringCreateOrUpdate(ctx, fromLogDeliveryConfiguration)
				to.SetLogDeliveryConfiguration(ctx, toLogDeliveryConfiguration)
			}
		}
	}
}

func (to *GetLogDeliveryConfigurationResponse) SyncFieldsDuringRead(ctx context.Context, from GetLogDeliveryConfigurationResponse) {
	if !from.LogDeliveryConfiguration.IsNull() && !from.LogDeliveryConfiguration.IsUnknown() {
		if toLogDeliveryConfiguration, ok := to.GetLogDeliveryConfiguration(ctx); ok {
			if fromLogDeliveryConfiguration, ok := from.GetLogDeliveryConfiguration(ctx); ok {
				toLogDeliveryConfiguration.SyncFieldsDuringRead(ctx, fromLogDeliveryConfiguration)
				to.SetLogDeliveryConfiguration(ctx, toLogDeliveryConfiguration)
			}
		}
	}
}

func (m GetLogDeliveryConfigurationResponse) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["log_delivery_configuration"] = attrs["log_delivery_configuration"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in GetLogDeliveryConfigurationResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m GetLogDeliveryConfigurationResponse) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"log_delivery_configuration": reflect.TypeFor[LogDeliveryConfiguration](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, GetLogDeliveryConfigurationResponse
// only implements ToObjectValue() and Type().
func (m GetLogDeliveryConfigurationResponse) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"log_delivery_configuration": m.LogDeliveryConfiguration,
		})
}

// Type implements basetypes.ObjectValuable.
func (m GetLogDeliveryConfigurationResponse) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"log_delivery_configuration": LogDeliveryConfiguration{}.Type(ctx),
		},
	}
}

// GetLogDeliveryConfiguration returns the value of the LogDeliveryConfiguration field in GetLogDeliveryConfigurationResponse as
// a LogDeliveryConfiguration value.
// If the field is unknown or null, the boolean return value is false.
func (m *GetLogDeliveryConfigurationResponse) GetLogDeliveryConfiguration(ctx context.Context) (LogDeliveryConfiguration, bool) {
	var e LogDeliveryConfiguration
	if m.LogDeliveryConfiguration.IsNull() || m.LogDeliveryConfiguration.IsUnknown() {
		return e, false
	}
	var v LogDeliveryConfiguration
	d := m.LogDeliveryConfiguration.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetLogDeliveryConfiguration sets the value of the LogDeliveryConfiguration field in GetLogDeliveryConfigurationResponse.
func (m *GetLogDeliveryConfigurationResponse) SetLogDeliveryConfiguration(ctx context.Context, v LogDeliveryConfiguration) {
	vs := v.ToObjectValue(ctx)
	m.LogDeliveryConfiguration = vs
}

type GetLogDeliveryRequest struct {
	// The log delivery configuration id of customer
	LogDeliveryConfigurationId types.String `tfsdk:"-"`
}

func (to *GetLogDeliveryRequest) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from GetLogDeliveryRequest) {
}

func (to *GetLogDeliveryRequest) SyncFieldsDuringRead(ctx context.Context, from GetLogDeliveryRequest) {
}

func (m GetLogDeliveryRequest) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["account_id"] = attrs["account_id"].SetRequired()
	attrs["log_delivery_configuration_id"] = attrs["log_delivery_configuration_id"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in GetLogDeliveryRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m GetLogDeliveryRequest) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, GetLogDeliveryRequest
// only implements ToObjectValue() and Type().
func (m GetLogDeliveryRequest) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"log_delivery_configuration_id": m.LogDeliveryConfigurationId,
		})
}

// Type implements basetypes.ObjectValuable.
func (m GetLogDeliveryRequest) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"log_delivery_configuration_id": types.StringType,
		},
	}
}

// The limit configuration of the policy. Limit configuration provide a budget
// policy level cost control by enforcing the limit.
type LimitConfig struct {
}

func (to *LimitConfig) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from LimitConfig) {
}

func (to *LimitConfig) SyncFieldsDuringRead(ctx context.Context, from LimitConfig) {
}

func (m LimitConfig) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in LimitConfig.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m LimitConfig) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, LimitConfig
// only implements ToObjectValue() and Type().
func (m LimitConfig) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{})
}

// Type implements basetypes.ObjectValuable.
func (m LimitConfig) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{},
	}
}

type ListBudgetConfigurationsRequest struct {
	// A page token received from a previous get all budget configurations call.
	// This token can be used to retrieve the subsequent page. Requests first
	// page if absent.
	PageToken types.String `tfsdk:"-"`
}

func (to *ListBudgetConfigurationsRequest) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListBudgetConfigurationsRequest) {
}

func (to *ListBudgetConfigurationsRequest) SyncFieldsDuringRead(ctx context.Context, from ListBudgetConfigurationsRequest) {
}

func (m ListBudgetConfigurationsRequest) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["account_id"] = attrs["account_id"].SetRequired()
	attrs["page_token"] = attrs["page_token"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListBudgetConfigurationsRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListBudgetConfigurationsRequest) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListBudgetConfigurationsRequest
// only implements ToObjectValue() and Type().
func (m ListBudgetConfigurationsRequest) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"page_token": m.PageToken,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListBudgetConfigurationsRequest) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"page_token": types.StringType,
		},
	}
}

type ListBudgetConfigurationsResponse struct {
	Budgets types.List `tfsdk:"budgets"`
	// Token which can be sent as `page_token` to retrieve the next page of
	// results. If this field is omitted, there are no subsequent budgets.
	NextPageToken types.String `tfsdk:"next_page_token"`
}

func (to *ListBudgetConfigurationsResponse) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListBudgetConfigurationsResponse) {
	if !from.Budgets.IsNull() && !from.Budgets.IsUnknown() && to.Budgets.IsNull() && len(from.Budgets.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Budgets, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Budgets = from.Budgets
	}
	if !from.Budgets.IsNull() && !from.Budgets.IsUnknown() {
		if toBudgets, ok := to.GetBudgets(ctx); ok {
			if fromBudgets, ok := from.GetBudgets(ctx); ok {
				// Recursively sync the fields of each Budgets element by position.
				for i := range toBudgets {
					if i < len(fromBudgets) {
						toBudgets[i].SyncFieldsDuringCreateOrUpdate(ctx, fromBudgets[i])
					}
				}
				to.SetBudgets(ctx, toBudgets)
			}
		}
	}
}

func (to *ListBudgetConfigurationsResponse) SyncFieldsDuringRead(ctx context.Context, from ListBudgetConfigurationsResponse) {
	if !from.Budgets.IsNull() && !from.Budgets.IsUnknown() && to.Budgets.IsNull() && len(from.Budgets.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Budgets, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Budgets = from.Budgets
	}
	if !from.Budgets.IsNull() && !from.Budgets.IsUnknown() {
		if toBudgets, ok := to.GetBudgets(ctx); ok {
			if fromBudgets, ok := from.GetBudgets(ctx); ok {
				for i := range toBudgets {
					if i < len(fromBudgets) {
						toBudgets[i].SyncFieldsDuringRead(ctx, fromBudgets[i])
					}
				}
				to.SetBudgets(ctx, toBudgets)
			}
		}
	}
}

func (m ListBudgetConfigurationsResponse) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["budgets"] = attrs["budgets"].SetOptional()
	attrs["next_page_token"] = attrs["next_page_token"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListBudgetConfigurationsResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListBudgetConfigurationsResponse) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"budgets": reflect.TypeFor[BudgetConfiguration](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListBudgetConfigurationsResponse
// only implements ToObjectValue() and Type().
func (m ListBudgetConfigurationsResponse) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"budgets":         m.Budgets,
			"next_page_token": m.NextPageToken,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListBudgetConfigurationsResponse) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"budgets": basetypes.ListType{
				ElemType: BudgetConfiguration{}.Type(ctx),
			},
			"next_page_token": types.StringType,
		},
	}
}

// GetBudgets returns the value of the Budgets field in ListBudgetConfigurationsResponse as
// a slice of BudgetConfiguration values.
// If the field is unknown or null, the boolean return value is false.
func (m *ListBudgetConfigurationsResponse) GetBudgets(ctx context.Context) ([]BudgetConfiguration, bool) {
	if m.Budgets.IsNull() || m.Budgets.IsUnknown() {
		return nil, false
	}
	var v []BudgetConfiguration
	d := m.Budgets.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetBudgets sets the value of the Budgets field in ListBudgetConfigurationsResponse.
func (m *ListBudgetConfigurationsResponse) SetBudgets(ctx context.Context, v []BudgetConfiguration) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["budgets"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Budgets = types.ListValueMust(t, vs)
}

type ListBudgetPoliciesRequest struct {
	// A filter to apply to the list of policies.
	FilterBy types.Object `tfsdk:"-"`
	// The maximum number of budget policies to return. If unspecified, at most
	// 100 budget policies will be returned. The maximum value is 1000; values
	// above 1000 will be coerced to 1000.
	PageSize types.Int64 `tfsdk:"-"`
	// A page token, received from a previous `ListBudgetPolicies` call. Provide
	// this to retrieve the subsequent page. If unspecified, the first page will
	// be returned.
	//
	// When paginating, all other parameters provided to `ListBudgetPolicies`
	// must match the call that provided the page token.
	PageToken types.String `tfsdk:"-"`
	// How to sort the returned policies. If unspecified, policies are sorted by
	// name in ascending order.
	SortSpec types.Object `tfsdk:"-"`
}

func (to *ListBudgetPoliciesRequest) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListBudgetPoliciesRequest) {
	if !from.FilterBy.IsNull() && !from.FilterBy.IsUnknown() {
		if toFilterBy, ok := to.GetFilterBy(ctx); ok {
			if fromFilterBy, ok := from.GetFilterBy(ctx); ok {
				// Recursively sync the fields of FilterBy
				toFilterBy.SyncFieldsDuringCreateOrUpdate(ctx, fromFilterBy)
				to.SetFilterBy(ctx, toFilterBy)
			}
		}
	}
	if !from.SortSpec.IsNull() && !from.SortSpec.IsUnknown() {
		if toSortSpec, ok := to.GetSortSpec(ctx); ok {
			if fromSortSpec, ok := from.GetSortSpec(ctx); ok {
				// Recursively sync the fields of SortSpec
				toSortSpec.SyncFieldsDuringCreateOrUpdate(ctx, fromSortSpec)
				to.SetSortSpec(ctx, toSortSpec)
			}
		}
	}
}

func (to *ListBudgetPoliciesRequest) SyncFieldsDuringRead(ctx context.Context, from ListBudgetPoliciesRequest) {
	if !from.FilterBy.IsNull() && !from.FilterBy.IsUnknown() {
		if toFilterBy, ok := to.GetFilterBy(ctx); ok {
			if fromFilterBy, ok := from.GetFilterBy(ctx); ok {
				toFilterBy.SyncFieldsDuringRead(ctx, fromFilterBy)
				to.SetFilterBy(ctx, toFilterBy)
			}
		}
	}
	if !from.SortSpec.IsNull() && !from.SortSpec.IsUnknown() {
		if toSortSpec, ok := to.GetSortSpec(ctx); ok {
			if fromSortSpec, ok := from.GetSortSpec(ctx); ok {
				toSortSpec.SyncFieldsDuringRead(ctx, fromSortSpec)
				to.SetSortSpec(ctx, toSortSpec)
			}
		}
	}
}

func (m ListBudgetPoliciesRequest) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["account_id"] = attrs["account_id"].SetRequired()
	attrs["page_size"] = attrs["page_size"].SetOptional()
	attrs["page_token"] = attrs["page_token"].SetOptional()
	attrs["filter_by"] = attrs["filter_by"].SetOptional()
	attrs["sort_spec"] = attrs["sort_spec"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListBudgetPoliciesRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListBudgetPoliciesRequest) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"filter_by": reflect.TypeFor[Filter](),
		"sort_spec": reflect.TypeFor[SortSpec](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListBudgetPoliciesRequest
// only implements ToObjectValue() and Type().
func (m ListBudgetPoliciesRequest) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"filter_by":  m.FilterBy,
			"page_size":  m.PageSize,
			"page_token": m.PageToken,
			"sort_spec":  m.SortSpec,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListBudgetPoliciesRequest) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"filter_by":  Filter{}.Type(ctx),
			"page_size":  types.Int64Type,
			"page_token": types.StringType,
			"sort_spec":  SortSpec{}.Type(ctx),
		},
	}
}

// GetFilterBy returns the value of the FilterBy field in ListBudgetPoliciesRequest as
// a Filter value.
// If the field is unknown or null, the boolean return value is false.
func (m *ListBudgetPoliciesRequest) GetFilterBy(ctx context.Context) (Filter, bool) {
	var e Filter
	if m.FilterBy.IsNull() || m.FilterBy.IsUnknown() {
		return e, false
	}
	var v Filter
	d := m.FilterBy.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetFilterBy sets the value of the FilterBy field in ListBudgetPoliciesRequest.
func (m *ListBudgetPoliciesRequest) SetFilterBy(ctx context.Context, v Filter) {
	vs := v.ToObjectValue(ctx)
	m.FilterBy = vs
}

// GetSortSpec returns the value of the SortSpec field in ListBudgetPoliciesRequest as
// a SortSpec value.
// If the field is unknown or null, the boolean return value is false.
func (m *ListBudgetPoliciesRequest) GetSortSpec(ctx context.Context) (SortSpec, bool) {
	var e SortSpec
	if m.SortSpec.IsNull() || m.SortSpec.IsUnknown() {
		return e, false
	}
	var v SortSpec
	d := m.SortSpec.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetSortSpec sets the value of the SortSpec field in ListBudgetPoliciesRequest.
func (m *ListBudgetPoliciesRequest) SetSortSpec(ctx context.Context, v SortSpec) {
	vs := v.ToObjectValue(ctx)
	m.SortSpec = vs
}

// A list of policies.
type ListBudgetPoliciesResponse struct {
	// A token that can be sent as `page_token` to retrieve the next page. If
	// this field is omitted, there are no subsequent pages.
	NextPageToken types.String `tfsdk:"next_page_token"`

	Policies types.List `tfsdk:"policies"`
	// A token that can be sent as `page_token` to retrieve the previous page.
	// In this field is omitted, there are no previous pages.
	PreviousPageToken types.String `tfsdk:"previous_page_token"`
}

func (to *ListBudgetPoliciesResponse) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListBudgetPoliciesResponse) {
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

func (to *ListBudgetPoliciesResponse) SyncFieldsDuringRead(ctx context.Context, from ListBudgetPoliciesResponse) {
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

func (m ListBudgetPoliciesResponse) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["next_page_token"] = attrs["next_page_token"].SetOptional()
	attrs["policies"] = attrs["policies"].SetOptional()
	attrs["previous_page_token"] = attrs["previous_page_token"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListBudgetPoliciesResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListBudgetPoliciesResponse) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"policies": reflect.TypeFor[BudgetPolicy](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListBudgetPoliciesResponse
// only implements ToObjectValue() and Type().
func (m ListBudgetPoliciesResponse) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"next_page_token":     m.NextPageToken,
			"policies":            m.Policies,
			"previous_page_token": m.PreviousPageToken,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListBudgetPoliciesResponse) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"next_page_token": types.StringType,
			"policies": basetypes.ListType{
				ElemType: BudgetPolicy{}.Type(ctx),
			},
			"previous_page_token": types.StringType,
		},
	}
}

// GetPolicies returns the value of the Policies field in ListBudgetPoliciesResponse as
// a slice of BudgetPolicy values.
// If the field is unknown or null, the boolean return value is false.
func (m *ListBudgetPoliciesResponse) GetPolicies(ctx context.Context) ([]BudgetPolicy, bool) {
	if m.Policies.IsNull() || m.Policies.IsUnknown() {
		return nil, false
	}
	var v []BudgetPolicy
	d := m.Policies.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetPolicies sets the value of the Policies field in ListBudgetPoliciesResponse.
func (m *ListBudgetPoliciesResponse) SetPolicies(ctx context.Context, v []BudgetPolicy) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["policies"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Policies = types.ListValueMust(t, vs)
}

type ListBudgetSpendStatusesRequest struct {
	// A filter expression that narrows the returned budgets by workspace. Only
	// `workspace_id` is supported, in lower case with numeric workspace IDs,
	// for example `workspace_id = 123` or `workspace_id IN (123, 456)`. Matches
	// budgets that apply to any of the listed workspaces, including budgets
	// that apply to all workspaces. Any other expression, such as an empty `IN
	// ()` list, fails with INVALID_PARAMETER_VALUE. If empty, returns every
	// budget in the account that has a blocking threshold.
	Filter types.String `tfsdk:"-"`
	// The maximum number of spend statuses to return per page. If unspecified
	// or 0, at most 100 are returned. The maximum value is 100; values above
	// 100 are coerced to 100. Negative values fail with
	// INVALID_PARAMETER_VALUE. The server may return fewer results than
	// requested, including zero, even when more pages remain; page until
	// `next_page_token` is absent.
	PageSize types.Int64 `tfsdk:"-"`
	// A page token from a previous `ListBudgetSpendStatuses` response, used to
	// fetch the next page. Requests the first page if absent. All other request
	// parameters except `page_size` must match the request that returned the
	// token; otherwise the request fails with INVALID_PARAMETER_VALUE.
	PageToken types.String `tfsdk:"-"`
	// The parent account whose budget spend statuses to list, of the form
	// `accounts/{account_id}`.
	Parent types.String `tfsdk:"-"`
}

func (to *ListBudgetSpendStatusesRequest) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListBudgetSpendStatusesRequest) {
}

func (to *ListBudgetSpendStatusesRequest) SyncFieldsDuringRead(ctx context.Context, from ListBudgetSpendStatusesRequest) {
}

func (m ListBudgetSpendStatusesRequest) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["parent"] = attrs["parent"].SetRequired()
	attrs["page_token"] = attrs["page_token"].SetOptional()
	attrs["page_size"] = attrs["page_size"].SetOptional()
	attrs["filter"] = attrs["filter"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListBudgetSpendStatusesRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListBudgetSpendStatusesRequest) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListBudgetSpendStatusesRequest
// only implements ToObjectValue() and Type().
func (m ListBudgetSpendStatusesRequest) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"filter":     m.Filter,
			"page_size":  m.PageSize,
			"page_token": m.PageToken,
			"parent":     m.Parent,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListBudgetSpendStatusesRequest) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"filter":     types.StringType,
			"page_size":  types.Int64Type,
			"page_token": types.StringType,
			"parent":     types.StringType,
		},
	}
}

// Response for ListBudgetSpendStatuses.
type ListBudgetSpendStatusesResponse struct {
	// The calling user's spend status, one entry per returned budget.
	BudgetSpendStatuses types.List `tfsdk:"budget_spend_statuses"`
	// Token to pass as `page_token` to retrieve the next page. Absent when
	// there are no more results. A page can contain fewer results than
	// `page_size`, or none, while this token is still set, so keep paging until
	// it's absent.
	NextPageToken types.String `tfsdk:"next_page_token"`
}

func (to *ListBudgetSpendStatusesResponse) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListBudgetSpendStatusesResponse) {
	if !from.BudgetSpendStatuses.IsNull() && !from.BudgetSpendStatuses.IsUnknown() && to.BudgetSpendStatuses.IsNull() && len(from.BudgetSpendStatuses.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for BudgetSpendStatuses, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.BudgetSpendStatuses = from.BudgetSpendStatuses
	}
	if !from.BudgetSpendStatuses.IsNull() && !from.BudgetSpendStatuses.IsUnknown() {
		if toBudgetSpendStatuses, ok := to.GetBudgetSpendStatuses(ctx); ok {
			if fromBudgetSpendStatuses, ok := from.GetBudgetSpendStatuses(ctx); ok {
				// Recursively sync the fields of each BudgetSpendStatuses element by position.
				for i := range toBudgetSpendStatuses {
					if i < len(fromBudgetSpendStatuses) {
						toBudgetSpendStatuses[i].SyncFieldsDuringCreateOrUpdate(ctx, fromBudgetSpendStatuses[i])
					}
				}
				to.SetBudgetSpendStatuses(ctx, toBudgetSpendStatuses)
			}
		}
	}
}

func (to *ListBudgetSpendStatusesResponse) SyncFieldsDuringRead(ctx context.Context, from ListBudgetSpendStatusesResponse) {
	if !from.BudgetSpendStatuses.IsNull() && !from.BudgetSpendStatuses.IsUnknown() && to.BudgetSpendStatuses.IsNull() && len(from.BudgetSpendStatuses.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for BudgetSpendStatuses, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.BudgetSpendStatuses = from.BudgetSpendStatuses
	}
	if !from.BudgetSpendStatuses.IsNull() && !from.BudgetSpendStatuses.IsUnknown() {
		if toBudgetSpendStatuses, ok := to.GetBudgetSpendStatuses(ctx); ok {
			if fromBudgetSpendStatuses, ok := from.GetBudgetSpendStatuses(ctx); ok {
				for i := range toBudgetSpendStatuses {
					if i < len(fromBudgetSpendStatuses) {
						toBudgetSpendStatuses[i].SyncFieldsDuringRead(ctx, fromBudgetSpendStatuses[i])
					}
				}
				to.SetBudgetSpendStatuses(ctx, toBudgetSpendStatuses)
			}
		}
	}
}

func (m ListBudgetSpendStatusesResponse) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["budget_spend_statuses"] = attrs["budget_spend_statuses"].SetOptional()
	attrs["next_page_token"] = attrs["next_page_token"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListBudgetSpendStatusesResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListBudgetSpendStatusesResponse) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"budget_spend_statuses": reflect.TypeFor[BudgetSpendStatus](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListBudgetSpendStatusesResponse
// only implements ToObjectValue() and Type().
func (m ListBudgetSpendStatusesResponse) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"budget_spend_statuses": m.BudgetSpendStatuses,
			"next_page_token":       m.NextPageToken,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListBudgetSpendStatusesResponse) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"budget_spend_statuses": basetypes.ListType{
				ElemType: BudgetSpendStatus{}.Type(ctx),
			},
			"next_page_token": types.StringType,
		},
	}
}

// GetBudgetSpendStatuses returns the value of the BudgetSpendStatuses field in ListBudgetSpendStatusesResponse as
// a slice of BudgetSpendStatus values.
// If the field is unknown or null, the boolean return value is false.
func (m *ListBudgetSpendStatusesResponse) GetBudgetSpendStatuses(ctx context.Context) ([]BudgetSpendStatus, bool) {
	if m.BudgetSpendStatuses.IsNull() || m.BudgetSpendStatuses.IsUnknown() {
		return nil, false
	}
	var v []BudgetSpendStatus
	d := m.BudgetSpendStatuses.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetBudgetSpendStatuses sets the value of the BudgetSpendStatuses field in ListBudgetSpendStatusesResponse.
func (m *ListBudgetSpendStatusesResponse) SetBudgetSpendStatuses(ctx context.Context, v []BudgetSpendStatus) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["budget_spend_statuses"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.BudgetSpendStatuses = types.ListValueMust(t, vs)
}

type ListLogDeliveryRequest struct {
	// The Credentials id to filter the search results with
	CredentialsId types.String `tfsdk:"-"`
	// A page token received from a previous get all budget configurations call.
	// This token can be used to retrieve the subsequent page. Requests first
	// page if absent.
	PageToken types.String `tfsdk:"-"`
	// The log delivery status to filter the search results with
	Status types.String `tfsdk:"-"`
	// The Storage Configuration id to filter the search results with
	StorageConfigurationId types.String `tfsdk:"-"`
}

func (to *ListLogDeliveryRequest) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListLogDeliveryRequest) {
}

func (to *ListLogDeliveryRequest) SyncFieldsDuringRead(ctx context.Context, from ListLogDeliveryRequest) {
}

func (m ListLogDeliveryRequest) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["account_id"] = attrs["account_id"].SetRequired()
	attrs["credentials_id"] = attrs["credentials_id"].SetOptional()
	attrs["storage_configuration_id"] = attrs["storage_configuration_id"].SetOptional()
	attrs["status"] = attrs["status"].SetOptional()
	attrs["page_token"] = attrs["page_token"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListLogDeliveryRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListLogDeliveryRequest) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListLogDeliveryRequest
// only implements ToObjectValue() and Type().
func (m ListLogDeliveryRequest) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"credentials_id":           m.CredentialsId,
			"page_token":               m.PageToken,
			"status":                   m.Status,
			"storage_configuration_id": m.StorageConfigurationId,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListLogDeliveryRequest) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"credentials_id":           types.StringType,
			"page_token":               types.StringType,
			"status":                   types.StringType,
			"storage_configuration_id": types.StringType,
		},
	}
}

// * Log Delivery Configuration
type LogDeliveryConfiguration struct {
	// Databricks account ID.
	AccountId types.String `tfsdk:"account_id"`
	// The unique UUID of log delivery configuration
	ConfigId types.String `tfsdk:"config_id"`
	// The optional human-readable name of the log delivery configuration.
	// Defaults to empty.
	ConfigName types.String `tfsdk:"config_name"`
	// Time in epoch milliseconds when the log delivery configuration was
	// created.
	CreationTime types.Int64 `tfsdk:"creation_time"`
	// The ID for a method:credentials/create that represents the AWS IAM role
	// with policy and trust relationship as described in the main billable
	// usage documentation page. See [Configure billable usage delivery].
	//
	// [Configure billable usage delivery]: https://docs.databricks.com/administration-guide/account-settings/billable-usage-delivery.html
	CredentialsId types.String `tfsdk:"credentials_id"`
	// The optional delivery path prefix within Amazon S3 storage. Defaults to
	// empty, which means that logs are delivered to the root of the bucket.
	// This must be a valid S3 object key. This must not start or end with a
	// slash character.
	DeliveryPathPrefix types.String `tfsdk:"delivery_path_prefix"`
	// This field applies only if log_type is BILLABLE_USAGE. This is the
	// optional start month and year for delivery, specified in YYYY-MM format.
	// Defaults to current year and month. BILLABLE_USAGE logs are not available
	// for usage before March 2019 (2019-03).
	DeliveryStartTime types.String `tfsdk:"delivery_start_time"`
	// The LogDeliveryStatus of this log delivery configuration
	LogDeliveryStatus types.Object `tfsdk:"log_delivery_status"`
	// Log delivery type. Supported values are: * `BILLABLE_USAGE` — Configure
	// [billable usage log delivery]. For the CSV schema, see the [View billable
	// usage]. * `AUDIT_LOGS` — Configure [audit log delivery]. For the JSON
	// schema, see [Configure audit logging]
	//
	// [Configure audit logging]: https://docs.databricks.com/administration-guide/account-settings/audit-logs.html
	// [View billable usage]: https://docs.databricks.com/administration-guide/account-settings/usage.html
	// [audit log delivery]: https://docs.databricks.com/administration-guide/account-settings/audit-logs.html
	// [billable usage log delivery]: https://docs.databricks.com/administration-guide/account-settings/billable-usage-delivery.html
	LogType types.String `tfsdk:"log_type"`
	// The file type of log delivery. * If `log_type` is `BILLABLE_USAGE`, this
	// value must be `CSV`. Only the CSV (comma-separated values) format is
	// supported. For the schema, see the [View billable usage] * If `log_type`
	// is `AUDIT_LOGS`, this value must be `JSON`. Only the JSON (JavaScript
	// Object Notation) format is supported. For the schema, see the
	// [Configuring audit logs].
	//
	// [Configuring audit logs]: https://docs.databricks.com/administration-guide/account-settings/audit-logs.html
	// [View billable usage]: https://docs.databricks.com/administration-guide/account-settings/usage.html
	OutputFormat types.String `tfsdk:"output_format"`
	// Status of log delivery configuration. Set to `ENABLED` (enabled) or
	// `DISABLED` (disabled). Defaults to `ENABLED`. You can [enable or disable
	// the configuration](#operation/patch-log-delivery-config-status) later.
	// Deletion of a configuration is not supported, so disable a log delivery
	// configuration that is no longer needed.
	Status types.String `tfsdk:"status"`
	// The ID for a method:storage/create that represents the S3 bucket with
	// bucket policy as described in the main billable usage documentation page.
	// See [Configure billable usage delivery].
	//
	// [Configure billable usage delivery]: https://docs.databricks.com/administration-guide/account-settings/billable-usage-delivery.html
	StorageConfigurationId types.String `tfsdk:"storage_configuration_id"`
	// Time in epoch milliseconds when the log delivery configuration was
	// updated.
	UpdateTime types.Int64 `tfsdk:"update_time"`
	// Optional filter that specifies workspace IDs to deliver logs for. By
	// default the workspace filter is empty and log delivery applies at the
	// account level, delivering workspace-level logs for all workspaces in your
	// account, plus account level logs. You can optionally set this field to an
	// array of workspace IDs (each one is an `int64`) to which log delivery
	// should apply, in which case only workspace-level logs relating to the
	// specified workspaces are delivered. If you plan to use different log
	// delivery configurations for different workspaces, set this field
	// explicitly. Be aware that delivery configurations mentioning specific
	// workspaces won't apply to new workspaces created in the future, and
	// delivery won't include account level logs. For some types of Databricks
	// deployments there is only one workspace per account ID, so this field is
	// unnecessary.
	WorkspaceIdsFilter types.List `tfsdk:"workspace_ids_filter"`
}

func (to *LogDeliveryConfiguration) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from LogDeliveryConfiguration) {
	if !from.LogDeliveryStatus.IsNull() && !from.LogDeliveryStatus.IsUnknown() {
		if toLogDeliveryStatus, ok := to.GetLogDeliveryStatus(ctx); ok {
			if fromLogDeliveryStatus, ok := from.GetLogDeliveryStatus(ctx); ok {
				// Recursively sync the fields of LogDeliveryStatus
				toLogDeliveryStatus.SyncFieldsDuringCreateOrUpdate(ctx, fromLogDeliveryStatus)
				to.SetLogDeliveryStatus(ctx, toLogDeliveryStatus)
			}
		}
	}
	if !from.WorkspaceIdsFilter.IsNull() && !from.WorkspaceIdsFilter.IsUnknown() && to.WorkspaceIdsFilter.IsNull() && len(from.WorkspaceIdsFilter.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for WorkspaceIdsFilter, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.WorkspaceIdsFilter = from.WorkspaceIdsFilter
	}
}

func (to *LogDeliveryConfiguration) SyncFieldsDuringRead(ctx context.Context, from LogDeliveryConfiguration) {
	if !from.LogDeliveryStatus.IsNull() && !from.LogDeliveryStatus.IsUnknown() {
		if toLogDeliveryStatus, ok := to.GetLogDeliveryStatus(ctx); ok {
			if fromLogDeliveryStatus, ok := from.GetLogDeliveryStatus(ctx); ok {
				toLogDeliveryStatus.SyncFieldsDuringRead(ctx, fromLogDeliveryStatus)
				to.SetLogDeliveryStatus(ctx, toLogDeliveryStatus)
			}
		}
	}
	if !from.WorkspaceIdsFilter.IsNull() && !from.WorkspaceIdsFilter.IsUnknown() && to.WorkspaceIdsFilter.IsNull() && len(from.WorkspaceIdsFilter.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for WorkspaceIdsFilter, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.WorkspaceIdsFilter = from.WorkspaceIdsFilter
	}
}

func (m LogDeliveryConfiguration) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["account_id"] = attrs["account_id"].SetRequired()
	attrs["config_id"] = attrs["config_id"].SetOptional()
	attrs["config_name"] = attrs["config_name"].SetOptional()
	attrs["creation_time"] = attrs["creation_time"].SetOptional()
	attrs["credentials_id"] = attrs["credentials_id"].SetRequired()
	attrs["delivery_path_prefix"] = attrs["delivery_path_prefix"].SetOptional()
	attrs["delivery_start_time"] = attrs["delivery_start_time"].SetOptional()
	attrs["log_delivery_status"] = attrs["log_delivery_status"].SetOptional()
	attrs["log_type"] = attrs["log_type"].SetRequired()
	attrs["output_format"] = attrs["output_format"].SetRequired()
	attrs["status"] = attrs["status"].SetOptional()
	attrs["storage_configuration_id"] = attrs["storage_configuration_id"].SetRequired()
	attrs["update_time"] = attrs["update_time"].SetOptional()
	attrs["workspace_ids_filter"] = attrs["workspace_ids_filter"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in LogDeliveryConfiguration.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m LogDeliveryConfiguration) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"log_delivery_status":  reflect.TypeFor[LogDeliveryStatus](),
		"workspace_ids_filter": reflect.TypeFor[types.Int64](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, LogDeliveryConfiguration
// only implements ToObjectValue() and Type().
func (m LogDeliveryConfiguration) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"account_id":               m.AccountId,
			"config_id":                m.ConfigId,
			"config_name":              m.ConfigName,
			"creation_time":            m.CreationTime,
			"credentials_id":           m.CredentialsId,
			"delivery_path_prefix":     m.DeliveryPathPrefix,
			"delivery_start_time":      m.DeliveryStartTime,
			"log_delivery_status":      m.LogDeliveryStatus,
			"log_type":                 m.LogType,
			"output_format":            m.OutputFormat,
			"status":                   m.Status,
			"storage_configuration_id": m.StorageConfigurationId,
			"update_time":              m.UpdateTime,
			"workspace_ids_filter":     m.WorkspaceIdsFilter,
		})
}

// Type implements basetypes.ObjectValuable.
func (m LogDeliveryConfiguration) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"account_id":               types.StringType,
			"config_id":                types.StringType,
			"config_name":              types.StringType,
			"creation_time":            types.Int64Type,
			"credentials_id":           types.StringType,
			"delivery_path_prefix":     types.StringType,
			"delivery_start_time":      types.StringType,
			"log_delivery_status":      LogDeliveryStatus{}.Type(ctx),
			"log_type":                 types.StringType,
			"output_format":            types.StringType,
			"status":                   types.StringType,
			"storage_configuration_id": types.StringType,
			"update_time":              types.Int64Type,
			"workspace_ids_filter": basetypes.ListType{
				ElemType: types.Int64Type,
			},
		},
	}
}

// GetLogDeliveryStatus returns the value of the LogDeliveryStatus field in LogDeliveryConfiguration as
// a LogDeliveryStatus value.
// If the field is unknown or null, the boolean return value is false.
func (m *LogDeliveryConfiguration) GetLogDeliveryStatus(ctx context.Context) (LogDeliveryStatus, bool) {
	var e LogDeliveryStatus
	if m.LogDeliveryStatus.IsNull() || m.LogDeliveryStatus.IsUnknown() {
		return e, false
	}
	var v LogDeliveryStatus
	d := m.LogDeliveryStatus.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetLogDeliveryStatus sets the value of the LogDeliveryStatus field in LogDeliveryConfiguration.
func (m *LogDeliveryConfiguration) SetLogDeliveryStatus(ctx context.Context, v LogDeliveryStatus) {
	vs := v.ToObjectValue(ctx)
	m.LogDeliveryStatus = vs
}

// GetWorkspaceIdsFilter returns the value of the WorkspaceIdsFilter field in LogDeliveryConfiguration as
// a slice of types.Int64 values.
// If the field is unknown or null, the boolean return value is false.
func (m *LogDeliveryConfiguration) GetWorkspaceIdsFilter(ctx context.Context) ([]types.Int64, bool) {
	if m.WorkspaceIdsFilter.IsNull() || m.WorkspaceIdsFilter.IsUnknown() {
		return nil, false
	}
	var v []types.Int64
	d := m.WorkspaceIdsFilter.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetWorkspaceIdsFilter sets the value of the WorkspaceIdsFilter field in LogDeliveryConfiguration.
func (m *LogDeliveryConfiguration) SetWorkspaceIdsFilter(ctx context.Context, v []types.Int64) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["workspace_ids_filter"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.WorkspaceIdsFilter = types.ListValueMust(t, vs)
}

type LogDeliveryStatus struct {
	// The UTC time for the latest log delivery attempt.
	LastAttemptTime types.String `tfsdk:"last_attempt_time"`
	// The UTC time for the latest successful log delivery.
	LastSuccessfulAttemptTime types.String `tfsdk:"last_successful_attempt_time"`
	// Informative message about the latest log delivery attempt. If the log
	// delivery fails with USER_FAILURE, error details will be provided for
	// fixing misconfigurations in cloud permissions.
	Message types.String `tfsdk:"message"`
	// Enum that describes the status. Possible values are: * `CREATED`: There
	// were no log delivery attempts since the config was created. *
	// `SUCCEEDED`: The latest attempt of log delivery has succeeded completely.
	// * `USER_FAILURE`: The latest attempt of log delivery failed because of
	// misconfiguration of customer provided permissions on role or storage. *
	// `SYSTEM_FAILURE`: The latest attempt of log delivery failed because of an
	// Databricks internal error. Contact support if it doesn't go away soon. *
	// `NOT_FOUND`: The log delivery status as the configuration has been
	// disabled since the release of this feature or there are no workspaces in
	// the account.
	Status types.String `tfsdk:"status"`
}

func (to *LogDeliveryStatus) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from LogDeliveryStatus) {
}

func (to *LogDeliveryStatus) SyncFieldsDuringRead(ctx context.Context, from LogDeliveryStatus) {
}

func (m LogDeliveryStatus) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["last_attempt_time"] = attrs["last_attempt_time"].SetOptional()
	attrs["last_successful_attempt_time"] = attrs["last_successful_attempt_time"].SetOptional()
	attrs["message"] = attrs["message"].SetRequired()
	attrs["status"] = attrs["status"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in LogDeliveryStatus.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m LogDeliveryStatus) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, LogDeliveryStatus
// only implements ToObjectValue() and Type().
func (m LogDeliveryStatus) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"last_attempt_time":            m.LastAttemptTime,
			"last_successful_attempt_time": m.LastSuccessfulAttemptTime,
			"message":                      m.Message,
			"status":                       m.Status,
		})
}

// Type implements basetypes.ObjectValuable.
func (m LogDeliveryStatus) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"last_attempt_time":            types.StringType,
			"last_successful_attempt_time": types.StringType,
			"message":                      types.StringType,
			"status":                       types.StringType,
		},
	}
}

type PatchStatusResponse struct {
}

func (to *PatchStatusResponse) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from PatchStatusResponse) {
}

func (to *PatchStatusResponse) SyncFieldsDuringRead(ctx context.Context, from PatchStatusResponse) {
}

func (m PatchStatusResponse) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in PatchStatusResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m PatchStatusResponse) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, PatchStatusResponse
// only implements ToObjectValue() and Type().
func (m PatchStatusResponse) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{})
}

// Type implements basetypes.ObjectValuable.
func (m PatchStatusResponse) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{},
	}
}

// Per-principal threshold override on a PER_USER alert: bumps the alert's
// quantity_threshold for one principal_id.
type PrincipalOverride struct {
	// Dollar amount that overrides the parent alert's quantity_threshold for
	// this principal.
	OverrideThreshold types.String `tfsdk:"override_threshold"`
	// Account-level principal id (user, group, or service principal).
	PrincipalId types.Int64 `tfsdk:"principal_id"`
}

func (to *PrincipalOverride) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from PrincipalOverride) {
}

func (to *PrincipalOverride) SyncFieldsDuringRead(ctx context.Context, from PrincipalOverride) {
}

func (m PrincipalOverride) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["override_threshold"] = attrs["override_threshold"].SetOptional()
	attrs["principal_id"] = attrs["principal_id"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in PrincipalOverride.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m PrincipalOverride) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, PrincipalOverride
// only implements ToObjectValue() and Type().
func (m PrincipalOverride) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"override_threshold": m.OverrideThreshold,
			"principal_id":       m.PrincipalId,
		})
}

// Type implements basetypes.ObjectValuable.
func (m PrincipalOverride) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"override_threshold": types.StringType,
			"principal_id":       types.Int64Type,
		},
	}
}

type SortSpec struct {
	// Whether to sort in descending order.
	Descending types.Bool `tfsdk:"descending"`
	// The field to sort by. If unspecified, policies are sorted by name.
	Field types.String `tfsdk:"field"`
}

func (to *SortSpec) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from SortSpec) {
}

func (to *SortSpec) SyncFieldsDuringRead(ctx context.Context, from SortSpec) {
}

func (m SortSpec) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["descending"] = attrs["descending"].SetOptional()
	attrs["field"] = attrs["field"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in SortSpec.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m SortSpec) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, SortSpec
// only implements ToObjectValue() and Type().
func (m SortSpec) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"descending": m.Descending,
			"field":      m.Field,
		})
}

// Type implements basetypes.ObjectValuable.
func (m SortSpec) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"descending": types.BoolType,
			"field":      types.StringType,
		},
	}
}

// A budget tracks the spend of your account, or of the workspaces and custom
// tags selected by its filter, against one or more alert thresholds. Spend is
// measured in US dollars at list price. For an overview, see
// https://docs.databricks.com/en/admin/account-settings/budgets.html.
type UpdateBudgetConfigurationBudget struct {
	// Databricks account ID.
	AccountId types.String `tfsdk:"account_id"`
	// Alerts to configure when this budget is in a triggered state. Budgets
	// must have at least one alert configuration. A budget can have up to four
	// shared alerts per time period, each with a unique `quantity_threshold`.
	// Budgets with `resource_type` set to
	// `BUDGET_RESOURCE_TYPE_UNITY_AI_GATEWAY` can also use per-user alerts,
	// with optional `principal_overrides`. These budgets can have at most one
	// per-user alert per time period, and can use shared alerts, a per-user
	// alert, or both. The `BLOCK_USAGE` action is only supported on budgets
	// with `resource_type` set to `BUDGET_RESOURCE_TYPE_UNITY_AI_GATEWAY`. At
	// most one shared alert per time period can have a `BLOCK_USAGE` action,
	// and it must be the shared alert with the highest threshold in that
	// period.
	AlertConfigurations types.List `tfsdk:"alert_configurations"`
	// Databricks budget configuration ID.
	BudgetConfigurationId types.String `tfsdk:"budget_configuration_id"`
	// Human-readable name of budget configuration. Max Length: 128
	DisplayName types.String `tfsdk:"display_name"`
	// Configured filters for this budget. These are applied to your account's
	// usage to limit the scope of what is considered for this budget. Leave
	// empty to include all usage for this account. All provided filters must be
	// matched for usage to be included. The filter cannot be changed after the
	// budget is created. To change it, delete the budget and create a new one.
	Filter types.Object `tfsdk:"filter"`
	// Whether this budget tracks external pass-through spend (third-party costs
	// billed through a Databricks product) in addition to internal Databricks
	// spend. Only applicable to Unity Gateway budgets, i.e. when
	// `resource_type` is `BUDGET_RESOURCE_TYPE_UNITY_AI_GATEWAY`. This field is
	// immutable after create.
	IncludeExternalSpend types.Bool `tfsdk:"include_external_spend"`
	// The resource scope for this budget. Determines whether the budget tracks
	// all resources or a specific resource.
	ResourceType types.String `tfsdk:"resource_type"`
}

func (to *UpdateBudgetConfigurationBudget) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from UpdateBudgetConfigurationBudget) {
	if !from.AlertConfigurations.IsNull() && !from.AlertConfigurations.IsUnknown() && to.AlertConfigurations.IsNull() && len(from.AlertConfigurations.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for AlertConfigurations, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.AlertConfigurations = from.AlertConfigurations
	}
	if !from.AlertConfigurations.IsNull() && !from.AlertConfigurations.IsUnknown() {
		if toAlertConfigurations, ok := to.GetAlertConfigurations(ctx); ok {
			if fromAlertConfigurations, ok := from.GetAlertConfigurations(ctx); ok {
				// Recursively sync the fields of each AlertConfigurations element by position.
				for i := range toAlertConfigurations {
					if i < len(fromAlertConfigurations) {
						toAlertConfigurations[i].SyncFieldsDuringCreateOrUpdate(ctx, fromAlertConfigurations[i])
					}
				}
				to.SetAlertConfigurations(ctx, toAlertConfigurations)
			}
		}
	}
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

func (to *UpdateBudgetConfigurationBudget) SyncFieldsDuringRead(ctx context.Context, from UpdateBudgetConfigurationBudget) {
	if !from.AlertConfigurations.IsNull() && !from.AlertConfigurations.IsUnknown() && to.AlertConfigurations.IsNull() && len(from.AlertConfigurations.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for AlertConfigurations, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.AlertConfigurations = from.AlertConfigurations
	}
	if !from.AlertConfigurations.IsNull() && !from.AlertConfigurations.IsUnknown() {
		if toAlertConfigurations, ok := to.GetAlertConfigurations(ctx); ok {
			if fromAlertConfigurations, ok := from.GetAlertConfigurations(ctx); ok {
				for i := range toAlertConfigurations {
					if i < len(fromAlertConfigurations) {
						toAlertConfigurations[i].SyncFieldsDuringRead(ctx, fromAlertConfigurations[i])
					}
				}
				to.SetAlertConfigurations(ctx, toAlertConfigurations)
			}
		}
	}
	if !from.Filter.IsNull() && !from.Filter.IsUnknown() {
		if toFilter, ok := to.GetFilter(ctx); ok {
			if fromFilter, ok := from.GetFilter(ctx); ok {
				toFilter.SyncFieldsDuringRead(ctx, fromFilter)
				to.SetFilter(ctx, toFilter)
			}
		}
	}
}

func (m UpdateBudgetConfigurationBudget) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["account_id"] = attrs["account_id"].SetOptional()
	attrs["alert_configurations"] = attrs["alert_configurations"].SetOptional()
	attrs["budget_configuration_id"] = attrs["budget_configuration_id"].SetOptional()
	attrs["display_name"] = attrs["display_name"].SetOptional()
	attrs["filter"] = attrs["filter"].SetOptional()
	attrs["include_external_spend"] = attrs["include_external_spend"].SetOptional()
	attrs["resource_type"] = attrs["resource_type"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in UpdateBudgetConfigurationBudget.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m UpdateBudgetConfigurationBudget) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"alert_configurations": reflect.TypeFor[AlertConfiguration](),
		"filter":               reflect.TypeFor[BudgetConfigurationFilter](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, UpdateBudgetConfigurationBudget
// only implements ToObjectValue() and Type().
func (m UpdateBudgetConfigurationBudget) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"account_id":              m.AccountId,
			"alert_configurations":    m.AlertConfigurations,
			"budget_configuration_id": m.BudgetConfigurationId,
			"display_name":            m.DisplayName,
			"filter":                  m.Filter,
			"include_external_spend":  m.IncludeExternalSpend,
			"resource_type":           m.ResourceType,
		})
}

// Type implements basetypes.ObjectValuable.
func (m UpdateBudgetConfigurationBudget) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"account_id": types.StringType,
			"alert_configurations": basetypes.ListType{
				ElemType: AlertConfiguration{}.Type(ctx),
			},
			"budget_configuration_id": types.StringType,
			"display_name":            types.StringType,
			"filter":                  BudgetConfigurationFilter{}.Type(ctx),
			"include_external_spend":  types.BoolType,
			"resource_type":           types.StringType,
		},
	}
}

// GetAlertConfigurations returns the value of the AlertConfigurations field in UpdateBudgetConfigurationBudget as
// a slice of AlertConfiguration values.
// If the field is unknown or null, the boolean return value is false.
func (m *UpdateBudgetConfigurationBudget) GetAlertConfigurations(ctx context.Context) ([]AlertConfiguration, bool) {
	if m.AlertConfigurations.IsNull() || m.AlertConfigurations.IsUnknown() {
		return nil, false
	}
	var v []AlertConfiguration
	d := m.AlertConfigurations.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetAlertConfigurations sets the value of the AlertConfigurations field in UpdateBudgetConfigurationBudget.
func (m *UpdateBudgetConfigurationBudget) SetAlertConfigurations(ctx context.Context, v []AlertConfiguration) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["alert_configurations"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.AlertConfigurations = types.ListValueMust(t, vs)
}

// GetFilter returns the value of the Filter field in UpdateBudgetConfigurationBudget as
// a BudgetConfigurationFilter value.
// If the field is unknown or null, the boolean return value is false.
func (m *UpdateBudgetConfigurationBudget) GetFilter(ctx context.Context) (BudgetConfigurationFilter, bool) {
	var e BudgetConfigurationFilter
	if m.Filter.IsNull() || m.Filter.IsUnknown() {
		return e, false
	}
	var v BudgetConfigurationFilter
	d := m.Filter.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetFilter sets the value of the Filter field in UpdateBudgetConfigurationBudget.
func (m *UpdateBudgetConfigurationBudget) SetFilter(ctx context.Context, v BudgetConfigurationFilter) {
	vs := v.ToObjectValue(ctx)
	m.Filter = vs
}

type UpdateBudgetConfigurationRequest struct {
	// The updated budget. This will overwrite the budget specified by the
	// budget ID. Alerts and actions are matched by ID: those omitted from the
	// request are removed, and those without an ID are created.
	Budget types.Object `tfsdk:"budget"`
	// The Databricks budget configuration ID.
	BudgetId types.String `tfsdk:"-"`
}

func (to *UpdateBudgetConfigurationRequest) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from UpdateBudgetConfigurationRequest) {
	if !from.Budget.IsNull() && !from.Budget.IsUnknown() {
		if toBudget, ok := to.GetBudget(ctx); ok {
			if fromBudget, ok := from.GetBudget(ctx); ok {
				// Recursively sync the fields of Budget
				toBudget.SyncFieldsDuringCreateOrUpdate(ctx, fromBudget)
				to.SetBudget(ctx, toBudget)
			}
		}
	}
}

func (to *UpdateBudgetConfigurationRequest) SyncFieldsDuringRead(ctx context.Context, from UpdateBudgetConfigurationRequest) {
	if !from.Budget.IsNull() && !from.Budget.IsUnknown() {
		if toBudget, ok := to.GetBudget(ctx); ok {
			if fromBudget, ok := from.GetBudget(ctx); ok {
				toBudget.SyncFieldsDuringRead(ctx, fromBudget)
				to.SetBudget(ctx, toBudget)
			}
		}
	}
}

func (m UpdateBudgetConfigurationRequest) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["budget"] = attrs["budget"].SetRequired()
	attrs["account_id"] = attrs["account_id"].SetRequired()
	attrs["budget_id"] = attrs["budget_id"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in UpdateBudgetConfigurationRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m UpdateBudgetConfigurationRequest) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"budget": reflect.TypeFor[UpdateBudgetConfigurationBudget](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, UpdateBudgetConfigurationRequest
// only implements ToObjectValue() and Type().
func (m UpdateBudgetConfigurationRequest) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"budget":    m.Budget,
			"budget_id": m.BudgetId,
		})
}

// Type implements basetypes.ObjectValuable.
func (m UpdateBudgetConfigurationRequest) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"budget":    UpdateBudgetConfigurationBudget{}.Type(ctx),
			"budget_id": types.StringType,
		},
	}
}

// GetBudget returns the value of the Budget field in UpdateBudgetConfigurationRequest as
// a UpdateBudgetConfigurationBudget value.
// If the field is unknown or null, the boolean return value is false.
func (m *UpdateBudgetConfigurationRequest) GetBudget(ctx context.Context) (UpdateBudgetConfigurationBudget, bool) {
	var e UpdateBudgetConfigurationBudget
	if m.Budget.IsNull() || m.Budget.IsUnknown() {
		return e, false
	}
	var v UpdateBudgetConfigurationBudget
	d := m.Budget.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetBudget sets the value of the Budget field in UpdateBudgetConfigurationRequest.
func (m *UpdateBudgetConfigurationRequest) SetBudget(ctx context.Context, v UpdateBudgetConfigurationBudget) {
	vs := v.ToObjectValue(ctx)
	m.Budget = vs
}

type UpdateBudgetConfigurationResponse struct {
	// The updated budget.
	Budget types.Object `tfsdk:"budget"`
}

func (to *UpdateBudgetConfigurationResponse) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from UpdateBudgetConfigurationResponse) {
	if !from.Budget.IsNull() && !from.Budget.IsUnknown() {
		if toBudget, ok := to.GetBudget(ctx); ok {
			if fromBudget, ok := from.GetBudget(ctx); ok {
				// Recursively sync the fields of Budget
				toBudget.SyncFieldsDuringCreateOrUpdate(ctx, fromBudget)
				to.SetBudget(ctx, toBudget)
			}
		}
	}
}

func (to *UpdateBudgetConfigurationResponse) SyncFieldsDuringRead(ctx context.Context, from UpdateBudgetConfigurationResponse) {
	if !from.Budget.IsNull() && !from.Budget.IsUnknown() {
		if toBudget, ok := to.GetBudget(ctx); ok {
			if fromBudget, ok := from.GetBudget(ctx); ok {
				toBudget.SyncFieldsDuringRead(ctx, fromBudget)
				to.SetBudget(ctx, toBudget)
			}
		}
	}
}

func (m UpdateBudgetConfigurationResponse) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["budget"] = attrs["budget"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in UpdateBudgetConfigurationResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m UpdateBudgetConfigurationResponse) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"budget": reflect.TypeFor[BudgetConfiguration](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, UpdateBudgetConfigurationResponse
// only implements ToObjectValue() and Type().
func (m UpdateBudgetConfigurationResponse) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"budget": m.Budget,
		})
}

// Type implements basetypes.ObjectValuable.
func (m UpdateBudgetConfigurationResponse) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"budget": BudgetConfiguration{}.Type(ctx),
		},
	}
}

// GetBudget returns the value of the Budget field in UpdateBudgetConfigurationResponse as
// a BudgetConfiguration value.
// If the field is unknown or null, the boolean return value is false.
func (m *UpdateBudgetConfigurationResponse) GetBudget(ctx context.Context) (BudgetConfiguration, bool) {
	var e BudgetConfiguration
	if m.Budget.IsNull() || m.Budget.IsUnknown() {
		return e, false
	}
	var v BudgetConfiguration
	d := m.Budget.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetBudget sets the value of the Budget field in UpdateBudgetConfigurationResponse.
func (m *UpdateBudgetConfigurationResponse) SetBudget(ctx context.Context, v BudgetConfiguration) {
	vs := v.ToObjectValue(ctx)
	m.Budget = vs
}

type UpdateBudgetPolicyRequest struct {
	// Deprecated: This field is ignored.
	LimitConfig types.Object `tfsdk:"-"`
	// The policy to update. `creator_user_id` cannot be specified in the
	// request. All other fields must be specified even if not changed. The
	// `policy_id` is used to identify the policy to update.
	Policy types.Object `tfsdk:"policy"`
	// The Id of the policy. This field is generated by Databricks and globally
	// unique.
	PolicyId types.String `tfsdk:"-"`
}

func (to *UpdateBudgetPolicyRequest) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from UpdateBudgetPolicyRequest) {
	if !from.LimitConfig.IsNull() && !from.LimitConfig.IsUnknown() {
		if toLimitConfig, ok := to.GetLimitConfig(ctx); ok {
			if fromLimitConfig, ok := from.GetLimitConfig(ctx); ok {
				// Recursively sync the fields of LimitConfig
				toLimitConfig.SyncFieldsDuringCreateOrUpdate(ctx, fromLimitConfig)
				to.SetLimitConfig(ctx, toLimitConfig)
			}
		}
	}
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

func (to *UpdateBudgetPolicyRequest) SyncFieldsDuringRead(ctx context.Context, from UpdateBudgetPolicyRequest) {
	if !from.LimitConfig.IsNull() && !from.LimitConfig.IsUnknown() {
		if toLimitConfig, ok := to.GetLimitConfig(ctx); ok {
			if fromLimitConfig, ok := from.GetLimitConfig(ctx); ok {
				toLimitConfig.SyncFieldsDuringRead(ctx, fromLimitConfig)
				to.SetLimitConfig(ctx, toLimitConfig)
			}
		}
	}
	if !from.Policy.IsNull() && !from.Policy.IsUnknown() {
		if toPolicy, ok := to.GetPolicy(ctx); ok {
			if fromPolicy, ok := from.GetPolicy(ctx); ok {
				toPolicy.SyncFieldsDuringRead(ctx, fromPolicy)
				to.SetPolicy(ctx, toPolicy)
			}
		}
	}
}

func (m UpdateBudgetPolicyRequest) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["policy"] = attrs["policy"].SetRequired()
	attrs["account_id"] = attrs["account_id"].SetRequired()
	attrs["policy_id"] = attrs["policy_id"].SetRequired()
	attrs["limit_config"] = attrs["limit_config"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in UpdateBudgetPolicyRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m UpdateBudgetPolicyRequest) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"limit_config": reflect.TypeFor[LimitConfig](),
		"policy":       reflect.TypeFor[BudgetPolicy](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, UpdateBudgetPolicyRequest
// only implements ToObjectValue() and Type().
func (m UpdateBudgetPolicyRequest) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"limit_config": m.LimitConfig,
			"policy":       m.Policy,
			"policy_id":    m.PolicyId,
		})
}

// Type implements basetypes.ObjectValuable.
func (m UpdateBudgetPolicyRequest) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"limit_config": LimitConfig{}.Type(ctx),
			"policy":       BudgetPolicy{}.Type(ctx),
			"policy_id":    types.StringType,
		},
	}
}

// GetLimitConfig returns the value of the LimitConfig field in UpdateBudgetPolicyRequest as
// a LimitConfig value.
// If the field is unknown or null, the boolean return value is false.
func (m *UpdateBudgetPolicyRequest) GetLimitConfig(ctx context.Context) (LimitConfig, bool) {
	var e LimitConfig
	if m.LimitConfig.IsNull() || m.LimitConfig.IsUnknown() {
		return e, false
	}
	var v LimitConfig
	d := m.LimitConfig.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetLimitConfig sets the value of the LimitConfig field in UpdateBudgetPolicyRequest.
func (m *UpdateBudgetPolicyRequest) SetLimitConfig(ctx context.Context, v LimitConfig) {
	vs := v.ToObjectValue(ctx)
	m.LimitConfig = vs
}

// GetPolicy returns the value of the Policy field in UpdateBudgetPolicyRequest as
// a BudgetPolicy value.
// If the field is unknown or null, the boolean return value is false.
func (m *UpdateBudgetPolicyRequest) GetPolicy(ctx context.Context) (BudgetPolicy, bool) {
	var e BudgetPolicy
	if m.Policy.IsNull() || m.Policy.IsUnknown() {
		return e, false
	}
	var v BudgetPolicy
	d := m.Policy.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetPolicy sets the value of the Policy field in UpdateBudgetPolicyRequest.
func (m *UpdateBudgetPolicyRequest) SetPolicy(ctx context.Context, v BudgetPolicy) {
	vs := v.ToObjectValue(ctx)
	m.Policy = vs
}

// * Update Log Delivery Configuration
type UpdateLogDeliveryConfigurationStatusRequest struct {
	// The log delivery configuration id of customer
	LogDeliveryConfigurationId types.String `tfsdk:"-"`
	// Status of log delivery configuration. Set to `ENABLED` (enabled) or
	// `DISABLED` (disabled). Defaults to `ENABLED`. You can [enable or disable
	// the configuration](#operation/patch-log-delivery-config-status) later.
	// Deletion of a configuration is not supported, so disable a log delivery
	// configuration that is no longer needed.
	Status types.String `tfsdk:"status"`
}

func (to *UpdateLogDeliveryConfigurationStatusRequest) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from UpdateLogDeliveryConfigurationStatusRequest) {
}

func (to *UpdateLogDeliveryConfigurationStatusRequest) SyncFieldsDuringRead(ctx context.Context, from UpdateLogDeliveryConfigurationStatusRequest) {
}

func (m UpdateLogDeliveryConfigurationStatusRequest) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["status"] = attrs["status"].SetRequired()
	attrs["account_id"] = attrs["account_id"].SetRequired()
	attrs["log_delivery_configuration_id"] = attrs["log_delivery_configuration_id"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in UpdateLogDeliveryConfigurationStatusRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m UpdateLogDeliveryConfigurationStatusRequest) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, UpdateLogDeliveryConfigurationStatusRequest
// only implements ToObjectValue() and Type().
func (m UpdateLogDeliveryConfigurationStatusRequest) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"log_delivery_configuration_id": m.LogDeliveryConfigurationId,
			"status":                        m.Status,
		})
}

// Type implements basetypes.ObjectValuable.
func (m UpdateLogDeliveryConfigurationStatusRequest) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"log_delivery_configuration_id": types.StringType,
			"status":                        types.StringType,
		},
	}
}

// * Properties of the new log delivery configuration.
type WrappedCreateLogDeliveryConfiguration struct {
	LogDeliveryConfiguration types.Object `tfsdk:"log_delivery_configuration"`
}

func (to *WrappedCreateLogDeliveryConfiguration) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from WrappedCreateLogDeliveryConfiguration) {
	if !from.LogDeliveryConfiguration.IsNull() && !from.LogDeliveryConfiguration.IsUnknown() {
		if toLogDeliveryConfiguration, ok := to.GetLogDeliveryConfiguration(ctx); ok {
			if fromLogDeliveryConfiguration, ok := from.GetLogDeliveryConfiguration(ctx); ok {
				// Recursively sync the fields of LogDeliveryConfiguration
				toLogDeliveryConfiguration.SyncFieldsDuringCreateOrUpdate(ctx, fromLogDeliveryConfiguration)
				to.SetLogDeliveryConfiguration(ctx, toLogDeliveryConfiguration)
			}
		}
	}
}

func (to *WrappedCreateLogDeliveryConfiguration) SyncFieldsDuringRead(ctx context.Context, from WrappedCreateLogDeliveryConfiguration) {
	if !from.LogDeliveryConfiguration.IsNull() && !from.LogDeliveryConfiguration.IsUnknown() {
		if toLogDeliveryConfiguration, ok := to.GetLogDeliveryConfiguration(ctx); ok {
			if fromLogDeliveryConfiguration, ok := from.GetLogDeliveryConfiguration(ctx); ok {
				toLogDeliveryConfiguration.SyncFieldsDuringRead(ctx, fromLogDeliveryConfiguration)
				to.SetLogDeliveryConfiguration(ctx, toLogDeliveryConfiguration)
			}
		}
	}
}

func (m WrappedCreateLogDeliveryConfiguration) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["log_delivery_configuration"] = attrs["log_delivery_configuration"].SetRequired()
	attrs["account_id"] = attrs["account_id"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in WrappedCreateLogDeliveryConfiguration.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m WrappedCreateLogDeliveryConfiguration) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"log_delivery_configuration": reflect.TypeFor[CreateLogDeliveryConfigurationParams](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, WrappedCreateLogDeliveryConfiguration
// only implements ToObjectValue() and Type().
func (m WrappedCreateLogDeliveryConfiguration) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"log_delivery_configuration": m.LogDeliveryConfiguration,
		})
}

// Type implements basetypes.ObjectValuable.
func (m WrappedCreateLogDeliveryConfiguration) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"log_delivery_configuration": CreateLogDeliveryConfigurationParams{}.Type(ctx),
		},
	}
}

// GetLogDeliveryConfiguration returns the value of the LogDeliveryConfiguration field in WrappedCreateLogDeliveryConfiguration as
// a CreateLogDeliveryConfigurationParams value.
// If the field is unknown or null, the boolean return value is false.
func (m *WrappedCreateLogDeliveryConfiguration) GetLogDeliveryConfiguration(ctx context.Context) (CreateLogDeliveryConfigurationParams, bool) {
	var e CreateLogDeliveryConfigurationParams
	if m.LogDeliveryConfiguration.IsNull() || m.LogDeliveryConfiguration.IsUnknown() {
		return e, false
	}
	var v CreateLogDeliveryConfigurationParams
	d := m.LogDeliveryConfiguration.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetLogDeliveryConfiguration sets the value of the LogDeliveryConfiguration field in WrappedCreateLogDeliveryConfiguration.
func (m *WrappedCreateLogDeliveryConfiguration) SetLogDeliveryConfiguration(ctx context.Context, v CreateLogDeliveryConfigurationParams) {
	vs := v.ToObjectValue(ctx)
	m.LogDeliveryConfiguration = vs
}

type WrappedLogDeliveryConfiguration struct {
	// The created log delivery configuration
	LogDeliveryConfiguration types.Object `tfsdk:"log_delivery_configuration"`
}

func (to *WrappedLogDeliveryConfiguration) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from WrappedLogDeliveryConfiguration) {
	if !from.LogDeliveryConfiguration.IsNull() && !from.LogDeliveryConfiguration.IsUnknown() {
		if toLogDeliveryConfiguration, ok := to.GetLogDeliveryConfiguration(ctx); ok {
			if fromLogDeliveryConfiguration, ok := from.GetLogDeliveryConfiguration(ctx); ok {
				// Recursively sync the fields of LogDeliveryConfiguration
				toLogDeliveryConfiguration.SyncFieldsDuringCreateOrUpdate(ctx, fromLogDeliveryConfiguration)
				to.SetLogDeliveryConfiguration(ctx, toLogDeliveryConfiguration)
			}
		}
	}
}

func (to *WrappedLogDeliveryConfiguration) SyncFieldsDuringRead(ctx context.Context, from WrappedLogDeliveryConfiguration) {
	if !from.LogDeliveryConfiguration.IsNull() && !from.LogDeliveryConfiguration.IsUnknown() {
		if toLogDeliveryConfiguration, ok := to.GetLogDeliveryConfiguration(ctx); ok {
			if fromLogDeliveryConfiguration, ok := from.GetLogDeliveryConfiguration(ctx); ok {
				toLogDeliveryConfiguration.SyncFieldsDuringRead(ctx, fromLogDeliveryConfiguration)
				to.SetLogDeliveryConfiguration(ctx, toLogDeliveryConfiguration)
			}
		}
	}
}

func (m WrappedLogDeliveryConfiguration) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["log_delivery_configuration"] = attrs["log_delivery_configuration"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in WrappedLogDeliveryConfiguration.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m WrappedLogDeliveryConfiguration) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"log_delivery_configuration": reflect.TypeFor[LogDeliveryConfiguration](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, WrappedLogDeliveryConfiguration
// only implements ToObjectValue() and Type().
func (m WrappedLogDeliveryConfiguration) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"log_delivery_configuration": m.LogDeliveryConfiguration,
		})
}

// Type implements basetypes.ObjectValuable.
func (m WrappedLogDeliveryConfiguration) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"log_delivery_configuration": LogDeliveryConfiguration{}.Type(ctx),
		},
	}
}

// GetLogDeliveryConfiguration returns the value of the LogDeliveryConfiguration field in WrappedLogDeliveryConfiguration as
// a LogDeliveryConfiguration value.
// If the field is unknown or null, the boolean return value is false.
func (m *WrappedLogDeliveryConfiguration) GetLogDeliveryConfiguration(ctx context.Context) (LogDeliveryConfiguration, bool) {
	var e LogDeliveryConfiguration
	if m.LogDeliveryConfiguration.IsNull() || m.LogDeliveryConfiguration.IsUnknown() {
		return e, false
	}
	var v LogDeliveryConfiguration
	d := m.LogDeliveryConfiguration.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetLogDeliveryConfiguration sets the value of the LogDeliveryConfiguration field in WrappedLogDeliveryConfiguration.
func (m *WrappedLogDeliveryConfiguration) SetLogDeliveryConfiguration(ctx context.Context, v LogDeliveryConfiguration) {
	vs := v.ToObjectValue(ctx)
	m.LogDeliveryConfiguration = vs
}

type WrappedLogDeliveryConfigurations struct {
	// Log delivery configurations were returned successfully.
	LogDeliveryConfigurations types.List `tfsdk:"log_delivery_configurations"`
	// Token which can be sent as `page_token` to retrieve the next page of
	// results. If this field is omitted, there are no subsequent budgets.
	NextPageToken types.String `tfsdk:"next_page_token"`
}

func (to *WrappedLogDeliveryConfigurations) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from WrappedLogDeliveryConfigurations) {
	if !from.LogDeliveryConfigurations.IsNull() && !from.LogDeliveryConfigurations.IsUnknown() && to.LogDeliveryConfigurations.IsNull() && len(from.LogDeliveryConfigurations.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for LogDeliveryConfigurations, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.LogDeliveryConfigurations = from.LogDeliveryConfigurations
	}
	if !from.LogDeliveryConfigurations.IsNull() && !from.LogDeliveryConfigurations.IsUnknown() {
		if toLogDeliveryConfigurations, ok := to.GetLogDeliveryConfigurations(ctx); ok {
			if fromLogDeliveryConfigurations, ok := from.GetLogDeliveryConfigurations(ctx); ok {
				// Recursively sync the fields of each LogDeliveryConfigurations element by position.
				for i := range toLogDeliveryConfigurations {
					if i < len(fromLogDeliveryConfigurations) {
						toLogDeliveryConfigurations[i].SyncFieldsDuringCreateOrUpdate(ctx, fromLogDeliveryConfigurations[i])
					}
				}
				to.SetLogDeliveryConfigurations(ctx, toLogDeliveryConfigurations)
			}
		}
	}
}

func (to *WrappedLogDeliveryConfigurations) SyncFieldsDuringRead(ctx context.Context, from WrappedLogDeliveryConfigurations) {
	if !from.LogDeliveryConfigurations.IsNull() && !from.LogDeliveryConfigurations.IsUnknown() && to.LogDeliveryConfigurations.IsNull() && len(from.LogDeliveryConfigurations.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for LogDeliveryConfigurations, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.LogDeliveryConfigurations = from.LogDeliveryConfigurations
	}
	if !from.LogDeliveryConfigurations.IsNull() && !from.LogDeliveryConfigurations.IsUnknown() {
		if toLogDeliveryConfigurations, ok := to.GetLogDeliveryConfigurations(ctx); ok {
			if fromLogDeliveryConfigurations, ok := from.GetLogDeliveryConfigurations(ctx); ok {
				for i := range toLogDeliveryConfigurations {
					if i < len(fromLogDeliveryConfigurations) {
						toLogDeliveryConfigurations[i].SyncFieldsDuringRead(ctx, fromLogDeliveryConfigurations[i])
					}
				}
				to.SetLogDeliveryConfigurations(ctx, toLogDeliveryConfigurations)
			}
		}
	}
}

func (m WrappedLogDeliveryConfigurations) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["log_delivery_configurations"] = attrs["log_delivery_configurations"].SetOptional()
	attrs["next_page_token"] = attrs["next_page_token"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in WrappedLogDeliveryConfigurations.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m WrappedLogDeliveryConfigurations) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"log_delivery_configurations": reflect.TypeFor[LogDeliveryConfiguration](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, WrappedLogDeliveryConfigurations
// only implements ToObjectValue() and Type().
func (m WrappedLogDeliveryConfigurations) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"log_delivery_configurations": m.LogDeliveryConfigurations,
			"next_page_token":             m.NextPageToken,
		})
}

// Type implements basetypes.ObjectValuable.
func (m WrappedLogDeliveryConfigurations) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"log_delivery_configurations": basetypes.ListType{
				ElemType: LogDeliveryConfiguration{}.Type(ctx),
			},
			"next_page_token": types.StringType,
		},
	}
}

// GetLogDeliveryConfigurations returns the value of the LogDeliveryConfigurations field in WrappedLogDeliveryConfigurations as
// a slice of LogDeliveryConfiguration values.
// If the field is unknown or null, the boolean return value is false.
func (m *WrappedLogDeliveryConfigurations) GetLogDeliveryConfigurations(ctx context.Context) ([]LogDeliveryConfiguration, bool) {
	if m.LogDeliveryConfigurations.IsNull() || m.LogDeliveryConfigurations.IsUnknown() {
		return nil, false
	}
	var v []LogDeliveryConfiguration
	d := m.LogDeliveryConfigurations.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetLogDeliveryConfigurations sets the value of the LogDeliveryConfigurations field in WrappedLogDeliveryConfigurations.
func (m *WrappedLogDeliveryConfigurations) SetLogDeliveryConfigurations(ctx context.Context, v []LogDeliveryConfiguration) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["log_delivery_configurations"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.LogDeliveryConfigurations = types.ListValueMust(t, vs)
}
