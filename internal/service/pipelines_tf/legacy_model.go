// Code generated from OpenAPI specs by Databricks SDK Generator. DO NOT EDIT.
/*
These generated types are for terraform plugin framework to interact with the terraform state conveniently.

These types follow the same structure as the types in go-sdk.
The only difference is that the primitive types are no longer using the go-native types, but with tfsdk types.
Plus the json tags get converted into tfsdk tags.
We use go-native types for lists and maps intentionally for the ease for converting these types into the go-sdk types.
*/

package pipelines_tf

import (
	"context"
	"reflect"

	pluginfwcommon "github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/common"
	"github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/tfschema"

	"github.com/databricks/terraform-provider-databricks/internal/service/compute_tf" // .tmpl
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
)

// Adobe Analytics connector options, set in each `custom_report` table object's
// connector_options.adobe_analytics_options. aggregation_window,
// sync_start_date and custom_report_options are read per table, not
// source-wide.
type AdobeAnalyticsOptions_SdkV2 struct {
	// (Required) Aggregation window selecting the report's leading time
	// dimension.
	AggregationWindow types.String `tfsdk:"aggregation_window"`
	// (Required) Custom report definition. Every Adobe Analytics table is a
	// custom report built from the report suites, metrics, calculated metrics,
	// dimensions, and segments specified here.
	CustomReportOptions types.List `tfsdk:"custom_report_options"`
	// (Required) Start date for the initial sync in YYYY-MM-DD format. Must not
	// be in the future.
	SyncStartDate types.String `tfsdk:"sync_start_date"`
}

func (to *AdobeAnalyticsOptions_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from AdobeAnalyticsOptions_SdkV2) {
	if !from.CustomReportOptions.IsNull() && !from.CustomReportOptions.IsUnknown() {
		if toCustomReportOptions, ok := to.GetCustomReportOptions(ctx); ok {
			if fromCustomReportOptions, ok := from.GetCustomReportOptions(ctx); ok {
				// Recursively sync the fields of CustomReportOptions
				toCustomReportOptions.SyncFieldsDuringCreateOrUpdate(ctx, fromCustomReportOptions)
				to.SetCustomReportOptions(ctx, toCustomReportOptions)
			}
		}
	}
}

func (to *AdobeAnalyticsOptions_SdkV2) SyncFieldsDuringRead(ctx context.Context, from AdobeAnalyticsOptions_SdkV2) {
	if !from.CustomReportOptions.IsNull() && !from.CustomReportOptions.IsUnknown() {
		if toCustomReportOptions, ok := to.GetCustomReportOptions(ctx); ok {
			if fromCustomReportOptions, ok := from.GetCustomReportOptions(ctx); ok {
				toCustomReportOptions.SyncFieldsDuringRead(ctx, fromCustomReportOptions)
				to.SetCustomReportOptions(ctx, toCustomReportOptions)
			}
		}
	}
}

func (m AdobeAnalyticsOptions_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["aggregation_window"] = attrs["aggregation_window"].SetRequired()
	attrs["custom_report_options"] = attrs["custom_report_options"].SetRequired()
	attrs["custom_report_options"] = attrs["custom_report_options"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["sync_start_date"] = attrs["sync_start_date"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in AdobeAnalyticsOptions.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m AdobeAnalyticsOptions_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"custom_report_options": reflect.TypeFor[AdobeAnalyticsOptionsAdobeAnalyticsCustomReportOptions_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, AdobeAnalyticsOptions_SdkV2
// only implements ToObjectValue() and Type().
func (m AdobeAnalyticsOptions_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"aggregation_window":    m.AggregationWindow,
			"custom_report_options": m.CustomReportOptions,
			"sync_start_date":       m.SyncStartDate,
		})
}

// Type implements basetypes.ObjectValuable.
func (m AdobeAnalyticsOptions_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"aggregation_window": types.StringType,
			"custom_report_options": basetypes.ListType{
				ElemType: AdobeAnalyticsOptionsAdobeAnalyticsCustomReportOptions_SdkV2{}.Type(ctx),
			},
			"sync_start_date": types.StringType,
		},
	}
}

// GetCustomReportOptions returns the value of the CustomReportOptions field in AdobeAnalyticsOptions_SdkV2 as
// a AdobeAnalyticsOptionsAdobeAnalyticsCustomReportOptions_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *AdobeAnalyticsOptions_SdkV2) GetCustomReportOptions(ctx context.Context) (AdobeAnalyticsOptionsAdobeAnalyticsCustomReportOptions_SdkV2, bool) {
	var e AdobeAnalyticsOptionsAdobeAnalyticsCustomReportOptions_SdkV2
	if m.CustomReportOptions.IsNull() || m.CustomReportOptions.IsUnknown() {
		return e, false
	}
	var v []AdobeAnalyticsOptionsAdobeAnalyticsCustomReportOptions_SdkV2
	d := m.CustomReportOptions.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetCustomReportOptions sets the value of the CustomReportOptions field in AdobeAnalyticsOptions_SdkV2.
func (m *AdobeAnalyticsOptions_SdkV2) SetCustomReportOptions(ctx context.Context, v AdobeAnalyticsOptionsAdobeAnalyticsCustomReportOptions_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["custom_report_options"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.CustomReportOptions = types.ListValueMust(t, vs)
}

// User-defined custom report for the Adobe Analytics connector. Only supported
// on table-type objects, since a custom report requires a destination table.
type AdobeAnalyticsOptionsAdobeAnalyticsCustomReportOptions_SdkV2 struct {
	// (Optional) Calculated metrics to fetch for the report (e.g.
	// "cm<company_id>_<metric_id>").
	CalculatedMetrics types.List `tfsdk:"calculated_metrics"`
	// (Optional) Dimensions to break down the report (e.g.
	// "variables/mobiledevicetype"). At most five.
	Dimensions types.List `tfsdk:"dimensions"`
	// (Required) Whether to run the report against every report suite the
	// credential can access. When false, include_specific_report_suites must be
	// set.
	IncludeAllReportSuites types.Bool `tfsdk:"include_all_report_suites"`
	// (Optional) Report suites to fetch the report against (e.g.
	// "myreportsuite"). Required when include_all_report_suites is false.
	IncludeSpecificReportSuites types.List `tfsdk:"include_specific_report_suites"`
	// (Optional) Metrics to fetch for the report (e.g. "metrics/occurrences").
	// At least one metric or calculated metric is required.
	Metrics types.List `tfsdk:"metrics"`
	// (Optional) Segments to filter the data in the report (e.g.
	// "s<company_id>_<segment_id>").
	Segments types.List `tfsdk:"segments"`
}

func (to *AdobeAnalyticsOptionsAdobeAnalyticsCustomReportOptions_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from AdobeAnalyticsOptionsAdobeAnalyticsCustomReportOptions_SdkV2) {
	if !from.CalculatedMetrics.IsNull() && !from.CalculatedMetrics.IsUnknown() && to.CalculatedMetrics.IsNull() && len(from.CalculatedMetrics.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for CalculatedMetrics, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.CalculatedMetrics = from.CalculatedMetrics
	}
	if !from.Dimensions.IsNull() && !from.Dimensions.IsUnknown() && to.Dimensions.IsNull() && len(from.Dimensions.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Dimensions, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Dimensions = from.Dimensions
	}
	if !from.IncludeSpecificReportSuites.IsNull() && !from.IncludeSpecificReportSuites.IsUnknown() && to.IncludeSpecificReportSuites.IsNull() && len(from.IncludeSpecificReportSuites.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for IncludeSpecificReportSuites, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.IncludeSpecificReportSuites = from.IncludeSpecificReportSuites
	}
	if !from.Metrics.IsNull() && !from.Metrics.IsUnknown() && to.Metrics.IsNull() && len(from.Metrics.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Metrics, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Metrics = from.Metrics
	}
	if !from.Segments.IsNull() && !from.Segments.IsUnknown() && to.Segments.IsNull() && len(from.Segments.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Segments, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Segments = from.Segments
	}
}

func (to *AdobeAnalyticsOptionsAdobeAnalyticsCustomReportOptions_SdkV2) SyncFieldsDuringRead(ctx context.Context, from AdobeAnalyticsOptionsAdobeAnalyticsCustomReportOptions_SdkV2) {
	if !from.CalculatedMetrics.IsNull() && !from.CalculatedMetrics.IsUnknown() && to.CalculatedMetrics.IsNull() && len(from.CalculatedMetrics.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for CalculatedMetrics, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.CalculatedMetrics = from.CalculatedMetrics
	}
	if !from.Dimensions.IsNull() && !from.Dimensions.IsUnknown() && to.Dimensions.IsNull() && len(from.Dimensions.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Dimensions, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Dimensions = from.Dimensions
	}
	if !from.IncludeSpecificReportSuites.IsNull() && !from.IncludeSpecificReportSuites.IsUnknown() && to.IncludeSpecificReportSuites.IsNull() && len(from.IncludeSpecificReportSuites.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for IncludeSpecificReportSuites, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.IncludeSpecificReportSuites = from.IncludeSpecificReportSuites
	}
	if !from.Metrics.IsNull() && !from.Metrics.IsUnknown() && to.Metrics.IsNull() && len(from.Metrics.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Metrics, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Metrics = from.Metrics
	}
	if !from.Segments.IsNull() && !from.Segments.IsUnknown() && to.Segments.IsNull() && len(from.Segments.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Segments, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Segments = from.Segments
	}
}

func (m AdobeAnalyticsOptionsAdobeAnalyticsCustomReportOptions_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["calculated_metrics"] = attrs["calculated_metrics"].SetOptional()
	attrs["dimensions"] = attrs["dimensions"].SetOptional()
	attrs["include_all_report_suites"] = attrs["include_all_report_suites"].SetRequired()
	attrs["include_specific_report_suites"] = attrs["include_specific_report_suites"].SetOptional()
	attrs["metrics"] = attrs["metrics"].SetOptional()
	attrs["segments"] = attrs["segments"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in AdobeAnalyticsOptionsAdobeAnalyticsCustomReportOptions.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m AdobeAnalyticsOptionsAdobeAnalyticsCustomReportOptions_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"calculated_metrics":             reflect.TypeFor[types.String](),
		"dimensions":                     reflect.TypeFor[types.String](),
		"include_specific_report_suites": reflect.TypeFor[types.String](),
		"metrics":                        reflect.TypeFor[types.String](),
		"segments":                       reflect.TypeFor[types.String](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, AdobeAnalyticsOptionsAdobeAnalyticsCustomReportOptions_SdkV2
// only implements ToObjectValue() and Type().
func (m AdobeAnalyticsOptionsAdobeAnalyticsCustomReportOptions_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"calculated_metrics":             m.CalculatedMetrics,
			"dimensions":                     m.Dimensions,
			"include_all_report_suites":      m.IncludeAllReportSuites,
			"include_specific_report_suites": m.IncludeSpecificReportSuites,
			"metrics":                        m.Metrics,
			"segments":                       m.Segments,
		})
}

// Type implements basetypes.ObjectValuable.
func (m AdobeAnalyticsOptionsAdobeAnalyticsCustomReportOptions_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"calculated_metrics": basetypes.ListType{
				ElemType: types.StringType,
			},
			"dimensions": basetypes.ListType{
				ElemType: types.StringType,
			},
			"include_all_report_suites": types.BoolType,
			"include_specific_report_suites": basetypes.ListType{
				ElemType: types.StringType,
			},
			"metrics": basetypes.ListType{
				ElemType: types.StringType,
			},
			"segments": basetypes.ListType{
				ElemType: types.StringType,
			},
		},
	}
}

// GetCalculatedMetrics returns the value of the CalculatedMetrics field in AdobeAnalyticsOptionsAdobeAnalyticsCustomReportOptions_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *AdobeAnalyticsOptionsAdobeAnalyticsCustomReportOptions_SdkV2) GetCalculatedMetrics(ctx context.Context) ([]types.String, bool) {
	if m.CalculatedMetrics.IsNull() || m.CalculatedMetrics.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.CalculatedMetrics.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetCalculatedMetrics sets the value of the CalculatedMetrics field in AdobeAnalyticsOptionsAdobeAnalyticsCustomReportOptions_SdkV2.
func (m *AdobeAnalyticsOptionsAdobeAnalyticsCustomReportOptions_SdkV2) SetCalculatedMetrics(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["calculated_metrics"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.CalculatedMetrics = types.ListValueMust(t, vs)
}

// GetDimensions returns the value of the Dimensions field in AdobeAnalyticsOptionsAdobeAnalyticsCustomReportOptions_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *AdobeAnalyticsOptionsAdobeAnalyticsCustomReportOptions_SdkV2) GetDimensions(ctx context.Context) ([]types.String, bool) {
	if m.Dimensions.IsNull() || m.Dimensions.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.Dimensions.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetDimensions sets the value of the Dimensions field in AdobeAnalyticsOptionsAdobeAnalyticsCustomReportOptions_SdkV2.
func (m *AdobeAnalyticsOptionsAdobeAnalyticsCustomReportOptions_SdkV2) SetDimensions(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["dimensions"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Dimensions = types.ListValueMust(t, vs)
}

// GetIncludeSpecificReportSuites returns the value of the IncludeSpecificReportSuites field in AdobeAnalyticsOptionsAdobeAnalyticsCustomReportOptions_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *AdobeAnalyticsOptionsAdobeAnalyticsCustomReportOptions_SdkV2) GetIncludeSpecificReportSuites(ctx context.Context) ([]types.String, bool) {
	if m.IncludeSpecificReportSuites.IsNull() || m.IncludeSpecificReportSuites.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.IncludeSpecificReportSuites.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetIncludeSpecificReportSuites sets the value of the IncludeSpecificReportSuites field in AdobeAnalyticsOptionsAdobeAnalyticsCustomReportOptions_SdkV2.
func (m *AdobeAnalyticsOptionsAdobeAnalyticsCustomReportOptions_SdkV2) SetIncludeSpecificReportSuites(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["include_specific_report_suites"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.IncludeSpecificReportSuites = types.ListValueMust(t, vs)
}

// GetMetrics returns the value of the Metrics field in AdobeAnalyticsOptionsAdobeAnalyticsCustomReportOptions_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *AdobeAnalyticsOptionsAdobeAnalyticsCustomReportOptions_SdkV2) GetMetrics(ctx context.Context) ([]types.String, bool) {
	if m.Metrics.IsNull() || m.Metrics.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.Metrics.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetMetrics sets the value of the Metrics field in AdobeAnalyticsOptionsAdobeAnalyticsCustomReportOptions_SdkV2.
func (m *AdobeAnalyticsOptionsAdobeAnalyticsCustomReportOptions_SdkV2) SetMetrics(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["metrics"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Metrics = types.ListValueMust(t, vs)
}

// GetSegments returns the value of the Segments field in AdobeAnalyticsOptionsAdobeAnalyticsCustomReportOptions_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *AdobeAnalyticsOptionsAdobeAnalyticsCustomReportOptions_SdkV2) GetSegments(ctx context.Context) ([]types.String, bool) {
	if m.Segments.IsNull() || m.Segments.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.Segments.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetSegments sets the value of the Segments field in AdobeAnalyticsOptionsAdobeAnalyticsCustomReportOptions_SdkV2.
func (m *AdobeAnalyticsOptionsAdobeAnalyticsCustomReportOptions_SdkV2) SetSegments(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["segments"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Segments = types.ListValueMust(t, vs)
}

// Top-level configuration for API Source connectors with arbitrary
// configuration.
type ApiSourceConnectorConfig_SdkV2 struct {
	// Arbitrary key-value configuration values for the API Source connector.
	Configs types.Map `tfsdk:"configs"`
}

func (to *ApiSourceConnectorConfig_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ApiSourceConnectorConfig_SdkV2) {
	if !from.Configs.IsNull() && !from.Configs.IsUnknown() && to.Configs.IsNull() && len(from.Configs.Elements()) == 0 {
		// The default representation of an empty map for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty map for Configs, and the deserialized field value is Null,
		// set the resulting resource state to the empty map to match the planned value.
		to.Configs = from.Configs
	}
}

func (to *ApiSourceConnectorConfig_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ApiSourceConnectorConfig_SdkV2) {
	if !from.Configs.IsNull() && !from.Configs.IsUnknown() && to.Configs.IsNull() && len(from.Configs.Elements()) == 0 {
		// The default representation of an empty map for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty map for Configs, and the deserialized field value is Null,
		// set the resulting resource state to the empty map to match the planned value.
		to.Configs = from.Configs
	}
}

func (m ApiSourceConnectorConfig_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["configs"] = attrs["configs"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ApiSourceConnectorConfig.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ApiSourceConnectorConfig_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"configs": reflect.TypeFor[types.String](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ApiSourceConnectorConfig_SdkV2
// only implements ToObjectValue() and Type().
func (m ApiSourceConnectorConfig_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"configs": m.Configs,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ApiSourceConnectorConfig_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"configs": basetypes.MapType{
				ElemType: types.StringType,
			},
		},
	}
}

// GetConfigs returns the value of the Configs field in ApiSourceConnectorConfig_SdkV2 as
// a map of string to types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *ApiSourceConnectorConfig_SdkV2) GetConfigs(ctx context.Context) (map[string]types.String, bool) {
	if m.Configs.IsNull() || m.Configs.IsUnknown() {
		return nil, false
	}
	var v map[string]types.String
	d := m.Configs.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetConfigs sets the value of the Configs field in ApiSourceConnectorConfig_SdkV2.
func (m *ApiSourceConnectorConfig_SdkV2) SetConfigs(ctx context.Context, v map[string]types.String) {
	vs := make(map[string]attr.Value, len(v))
	for k, e := range v {
		vs[k] = e
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["configs"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Configs = types.MapValueMust(t, vs)
}

// Options for API Source connectors with arbitrary configuration.
type ApiSourceConnectorOptions_SdkV2 struct {
	// Arbitrary key-value configuration options for the API Source connector.
	Options types.Map `tfsdk:"options"`
}

func (to *ApiSourceConnectorOptions_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ApiSourceConnectorOptions_SdkV2) {
	if !from.Options.IsNull() && !from.Options.IsUnknown() && to.Options.IsNull() && len(from.Options.Elements()) == 0 {
		// The default representation of an empty map for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty map for Options, and the deserialized field value is Null,
		// set the resulting resource state to the empty map to match the planned value.
		to.Options = from.Options
	}
}

func (to *ApiSourceConnectorOptions_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ApiSourceConnectorOptions_SdkV2) {
	if !from.Options.IsNull() && !from.Options.IsUnknown() && to.Options.IsNull() && len(from.Options.Elements()) == 0 {
		// The default representation of an empty map for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty map for Options, and the deserialized field value is Null,
		// set the resulting resource state to the empty map to match the planned value.
		to.Options = from.Options
	}
}

func (m ApiSourceConnectorOptions_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["options"] = attrs["options"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ApiSourceConnectorOptions.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ApiSourceConnectorOptions_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"options": reflect.TypeFor[types.String](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ApiSourceConnectorOptions_SdkV2
// only implements ToObjectValue() and Type().
func (m ApiSourceConnectorOptions_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"options": m.Options,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ApiSourceConnectorOptions_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"options": basetypes.MapType{
				ElemType: types.StringType,
			},
		},
	}
}

// GetOptions returns the value of the Options field in ApiSourceConnectorOptions_SdkV2 as
// a map of string to types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *ApiSourceConnectorOptions_SdkV2) GetOptions(ctx context.Context) (map[string]types.String, bool) {
	if m.Options.IsNull() || m.Options.IsUnknown() {
		return nil, false
	}
	var v map[string]types.String
	d := m.Options.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetOptions sets the value of the Options field in ApiSourceConnectorOptions_SdkV2.
func (m *ApiSourceConnectorOptions_SdkV2) SetOptions(ctx context.Context, v map[string]types.String) {
	vs := make(map[string]attr.Value, len(v))
	for k, e := range v {
		vs[k] = e
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["options"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Options = types.MapValueMust(t, vs)
}

type ApplyEnvironmentRequest_SdkV2 struct {
	// The ID of the pipeline to apply the environment to.
	PipelineId types.String `tfsdk:"-"`
}

func (to *ApplyEnvironmentRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ApplyEnvironmentRequest_SdkV2) {
}

func (to *ApplyEnvironmentRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ApplyEnvironmentRequest_SdkV2) {
}

func (m ApplyEnvironmentRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["pipeline_id"] = attrs["pipeline_id"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ApplyEnvironmentRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ApplyEnvironmentRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ApplyEnvironmentRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m ApplyEnvironmentRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"pipeline_id": m.PipelineId,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ApplyEnvironmentRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"pipeline_id": types.StringType,
		},
	}
}

type ApplyEnvironmentRequestResponse_SdkV2 struct {
}

func (to *ApplyEnvironmentRequestResponse_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ApplyEnvironmentRequestResponse_SdkV2) {
}

func (to *ApplyEnvironmentRequestResponse_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ApplyEnvironmentRequestResponse_SdkV2) {
}

func (m ApplyEnvironmentRequestResponse_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ApplyEnvironmentRequestResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ApplyEnvironmentRequestResponse_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ApplyEnvironmentRequestResponse_SdkV2
// only implements ToObjectValue() and Type().
func (m ApplyEnvironmentRequestResponse_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{})
}

// Type implements basetypes.ObjectValuable.
func (m ApplyEnvironmentRequestResponse_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{},
	}
}

// Policy for auto full refresh.
type AutoFullRefreshPolicy_SdkV2 struct {
	// (Required, Mutable) Whether to enable auto full refresh or not.
	Enabled types.Bool `tfsdk:"enabled"`
	// (Optional, Mutable) Specify the minimum interval in hours between the
	// timestamp at which a table was last full refreshed and the current
	// timestamp for triggering auto full If unspecified and autoFullRefresh is
	// enabled then by default min_interval_hours is 24 hours.
	MinIntervalHours types.Int64 `tfsdk:"min_interval_hours"`
}

func (to *AutoFullRefreshPolicy_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from AutoFullRefreshPolicy_SdkV2) {
}

func (to *AutoFullRefreshPolicy_SdkV2) SyncFieldsDuringRead(ctx context.Context, from AutoFullRefreshPolicy_SdkV2) {
}

func (m AutoFullRefreshPolicy_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["enabled"] = attrs["enabled"].SetRequired()
	attrs["min_interval_hours"] = attrs["min_interval_hours"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in AutoFullRefreshPolicy.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m AutoFullRefreshPolicy_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, AutoFullRefreshPolicy_SdkV2
// only implements ToObjectValue() and Type().
func (m AutoFullRefreshPolicy_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"enabled":            m.Enabled,
			"min_interval_hours": m.MinIntervalHours,
		})
}

// Type implements basetypes.ObjectValuable.
func (m AutoFullRefreshPolicy_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"enabled":            types.BoolType,
			"min_interval_hours": types.Int64Type,
		},
	}
}

type AvroTransformerOptions_SdkV2 struct {
	// (Optional) Parse mode for Avro data. Valid values: FAILFAST, PERMISSIVE.
	// Defaults to PERMISSIVE.
	ParseMode types.String `tfsdk:"parse_mode"`
	// Inline Avro JSON schema string.
	Schema types.String `tfsdk:"schema"`
	// Path to a schema file (.avsc).
	SchemaFilePath types.String `tfsdk:"schema_file_path"`
	// (Optional) Schema registry to resolve the Avro schema at runtime instead
	// of providing it inline or via a file path.
	SchemaRegistry types.List `tfsdk:"schema_registry"`
}

func (to *AvroTransformerOptions_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from AvroTransformerOptions_SdkV2) {
	if !from.SchemaRegistry.IsNull() && !from.SchemaRegistry.IsUnknown() {
		if toSchemaRegistry, ok := to.GetSchemaRegistry(ctx); ok {
			if fromSchemaRegistry, ok := from.GetSchemaRegistry(ctx); ok {
				// Recursively sync the fields of SchemaRegistry
				toSchemaRegistry.SyncFieldsDuringCreateOrUpdate(ctx, fromSchemaRegistry)
				to.SetSchemaRegistry(ctx, toSchemaRegistry)
			}
		}
	}
}

func (to *AvroTransformerOptions_SdkV2) SyncFieldsDuringRead(ctx context.Context, from AvroTransformerOptions_SdkV2) {
	if !from.SchemaRegistry.IsNull() && !from.SchemaRegistry.IsUnknown() {
		if toSchemaRegistry, ok := to.GetSchemaRegistry(ctx); ok {
			if fromSchemaRegistry, ok := from.GetSchemaRegistry(ctx); ok {
				toSchemaRegistry.SyncFieldsDuringRead(ctx, fromSchemaRegistry)
				to.SetSchemaRegistry(ctx, toSchemaRegistry)
			}
		}
	}
}

func (m AvroTransformerOptions_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["parse_mode"] = attrs["parse_mode"].SetOptional()
	attrs["schema"] = attrs["schema"].SetOptional()
	attrs["schema_file_path"] = attrs["schema_file_path"].SetOptional()
	attrs["schema_registry"] = attrs["schema_registry"].SetOptional()
	attrs["schema_registry"] = attrs["schema_registry"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in AvroTransformerOptions.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m AvroTransformerOptions_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"schema_registry": reflect.TypeFor[SchemaRegistryConfig_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, AvroTransformerOptions_SdkV2
// only implements ToObjectValue() and Type().
func (m AvroTransformerOptions_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"parse_mode":       m.ParseMode,
			"schema":           m.Schema,
			"schema_file_path": m.SchemaFilePath,
			"schema_registry":  m.SchemaRegistry,
		})
}

// Type implements basetypes.ObjectValuable.
func (m AvroTransformerOptions_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"parse_mode":       types.StringType,
			"schema":           types.StringType,
			"schema_file_path": types.StringType,
			"schema_registry": basetypes.ListType{
				ElemType: SchemaRegistryConfig_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetSchemaRegistry returns the value of the SchemaRegistry field in AvroTransformerOptions_SdkV2 as
// a SchemaRegistryConfig_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *AvroTransformerOptions_SdkV2) GetSchemaRegistry(ctx context.Context) (SchemaRegistryConfig_SdkV2, bool) {
	var e SchemaRegistryConfig_SdkV2
	if m.SchemaRegistry.IsNull() || m.SchemaRegistry.IsUnknown() {
		return e, false
	}
	var v []SchemaRegistryConfig_SdkV2
	d := m.SchemaRegistry.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetSchemaRegistry sets the value of the SchemaRegistry field in AvroTransformerOptions_SdkV2.
func (m *AvroTransformerOptions_SdkV2) SetSchemaRegistry(ctx context.Context, v SchemaRegistryConfig_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["schema_registry"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.SchemaRegistry = types.ListValueMust(t, vs)
}

type ClonePipelineRequest_SdkV2 struct {
	// If false, deployment will fail if name conflicts with that of another
	// pipeline.
	AllowDuplicateNames types.Bool `tfsdk:"allow_duplicate_names"`
	// ID (UUID) of the serverless budget policy applied to this pipeline. Only
	// supported for serverless pipelines.
	BudgetPolicyId types.String `tfsdk:"budget_policy_id"`
	// A catalog in Unity Catalog to publish data from this pipeline to. Tables
	// are published to the schema set in `schema` (or the legacy `target`)
	// inside this catalog, for example `catalog`.`schema`.`table`; source code
	// can also use fully qualified names to write to other schemas and
	// catalogs. If `catalog` is not specified, the pipeline uses the legacy
	// Hive metastore.
	Catalog types.String `tfsdk:"catalog"`
	// Release channel that selects the pipeline runtime version: `CURRENT` (the
	// default) or `PREVIEW`, which runs on the upcoming runtime release.
	Channel types.String `tfsdk:"channel"`
	// The type of clone to perform. Currently, only deep copies are supported
	CloneMode types.String `tfsdk:"clone_mode"`
	// Cluster settings for this pipeline deployment. Applies to classic
	// (non-serverless) pipelines. Omit this field when `serverless` is `true`.
	Clusters types.List `tfsdk:"clusters"`
	// String-String configuration for this pipeline execution.
	Configuration types.Map `tfsdk:"configuration"`
	// Whether the pipeline is continuous or triggered. This replaces `trigger`.
	//
	// Deprecated: wrap the pipeline in a continuous job instead, which also
	// lets you take advantage of job-level settings such as performance mode.
	// When the pipeline is started by a continuous job, the job's setting takes
	// precedence and this field is ignored.
	Continuous types.Bool `tfsdk:"continuous"`
	// Deployment type of this pipeline.
	Deployment types.List `tfsdk:"deployment"`
	// Whether the pipeline is in Development mode. Defaults to false.
	//
	// Deprecated: set development mode for each update instead.
	Development types.Bool `tfsdk:"development"`
	// Pipeline product edition: `CORE`, `PRO`, or `ADVANCED`. Serverless
	// pipelines require `ADVANCED`.
	Edition types.String `tfsdk:"edition"`
	// Environment specification for this pipeline used to install dependencies.
	Environment types.List `tfsdk:"environment"`
	// Event log configuration for this pipeline
	EventLog types.List `tfsdk:"event_log"`
	// If present, the last-modified time of the pipeline settings before the
	// clone. If the settings were modified after that time, then the request
	// will fail with a conflict.
	ExpectedLastModified types.Int64 `tfsdk:"expected_last_modified"`
	// Filters on which Pipeline packages to include in the deployed graph.
	Filters types.List `tfsdk:"filters"`
	// The definition of a gateway pipeline to support change data capture.
	GatewayDefinition types.List `tfsdk:"gateway_definition"`
	// Unique identifier for this pipeline.
	Id types.String `tfsdk:"id"`
	// The configuration for a managed ingestion pipeline. These settings cannot
	// be used with the 'libraries', 'schema', 'target', or 'catalog' settings.
	IngestionDefinition types.List `tfsdk:"ingestion_definition"`
	// Libraries or code needed by this deployment.
	Libraries types.List `tfsdk:"libraries"`
	// Friendly identifier for this pipeline.
	Name types.String `tfsdk:"name"`
	// List of notification settings for this pipeline.
	Notifications types.List `tfsdk:"notifications"`
	// Path of the pipeline parent folder in workspace file tree.
	//
	// If absent, the pipeline doesn't have a parent folder.
	//
	// Example: /Workspace/Projects/my_project
	ParentPath types.String `tfsdk:"parent_path"`
	// Whether Photon is enabled for this pipeline.
	Photon types.Bool `tfsdk:"photon"`
	// Source pipeline to clone from
	PipelineId types.String `tfsdk:"-"`
	// Restart window of this pipeline.
	RestartWindow types.List `tfsdk:"restart_window"`
	// Root path for this pipeline. This is used as the root directory when
	// editing the pipeline in the Databricks user interface and it is added to
	// sys.path when executing Python sources during pipeline execution.
	RootPath types.String `tfsdk:"root_path"`
	// The default schema (database) where tables are read from or published to.
	Schema types.String `tfsdk:"schema"`
	// Whether serverless compute is enabled for this pipeline. Serverless is
	// the recommended compute for new pipelines; set this to `true` to run the
	// pipeline on serverless. For notebook/file pipelines, omitting this field
	// uses classic compute configured through the `clusters` field. When
	// `true`, omit `clusters`; Photon is always enabled.
	Serverless types.Bool `tfsdk:"serverless"`
	// Serverless compute ID specified by the user for serverless pipelines. Use
	// compute_policy_id instead. Only one of these fields may be set.
	ServerlessComputeId types.String `tfsdk:"serverless_compute_id"`
	// DBFS root directory for storing checkpoints and tables.
	Storage types.String `tfsdk:"storage"`
	// A map of tags associated with the pipeline. These are forwarded to the
	// cluster as cluster tags, and are therefore subject to the same
	// limitations. A maximum of 25 tags can be added to the pipeline.
	Tags types.Map `tfsdk:"tags"`
	// Target schema (database) to add tables in this pipeline to. Exactly one
	// of `schema` or `target` must be specified. To publish to Unity Catalog,
	// also specify `catalog`. This legacy field is deprecated for pipeline
	// creation in favor of the `schema` field.
	Target types.String `tfsdk:"target"`
	// Test configuration for this pipeline. Used only by test-only updates.
	Testing types.List `tfsdk:"testing"`
	// Which pipeline trigger to use. Deprecated: Use `continuous` instead.
	Trigger types.List `tfsdk:"trigger"`
	// Usage policy of this pipeline.
	UsagePolicyId types.String `tfsdk:"usage_policy_id"`
}

func (to *ClonePipelineRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ClonePipelineRequest_SdkV2) {
	if !from.Clusters.IsNull() && !from.Clusters.IsUnknown() && to.Clusters.IsNull() && len(from.Clusters.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Clusters, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Clusters = from.Clusters
	}
	if !from.Clusters.IsNull() && !from.Clusters.IsUnknown() {
		if toClusters, ok := to.GetClusters(ctx); ok {
			if fromClusters, ok := from.GetClusters(ctx); ok {
				// Recursively sync the fields of each Clusters element by position.
				for i := range toClusters {
					if i < len(fromClusters) {
						toClusters[i].SyncFieldsDuringCreateOrUpdate(ctx, fromClusters[i])
					}
				}
				to.SetClusters(ctx, toClusters)
			}
		}
	}
	if !from.Configuration.IsNull() && !from.Configuration.IsUnknown() && to.Configuration.IsNull() && len(from.Configuration.Elements()) == 0 {
		// The default representation of an empty map for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty map for Configuration, and the deserialized field value is Null,
		// set the resulting resource state to the empty map to match the planned value.
		to.Configuration = from.Configuration
	}
	if !from.Deployment.IsNull() && !from.Deployment.IsUnknown() {
		if toDeployment, ok := to.GetDeployment(ctx); ok {
			if fromDeployment, ok := from.GetDeployment(ctx); ok {
				// Recursively sync the fields of Deployment
				toDeployment.SyncFieldsDuringCreateOrUpdate(ctx, fromDeployment)
				to.SetDeployment(ctx, toDeployment)
			}
		}
	}
	if !from.Environment.IsNull() && !from.Environment.IsUnknown() {
		if toEnvironment, ok := to.GetEnvironment(ctx); ok {
			if fromEnvironment, ok := from.GetEnvironment(ctx); ok {
				// Recursively sync the fields of Environment
				toEnvironment.SyncFieldsDuringCreateOrUpdate(ctx, fromEnvironment)
				to.SetEnvironment(ctx, toEnvironment)
			}
		}
	}
	if !from.EventLog.IsNull() && !from.EventLog.IsUnknown() {
		if toEventLog, ok := to.GetEventLog(ctx); ok {
			if fromEventLog, ok := from.GetEventLog(ctx); ok {
				// Recursively sync the fields of EventLog
				toEventLog.SyncFieldsDuringCreateOrUpdate(ctx, fromEventLog)
				to.SetEventLog(ctx, toEventLog)
			}
		}
	}
	if !from.Filters.IsNull() && !from.Filters.IsUnknown() {
		if toFilters, ok := to.GetFilters(ctx); ok {
			if fromFilters, ok := from.GetFilters(ctx); ok {
				// Recursively sync the fields of Filters
				toFilters.SyncFieldsDuringCreateOrUpdate(ctx, fromFilters)
				to.SetFilters(ctx, toFilters)
			}
		}
	}
	if !from.GatewayDefinition.IsNull() && !from.GatewayDefinition.IsUnknown() {
		if toGatewayDefinition, ok := to.GetGatewayDefinition(ctx); ok {
			if fromGatewayDefinition, ok := from.GetGatewayDefinition(ctx); ok {
				// Recursively sync the fields of GatewayDefinition
				toGatewayDefinition.SyncFieldsDuringCreateOrUpdate(ctx, fromGatewayDefinition)
				to.SetGatewayDefinition(ctx, toGatewayDefinition)
			}
		}
	}
	if !from.IngestionDefinition.IsNull() && !from.IngestionDefinition.IsUnknown() {
		if toIngestionDefinition, ok := to.GetIngestionDefinition(ctx); ok {
			if fromIngestionDefinition, ok := from.GetIngestionDefinition(ctx); ok {
				// Recursively sync the fields of IngestionDefinition
				toIngestionDefinition.SyncFieldsDuringCreateOrUpdate(ctx, fromIngestionDefinition)
				to.SetIngestionDefinition(ctx, toIngestionDefinition)
			}
		}
	}
	if !from.Libraries.IsNull() && !from.Libraries.IsUnknown() && to.Libraries.IsNull() && len(from.Libraries.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Libraries, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Libraries = from.Libraries
	}
	if !from.Libraries.IsNull() && !from.Libraries.IsUnknown() {
		if toLibraries, ok := to.GetLibraries(ctx); ok {
			if fromLibraries, ok := from.GetLibraries(ctx); ok {
				// Recursively sync the fields of each Libraries element by position.
				for i := range toLibraries {
					if i < len(fromLibraries) {
						toLibraries[i].SyncFieldsDuringCreateOrUpdate(ctx, fromLibraries[i])
					}
				}
				to.SetLibraries(ctx, toLibraries)
			}
		}
	}
	if !from.Notifications.IsNull() && !from.Notifications.IsUnknown() && to.Notifications.IsNull() && len(from.Notifications.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Notifications, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Notifications = from.Notifications
	}
	if !from.Notifications.IsNull() && !from.Notifications.IsUnknown() {
		if toNotifications, ok := to.GetNotifications(ctx); ok {
			if fromNotifications, ok := from.GetNotifications(ctx); ok {
				// Recursively sync the fields of each Notifications element by position.
				for i := range toNotifications {
					if i < len(fromNotifications) {
						toNotifications[i].SyncFieldsDuringCreateOrUpdate(ctx, fromNotifications[i])
					}
				}
				to.SetNotifications(ctx, toNotifications)
			}
		}
	}
	if !from.RestartWindow.IsNull() && !from.RestartWindow.IsUnknown() {
		if toRestartWindow, ok := to.GetRestartWindow(ctx); ok {
			if fromRestartWindow, ok := from.GetRestartWindow(ctx); ok {
				// Recursively sync the fields of RestartWindow
				toRestartWindow.SyncFieldsDuringCreateOrUpdate(ctx, fromRestartWindow)
				to.SetRestartWindow(ctx, toRestartWindow)
			}
		}
	}
	if !from.Tags.IsNull() && !from.Tags.IsUnknown() && to.Tags.IsNull() && len(from.Tags.Elements()) == 0 {
		// The default representation of an empty map for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty map for Tags, and the deserialized field value is Null,
		// set the resulting resource state to the empty map to match the planned value.
		to.Tags = from.Tags
	}
	if !from.Testing.IsNull() && !from.Testing.IsUnknown() {
		if toTesting, ok := to.GetTesting(ctx); ok {
			if fromTesting, ok := from.GetTesting(ctx); ok {
				// Recursively sync the fields of Testing
				toTesting.SyncFieldsDuringCreateOrUpdate(ctx, fromTesting)
				to.SetTesting(ctx, toTesting)
			}
		}
	}
	if !from.Trigger.IsNull() && !from.Trigger.IsUnknown() {
		if toTrigger, ok := to.GetTrigger(ctx); ok {
			if fromTrigger, ok := from.GetTrigger(ctx); ok {
				// Recursively sync the fields of Trigger
				toTrigger.SyncFieldsDuringCreateOrUpdate(ctx, fromTrigger)
				to.SetTrigger(ctx, toTrigger)
			}
		}
	}
}

func (to *ClonePipelineRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ClonePipelineRequest_SdkV2) {
	if !from.Clusters.IsNull() && !from.Clusters.IsUnknown() && to.Clusters.IsNull() && len(from.Clusters.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Clusters, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Clusters = from.Clusters
	}
	if !from.Clusters.IsNull() && !from.Clusters.IsUnknown() {
		if toClusters, ok := to.GetClusters(ctx); ok {
			if fromClusters, ok := from.GetClusters(ctx); ok {
				for i := range toClusters {
					if i < len(fromClusters) {
						toClusters[i].SyncFieldsDuringRead(ctx, fromClusters[i])
					}
				}
				to.SetClusters(ctx, toClusters)
			}
		}
	}
	if !from.Configuration.IsNull() && !from.Configuration.IsUnknown() && to.Configuration.IsNull() && len(from.Configuration.Elements()) == 0 {
		// The default representation of an empty map for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty map for Configuration, and the deserialized field value is Null,
		// set the resulting resource state to the empty map to match the planned value.
		to.Configuration = from.Configuration
	}
	if !from.Deployment.IsNull() && !from.Deployment.IsUnknown() {
		if toDeployment, ok := to.GetDeployment(ctx); ok {
			if fromDeployment, ok := from.GetDeployment(ctx); ok {
				toDeployment.SyncFieldsDuringRead(ctx, fromDeployment)
				to.SetDeployment(ctx, toDeployment)
			}
		}
	}
	if !from.Environment.IsNull() && !from.Environment.IsUnknown() {
		if toEnvironment, ok := to.GetEnvironment(ctx); ok {
			if fromEnvironment, ok := from.GetEnvironment(ctx); ok {
				toEnvironment.SyncFieldsDuringRead(ctx, fromEnvironment)
				to.SetEnvironment(ctx, toEnvironment)
			}
		}
	}
	if !from.EventLog.IsNull() && !from.EventLog.IsUnknown() {
		if toEventLog, ok := to.GetEventLog(ctx); ok {
			if fromEventLog, ok := from.GetEventLog(ctx); ok {
				toEventLog.SyncFieldsDuringRead(ctx, fromEventLog)
				to.SetEventLog(ctx, toEventLog)
			}
		}
	}
	if !from.Filters.IsNull() && !from.Filters.IsUnknown() {
		if toFilters, ok := to.GetFilters(ctx); ok {
			if fromFilters, ok := from.GetFilters(ctx); ok {
				toFilters.SyncFieldsDuringRead(ctx, fromFilters)
				to.SetFilters(ctx, toFilters)
			}
		}
	}
	if !from.GatewayDefinition.IsNull() && !from.GatewayDefinition.IsUnknown() {
		if toGatewayDefinition, ok := to.GetGatewayDefinition(ctx); ok {
			if fromGatewayDefinition, ok := from.GetGatewayDefinition(ctx); ok {
				toGatewayDefinition.SyncFieldsDuringRead(ctx, fromGatewayDefinition)
				to.SetGatewayDefinition(ctx, toGatewayDefinition)
			}
		}
	}
	if !from.IngestionDefinition.IsNull() && !from.IngestionDefinition.IsUnknown() {
		if toIngestionDefinition, ok := to.GetIngestionDefinition(ctx); ok {
			if fromIngestionDefinition, ok := from.GetIngestionDefinition(ctx); ok {
				toIngestionDefinition.SyncFieldsDuringRead(ctx, fromIngestionDefinition)
				to.SetIngestionDefinition(ctx, toIngestionDefinition)
			}
		}
	}
	if !from.Libraries.IsNull() && !from.Libraries.IsUnknown() && to.Libraries.IsNull() && len(from.Libraries.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Libraries, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Libraries = from.Libraries
	}
	if !from.Libraries.IsNull() && !from.Libraries.IsUnknown() {
		if toLibraries, ok := to.GetLibraries(ctx); ok {
			if fromLibraries, ok := from.GetLibraries(ctx); ok {
				for i := range toLibraries {
					if i < len(fromLibraries) {
						toLibraries[i].SyncFieldsDuringRead(ctx, fromLibraries[i])
					}
				}
				to.SetLibraries(ctx, toLibraries)
			}
		}
	}
	if !from.Notifications.IsNull() && !from.Notifications.IsUnknown() && to.Notifications.IsNull() && len(from.Notifications.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Notifications, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Notifications = from.Notifications
	}
	if !from.Notifications.IsNull() && !from.Notifications.IsUnknown() {
		if toNotifications, ok := to.GetNotifications(ctx); ok {
			if fromNotifications, ok := from.GetNotifications(ctx); ok {
				for i := range toNotifications {
					if i < len(fromNotifications) {
						toNotifications[i].SyncFieldsDuringRead(ctx, fromNotifications[i])
					}
				}
				to.SetNotifications(ctx, toNotifications)
			}
		}
	}
	if !from.RestartWindow.IsNull() && !from.RestartWindow.IsUnknown() {
		if toRestartWindow, ok := to.GetRestartWindow(ctx); ok {
			if fromRestartWindow, ok := from.GetRestartWindow(ctx); ok {
				toRestartWindow.SyncFieldsDuringRead(ctx, fromRestartWindow)
				to.SetRestartWindow(ctx, toRestartWindow)
			}
		}
	}
	if !from.Tags.IsNull() && !from.Tags.IsUnknown() && to.Tags.IsNull() && len(from.Tags.Elements()) == 0 {
		// The default representation of an empty map for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty map for Tags, and the deserialized field value is Null,
		// set the resulting resource state to the empty map to match the planned value.
		to.Tags = from.Tags
	}
	if !from.Testing.IsNull() && !from.Testing.IsUnknown() {
		if toTesting, ok := to.GetTesting(ctx); ok {
			if fromTesting, ok := from.GetTesting(ctx); ok {
				toTesting.SyncFieldsDuringRead(ctx, fromTesting)
				to.SetTesting(ctx, toTesting)
			}
		}
	}
	if !from.Trigger.IsNull() && !from.Trigger.IsUnknown() {
		if toTrigger, ok := to.GetTrigger(ctx); ok {
			if fromTrigger, ok := from.GetTrigger(ctx); ok {
				toTrigger.SyncFieldsDuringRead(ctx, fromTrigger)
				to.SetTrigger(ctx, toTrigger)
			}
		}
	}
}

func (m ClonePipelineRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["allow_duplicate_names"] = attrs["allow_duplicate_names"].SetOptional()
	attrs["budget_policy_id"] = attrs["budget_policy_id"].SetOptional()
	attrs["catalog"] = attrs["catalog"].SetOptional()
	attrs["channel"] = attrs["channel"].SetOptional()
	attrs["clone_mode"] = attrs["clone_mode"].SetOptional()
	attrs["clusters"] = attrs["clusters"].SetOptional()
	attrs["configuration"] = attrs["configuration"].SetOptional()
	attrs["continuous"] = attrs["continuous"].SetOptional()
	attrs["deployment"] = attrs["deployment"].SetOptional()
	attrs["deployment"] = attrs["deployment"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["development"] = attrs["development"].SetOptional()
	attrs["edition"] = attrs["edition"].SetOptional()
	attrs["environment"] = attrs["environment"].SetOptional()
	attrs["environment"] = attrs["environment"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["event_log"] = attrs["event_log"].SetOptional()
	attrs["event_log"] = attrs["event_log"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["expected_last_modified"] = attrs["expected_last_modified"].SetOptional()
	attrs["filters"] = attrs["filters"].SetOptional()
	attrs["filters"] = attrs["filters"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["gateway_definition"] = attrs["gateway_definition"].SetOptional()
	attrs["gateway_definition"] = attrs["gateway_definition"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["id"] = attrs["id"].SetOptional()
	attrs["ingestion_definition"] = attrs["ingestion_definition"].SetOptional()
	attrs["ingestion_definition"] = attrs["ingestion_definition"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["libraries"] = attrs["libraries"].SetOptional()
	attrs["name"] = attrs["name"].SetOptional()
	attrs["notifications"] = attrs["notifications"].SetOptional()
	attrs["parent_path"] = attrs["parent_path"].SetOptional()
	attrs["photon"] = attrs["photon"].SetOptional()
	attrs["restart_window"] = attrs["restart_window"].SetOptional()
	attrs["restart_window"] = attrs["restart_window"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["root_path"] = attrs["root_path"].SetOptional()
	attrs["schema"] = attrs["schema"].SetOptional()
	attrs["serverless"] = attrs["serverless"].SetOptional()
	attrs["serverless_compute_id"] = attrs["serverless_compute_id"].SetOptional()
	attrs["storage"] = attrs["storage"].SetOptional()
	attrs["tags"] = attrs["tags"].SetOptional()
	attrs["target"] = attrs["target"].SetOptional()
	attrs["testing"] = attrs["testing"].SetOptional()
	attrs["testing"] = attrs["testing"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["trigger"] = attrs["trigger"].SetOptional()
	attrs["trigger"] = attrs["trigger"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["usage_policy_id"] = attrs["usage_policy_id"].SetOptional()
	attrs["pipeline_id"] = attrs["pipeline_id"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ClonePipelineRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ClonePipelineRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"clusters":             reflect.TypeFor[PipelineCluster_SdkV2](),
		"configuration":        reflect.TypeFor[types.String](),
		"deployment":           reflect.TypeFor[PipelineDeployment_SdkV2](),
		"environment":          reflect.TypeFor[PipelinesEnvironment_SdkV2](),
		"event_log":            reflect.TypeFor[EventLogSpec_SdkV2](),
		"filters":              reflect.TypeFor[Filters_SdkV2](),
		"gateway_definition":   reflect.TypeFor[IngestionGatewayPipelineDefinition_SdkV2](),
		"ingestion_definition": reflect.TypeFor[IngestionPipelineDefinition_SdkV2](),
		"libraries":            reflect.TypeFor[PipelineLibrary_SdkV2](),
		"notifications":        reflect.TypeFor[Notifications_SdkV2](),
		"restart_window":       reflect.TypeFor[RestartWindow_SdkV2](),
		"tags":                 reflect.TypeFor[types.String](),
		"testing":              reflect.TypeFor[PipelineTesting_SdkV2](),
		"trigger":              reflect.TypeFor[PipelineTrigger_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ClonePipelineRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m ClonePipelineRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"allow_duplicate_names":  m.AllowDuplicateNames,
			"budget_policy_id":       m.BudgetPolicyId,
			"catalog":                m.Catalog,
			"channel":                m.Channel,
			"clone_mode":             m.CloneMode,
			"clusters":               m.Clusters,
			"configuration":          m.Configuration,
			"continuous":             m.Continuous,
			"deployment":             m.Deployment,
			"development":            m.Development,
			"edition":                m.Edition,
			"environment":            m.Environment,
			"event_log":              m.EventLog,
			"expected_last_modified": m.ExpectedLastModified,
			"filters":                m.Filters,
			"gateway_definition":     m.GatewayDefinition,
			"id":                     m.Id,
			"ingestion_definition":   m.IngestionDefinition,
			"libraries":              m.Libraries,
			"name":                   m.Name,
			"notifications":          m.Notifications,
			"parent_path":            m.ParentPath,
			"photon":                 m.Photon,
			"pipeline_id":            m.PipelineId,
			"restart_window":         m.RestartWindow,
			"root_path":              m.RootPath,
			"schema":                 m.Schema,
			"serverless":             m.Serverless,
			"serverless_compute_id":  m.ServerlessComputeId,
			"storage":                m.Storage,
			"tags":                   m.Tags,
			"target":                 m.Target,
			"testing":                m.Testing,
			"trigger":                m.Trigger,
			"usage_policy_id":        m.UsagePolicyId,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ClonePipelineRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"allow_duplicate_names": types.BoolType,
			"budget_policy_id":      types.StringType,
			"catalog":               types.StringType,
			"channel":               types.StringType,
			"clone_mode":            types.StringType,
			"clusters": basetypes.ListType{
				ElemType: PipelineCluster_SdkV2{}.Type(ctx),
			},
			"configuration": basetypes.MapType{
				ElemType: types.StringType,
			},
			"continuous": types.BoolType,
			"deployment": basetypes.ListType{
				ElemType: PipelineDeployment_SdkV2{}.Type(ctx),
			},
			"development": types.BoolType,
			"edition":     types.StringType,
			"environment": basetypes.ListType{
				ElemType: PipelinesEnvironment_SdkV2{}.Type(ctx),
			},
			"event_log": basetypes.ListType{
				ElemType: EventLogSpec_SdkV2{}.Type(ctx),
			},
			"expected_last_modified": types.Int64Type,
			"filters": basetypes.ListType{
				ElemType: Filters_SdkV2{}.Type(ctx),
			},
			"gateway_definition": basetypes.ListType{
				ElemType: IngestionGatewayPipelineDefinition_SdkV2{}.Type(ctx),
			},
			"id": types.StringType,
			"ingestion_definition": basetypes.ListType{
				ElemType: IngestionPipelineDefinition_SdkV2{}.Type(ctx),
			},
			"libraries": basetypes.ListType{
				ElemType: PipelineLibrary_SdkV2{}.Type(ctx),
			},
			"name": types.StringType,
			"notifications": basetypes.ListType{
				ElemType: Notifications_SdkV2{}.Type(ctx),
			},
			"parent_path": types.StringType,
			"photon":      types.BoolType,
			"pipeline_id": types.StringType,
			"restart_window": basetypes.ListType{
				ElemType: RestartWindow_SdkV2{}.Type(ctx),
			},
			"root_path":             types.StringType,
			"schema":                types.StringType,
			"serverless":            types.BoolType,
			"serverless_compute_id": types.StringType,
			"storage":               types.StringType,
			"tags": basetypes.MapType{
				ElemType: types.StringType,
			},
			"target": types.StringType,
			"testing": basetypes.ListType{
				ElemType: PipelineTesting_SdkV2{}.Type(ctx),
			},
			"trigger": basetypes.ListType{
				ElemType: PipelineTrigger_SdkV2{}.Type(ctx),
			},
			"usage_policy_id": types.StringType,
		},
	}
}

// GetClusters returns the value of the Clusters field in ClonePipelineRequest_SdkV2 as
// a slice of PipelineCluster_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *ClonePipelineRequest_SdkV2) GetClusters(ctx context.Context) ([]PipelineCluster_SdkV2, bool) {
	if m.Clusters.IsNull() || m.Clusters.IsUnknown() {
		return nil, false
	}
	var v []PipelineCluster_SdkV2
	d := m.Clusters.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetClusters sets the value of the Clusters field in ClonePipelineRequest_SdkV2.
func (m *ClonePipelineRequest_SdkV2) SetClusters(ctx context.Context, v []PipelineCluster_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["clusters"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Clusters = types.ListValueMust(t, vs)
}

// GetConfiguration returns the value of the Configuration field in ClonePipelineRequest_SdkV2 as
// a map of string to types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *ClonePipelineRequest_SdkV2) GetConfiguration(ctx context.Context) (map[string]types.String, bool) {
	if m.Configuration.IsNull() || m.Configuration.IsUnknown() {
		return nil, false
	}
	var v map[string]types.String
	d := m.Configuration.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetConfiguration sets the value of the Configuration field in ClonePipelineRequest_SdkV2.
func (m *ClonePipelineRequest_SdkV2) SetConfiguration(ctx context.Context, v map[string]types.String) {
	vs := make(map[string]attr.Value, len(v))
	for k, e := range v {
		vs[k] = e
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["configuration"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Configuration = types.MapValueMust(t, vs)
}

// GetDeployment returns the value of the Deployment field in ClonePipelineRequest_SdkV2 as
// a PipelineDeployment_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *ClonePipelineRequest_SdkV2) GetDeployment(ctx context.Context) (PipelineDeployment_SdkV2, bool) {
	var e PipelineDeployment_SdkV2
	if m.Deployment.IsNull() || m.Deployment.IsUnknown() {
		return e, false
	}
	var v []PipelineDeployment_SdkV2
	d := m.Deployment.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetDeployment sets the value of the Deployment field in ClonePipelineRequest_SdkV2.
func (m *ClonePipelineRequest_SdkV2) SetDeployment(ctx context.Context, v PipelineDeployment_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["deployment"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Deployment = types.ListValueMust(t, vs)
}

// GetEnvironment returns the value of the Environment field in ClonePipelineRequest_SdkV2 as
// a PipelinesEnvironment_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *ClonePipelineRequest_SdkV2) GetEnvironment(ctx context.Context) (PipelinesEnvironment_SdkV2, bool) {
	var e PipelinesEnvironment_SdkV2
	if m.Environment.IsNull() || m.Environment.IsUnknown() {
		return e, false
	}
	var v []PipelinesEnvironment_SdkV2
	d := m.Environment.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetEnvironment sets the value of the Environment field in ClonePipelineRequest_SdkV2.
func (m *ClonePipelineRequest_SdkV2) SetEnvironment(ctx context.Context, v PipelinesEnvironment_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["environment"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Environment = types.ListValueMust(t, vs)
}

// GetEventLog returns the value of the EventLog field in ClonePipelineRequest_SdkV2 as
// a EventLogSpec_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *ClonePipelineRequest_SdkV2) GetEventLog(ctx context.Context) (EventLogSpec_SdkV2, bool) {
	var e EventLogSpec_SdkV2
	if m.EventLog.IsNull() || m.EventLog.IsUnknown() {
		return e, false
	}
	var v []EventLogSpec_SdkV2
	d := m.EventLog.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetEventLog sets the value of the EventLog field in ClonePipelineRequest_SdkV2.
func (m *ClonePipelineRequest_SdkV2) SetEventLog(ctx context.Context, v EventLogSpec_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["event_log"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.EventLog = types.ListValueMust(t, vs)
}

// GetFilters returns the value of the Filters field in ClonePipelineRequest_SdkV2 as
// a Filters_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *ClonePipelineRequest_SdkV2) GetFilters(ctx context.Context) (Filters_SdkV2, bool) {
	var e Filters_SdkV2
	if m.Filters.IsNull() || m.Filters.IsUnknown() {
		return e, false
	}
	var v []Filters_SdkV2
	d := m.Filters.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetFilters sets the value of the Filters field in ClonePipelineRequest_SdkV2.
func (m *ClonePipelineRequest_SdkV2) SetFilters(ctx context.Context, v Filters_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["filters"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Filters = types.ListValueMust(t, vs)
}

// GetGatewayDefinition returns the value of the GatewayDefinition field in ClonePipelineRequest_SdkV2 as
// a IngestionGatewayPipelineDefinition_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *ClonePipelineRequest_SdkV2) GetGatewayDefinition(ctx context.Context) (IngestionGatewayPipelineDefinition_SdkV2, bool) {
	var e IngestionGatewayPipelineDefinition_SdkV2
	if m.GatewayDefinition.IsNull() || m.GatewayDefinition.IsUnknown() {
		return e, false
	}
	var v []IngestionGatewayPipelineDefinition_SdkV2
	d := m.GatewayDefinition.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetGatewayDefinition sets the value of the GatewayDefinition field in ClonePipelineRequest_SdkV2.
func (m *ClonePipelineRequest_SdkV2) SetGatewayDefinition(ctx context.Context, v IngestionGatewayPipelineDefinition_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["gateway_definition"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.GatewayDefinition = types.ListValueMust(t, vs)
}

// GetIngestionDefinition returns the value of the IngestionDefinition field in ClonePipelineRequest_SdkV2 as
// a IngestionPipelineDefinition_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *ClonePipelineRequest_SdkV2) GetIngestionDefinition(ctx context.Context) (IngestionPipelineDefinition_SdkV2, bool) {
	var e IngestionPipelineDefinition_SdkV2
	if m.IngestionDefinition.IsNull() || m.IngestionDefinition.IsUnknown() {
		return e, false
	}
	var v []IngestionPipelineDefinition_SdkV2
	d := m.IngestionDefinition.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetIngestionDefinition sets the value of the IngestionDefinition field in ClonePipelineRequest_SdkV2.
func (m *ClonePipelineRequest_SdkV2) SetIngestionDefinition(ctx context.Context, v IngestionPipelineDefinition_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["ingestion_definition"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.IngestionDefinition = types.ListValueMust(t, vs)
}

// GetLibraries returns the value of the Libraries field in ClonePipelineRequest_SdkV2 as
// a slice of PipelineLibrary_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *ClonePipelineRequest_SdkV2) GetLibraries(ctx context.Context) ([]PipelineLibrary_SdkV2, bool) {
	if m.Libraries.IsNull() || m.Libraries.IsUnknown() {
		return nil, false
	}
	var v []PipelineLibrary_SdkV2
	d := m.Libraries.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetLibraries sets the value of the Libraries field in ClonePipelineRequest_SdkV2.
func (m *ClonePipelineRequest_SdkV2) SetLibraries(ctx context.Context, v []PipelineLibrary_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["libraries"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Libraries = types.ListValueMust(t, vs)
}

// GetNotifications returns the value of the Notifications field in ClonePipelineRequest_SdkV2 as
// a slice of Notifications_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *ClonePipelineRequest_SdkV2) GetNotifications(ctx context.Context) ([]Notifications_SdkV2, bool) {
	if m.Notifications.IsNull() || m.Notifications.IsUnknown() {
		return nil, false
	}
	var v []Notifications_SdkV2
	d := m.Notifications.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetNotifications sets the value of the Notifications field in ClonePipelineRequest_SdkV2.
func (m *ClonePipelineRequest_SdkV2) SetNotifications(ctx context.Context, v []Notifications_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["notifications"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Notifications = types.ListValueMust(t, vs)
}

// GetRestartWindow returns the value of the RestartWindow field in ClonePipelineRequest_SdkV2 as
// a RestartWindow_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *ClonePipelineRequest_SdkV2) GetRestartWindow(ctx context.Context) (RestartWindow_SdkV2, bool) {
	var e RestartWindow_SdkV2
	if m.RestartWindow.IsNull() || m.RestartWindow.IsUnknown() {
		return e, false
	}
	var v []RestartWindow_SdkV2
	d := m.RestartWindow.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetRestartWindow sets the value of the RestartWindow field in ClonePipelineRequest_SdkV2.
func (m *ClonePipelineRequest_SdkV2) SetRestartWindow(ctx context.Context, v RestartWindow_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["restart_window"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.RestartWindow = types.ListValueMust(t, vs)
}

// GetTags returns the value of the Tags field in ClonePipelineRequest_SdkV2 as
// a map of string to types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *ClonePipelineRequest_SdkV2) GetTags(ctx context.Context) (map[string]types.String, bool) {
	if m.Tags.IsNull() || m.Tags.IsUnknown() {
		return nil, false
	}
	var v map[string]types.String
	d := m.Tags.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetTags sets the value of the Tags field in ClonePipelineRequest_SdkV2.
func (m *ClonePipelineRequest_SdkV2) SetTags(ctx context.Context, v map[string]types.String) {
	vs := make(map[string]attr.Value, len(v))
	for k, e := range v {
		vs[k] = e
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["tags"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Tags = types.MapValueMust(t, vs)
}

// GetTesting returns the value of the Testing field in ClonePipelineRequest_SdkV2 as
// a PipelineTesting_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *ClonePipelineRequest_SdkV2) GetTesting(ctx context.Context) (PipelineTesting_SdkV2, bool) {
	var e PipelineTesting_SdkV2
	if m.Testing.IsNull() || m.Testing.IsUnknown() {
		return e, false
	}
	var v []PipelineTesting_SdkV2
	d := m.Testing.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetTesting sets the value of the Testing field in ClonePipelineRequest_SdkV2.
func (m *ClonePipelineRequest_SdkV2) SetTesting(ctx context.Context, v PipelineTesting_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["testing"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Testing = types.ListValueMust(t, vs)
}

// GetTrigger returns the value of the Trigger field in ClonePipelineRequest_SdkV2 as
// a PipelineTrigger_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *ClonePipelineRequest_SdkV2) GetTrigger(ctx context.Context) (PipelineTrigger_SdkV2, bool) {
	var e PipelineTrigger_SdkV2
	if m.Trigger.IsNull() || m.Trigger.IsUnknown() {
		return e, false
	}
	var v []PipelineTrigger_SdkV2
	d := m.Trigger.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetTrigger sets the value of the Trigger field in ClonePipelineRequest_SdkV2.
func (m *ClonePipelineRequest_SdkV2) SetTrigger(ctx context.Context, v PipelineTrigger_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["trigger"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Trigger = types.ListValueMust(t, vs)
}

type ClonePipelineResponse_SdkV2 struct {
	// The pipeline id of the cloned pipeline
	PipelineId types.String `tfsdk:"pipeline_id"`
}

func (to *ClonePipelineResponse_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ClonePipelineResponse_SdkV2) {
}

func (to *ClonePipelineResponse_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ClonePipelineResponse_SdkV2) {
}

func (m ClonePipelineResponse_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["pipeline_id"] = attrs["pipeline_id"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ClonePipelineResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ClonePipelineResponse_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ClonePipelineResponse_SdkV2
// only implements ToObjectValue() and Type().
func (m ClonePipelineResponse_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"pipeline_id": m.PipelineId,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ClonePipelineResponse_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"pipeline_id": types.StringType,
		},
	}
}

// Confluence specific options for ingestion
type ConfluenceConnectorOptions_SdkV2 struct {
	// (Optional) Spaces to filter Confluence data on
	IncludeConfluenceSpaces types.List `tfsdk:"include_confluence_spaces"`
}

func (to *ConfluenceConnectorOptions_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ConfluenceConnectorOptions_SdkV2) {
	if !from.IncludeConfluenceSpaces.IsNull() && !from.IncludeConfluenceSpaces.IsUnknown() && to.IncludeConfluenceSpaces.IsNull() && len(from.IncludeConfluenceSpaces.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for IncludeConfluenceSpaces, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.IncludeConfluenceSpaces = from.IncludeConfluenceSpaces
	}
}

func (to *ConfluenceConnectorOptions_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ConfluenceConnectorOptions_SdkV2) {
	if !from.IncludeConfluenceSpaces.IsNull() && !from.IncludeConfluenceSpaces.IsUnknown() && to.IncludeConfluenceSpaces.IsNull() && len(from.IncludeConfluenceSpaces.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for IncludeConfluenceSpaces, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.IncludeConfluenceSpaces = from.IncludeConfluenceSpaces
	}
}

func (m ConfluenceConnectorOptions_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["include_confluence_spaces"] = attrs["include_confluence_spaces"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ConfluenceConnectorOptions.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ConfluenceConnectorOptions_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"include_confluence_spaces": reflect.TypeFor[types.String](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ConfluenceConnectorOptions_SdkV2
// only implements ToObjectValue() and Type().
func (m ConfluenceConnectorOptions_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"include_confluence_spaces": m.IncludeConfluenceSpaces,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ConfluenceConnectorOptions_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"include_confluence_spaces": basetypes.ListType{
				ElemType: types.StringType,
			},
		},
	}
}

// GetIncludeConfluenceSpaces returns the value of the IncludeConfluenceSpaces field in ConfluenceConnectorOptions_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *ConfluenceConnectorOptions_SdkV2) GetIncludeConfluenceSpaces(ctx context.Context) ([]types.String, bool) {
	if m.IncludeConfluenceSpaces.IsNull() || m.IncludeConfluenceSpaces.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.IncludeConfluenceSpaces.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetIncludeConfluenceSpaces sets the value of the IncludeConfluenceSpaces field in ConfluenceConnectorOptions_SdkV2.
func (m *ConfluenceConnectorOptions_SdkV2) SetIncludeConfluenceSpaces(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["include_confluence_spaces"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.IncludeConfluenceSpaces = types.ListValueMust(t, vs)
}

type ConfluentSchemaRegistryOptions_SdkV2 struct {
	// Required: subject name to resolve in the registry.
	Subject types.String `tfsdk:"subject"`
}

func (to *ConfluentSchemaRegistryOptions_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ConfluentSchemaRegistryOptions_SdkV2) {
}

func (to *ConfluentSchemaRegistryOptions_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ConfluentSchemaRegistryOptions_SdkV2) {
}

func (m ConfluentSchemaRegistryOptions_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["subject"] = attrs["subject"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ConfluentSchemaRegistryOptions.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ConfluentSchemaRegistryOptions_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ConfluentSchemaRegistryOptions_SdkV2
// only implements ToObjectValue() and Type().
func (m ConfluentSchemaRegistryOptions_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"subject": m.Subject,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ConfluentSchemaRegistryOptions_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"subject": types.StringType,
		},
	}
}

type ConnectionParameters_SdkV2 struct {
	// Source catalog for initial connection. This is necessary for schema
	// exploration in some database systems like Oracle, and optional but
	// nice-to-have in some other database systems like Postgres. For Oracle
	// databases, this maps to a service name.
	SourceCatalog types.String `tfsdk:"source_catalog"`
}

func (to *ConnectionParameters_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ConnectionParameters_SdkV2) {
}

func (to *ConnectionParameters_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ConnectionParameters_SdkV2) {
}

func (m ConnectionParameters_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["source_catalog"] = attrs["source_catalog"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ConnectionParameters.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ConnectionParameters_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ConnectionParameters_SdkV2
// only implements ToObjectValue() and Type().
func (m ConnectionParameters_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"source_catalog": m.SourceCatalog,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ConnectionParameters_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"source_catalog": types.StringType,
		},
	}
}

// Wrapper message for source-specific options to support multiple connector
// types
type ConnectorOptions_SdkV2 struct {
	AdobeAnalyticsOptions types.List `tfsdk:"adobe_analytics_options"`
	// Connector-specific options for API Source connectors.
	ApiSourceConnectorOptions types.List `tfsdk:"api_source_connector_options"`

	ConfluenceOptions types.List `tfsdk:"confluence_options"`

	GdriveOptions types.List `tfsdk:"gdrive_options"`
	// Google Ads options for this object, such as the lookback window, sync
	// start date and custom report definition.
	GoogleAdsOptions types.List `tfsdk:"google_ads_options"`

	JiraOptions types.List `tfsdk:"jira_options"`

	KafkaOptions types.List `tfsdk:"kafka_options"`

	LinkedinAdsOptions types.List `tfsdk:"linkedin_ads_options"`

	MarketoOptions types.List `tfsdk:"marketo_options"`

	MetaAdsOptions types.List `tfsdk:"meta_ads_options"`

	OnedriveOptions types.List `tfsdk:"onedrive_options"`

	OutlookOptions types.List `tfsdk:"outlook_options"`

	RabbitmqOptions types.List `tfsdk:"rabbitmq_options"`

	RedditAdsOptions types.List `tfsdk:"reddit_ads_options"`

	SharepointOptions types.List `tfsdk:"sharepoint_options"`

	SmartsheetOptions types.List `tfsdk:"smartsheet_options"`
	// TikTok Ads options for this object, such as the lookback window, sync
	// start date and custom report definition.
	TiktokAdsOptions types.List `tfsdk:"tiktok_ads_options"`

	ZendeskSupportOptions types.List `tfsdk:"zendesk_support_options"`
}

func (to *ConnectorOptions_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ConnectorOptions_SdkV2) {
	if !from.AdobeAnalyticsOptions.IsNull() && !from.AdobeAnalyticsOptions.IsUnknown() {
		if toAdobeAnalyticsOptions, ok := to.GetAdobeAnalyticsOptions(ctx); ok {
			if fromAdobeAnalyticsOptions, ok := from.GetAdobeAnalyticsOptions(ctx); ok {
				// Recursively sync the fields of AdobeAnalyticsOptions
				toAdobeAnalyticsOptions.SyncFieldsDuringCreateOrUpdate(ctx, fromAdobeAnalyticsOptions)
				to.SetAdobeAnalyticsOptions(ctx, toAdobeAnalyticsOptions)
			}
		}
	}
	if !from.ApiSourceConnectorOptions.IsNull() && !from.ApiSourceConnectorOptions.IsUnknown() {
		if toApiSourceConnectorOptions, ok := to.GetApiSourceConnectorOptions(ctx); ok {
			if fromApiSourceConnectorOptions, ok := from.GetApiSourceConnectorOptions(ctx); ok {
				// Recursively sync the fields of ApiSourceConnectorOptions
				toApiSourceConnectorOptions.SyncFieldsDuringCreateOrUpdate(ctx, fromApiSourceConnectorOptions)
				to.SetApiSourceConnectorOptions(ctx, toApiSourceConnectorOptions)
			}
		}
	}
	if !from.ConfluenceOptions.IsNull() && !from.ConfluenceOptions.IsUnknown() {
		if toConfluenceOptions, ok := to.GetConfluenceOptions(ctx); ok {
			if fromConfluenceOptions, ok := from.GetConfluenceOptions(ctx); ok {
				// Recursively sync the fields of ConfluenceOptions
				toConfluenceOptions.SyncFieldsDuringCreateOrUpdate(ctx, fromConfluenceOptions)
				to.SetConfluenceOptions(ctx, toConfluenceOptions)
			}
		}
	}
	if !from.GdriveOptions.IsNull() && !from.GdriveOptions.IsUnknown() {
		if toGdriveOptions, ok := to.GetGdriveOptions(ctx); ok {
			if fromGdriveOptions, ok := from.GetGdriveOptions(ctx); ok {
				// Recursively sync the fields of GdriveOptions
				toGdriveOptions.SyncFieldsDuringCreateOrUpdate(ctx, fromGdriveOptions)
				to.SetGdriveOptions(ctx, toGdriveOptions)
			}
		}
	}
	if !from.GoogleAdsOptions.IsNull() && !from.GoogleAdsOptions.IsUnknown() {
		if toGoogleAdsOptions, ok := to.GetGoogleAdsOptions(ctx); ok {
			if fromGoogleAdsOptions, ok := from.GetGoogleAdsOptions(ctx); ok {
				// Recursively sync the fields of GoogleAdsOptions
				toGoogleAdsOptions.SyncFieldsDuringCreateOrUpdate(ctx, fromGoogleAdsOptions)
				to.SetGoogleAdsOptions(ctx, toGoogleAdsOptions)
			}
		}
	}
	if !from.JiraOptions.IsNull() && !from.JiraOptions.IsUnknown() {
		if toJiraOptions, ok := to.GetJiraOptions(ctx); ok {
			if fromJiraOptions, ok := from.GetJiraOptions(ctx); ok {
				// Recursively sync the fields of JiraOptions
				toJiraOptions.SyncFieldsDuringCreateOrUpdate(ctx, fromJiraOptions)
				to.SetJiraOptions(ctx, toJiraOptions)
			}
		}
	}
	if !from.KafkaOptions.IsNull() && !from.KafkaOptions.IsUnknown() {
		if toKafkaOptions, ok := to.GetKafkaOptions(ctx); ok {
			if fromKafkaOptions, ok := from.GetKafkaOptions(ctx); ok {
				// Recursively sync the fields of KafkaOptions
				toKafkaOptions.SyncFieldsDuringCreateOrUpdate(ctx, fromKafkaOptions)
				to.SetKafkaOptions(ctx, toKafkaOptions)
			}
		}
	}
	if !from.LinkedinAdsOptions.IsNull() && !from.LinkedinAdsOptions.IsUnknown() {
		if toLinkedinAdsOptions, ok := to.GetLinkedinAdsOptions(ctx); ok {
			if fromLinkedinAdsOptions, ok := from.GetLinkedinAdsOptions(ctx); ok {
				// Recursively sync the fields of LinkedinAdsOptions
				toLinkedinAdsOptions.SyncFieldsDuringCreateOrUpdate(ctx, fromLinkedinAdsOptions)
				to.SetLinkedinAdsOptions(ctx, toLinkedinAdsOptions)
			}
		}
	}
	if !from.MarketoOptions.IsNull() && !from.MarketoOptions.IsUnknown() {
		if toMarketoOptions, ok := to.GetMarketoOptions(ctx); ok {
			if fromMarketoOptions, ok := from.GetMarketoOptions(ctx); ok {
				// Recursively sync the fields of MarketoOptions
				toMarketoOptions.SyncFieldsDuringCreateOrUpdate(ctx, fromMarketoOptions)
				to.SetMarketoOptions(ctx, toMarketoOptions)
			}
		}
	}
	if !from.MetaAdsOptions.IsNull() && !from.MetaAdsOptions.IsUnknown() {
		if toMetaAdsOptions, ok := to.GetMetaAdsOptions(ctx); ok {
			if fromMetaAdsOptions, ok := from.GetMetaAdsOptions(ctx); ok {
				// Recursively sync the fields of MetaAdsOptions
				toMetaAdsOptions.SyncFieldsDuringCreateOrUpdate(ctx, fromMetaAdsOptions)
				to.SetMetaAdsOptions(ctx, toMetaAdsOptions)
			}
		}
	}
	if !from.OnedriveOptions.IsNull() && !from.OnedriveOptions.IsUnknown() {
		if toOnedriveOptions, ok := to.GetOnedriveOptions(ctx); ok {
			if fromOnedriveOptions, ok := from.GetOnedriveOptions(ctx); ok {
				// Recursively sync the fields of OnedriveOptions
				toOnedriveOptions.SyncFieldsDuringCreateOrUpdate(ctx, fromOnedriveOptions)
				to.SetOnedriveOptions(ctx, toOnedriveOptions)
			}
		}
	}
	if !from.OutlookOptions.IsNull() && !from.OutlookOptions.IsUnknown() {
		if toOutlookOptions, ok := to.GetOutlookOptions(ctx); ok {
			if fromOutlookOptions, ok := from.GetOutlookOptions(ctx); ok {
				// Recursively sync the fields of OutlookOptions
				toOutlookOptions.SyncFieldsDuringCreateOrUpdate(ctx, fromOutlookOptions)
				to.SetOutlookOptions(ctx, toOutlookOptions)
			}
		}
	}
	if !from.RabbitmqOptions.IsNull() && !from.RabbitmqOptions.IsUnknown() {
		if toRabbitmqOptions, ok := to.GetRabbitmqOptions(ctx); ok {
			if fromRabbitmqOptions, ok := from.GetRabbitmqOptions(ctx); ok {
				// Recursively sync the fields of RabbitmqOptions
				toRabbitmqOptions.SyncFieldsDuringCreateOrUpdate(ctx, fromRabbitmqOptions)
				to.SetRabbitmqOptions(ctx, toRabbitmqOptions)
			}
		}
	}
	if !from.RedditAdsOptions.IsNull() && !from.RedditAdsOptions.IsUnknown() {
		if toRedditAdsOptions, ok := to.GetRedditAdsOptions(ctx); ok {
			if fromRedditAdsOptions, ok := from.GetRedditAdsOptions(ctx); ok {
				// Recursively sync the fields of RedditAdsOptions
				toRedditAdsOptions.SyncFieldsDuringCreateOrUpdate(ctx, fromRedditAdsOptions)
				to.SetRedditAdsOptions(ctx, toRedditAdsOptions)
			}
		}
	}
	if !from.SharepointOptions.IsNull() && !from.SharepointOptions.IsUnknown() {
		if toSharepointOptions, ok := to.GetSharepointOptions(ctx); ok {
			if fromSharepointOptions, ok := from.GetSharepointOptions(ctx); ok {
				// Recursively sync the fields of SharepointOptions
				toSharepointOptions.SyncFieldsDuringCreateOrUpdate(ctx, fromSharepointOptions)
				to.SetSharepointOptions(ctx, toSharepointOptions)
			}
		}
	}
	if !from.SmartsheetOptions.IsNull() && !from.SmartsheetOptions.IsUnknown() {
		if toSmartsheetOptions, ok := to.GetSmartsheetOptions(ctx); ok {
			if fromSmartsheetOptions, ok := from.GetSmartsheetOptions(ctx); ok {
				// Recursively sync the fields of SmartsheetOptions
				toSmartsheetOptions.SyncFieldsDuringCreateOrUpdate(ctx, fromSmartsheetOptions)
				to.SetSmartsheetOptions(ctx, toSmartsheetOptions)
			}
		}
	}
	if !from.TiktokAdsOptions.IsNull() && !from.TiktokAdsOptions.IsUnknown() {
		if toTiktokAdsOptions, ok := to.GetTiktokAdsOptions(ctx); ok {
			if fromTiktokAdsOptions, ok := from.GetTiktokAdsOptions(ctx); ok {
				// Recursively sync the fields of TiktokAdsOptions
				toTiktokAdsOptions.SyncFieldsDuringCreateOrUpdate(ctx, fromTiktokAdsOptions)
				to.SetTiktokAdsOptions(ctx, toTiktokAdsOptions)
			}
		}
	}
	if !from.ZendeskSupportOptions.IsNull() && !from.ZendeskSupportOptions.IsUnknown() {
		if toZendeskSupportOptions, ok := to.GetZendeskSupportOptions(ctx); ok {
			if fromZendeskSupportOptions, ok := from.GetZendeskSupportOptions(ctx); ok {
				// Recursively sync the fields of ZendeskSupportOptions
				toZendeskSupportOptions.SyncFieldsDuringCreateOrUpdate(ctx, fromZendeskSupportOptions)
				to.SetZendeskSupportOptions(ctx, toZendeskSupportOptions)
			}
		}
	}
}

func (to *ConnectorOptions_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ConnectorOptions_SdkV2) {
	if !from.AdobeAnalyticsOptions.IsNull() && !from.AdobeAnalyticsOptions.IsUnknown() {
		if toAdobeAnalyticsOptions, ok := to.GetAdobeAnalyticsOptions(ctx); ok {
			if fromAdobeAnalyticsOptions, ok := from.GetAdobeAnalyticsOptions(ctx); ok {
				toAdobeAnalyticsOptions.SyncFieldsDuringRead(ctx, fromAdobeAnalyticsOptions)
				to.SetAdobeAnalyticsOptions(ctx, toAdobeAnalyticsOptions)
			}
		}
	}
	if !from.ApiSourceConnectorOptions.IsNull() && !from.ApiSourceConnectorOptions.IsUnknown() {
		if toApiSourceConnectorOptions, ok := to.GetApiSourceConnectorOptions(ctx); ok {
			if fromApiSourceConnectorOptions, ok := from.GetApiSourceConnectorOptions(ctx); ok {
				toApiSourceConnectorOptions.SyncFieldsDuringRead(ctx, fromApiSourceConnectorOptions)
				to.SetApiSourceConnectorOptions(ctx, toApiSourceConnectorOptions)
			}
		}
	}
	if !from.ConfluenceOptions.IsNull() && !from.ConfluenceOptions.IsUnknown() {
		if toConfluenceOptions, ok := to.GetConfluenceOptions(ctx); ok {
			if fromConfluenceOptions, ok := from.GetConfluenceOptions(ctx); ok {
				toConfluenceOptions.SyncFieldsDuringRead(ctx, fromConfluenceOptions)
				to.SetConfluenceOptions(ctx, toConfluenceOptions)
			}
		}
	}
	if !from.GdriveOptions.IsNull() && !from.GdriveOptions.IsUnknown() {
		if toGdriveOptions, ok := to.GetGdriveOptions(ctx); ok {
			if fromGdriveOptions, ok := from.GetGdriveOptions(ctx); ok {
				toGdriveOptions.SyncFieldsDuringRead(ctx, fromGdriveOptions)
				to.SetGdriveOptions(ctx, toGdriveOptions)
			}
		}
	}
	if !from.GoogleAdsOptions.IsNull() && !from.GoogleAdsOptions.IsUnknown() {
		if toGoogleAdsOptions, ok := to.GetGoogleAdsOptions(ctx); ok {
			if fromGoogleAdsOptions, ok := from.GetGoogleAdsOptions(ctx); ok {
				toGoogleAdsOptions.SyncFieldsDuringRead(ctx, fromGoogleAdsOptions)
				to.SetGoogleAdsOptions(ctx, toGoogleAdsOptions)
			}
		}
	}
	if !from.JiraOptions.IsNull() && !from.JiraOptions.IsUnknown() {
		if toJiraOptions, ok := to.GetJiraOptions(ctx); ok {
			if fromJiraOptions, ok := from.GetJiraOptions(ctx); ok {
				toJiraOptions.SyncFieldsDuringRead(ctx, fromJiraOptions)
				to.SetJiraOptions(ctx, toJiraOptions)
			}
		}
	}
	if !from.KafkaOptions.IsNull() && !from.KafkaOptions.IsUnknown() {
		if toKafkaOptions, ok := to.GetKafkaOptions(ctx); ok {
			if fromKafkaOptions, ok := from.GetKafkaOptions(ctx); ok {
				toKafkaOptions.SyncFieldsDuringRead(ctx, fromKafkaOptions)
				to.SetKafkaOptions(ctx, toKafkaOptions)
			}
		}
	}
	if !from.LinkedinAdsOptions.IsNull() && !from.LinkedinAdsOptions.IsUnknown() {
		if toLinkedinAdsOptions, ok := to.GetLinkedinAdsOptions(ctx); ok {
			if fromLinkedinAdsOptions, ok := from.GetLinkedinAdsOptions(ctx); ok {
				toLinkedinAdsOptions.SyncFieldsDuringRead(ctx, fromLinkedinAdsOptions)
				to.SetLinkedinAdsOptions(ctx, toLinkedinAdsOptions)
			}
		}
	}
	if !from.MarketoOptions.IsNull() && !from.MarketoOptions.IsUnknown() {
		if toMarketoOptions, ok := to.GetMarketoOptions(ctx); ok {
			if fromMarketoOptions, ok := from.GetMarketoOptions(ctx); ok {
				toMarketoOptions.SyncFieldsDuringRead(ctx, fromMarketoOptions)
				to.SetMarketoOptions(ctx, toMarketoOptions)
			}
		}
	}
	if !from.MetaAdsOptions.IsNull() && !from.MetaAdsOptions.IsUnknown() {
		if toMetaAdsOptions, ok := to.GetMetaAdsOptions(ctx); ok {
			if fromMetaAdsOptions, ok := from.GetMetaAdsOptions(ctx); ok {
				toMetaAdsOptions.SyncFieldsDuringRead(ctx, fromMetaAdsOptions)
				to.SetMetaAdsOptions(ctx, toMetaAdsOptions)
			}
		}
	}
	if !from.OnedriveOptions.IsNull() && !from.OnedriveOptions.IsUnknown() {
		if toOnedriveOptions, ok := to.GetOnedriveOptions(ctx); ok {
			if fromOnedriveOptions, ok := from.GetOnedriveOptions(ctx); ok {
				toOnedriveOptions.SyncFieldsDuringRead(ctx, fromOnedriveOptions)
				to.SetOnedriveOptions(ctx, toOnedriveOptions)
			}
		}
	}
	if !from.OutlookOptions.IsNull() && !from.OutlookOptions.IsUnknown() {
		if toOutlookOptions, ok := to.GetOutlookOptions(ctx); ok {
			if fromOutlookOptions, ok := from.GetOutlookOptions(ctx); ok {
				toOutlookOptions.SyncFieldsDuringRead(ctx, fromOutlookOptions)
				to.SetOutlookOptions(ctx, toOutlookOptions)
			}
		}
	}
	if !from.RabbitmqOptions.IsNull() && !from.RabbitmqOptions.IsUnknown() {
		if toRabbitmqOptions, ok := to.GetRabbitmqOptions(ctx); ok {
			if fromRabbitmqOptions, ok := from.GetRabbitmqOptions(ctx); ok {
				toRabbitmqOptions.SyncFieldsDuringRead(ctx, fromRabbitmqOptions)
				to.SetRabbitmqOptions(ctx, toRabbitmqOptions)
			}
		}
	}
	if !from.RedditAdsOptions.IsNull() && !from.RedditAdsOptions.IsUnknown() {
		if toRedditAdsOptions, ok := to.GetRedditAdsOptions(ctx); ok {
			if fromRedditAdsOptions, ok := from.GetRedditAdsOptions(ctx); ok {
				toRedditAdsOptions.SyncFieldsDuringRead(ctx, fromRedditAdsOptions)
				to.SetRedditAdsOptions(ctx, toRedditAdsOptions)
			}
		}
	}
	if !from.SharepointOptions.IsNull() && !from.SharepointOptions.IsUnknown() {
		if toSharepointOptions, ok := to.GetSharepointOptions(ctx); ok {
			if fromSharepointOptions, ok := from.GetSharepointOptions(ctx); ok {
				toSharepointOptions.SyncFieldsDuringRead(ctx, fromSharepointOptions)
				to.SetSharepointOptions(ctx, toSharepointOptions)
			}
		}
	}
	if !from.SmartsheetOptions.IsNull() && !from.SmartsheetOptions.IsUnknown() {
		if toSmartsheetOptions, ok := to.GetSmartsheetOptions(ctx); ok {
			if fromSmartsheetOptions, ok := from.GetSmartsheetOptions(ctx); ok {
				toSmartsheetOptions.SyncFieldsDuringRead(ctx, fromSmartsheetOptions)
				to.SetSmartsheetOptions(ctx, toSmartsheetOptions)
			}
		}
	}
	if !from.TiktokAdsOptions.IsNull() && !from.TiktokAdsOptions.IsUnknown() {
		if toTiktokAdsOptions, ok := to.GetTiktokAdsOptions(ctx); ok {
			if fromTiktokAdsOptions, ok := from.GetTiktokAdsOptions(ctx); ok {
				toTiktokAdsOptions.SyncFieldsDuringRead(ctx, fromTiktokAdsOptions)
				to.SetTiktokAdsOptions(ctx, toTiktokAdsOptions)
			}
		}
	}
	if !from.ZendeskSupportOptions.IsNull() && !from.ZendeskSupportOptions.IsUnknown() {
		if toZendeskSupportOptions, ok := to.GetZendeskSupportOptions(ctx); ok {
			if fromZendeskSupportOptions, ok := from.GetZendeskSupportOptions(ctx); ok {
				toZendeskSupportOptions.SyncFieldsDuringRead(ctx, fromZendeskSupportOptions)
				to.SetZendeskSupportOptions(ctx, toZendeskSupportOptions)
			}
		}
	}
}

func (m ConnectorOptions_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["adobe_analytics_options"] = attrs["adobe_analytics_options"].SetOptional()
	attrs["adobe_analytics_options"] = attrs["adobe_analytics_options"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["api_source_connector_options"] = attrs["api_source_connector_options"].SetOptional()
	attrs["api_source_connector_options"] = attrs["api_source_connector_options"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["confluence_options"] = attrs["confluence_options"].SetOptional()
	attrs["confluence_options"] = attrs["confluence_options"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["gdrive_options"] = attrs["gdrive_options"].SetOptional()
	attrs["gdrive_options"] = attrs["gdrive_options"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["google_ads_options"] = attrs["google_ads_options"].SetOptional()
	attrs["google_ads_options"] = attrs["google_ads_options"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["jira_options"] = attrs["jira_options"].SetOptional()
	attrs["jira_options"] = attrs["jira_options"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["kafka_options"] = attrs["kafka_options"].SetOptional()
	attrs["kafka_options"] = attrs["kafka_options"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["linkedin_ads_options"] = attrs["linkedin_ads_options"].SetOptional()
	attrs["linkedin_ads_options"] = attrs["linkedin_ads_options"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["marketo_options"] = attrs["marketo_options"].SetOptional()
	attrs["marketo_options"] = attrs["marketo_options"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["meta_ads_options"] = attrs["meta_ads_options"].SetOptional()
	attrs["meta_ads_options"] = attrs["meta_ads_options"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["onedrive_options"] = attrs["onedrive_options"].SetOptional()
	attrs["onedrive_options"] = attrs["onedrive_options"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["outlook_options"] = attrs["outlook_options"].SetOptional()
	attrs["outlook_options"] = attrs["outlook_options"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["rabbitmq_options"] = attrs["rabbitmq_options"].SetOptional()
	attrs["rabbitmq_options"] = attrs["rabbitmq_options"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["reddit_ads_options"] = attrs["reddit_ads_options"].SetOptional()
	attrs["reddit_ads_options"] = attrs["reddit_ads_options"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["sharepoint_options"] = attrs["sharepoint_options"].SetOptional()
	attrs["sharepoint_options"] = attrs["sharepoint_options"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["smartsheet_options"] = attrs["smartsheet_options"].SetOptional()
	attrs["smartsheet_options"] = attrs["smartsheet_options"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["tiktok_ads_options"] = attrs["tiktok_ads_options"].SetOptional()
	attrs["tiktok_ads_options"] = attrs["tiktok_ads_options"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["zendesk_support_options"] = attrs["zendesk_support_options"].SetOptional()
	attrs["zendesk_support_options"] = attrs["zendesk_support_options"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ConnectorOptions.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ConnectorOptions_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"adobe_analytics_options":      reflect.TypeFor[AdobeAnalyticsOptions_SdkV2](),
		"api_source_connector_options": reflect.TypeFor[ApiSourceConnectorOptions_SdkV2](),
		"confluence_options":           reflect.TypeFor[ConfluenceConnectorOptions_SdkV2](),
		"gdrive_options":               reflect.TypeFor[GoogleDriveOptions_SdkV2](),
		"google_ads_options":           reflect.TypeFor[GoogleAdsOptions_SdkV2](),
		"jira_options":                 reflect.TypeFor[JiraConnectorOptions_SdkV2](),
		"kafka_options":                reflect.TypeFor[KafkaOptions_SdkV2](),
		"linkedin_ads_options":         reflect.TypeFor[LinkedInAdsOptions_SdkV2](),
		"marketo_options":              reflect.TypeFor[MarketoOptions_SdkV2](),
		"meta_ads_options":             reflect.TypeFor[MetaMarketingOptions_SdkV2](),
		"onedrive_options":             reflect.TypeFor[OneDriveOptions_SdkV2](),
		"outlook_options":              reflect.TypeFor[OutlookOptions_SdkV2](),
		"rabbitmq_options":             reflect.TypeFor[RabbitmqOptions_SdkV2](),
		"reddit_ads_options":           reflect.TypeFor[RedditAdsOptions_SdkV2](),
		"sharepoint_options":           reflect.TypeFor[SharepointOptions_SdkV2](),
		"smartsheet_options":           reflect.TypeFor[SmartsheetOptions_SdkV2](),
		"tiktok_ads_options":           reflect.TypeFor[TikTokAdsOptions_SdkV2](),
		"zendesk_support_options":      reflect.TypeFor[ZendeskSupportOptions_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ConnectorOptions_SdkV2
// only implements ToObjectValue() and Type().
func (m ConnectorOptions_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"adobe_analytics_options":      m.AdobeAnalyticsOptions,
			"api_source_connector_options": m.ApiSourceConnectorOptions,
			"confluence_options":           m.ConfluenceOptions,
			"gdrive_options":               m.GdriveOptions,
			"google_ads_options":           m.GoogleAdsOptions,
			"jira_options":                 m.JiraOptions,
			"kafka_options":                m.KafkaOptions,
			"linkedin_ads_options":         m.LinkedinAdsOptions,
			"marketo_options":              m.MarketoOptions,
			"meta_ads_options":             m.MetaAdsOptions,
			"onedrive_options":             m.OnedriveOptions,
			"outlook_options":              m.OutlookOptions,
			"rabbitmq_options":             m.RabbitmqOptions,
			"reddit_ads_options":           m.RedditAdsOptions,
			"sharepoint_options":           m.SharepointOptions,
			"smartsheet_options":           m.SmartsheetOptions,
			"tiktok_ads_options":           m.TiktokAdsOptions,
			"zendesk_support_options":      m.ZendeskSupportOptions,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ConnectorOptions_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"adobe_analytics_options": basetypes.ListType{
				ElemType: AdobeAnalyticsOptions_SdkV2{}.Type(ctx),
			},
			"api_source_connector_options": basetypes.ListType{
				ElemType: ApiSourceConnectorOptions_SdkV2{}.Type(ctx),
			},
			"confluence_options": basetypes.ListType{
				ElemType: ConfluenceConnectorOptions_SdkV2{}.Type(ctx),
			},
			"gdrive_options": basetypes.ListType{
				ElemType: GoogleDriveOptions_SdkV2{}.Type(ctx),
			},
			"google_ads_options": basetypes.ListType{
				ElemType: GoogleAdsOptions_SdkV2{}.Type(ctx),
			},
			"jira_options": basetypes.ListType{
				ElemType: JiraConnectorOptions_SdkV2{}.Type(ctx),
			},
			"kafka_options": basetypes.ListType{
				ElemType: KafkaOptions_SdkV2{}.Type(ctx),
			},
			"linkedin_ads_options": basetypes.ListType{
				ElemType: LinkedInAdsOptions_SdkV2{}.Type(ctx),
			},
			"marketo_options": basetypes.ListType{
				ElemType: MarketoOptions_SdkV2{}.Type(ctx),
			},
			"meta_ads_options": basetypes.ListType{
				ElemType: MetaMarketingOptions_SdkV2{}.Type(ctx),
			},
			"onedrive_options": basetypes.ListType{
				ElemType: OneDriveOptions_SdkV2{}.Type(ctx),
			},
			"outlook_options": basetypes.ListType{
				ElemType: OutlookOptions_SdkV2{}.Type(ctx),
			},
			"rabbitmq_options": basetypes.ListType{
				ElemType: RabbitmqOptions_SdkV2{}.Type(ctx),
			},
			"reddit_ads_options": basetypes.ListType{
				ElemType: RedditAdsOptions_SdkV2{}.Type(ctx),
			},
			"sharepoint_options": basetypes.ListType{
				ElemType: SharepointOptions_SdkV2{}.Type(ctx),
			},
			"smartsheet_options": basetypes.ListType{
				ElemType: SmartsheetOptions_SdkV2{}.Type(ctx),
			},
			"tiktok_ads_options": basetypes.ListType{
				ElemType: TikTokAdsOptions_SdkV2{}.Type(ctx),
			},
			"zendesk_support_options": basetypes.ListType{
				ElemType: ZendeskSupportOptions_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetAdobeAnalyticsOptions returns the value of the AdobeAnalyticsOptions field in ConnectorOptions_SdkV2 as
// a AdobeAnalyticsOptions_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *ConnectorOptions_SdkV2) GetAdobeAnalyticsOptions(ctx context.Context) (AdobeAnalyticsOptions_SdkV2, bool) {
	var e AdobeAnalyticsOptions_SdkV2
	if m.AdobeAnalyticsOptions.IsNull() || m.AdobeAnalyticsOptions.IsUnknown() {
		return e, false
	}
	var v []AdobeAnalyticsOptions_SdkV2
	d := m.AdobeAnalyticsOptions.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetAdobeAnalyticsOptions sets the value of the AdobeAnalyticsOptions field in ConnectorOptions_SdkV2.
func (m *ConnectorOptions_SdkV2) SetAdobeAnalyticsOptions(ctx context.Context, v AdobeAnalyticsOptions_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["adobe_analytics_options"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.AdobeAnalyticsOptions = types.ListValueMust(t, vs)
}

// GetApiSourceConnectorOptions returns the value of the ApiSourceConnectorOptions field in ConnectorOptions_SdkV2 as
// a ApiSourceConnectorOptions_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *ConnectorOptions_SdkV2) GetApiSourceConnectorOptions(ctx context.Context) (ApiSourceConnectorOptions_SdkV2, bool) {
	var e ApiSourceConnectorOptions_SdkV2
	if m.ApiSourceConnectorOptions.IsNull() || m.ApiSourceConnectorOptions.IsUnknown() {
		return e, false
	}
	var v []ApiSourceConnectorOptions_SdkV2
	d := m.ApiSourceConnectorOptions.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetApiSourceConnectorOptions sets the value of the ApiSourceConnectorOptions field in ConnectorOptions_SdkV2.
func (m *ConnectorOptions_SdkV2) SetApiSourceConnectorOptions(ctx context.Context, v ApiSourceConnectorOptions_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["api_source_connector_options"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.ApiSourceConnectorOptions = types.ListValueMust(t, vs)
}

// GetConfluenceOptions returns the value of the ConfluenceOptions field in ConnectorOptions_SdkV2 as
// a ConfluenceConnectorOptions_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *ConnectorOptions_SdkV2) GetConfluenceOptions(ctx context.Context) (ConfluenceConnectorOptions_SdkV2, bool) {
	var e ConfluenceConnectorOptions_SdkV2
	if m.ConfluenceOptions.IsNull() || m.ConfluenceOptions.IsUnknown() {
		return e, false
	}
	var v []ConfluenceConnectorOptions_SdkV2
	d := m.ConfluenceOptions.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetConfluenceOptions sets the value of the ConfluenceOptions field in ConnectorOptions_SdkV2.
func (m *ConnectorOptions_SdkV2) SetConfluenceOptions(ctx context.Context, v ConfluenceConnectorOptions_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["confluence_options"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.ConfluenceOptions = types.ListValueMust(t, vs)
}

// GetGdriveOptions returns the value of the GdriveOptions field in ConnectorOptions_SdkV2 as
// a GoogleDriveOptions_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *ConnectorOptions_SdkV2) GetGdriveOptions(ctx context.Context) (GoogleDriveOptions_SdkV2, bool) {
	var e GoogleDriveOptions_SdkV2
	if m.GdriveOptions.IsNull() || m.GdriveOptions.IsUnknown() {
		return e, false
	}
	var v []GoogleDriveOptions_SdkV2
	d := m.GdriveOptions.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetGdriveOptions sets the value of the GdriveOptions field in ConnectorOptions_SdkV2.
func (m *ConnectorOptions_SdkV2) SetGdriveOptions(ctx context.Context, v GoogleDriveOptions_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["gdrive_options"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.GdriveOptions = types.ListValueMust(t, vs)
}

// GetGoogleAdsOptions returns the value of the GoogleAdsOptions field in ConnectorOptions_SdkV2 as
// a GoogleAdsOptions_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *ConnectorOptions_SdkV2) GetGoogleAdsOptions(ctx context.Context) (GoogleAdsOptions_SdkV2, bool) {
	var e GoogleAdsOptions_SdkV2
	if m.GoogleAdsOptions.IsNull() || m.GoogleAdsOptions.IsUnknown() {
		return e, false
	}
	var v []GoogleAdsOptions_SdkV2
	d := m.GoogleAdsOptions.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetGoogleAdsOptions sets the value of the GoogleAdsOptions field in ConnectorOptions_SdkV2.
func (m *ConnectorOptions_SdkV2) SetGoogleAdsOptions(ctx context.Context, v GoogleAdsOptions_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["google_ads_options"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.GoogleAdsOptions = types.ListValueMust(t, vs)
}

// GetJiraOptions returns the value of the JiraOptions field in ConnectorOptions_SdkV2 as
// a JiraConnectorOptions_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *ConnectorOptions_SdkV2) GetJiraOptions(ctx context.Context) (JiraConnectorOptions_SdkV2, bool) {
	var e JiraConnectorOptions_SdkV2
	if m.JiraOptions.IsNull() || m.JiraOptions.IsUnknown() {
		return e, false
	}
	var v []JiraConnectorOptions_SdkV2
	d := m.JiraOptions.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetJiraOptions sets the value of the JiraOptions field in ConnectorOptions_SdkV2.
func (m *ConnectorOptions_SdkV2) SetJiraOptions(ctx context.Context, v JiraConnectorOptions_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["jira_options"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.JiraOptions = types.ListValueMust(t, vs)
}

// GetKafkaOptions returns the value of the KafkaOptions field in ConnectorOptions_SdkV2 as
// a KafkaOptions_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *ConnectorOptions_SdkV2) GetKafkaOptions(ctx context.Context) (KafkaOptions_SdkV2, bool) {
	var e KafkaOptions_SdkV2
	if m.KafkaOptions.IsNull() || m.KafkaOptions.IsUnknown() {
		return e, false
	}
	var v []KafkaOptions_SdkV2
	d := m.KafkaOptions.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetKafkaOptions sets the value of the KafkaOptions field in ConnectorOptions_SdkV2.
func (m *ConnectorOptions_SdkV2) SetKafkaOptions(ctx context.Context, v KafkaOptions_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["kafka_options"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.KafkaOptions = types.ListValueMust(t, vs)
}

// GetLinkedinAdsOptions returns the value of the LinkedinAdsOptions field in ConnectorOptions_SdkV2 as
// a LinkedInAdsOptions_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *ConnectorOptions_SdkV2) GetLinkedinAdsOptions(ctx context.Context) (LinkedInAdsOptions_SdkV2, bool) {
	var e LinkedInAdsOptions_SdkV2
	if m.LinkedinAdsOptions.IsNull() || m.LinkedinAdsOptions.IsUnknown() {
		return e, false
	}
	var v []LinkedInAdsOptions_SdkV2
	d := m.LinkedinAdsOptions.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetLinkedinAdsOptions sets the value of the LinkedinAdsOptions field in ConnectorOptions_SdkV2.
func (m *ConnectorOptions_SdkV2) SetLinkedinAdsOptions(ctx context.Context, v LinkedInAdsOptions_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["linkedin_ads_options"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.LinkedinAdsOptions = types.ListValueMust(t, vs)
}

// GetMarketoOptions returns the value of the MarketoOptions field in ConnectorOptions_SdkV2 as
// a MarketoOptions_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *ConnectorOptions_SdkV2) GetMarketoOptions(ctx context.Context) (MarketoOptions_SdkV2, bool) {
	var e MarketoOptions_SdkV2
	if m.MarketoOptions.IsNull() || m.MarketoOptions.IsUnknown() {
		return e, false
	}
	var v []MarketoOptions_SdkV2
	d := m.MarketoOptions.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetMarketoOptions sets the value of the MarketoOptions field in ConnectorOptions_SdkV2.
func (m *ConnectorOptions_SdkV2) SetMarketoOptions(ctx context.Context, v MarketoOptions_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["marketo_options"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.MarketoOptions = types.ListValueMust(t, vs)
}

// GetMetaAdsOptions returns the value of the MetaAdsOptions field in ConnectorOptions_SdkV2 as
// a MetaMarketingOptions_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *ConnectorOptions_SdkV2) GetMetaAdsOptions(ctx context.Context) (MetaMarketingOptions_SdkV2, bool) {
	var e MetaMarketingOptions_SdkV2
	if m.MetaAdsOptions.IsNull() || m.MetaAdsOptions.IsUnknown() {
		return e, false
	}
	var v []MetaMarketingOptions_SdkV2
	d := m.MetaAdsOptions.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetMetaAdsOptions sets the value of the MetaAdsOptions field in ConnectorOptions_SdkV2.
func (m *ConnectorOptions_SdkV2) SetMetaAdsOptions(ctx context.Context, v MetaMarketingOptions_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["meta_ads_options"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.MetaAdsOptions = types.ListValueMust(t, vs)
}

// GetOnedriveOptions returns the value of the OnedriveOptions field in ConnectorOptions_SdkV2 as
// a OneDriveOptions_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *ConnectorOptions_SdkV2) GetOnedriveOptions(ctx context.Context) (OneDriveOptions_SdkV2, bool) {
	var e OneDriveOptions_SdkV2
	if m.OnedriveOptions.IsNull() || m.OnedriveOptions.IsUnknown() {
		return e, false
	}
	var v []OneDriveOptions_SdkV2
	d := m.OnedriveOptions.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetOnedriveOptions sets the value of the OnedriveOptions field in ConnectorOptions_SdkV2.
func (m *ConnectorOptions_SdkV2) SetOnedriveOptions(ctx context.Context, v OneDriveOptions_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["onedrive_options"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.OnedriveOptions = types.ListValueMust(t, vs)
}

// GetOutlookOptions returns the value of the OutlookOptions field in ConnectorOptions_SdkV2 as
// a OutlookOptions_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *ConnectorOptions_SdkV2) GetOutlookOptions(ctx context.Context) (OutlookOptions_SdkV2, bool) {
	var e OutlookOptions_SdkV2
	if m.OutlookOptions.IsNull() || m.OutlookOptions.IsUnknown() {
		return e, false
	}
	var v []OutlookOptions_SdkV2
	d := m.OutlookOptions.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetOutlookOptions sets the value of the OutlookOptions field in ConnectorOptions_SdkV2.
func (m *ConnectorOptions_SdkV2) SetOutlookOptions(ctx context.Context, v OutlookOptions_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["outlook_options"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.OutlookOptions = types.ListValueMust(t, vs)
}

// GetRabbitmqOptions returns the value of the RabbitmqOptions field in ConnectorOptions_SdkV2 as
// a RabbitmqOptions_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *ConnectorOptions_SdkV2) GetRabbitmqOptions(ctx context.Context) (RabbitmqOptions_SdkV2, bool) {
	var e RabbitmqOptions_SdkV2
	if m.RabbitmqOptions.IsNull() || m.RabbitmqOptions.IsUnknown() {
		return e, false
	}
	var v []RabbitmqOptions_SdkV2
	d := m.RabbitmqOptions.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetRabbitmqOptions sets the value of the RabbitmqOptions field in ConnectorOptions_SdkV2.
func (m *ConnectorOptions_SdkV2) SetRabbitmqOptions(ctx context.Context, v RabbitmqOptions_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["rabbitmq_options"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.RabbitmqOptions = types.ListValueMust(t, vs)
}

// GetRedditAdsOptions returns the value of the RedditAdsOptions field in ConnectorOptions_SdkV2 as
// a RedditAdsOptions_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *ConnectorOptions_SdkV2) GetRedditAdsOptions(ctx context.Context) (RedditAdsOptions_SdkV2, bool) {
	var e RedditAdsOptions_SdkV2
	if m.RedditAdsOptions.IsNull() || m.RedditAdsOptions.IsUnknown() {
		return e, false
	}
	var v []RedditAdsOptions_SdkV2
	d := m.RedditAdsOptions.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetRedditAdsOptions sets the value of the RedditAdsOptions field in ConnectorOptions_SdkV2.
func (m *ConnectorOptions_SdkV2) SetRedditAdsOptions(ctx context.Context, v RedditAdsOptions_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["reddit_ads_options"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.RedditAdsOptions = types.ListValueMust(t, vs)
}

// GetSharepointOptions returns the value of the SharepointOptions field in ConnectorOptions_SdkV2 as
// a SharepointOptions_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *ConnectorOptions_SdkV2) GetSharepointOptions(ctx context.Context) (SharepointOptions_SdkV2, bool) {
	var e SharepointOptions_SdkV2
	if m.SharepointOptions.IsNull() || m.SharepointOptions.IsUnknown() {
		return e, false
	}
	var v []SharepointOptions_SdkV2
	d := m.SharepointOptions.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetSharepointOptions sets the value of the SharepointOptions field in ConnectorOptions_SdkV2.
func (m *ConnectorOptions_SdkV2) SetSharepointOptions(ctx context.Context, v SharepointOptions_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["sharepoint_options"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.SharepointOptions = types.ListValueMust(t, vs)
}

// GetSmartsheetOptions returns the value of the SmartsheetOptions field in ConnectorOptions_SdkV2 as
// a SmartsheetOptions_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *ConnectorOptions_SdkV2) GetSmartsheetOptions(ctx context.Context) (SmartsheetOptions_SdkV2, bool) {
	var e SmartsheetOptions_SdkV2
	if m.SmartsheetOptions.IsNull() || m.SmartsheetOptions.IsUnknown() {
		return e, false
	}
	var v []SmartsheetOptions_SdkV2
	d := m.SmartsheetOptions.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetSmartsheetOptions sets the value of the SmartsheetOptions field in ConnectorOptions_SdkV2.
func (m *ConnectorOptions_SdkV2) SetSmartsheetOptions(ctx context.Context, v SmartsheetOptions_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["smartsheet_options"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.SmartsheetOptions = types.ListValueMust(t, vs)
}

// GetTiktokAdsOptions returns the value of the TiktokAdsOptions field in ConnectorOptions_SdkV2 as
// a TikTokAdsOptions_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *ConnectorOptions_SdkV2) GetTiktokAdsOptions(ctx context.Context) (TikTokAdsOptions_SdkV2, bool) {
	var e TikTokAdsOptions_SdkV2
	if m.TiktokAdsOptions.IsNull() || m.TiktokAdsOptions.IsUnknown() {
		return e, false
	}
	var v []TikTokAdsOptions_SdkV2
	d := m.TiktokAdsOptions.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetTiktokAdsOptions sets the value of the TiktokAdsOptions field in ConnectorOptions_SdkV2.
func (m *ConnectorOptions_SdkV2) SetTiktokAdsOptions(ctx context.Context, v TikTokAdsOptions_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["tiktok_ads_options"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.TiktokAdsOptions = types.ListValueMust(t, vs)
}

// GetZendeskSupportOptions returns the value of the ZendeskSupportOptions field in ConnectorOptions_SdkV2 as
// a ZendeskSupportOptions_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *ConnectorOptions_SdkV2) GetZendeskSupportOptions(ctx context.Context) (ZendeskSupportOptions_SdkV2, bool) {
	var e ZendeskSupportOptions_SdkV2
	if m.ZendeskSupportOptions.IsNull() || m.ZendeskSupportOptions.IsUnknown() {
		return e, false
	}
	var v []ZendeskSupportOptions_SdkV2
	d := m.ZendeskSupportOptions.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetZendeskSupportOptions sets the value of the ZendeskSupportOptions field in ConnectorOptions_SdkV2.
func (m *ConnectorOptions_SdkV2) SetZendeskSupportOptions(ctx context.Context, v ZendeskSupportOptions_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["zendesk_support_options"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.ZendeskSupportOptions = types.ListValueMust(t, vs)
}

type CreatePipeline_SdkV2 struct {
	// If false, deployment will fail if name conflicts with that of another
	// pipeline.
	//
	// Ignored when `parent_path` is set. A pipeline in a workspace folder must
	// have a name that is unique within that folder, and creation fails if the
	// folder already contains an object with the same name.
	AllowDuplicateNames types.Bool `tfsdk:"allow_duplicate_names"`
	// ID (UUID) of the serverless budget policy applied to this pipeline. Only
	// supported for serverless pipelines.
	BudgetPolicyId types.String `tfsdk:"budget_policy_id"`
	// A catalog in Unity Catalog to publish data from this pipeline to. Tables
	// are published to the schema set in `schema` (or the legacy `target`)
	// inside this catalog, for example `catalog`.`schema`.`table`; source code
	// can also use fully qualified names to write to other schemas and
	// catalogs. If `catalog` is not specified, the pipeline uses the legacy
	// Hive metastore.
	Catalog types.String `tfsdk:"catalog"`
	// Release channel that selects the pipeline runtime version: `CURRENT` (the
	// default) or `PREVIEW`, which runs on the upcoming runtime release.
	Channel types.String `tfsdk:"channel"`
	// Cluster settings for this pipeline deployment. Applies to classic
	// (non-serverless) pipelines. Omit this field when `serverless` is `true`.
	Clusters types.List `tfsdk:"clusters"`
	// String-String configuration for this pipeline execution.
	Configuration types.Map `tfsdk:"configuration"`
	// Whether the pipeline is continuous or triggered. This replaces `trigger`.
	//
	// Deprecated: wrap the pipeline in a continuous job instead, which also
	// lets you take advantage of job-level settings such as performance mode.
	// When the pipeline is started by a continuous job, the job's setting takes
	// precedence and this field is ignored.
	Continuous types.Bool `tfsdk:"continuous"`
	// Deployment type of this pipeline.
	Deployment types.List `tfsdk:"deployment"`
	// Whether the pipeline is in Development mode. Defaults to false.
	//
	// Deprecated: set development mode for each update instead.
	Development types.Bool `tfsdk:"development"`
	// If true, no pipeline is created. The response contains the settings that
	// would be applied, with server defaults filled in, instead of a pipeline
	// ID.
	DryRun types.Bool `tfsdk:"dry_run"`
	// Pipeline product edition: `CORE`, `PRO`, or `ADVANCED`. Serverless
	// pipelines require `ADVANCED`.
	Edition types.String `tfsdk:"edition"`
	// Environment specification for this pipeline used to install dependencies.
	Environment types.List `tfsdk:"environment"`
	// Event log configuration for this pipeline
	EventLog types.List `tfsdk:"event_log"`
	// Filters on which Pipeline packages to include in the deployed graph.
	Filters types.List `tfsdk:"filters"`
	// The definition of a gateway pipeline to support change data capture.
	GatewayDefinition types.List `tfsdk:"gateway_definition"`
	// Unique identifier for this pipeline.
	Id types.String `tfsdk:"id"`
	// The configuration for a managed ingestion pipeline. These settings cannot
	// be used with the 'libraries', 'schema', 'target', or 'catalog' settings.
	IngestionDefinition types.List `tfsdk:"ingestion_definition"`
	// Libraries or code needed by this deployment.
	Libraries types.List `tfsdk:"libraries"`
	// Friendly identifier for this pipeline.
	Name types.String `tfsdk:"name"`
	// List of notification settings for this pipeline.
	Notifications types.List `tfsdk:"notifications"`
	// Key/value map of default parameters to use for pipeline execution.
	// Maximum total size: 10k characters (JSON format)
	Parameters types.Map `tfsdk:"parameters"`
	// Path of the pipeline parent folder in workspace file tree.
	//
	// If absent, the pipeline doesn't have a parent folder.
	//
	// Example: /Workspace/Projects/my_project
	ParentPath types.String `tfsdk:"parent_path"`
	// Whether Photon is enabled for this pipeline.
	Photon types.Bool `tfsdk:"photon"`
	// Restart window of this pipeline.
	RestartWindow types.List `tfsdk:"restart_window"`
	// Root path for this pipeline. This is used as the root directory when
	// editing the pipeline in the Databricks user interface and it is added to
	// sys.path when executing Python sources during pipeline execution.
	RootPath types.String `tfsdk:"root_path"`
	// The user or service principal that the pipeline runs as. If not
	// specified, the pipeline runs as the user who created the pipeline.
	RunAs types.List `tfsdk:"run_as"`
	// The default schema (database) where tables are read from or published to.
	Schema types.String `tfsdk:"schema"`
	// Whether serverless compute is enabled for this pipeline. Serverless is
	// the recommended compute for new pipelines; set this to `true` to run the
	// pipeline on serverless. For notebook/file pipelines, omitting this field
	// uses classic compute configured through the `clusters` field. When
	// `true`, omit `clusters`; Photon is always enabled.
	Serverless types.Bool `tfsdk:"serverless"`
	// Serverless compute ID specified by the user for serverless pipelines. Use
	// compute_policy_id instead. Only one of these fields may be set.
	ServerlessComputeId types.String `tfsdk:"serverless_compute_id"`
	// DBFS root directory for storing checkpoints and tables.
	Storage types.String `tfsdk:"storage"`
	// A map of tags associated with the pipeline. These are forwarded to the
	// cluster as cluster tags, and are therefore subject to the same
	// limitations. A maximum of 25 tags can be added to the pipeline.
	Tags types.Map `tfsdk:"tags"`
	// Target schema (database) to add tables in this pipeline to. Exactly one
	// of `schema` or `target` must be specified. To publish to Unity Catalog,
	// also specify `catalog`. This legacy field is deprecated for pipeline
	// creation in favor of the `schema` field.
	Target types.String `tfsdk:"target"`
	// Test configuration for this pipeline. Used only by test-only updates.
	Testing types.List `tfsdk:"testing"`
	// Which pipeline trigger to use. Deprecated: Use `continuous` instead.
	Trigger types.List `tfsdk:"trigger"`
	// Usage policy of this pipeline.
	UsagePolicyId types.String `tfsdk:"usage_policy_id"`
}

func (to *CreatePipeline_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from CreatePipeline_SdkV2) {
	if !from.Clusters.IsNull() && !from.Clusters.IsUnknown() && to.Clusters.IsNull() && len(from.Clusters.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Clusters, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Clusters = from.Clusters
	}
	if !from.Clusters.IsNull() && !from.Clusters.IsUnknown() {
		if toClusters, ok := to.GetClusters(ctx); ok {
			if fromClusters, ok := from.GetClusters(ctx); ok {
				// Recursively sync the fields of each Clusters element by position.
				for i := range toClusters {
					if i < len(fromClusters) {
						toClusters[i].SyncFieldsDuringCreateOrUpdate(ctx, fromClusters[i])
					}
				}
				to.SetClusters(ctx, toClusters)
			}
		}
	}
	if !from.Configuration.IsNull() && !from.Configuration.IsUnknown() && to.Configuration.IsNull() && len(from.Configuration.Elements()) == 0 {
		// The default representation of an empty map for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty map for Configuration, and the deserialized field value is Null,
		// set the resulting resource state to the empty map to match the planned value.
		to.Configuration = from.Configuration
	}
	if !from.Deployment.IsNull() && !from.Deployment.IsUnknown() {
		if toDeployment, ok := to.GetDeployment(ctx); ok {
			if fromDeployment, ok := from.GetDeployment(ctx); ok {
				// Recursively sync the fields of Deployment
				toDeployment.SyncFieldsDuringCreateOrUpdate(ctx, fromDeployment)
				to.SetDeployment(ctx, toDeployment)
			}
		}
	}
	if !from.Environment.IsNull() && !from.Environment.IsUnknown() {
		if toEnvironment, ok := to.GetEnvironment(ctx); ok {
			if fromEnvironment, ok := from.GetEnvironment(ctx); ok {
				// Recursively sync the fields of Environment
				toEnvironment.SyncFieldsDuringCreateOrUpdate(ctx, fromEnvironment)
				to.SetEnvironment(ctx, toEnvironment)
			}
		}
	}
	if !from.EventLog.IsNull() && !from.EventLog.IsUnknown() {
		if toEventLog, ok := to.GetEventLog(ctx); ok {
			if fromEventLog, ok := from.GetEventLog(ctx); ok {
				// Recursively sync the fields of EventLog
				toEventLog.SyncFieldsDuringCreateOrUpdate(ctx, fromEventLog)
				to.SetEventLog(ctx, toEventLog)
			}
		}
	}
	if !from.Filters.IsNull() && !from.Filters.IsUnknown() {
		if toFilters, ok := to.GetFilters(ctx); ok {
			if fromFilters, ok := from.GetFilters(ctx); ok {
				// Recursively sync the fields of Filters
				toFilters.SyncFieldsDuringCreateOrUpdate(ctx, fromFilters)
				to.SetFilters(ctx, toFilters)
			}
		}
	}
	if !from.GatewayDefinition.IsNull() && !from.GatewayDefinition.IsUnknown() {
		if toGatewayDefinition, ok := to.GetGatewayDefinition(ctx); ok {
			if fromGatewayDefinition, ok := from.GetGatewayDefinition(ctx); ok {
				// Recursively sync the fields of GatewayDefinition
				toGatewayDefinition.SyncFieldsDuringCreateOrUpdate(ctx, fromGatewayDefinition)
				to.SetGatewayDefinition(ctx, toGatewayDefinition)
			}
		}
	}
	if !from.IngestionDefinition.IsNull() && !from.IngestionDefinition.IsUnknown() {
		if toIngestionDefinition, ok := to.GetIngestionDefinition(ctx); ok {
			if fromIngestionDefinition, ok := from.GetIngestionDefinition(ctx); ok {
				// Recursively sync the fields of IngestionDefinition
				toIngestionDefinition.SyncFieldsDuringCreateOrUpdate(ctx, fromIngestionDefinition)
				to.SetIngestionDefinition(ctx, toIngestionDefinition)
			}
		}
	}
	if !from.Libraries.IsNull() && !from.Libraries.IsUnknown() && to.Libraries.IsNull() && len(from.Libraries.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Libraries, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Libraries = from.Libraries
	}
	if !from.Libraries.IsNull() && !from.Libraries.IsUnknown() {
		if toLibraries, ok := to.GetLibraries(ctx); ok {
			if fromLibraries, ok := from.GetLibraries(ctx); ok {
				// Recursively sync the fields of each Libraries element by position.
				for i := range toLibraries {
					if i < len(fromLibraries) {
						toLibraries[i].SyncFieldsDuringCreateOrUpdate(ctx, fromLibraries[i])
					}
				}
				to.SetLibraries(ctx, toLibraries)
			}
		}
	}
	if !from.Notifications.IsNull() && !from.Notifications.IsUnknown() && to.Notifications.IsNull() && len(from.Notifications.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Notifications, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Notifications = from.Notifications
	}
	if !from.Notifications.IsNull() && !from.Notifications.IsUnknown() {
		if toNotifications, ok := to.GetNotifications(ctx); ok {
			if fromNotifications, ok := from.GetNotifications(ctx); ok {
				// Recursively sync the fields of each Notifications element by position.
				for i := range toNotifications {
					if i < len(fromNotifications) {
						toNotifications[i].SyncFieldsDuringCreateOrUpdate(ctx, fromNotifications[i])
					}
				}
				to.SetNotifications(ctx, toNotifications)
			}
		}
	}
	if !from.Parameters.IsNull() && !from.Parameters.IsUnknown() && to.Parameters.IsNull() && len(from.Parameters.Elements()) == 0 {
		// The default representation of an empty map for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty map for Parameters, and the deserialized field value is Null,
		// set the resulting resource state to the empty map to match the planned value.
		to.Parameters = from.Parameters
	}
	if !from.RestartWindow.IsNull() && !from.RestartWindow.IsUnknown() {
		if toRestartWindow, ok := to.GetRestartWindow(ctx); ok {
			if fromRestartWindow, ok := from.GetRestartWindow(ctx); ok {
				// Recursively sync the fields of RestartWindow
				toRestartWindow.SyncFieldsDuringCreateOrUpdate(ctx, fromRestartWindow)
				to.SetRestartWindow(ctx, toRestartWindow)
			}
		}
	}
	if !from.RunAs.IsNull() && !from.RunAs.IsUnknown() {
		if toRunAs, ok := to.GetRunAs(ctx); ok {
			if fromRunAs, ok := from.GetRunAs(ctx); ok {
				// Recursively sync the fields of RunAs
				toRunAs.SyncFieldsDuringCreateOrUpdate(ctx, fromRunAs)
				to.SetRunAs(ctx, toRunAs)
			}
		}
	}
	if !from.Tags.IsNull() && !from.Tags.IsUnknown() && to.Tags.IsNull() && len(from.Tags.Elements()) == 0 {
		// The default representation of an empty map for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty map for Tags, and the deserialized field value is Null,
		// set the resulting resource state to the empty map to match the planned value.
		to.Tags = from.Tags
	}
	if !from.Testing.IsNull() && !from.Testing.IsUnknown() {
		if toTesting, ok := to.GetTesting(ctx); ok {
			if fromTesting, ok := from.GetTesting(ctx); ok {
				// Recursively sync the fields of Testing
				toTesting.SyncFieldsDuringCreateOrUpdate(ctx, fromTesting)
				to.SetTesting(ctx, toTesting)
			}
		}
	}
	if !from.Trigger.IsNull() && !from.Trigger.IsUnknown() {
		if toTrigger, ok := to.GetTrigger(ctx); ok {
			if fromTrigger, ok := from.GetTrigger(ctx); ok {
				// Recursively sync the fields of Trigger
				toTrigger.SyncFieldsDuringCreateOrUpdate(ctx, fromTrigger)
				to.SetTrigger(ctx, toTrigger)
			}
		}
	}
}

func (to *CreatePipeline_SdkV2) SyncFieldsDuringRead(ctx context.Context, from CreatePipeline_SdkV2) {
	if !from.Clusters.IsNull() && !from.Clusters.IsUnknown() && to.Clusters.IsNull() && len(from.Clusters.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Clusters, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Clusters = from.Clusters
	}
	if !from.Clusters.IsNull() && !from.Clusters.IsUnknown() {
		if toClusters, ok := to.GetClusters(ctx); ok {
			if fromClusters, ok := from.GetClusters(ctx); ok {
				for i := range toClusters {
					if i < len(fromClusters) {
						toClusters[i].SyncFieldsDuringRead(ctx, fromClusters[i])
					}
				}
				to.SetClusters(ctx, toClusters)
			}
		}
	}
	if !from.Configuration.IsNull() && !from.Configuration.IsUnknown() && to.Configuration.IsNull() && len(from.Configuration.Elements()) == 0 {
		// The default representation of an empty map for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty map for Configuration, and the deserialized field value is Null,
		// set the resulting resource state to the empty map to match the planned value.
		to.Configuration = from.Configuration
	}
	if !from.Deployment.IsNull() && !from.Deployment.IsUnknown() {
		if toDeployment, ok := to.GetDeployment(ctx); ok {
			if fromDeployment, ok := from.GetDeployment(ctx); ok {
				toDeployment.SyncFieldsDuringRead(ctx, fromDeployment)
				to.SetDeployment(ctx, toDeployment)
			}
		}
	}
	if !from.Environment.IsNull() && !from.Environment.IsUnknown() {
		if toEnvironment, ok := to.GetEnvironment(ctx); ok {
			if fromEnvironment, ok := from.GetEnvironment(ctx); ok {
				toEnvironment.SyncFieldsDuringRead(ctx, fromEnvironment)
				to.SetEnvironment(ctx, toEnvironment)
			}
		}
	}
	if !from.EventLog.IsNull() && !from.EventLog.IsUnknown() {
		if toEventLog, ok := to.GetEventLog(ctx); ok {
			if fromEventLog, ok := from.GetEventLog(ctx); ok {
				toEventLog.SyncFieldsDuringRead(ctx, fromEventLog)
				to.SetEventLog(ctx, toEventLog)
			}
		}
	}
	if !from.Filters.IsNull() && !from.Filters.IsUnknown() {
		if toFilters, ok := to.GetFilters(ctx); ok {
			if fromFilters, ok := from.GetFilters(ctx); ok {
				toFilters.SyncFieldsDuringRead(ctx, fromFilters)
				to.SetFilters(ctx, toFilters)
			}
		}
	}
	if !from.GatewayDefinition.IsNull() && !from.GatewayDefinition.IsUnknown() {
		if toGatewayDefinition, ok := to.GetGatewayDefinition(ctx); ok {
			if fromGatewayDefinition, ok := from.GetGatewayDefinition(ctx); ok {
				toGatewayDefinition.SyncFieldsDuringRead(ctx, fromGatewayDefinition)
				to.SetGatewayDefinition(ctx, toGatewayDefinition)
			}
		}
	}
	if !from.IngestionDefinition.IsNull() && !from.IngestionDefinition.IsUnknown() {
		if toIngestionDefinition, ok := to.GetIngestionDefinition(ctx); ok {
			if fromIngestionDefinition, ok := from.GetIngestionDefinition(ctx); ok {
				toIngestionDefinition.SyncFieldsDuringRead(ctx, fromIngestionDefinition)
				to.SetIngestionDefinition(ctx, toIngestionDefinition)
			}
		}
	}
	if !from.Libraries.IsNull() && !from.Libraries.IsUnknown() && to.Libraries.IsNull() && len(from.Libraries.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Libraries, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Libraries = from.Libraries
	}
	if !from.Libraries.IsNull() && !from.Libraries.IsUnknown() {
		if toLibraries, ok := to.GetLibraries(ctx); ok {
			if fromLibraries, ok := from.GetLibraries(ctx); ok {
				for i := range toLibraries {
					if i < len(fromLibraries) {
						toLibraries[i].SyncFieldsDuringRead(ctx, fromLibraries[i])
					}
				}
				to.SetLibraries(ctx, toLibraries)
			}
		}
	}
	if !from.Notifications.IsNull() && !from.Notifications.IsUnknown() && to.Notifications.IsNull() && len(from.Notifications.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Notifications, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Notifications = from.Notifications
	}
	if !from.Notifications.IsNull() && !from.Notifications.IsUnknown() {
		if toNotifications, ok := to.GetNotifications(ctx); ok {
			if fromNotifications, ok := from.GetNotifications(ctx); ok {
				for i := range toNotifications {
					if i < len(fromNotifications) {
						toNotifications[i].SyncFieldsDuringRead(ctx, fromNotifications[i])
					}
				}
				to.SetNotifications(ctx, toNotifications)
			}
		}
	}
	if !from.Parameters.IsNull() && !from.Parameters.IsUnknown() && to.Parameters.IsNull() && len(from.Parameters.Elements()) == 0 {
		// The default representation of an empty map for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty map for Parameters, and the deserialized field value is Null,
		// set the resulting resource state to the empty map to match the planned value.
		to.Parameters = from.Parameters
	}
	if !from.RestartWindow.IsNull() && !from.RestartWindow.IsUnknown() {
		if toRestartWindow, ok := to.GetRestartWindow(ctx); ok {
			if fromRestartWindow, ok := from.GetRestartWindow(ctx); ok {
				toRestartWindow.SyncFieldsDuringRead(ctx, fromRestartWindow)
				to.SetRestartWindow(ctx, toRestartWindow)
			}
		}
	}
	if !from.RunAs.IsNull() && !from.RunAs.IsUnknown() {
		if toRunAs, ok := to.GetRunAs(ctx); ok {
			if fromRunAs, ok := from.GetRunAs(ctx); ok {
				toRunAs.SyncFieldsDuringRead(ctx, fromRunAs)
				to.SetRunAs(ctx, toRunAs)
			}
		}
	}
	if !from.Tags.IsNull() && !from.Tags.IsUnknown() && to.Tags.IsNull() && len(from.Tags.Elements()) == 0 {
		// The default representation of an empty map for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty map for Tags, and the deserialized field value is Null,
		// set the resulting resource state to the empty map to match the planned value.
		to.Tags = from.Tags
	}
	if !from.Testing.IsNull() && !from.Testing.IsUnknown() {
		if toTesting, ok := to.GetTesting(ctx); ok {
			if fromTesting, ok := from.GetTesting(ctx); ok {
				toTesting.SyncFieldsDuringRead(ctx, fromTesting)
				to.SetTesting(ctx, toTesting)
			}
		}
	}
	if !from.Trigger.IsNull() && !from.Trigger.IsUnknown() {
		if toTrigger, ok := to.GetTrigger(ctx); ok {
			if fromTrigger, ok := from.GetTrigger(ctx); ok {
				toTrigger.SyncFieldsDuringRead(ctx, fromTrigger)
				to.SetTrigger(ctx, toTrigger)
			}
		}
	}
}

func (m CreatePipeline_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["allow_duplicate_names"] = attrs["allow_duplicate_names"].SetOptional()
	attrs["budget_policy_id"] = attrs["budget_policy_id"].SetOptional()
	attrs["catalog"] = attrs["catalog"].SetOptional()
	attrs["channel"] = attrs["channel"].SetOptional()
	attrs["clusters"] = attrs["clusters"].SetOptional()
	attrs["configuration"] = attrs["configuration"].SetOptional()
	attrs["continuous"] = attrs["continuous"].SetOptional()
	attrs["deployment"] = attrs["deployment"].SetOptional()
	attrs["deployment"] = attrs["deployment"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["development"] = attrs["development"].SetOptional()
	attrs["dry_run"] = attrs["dry_run"].SetOptional()
	attrs["edition"] = attrs["edition"].SetOptional()
	attrs["environment"] = attrs["environment"].SetOptional()
	attrs["environment"] = attrs["environment"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["event_log"] = attrs["event_log"].SetOptional()
	attrs["event_log"] = attrs["event_log"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["filters"] = attrs["filters"].SetOptional()
	attrs["filters"] = attrs["filters"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["gateway_definition"] = attrs["gateway_definition"].SetOptional()
	attrs["gateway_definition"] = attrs["gateway_definition"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["id"] = attrs["id"].SetOptional()
	attrs["ingestion_definition"] = attrs["ingestion_definition"].SetOptional()
	attrs["ingestion_definition"] = attrs["ingestion_definition"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["libraries"] = attrs["libraries"].SetOptional()
	attrs["name"] = attrs["name"].SetOptional()
	attrs["notifications"] = attrs["notifications"].SetOptional()
	attrs["parameters"] = attrs["parameters"].SetOptional()
	attrs["parent_path"] = attrs["parent_path"].SetOptional()
	attrs["photon"] = attrs["photon"].SetOptional()
	attrs["restart_window"] = attrs["restart_window"].SetOptional()
	attrs["restart_window"] = attrs["restart_window"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["root_path"] = attrs["root_path"].SetOptional()
	attrs["run_as"] = attrs["run_as"].SetOptional()
	attrs["run_as"] = attrs["run_as"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["schema"] = attrs["schema"].SetOptional()
	attrs["serverless"] = attrs["serverless"].SetOptional()
	attrs["serverless_compute_id"] = attrs["serverless_compute_id"].SetOptional()
	attrs["storage"] = attrs["storage"].SetOptional()
	attrs["tags"] = attrs["tags"].SetOptional()
	attrs["target"] = attrs["target"].SetOptional()
	attrs["testing"] = attrs["testing"].SetOptional()
	attrs["testing"] = attrs["testing"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["trigger"] = attrs["trigger"].SetOptional()
	attrs["trigger"] = attrs["trigger"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["usage_policy_id"] = attrs["usage_policy_id"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in CreatePipeline.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m CreatePipeline_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"clusters":             reflect.TypeFor[PipelineCluster_SdkV2](),
		"configuration":        reflect.TypeFor[types.String](),
		"deployment":           reflect.TypeFor[PipelineDeployment_SdkV2](),
		"environment":          reflect.TypeFor[PipelinesEnvironment_SdkV2](),
		"event_log":            reflect.TypeFor[EventLogSpec_SdkV2](),
		"filters":              reflect.TypeFor[Filters_SdkV2](),
		"gateway_definition":   reflect.TypeFor[IngestionGatewayPipelineDefinition_SdkV2](),
		"ingestion_definition": reflect.TypeFor[IngestionPipelineDefinition_SdkV2](),
		"libraries":            reflect.TypeFor[PipelineLibrary_SdkV2](),
		"notifications":        reflect.TypeFor[Notifications_SdkV2](),
		"parameters":           reflect.TypeFor[types.String](),
		"restart_window":       reflect.TypeFor[RestartWindow_SdkV2](),
		"run_as":               reflect.TypeFor[RunAs_SdkV2](),
		"tags":                 reflect.TypeFor[types.String](),
		"testing":              reflect.TypeFor[PipelineTesting_SdkV2](),
		"trigger":              reflect.TypeFor[PipelineTrigger_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, CreatePipeline_SdkV2
// only implements ToObjectValue() and Type().
func (m CreatePipeline_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"allow_duplicate_names": m.AllowDuplicateNames,
			"budget_policy_id":      m.BudgetPolicyId,
			"catalog":               m.Catalog,
			"channel":               m.Channel,
			"clusters":              m.Clusters,
			"configuration":         m.Configuration,
			"continuous":            m.Continuous,
			"deployment":            m.Deployment,
			"development":           m.Development,
			"dry_run":               m.DryRun,
			"edition":               m.Edition,
			"environment":           m.Environment,
			"event_log":             m.EventLog,
			"filters":               m.Filters,
			"gateway_definition":    m.GatewayDefinition,
			"id":                    m.Id,
			"ingestion_definition":  m.IngestionDefinition,
			"libraries":             m.Libraries,
			"name":                  m.Name,
			"notifications":         m.Notifications,
			"parameters":            m.Parameters,
			"parent_path":           m.ParentPath,
			"photon":                m.Photon,
			"restart_window":        m.RestartWindow,
			"root_path":             m.RootPath,
			"run_as":                m.RunAs,
			"schema":                m.Schema,
			"serverless":            m.Serverless,
			"serverless_compute_id": m.ServerlessComputeId,
			"storage":               m.Storage,
			"tags":                  m.Tags,
			"target":                m.Target,
			"testing":               m.Testing,
			"trigger":               m.Trigger,
			"usage_policy_id":       m.UsagePolicyId,
		})
}

// Type implements basetypes.ObjectValuable.
func (m CreatePipeline_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"allow_duplicate_names": types.BoolType,
			"budget_policy_id":      types.StringType,
			"catalog":               types.StringType,
			"channel":               types.StringType,
			"clusters": basetypes.ListType{
				ElemType: PipelineCluster_SdkV2{}.Type(ctx),
			},
			"configuration": basetypes.MapType{
				ElemType: types.StringType,
			},
			"continuous": types.BoolType,
			"deployment": basetypes.ListType{
				ElemType: PipelineDeployment_SdkV2{}.Type(ctx),
			},
			"development": types.BoolType,
			"dry_run":     types.BoolType,
			"edition":     types.StringType,
			"environment": basetypes.ListType{
				ElemType: PipelinesEnvironment_SdkV2{}.Type(ctx),
			},
			"event_log": basetypes.ListType{
				ElemType: EventLogSpec_SdkV2{}.Type(ctx),
			},
			"filters": basetypes.ListType{
				ElemType: Filters_SdkV2{}.Type(ctx),
			},
			"gateway_definition": basetypes.ListType{
				ElemType: IngestionGatewayPipelineDefinition_SdkV2{}.Type(ctx),
			},
			"id": types.StringType,
			"ingestion_definition": basetypes.ListType{
				ElemType: IngestionPipelineDefinition_SdkV2{}.Type(ctx),
			},
			"libraries": basetypes.ListType{
				ElemType: PipelineLibrary_SdkV2{}.Type(ctx),
			},
			"name": types.StringType,
			"notifications": basetypes.ListType{
				ElemType: Notifications_SdkV2{}.Type(ctx),
			},
			"parameters": basetypes.MapType{
				ElemType: types.StringType,
			},
			"parent_path": types.StringType,
			"photon":      types.BoolType,
			"restart_window": basetypes.ListType{
				ElemType: RestartWindow_SdkV2{}.Type(ctx),
			},
			"root_path": types.StringType,
			"run_as": basetypes.ListType{
				ElemType: RunAs_SdkV2{}.Type(ctx),
			},
			"schema":                types.StringType,
			"serverless":            types.BoolType,
			"serverless_compute_id": types.StringType,
			"storage":               types.StringType,
			"tags": basetypes.MapType{
				ElemType: types.StringType,
			},
			"target": types.StringType,
			"testing": basetypes.ListType{
				ElemType: PipelineTesting_SdkV2{}.Type(ctx),
			},
			"trigger": basetypes.ListType{
				ElemType: PipelineTrigger_SdkV2{}.Type(ctx),
			},
			"usage_policy_id": types.StringType,
		},
	}
}

// GetClusters returns the value of the Clusters field in CreatePipeline_SdkV2 as
// a slice of PipelineCluster_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *CreatePipeline_SdkV2) GetClusters(ctx context.Context) ([]PipelineCluster_SdkV2, bool) {
	if m.Clusters.IsNull() || m.Clusters.IsUnknown() {
		return nil, false
	}
	var v []PipelineCluster_SdkV2
	d := m.Clusters.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetClusters sets the value of the Clusters field in CreatePipeline_SdkV2.
func (m *CreatePipeline_SdkV2) SetClusters(ctx context.Context, v []PipelineCluster_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["clusters"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Clusters = types.ListValueMust(t, vs)
}

// GetConfiguration returns the value of the Configuration field in CreatePipeline_SdkV2 as
// a map of string to types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *CreatePipeline_SdkV2) GetConfiguration(ctx context.Context) (map[string]types.String, bool) {
	if m.Configuration.IsNull() || m.Configuration.IsUnknown() {
		return nil, false
	}
	var v map[string]types.String
	d := m.Configuration.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetConfiguration sets the value of the Configuration field in CreatePipeline_SdkV2.
func (m *CreatePipeline_SdkV2) SetConfiguration(ctx context.Context, v map[string]types.String) {
	vs := make(map[string]attr.Value, len(v))
	for k, e := range v {
		vs[k] = e
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["configuration"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Configuration = types.MapValueMust(t, vs)
}

// GetDeployment returns the value of the Deployment field in CreatePipeline_SdkV2 as
// a PipelineDeployment_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *CreatePipeline_SdkV2) GetDeployment(ctx context.Context) (PipelineDeployment_SdkV2, bool) {
	var e PipelineDeployment_SdkV2
	if m.Deployment.IsNull() || m.Deployment.IsUnknown() {
		return e, false
	}
	var v []PipelineDeployment_SdkV2
	d := m.Deployment.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetDeployment sets the value of the Deployment field in CreatePipeline_SdkV2.
func (m *CreatePipeline_SdkV2) SetDeployment(ctx context.Context, v PipelineDeployment_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["deployment"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Deployment = types.ListValueMust(t, vs)
}

// GetEnvironment returns the value of the Environment field in CreatePipeline_SdkV2 as
// a PipelinesEnvironment_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *CreatePipeline_SdkV2) GetEnvironment(ctx context.Context) (PipelinesEnvironment_SdkV2, bool) {
	var e PipelinesEnvironment_SdkV2
	if m.Environment.IsNull() || m.Environment.IsUnknown() {
		return e, false
	}
	var v []PipelinesEnvironment_SdkV2
	d := m.Environment.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetEnvironment sets the value of the Environment field in CreatePipeline_SdkV2.
func (m *CreatePipeline_SdkV2) SetEnvironment(ctx context.Context, v PipelinesEnvironment_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["environment"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Environment = types.ListValueMust(t, vs)
}

// GetEventLog returns the value of the EventLog field in CreatePipeline_SdkV2 as
// a EventLogSpec_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *CreatePipeline_SdkV2) GetEventLog(ctx context.Context) (EventLogSpec_SdkV2, bool) {
	var e EventLogSpec_SdkV2
	if m.EventLog.IsNull() || m.EventLog.IsUnknown() {
		return e, false
	}
	var v []EventLogSpec_SdkV2
	d := m.EventLog.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetEventLog sets the value of the EventLog field in CreatePipeline_SdkV2.
func (m *CreatePipeline_SdkV2) SetEventLog(ctx context.Context, v EventLogSpec_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["event_log"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.EventLog = types.ListValueMust(t, vs)
}

// GetFilters returns the value of the Filters field in CreatePipeline_SdkV2 as
// a Filters_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *CreatePipeline_SdkV2) GetFilters(ctx context.Context) (Filters_SdkV2, bool) {
	var e Filters_SdkV2
	if m.Filters.IsNull() || m.Filters.IsUnknown() {
		return e, false
	}
	var v []Filters_SdkV2
	d := m.Filters.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetFilters sets the value of the Filters field in CreatePipeline_SdkV2.
func (m *CreatePipeline_SdkV2) SetFilters(ctx context.Context, v Filters_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["filters"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Filters = types.ListValueMust(t, vs)
}

// GetGatewayDefinition returns the value of the GatewayDefinition field in CreatePipeline_SdkV2 as
// a IngestionGatewayPipelineDefinition_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *CreatePipeline_SdkV2) GetGatewayDefinition(ctx context.Context) (IngestionGatewayPipelineDefinition_SdkV2, bool) {
	var e IngestionGatewayPipelineDefinition_SdkV2
	if m.GatewayDefinition.IsNull() || m.GatewayDefinition.IsUnknown() {
		return e, false
	}
	var v []IngestionGatewayPipelineDefinition_SdkV2
	d := m.GatewayDefinition.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetGatewayDefinition sets the value of the GatewayDefinition field in CreatePipeline_SdkV2.
func (m *CreatePipeline_SdkV2) SetGatewayDefinition(ctx context.Context, v IngestionGatewayPipelineDefinition_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["gateway_definition"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.GatewayDefinition = types.ListValueMust(t, vs)
}

// GetIngestionDefinition returns the value of the IngestionDefinition field in CreatePipeline_SdkV2 as
// a IngestionPipelineDefinition_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *CreatePipeline_SdkV2) GetIngestionDefinition(ctx context.Context) (IngestionPipelineDefinition_SdkV2, bool) {
	var e IngestionPipelineDefinition_SdkV2
	if m.IngestionDefinition.IsNull() || m.IngestionDefinition.IsUnknown() {
		return e, false
	}
	var v []IngestionPipelineDefinition_SdkV2
	d := m.IngestionDefinition.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetIngestionDefinition sets the value of the IngestionDefinition field in CreatePipeline_SdkV2.
func (m *CreatePipeline_SdkV2) SetIngestionDefinition(ctx context.Context, v IngestionPipelineDefinition_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["ingestion_definition"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.IngestionDefinition = types.ListValueMust(t, vs)
}

// GetLibraries returns the value of the Libraries field in CreatePipeline_SdkV2 as
// a slice of PipelineLibrary_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *CreatePipeline_SdkV2) GetLibraries(ctx context.Context) ([]PipelineLibrary_SdkV2, bool) {
	if m.Libraries.IsNull() || m.Libraries.IsUnknown() {
		return nil, false
	}
	var v []PipelineLibrary_SdkV2
	d := m.Libraries.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetLibraries sets the value of the Libraries field in CreatePipeline_SdkV2.
func (m *CreatePipeline_SdkV2) SetLibraries(ctx context.Context, v []PipelineLibrary_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["libraries"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Libraries = types.ListValueMust(t, vs)
}

// GetNotifications returns the value of the Notifications field in CreatePipeline_SdkV2 as
// a slice of Notifications_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *CreatePipeline_SdkV2) GetNotifications(ctx context.Context) ([]Notifications_SdkV2, bool) {
	if m.Notifications.IsNull() || m.Notifications.IsUnknown() {
		return nil, false
	}
	var v []Notifications_SdkV2
	d := m.Notifications.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetNotifications sets the value of the Notifications field in CreatePipeline_SdkV2.
func (m *CreatePipeline_SdkV2) SetNotifications(ctx context.Context, v []Notifications_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["notifications"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Notifications = types.ListValueMust(t, vs)
}

// GetParameters returns the value of the Parameters field in CreatePipeline_SdkV2 as
// a map of string to types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *CreatePipeline_SdkV2) GetParameters(ctx context.Context) (map[string]types.String, bool) {
	if m.Parameters.IsNull() || m.Parameters.IsUnknown() {
		return nil, false
	}
	var v map[string]types.String
	d := m.Parameters.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetParameters sets the value of the Parameters field in CreatePipeline_SdkV2.
func (m *CreatePipeline_SdkV2) SetParameters(ctx context.Context, v map[string]types.String) {
	vs := make(map[string]attr.Value, len(v))
	for k, e := range v {
		vs[k] = e
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["parameters"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Parameters = types.MapValueMust(t, vs)
}

// GetRestartWindow returns the value of the RestartWindow field in CreatePipeline_SdkV2 as
// a RestartWindow_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *CreatePipeline_SdkV2) GetRestartWindow(ctx context.Context) (RestartWindow_SdkV2, bool) {
	var e RestartWindow_SdkV2
	if m.RestartWindow.IsNull() || m.RestartWindow.IsUnknown() {
		return e, false
	}
	var v []RestartWindow_SdkV2
	d := m.RestartWindow.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetRestartWindow sets the value of the RestartWindow field in CreatePipeline_SdkV2.
func (m *CreatePipeline_SdkV2) SetRestartWindow(ctx context.Context, v RestartWindow_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["restart_window"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.RestartWindow = types.ListValueMust(t, vs)
}

// GetRunAs returns the value of the RunAs field in CreatePipeline_SdkV2 as
// a RunAs_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *CreatePipeline_SdkV2) GetRunAs(ctx context.Context) (RunAs_SdkV2, bool) {
	var e RunAs_SdkV2
	if m.RunAs.IsNull() || m.RunAs.IsUnknown() {
		return e, false
	}
	var v []RunAs_SdkV2
	d := m.RunAs.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetRunAs sets the value of the RunAs field in CreatePipeline_SdkV2.
func (m *CreatePipeline_SdkV2) SetRunAs(ctx context.Context, v RunAs_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["run_as"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.RunAs = types.ListValueMust(t, vs)
}

// GetTags returns the value of the Tags field in CreatePipeline_SdkV2 as
// a map of string to types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *CreatePipeline_SdkV2) GetTags(ctx context.Context) (map[string]types.String, bool) {
	if m.Tags.IsNull() || m.Tags.IsUnknown() {
		return nil, false
	}
	var v map[string]types.String
	d := m.Tags.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetTags sets the value of the Tags field in CreatePipeline_SdkV2.
func (m *CreatePipeline_SdkV2) SetTags(ctx context.Context, v map[string]types.String) {
	vs := make(map[string]attr.Value, len(v))
	for k, e := range v {
		vs[k] = e
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["tags"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Tags = types.MapValueMust(t, vs)
}

// GetTesting returns the value of the Testing field in CreatePipeline_SdkV2 as
// a PipelineTesting_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *CreatePipeline_SdkV2) GetTesting(ctx context.Context) (PipelineTesting_SdkV2, bool) {
	var e PipelineTesting_SdkV2
	if m.Testing.IsNull() || m.Testing.IsUnknown() {
		return e, false
	}
	var v []PipelineTesting_SdkV2
	d := m.Testing.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetTesting sets the value of the Testing field in CreatePipeline_SdkV2.
func (m *CreatePipeline_SdkV2) SetTesting(ctx context.Context, v PipelineTesting_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["testing"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Testing = types.ListValueMust(t, vs)
}

// GetTrigger returns the value of the Trigger field in CreatePipeline_SdkV2 as
// a PipelineTrigger_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *CreatePipeline_SdkV2) GetTrigger(ctx context.Context) (PipelineTrigger_SdkV2, bool) {
	var e PipelineTrigger_SdkV2
	if m.Trigger.IsNull() || m.Trigger.IsUnknown() {
		return e, false
	}
	var v []PipelineTrigger_SdkV2
	d := m.Trigger.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetTrigger sets the value of the Trigger field in CreatePipeline_SdkV2.
func (m *CreatePipeline_SdkV2) SetTrigger(ctx context.Context, v PipelineTrigger_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["trigger"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Trigger = types.ListValueMust(t, vs)
}

type CreatePipelineResponse_SdkV2 struct {
	// Only returned when dry_run is true.
	EffectiveSettings types.List `tfsdk:"effective_settings"`
	// The unique identifier for the newly created pipeline. Only returned when
	// dry_run is false.
	PipelineId types.String `tfsdk:"pipeline_id"`
}

func (to *CreatePipelineResponse_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from CreatePipelineResponse_SdkV2) {
	if !from.EffectiveSettings.IsNull() && !from.EffectiveSettings.IsUnknown() {
		if toEffectiveSettings, ok := to.GetEffectiveSettings(ctx); ok {
			if fromEffectiveSettings, ok := from.GetEffectiveSettings(ctx); ok {
				// Recursively sync the fields of EffectiveSettings
				toEffectiveSettings.SyncFieldsDuringCreateOrUpdate(ctx, fromEffectiveSettings)
				to.SetEffectiveSettings(ctx, toEffectiveSettings)
			}
		}
	}
}

func (to *CreatePipelineResponse_SdkV2) SyncFieldsDuringRead(ctx context.Context, from CreatePipelineResponse_SdkV2) {
	if !from.EffectiveSettings.IsNull() && !from.EffectiveSettings.IsUnknown() {
		if toEffectiveSettings, ok := to.GetEffectiveSettings(ctx); ok {
			if fromEffectiveSettings, ok := from.GetEffectiveSettings(ctx); ok {
				toEffectiveSettings.SyncFieldsDuringRead(ctx, fromEffectiveSettings)
				to.SetEffectiveSettings(ctx, toEffectiveSettings)
			}
		}
	}
}

func (m CreatePipelineResponse_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["effective_settings"] = attrs["effective_settings"].SetOptional()
	attrs["effective_settings"] = attrs["effective_settings"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["pipeline_id"] = attrs["pipeline_id"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in CreatePipelineResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m CreatePipelineResponse_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"effective_settings": reflect.TypeFor[PipelineSpec_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, CreatePipelineResponse_SdkV2
// only implements ToObjectValue() and Type().
func (m CreatePipelineResponse_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"effective_settings": m.EffectiveSettings,
			"pipeline_id":        m.PipelineId,
		})
}

// Type implements basetypes.ObjectValuable.
func (m CreatePipelineResponse_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"effective_settings": basetypes.ListType{
				ElemType: PipelineSpec_SdkV2{}.Type(ctx),
			},
			"pipeline_id": types.StringType,
		},
	}
}

// GetEffectiveSettings returns the value of the EffectiveSettings field in CreatePipelineResponse_SdkV2 as
// a PipelineSpec_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *CreatePipelineResponse_SdkV2) GetEffectiveSettings(ctx context.Context) (PipelineSpec_SdkV2, bool) {
	var e PipelineSpec_SdkV2
	if m.EffectiveSettings.IsNull() || m.EffectiveSettings.IsUnknown() {
		return e, false
	}
	var v []PipelineSpec_SdkV2
	d := m.EffectiveSettings.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetEffectiveSettings sets the value of the EffectiveSettings field in CreatePipelineResponse_SdkV2.
func (m *CreatePipelineResponse_SdkV2) SetEffectiveSettings(ctx context.Context, v PipelineSpec_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["effective_settings"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.EffectiveSettings = types.ListValueMust(t, vs)
}

type CronTrigger_SdkV2 struct {
	QuartzCronSchedule types.String `tfsdk:"quartz_cron_schedule"`

	TimezoneId types.String `tfsdk:"timezone_id"`
}

func (to *CronTrigger_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from CronTrigger_SdkV2) {
}

func (to *CronTrigger_SdkV2) SyncFieldsDuringRead(ctx context.Context, from CronTrigger_SdkV2) {
}

func (m CronTrigger_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["quartz_cron_schedule"] = attrs["quartz_cron_schedule"].SetOptional()
	attrs["timezone_id"] = attrs["timezone_id"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in CronTrigger.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m CronTrigger_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, CronTrigger_SdkV2
// only implements ToObjectValue() and Type().
func (m CronTrigger_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"quartz_cron_schedule": m.QuartzCronSchedule,
			"timezone_id":          m.TimezoneId,
		})
}

// Type implements basetypes.ObjectValuable.
func (m CronTrigger_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"quartz_cron_schedule": types.StringType,
			"timezone_id":          types.StringType,
		},
	}
}

type DataPlaneId_SdkV2 struct {
	// The instance name of the data plane emitting an event.
	Instance types.String `tfsdk:"instance"`
	// A sequence number, unique and increasing within the data plane instance.
	SeqNo types.Int64 `tfsdk:"seq_no"`
}

func (to *DataPlaneId_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from DataPlaneId_SdkV2) {
}

func (to *DataPlaneId_SdkV2) SyncFieldsDuringRead(ctx context.Context, from DataPlaneId_SdkV2) {
}

func (m DataPlaneId_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["instance"] = attrs["instance"].SetOptional()
	attrs["seq_no"] = attrs["seq_no"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in DataPlaneId.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m DataPlaneId_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, DataPlaneId_SdkV2
// only implements ToObjectValue() and Type().
func (m DataPlaneId_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"instance": m.Instance,
			"seq_no":   m.SeqNo,
		})
}

// Type implements basetypes.ObjectValuable.
func (m DataPlaneId_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"instance": types.StringType,
			"seq_no":   types.Int64Type,
		},
	}
}

// Location of staged data storage
type DataStagingOptions_SdkV2 struct {
	// (Required, Immutable) The name of the catalog for the connector's staging
	// storage location.
	CatalogName types.String `tfsdk:"catalog_name"`
	// (Required, Immutable) The name of the schema for the connector's staging
	// storage location.
	SchemaName types.String `tfsdk:"schema_name"`
	// (Optional) The Unity Catalog-compatible name for the storage location.
	// This is the volume to use for the data that is extracted by the
	// connector. Spark Declarative Pipelines system will automatically create
	// the volume under the catalog and schema. For Combined Cdc Managed
	// Ingestion pipelines default name for the volume would be :
	// __databricks_ingestion_gateway_staging_data-$pipelineId
	VolumeName types.String `tfsdk:"volume_name"`
}

func (to *DataStagingOptions_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from DataStagingOptions_SdkV2) {
}

func (to *DataStagingOptions_SdkV2) SyncFieldsDuringRead(ctx context.Context, from DataStagingOptions_SdkV2) {
}

func (m DataStagingOptions_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["catalog_name"] = attrs["catalog_name"].SetRequired()
	attrs["schema_name"] = attrs["schema_name"].SetRequired()
	attrs["volume_name"] = attrs["volume_name"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in DataStagingOptions.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m DataStagingOptions_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, DataStagingOptions_SdkV2
// only implements ToObjectValue() and Type().
func (m DataStagingOptions_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"catalog_name": m.CatalogName,
			"schema_name":  m.SchemaName,
			"volume_name":  m.VolumeName,
		})
}

// Type implements basetypes.ObjectValuable.
func (m DataStagingOptions_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"catalog_name": types.StringType,
			"schema_name":  types.StringType,
			"volume_name":  types.StringType,
		},
	}
}

// A dataset defined by the pipeline.
type Dataset_SdkV2 struct {
	// The type of the dataset. TABLE is deprecated and never returned.
	DatasetType types.String `tfsdk:"dataset_type"`
	// The flows that write to this dataset.
	InputFlows types.List `tfsdk:"input_flows"`
	// Whether the dataset is private to the pipeline, i.e. not published to the
	// catalog.
	IsPrivate types.Bool `tfsdk:"is_private"`
}

func (to *Dataset_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from Dataset_SdkV2) {
	if !from.InputFlows.IsNull() && !from.InputFlows.IsUnknown() && to.InputFlows.IsNull() && len(from.InputFlows.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for InputFlows, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.InputFlows = from.InputFlows
	}
}

func (to *Dataset_SdkV2) SyncFieldsDuringRead(ctx context.Context, from Dataset_SdkV2) {
	if !from.InputFlows.IsNull() && !from.InputFlows.IsUnknown() && to.InputFlows.IsNull() && len(from.InputFlows.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for InputFlows, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.InputFlows = from.InputFlows
	}
}

func (m Dataset_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["dataset_type"] = attrs["dataset_type"].SetOptional()
	attrs["input_flows"] = attrs["input_flows"].SetOptional()
	attrs["is_private"] = attrs["is_private"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in Dataset.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m Dataset_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"input_flows": reflect.TypeFor[types.String](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, Dataset_SdkV2
// only implements ToObjectValue() and Type().
func (m Dataset_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"dataset_type": m.DatasetType,
			"input_flows":  m.InputFlows,
			"is_private":   m.IsPrivate,
		})
}

// Type implements basetypes.ObjectValuable.
func (m Dataset_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"dataset_type": types.StringType,
			"input_flows": basetypes.ListType{
				ElemType: types.StringType,
			},
			"is_private": types.BoolType,
		},
	}
}

// GetInputFlows returns the value of the InputFlows field in Dataset_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *Dataset_SdkV2) GetInputFlows(ctx context.Context) ([]types.String, bool) {
	if m.InputFlows.IsNull() || m.InputFlows.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.InputFlows.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetInputFlows sets the value of the InputFlows field in Dataset_SdkV2.
func (m *Dataset_SdkV2) SetInputFlows(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["input_flows"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.InputFlows = types.ListValueMust(t, vs)
}

type DeletePipelineRequest_SdkV2 struct {
	// If false, pipeline deletion will not cascade to its datasets (MVs, STs,
	// Views). By default, this parameter will be true and all tables will be
	// deleted with the pipeline.
	Cascade types.Bool `tfsdk:"-"`
	// If true, deletion will proceed even if resource cleanup fails. By
	// default, deletion will fail if resources cleanup is required but fails.
	Force types.Bool `tfsdk:"-"`
	// The ID of the pipeline to delete.
	PipelineId types.String `tfsdk:"-"`
}

func (to *DeletePipelineRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from DeletePipelineRequest_SdkV2) {
}

func (to *DeletePipelineRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from DeletePipelineRequest_SdkV2) {
}

func (m DeletePipelineRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["pipeline_id"] = attrs["pipeline_id"].SetRequired()
	attrs["force"] = attrs["force"].SetOptional()
	attrs["cascade"] = attrs["cascade"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in DeletePipelineRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m DeletePipelineRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, DeletePipelineRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m DeletePipelineRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"cascade":     m.Cascade,
			"force":       m.Force,
			"pipeline_id": m.PipelineId,
		})
}

// Type implements basetypes.ObjectValuable.
func (m DeletePipelineRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"cascade":     types.BoolType,
			"force":       types.BoolType,
			"pipeline_id": types.StringType,
		},
	}
}

type DeletePipelineResponse_SdkV2 struct {
}

func (to *DeletePipelineResponse_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from DeletePipelineResponse_SdkV2) {
}

func (to *DeletePipelineResponse_SdkV2) SyncFieldsDuringRead(ctx context.Context, from DeletePipelineResponse_SdkV2) {
}

func (m DeletePipelineResponse_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in DeletePipelineResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m DeletePipelineResponse_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, DeletePipelineResponse_SdkV2
// only implements ToObjectValue() and Type().
func (m DeletePipelineResponse_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{})
}

// Type implements basetypes.ObjectValuable.
func (m DeletePipelineResponse_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{},
	}
}

type EditPipeline_SdkV2 struct {
	// If false, deployment will fail if name has changed and conflicts with the
	// name of another pipeline.
	//
	// Ignored when the pipeline is in a workspace folder or the request sets
	// `parent_path`. Renaming or moving such a pipeline fails if the target
	// folder already contains an object with the same name.
	AllowDuplicateNames types.Bool `tfsdk:"allow_duplicate_names"`
	// ID (UUID) of the serverless budget policy applied to this pipeline. Only
	// supported for serverless pipelines.
	BudgetPolicyId types.String `tfsdk:"budget_policy_id"`
	// A catalog in Unity Catalog to publish data from this pipeline to. Tables
	// are published to the schema set in `schema` (or the legacy `target`)
	// inside this catalog, for example `catalog`.`schema`.`table`; source code
	// can also use fully qualified names to write to other schemas and
	// catalogs. If `catalog` is not specified, the pipeline uses the legacy
	// Hive metastore.
	Catalog types.String `tfsdk:"catalog"`
	// Release channel that selects the pipeline runtime version: `CURRENT` (the
	// default) or `PREVIEW`, which runs on the upcoming runtime release.
	Channel types.String `tfsdk:"channel"`
	// Cluster settings for this pipeline deployment. Applies to classic
	// (non-serverless) pipelines. Omit this field when `serverless` is `true`.
	Clusters types.List `tfsdk:"clusters"`
	// String-String configuration for this pipeline execution.
	Configuration types.Map `tfsdk:"configuration"`
	// Whether the pipeline is continuous or triggered. This replaces `trigger`.
	//
	// Deprecated: wrap the pipeline in a continuous job instead, which also
	// lets you take advantage of job-level settings such as performance mode.
	// When the pipeline is started by a continuous job, the job's setting takes
	// precedence and this field is ignored.
	Continuous types.Bool `tfsdk:"continuous"`
	// Deployment type of this pipeline.
	Deployment types.List `tfsdk:"deployment"`
	// Whether the pipeline is in Development mode. Defaults to false.
	//
	// Deprecated: set development mode for each update instead.
	Development types.Bool `tfsdk:"development"`
	// Pipeline product edition: `CORE`, `PRO`, or `ADVANCED`. Serverless
	// pipelines require `ADVANCED`.
	Edition types.String `tfsdk:"edition"`
	// Environment specification for this pipeline used to install dependencies.
	Environment types.List `tfsdk:"environment"`
	// Event log configuration for this pipeline
	EventLog types.List `tfsdk:"event_log"`
	// If present, the last-modified time of the pipeline settings before the
	// edit. If the settings were modified after that time, then the request
	// will fail with a conflict.
	ExpectedLastModified types.Int64 `tfsdk:"expected_last_modified"`
	// Filters on which Pipeline packages to include in the deployed graph.
	Filters types.List `tfsdk:"filters"`
	// The definition of a gateway pipeline to support change data capture.
	GatewayDefinition types.List `tfsdk:"gateway_definition"`
	// Unique identifier for this pipeline.
	Id types.String `tfsdk:"id"`
	// The configuration for a managed ingestion pipeline. These settings cannot
	// be used with the 'libraries', 'schema', 'target', or 'catalog' settings.
	IngestionDefinition types.List `tfsdk:"ingestion_definition"`
	// Libraries or code needed by this deployment.
	Libraries types.List `tfsdk:"libraries"`
	// Friendly identifier for this pipeline.
	Name types.String `tfsdk:"name"`
	// List of notification settings for this pipeline.
	Notifications types.List `tfsdk:"notifications"`
	// Key/value map of default parameters to use for pipeline execution.
	// Maximum total size: 10k characters (JSON format)
	Parameters types.Map `tfsdk:"parameters"`
	// Path of the pipeline parent folder in workspace file tree.
	//
	// If absent, the pipeline doesn't have a parent folder.
	//
	// Example: /Workspace/Projects/my_project
	ParentPath types.String `tfsdk:"parent_path"`
	// Whether Photon is enabled for this pipeline.
	Photon types.Bool `tfsdk:"photon"`
	// Unique identifier for this pipeline.
	PipelineId types.String `tfsdk:"-"`
	// Restart window of this pipeline.
	RestartWindow types.List `tfsdk:"restart_window"`
	// Root path for this pipeline. This is used as the root directory when
	// editing the pipeline in the Databricks user interface and it is added to
	// sys.path when executing Python sources during pipeline execution.
	RootPath types.String `tfsdk:"root_path"`
	// The user or service principal that the pipeline runs as.
	RunAs types.List `tfsdk:"run_as"`
	// The default schema (database) where tables are read from or published to.
	Schema types.String `tfsdk:"schema"`
	// Whether serverless compute is enabled for this pipeline. Serverless is
	// the recommended compute for new pipelines; set this to `true` to run the
	// pipeline on serverless. For notebook/file pipelines, omitting this field
	// uses classic compute configured through the `clusters` field. When
	// `true`, omit `clusters`; Photon is always enabled.
	Serverless types.Bool `tfsdk:"serverless"`
	// Serverless compute ID specified by the user for serverless pipelines. Use
	// compute_policy_id instead. Only one of these fields may be set.
	ServerlessComputeId types.String `tfsdk:"serverless_compute_id"`
	// DBFS root directory for storing checkpoints and tables.
	Storage types.String `tfsdk:"storage"`
	// A map of tags associated with the pipeline. These are forwarded to the
	// cluster as cluster tags, and are therefore subject to the same
	// limitations. A maximum of 25 tags can be added to the pipeline.
	Tags types.Map `tfsdk:"tags"`
	// Target schema (database) to add tables in this pipeline to. Exactly one
	// of `schema` or `target` must be specified. To publish to Unity Catalog,
	// also specify `catalog`. This legacy field is deprecated for pipeline
	// creation in favor of the `schema` field.
	Target types.String `tfsdk:"target"`
	// Test configuration for this pipeline. Used only by test-only updates.
	Testing types.List `tfsdk:"testing"`
	// Which pipeline trigger to use. Deprecated: Use `continuous` instead.
	Trigger types.List `tfsdk:"trigger"`
	// Usage policy of this pipeline.
	UsagePolicyId types.String `tfsdk:"usage_policy_id"`
}

func (to *EditPipeline_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from EditPipeline_SdkV2) {
	if !from.Clusters.IsNull() && !from.Clusters.IsUnknown() && to.Clusters.IsNull() && len(from.Clusters.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Clusters, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Clusters = from.Clusters
	}
	if !from.Clusters.IsNull() && !from.Clusters.IsUnknown() {
		if toClusters, ok := to.GetClusters(ctx); ok {
			if fromClusters, ok := from.GetClusters(ctx); ok {
				// Recursively sync the fields of each Clusters element by position.
				for i := range toClusters {
					if i < len(fromClusters) {
						toClusters[i].SyncFieldsDuringCreateOrUpdate(ctx, fromClusters[i])
					}
				}
				to.SetClusters(ctx, toClusters)
			}
		}
	}
	if !from.Configuration.IsNull() && !from.Configuration.IsUnknown() && to.Configuration.IsNull() && len(from.Configuration.Elements()) == 0 {
		// The default representation of an empty map for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty map for Configuration, and the deserialized field value is Null,
		// set the resulting resource state to the empty map to match the planned value.
		to.Configuration = from.Configuration
	}
	if !from.Deployment.IsNull() && !from.Deployment.IsUnknown() {
		if toDeployment, ok := to.GetDeployment(ctx); ok {
			if fromDeployment, ok := from.GetDeployment(ctx); ok {
				// Recursively sync the fields of Deployment
				toDeployment.SyncFieldsDuringCreateOrUpdate(ctx, fromDeployment)
				to.SetDeployment(ctx, toDeployment)
			}
		}
	}
	if !from.Environment.IsNull() && !from.Environment.IsUnknown() {
		if toEnvironment, ok := to.GetEnvironment(ctx); ok {
			if fromEnvironment, ok := from.GetEnvironment(ctx); ok {
				// Recursively sync the fields of Environment
				toEnvironment.SyncFieldsDuringCreateOrUpdate(ctx, fromEnvironment)
				to.SetEnvironment(ctx, toEnvironment)
			}
		}
	}
	if !from.EventLog.IsNull() && !from.EventLog.IsUnknown() {
		if toEventLog, ok := to.GetEventLog(ctx); ok {
			if fromEventLog, ok := from.GetEventLog(ctx); ok {
				// Recursively sync the fields of EventLog
				toEventLog.SyncFieldsDuringCreateOrUpdate(ctx, fromEventLog)
				to.SetEventLog(ctx, toEventLog)
			}
		}
	}
	if !from.Filters.IsNull() && !from.Filters.IsUnknown() {
		if toFilters, ok := to.GetFilters(ctx); ok {
			if fromFilters, ok := from.GetFilters(ctx); ok {
				// Recursively sync the fields of Filters
				toFilters.SyncFieldsDuringCreateOrUpdate(ctx, fromFilters)
				to.SetFilters(ctx, toFilters)
			}
		}
	}
	if !from.GatewayDefinition.IsNull() && !from.GatewayDefinition.IsUnknown() {
		if toGatewayDefinition, ok := to.GetGatewayDefinition(ctx); ok {
			if fromGatewayDefinition, ok := from.GetGatewayDefinition(ctx); ok {
				// Recursively sync the fields of GatewayDefinition
				toGatewayDefinition.SyncFieldsDuringCreateOrUpdate(ctx, fromGatewayDefinition)
				to.SetGatewayDefinition(ctx, toGatewayDefinition)
			}
		}
	}
	if !from.IngestionDefinition.IsNull() && !from.IngestionDefinition.IsUnknown() {
		if toIngestionDefinition, ok := to.GetIngestionDefinition(ctx); ok {
			if fromIngestionDefinition, ok := from.GetIngestionDefinition(ctx); ok {
				// Recursively sync the fields of IngestionDefinition
				toIngestionDefinition.SyncFieldsDuringCreateOrUpdate(ctx, fromIngestionDefinition)
				to.SetIngestionDefinition(ctx, toIngestionDefinition)
			}
		}
	}
	if !from.Libraries.IsNull() && !from.Libraries.IsUnknown() && to.Libraries.IsNull() && len(from.Libraries.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Libraries, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Libraries = from.Libraries
	}
	if !from.Libraries.IsNull() && !from.Libraries.IsUnknown() {
		if toLibraries, ok := to.GetLibraries(ctx); ok {
			if fromLibraries, ok := from.GetLibraries(ctx); ok {
				// Recursively sync the fields of each Libraries element by position.
				for i := range toLibraries {
					if i < len(fromLibraries) {
						toLibraries[i].SyncFieldsDuringCreateOrUpdate(ctx, fromLibraries[i])
					}
				}
				to.SetLibraries(ctx, toLibraries)
			}
		}
	}
	if !from.Notifications.IsNull() && !from.Notifications.IsUnknown() && to.Notifications.IsNull() && len(from.Notifications.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Notifications, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Notifications = from.Notifications
	}
	if !from.Notifications.IsNull() && !from.Notifications.IsUnknown() {
		if toNotifications, ok := to.GetNotifications(ctx); ok {
			if fromNotifications, ok := from.GetNotifications(ctx); ok {
				// Recursively sync the fields of each Notifications element by position.
				for i := range toNotifications {
					if i < len(fromNotifications) {
						toNotifications[i].SyncFieldsDuringCreateOrUpdate(ctx, fromNotifications[i])
					}
				}
				to.SetNotifications(ctx, toNotifications)
			}
		}
	}
	if !from.Parameters.IsNull() && !from.Parameters.IsUnknown() && to.Parameters.IsNull() && len(from.Parameters.Elements()) == 0 {
		// The default representation of an empty map for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty map for Parameters, and the deserialized field value is Null,
		// set the resulting resource state to the empty map to match the planned value.
		to.Parameters = from.Parameters
	}
	if !from.RestartWindow.IsNull() && !from.RestartWindow.IsUnknown() {
		if toRestartWindow, ok := to.GetRestartWindow(ctx); ok {
			if fromRestartWindow, ok := from.GetRestartWindow(ctx); ok {
				// Recursively sync the fields of RestartWindow
				toRestartWindow.SyncFieldsDuringCreateOrUpdate(ctx, fromRestartWindow)
				to.SetRestartWindow(ctx, toRestartWindow)
			}
		}
	}
	if !from.RunAs.IsNull() && !from.RunAs.IsUnknown() {
		if toRunAs, ok := to.GetRunAs(ctx); ok {
			if fromRunAs, ok := from.GetRunAs(ctx); ok {
				// Recursively sync the fields of RunAs
				toRunAs.SyncFieldsDuringCreateOrUpdate(ctx, fromRunAs)
				to.SetRunAs(ctx, toRunAs)
			}
		}
	}
	if !from.Tags.IsNull() && !from.Tags.IsUnknown() && to.Tags.IsNull() && len(from.Tags.Elements()) == 0 {
		// The default representation of an empty map for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty map for Tags, and the deserialized field value is Null,
		// set the resulting resource state to the empty map to match the planned value.
		to.Tags = from.Tags
	}
	if !from.Testing.IsNull() && !from.Testing.IsUnknown() {
		if toTesting, ok := to.GetTesting(ctx); ok {
			if fromTesting, ok := from.GetTesting(ctx); ok {
				// Recursively sync the fields of Testing
				toTesting.SyncFieldsDuringCreateOrUpdate(ctx, fromTesting)
				to.SetTesting(ctx, toTesting)
			}
		}
	}
	if !from.Trigger.IsNull() && !from.Trigger.IsUnknown() {
		if toTrigger, ok := to.GetTrigger(ctx); ok {
			if fromTrigger, ok := from.GetTrigger(ctx); ok {
				// Recursively sync the fields of Trigger
				toTrigger.SyncFieldsDuringCreateOrUpdate(ctx, fromTrigger)
				to.SetTrigger(ctx, toTrigger)
			}
		}
	}
}

func (to *EditPipeline_SdkV2) SyncFieldsDuringRead(ctx context.Context, from EditPipeline_SdkV2) {
	if !from.Clusters.IsNull() && !from.Clusters.IsUnknown() && to.Clusters.IsNull() && len(from.Clusters.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Clusters, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Clusters = from.Clusters
	}
	if !from.Clusters.IsNull() && !from.Clusters.IsUnknown() {
		if toClusters, ok := to.GetClusters(ctx); ok {
			if fromClusters, ok := from.GetClusters(ctx); ok {
				for i := range toClusters {
					if i < len(fromClusters) {
						toClusters[i].SyncFieldsDuringRead(ctx, fromClusters[i])
					}
				}
				to.SetClusters(ctx, toClusters)
			}
		}
	}
	if !from.Configuration.IsNull() && !from.Configuration.IsUnknown() && to.Configuration.IsNull() && len(from.Configuration.Elements()) == 0 {
		// The default representation of an empty map for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty map for Configuration, and the deserialized field value is Null,
		// set the resulting resource state to the empty map to match the planned value.
		to.Configuration = from.Configuration
	}
	if !from.Deployment.IsNull() && !from.Deployment.IsUnknown() {
		if toDeployment, ok := to.GetDeployment(ctx); ok {
			if fromDeployment, ok := from.GetDeployment(ctx); ok {
				toDeployment.SyncFieldsDuringRead(ctx, fromDeployment)
				to.SetDeployment(ctx, toDeployment)
			}
		}
	}
	if !from.Environment.IsNull() && !from.Environment.IsUnknown() {
		if toEnvironment, ok := to.GetEnvironment(ctx); ok {
			if fromEnvironment, ok := from.GetEnvironment(ctx); ok {
				toEnvironment.SyncFieldsDuringRead(ctx, fromEnvironment)
				to.SetEnvironment(ctx, toEnvironment)
			}
		}
	}
	if !from.EventLog.IsNull() && !from.EventLog.IsUnknown() {
		if toEventLog, ok := to.GetEventLog(ctx); ok {
			if fromEventLog, ok := from.GetEventLog(ctx); ok {
				toEventLog.SyncFieldsDuringRead(ctx, fromEventLog)
				to.SetEventLog(ctx, toEventLog)
			}
		}
	}
	if !from.Filters.IsNull() && !from.Filters.IsUnknown() {
		if toFilters, ok := to.GetFilters(ctx); ok {
			if fromFilters, ok := from.GetFilters(ctx); ok {
				toFilters.SyncFieldsDuringRead(ctx, fromFilters)
				to.SetFilters(ctx, toFilters)
			}
		}
	}
	if !from.GatewayDefinition.IsNull() && !from.GatewayDefinition.IsUnknown() {
		if toGatewayDefinition, ok := to.GetGatewayDefinition(ctx); ok {
			if fromGatewayDefinition, ok := from.GetGatewayDefinition(ctx); ok {
				toGatewayDefinition.SyncFieldsDuringRead(ctx, fromGatewayDefinition)
				to.SetGatewayDefinition(ctx, toGatewayDefinition)
			}
		}
	}
	if !from.IngestionDefinition.IsNull() && !from.IngestionDefinition.IsUnknown() {
		if toIngestionDefinition, ok := to.GetIngestionDefinition(ctx); ok {
			if fromIngestionDefinition, ok := from.GetIngestionDefinition(ctx); ok {
				toIngestionDefinition.SyncFieldsDuringRead(ctx, fromIngestionDefinition)
				to.SetIngestionDefinition(ctx, toIngestionDefinition)
			}
		}
	}
	if !from.Libraries.IsNull() && !from.Libraries.IsUnknown() && to.Libraries.IsNull() && len(from.Libraries.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Libraries, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Libraries = from.Libraries
	}
	if !from.Libraries.IsNull() && !from.Libraries.IsUnknown() {
		if toLibraries, ok := to.GetLibraries(ctx); ok {
			if fromLibraries, ok := from.GetLibraries(ctx); ok {
				for i := range toLibraries {
					if i < len(fromLibraries) {
						toLibraries[i].SyncFieldsDuringRead(ctx, fromLibraries[i])
					}
				}
				to.SetLibraries(ctx, toLibraries)
			}
		}
	}
	if !from.Notifications.IsNull() && !from.Notifications.IsUnknown() && to.Notifications.IsNull() && len(from.Notifications.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Notifications, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Notifications = from.Notifications
	}
	if !from.Notifications.IsNull() && !from.Notifications.IsUnknown() {
		if toNotifications, ok := to.GetNotifications(ctx); ok {
			if fromNotifications, ok := from.GetNotifications(ctx); ok {
				for i := range toNotifications {
					if i < len(fromNotifications) {
						toNotifications[i].SyncFieldsDuringRead(ctx, fromNotifications[i])
					}
				}
				to.SetNotifications(ctx, toNotifications)
			}
		}
	}
	if !from.Parameters.IsNull() && !from.Parameters.IsUnknown() && to.Parameters.IsNull() && len(from.Parameters.Elements()) == 0 {
		// The default representation of an empty map for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty map for Parameters, and the deserialized field value is Null,
		// set the resulting resource state to the empty map to match the planned value.
		to.Parameters = from.Parameters
	}
	if !from.RestartWindow.IsNull() && !from.RestartWindow.IsUnknown() {
		if toRestartWindow, ok := to.GetRestartWindow(ctx); ok {
			if fromRestartWindow, ok := from.GetRestartWindow(ctx); ok {
				toRestartWindow.SyncFieldsDuringRead(ctx, fromRestartWindow)
				to.SetRestartWindow(ctx, toRestartWindow)
			}
		}
	}
	if !from.RunAs.IsNull() && !from.RunAs.IsUnknown() {
		if toRunAs, ok := to.GetRunAs(ctx); ok {
			if fromRunAs, ok := from.GetRunAs(ctx); ok {
				toRunAs.SyncFieldsDuringRead(ctx, fromRunAs)
				to.SetRunAs(ctx, toRunAs)
			}
		}
	}
	if !from.Tags.IsNull() && !from.Tags.IsUnknown() && to.Tags.IsNull() && len(from.Tags.Elements()) == 0 {
		// The default representation of an empty map for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty map for Tags, and the deserialized field value is Null,
		// set the resulting resource state to the empty map to match the planned value.
		to.Tags = from.Tags
	}
	if !from.Testing.IsNull() && !from.Testing.IsUnknown() {
		if toTesting, ok := to.GetTesting(ctx); ok {
			if fromTesting, ok := from.GetTesting(ctx); ok {
				toTesting.SyncFieldsDuringRead(ctx, fromTesting)
				to.SetTesting(ctx, toTesting)
			}
		}
	}
	if !from.Trigger.IsNull() && !from.Trigger.IsUnknown() {
		if toTrigger, ok := to.GetTrigger(ctx); ok {
			if fromTrigger, ok := from.GetTrigger(ctx); ok {
				toTrigger.SyncFieldsDuringRead(ctx, fromTrigger)
				to.SetTrigger(ctx, toTrigger)
			}
		}
	}
}

func (m EditPipeline_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["allow_duplicate_names"] = attrs["allow_duplicate_names"].SetOptional()
	attrs["budget_policy_id"] = attrs["budget_policy_id"].SetOptional()
	attrs["catalog"] = attrs["catalog"].SetOptional()
	attrs["channel"] = attrs["channel"].SetOptional()
	attrs["clusters"] = attrs["clusters"].SetOptional()
	attrs["configuration"] = attrs["configuration"].SetOptional()
	attrs["continuous"] = attrs["continuous"].SetOptional()
	attrs["deployment"] = attrs["deployment"].SetOptional()
	attrs["deployment"] = attrs["deployment"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["development"] = attrs["development"].SetOptional()
	attrs["edition"] = attrs["edition"].SetOptional()
	attrs["environment"] = attrs["environment"].SetOptional()
	attrs["environment"] = attrs["environment"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["event_log"] = attrs["event_log"].SetOptional()
	attrs["event_log"] = attrs["event_log"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["expected_last_modified"] = attrs["expected_last_modified"].SetOptional()
	attrs["filters"] = attrs["filters"].SetOptional()
	attrs["filters"] = attrs["filters"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["gateway_definition"] = attrs["gateway_definition"].SetOptional()
	attrs["gateway_definition"] = attrs["gateway_definition"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["id"] = attrs["id"].SetOptional()
	attrs["ingestion_definition"] = attrs["ingestion_definition"].SetOptional()
	attrs["ingestion_definition"] = attrs["ingestion_definition"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["libraries"] = attrs["libraries"].SetOptional()
	attrs["name"] = attrs["name"].SetOptional()
	attrs["notifications"] = attrs["notifications"].SetOptional()
	attrs["parameters"] = attrs["parameters"].SetOptional()
	attrs["parent_path"] = attrs["parent_path"].SetOptional()
	attrs["photon"] = attrs["photon"].SetOptional()
	attrs["restart_window"] = attrs["restart_window"].SetOptional()
	attrs["restart_window"] = attrs["restart_window"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["root_path"] = attrs["root_path"].SetOptional()
	attrs["run_as"] = attrs["run_as"].SetOptional()
	attrs["run_as"] = attrs["run_as"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["schema"] = attrs["schema"].SetOptional()
	attrs["serverless"] = attrs["serverless"].SetOptional()
	attrs["serverless_compute_id"] = attrs["serverless_compute_id"].SetOptional()
	attrs["storage"] = attrs["storage"].SetOptional()
	attrs["tags"] = attrs["tags"].SetOptional()
	attrs["target"] = attrs["target"].SetOptional()
	attrs["testing"] = attrs["testing"].SetOptional()
	attrs["testing"] = attrs["testing"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["trigger"] = attrs["trigger"].SetOptional()
	attrs["trigger"] = attrs["trigger"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["usage_policy_id"] = attrs["usage_policy_id"].SetOptional()
	attrs["pipeline_id"] = attrs["pipeline_id"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in EditPipeline.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m EditPipeline_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"clusters":             reflect.TypeFor[PipelineCluster_SdkV2](),
		"configuration":        reflect.TypeFor[types.String](),
		"deployment":           reflect.TypeFor[PipelineDeployment_SdkV2](),
		"environment":          reflect.TypeFor[PipelinesEnvironment_SdkV2](),
		"event_log":            reflect.TypeFor[EventLogSpec_SdkV2](),
		"filters":              reflect.TypeFor[Filters_SdkV2](),
		"gateway_definition":   reflect.TypeFor[IngestionGatewayPipelineDefinition_SdkV2](),
		"ingestion_definition": reflect.TypeFor[IngestionPipelineDefinition_SdkV2](),
		"libraries":            reflect.TypeFor[PipelineLibrary_SdkV2](),
		"notifications":        reflect.TypeFor[Notifications_SdkV2](),
		"parameters":           reflect.TypeFor[types.String](),
		"restart_window":       reflect.TypeFor[RestartWindow_SdkV2](),
		"run_as":               reflect.TypeFor[RunAs_SdkV2](),
		"tags":                 reflect.TypeFor[types.String](),
		"testing":              reflect.TypeFor[PipelineTesting_SdkV2](),
		"trigger":              reflect.TypeFor[PipelineTrigger_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, EditPipeline_SdkV2
// only implements ToObjectValue() and Type().
func (m EditPipeline_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"allow_duplicate_names":  m.AllowDuplicateNames,
			"budget_policy_id":       m.BudgetPolicyId,
			"catalog":                m.Catalog,
			"channel":                m.Channel,
			"clusters":               m.Clusters,
			"configuration":          m.Configuration,
			"continuous":             m.Continuous,
			"deployment":             m.Deployment,
			"development":            m.Development,
			"edition":                m.Edition,
			"environment":            m.Environment,
			"event_log":              m.EventLog,
			"expected_last_modified": m.ExpectedLastModified,
			"filters":                m.Filters,
			"gateway_definition":     m.GatewayDefinition,
			"id":                     m.Id,
			"ingestion_definition":   m.IngestionDefinition,
			"libraries":              m.Libraries,
			"name":                   m.Name,
			"notifications":          m.Notifications,
			"parameters":             m.Parameters,
			"parent_path":            m.ParentPath,
			"photon":                 m.Photon,
			"pipeline_id":            m.PipelineId,
			"restart_window":         m.RestartWindow,
			"root_path":              m.RootPath,
			"run_as":                 m.RunAs,
			"schema":                 m.Schema,
			"serverless":             m.Serverless,
			"serverless_compute_id":  m.ServerlessComputeId,
			"storage":                m.Storage,
			"tags":                   m.Tags,
			"target":                 m.Target,
			"testing":                m.Testing,
			"trigger":                m.Trigger,
			"usage_policy_id":        m.UsagePolicyId,
		})
}

// Type implements basetypes.ObjectValuable.
func (m EditPipeline_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"allow_duplicate_names": types.BoolType,
			"budget_policy_id":      types.StringType,
			"catalog":               types.StringType,
			"channel":               types.StringType,
			"clusters": basetypes.ListType{
				ElemType: PipelineCluster_SdkV2{}.Type(ctx),
			},
			"configuration": basetypes.MapType{
				ElemType: types.StringType,
			},
			"continuous": types.BoolType,
			"deployment": basetypes.ListType{
				ElemType: PipelineDeployment_SdkV2{}.Type(ctx),
			},
			"development": types.BoolType,
			"edition":     types.StringType,
			"environment": basetypes.ListType{
				ElemType: PipelinesEnvironment_SdkV2{}.Type(ctx),
			},
			"event_log": basetypes.ListType{
				ElemType: EventLogSpec_SdkV2{}.Type(ctx),
			},
			"expected_last_modified": types.Int64Type,
			"filters": basetypes.ListType{
				ElemType: Filters_SdkV2{}.Type(ctx),
			},
			"gateway_definition": basetypes.ListType{
				ElemType: IngestionGatewayPipelineDefinition_SdkV2{}.Type(ctx),
			},
			"id": types.StringType,
			"ingestion_definition": basetypes.ListType{
				ElemType: IngestionPipelineDefinition_SdkV2{}.Type(ctx),
			},
			"libraries": basetypes.ListType{
				ElemType: PipelineLibrary_SdkV2{}.Type(ctx),
			},
			"name": types.StringType,
			"notifications": basetypes.ListType{
				ElemType: Notifications_SdkV2{}.Type(ctx),
			},
			"parameters": basetypes.MapType{
				ElemType: types.StringType,
			},
			"parent_path": types.StringType,
			"photon":      types.BoolType,
			"pipeline_id": types.StringType,
			"restart_window": basetypes.ListType{
				ElemType: RestartWindow_SdkV2{}.Type(ctx),
			},
			"root_path": types.StringType,
			"run_as": basetypes.ListType{
				ElemType: RunAs_SdkV2{}.Type(ctx),
			},
			"schema":                types.StringType,
			"serverless":            types.BoolType,
			"serverless_compute_id": types.StringType,
			"storage":               types.StringType,
			"tags": basetypes.MapType{
				ElemType: types.StringType,
			},
			"target": types.StringType,
			"testing": basetypes.ListType{
				ElemType: PipelineTesting_SdkV2{}.Type(ctx),
			},
			"trigger": basetypes.ListType{
				ElemType: PipelineTrigger_SdkV2{}.Type(ctx),
			},
			"usage_policy_id": types.StringType,
		},
	}
}

// GetClusters returns the value of the Clusters field in EditPipeline_SdkV2 as
// a slice of PipelineCluster_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *EditPipeline_SdkV2) GetClusters(ctx context.Context) ([]PipelineCluster_SdkV2, bool) {
	if m.Clusters.IsNull() || m.Clusters.IsUnknown() {
		return nil, false
	}
	var v []PipelineCluster_SdkV2
	d := m.Clusters.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetClusters sets the value of the Clusters field in EditPipeline_SdkV2.
func (m *EditPipeline_SdkV2) SetClusters(ctx context.Context, v []PipelineCluster_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["clusters"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Clusters = types.ListValueMust(t, vs)
}

// GetConfiguration returns the value of the Configuration field in EditPipeline_SdkV2 as
// a map of string to types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *EditPipeline_SdkV2) GetConfiguration(ctx context.Context) (map[string]types.String, bool) {
	if m.Configuration.IsNull() || m.Configuration.IsUnknown() {
		return nil, false
	}
	var v map[string]types.String
	d := m.Configuration.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetConfiguration sets the value of the Configuration field in EditPipeline_SdkV2.
func (m *EditPipeline_SdkV2) SetConfiguration(ctx context.Context, v map[string]types.String) {
	vs := make(map[string]attr.Value, len(v))
	for k, e := range v {
		vs[k] = e
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["configuration"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Configuration = types.MapValueMust(t, vs)
}

// GetDeployment returns the value of the Deployment field in EditPipeline_SdkV2 as
// a PipelineDeployment_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *EditPipeline_SdkV2) GetDeployment(ctx context.Context) (PipelineDeployment_SdkV2, bool) {
	var e PipelineDeployment_SdkV2
	if m.Deployment.IsNull() || m.Deployment.IsUnknown() {
		return e, false
	}
	var v []PipelineDeployment_SdkV2
	d := m.Deployment.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetDeployment sets the value of the Deployment field in EditPipeline_SdkV2.
func (m *EditPipeline_SdkV2) SetDeployment(ctx context.Context, v PipelineDeployment_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["deployment"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Deployment = types.ListValueMust(t, vs)
}

// GetEnvironment returns the value of the Environment field in EditPipeline_SdkV2 as
// a PipelinesEnvironment_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *EditPipeline_SdkV2) GetEnvironment(ctx context.Context) (PipelinesEnvironment_SdkV2, bool) {
	var e PipelinesEnvironment_SdkV2
	if m.Environment.IsNull() || m.Environment.IsUnknown() {
		return e, false
	}
	var v []PipelinesEnvironment_SdkV2
	d := m.Environment.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetEnvironment sets the value of the Environment field in EditPipeline_SdkV2.
func (m *EditPipeline_SdkV2) SetEnvironment(ctx context.Context, v PipelinesEnvironment_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["environment"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Environment = types.ListValueMust(t, vs)
}

// GetEventLog returns the value of the EventLog field in EditPipeline_SdkV2 as
// a EventLogSpec_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *EditPipeline_SdkV2) GetEventLog(ctx context.Context) (EventLogSpec_SdkV2, bool) {
	var e EventLogSpec_SdkV2
	if m.EventLog.IsNull() || m.EventLog.IsUnknown() {
		return e, false
	}
	var v []EventLogSpec_SdkV2
	d := m.EventLog.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetEventLog sets the value of the EventLog field in EditPipeline_SdkV2.
func (m *EditPipeline_SdkV2) SetEventLog(ctx context.Context, v EventLogSpec_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["event_log"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.EventLog = types.ListValueMust(t, vs)
}

// GetFilters returns the value of the Filters field in EditPipeline_SdkV2 as
// a Filters_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *EditPipeline_SdkV2) GetFilters(ctx context.Context) (Filters_SdkV2, bool) {
	var e Filters_SdkV2
	if m.Filters.IsNull() || m.Filters.IsUnknown() {
		return e, false
	}
	var v []Filters_SdkV2
	d := m.Filters.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetFilters sets the value of the Filters field in EditPipeline_SdkV2.
func (m *EditPipeline_SdkV2) SetFilters(ctx context.Context, v Filters_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["filters"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Filters = types.ListValueMust(t, vs)
}

// GetGatewayDefinition returns the value of the GatewayDefinition field in EditPipeline_SdkV2 as
// a IngestionGatewayPipelineDefinition_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *EditPipeline_SdkV2) GetGatewayDefinition(ctx context.Context) (IngestionGatewayPipelineDefinition_SdkV2, bool) {
	var e IngestionGatewayPipelineDefinition_SdkV2
	if m.GatewayDefinition.IsNull() || m.GatewayDefinition.IsUnknown() {
		return e, false
	}
	var v []IngestionGatewayPipelineDefinition_SdkV2
	d := m.GatewayDefinition.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetGatewayDefinition sets the value of the GatewayDefinition field in EditPipeline_SdkV2.
func (m *EditPipeline_SdkV2) SetGatewayDefinition(ctx context.Context, v IngestionGatewayPipelineDefinition_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["gateway_definition"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.GatewayDefinition = types.ListValueMust(t, vs)
}

// GetIngestionDefinition returns the value of the IngestionDefinition field in EditPipeline_SdkV2 as
// a IngestionPipelineDefinition_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *EditPipeline_SdkV2) GetIngestionDefinition(ctx context.Context) (IngestionPipelineDefinition_SdkV2, bool) {
	var e IngestionPipelineDefinition_SdkV2
	if m.IngestionDefinition.IsNull() || m.IngestionDefinition.IsUnknown() {
		return e, false
	}
	var v []IngestionPipelineDefinition_SdkV2
	d := m.IngestionDefinition.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetIngestionDefinition sets the value of the IngestionDefinition field in EditPipeline_SdkV2.
func (m *EditPipeline_SdkV2) SetIngestionDefinition(ctx context.Context, v IngestionPipelineDefinition_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["ingestion_definition"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.IngestionDefinition = types.ListValueMust(t, vs)
}

// GetLibraries returns the value of the Libraries field in EditPipeline_SdkV2 as
// a slice of PipelineLibrary_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *EditPipeline_SdkV2) GetLibraries(ctx context.Context) ([]PipelineLibrary_SdkV2, bool) {
	if m.Libraries.IsNull() || m.Libraries.IsUnknown() {
		return nil, false
	}
	var v []PipelineLibrary_SdkV2
	d := m.Libraries.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetLibraries sets the value of the Libraries field in EditPipeline_SdkV2.
func (m *EditPipeline_SdkV2) SetLibraries(ctx context.Context, v []PipelineLibrary_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["libraries"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Libraries = types.ListValueMust(t, vs)
}

// GetNotifications returns the value of the Notifications field in EditPipeline_SdkV2 as
// a slice of Notifications_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *EditPipeline_SdkV2) GetNotifications(ctx context.Context) ([]Notifications_SdkV2, bool) {
	if m.Notifications.IsNull() || m.Notifications.IsUnknown() {
		return nil, false
	}
	var v []Notifications_SdkV2
	d := m.Notifications.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetNotifications sets the value of the Notifications field in EditPipeline_SdkV2.
func (m *EditPipeline_SdkV2) SetNotifications(ctx context.Context, v []Notifications_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["notifications"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Notifications = types.ListValueMust(t, vs)
}

// GetParameters returns the value of the Parameters field in EditPipeline_SdkV2 as
// a map of string to types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *EditPipeline_SdkV2) GetParameters(ctx context.Context) (map[string]types.String, bool) {
	if m.Parameters.IsNull() || m.Parameters.IsUnknown() {
		return nil, false
	}
	var v map[string]types.String
	d := m.Parameters.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetParameters sets the value of the Parameters field in EditPipeline_SdkV2.
func (m *EditPipeline_SdkV2) SetParameters(ctx context.Context, v map[string]types.String) {
	vs := make(map[string]attr.Value, len(v))
	for k, e := range v {
		vs[k] = e
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["parameters"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Parameters = types.MapValueMust(t, vs)
}

// GetRestartWindow returns the value of the RestartWindow field in EditPipeline_SdkV2 as
// a RestartWindow_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *EditPipeline_SdkV2) GetRestartWindow(ctx context.Context) (RestartWindow_SdkV2, bool) {
	var e RestartWindow_SdkV2
	if m.RestartWindow.IsNull() || m.RestartWindow.IsUnknown() {
		return e, false
	}
	var v []RestartWindow_SdkV2
	d := m.RestartWindow.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetRestartWindow sets the value of the RestartWindow field in EditPipeline_SdkV2.
func (m *EditPipeline_SdkV2) SetRestartWindow(ctx context.Context, v RestartWindow_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["restart_window"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.RestartWindow = types.ListValueMust(t, vs)
}

// GetRunAs returns the value of the RunAs field in EditPipeline_SdkV2 as
// a RunAs_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *EditPipeline_SdkV2) GetRunAs(ctx context.Context) (RunAs_SdkV2, bool) {
	var e RunAs_SdkV2
	if m.RunAs.IsNull() || m.RunAs.IsUnknown() {
		return e, false
	}
	var v []RunAs_SdkV2
	d := m.RunAs.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetRunAs sets the value of the RunAs field in EditPipeline_SdkV2.
func (m *EditPipeline_SdkV2) SetRunAs(ctx context.Context, v RunAs_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["run_as"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.RunAs = types.ListValueMust(t, vs)
}

// GetTags returns the value of the Tags field in EditPipeline_SdkV2 as
// a map of string to types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *EditPipeline_SdkV2) GetTags(ctx context.Context) (map[string]types.String, bool) {
	if m.Tags.IsNull() || m.Tags.IsUnknown() {
		return nil, false
	}
	var v map[string]types.String
	d := m.Tags.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetTags sets the value of the Tags field in EditPipeline_SdkV2.
func (m *EditPipeline_SdkV2) SetTags(ctx context.Context, v map[string]types.String) {
	vs := make(map[string]attr.Value, len(v))
	for k, e := range v {
		vs[k] = e
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["tags"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Tags = types.MapValueMust(t, vs)
}

// GetTesting returns the value of the Testing field in EditPipeline_SdkV2 as
// a PipelineTesting_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *EditPipeline_SdkV2) GetTesting(ctx context.Context) (PipelineTesting_SdkV2, bool) {
	var e PipelineTesting_SdkV2
	if m.Testing.IsNull() || m.Testing.IsUnknown() {
		return e, false
	}
	var v []PipelineTesting_SdkV2
	d := m.Testing.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetTesting sets the value of the Testing field in EditPipeline_SdkV2.
func (m *EditPipeline_SdkV2) SetTesting(ctx context.Context, v PipelineTesting_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["testing"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Testing = types.ListValueMust(t, vs)
}

// GetTrigger returns the value of the Trigger field in EditPipeline_SdkV2 as
// a PipelineTrigger_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *EditPipeline_SdkV2) GetTrigger(ctx context.Context) (PipelineTrigger_SdkV2, bool) {
	var e PipelineTrigger_SdkV2
	if m.Trigger.IsNull() || m.Trigger.IsUnknown() {
		return e, false
	}
	var v []PipelineTrigger_SdkV2
	d := m.Trigger.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetTrigger sets the value of the Trigger field in EditPipeline_SdkV2.
func (m *EditPipeline_SdkV2) SetTrigger(ctx context.Context, v PipelineTrigger_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["trigger"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Trigger = types.ListValueMust(t, vs)
}

type EditPipelineResponse_SdkV2 struct {
}

func (to *EditPipelineResponse_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from EditPipelineResponse_SdkV2) {
}

func (to *EditPipelineResponse_SdkV2) SyncFieldsDuringRead(ctx context.Context, from EditPipelineResponse_SdkV2) {
}

func (m EditPipelineResponse_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in EditPipelineResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m EditPipelineResponse_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, EditPipelineResponse_SdkV2
// only implements ToObjectValue() and Type().
func (m EditPipelineResponse_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{})
}

// Type implements basetypes.ObjectValuable.
func (m EditPipelineResponse_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{},
	}
}

type ErrorDetail_SdkV2 struct {
	// The exception thrown for this error, with its chain of cause.
	Exceptions types.List `tfsdk:"exceptions"`
	// Whether this error is considered fatal, that is, unrecoverable.
	Fatal types.Bool `tfsdk:"fatal"`
}

func (to *ErrorDetail_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ErrorDetail_SdkV2) {
	if !from.Exceptions.IsNull() && !from.Exceptions.IsUnknown() && to.Exceptions.IsNull() && len(from.Exceptions.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Exceptions, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Exceptions = from.Exceptions
	}
	if !from.Exceptions.IsNull() && !from.Exceptions.IsUnknown() {
		if toExceptions, ok := to.GetExceptions(ctx); ok {
			if fromExceptions, ok := from.GetExceptions(ctx); ok {
				// Recursively sync the fields of each Exceptions element by position.
				for i := range toExceptions {
					if i < len(fromExceptions) {
						toExceptions[i].SyncFieldsDuringCreateOrUpdate(ctx, fromExceptions[i])
					}
				}
				to.SetExceptions(ctx, toExceptions)
			}
		}
	}
}

func (to *ErrorDetail_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ErrorDetail_SdkV2) {
	if !from.Exceptions.IsNull() && !from.Exceptions.IsUnknown() && to.Exceptions.IsNull() && len(from.Exceptions.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Exceptions, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Exceptions = from.Exceptions
	}
	if !from.Exceptions.IsNull() && !from.Exceptions.IsUnknown() {
		if toExceptions, ok := to.GetExceptions(ctx); ok {
			if fromExceptions, ok := from.GetExceptions(ctx); ok {
				for i := range toExceptions {
					if i < len(fromExceptions) {
						toExceptions[i].SyncFieldsDuringRead(ctx, fromExceptions[i])
					}
				}
				to.SetExceptions(ctx, toExceptions)
			}
		}
	}
}

func (m ErrorDetail_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["exceptions"] = attrs["exceptions"].SetOptional()
	attrs["fatal"] = attrs["fatal"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ErrorDetail.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ErrorDetail_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"exceptions": reflect.TypeFor[SerializedException_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ErrorDetail_SdkV2
// only implements ToObjectValue() and Type().
func (m ErrorDetail_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"exceptions": m.Exceptions,
			"fatal":      m.Fatal,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ErrorDetail_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"exceptions": basetypes.ListType{
				ElemType: SerializedException_SdkV2{}.Type(ctx),
			},
			"fatal": types.BoolType,
		},
	}
}

// GetExceptions returns the value of the Exceptions field in ErrorDetail_SdkV2 as
// a slice of SerializedException_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *ErrorDetail_SdkV2) GetExceptions(ctx context.Context) ([]SerializedException_SdkV2, bool) {
	if m.Exceptions.IsNull() || m.Exceptions.IsUnknown() {
		return nil, false
	}
	var v []SerializedException_SdkV2
	d := m.Exceptions.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetExceptions sets the value of the Exceptions field in ErrorDetail_SdkV2.
func (m *ErrorDetail_SdkV2) SetExceptions(ctx context.Context, v []SerializedException_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["exceptions"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Exceptions = types.ListValueMust(t, vs)
}

// Configurable event log parameters.
type EventLogSpec_SdkV2 struct {
	// The UC catalog the event log is published under.
	Catalog types.String `tfsdk:"catalog"`
	// The name the event log is published to in UC.
	Name types.String `tfsdk:"name"`
	// The UC schema the event log is published under.
	Schema types.String `tfsdk:"schema"`
}

func (to *EventLogSpec_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from EventLogSpec_SdkV2) {
}

func (to *EventLogSpec_SdkV2) SyncFieldsDuringRead(ctx context.Context, from EventLogSpec_SdkV2) {
}

func (m EventLogSpec_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["catalog"] = attrs["catalog"].SetOptional()
	attrs["name"] = attrs["name"].SetOptional()
	attrs["schema"] = attrs["schema"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in EventLogSpec.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m EventLogSpec_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, EventLogSpec_SdkV2
// only implements ToObjectValue() and Type().
func (m EventLogSpec_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"catalog": m.Catalog,
			"name":    m.Name,
			"schema":  m.Schema,
		})
}

// Type implements basetypes.ObjectValuable.
func (m EventLogSpec_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"catalog": types.StringType,
			"name":    types.StringType,
			"schema":  types.StringType,
		},
	}
}

type FileFilter_SdkV2 struct {
	// Include files with modification times occurring after the specified time.
	// Timestamp format: YYYY-MM-DDTHH:mm:ss (e.g. 2020-06-01T13:00:00) Based on
	// https://spark.apache.org/docs/latest/sql-data-sources-generic-options.html#modification-time-path-filters
	ModifiedAfter types.String `tfsdk:"modified_after"`
	// Include files with modification times occurring before the specified
	// time. Timestamp format: YYYY-MM-DDTHH:mm:ss (e.g. 2020-06-01T13:00:00)
	// Based on
	// https://spark.apache.org/docs/latest/sql-data-sources-generic-options.html#modification-time-path-filters
	ModifiedBefore types.String `tfsdk:"modified_before"`
	// Include files with file names matching the pattern Based on
	// https://spark.apache.org/docs/latest/sql-data-sources-generic-options.html#path-glob-filter
	PathFilter types.String `tfsdk:"path_filter"`
}

func (to *FileFilter_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from FileFilter_SdkV2) {
}

func (to *FileFilter_SdkV2) SyncFieldsDuringRead(ctx context.Context, from FileFilter_SdkV2) {
}

func (m FileFilter_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["modified_after"] = attrs["modified_after"].SetOptional()
	attrs["modified_before"] = attrs["modified_before"].SetOptional()
	attrs["path_filter"] = attrs["path_filter"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in FileFilter.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m FileFilter_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, FileFilter_SdkV2
// only implements ToObjectValue() and Type().
func (m FileFilter_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"modified_after":  m.ModifiedAfter,
			"modified_before": m.ModifiedBefore,
			"path_filter":     m.PathFilter,
		})
}

// Type implements basetypes.ObjectValuable.
func (m FileFilter_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"modified_after":  types.StringType,
			"modified_before": types.StringType,
			"path_filter":     types.StringType,
		},
	}
}

type FileIngestionOptions_SdkV2 struct {
	CorruptRecordColumn types.String `tfsdk:"corrupt_record_column"`
	// Generic options
	FileFilters types.List `tfsdk:"file_filters"`
	// required for TableSpec
	Format types.String `tfsdk:"format"`
	// Format-specific options Based on
	// https://docs.databricks.com/aws/en/ingestion/cloud-object-storage/auto-loader/options#file-format-options
	FormatOptions types.Map `tfsdk:"format_options"`

	IgnoreCorruptFiles types.Bool `tfsdk:"ignore_corrupt_files"`

	InferColumnTypes types.Bool `tfsdk:"infer_column_types"`
	// Column name case sensitivity
	// https://docs.databricks.com/aws/en/ingestion/cloud-object-storage/auto-loader/schema#change-case-sensitive-behavior
	ReaderCaseSensitive types.Bool `tfsdk:"reader_case_sensitive"`

	RescuedDataColumn types.String `tfsdk:"rescued_data_column"`

	SchemaEvolutionMode types.String `tfsdk:"schema_evolution_mode"`
	// Override inferred schema of specific columns Based on
	// https://docs.databricks.com/aws/en/ingestion/cloud-object-storage/auto-loader/schema#override-schema-inference-with-schema-hints
	SchemaHints types.String `tfsdk:"schema_hints"`

	SingleVariantColumn types.String `tfsdk:"single_variant_column"`
}

func (to *FileIngestionOptions_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from FileIngestionOptions_SdkV2) {
	if !from.FileFilters.IsNull() && !from.FileFilters.IsUnknown() && to.FileFilters.IsNull() && len(from.FileFilters.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for FileFilters, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.FileFilters = from.FileFilters
	}
	if !from.FileFilters.IsNull() && !from.FileFilters.IsUnknown() {
		if toFileFilters, ok := to.GetFileFilters(ctx); ok {
			if fromFileFilters, ok := from.GetFileFilters(ctx); ok {
				// Recursively sync the fields of each FileFilters element by position.
				for i := range toFileFilters {
					if i < len(fromFileFilters) {
						toFileFilters[i].SyncFieldsDuringCreateOrUpdate(ctx, fromFileFilters[i])
					}
				}
				to.SetFileFilters(ctx, toFileFilters)
			}
		}
	}
	if !from.FormatOptions.IsNull() && !from.FormatOptions.IsUnknown() && to.FormatOptions.IsNull() && len(from.FormatOptions.Elements()) == 0 {
		// The default representation of an empty map for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty map for FormatOptions, and the deserialized field value is Null,
		// set the resulting resource state to the empty map to match the planned value.
		to.FormatOptions = from.FormatOptions
	}
}

func (to *FileIngestionOptions_SdkV2) SyncFieldsDuringRead(ctx context.Context, from FileIngestionOptions_SdkV2) {
	if !from.FileFilters.IsNull() && !from.FileFilters.IsUnknown() && to.FileFilters.IsNull() && len(from.FileFilters.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for FileFilters, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.FileFilters = from.FileFilters
	}
	if !from.FileFilters.IsNull() && !from.FileFilters.IsUnknown() {
		if toFileFilters, ok := to.GetFileFilters(ctx); ok {
			if fromFileFilters, ok := from.GetFileFilters(ctx); ok {
				for i := range toFileFilters {
					if i < len(fromFileFilters) {
						toFileFilters[i].SyncFieldsDuringRead(ctx, fromFileFilters[i])
					}
				}
				to.SetFileFilters(ctx, toFileFilters)
			}
		}
	}
	if !from.FormatOptions.IsNull() && !from.FormatOptions.IsUnknown() && to.FormatOptions.IsNull() && len(from.FormatOptions.Elements()) == 0 {
		// The default representation of an empty map for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty map for FormatOptions, and the deserialized field value is Null,
		// set the resulting resource state to the empty map to match the planned value.
		to.FormatOptions = from.FormatOptions
	}
}

func (m FileIngestionOptions_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["corrupt_record_column"] = attrs["corrupt_record_column"].SetOptional()
	attrs["file_filters"] = attrs["file_filters"].SetOptional()
	attrs["format"] = attrs["format"].SetOptional()
	attrs["format_options"] = attrs["format_options"].SetOptional()
	attrs["ignore_corrupt_files"] = attrs["ignore_corrupt_files"].SetOptional()
	attrs["infer_column_types"] = attrs["infer_column_types"].SetOptional()
	attrs["reader_case_sensitive"] = attrs["reader_case_sensitive"].SetOptional()
	attrs["rescued_data_column"] = attrs["rescued_data_column"].SetOptional()
	attrs["schema_evolution_mode"] = attrs["schema_evolution_mode"].SetOptional()
	attrs["schema_hints"] = attrs["schema_hints"].SetOptional()
	attrs["single_variant_column"] = attrs["single_variant_column"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in FileIngestionOptions.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m FileIngestionOptions_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"file_filters":   reflect.TypeFor[FileFilter_SdkV2](),
		"format_options": reflect.TypeFor[types.String](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, FileIngestionOptions_SdkV2
// only implements ToObjectValue() and Type().
func (m FileIngestionOptions_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"corrupt_record_column": m.CorruptRecordColumn,
			"file_filters":          m.FileFilters,
			"format":                m.Format,
			"format_options":        m.FormatOptions,
			"ignore_corrupt_files":  m.IgnoreCorruptFiles,
			"infer_column_types":    m.InferColumnTypes,
			"reader_case_sensitive": m.ReaderCaseSensitive,
			"rescued_data_column":   m.RescuedDataColumn,
			"schema_evolution_mode": m.SchemaEvolutionMode,
			"schema_hints":          m.SchemaHints,
			"single_variant_column": m.SingleVariantColumn,
		})
}

// Type implements basetypes.ObjectValuable.
func (m FileIngestionOptions_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"corrupt_record_column": types.StringType,
			"file_filters": basetypes.ListType{
				ElemType: FileFilter_SdkV2{}.Type(ctx),
			},
			"format": types.StringType,
			"format_options": basetypes.MapType{
				ElemType: types.StringType,
			},
			"ignore_corrupt_files":  types.BoolType,
			"infer_column_types":    types.BoolType,
			"reader_case_sensitive": types.BoolType,
			"rescued_data_column":   types.StringType,
			"schema_evolution_mode": types.StringType,
			"schema_hints":          types.StringType,
			"single_variant_column": types.StringType,
		},
	}
}

// GetFileFilters returns the value of the FileFilters field in FileIngestionOptions_SdkV2 as
// a slice of FileFilter_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *FileIngestionOptions_SdkV2) GetFileFilters(ctx context.Context) ([]FileFilter_SdkV2, bool) {
	if m.FileFilters.IsNull() || m.FileFilters.IsUnknown() {
		return nil, false
	}
	var v []FileFilter_SdkV2
	d := m.FileFilters.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetFileFilters sets the value of the FileFilters field in FileIngestionOptions_SdkV2.
func (m *FileIngestionOptions_SdkV2) SetFileFilters(ctx context.Context, v []FileFilter_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["file_filters"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.FileFilters = types.ListValueMust(t, vs)
}

// GetFormatOptions returns the value of the FormatOptions field in FileIngestionOptions_SdkV2 as
// a map of string to types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *FileIngestionOptions_SdkV2) GetFormatOptions(ctx context.Context) (map[string]types.String, bool) {
	if m.FormatOptions.IsNull() || m.FormatOptions.IsUnknown() {
		return nil, false
	}
	var v map[string]types.String
	d := m.FormatOptions.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetFormatOptions sets the value of the FormatOptions field in FileIngestionOptions_SdkV2.
func (m *FileIngestionOptions_SdkV2) SetFormatOptions(ctx context.Context, v map[string]types.String) {
	vs := make(map[string]attr.Value, len(v))
	for k, e := range v {
		vs[k] = e
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["format_options"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.FormatOptions = types.MapValueMust(t, vs)
}

type FileLibrary_SdkV2 struct {
	// The absolute path of the source code.
	Path types.String `tfsdk:"path"`
}

func (to *FileLibrary_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from FileLibrary_SdkV2) {
}

func (to *FileLibrary_SdkV2) SyncFieldsDuringRead(ctx context.Context, from FileLibrary_SdkV2) {
}

func (m FileLibrary_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["path"] = attrs["path"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in FileLibrary.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m FileLibrary_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, FileLibrary_SdkV2
// only implements ToObjectValue() and Type().
func (m FileLibrary_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"path": m.Path,
		})
}

// Type implements basetypes.ObjectValuable.
func (m FileLibrary_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"path": types.StringType,
		},
	}
}

type Filters_SdkV2 struct {
	// Paths to exclude.
	Exclude types.List `tfsdk:"exclude"`
	// Paths to include.
	Include types.List `tfsdk:"include"`
}

func (to *Filters_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from Filters_SdkV2) {
	if !from.Exclude.IsNull() && !from.Exclude.IsUnknown() && to.Exclude.IsNull() && len(from.Exclude.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Exclude, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Exclude = from.Exclude
	}
	if !from.Include.IsNull() && !from.Include.IsUnknown() && to.Include.IsNull() && len(from.Include.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Include, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Include = from.Include
	}
}

func (to *Filters_SdkV2) SyncFieldsDuringRead(ctx context.Context, from Filters_SdkV2) {
	if !from.Exclude.IsNull() && !from.Exclude.IsUnknown() && to.Exclude.IsNull() && len(from.Exclude.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Exclude, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Exclude = from.Exclude
	}
	if !from.Include.IsNull() && !from.Include.IsUnknown() && to.Include.IsNull() && len(from.Include.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Include, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Include = from.Include
	}
}

func (m Filters_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["exclude"] = attrs["exclude"].SetOptional()
	attrs["include"] = attrs["include"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in Filters.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m Filters_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"exclude": reflect.TypeFor[types.String](),
		"include": reflect.TypeFor[types.String](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, Filters_SdkV2
// only implements ToObjectValue() and Type().
func (m Filters_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"exclude": m.Exclude,
			"include": m.Include,
		})
}

// Type implements basetypes.ObjectValuable.
func (m Filters_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"exclude": basetypes.ListType{
				ElemType: types.StringType,
			},
			"include": basetypes.ListType{
				ElemType: types.StringType,
			},
		},
	}
}

// GetExclude returns the value of the Exclude field in Filters_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *Filters_SdkV2) GetExclude(ctx context.Context) ([]types.String, bool) {
	if m.Exclude.IsNull() || m.Exclude.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.Exclude.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetExclude sets the value of the Exclude field in Filters_SdkV2.
func (m *Filters_SdkV2) SetExclude(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["exclude"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Exclude = types.ListValueMust(t, vs)
}

// GetInclude returns the value of the Include field in Filters_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *Filters_SdkV2) GetInclude(ctx context.Context) ([]types.String, bool) {
	if m.Include.IsNull() || m.Include.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.Include.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetInclude sets the value of the Include field in Filters_SdkV2.
func (m *Filters_SdkV2) SetInclude(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["include"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Include = types.ListValueMust(t, vs)
}

// A flow defined by the pipeline.
type Flow_SdkV2 struct {
	// The type of the flow. INCREMENTAL is deprecated and never returned.
	FlowType types.String `tfsdk:"flow_type"`
	// The datasets of this pipeline this flow reads. Reads outside the pipeline
	// are not represented.
	InputDatasets types.List `tfsdk:"input_datasets"`
	// The dataset this flow writes.
	OutputDataset types.String `tfsdk:"output_dataset"`
	// The sink this flow writes.
	OutputSink types.String `tfsdk:"output_sink"`
}

func (to *Flow_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from Flow_SdkV2) {
	if !from.InputDatasets.IsNull() && !from.InputDatasets.IsUnknown() && to.InputDatasets.IsNull() && len(from.InputDatasets.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for InputDatasets, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.InputDatasets = from.InputDatasets
	}
}

func (to *Flow_SdkV2) SyncFieldsDuringRead(ctx context.Context, from Flow_SdkV2) {
	if !from.InputDatasets.IsNull() && !from.InputDatasets.IsUnknown() && to.InputDatasets.IsNull() && len(from.InputDatasets.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for InputDatasets, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.InputDatasets = from.InputDatasets
	}
}

func (m Flow_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["flow_type"] = attrs["flow_type"].SetOptional()
	attrs["input_datasets"] = attrs["input_datasets"].SetOptional()
	attrs["output_dataset"] = attrs["output_dataset"].SetOptional()
	attrs["output_sink"] = attrs["output_sink"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in Flow.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m Flow_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"input_datasets": reflect.TypeFor[types.String](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, Flow_SdkV2
// only implements ToObjectValue() and Type().
func (m Flow_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"flow_type":      m.FlowType,
			"input_datasets": m.InputDatasets,
			"output_dataset": m.OutputDataset,
			"output_sink":    m.OutputSink,
		})
}

// Type implements basetypes.ObjectValuable.
func (m Flow_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"flow_type": types.StringType,
			"input_datasets": basetypes.ListType{
				ElemType: types.StringType,
			},
			"output_dataset": types.StringType,
			"output_sink":    types.StringType,
		},
	}
}

// GetInputDatasets returns the value of the InputDatasets field in Flow_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *Flow_SdkV2) GetInputDatasets(ctx context.Context) ([]types.String, bool) {
	if m.InputDatasets.IsNull() || m.InputDatasets.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.InputDatasets.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetInputDatasets sets the value of the InputDatasets field in Flow_SdkV2.
func (m *Flow_SdkV2) SetInputDatasets(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["input_datasets"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.InputDatasets = types.ListValueMust(t, vs)
}

type GetPipelinePermissionLevelsRequest_SdkV2 struct {
	// The pipeline for which to get or manage permissions.
	PipelineId types.String `tfsdk:"-"`
}

func (to *GetPipelinePermissionLevelsRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from GetPipelinePermissionLevelsRequest_SdkV2) {
}

func (to *GetPipelinePermissionLevelsRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from GetPipelinePermissionLevelsRequest_SdkV2) {
}

func (m GetPipelinePermissionLevelsRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["pipeline_id"] = attrs["pipeline_id"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in GetPipelinePermissionLevelsRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m GetPipelinePermissionLevelsRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, GetPipelinePermissionLevelsRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m GetPipelinePermissionLevelsRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"pipeline_id": m.PipelineId,
		})
}

// Type implements basetypes.ObjectValuable.
func (m GetPipelinePermissionLevelsRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"pipeline_id": types.StringType,
		},
	}
}

type GetPipelinePermissionLevelsResponse_SdkV2 struct {
	// Specific permission levels
	PermissionLevels types.List `tfsdk:"permission_levels"`
}

func (to *GetPipelinePermissionLevelsResponse_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from GetPipelinePermissionLevelsResponse_SdkV2) {
	if !from.PermissionLevels.IsNull() && !from.PermissionLevels.IsUnknown() && to.PermissionLevels.IsNull() && len(from.PermissionLevels.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for PermissionLevels, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.PermissionLevels = from.PermissionLevels
	}
	if !from.PermissionLevels.IsNull() && !from.PermissionLevels.IsUnknown() {
		if toPermissionLevels, ok := to.GetPermissionLevels(ctx); ok {
			if fromPermissionLevels, ok := from.GetPermissionLevels(ctx); ok {
				// Recursively sync the fields of each PermissionLevels element by position.
				for i := range toPermissionLevels {
					if i < len(fromPermissionLevels) {
						toPermissionLevels[i].SyncFieldsDuringCreateOrUpdate(ctx, fromPermissionLevels[i])
					}
				}
				to.SetPermissionLevels(ctx, toPermissionLevels)
			}
		}
	}
}

func (to *GetPipelinePermissionLevelsResponse_SdkV2) SyncFieldsDuringRead(ctx context.Context, from GetPipelinePermissionLevelsResponse_SdkV2) {
	if !from.PermissionLevels.IsNull() && !from.PermissionLevels.IsUnknown() && to.PermissionLevels.IsNull() && len(from.PermissionLevels.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for PermissionLevels, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.PermissionLevels = from.PermissionLevels
	}
	if !from.PermissionLevels.IsNull() && !from.PermissionLevels.IsUnknown() {
		if toPermissionLevels, ok := to.GetPermissionLevels(ctx); ok {
			if fromPermissionLevels, ok := from.GetPermissionLevels(ctx); ok {
				for i := range toPermissionLevels {
					if i < len(fromPermissionLevels) {
						toPermissionLevels[i].SyncFieldsDuringRead(ctx, fromPermissionLevels[i])
					}
				}
				to.SetPermissionLevels(ctx, toPermissionLevels)
			}
		}
	}
}

func (m GetPipelinePermissionLevelsResponse_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["permission_levels"] = attrs["permission_levels"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in GetPipelinePermissionLevelsResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m GetPipelinePermissionLevelsResponse_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"permission_levels": reflect.TypeFor[PipelinePermissionsDescription_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, GetPipelinePermissionLevelsResponse_SdkV2
// only implements ToObjectValue() and Type().
func (m GetPipelinePermissionLevelsResponse_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"permission_levels": m.PermissionLevels,
		})
}

// Type implements basetypes.ObjectValuable.
func (m GetPipelinePermissionLevelsResponse_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"permission_levels": basetypes.ListType{
				ElemType: PipelinePermissionsDescription_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetPermissionLevels returns the value of the PermissionLevels field in GetPipelinePermissionLevelsResponse_SdkV2 as
// a slice of PipelinePermissionsDescription_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *GetPipelinePermissionLevelsResponse_SdkV2) GetPermissionLevels(ctx context.Context) ([]PipelinePermissionsDescription_SdkV2, bool) {
	if m.PermissionLevels.IsNull() || m.PermissionLevels.IsUnknown() {
		return nil, false
	}
	var v []PipelinePermissionsDescription_SdkV2
	d := m.PermissionLevels.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetPermissionLevels sets the value of the PermissionLevels field in GetPipelinePermissionLevelsResponse_SdkV2.
func (m *GetPipelinePermissionLevelsResponse_SdkV2) SetPermissionLevels(ctx context.Context, v []PipelinePermissionsDescription_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["permission_levels"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.PermissionLevels = types.ListValueMust(t, vs)
}

type GetPipelinePermissionsRequest_SdkV2 struct {
	// The pipeline for which to get or manage permissions.
	PipelineId types.String `tfsdk:"-"`
}

func (to *GetPipelinePermissionsRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from GetPipelinePermissionsRequest_SdkV2) {
}

func (to *GetPipelinePermissionsRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from GetPipelinePermissionsRequest_SdkV2) {
}

func (m GetPipelinePermissionsRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["pipeline_id"] = attrs["pipeline_id"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in GetPipelinePermissionsRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m GetPipelinePermissionsRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, GetPipelinePermissionsRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m GetPipelinePermissionsRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"pipeline_id": m.PipelineId,
		})
}

// Type implements basetypes.ObjectValuable.
func (m GetPipelinePermissionsRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"pipeline_id": types.StringType,
		},
	}
}

type GetPipelineRequest_SdkV2 struct {
	// The ID of the pipeline.
	PipelineId types.String `tfsdk:"-"`
}

func (to *GetPipelineRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from GetPipelineRequest_SdkV2) {
}

func (to *GetPipelineRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from GetPipelineRequest_SdkV2) {
}

func (m GetPipelineRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["pipeline_id"] = attrs["pipeline_id"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in GetPipelineRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m GetPipelineRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, GetPipelineRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m GetPipelineRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"pipeline_id": m.PipelineId,
		})
}

// Type implements basetypes.ObjectValuable.
func (m GetPipelineRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"pipeline_id": types.StringType,
		},
	}
}

type GetPipelineResponse_SdkV2 struct {
	// An optional message detailing the cause of the pipeline state.
	Cause types.String `tfsdk:"cause"`
	// The ID of the cluster that the pipeline is running on.
	ClusterId types.String `tfsdk:"cluster_id"`
	// The username of the pipeline creator.
	CreatorUserName types.String `tfsdk:"creator_user_name"`
	// Serverless budget policy ID of this pipeline.
	EffectiveBudgetPolicyId types.String `tfsdk:"effective_budget_policy_id"`
	// Publishing mode of the pipeline
	EffectivePublishingMode types.String `tfsdk:"effective_publishing_mode"`
	// Serverless compute ID resolved for the pipeline. For the equivalent
	// compute policy ID, use effective_compute_policy_id.
	EffectiveServerlessComputeId types.String `tfsdk:"effective_serverless_compute_id"`
	// The health of a pipeline.
	Health types.String `tfsdk:"health"`
	// The last time the pipeline settings were modified or created.
	LastModified types.Int64 `tfsdk:"last_modified"`
	// Status of the latest updates for the pipeline. Ordered with the newest
	// update first.
	LatestUpdates types.List `tfsdk:"latest_updates"`
	// A human friendly identifier for the pipeline, taken from the `spec`.
	Name types.String `tfsdk:"name"`
	// Key/value map of default parameters to use for pipeline execution.
	// Maximum total size: 10k characters (JSON format)
	Parameters types.Map `tfsdk:"parameters"`
	// The ID of the pipeline.
	PipelineId types.String `tfsdk:"pipeline_id"`
	// The user or service principal that the pipeline runs as, if specified in
	// the request. This field indicates the explicit configuration of `run_as`
	// for the pipeline. To find the value in all cases, explicit or implicit,
	// use `run_as_user_name`.
	RunAs types.List `tfsdk:"run_as"`
	// Username of the user that the pipeline will run on behalf of.
	RunAsUserName types.String `tfsdk:"run_as_user_name"`
	// The pipeline specification. This field is not returned when called by
	// `ListPipelines`.
	Spec types.List `tfsdk:"spec"`
	// The pipeline state.
	State types.String `tfsdk:"state"`
}

func (to *GetPipelineResponse_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from GetPipelineResponse_SdkV2) {
	if !from.LatestUpdates.IsNull() && !from.LatestUpdates.IsUnknown() && to.LatestUpdates.IsNull() && len(from.LatestUpdates.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for LatestUpdates, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.LatestUpdates = from.LatestUpdates
	}
	if !from.LatestUpdates.IsNull() && !from.LatestUpdates.IsUnknown() {
		if toLatestUpdates, ok := to.GetLatestUpdates(ctx); ok {
			if fromLatestUpdates, ok := from.GetLatestUpdates(ctx); ok {
				// Recursively sync the fields of each LatestUpdates element by position.
				for i := range toLatestUpdates {
					if i < len(fromLatestUpdates) {
						toLatestUpdates[i].SyncFieldsDuringCreateOrUpdate(ctx, fromLatestUpdates[i])
					}
				}
				to.SetLatestUpdates(ctx, toLatestUpdates)
			}
		}
	}
	if !from.Parameters.IsNull() && !from.Parameters.IsUnknown() && to.Parameters.IsNull() && len(from.Parameters.Elements()) == 0 {
		// The default representation of an empty map for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty map for Parameters, and the deserialized field value is Null,
		// set the resulting resource state to the empty map to match the planned value.
		to.Parameters = from.Parameters
	}
	if !from.RunAs.IsNull() && !from.RunAs.IsUnknown() {
		if toRunAs, ok := to.GetRunAs(ctx); ok {
			if fromRunAs, ok := from.GetRunAs(ctx); ok {
				// Recursively sync the fields of RunAs
				toRunAs.SyncFieldsDuringCreateOrUpdate(ctx, fromRunAs)
				to.SetRunAs(ctx, toRunAs)
			}
		}
	}
	if !from.Spec.IsNull() && !from.Spec.IsUnknown() {
		if toSpec, ok := to.GetSpec(ctx); ok {
			if fromSpec, ok := from.GetSpec(ctx); ok {
				// Recursively sync the fields of Spec
				toSpec.SyncFieldsDuringCreateOrUpdate(ctx, fromSpec)
				to.SetSpec(ctx, toSpec)
			}
		}
	}
}

func (to *GetPipelineResponse_SdkV2) SyncFieldsDuringRead(ctx context.Context, from GetPipelineResponse_SdkV2) {
	if !from.LatestUpdates.IsNull() && !from.LatestUpdates.IsUnknown() && to.LatestUpdates.IsNull() && len(from.LatestUpdates.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for LatestUpdates, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.LatestUpdates = from.LatestUpdates
	}
	if !from.LatestUpdates.IsNull() && !from.LatestUpdates.IsUnknown() {
		if toLatestUpdates, ok := to.GetLatestUpdates(ctx); ok {
			if fromLatestUpdates, ok := from.GetLatestUpdates(ctx); ok {
				for i := range toLatestUpdates {
					if i < len(fromLatestUpdates) {
						toLatestUpdates[i].SyncFieldsDuringRead(ctx, fromLatestUpdates[i])
					}
				}
				to.SetLatestUpdates(ctx, toLatestUpdates)
			}
		}
	}
	if !from.Parameters.IsNull() && !from.Parameters.IsUnknown() && to.Parameters.IsNull() && len(from.Parameters.Elements()) == 0 {
		// The default representation of an empty map for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty map for Parameters, and the deserialized field value is Null,
		// set the resulting resource state to the empty map to match the planned value.
		to.Parameters = from.Parameters
	}
	if !from.RunAs.IsNull() && !from.RunAs.IsUnknown() {
		if toRunAs, ok := to.GetRunAs(ctx); ok {
			if fromRunAs, ok := from.GetRunAs(ctx); ok {
				toRunAs.SyncFieldsDuringRead(ctx, fromRunAs)
				to.SetRunAs(ctx, toRunAs)
			}
		}
	}
	if !from.Spec.IsNull() && !from.Spec.IsUnknown() {
		if toSpec, ok := to.GetSpec(ctx); ok {
			if fromSpec, ok := from.GetSpec(ctx); ok {
				toSpec.SyncFieldsDuringRead(ctx, fromSpec)
				to.SetSpec(ctx, toSpec)
			}
		}
	}
}

func (m GetPipelineResponse_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["cause"] = attrs["cause"].SetOptional()
	attrs["cluster_id"] = attrs["cluster_id"].SetOptional()
	attrs["creator_user_name"] = attrs["creator_user_name"].SetOptional()
	attrs["effective_budget_policy_id"] = attrs["effective_budget_policy_id"].SetOptional()
	attrs["effective_publishing_mode"] = attrs["effective_publishing_mode"].SetOptional()
	attrs["effective_serverless_compute_id"] = attrs["effective_serverless_compute_id"].SetOptional()
	attrs["health"] = attrs["health"].SetOptional()
	attrs["last_modified"] = attrs["last_modified"].SetOptional()
	attrs["latest_updates"] = attrs["latest_updates"].SetOptional()
	attrs["name"] = attrs["name"].SetOptional()
	attrs["parameters"] = attrs["parameters"].SetOptional()
	attrs["pipeline_id"] = attrs["pipeline_id"].SetOptional()
	attrs["run_as"] = attrs["run_as"].SetOptional()
	attrs["run_as"] = attrs["run_as"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["run_as_user_name"] = attrs["run_as_user_name"].SetOptional()
	attrs["spec"] = attrs["spec"].SetOptional()
	attrs["spec"] = attrs["spec"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["state"] = attrs["state"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in GetPipelineResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m GetPipelineResponse_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"latest_updates": reflect.TypeFor[UpdateStateInfo_SdkV2](),
		"parameters":     reflect.TypeFor[types.String](),
		"run_as":         reflect.TypeFor[RunAs_SdkV2](),
		"spec":           reflect.TypeFor[PipelineSpec_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, GetPipelineResponse_SdkV2
// only implements ToObjectValue() and Type().
func (m GetPipelineResponse_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"cause":                           m.Cause,
			"cluster_id":                      m.ClusterId,
			"creator_user_name":               m.CreatorUserName,
			"effective_budget_policy_id":      m.EffectiveBudgetPolicyId,
			"effective_publishing_mode":       m.EffectivePublishingMode,
			"effective_serverless_compute_id": m.EffectiveServerlessComputeId,
			"health":                          m.Health,
			"last_modified":                   m.LastModified,
			"latest_updates":                  m.LatestUpdates,
			"name":                            m.Name,
			"parameters":                      m.Parameters,
			"pipeline_id":                     m.PipelineId,
			"run_as":                          m.RunAs,
			"run_as_user_name":                m.RunAsUserName,
			"spec":                            m.Spec,
			"state":                           m.State,
		})
}

// Type implements basetypes.ObjectValuable.
func (m GetPipelineResponse_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"cause":                           types.StringType,
			"cluster_id":                      types.StringType,
			"creator_user_name":               types.StringType,
			"effective_budget_policy_id":      types.StringType,
			"effective_publishing_mode":       types.StringType,
			"effective_serverless_compute_id": types.StringType,
			"health":                          types.StringType,
			"last_modified":                   types.Int64Type,
			"latest_updates": basetypes.ListType{
				ElemType: UpdateStateInfo_SdkV2{}.Type(ctx),
			},
			"name": types.StringType,
			"parameters": basetypes.MapType{
				ElemType: types.StringType,
			},
			"pipeline_id": types.StringType,
			"run_as": basetypes.ListType{
				ElemType: RunAs_SdkV2{}.Type(ctx),
			},
			"run_as_user_name": types.StringType,
			"spec": basetypes.ListType{
				ElemType: PipelineSpec_SdkV2{}.Type(ctx),
			},
			"state": types.StringType,
		},
	}
}

// GetLatestUpdates returns the value of the LatestUpdates field in GetPipelineResponse_SdkV2 as
// a slice of UpdateStateInfo_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *GetPipelineResponse_SdkV2) GetLatestUpdates(ctx context.Context) ([]UpdateStateInfo_SdkV2, bool) {
	if m.LatestUpdates.IsNull() || m.LatestUpdates.IsUnknown() {
		return nil, false
	}
	var v []UpdateStateInfo_SdkV2
	d := m.LatestUpdates.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetLatestUpdates sets the value of the LatestUpdates field in GetPipelineResponse_SdkV2.
func (m *GetPipelineResponse_SdkV2) SetLatestUpdates(ctx context.Context, v []UpdateStateInfo_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["latest_updates"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.LatestUpdates = types.ListValueMust(t, vs)
}

// GetParameters returns the value of the Parameters field in GetPipelineResponse_SdkV2 as
// a map of string to types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *GetPipelineResponse_SdkV2) GetParameters(ctx context.Context) (map[string]types.String, bool) {
	if m.Parameters.IsNull() || m.Parameters.IsUnknown() {
		return nil, false
	}
	var v map[string]types.String
	d := m.Parameters.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetParameters sets the value of the Parameters field in GetPipelineResponse_SdkV2.
func (m *GetPipelineResponse_SdkV2) SetParameters(ctx context.Context, v map[string]types.String) {
	vs := make(map[string]attr.Value, len(v))
	for k, e := range v {
		vs[k] = e
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["parameters"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Parameters = types.MapValueMust(t, vs)
}

// GetRunAs returns the value of the RunAs field in GetPipelineResponse_SdkV2 as
// a RunAs_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *GetPipelineResponse_SdkV2) GetRunAs(ctx context.Context) (RunAs_SdkV2, bool) {
	var e RunAs_SdkV2
	if m.RunAs.IsNull() || m.RunAs.IsUnknown() {
		return e, false
	}
	var v []RunAs_SdkV2
	d := m.RunAs.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetRunAs sets the value of the RunAs field in GetPipelineResponse_SdkV2.
func (m *GetPipelineResponse_SdkV2) SetRunAs(ctx context.Context, v RunAs_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["run_as"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.RunAs = types.ListValueMust(t, vs)
}

// GetSpec returns the value of the Spec field in GetPipelineResponse_SdkV2 as
// a PipelineSpec_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *GetPipelineResponse_SdkV2) GetSpec(ctx context.Context) (PipelineSpec_SdkV2, bool) {
	var e PipelineSpec_SdkV2
	if m.Spec.IsNull() || m.Spec.IsUnknown() {
		return e, false
	}
	var v []PipelineSpec_SdkV2
	d := m.Spec.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetSpec sets the value of the Spec field in GetPipelineResponse_SdkV2.
func (m *GetPipelineResponse_SdkV2) SetSpec(ctx context.Context, v PipelineSpec_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["spec"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Spec = types.ListValueMust(t, vs)
}

type GetUpdateRequest_SdkV2 struct {
	// The ID of the pipeline.
	PipelineId types.String `tfsdk:"-"`
	// The ID of the update.
	UpdateId types.String `tfsdk:"-"`
}

func (to *GetUpdateRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from GetUpdateRequest_SdkV2) {
}

func (to *GetUpdateRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from GetUpdateRequest_SdkV2) {
}

func (m GetUpdateRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["pipeline_id"] = attrs["pipeline_id"].SetRequired()
	attrs["update_id"] = attrs["update_id"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in GetUpdateRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m GetUpdateRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, GetUpdateRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m GetUpdateRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"pipeline_id": m.PipelineId,
			"update_id":   m.UpdateId,
		})
}

// Type implements basetypes.ObjectValuable.
func (m GetUpdateRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"pipeline_id": types.StringType,
			"update_id":   types.StringType,
		},
	}
}

type GetUpdateResponse_SdkV2 struct {
	// The current update info.
	Update types.List `tfsdk:"update"`
}

func (to *GetUpdateResponse_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from GetUpdateResponse_SdkV2) {
	if !from.Update.IsNull() && !from.Update.IsUnknown() {
		if toUpdate, ok := to.GetUpdate(ctx); ok {
			if fromUpdate, ok := from.GetUpdate(ctx); ok {
				// Recursively sync the fields of Update
				toUpdate.SyncFieldsDuringCreateOrUpdate(ctx, fromUpdate)
				to.SetUpdate(ctx, toUpdate)
			}
		}
	}
}

func (to *GetUpdateResponse_SdkV2) SyncFieldsDuringRead(ctx context.Context, from GetUpdateResponse_SdkV2) {
	if !from.Update.IsNull() && !from.Update.IsUnknown() {
		if toUpdate, ok := to.GetUpdate(ctx); ok {
			if fromUpdate, ok := from.GetUpdate(ctx); ok {
				toUpdate.SyncFieldsDuringRead(ctx, fromUpdate)
				to.SetUpdate(ctx, toUpdate)
			}
		}
	}
}

func (m GetUpdateResponse_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["update"] = attrs["update"].SetOptional()
	attrs["update"] = attrs["update"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in GetUpdateResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m GetUpdateResponse_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"update": reflect.TypeFor[UpdateInfo_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, GetUpdateResponse_SdkV2
// only implements ToObjectValue() and Type().
func (m GetUpdateResponse_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"update": m.Update,
		})
}

// Type implements basetypes.ObjectValuable.
func (m GetUpdateResponse_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"update": basetypes.ListType{
				ElemType: UpdateInfo_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetUpdate returns the value of the Update field in GetUpdateResponse_SdkV2 as
// a UpdateInfo_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *GetUpdateResponse_SdkV2) GetUpdate(ctx context.Context) (UpdateInfo_SdkV2, bool) {
	var e UpdateInfo_SdkV2
	if m.Update.IsNull() || m.Update.IsUnknown() {
		return e, false
	}
	var v []UpdateInfo_SdkV2
	d := m.Update.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetUpdate sets the value of the Update field in GetUpdateResponse_SdkV2.
func (m *GetUpdateResponse_SdkV2) SetUpdate(ctx context.Context, v UpdateInfo_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["update"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Update = types.ListValueMust(t, vs)
}

type GoogleAdsConfig_SdkV2 struct {
	// (Required) Manager Account ID (also called MCC Account ID) used to list
	// and access customer accounts under this manager account. This is required
	// for fetching the list of customer accounts during source selection. If
	// the same field is also set in the object-level GoogleAdsOptions
	// (connector_options), the object-level value takes precedence over this
	// top-level config.
	ManagerAccountId types.String `tfsdk:"manager_account_id"`
}

func (to *GoogleAdsConfig_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from GoogleAdsConfig_SdkV2) {
}

func (to *GoogleAdsConfig_SdkV2) SyncFieldsDuringRead(ctx context.Context, from GoogleAdsConfig_SdkV2) {
}

func (m GoogleAdsConfig_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["manager_account_id"] = attrs["manager_account_id"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in GoogleAdsConfig.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m GoogleAdsConfig_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, GoogleAdsConfig_SdkV2
// only implements ToObjectValue() and Type().
func (m GoogleAdsConfig_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"manager_account_id": m.ManagerAccountId,
		})
}

// Type implements basetypes.ObjectValuable.
func (m GoogleAdsConfig_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"manager_account_id": types.StringType,
		},
	}
}

// User-defined custom report for the Google Ads connector. Mirrors the resource
// + fields + segments + metrics model that Google Ads GAQL exposes. The
// customer account this report runs against is supplied by the source schema
// (namespace), not by this message. The whole message is gated by the parent
// GoogleAdsOptions.custom_report_options stage; per-field stage annotations are
// intentionally omitted. Only supported on table-type objects: a custom report
// requires a destination table, so it cannot be specified at the schema/source
// level.
type GoogleAdsCustomReportOptions_SdkV2 struct {
	// (Optional) Metric fields to select (e.g. "metrics.clicks",
	// "metrics.cost_micros"). Multiple values are joined into the GAQL SELECT
	// clause.
	Metrics types.List `tfsdk:"metrics"`
	// (Required) Google Ads resource to query (e.g. "ad_group_ad",
	// "keyword_view", "search_term_view"). Must be a resource that has metrics.
	// Values are validated against Google Ads' field-service catalog at
	// pipeline plan time.
	Resource types.String `tfsdk:"resource"`
	// (Optional) Resource fields to select, in fully-qualified GAQL form (e.g.
	// "ad_group_ad.ad.id", "ad_group_ad.status"). Multiple values are joined
	// into the GAQL SELECT clause.
	ResourceFields types.List `tfsdk:"resource_fields"`
	// (Optional) Segment fields to select (e.g. "segments.date",
	// "segments.device"). Must include at least one of segments.date,
	// segments.week, or segments.month — that segment is used as the
	// incremental cursor for the table.
	Segments types.List `tfsdk:"segments"`
}

func (to *GoogleAdsCustomReportOptions_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from GoogleAdsCustomReportOptions_SdkV2) {
	if !from.Metrics.IsNull() && !from.Metrics.IsUnknown() && to.Metrics.IsNull() && len(from.Metrics.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Metrics, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Metrics = from.Metrics
	}
	if !from.ResourceFields.IsNull() && !from.ResourceFields.IsUnknown() && to.ResourceFields.IsNull() && len(from.ResourceFields.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for ResourceFields, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.ResourceFields = from.ResourceFields
	}
	if !from.Segments.IsNull() && !from.Segments.IsUnknown() && to.Segments.IsNull() && len(from.Segments.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Segments, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Segments = from.Segments
	}
}

func (to *GoogleAdsCustomReportOptions_SdkV2) SyncFieldsDuringRead(ctx context.Context, from GoogleAdsCustomReportOptions_SdkV2) {
	if !from.Metrics.IsNull() && !from.Metrics.IsUnknown() && to.Metrics.IsNull() && len(from.Metrics.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Metrics, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Metrics = from.Metrics
	}
	if !from.ResourceFields.IsNull() && !from.ResourceFields.IsUnknown() && to.ResourceFields.IsNull() && len(from.ResourceFields.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for ResourceFields, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.ResourceFields = from.ResourceFields
	}
	if !from.Segments.IsNull() && !from.Segments.IsUnknown() && to.Segments.IsNull() && len(from.Segments.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Segments, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Segments = from.Segments
	}
}

func (m GoogleAdsCustomReportOptions_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["metrics"] = attrs["metrics"].SetOptional()
	attrs["resource"] = attrs["resource"].SetRequired()
	attrs["resource_fields"] = attrs["resource_fields"].SetOptional()
	attrs["segments"] = attrs["segments"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in GoogleAdsCustomReportOptions.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m GoogleAdsCustomReportOptions_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"metrics":         reflect.TypeFor[types.String](),
		"resource_fields": reflect.TypeFor[types.String](),
		"segments":        reflect.TypeFor[types.String](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, GoogleAdsCustomReportOptions_SdkV2
// only implements ToObjectValue() and Type().
func (m GoogleAdsCustomReportOptions_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"metrics":         m.Metrics,
			"resource":        m.Resource,
			"resource_fields": m.ResourceFields,
			"segments":        m.Segments,
		})
}

// Type implements basetypes.ObjectValuable.
func (m GoogleAdsCustomReportOptions_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"metrics": basetypes.ListType{
				ElemType: types.StringType,
			},
			"resource": types.StringType,
			"resource_fields": basetypes.ListType{
				ElemType: types.StringType,
			},
			"segments": basetypes.ListType{
				ElemType: types.StringType,
			},
		},
	}
}

// GetMetrics returns the value of the Metrics field in GoogleAdsCustomReportOptions_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *GoogleAdsCustomReportOptions_SdkV2) GetMetrics(ctx context.Context) ([]types.String, bool) {
	if m.Metrics.IsNull() || m.Metrics.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.Metrics.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetMetrics sets the value of the Metrics field in GoogleAdsCustomReportOptions_SdkV2.
func (m *GoogleAdsCustomReportOptions_SdkV2) SetMetrics(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["metrics"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Metrics = types.ListValueMust(t, vs)
}

// GetResourceFields returns the value of the ResourceFields field in GoogleAdsCustomReportOptions_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *GoogleAdsCustomReportOptions_SdkV2) GetResourceFields(ctx context.Context) ([]types.String, bool) {
	if m.ResourceFields.IsNull() || m.ResourceFields.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.ResourceFields.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetResourceFields sets the value of the ResourceFields field in GoogleAdsCustomReportOptions_SdkV2.
func (m *GoogleAdsCustomReportOptions_SdkV2) SetResourceFields(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["resource_fields"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.ResourceFields = types.ListValueMust(t, vs)
}

// GetSegments returns the value of the Segments field in GoogleAdsCustomReportOptions_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *GoogleAdsCustomReportOptions_SdkV2) GetSegments(ctx context.Context) ([]types.String, bool) {
	if m.Segments.IsNull() || m.Segments.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.Segments.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetSegments sets the value of the Segments field in GoogleAdsCustomReportOptions_SdkV2.
func (m *GoogleAdsCustomReportOptions_SdkV2) SetSegments(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["segments"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Segments = types.ListValueMust(t, vs)
}

// Google Ads specific options for ingestion (object-level). When set, these
// values override the corresponding fields in GoogleAdsConfig
// (source_configurations).
type GoogleAdsOptions_SdkV2 struct {
	// (Optional) Custom report definition. When set, the table is treated as a
	// user-defined Google Ads custom report: the connector synthesizes a GAQL
	// query from the resource, fields, segments, and metrics specified here.
	// When unset, the table must match one of the connector's prebuilt sources.
	CustomReportOptions types.List `tfsdk:"custom_report_options"`
	// (Optional) Number of days to look back for report tables to capture
	// late-arriving data. If not specified, defaults to 30 days.
	LookbackWindowDays types.Int64 `tfsdk:"lookback_window_days"`
	// (Optional at this level) Manager Account ID (also called MCC Account ID)
	// used to list and access customer accounts under this manager account.
	// Overrides GoogleAdsConfig.manager_account_id from source_configurations
	// when set.
	ManagerAccountId types.String `tfsdk:"manager_account_id"`
	// (Optional) Start date for the initial sync of report tables in YYYY-MM-DD
	// format. This determines the earliest date from which to sync historical
	// data. If not specified, defaults to 2 years of historical data.
	SyncStartDate types.String `tfsdk:"sync_start_date"`
}

func (to *GoogleAdsOptions_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from GoogleAdsOptions_SdkV2) {
	if !from.CustomReportOptions.IsNull() && !from.CustomReportOptions.IsUnknown() {
		if toCustomReportOptions, ok := to.GetCustomReportOptions(ctx); ok {
			if fromCustomReportOptions, ok := from.GetCustomReportOptions(ctx); ok {
				// Recursively sync the fields of CustomReportOptions
				toCustomReportOptions.SyncFieldsDuringCreateOrUpdate(ctx, fromCustomReportOptions)
				to.SetCustomReportOptions(ctx, toCustomReportOptions)
			}
		}
	}
}

func (to *GoogleAdsOptions_SdkV2) SyncFieldsDuringRead(ctx context.Context, from GoogleAdsOptions_SdkV2) {
	if !from.CustomReportOptions.IsNull() && !from.CustomReportOptions.IsUnknown() {
		if toCustomReportOptions, ok := to.GetCustomReportOptions(ctx); ok {
			if fromCustomReportOptions, ok := from.GetCustomReportOptions(ctx); ok {
				toCustomReportOptions.SyncFieldsDuringRead(ctx, fromCustomReportOptions)
				to.SetCustomReportOptions(ctx, toCustomReportOptions)
			}
		}
	}
}

func (m GoogleAdsOptions_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["custom_report_options"] = attrs["custom_report_options"].SetOptional()
	attrs["custom_report_options"] = attrs["custom_report_options"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["lookback_window_days"] = attrs["lookback_window_days"].SetOptional()
	attrs["manager_account_id"] = attrs["manager_account_id"].SetRequired()
	attrs["sync_start_date"] = attrs["sync_start_date"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in GoogleAdsOptions.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m GoogleAdsOptions_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"custom_report_options": reflect.TypeFor[GoogleAdsCustomReportOptions_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, GoogleAdsOptions_SdkV2
// only implements ToObjectValue() and Type().
func (m GoogleAdsOptions_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"custom_report_options": m.CustomReportOptions,
			"lookback_window_days":  m.LookbackWindowDays,
			"manager_account_id":    m.ManagerAccountId,
			"sync_start_date":       m.SyncStartDate,
		})
}

// Type implements basetypes.ObjectValuable.
func (m GoogleAdsOptions_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"custom_report_options": basetypes.ListType{
				ElemType: GoogleAdsCustomReportOptions_SdkV2{}.Type(ctx),
			},
			"lookback_window_days": types.Int64Type,
			"manager_account_id":   types.StringType,
			"sync_start_date":      types.StringType,
		},
	}
}

// GetCustomReportOptions returns the value of the CustomReportOptions field in GoogleAdsOptions_SdkV2 as
// a GoogleAdsCustomReportOptions_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *GoogleAdsOptions_SdkV2) GetCustomReportOptions(ctx context.Context) (GoogleAdsCustomReportOptions_SdkV2, bool) {
	var e GoogleAdsCustomReportOptions_SdkV2
	if m.CustomReportOptions.IsNull() || m.CustomReportOptions.IsUnknown() {
		return e, false
	}
	var v []GoogleAdsCustomReportOptions_SdkV2
	d := m.CustomReportOptions.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetCustomReportOptions sets the value of the CustomReportOptions field in GoogleAdsOptions_SdkV2.
func (m *GoogleAdsOptions_SdkV2) SetCustomReportOptions(ctx context.Context, v GoogleAdsCustomReportOptions_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["custom_report_options"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.CustomReportOptions = types.ListValueMust(t, vs)
}

type GoogleDriveOptions_SdkV2 struct {
	EntityType types.String `tfsdk:"entity_type"`

	FileIngestionOptions types.List `tfsdk:"file_ingestion_options"`
	// Google Drive URL.
	Url types.String `tfsdk:"url"`
}

func (to *GoogleDriveOptions_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from GoogleDriveOptions_SdkV2) {
	if !from.FileIngestionOptions.IsNull() && !from.FileIngestionOptions.IsUnknown() {
		if toFileIngestionOptions, ok := to.GetFileIngestionOptions(ctx); ok {
			if fromFileIngestionOptions, ok := from.GetFileIngestionOptions(ctx); ok {
				// Recursively sync the fields of FileIngestionOptions
				toFileIngestionOptions.SyncFieldsDuringCreateOrUpdate(ctx, fromFileIngestionOptions)
				to.SetFileIngestionOptions(ctx, toFileIngestionOptions)
			}
		}
	}
}

func (to *GoogleDriveOptions_SdkV2) SyncFieldsDuringRead(ctx context.Context, from GoogleDriveOptions_SdkV2) {
	if !from.FileIngestionOptions.IsNull() && !from.FileIngestionOptions.IsUnknown() {
		if toFileIngestionOptions, ok := to.GetFileIngestionOptions(ctx); ok {
			if fromFileIngestionOptions, ok := from.GetFileIngestionOptions(ctx); ok {
				toFileIngestionOptions.SyncFieldsDuringRead(ctx, fromFileIngestionOptions)
				to.SetFileIngestionOptions(ctx, toFileIngestionOptions)
			}
		}
	}
}

func (m GoogleDriveOptions_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["entity_type"] = attrs["entity_type"].SetOptional()
	attrs["file_ingestion_options"] = attrs["file_ingestion_options"].SetOptional()
	attrs["file_ingestion_options"] = attrs["file_ingestion_options"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["url"] = attrs["url"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in GoogleDriveOptions.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m GoogleDriveOptions_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"file_ingestion_options": reflect.TypeFor[FileIngestionOptions_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, GoogleDriveOptions_SdkV2
// only implements ToObjectValue() and Type().
func (m GoogleDriveOptions_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"entity_type":            m.EntityType,
			"file_ingestion_options": m.FileIngestionOptions,
			"url":                    m.Url,
		})
}

// Type implements basetypes.ObjectValuable.
func (m GoogleDriveOptions_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"entity_type": types.StringType,
			"file_ingestion_options": basetypes.ListType{
				ElemType: FileIngestionOptions_SdkV2{}.Type(ctx),
			},
			"url": types.StringType,
		},
	}
}

// GetFileIngestionOptions returns the value of the FileIngestionOptions field in GoogleDriveOptions_SdkV2 as
// a FileIngestionOptions_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *GoogleDriveOptions_SdkV2) GetFileIngestionOptions(ctx context.Context) (FileIngestionOptions_SdkV2, bool) {
	var e FileIngestionOptions_SdkV2
	if m.FileIngestionOptions.IsNull() || m.FileIngestionOptions.IsUnknown() {
		return e, false
	}
	var v []FileIngestionOptions_SdkV2
	d := m.FileIngestionOptions.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetFileIngestionOptions sets the value of the FileIngestionOptions field in GoogleDriveOptions_SdkV2.
func (m *GoogleDriveOptions_SdkV2) SetFileIngestionOptions(ctx context.Context, v FileIngestionOptions_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["file_ingestion_options"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.FileIngestionOptions = types.ListValueMust(t, vs)
}

// One element of a pipeline update's graph: a dataset, sink or flow.
type GraphElement_SdkV2 struct {
	// Set when the element is a dataset defined by the pipeline; see
	// Dataset.dataset_type.
	Dataset types.List `tfsdk:"dataset"`
	// Set when the element is a flow: a query that reads data and writes to one
	// dataset or sink. Every flow is returned as an element, including the flow
	// that defines a materialized view or view.
	Flow types.List `tfsdk:"flow"`
	// Always set. Fully qualified and unquoted, e.g. `main.sales.orders`, when
	// the pipeline qualifies the element. Unique among elements of the same
	// kind.
	Identifier types.String `tfsdk:"identifier"`
	// Set when the element is a sink: an external destination written by the
	// pipeline, such as a Kafka topic or Delta table.
	Sink types.List `tfsdk:"sink"`
}

func (to *GraphElement_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from GraphElement_SdkV2) {
	if !from.Dataset.IsNull() && !from.Dataset.IsUnknown() {
		if toDataset, ok := to.GetDataset(ctx); ok {
			if fromDataset, ok := from.GetDataset(ctx); ok {
				// Recursively sync the fields of Dataset
				toDataset.SyncFieldsDuringCreateOrUpdate(ctx, fromDataset)
				to.SetDataset(ctx, toDataset)
			}
		}
	}
	if !from.Flow.IsNull() && !from.Flow.IsUnknown() {
		if toFlow, ok := to.GetFlow(ctx); ok {
			if fromFlow, ok := from.GetFlow(ctx); ok {
				// Recursively sync the fields of Flow
				toFlow.SyncFieldsDuringCreateOrUpdate(ctx, fromFlow)
				to.SetFlow(ctx, toFlow)
			}
		}
	}
	if !from.Sink.IsNull() && !from.Sink.IsUnknown() {
		if toSink, ok := to.GetSink(ctx); ok {
			if fromSink, ok := from.GetSink(ctx); ok {
				// Recursively sync the fields of Sink
				toSink.SyncFieldsDuringCreateOrUpdate(ctx, fromSink)
				to.SetSink(ctx, toSink)
			}
		}
	}
}

func (to *GraphElement_SdkV2) SyncFieldsDuringRead(ctx context.Context, from GraphElement_SdkV2) {
	if !from.Dataset.IsNull() && !from.Dataset.IsUnknown() {
		if toDataset, ok := to.GetDataset(ctx); ok {
			if fromDataset, ok := from.GetDataset(ctx); ok {
				toDataset.SyncFieldsDuringRead(ctx, fromDataset)
				to.SetDataset(ctx, toDataset)
			}
		}
	}
	if !from.Flow.IsNull() && !from.Flow.IsUnknown() {
		if toFlow, ok := to.GetFlow(ctx); ok {
			if fromFlow, ok := from.GetFlow(ctx); ok {
				toFlow.SyncFieldsDuringRead(ctx, fromFlow)
				to.SetFlow(ctx, toFlow)
			}
		}
	}
	if !from.Sink.IsNull() && !from.Sink.IsUnknown() {
		if toSink, ok := to.GetSink(ctx); ok {
			if fromSink, ok := from.GetSink(ctx); ok {
				toSink.SyncFieldsDuringRead(ctx, fromSink)
				to.SetSink(ctx, toSink)
			}
		}
	}
}

func (m GraphElement_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["dataset"] = attrs["dataset"].SetOptional()
	attrs["dataset"] = attrs["dataset"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["flow"] = attrs["flow"].SetOptional()
	attrs["flow"] = attrs["flow"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["identifier"] = attrs["identifier"].SetOptional()
	attrs["sink"] = attrs["sink"].SetOptional()
	attrs["sink"] = attrs["sink"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in GraphElement.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m GraphElement_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"dataset": reflect.TypeFor[Dataset_SdkV2](),
		"flow":    reflect.TypeFor[Flow_SdkV2](),
		"sink":    reflect.TypeFor[Sink_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, GraphElement_SdkV2
// only implements ToObjectValue() and Type().
func (m GraphElement_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"dataset":    m.Dataset,
			"flow":       m.Flow,
			"identifier": m.Identifier,
			"sink":       m.Sink,
		})
}

// Type implements basetypes.ObjectValuable.
func (m GraphElement_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"dataset": basetypes.ListType{
				ElemType: Dataset_SdkV2{}.Type(ctx),
			},
			"flow": basetypes.ListType{
				ElemType: Flow_SdkV2{}.Type(ctx),
			},
			"identifier": types.StringType,
			"sink": basetypes.ListType{
				ElemType: Sink_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetDataset returns the value of the Dataset field in GraphElement_SdkV2 as
// a Dataset_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *GraphElement_SdkV2) GetDataset(ctx context.Context) (Dataset_SdkV2, bool) {
	var e Dataset_SdkV2
	if m.Dataset.IsNull() || m.Dataset.IsUnknown() {
		return e, false
	}
	var v []Dataset_SdkV2
	d := m.Dataset.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetDataset sets the value of the Dataset field in GraphElement_SdkV2.
func (m *GraphElement_SdkV2) SetDataset(ctx context.Context, v Dataset_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["dataset"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Dataset = types.ListValueMust(t, vs)
}

// GetFlow returns the value of the Flow field in GraphElement_SdkV2 as
// a Flow_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *GraphElement_SdkV2) GetFlow(ctx context.Context) (Flow_SdkV2, bool) {
	var e Flow_SdkV2
	if m.Flow.IsNull() || m.Flow.IsUnknown() {
		return e, false
	}
	var v []Flow_SdkV2
	d := m.Flow.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetFlow sets the value of the Flow field in GraphElement_SdkV2.
func (m *GraphElement_SdkV2) SetFlow(ctx context.Context, v Flow_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["flow"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Flow = types.ListValueMust(t, vs)
}

// GetSink returns the value of the Sink field in GraphElement_SdkV2 as
// a Sink_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *GraphElement_SdkV2) GetSink(ctx context.Context) (Sink_SdkV2, bool) {
	var e Sink_SdkV2
	if m.Sink.IsNull() || m.Sink.IsUnknown() {
		return e, false
	}
	var v []Sink_SdkV2
	d := m.Sink.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetSink sets the value of the Sink field in GraphElement_SdkV2.
func (m *GraphElement_SdkV2) SetSink(ctx context.Context, v Sink_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["sink"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Sink = types.ListValueMust(t, vs)
}

type IngestionConfig_SdkV2 struct {
	// Select a specific source report.
	Report types.List `tfsdk:"report"`
	// Select all tables from a specific source schema.
	Schema types.List `tfsdk:"schema"`
	// Select a specific source table.
	Table types.List `tfsdk:"table"`
}

func (to *IngestionConfig_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from IngestionConfig_SdkV2) {
	if !from.Report.IsNull() && !from.Report.IsUnknown() {
		if toReport, ok := to.GetReport(ctx); ok {
			if fromReport, ok := from.GetReport(ctx); ok {
				// Recursively sync the fields of Report
				toReport.SyncFieldsDuringCreateOrUpdate(ctx, fromReport)
				to.SetReport(ctx, toReport)
			}
		}
	}
	if !from.Schema.IsNull() && !from.Schema.IsUnknown() {
		if toSchema, ok := to.GetSchema(ctx); ok {
			if fromSchema, ok := from.GetSchema(ctx); ok {
				// Recursively sync the fields of Schema
				toSchema.SyncFieldsDuringCreateOrUpdate(ctx, fromSchema)
				to.SetSchema(ctx, toSchema)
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

func (to *IngestionConfig_SdkV2) SyncFieldsDuringRead(ctx context.Context, from IngestionConfig_SdkV2) {
	if !from.Report.IsNull() && !from.Report.IsUnknown() {
		if toReport, ok := to.GetReport(ctx); ok {
			if fromReport, ok := from.GetReport(ctx); ok {
				toReport.SyncFieldsDuringRead(ctx, fromReport)
				to.SetReport(ctx, toReport)
			}
		}
	}
	if !from.Schema.IsNull() && !from.Schema.IsUnknown() {
		if toSchema, ok := to.GetSchema(ctx); ok {
			if fromSchema, ok := from.GetSchema(ctx); ok {
				toSchema.SyncFieldsDuringRead(ctx, fromSchema)
				to.SetSchema(ctx, toSchema)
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

func (m IngestionConfig_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["report"] = attrs["report"].SetOptional()
	attrs["report"] = attrs["report"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["schema"] = attrs["schema"].SetOptional()
	attrs["schema"] = attrs["schema"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["table"] = attrs["table"].SetOptional()
	attrs["table"] = attrs["table"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in IngestionConfig.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m IngestionConfig_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"report": reflect.TypeFor[ReportSpec_SdkV2](),
		"schema": reflect.TypeFor[SchemaSpec_SdkV2](),
		"table":  reflect.TypeFor[TableSpec_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, IngestionConfig_SdkV2
// only implements ToObjectValue() and Type().
func (m IngestionConfig_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"report": m.Report,
			"schema": m.Schema,
			"table":  m.Table,
		})
}

// Type implements basetypes.ObjectValuable.
func (m IngestionConfig_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"report": basetypes.ListType{
				ElemType: ReportSpec_SdkV2{}.Type(ctx),
			},
			"schema": basetypes.ListType{
				ElemType: SchemaSpec_SdkV2{}.Type(ctx),
			},
			"table": basetypes.ListType{
				ElemType: TableSpec_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetReport returns the value of the Report field in IngestionConfig_SdkV2 as
// a ReportSpec_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *IngestionConfig_SdkV2) GetReport(ctx context.Context) (ReportSpec_SdkV2, bool) {
	var e ReportSpec_SdkV2
	if m.Report.IsNull() || m.Report.IsUnknown() {
		return e, false
	}
	var v []ReportSpec_SdkV2
	d := m.Report.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetReport sets the value of the Report field in IngestionConfig_SdkV2.
func (m *IngestionConfig_SdkV2) SetReport(ctx context.Context, v ReportSpec_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["report"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Report = types.ListValueMust(t, vs)
}

// GetSchema returns the value of the Schema field in IngestionConfig_SdkV2 as
// a SchemaSpec_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *IngestionConfig_SdkV2) GetSchema(ctx context.Context) (SchemaSpec_SdkV2, bool) {
	var e SchemaSpec_SdkV2
	if m.Schema.IsNull() || m.Schema.IsUnknown() {
		return e, false
	}
	var v []SchemaSpec_SdkV2
	d := m.Schema.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetSchema sets the value of the Schema field in IngestionConfig_SdkV2.
func (m *IngestionConfig_SdkV2) SetSchema(ctx context.Context, v SchemaSpec_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["schema"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Schema = types.ListValueMust(t, vs)
}

// GetTable returns the value of the Table field in IngestionConfig_SdkV2 as
// a TableSpec_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *IngestionConfig_SdkV2) GetTable(ctx context.Context) (TableSpec_SdkV2, bool) {
	var e TableSpec_SdkV2
	if m.Table.IsNull() || m.Table.IsUnknown() {
		return e, false
	}
	var v []TableSpec_SdkV2
	d := m.Table.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetTable sets the value of the Table field in IngestionConfig_SdkV2.
func (m *IngestionConfig_SdkV2) SetTable(ctx context.Context, v TableSpec_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["table"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Table = types.ListValueMust(t, vs)
}

type IngestionGatewayPipelineDefinition_SdkV2 struct {
	// [Deprecated, use connection_name instead] Immutable. The Unity Catalog
	// connection that this gateway pipeline uses to communicate with the
	// source.
	ConnectionId types.String `tfsdk:"connection_id"`
	// Immutable. The Unity Catalog connection that this gateway pipeline uses
	// to communicate with the source.
	ConnectionName types.String `tfsdk:"connection_name"`
	// Optional, Internal. Parameters required to establish an initial
	// connection with the source.
	ConnectionParameters types.List `tfsdk:"connection_parameters"`
	// Required, Immutable. The name of the catalog for the gateway pipeline's
	// storage location.
	GatewayStorageCatalog types.String `tfsdk:"gateway_storage_catalog"`
	// Optional. The Unity Catalog-compatible name for the gateway storage
	// location. This is the destination to use for the data that is extracted
	// by the gateway. Spark Declarative Pipelines system will automatically
	// create the storage location under the catalog and schema.
	GatewayStorageName types.String `tfsdk:"gateway_storage_name"`
	// Required, Immutable. The name of the schema for the gateway pipelines's
	// storage location.
	GatewayStorageSchema types.String `tfsdk:"gateway_storage_schema"`
}

func (to *IngestionGatewayPipelineDefinition_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from IngestionGatewayPipelineDefinition_SdkV2) {
	if !from.ConnectionParameters.IsNull() && !from.ConnectionParameters.IsUnknown() {
		if toConnectionParameters, ok := to.GetConnectionParameters(ctx); ok {
			if fromConnectionParameters, ok := from.GetConnectionParameters(ctx); ok {
				// Recursively sync the fields of ConnectionParameters
				toConnectionParameters.SyncFieldsDuringCreateOrUpdate(ctx, fromConnectionParameters)
				to.SetConnectionParameters(ctx, toConnectionParameters)
			}
		}
	}
}

func (to *IngestionGatewayPipelineDefinition_SdkV2) SyncFieldsDuringRead(ctx context.Context, from IngestionGatewayPipelineDefinition_SdkV2) {
	if !from.ConnectionParameters.IsNull() && !from.ConnectionParameters.IsUnknown() {
		if toConnectionParameters, ok := to.GetConnectionParameters(ctx); ok {
			if fromConnectionParameters, ok := from.GetConnectionParameters(ctx); ok {
				toConnectionParameters.SyncFieldsDuringRead(ctx, fromConnectionParameters)
				to.SetConnectionParameters(ctx, toConnectionParameters)
			}
		}
	}
}

func (m IngestionGatewayPipelineDefinition_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["connection_id"] = attrs["connection_id"].SetOptional()
	attrs["connection_name"] = attrs["connection_name"].SetRequired()
	attrs["connection_parameters"] = attrs["connection_parameters"].SetOptional()
	attrs["connection_parameters"] = attrs["connection_parameters"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["gateway_storage_catalog"] = attrs["gateway_storage_catalog"].SetRequired()
	attrs["gateway_storage_name"] = attrs["gateway_storage_name"].SetOptional()
	attrs["gateway_storage_schema"] = attrs["gateway_storage_schema"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in IngestionGatewayPipelineDefinition.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m IngestionGatewayPipelineDefinition_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"connection_parameters": reflect.TypeFor[ConnectionParameters_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, IngestionGatewayPipelineDefinition_SdkV2
// only implements ToObjectValue() and Type().
func (m IngestionGatewayPipelineDefinition_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"connection_id":           m.ConnectionId,
			"connection_name":         m.ConnectionName,
			"connection_parameters":   m.ConnectionParameters,
			"gateway_storage_catalog": m.GatewayStorageCatalog,
			"gateway_storage_name":    m.GatewayStorageName,
			"gateway_storage_schema":  m.GatewayStorageSchema,
		})
}

// Type implements basetypes.ObjectValuable.
func (m IngestionGatewayPipelineDefinition_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"connection_id":   types.StringType,
			"connection_name": types.StringType,
			"connection_parameters": basetypes.ListType{
				ElemType: ConnectionParameters_SdkV2{}.Type(ctx),
			},
			"gateway_storage_catalog": types.StringType,
			"gateway_storage_name":    types.StringType,
			"gateway_storage_schema":  types.StringType,
		},
	}
}

// GetConnectionParameters returns the value of the ConnectionParameters field in IngestionGatewayPipelineDefinition_SdkV2 as
// a ConnectionParameters_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *IngestionGatewayPipelineDefinition_SdkV2) GetConnectionParameters(ctx context.Context) (ConnectionParameters_SdkV2, bool) {
	var e ConnectionParameters_SdkV2
	if m.ConnectionParameters.IsNull() || m.ConnectionParameters.IsUnknown() {
		return e, false
	}
	var v []ConnectionParameters_SdkV2
	d := m.ConnectionParameters.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetConnectionParameters sets the value of the ConnectionParameters field in IngestionGatewayPipelineDefinition_SdkV2.
func (m *IngestionGatewayPipelineDefinition_SdkV2) SetConnectionParameters(ctx context.Context, v ConnectionParameters_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["connection_parameters"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.ConnectionParameters = types.ListValueMust(t, vs)
}

type IngestionPipelineDefinition_SdkV2 struct {
	// The Unity Catalog connection that this ingestion pipeline uses to
	// communicate with the source. This is used with both connectors for
	// applications like Salesforce, Workday, and so on, and also database
	// connectors like Oracle, (connector_type = QUERY_BASED OR connector_type =
	// CDC). If connection name corresponds to database connectors like Oracle,
	// and connector_type is not provided then connector_type defaults to
	// QUERY_BASED. If connector_type is passed as CDC we use Combined Cdc
	// Managed Ingestion pipeline. Under certain conditions, this can be
	// replaced with ingestion_gateway_id to change the connector to Cdc Managed
	// Ingestion Pipeline with Gateway pipeline.
	ConnectionName types.String `tfsdk:"connection_name"`
	// (Optional) Connector Type for sources. Ex: CDC, Query Based.
	ConnectorType types.String `tfsdk:"connector_type"`
	// (Optional) Location of staged data storage. This is required for
	// migration from Cdc Managed Ingestion Pipeline with Gateway pipeline to
	// Combined Cdc Managed Ingestion Pipeline. If not specified, the volume for
	// staged data will be created in catalog and schema/target specified in the
	// top level pipeline definition.
	DataStagingOptions types.List `tfsdk:"data_staging_options"`
	// (Optional) A window that specifies a set of time ranges for snapshot
	// queries in CDC.
	FullRefreshWindow types.List `tfsdk:"full_refresh_window"`
	// Immutable. If set to true, the pipeline will ingest tables from the UC
	// foreign catalogs directly without the need to specify a UC connection or
	// ingestion gateway. The `source_catalog` fields in objects of
	// IngestionConfig are interpreted as the UC foreign catalogs to ingest
	// from.
	IngestFromUcForeignCatalog types.Bool `tfsdk:"ingest_from_uc_foreign_catalog"`
	// Identifier for the gateway that is used by this ingestion pipeline to
	// communicate with the source database. This is used with CDC connectors to
	// databases like SQL Server using a gateway pipeline (connector_type =
	// CDC). Under certain conditions, this can be replaced with connection_name
	// to change the connector to Combined Cdc Managed Ingestion Pipeline.
	IngestionGatewayId types.String `tfsdk:"ingestion_gateway_id"`
	// Netsuite only configuration. When the field is set for a netsuite
	// connector, the jar stored in the field will be validated and added to the
	// classpath of pipeline's cluster.
	NetsuiteJarPath types.String `tfsdk:"netsuite_jar_path"`
	// Required. Settings specifying tables to replicate and the destination for
	// the replicated tables.
	Objects types.List `tfsdk:"objects"`
	// Top-level source configurations
	SourceConfigurations types.List `tfsdk:"source_configurations"`
	// The type of the foreign source. The source type will be inferred from the
	// source connection or ingestion gateway. This field is output only and
	// will be ignored if provided.
	SourceType types.String `tfsdk:"source_type"`
	// Configuration settings to control the ingestion of tables. These settings
	// are applied to all tables in the pipeline.
	TableConfiguration types.List `tfsdk:"table_configuration"`
}

func (to *IngestionPipelineDefinition_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from IngestionPipelineDefinition_SdkV2) {
	if !from.DataStagingOptions.IsNull() && !from.DataStagingOptions.IsUnknown() {
		if toDataStagingOptions, ok := to.GetDataStagingOptions(ctx); ok {
			if fromDataStagingOptions, ok := from.GetDataStagingOptions(ctx); ok {
				// Recursively sync the fields of DataStagingOptions
				toDataStagingOptions.SyncFieldsDuringCreateOrUpdate(ctx, fromDataStagingOptions)
				to.SetDataStagingOptions(ctx, toDataStagingOptions)
			}
		}
	}
	if !from.FullRefreshWindow.IsNull() && !from.FullRefreshWindow.IsUnknown() {
		if toFullRefreshWindow, ok := to.GetFullRefreshWindow(ctx); ok {
			if fromFullRefreshWindow, ok := from.GetFullRefreshWindow(ctx); ok {
				// Recursively sync the fields of FullRefreshWindow
				toFullRefreshWindow.SyncFieldsDuringCreateOrUpdate(ctx, fromFullRefreshWindow)
				to.SetFullRefreshWindow(ctx, toFullRefreshWindow)
			}
		}
	}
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
	if !from.SourceConfigurations.IsNull() && !from.SourceConfigurations.IsUnknown() && to.SourceConfigurations.IsNull() && len(from.SourceConfigurations.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for SourceConfigurations, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.SourceConfigurations = from.SourceConfigurations
	}
	if !from.SourceConfigurations.IsNull() && !from.SourceConfigurations.IsUnknown() {
		if toSourceConfigurations, ok := to.GetSourceConfigurations(ctx); ok {
			if fromSourceConfigurations, ok := from.GetSourceConfigurations(ctx); ok {
				// Recursively sync the fields of each SourceConfigurations element by position.
				for i := range toSourceConfigurations {
					if i < len(fromSourceConfigurations) {
						toSourceConfigurations[i].SyncFieldsDuringCreateOrUpdate(ctx, fromSourceConfigurations[i])
					}
				}
				to.SetSourceConfigurations(ctx, toSourceConfigurations)
			}
		}
	}
	if !from.TableConfiguration.IsNull() && !from.TableConfiguration.IsUnknown() {
		if toTableConfiguration, ok := to.GetTableConfiguration(ctx); ok {
			if fromTableConfiguration, ok := from.GetTableConfiguration(ctx); ok {
				// Recursively sync the fields of TableConfiguration
				toTableConfiguration.SyncFieldsDuringCreateOrUpdate(ctx, fromTableConfiguration)
				to.SetTableConfiguration(ctx, toTableConfiguration)
			}
		}
	}
}

func (to *IngestionPipelineDefinition_SdkV2) SyncFieldsDuringRead(ctx context.Context, from IngestionPipelineDefinition_SdkV2) {
	if !from.DataStagingOptions.IsNull() && !from.DataStagingOptions.IsUnknown() {
		if toDataStagingOptions, ok := to.GetDataStagingOptions(ctx); ok {
			if fromDataStagingOptions, ok := from.GetDataStagingOptions(ctx); ok {
				toDataStagingOptions.SyncFieldsDuringRead(ctx, fromDataStagingOptions)
				to.SetDataStagingOptions(ctx, toDataStagingOptions)
			}
		}
	}
	if !from.FullRefreshWindow.IsNull() && !from.FullRefreshWindow.IsUnknown() {
		if toFullRefreshWindow, ok := to.GetFullRefreshWindow(ctx); ok {
			if fromFullRefreshWindow, ok := from.GetFullRefreshWindow(ctx); ok {
				toFullRefreshWindow.SyncFieldsDuringRead(ctx, fromFullRefreshWindow)
				to.SetFullRefreshWindow(ctx, toFullRefreshWindow)
			}
		}
	}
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
	if !from.SourceConfigurations.IsNull() && !from.SourceConfigurations.IsUnknown() && to.SourceConfigurations.IsNull() && len(from.SourceConfigurations.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for SourceConfigurations, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.SourceConfigurations = from.SourceConfigurations
	}
	if !from.SourceConfigurations.IsNull() && !from.SourceConfigurations.IsUnknown() {
		if toSourceConfigurations, ok := to.GetSourceConfigurations(ctx); ok {
			if fromSourceConfigurations, ok := from.GetSourceConfigurations(ctx); ok {
				for i := range toSourceConfigurations {
					if i < len(fromSourceConfigurations) {
						toSourceConfigurations[i].SyncFieldsDuringRead(ctx, fromSourceConfigurations[i])
					}
				}
				to.SetSourceConfigurations(ctx, toSourceConfigurations)
			}
		}
	}
	if !from.TableConfiguration.IsNull() && !from.TableConfiguration.IsUnknown() {
		if toTableConfiguration, ok := to.GetTableConfiguration(ctx); ok {
			if fromTableConfiguration, ok := from.GetTableConfiguration(ctx); ok {
				toTableConfiguration.SyncFieldsDuringRead(ctx, fromTableConfiguration)
				to.SetTableConfiguration(ctx, toTableConfiguration)
			}
		}
	}
}

func (m IngestionPipelineDefinition_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["connection_name"] = attrs["connection_name"].SetOptional()
	attrs["connector_type"] = attrs["connector_type"].SetOptional()
	attrs["data_staging_options"] = attrs["data_staging_options"].SetOptional()
	attrs["data_staging_options"] = attrs["data_staging_options"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["full_refresh_window"] = attrs["full_refresh_window"].SetOptional()
	attrs["full_refresh_window"] = attrs["full_refresh_window"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["ingest_from_uc_foreign_catalog"] = attrs["ingest_from_uc_foreign_catalog"].SetOptional()
	attrs["ingestion_gateway_id"] = attrs["ingestion_gateway_id"].SetOptional()
	attrs["netsuite_jar_path"] = attrs["netsuite_jar_path"].SetOptional()
	attrs["objects"] = attrs["objects"].SetOptional()
	attrs["source_configurations"] = attrs["source_configurations"].SetOptional()
	attrs["source_type"] = attrs["source_type"].SetComputed()
	attrs["table_configuration"] = attrs["table_configuration"].SetOptional()
	attrs["table_configuration"] = attrs["table_configuration"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in IngestionPipelineDefinition.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m IngestionPipelineDefinition_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"data_staging_options":  reflect.TypeFor[DataStagingOptions_SdkV2](),
		"full_refresh_window":   reflect.TypeFor[OperationTimeWindow_SdkV2](),
		"objects":               reflect.TypeFor[IngestionConfig_SdkV2](),
		"source_configurations": reflect.TypeFor[SourceConfig_SdkV2](),
		"table_configuration":   reflect.TypeFor[TableSpecificConfig_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, IngestionPipelineDefinition_SdkV2
// only implements ToObjectValue() and Type().
func (m IngestionPipelineDefinition_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"connection_name":                m.ConnectionName,
			"connector_type":                 m.ConnectorType,
			"data_staging_options":           m.DataStagingOptions,
			"full_refresh_window":            m.FullRefreshWindow,
			"ingest_from_uc_foreign_catalog": m.IngestFromUcForeignCatalog,
			"ingestion_gateway_id":           m.IngestionGatewayId,
			"netsuite_jar_path":              m.NetsuiteJarPath,
			"objects":                        m.Objects,
			"source_configurations":          m.SourceConfigurations,
			"source_type":                    m.SourceType,
			"table_configuration":            m.TableConfiguration,
		})
}

// Type implements basetypes.ObjectValuable.
func (m IngestionPipelineDefinition_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"connection_name": types.StringType,
			"connector_type":  types.StringType,
			"data_staging_options": basetypes.ListType{
				ElemType: DataStagingOptions_SdkV2{}.Type(ctx),
			},
			"full_refresh_window": basetypes.ListType{
				ElemType: OperationTimeWindow_SdkV2{}.Type(ctx),
			},
			"ingest_from_uc_foreign_catalog": types.BoolType,
			"ingestion_gateway_id":           types.StringType,
			"netsuite_jar_path":              types.StringType,
			"objects": basetypes.ListType{
				ElemType: IngestionConfig_SdkV2{}.Type(ctx),
			},
			"source_configurations": basetypes.ListType{
				ElemType: SourceConfig_SdkV2{}.Type(ctx),
			},
			"source_type": types.StringType,
			"table_configuration": basetypes.ListType{
				ElemType: TableSpecificConfig_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetDataStagingOptions returns the value of the DataStagingOptions field in IngestionPipelineDefinition_SdkV2 as
// a DataStagingOptions_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *IngestionPipelineDefinition_SdkV2) GetDataStagingOptions(ctx context.Context) (DataStagingOptions_SdkV2, bool) {
	var e DataStagingOptions_SdkV2
	if m.DataStagingOptions.IsNull() || m.DataStagingOptions.IsUnknown() {
		return e, false
	}
	var v []DataStagingOptions_SdkV2
	d := m.DataStagingOptions.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetDataStagingOptions sets the value of the DataStagingOptions field in IngestionPipelineDefinition_SdkV2.
func (m *IngestionPipelineDefinition_SdkV2) SetDataStagingOptions(ctx context.Context, v DataStagingOptions_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["data_staging_options"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.DataStagingOptions = types.ListValueMust(t, vs)
}

// GetFullRefreshWindow returns the value of the FullRefreshWindow field in IngestionPipelineDefinition_SdkV2 as
// a OperationTimeWindow_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *IngestionPipelineDefinition_SdkV2) GetFullRefreshWindow(ctx context.Context) (OperationTimeWindow_SdkV2, bool) {
	var e OperationTimeWindow_SdkV2
	if m.FullRefreshWindow.IsNull() || m.FullRefreshWindow.IsUnknown() {
		return e, false
	}
	var v []OperationTimeWindow_SdkV2
	d := m.FullRefreshWindow.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetFullRefreshWindow sets the value of the FullRefreshWindow field in IngestionPipelineDefinition_SdkV2.
func (m *IngestionPipelineDefinition_SdkV2) SetFullRefreshWindow(ctx context.Context, v OperationTimeWindow_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["full_refresh_window"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.FullRefreshWindow = types.ListValueMust(t, vs)
}

// GetObjects returns the value of the Objects field in IngestionPipelineDefinition_SdkV2 as
// a slice of IngestionConfig_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *IngestionPipelineDefinition_SdkV2) GetObjects(ctx context.Context) ([]IngestionConfig_SdkV2, bool) {
	if m.Objects.IsNull() || m.Objects.IsUnknown() {
		return nil, false
	}
	var v []IngestionConfig_SdkV2
	d := m.Objects.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetObjects sets the value of the Objects field in IngestionPipelineDefinition_SdkV2.
func (m *IngestionPipelineDefinition_SdkV2) SetObjects(ctx context.Context, v []IngestionConfig_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["objects"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Objects = types.ListValueMust(t, vs)
}

// GetSourceConfigurations returns the value of the SourceConfigurations field in IngestionPipelineDefinition_SdkV2 as
// a slice of SourceConfig_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *IngestionPipelineDefinition_SdkV2) GetSourceConfigurations(ctx context.Context) ([]SourceConfig_SdkV2, bool) {
	if m.SourceConfigurations.IsNull() || m.SourceConfigurations.IsUnknown() {
		return nil, false
	}
	var v []SourceConfig_SdkV2
	d := m.SourceConfigurations.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetSourceConfigurations sets the value of the SourceConfigurations field in IngestionPipelineDefinition_SdkV2.
func (m *IngestionPipelineDefinition_SdkV2) SetSourceConfigurations(ctx context.Context, v []SourceConfig_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["source_configurations"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.SourceConfigurations = types.ListValueMust(t, vs)
}

// GetTableConfiguration returns the value of the TableConfiguration field in IngestionPipelineDefinition_SdkV2 as
// a TableSpecificConfig_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *IngestionPipelineDefinition_SdkV2) GetTableConfiguration(ctx context.Context) (TableSpecificConfig_SdkV2, bool) {
	var e TableSpecificConfig_SdkV2
	if m.TableConfiguration.IsNull() || m.TableConfiguration.IsUnknown() {
		return e, false
	}
	var v []TableSpecificConfig_SdkV2
	d := m.TableConfiguration.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetTableConfiguration sets the value of the TableConfiguration field in IngestionPipelineDefinition_SdkV2.
func (m *IngestionPipelineDefinition_SdkV2) SetTableConfiguration(ctx context.Context, v TableSpecificConfig_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["table_configuration"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.TableConfiguration = types.ListValueMust(t, vs)
}

// Fanout configuration for multi-table routing from streaming sources. Routes
// each input record to a destination table based on a routing key derived from
// the record. The key value becomes the table name suffix:
// {destination_catalog}.{destination_schema}.{key_value}.
type IngestionPipelineDefinitionFanoutOptions_SdkV2 struct {
	// Column path or SQL expression whose value determines the destination
	// table. Supports dotted paths (e.g. "value.event_name") and expressions
	// (e.g. "value:event_name::string").
	FanoutBy types.String `tfsdk:"fanout_by"`
	// Optional transforms applied to each route's DataFrame before writing to
	// the destination table.
	Transforms types.List `tfsdk:"transforms"`
}

func (to *IngestionPipelineDefinitionFanoutOptions_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from IngestionPipelineDefinitionFanoutOptions_SdkV2) {
	if !from.Transforms.IsNull() && !from.Transforms.IsUnknown() && to.Transforms.IsNull() && len(from.Transforms.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Transforms, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Transforms = from.Transforms
	}
	if !from.Transforms.IsNull() && !from.Transforms.IsUnknown() {
		if toTransforms, ok := to.GetTransforms(ctx); ok {
			if fromTransforms, ok := from.GetTransforms(ctx); ok {
				// Recursively sync the fields of each Transforms element by position.
				for i := range toTransforms {
					if i < len(fromTransforms) {
						toTransforms[i].SyncFieldsDuringCreateOrUpdate(ctx, fromTransforms[i])
					}
				}
				to.SetTransforms(ctx, toTransforms)
			}
		}
	}
}

func (to *IngestionPipelineDefinitionFanoutOptions_SdkV2) SyncFieldsDuringRead(ctx context.Context, from IngestionPipelineDefinitionFanoutOptions_SdkV2) {
	if !from.Transforms.IsNull() && !from.Transforms.IsUnknown() && to.Transforms.IsNull() && len(from.Transforms.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Transforms, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Transforms = from.Transforms
	}
	if !from.Transforms.IsNull() && !from.Transforms.IsUnknown() {
		if toTransforms, ok := to.GetTransforms(ctx); ok {
			if fromTransforms, ok := from.GetTransforms(ctx); ok {
				for i := range toTransforms {
					if i < len(fromTransforms) {
						toTransforms[i].SyncFieldsDuringRead(ctx, fromTransforms[i])
					}
				}
				to.SetTransforms(ctx, toTransforms)
			}
		}
	}
}

func (m IngestionPipelineDefinitionFanoutOptions_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["fanout_by"] = attrs["fanout_by"].SetOptional()
	attrs["transforms"] = attrs["transforms"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in IngestionPipelineDefinitionFanoutOptions.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m IngestionPipelineDefinitionFanoutOptions_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"transforms": reflect.TypeFor[Transformer_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, IngestionPipelineDefinitionFanoutOptions_SdkV2
// only implements ToObjectValue() and Type().
func (m IngestionPipelineDefinitionFanoutOptions_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"fanout_by":  m.FanoutBy,
			"transforms": m.Transforms,
		})
}

// Type implements basetypes.ObjectValuable.
func (m IngestionPipelineDefinitionFanoutOptions_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"fanout_by": types.StringType,
			"transforms": basetypes.ListType{
				ElemType: Transformer_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetTransforms returns the value of the Transforms field in IngestionPipelineDefinitionFanoutOptions_SdkV2 as
// a slice of Transformer_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *IngestionPipelineDefinitionFanoutOptions_SdkV2) GetTransforms(ctx context.Context) ([]Transformer_SdkV2, bool) {
	if m.Transforms.IsNull() || m.Transforms.IsUnknown() {
		return nil, false
	}
	var v []Transformer_SdkV2
	d := m.Transforms.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetTransforms sets the value of the Transforms field in IngestionPipelineDefinitionFanoutOptions_SdkV2.
func (m *IngestionPipelineDefinitionFanoutOptions_SdkV2) SetTransforms(ctx context.Context, v []Transformer_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["transforms"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Transforms = types.ListValueMust(t, vs)
}

// Configurations that are only applicable for query-based ingestion connectors.
type IngestionPipelineDefinitionTableSpecificConfigQueryBasedConnectorConfig_SdkV2 struct {
	// The names of the monotonically increasing columns in the source table
	// that are used to enable the table to be read and ingested incrementally
	// through structured streaming. The columns are allowed to have repeated
	// values but have to be non-decreasing. If the source data is merged into
	// the destination (e.g., using SCD Type 1 or Type 2), these columns will
	// implicitly define the `sequence_by` behavior. You can still explicitly
	// set `sequence_by` to override this default.
	CursorColumns types.List `tfsdk:"cursor_columns"`
	// Specifies a SQL WHERE condition that specifies that the source row has
	// been deleted. This is sometimes referred to as "soft-deletes". For
	// example: "Operation = 'DELETE'" or "is_deleted = true". This field is
	// orthogonal to `hard_deletion_sync_interval_in_seconds`, one for
	// soft-deletes and the other for hard-deletes. See also the
	// hard_deletion_sync_min_interval_in_seconds field for handling of "hard
	// deletes" where the source rows are physically removed from the table.
	DeletionCondition types.String `tfsdk:"deletion_condition"`
	// Specifies the minimum interval (in seconds) between snapshots on primary
	// keys for detecting and synchronizing hard deletions—i.e., rows that
	// have been physically removed from the source table. This interval acts as
	// a lower bound. If ingestion runs less frequently than this value, hard
	// deletion synchronization will align with the actual ingestion frequency
	// instead of happening more often. If not set, hard deletion
	// synchronization via snapshots is disabled. This field is mutable and can
	// be updated without triggering a full snapshot.
	HardDeletionSyncMinIntervalInSeconds types.Int64 `tfsdk:"hard_deletion_sync_min_interval_in_seconds"`
}

func (to *IngestionPipelineDefinitionTableSpecificConfigQueryBasedConnectorConfig_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from IngestionPipelineDefinitionTableSpecificConfigQueryBasedConnectorConfig_SdkV2) {
	if !from.CursorColumns.IsNull() && !from.CursorColumns.IsUnknown() && to.CursorColumns.IsNull() && len(from.CursorColumns.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for CursorColumns, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.CursorColumns = from.CursorColumns
	}
}

func (to *IngestionPipelineDefinitionTableSpecificConfigQueryBasedConnectorConfig_SdkV2) SyncFieldsDuringRead(ctx context.Context, from IngestionPipelineDefinitionTableSpecificConfigQueryBasedConnectorConfig_SdkV2) {
	if !from.CursorColumns.IsNull() && !from.CursorColumns.IsUnknown() && to.CursorColumns.IsNull() && len(from.CursorColumns.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for CursorColumns, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.CursorColumns = from.CursorColumns
	}
}

func (m IngestionPipelineDefinitionTableSpecificConfigQueryBasedConnectorConfig_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["cursor_columns"] = attrs["cursor_columns"].SetOptional()
	attrs["deletion_condition"] = attrs["deletion_condition"].SetOptional()
	attrs["hard_deletion_sync_min_interval_in_seconds"] = attrs["hard_deletion_sync_min_interval_in_seconds"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in IngestionPipelineDefinitionTableSpecificConfigQueryBasedConnectorConfig.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m IngestionPipelineDefinitionTableSpecificConfigQueryBasedConnectorConfig_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"cursor_columns": reflect.TypeFor[types.String](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, IngestionPipelineDefinitionTableSpecificConfigQueryBasedConnectorConfig_SdkV2
// only implements ToObjectValue() and Type().
func (m IngestionPipelineDefinitionTableSpecificConfigQueryBasedConnectorConfig_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"cursor_columns":                             m.CursorColumns,
			"deletion_condition":                         m.DeletionCondition,
			"hard_deletion_sync_min_interval_in_seconds": m.HardDeletionSyncMinIntervalInSeconds,
		})
}

// Type implements basetypes.ObjectValuable.
func (m IngestionPipelineDefinitionTableSpecificConfigQueryBasedConnectorConfig_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"cursor_columns": basetypes.ListType{
				ElemType: types.StringType,
			},
			"deletion_condition":                         types.StringType,
			"hard_deletion_sync_min_interval_in_seconds": types.Int64Type,
		},
	}
}

// GetCursorColumns returns the value of the CursorColumns field in IngestionPipelineDefinitionTableSpecificConfigQueryBasedConnectorConfig_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *IngestionPipelineDefinitionTableSpecificConfigQueryBasedConnectorConfig_SdkV2) GetCursorColumns(ctx context.Context) ([]types.String, bool) {
	if m.CursorColumns.IsNull() || m.CursorColumns.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.CursorColumns.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetCursorColumns sets the value of the CursorColumns field in IngestionPipelineDefinitionTableSpecificConfigQueryBasedConnectorConfig_SdkV2.
func (m *IngestionPipelineDefinitionTableSpecificConfigQueryBasedConnectorConfig_SdkV2) SetCursorColumns(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["cursor_columns"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.CursorColumns = types.ListValueMust(t, vs)
}

type IngestionPipelineDefinitionWorkdayReportParameters_SdkV2 struct {
	// (Optional) Marks the report as incremental. This field is deprecated and
	// should not be used. Use `parameters` instead. The incremental behavior is
	// now controlled by the `parameters` field.
	Incremental types.Bool `tfsdk:"incremental"`
	// Parameters for the Workday report. Each key represents the parameter name
	// (e.g., "start_date", "end_date"), and the corresponding value is a
	// SQL-like expression used to compute the parameter value at runtime.
	// Example: { "start_date": "{ coalesce(current_offset(),
	// date(\"2025-02-01\")) }", "end_date": "{ current_date() - INTERVAL 1 DAY
	// }" }
	Parameters types.Map `tfsdk:"parameters"`
	// (Optional) Additional custom parameters for Workday Report This field is
	// deprecated and should not be used. Use `parameters` instead.
	ReportParameters types.List `tfsdk:"report_parameters"`
}

func (to *IngestionPipelineDefinitionWorkdayReportParameters_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from IngestionPipelineDefinitionWorkdayReportParameters_SdkV2) {
	if !from.Parameters.IsNull() && !from.Parameters.IsUnknown() && to.Parameters.IsNull() && len(from.Parameters.Elements()) == 0 {
		// The default representation of an empty map for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty map for Parameters, and the deserialized field value is Null,
		// set the resulting resource state to the empty map to match the planned value.
		to.Parameters = from.Parameters
	}
	if !from.ReportParameters.IsNull() && !from.ReportParameters.IsUnknown() && to.ReportParameters.IsNull() && len(from.ReportParameters.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for ReportParameters, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.ReportParameters = from.ReportParameters
	}
	if !from.ReportParameters.IsNull() && !from.ReportParameters.IsUnknown() {
		if toReportParameters, ok := to.GetReportParameters(ctx); ok {
			if fromReportParameters, ok := from.GetReportParameters(ctx); ok {
				// Recursively sync the fields of each ReportParameters element by position.
				for i := range toReportParameters {
					if i < len(fromReportParameters) {
						toReportParameters[i].SyncFieldsDuringCreateOrUpdate(ctx, fromReportParameters[i])
					}
				}
				to.SetReportParameters(ctx, toReportParameters)
			}
		}
	}
}

func (to *IngestionPipelineDefinitionWorkdayReportParameters_SdkV2) SyncFieldsDuringRead(ctx context.Context, from IngestionPipelineDefinitionWorkdayReportParameters_SdkV2) {
	if !from.Parameters.IsNull() && !from.Parameters.IsUnknown() && to.Parameters.IsNull() && len(from.Parameters.Elements()) == 0 {
		// The default representation of an empty map for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty map for Parameters, and the deserialized field value is Null,
		// set the resulting resource state to the empty map to match the planned value.
		to.Parameters = from.Parameters
	}
	if !from.ReportParameters.IsNull() && !from.ReportParameters.IsUnknown() && to.ReportParameters.IsNull() && len(from.ReportParameters.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for ReportParameters, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.ReportParameters = from.ReportParameters
	}
	if !from.ReportParameters.IsNull() && !from.ReportParameters.IsUnknown() {
		if toReportParameters, ok := to.GetReportParameters(ctx); ok {
			if fromReportParameters, ok := from.GetReportParameters(ctx); ok {
				for i := range toReportParameters {
					if i < len(fromReportParameters) {
						toReportParameters[i].SyncFieldsDuringRead(ctx, fromReportParameters[i])
					}
				}
				to.SetReportParameters(ctx, toReportParameters)
			}
		}
	}
}

func (m IngestionPipelineDefinitionWorkdayReportParameters_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["incremental"] = attrs["incremental"].SetOptional()
	attrs["parameters"] = attrs["parameters"].SetOptional()
	attrs["report_parameters"] = attrs["report_parameters"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in IngestionPipelineDefinitionWorkdayReportParameters.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m IngestionPipelineDefinitionWorkdayReportParameters_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"parameters":        reflect.TypeFor[types.String](),
		"report_parameters": reflect.TypeFor[IngestionPipelineDefinitionWorkdayReportParametersQueryKeyValue_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, IngestionPipelineDefinitionWorkdayReportParameters_SdkV2
// only implements ToObjectValue() and Type().
func (m IngestionPipelineDefinitionWorkdayReportParameters_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"incremental":       m.Incremental,
			"parameters":        m.Parameters,
			"report_parameters": m.ReportParameters,
		})
}

// Type implements basetypes.ObjectValuable.
func (m IngestionPipelineDefinitionWorkdayReportParameters_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"incremental": types.BoolType,
			"parameters": basetypes.MapType{
				ElemType: types.StringType,
			},
			"report_parameters": basetypes.ListType{
				ElemType: IngestionPipelineDefinitionWorkdayReportParametersQueryKeyValue_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetParameters returns the value of the Parameters field in IngestionPipelineDefinitionWorkdayReportParameters_SdkV2 as
// a map of string to types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *IngestionPipelineDefinitionWorkdayReportParameters_SdkV2) GetParameters(ctx context.Context) (map[string]types.String, bool) {
	if m.Parameters.IsNull() || m.Parameters.IsUnknown() {
		return nil, false
	}
	var v map[string]types.String
	d := m.Parameters.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetParameters sets the value of the Parameters field in IngestionPipelineDefinitionWorkdayReportParameters_SdkV2.
func (m *IngestionPipelineDefinitionWorkdayReportParameters_SdkV2) SetParameters(ctx context.Context, v map[string]types.String) {
	vs := make(map[string]attr.Value, len(v))
	for k, e := range v {
		vs[k] = e
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["parameters"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Parameters = types.MapValueMust(t, vs)
}

// GetReportParameters returns the value of the ReportParameters field in IngestionPipelineDefinitionWorkdayReportParameters_SdkV2 as
// a slice of IngestionPipelineDefinitionWorkdayReportParametersQueryKeyValue_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *IngestionPipelineDefinitionWorkdayReportParameters_SdkV2) GetReportParameters(ctx context.Context) ([]IngestionPipelineDefinitionWorkdayReportParametersQueryKeyValue_SdkV2, bool) {
	if m.ReportParameters.IsNull() || m.ReportParameters.IsUnknown() {
		return nil, false
	}
	var v []IngestionPipelineDefinitionWorkdayReportParametersQueryKeyValue_SdkV2
	d := m.ReportParameters.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetReportParameters sets the value of the ReportParameters field in IngestionPipelineDefinitionWorkdayReportParameters_SdkV2.
func (m *IngestionPipelineDefinitionWorkdayReportParameters_SdkV2) SetReportParameters(ctx context.Context, v []IngestionPipelineDefinitionWorkdayReportParametersQueryKeyValue_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["report_parameters"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.ReportParameters = types.ListValueMust(t, vs)
}

type IngestionPipelineDefinitionWorkdayReportParametersQueryKeyValue_SdkV2 struct {
	// Key for the report parameter, can be a column name or other metadata
	Key types.String `tfsdk:"key"`
	// Value for the report parameter. Possible values it can take are these sql
	// functions: 1. coalesce(current_offset(), date("YYYY-MM-DD")) -> if
	// current_offset() is null, then the passed date, else current_offset() 2.
	// current_date() 3. date_sub(current_date(), x) -> subtract x (some
	// non-negative integer) days from current date
	Value types.String `tfsdk:"value"`
}

func (to *IngestionPipelineDefinitionWorkdayReportParametersQueryKeyValue_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from IngestionPipelineDefinitionWorkdayReportParametersQueryKeyValue_SdkV2) {
}

func (to *IngestionPipelineDefinitionWorkdayReportParametersQueryKeyValue_SdkV2) SyncFieldsDuringRead(ctx context.Context, from IngestionPipelineDefinitionWorkdayReportParametersQueryKeyValue_SdkV2) {
}

func (m IngestionPipelineDefinitionWorkdayReportParametersQueryKeyValue_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["key"] = attrs["key"].SetOptional()
	attrs["value"] = attrs["value"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in IngestionPipelineDefinitionWorkdayReportParametersQueryKeyValue.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m IngestionPipelineDefinitionWorkdayReportParametersQueryKeyValue_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, IngestionPipelineDefinitionWorkdayReportParametersQueryKeyValue_SdkV2
// only implements ToObjectValue() and Type().
func (m IngestionPipelineDefinitionWorkdayReportParametersQueryKeyValue_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"key":   m.Key,
			"value": m.Value,
		})
}

// Type implements basetypes.ObjectValuable.
func (m IngestionPipelineDefinitionWorkdayReportParametersQueryKeyValue_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"key":   types.StringType,
			"value": types.StringType,
		},
	}
}

// Jira specific options for ingestion
type JiraConnectorOptions_SdkV2 struct {
	// (Optional) Projects to filter Jira data on
	IncludeJiraSpaces types.List `tfsdk:"include_jira_spaces"`
}

func (to *JiraConnectorOptions_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from JiraConnectorOptions_SdkV2) {
	if !from.IncludeJiraSpaces.IsNull() && !from.IncludeJiraSpaces.IsUnknown() && to.IncludeJiraSpaces.IsNull() && len(from.IncludeJiraSpaces.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for IncludeJiraSpaces, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.IncludeJiraSpaces = from.IncludeJiraSpaces
	}
}

func (to *JiraConnectorOptions_SdkV2) SyncFieldsDuringRead(ctx context.Context, from JiraConnectorOptions_SdkV2) {
	if !from.IncludeJiraSpaces.IsNull() && !from.IncludeJiraSpaces.IsUnknown() && to.IncludeJiraSpaces.IsNull() && len(from.IncludeJiraSpaces.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for IncludeJiraSpaces, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.IncludeJiraSpaces = from.IncludeJiraSpaces
	}
}

func (m JiraConnectorOptions_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["include_jira_spaces"] = attrs["include_jira_spaces"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in JiraConnectorOptions.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m JiraConnectorOptions_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"include_jira_spaces": reflect.TypeFor[types.String](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, JiraConnectorOptions_SdkV2
// only implements ToObjectValue() and Type().
func (m JiraConnectorOptions_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"include_jira_spaces": m.IncludeJiraSpaces,
		})
}

// Type implements basetypes.ObjectValuable.
func (m JiraConnectorOptions_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"include_jira_spaces": basetypes.ListType{
				ElemType: types.StringType,
			},
		},
	}
}

// GetIncludeJiraSpaces returns the value of the IncludeJiraSpaces field in JiraConnectorOptions_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *JiraConnectorOptions_SdkV2) GetIncludeJiraSpaces(ctx context.Context) ([]types.String, bool) {
	if m.IncludeJiraSpaces.IsNull() || m.IncludeJiraSpaces.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.IncludeJiraSpaces.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetIncludeJiraSpaces sets the value of the IncludeJiraSpaces field in JiraConnectorOptions_SdkV2.
func (m *JiraConnectorOptions_SdkV2) SetIncludeJiraSpaces(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["include_jira_spaces"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.IncludeJiraSpaces = types.ListValueMust(t, vs)
}

type JsonTransformerOptions_SdkV2 struct {
	// Parse the entire value as a single Variant column.
	AsVariant types.Bool `tfsdk:"as_variant"`
	// Inline schema string for JSON parsing (Spark DDL format).
	Schema types.String `tfsdk:"schema"`
	// (Optional) Schema evolution mode for schema inference.
	SchemaEvolutionMode types.String `tfsdk:"schema_evolution_mode"`
	// Path to a schema file (.ddl).
	SchemaFilePath types.String `tfsdk:"schema_file_path"`
	// (Optional) Schema hints as a comma-separated string of "column_name type"
	// pairs.
	SchemaHints types.String `tfsdk:"schema_hints"`
}

func (to *JsonTransformerOptions_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from JsonTransformerOptions_SdkV2) {
}

func (to *JsonTransformerOptions_SdkV2) SyncFieldsDuringRead(ctx context.Context, from JsonTransformerOptions_SdkV2) {
}

func (m JsonTransformerOptions_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["as_variant"] = attrs["as_variant"].SetOptional()
	attrs["schema"] = attrs["schema"].SetOptional()
	attrs["schema_evolution_mode"] = attrs["schema_evolution_mode"].SetOptional()
	attrs["schema_file_path"] = attrs["schema_file_path"].SetOptional()
	attrs["schema_hints"] = attrs["schema_hints"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in JsonTransformerOptions.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m JsonTransformerOptions_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, JsonTransformerOptions_SdkV2
// only implements ToObjectValue() and Type().
func (m JsonTransformerOptions_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"as_variant":            m.AsVariant,
			"schema":                m.Schema,
			"schema_evolution_mode": m.SchemaEvolutionMode,
			"schema_file_path":      m.SchemaFilePath,
			"schema_hints":          m.SchemaHints,
		})
}

// Type implements basetypes.ObjectValuable.
func (m JsonTransformerOptions_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"as_variant":            types.BoolType,
			"schema":                types.StringType,
			"schema_evolution_mode": types.StringType,
			"schema_file_path":      types.StringType,
			"schema_hints":          types.StringType,
		},
	}
}

type KafkaOptions_SdkV2 struct {
	// Undocumented backdoor mechanism for overriding parameters to pass to the
	// Kafka client. This is not supported and may break at any time.
	ClientConfig types.Map `tfsdk:"client_config"`
	// (Optional) Transformer for the message key. If not specified, the key is
	// left as raw bytes.
	KeyTransformer types.List `tfsdk:"key_transformer"`
	// Internal option to control the maximum number of offsets to process per
	// trigger.
	MaxOffsetsPerTrigger types.Int64 `tfsdk:"max_offsets_per_trigger"`
	// (Optional) Where to begin reading when no checkpoint exists. Valid
	// values: "latest" and "earliest". Defaults to "latest".
	StartingOffset types.String `tfsdk:"starting_offset"`
	// Java regex pattern to subscribe to matching topics. Only one of topics or
	// topic_pattern must be specified.
	TopicPattern types.String `tfsdk:"topic_pattern"`
	// Topics to subscribe to. Only one of topics or topic_pattern must be
	// specified.
	Topics types.List `tfsdk:"topics"`
	// (Optional) Transformer for the message value. If not specified, the value
	// is left as raw bytes.
	ValueTransformer types.List `tfsdk:"value_transformer"`
}

func (to *KafkaOptions_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from KafkaOptions_SdkV2) {
	if !from.ClientConfig.IsNull() && !from.ClientConfig.IsUnknown() && to.ClientConfig.IsNull() && len(from.ClientConfig.Elements()) == 0 {
		// The default representation of an empty map for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty map for ClientConfig, and the deserialized field value is Null,
		// set the resulting resource state to the empty map to match the planned value.
		to.ClientConfig = from.ClientConfig
	}
	if !from.KeyTransformer.IsNull() && !from.KeyTransformer.IsUnknown() {
		if toKeyTransformer, ok := to.GetKeyTransformer(ctx); ok {
			if fromKeyTransformer, ok := from.GetKeyTransformer(ctx); ok {
				// Recursively sync the fields of KeyTransformer
				toKeyTransformer.SyncFieldsDuringCreateOrUpdate(ctx, fromKeyTransformer)
				to.SetKeyTransformer(ctx, toKeyTransformer)
			}
		}
	}
	if !from.Topics.IsNull() && !from.Topics.IsUnknown() && to.Topics.IsNull() && len(from.Topics.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Topics, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Topics = from.Topics
	}
	if !from.ValueTransformer.IsNull() && !from.ValueTransformer.IsUnknown() {
		if toValueTransformer, ok := to.GetValueTransformer(ctx); ok {
			if fromValueTransformer, ok := from.GetValueTransformer(ctx); ok {
				// Recursively sync the fields of ValueTransformer
				toValueTransformer.SyncFieldsDuringCreateOrUpdate(ctx, fromValueTransformer)
				to.SetValueTransformer(ctx, toValueTransformer)
			}
		}
	}
}

func (to *KafkaOptions_SdkV2) SyncFieldsDuringRead(ctx context.Context, from KafkaOptions_SdkV2) {
	if !from.ClientConfig.IsNull() && !from.ClientConfig.IsUnknown() && to.ClientConfig.IsNull() && len(from.ClientConfig.Elements()) == 0 {
		// The default representation of an empty map for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty map for ClientConfig, and the deserialized field value is Null,
		// set the resulting resource state to the empty map to match the planned value.
		to.ClientConfig = from.ClientConfig
	}
	if !from.KeyTransformer.IsNull() && !from.KeyTransformer.IsUnknown() {
		if toKeyTransformer, ok := to.GetKeyTransformer(ctx); ok {
			if fromKeyTransformer, ok := from.GetKeyTransformer(ctx); ok {
				toKeyTransformer.SyncFieldsDuringRead(ctx, fromKeyTransformer)
				to.SetKeyTransformer(ctx, toKeyTransformer)
			}
		}
	}
	if !from.Topics.IsNull() && !from.Topics.IsUnknown() && to.Topics.IsNull() && len(from.Topics.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Topics, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Topics = from.Topics
	}
	if !from.ValueTransformer.IsNull() && !from.ValueTransformer.IsUnknown() {
		if toValueTransformer, ok := to.GetValueTransformer(ctx); ok {
			if fromValueTransformer, ok := from.GetValueTransformer(ctx); ok {
				toValueTransformer.SyncFieldsDuringRead(ctx, fromValueTransformer)
				to.SetValueTransformer(ctx, toValueTransformer)
			}
		}
	}
}

func (m KafkaOptions_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["client_config"] = attrs["client_config"].SetOptional()
	attrs["key_transformer"] = attrs["key_transformer"].SetOptional()
	attrs["key_transformer"] = attrs["key_transformer"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["max_offsets_per_trigger"] = attrs["max_offsets_per_trigger"].SetOptional()
	attrs["starting_offset"] = attrs["starting_offset"].SetOptional()
	attrs["topic_pattern"] = attrs["topic_pattern"].SetOptional()
	attrs["topics"] = attrs["topics"].SetOptional()
	attrs["value_transformer"] = attrs["value_transformer"].SetOptional()
	attrs["value_transformer"] = attrs["value_transformer"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in KafkaOptions.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m KafkaOptions_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"client_config":     reflect.TypeFor[types.String](),
		"key_transformer":   reflect.TypeFor[Transformer_SdkV2](),
		"topics":            reflect.TypeFor[types.String](),
		"value_transformer": reflect.TypeFor[Transformer_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, KafkaOptions_SdkV2
// only implements ToObjectValue() and Type().
func (m KafkaOptions_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"client_config":           m.ClientConfig,
			"key_transformer":         m.KeyTransformer,
			"max_offsets_per_trigger": m.MaxOffsetsPerTrigger,
			"starting_offset":         m.StartingOffset,
			"topic_pattern":           m.TopicPattern,
			"topics":                  m.Topics,
			"value_transformer":       m.ValueTransformer,
		})
}

// Type implements basetypes.ObjectValuable.
func (m KafkaOptions_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"client_config": basetypes.MapType{
				ElemType: types.StringType,
			},
			"key_transformer": basetypes.ListType{
				ElemType: Transformer_SdkV2{}.Type(ctx),
			},
			"max_offsets_per_trigger": types.Int64Type,
			"starting_offset":         types.StringType,
			"topic_pattern":           types.StringType,
			"topics": basetypes.ListType{
				ElemType: types.StringType,
			},
			"value_transformer": basetypes.ListType{
				ElemType: Transformer_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetClientConfig returns the value of the ClientConfig field in KafkaOptions_SdkV2 as
// a map of string to types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *KafkaOptions_SdkV2) GetClientConfig(ctx context.Context) (map[string]types.String, bool) {
	if m.ClientConfig.IsNull() || m.ClientConfig.IsUnknown() {
		return nil, false
	}
	var v map[string]types.String
	d := m.ClientConfig.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetClientConfig sets the value of the ClientConfig field in KafkaOptions_SdkV2.
func (m *KafkaOptions_SdkV2) SetClientConfig(ctx context.Context, v map[string]types.String) {
	vs := make(map[string]attr.Value, len(v))
	for k, e := range v {
		vs[k] = e
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["client_config"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.ClientConfig = types.MapValueMust(t, vs)
}

// GetKeyTransformer returns the value of the KeyTransformer field in KafkaOptions_SdkV2 as
// a Transformer_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *KafkaOptions_SdkV2) GetKeyTransformer(ctx context.Context) (Transformer_SdkV2, bool) {
	var e Transformer_SdkV2
	if m.KeyTransformer.IsNull() || m.KeyTransformer.IsUnknown() {
		return e, false
	}
	var v []Transformer_SdkV2
	d := m.KeyTransformer.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetKeyTransformer sets the value of the KeyTransformer field in KafkaOptions_SdkV2.
func (m *KafkaOptions_SdkV2) SetKeyTransformer(ctx context.Context, v Transformer_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["key_transformer"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.KeyTransformer = types.ListValueMust(t, vs)
}

// GetTopics returns the value of the Topics field in KafkaOptions_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *KafkaOptions_SdkV2) GetTopics(ctx context.Context) ([]types.String, bool) {
	if m.Topics.IsNull() || m.Topics.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.Topics.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetTopics sets the value of the Topics field in KafkaOptions_SdkV2.
func (m *KafkaOptions_SdkV2) SetTopics(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["topics"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Topics = types.ListValueMust(t, vs)
}

// GetValueTransformer returns the value of the ValueTransformer field in KafkaOptions_SdkV2 as
// a Transformer_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *KafkaOptions_SdkV2) GetValueTransformer(ctx context.Context) (Transformer_SdkV2, bool) {
	var e Transformer_SdkV2
	if m.ValueTransformer.IsNull() || m.ValueTransformer.IsUnknown() {
		return e, false
	}
	var v []Transformer_SdkV2
	d := m.ValueTransformer.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetValueTransformer sets the value of the ValueTransformer field in KafkaOptions_SdkV2.
func (m *KafkaOptions_SdkV2) SetValueTransformer(ctx context.Context, v Transformer_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["value_transformer"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.ValueTransformer = types.ListValueMust(t, vs)
}

// LinkedIn Ads specific options for ingestion. sync_start_date and
// lookback_window_days apply to both the prebuilt analytics tables and custom
// reports. custom_report_options defines a custom (user-defined) adAnalytics
// report and is only valid on a table object.
type LinkedInAdsOptions_SdkV2 struct {
	// (Optional) Custom report definition. Only valid on a table object. When
	// set, the table is synthesized from /rest/adAnalytics using the finder,
	// pivots, time granularity and metrics here. When unset, the table must
	// match one of the connector's prebuilt sources.
	CustomReportOptions types.List `tfsdk:"custom_report_options"`
	// (Optional) Days to look back during incremental sync for late-arriving
	// data. If not specified, defaults to 30 days.
	LookbackWindowDays types.Int64 `tfsdk:"lookback_window_days"`
	// (Optional) Start date for the initial sync of report tables, YYYY-MM-DD.
	// Earliest date from which to sync historical data; overrides the default
	// when set. For finder attributedRevenueMetrics, this must be between 30
	// and 366 days before today. If not specified, defaults to 1 year of
	// history.
	SyncStartDate types.String `tfsdk:"sync_start_date"`
}

func (to *LinkedInAdsOptions_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from LinkedInAdsOptions_SdkV2) {
	if !from.CustomReportOptions.IsNull() && !from.CustomReportOptions.IsUnknown() {
		if toCustomReportOptions, ok := to.GetCustomReportOptions(ctx); ok {
			if fromCustomReportOptions, ok := from.GetCustomReportOptions(ctx); ok {
				// Recursively sync the fields of CustomReportOptions
				toCustomReportOptions.SyncFieldsDuringCreateOrUpdate(ctx, fromCustomReportOptions)
				to.SetCustomReportOptions(ctx, toCustomReportOptions)
			}
		}
	}
}

func (to *LinkedInAdsOptions_SdkV2) SyncFieldsDuringRead(ctx context.Context, from LinkedInAdsOptions_SdkV2) {
	if !from.CustomReportOptions.IsNull() && !from.CustomReportOptions.IsUnknown() {
		if toCustomReportOptions, ok := to.GetCustomReportOptions(ctx); ok {
			if fromCustomReportOptions, ok := from.GetCustomReportOptions(ctx); ok {
				toCustomReportOptions.SyncFieldsDuringRead(ctx, fromCustomReportOptions)
				to.SetCustomReportOptions(ctx, toCustomReportOptions)
			}
		}
	}
}

func (m LinkedInAdsOptions_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["custom_report_options"] = attrs["custom_report_options"].SetOptional()
	attrs["custom_report_options"] = attrs["custom_report_options"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["lookback_window_days"] = attrs["lookback_window_days"].SetOptional()
	attrs["sync_start_date"] = attrs["sync_start_date"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in LinkedInAdsOptions.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m LinkedInAdsOptions_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"custom_report_options": reflect.TypeFor[LinkedInAdsOptionsLinkedInAdsCustomReportOptions_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, LinkedInAdsOptions_SdkV2
// only implements ToObjectValue() and Type().
func (m LinkedInAdsOptions_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"custom_report_options": m.CustomReportOptions,
			"lookback_window_days":  m.LookbackWindowDays,
			"sync_start_date":       m.SyncStartDate,
		})
}

// Type implements basetypes.ObjectValuable.
func (m LinkedInAdsOptions_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"custom_report_options": basetypes.ListType{
				ElemType: LinkedInAdsOptionsLinkedInAdsCustomReportOptions_SdkV2{}.Type(ctx),
			},
			"lookback_window_days": types.Int64Type,
			"sync_start_date":      types.StringType,
		},
	}
}

// GetCustomReportOptions returns the value of the CustomReportOptions field in LinkedInAdsOptions_SdkV2 as
// a LinkedInAdsOptionsLinkedInAdsCustomReportOptions_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *LinkedInAdsOptions_SdkV2) GetCustomReportOptions(ctx context.Context) (LinkedInAdsOptionsLinkedInAdsCustomReportOptions_SdkV2, bool) {
	var e LinkedInAdsOptionsLinkedInAdsCustomReportOptions_SdkV2
	if m.CustomReportOptions.IsNull() || m.CustomReportOptions.IsUnknown() {
		return e, false
	}
	var v []LinkedInAdsOptionsLinkedInAdsCustomReportOptions_SdkV2
	d := m.CustomReportOptions.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetCustomReportOptions sets the value of the CustomReportOptions field in LinkedInAdsOptions_SdkV2.
func (m *LinkedInAdsOptions_SdkV2) SetCustomReportOptions(ctx context.Context, v LinkedInAdsOptionsLinkedInAdsCustomReportOptions_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["custom_report_options"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.CustomReportOptions = types.ListValueMust(t, vs)
}

// User-defined custom report for the LinkedIn Ads connector. The destination
// table name comes from the enclosing TableSpec.destination_table, the start
// date from the enclosing LinkedInAdsOptions.sync_start_date, and the account
// it runs against from the source schema (namespace) -- none are repeated here.
type LinkedInAdsOptionsLinkedInAdsCustomReportOptions_SdkV2 struct {
	// (Required) Entity pivots to group by; count/constraints depend on finder.
	EntityGranularity types.List `tfsdk:"entity_granularity"`
	// (Required) adAnalytics finder. See LinkedInAdsFinder.
	Finder types.String `tfsdk:"finder"`
	// (Optional) LinkedIn metric names for the report. Open vocabulary (not an
	// enum): the valid set is large (~100) and evolves with the LinkedIn
	// adAnalytics API, so values are passed through verbatim. If empty, a
	// pivot-safe default core set is ingested: impressions, clicks,
	// costInLocalCurrency, externalWebsiteConversions (valid for every pivot).
	// Ignored for attributedRevenueMetrics (always returns the full
	// RevenueAttributionMetrics struct).
	Metrics types.List `tfsdk:"metrics"`
	// (Optional) Time aggregation. Defaults to DAILY when unspecified. Used by
	// analytics/statistics; ignored for attributedRevenueMetrics.
	TimeGranularity types.String `tfsdk:"time_granularity"`
}

func (to *LinkedInAdsOptionsLinkedInAdsCustomReportOptions_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from LinkedInAdsOptionsLinkedInAdsCustomReportOptions_SdkV2) {
	if !from.EntityGranularity.IsNull() && !from.EntityGranularity.IsUnknown() && to.EntityGranularity.IsNull() && len(from.EntityGranularity.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for EntityGranularity, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.EntityGranularity = from.EntityGranularity
	}
	if !from.Metrics.IsNull() && !from.Metrics.IsUnknown() && to.Metrics.IsNull() && len(from.Metrics.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Metrics, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Metrics = from.Metrics
	}
}

func (to *LinkedInAdsOptionsLinkedInAdsCustomReportOptions_SdkV2) SyncFieldsDuringRead(ctx context.Context, from LinkedInAdsOptionsLinkedInAdsCustomReportOptions_SdkV2) {
	if !from.EntityGranularity.IsNull() && !from.EntityGranularity.IsUnknown() && to.EntityGranularity.IsNull() && len(from.EntityGranularity.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for EntityGranularity, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.EntityGranularity = from.EntityGranularity
	}
	if !from.Metrics.IsNull() && !from.Metrics.IsUnknown() && to.Metrics.IsNull() && len(from.Metrics.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Metrics, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Metrics = from.Metrics
	}
}

func (m LinkedInAdsOptionsLinkedInAdsCustomReportOptions_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["entity_granularity"] = attrs["entity_granularity"].SetOptional()
	attrs["finder"] = attrs["finder"].SetRequired()
	attrs["metrics"] = attrs["metrics"].SetOptional()
	attrs["time_granularity"] = attrs["time_granularity"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in LinkedInAdsOptionsLinkedInAdsCustomReportOptions.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m LinkedInAdsOptionsLinkedInAdsCustomReportOptions_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"entity_granularity": reflect.TypeFor[types.String](),
		"metrics":            reflect.TypeFor[types.String](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, LinkedInAdsOptionsLinkedInAdsCustomReportOptions_SdkV2
// only implements ToObjectValue() and Type().
func (m LinkedInAdsOptionsLinkedInAdsCustomReportOptions_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"entity_granularity": m.EntityGranularity,
			"finder":             m.Finder,
			"metrics":            m.Metrics,
			"time_granularity":   m.TimeGranularity,
		})
}

// Type implements basetypes.ObjectValuable.
func (m LinkedInAdsOptionsLinkedInAdsCustomReportOptions_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"entity_granularity": basetypes.ListType{
				ElemType: types.StringType,
			},
			"finder": types.StringType,
			"metrics": basetypes.ListType{
				ElemType: types.StringType,
			},
			"time_granularity": types.StringType,
		},
	}
}

// GetEntityGranularity returns the value of the EntityGranularity field in LinkedInAdsOptionsLinkedInAdsCustomReportOptions_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *LinkedInAdsOptionsLinkedInAdsCustomReportOptions_SdkV2) GetEntityGranularity(ctx context.Context) ([]types.String, bool) {
	if m.EntityGranularity.IsNull() || m.EntityGranularity.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.EntityGranularity.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetEntityGranularity sets the value of the EntityGranularity field in LinkedInAdsOptionsLinkedInAdsCustomReportOptions_SdkV2.
func (m *LinkedInAdsOptionsLinkedInAdsCustomReportOptions_SdkV2) SetEntityGranularity(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["entity_granularity"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.EntityGranularity = types.ListValueMust(t, vs)
}

// GetMetrics returns the value of the Metrics field in LinkedInAdsOptionsLinkedInAdsCustomReportOptions_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *LinkedInAdsOptionsLinkedInAdsCustomReportOptions_SdkV2) GetMetrics(ctx context.Context) ([]types.String, bool) {
	if m.Metrics.IsNull() || m.Metrics.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.Metrics.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetMetrics sets the value of the Metrics field in LinkedInAdsOptionsLinkedInAdsCustomReportOptions_SdkV2.
func (m *LinkedInAdsOptionsLinkedInAdsCustomReportOptions_SdkV2) SetMetrics(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["metrics"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Metrics = types.ListValueMust(t, vs)
}

type ListGraphElementsRequest_SdkV2 struct {
	// Maximum number of elements to return in one page. The server picks a
	// default when unset and caps larger values.
	PageSize types.Int64 `tfsdk:"-"`
	// Page token from a previous response's next_page_token. pipeline_id and
	// update_id must match the request that returned the token.
	PageToken types.String `tfsdk:"-"`
	// ID of the pipeline.
	PipelineId types.String `tfsdk:"-"`
	// ID of the pipeline update. The update must have completed.
	UpdateId types.String `tfsdk:"-"`
}

func (to *ListGraphElementsRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListGraphElementsRequest_SdkV2) {
}

func (to *ListGraphElementsRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ListGraphElementsRequest_SdkV2) {
}

func (m ListGraphElementsRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["pipeline_id"] = attrs["pipeline_id"].SetRequired()
	attrs["update_id"] = attrs["update_id"].SetRequired()
	attrs["page_size"] = attrs["page_size"].SetOptional()
	attrs["page_token"] = attrs["page_token"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListGraphElementsRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListGraphElementsRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListGraphElementsRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m ListGraphElementsRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"page_size":   m.PageSize,
			"page_token":  m.PageToken,
			"pipeline_id": m.PipelineId,
			"update_id":   m.UpdateId,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListGraphElementsRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"page_size":   types.Int64Type,
			"page_token":  types.StringType,
			"pipeline_id": types.StringType,
			"update_id":   types.StringType,
		},
	}
}

// Response of ListGraphElements.
type ListGraphElementsResponse_SdkV2 struct {
	// The graph elements. Across the pages of one request, each element is
	// returned exactly once. An element's inputs can reference elements on any
	// page.
	GraphElements types.List `tfsdk:"graph_elements"`
	// Token to retrieve the next page of elements. Unset on the last page.
	NextPageToken types.String `tfsdk:"next_page_token"`
}

func (to *ListGraphElementsResponse_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListGraphElementsResponse_SdkV2) {
	if !from.GraphElements.IsNull() && !from.GraphElements.IsUnknown() && to.GraphElements.IsNull() && len(from.GraphElements.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for GraphElements, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.GraphElements = from.GraphElements
	}
	if !from.GraphElements.IsNull() && !from.GraphElements.IsUnknown() {
		if toGraphElements, ok := to.GetGraphElements(ctx); ok {
			if fromGraphElements, ok := from.GetGraphElements(ctx); ok {
				// Recursively sync the fields of each GraphElements element by position.
				for i := range toGraphElements {
					if i < len(fromGraphElements) {
						toGraphElements[i].SyncFieldsDuringCreateOrUpdate(ctx, fromGraphElements[i])
					}
				}
				to.SetGraphElements(ctx, toGraphElements)
			}
		}
	}
}

func (to *ListGraphElementsResponse_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ListGraphElementsResponse_SdkV2) {
	if !from.GraphElements.IsNull() && !from.GraphElements.IsUnknown() && to.GraphElements.IsNull() && len(from.GraphElements.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for GraphElements, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.GraphElements = from.GraphElements
	}
	if !from.GraphElements.IsNull() && !from.GraphElements.IsUnknown() {
		if toGraphElements, ok := to.GetGraphElements(ctx); ok {
			if fromGraphElements, ok := from.GetGraphElements(ctx); ok {
				for i := range toGraphElements {
					if i < len(fromGraphElements) {
						toGraphElements[i].SyncFieldsDuringRead(ctx, fromGraphElements[i])
					}
				}
				to.SetGraphElements(ctx, toGraphElements)
			}
		}
	}
}

func (m ListGraphElementsResponse_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["graph_elements"] = attrs["graph_elements"].SetOptional()
	attrs["next_page_token"] = attrs["next_page_token"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListGraphElementsResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListGraphElementsResponse_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"graph_elements": reflect.TypeFor[GraphElement_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListGraphElementsResponse_SdkV2
// only implements ToObjectValue() and Type().
func (m ListGraphElementsResponse_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"graph_elements":  m.GraphElements,
			"next_page_token": m.NextPageToken,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListGraphElementsResponse_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"graph_elements": basetypes.ListType{
				ElemType: GraphElement_SdkV2{}.Type(ctx),
			},
			"next_page_token": types.StringType,
		},
	}
}

// GetGraphElements returns the value of the GraphElements field in ListGraphElementsResponse_SdkV2 as
// a slice of GraphElement_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *ListGraphElementsResponse_SdkV2) GetGraphElements(ctx context.Context) ([]GraphElement_SdkV2, bool) {
	if m.GraphElements.IsNull() || m.GraphElements.IsUnknown() {
		return nil, false
	}
	var v []GraphElement_SdkV2
	d := m.GraphElements.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetGraphElements sets the value of the GraphElements field in ListGraphElementsResponse_SdkV2.
func (m *ListGraphElementsResponse_SdkV2) SetGraphElements(ctx context.Context, v []GraphElement_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["graph_elements"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.GraphElements = types.ListValueMust(t, vs)
}

type ListPipelineEventsRequest_SdkV2 struct {
	// Criteria to select a subset of results, expressed using a SQL-like
	// syntax. The supported filters are: 1. level='INFO' (or WARN or ERROR) 2.
	// level in ('INFO', 'WARN') 3. id='[event-id]' 4. timestamp > 'TIMESTAMP'
	// (or >=,<,<=,=)
	//
	// Composite expressions are supported, for example: level in ('ERROR',
	// 'WARN') AND timestamp> '2021-07-22T06:37:33.083Z'
	Filter types.String `tfsdk:"-"`
	// Max number of entries to return in a single page. The system may return
	// fewer than max_results events in a response, even if there are more
	// events available.
	MaxResults types.Int64 `tfsdk:"-"`
	// A string indicating a sort order by timestamp for the results, for
	// example, ["timestamp asc"]. The sort order can be ascending or
	// descending. By default, events are returned in descending order by
	// timestamp.
	OrderBy types.List `tfsdk:"-"`
	// Page token returned by previous call. This field is mutually exclusive
	// with all fields in this request except max_results. An error is returned
	// if any fields other than max_results are set when this field is set.
	PageToken types.String `tfsdk:"-"`
	// The pipeline to return events for.
	PipelineId types.String `tfsdk:"-"`
}

func (to *ListPipelineEventsRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListPipelineEventsRequest_SdkV2) {
	if !from.OrderBy.IsNull() && !from.OrderBy.IsUnknown() && to.OrderBy.IsNull() && len(from.OrderBy.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for OrderBy, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.OrderBy = from.OrderBy
	}
}

func (to *ListPipelineEventsRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ListPipelineEventsRequest_SdkV2) {
	if !from.OrderBy.IsNull() && !from.OrderBy.IsUnknown() && to.OrderBy.IsNull() && len(from.OrderBy.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for OrderBy, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.OrderBy = from.OrderBy
	}
}

func (m ListPipelineEventsRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["pipeline_id"] = attrs["pipeline_id"].SetRequired()
	attrs["page_token"] = attrs["page_token"].SetOptional()
	attrs["max_results"] = attrs["max_results"].SetOptional()
	attrs["order_by"] = attrs["order_by"].SetOptional()
	attrs["filter"] = attrs["filter"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListPipelineEventsRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListPipelineEventsRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"order_by": reflect.TypeFor[types.String](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListPipelineEventsRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m ListPipelineEventsRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"filter":      m.Filter,
			"max_results": m.MaxResults,
			"order_by":    m.OrderBy,
			"page_token":  m.PageToken,
			"pipeline_id": m.PipelineId,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListPipelineEventsRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"filter":      types.StringType,
			"max_results": types.Int64Type,
			"order_by": basetypes.ListType{
				ElemType: types.StringType,
			},
			"page_token":  types.StringType,
			"pipeline_id": types.StringType,
		},
	}
}

// GetOrderBy returns the value of the OrderBy field in ListPipelineEventsRequest_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *ListPipelineEventsRequest_SdkV2) GetOrderBy(ctx context.Context) ([]types.String, bool) {
	if m.OrderBy.IsNull() || m.OrderBy.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.OrderBy.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetOrderBy sets the value of the OrderBy field in ListPipelineEventsRequest_SdkV2.
func (m *ListPipelineEventsRequest_SdkV2) SetOrderBy(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["order_by"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.OrderBy = types.ListValueMust(t, vs)
}

type ListPipelineEventsResponse_SdkV2 struct {
	// The list of events matching the request criteria.
	Events types.List `tfsdk:"events"`
	// If present, a token to fetch the next page of events.
	NextPageToken types.String `tfsdk:"next_page_token"`
	// If present, a token to fetch the previous page of events.
	PrevPageToken types.String `tfsdk:"prev_page_token"`
}

func (to *ListPipelineEventsResponse_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListPipelineEventsResponse_SdkV2) {
	if !from.Events.IsNull() && !from.Events.IsUnknown() && to.Events.IsNull() && len(from.Events.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Events, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Events = from.Events
	}
	if !from.Events.IsNull() && !from.Events.IsUnknown() {
		if toEvents, ok := to.GetEvents(ctx); ok {
			if fromEvents, ok := from.GetEvents(ctx); ok {
				// Recursively sync the fields of each Events element by position.
				for i := range toEvents {
					if i < len(fromEvents) {
						toEvents[i].SyncFieldsDuringCreateOrUpdate(ctx, fromEvents[i])
					}
				}
				to.SetEvents(ctx, toEvents)
			}
		}
	}
}

func (to *ListPipelineEventsResponse_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ListPipelineEventsResponse_SdkV2) {
	if !from.Events.IsNull() && !from.Events.IsUnknown() && to.Events.IsNull() && len(from.Events.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Events, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Events = from.Events
	}
	if !from.Events.IsNull() && !from.Events.IsUnknown() {
		if toEvents, ok := to.GetEvents(ctx); ok {
			if fromEvents, ok := from.GetEvents(ctx); ok {
				for i := range toEvents {
					if i < len(fromEvents) {
						toEvents[i].SyncFieldsDuringRead(ctx, fromEvents[i])
					}
				}
				to.SetEvents(ctx, toEvents)
			}
		}
	}
}

func (m ListPipelineEventsResponse_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["events"] = attrs["events"].SetOptional()
	attrs["next_page_token"] = attrs["next_page_token"].SetOptional()
	attrs["prev_page_token"] = attrs["prev_page_token"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListPipelineEventsResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListPipelineEventsResponse_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"events": reflect.TypeFor[PipelineEvent_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListPipelineEventsResponse_SdkV2
// only implements ToObjectValue() and Type().
func (m ListPipelineEventsResponse_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"events":          m.Events,
			"next_page_token": m.NextPageToken,
			"prev_page_token": m.PrevPageToken,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListPipelineEventsResponse_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"events": basetypes.ListType{
				ElemType: PipelineEvent_SdkV2{}.Type(ctx),
			},
			"next_page_token": types.StringType,
			"prev_page_token": types.StringType,
		},
	}
}

// GetEvents returns the value of the Events field in ListPipelineEventsResponse_SdkV2 as
// a slice of PipelineEvent_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *ListPipelineEventsResponse_SdkV2) GetEvents(ctx context.Context) ([]PipelineEvent_SdkV2, bool) {
	if m.Events.IsNull() || m.Events.IsUnknown() {
		return nil, false
	}
	var v []PipelineEvent_SdkV2
	d := m.Events.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetEvents sets the value of the Events field in ListPipelineEventsResponse_SdkV2.
func (m *ListPipelineEventsResponse_SdkV2) SetEvents(ctx context.Context, v []PipelineEvent_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["events"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Events = types.ListValueMust(t, vs)
}

type ListPipelinesRequest_SdkV2 struct {
	// Select a subset of results based on the specified criteria. The supported
	// filters are:
	//
	// * `notebook='<path>'` to select pipelines that reference the provided
	// notebook path. * `name LIKE '[pattern]'` to select pipelines with a name
	// that matches pattern. Wildcards are supported, for example: `name LIKE
	// '%shopping%'`
	//
	// Composite filters are not supported. This field is optional.
	Filter types.String `tfsdk:"-"`
	// The maximum number of entries to return in a single page. The system may
	// return fewer than max_results pipelines in a response, even if there are
	// more pipelines available. This field is optional. The default value is
	// 25. The maximum value is 100. An error is returned if the value of
	// max_results is greater than 100.
	MaxResults types.Int64 `tfsdk:"-"`
	// A list of strings specifying the order of results. The supported order_by
	// field is id. The default is id asc. This field is optional.
	OrderBy types.List `tfsdk:"-"`
	// Page token returned by previous call
	PageToken types.String `tfsdk:"-"`
}

func (to *ListPipelinesRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListPipelinesRequest_SdkV2) {
	if !from.OrderBy.IsNull() && !from.OrderBy.IsUnknown() && to.OrderBy.IsNull() && len(from.OrderBy.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for OrderBy, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.OrderBy = from.OrderBy
	}
}

func (to *ListPipelinesRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ListPipelinesRequest_SdkV2) {
	if !from.OrderBy.IsNull() && !from.OrderBy.IsUnknown() && to.OrderBy.IsNull() && len(from.OrderBy.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for OrderBy, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.OrderBy = from.OrderBy
	}
}

func (m ListPipelinesRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["page_token"] = attrs["page_token"].SetOptional()
	attrs["max_results"] = attrs["max_results"].SetOptional()
	attrs["order_by"] = attrs["order_by"].SetOptional()
	attrs["filter"] = attrs["filter"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListPipelinesRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListPipelinesRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"order_by": reflect.TypeFor[types.String](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListPipelinesRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m ListPipelinesRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"filter":      m.Filter,
			"max_results": m.MaxResults,
			"order_by":    m.OrderBy,
			"page_token":  m.PageToken,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListPipelinesRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"filter":      types.StringType,
			"max_results": types.Int64Type,
			"order_by": basetypes.ListType{
				ElemType: types.StringType,
			},
			"page_token": types.StringType,
		},
	}
}

// GetOrderBy returns the value of the OrderBy field in ListPipelinesRequest_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *ListPipelinesRequest_SdkV2) GetOrderBy(ctx context.Context) ([]types.String, bool) {
	if m.OrderBy.IsNull() || m.OrderBy.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.OrderBy.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetOrderBy sets the value of the OrderBy field in ListPipelinesRequest_SdkV2.
func (m *ListPipelinesRequest_SdkV2) SetOrderBy(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["order_by"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.OrderBy = types.ListValueMust(t, vs)
}

type ListPipelinesResponse_SdkV2 struct {
	// If present, a token to fetch the next page of pipelines.
	NextPageToken types.String `tfsdk:"next_page_token"`
	// The list of pipelines matching the request criteria.
	Statuses types.List `tfsdk:"statuses"`
}

func (to *ListPipelinesResponse_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListPipelinesResponse_SdkV2) {
	if !from.Statuses.IsNull() && !from.Statuses.IsUnknown() && to.Statuses.IsNull() && len(from.Statuses.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Statuses, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Statuses = from.Statuses
	}
	if !from.Statuses.IsNull() && !from.Statuses.IsUnknown() {
		if toStatuses, ok := to.GetStatuses(ctx); ok {
			if fromStatuses, ok := from.GetStatuses(ctx); ok {
				// Recursively sync the fields of each Statuses element by position.
				for i := range toStatuses {
					if i < len(fromStatuses) {
						toStatuses[i].SyncFieldsDuringCreateOrUpdate(ctx, fromStatuses[i])
					}
				}
				to.SetStatuses(ctx, toStatuses)
			}
		}
	}
}

func (to *ListPipelinesResponse_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ListPipelinesResponse_SdkV2) {
	if !from.Statuses.IsNull() && !from.Statuses.IsUnknown() && to.Statuses.IsNull() && len(from.Statuses.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Statuses, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Statuses = from.Statuses
	}
	if !from.Statuses.IsNull() && !from.Statuses.IsUnknown() {
		if toStatuses, ok := to.GetStatuses(ctx); ok {
			if fromStatuses, ok := from.GetStatuses(ctx); ok {
				for i := range toStatuses {
					if i < len(fromStatuses) {
						toStatuses[i].SyncFieldsDuringRead(ctx, fromStatuses[i])
					}
				}
				to.SetStatuses(ctx, toStatuses)
			}
		}
	}
}

func (m ListPipelinesResponse_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["next_page_token"] = attrs["next_page_token"].SetOptional()
	attrs["statuses"] = attrs["statuses"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListPipelinesResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListPipelinesResponse_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"statuses": reflect.TypeFor[PipelineStateInfo_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListPipelinesResponse_SdkV2
// only implements ToObjectValue() and Type().
func (m ListPipelinesResponse_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"next_page_token": m.NextPageToken,
			"statuses":        m.Statuses,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListPipelinesResponse_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"next_page_token": types.StringType,
			"statuses": basetypes.ListType{
				ElemType: PipelineStateInfo_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetStatuses returns the value of the Statuses field in ListPipelinesResponse_SdkV2 as
// a slice of PipelineStateInfo_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *ListPipelinesResponse_SdkV2) GetStatuses(ctx context.Context) ([]PipelineStateInfo_SdkV2, bool) {
	if m.Statuses.IsNull() || m.Statuses.IsUnknown() {
		return nil, false
	}
	var v []PipelineStateInfo_SdkV2
	d := m.Statuses.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetStatuses sets the value of the Statuses field in ListPipelinesResponse_SdkV2.
func (m *ListPipelinesResponse_SdkV2) SetStatuses(ctx context.Context, v []PipelineStateInfo_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["statuses"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Statuses = types.ListValueMust(t, vs)
}

type ListUpdatesRequest_SdkV2 struct {
	// Max number of entries to return in a single page.
	MaxResults types.Int64 `tfsdk:"-"`
	// Page token returned by previous call
	PageToken types.String `tfsdk:"-"`
	// The pipeline to return updates for.
	PipelineId types.String `tfsdk:"-"`
	// If present, returns updates until and including this update_id.
	UntilUpdateId types.String `tfsdk:"-"`
}

func (to *ListUpdatesRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListUpdatesRequest_SdkV2) {
}

func (to *ListUpdatesRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ListUpdatesRequest_SdkV2) {
}

func (m ListUpdatesRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["pipeline_id"] = attrs["pipeline_id"].SetRequired()
	attrs["page_token"] = attrs["page_token"].SetOptional()
	attrs["max_results"] = attrs["max_results"].SetOptional()
	attrs["until_update_id"] = attrs["until_update_id"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListUpdatesRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListUpdatesRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListUpdatesRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m ListUpdatesRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"max_results":     m.MaxResults,
			"page_token":      m.PageToken,
			"pipeline_id":     m.PipelineId,
			"until_update_id": m.UntilUpdateId,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListUpdatesRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"max_results":     types.Int64Type,
			"page_token":      types.StringType,
			"pipeline_id":     types.StringType,
			"until_update_id": types.StringType,
		},
	}
}

type ListUpdatesResponse_SdkV2 struct {
	// If present, then there are more results, and this a token to be used in a
	// subsequent request to fetch the next page.
	NextPageToken types.String `tfsdk:"next_page_token"`
	// If present, then this token can be used in a subsequent request to fetch
	// the previous page.
	PrevPageToken types.String `tfsdk:"prev_page_token"`
	// The updates for the pipeline, ordered with the newest update first.
	Updates types.List `tfsdk:"updates"`
}

func (to *ListUpdatesResponse_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListUpdatesResponse_SdkV2) {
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

func (to *ListUpdatesResponse_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ListUpdatesResponse_SdkV2) {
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

func (m ListUpdatesResponse_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["next_page_token"] = attrs["next_page_token"].SetOptional()
	attrs["prev_page_token"] = attrs["prev_page_token"].SetOptional()
	attrs["updates"] = attrs["updates"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListUpdatesResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListUpdatesResponse_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"updates": reflect.TypeFor[UpdateInfo_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListUpdatesResponse_SdkV2
// only implements ToObjectValue() and Type().
func (m ListUpdatesResponse_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"next_page_token": m.NextPageToken,
			"prev_page_token": m.PrevPageToken,
			"updates":         m.Updates,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListUpdatesResponse_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"next_page_token": types.StringType,
			"prev_page_token": types.StringType,
			"updates": basetypes.ListType{
				ElemType: UpdateInfo_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetUpdates returns the value of the Updates field in ListUpdatesResponse_SdkV2 as
// a slice of UpdateInfo_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *ListUpdatesResponse_SdkV2) GetUpdates(ctx context.Context) ([]UpdateInfo_SdkV2, bool) {
	if m.Updates.IsNull() || m.Updates.IsUnknown() {
		return nil, false
	}
	var v []UpdateInfo_SdkV2
	d := m.Updates.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetUpdates sets the value of the Updates field in ListUpdatesResponse_SdkV2.
func (m *ListUpdatesResponse_SdkV2) SetUpdates(ctx context.Context, v []UpdateInfo_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["updates"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Updates = types.ListValueMust(t, vs)
}

type ManualTrigger_SdkV2 struct {
}

func (to *ManualTrigger_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ManualTrigger_SdkV2) {
}

func (to *ManualTrigger_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ManualTrigger_SdkV2) {
}

func (m ManualTrigger_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ManualTrigger.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ManualTrigger_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ManualTrigger_SdkV2
// only implements ToObjectValue() and Type().
func (m ManualTrigger_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{})
}

// Type implements basetypes.ObjectValuable.
func (m ManualTrigger_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{},
	}
}

// Marketo specific options for ingestion
type MarketoOptions_SdkV2 struct {
	// (Optional) Start date for the initial sync in YYYY-MM-DD format. This
	// determines the earliest date from which to sync historical data. If not
	// specified, complete history is ingested.
	SyncStartDate types.String `tfsdk:"sync_start_date"`
}

func (to *MarketoOptions_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from MarketoOptions_SdkV2) {
}

func (to *MarketoOptions_SdkV2) SyncFieldsDuringRead(ctx context.Context, from MarketoOptions_SdkV2) {
}

func (m MarketoOptions_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["sync_start_date"] = attrs["sync_start_date"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in MarketoOptions.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m MarketoOptions_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, MarketoOptions_SdkV2
// only implements ToObjectValue() and Type().
func (m MarketoOptions_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"sync_start_date": m.SyncStartDate,
		})
}

// Type implements basetypes.ObjectValuable.
func (m MarketoOptions_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"sync_start_date": types.StringType,
		},
	}
}

// Meta Marketing (Meta Ads) specific options for ingestion
type MetaMarketingOptions_SdkV2 struct {
	// (Optional, DEPRECATED — use
	// custom_report_options.action_attribution_windows) Action attribution
	// windows for insights reporting (e.g. "28d_click", "1d_view")
	ActionAttributionWindows types.List `tfsdk:"action_attribution_windows"`
	// (Optional, DEPRECATED — use custom_report_options.action_breakdowns)
	// Action breakdowns
	ActionBreakdowns types.List `tfsdk:"action_breakdowns"`
	// (Optional, DEPRECATED — use custom_report_options.action_report_time)
	// Timing used to report action statistics (impression, conversion, mixed,
	// or lifetime)
	ActionReportTime types.String `tfsdk:"action_report_time"`
	// (Optional, DEPRECATED — use custom_report_options.breakdowns)
	// Breakdowns to configure
	Breakdowns types.List `tfsdk:"breakdowns"`
	// (Optional) Window in days to revisit data during sync to capture updated
	// conversion data from the API, shared by prebuilt and custom reports.
	CustomInsightsLookbackWindow types.Int64 `tfsdk:"custom_insights_lookback_window"`
	// (Optional) Per-table custom report definition. When set, defines the
	// shape of the insights call for this table
	// (level/fields/breakdowns/action_breakdowns/etc.). Supersedes the
	// deprecated flat report-shape fields above.
	CustomReportOptions types.List `tfsdk:"custom_report_options"`
	// (Optional, DEPRECATED — use custom_report_options.level) Granularity of
	// data to pull (account, ad, adset, campaign)
	Level types.String `tfsdk:"level"`
	// (Optional) Start date in yyyy-MM-dd format (e.g. 2025-01-15). Data added
	// after this date will be ingested, shared by prebuilt and custom reports.
	StartDate types.String `tfsdk:"start_date"`
	// (Optional, DEPRECATED — use custom_report_options.time_increment) Value
	// in string by which to aggregate statistics (can take all_days, monthly or
	// number of days)
	TimeIncrement types.String `tfsdk:"time_increment"`
}

func (to *MetaMarketingOptions_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from MetaMarketingOptions_SdkV2) {
	if !from.ActionAttributionWindows.IsNull() && !from.ActionAttributionWindows.IsUnknown() && to.ActionAttributionWindows.IsNull() && len(from.ActionAttributionWindows.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for ActionAttributionWindows, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.ActionAttributionWindows = from.ActionAttributionWindows
	}
	if !from.ActionBreakdowns.IsNull() && !from.ActionBreakdowns.IsUnknown() && to.ActionBreakdowns.IsNull() && len(from.ActionBreakdowns.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for ActionBreakdowns, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.ActionBreakdowns = from.ActionBreakdowns
	}
	if !from.Breakdowns.IsNull() && !from.Breakdowns.IsUnknown() && to.Breakdowns.IsNull() && len(from.Breakdowns.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Breakdowns, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Breakdowns = from.Breakdowns
	}
	if !from.CustomReportOptions.IsNull() && !from.CustomReportOptions.IsUnknown() {
		if toCustomReportOptions, ok := to.GetCustomReportOptions(ctx); ok {
			if fromCustomReportOptions, ok := from.GetCustomReportOptions(ctx); ok {
				// Recursively sync the fields of CustomReportOptions
				toCustomReportOptions.SyncFieldsDuringCreateOrUpdate(ctx, fromCustomReportOptions)
				to.SetCustomReportOptions(ctx, toCustomReportOptions)
			}
		}
	}
}

func (to *MetaMarketingOptions_SdkV2) SyncFieldsDuringRead(ctx context.Context, from MetaMarketingOptions_SdkV2) {
	if !from.ActionAttributionWindows.IsNull() && !from.ActionAttributionWindows.IsUnknown() && to.ActionAttributionWindows.IsNull() && len(from.ActionAttributionWindows.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for ActionAttributionWindows, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.ActionAttributionWindows = from.ActionAttributionWindows
	}
	if !from.ActionBreakdowns.IsNull() && !from.ActionBreakdowns.IsUnknown() && to.ActionBreakdowns.IsNull() && len(from.ActionBreakdowns.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for ActionBreakdowns, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.ActionBreakdowns = from.ActionBreakdowns
	}
	if !from.Breakdowns.IsNull() && !from.Breakdowns.IsUnknown() && to.Breakdowns.IsNull() && len(from.Breakdowns.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Breakdowns, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Breakdowns = from.Breakdowns
	}
	if !from.CustomReportOptions.IsNull() && !from.CustomReportOptions.IsUnknown() {
		if toCustomReportOptions, ok := to.GetCustomReportOptions(ctx); ok {
			if fromCustomReportOptions, ok := from.GetCustomReportOptions(ctx); ok {
				toCustomReportOptions.SyncFieldsDuringRead(ctx, fromCustomReportOptions)
				to.SetCustomReportOptions(ctx, toCustomReportOptions)
			}
		}
	}
}

func (m MetaMarketingOptions_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["action_attribution_windows"] = attrs["action_attribution_windows"].SetOptional()
	attrs["action_breakdowns"] = attrs["action_breakdowns"].SetOptional()
	attrs["action_report_time"] = attrs["action_report_time"].SetOptional()
	attrs["breakdowns"] = attrs["breakdowns"].SetOptional()
	attrs["custom_insights_lookback_window"] = attrs["custom_insights_lookback_window"].SetOptional()
	attrs["custom_report_options"] = attrs["custom_report_options"].SetOptional()
	attrs["custom_report_options"] = attrs["custom_report_options"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["level"] = attrs["level"].SetOptional()
	attrs["start_date"] = attrs["start_date"].SetOptional()
	attrs["time_increment"] = attrs["time_increment"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in MetaMarketingOptions.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m MetaMarketingOptions_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"action_attribution_windows": reflect.TypeFor[types.String](),
		"action_breakdowns":          reflect.TypeFor[types.String](),
		"breakdowns":                 reflect.TypeFor[types.String](),
		"custom_report_options":      reflect.TypeFor[MetaMarketingOptionsMetaMarketingCustomReportOptions_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, MetaMarketingOptions_SdkV2
// only implements ToObjectValue() and Type().
func (m MetaMarketingOptions_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"action_attribution_windows":      m.ActionAttributionWindows,
			"action_breakdowns":               m.ActionBreakdowns,
			"action_report_time":              m.ActionReportTime,
			"breakdowns":                      m.Breakdowns,
			"custom_insights_lookback_window": m.CustomInsightsLookbackWindow,
			"custom_report_options":           m.CustomReportOptions,
			"level":                           m.Level,
			"start_date":                      m.StartDate,
			"time_increment":                  m.TimeIncrement,
		})
}

// Type implements basetypes.ObjectValuable.
func (m MetaMarketingOptions_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"action_attribution_windows": basetypes.ListType{
				ElemType: types.StringType,
			},
			"action_breakdowns": basetypes.ListType{
				ElemType: types.StringType,
			},
			"action_report_time": types.StringType,
			"breakdowns": basetypes.ListType{
				ElemType: types.StringType,
			},
			"custom_insights_lookback_window": types.Int64Type,
			"custom_report_options": basetypes.ListType{
				ElemType: MetaMarketingOptionsMetaMarketingCustomReportOptions_SdkV2{}.Type(ctx),
			},
			"level":          types.StringType,
			"start_date":     types.StringType,
			"time_increment": types.StringType,
		},
	}
}

// GetActionAttributionWindows returns the value of the ActionAttributionWindows field in MetaMarketingOptions_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *MetaMarketingOptions_SdkV2) GetActionAttributionWindows(ctx context.Context) ([]types.String, bool) {
	if m.ActionAttributionWindows.IsNull() || m.ActionAttributionWindows.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.ActionAttributionWindows.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetActionAttributionWindows sets the value of the ActionAttributionWindows field in MetaMarketingOptions_SdkV2.
func (m *MetaMarketingOptions_SdkV2) SetActionAttributionWindows(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["action_attribution_windows"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.ActionAttributionWindows = types.ListValueMust(t, vs)
}

// GetActionBreakdowns returns the value of the ActionBreakdowns field in MetaMarketingOptions_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *MetaMarketingOptions_SdkV2) GetActionBreakdowns(ctx context.Context) ([]types.String, bool) {
	if m.ActionBreakdowns.IsNull() || m.ActionBreakdowns.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.ActionBreakdowns.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetActionBreakdowns sets the value of the ActionBreakdowns field in MetaMarketingOptions_SdkV2.
func (m *MetaMarketingOptions_SdkV2) SetActionBreakdowns(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["action_breakdowns"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.ActionBreakdowns = types.ListValueMust(t, vs)
}

// GetBreakdowns returns the value of the Breakdowns field in MetaMarketingOptions_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *MetaMarketingOptions_SdkV2) GetBreakdowns(ctx context.Context) ([]types.String, bool) {
	if m.Breakdowns.IsNull() || m.Breakdowns.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.Breakdowns.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetBreakdowns sets the value of the Breakdowns field in MetaMarketingOptions_SdkV2.
func (m *MetaMarketingOptions_SdkV2) SetBreakdowns(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["breakdowns"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Breakdowns = types.ListValueMust(t, vs)
}

// GetCustomReportOptions returns the value of the CustomReportOptions field in MetaMarketingOptions_SdkV2 as
// a MetaMarketingOptionsMetaMarketingCustomReportOptions_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *MetaMarketingOptions_SdkV2) GetCustomReportOptions(ctx context.Context) (MetaMarketingOptionsMetaMarketingCustomReportOptions_SdkV2, bool) {
	var e MetaMarketingOptionsMetaMarketingCustomReportOptions_SdkV2
	if m.CustomReportOptions.IsNull() || m.CustomReportOptions.IsUnknown() {
		return e, false
	}
	var v []MetaMarketingOptionsMetaMarketingCustomReportOptions_SdkV2
	d := m.CustomReportOptions.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetCustomReportOptions sets the value of the CustomReportOptions field in MetaMarketingOptions_SdkV2.
func (m *MetaMarketingOptions_SdkV2) SetCustomReportOptions(ctx context.Context, v MetaMarketingOptionsMetaMarketingCustomReportOptions_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["custom_report_options"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.CustomReportOptions = types.ListValueMust(t, vs)
}

// Defines the shape of a single Meta Ads custom report (one /insights call
// shape). start_date, custom_insights_lookback_window live on
// MetaMarketingOptions, not here. Metrics are not customer-selectable; the
// connector returns a fixed standard metric set.
type MetaMarketingOptionsMetaMarketingCustomReportOptions_SdkV2 struct {
	// (Optional) Action attribution windows for insights reporting (e.g.
	// "28d_click", "1d_view")
	ActionAttributionWindows types.List `tfsdk:"action_attribution_windows"`
	// (Optional) Action breakdowns to configure for data aggregation
	ActionBreakdowns types.List `tfsdk:"action_breakdowns"`
	// (Optional) Timing used to report action statistics (impression,
	// conversion, mixed, or lifetime)
	ActionReportTime types.String `tfsdk:"action_report_time"`
	// (Optional) Breakdowns to configure for data aggregation
	Breakdowns types.List `tfsdk:"breakdowns"`
	// (Optional) Granularity of data to pull (account, ad, adset, campaign)
	Level types.String `tfsdk:"level"`
	// (Optional) Value in string by which to aggregate statistics (all_days,
	// monthly or number of days)
	TimeIncrement types.String `tfsdk:"time_increment"`
}

func (to *MetaMarketingOptionsMetaMarketingCustomReportOptions_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from MetaMarketingOptionsMetaMarketingCustomReportOptions_SdkV2) {
	if !from.ActionAttributionWindows.IsNull() && !from.ActionAttributionWindows.IsUnknown() && to.ActionAttributionWindows.IsNull() && len(from.ActionAttributionWindows.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for ActionAttributionWindows, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.ActionAttributionWindows = from.ActionAttributionWindows
	}
	if !from.ActionBreakdowns.IsNull() && !from.ActionBreakdowns.IsUnknown() && to.ActionBreakdowns.IsNull() && len(from.ActionBreakdowns.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for ActionBreakdowns, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.ActionBreakdowns = from.ActionBreakdowns
	}
	if !from.Breakdowns.IsNull() && !from.Breakdowns.IsUnknown() && to.Breakdowns.IsNull() && len(from.Breakdowns.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Breakdowns, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Breakdowns = from.Breakdowns
	}
}

func (to *MetaMarketingOptionsMetaMarketingCustomReportOptions_SdkV2) SyncFieldsDuringRead(ctx context.Context, from MetaMarketingOptionsMetaMarketingCustomReportOptions_SdkV2) {
	if !from.ActionAttributionWindows.IsNull() && !from.ActionAttributionWindows.IsUnknown() && to.ActionAttributionWindows.IsNull() && len(from.ActionAttributionWindows.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for ActionAttributionWindows, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.ActionAttributionWindows = from.ActionAttributionWindows
	}
	if !from.ActionBreakdowns.IsNull() && !from.ActionBreakdowns.IsUnknown() && to.ActionBreakdowns.IsNull() && len(from.ActionBreakdowns.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for ActionBreakdowns, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.ActionBreakdowns = from.ActionBreakdowns
	}
	if !from.Breakdowns.IsNull() && !from.Breakdowns.IsUnknown() && to.Breakdowns.IsNull() && len(from.Breakdowns.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Breakdowns, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Breakdowns = from.Breakdowns
	}
}

func (m MetaMarketingOptionsMetaMarketingCustomReportOptions_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["action_attribution_windows"] = attrs["action_attribution_windows"].SetOptional()
	attrs["action_breakdowns"] = attrs["action_breakdowns"].SetOptional()
	attrs["action_report_time"] = attrs["action_report_time"].SetOptional()
	attrs["breakdowns"] = attrs["breakdowns"].SetOptional()
	attrs["level"] = attrs["level"].SetOptional()
	attrs["time_increment"] = attrs["time_increment"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in MetaMarketingOptionsMetaMarketingCustomReportOptions.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m MetaMarketingOptionsMetaMarketingCustomReportOptions_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"action_attribution_windows": reflect.TypeFor[types.String](),
		"action_breakdowns":          reflect.TypeFor[types.String](),
		"breakdowns":                 reflect.TypeFor[types.String](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, MetaMarketingOptionsMetaMarketingCustomReportOptions_SdkV2
// only implements ToObjectValue() and Type().
func (m MetaMarketingOptionsMetaMarketingCustomReportOptions_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"action_attribution_windows": m.ActionAttributionWindows,
			"action_breakdowns":          m.ActionBreakdowns,
			"action_report_time":         m.ActionReportTime,
			"breakdowns":                 m.Breakdowns,
			"level":                      m.Level,
			"time_increment":             m.TimeIncrement,
		})
}

// Type implements basetypes.ObjectValuable.
func (m MetaMarketingOptionsMetaMarketingCustomReportOptions_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"action_attribution_windows": basetypes.ListType{
				ElemType: types.StringType,
			},
			"action_breakdowns": basetypes.ListType{
				ElemType: types.StringType,
			},
			"action_report_time": types.StringType,
			"breakdowns": basetypes.ListType{
				ElemType: types.StringType,
			},
			"level":          types.StringType,
			"time_increment": types.StringType,
		},
	}
}

// GetActionAttributionWindows returns the value of the ActionAttributionWindows field in MetaMarketingOptionsMetaMarketingCustomReportOptions_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *MetaMarketingOptionsMetaMarketingCustomReportOptions_SdkV2) GetActionAttributionWindows(ctx context.Context) ([]types.String, bool) {
	if m.ActionAttributionWindows.IsNull() || m.ActionAttributionWindows.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.ActionAttributionWindows.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetActionAttributionWindows sets the value of the ActionAttributionWindows field in MetaMarketingOptionsMetaMarketingCustomReportOptions_SdkV2.
func (m *MetaMarketingOptionsMetaMarketingCustomReportOptions_SdkV2) SetActionAttributionWindows(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["action_attribution_windows"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.ActionAttributionWindows = types.ListValueMust(t, vs)
}

// GetActionBreakdowns returns the value of the ActionBreakdowns field in MetaMarketingOptionsMetaMarketingCustomReportOptions_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *MetaMarketingOptionsMetaMarketingCustomReportOptions_SdkV2) GetActionBreakdowns(ctx context.Context) ([]types.String, bool) {
	if m.ActionBreakdowns.IsNull() || m.ActionBreakdowns.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.ActionBreakdowns.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetActionBreakdowns sets the value of the ActionBreakdowns field in MetaMarketingOptionsMetaMarketingCustomReportOptions_SdkV2.
func (m *MetaMarketingOptionsMetaMarketingCustomReportOptions_SdkV2) SetActionBreakdowns(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["action_breakdowns"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.ActionBreakdowns = types.ListValueMust(t, vs)
}

// GetBreakdowns returns the value of the Breakdowns field in MetaMarketingOptionsMetaMarketingCustomReportOptions_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *MetaMarketingOptionsMetaMarketingCustomReportOptions_SdkV2) GetBreakdowns(ctx context.Context) ([]types.String, bool) {
	if m.Breakdowns.IsNull() || m.Breakdowns.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.Breakdowns.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetBreakdowns sets the value of the Breakdowns field in MetaMarketingOptionsMetaMarketingCustomReportOptions_SdkV2.
func (m *MetaMarketingOptionsMetaMarketingCustomReportOptions_SdkV2) SetBreakdowns(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["breakdowns"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Breakdowns = types.ListValueMust(t, vs)
}

type NotebookLibrary_SdkV2 struct {
	// The absolute path of the source code.
	Path types.String `tfsdk:"path"`
}

func (to *NotebookLibrary_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from NotebookLibrary_SdkV2) {
}

func (to *NotebookLibrary_SdkV2) SyncFieldsDuringRead(ctx context.Context, from NotebookLibrary_SdkV2) {
}

func (m NotebookLibrary_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["path"] = attrs["path"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in NotebookLibrary.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m NotebookLibrary_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, NotebookLibrary_SdkV2
// only implements ToObjectValue() and Type().
func (m NotebookLibrary_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"path": m.Path,
		})
}

// Type implements basetypes.ObjectValuable.
func (m NotebookLibrary_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"path": types.StringType,
		},
	}
}

type Notifications_SdkV2 struct {
	// A list of alerts that trigger the sending of notifications to the
	// configured destinations. The supported alerts are:
	//
	// * `on-update-success`: A pipeline update completes successfully. *
	// `on-update-failure`: Each time a pipeline update fails. *
	// `on-update-fatal-failure`: A pipeline update fails with a non-retryable
	// (fatal) error. * `on-flow-failure`: A single data flow fails.
	Alerts types.List `tfsdk:"alerts"`
	// A list of email addresses notified when a configured alert is triggered.
	EmailRecipients types.List `tfsdk:"email_recipients"`
}

func (to *Notifications_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from Notifications_SdkV2) {
	if !from.Alerts.IsNull() && !from.Alerts.IsUnknown() && to.Alerts.IsNull() && len(from.Alerts.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Alerts, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Alerts = from.Alerts
	}
	if !from.EmailRecipients.IsNull() && !from.EmailRecipients.IsUnknown() && to.EmailRecipients.IsNull() && len(from.EmailRecipients.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for EmailRecipients, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.EmailRecipients = from.EmailRecipients
	}
}

func (to *Notifications_SdkV2) SyncFieldsDuringRead(ctx context.Context, from Notifications_SdkV2) {
	if !from.Alerts.IsNull() && !from.Alerts.IsUnknown() && to.Alerts.IsNull() && len(from.Alerts.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Alerts, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Alerts = from.Alerts
	}
	if !from.EmailRecipients.IsNull() && !from.EmailRecipients.IsUnknown() && to.EmailRecipients.IsNull() && len(from.EmailRecipients.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for EmailRecipients, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.EmailRecipients = from.EmailRecipients
	}
}

func (m Notifications_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["alerts"] = attrs["alerts"].SetOptional()
	attrs["email_recipients"] = attrs["email_recipients"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in Notifications.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m Notifications_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"alerts":           reflect.TypeFor[types.String](),
		"email_recipients": reflect.TypeFor[types.String](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, Notifications_SdkV2
// only implements ToObjectValue() and Type().
func (m Notifications_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"alerts":           m.Alerts,
			"email_recipients": m.EmailRecipients,
		})
}

// Type implements basetypes.ObjectValuable.
func (m Notifications_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"alerts": basetypes.ListType{
				ElemType: types.StringType,
			},
			"email_recipients": basetypes.ListType{
				ElemType: types.StringType,
			},
		},
	}
}

// GetAlerts returns the value of the Alerts field in Notifications_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *Notifications_SdkV2) GetAlerts(ctx context.Context) ([]types.String, bool) {
	if m.Alerts.IsNull() || m.Alerts.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.Alerts.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetAlerts sets the value of the Alerts field in Notifications_SdkV2.
func (m *Notifications_SdkV2) SetAlerts(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["alerts"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Alerts = types.ListValueMust(t, vs)
}

// GetEmailRecipients returns the value of the EmailRecipients field in Notifications_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *Notifications_SdkV2) GetEmailRecipients(ctx context.Context) ([]types.String, bool) {
	if m.EmailRecipients.IsNull() || m.EmailRecipients.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.EmailRecipients.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetEmailRecipients sets the value of the EmailRecipients field in Notifications_SdkV2.
func (m *Notifications_SdkV2) SetEmailRecipients(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["email_recipients"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.EmailRecipients = types.ListValueMust(t, vs)
}

type OneDriveOptions_SdkV2 struct {
	// (Optional) The type of OneDrive entity to ingest. If not specified,
	// defaults to FILE.
	EntityType types.String `tfsdk:"entity_type"`
	// (Optional) File ingestion options for processing files.
	FileIngestionOptions types.List `tfsdk:"file_ingestion_options"`
	// Required. The OneDrive URL.
	Url types.String `tfsdk:"url"`
}

func (to *OneDriveOptions_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from OneDriveOptions_SdkV2) {
	if !from.FileIngestionOptions.IsNull() && !from.FileIngestionOptions.IsUnknown() {
		if toFileIngestionOptions, ok := to.GetFileIngestionOptions(ctx); ok {
			if fromFileIngestionOptions, ok := from.GetFileIngestionOptions(ctx); ok {
				// Recursively sync the fields of FileIngestionOptions
				toFileIngestionOptions.SyncFieldsDuringCreateOrUpdate(ctx, fromFileIngestionOptions)
				to.SetFileIngestionOptions(ctx, toFileIngestionOptions)
			}
		}
	}
}

func (to *OneDriveOptions_SdkV2) SyncFieldsDuringRead(ctx context.Context, from OneDriveOptions_SdkV2) {
	if !from.FileIngestionOptions.IsNull() && !from.FileIngestionOptions.IsUnknown() {
		if toFileIngestionOptions, ok := to.GetFileIngestionOptions(ctx); ok {
			if fromFileIngestionOptions, ok := from.GetFileIngestionOptions(ctx); ok {
				toFileIngestionOptions.SyncFieldsDuringRead(ctx, fromFileIngestionOptions)
				to.SetFileIngestionOptions(ctx, toFileIngestionOptions)
			}
		}
	}
}

func (m OneDriveOptions_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["entity_type"] = attrs["entity_type"].SetOptional()
	attrs["file_ingestion_options"] = attrs["file_ingestion_options"].SetOptional()
	attrs["file_ingestion_options"] = attrs["file_ingestion_options"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["url"] = attrs["url"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in OneDriveOptions.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m OneDriveOptions_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"file_ingestion_options": reflect.TypeFor[FileIngestionOptions_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, OneDriveOptions_SdkV2
// only implements ToObjectValue() and Type().
func (m OneDriveOptions_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"entity_type":            m.EntityType,
			"file_ingestion_options": m.FileIngestionOptions,
			"url":                    m.Url,
		})
}

// Type implements basetypes.ObjectValuable.
func (m OneDriveOptions_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"entity_type": types.StringType,
			"file_ingestion_options": basetypes.ListType{
				ElemType: FileIngestionOptions_SdkV2{}.Type(ctx),
			},
			"url": types.StringType,
		},
	}
}

// GetFileIngestionOptions returns the value of the FileIngestionOptions field in OneDriveOptions_SdkV2 as
// a FileIngestionOptions_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *OneDriveOptions_SdkV2) GetFileIngestionOptions(ctx context.Context) (FileIngestionOptions_SdkV2, bool) {
	var e FileIngestionOptions_SdkV2
	if m.FileIngestionOptions.IsNull() || m.FileIngestionOptions.IsUnknown() {
		return e, false
	}
	var v []FileIngestionOptions_SdkV2
	d := m.FileIngestionOptions.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetFileIngestionOptions sets the value of the FileIngestionOptions field in OneDriveOptions_SdkV2.
func (m *OneDriveOptions_SdkV2) SetFileIngestionOptions(ctx context.Context, v FileIngestionOptions_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["file_ingestion_options"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.FileIngestionOptions = types.ListValueMust(t, vs)
}

// Proto representing a window
type OperationTimeWindow_SdkV2 struct {
	// Days of week in which the window is allowed to happen If not specified
	// all days of the week will be used.
	DaysOfWeek types.List `tfsdk:"days_of_week"`
	// An integer between 0 and 23 denoting the start hour for the window in the
	// 24-hour day.
	StartHour types.Int64 `tfsdk:"start_hour"`
	// Time zone id of window. See
	// https://docs.databricks.com/sql/language-manual/sql-ref-syntax-aux-conf-mgmt-set-timezone.html
	// for details. If not specified, UTC will be used.
	TimeZoneId types.String `tfsdk:"time_zone_id"`
}

func (to *OperationTimeWindow_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from OperationTimeWindow_SdkV2) {
	if !from.DaysOfWeek.IsNull() && !from.DaysOfWeek.IsUnknown() && to.DaysOfWeek.IsNull() && len(from.DaysOfWeek.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for DaysOfWeek, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.DaysOfWeek = from.DaysOfWeek
	}
}

func (to *OperationTimeWindow_SdkV2) SyncFieldsDuringRead(ctx context.Context, from OperationTimeWindow_SdkV2) {
	if !from.DaysOfWeek.IsNull() && !from.DaysOfWeek.IsUnknown() && to.DaysOfWeek.IsNull() && len(from.DaysOfWeek.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for DaysOfWeek, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.DaysOfWeek = from.DaysOfWeek
	}
}

func (m OperationTimeWindow_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["days_of_week"] = attrs["days_of_week"].SetOptional()
	attrs["start_hour"] = attrs["start_hour"].SetRequired()
	attrs["time_zone_id"] = attrs["time_zone_id"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in OperationTimeWindow.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m OperationTimeWindow_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"days_of_week": reflect.TypeFor[types.String](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, OperationTimeWindow_SdkV2
// only implements ToObjectValue() and Type().
func (m OperationTimeWindow_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"days_of_week": m.DaysOfWeek,
			"start_hour":   m.StartHour,
			"time_zone_id": m.TimeZoneId,
		})
}

// Type implements basetypes.ObjectValuable.
func (m OperationTimeWindow_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"days_of_week": basetypes.ListType{
				ElemType: types.StringType,
			},
			"start_hour":   types.Int64Type,
			"time_zone_id": types.StringType,
		},
	}
}

// GetDaysOfWeek returns the value of the DaysOfWeek field in OperationTimeWindow_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *OperationTimeWindow_SdkV2) GetDaysOfWeek(ctx context.Context) ([]types.String, bool) {
	if m.DaysOfWeek.IsNull() || m.DaysOfWeek.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.DaysOfWeek.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetDaysOfWeek sets the value of the DaysOfWeek field in OperationTimeWindow_SdkV2.
func (m *OperationTimeWindow_SdkV2) SetDaysOfWeek(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["days_of_week"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.DaysOfWeek = types.ListValueMust(t, vs)
}

type Origin_SdkV2 struct {
	// The id of a batch. Unique within a flow.
	BatchId types.Int64 `tfsdk:"batch_id"`
	// The cloud provider, e.g., AWS or Azure.
	Cloud types.String `tfsdk:"cloud"`
	// The id of the cluster where an execution happens. Unique within a region.
	ClusterId types.String `tfsdk:"cluster_id"`
	// The name of a dataset. Unique within a pipeline.
	DatasetName types.String `tfsdk:"dataset_name"`
	// The id of the flow. Globally unique. Incremental queries will generally
	// reuse the same id while complete queries will have a new id per update.
	FlowId types.String `tfsdk:"flow_id"`
	// The name of the flow. Not unique.
	FlowName types.String `tfsdk:"flow_name"`
	// The optional host name where the event was triggered
	Host types.String `tfsdk:"host"`
	// The name of the source catalog name (if known) from whose data ingestion
	// is described by this event.
	IngestionSourceCatalogName types.String `tfsdk:"ingestion_source_catalog_name"`
	// The name of the source UC connection (if known) from whose data ingestion
	// is described by this event.
	IngestionSourceConnectionName types.String `tfsdk:"ingestion_source_connection_name"`
	// The name of the source schema name (if known) from whose data ingestion
	// is described by this event.
	IngestionSourceSchemaName types.String `tfsdk:"ingestion_source_schema_name"`
	// The name of the source table name (if known) from whose data ingestion is
	// described by this event.
	IngestionSourceTableName types.String `tfsdk:"ingestion_source_table_name"`
	// An optional implementation-defined source table version of a dataset
	// being (re)ingested.
	IngestionSourceTableVersion types.String `tfsdk:"ingestion_source_table_version"`
	// The id of a maintenance run. Globally unique.
	MaintenanceId types.String `tfsdk:"maintenance_id"`
	// Materialization name.
	MaterializationName types.String `tfsdk:"materialization_name"`
	// The org id of the user. Unique within a cloud.
	OrgId types.Int64 `tfsdk:"org_id"`
	// The id of the pipeline. Globally unique.
	PipelineId types.String `tfsdk:"pipeline_id"`
	// The name of the pipeline. Not unique.
	PipelineName types.String `tfsdk:"pipeline_name"`
	// The cloud region.
	Region types.String `tfsdk:"region"`
	// The id of the request that caused an update.
	RequestId types.String `tfsdk:"request_id"`
	// The id of a (delta) table. Globally unique.
	TableId types.String `tfsdk:"table_id"`
	// The Unity Catalog id of the MV or ST being updated.
	UcResourceId types.String `tfsdk:"uc_resource_id"`
	// The id of an execution. Globally unique.
	UpdateId types.String `tfsdk:"update_id"`
}

func (to *Origin_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from Origin_SdkV2) {
}

func (to *Origin_SdkV2) SyncFieldsDuringRead(ctx context.Context, from Origin_SdkV2) {
}

func (m Origin_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["batch_id"] = attrs["batch_id"].SetOptional()
	attrs["cloud"] = attrs["cloud"].SetOptional()
	attrs["cluster_id"] = attrs["cluster_id"].SetOptional()
	attrs["dataset_name"] = attrs["dataset_name"].SetOptional()
	attrs["flow_id"] = attrs["flow_id"].SetOptional()
	attrs["flow_name"] = attrs["flow_name"].SetOptional()
	attrs["host"] = attrs["host"].SetOptional()
	attrs["ingestion_source_catalog_name"] = attrs["ingestion_source_catalog_name"].SetOptional()
	attrs["ingestion_source_connection_name"] = attrs["ingestion_source_connection_name"].SetOptional()
	attrs["ingestion_source_schema_name"] = attrs["ingestion_source_schema_name"].SetOptional()
	attrs["ingestion_source_table_name"] = attrs["ingestion_source_table_name"].SetOptional()
	attrs["ingestion_source_table_version"] = attrs["ingestion_source_table_version"].SetOptional()
	attrs["maintenance_id"] = attrs["maintenance_id"].SetOptional()
	attrs["materialization_name"] = attrs["materialization_name"].SetOptional()
	attrs["org_id"] = attrs["org_id"].SetOptional()
	attrs["pipeline_id"] = attrs["pipeline_id"].SetOptional()
	attrs["pipeline_name"] = attrs["pipeline_name"].SetOptional()
	attrs["region"] = attrs["region"].SetOptional()
	attrs["request_id"] = attrs["request_id"].SetOptional()
	attrs["table_id"] = attrs["table_id"].SetOptional()
	attrs["uc_resource_id"] = attrs["uc_resource_id"].SetOptional()
	attrs["update_id"] = attrs["update_id"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in Origin.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m Origin_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, Origin_SdkV2
// only implements ToObjectValue() and Type().
func (m Origin_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"batch_id":                         m.BatchId,
			"cloud":                            m.Cloud,
			"cluster_id":                       m.ClusterId,
			"dataset_name":                     m.DatasetName,
			"flow_id":                          m.FlowId,
			"flow_name":                        m.FlowName,
			"host":                             m.Host,
			"ingestion_source_catalog_name":    m.IngestionSourceCatalogName,
			"ingestion_source_connection_name": m.IngestionSourceConnectionName,
			"ingestion_source_schema_name":     m.IngestionSourceSchemaName,
			"ingestion_source_table_name":      m.IngestionSourceTableName,
			"ingestion_source_table_version":   m.IngestionSourceTableVersion,
			"maintenance_id":                   m.MaintenanceId,
			"materialization_name":             m.MaterializationName,
			"org_id":                           m.OrgId,
			"pipeline_id":                      m.PipelineId,
			"pipeline_name":                    m.PipelineName,
			"region":                           m.Region,
			"request_id":                       m.RequestId,
			"table_id":                         m.TableId,
			"uc_resource_id":                   m.UcResourceId,
			"update_id":                        m.UpdateId,
		})
}

// Type implements basetypes.ObjectValuable.
func (m Origin_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"batch_id":                         types.Int64Type,
			"cloud":                            types.StringType,
			"cluster_id":                       types.StringType,
			"dataset_name":                     types.StringType,
			"flow_id":                          types.StringType,
			"flow_name":                        types.StringType,
			"host":                             types.StringType,
			"ingestion_source_catalog_name":    types.StringType,
			"ingestion_source_connection_name": types.StringType,
			"ingestion_source_schema_name":     types.StringType,
			"ingestion_source_table_name":      types.StringType,
			"ingestion_source_table_version":   types.StringType,
			"maintenance_id":                   types.StringType,
			"materialization_name":             types.StringType,
			"org_id":                           types.Int64Type,
			"pipeline_id":                      types.StringType,
			"pipeline_name":                    types.StringType,
			"region":                           types.StringType,
			"request_id":                       types.StringType,
			"table_id":                         types.StringType,
			"uc_resource_id":                   types.StringType,
			"update_id":                        types.StringType,
		},
	}
}

// Outlook specific options for ingestion
type OutlookOptions_SdkV2 struct {
	// (Optional) Controls which attachments to ingest. If not specified,
	// defaults to ALL.
	AttachmentMode types.String `tfsdk:"attachment_mode"`
	// (Optional) Defines how the body_content column is populated. TEXT_HTML:
	// Preserves full formatting, links, and styling. TEXT_PLAIN: Converts body
	// to plain text. Recommended for AI/RAG pipelines to reduce token usage and
	// noise.
	BodyFormat types.String `tfsdk:"body_format"`
	// Deprecated. Use include_folders instead.
	FolderFilter types.List `tfsdk:"folder_filter"`
	// (Optional) Filter mail folders to include in the sync. If not specified,
	// all folders will be synced. Examples: Inbox, Sent Items, Custom_Folder
	// Filter semantics: OR between different folders.
	IncludeFolders types.List `tfsdk:"include_folders"`
	// (Optional) List of mailboxes to sync (e.g. mailbox email addresses or
	// identifiers). If not specified, all accessible mailboxes are ingested.
	// Filter semantics: OR between different mailboxes.
	IncludeMailboxes types.List `tfsdk:"include_mailboxes"`
	// (Optional) Filter emails by sender address. Uses exact email match.
	// Examples: user@vendor.com, alerts@system.io, noreply@company.com If not
	// specified, emails from all senders will be synced. Filter semantics: OR
	// between different senders.
	IncludeSenders types.List `tfsdk:"include_senders"`
	// (Optional) Filter emails by subject line. Values ending with "*" use
	// prefix match (subject starts with the part before "*"); otherwise
	// substring match (subject contains the value). Examples: "Invoice"
	// (substring), "Re:*" (prefix), "Support Ticket", "URGENT*" If not
	// specified, emails with all subjects will be synced. Filter semantics: OR
	// between different subjects.
	IncludeSubjects types.List `tfsdk:"include_subjects"`
	// Deprecated. Use include_senders instead.
	SenderFilter types.List `tfsdk:"sender_filter"`
	// (Optional) Start date for the initial sync in YYYY-MM-DD format. Format:
	// YYYY-MM-DD (e.g., 2024-01-01) This determines the earliest date from
	// which to sync historical data. If not specified, complete history is
	// ingested.
	StartDate types.String `tfsdk:"start_date"`
	// Deprecated. Use include_subjects instead.
	SubjectFilter types.List `tfsdk:"subject_filter"`
}

func (to *OutlookOptions_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from OutlookOptions_SdkV2) {
	if !from.FolderFilter.IsNull() && !from.FolderFilter.IsUnknown() && to.FolderFilter.IsNull() && len(from.FolderFilter.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for FolderFilter, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.FolderFilter = from.FolderFilter
	}
	if !from.IncludeFolders.IsNull() && !from.IncludeFolders.IsUnknown() && to.IncludeFolders.IsNull() && len(from.IncludeFolders.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for IncludeFolders, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.IncludeFolders = from.IncludeFolders
	}
	if !from.IncludeMailboxes.IsNull() && !from.IncludeMailboxes.IsUnknown() && to.IncludeMailboxes.IsNull() && len(from.IncludeMailboxes.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for IncludeMailboxes, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.IncludeMailboxes = from.IncludeMailboxes
	}
	if !from.IncludeSenders.IsNull() && !from.IncludeSenders.IsUnknown() && to.IncludeSenders.IsNull() && len(from.IncludeSenders.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for IncludeSenders, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.IncludeSenders = from.IncludeSenders
	}
	if !from.IncludeSubjects.IsNull() && !from.IncludeSubjects.IsUnknown() && to.IncludeSubjects.IsNull() && len(from.IncludeSubjects.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for IncludeSubjects, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.IncludeSubjects = from.IncludeSubjects
	}
	if !from.SenderFilter.IsNull() && !from.SenderFilter.IsUnknown() && to.SenderFilter.IsNull() && len(from.SenderFilter.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for SenderFilter, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.SenderFilter = from.SenderFilter
	}
	if !from.SubjectFilter.IsNull() && !from.SubjectFilter.IsUnknown() && to.SubjectFilter.IsNull() && len(from.SubjectFilter.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for SubjectFilter, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.SubjectFilter = from.SubjectFilter
	}
}

func (to *OutlookOptions_SdkV2) SyncFieldsDuringRead(ctx context.Context, from OutlookOptions_SdkV2) {
	if !from.FolderFilter.IsNull() && !from.FolderFilter.IsUnknown() && to.FolderFilter.IsNull() && len(from.FolderFilter.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for FolderFilter, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.FolderFilter = from.FolderFilter
	}
	if !from.IncludeFolders.IsNull() && !from.IncludeFolders.IsUnknown() && to.IncludeFolders.IsNull() && len(from.IncludeFolders.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for IncludeFolders, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.IncludeFolders = from.IncludeFolders
	}
	if !from.IncludeMailboxes.IsNull() && !from.IncludeMailboxes.IsUnknown() && to.IncludeMailboxes.IsNull() && len(from.IncludeMailboxes.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for IncludeMailboxes, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.IncludeMailboxes = from.IncludeMailboxes
	}
	if !from.IncludeSenders.IsNull() && !from.IncludeSenders.IsUnknown() && to.IncludeSenders.IsNull() && len(from.IncludeSenders.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for IncludeSenders, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.IncludeSenders = from.IncludeSenders
	}
	if !from.IncludeSubjects.IsNull() && !from.IncludeSubjects.IsUnknown() && to.IncludeSubjects.IsNull() && len(from.IncludeSubjects.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for IncludeSubjects, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.IncludeSubjects = from.IncludeSubjects
	}
	if !from.SenderFilter.IsNull() && !from.SenderFilter.IsUnknown() && to.SenderFilter.IsNull() && len(from.SenderFilter.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for SenderFilter, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.SenderFilter = from.SenderFilter
	}
	if !from.SubjectFilter.IsNull() && !from.SubjectFilter.IsUnknown() && to.SubjectFilter.IsNull() && len(from.SubjectFilter.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for SubjectFilter, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.SubjectFilter = from.SubjectFilter
	}
}

func (m OutlookOptions_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["attachment_mode"] = attrs["attachment_mode"].SetOptional()
	attrs["body_format"] = attrs["body_format"].SetOptional()
	attrs["folder_filter"] = attrs["folder_filter"].SetOptional()
	attrs["include_folders"] = attrs["include_folders"].SetOptional()
	attrs["include_mailboxes"] = attrs["include_mailboxes"].SetOptional()
	attrs["include_senders"] = attrs["include_senders"].SetOptional()
	attrs["include_subjects"] = attrs["include_subjects"].SetOptional()
	attrs["sender_filter"] = attrs["sender_filter"].SetOptional()
	attrs["start_date"] = attrs["start_date"].SetOptional()
	attrs["subject_filter"] = attrs["subject_filter"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in OutlookOptions.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m OutlookOptions_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"folder_filter":     reflect.TypeFor[types.String](),
		"include_folders":   reflect.TypeFor[types.String](),
		"include_mailboxes": reflect.TypeFor[types.String](),
		"include_senders":   reflect.TypeFor[types.String](),
		"include_subjects":  reflect.TypeFor[types.String](),
		"sender_filter":     reflect.TypeFor[types.String](),
		"subject_filter":    reflect.TypeFor[types.String](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, OutlookOptions_SdkV2
// only implements ToObjectValue() and Type().
func (m OutlookOptions_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"attachment_mode":   m.AttachmentMode,
			"body_format":       m.BodyFormat,
			"folder_filter":     m.FolderFilter,
			"include_folders":   m.IncludeFolders,
			"include_mailboxes": m.IncludeMailboxes,
			"include_senders":   m.IncludeSenders,
			"include_subjects":  m.IncludeSubjects,
			"sender_filter":     m.SenderFilter,
			"start_date":        m.StartDate,
			"subject_filter":    m.SubjectFilter,
		})
}

// Type implements basetypes.ObjectValuable.
func (m OutlookOptions_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"attachment_mode": types.StringType,
			"body_format":     types.StringType,
			"folder_filter": basetypes.ListType{
				ElemType: types.StringType,
			},
			"include_folders": basetypes.ListType{
				ElemType: types.StringType,
			},
			"include_mailboxes": basetypes.ListType{
				ElemType: types.StringType,
			},
			"include_senders": basetypes.ListType{
				ElemType: types.StringType,
			},
			"include_subjects": basetypes.ListType{
				ElemType: types.StringType,
			},
			"sender_filter": basetypes.ListType{
				ElemType: types.StringType,
			},
			"start_date": types.StringType,
			"subject_filter": basetypes.ListType{
				ElemType: types.StringType,
			},
		},
	}
}

// GetFolderFilter returns the value of the FolderFilter field in OutlookOptions_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *OutlookOptions_SdkV2) GetFolderFilter(ctx context.Context) ([]types.String, bool) {
	if m.FolderFilter.IsNull() || m.FolderFilter.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.FolderFilter.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetFolderFilter sets the value of the FolderFilter field in OutlookOptions_SdkV2.
func (m *OutlookOptions_SdkV2) SetFolderFilter(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["folder_filter"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.FolderFilter = types.ListValueMust(t, vs)
}

// GetIncludeFolders returns the value of the IncludeFolders field in OutlookOptions_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *OutlookOptions_SdkV2) GetIncludeFolders(ctx context.Context) ([]types.String, bool) {
	if m.IncludeFolders.IsNull() || m.IncludeFolders.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.IncludeFolders.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetIncludeFolders sets the value of the IncludeFolders field in OutlookOptions_SdkV2.
func (m *OutlookOptions_SdkV2) SetIncludeFolders(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["include_folders"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.IncludeFolders = types.ListValueMust(t, vs)
}

// GetIncludeMailboxes returns the value of the IncludeMailboxes field in OutlookOptions_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *OutlookOptions_SdkV2) GetIncludeMailboxes(ctx context.Context) ([]types.String, bool) {
	if m.IncludeMailboxes.IsNull() || m.IncludeMailboxes.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.IncludeMailboxes.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetIncludeMailboxes sets the value of the IncludeMailboxes field in OutlookOptions_SdkV2.
func (m *OutlookOptions_SdkV2) SetIncludeMailboxes(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["include_mailboxes"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.IncludeMailboxes = types.ListValueMust(t, vs)
}

// GetIncludeSenders returns the value of the IncludeSenders field in OutlookOptions_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *OutlookOptions_SdkV2) GetIncludeSenders(ctx context.Context) ([]types.String, bool) {
	if m.IncludeSenders.IsNull() || m.IncludeSenders.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.IncludeSenders.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetIncludeSenders sets the value of the IncludeSenders field in OutlookOptions_SdkV2.
func (m *OutlookOptions_SdkV2) SetIncludeSenders(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["include_senders"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.IncludeSenders = types.ListValueMust(t, vs)
}

// GetIncludeSubjects returns the value of the IncludeSubjects field in OutlookOptions_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *OutlookOptions_SdkV2) GetIncludeSubjects(ctx context.Context) ([]types.String, bool) {
	if m.IncludeSubjects.IsNull() || m.IncludeSubjects.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.IncludeSubjects.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetIncludeSubjects sets the value of the IncludeSubjects field in OutlookOptions_SdkV2.
func (m *OutlookOptions_SdkV2) SetIncludeSubjects(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["include_subjects"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.IncludeSubjects = types.ListValueMust(t, vs)
}

// GetSenderFilter returns the value of the SenderFilter field in OutlookOptions_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *OutlookOptions_SdkV2) GetSenderFilter(ctx context.Context) ([]types.String, bool) {
	if m.SenderFilter.IsNull() || m.SenderFilter.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.SenderFilter.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetSenderFilter sets the value of the SenderFilter field in OutlookOptions_SdkV2.
func (m *OutlookOptions_SdkV2) SetSenderFilter(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["sender_filter"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.SenderFilter = types.ListValueMust(t, vs)
}

// GetSubjectFilter returns the value of the SubjectFilter field in OutlookOptions_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *OutlookOptions_SdkV2) GetSubjectFilter(ctx context.Context) ([]types.String, bool) {
	if m.SubjectFilter.IsNull() || m.SubjectFilter.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.SubjectFilter.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetSubjectFilter sets the value of the SubjectFilter field in OutlookOptions_SdkV2.
func (m *OutlookOptions_SdkV2) SetSubjectFilter(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["subject_filter"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.SubjectFilter = types.ListValueMust(t, vs)
}

type PathPattern_SdkV2 struct {
	// The source code to include for pipelines
	Include types.String `tfsdk:"include"`
}

func (to *PathPattern_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from PathPattern_SdkV2) {
}

func (to *PathPattern_SdkV2) SyncFieldsDuringRead(ctx context.Context, from PathPattern_SdkV2) {
}

func (m PathPattern_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["include"] = attrs["include"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in PathPattern.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m PathPattern_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, PathPattern_SdkV2
// only implements ToObjectValue() and Type().
func (m PathPattern_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"include": m.Include,
		})
}

// Type implements basetypes.ObjectValuable.
func (m PathPattern_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"include": types.StringType,
		},
	}
}

type PipelineAccessControlRequest_SdkV2 struct {
	// name of the group
	GroupName types.String `tfsdk:"group_name"`

	PermissionLevel types.String `tfsdk:"permission_level"`
	// application ID of a service principal
	ServicePrincipalName types.String `tfsdk:"service_principal_name"`
	// name of the user
	UserName types.String `tfsdk:"user_name"`
}

func (to *PipelineAccessControlRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from PipelineAccessControlRequest_SdkV2) {
}

func (to *PipelineAccessControlRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from PipelineAccessControlRequest_SdkV2) {
}

func (m PipelineAccessControlRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["group_name"] = attrs["group_name"].SetOptional()
	attrs["permission_level"] = attrs["permission_level"].SetOptional()
	attrs["service_principal_name"] = attrs["service_principal_name"].SetOptional()
	attrs["user_name"] = attrs["user_name"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in PipelineAccessControlRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m PipelineAccessControlRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, PipelineAccessControlRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m PipelineAccessControlRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"group_name":             m.GroupName,
			"permission_level":       m.PermissionLevel,
			"service_principal_name": m.ServicePrincipalName,
			"user_name":              m.UserName,
		})
}

// Type implements basetypes.ObjectValuable.
func (m PipelineAccessControlRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"group_name":             types.StringType,
			"permission_level":       types.StringType,
			"service_principal_name": types.StringType,
			"user_name":              types.StringType,
		},
	}
}

type PipelineAccessControlResponse_SdkV2 struct {
	// All permissions.
	AllPermissions types.List `tfsdk:"all_permissions"`
	// Display name of the user or service principal.
	DisplayName types.String `tfsdk:"display_name"`
	// name of the group
	GroupName types.String `tfsdk:"group_name"`
	// Name of the service principal.
	ServicePrincipalName types.String `tfsdk:"service_principal_name"`
	// name of the user
	UserName types.String `tfsdk:"user_name"`
}

func (to *PipelineAccessControlResponse_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from PipelineAccessControlResponse_SdkV2) {
	if !from.AllPermissions.IsNull() && !from.AllPermissions.IsUnknown() && to.AllPermissions.IsNull() && len(from.AllPermissions.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for AllPermissions, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.AllPermissions = from.AllPermissions
	}
	if !from.AllPermissions.IsNull() && !from.AllPermissions.IsUnknown() {
		if toAllPermissions, ok := to.GetAllPermissions(ctx); ok {
			if fromAllPermissions, ok := from.GetAllPermissions(ctx); ok {
				// Recursively sync the fields of each AllPermissions element by position.
				for i := range toAllPermissions {
					if i < len(fromAllPermissions) {
						toAllPermissions[i].SyncFieldsDuringCreateOrUpdate(ctx, fromAllPermissions[i])
					}
				}
				to.SetAllPermissions(ctx, toAllPermissions)
			}
		}
	}
}

func (to *PipelineAccessControlResponse_SdkV2) SyncFieldsDuringRead(ctx context.Context, from PipelineAccessControlResponse_SdkV2) {
	if !from.AllPermissions.IsNull() && !from.AllPermissions.IsUnknown() && to.AllPermissions.IsNull() && len(from.AllPermissions.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for AllPermissions, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.AllPermissions = from.AllPermissions
	}
	if !from.AllPermissions.IsNull() && !from.AllPermissions.IsUnknown() {
		if toAllPermissions, ok := to.GetAllPermissions(ctx); ok {
			if fromAllPermissions, ok := from.GetAllPermissions(ctx); ok {
				for i := range toAllPermissions {
					if i < len(fromAllPermissions) {
						toAllPermissions[i].SyncFieldsDuringRead(ctx, fromAllPermissions[i])
					}
				}
				to.SetAllPermissions(ctx, toAllPermissions)
			}
		}
	}
}

func (m PipelineAccessControlResponse_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["all_permissions"] = attrs["all_permissions"].SetOptional()
	attrs["display_name"] = attrs["display_name"].SetOptional()
	attrs["group_name"] = attrs["group_name"].SetOptional()
	attrs["service_principal_name"] = attrs["service_principal_name"].SetOptional()
	attrs["user_name"] = attrs["user_name"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in PipelineAccessControlResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m PipelineAccessControlResponse_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"all_permissions": reflect.TypeFor[PipelinePermission_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, PipelineAccessControlResponse_SdkV2
// only implements ToObjectValue() and Type().
func (m PipelineAccessControlResponse_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"all_permissions":        m.AllPermissions,
			"display_name":           m.DisplayName,
			"group_name":             m.GroupName,
			"service_principal_name": m.ServicePrincipalName,
			"user_name":              m.UserName,
		})
}

// Type implements basetypes.ObjectValuable.
func (m PipelineAccessControlResponse_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"all_permissions": basetypes.ListType{
				ElemType: PipelinePermission_SdkV2{}.Type(ctx),
			},
			"display_name":           types.StringType,
			"group_name":             types.StringType,
			"service_principal_name": types.StringType,
			"user_name":              types.StringType,
		},
	}
}

// GetAllPermissions returns the value of the AllPermissions field in PipelineAccessControlResponse_SdkV2 as
// a slice of PipelinePermission_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *PipelineAccessControlResponse_SdkV2) GetAllPermissions(ctx context.Context) ([]PipelinePermission_SdkV2, bool) {
	if m.AllPermissions.IsNull() || m.AllPermissions.IsUnknown() {
		return nil, false
	}
	var v []PipelinePermission_SdkV2
	d := m.AllPermissions.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetAllPermissions sets the value of the AllPermissions field in PipelineAccessControlResponse_SdkV2.
func (m *PipelineAccessControlResponse_SdkV2) SetAllPermissions(ctx context.Context, v []PipelinePermission_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["all_permissions"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.AllPermissions = types.ListValueMust(t, vs)
}

type PipelineCluster_SdkV2 struct {
	// Note: This field won't be persisted. Only API users will check this
	// field.
	ApplyPolicyDefaultValues types.Bool `tfsdk:"apply_policy_default_values"`
	// Parameters needed in order to automatically scale clusters up and down
	// based on load. Note: autoscaling works best with DB runtime versions 3.0
	// or later.
	Autoscale types.List `tfsdk:"autoscale"`
	// Attributes related to clusters running on Amazon Web Services. If not
	// specified at cluster creation, a set of default values will be used.
	AwsAttributes types.List `tfsdk:"aws_attributes"`
	// Attributes related to clusters running on Microsoft Azure. If not
	// specified at cluster creation, a set of default values will be used.
	AzureAttributes types.List `tfsdk:"azure_attributes"`
	// The configuration for delivering spark logs to a long-term storage
	// destination. Only dbfs destinations are supported. Only one destination
	// can be specified for one cluster. If the conf is given, the logs will be
	// delivered to the destination every `5 mins`. The destination of driver
	// logs is `$destination/$clusterId/driver`, while the destination of
	// executor logs is `$destination/$clusterId/executor`.
	ClusterLogConf types.List `tfsdk:"cluster_log_conf"`
	// Additional tags for cluster resources. Databricks will tag all cluster
	// resources (e.g., AWS instances and EBS volumes) with these tags in
	// addition to `default_tags`. Notes:
	//
	// - Currently, Databricks allows at most 45 custom tags
	//
	// - Clusters can only reuse cloud resources if the resources' tags are a
	// subset of the cluster tags
	CustomTags types.Map `tfsdk:"custom_tags"`
	// The optional ID of the instance pool for the driver of the cluster
	// belongs. The pool cluster uses the instance pool with id
	// (instance_pool_id) if the driver pool is not assigned.
	DriverInstancePoolId types.String `tfsdk:"driver_instance_pool_id"`
	// The node type of the Spark driver. Note that this field is optional; if
	// unset, the driver node type will be set as the same value as
	// `node_type_id` defined above.
	DriverNodeTypeId types.String `tfsdk:"driver_node_type_id"`
	// Whether to enable local disk encryption for the cluster.
	EnableLocalDiskEncryption types.Bool `tfsdk:"enable_local_disk_encryption"`
	// Attributes related to clusters running on Google Cloud Platform. If not
	// specified at cluster creation, a set of default values will be used.
	GcpAttributes types.List `tfsdk:"gcp_attributes"`
	// The configuration for storing init scripts. Any number of destinations
	// can be specified. The scripts are executed sequentially in the order
	// provided. If `cluster_log_conf` is specified, init script logs are sent
	// to `<destination>/<cluster-ID>/init_scripts`.
	InitScripts types.List `tfsdk:"init_scripts"`
	// The optional ID of the instance pool to which the cluster belongs.
	InstancePoolId types.String `tfsdk:"instance_pool_id"`
	// A label for the cluster specification, either `default` to configure the
	// default cluster settings applied to both the update and maintenance
	// clusters, `updates` to configure the update cluster, or `maintenance` to
	// configure the maintenance cluster. This field is optional. The default
	// value is `default`.
	Label types.String `tfsdk:"label"`
	// This field encodes, through a single value, the resources available to
	// each of the Spark nodes in this cluster. For example, the Spark nodes can
	// be provisioned and optimized for memory or compute intensive workloads. A
	// list of available node types can be retrieved by using the
	// :method:clusters/listNodeTypes API call.
	NodeTypeId types.String `tfsdk:"node_type_id"`
	// Number of worker nodes that this cluster should have. A cluster has one
	// Spark Driver and `num_workers` Executors for a total of `num_workers` + 1
	// Spark nodes.
	//
	// Note: When reading the properties of a cluster, this field reflects the
	// desired number of workers rather than the actual current number of
	// workers. For instance, if a cluster is resized from 5 to 10 workers, this
	// field will immediately be updated to reflect the target size of 10
	// workers, whereas the workers listed in `spark_info` will gradually
	// increase from 5 to 10 as the new nodes are provisioned.
	NumWorkers types.Int64 `tfsdk:"num_workers"`
	// The ID of the cluster policy used to create the cluster if applicable.
	PolicyId types.String `tfsdk:"policy_id"`
	// An object containing a set of optional, user-specified Spark
	// configuration key-value pairs. See :method:clusters/create for more
	// details.
	SparkConf types.Map `tfsdk:"spark_conf"`
	// An object containing a set of optional, user-specified environment
	// variable key-value pairs. Please note that key-value pair of the form
	// (X,Y) will be exported as is (i.e., `export X='Y'`) while launching the
	// driver and workers.
	//
	// In order to specify an additional set of `SPARK_DAEMON_JAVA_OPTS`, we
	// recommend appending them to `$SPARK_DAEMON_JAVA_OPTS` as shown in the
	// example below. This ensures that all default databricks managed
	// environmental variables are included as well.
	//
	// Example Spark environment variables: `{"SPARK_WORKER_MEMORY": "28000m",
	// "SPARK_LOCAL_DIRS": "/local_disk0"}` or `{"SPARK_DAEMON_JAVA_OPTS":
	// "$SPARK_DAEMON_JAVA_OPTS -Dspark.shuffle.service.enabled=true"}`
	SparkEnvVars types.Map `tfsdk:"spark_env_vars"`
	// SSH public key contents that will be added to each Spark node in this
	// cluster. The corresponding private keys can be used to login with the
	// user name `ubuntu` on port `2200`. Up to 10 keys can be specified.
	SshPublicKeys types.List `tfsdk:"ssh_public_keys"`
}

func (to *PipelineCluster_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from PipelineCluster_SdkV2) {
	if !from.Autoscale.IsNull() && !from.Autoscale.IsUnknown() {
		if toAutoscale, ok := to.GetAutoscale(ctx); ok {
			if fromAutoscale, ok := from.GetAutoscale(ctx); ok {
				// Recursively sync the fields of Autoscale
				toAutoscale.SyncFieldsDuringCreateOrUpdate(ctx, fromAutoscale)
				to.SetAutoscale(ctx, toAutoscale)
			}
		}
	}
	if !from.AwsAttributes.IsNull() && !from.AwsAttributes.IsUnknown() {
		if toAwsAttributes, ok := to.GetAwsAttributes(ctx); ok {
			if fromAwsAttributes, ok := from.GetAwsAttributes(ctx); ok {
				// Recursively sync the fields of AwsAttributes
				toAwsAttributes.SyncFieldsDuringCreateOrUpdate(ctx, fromAwsAttributes)
				to.SetAwsAttributes(ctx, toAwsAttributes)
			}
		}
	}
	if !from.AzureAttributes.IsNull() && !from.AzureAttributes.IsUnknown() {
		if toAzureAttributes, ok := to.GetAzureAttributes(ctx); ok {
			if fromAzureAttributes, ok := from.GetAzureAttributes(ctx); ok {
				// Recursively sync the fields of AzureAttributes
				toAzureAttributes.SyncFieldsDuringCreateOrUpdate(ctx, fromAzureAttributes)
				to.SetAzureAttributes(ctx, toAzureAttributes)
			}
		}
	}
	if !from.ClusterLogConf.IsNull() && !from.ClusterLogConf.IsUnknown() {
		if toClusterLogConf, ok := to.GetClusterLogConf(ctx); ok {
			if fromClusterLogConf, ok := from.GetClusterLogConf(ctx); ok {
				// Recursively sync the fields of ClusterLogConf
				toClusterLogConf.SyncFieldsDuringCreateOrUpdate(ctx, fromClusterLogConf)
				to.SetClusterLogConf(ctx, toClusterLogConf)
			}
		}
	}
	if !from.CustomTags.IsNull() && !from.CustomTags.IsUnknown() && to.CustomTags.IsNull() && len(from.CustomTags.Elements()) == 0 {
		// The default representation of an empty map for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty map for CustomTags, and the deserialized field value is Null,
		// set the resulting resource state to the empty map to match the planned value.
		to.CustomTags = from.CustomTags
	}
	if !from.GcpAttributes.IsNull() && !from.GcpAttributes.IsUnknown() {
		if toGcpAttributes, ok := to.GetGcpAttributes(ctx); ok {
			if fromGcpAttributes, ok := from.GetGcpAttributes(ctx); ok {
				// Recursively sync the fields of GcpAttributes
				toGcpAttributes.SyncFieldsDuringCreateOrUpdate(ctx, fromGcpAttributes)
				to.SetGcpAttributes(ctx, toGcpAttributes)
			}
		}
	}
	if !from.InitScripts.IsNull() && !from.InitScripts.IsUnknown() && to.InitScripts.IsNull() && len(from.InitScripts.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for InitScripts, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.InitScripts = from.InitScripts
	}
	if !from.InitScripts.IsNull() && !from.InitScripts.IsUnknown() {
		if toInitScripts, ok := to.GetInitScripts(ctx); ok {
			if fromInitScripts, ok := from.GetInitScripts(ctx); ok {
				// Recursively sync the fields of each InitScripts element by position.
				for i := range toInitScripts {
					if i < len(fromInitScripts) {
						toInitScripts[i].SyncFieldsDuringCreateOrUpdate(ctx, fromInitScripts[i])
					}
				}
				to.SetInitScripts(ctx, toInitScripts)
			}
		}
	}
	if !from.SparkConf.IsNull() && !from.SparkConf.IsUnknown() && to.SparkConf.IsNull() && len(from.SparkConf.Elements()) == 0 {
		// The default representation of an empty map for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty map for SparkConf, and the deserialized field value is Null,
		// set the resulting resource state to the empty map to match the planned value.
		to.SparkConf = from.SparkConf
	}
	if !from.SparkEnvVars.IsNull() && !from.SparkEnvVars.IsUnknown() && to.SparkEnvVars.IsNull() && len(from.SparkEnvVars.Elements()) == 0 {
		// The default representation of an empty map for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty map for SparkEnvVars, and the deserialized field value is Null,
		// set the resulting resource state to the empty map to match the planned value.
		to.SparkEnvVars = from.SparkEnvVars
	}
	if !from.SshPublicKeys.IsNull() && !from.SshPublicKeys.IsUnknown() && to.SshPublicKeys.IsNull() && len(from.SshPublicKeys.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for SshPublicKeys, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.SshPublicKeys = from.SshPublicKeys
	}
}

func (to *PipelineCluster_SdkV2) SyncFieldsDuringRead(ctx context.Context, from PipelineCluster_SdkV2) {
	if !from.Autoscale.IsNull() && !from.Autoscale.IsUnknown() {
		if toAutoscale, ok := to.GetAutoscale(ctx); ok {
			if fromAutoscale, ok := from.GetAutoscale(ctx); ok {
				toAutoscale.SyncFieldsDuringRead(ctx, fromAutoscale)
				to.SetAutoscale(ctx, toAutoscale)
			}
		}
	}
	if !from.AwsAttributes.IsNull() && !from.AwsAttributes.IsUnknown() {
		if toAwsAttributes, ok := to.GetAwsAttributes(ctx); ok {
			if fromAwsAttributes, ok := from.GetAwsAttributes(ctx); ok {
				toAwsAttributes.SyncFieldsDuringRead(ctx, fromAwsAttributes)
				to.SetAwsAttributes(ctx, toAwsAttributes)
			}
		}
	}
	if !from.AzureAttributes.IsNull() && !from.AzureAttributes.IsUnknown() {
		if toAzureAttributes, ok := to.GetAzureAttributes(ctx); ok {
			if fromAzureAttributes, ok := from.GetAzureAttributes(ctx); ok {
				toAzureAttributes.SyncFieldsDuringRead(ctx, fromAzureAttributes)
				to.SetAzureAttributes(ctx, toAzureAttributes)
			}
		}
	}
	if !from.ClusterLogConf.IsNull() && !from.ClusterLogConf.IsUnknown() {
		if toClusterLogConf, ok := to.GetClusterLogConf(ctx); ok {
			if fromClusterLogConf, ok := from.GetClusterLogConf(ctx); ok {
				toClusterLogConf.SyncFieldsDuringRead(ctx, fromClusterLogConf)
				to.SetClusterLogConf(ctx, toClusterLogConf)
			}
		}
	}
	if !from.CustomTags.IsNull() && !from.CustomTags.IsUnknown() && to.CustomTags.IsNull() && len(from.CustomTags.Elements()) == 0 {
		// The default representation of an empty map for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty map for CustomTags, and the deserialized field value is Null,
		// set the resulting resource state to the empty map to match the planned value.
		to.CustomTags = from.CustomTags
	}
	if !from.GcpAttributes.IsNull() && !from.GcpAttributes.IsUnknown() {
		if toGcpAttributes, ok := to.GetGcpAttributes(ctx); ok {
			if fromGcpAttributes, ok := from.GetGcpAttributes(ctx); ok {
				toGcpAttributes.SyncFieldsDuringRead(ctx, fromGcpAttributes)
				to.SetGcpAttributes(ctx, toGcpAttributes)
			}
		}
	}
	if !from.InitScripts.IsNull() && !from.InitScripts.IsUnknown() && to.InitScripts.IsNull() && len(from.InitScripts.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for InitScripts, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.InitScripts = from.InitScripts
	}
	if !from.InitScripts.IsNull() && !from.InitScripts.IsUnknown() {
		if toInitScripts, ok := to.GetInitScripts(ctx); ok {
			if fromInitScripts, ok := from.GetInitScripts(ctx); ok {
				for i := range toInitScripts {
					if i < len(fromInitScripts) {
						toInitScripts[i].SyncFieldsDuringRead(ctx, fromInitScripts[i])
					}
				}
				to.SetInitScripts(ctx, toInitScripts)
			}
		}
	}
	if !from.SparkConf.IsNull() && !from.SparkConf.IsUnknown() && to.SparkConf.IsNull() && len(from.SparkConf.Elements()) == 0 {
		// The default representation of an empty map for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty map for SparkConf, and the deserialized field value is Null,
		// set the resulting resource state to the empty map to match the planned value.
		to.SparkConf = from.SparkConf
	}
	if !from.SparkEnvVars.IsNull() && !from.SparkEnvVars.IsUnknown() && to.SparkEnvVars.IsNull() && len(from.SparkEnvVars.Elements()) == 0 {
		// The default representation of an empty map for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty map for SparkEnvVars, and the deserialized field value is Null,
		// set the resulting resource state to the empty map to match the planned value.
		to.SparkEnvVars = from.SparkEnvVars
	}
	if !from.SshPublicKeys.IsNull() && !from.SshPublicKeys.IsUnknown() && to.SshPublicKeys.IsNull() && len(from.SshPublicKeys.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for SshPublicKeys, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.SshPublicKeys = from.SshPublicKeys
	}
}

func (m PipelineCluster_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["apply_policy_default_values"] = attrs["apply_policy_default_values"].SetOptional()
	attrs["autoscale"] = attrs["autoscale"].SetOptional()
	attrs["autoscale"] = attrs["autoscale"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["aws_attributes"] = attrs["aws_attributes"].SetOptional()
	attrs["aws_attributes"] = attrs["aws_attributes"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["azure_attributes"] = attrs["azure_attributes"].SetOptional()
	attrs["azure_attributes"] = attrs["azure_attributes"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["cluster_log_conf"] = attrs["cluster_log_conf"].SetOptional()
	attrs["cluster_log_conf"] = attrs["cluster_log_conf"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["custom_tags"] = attrs["custom_tags"].SetOptional()
	attrs["driver_instance_pool_id"] = attrs["driver_instance_pool_id"].SetOptional()
	attrs["driver_node_type_id"] = attrs["driver_node_type_id"].SetOptional()
	attrs["enable_local_disk_encryption"] = attrs["enable_local_disk_encryption"].SetOptional()
	attrs["gcp_attributes"] = attrs["gcp_attributes"].SetOptional()
	attrs["gcp_attributes"] = attrs["gcp_attributes"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["init_scripts"] = attrs["init_scripts"].SetOptional()
	attrs["instance_pool_id"] = attrs["instance_pool_id"].SetOptional()
	attrs["label"] = attrs["label"].SetOptional()
	attrs["node_type_id"] = attrs["node_type_id"].SetOptional()
	attrs["num_workers"] = attrs["num_workers"].SetOptional()
	attrs["policy_id"] = attrs["policy_id"].SetOptional()
	attrs["spark_conf"] = attrs["spark_conf"].SetOptional()
	attrs["spark_env_vars"] = attrs["spark_env_vars"].SetOptional()
	attrs["ssh_public_keys"] = attrs["ssh_public_keys"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in PipelineCluster.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m PipelineCluster_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"autoscale":        reflect.TypeFor[PipelineClusterAutoscale_SdkV2](),
		"aws_attributes":   reflect.TypeFor[compute_tf.AwsAttributes_SdkV2](),
		"azure_attributes": reflect.TypeFor[compute_tf.AzureAttributes_SdkV2](),
		"cluster_log_conf": reflect.TypeFor[compute_tf.ClusterLogConf_SdkV2](),
		"custom_tags":      reflect.TypeFor[types.String](),
		"gcp_attributes":   reflect.TypeFor[compute_tf.GcpAttributes_SdkV2](),
		"init_scripts":     reflect.TypeFor[compute_tf.InitScriptInfo_SdkV2](),
		"spark_conf":       reflect.TypeFor[types.String](),
		"spark_env_vars":   reflect.TypeFor[types.String](),
		"ssh_public_keys":  reflect.TypeFor[types.String](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, PipelineCluster_SdkV2
// only implements ToObjectValue() and Type().
func (m PipelineCluster_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"apply_policy_default_values":  m.ApplyPolicyDefaultValues,
			"autoscale":                    m.Autoscale,
			"aws_attributes":               m.AwsAttributes,
			"azure_attributes":             m.AzureAttributes,
			"cluster_log_conf":             m.ClusterLogConf,
			"custom_tags":                  m.CustomTags,
			"driver_instance_pool_id":      m.DriverInstancePoolId,
			"driver_node_type_id":          m.DriverNodeTypeId,
			"enable_local_disk_encryption": m.EnableLocalDiskEncryption,
			"gcp_attributes":               m.GcpAttributes,
			"init_scripts":                 m.InitScripts,
			"instance_pool_id":             m.InstancePoolId,
			"label":                        m.Label,
			"node_type_id":                 m.NodeTypeId,
			"num_workers":                  m.NumWorkers,
			"policy_id":                    m.PolicyId,
			"spark_conf":                   m.SparkConf,
			"spark_env_vars":               m.SparkEnvVars,
			"ssh_public_keys":              m.SshPublicKeys,
		})
}

// Type implements basetypes.ObjectValuable.
func (m PipelineCluster_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"apply_policy_default_values": types.BoolType,
			"autoscale": basetypes.ListType{
				ElemType: PipelineClusterAutoscale_SdkV2{}.Type(ctx),
			},
			"aws_attributes": basetypes.ListType{
				ElemType: compute_tf.AwsAttributes_SdkV2{}.Type(ctx),
			},
			"azure_attributes": basetypes.ListType{
				ElemType: compute_tf.AzureAttributes_SdkV2{}.Type(ctx),
			},
			"cluster_log_conf": basetypes.ListType{
				ElemType: compute_tf.ClusterLogConf_SdkV2{}.Type(ctx),
			},
			"custom_tags": basetypes.MapType{
				ElemType: types.StringType,
			},
			"driver_instance_pool_id":      types.StringType,
			"driver_node_type_id":          types.StringType,
			"enable_local_disk_encryption": types.BoolType,
			"gcp_attributes": basetypes.ListType{
				ElemType: compute_tf.GcpAttributes_SdkV2{}.Type(ctx),
			},
			"init_scripts": basetypes.ListType{
				ElemType: compute_tf.InitScriptInfo_SdkV2{}.Type(ctx),
			},
			"instance_pool_id": types.StringType,
			"label":            types.StringType,
			"node_type_id":     types.StringType,
			"num_workers":      types.Int64Type,
			"policy_id":        types.StringType,
			"spark_conf": basetypes.MapType{
				ElemType: types.StringType,
			},
			"spark_env_vars": basetypes.MapType{
				ElemType: types.StringType,
			},
			"ssh_public_keys": basetypes.ListType{
				ElemType: types.StringType,
			},
		},
	}
}

// GetAutoscale returns the value of the Autoscale field in PipelineCluster_SdkV2 as
// a PipelineClusterAutoscale_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *PipelineCluster_SdkV2) GetAutoscale(ctx context.Context) (PipelineClusterAutoscale_SdkV2, bool) {
	var e PipelineClusterAutoscale_SdkV2
	if m.Autoscale.IsNull() || m.Autoscale.IsUnknown() {
		return e, false
	}
	var v []PipelineClusterAutoscale_SdkV2
	d := m.Autoscale.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetAutoscale sets the value of the Autoscale field in PipelineCluster_SdkV2.
func (m *PipelineCluster_SdkV2) SetAutoscale(ctx context.Context, v PipelineClusterAutoscale_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["autoscale"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Autoscale = types.ListValueMust(t, vs)
}

// GetAwsAttributes returns the value of the AwsAttributes field in PipelineCluster_SdkV2 as
// a compute_tf.AwsAttributes_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *PipelineCluster_SdkV2) GetAwsAttributes(ctx context.Context) (compute_tf.AwsAttributes_SdkV2, bool) {
	var e compute_tf.AwsAttributes_SdkV2
	if m.AwsAttributes.IsNull() || m.AwsAttributes.IsUnknown() {
		return e, false
	}
	var v []compute_tf.AwsAttributes_SdkV2
	d := m.AwsAttributes.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetAwsAttributes sets the value of the AwsAttributes field in PipelineCluster_SdkV2.
func (m *PipelineCluster_SdkV2) SetAwsAttributes(ctx context.Context, v compute_tf.AwsAttributes_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["aws_attributes"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.AwsAttributes = types.ListValueMust(t, vs)
}

// GetAzureAttributes returns the value of the AzureAttributes field in PipelineCluster_SdkV2 as
// a compute_tf.AzureAttributes_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *PipelineCluster_SdkV2) GetAzureAttributes(ctx context.Context) (compute_tf.AzureAttributes_SdkV2, bool) {
	var e compute_tf.AzureAttributes_SdkV2
	if m.AzureAttributes.IsNull() || m.AzureAttributes.IsUnknown() {
		return e, false
	}
	var v []compute_tf.AzureAttributes_SdkV2
	d := m.AzureAttributes.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetAzureAttributes sets the value of the AzureAttributes field in PipelineCluster_SdkV2.
func (m *PipelineCluster_SdkV2) SetAzureAttributes(ctx context.Context, v compute_tf.AzureAttributes_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["azure_attributes"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.AzureAttributes = types.ListValueMust(t, vs)
}

// GetClusterLogConf returns the value of the ClusterLogConf field in PipelineCluster_SdkV2 as
// a compute_tf.ClusterLogConf_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *PipelineCluster_SdkV2) GetClusterLogConf(ctx context.Context) (compute_tf.ClusterLogConf_SdkV2, bool) {
	var e compute_tf.ClusterLogConf_SdkV2
	if m.ClusterLogConf.IsNull() || m.ClusterLogConf.IsUnknown() {
		return e, false
	}
	var v []compute_tf.ClusterLogConf_SdkV2
	d := m.ClusterLogConf.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetClusterLogConf sets the value of the ClusterLogConf field in PipelineCluster_SdkV2.
func (m *PipelineCluster_SdkV2) SetClusterLogConf(ctx context.Context, v compute_tf.ClusterLogConf_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["cluster_log_conf"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.ClusterLogConf = types.ListValueMust(t, vs)
}

// GetCustomTags returns the value of the CustomTags field in PipelineCluster_SdkV2 as
// a map of string to types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *PipelineCluster_SdkV2) GetCustomTags(ctx context.Context) (map[string]types.String, bool) {
	if m.CustomTags.IsNull() || m.CustomTags.IsUnknown() {
		return nil, false
	}
	var v map[string]types.String
	d := m.CustomTags.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetCustomTags sets the value of the CustomTags field in PipelineCluster_SdkV2.
func (m *PipelineCluster_SdkV2) SetCustomTags(ctx context.Context, v map[string]types.String) {
	vs := make(map[string]attr.Value, len(v))
	for k, e := range v {
		vs[k] = e
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["custom_tags"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.CustomTags = types.MapValueMust(t, vs)
}

// GetGcpAttributes returns the value of the GcpAttributes field in PipelineCluster_SdkV2 as
// a compute_tf.GcpAttributes_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *PipelineCluster_SdkV2) GetGcpAttributes(ctx context.Context) (compute_tf.GcpAttributes_SdkV2, bool) {
	var e compute_tf.GcpAttributes_SdkV2
	if m.GcpAttributes.IsNull() || m.GcpAttributes.IsUnknown() {
		return e, false
	}
	var v []compute_tf.GcpAttributes_SdkV2
	d := m.GcpAttributes.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetGcpAttributes sets the value of the GcpAttributes field in PipelineCluster_SdkV2.
func (m *PipelineCluster_SdkV2) SetGcpAttributes(ctx context.Context, v compute_tf.GcpAttributes_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["gcp_attributes"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.GcpAttributes = types.ListValueMust(t, vs)
}

// GetInitScripts returns the value of the InitScripts field in PipelineCluster_SdkV2 as
// a slice of compute_tf.InitScriptInfo_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *PipelineCluster_SdkV2) GetInitScripts(ctx context.Context) ([]compute_tf.InitScriptInfo_SdkV2, bool) {
	if m.InitScripts.IsNull() || m.InitScripts.IsUnknown() {
		return nil, false
	}
	var v []compute_tf.InitScriptInfo_SdkV2
	d := m.InitScripts.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetInitScripts sets the value of the InitScripts field in PipelineCluster_SdkV2.
func (m *PipelineCluster_SdkV2) SetInitScripts(ctx context.Context, v []compute_tf.InitScriptInfo_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["init_scripts"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.InitScripts = types.ListValueMust(t, vs)
}

// GetSparkConf returns the value of the SparkConf field in PipelineCluster_SdkV2 as
// a map of string to types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *PipelineCluster_SdkV2) GetSparkConf(ctx context.Context) (map[string]types.String, bool) {
	if m.SparkConf.IsNull() || m.SparkConf.IsUnknown() {
		return nil, false
	}
	var v map[string]types.String
	d := m.SparkConf.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetSparkConf sets the value of the SparkConf field in PipelineCluster_SdkV2.
func (m *PipelineCluster_SdkV2) SetSparkConf(ctx context.Context, v map[string]types.String) {
	vs := make(map[string]attr.Value, len(v))
	for k, e := range v {
		vs[k] = e
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["spark_conf"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.SparkConf = types.MapValueMust(t, vs)
}

// GetSparkEnvVars returns the value of the SparkEnvVars field in PipelineCluster_SdkV2 as
// a map of string to types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *PipelineCluster_SdkV2) GetSparkEnvVars(ctx context.Context) (map[string]types.String, bool) {
	if m.SparkEnvVars.IsNull() || m.SparkEnvVars.IsUnknown() {
		return nil, false
	}
	var v map[string]types.String
	d := m.SparkEnvVars.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetSparkEnvVars sets the value of the SparkEnvVars field in PipelineCluster_SdkV2.
func (m *PipelineCluster_SdkV2) SetSparkEnvVars(ctx context.Context, v map[string]types.String) {
	vs := make(map[string]attr.Value, len(v))
	for k, e := range v {
		vs[k] = e
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["spark_env_vars"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.SparkEnvVars = types.MapValueMust(t, vs)
}

// GetSshPublicKeys returns the value of the SshPublicKeys field in PipelineCluster_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *PipelineCluster_SdkV2) GetSshPublicKeys(ctx context.Context) ([]types.String, bool) {
	if m.SshPublicKeys.IsNull() || m.SshPublicKeys.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.SshPublicKeys.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetSshPublicKeys sets the value of the SshPublicKeys field in PipelineCluster_SdkV2.
func (m *PipelineCluster_SdkV2) SetSshPublicKeys(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["ssh_public_keys"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.SshPublicKeys = types.ListValueMust(t, vs)
}

type PipelineClusterAutoscale_SdkV2 struct {
	// The maximum number of workers to which the cluster can scale up when
	// overloaded. `max_workers` must be strictly greater than `min_workers`.
	MaxWorkers types.Int64 `tfsdk:"max_workers"`
	// The minimum number of workers the cluster can scale down to when
	// underutilized. It is also the initial number of workers the cluster will
	// have after creation.
	MinWorkers types.Int64 `tfsdk:"min_workers"`
	// Databricks Enhanced Autoscaling optimizes cluster utilization by
	// automatically allocating cluster resources based on workload volume, with
	// minimal impact to the data processing latency of your pipelines. Enhanced
	// Autoscaling is available for `updates` clusters only. The legacy
	// autoscaling feature is used for `maintenance` clusters.
	Mode types.String `tfsdk:"mode"`
}

func (to *PipelineClusterAutoscale_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from PipelineClusterAutoscale_SdkV2) {
}

func (to *PipelineClusterAutoscale_SdkV2) SyncFieldsDuringRead(ctx context.Context, from PipelineClusterAutoscale_SdkV2) {
}

func (m PipelineClusterAutoscale_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["max_workers"] = attrs["max_workers"].SetRequired()
	attrs["min_workers"] = attrs["min_workers"].SetRequired()
	attrs["mode"] = attrs["mode"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in PipelineClusterAutoscale.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m PipelineClusterAutoscale_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, PipelineClusterAutoscale_SdkV2
// only implements ToObjectValue() and Type().
func (m PipelineClusterAutoscale_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"max_workers": m.MaxWorkers,
			"min_workers": m.MinWorkers,
			"mode":        m.Mode,
		})
}

// Type implements basetypes.ObjectValuable.
func (m PipelineClusterAutoscale_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"max_workers": types.Int64Type,
			"min_workers": types.Int64Type,
			"mode":        types.StringType,
		},
	}
}

type PipelineDeployment_SdkV2 struct {
	// ID of the deployment that manages this pipeline. Only set when `kind` is
	// `BUNDLE`. Used to look up deployment metadata from the Deployment
	// Metadata service.
	DeploymentId types.String `tfsdk:"deployment_id"`
	// The deployment method that manages the pipeline.
	Kind types.String `tfsdk:"kind"`
	// The path to the file containing metadata about the deployment.
	MetadataFilePath types.String `tfsdk:"metadata_file_path"`
	// ID of the version of the deployment that produced this pipeline. Only set
	// when `kind` is `BUNDLE`. Identifies a specific snapshot of the deployment
	// in the Deployment Metadata service.
	VersionId types.String `tfsdk:"version_id"`
}

func (to *PipelineDeployment_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from PipelineDeployment_SdkV2) {
}

func (to *PipelineDeployment_SdkV2) SyncFieldsDuringRead(ctx context.Context, from PipelineDeployment_SdkV2) {
}

func (m PipelineDeployment_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["deployment_id"] = attrs["deployment_id"].SetOptional()
	attrs["kind"] = attrs["kind"].SetRequired()
	attrs["metadata_file_path"] = attrs["metadata_file_path"].SetOptional()
	attrs["version_id"] = attrs["version_id"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in PipelineDeployment.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m PipelineDeployment_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, PipelineDeployment_SdkV2
// only implements ToObjectValue() and Type().
func (m PipelineDeployment_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"deployment_id":      m.DeploymentId,
			"kind":               m.Kind,
			"metadata_file_path": m.MetadataFilePath,
			"version_id":         m.VersionId,
		})
}

// Type implements basetypes.ObjectValuable.
func (m PipelineDeployment_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"deployment_id":      types.StringType,
			"kind":               types.StringType,
			"metadata_file_path": types.StringType,
			"version_id":         types.StringType,
		},
	}
}

type PipelineEvent_SdkV2 struct {
	// Information about an error captured by the event.
	Error types.List `tfsdk:"error"`
	// The event type. Should always correspond to the details
	EventType types.String `tfsdk:"event_type"`
	// A time-based, globally unique id.
	Id types.String `tfsdk:"id"`
	// The severity level of the event.
	Level types.String `tfsdk:"level"`
	// Maturity level for event_type.
	MaturityLevel types.String `tfsdk:"maturity_level"`
	// The display message associated with the event.
	Message types.String `tfsdk:"message"`
	// Describes where the event originates from.
	Origin types.List `tfsdk:"origin"`
	// A sequencing object to identify and order events.
	Sequence types.List `tfsdk:"sequence"`
	// The time of the event.
	Timestamp types.String `tfsdk:"timestamp"`
	// Information about which fields were truncated from this event due to size
	// constraints. If empty or absent, no truncation occurred. See
	// https://docs.databricks.com/en/ldp/monitor-event-logs for information on
	// retrieving complete event data.
	Truncation types.List `tfsdk:"truncation"`
}

func (to *PipelineEvent_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from PipelineEvent_SdkV2) {
	if !from.Error.IsNull() && !from.Error.IsUnknown() {
		if toError, ok := to.GetError(ctx); ok {
			if fromError, ok := from.GetError(ctx); ok {
				// Recursively sync the fields of Error
				toError.SyncFieldsDuringCreateOrUpdate(ctx, fromError)
				to.SetError(ctx, toError)
			}
		}
	}
	if !from.Origin.IsNull() && !from.Origin.IsUnknown() {
		if toOrigin, ok := to.GetOrigin(ctx); ok {
			if fromOrigin, ok := from.GetOrigin(ctx); ok {
				// Recursively sync the fields of Origin
				toOrigin.SyncFieldsDuringCreateOrUpdate(ctx, fromOrigin)
				to.SetOrigin(ctx, toOrigin)
			}
		}
	}
	if !from.Sequence.IsNull() && !from.Sequence.IsUnknown() {
		if toSequence, ok := to.GetSequence(ctx); ok {
			if fromSequence, ok := from.GetSequence(ctx); ok {
				// Recursively sync the fields of Sequence
				toSequence.SyncFieldsDuringCreateOrUpdate(ctx, fromSequence)
				to.SetSequence(ctx, toSequence)
			}
		}
	}
	if !from.Truncation.IsNull() && !from.Truncation.IsUnknown() {
		if toTruncation, ok := to.GetTruncation(ctx); ok {
			if fromTruncation, ok := from.GetTruncation(ctx); ok {
				// Recursively sync the fields of Truncation
				toTruncation.SyncFieldsDuringCreateOrUpdate(ctx, fromTruncation)
				to.SetTruncation(ctx, toTruncation)
			}
		}
	}
}

func (to *PipelineEvent_SdkV2) SyncFieldsDuringRead(ctx context.Context, from PipelineEvent_SdkV2) {
	if !from.Error.IsNull() && !from.Error.IsUnknown() {
		if toError, ok := to.GetError(ctx); ok {
			if fromError, ok := from.GetError(ctx); ok {
				toError.SyncFieldsDuringRead(ctx, fromError)
				to.SetError(ctx, toError)
			}
		}
	}
	if !from.Origin.IsNull() && !from.Origin.IsUnknown() {
		if toOrigin, ok := to.GetOrigin(ctx); ok {
			if fromOrigin, ok := from.GetOrigin(ctx); ok {
				toOrigin.SyncFieldsDuringRead(ctx, fromOrigin)
				to.SetOrigin(ctx, toOrigin)
			}
		}
	}
	if !from.Sequence.IsNull() && !from.Sequence.IsUnknown() {
		if toSequence, ok := to.GetSequence(ctx); ok {
			if fromSequence, ok := from.GetSequence(ctx); ok {
				toSequence.SyncFieldsDuringRead(ctx, fromSequence)
				to.SetSequence(ctx, toSequence)
			}
		}
	}
	if !from.Truncation.IsNull() && !from.Truncation.IsUnknown() {
		if toTruncation, ok := to.GetTruncation(ctx); ok {
			if fromTruncation, ok := from.GetTruncation(ctx); ok {
				toTruncation.SyncFieldsDuringRead(ctx, fromTruncation)
				to.SetTruncation(ctx, toTruncation)
			}
		}
	}
}

func (m PipelineEvent_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["error"] = attrs["error"].SetOptional()
	attrs["error"] = attrs["error"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["event_type"] = attrs["event_type"].SetOptional()
	attrs["id"] = attrs["id"].SetOptional()
	attrs["level"] = attrs["level"].SetOptional()
	attrs["maturity_level"] = attrs["maturity_level"].SetOptional()
	attrs["message"] = attrs["message"].SetOptional()
	attrs["origin"] = attrs["origin"].SetOptional()
	attrs["origin"] = attrs["origin"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["sequence"] = attrs["sequence"].SetOptional()
	attrs["sequence"] = attrs["sequence"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["timestamp"] = attrs["timestamp"].SetOptional()
	attrs["truncation"] = attrs["truncation"].SetOptional()
	attrs["truncation"] = attrs["truncation"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in PipelineEvent.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m PipelineEvent_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"error":      reflect.TypeFor[ErrorDetail_SdkV2](),
		"origin":     reflect.TypeFor[Origin_SdkV2](),
		"sequence":   reflect.TypeFor[Sequencing_SdkV2](),
		"truncation": reflect.TypeFor[Truncation_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, PipelineEvent_SdkV2
// only implements ToObjectValue() and Type().
func (m PipelineEvent_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"error":          m.Error,
			"event_type":     m.EventType,
			"id":             m.Id,
			"level":          m.Level,
			"maturity_level": m.MaturityLevel,
			"message":        m.Message,
			"origin":         m.Origin,
			"sequence":       m.Sequence,
			"timestamp":      m.Timestamp,
			"truncation":     m.Truncation,
		})
}

// Type implements basetypes.ObjectValuable.
func (m PipelineEvent_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"error": basetypes.ListType{
				ElemType: ErrorDetail_SdkV2{}.Type(ctx),
			},
			"event_type":     types.StringType,
			"id":             types.StringType,
			"level":          types.StringType,
			"maturity_level": types.StringType,
			"message":        types.StringType,
			"origin": basetypes.ListType{
				ElemType: Origin_SdkV2{}.Type(ctx),
			},
			"sequence": basetypes.ListType{
				ElemType: Sequencing_SdkV2{}.Type(ctx),
			},
			"timestamp": types.StringType,
			"truncation": basetypes.ListType{
				ElemType: Truncation_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetError returns the value of the Error field in PipelineEvent_SdkV2 as
// a ErrorDetail_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *PipelineEvent_SdkV2) GetError(ctx context.Context) (ErrorDetail_SdkV2, bool) {
	var e ErrorDetail_SdkV2
	if m.Error.IsNull() || m.Error.IsUnknown() {
		return e, false
	}
	var v []ErrorDetail_SdkV2
	d := m.Error.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetError sets the value of the Error field in PipelineEvent_SdkV2.
func (m *PipelineEvent_SdkV2) SetError(ctx context.Context, v ErrorDetail_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["error"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Error = types.ListValueMust(t, vs)
}

// GetOrigin returns the value of the Origin field in PipelineEvent_SdkV2 as
// a Origin_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *PipelineEvent_SdkV2) GetOrigin(ctx context.Context) (Origin_SdkV2, bool) {
	var e Origin_SdkV2
	if m.Origin.IsNull() || m.Origin.IsUnknown() {
		return e, false
	}
	var v []Origin_SdkV2
	d := m.Origin.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetOrigin sets the value of the Origin field in PipelineEvent_SdkV2.
func (m *PipelineEvent_SdkV2) SetOrigin(ctx context.Context, v Origin_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["origin"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Origin = types.ListValueMust(t, vs)
}

// GetSequence returns the value of the Sequence field in PipelineEvent_SdkV2 as
// a Sequencing_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *PipelineEvent_SdkV2) GetSequence(ctx context.Context) (Sequencing_SdkV2, bool) {
	var e Sequencing_SdkV2
	if m.Sequence.IsNull() || m.Sequence.IsUnknown() {
		return e, false
	}
	var v []Sequencing_SdkV2
	d := m.Sequence.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetSequence sets the value of the Sequence field in PipelineEvent_SdkV2.
func (m *PipelineEvent_SdkV2) SetSequence(ctx context.Context, v Sequencing_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["sequence"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Sequence = types.ListValueMust(t, vs)
}

// GetTruncation returns the value of the Truncation field in PipelineEvent_SdkV2 as
// a Truncation_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *PipelineEvent_SdkV2) GetTruncation(ctx context.Context) (Truncation_SdkV2, bool) {
	var e Truncation_SdkV2
	if m.Truncation.IsNull() || m.Truncation.IsUnknown() {
		return e, false
	}
	var v []Truncation_SdkV2
	d := m.Truncation.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetTruncation sets the value of the Truncation field in PipelineEvent_SdkV2.
func (m *PipelineEvent_SdkV2) SetTruncation(ctx context.Context, v Truncation_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["truncation"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Truncation = types.ListValueMust(t, vs)
}

type PipelineLibrary_SdkV2 struct {
	// The path to a file that defines a pipeline and is stored in the
	// Databricks Repos.
	File types.List `tfsdk:"file"`
	// The unified field to include source codes. Each entry can be a notebook
	// path, a file path, or a folder path that ends `/**`. This field cannot be
	// used together with `notebook` or `file`.
	Glob types.List `tfsdk:"glob"`
	// URI of the jar to be installed. Currently only DBFS is supported.
	Jar types.String `tfsdk:"jar"`
	// Specification of a maven library to be installed.
	Maven types.List `tfsdk:"maven"`
	// The path to a notebook that defines a pipeline and is stored in the
	// Databricks workspace.
	Notebook types.List `tfsdk:"notebook"`
	// URI of the whl to be installed.
	Whl types.String `tfsdk:"whl"`
}

func (to *PipelineLibrary_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from PipelineLibrary_SdkV2) {
	if !from.File.IsNull() && !from.File.IsUnknown() {
		if toFile, ok := to.GetFile(ctx); ok {
			if fromFile, ok := from.GetFile(ctx); ok {
				// Recursively sync the fields of File
				toFile.SyncFieldsDuringCreateOrUpdate(ctx, fromFile)
				to.SetFile(ctx, toFile)
			}
		}
	}
	if !from.Glob.IsNull() && !from.Glob.IsUnknown() {
		if toGlob, ok := to.GetGlob(ctx); ok {
			if fromGlob, ok := from.GetGlob(ctx); ok {
				// Recursively sync the fields of Glob
				toGlob.SyncFieldsDuringCreateOrUpdate(ctx, fromGlob)
				to.SetGlob(ctx, toGlob)
			}
		}
	}
	if !from.Maven.IsNull() && !from.Maven.IsUnknown() {
		if toMaven, ok := to.GetMaven(ctx); ok {
			if fromMaven, ok := from.GetMaven(ctx); ok {
				// Recursively sync the fields of Maven
				toMaven.SyncFieldsDuringCreateOrUpdate(ctx, fromMaven)
				to.SetMaven(ctx, toMaven)
			}
		}
	}
	if !from.Notebook.IsNull() && !from.Notebook.IsUnknown() {
		if toNotebook, ok := to.GetNotebook(ctx); ok {
			if fromNotebook, ok := from.GetNotebook(ctx); ok {
				// Recursively sync the fields of Notebook
				toNotebook.SyncFieldsDuringCreateOrUpdate(ctx, fromNotebook)
				to.SetNotebook(ctx, toNotebook)
			}
		}
	}
}

func (to *PipelineLibrary_SdkV2) SyncFieldsDuringRead(ctx context.Context, from PipelineLibrary_SdkV2) {
	if !from.File.IsNull() && !from.File.IsUnknown() {
		if toFile, ok := to.GetFile(ctx); ok {
			if fromFile, ok := from.GetFile(ctx); ok {
				toFile.SyncFieldsDuringRead(ctx, fromFile)
				to.SetFile(ctx, toFile)
			}
		}
	}
	if !from.Glob.IsNull() && !from.Glob.IsUnknown() {
		if toGlob, ok := to.GetGlob(ctx); ok {
			if fromGlob, ok := from.GetGlob(ctx); ok {
				toGlob.SyncFieldsDuringRead(ctx, fromGlob)
				to.SetGlob(ctx, toGlob)
			}
		}
	}
	if !from.Maven.IsNull() && !from.Maven.IsUnknown() {
		if toMaven, ok := to.GetMaven(ctx); ok {
			if fromMaven, ok := from.GetMaven(ctx); ok {
				toMaven.SyncFieldsDuringRead(ctx, fromMaven)
				to.SetMaven(ctx, toMaven)
			}
		}
	}
	if !from.Notebook.IsNull() && !from.Notebook.IsUnknown() {
		if toNotebook, ok := to.GetNotebook(ctx); ok {
			if fromNotebook, ok := from.GetNotebook(ctx); ok {
				toNotebook.SyncFieldsDuringRead(ctx, fromNotebook)
				to.SetNotebook(ctx, toNotebook)
			}
		}
	}
}

func (m PipelineLibrary_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["file"] = attrs["file"].SetOptional()
	attrs["file"] = attrs["file"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["glob"] = attrs["glob"].SetOptional()
	attrs["glob"] = attrs["glob"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["jar"] = attrs["jar"].SetOptional()
	attrs["maven"] = attrs["maven"].SetOptional()
	attrs["maven"] = attrs["maven"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["notebook"] = attrs["notebook"].SetOptional()
	attrs["notebook"] = attrs["notebook"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["whl"] = attrs["whl"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in PipelineLibrary.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m PipelineLibrary_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"file":     reflect.TypeFor[FileLibrary_SdkV2](),
		"glob":     reflect.TypeFor[PathPattern_SdkV2](),
		"maven":    reflect.TypeFor[compute_tf.MavenLibrary_SdkV2](),
		"notebook": reflect.TypeFor[NotebookLibrary_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, PipelineLibrary_SdkV2
// only implements ToObjectValue() and Type().
func (m PipelineLibrary_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"file":     m.File,
			"glob":     m.Glob,
			"jar":      m.Jar,
			"maven":    m.Maven,
			"notebook": m.Notebook,
			"whl":      m.Whl,
		})
}

// Type implements basetypes.ObjectValuable.
func (m PipelineLibrary_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"file": basetypes.ListType{
				ElemType: FileLibrary_SdkV2{}.Type(ctx),
			},
			"glob": basetypes.ListType{
				ElemType: PathPattern_SdkV2{}.Type(ctx),
			},
			"jar": types.StringType,
			"maven": basetypes.ListType{
				ElemType: compute_tf.MavenLibrary_SdkV2{}.Type(ctx),
			},
			"notebook": basetypes.ListType{
				ElemType: NotebookLibrary_SdkV2{}.Type(ctx),
			},
			"whl": types.StringType,
		},
	}
}

// GetFile returns the value of the File field in PipelineLibrary_SdkV2 as
// a FileLibrary_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *PipelineLibrary_SdkV2) GetFile(ctx context.Context) (FileLibrary_SdkV2, bool) {
	var e FileLibrary_SdkV2
	if m.File.IsNull() || m.File.IsUnknown() {
		return e, false
	}
	var v []FileLibrary_SdkV2
	d := m.File.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetFile sets the value of the File field in PipelineLibrary_SdkV2.
func (m *PipelineLibrary_SdkV2) SetFile(ctx context.Context, v FileLibrary_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["file"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.File = types.ListValueMust(t, vs)
}

// GetGlob returns the value of the Glob field in PipelineLibrary_SdkV2 as
// a PathPattern_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *PipelineLibrary_SdkV2) GetGlob(ctx context.Context) (PathPattern_SdkV2, bool) {
	var e PathPattern_SdkV2
	if m.Glob.IsNull() || m.Glob.IsUnknown() {
		return e, false
	}
	var v []PathPattern_SdkV2
	d := m.Glob.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetGlob sets the value of the Glob field in PipelineLibrary_SdkV2.
func (m *PipelineLibrary_SdkV2) SetGlob(ctx context.Context, v PathPattern_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["glob"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Glob = types.ListValueMust(t, vs)
}

// GetMaven returns the value of the Maven field in PipelineLibrary_SdkV2 as
// a compute_tf.MavenLibrary_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *PipelineLibrary_SdkV2) GetMaven(ctx context.Context) (compute_tf.MavenLibrary_SdkV2, bool) {
	var e compute_tf.MavenLibrary_SdkV2
	if m.Maven.IsNull() || m.Maven.IsUnknown() {
		return e, false
	}
	var v []compute_tf.MavenLibrary_SdkV2
	d := m.Maven.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetMaven sets the value of the Maven field in PipelineLibrary_SdkV2.
func (m *PipelineLibrary_SdkV2) SetMaven(ctx context.Context, v compute_tf.MavenLibrary_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["maven"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Maven = types.ListValueMust(t, vs)
}

// GetNotebook returns the value of the Notebook field in PipelineLibrary_SdkV2 as
// a NotebookLibrary_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *PipelineLibrary_SdkV2) GetNotebook(ctx context.Context) (NotebookLibrary_SdkV2, bool) {
	var e NotebookLibrary_SdkV2
	if m.Notebook.IsNull() || m.Notebook.IsUnknown() {
		return e, false
	}
	var v []NotebookLibrary_SdkV2
	d := m.Notebook.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetNotebook sets the value of the Notebook field in PipelineLibrary_SdkV2.
func (m *PipelineLibrary_SdkV2) SetNotebook(ctx context.Context, v NotebookLibrary_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["notebook"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Notebook = types.ListValueMust(t, vs)
}

type PipelinePermission_SdkV2 struct {
	Inherited types.Bool `tfsdk:"inherited"`

	InheritedFromObject types.List `tfsdk:"inherited_from_object"`

	PermissionLevel types.String `tfsdk:"permission_level"`
}

func (to *PipelinePermission_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from PipelinePermission_SdkV2) {
	if !from.InheritedFromObject.IsNull() && !from.InheritedFromObject.IsUnknown() && to.InheritedFromObject.IsNull() && len(from.InheritedFromObject.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for InheritedFromObject, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.InheritedFromObject = from.InheritedFromObject
	}
}

func (to *PipelinePermission_SdkV2) SyncFieldsDuringRead(ctx context.Context, from PipelinePermission_SdkV2) {
	if !from.InheritedFromObject.IsNull() && !from.InheritedFromObject.IsUnknown() && to.InheritedFromObject.IsNull() && len(from.InheritedFromObject.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for InheritedFromObject, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.InheritedFromObject = from.InheritedFromObject
	}
}

func (m PipelinePermission_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["inherited"] = attrs["inherited"].SetOptional()
	attrs["inherited_from_object"] = attrs["inherited_from_object"].SetOptional()
	attrs["permission_level"] = attrs["permission_level"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in PipelinePermission.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m PipelinePermission_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"inherited_from_object": reflect.TypeFor[types.String](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, PipelinePermission_SdkV2
// only implements ToObjectValue() and Type().
func (m PipelinePermission_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"inherited":             m.Inherited,
			"inherited_from_object": m.InheritedFromObject,
			"permission_level":      m.PermissionLevel,
		})
}

// Type implements basetypes.ObjectValuable.
func (m PipelinePermission_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"inherited": types.BoolType,
			"inherited_from_object": basetypes.ListType{
				ElemType: types.StringType,
			},
			"permission_level": types.StringType,
		},
	}
}

// GetInheritedFromObject returns the value of the InheritedFromObject field in PipelinePermission_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *PipelinePermission_SdkV2) GetInheritedFromObject(ctx context.Context) ([]types.String, bool) {
	if m.InheritedFromObject.IsNull() || m.InheritedFromObject.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.InheritedFromObject.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetInheritedFromObject sets the value of the InheritedFromObject field in PipelinePermission_SdkV2.
func (m *PipelinePermission_SdkV2) SetInheritedFromObject(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["inherited_from_object"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.InheritedFromObject = types.ListValueMust(t, vs)
}

type PipelinePermissions_SdkV2 struct {
	AccessControlList types.List `tfsdk:"access_control_list"`

	ObjectId types.String `tfsdk:"object_id"`

	ObjectType types.String `tfsdk:"object_type"`
}

func (to *PipelinePermissions_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from PipelinePermissions_SdkV2) {
	if !from.AccessControlList.IsNull() && !from.AccessControlList.IsUnknown() && to.AccessControlList.IsNull() && len(from.AccessControlList.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for AccessControlList, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.AccessControlList = from.AccessControlList
	}
	if !from.AccessControlList.IsNull() && !from.AccessControlList.IsUnknown() {
		if toAccessControlList, ok := to.GetAccessControlList(ctx); ok {
			if fromAccessControlList, ok := from.GetAccessControlList(ctx); ok {
				// Recursively sync the fields of each AccessControlList element by position.
				for i := range toAccessControlList {
					if i < len(fromAccessControlList) {
						toAccessControlList[i].SyncFieldsDuringCreateOrUpdate(ctx, fromAccessControlList[i])
					}
				}
				to.SetAccessControlList(ctx, toAccessControlList)
			}
		}
	}
}

func (to *PipelinePermissions_SdkV2) SyncFieldsDuringRead(ctx context.Context, from PipelinePermissions_SdkV2) {
	if !from.AccessControlList.IsNull() && !from.AccessControlList.IsUnknown() && to.AccessControlList.IsNull() && len(from.AccessControlList.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for AccessControlList, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.AccessControlList = from.AccessControlList
	}
	if !from.AccessControlList.IsNull() && !from.AccessControlList.IsUnknown() {
		if toAccessControlList, ok := to.GetAccessControlList(ctx); ok {
			if fromAccessControlList, ok := from.GetAccessControlList(ctx); ok {
				for i := range toAccessControlList {
					if i < len(fromAccessControlList) {
						toAccessControlList[i].SyncFieldsDuringRead(ctx, fromAccessControlList[i])
					}
				}
				to.SetAccessControlList(ctx, toAccessControlList)
			}
		}
	}
}

func (m PipelinePermissions_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["access_control_list"] = attrs["access_control_list"].SetOptional()
	attrs["object_id"] = attrs["object_id"].SetOptional()
	attrs["object_type"] = attrs["object_type"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in PipelinePermissions.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m PipelinePermissions_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"access_control_list": reflect.TypeFor[PipelineAccessControlResponse_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, PipelinePermissions_SdkV2
// only implements ToObjectValue() and Type().
func (m PipelinePermissions_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"access_control_list": m.AccessControlList,
			"object_id":           m.ObjectId,
			"object_type":         m.ObjectType,
		})
}

// Type implements basetypes.ObjectValuable.
func (m PipelinePermissions_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"access_control_list": basetypes.ListType{
				ElemType: PipelineAccessControlResponse_SdkV2{}.Type(ctx),
			},
			"object_id":   types.StringType,
			"object_type": types.StringType,
		},
	}
}

// GetAccessControlList returns the value of the AccessControlList field in PipelinePermissions_SdkV2 as
// a slice of PipelineAccessControlResponse_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *PipelinePermissions_SdkV2) GetAccessControlList(ctx context.Context) ([]PipelineAccessControlResponse_SdkV2, bool) {
	if m.AccessControlList.IsNull() || m.AccessControlList.IsUnknown() {
		return nil, false
	}
	var v []PipelineAccessControlResponse_SdkV2
	d := m.AccessControlList.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetAccessControlList sets the value of the AccessControlList field in PipelinePermissions_SdkV2.
func (m *PipelinePermissions_SdkV2) SetAccessControlList(ctx context.Context, v []PipelineAccessControlResponse_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["access_control_list"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.AccessControlList = types.ListValueMust(t, vs)
}

type PipelinePermissionsDescription_SdkV2 struct {
	Description types.String `tfsdk:"description"`

	PermissionLevel types.String `tfsdk:"permission_level"`
}

func (to *PipelinePermissionsDescription_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from PipelinePermissionsDescription_SdkV2) {
}

func (to *PipelinePermissionsDescription_SdkV2) SyncFieldsDuringRead(ctx context.Context, from PipelinePermissionsDescription_SdkV2) {
}

func (m PipelinePermissionsDescription_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["description"] = attrs["description"].SetOptional()
	attrs["permission_level"] = attrs["permission_level"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in PipelinePermissionsDescription.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m PipelinePermissionsDescription_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, PipelinePermissionsDescription_SdkV2
// only implements ToObjectValue() and Type().
func (m PipelinePermissionsDescription_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"description":      m.Description,
			"permission_level": m.PermissionLevel,
		})
}

// Type implements basetypes.ObjectValuable.
func (m PipelinePermissionsDescription_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"description":      types.StringType,
			"permission_level": types.StringType,
		},
	}
}

type PipelinePermissionsRequest_SdkV2 struct {
	AccessControlList types.List `tfsdk:"access_control_list"`
	// The pipeline for which to get or manage permissions.
	PipelineId types.String `tfsdk:"-"`
}

func (to *PipelinePermissionsRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from PipelinePermissionsRequest_SdkV2) {
	if !from.AccessControlList.IsNull() && !from.AccessControlList.IsUnknown() && to.AccessControlList.IsNull() && len(from.AccessControlList.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for AccessControlList, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.AccessControlList = from.AccessControlList
	}
	if !from.AccessControlList.IsNull() && !from.AccessControlList.IsUnknown() {
		if toAccessControlList, ok := to.GetAccessControlList(ctx); ok {
			if fromAccessControlList, ok := from.GetAccessControlList(ctx); ok {
				// Recursively sync the fields of each AccessControlList element by position.
				for i := range toAccessControlList {
					if i < len(fromAccessControlList) {
						toAccessControlList[i].SyncFieldsDuringCreateOrUpdate(ctx, fromAccessControlList[i])
					}
				}
				to.SetAccessControlList(ctx, toAccessControlList)
			}
		}
	}
}

func (to *PipelinePermissionsRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from PipelinePermissionsRequest_SdkV2) {
	if !from.AccessControlList.IsNull() && !from.AccessControlList.IsUnknown() && to.AccessControlList.IsNull() && len(from.AccessControlList.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for AccessControlList, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.AccessControlList = from.AccessControlList
	}
	if !from.AccessControlList.IsNull() && !from.AccessControlList.IsUnknown() {
		if toAccessControlList, ok := to.GetAccessControlList(ctx); ok {
			if fromAccessControlList, ok := from.GetAccessControlList(ctx); ok {
				for i := range toAccessControlList {
					if i < len(fromAccessControlList) {
						toAccessControlList[i].SyncFieldsDuringRead(ctx, fromAccessControlList[i])
					}
				}
				to.SetAccessControlList(ctx, toAccessControlList)
			}
		}
	}
}

func (m PipelinePermissionsRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["access_control_list"] = attrs["access_control_list"].SetOptional()
	attrs["pipeline_id"] = attrs["pipeline_id"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in PipelinePermissionsRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m PipelinePermissionsRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"access_control_list": reflect.TypeFor[PipelineAccessControlRequest_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, PipelinePermissionsRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m PipelinePermissionsRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"access_control_list": m.AccessControlList,
			"pipeline_id":         m.PipelineId,
		})
}

// Type implements basetypes.ObjectValuable.
func (m PipelinePermissionsRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"access_control_list": basetypes.ListType{
				ElemType: PipelineAccessControlRequest_SdkV2{}.Type(ctx),
			},
			"pipeline_id": types.StringType,
		},
	}
}

// GetAccessControlList returns the value of the AccessControlList field in PipelinePermissionsRequest_SdkV2 as
// a slice of PipelineAccessControlRequest_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *PipelinePermissionsRequest_SdkV2) GetAccessControlList(ctx context.Context) ([]PipelineAccessControlRequest_SdkV2, bool) {
	if m.AccessControlList.IsNull() || m.AccessControlList.IsUnknown() {
		return nil, false
	}
	var v []PipelineAccessControlRequest_SdkV2
	d := m.AccessControlList.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetAccessControlList sets the value of the AccessControlList field in PipelinePermissionsRequest_SdkV2.
func (m *PipelinePermissionsRequest_SdkV2) SetAccessControlList(ctx context.Context, v []PipelineAccessControlRequest_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["access_control_list"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.AccessControlList = types.ListValueMust(t, vs)
}

type PipelineSpec_SdkV2 struct {
	// ID (UUID) of the serverless budget policy applied to this pipeline. Only
	// supported for serverless pipelines.
	BudgetPolicyId types.String `tfsdk:"budget_policy_id"`
	// A catalog in Unity Catalog to publish data from this pipeline to. Tables
	// are published to the schema set in `schema` (or the legacy `target`)
	// inside this catalog, for example `catalog`.`schema`.`table`; source code
	// can also use fully qualified names to write to other schemas and
	// catalogs. If `catalog` is not specified, the pipeline uses the legacy
	// Hive metastore.
	Catalog types.String `tfsdk:"catalog"`
	// Release channel that selects the pipeline runtime version: `CURRENT` (the
	// default) or `PREVIEW`, which runs on the upcoming runtime release.
	Channel types.String `tfsdk:"channel"`
	// Cluster settings for this pipeline deployment. Applies to classic
	// (non-serverless) pipelines. Omit this field when `serverless` is `true`.
	Clusters types.List `tfsdk:"clusters"`
	// String-String configuration for this pipeline execution.
	Configuration types.Map `tfsdk:"configuration"`
	// Whether the pipeline is continuous or triggered. This replaces `trigger`.
	//
	// Deprecated: wrap the pipeline in a continuous job instead, which also
	// lets you take advantage of job-level settings such as performance mode.
	// When the pipeline is started by a continuous job, the job's setting takes
	// precedence and this field is ignored.
	Continuous types.Bool `tfsdk:"continuous"`
	// Deployment type of this pipeline.
	Deployment types.List `tfsdk:"deployment"`
	// Whether the pipeline is in Development mode. Defaults to false.
	//
	// Deprecated: set development mode for each update instead.
	Development types.Bool `tfsdk:"development"`
	// Pipeline product edition: `CORE`, `PRO`, or `ADVANCED`. Serverless
	// pipelines require `ADVANCED`.
	Edition types.String `tfsdk:"edition"`
	// Environment specification for this pipeline used to install dependencies.
	Environment types.List `tfsdk:"environment"`
	// Event log configuration for this pipeline
	EventLog types.List `tfsdk:"event_log"`
	// Filters on which Pipeline packages to include in the deployed graph.
	Filters types.List `tfsdk:"filters"`
	// The definition of a gateway pipeline to support change data capture.
	GatewayDefinition types.List `tfsdk:"gateway_definition"`
	// Unique identifier for this pipeline.
	Id types.String `tfsdk:"id"`
	// The configuration for a managed ingestion pipeline. These settings cannot
	// be used with the 'libraries', 'schema', 'target', or 'catalog' settings.
	IngestionDefinition types.List `tfsdk:"ingestion_definition"`
	// Libraries or code needed by this deployment.
	Libraries types.List `tfsdk:"libraries"`
	// Friendly identifier for this pipeline.
	Name types.String `tfsdk:"name"`
	// List of notification settings for this pipeline.
	Notifications types.List `tfsdk:"notifications"`
	// Path of the pipeline parent folder in workspace file tree.
	//
	// If absent, the pipeline doesn't have a parent folder.
	//
	// Example: /Workspace/Projects/my_project
	ParentPath types.String `tfsdk:"parent_path"`
	// Whether Photon is enabled for this pipeline.
	Photon types.Bool `tfsdk:"photon"`
	// Restart window of this pipeline.
	RestartWindow types.List `tfsdk:"restart_window"`
	// Root path for this pipeline. This is used as the root directory when
	// editing the pipeline in the Databricks user interface and it is added to
	// sys.path when executing Python sources during pipeline execution.
	RootPath types.String `tfsdk:"root_path"`
	// The default schema (database) where tables are read from or published to.
	Schema types.String `tfsdk:"schema"`
	// Whether serverless compute is enabled for this pipeline. Serverless is
	// the recommended compute for new pipelines; set this to `true` to run the
	// pipeline on serverless. For notebook/file pipelines, omitting this field
	// uses classic compute configured through the `clusters` field. When
	// `true`, omit `clusters`; Photon is always enabled.
	Serverless types.Bool `tfsdk:"serverless"`
	// Serverless compute ID specified by the user for serverless pipelines. Use
	// compute_policy_id instead. Only one of these fields may be set.
	ServerlessComputeId types.String `tfsdk:"serverless_compute_id"`
	// DBFS root directory for storing checkpoints and tables.
	Storage types.String `tfsdk:"storage"`
	// A map of tags associated with the pipeline. These are forwarded to the
	// cluster as cluster tags, and are therefore subject to the same
	// limitations. A maximum of 25 tags can be added to the pipeline.
	Tags types.Map `tfsdk:"tags"`
	// Target schema (database) to add tables in this pipeline to. Exactly one
	// of `schema` or `target` must be specified. To publish to Unity Catalog,
	// also specify `catalog`. This legacy field is deprecated for pipeline
	// creation in favor of the `schema` field.
	Target types.String `tfsdk:"target"`
	// Test configuration for this pipeline. Used only by test-only updates.
	Testing types.List `tfsdk:"testing"`
	// Which pipeline trigger to use. Deprecated: Use `continuous` instead.
	Trigger types.List `tfsdk:"trigger"`
	// Usage policy of this pipeline.
	UsagePolicyId types.String `tfsdk:"usage_policy_id"`
}

func (to *PipelineSpec_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from PipelineSpec_SdkV2) {
	if !from.Clusters.IsNull() && !from.Clusters.IsUnknown() && to.Clusters.IsNull() && len(from.Clusters.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Clusters, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Clusters = from.Clusters
	}
	if !from.Clusters.IsNull() && !from.Clusters.IsUnknown() {
		if toClusters, ok := to.GetClusters(ctx); ok {
			if fromClusters, ok := from.GetClusters(ctx); ok {
				// Recursively sync the fields of each Clusters element by position.
				for i := range toClusters {
					if i < len(fromClusters) {
						toClusters[i].SyncFieldsDuringCreateOrUpdate(ctx, fromClusters[i])
					}
				}
				to.SetClusters(ctx, toClusters)
			}
		}
	}
	if !from.Configuration.IsNull() && !from.Configuration.IsUnknown() && to.Configuration.IsNull() && len(from.Configuration.Elements()) == 0 {
		// The default representation of an empty map for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty map for Configuration, and the deserialized field value is Null,
		// set the resulting resource state to the empty map to match the planned value.
		to.Configuration = from.Configuration
	}
	if !from.Deployment.IsNull() && !from.Deployment.IsUnknown() {
		if toDeployment, ok := to.GetDeployment(ctx); ok {
			if fromDeployment, ok := from.GetDeployment(ctx); ok {
				// Recursively sync the fields of Deployment
				toDeployment.SyncFieldsDuringCreateOrUpdate(ctx, fromDeployment)
				to.SetDeployment(ctx, toDeployment)
			}
		}
	}
	if !from.Environment.IsNull() && !from.Environment.IsUnknown() {
		if toEnvironment, ok := to.GetEnvironment(ctx); ok {
			if fromEnvironment, ok := from.GetEnvironment(ctx); ok {
				// Recursively sync the fields of Environment
				toEnvironment.SyncFieldsDuringCreateOrUpdate(ctx, fromEnvironment)
				to.SetEnvironment(ctx, toEnvironment)
			}
		}
	}
	if !from.EventLog.IsNull() && !from.EventLog.IsUnknown() {
		if toEventLog, ok := to.GetEventLog(ctx); ok {
			if fromEventLog, ok := from.GetEventLog(ctx); ok {
				// Recursively sync the fields of EventLog
				toEventLog.SyncFieldsDuringCreateOrUpdate(ctx, fromEventLog)
				to.SetEventLog(ctx, toEventLog)
			}
		}
	}
	if !from.Filters.IsNull() && !from.Filters.IsUnknown() {
		if toFilters, ok := to.GetFilters(ctx); ok {
			if fromFilters, ok := from.GetFilters(ctx); ok {
				// Recursively sync the fields of Filters
				toFilters.SyncFieldsDuringCreateOrUpdate(ctx, fromFilters)
				to.SetFilters(ctx, toFilters)
			}
		}
	}
	if !from.GatewayDefinition.IsNull() && !from.GatewayDefinition.IsUnknown() {
		if toGatewayDefinition, ok := to.GetGatewayDefinition(ctx); ok {
			if fromGatewayDefinition, ok := from.GetGatewayDefinition(ctx); ok {
				// Recursively sync the fields of GatewayDefinition
				toGatewayDefinition.SyncFieldsDuringCreateOrUpdate(ctx, fromGatewayDefinition)
				to.SetGatewayDefinition(ctx, toGatewayDefinition)
			}
		}
	}
	if !from.IngestionDefinition.IsNull() && !from.IngestionDefinition.IsUnknown() {
		if toIngestionDefinition, ok := to.GetIngestionDefinition(ctx); ok {
			if fromIngestionDefinition, ok := from.GetIngestionDefinition(ctx); ok {
				// Recursively sync the fields of IngestionDefinition
				toIngestionDefinition.SyncFieldsDuringCreateOrUpdate(ctx, fromIngestionDefinition)
				to.SetIngestionDefinition(ctx, toIngestionDefinition)
			}
		}
	}
	if !from.Libraries.IsNull() && !from.Libraries.IsUnknown() && to.Libraries.IsNull() && len(from.Libraries.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Libraries, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Libraries = from.Libraries
	}
	if !from.Libraries.IsNull() && !from.Libraries.IsUnknown() {
		if toLibraries, ok := to.GetLibraries(ctx); ok {
			if fromLibraries, ok := from.GetLibraries(ctx); ok {
				// Recursively sync the fields of each Libraries element by position.
				for i := range toLibraries {
					if i < len(fromLibraries) {
						toLibraries[i].SyncFieldsDuringCreateOrUpdate(ctx, fromLibraries[i])
					}
				}
				to.SetLibraries(ctx, toLibraries)
			}
		}
	}
	if !from.Notifications.IsNull() && !from.Notifications.IsUnknown() && to.Notifications.IsNull() && len(from.Notifications.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Notifications, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Notifications = from.Notifications
	}
	if !from.Notifications.IsNull() && !from.Notifications.IsUnknown() {
		if toNotifications, ok := to.GetNotifications(ctx); ok {
			if fromNotifications, ok := from.GetNotifications(ctx); ok {
				// Recursively sync the fields of each Notifications element by position.
				for i := range toNotifications {
					if i < len(fromNotifications) {
						toNotifications[i].SyncFieldsDuringCreateOrUpdate(ctx, fromNotifications[i])
					}
				}
				to.SetNotifications(ctx, toNotifications)
			}
		}
	}
	if !from.RestartWindow.IsNull() && !from.RestartWindow.IsUnknown() {
		if toRestartWindow, ok := to.GetRestartWindow(ctx); ok {
			if fromRestartWindow, ok := from.GetRestartWindow(ctx); ok {
				// Recursively sync the fields of RestartWindow
				toRestartWindow.SyncFieldsDuringCreateOrUpdate(ctx, fromRestartWindow)
				to.SetRestartWindow(ctx, toRestartWindow)
			}
		}
	}
	if !from.Tags.IsNull() && !from.Tags.IsUnknown() && to.Tags.IsNull() && len(from.Tags.Elements()) == 0 {
		// The default representation of an empty map for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty map for Tags, and the deserialized field value is Null,
		// set the resulting resource state to the empty map to match the planned value.
		to.Tags = from.Tags
	}
	if !from.Testing.IsNull() && !from.Testing.IsUnknown() {
		if toTesting, ok := to.GetTesting(ctx); ok {
			if fromTesting, ok := from.GetTesting(ctx); ok {
				// Recursively sync the fields of Testing
				toTesting.SyncFieldsDuringCreateOrUpdate(ctx, fromTesting)
				to.SetTesting(ctx, toTesting)
			}
		}
	}
	if !from.Trigger.IsNull() && !from.Trigger.IsUnknown() {
		if toTrigger, ok := to.GetTrigger(ctx); ok {
			if fromTrigger, ok := from.GetTrigger(ctx); ok {
				// Recursively sync the fields of Trigger
				toTrigger.SyncFieldsDuringCreateOrUpdate(ctx, fromTrigger)
				to.SetTrigger(ctx, toTrigger)
			}
		}
	}
}

func (to *PipelineSpec_SdkV2) SyncFieldsDuringRead(ctx context.Context, from PipelineSpec_SdkV2) {
	if !from.Clusters.IsNull() && !from.Clusters.IsUnknown() && to.Clusters.IsNull() && len(from.Clusters.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Clusters, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Clusters = from.Clusters
	}
	if !from.Clusters.IsNull() && !from.Clusters.IsUnknown() {
		if toClusters, ok := to.GetClusters(ctx); ok {
			if fromClusters, ok := from.GetClusters(ctx); ok {
				for i := range toClusters {
					if i < len(fromClusters) {
						toClusters[i].SyncFieldsDuringRead(ctx, fromClusters[i])
					}
				}
				to.SetClusters(ctx, toClusters)
			}
		}
	}
	if !from.Configuration.IsNull() && !from.Configuration.IsUnknown() && to.Configuration.IsNull() && len(from.Configuration.Elements()) == 0 {
		// The default representation of an empty map for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty map for Configuration, and the deserialized field value is Null,
		// set the resulting resource state to the empty map to match the planned value.
		to.Configuration = from.Configuration
	}
	if !from.Deployment.IsNull() && !from.Deployment.IsUnknown() {
		if toDeployment, ok := to.GetDeployment(ctx); ok {
			if fromDeployment, ok := from.GetDeployment(ctx); ok {
				toDeployment.SyncFieldsDuringRead(ctx, fromDeployment)
				to.SetDeployment(ctx, toDeployment)
			}
		}
	}
	if !from.Environment.IsNull() && !from.Environment.IsUnknown() {
		if toEnvironment, ok := to.GetEnvironment(ctx); ok {
			if fromEnvironment, ok := from.GetEnvironment(ctx); ok {
				toEnvironment.SyncFieldsDuringRead(ctx, fromEnvironment)
				to.SetEnvironment(ctx, toEnvironment)
			}
		}
	}
	if !from.EventLog.IsNull() && !from.EventLog.IsUnknown() {
		if toEventLog, ok := to.GetEventLog(ctx); ok {
			if fromEventLog, ok := from.GetEventLog(ctx); ok {
				toEventLog.SyncFieldsDuringRead(ctx, fromEventLog)
				to.SetEventLog(ctx, toEventLog)
			}
		}
	}
	if !from.Filters.IsNull() && !from.Filters.IsUnknown() {
		if toFilters, ok := to.GetFilters(ctx); ok {
			if fromFilters, ok := from.GetFilters(ctx); ok {
				toFilters.SyncFieldsDuringRead(ctx, fromFilters)
				to.SetFilters(ctx, toFilters)
			}
		}
	}
	if !from.GatewayDefinition.IsNull() && !from.GatewayDefinition.IsUnknown() {
		if toGatewayDefinition, ok := to.GetGatewayDefinition(ctx); ok {
			if fromGatewayDefinition, ok := from.GetGatewayDefinition(ctx); ok {
				toGatewayDefinition.SyncFieldsDuringRead(ctx, fromGatewayDefinition)
				to.SetGatewayDefinition(ctx, toGatewayDefinition)
			}
		}
	}
	if !from.IngestionDefinition.IsNull() && !from.IngestionDefinition.IsUnknown() {
		if toIngestionDefinition, ok := to.GetIngestionDefinition(ctx); ok {
			if fromIngestionDefinition, ok := from.GetIngestionDefinition(ctx); ok {
				toIngestionDefinition.SyncFieldsDuringRead(ctx, fromIngestionDefinition)
				to.SetIngestionDefinition(ctx, toIngestionDefinition)
			}
		}
	}
	if !from.Libraries.IsNull() && !from.Libraries.IsUnknown() && to.Libraries.IsNull() && len(from.Libraries.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Libraries, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Libraries = from.Libraries
	}
	if !from.Libraries.IsNull() && !from.Libraries.IsUnknown() {
		if toLibraries, ok := to.GetLibraries(ctx); ok {
			if fromLibraries, ok := from.GetLibraries(ctx); ok {
				for i := range toLibraries {
					if i < len(fromLibraries) {
						toLibraries[i].SyncFieldsDuringRead(ctx, fromLibraries[i])
					}
				}
				to.SetLibraries(ctx, toLibraries)
			}
		}
	}
	if !from.Notifications.IsNull() && !from.Notifications.IsUnknown() && to.Notifications.IsNull() && len(from.Notifications.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Notifications, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Notifications = from.Notifications
	}
	if !from.Notifications.IsNull() && !from.Notifications.IsUnknown() {
		if toNotifications, ok := to.GetNotifications(ctx); ok {
			if fromNotifications, ok := from.GetNotifications(ctx); ok {
				for i := range toNotifications {
					if i < len(fromNotifications) {
						toNotifications[i].SyncFieldsDuringRead(ctx, fromNotifications[i])
					}
				}
				to.SetNotifications(ctx, toNotifications)
			}
		}
	}
	if !from.RestartWindow.IsNull() && !from.RestartWindow.IsUnknown() {
		if toRestartWindow, ok := to.GetRestartWindow(ctx); ok {
			if fromRestartWindow, ok := from.GetRestartWindow(ctx); ok {
				toRestartWindow.SyncFieldsDuringRead(ctx, fromRestartWindow)
				to.SetRestartWindow(ctx, toRestartWindow)
			}
		}
	}
	if !from.Tags.IsNull() && !from.Tags.IsUnknown() && to.Tags.IsNull() && len(from.Tags.Elements()) == 0 {
		// The default representation of an empty map for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty map for Tags, and the deserialized field value is Null,
		// set the resulting resource state to the empty map to match the planned value.
		to.Tags = from.Tags
	}
	if !from.Testing.IsNull() && !from.Testing.IsUnknown() {
		if toTesting, ok := to.GetTesting(ctx); ok {
			if fromTesting, ok := from.GetTesting(ctx); ok {
				toTesting.SyncFieldsDuringRead(ctx, fromTesting)
				to.SetTesting(ctx, toTesting)
			}
		}
	}
	if !from.Trigger.IsNull() && !from.Trigger.IsUnknown() {
		if toTrigger, ok := to.GetTrigger(ctx); ok {
			if fromTrigger, ok := from.GetTrigger(ctx); ok {
				toTrigger.SyncFieldsDuringRead(ctx, fromTrigger)
				to.SetTrigger(ctx, toTrigger)
			}
		}
	}
}

func (m PipelineSpec_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["budget_policy_id"] = attrs["budget_policy_id"].SetOptional()
	attrs["catalog"] = attrs["catalog"].SetOptional()
	attrs["channel"] = attrs["channel"].SetOptional()
	attrs["clusters"] = attrs["clusters"].SetOptional()
	attrs["configuration"] = attrs["configuration"].SetOptional()
	attrs["continuous"] = attrs["continuous"].SetOptional()
	attrs["deployment"] = attrs["deployment"].SetOptional()
	attrs["deployment"] = attrs["deployment"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["development"] = attrs["development"].SetOptional()
	attrs["edition"] = attrs["edition"].SetOptional()
	attrs["environment"] = attrs["environment"].SetOptional()
	attrs["environment"] = attrs["environment"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["event_log"] = attrs["event_log"].SetOptional()
	attrs["event_log"] = attrs["event_log"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["filters"] = attrs["filters"].SetOptional()
	attrs["filters"] = attrs["filters"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["gateway_definition"] = attrs["gateway_definition"].SetOptional()
	attrs["gateway_definition"] = attrs["gateway_definition"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["id"] = attrs["id"].SetOptional()
	attrs["ingestion_definition"] = attrs["ingestion_definition"].SetOptional()
	attrs["ingestion_definition"] = attrs["ingestion_definition"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["libraries"] = attrs["libraries"].SetOptional()
	attrs["name"] = attrs["name"].SetOptional()
	attrs["notifications"] = attrs["notifications"].SetOptional()
	attrs["parent_path"] = attrs["parent_path"].SetOptional()
	attrs["photon"] = attrs["photon"].SetOptional()
	attrs["restart_window"] = attrs["restart_window"].SetOptional()
	attrs["restart_window"] = attrs["restart_window"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["root_path"] = attrs["root_path"].SetOptional()
	attrs["schema"] = attrs["schema"].SetOptional()
	attrs["serverless"] = attrs["serverless"].SetOptional()
	attrs["serverless_compute_id"] = attrs["serverless_compute_id"].SetOptional()
	attrs["storage"] = attrs["storage"].SetOptional()
	attrs["tags"] = attrs["tags"].SetOptional()
	attrs["target"] = attrs["target"].SetOptional()
	attrs["testing"] = attrs["testing"].SetOptional()
	attrs["testing"] = attrs["testing"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["trigger"] = attrs["trigger"].SetOptional()
	attrs["trigger"] = attrs["trigger"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["usage_policy_id"] = attrs["usage_policy_id"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in PipelineSpec.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m PipelineSpec_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"clusters":             reflect.TypeFor[PipelineCluster_SdkV2](),
		"configuration":        reflect.TypeFor[types.String](),
		"deployment":           reflect.TypeFor[PipelineDeployment_SdkV2](),
		"environment":          reflect.TypeFor[PipelinesEnvironment_SdkV2](),
		"event_log":            reflect.TypeFor[EventLogSpec_SdkV2](),
		"filters":              reflect.TypeFor[Filters_SdkV2](),
		"gateway_definition":   reflect.TypeFor[IngestionGatewayPipelineDefinition_SdkV2](),
		"ingestion_definition": reflect.TypeFor[IngestionPipelineDefinition_SdkV2](),
		"libraries":            reflect.TypeFor[PipelineLibrary_SdkV2](),
		"notifications":        reflect.TypeFor[Notifications_SdkV2](),
		"restart_window":       reflect.TypeFor[RestartWindow_SdkV2](),
		"tags":                 reflect.TypeFor[types.String](),
		"testing":              reflect.TypeFor[PipelineTesting_SdkV2](),
		"trigger":              reflect.TypeFor[PipelineTrigger_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, PipelineSpec_SdkV2
// only implements ToObjectValue() and Type().
func (m PipelineSpec_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"budget_policy_id":      m.BudgetPolicyId,
			"catalog":               m.Catalog,
			"channel":               m.Channel,
			"clusters":              m.Clusters,
			"configuration":         m.Configuration,
			"continuous":            m.Continuous,
			"deployment":            m.Deployment,
			"development":           m.Development,
			"edition":               m.Edition,
			"environment":           m.Environment,
			"event_log":             m.EventLog,
			"filters":               m.Filters,
			"gateway_definition":    m.GatewayDefinition,
			"id":                    m.Id,
			"ingestion_definition":  m.IngestionDefinition,
			"libraries":             m.Libraries,
			"name":                  m.Name,
			"notifications":         m.Notifications,
			"parent_path":           m.ParentPath,
			"photon":                m.Photon,
			"restart_window":        m.RestartWindow,
			"root_path":             m.RootPath,
			"schema":                m.Schema,
			"serverless":            m.Serverless,
			"serverless_compute_id": m.ServerlessComputeId,
			"storage":               m.Storage,
			"tags":                  m.Tags,
			"target":                m.Target,
			"testing":               m.Testing,
			"trigger":               m.Trigger,
			"usage_policy_id":       m.UsagePolicyId,
		})
}

// Type implements basetypes.ObjectValuable.
func (m PipelineSpec_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"budget_policy_id": types.StringType,
			"catalog":          types.StringType,
			"channel":          types.StringType,
			"clusters": basetypes.ListType{
				ElemType: PipelineCluster_SdkV2{}.Type(ctx),
			},
			"configuration": basetypes.MapType{
				ElemType: types.StringType,
			},
			"continuous": types.BoolType,
			"deployment": basetypes.ListType{
				ElemType: PipelineDeployment_SdkV2{}.Type(ctx),
			},
			"development": types.BoolType,
			"edition":     types.StringType,
			"environment": basetypes.ListType{
				ElemType: PipelinesEnvironment_SdkV2{}.Type(ctx),
			},
			"event_log": basetypes.ListType{
				ElemType: EventLogSpec_SdkV2{}.Type(ctx),
			},
			"filters": basetypes.ListType{
				ElemType: Filters_SdkV2{}.Type(ctx),
			},
			"gateway_definition": basetypes.ListType{
				ElemType: IngestionGatewayPipelineDefinition_SdkV2{}.Type(ctx),
			},
			"id": types.StringType,
			"ingestion_definition": basetypes.ListType{
				ElemType: IngestionPipelineDefinition_SdkV2{}.Type(ctx),
			},
			"libraries": basetypes.ListType{
				ElemType: PipelineLibrary_SdkV2{}.Type(ctx),
			},
			"name": types.StringType,
			"notifications": basetypes.ListType{
				ElemType: Notifications_SdkV2{}.Type(ctx),
			},
			"parent_path": types.StringType,
			"photon":      types.BoolType,
			"restart_window": basetypes.ListType{
				ElemType: RestartWindow_SdkV2{}.Type(ctx),
			},
			"root_path":             types.StringType,
			"schema":                types.StringType,
			"serverless":            types.BoolType,
			"serverless_compute_id": types.StringType,
			"storage":               types.StringType,
			"tags": basetypes.MapType{
				ElemType: types.StringType,
			},
			"target": types.StringType,
			"testing": basetypes.ListType{
				ElemType: PipelineTesting_SdkV2{}.Type(ctx),
			},
			"trigger": basetypes.ListType{
				ElemType: PipelineTrigger_SdkV2{}.Type(ctx),
			},
			"usage_policy_id": types.StringType,
		},
	}
}

// GetClusters returns the value of the Clusters field in PipelineSpec_SdkV2 as
// a slice of PipelineCluster_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *PipelineSpec_SdkV2) GetClusters(ctx context.Context) ([]PipelineCluster_SdkV2, bool) {
	if m.Clusters.IsNull() || m.Clusters.IsUnknown() {
		return nil, false
	}
	var v []PipelineCluster_SdkV2
	d := m.Clusters.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetClusters sets the value of the Clusters field in PipelineSpec_SdkV2.
func (m *PipelineSpec_SdkV2) SetClusters(ctx context.Context, v []PipelineCluster_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["clusters"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Clusters = types.ListValueMust(t, vs)
}

// GetConfiguration returns the value of the Configuration field in PipelineSpec_SdkV2 as
// a map of string to types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *PipelineSpec_SdkV2) GetConfiguration(ctx context.Context) (map[string]types.String, bool) {
	if m.Configuration.IsNull() || m.Configuration.IsUnknown() {
		return nil, false
	}
	var v map[string]types.String
	d := m.Configuration.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetConfiguration sets the value of the Configuration field in PipelineSpec_SdkV2.
func (m *PipelineSpec_SdkV2) SetConfiguration(ctx context.Context, v map[string]types.String) {
	vs := make(map[string]attr.Value, len(v))
	for k, e := range v {
		vs[k] = e
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["configuration"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Configuration = types.MapValueMust(t, vs)
}

// GetDeployment returns the value of the Deployment field in PipelineSpec_SdkV2 as
// a PipelineDeployment_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *PipelineSpec_SdkV2) GetDeployment(ctx context.Context) (PipelineDeployment_SdkV2, bool) {
	var e PipelineDeployment_SdkV2
	if m.Deployment.IsNull() || m.Deployment.IsUnknown() {
		return e, false
	}
	var v []PipelineDeployment_SdkV2
	d := m.Deployment.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetDeployment sets the value of the Deployment field in PipelineSpec_SdkV2.
func (m *PipelineSpec_SdkV2) SetDeployment(ctx context.Context, v PipelineDeployment_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["deployment"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Deployment = types.ListValueMust(t, vs)
}

// GetEnvironment returns the value of the Environment field in PipelineSpec_SdkV2 as
// a PipelinesEnvironment_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *PipelineSpec_SdkV2) GetEnvironment(ctx context.Context) (PipelinesEnvironment_SdkV2, bool) {
	var e PipelinesEnvironment_SdkV2
	if m.Environment.IsNull() || m.Environment.IsUnknown() {
		return e, false
	}
	var v []PipelinesEnvironment_SdkV2
	d := m.Environment.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetEnvironment sets the value of the Environment field in PipelineSpec_SdkV2.
func (m *PipelineSpec_SdkV2) SetEnvironment(ctx context.Context, v PipelinesEnvironment_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["environment"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Environment = types.ListValueMust(t, vs)
}

// GetEventLog returns the value of the EventLog field in PipelineSpec_SdkV2 as
// a EventLogSpec_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *PipelineSpec_SdkV2) GetEventLog(ctx context.Context) (EventLogSpec_SdkV2, bool) {
	var e EventLogSpec_SdkV2
	if m.EventLog.IsNull() || m.EventLog.IsUnknown() {
		return e, false
	}
	var v []EventLogSpec_SdkV2
	d := m.EventLog.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetEventLog sets the value of the EventLog field in PipelineSpec_SdkV2.
func (m *PipelineSpec_SdkV2) SetEventLog(ctx context.Context, v EventLogSpec_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["event_log"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.EventLog = types.ListValueMust(t, vs)
}

// GetFilters returns the value of the Filters field in PipelineSpec_SdkV2 as
// a Filters_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *PipelineSpec_SdkV2) GetFilters(ctx context.Context) (Filters_SdkV2, bool) {
	var e Filters_SdkV2
	if m.Filters.IsNull() || m.Filters.IsUnknown() {
		return e, false
	}
	var v []Filters_SdkV2
	d := m.Filters.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetFilters sets the value of the Filters field in PipelineSpec_SdkV2.
func (m *PipelineSpec_SdkV2) SetFilters(ctx context.Context, v Filters_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["filters"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Filters = types.ListValueMust(t, vs)
}

// GetGatewayDefinition returns the value of the GatewayDefinition field in PipelineSpec_SdkV2 as
// a IngestionGatewayPipelineDefinition_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *PipelineSpec_SdkV2) GetGatewayDefinition(ctx context.Context) (IngestionGatewayPipelineDefinition_SdkV2, bool) {
	var e IngestionGatewayPipelineDefinition_SdkV2
	if m.GatewayDefinition.IsNull() || m.GatewayDefinition.IsUnknown() {
		return e, false
	}
	var v []IngestionGatewayPipelineDefinition_SdkV2
	d := m.GatewayDefinition.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetGatewayDefinition sets the value of the GatewayDefinition field in PipelineSpec_SdkV2.
func (m *PipelineSpec_SdkV2) SetGatewayDefinition(ctx context.Context, v IngestionGatewayPipelineDefinition_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["gateway_definition"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.GatewayDefinition = types.ListValueMust(t, vs)
}

// GetIngestionDefinition returns the value of the IngestionDefinition field in PipelineSpec_SdkV2 as
// a IngestionPipelineDefinition_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *PipelineSpec_SdkV2) GetIngestionDefinition(ctx context.Context) (IngestionPipelineDefinition_SdkV2, bool) {
	var e IngestionPipelineDefinition_SdkV2
	if m.IngestionDefinition.IsNull() || m.IngestionDefinition.IsUnknown() {
		return e, false
	}
	var v []IngestionPipelineDefinition_SdkV2
	d := m.IngestionDefinition.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetIngestionDefinition sets the value of the IngestionDefinition field in PipelineSpec_SdkV2.
func (m *PipelineSpec_SdkV2) SetIngestionDefinition(ctx context.Context, v IngestionPipelineDefinition_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["ingestion_definition"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.IngestionDefinition = types.ListValueMust(t, vs)
}

// GetLibraries returns the value of the Libraries field in PipelineSpec_SdkV2 as
// a slice of PipelineLibrary_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *PipelineSpec_SdkV2) GetLibraries(ctx context.Context) ([]PipelineLibrary_SdkV2, bool) {
	if m.Libraries.IsNull() || m.Libraries.IsUnknown() {
		return nil, false
	}
	var v []PipelineLibrary_SdkV2
	d := m.Libraries.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetLibraries sets the value of the Libraries field in PipelineSpec_SdkV2.
func (m *PipelineSpec_SdkV2) SetLibraries(ctx context.Context, v []PipelineLibrary_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["libraries"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Libraries = types.ListValueMust(t, vs)
}

// GetNotifications returns the value of the Notifications field in PipelineSpec_SdkV2 as
// a slice of Notifications_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *PipelineSpec_SdkV2) GetNotifications(ctx context.Context) ([]Notifications_SdkV2, bool) {
	if m.Notifications.IsNull() || m.Notifications.IsUnknown() {
		return nil, false
	}
	var v []Notifications_SdkV2
	d := m.Notifications.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetNotifications sets the value of the Notifications field in PipelineSpec_SdkV2.
func (m *PipelineSpec_SdkV2) SetNotifications(ctx context.Context, v []Notifications_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["notifications"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Notifications = types.ListValueMust(t, vs)
}

// GetRestartWindow returns the value of the RestartWindow field in PipelineSpec_SdkV2 as
// a RestartWindow_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *PipelineSpec_SdkV2) GetRestartWindow(ctx context.Context) (RestartWindow_SdkV2, bool) {
	var e RestartWindow_SdkV2
	if m.RestartWindow.IsNull() || m.RestartWindow.IsUnknown() {
		return e, false
	}
	var v []RestartWindow_SdkV2
	d := m.RestartWindow.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetRestartWindow sets the value of the RestartWindow field in PipelineSpec_SdkV2.
func (m *PipelineSpec_SdkV2) SetRestartWindow(ctx context.Context, v RestartWindow_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["restart_window"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.RestartWindow = types.ListValueMust(t, vs)
}

// GetTags returns the value of the Tags field in PipelineSpec_SdkV2 as
// a map of string to types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *PipelineSpec_SdkV2) GetTags(ctx context.Context) (map[string]types.String, bool) {
	if m.Tags.IsNull() || m.Tags.IsUnknown() {
		return nil, false
	}
	var v map[string]types.String
	d := m.Tags.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetTags sets the value of the Tags field in PipelineSpec_SdkV2.
func (m *PipelineSpec_SdkV2) SetTags(ctx context.Context, v map[string]types.String) {
	vs := make(map[string]attr.Value, len(v))
	for k, e := range v {
		vs[k] = e
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["tags"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Tags = types.MapValueMust(t, vs)
}

// GetTesting returns the value of the Testing field in PipelineSpec_SdkV2 as
// a PipelineTesting_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *PipelineSpec_SdkV2) GetTesting(ctx context.Context) (PipelineTesting_SdkV2, bool) {
	var e PipelineTesting_SdkV2
	if m.Testing.IsNull() || m.Testing.IsUnknown() {
		return e, false
	}
	var v []PipelineTesting_SdkV2
	d := m.Testing.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetTesting sets the value of the Testing field in PipelineSpec_SdkV2.
func (m *PipelineSpec_SdkV2) SetTesting(ctx context.Context, v PipelineTesting_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["testing"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Testing = types.ListValueMust(t, vs)
}

// GetTrigger returns the value of the Trigger field in PipelineSpec_SdkV2 as
// a PipelineTrigger_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *PipelineSpec_SdkV2) GetTrigger(ctx context.Context) (PipelineTrigger_SdkV2, bool) {
	var e PipelineTrigger_SdkV2
	if m.Trigger.IsNull() || m.Trigger.IsUnknown() {
		return e, false
	}
	var v []PipelineTrigger_SdkV2
	d := m.Trigger.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetTrigger sets the value of the Trigger field in PipelineSpec_SdkV2.
func (m *PipelineSpec_SdkV2) SetTrigger(ctx context.Context, v PipelineTrigger_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["trigger"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Trigger = types.ListValueMust(t, vs)
}

type PipelineStateInfo_SdkV2 struct {
	// The unique identifier of the cluster running the pipeline.
	ClusterId types.String `tfsdk:"cluster_id"`
	// The username of the pipeline creator.
	CreatorUserName types.String `tfsdk:"creator_user_name"`
	// The health of a pipeline.
	Health types.String `tfsdk:"health"`
	// Status of the latest updates for the pipeline. Ordered with the newest
	// update first.
	LatestUpdates types.List `tfsdk:"latest_updates"`
	// The user-friendly name of the pipeline.
	Name types.String `tfsdk:"name"`
	// The unique identifier of the pipeline.
	PipelineId types.String `tfsdk:"pipeline_id"`
	// The username that the pipeline runs as. This is a read only value derived
	// from the pipeline owner.
	RunAsUserName types.String `tfsdk:"run_as_user_name"`
	// The current state of the pipeline.
	State types.String `tfsdk:"state"`
}

func (to *PipelineStateInfo_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from PipelineStateInfo_SdkV2) {
	if !from.LatestUpdates.IsNull() && !from.LatestUpdates.IsUnknown() && to.LatestUpdates.IsNull() && len(from.LatestUpdates.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for LatestUpdates, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.LatestUpdates = from.LatestUpdates
	}
	if !from.LatestUpdates.IsNull() && !from.LatestUpdates.IsUnknown() {
		if toLatestUpdates, ok := to.GetLatestUpdates(ctx); ok {
			if fromLatestUpdates, ok := from.GetLatestUpdates(ctx); ok {
				// Recursively sync the fields of each LatestUpdates element by position.
				for i := range toLatestUpdates {
					if i < len(fromLatestUpdates) {
						toLatestUpdates[i].SyncFieldsDuringCreateOrUpdate(ctx, fromLatestUpdates[i])
					}
				}
				to.SetLatestUpdates(ctx, toLatestUpdates)
			}
		}
	}
}

func (to *PipelineStateInfo_SdkV2) SyncFieldsDuringRead(ctx context.Context, from PipelineStateInfo_SdkV2) {
	if !from.LatestUpdates.IsNull() && !from.LatestUpdates.IsUnknown() && to.LatestUpdates.IsNull() && len(from.LatestUpdates.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for LatestUpdates, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.LatestUpdates = from.LatestUpdates
	}
	if !from.LatestUpdates.IsNull() && !from.LatestUpdates.IsUnknown() {
		if toLatestUpdates, ok := to.GetLatestUpdates(ctx); ok {
			if fromLatestUpdates, ok := from.GetLatestUpdates(ctx); ok {
				for i := range toLatestUpdates {
					if i < len(fromLatestUpdates) {
						toLatestUpdates[i].SyncFieldsDuringRead(ctx, fromLatestUpdates[i])
					}
				}
				to.SetLatestUpdates(ctx, toLatestUpdates)
			}
		}
	}
}

func (m PipelineStateInfo_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["cluster_id"] = attrs["cluster_id"].SetOptional()
	attrs["creator_user_name"] = attrs["creator_user_name"].SetOptional()
	attrs["health"] = attrs["health"].SetOptional()
	attrs["latest_updates"] = attrs["latest_updates"].SetOptional()
	attrs["name"] = attrs["name"].SetOptional()
	attrs["pipeline_id"] = attrs["pipeline_id"].SetOptional()
	attrs["run_as_user_name"] = attrs["run_as_user_name"].SetOptional()
	attrs["state"] = attrs["state"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in PipelineStateInfo.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m PipelineStateInfo_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"latest_updates": reflect.TypeFor[UpdateStateInfo_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, PipelineStateInfo_SdkV2
// only implements ToObjectValue() and Type().
func (m PipelineStateInfo_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"cluster_id":        m.ClusterId,
			"creator_user_name": m.CreatorUserName,
			"health":            m.Health,
			"latest_updates":    m.LatestUpdates,
			"name":              m.Name,
			"pipeline_id":       m.PipelineId,
			"run_as_user_name":  m.RunAsUserName,
			"state":             m.State,
		})
}

// Type implements basetypes.ObjectValuable.
func (m PipelineStateInfo_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"cluster_id":        types.StringType,
			"creator_user_name": types.StringType,
			"health":            types.StringType,
			"latest_updates": basetypes.ListType{
				ElemType: UpdateStateInfo_SdkV2{}.Type(ctx),
			},
			"name":             types.StringType,
			"pipeline_id":      types.StringType,
			"run_as_user_name": types.StringType,
			"state":            types.StringType,
		},
	}
}

// GetLatestUpdates returns the value of the LatestUpdates field in PipelineStateInfo_SdkV2 as
// a slice of UpdateStateInfo_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *PipelineStateInfo_SdkV2) GetLatestUpdates(ctx context.Context) ([]UpdateStateInfo_SdkV2, bool) {
	if m.LatestUpdates.IsNull() || m.LatestUpdates.IsUnknown() {
		return nil, false
	}
	var v []UpdateStateInfo_SdkV2
	d := m.LatestUpdates.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetLatestUpdates sets the value of the LatestUpdates field in PipelineStateInfo_SdkV2.
func (m *PipelineStateInfo_SdkV2) SetLatestUpdates(ctx context.Context, v []UpdateStateInfo_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["latest_updates"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.LatestUpdates = types.ListValueMust(t, vs)
}

// The packages that a pipeline's tests need in addition to the pipeline's
// environment.
type PipelineTestEnvironment_SdkV2 struct {
	// A list of files that declare the packages the tests need, each an
	// absolute path that starts with `/Workspace/` or `/Volumes/`: a project
	// folder, a wheel, or a requirements file after `-r`, for example `-r
	// /Workspace/Users/someone@example.com/orders/requirements-test.txt`. A
	// project folder can take `--editable` and an extra, for example
	// `--editable /Workspace/Users/someone@example.com/orders[test]`. Package
	// names, such as `faker==33.0`, URLs, and other pip options are rejected.
	Dependencies types.List `tfsdk:"dependencies"`
}

func (to *PipelineTestEnvironment_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from PipelineTestEnvironment_SdkV2) {
	if !from.Dependencies.IsNull() && !from.Dependencies.IsUnknown() && to.Dependencies.IsNull() && len(from.Dependencies.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Dependencies, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Dependencies = from.Dependencies
	}
}

func (to *PipelineTestEnvironment_SdkV2) SyncFieldsDuringRead(ctx context.Context, from PipelineTestEnvironment_SdkV2) {
	if !from.Dependencies.IsNull() && !from.Dependencies.IsUnknown() && to.Dependencies.IsNull() && len(from.Dependencies.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Dependencies, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Dependencies = from.Dependencies
	}
}

func (m PipelineTestEnvironment_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["dependencies"] = attrs["dependencies"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in PipelineTestEnvironment.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m PipelineTestEnvironment_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"dependencies": reflect.TypeFor[types.String](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, PipelineTestEnvironment_SdkV2
// only implements ToObjectValue() and Type().
func (m PipelineTestEnvironment_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"dependencies": m.Dependencies,
		})
}

// Type implements basetypes.ObjectValuable.
func (m PipelineTestEnvironment_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"dependencies": basetypes.ListType{
				ElemType: types.StringType,
			},
		},
	}
}

// GetDependencies returns the value of the Dependencies field in PipelineTestEnvironment_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *PipelineTestEnvironment_SdkV2) GetDependencies(ctx context.Context) ([]types.String, bool) {
	if m.Dependencies.IsNull() || m.Dependencies.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.Dependencies.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetDependencies sets the value of the Dependencies field in PipelineTestEnvironment_SdkV2.
func (m *PipelineTestEnvironment_SdkV2) SetDependencies(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["dependencies"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Dependencies = types.ListValueMust(t, vs)
}

// Options for selecting the tests that a test-only update runs.
type PipelineTestOptions_SdkV2 struct {
	// A list of arguments to pass to pytest, for example `["-k", "backfill"]`.
	// Only `-k` and `-m` are accepted, each followed by its value. Other
	// arguments are rejected.
	PytestArgs types.List `tfsdk:"pytest_args"`
	// A list of test files or folders to run, as absolute workspace paths
	// inside the pipeline's test sources. A path outside the test sources is
	// rejected. To run one test, append `::` and the test name to a file path,
	// for example `/Workspace/orders/tests/test_orders.py::test_backfill`. When
	// empty, pytest collects tests from all declared test sources (still
	// filtered by `pytest_args` if set). The list supports at most 200 entries,
	// each up to 4096 characters.
	TestSelection types.List `tfsdk:"test_selection"`
}

func (to *PipelineTestOptions_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from PipelineTestOptions_SdkV2) {
	if !from.PytestArgs.IsNull() && !from.PytestArgs.IsUnknown() && to.PytestArgs.IsNull() && len(from.PytestArgs.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for PytestArgs, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.PytestArgs = from.PytestArgs
	}
	if !from.TestSelection.IsNull() && !from.TestSelection.IsUnknown() && to.TestSelection.IsNull() && len(from.TestSelection.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for TestSelection, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.TestSelection = from.TestSelection
	}
}

func (to *PipelineTestOptions_SdkV2) SyncFieldsDuringRead(ctx context.Context, from PipelineTestOptions_SdkV2) {
	if !from.PytestArgs.IsNull() && !from.PytestArgs.IsUnknown() && to.PytestArgs.IsNull() && len(from.PytestArgs.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for PytestArgs, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.PytestArgs = from.PytestArgs
	}
	if !from.TestSelection.IsNull() && !from.TestSelection.IsUnknown() && to.TestSelection.IsNull() && len(from.TestSelection.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for TestSelection, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.TestSelection = from.TestSelection
	}
}

func (m PipelineTestOptions_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["pytest_args"] = attrs["pytest_args"].SetOptional()
	attrs["test_selection"] = attrs["test_selection"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in PipelineTestOptions.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m PipelineTestOptions_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"pytest_args":    reflect.TypeFor[types.String](),
		"test_selection": reflect.TypeFor[types.String](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, PipelineTestOptions_SdkV2
// only implements ToObjectValue() and Type().
func (m PipelineTestOptions_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"pytest_args":    m.PytestArgs,
			"test_selection": m.TestSelection,
		})
}

// Type implements basetypes.ObjectValuable.
func (m PipelineTestOptions_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"pytest_args": basetypes.ListType{
				ElemType: types.StringType,
			},
			"test_selection": basetypes.ListType{
				ElemType: types.StringType,
			},
		},
	}
}

// GetPytestArgs returns the value of the PytestArgs field in PipelineTestOptions_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *PipelineTestOptions_SdkV2) GetPytestArgs(ctx context.Context) ([]types.String, bool) {
	if m.PytestArgs.IsNull() || m.PytestArgs.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.PytestArgs.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetPytestArgs sets the value of the PytestArgs field in PipelineTestOptions_SdkV2.
func (m *PipelineTestOptions_SdkV2) SetPytestArgs(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["pytest_args"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.PytestArgs = types.ListValueMust(t, vs)
}

// GetTestSelection returns the value of the TestSelection field in PipelineTestOptions_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *PipelineTestOptions_SdkV2) GetTestSelection(ctx context.Context) ([]types.String, bool) {
	if m.TestSelection.IsNull() || m.TestSelection.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.TestSelection.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetTestSelection sets the value of the TestSelection field in PipelineTestOptions_SdkV2.
func (m *PipelineTestOptions_SdkV2) SetTestSelection(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["test_selection"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.TestSelection = types.ListValueMust(t, vs)
}

// A workspace location that holds pipeline tests.
type PipelineTestSource_SdkV2 struct {
	// An absolute workspace path to a `.py` test file, or to a folder followed
	// by `/**`.
	Glob types.List `tfsdk:"glob"`
}

func (to *PipelineTestSource_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from PipelineTestSource_SdkV2) {
	if !from.Glob.IsNull() && !from.Glob.IsUnknown() {
		if toGlob, ok := to.GetGlob(ctx); ok {
			if fromGlob, ok := from.GetGlob(ctx); ok {
				// Recursively sync the fields of Glob
				toGlob.SyncFieldsDuringCreateOrUpdate(ctx, fromGlob)
				to.SetGlob(ctx, toGlob)
			}
		}
	}
}

func (to *PipelineTestSource_SdkV2) SyncFieldsDuringRead(ctx context.Context, from PipelineTestSource_SdkV2) {
	if !from.Glob.IsNull() && !from.Glob.IsUnknown() {
		if toGlob, ok := to.GetGlob(ctx); ok {
			if fromGlob, ok := from.GetGlob(ctx); ok {
				toGlob.SyncFieldsDuringRead(ctx, fromGlob)
				to.SetGlob(ctx, toGlob)
			}
		}
	}
}

func (m PipelineTestSource_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["glob"] = attrs["glob"].SetOptional()
	attrs["glob"] = attrs["glob"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in PipelineTestSource.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m PipelineTestSource_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"glob": reflect.TypeFor[PathPattern_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, PipelineTestSource_SdkV2
// only implements ToObjectValue() and Type().
func (m PipelineTestSource_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"glob": m.Glob,
		})
}

// Type implements basetypes.ObjectValuable.
func (m PipelineTestSource_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"glob": basetypes.ListType{
				ElemType: PathPattern_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetGlob returns the value of the Glob field in PipelineTestSource_SdkV2 as
// a PathPattern_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *PipelineTestSource_SdkV2) GetGlob(ctx context.Context) (PathPattern_SdkV2, bool) {
	var e PathPattern_SdkV2
	if m.Glob.IsNull() || m.Glob.IsUnknown() {
		return e, false
	}
	var v []PathPattern_SdkV2
	d := m.Glob.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetGlob sets the value of the Glob field in PipelineTestSource_SdkV2.
func (m *PipelineTestSource_SdkV2) SetGlob(ctx context.Context, v PathPattern_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["glob"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Glob = types.ListValueMust(t, vs)
}

// Test configuration for a pipeline.
type PipelineTesting_SdkV2 struct {
	// Packages that only the tests need. Test-only updates install them in
	// addition to the pipeline's `environment`. Other updates do not.
	Environment types.List `tfsdk:"environment"`
	// The workspace files and folders that hold the pipeline's tests. They must
	// not overlap the pipeline's `libraries`.
	Sources types.List `tfsdk:"sources"`
}

func (to *PipelineTesting_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from PipelineTesting_SdkV2) {
	if !from.Environment.IsNull() && !from.Environment.IsUnknown() {
		if toEnvironment, ok := to.GetEnvironment(ctx); ok {
			if fromEnvironment, ok := from.GetEnvironment(ctx); ok {
				// Recursively sync the fields of Environment
				toEnvironment.SyncFieldsDuringCreateOrUpdate(ctx, fromEnvironment)
				to.SetEnvironment(ctx, toEnvironment)
			}
		}
	}
	if !from.Sources.IsNull() && !from.Sources.IsUnknown() && to.Sources.IsNull() && len(from.Sources.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Sources, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Sources = from.Sources
	}
	if !from.Sources.IsNull() && !from.Sources.IsUnknown() {
		if toSources, ok := to.GetSources(ctx); ok {
			if fromSources, ok := from.GetSources(ctx); ok {
				// Recursively sync the fields of each Sources element by position.
				for i := range toSources {
					if i < len(fromSources) {
						toSources[i].SyncFieldsDuringCreateOrUpdate(ctx, fromSources[i])
					}
				}
				to.SetSources(ctx, toSources)
			}
		}
	}
}

func (to *PipelineTesting_SdkV2) SyncFieldsDuringRead(ctx context.Context, from PipelineTesting_SdkV2) {
	if !from.Environment.IsNull() && !from.Environment.IsUnknown() {
		if toEnvironment, ok := to.GetEnvironment(ctx); ok {
			if fromEnvironment, ok := from.GetEnvironment(ctx); ok {
				toEnvironment.SyncFieldsDuringRead(ctx, fromEnvironment)
				to.SetEnvironment(ctx, toEnvironment)
			}
		}
	}
	if !from.Sources.IsNull() && !from.Sources.IsUnknown() && to.Sources.IsNull() && len(from.Sources.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Sources, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Sources = from.Sources
	}
	if !from.Sources.IsNull() && !from.Sources.IsUnknown() {
		if toSources, ok := to.GetSources(ctx); ok {
			if fromSources, ok := from.GetSources(ctx); ok {
				for i := range toSources {
					if i < len(fromSources) {
						toSources[i].SyncFieldsDuringRead(ctx, fromSources[i])
					}
				}
				to.SetSources(ctx, toSources)
			}
		}
	}
}

func (m PipelineTesting_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["environment"] = attrs["environment"].SetOptional()
	attrs["environment"] = attrs["environment"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["sources"] = attrs["sources"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in PipelineTesting.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m PipelineTesting_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"environment": reflect.TypeFor[PipelineTestEnvironment_SdkV2](),
		"sources":     reflect.TypeFor[PipelineTestSource_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, PipelineTesting_SdkV2
// only implements ToObjectValue() and Type().
func (m PipelineTesting_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"environment": m.Environment,
			"sources":     m.Sources,
		})
}

// Type implements basetypes.ObjectValuable.
func (m PipelineTesting_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"environment": basetypes.ListType{
				ElemType: PipelineTestEnvironment_SdkV2{}.Type(ctx),
			},
			"sources": basetypes.ListType{
				ElemType: PipelineTestSource_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetEnvironment returns the value of the Environment field in PipelineTesting_SdkV2 as
// a PipelineTestEnvironment_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *PipelineTesting_SdkV2) GetEnvironment(ctx context.Context) (PipelineTestEnvironment_SdkV2, bool) {
	var e PipelineTestEnvironment_SdkV2
	if m.Environment.IsNull() || m.Environment.IsUnknown() {
		return e, false
	}
	var v []PipelineTestEnvironment_SdkV2
	d := m.Environment.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetEnvironment sets the value of the Environment field in PipelineTesting_SdkV2.
func (m *PipelineTesting_SdkV2) SetEnvironment(ctx context.Context, v PipelineTestEnvironment_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["environment"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Environment = types.ListValueMust(t, vs)
}

// GetSources returns the value of the Sources field in PipelineTesting_SdkV2 as
// a slice of PipelineTestSource_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *PipelineTesting_SdkV2) GetSources(ctx context.Context) ([]PipelineTestSource_SdkV2, bool) {
	if m.Sources.IsNull() || m.Sources.IsUnknown() {
		return nil, false
	}
	var v []PipelineTestSource_SdkV2
	d := m.Sources.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetSources sets the value of the Sources field in PipelineTesting_SdkV2.
func (m *PipelineTesting_SdkV2) SetSources(ctx context.Context, v []PipelineTestSource_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["sources"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Sources = types.ListValueMust(t, vs)
}

type PipelineTrigger_SdkV2 struct {
	Cron types.List `tfsdk:"cron"`

	Manual types.List `tfsdk:"manual"`
}

func (to *PipelineTrigger_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from PipelineTrigger_SdkV2) {
	if !from.Cron.IsNull() && !from.Cron.IsUnknown() {
		if toCron, ok := to.GetCron(ctx); ok {
			if fromCron, ok := from.GetCron(ctx); ok {
				// Recursively sync the fields of Cron
				toCron.SyncFieldsDuringCreateOrUpdate(ctx, fromCron)
				to.SetCron(ctx, toCron)
			}
		}
	}
	if !from.Manual.IsNull() && !from.Manual.IsUnknown() {
		if toManual, ok := to.GetManual(ctx); ok {
			if fromManual, ok := from.GetManual(ctx); ok {
				// Recursively sync the fields of Manual
				toManual.SyncFieldsDuringCreateOrUpdate(ctx, fromManual)
				to.SetManual(ctx, toManual)
			}
		}
	}
}

func (to *PipelineTrigger_SdkV2) SyncFieldsDuringRead(ctx context.Context, from PipelineTrigger_SdkV2) {
	if !from.Cron.IsNull() && !from.Cron.IsUnknown() {
		if toCron, ok := to.GetCron(ctx); ok {
			if fromCron, ok := from.GetCron(ctx); ok {
				toCron.SyncFieldsDuringRead(ctx, fromCron)
				to.SetCron(ctx, toCron)
			}
		}
	}
	if !from.Manual.IsNull() && !from.Manual.IsUnknown() {
		if toManual, ok := to.GetManual(ctx); ok {
			if fromManual, ok := from.GetManual(ctx); ok {
				toManual.SyncFieldsDuringRead(ctx, fromManual)
				to.SetManual(ctx, toManual)
			}
		}
	}
}

func (m PipelineTrigger_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["cron"] = attrs["cron"].SetOptional()
	attrs["cron"] = attrs["cron"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["manual"] = attrs["manual"].SetOptional()
	attrs["manual"] = attrs["manual"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in PipelineTrigger.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m PipelineTrigger_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"cron":   reflect.TypeFor[CronTrigger_SdkV2](),
		"manual": reflect.TypeFor[ManualTrigger_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, PipelineTrigger_SdkV2
// only implements ToObjectValue() and Type().
func (m PipelineTrigger_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"cron":   m.Cron,
			"manual": m.Manual,
		})
}

// Type implements basetypes.ObjectValuable.
func (m PipelineTrigger_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"cron": basetypes.ListType{
				ElemType: CronTrigger_SdkV2{}.Type(ctx),
			},
			"manual": basetypes.ListType{
				ElemType: ManualTrigger_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetCron returns the value of the Cron field in PipelineTrigger_SdkV2 as
// a CronTrigger_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *PipelineTrigger_SdkV2) GetCron(ctx context.Context) (CronTrigger_SdkV2, bool) {
	var e CronTrigger_SdkV2
	if m.Cron.IsNull() || m.Cron.IsUnknown() {
		return e, false
	}
	var v []CronTrigger_SdkV2
	d := m.Cron.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetCron sets the value of the Cron field in PipelineTrigger_SdkV2.
func (m *PipelineTrigger_SdkV2) SetCron(ctx context.Context, v CronTrigger_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["cron"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Cron = types.ListValueMust(t, vs)
}

// GetManual returns the value of the Manual field in PipelineTrigger_SdkV2 as
// a ManualTrigger_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *PipelineTrigger_SdkV2) GetManual(ctx context.Context) (ManualTrigger_SdkV2, bool) {
	var e ManualTrigger_SdkV2
	if m.Manual.IsNull() || m.Manual.IsUnknown() {
		return e, false
	}
	var v []ManualTrigger_SdkV2
	d := m.Manual.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetManual sets the value of the Manual field in PipelineTrigger_SdkV2.
func (m *PipelineTrigger_SdkV2) SetManual(ctx context.Context, v ManualTrigger_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["manual"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Manual = types.ListValueMust(t, vs)
}

// The environment entity used to preserve serverless environment side panel,
// jobs' environment for non-notebook task, and SDP's environment for classic
// and serverless pipelines. In this minimal environment spec, only pip
// dependencies are supported.
type PipelinesEnvironment_SdkV2 struct {
	// List of pip dependencies, as supported by the version of pip in this
	// environment. Each dependency is a pip requirement file line
	// https://pip.pypa.io/en/stable/reference/requirements-file-format/ Allowed
	// dependency could be <requirement specifier>, <archive url/path>, <local
	// project path>(WSFS or Volumes in Databricks), <vcs project url>
	Dependencies types.List `tfsdk:"dependencies"`
	// The environment version of the serverless Python environment used to
	// execute customer Python code. Each environment version includes a
	// specific Python version and a curated set of pre-installed libraries with
	// defined versions, providing a stable and reproducible execution
	// environment.
	//
	// Databricks supports a three-year lifecycle for each environment version.
	// For available versions and their included packages, see
	// https://docs.databricks.com/aws/en/release-notes/serverless/environment-version/
	//
	// The value should be a string representing the environment version number,
	// for example: `"4"`.
	EnvironmentVersion types.String `tfsdk:"environment_version"`
}

func (to *PipelinesEnvironment_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from PipelinesEnvironment_SdkV2) {
	if !from.Dependencies.IsNull() && !from.Dependencies.IsUnknown() && to.Dependencies.IsNull() && len(from.Dependencies.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Dependencies, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Dependencies = from.Dependencies
	}
}

func (to *PipelinesEnvironment_SdkV2) SyncFieldsDuringRead(ctx context.Context, from PipelinesEnvironment_SdkV2) {
	if !from.Dependencies.IsNull() && !from.Dependencies.IsUnknown() && to.Dependencies.IsNull() && len(from.Dependencies.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Dependencies, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Dependencies = from.Dependencies
	}
}

func (m PipelinesEnvironment_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["dependencies"] = attrs["dependencies"].SetOptional()
	attrs["environment_version"] = attrs["environment_version"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in PipelinesEnvironment.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m PipelinesEnvironment_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"dependencies": reflect.TypeFor[types.String](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, PipelinesEnvironment_SdkV2
// only implements ToObjectValue() and Type().
func (m PipelinesEnvironment_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"dependencies":        m.Dependencies,
			"environment_version": m.EnvironmentVersion,
		})
}

// Type implements basetypes.ObjectValuable.
func (m PipelinesEnvironment_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"dependencies": basetypes.ListType{
				ElemType: types.StringType,
			},
			"environment_version": types.StringType,
		},
	}
}

// GetDependencies returns the value of the Dependencies field in PipelinesEnvironment_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *PipelinesEnvironment_SdkV2) GetDependencies(ctx context.Context) ([]types.String, bool) {
	if m.Dependencies.IsNull() || m.Dependencies.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.Dependencies.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetDependencies sets the value of the Dependencies field in PipelinesEnvironment_SdkV2.
func (m *PipelinesEnvironment_SdkV2) SetDependencies(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["dependencies"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Dependencies = types.ListValueMust(t, vs)
}

// PG-specific catalog-level configuration parameters
type PostgresCatalogConfig_SdkV2 struct {
	// Optional. The Postgres slot configuration to use for logical replication
	SlotConfig types.List `tfsdk:"slot_config"`
}

func (to *PostgresCatalogConfig_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from PostgresCatalogConfig_SdkV2) {
	if !from.SlotConfig.IsNull() && !from.SlotConfig.IsUnknown() {
		if toSlotConfig, ok := to.GetSlotConfig(ctx); ok {
			if fromSlotConfig, ok := from.GetSlotConfig(ctx); ok {
				// Recursively sync the fields of SlotConfig
				toSlotConfig.SyncFieldsDuringCreateOrUpdate(ctx, fromSlotConfig)
				to.SetSlotConfig(ctx, toSlotConfig)
			}
		}
	}
}

func (to *PostgresCatalogConfig_SdkV2) SyncFieldsDuringRead(ctx context.Context, from PostgresCatalogConfig_SdkV2) {
	if !from.SlotConfig.IsNull() && !from.SlotConfig.IsUnknown() {
		if toSlotConfig, ok := to.GetSlotConfig(ctx); ok {
			if fromSlotConfig, ok := from.GetSlotConfig(ctx); ok {
				toSlotConfig.SyncFieldsDuringRead(ctx, fromSlotConfig)
				to.SetSlotConfig(ctx, toSlotConfig)
			}
		}
	}
}

func (m PostgresCatalogConfig_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["slot_config"] = attrs["slot_config"].SetOptional()
	attrs["slot_config"] = attrs["slot_config"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in PostgresCatalogConfig.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m PostgresCatalogConfig_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"slot_config": reflect.TypeFor[PostgresSlotConfig_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, PostgresCatalogConfig_SdkV2
// only implements ToObjectValue() and Type().
func (m PostgresCatalogConfig_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"slot_config": m.SlotConfig,
		})
}

// Type implements basetypes.ObjectValuable.
func (m PostgresCatalogConfig_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"slot_config": basetypes.ListType{
				ElemType: PostgresSlotConfig_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetSlotConfig returns the value of the SlotConfig field in PostgresCatalogConfig_SdkV2 as
// a PostgresSlotConfig_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *PostgresCatalogConfig_SdkV2) GetSlotConfig(ctx context.Context) (PostgresSlotConfig_SdkV2, bool) {
	var e PostgresSlotConfig_SdkV2
	if m.SlotConfig.IsNull() || m.SlotConfig.IsUnknown() {
		return e, false
	}
	var v []PostgresSlotConfig_SdkV2
	d := m.SlotConfig.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetSlotConfig sets the value of the SlotConfig field in PostgresCatalogConfig_SdkV2.
func (m *PostgresCatalogConfig_SdkV2) SetSlotConfig(ctx context.Context, v PostgresSlotConfig_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["slot_config"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.SlotConfig = types.ListValueMust(t, vs)
}

// PostgresSlotConfig contains the configuration for a Postgres logical
// replication slot
type PostgresSlotConfig_SdkV2 struct {
	// The name of the publication to use for the Postgres source
	PublicationName types.String `tfsdk:"publication_name"`
	// The name of the logical replication slot to use for the Postgres source
	SlotName types.String `tfsdk:"slot_name"`
}

func (to *PostgresSlotConfig_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from PostgresSlotConfig_SdkV2) {
}

func (to *PostgresSlotConfig_SdkV2) SyncFieldsDuringRead(ctx context.Context, from PostgresSlotConfig_SdkV2) {
}

func (m PostgresSlotConfig_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["publication_name"] = attrs["publication_name"].SetOptional()
	attrs["slot_name"] = attrs["slot_name"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in PostgresSlotConfig.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m PostgresSlotConfig_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, PostgresSlotConfig_SdkV2
// only implements ToObjectValue() and Type().
func (m PostgresSlotConfig_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"publication_name": m.PublicationName,
			"slot_name":        m.SlotName,
		})
}

// Type implements basetypes.ObjectValuable.
func (m PostgresSlotConfig_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"publication_name": types.StringType,
			"slot_name":        types.StringType,
		},
	}
}

type ProtobufTransformerOptions_SdkV2 struct {
	// Required: path to the .desc file (dbfs:/... or /Volumes/...).
	DescFilePath types.String `tfsdk:"desc_file_path"`
	// Required: fully-qualified message type name.
	MessageName types.String `tfsdk:"message_name"`
	// (Optional) Parse mode for Protobuf data. Valid values: FAILFAST,
	// PERMISSIVE. Defaults to PERMISSIVE.
	ParseMode types.String `tfsdk:"parse_mode"`
	// (Optional) Maximum expansion depth for recursive protobuf fields. Spark
	// SQL does not natively support recursive types, so recursive fields are
	// expanded up to this depth and truncated beyond it. Valid values: -1
	// (disallow recursive fields), 0 (drop), 1-10.
	RecursiveFieldsMaxDepth types.Int64 `tfsdk:"recursive_fields_max_depth"`
	// (Optional) Schema registry to resolve the Protobuf schema at runtime
	// instead of providing it via desc_file_path.
	SchemaRegistry types.List `tfsdk:"schema_registry"`
}

func (to *ProtobufTransformerOptions_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ProtobufTransformerOptions_SdkV2) {
	if !from.SchemaRegistry.IsNull() && !from.SchemaRegistry.IsUnknown() {
		if toSchemaRegistry, ok := to.GetSchemaRegistry(ctx); ok {
			if fromSchemaRegistry, ok := from.GetSchemaRegistry(ctx); ok {
				// Recursively sync the fields of SchemaRegistry
				toSchemaRegistry.SyncFieldsDuringCreateOrUpdate(ctx, fromSchemaRegistry)
				to.SetSchemaRegistry(ctx, toSchemaRegistry)
			}
		}
	}
}

func (to *ProtobufTransformerOptions_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ProtobufTransformerOptions_SdkV2) {
	if !from.SchemaRegistry.IsNull() && !from.SchemaRegistry.IsUnknown() {
		if toSchemaRegistry, ok := to.GetSchemaRegistry(ctx); ok {
			if fromSchemaRegistry, ok := from.GetSchemaRegistry(ctx); ok {
				toSchemaRegistry.SyncFieldsDuringRead(ctx, fromSchemaRegistry)
				to.SetSchemaRegistry(ctx, toSchemaRegistry)
			}
		}
	}
}

func (m ProtobufTransformerOptions_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["desc_file_path"] = attrs["desc_file_path"].SetOptional()
	attrs["message_name"] = attrs["message_name"].SetOptional()
	attrs["parse_mode"] = attrs["parse_mode"].SetOptional()
	attrs["recursive_fields_max_depth"] = attrs["recursive_fields_max_depth"].SetOptional()
	attrs["schema_registry"] = attrs["schema_registry"].SetOptional()
	attrs["schema_registry"] = attrs["schema_registry"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ProtobufTransformerOptions.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ProtobufTransformerOptions_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"schema_registry": reflect.TypeFor[SchemaRegistryConfig_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ProtobufTransformerOptions_SdkV2
// only implements ToObjectValue() and Type().
func (m ProtobufTransformerOptions_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"desc_file_path":             m.DescFilePath,
			"message_name":               m.MessageName,
			"parse_mode":                 m.ParseMode,
			"recursive_fields_max_depth": m.RecursiveFieldsMaxDepth,
			"schema_registry":            m.SchemaRegistry,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ProtobufTransformerOptions_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"desc_file_path":             types.StringType,
			"message_name":               types.StringType,
			"parse_mode":                 types.StringType,
			"recursive_fields_max_depth": types.Int64Type,
			"schema_registry": basetypes.ListType{
				ElemType: SchemaRegistryConfig_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetSchemaRegistry returns the value of the SchemaRegistry field in ProtobufTransformerOptions_SdkV2 as
// a SchemaRegistryConfig_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *ProtobufTransformerOptions_SdkV2) GetSchemaRegistry(ctx context.Context) (SchemaRegistryConfig_SdkV2, bool) {
	var e SchemaRegistryConfig_SdkV2
	if m.SchemaRegistry.IsNull() || m.SchemaRegistry.IsUnknown() {
		return e, false
	}
	var v []SchemaRegistryConfig_SdkV2
	d := m.SchemaRegistry.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetSchemaRegistry sets the value of the SchemaRegistry field in ProtobufTransformerOptions_SdkV2.
func (m *ProtobufTransformerOptions_SdkV2) SetSchemaRegistry(ctx context.Context, v SchemaRegistryConfig_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["schema_registry"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.SchemaRegistry = types.ListValueMust(t, vs)
}

// RabbitMQ specific options for ingestion. Performance tuning options
// (consumers_per_task, max_messages_per_fetch, etc.) are intentionally not
// exposed in the public API. The managed connector uses sensible defaults
// internally. These can be added later if user demand arises.
type RabbitmqOptions_SdkV2 struct {
	// (Required) RabbitMQ queue name to consume from.
	Queue types.String `tfsdk:"queue"`
}

func (to *RabbitmqOptions_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from RabbitmqOptions_SdkV2) {
}

func (to *RabbitmqOptions_SdkV2) SyncFieldsDuringRead(ctx context.Context, from RabbitmqOptions_SdkV2) {
}

func (m RabbitmqOptions_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["queue"] = attrs["queue"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in RabbitmqOptions.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m RabbitmqOptions_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, RabbitmqOptions_SdkV2
// only implements ToObjectValue() and Type().
func (m RabbitmqOptions_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"queue": m.Queue,
		})
}

// Type implements basetypes.ObjectValuable.
func (m RabbitmqOptions_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"queue": types.StringType,
		},
	}
}

// Reddit Ads specific options for ingestion
type RedditAdsOptions_SdkV2 struct {
	// (Optional) Custom report definition. When set, the table is treated as a
	// user-defined Reddit Ads custom report. When unset, the table must match
	// one of the connector's prebuilt sources.
	CustomReportOptions types.List `tfsdk:"custom_report_options"`
	// (Optional) Number of days to look back for report tables during
	// incremental sync to capture late-arriving conversions and attribution
	// data. If not specified, defaults to 30 days.
	LookbackWindowDays types.Int64 `tfsdk:"lookback_window_days"`
	// (Optional) Start date for the initial sync of report tables in YYYY-MM-DD
	// format. This determines the earliest date from which to sync historical
	// data. If not specified, defaults to 2 years ago.
	SyncStartDate types.String `tfsdk:"sync_start_date"`
}

func (to *RedditAdsOptions_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from RedditAdsOptions_SdkV2) {
	if !from.CustomReportOptions.IsNull() && !from.CustomReportOptions.IsUnknown() {
		if toCustomReportOptions, ok := to.GetCustomReportOptions(ctx); ok {
			if fromCustomReportOptions, ok := from.GetCustomReportOptions(ctx); ok {
				// Recursively sync the fields of CustomReportOptions
				toCustomReportOptions.SyncFieldsDuringCreateOrUpdate(ctx, fromCustomReportOptions)
				to.SetCustomReportOptions(ctx, toCustomReportOptions)
			}
		}
	}
}

func (to *RedditAdsOptions_SdkV2) SyncFieldsDuringRead(ctx context.Context, from RedditAdsOptions_SdkV2) {
	if !from.CustomReportOptions.IsNull() && !from.CustomReportOptions.IsUnknown() {
		if toCustomReportOptions, ok := to.GetCustomReportOptions(ctx); ok {
			if fromCustomReportOptions, ok := from.GetCustomReportOptions(ctx); ok {
				toCustomReportOptions.SyncFieldsDuringRead(ctx, fromCustomReportOptions)
				to.SetCustomReportOptions(ctx, toCustomReportOptions)
			}
		}
	}
}

func (m RedditAdsOptions_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["custom_report_options"] = attrs["custom_report_options"].SetOptional()
	attrs["custom_report_options"] = attrs["custom_report_options"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["lookback_window_days"] = attrs["lookback_window_days"].SetOptional()
	attrs["sync_start_date"] = attrs["sync_start_date"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in RedditAdsOptions.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m RedditAdsOptions_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"custom_report_options": reflect.TypeFor[RedditAdsOptionsRedditAdsCustomReportOptions_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, RedditAdsOptions_SdkV2
// only implements ToObjectValue() and Type().
func (m RedditAdsOptions_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"custom_report_options": m.CustomReportOptions,
			"lookback_window_days":  m.LookbackWindowDays,
			"sync_start_date":       m.SyncStartDate,
		})
}

// Type implements basetypes.ObjectValuable.
func (m RedditAdsOptions_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"custom_report_options": basetypes.ListType{
				ElemType: RedditAdsOptionsRedditAdsCustomReportOptions_SdkV2{}.Type(ctx),
			},
			"lookback_window_days": types.Int64Type,
			"sync_start_date":      types.StringType,
		},
	}
}

// GetCustomReportOptions returns the value of the CustomReportOptions field in RedditAdsOptions_SdkV2 as
// a RedditAdsOptionsRedditAdsCustomReportOptions_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *RedditAdsOptions_SdkV2) GetCustomReportOptions(ctx context.Context) (RedditAdsOptionsRedditAdsCustomReportOptions_SdkV2, bool) {
	var e RedditAdsOptionsRedditAdsCustomReportOptions_SdkV2
	if m.CustomReportOptions.IsNull() || m.CustomReportOptions.IsUnknown() {
		return e, false
	}
	var v []RedditAdsOptionsRedditAdsCustomReportOptions_SdkV2
	d := m.CustomReportOptions.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetCustomReportOptions sets the value of the CustomReportOptions field in RedditAdsOptions_SdkV2.
func (m *RedditAdsOptions_SdkV2) SetCustomReportOptions(ctx context.Context, v RedditAdsOptionsRedditAdsCustomReportOptions_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["custom_report_options"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.CustomReportOptions = types.ListValueMust(t, vs)
}

// User-defined custom report for the Reddit Ads connector. Applies only to the
// custom_report table — prebuilt tables ignore this.
type RedditAdsOptionsRedditAdsCustomReportOptions_SdkV2 struct {
	// (Optional) Breakdown dimensions to group report data by. Examples:
	// CAMPAIGN_ID, DATE, COUNTRY, REGION, AD_ID. Must include at least one time
	// dimension (DATE or HOUR).
	Breakdowns types.List `tfsdk:"breakdowns"`
	// (Optional) Fields to include in the report (maps to the Reddit Ads API
	// `fields` parameter). Examples: IMPRESSIONS, CLICKS, SPEND, CPC, CTR.
	Fields types.List `tfsdk:"fields"`
}

func (to *RedditAdsOptionsRedditAdsCustomReportOptions_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from RedditAdsOptionsRedditAdsCustomReportOptions_SdkV2) {
	if !from.Breakdowns.IsNull() && !from.Breakdowns.IsUnknown() && to.Breakdowns.IsNull() && len(from.Breakdowns.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Breakdowns, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Breakdowns = from.Breakdowns
	}
	if !from.Fields.IsNull() && !from.Fields.IsUnknown() && to.Fields.IsNull() && len(from.Fields.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Fields, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Fields = from.Fields
	}
}

func (to *RedditAdsOptionsRedditAdsCustomReportOptions_SdkV2) SyncFieldsDuringRead(ctx context.Context, from RedditAdsOptionsRedditAdsCustomReportOptions_SdkV2) {
	if !from.Breakdowns.IsNull() && !from.Breakdowns.IsUnknown() && to.Breakdowns.IsNull() && len(from.Breakdowns.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Breakdowns, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Breakdowns = from.Breakdowns
	}
	if !from.Fields.IsNull() && !from.Fields.IsUnknown() && to.Fields.IsNull() && len(from.Fields.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Fields, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Fields = from.Fields
	}
}

func (m RedditAdsOptionsRedditAdsCustomReportOptions_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["breakdowns"] = attrs["breakdowns"].SetOptional()
	attrs["fields"] = attrs["fields"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in RedditAdsOptionsRedditAdsCustomReportOptions.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m RedditAdsOptionsRedditAdsCustomReportOptions_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"breakdowns": reflect.TypeFor[types.String](),
		"fields":     reflect.TypeFor[types.String](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, RedditAdsOptionsRedditAdsCustomReportOptions_SdkV2
// only implements ToObjectValue() and Type().
func (m RedditAdsOptionsRedditAdsCustomReportOptions_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"breakdowns": m.Breakdowns,
			"fields":     m.Fields,
		})
}

// Type implements basetypes.ObjectValuable.
func (m RedditAdsOptionsRedditAdsCustomReportOptions_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"breakdowns": basetypes.ListType{
				ElemType: types.StringType,
			},
			"fields": basetypes.ListType{
				ElemType: types.StringType,
			},
		},
	}
}

// GetBreakdowns returns the value of the Breakdowns field in RedditAdsOptionsRedditAdsCustomReportOptions_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *RedditAdsOptionsRedditAdsCustomReportOptions_SdkV2) GetBreakdowns(ctx context.Context) ([]types.String, bool) {
	if m.Breakdowns.IsNull() || m.Breakdowns.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.Breakdowns.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetBreakdowns sets the value of the Breakdowns field in RedditAdsOptionsRedditAdsCustomReportOptions_SdkV2.
func (m *RedditAdsOptionsRedditAdsCustomReportOptions_SdkV2) SetBreakdowns(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["breakdowns"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Breakdowns = types.ListValueMust(t, vs)
}

// GetFields returns the value of the Fields field in RedditAdsOptionsRedditAdsCustomReportOptions_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *RedditAdsOptionsRedditAdsCustomReportOptions_SdkV2) GetFields(ctx context.Context) ([]types.String, bool) {
	if m.Fields.IsNull() || m.Fields.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.Fields.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetFields sets the value of the Fields field in RedditAdsOptionsRedditAdsCustomReportOptions_SdkV2.
func (m *RedditAdsOptionsRedditAdsCustomReportOptions_SdkV2) SetFields(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["fields"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Fields = types.ListValueMust(t, vs)
}

// A repair request where every destination table in tables_to_repair is
// repaired using the same action defined by action and params.
type RepairRequest_SdkV2 struct {
	// Action to be executed for repairing a broken destination table.
	Action types.String `tfsdk:"action"`
	// Params for the REPOSITION_CURSOR or
	// RECONCILE_COMPLETE_SNAPSHOT_AND_REPOSITION_CURSOR action.
	RepositionCursorParams types.List `tfsdk:"reposition_cursor_params"`
	// List of destination tables for repair, must be non-empty. Use the "*"
	// wildcard to repair all tables. Use the same format as refresh_selection.
	TablesToRepair types.List `tfsdk:"tables_to_repair"`
}

func (to *RepairRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from RepairRequest_SdkV2) {
	if !from.RepositionCursorParams.IsNull() && !from.RepositionCursorParams.IsUnknown() {
		if toRepositionCursorParams, ok := to.GetRepositionCursorParams(ctx); ok {
			if fromRepositionCursorParams, ok := from.GetRepositionCursorParams(ctx); ok {
				// Recursively sync the fields of RepositionCursorParams
				toRepositionCursorParams.SyncFieldsDuringCreateOrUpdate(ctx, fromRepositionCursorParams)
				to.SetRepositionCursorParams(ctx, toRepositionCursorParams)
			}
		}
	}
	if !from.TablesToRepair.IsNull() && !from.TablesToRepair.IsUnknown() && to.TablesToRepair.IsNull() && len(from.TablesToRepair.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for TablesToRepair, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.TablesToRepair = from.TablesToRepair
	}
}

func (to *RepairRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from RepairRequest_SdkV2) {
	if !from.RepositionCursorParams.IsNull() && !from.RepositionCursorParams.IsUnknown() {
		if toRepositionCursorParams, ok := to.GetRepositionCursorParams(ctx); ok {
			if fromRepositionCursorParams, ok := from.GetRepositionCursorParams(ctx); ok {
				toRepositionCursorParams.SyncFieldsDuringRead(ctx, fromRepositionCursorParams)
				to.SetRepositionCursorParams(ctx, toRepositionCursorParams)
			}
		}
	}
	if !from.TablesToRepair.IsNull() && !from.TablesToRepair.IsUnknown() && to.TablesToRepair.IsNull() && len(from.TablesToRepair.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for TablesToRepair, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.TablesToRepair = from.TablesToRepair
	}
}

func (m RepairRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["action"] = attrs["action"].SetRequired()
	attrs["reposition_cursor_params"] = attrs["reposition_cursor_params"].SetOptional()
	attrs["reposition_cursor_params"] = attrs["reposition_cursor_params"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["tables_to_repair"] = attrs["tables_to_repair"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in RepairRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m RepairRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"reposition_cursor_params": reflect.TypeFor[RepositionCursorParams_SdkV2](),
		"tables_to_repair":         reflect.TypeFor[types.String](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, RepairRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m RepairRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"action":                   m.Action,
			"reposition_cursor_params": m.RepositionCursorParams,
			"tables_to_repair":         m.TablesToRepair,
		})
}

// Type implements basetypes.ObjectValuable.
func (m RepairRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"action": types.StringType,
			"reposition_cursor_params": basetypes.ListType{
				ElemType: RepositionCursorParams_SdkV2{}.Type(ctx),
			},
			"tables_to_repair": basetypes.ListType{
				ElemType: types.StringType,
			},
		},
	}
}

// GetRepositionCursorParams returns the value of the RepositionCursorParams field in RepairRequest_SdkV2 as
// a RepositionCursorParams_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *RepairRequest_SdkV2) GetRepositionCursorParams(ctx context.Context) (RepositionCursorParams_SdkV2, bool) {
	var e RepositionCursorParams_SdkV2
	if m.RepositionCursorParams.IsNull() || m.RepositionCursorParams.IsUnknown() {
		return e, false
	}
	var v []RepositionCursorParams_SdkV2
	d := m.RepositionCursorParams.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetRepositionCursorParams sets the value of the RepositionCursorParams field in RepairRequest_SdkV2.
func (m *RepairRequest_SdkV2) SetRepositionCursorParams(ctx context.Context, v RepositionCursorParams_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["reposition_cursor_params"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.RepositionCursorParams = types.ListValueMust(t, vs)
}

// GetTablesToRepair returns the value of the TablesToRepair field in RepairRequest_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *RepairRequest_SdkV2) GetTablesToRepair(ctx context.Context) ([]types.String, bool) {
	if m.TablesToRepair.IsNull() || m.TablesToRepair.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.TablesToRepair.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetTablesToRepair sets the value of the TablesToRepair field in RepairRequest_SdkV2.
func (m *RepairRequest_SdkV2) SetTablesToRepair(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["tables_to_repair"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.TablesToRepair = types.ListValueMust(t, vs)
}

// Specifies a replace_where predicate override for a replace where flow.
type ReplaceWhereOverride_SdkV2 struct {
	// Name of the flow to apply this override to.
	FlowName types.String `tfsdk:"flow_name"`
	// SQL predicate string to use as replace_where condition. Example: `date =
	// '2024-10-10' AND city = 'xyz'`
	PredicateOverride types.String `tfsdk:"predicate_override"`
}

func (to *ReplaceWhereOverride_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ReplaceWhereOverride_SdkV2) {
}

func (to *ReplaceWhereOverride_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ReplaceWhereOverride_SdkV2) {
}

func (m ReplaceWhereOverride_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["flow_name"] = attrs["flow_name"].SetOptional()
	attrs["predicate_override"] = attrs["predicate_override"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ReplaceWhereOverride.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ReplaceWhereOverride_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ReplaceWhereOverride_SdkV2
// only implements ToObjectValue() and Type().
func (m ReplaceWhereOverride_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"flow_name":          m.FlowName,
			"predicate_override": m.PredicateOverride,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ReplaceWhereOverride_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"flow_name":          types.StringType,
			"predicate_override": types.StringType,
		},
	}
}

type ReportSpec_SdkV2 struct {
	// Required. Destination catalog to store table.
	DestinationCatalog types.String `tfsdk:"destination_catalog"`
	// Required. Destination schema to store table.
	DestinationSchema types.String `tfsdk:"destination_schema"`
	// Required. Destination table name. The pipeline fails if a table with that
	// name already exists.
	DestinationTable types.String `tfsdk:"destination_table"`
	// Required. Report URL in the source system.
	SourceUrl types.String `tfsdk:"source_url"`
	// Configuration settings to control the ingestion of tables. These settings
	// override the table_configuration defined in the
	// IngestionPipelineDefinition object.
	TableConfiguration types.List `tfsdk:"table_configuration"`
}

func (to *ReportSpec_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ReportSpec_SdkV2) {
	if !from.TableConfiguration.IsNull() && !from.TableConfiguration.IsUnknown() {
		if toTableConfiguration, ok := to.GetTableConfiguration(ctx); ok {
			if fromTableConfiguration, ok := from.GetTableConfiguration(ctx); ok {
				// Recursively sync the fields of TableConfiguration
				toTableConfiguration.SyncFieldsDuringCreateOrUpdate(ctx, fromTableConfiguration)
				to.SetTableConfiguration(ctx, toTableConfiguration)
			}
		}
	}
}

func (to *ReportSpec_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ReportSpec_SdkV2) {
	if !from.TableConfiguration.IsNull() && !from.TableConfiguration.IsUnknown() {
		if toTableConfiguration, ok := to.GetTableConfiguration(ctx); ok {
			if fromTableConfiguration, ok := from.GetTableConfiguration(ctx); ok {
				toTableConfiguration.SyncFieldsDuringRead(ctx, fromTableConfiguration)
				to.SetTableConfiguration(ctx, toTableConfiguration)
			}
		}
	}
}

func (m ReportSpec_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["destination_catalog"] = attrs["destination_catalog"].SetRequired()
	attrs["destination_schema"] = attrs["destination_schema"].SetRequired()
	attrs["destination_table"] = attrs["destination_table"].SetOptional()
	attrs["source_url"] = attrs["source_url"].SetRequired()
	attrs["table_configuration"] = attrs["table_configuration"].SetOptional()
	attrs["table_configuration"] = attrs["table_configuration"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ReportSpec.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ReportSpec_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"table_configuration": reflect.TypeFor[TableSpecificConfig_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ReportSpec_SdkV2
// only implements ToObjectValue() and Type().
func (m ReportSpec_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"destination_catalog": m.DestinationCatalog,
			"destination_schema":  m.DestinationSchema,
			"destination_table":   m.DestinationTable,
			"source_url":          m.SourceUrl,
			"table_configuration": m.TableConfiguration,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ReportSpec_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"destination_catalog": types.StringType,
			"destination_schema":  types.StringType,
			"destination_table":   types.StringType,
			"source_url":          types.StringType,
			"table_configuration": basetypes.ListType{
				ElemType: TableSpecificConfig_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetTableConfiguration returns the value of the TableConfiguration field in ReportSpec_SdkV2 as
// a TableSpecificConfig_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *ReportSpec_SdkV2) GetTableConfiguration(ctx context.Context) (TableSpecificConfig_SdkV2, bool) {
	var e TableSpecificConfig_SdkV2
	if m.TableConfiguration.IsNull() || m.TableConfiguration.IsUnknown() {
		return e, false
	}
	var v []TableSpecificConfig_SdkV2
	d := m.TableConfiguration.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetTableConfiguration sets the value of the TableConfiguration field in ReportSpec_SdkV2.
func (m *ReportSpec_SdkV2) SetTableConfiguration(ctx context.Context, v TableSpecificConfig_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["table_configuration"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.TableConfiguration = types.ListValueMust(t, vs)
}

// Params required for the REPOSITION_CURSOR and
// RECONCILE_COMPLETE_SNAPSHOT_AND_REPOSITION_CURSOR action.
type RepositionCursorParams_SdkV2 struct {
	// Strategy for choosing new CDC cursor after reposition.
	Strategy types.String `tfsdk:"strategy"`
}

func (to *RepositionCursorParams_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from RepositionCursorParams_SdkV2) {
}

func (to *RepositionCursorParams_SdkV2) SyncFieldsDuringRead(ctx context.Context, from RepositionCursorParams_SdkV2) {
}

func (m RepositionCursorParams_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["strategy"] = attrs["strategy"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in RepositionCursorParams.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m RepositionCursorParams_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, RepositionCursorParams_SdkV2
// only implements ToObjectValue() and Type().
func (m RepositionCursorParams_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"strategy": m.Strategy,
		})
}

// Type implements basetypes.ObjectValuable.
func (m RepositionCursorParams_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"strategy": types.StringType,
		},
	}
}

type RestartWindow_SdkV2 struct {
	// Days of week in which the restart is allowed to happen (within a
	// five-hour window starting at start_hour). If not specified all days of
	// the week will be used.
	DaysOfWeek types.List `tfsdk:"days_of_week"`
	// An integer between 0 and 23 denoting the start hour for the restart
	// window in the 24-hour day. Continuous pipeline restart is triggered only
	// within a five-hour window starting at this hour.
	StartHour types.Int64 `tfsdk:"start_hour"`
	// Time zone id of restart window. See
	// https://docs.databricks.com/sql/language-manual/sql-ref-syntax-aux-conf-mgmt-set-timezone.html
	// for details. If not specified, UTC will be used.
	TimeZoneId types.String `tfsdk:"time_zone_id"`
}

func (to *RestartWindow_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from RestartWindow_SdkV2) {
	if !from.DaysOfWeek.IsNull() && !from.DaysOfWeek.IsUnknown() && to.DaysOfWeek.IsNull() && len(from.DaysOfWeek.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for DaysOfWeek, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.DaysOfWeek = from.DaysOfWeek
	}
}

func (to *RestartWindow_SdkV2) SyncFieldsDuringRead(ctx context.Context, from RestartWindow_SdkV2) {
	if !from.DaysOfWeek.IsNull() && !from.DaysOfWeek.IsUnknown() && to.DaysOfWeek.IsNull() && len(from.DaysOfWeek.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for DaysOfWeek, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.DaysOfWeek = from.DaysOfWeek
	}
}

func (m RestartWindow_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["days_of_week"] = attrs["days_of_week"].SetOptional()
	attrs["start_hour"] = attrs["start_hour"].SetRequired()
	attrs["time_zone_id"] = attrs["time_zone_id"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in RestartWindow.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m RestartWindow_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"days_of_week": reflect.TypeFor[types.String](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, RestartWindow_SdkV2
// only implements ToObjectValue() and Type().
func (m RestartWindow_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"days_of_week": m.DaysOfWeek,
			"start_hour":   m.StartHour,
			"time_zone_id": m.TimeZoneId,
		})
}

// Type implements basetypes.ObjectValuable.
func (m RestartWindow_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"days_of_week": basetypes.ListType{
				ElemType: types.StringType,
			},
			"start_hour":   types.Int64Type,
			"time_zone_id": types.StringType,
		},
	}
}

// GetDaysOfWeek returns the value of the DaysOfWeek field in RestartWindow_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *RestartWindow_SdkV2) GetDaysOfWeek(ctx context.Context) ([]types.String, bool) {
	if m.DaysOfWeek.IsNull() || m.DaysOfWeek.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.DaysOfWeek.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetDaysOfWeek sets the value of the DaysOfWeek field in RestartWindow_SdkV2.
func (m *RestartWindow_SdkV2) SetDaysOfWeek(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["days_of_week"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.DaysOfWeek = types.ListValueMust(t, vs)
}

// Configuration for rewinding a specific dataset.
type RewindDatasetSpec_SdkV2 struct {
	// Whether to cascade the rewind to dependent datasets. Must be specified.
	Cascade types.Bool `tfsdk:"cascade"`
	// The identifier of the dataset (e.g., "main.foo.tbl1").
	Identifier types.String `tfsdk:"identifier"`
	// Whether to reset checkpoints for this dataset.
	ResetCheckpoints types.Bool `tfsdk:"reset_checkpoints"`
}

func (to *RewindDatasetSpec_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from RewindDatasetSpec_SdkV2) {
}

func (to *RewindDatasetSpec_SdkV2) SyncFieldsDuringRead(ctx context.Context, from RewindDatasetSpec_SdkV2) {
}

func (m RewindDatasetSpec_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["cascade"] = attrs["cascade"].SetOptional()
	attrs["identifier"] = attrs["identifier"].SetOptional()
	attrs["reset_checkpoints"] = attrs["reset_checkpoints"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in RewindDatasetSpec.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m RewindDatasetSpec_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, RewindDatasetSpec_SdkV2
// only implements ToObjectValue() and Type().
func (m RewindDatasetSpec_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"cascade":           m.Cascade,
			"identifier":        m.Identifier,
			"reset_checkpoints": m.ResetCheckpoints,
		})
}

// Type implements basetypes.ObjectValuable.
func (m RewindDatasetSpec_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"cascade":           types.BoolType,
			"identifier":        types.StringType,
			"reset_checkpoints": types.BoolType,
		},
	}
}

// Information about a rewind being requested for this pipeline or some of the
// datasets in it.
type RewindSpec_SdkV2 struct {
	// List of datasets to rewind with specific configuration for each. When not
	// specified, all datasets will be rewound with cascade = true and
	// reset_checkpoints = true.
	Datasets types.List `tfsdk:"datasets"`
	// If true, this is a dry run and we should emit the RewindSummary but not
	// perform the rewind.
	DryRun types.Bool `tfsdk:"dry_run"`
	// The base timestamp to rewind to. Exactly one of rewind_timestamp or
	// rewind_point_id must be specified.
	RewindTimestamp types.String `tfsdk:"rewind_timestamp"`
}

func (to *RewindSpec_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from RewindSpec_SdkV2) {
	if !from.Datasets.IsNull() && !from.Datasets.IsUnknown() && to.Datasets.IsNull() && len(from.Datasets.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Datasets, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Datasets = from.Datasets
	}
	if !from.Datasets.IsNull() && !from.Datasets.IsUnknown() {
		if toDatasets, ok := to.GetDatasets(ctx); ok {
			if fromDatasets, ok := from.GetDatasets(ctx); ok {
				// Recursively sync the fields of each Datasets element by position.
				for i := range toDatasets {
					if i < len(fromDatasets) {
						toDatasets[i].SyncFieldsDuringCreateOrUpdate(ctx, fromDatasets[i])
					}
				}
				to.SetDatasets(ctx, toDatasets)
			}
		}
	}
}

func (to *RewindSpec_SdkV2) SyncFieldsDuringRead(ctx context.Context, from RewindSpec_SdkV2) {
	if !from.Datasets.IsNull() && !from.Datasets.IsUnknown() && to.Datasets.IsNull() && len(from.Datasets.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Datasets, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Datasets = from.Datasets
	}
	if !from.Datasets.IsNull() && !from.Datasets.IsUnknown() {
		if toDatasets, ok := to.GetDatasets(ctx); ok {
			if fromDatasets, ok := from.GetDatasets(ctx); ok {
				for i := range toDatasets {
					if i < len(fromDatasets) {
						toDatasets[i].SyncFieldsDuringRead(ctx, fromDatasets[i])
					}
				}
				to.SetDatasets(ctx, toDatasets)
			}
		}
	}
}

func (m RewindSpec_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["datasets"] = attrs["datasets"].SetOptional()
	attrs["dry_run"] = attrs["dry_run"].SetOptional()
	attrs["rewind_timestamp"] = attrs["rewind_timestamp"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in RewindSpec.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m RewindSpec_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"datasets": reflect.TypeFor[RewindDatasetSpec_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, RewindSpec_SdkV2
// only implements ToObjectValue() and Type().
func (m RewindSpec_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"datasets":         m.Datasets,
			"dry_run":          m.DryRun,
			"rewind_timestamp": m.RewindTimestamp,
		})
}

// Type implements basetypes.ObjectValuable.
func (m RewindSpec_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"datasets": basetypes.ListType{
				ElemType: RewindDatasetSpec_SdkV2{}.Type(ctx),
			},
			"dry_run":          types.BoolType,
			"rewind_timestamp": types.StringType,
		},
	}
}

// GetDatasets returns the value of the Datasets field in RewindSpec_SdkV2 as
// a slice of RewindDatasetSpec_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *RewindSpec_SdkV2) GetDatasets(ctx context.Context) ([]RewindDatasetSpec_SdkV2, bool) {
	if m.Datasets.IsNull() || m.Datasets.IsUnknown() {
		return nil, false
	}
	var v []RewindDatasetSpec_SdkV2
	d := m.Datasets.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetDatasets sets the value of the Datasets field in RewindSpec_SdkV2.
func (m *RewindSpec_SdkV2) SetDatasets(ctx context.Context, v []RewindDatasetSpec_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["datasets"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Datasets = types.ListValueMust(t, vs)
}

// Write-only setting, available only in Create/Update calls. Specifies the user
// or service principal that the pipeline runs as. If not specified, the
// pipeline runs as the user who created the pipeline.
//
// Only `user_name` or `service_principal_name` can be specified. If both are
// specified, an error is thrown.
type RunAs_SdkV2 struct {
	// Group name of an account group assigned to the workspace. When set, the
	// pipeline runs as the group and the group's permissions are used for data
	// access. Setting this field requires being a member of the group, or
	// having the `Assume` permission on the group.
	GroupName types.String `tfsdk:"group_name"`
	// Application ID of an active service principal. Setting this field
	// requires the `servicePrincipal/user` role.
	ServicePrincipalName types.String `tfsdk:"service_principal_name"`
	// The email of an active workspace user. Users can only set this field to
	// their own email.
	UserName types.String `tfsdk:"user_name"`
}

func (to *RunAs_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from RunAs_SdkV2) {
}

func (to *RunAs_SdkV2) SyncFieldsDuringRead(ctx context.Context, from RunAs_SdkV2) {
}

func (m RunAs_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["group_name"] = attrs["group_name"].SetOptional()
	attrs["service_principal_name"] = attrs["service_principal_name"].SetOptional()
	attrs["user_name"] = attrs["user_name"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in RunAs.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m RunAs_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, RunAs_SdkV2
// only implements ToObjectValue() and Type().
func (m RunAs_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"group_name":             m.GroupName,
			"service_principal_name": m.ServicePrincipalName,
			"user_name":              m.UserName,
		})
}

// Type implements basetypes.ObjectValuable.
func (m RunAs_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"group_name":             types.StringType,
			"service_principal_name": types.StringType,
			"user_name":              types.StringType,
		},
	}
}

type SchemaRegistryConfig_SdkV2 struct {
	// Required: Confluent-compatible schema registry options.
	ConfluentOptions types.List `tfsdk:"confluent_options"`
	// (Optional) UC connection for registry authentication. Specify if
	// different from the top-level source connection.
	ConnectionName types.String `tfsdk:"connection_name"`
	// (Optional, Protobuf only) Selects a specific message from a schema that
	// defines multiple Protobuf messages. Simple ("Location") or
	// fully-qualified ("com.example.protos.Location"). Defaults to the first
	// message.
	ProtobufMessageName types.String `tfsdk:"protobuf_message_name"`
}

func (to *SchemaRegistryConfig_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from SchemaRegistryConfig_SdkV2) {
	if !from.ConfluentOptions.IsNull() && !from.ConfluentOptions.IsUnknown() {
		if toConfluentOptions, ok := to.GetConfluentOptions(ctx); ok {
			if fromConfluentOptions, ok := from.GetConfluentOptions(ctx); ok {
				// Recursively sync the fields of ConfluentOptions
				toConfluentOptions.SyncFieldsDuringCreateOrUpdate(ctx, fromConfluentOptions)
				to.SetConfluentOptions(ctx, toConfluentOptions)
			}
		}
	}
}

func (to *SchemaRegistryConfig_SdkV2) SyncFieldsDuringRead(ctx context.Context, from SchemaRegistryConfig_SdkV2) {
	if !from.ConfluentOptions.IsNull() && !from.ConfluentOptions.IsUnknown() {
		if toConfluentOptions, ok := to.GetConfluentOptions(ctx); ok {
			if fromConfluentOptions, ok := from.GetConfluentOptions(ctx); ok {
				toConfluentOptions.SyncFieldsDuringRead(ctx, fromConfluentOptions)
				to.SetConfluentOptions(ctx, toConfluentOptions)
			}
		}
	}
}

func (m SchemaRegistryConfig_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["confluent_options"] = attrs["confluent_options"].SetOptional()
	attrs["confluent_options"] = attrs["confluent_options"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["connection_name"] = attrs["connection_name"].SetOptional()
	attrs["protobuf_message_name"] = attrs["protobuf_message_name"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in SchemaRegistryConfig.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m SchemaRegistryConfig_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"confluent_options": reflect.TypeFor[ConfluentSchemaRegistryOptions_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, SchemaRegistryConfig_SdkV2
// only implements ToObjectValue() and Type().
func (m SchemaRegistryConfig_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"confluent_options":     m.ConfluentOptions,
			"connection_name":       m.ConnectionName,
			"protobuf_message_name": m.ProtobufMessageName,
		})
}

// Type implements basetypes.ObjectValuable.
func (m SchemaRegistryConfig_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"confluent_options": basetypes.ListType{
				ElemType: ConfluentSchemaRegistryOptions_SdkV2{}.Type(ctx),
			},
			"connection_name":       types.StringType,
			"protobuf_message_name": types.StringType,
		},
	}
}

// GetConfluentOptions returns the value of the ConfluentOptions field in SchemaRegistryConfig_SdkV2 as
// a ConfluentSchemaRegistryOptions_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *SchemaRegistryConfig_SdkV2) GetConfluentOptions(ctx context.Context) (ConfluentSchemaRegistryOptions_SdkV2, bool) {
	var e ConfluentSchemaRegistryOptions_SdkV2
	if m.ConfluentOptions.IsNull() || m.ConfluentOptions.IsUnknown() {
		return e, false
	}
	var v []ConfluentSchemaRegistryOptions_SdkV2
	d := m.ConfluentOptions.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetConfluentOptions sets the value of the ConfluentOptions field in SchemaRegistryConfig_SdkV2.
func (m *SchemaRegistryConfig_SdkV2) SetConfluentOptions(ctx context.Context, v ConfluentSchemaRegistryOptions_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["confluent_options"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.ConfluentOptions = types.ListValueMust(t, vs)
}

type SchemaSpec_SdkV2 struct {
	// (Optional) Source Specific Connector Options
	ConnectorOptions types.List `tfsdk:"connector_options"`
	// Required. Destination catalog to store tables.
	DestinationCatalog types.String `tfsdk:"destination_catalog"`
	// Required. Destination schema to store tables in. Tables with the same
	// name as the source tables are created in this destination schema. The
	// pipeline fails if a table with the same name already exists.
	DestinationSchema types.String `tfsdk:"destination_schema"`
	// Fanout options for multi-table routing from streaming sources. When set,
	// records are routed to destination tables based on a per-record routing
	// key. The key value becomes the table name:
	// {destination_catalog}.{destination_schema}.{key_value}.
	FanoutOptions types.List `tfsdk:"fanout_options"`
	// The source catalog name. Might be optional depending on the type of
	// source.
	SourceCatalog types.String `tfsdk:"source_catalog"`
	// Schema name in the source database. Optional: some source types (for
	// example streaming or message-bus connectors) do not use it, so it may be
	// absent from a pipeline's definition. Clients that assume it is always
	// present should handle its absence.
	SourceSchema types.String `tfsdk:"source_schema"`
	// Configuration settings to control the ingestion of tables. These settings
	// are applied to all tables in this schema and override the
	// table_configuration defined in the IngestionPipelineDefinition object.
	TableConfiguration types.List `tfsdk:"table_configuration"`
}

func (to *SchemaSpec_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from SchemaSpec_SdkV2) {
	if !from.ConnectorOptions.IsNull() && !from.ConnectorOptions.IsUnknown() {
		if toConnectorOptions, ok := to.GetConnectorOptions(ctx); ok {
			if fromConnectorOptions, ok := from.GetConnectorOptions(ctx); ok {
				// Recursively sync the fields of ConnectorOptions
				toConnectorOptions.SyncFieldsDuringCreateOrUpdate(ctx, fromConnectorOptions)
				to.SetConnectorOptions(ctx, toConnectorOptions)
			}
		}
	}
	if !from.FanoutOptions.IsNull() && !from.FanoutOptions.IsUnknown() {
		if toFanoutOptions, ok := to.GetFanoutOptions(ctx); ok {
			if fromFanoutOptions, ok := from.GetFanoutOptions(ctx); ok {
				// Recursively sync the fields of FanoutOptions
				toFanoutOptions.SyncFieldsDuringCreateOrUpdate(ctx, fromFanoutOptions)
				to.SetFanoutOptions(ctx, toFanoutOptions)
			}
		}
	}
	if !from.TableConfiguration.IsNull() && !from.TableConfiguration.IsUnknown() {
		if toTableConfiguration, ok := to.GetTableConfiguration(ctx); ok {
			if fromTableConfiguration, ok := from.GetTableConfiguration(ctx); ok {
				// Recursively sync the fields of TableConfiguration
				toTableConfiguration.SyncFieldsDuringCreateOrUpdate(ctx, fromTableConfiguration)
				to.SetTableConfiguration(ctx, toTableConfiguration)
			}
		}
	}
}

func (to *SchemaSpec_SdkV2) SyncFieldsDuringRead(ctx context.Context, from SchemaSpec_SdkV2) {
	if !from.ConnectorOptions.IsNull() && !from.ConnectorOptions.IsUnknown() {
		if toConnectorOptions, ok := to.GetConnectorOptions(ctx); ok {
			if fromConnectorOptions, ok := from.GetConnectorOptions(ctx); ok {
				toConnectorOptions.SyncFieldsDuringRead(ctx, fromConnectorOptions)
				to.SetConnectorOptions(ctx, toConnectorOptions)
			}
		}
	}
	if !from.FanoutOptions.IsNull() && !from.FanoutOptions.IsUnknown() {
		if toFanoutOptions, ok := to.GetFanoutOptions(ctx); ok {
			if fromFanoutOptions, ok := from.GetFanoutOptions(ctx); ok {
				toFanoutOptions.SyncFieldsDuringRead(ctx, fromFanoutOptions)
				to.SetFanoutOptions(ctx, toFanoutOptions)
			}
		}
	}
	if !from.TableConfiguration.IsNull() && !from.TableConfiguration.IsUnknown() {
		if toTableConfiguration, ok := to.GetTableConfiguration(ctx); ok {
			if fromTableConfiguration, ok := from.GetTableConfiguration(ctx); ok {
				toTableConfiguration.SyncFieldsDuringRead(ctx, fromTableConfiguration)
				to.SetTableConfiguration(ctx, toTableConfiguration)
			}
		}
	}
}

func (m SchemaSpec_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["connector_options"] = attrs["connector_options"].SetOptional()
	attrs["connector_options"] = attrs["connector_options"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["destination_catalog"] = attrs["destination_catalog"].SetRequired()
	attrs["destination_schema"] = attrs["destination_schema"].SetRequired()
	attrs["fanout_options"] = attrs["fanout_options"].SetOptional()
	attrs["fanout_options"] = attrs["fanout_options"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["source_catalog"] = attrs["source_catalog"].SetOptional()
	attrs["source_schema"] = attrs["source_schema"].SetOptional()
	attrs["table_configuration"] = attrs["table_configuration"].SetOptional()
	attrs["table_configuration"] = attrs["table_configuration"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in SchemaSpec.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m SchemaSpec_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"connector_options":   reflect.TypeFor[ConnectorOptions_SdkV2](),
		"fanout_options":      reflect.TypeFor[IngestionPipelineDefinitionFanoutOptions_SdkV2](),
		"table_configuration": reflect.TypeFor[TableSpecificConfig_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, SchemaSpec_SdkV2
// only implements ToObjectValue() and Type().
func (m SchemaSpec_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"connector_options":   m.ConnectorOptions,
			"destination_catalog": m.DestinationCatalog,
			"destination_schema":  m.DestinationSchema,
			"fanout_options":      m.FanoutOptions,
			"source_catalog":      m.SourceCatalog,
			"source_schema":       m.SourceSchema,
			"table_configuration": m.TableConfiguration,
		})
}

// Type implements basetypes.ObjectValuable.
func (m SchemaSpec_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"connector_options": basetypes.ListType{
				ElemType: ConnectorOptions_SdkV2{}.Type(ctx),
			},
			"destination_catalog": types.StringType,
			"destination_schema":  types.StringType,
			"fanout_options": basetypes.ListType{
				ElemType: IngestionPipelineDefinitionFanoutOptions_SdkV2{}.Type(ctx),
			},
			"source_catalog": types.StringType,
			"source_schema":  types.StringType,
			"table_configuration": basetypes.ListType{
				ElemType: TableSpecificConfig_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetConnectorOptions returns the value of the ConnectorOptions field in SchemaSpec_SdkV2 as
// a ConnectorOptions_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *SchemaSpec_SdkV2) GetConnectorOptions(ctx context.Context) (ConnectorOptions_SdkV2, bool) {
	var e ConnectorOptions_SdkV2
	if m.ConnectorOptions.IsNull() || m.ConnectorOptions.IsUnknown() {
		return e, false
	}
	var v []ConnectorOptions_SdkV2
	d := m.ConnectorOptions.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetConnectorOptions sets the value of the ConnectorOptions field in SchemaSpec_SdkV2.
func (m *SchemaSpec_SdkV2) SetConnectorOptions(ctx context.Context, v ConnectorOptions_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["connector_options"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.ConnectorOptions = types.ListValueMust(t, vs)
}

// GetFanoutOptions returns the value of the FanoutOptions field in SchemaSpec_SdkV2 as
// a IngestionPipelineDefinitionFanoutOptions_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *SchemaSpec_SdkV2) GetFanoutOptions(ctx context.Context) (IngestionPipelineDefinitionFanoutOptions_SdkV2, bool) {
	var e IngestionPipelineDefinitionFanoutOptions_SdkV2
	if m.FanoutOptions.IsNull() || m.FanoutOptions.IsUnknown() {
		return e, false
	}
	var v []IngestionPipelineDefinitionFanoutOptions_SdkV2
	d := m.FanoutOptions.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetFanoutOptions sets the value of the FanoutOptions field in SchemaSpec_SdkV2.
func (m *SchemaSpec_SdkV2) SetFanoutOptions(ctx context.Context, v IngestionPipelineDefinitionFanoutOptions_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["fanout_options"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.FanoutOptions = types.ListValueMust(t, vs)
}

// GetTableConfiguration returns the value of the TableConfiguration field in SchemaSpec_SdkV2 as
// a TableSpecificConfig_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *SchemaSpec_SdkV2) GetTableConfiguration(ctx context.Context) (TableSpecificConfig_SdkV2, bool) {
	var e TableSpecificConfig_SdkV2
	if m.TableConfiguration.IsNull() || m.TableConfiguration.IsUnknown() {
		return e, false
	}
	var v []TableSpecificConfig_SdkV2
	d := m.TableConfiguration.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetTableConfiguration sets the value of the TableConfiguration field in SchemaSpec_SdkV2.
func (m *SchemaSpec_SdkV2) SetTableConfiguration(ctx context.Context, v TableSpecificConfig_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["table_configuration"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.TableConfiguration = types.ListValueMust(t, vs)
}

type Sequencing_SdkV2 struct {
	// A sequence number, unique and increasing per pipeline.
	ControlPlaneSeqNo types.Int64 `tfsdk:"control_plane_seq_no"`
	// the ID assigned by the data plane.
	DataPlaneId types.List `tfsdk:"data_plane_id"`
}

func (to *Sequencing_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from Sequencing_SdkV2) {
	if !from.DataPlaneId.IsNull() && !from.DataPlaneId.IsUnknown() {
		if toDataPlaneId, ok := to.GetDataPlaneId(ctx); ok {
			if fromDataPlaneId, ok := from.GetDataPlaneId(ctx); ok {
				// Recursively sync the fields of DataPlaneId
				toDataPlaneId.SyncFieldsDuringCreateOrUpdate(ctx, fromDataPlaneId)
				to.SetDataPlaneId(ctx, toDataPlaneId)
			}
		}
	}
}

func (to *Sequencing_SdkV2) SyncFieldsDuringRead(ctx context.Context, from Sequencing_SdkV2) {
	if !from.DataPlaneId.IsNull() && !from.DataPlaneId.IsUnknown() {
		if toDataPlaneId, ok := to.GetDataPlaneId(ctx); ok {
			if fromDataPlaneId, ok := from.GetDataPlaneId(ctx); ok {
				toDataPlaneId.SyncFieldsDuringRead(ctx, fromDataPlaneId)
				to.SetDataPlaneId(ctx, toDataPlaneId)
			}
		}
	}
}

func (m Sequencing_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["control_plane_seq_no"] = attrs["control_plane_seq_no"].SetOptional()
	attrs["data_plane_id"] = attrs["data_plane_id"].SetOptional()
	attrs["data_plane_id"] = attrs["data_plane_id"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in Sequencing.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m Sequencing_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"data_plane_id": reflect.TypeFor[DataPlaneId_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, Sequencing_SdkV2
// only implements ToObjectValue() and Type().
func (m Sequencing_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"control_plane_seq_no": m.ControlPlaneSeqNo,
			"data_plane_id":        m.DataPlaneId,
		})
}

// Type implements basetypes.ObjectValuable.
func (m Sequencing_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"control_plane_seq_no": types.Int64Type,
			"data_plane_id": basetypes.ListType{
				ElemType: DataPlaneId_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetDataPlaneId returns the value of the DataPlaneId field in Sequencing_SdkV2 as
// a DataPlaneId_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *Sequencing_SdkV2) GetDataPlaneId(ctx context.Context) (DataPlaneId_SdkV2, bool) {
	var e DataPlaneId_SdkV2
	if m.DataPlaneId.IsNull() || m.DataPlaneId.IsUnknown() {
		return e, false
	}
	var v []DataPlaneId_SdkV2
	d := m.DataPlaneId.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetDataPlaneId sets the value of the DataPlaneId field in Sequencing_SdkV2.
func (m *Sequencing_SdkV2) SetDataPlaneId(ctx context.Context, v DataPlaneId_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["data_plane_id"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.DataPlaneId = types.ListValueMust(t, vs)
}

type SerializedException_SdkV2 struct {
	// Runtime class of the exception
	ClassName types.String `tfsdk:"class_name"`
	// Exception message
	Message types.String `tfsdk:"message"`
	// Stack trace consisting of a list of stack frames
	Stack types.List `tfsdk:"stack"`
}

func (to *SerializedException_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from SerializedException_SdkV2) {
	if !from.Stack.IsNull() && !from.Stack.IsUnknown() && to.Stack.IsNull() && len(from.Stack.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Stack, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Stack = from.Stack
	}
	if !from.Stack.IsNull() && !from.Stack.IsUnknown() {
		if toStack, ok := to.GetStack(ctx); ok {
			if fromStack, ok := from.GetStack(ctx); ok {
				// Recursively sync the fields of each Stack element by position.
				for i := range toStack {
					if i < len(fromStack) {
						toStack[i].SyncFieldsDuringCreateOrUpdate(ctx, fromStack[i])
					}
				}
				to.SetStack(ctx, toStack)
			}
		}
	}
}

func (to *SerializedException_SdkV2) SyncFieldsDuringRead(ctx context.Context, from SerializedException_SdkV2) {
	if !from.Stack.IsNull() && !from.Stack.IsUnknown() && to.Stack.IsNull() && len(from.Stack.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Stack, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Stack = from.Stack
	}
	if !from.Stack.IsNull() && !from.Stack.IsUnknown() {
		if toStack, ok := to.GetStack(ctx); ok {
			if fromStack, ok := from.GetStack(ctx); ok {
				for i := range toStack {
					if i < len(fromStack) {
						toStack[i].SyncFieldsDuringRead(ctx, fromStack[i])
					}
				}
				to.SetStack(ctx, toStack)
			}
		}
	}
}

func (m SerializedException_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["class_name"] = attrs["class_name"].SetOptional()
	attrs["message"] = attrs["message"].SetOptional()
	attrs["stack"] = attrs["stack"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in SerializedException.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m SerializedException_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"stack": reflect.TypeFor[StackFrame_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, SerializedException_SdkV2
// only implements ToObjectValue() and Type().
func (m SerializedException_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"class_name": m.ClassName,
			"message":    m.Message,
			"stack":      m.Stack,
		})
}

// Type implements basetypes.ObjectValuable.
func (m SerializedException_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"class_name": types.StringType,
			"message":    types.StringType,
			"stack": basetypes.ListType{
				ElemType: StackFrame_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetStack returns the value of the Stack field in SerializedException_SdkV2 as
// a slice of StackFrame_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *SerializedException_SdkV2) GetStack(ctx context.Context) ([]StackFrame_SdkV2, bool) {
	if m.Stack.IsNull() || m.Stack.IsUnknown() {
		return nil, false
	}
	var v []StackFrame_SdkV2
	d := m.Stack.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetStack sets the value of the Stack field in SerializedException_SdkV2.
func (m *SerializedException_SdkV2) SetStack(ctx context.Context, v []StackFrame_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["stack"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Stack = types.ListValueMust(t, vs)
}

type SharepointOptions_SdkV2 struct {
	// (Optional) The type of SharePoint entity to ingest. If not specified,
	// defaults to FILE.
	EntityType types.String `tfsdk:"entity_type"`
	// (Optional) File ingestion options for processing files.
	FileIngestionOptions types.List `tfsdk:"file_ingestion_options"`
	// Required. The SharePoint URL.
	Url types.String `tfsdk:"url"`
}

func (to *SharepointOptions_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from SharepointOptions_SdkV2) {
	if !from.FileIngestionOptions.IsNull() && !from.FileIngestionOptions.IsUnknown() {
		if toFileIngestionOptions, ok := to.GetFileIngestionOptions(ctx); ok {
			if fromFileIngestionOptions, ok := from.GetFileIngestionOptions(ctx); ok {
				// Recursively sync the fields of FileIngestionOptions
				toFileIngestionOptions.SyncFieldsDuringCreateOrUpdate(ctx, fromFileIngestionOptions)
				to.SetFileIngestionOptions(ctx, toFileIngestionOptions)
			}
		}
	}
}

func (to *SharepointOptions_SdkV2) SyncFieldsDuringRead(ctx context.Context, from SharepointOptions_SdkV2) {
	if !from.FileIngestionOptions.IsNull() && !from.FileIngestionOptions.IsUnknown() {
		if toFileIngestionOptions, ok := to.GetFileIngestionOptions(ctx); ok {
			if fromFileIngestionOptions, ok := from.GetFileIngestionOptions(ctx); ok {
				toFileIngestionOptions.SyncFieldsDuringRead(ctx, fromFileIngestionOptions)
				to.SetFileIngestionOptions(ctx, toFileIngestionOptions)
			}
		}
	}
}

func (m SharepointOptions_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["entity_type"] = attrs["entity_type"].SetOptional()
	attrs["file_ingestion_options"] = attrs["file_ingestion_options"].SetOptional()
	attrs["file_ingestion_options"] = attrs["file_ingestion_options"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["url"] = attrs["url"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in SharepointOptions.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m SharepointOptions_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"file_ingestion_options": reflect.TypeFor[FileIngestionOptions_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, SharepointOptions_SdkV2
// only implements ToObjectValue() and Type().
func (m SharepointOptions_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"entity_type":            m.EntityType,
			"file_ingestion_options": m.FileIngestionOptions,
			"url":                    m.Url,
		})
}

// Type implements basetypes.ObjectValuable.
func (m SharepointOptions_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"entity_type": types.StringType,
			"file_ingestion_options": basetypes.ListType{
				ElemType: FileIngestionOptions_SdkV2{}.Type(ctx),
			},
			"url": types.StringType,
		},
	}
}

// GetFileIngestionOptions returns the value of the FileIngestionOptions field in SharepointOptions_SdkV2 as
// a FileIngestionOptions_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *SharepointOptions_SdkV2) GetFileIngestionOptions(ctx context.Context) (FileIngestionOptions_SdkV2, bool) {
	var e FileIngestionOptions_SdkV2
	if m.FileIngestionOptions.IsNull() || m.FileIngestionOptions.IsUnknown() {
		return e, false
	}
	var v []FileIngestionOptions_SdkV2
	d := m.FileIngestionOptions.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetFileIngestionOptions sets the value of the FileIngestionOptions field in SharepointOptions_SdkV2.
func (m *SharepointOptions_SdkV2) SetFileIngestionOptions(ctx context.Context, v FileIngestionOptions_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["file_ingestion_options"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.FileIngestionOptions = types.ListValueMust(t, vs)
}

// A sink defined by the pipeline.
type Sink_SdkV2 struct {
	// The format of the sink, e.g. "delta" or "kafka".
	Format types.String `tfsdk:"format"`
	// The flows that write to this sink.
	InputFlows types.List `tfsdk:"input_flows"`
}

func (to *Sink_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from Sink_SdkV2) {
	if !from.InputFlows.IsNull() && !from.InputFlows.IsUnknown() && to.InputFlows.IsNull() && len(from.InputFlows.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for InputFlows, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.InputFlows = from.InputFlows
	}
}

func (to *Sink_SdkV2) SyncFieldsDuringRead(ctx context.Context, from Sink_SdkV2) {
	if !from.InputFlows.IsNull() && !from.InputFlows.IsUnknown() && to.InputFlows.IsNull() && len(from.InputFlows.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for InputFlows, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.InputFlows = from.InputFlows
	}
}

func (m Sink_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["format"] = attrs["format"].SetOptional()
	attrs["input_flows"] = attrs["input_flows"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in Sink.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m Sink_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"input_flows": reflect.TypeFor[types.String](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, Sink_SdkV2
// only implements ToObjectValue() and Type().
func (m Sink_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"format":      m.Format,
			"input_flows": m.InputFlows,
		})
}

// Type implements basetypes.ObjectValuable.
func (m Sink_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"format": types.StringType,
			"input_flows": basetypes.ListType{
				ElemType: types.StringType,
			},
		},
	}
}

// GetInputFlows returns the value of the InputFlows field in Sink_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *Sink_SdkV2) GetInputFlows(ctx context.Context) ([]types.String, bool) {
	if m.InputFlows.IsNull() || m.InputFlows.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.InputFlows.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetInputFlows sets the value of the InputFlows field in Sink_SdkV2.
func (m *Sink_SdkV2) SetInputFlows(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["input_flows"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.InputFlows = types.ListValueMust(t, vs)
}

// Smartsheet specific options for ingestion
type SmartsheetOptions_SdkV2 struct {
	// (Optional) When true, maps each column to its Smartsheet-declared type
	// (Text/Number/Date/ Checkbox/etc.). Cells that do not conform to the
	// declared type are set to NULL. When false, all columns land as STRING.
	// Use false for sheets with irregular data or columns that frequently
	// violate their own declared type. If not specified, defaults to true.
	EnforceSchema types.Bool `tfsdk:"enforce_schema"`
}

func (to *SmartsheetOptions_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from SmartsheetOptions_SdkV2) {
}

func (to *SmartsheetOptions_SdkV2) SyncFieldsDuringRead(ctx context.Context, from SmartsheetOptions_SdkV2) {
}

func (m SmartsheetOptions_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["enforce_schema"] = attrs["enforce_schema"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in SmartsheetOptions.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m SmartsheetOptions_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, SmartsheetOptions_SdkV2
// only implements ToObjectValue() and Type().
func (m SmartsheetOptions_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"enforce_schema": m.EnforceSchema,
		})
}

// Type implements basetypes.ObjectValuable.
func (m SmartsheetOptions_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"enforce_schema": types.BoolType,
		},
	}
}

// SourceCatalogConfig contains catalog-level custom configuration parameters
// for each source
type SourceCatalogConfig_SdkV2 struct {
	// Postgres-specific catalog-level configuration parameters
	Postgres types.List `tfsdk:"postgres"`
	// Source catalog name
	SourceCatalog types.String `tfsdk:"source_catalog"`
}

func (to *SourceCatalogConfig_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from SourceCatalogConfig_SdkV2) {
	if !from.Postgres.IsNull() && !from.Postgres.IsUnknown() {
		if toPostgres, ok := to.GetPostgres(ctx); ok {
			if fromPostgres, ok := from.GetPostgres(ctx); ok {
				// Recursively sync the fields of Postgres
				toPostgres.SyncFieldsDuringCreateOrUpdate(ctx, fromPostgres)
				to.SetPostgres(ctx, toPostgres)
			}
		}
	}
}

func (to *SourceCatalogConfig_SdkV2) SyncFieldsDuringRead(ctx context.Context, from SourceCatalogConfig_SdkV2) {
	if !from.Postgres.IsNull() && !from.Postgres.IsUnknown() {
		if toPostgres, ok := to.GetPostgres(ctx); ok {
			if fromPostgres, ok := from.GetPostgres(ctx); ok {
				toPostgres.SyncFieldsDuringRead(ctx, fromPostgres)
				to.SetPostgres(ctx, toPostgres)
			}
		}
	}
}

func (m SourceCatalogConfig_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["postgres"] = attrs["postgres"].SetOptional()
	attrs["postgres"] = attrs["postgres"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["source_catalog"] = attrs["source_catalog"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in SourceCatalogConfig.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m SourceCatalogConfig_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"postgres": reflect.TypeFor[PostgresCatalogConfig_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, SourceCatalogConfig_SdkV2
// only implements ToObjectValue() and Type().
func (m SourceCatalogConfig_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"postgres":       m.Postgres,
			"source_catalog": m.SourceCatalog,
		})
}

// Type implements basetypes.ObjectValuable.
func (m SourceCatalogConfig_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"postgres": basetypes.ListType{
				ElemType: PostgresCatalogConfig_SdkV2{}.Type(ctx),
			},
			"source_catalog": types.StringType,
		},
	}
}

// GetPostgres returns the value of the Postgres field in SourceCatalogConfig_SdkV2 as
// a PostgresCatalogConfig_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *SourceCatalogConfig_SdkV2) GetPostgres(ctx context.Context) (PostgresCatalogConfig_SdkV2, bool) {
	var e PostgresCatalogConfig_SdkV2
	if m.Postgres.IsNull() || m.Postgres.IsUnknown() {
		return e, false
	}
	var v []PostgresCatalogConfig_SdkV2
	d := m.Postgres.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetPostgres sets the value of the Postgres field in SourceCatalogConfig_SdkV2.
func (m *SourceCatalogConfig_SdkV2) SetPostgres(ctx context.Context, v PostgresCatalogConfig_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["postgres"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Postgres = types.ListValueMust(t, vs)
}

type SourceConfig_SdkV2 struct {
	// Connector-specific top-level configuration for API Source connectors.
	ApiSourceConnectorConfig types.List `tfsdk:"api_source_connector_config"`
	// Catalog-level source configuration parameters
	Catalog types.List `tfsdk:"catalog"`
	// Pipeline-level Google Ads configuration, such as the manager account used
	// to list customer accounts during source selection. Object-level
	// google_ads_options override it.
	GoogleAdsConfig types.List `tfsdk:"google_ads_config"`
}

func (to *SourceConfig_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from SourceConfig_SdkV2) {
	if !from.ApiSourceConnectorConfig.IsNull() && !from.ApiSourceConnectorConfig.IsUnknown() {
		if toApiSourceConnectorConfig, ok := to.GetApiSourceConnectorConfig(ctx); ok {
			if fromApiSourceConnectorConfig, ok := from.GetApiSourceConnectorConfig(ctx); ok {
				// Recursively sync the fields of ApiSourceConnectorConfig
				toApiSourceConnectorConfig.SyncFieldsDuringCreateOrUpdate(ctx, fromApiSourceConnectorConfig)
				to.SetApiSourceConnectorConfig(ctx, toApiSourceConnectorConfig)
			}
		}
	}
	if !from.Catalog.IsNull() && !from.Catalog.IsUnknown() {
		if toCatalog, ok := to.GetCatalog(ctx); ok {
			if fromCatalog, ok := from.GetCatalog(ctx); ok {
				// Recursively sync the fields of Catalog
				toCatalog.SyncFieldsDuringCreateOrUpdate(ctx, fromCatalog)
				to.SetCatalog(ctx, toCatalog)
			}
		}
	}
	if !from.GoogleAdsConfig.IsNull() && !from.GoogleAdsConfig.IsUnknown() {
		if toGoogleAdsConfig, ok := to.GetGoogleAdsConfig(ctx); ok {
			if fromGoogleAdsConfig, ok := from.GetGoogleAdsConfig(ctx); ok {
				// Recursively sync the fields of GoogleAdsConfig
				toGoogleAdsConfig.SyncFieldsDuringCreateOrUpdate(ctx, fromGoogleAdsConfig)
				to.SetGoogleAdsConfig(ctx, toGoogleAdsConfig)
			}
		}
	}
}

func (to *SourceConfig_SdkV2) SyncFieldsDuringRead(ctx context.Context, from SourceConfig_SdkV2) {
	if !from.ApiSourceConnectorConfig.IsNull() && !from.ApiSourceConnectorConfig.IsUnknown() {
		if toApiSourceConnectorConfig, ok := to.GetApiSourceConnectorConfig(ctx); ok {
			if fromApiSourceConnectorConfig, ok := from.GetApiSourceConnectorConfig(ctx); ok {
				toApiSourceConnectorConfig.SyncFieldsDuringRead(ctx, fromApiSourceConnectorConfig)
				to.SetApiSourceConnectorConfig(ctx, toApiSourceConnectorConfig)
			}
		}
	}
	if !from.Catalog.IsNull() && !from.Catalog.IsUnknown() {
		if toCatalog, ok := to.GetCatalog(ctx); ok {
			if fromCatalog, ok := from.GetCatalog(ctx); ok {
				toCatalog.SyncFieldsDuringRead(ctx, fromCatalog)
				to.SetCatalog(ctx, toCatalog)
			}
		}
	}
	if !from.GoogleAdsConfig.IsNull() && !from.GoogleAdsConfig.IsUnknown() {
		if toGoogleAdsConfig, ok := to.GetGoogleAdsConfig(ctx); ok {
			if fromGoogleAdsConfig, ok := from.GetGoogleAdsConfig(ctx); ok {
				toGoogleAdsConfig.SyncFieldsDuringRead(ctx, fromGoogleAdsConfig)
				to.SetGoogleAdsConfig(ctx, toGoogleAdsConfig)
			}
		}
	}
}

func (m SourceConfig_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["api_source_connector_config"] = attrs["api_source_connector_config"].SetOptional()
	attrs["api_source_connector_config"] = attrs["api_source_connector_config"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["catalog"] = attrs["catalog"].SetOptional()
	attrs["catalog"] = attrs["catalog"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["google_ads_config"] = attrs["google_ads_config"].SetOptional()
	attrs["google_ads_config"] = attrs["google_ads_config"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in SourceConfig.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m SourceConfig_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"api_source_connector_config": reflect.TypeFor[ApiSourceConnectorConfig_SdkV2](),
		"catalog":                     reflect.TypeFor[SourceCatalogConfig_SdkV2](),
		"google_ads_config":           reflect.TypeFor[GoogleAdsConfig_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, SourceConfig_SdkV2
// only implements ToObjectValue() and Type().
func (m SourceConfig_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"api_source_connector_config": m.ApiSourceConnectorConfig,
			"catalog":                     m.Catalog,
			"google_ads_config":           m.GoogleAdsConfig,
		})
}

// Type implements basetypes.ObjectValuable.
func (m SourceConfig_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"api_source_connector_config": basetypes.ListType{
				ElemType: ApiSourceConnectorConfig_SdkV2{}.Type(ctx),
			},
			"catalog": basetypes.ListType{
				ElemType: SourceCatalogConfig_SdkV2{}.Type(ctx),
			},
			"google_ads_config": basetypes.ListType{
				ElemType: GoogleAdsConfig_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetApiSourceConnectorConfig returns the value of the ApiSourceConnectorConfig field in SourceConfig_SdkV2 as
// a ApiSourceConnectorConfig_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *SourceConfig_SdkV2) GetApiSourceConnectorConfig(ctx context.Context) (ApiSourceConnectorConfig_SdkV2, bool) {
	var e ApiSourceConnectorConfig_SdkV2
	if m.ApiSourceConnectorConfig.IsNull() || m.ApiSourceConnectorConfig.IsUnknown() {
		return e, false
	}
	var v []ApiSourceConnectorConfig_SdkV2
	d := m.ApiSourceConnectorConfig.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetApiSourceConnectorConfig sets the value of the ApiSourceConnectorConfig field in SourceConfig_SdkV2.
func (m *SourceConfig_SdkV2) SetApiSourceConnectorConfig(ctx context.Context, v ApiSourceConnectorConfig_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["api_source_connector_config"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.ApiSourceConnectorConfig = types.ListValueMust(t, vs)
}

// GetCatalog returns the value of the Catalog field in SourceConfig_SdkV2 as
// a SourceCatalogConfig_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *SourceConfig_SdkV2) GetCatalog(ctx context.Context) (SourceCatalogConfig_SdkV2, bool) {
	var e SourceCatalogConfig_SdkV2
	if m.Catalog.IsNull() || m.Catalog.IsUnknown() {
		return e, false
	}
	var v []SourceCatalogConfig_SdkV2
	d := m.Catalog.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetCatalog sets the value of the Catalog field in SourceConfig_SdkV2.
func (m *SourceConfig_SdkV2) SetCatalog(ctx context.Context, v SourceCatalogConfig_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["catalog"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Catalog = types.ListValueMust(t, vs)
}

// GetGoogleAdsConfig returns the value of the GoogleAdsConfig field in SourceConfig_SdkV2 as
// a GoogleAdsConfig_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *SourceConfig_SdkV2) GetGoogleAdsConfig(ctx context.Context) (GoogleAdsConfig_SdkV2, bool) {
	var e GoogleAdsConfig_SdkV2
	if m.GoogleAdsConfig.IsNull() || m.GoogleAdsConfig.IsUnknown() {
		return e, false
	}
	var v []GoogleAdsConfig_SdkV2
	d := m.GoogleAdsConfig.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetGoogleAdsConfig sets the value of the GoogleAdsConfig field in SourceConfig_SdkV2.
func (m *SourceConfig_SdkV2) SetGoogleAdsConfig(ctx context.Context, v GoogleAdsConfig_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["google_ads_config"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.GoogleAdsConfig = types.ListValueMust(t, vs)
}

type StackFrame_SdkV2 struct {
	// Class from which the method call originated
	DeclaringClass types.String `tfsdk:"declaring_class"`
	// File where the method is defined
	FileName types.String `tfsdk:"file_name"`
	// Line from which the method was called
	LineNumber types.Int64 `tfsdk:"line_number"`
	// Name of the method which was called
	MethodName types.String `tfsdk:"method_name"`
}

func (to *StackFrame_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from StackFrame_SdkV2) {
}

func (to *StackFrame_SdkV2) SyncFieldsDuringRead(ctx context.Context, from StackFrame_SdkV2) {
}

func (m StackFrame_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["declaring_class"] = attrs["declaring_class"].SetOptional()
	attrs["file_name"] = attrs["file_name"].SetOptional()
	attrs["line_number"] = attrs["line_number"].SetOptional()
	attrs["method_name"] = attrs["method_name"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in StackFrame.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m StackFrame_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, StackFrame_SdkV2
// only implements ToObjectValue() and Type().
func (m StackFrame_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"declaring_class": m.DeclaringClass,
			"file_name":       m.FileName,
			"line_number":     m.LineNumber,
			"method_name":     m.MethodName,
		})
}

// Type implements basetypes.ObjectValuable.
func (m StackFrame_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"declaring_class": types.StringType,
			"file_name":       types.StringType,
			"line_number":     types.Int64Type,
			"method_name":     types.StringType,
		},
	}
}

type StartUpdate_SdkV2 struct {
	// What triggered this update, as recorded in the update's `cause`. Defaults
	// to `API_CALL`.
	Cause types.String `tfsdk:"cause"`
	// Whether the update is started in the development mode. This is
	// recommended for interactive development and testing. Reuses compute for
	// faster iteration and disables automatic retries. Not recommended for
	// production.
	Development types.Bool `tfsdk:"development"`
	// If true, this update will reset all tables before running.
	FullRefresh types.Bool `tfsdk:"full_refresh"`
	// A list of tables to update with fullRefresh. If both refresh_selection
	// and full_refresh_selection are empty, this is a full graph update. Full
	// Refresh on a table means that the states of the table will be reset
	// before the refresh.
	FullRefreshSelection types.List `tfsdk:"full_refresh_selection"`
	// A list of file paths that identify the tables to update with a full
	// refresh.
	FullRefreshSelectionByPath types.List `tfsdk:"full_refresh_selection_by_path"`
	// Key/value map of parameters to pass to the pipeline execution
	Parameters types.Map `tfsdk:"parameters"`
	// The ID of the pipeline to start an update for.
	PipelineId types.String `tfsdk:"-"`
	// A list of tables to update without fullRefresh. If both refresh_selection
	// and full_refresh_selection are empty, this is a full graph update. Full
	// Refresh on a table means that the states of the table will be reset
	// before the refresh.
	RefreshSelection types.List `tfsdk:"refresh_selection"`
	// A list of file paths that identify the tables to update.
	RefreshSelectionByPath types.List `tfsdk:"refresh_selection_by_path"`
	// A list of repair requests to fix broken destination tables in a CDC
	// managed ingestion pipeline. Each request specifies a repair action and
	// the tables it applies to. When repair requests are specified,
	// `full_refresh` must be false and `full_refresh_selection` must be empty.
	// `refresh_selection` can name tables to refresh or use `"*"` to refresh
	// all tables. Other selection fields must be empty. A table listed in both
	// `refresh_selection` and `tables_to_repair` receives the requested repair.
	RepairRequests types.List `tfsdk:"repair_requests"`
	// A list of predicate overrides for replace_where flows in this update.
	// Only replace_where flows may be specified. Flows not listed use their
	// original predicate.
	ReplaceWhereOverrides types.List `tfsdk:"replace_where_overrides"`
	// A list of flows for which this update should reset the streaming
	// checkpoint. This selection will not clear the data in the flow's target
	// table. Flows in this list may also appear in refresh_selection and
	// full_refresh_selection.
	ResetCheckpointSelection types.List `tfsdk:"reset_checkpoint_selection"`
	// The information about the requested rewind operation. If specified this
	// is a rewind mode update.
	RewindSpec types.List `tfsdk:"rewind_spec"`
	// If true, this is a test-only update: it runs the pipeline's tests and
	// does not update the pipeline's datasets. Requires a triggered pipeline
	// with `testing.sources` declared. A failing test does not stop the other
	// tests. The update is `COMPLETED` if at least one test is collected and no
	// test fails or errors (skipped tests count as collected). Otherwise the
	// update is `FAILED`, including when no tests are collected. Cannot be
	// combined with `full_refresh`, `refresh_selection`,
	// `full_refresh_selection`, `validate_only`, or `explore_only`. Use
	// `test_options.test_selection` to select tests rather than pipeline
	// tables.
	TestOnly types.Bool `tfsdk:"test_only"`
	// Options for selecting the tests that this test-only update runs. Requires
	// `test_only`. When absent, every test in the pipeline's test sources runs.
	TestOptions types.List `tfsdk:"test_options"`
	// If true, this update only validates the correctness of pipeline source
	// code but does not materialize or publish any datasets.
	ValidateOnly types.Bool `tfsdk:"validate_only"`
}

func (to *StartUpdate_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from StartUpdate_SdkV2) {
	if !from.FullRefreshSelection.IsNull() && !from.FullRefreshSelection.IsUnknown() && to.FullRefreshSelection.IsNull() && len(from.FullRefreshSelection.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for FullRefreshSelection, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.FullRefreshSelection = from.FullRefreshSelection
	}
	if !from.FullRefreshSelectionByPath.IsNull() && !from.FullRefreshSelectionByPath.IsUnknown() && to.FullRefreshSelectionByPath.IsNull() && len(from.FullRefreshSelectionByPath.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for FullRefreshSelectionByPath, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.FullRefreshSelectionByPath = from.FullRefreshSelectionByPath
	}
	if !from.Parameters.IsNull() && !from.Parameters.IsUnknown() && to.Parameters.IsNull() && len(from.Parameters.Elements()) == 0 {
		// The default representation of an empty map for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty map for Parameters, and the deserialized field value is Null,
		// set the resulting resource state to the empty map to match the planned value.
		to.Parameters = from.Parameters
	}
	if !from.RefreshSelection.IsNull() && !from.RefreshSelection.IsUnknown() && to.RefreshSelection.IsNull() && len(from.RefreshSelection.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for RefreshSelection, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.RefreshSelection = from.RefreshSelection
	}
	if !from.RefreshSelectionByPath.IsNull() && !from.RefreshSelectionByPath.IsUnknown() && to.RefreshSelectionByPath.IsNull() && len(from.RefreshSelectionByPath.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for RefreshSelectionByPath, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.RefreshSelectionByPath = from.RefreshSelectionByPath
	}
	if !from.RepairRequests.IsNull() && !from.RepairRequests.IsUnknown() && to.RepairRequests.IsNull() && len(from.RepairRequests.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for RepairRequests, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.RepairRequests = from.RepairRequests
	}
	if !from.RepairRequests.IsNull() && !from.RepairRequests.IsUnknown() {
		if toRepairRequests, ok := to.GetRepairRequests(ctx); ok {
			if fromRepairRequests, ok := from.GetRepairRequests(ctx); ok {
				// Recursively sync the fields of each RepairRequests element by position.
				for i := range toRepairRequests {
					if i < len(fromRepairRequests) {
						toRepairRequests[i].SyncFieldsDuringCreateOrUpdate(ctx, fromRepairRequests[i])
					}
				}
				to.SetRepairRequests(ctx, toRepairRequests)
			}
		}
	}
	if !from.ReplaceWhereOverrides.IsNull() && !from.ReplaceWhereOverrides.IsUnknown() && to.ReplaceWhereOverrides.IsNull() && len(from.ReplaceWhereOverrides.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for ReplaceWhereOverrides, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.ReplaceWhereOverrides = from.ReplaceWhereOverrides
	}
	if !from.ReplaceWhereOverrides.IsNull() && !from.ReplaceWhereOverrides.IsUnknown() {
		if toReplaceWhereOverrides, ok := to.GetReplaceWhereOverrides(ctx); ok {
			if fromReplaceWhereOverrides, ok := from.GetReplaceWhereOverrides(ctx); ok {
				// Recursively sync the fields of each ReplaceWhereOverrides element by position.
				for i := range toReplaceWhereOverrides {
					if i < len(fromReplaceWhereOverrides) {
						toReplaceWhereOverrides[i].SyncFieldsDuringCreateOrUpdate(ctx, fromReplaceWhereOverrides[i])
					}
				}
				to.SetReplaceWhereOverrides(ctx, toReplaceWhereOverrides)
			}
		}
	}
	if !from.ResetCheckpointSelection.IsNull() && !from.ResetCheckpointSelection.IsUnknown() && to.ResetCheckpointSelection.IsNull() && len(from.ResetCheckpointSelection.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for ResetCheckpointSelection, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.ResetCheckpointSelection = from.ResetCheckpointSelection
	}
	if !from.RewindSpec.IsNull() && !from.RewindSpec.IsUnknown() {
		if toRewindSpec, ok := to.GetRewindSpec(ctx); ok {
			if fromRewindSpec, ok := from.GetRewindSpec(ctx); ok {
				// Recursively sync the fields of RewindSpec
				toRewindSpec.SyncFieldsDuringCreateOrUpdate(ctx, fromRewindSpec)
				to.SetRewindSpec(ctx, toRewindSpec)
			}
		}
	}
	if !from.TestOptions.IsNull() && !from.TestOptions.IsUnknown() {
		if toTestOptions, ok := to.GetTestOptions(ctx); ok {
			if fromTestOptions, ok := from.GetTestOptions(ctx); ok {
				// Recursively sync the fields of TestOptions
				toTestOptions.SyncFieldsDuringCreateOrUpdate(ctx, fromTestOptions)
				to.SetTestOptions(ctx, toTestOptions)
			}
		}
	}
}

func (to *StartUpdate_SdkV2) SyncFieldsDuringRead(ctx context.Context, from StartUpdate_SdkV2) {
	if !from.FullRefreshSelection.IsNull() && !from.FullRefreshSelection.IsUnknown() && to.FullRefreshSelection.IsNull() && len(from.FullRefreshSelection.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for FullRefreshSelection, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.FullRefreshSelection = from.FullRefreshSelection
	}
	if !from.FullRefreshSelectionByPath.IsNull() && !from.FullRefreshSelectionByPath.IsUnknown() && to.FullRefreshSelectionByPath.IsNull() && len(from.FullRefreshSelectionByPath.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for FullRefreshSelectionByPath, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.FullRefreshSelectionByPath = from.FullRefreshSelectionByPath
	}
	if !from.Parameters.IsNull() && !from.Parameters.IsUnknown() && to.Parameters.IsNull() && len(from.Parameters.Elements()) == 0 {
		// The default representation of an empty map for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty map for Parameters, and the deserialized field value is Null,
		// set the resulting resource state to the empty map to match the planned value.
		to.Parameters = from.Parameters
	}
	if !from.RefreshSelection.IsNull() && !from.RefreshSelection.IsUnknown() && to.RefreshSelection.IsNull() && len(from.RefreshSelection.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for RefreshSelection, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.RefreshSelection = from.RefreshSelection
	}
	if !from.RefreshSelectionByPath.IsNull() && !from.RefreshSelectionByPath.IsUnknown() && to.RefreshSelectionByPath.IsNull() && len(from.RefreshSelectionByPath.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for RefreshSelectionByPath, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.RefreshSelectionByPath = from.RefreshSelectionByPath
	}
	if !from.RepairRequests.IsNull() && !from.RepairRequests.IsUnknown() && to.RepairRequests.IsNull() && len(from.RepairRequests.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for RepairRequests, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.RepairRequests = from.RepairRequests
	}
	if !from.RepairRequests.IsNull() && !from.RepairRequests.IsUnknown() {
		if toRepairRequests, ok := to.GetRepairRequests(ctx); ok {
			if fromRepairRequests, ok := from.GetRepairRequests(ctx); ok {
				for i := range toRepairRequests {
					if i < len(fromRepairRequests) {
						toRepairRequests[i].SyncFieldsDuringRead(ctx, fromRepairRequests[i])
					}
				}
				to.SetRepairRequests(ctx, toRepairRequests)
			}
		}
	}
	if !from.ReplaceWhereOverrides.IsNull() && !from.ReplaceWhereOverrides.IsUnknown() && to.ReplaceWhereOverrides.IsNull() && len(from.ReplaceWhereOverrides.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for ReplaceWhereOverrides, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.ReplaceWhereOverrides = from.ReplaceWhereOverrides
	}
	if !from.ReplaceWhereOverrides.IsNull() && !from.ReplaceWhereOverrides.IsUnknown() {
		if toReplaceWhereOverrides, ok := to.GetReplaceWhereOverrides(ctx); ok {
			if fromReplaceWhereOverrides, ok := from.GetReplaceWhereOverrides(ctx); ok {
				for i := range toReplaceWhereOverrides {
					if i < len(fromReplaceWhereOverrides) {
						toReplaceWhereOverrides[i].SyncFieldsDuringRead(ctx, fromReplaceWhereOverrides[i])
					}
				}
				to.SetReplaceWhereOverrides(ctx, toReplaceWhereOverrides)
			}
		}
	}
	if !from.ResetCheckpointSelection.IsNull() && !from.ResetCheckpointSelection.IsUnknown() && to.ResetCheckpointSelection.IsNull() && len(from.ResetCheckpointSelection.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for ResetCheckpointSelection, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.ResetCheckpointSelection = from.ResetCheckpointSelection
	}
	if !from.RewindSpec.IsNull() && !from.RewindSpec.IsUnknown() {
		if toRewindSpec, ok := to.GetRewindSpec(ctx); ok {
			if fromRewindSpec, ok := from.GetRewindSpec(ctx); ok {
				toRewindSpec.SyncFieldsDuringRead(ctx, fromRewindSpec)
				to.SetRewindSpec(ctx, toRewindSpec)
			}
		}
	}
	if !from.TestOptions.IsNull() && !from.TestOptions.IsUnknown() {
		if toTestOptions, ok := to.GetTestOptions(ctx); ok {
			if fromTestOptions, ok := from.GetTestOptions(ctx); ok {
				toTestOptions.SyncFieldsDuringRead(ctx, fromTestOptions)
				to.SetTestOptions(ctx, toTestOptions)
			}
		}
	}
}

func (m StartUpdate_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["cause"] = attrs["cause"].SetOptional()
	attrs["development"] = attrs["development"].SetOptional()
	attrs["full_refresh"] = attrs["full_refresh"].SetOptional()
	attrs["full_refresh_selection"] = attrs["full_refresh_selection"].SetOptional()
	attrs["full_refresh_selection_by_path"] = attrs["full_refresh_selection_by_path"].SetOptional()
	attrs["parameters"] = attrs["parameters"].SetOptional()
	attrs["refresh_selection"] = attrs["refresh_selection"].SetOptional()
	attrs["refresh_selection_by_path"] = attrs["refresh_selection_by_path"].SetOptional()
	attrs["repair_requests"] = attrs["repair_requests"].SetOptional()
	attrs["replace_where_overrides"] = attrs["replace_where_overrides"].SetOptional()
	attrs["reset_checkpoint_selection"] = attrs["reset_checkpoint_selection"].SetOptional()
	attrs["rewind_spec"] = attrs["rewind_spec"].SetOptional()
	attrs["rewind_spec"] = attrs["rewind_spec"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["test_only"] = attrs["test_only"].SetOptional()
	attrs["test_options"] = attrs["test_options"].SetOptional()
	attrs["test_options"] = attrs["test_options"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["validate_only"] = attrs["validate_only"].SetOptional()
	attrs["pipeline_id"] = attrs["pipeline_id"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in StartUpdate.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m StartUpdate_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"full_refresh_selection":         reflect.TypeFor[types.String](),
		"full_refresh_selection_by_path": reflect.TypeFor[types.String](),
		"parameters":                     reflect.TypeFor[types.String](),
		"refresh_selection":              reflect.TypeFor[types.String](),
		"refresh_selection_by_path":      reflect.TypeFor[types.String](),
		"repair_requests":                reflect.TypeFor[RepairRequest_SdkV2](),
		"replace_where_overrides":        reflect.TypeFor[ReplaceWhereOverride_SdkV2](),
		"reset_checkpoint_selection":     reflect.TypeFor[types.String](),
		"rewind_spec":                    reflect.TypeFor[RewindSpec_SdkV2](),
		"test_options":                   reflect.TypeFor[PipelineTestOptions_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, StartUpdate_SdkV2
// only implements ToObjectValue() and Type().
func (m StartUpdate_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"cause":                          m.Cause,
			"development":                    m.Development,
			"full_refresh":                   m.FullRefresh,
			"full_refresh_selection":         m.FullRefreshSelection,
			"full_refresh_selection_by_path": m.FullRefreshSelectionByPath,
			"parameters":                     m.Parameters,
			"pipeline_id":                    m.PipelineId,
			"refresh_selection":              m.RefreshSelection,
			"refresh_selection_by_path":      m.RefreshSelectionByPath,
			"repair_requests":                m.RepairRequests,
			"replace_where_overrides":        m.ReplaceWhereOverrides,
			"reset_checkpoint_selection":     m.ResetCheckpointSelection,
			"rewind_spec":                    m.RewindSpec,
			"test_only":                      m.TestOnly,
			"test_options":                   m.TestOptions,
			"validate_only":                  m.ValidateOnly,
		})
}

// Type implements basetypes.ObjectValuable.
func (m StartUpdate_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"cause":        types.StringType,
			"development":  types.BoolType,
			"full_refresh": types.BoolType,
			"full_refresh_selection": basetypes.ListType{
				ElemType: types.StringType,
			},
			"full_refresh_selection_by_path": basetypes.ListType{
				ElemType: types.StringType,
			},
			"parameters": basetypes.MapType{
				ElemType: types.StringType,
			},
			"pipeline_id": types.StringType,
			"refresh_selection": basetypes.ListType{
				ElemType: types.StringType,
			},
			"refresh_selection_by_path": basetypes.ListType{
				ElemType: types.StringType,
			},
			"repair_requests": basetypes.ListType{
				ElemType: RepairRequest_SdkV2{}.Type(ctx),
			},
			"replace_where_overrides": basetypes.ListType{
				ElemType: ReplaceWhereOverride_SdkV2{}.Type(ctx),
			},
			"reset_checkpoint_selection": basetypes.ListType{
				ElemType: types.StringType,
			},
			"rewind_spec": basetypes.ListType{
				ElemType: RewindSpec_SdkV2{}.Type(ctx),
			},
			"test_only": types.BoolType,
			"test_options": basetypes.ListType{
				ElemType: PipelineTestOptions_SdkV2{}.Type(ctx),
			},
			"validate_only": types.BoolType,
		},
	}
}

// GetFullRefreshSelection returns the value of the FullRefreshSelection field in StartUpdate_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *StartUpdate_SdkV2) GetFullRefreshSelection(ctx context.Context) ([]types.String, bool) {
	if m.FullRefreshSelection.IsNull() || m.FullRefreshSelection.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.FullRefreshSelection.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetFullRefreshSelection sets the value of the FullRefreshSelection field in StartUpdate_SdkV2.
func (m *StartUpdate_SdkV2) SetFullRefreshSelection(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["full_refresh_selection"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.FullRefreshSelection = types.ListValueMust(t, vs)
}

// GetFullRefreshSelectionByPath returns the value of the FullRefreshSelectionByPath field in StartUpdate_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *StartUpdate_SdkV2) GetFullRefreshSelectionByPath(ctx context.Context) ([]types.String, bool) {
	if m.FullRefreshSelectionByPath.IsNull() || m.FullRefreshSelectionByPath.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.FullRefreshSelectionByPath.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetFullRefreshSelectionByPath sets the value of the FullRefreshSelectionByPath field in StartUpdate_SdkV2.
func (m *StartUpdate_SdkV2) SetFullRefreshSelectionByPath(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["full_refresh_selection_by_path"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.FullRefreshSelectionByPath = types.ListValueMust(t, vs)
}

// GetParameters returns the value of the Parameters field in StartUpdate_SdkV2 as
// a map of string to types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *StartUpdate_SdkV2) GetParameters(ctx context.Context) (map[string]types.String, bool) {
	if m.Parameters.IsNull() || m.Parameters.IsUnknown() {
		return nil, false
	}
	var v map[string]types.String
	d := m.Parameters.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetParameters sets the value of the Parameters field in StartUpdate_SdkV2.
func (m *StartUpdate_SdkV2) SetParameters(ctx context.Context, v map[string]types.String) {
	vs := make(map[string]attr.Value, len(v))
	for k, e := range v {
		vs[k] = e
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["parameters"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Parameters = types.MapValueMust(t, vs)
}

// GetRefreshSelection returns the value of the RefreshSelection field in StartUpdate_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *StartUpdate_SdkV2) GetRefreshSelection(ctx context.Context) ([]types.String, bool) {
	if m.RefreshSelection.IsNull() || m.RefreshSelection.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.RefreshSelection.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetRefreshSelection sets the value of the RefreshSelection field in StartUpdate_SdkV2.
func (m *StartUpdate_SdkV2) SetRefreshSelection(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["refresh_selection"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.RefreshSelection = types.ListValueMust(t, vs)
}

// GetRefreshSelectionByPath returns the value of the RefreshSelectionByPath field in StartUpdate_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *StartUpdate_SdkV2) GetRefreshSelectionByPath(ctx context.Context) ([]types.String, bool) {
	if m.RefreshSelectionByPath.IsNull() || m.RefreshSelectionByPath.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.RefreshSelectionByPath.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetRefreshSelectionByPath sets the value of the RefreshSelectionByPath field in StartUpdate_SdkV2.
func (m *StartUpdate_SdkV2) SetRefreshSelectionByPath(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["refresh_selection_by_path"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.RefreshSelectionByPath = types.ListValueMust(t, vs)
}

// GetRepairRequests returns the value of the RepairRequests field in StartUpdate_SdkV2 as
// a slice of RepairRequest_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *StartUpdate_SdkV2) GetRepairRequests(ctx context.Context) ([]RepairRequest_SdkV2, bool) {
	if m.RepairRequests.IsNull() || m.RepairRequests.IsUnknown() {
		return nil, false
	}
	var v []RepairRequest_SdkV2
	d := m.RepairRequests.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetRepairRequests sets the value of the RepairRequests field in StartUpdate_SdkV2.
func (m *StartUpdate_SdkV2) SetRepairRequests(ctx context.Context, v []RepairRequest_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["repair_requests"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.RepairRequests = types.ListValueMust(t, vs)
}

// GetReplaceWhereOverrides returns the value of the ReplaceWhereOverrides field in StartUpdate_SdkV2 as
// a slice of ReplaceWhereOverride_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *StartUpdate_SdkV2) GetReplaceWhereOverrides(ctx context.Context) ([]ReplaceWhereOverride_SdkV2, bool) {
	if m.ReplaceWhereOverrides.IsNull() || m.ReplaceWhereOverrides.IsUnknown() {
		return nil, false
	}
	var v []ReplaceWhereOverride_SdkV2
	d := m.ReplaceWhereOverrides.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetReplaceWhereOverrides sets the value of the ReplaceWhereOverrides field in StartUpdate_SdkV2.
func (m *StartUpdate_SdkV2) SetReplaceWhereOverrides(ctx context.Context, v []ReplaceWhereOverride_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["replace_where_overrides"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.ReplaceWhereOverrides = types.ListValueMust(t, vs)
}

// GetResetCheckpointSelection returns the value of the ResetCheckpointSelection field in StartUpdate_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *StartUpdate_SdkV2) GetResetCheckpointSelection(ctx context.Context) ([]types.String, bool) {
	if m.ResetCheckpointSelection.IsNull() || m.ResetCheckpointSelection.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.ResetCheckpointSelection.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetResetCheckpointSelection sets the value of the ResetCheckpointSelection field in StartUpdate_SdkV2.
func (m *StartUpdate_SdkV2) SetResetCheckpointSelection(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["reset_checkpoint_selection"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.ResetCheckpointSelection = types.ListValueMust(t, vs)
}

// GetRewindSpec returns the value of the RewindSpec field in StartUpdate_SdkV2 as
// a RewindSpec_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *StartUpdate_SdkV2) GetRewindSpec(ctx context.Context) (RewindSpec_SdkV2, bool) {
	var e RewindSpec_SdkV2
	if m.RewindSpec.IsNull() || m.RewindSpec.IsUnknown() {
		return e, false
	}
	var v []RewindSpec_SdkV2
	d := m.RewindSpec.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetRewindSpec sets the value of the RewindSpec field in StartUpdate_SdkV2.
func (m *StartUpdate_SdkV2) SetRewindSpec(ctx context.Context, v RewindSpec_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["rewind_spec"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.RewindSpec = types.ListValueMust(t, vs)
}

// GetTestOptions returns the value of the TestOptions field in StartUpdate_SdkV2 as
// a PipelineTestOptions_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *StartUpdate_SdkV2) GetTestOptions(ctx context.Context) (PipelineTestOptions_SdkV2, bool) {
	var e PipelineTestOptions_SdkV2
	if m.TestOptions.IsNull() || m.TestOptions.IsUnknown() {
		return e, false
	}
	var v []PipelineTestOptions_SdkV2
	d := m.TestOptions.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetTestOptions sets the value of the TestOptions field in StartUpdate_SdkV2.
func (m *StartUpdate_SdkV2) SetTestOptions(ctx context.Context, v PipelineTestOptions_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["test_options"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.TestOptions = types.ListValueMust(t, vs)
}

type StartUpdateResponse_SdkV2 struct {
	// The ID of the update that was started.
	UpdateId types.String `tfsdk:"update_id"`
}

func (to *StartUpdateResponse_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from StartUpdateResponse_SdkV2) {
}

func (to *StartUpdateResponse_SdkV2) SyncFieldsDuringRead(ctx context.Context, from StartUpdateResponse_SdkV2) {
}

func (m StartUpdateResponse_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["update_id"] = attrs["update_id"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in StartUpdateResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m StartUpdateResponse_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, StartUpdateResponse_SdkV2
// only implements ToObjectValue() and Type().
func (m StartUpdateResponse_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"update_id": m.UpdateId,
		})
}

// Type implements basetypes.ObjectValuable.
func (m StartUpdateResponse_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"update_id": types.StringType,
		},
	}
}

type StopPipelineResponse_SdkV2 struct {
}

func (to *StopPipelineResponse_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from StopPipelineResponse_SdkV2) {
}

func (to *StopPipelineResponse_SdkV2) SyncFieldsDuringRead(ctx context.Context, from StopPipelineResponse_SdkV2) {
}

func (m StopPipelineResponse_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in StopPipelineResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m StopPipelineResponse_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, StopPipelineResponse_SdkV2
// only implements ToObjectValue() and Type().
func (m StopPipelineResponse_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{})
}

// Type implements basetypes.ObjectValuable.
func (m StopPipelineResponse_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{},
	}
}

type StopRequest_SdkV2 struct {
	// The ID of the pipeline to stop.
	PipelineId types.String `tfsdk:"-"`
}

func (to *StopRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from StopRequest_SdkV2) {
}

func (to *StopRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from StopRequest_SdkV2) {
}

func (m StopRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["pipeline_id"] = attrs["pipeline_id"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in StopRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m StopRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, StopRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m StopRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"pipeline_id": m.PipelineId,
		})
}

// Type implements basetypes.ObjectValuable.
func (m StopRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"pipeline_id": types.StringType,
		},
	}
}

type TableSpec_SdkV2 struct {
	// (Optional) Source Specific Connector Options
	ConnectorOptions types.List `tfsdk:"connector_options"`
	// Required. Destination catalog to store table.
	DestinationCatalog types.String `tfsdk:"destination_catalog"`
	// Required. Destination schema to store table.
	DestinationSchema types.String `tfsdk:"destination_schema"`
	// Optional. Destination table name. The pipeline fails if a table with that
	// name already exists. If not set, the source table name is used.
	DestinationTable types.String `tfsdk:"destination_table"`
	// Source catalog name. Might be optional depending on the type of source.
	SourceCatalog types.String `tfsdk:"source_catalog"`
	// Schema name in the source database. Might be optional depending on the
	// type of source.
	SourceSchema types.String `tfsdk:"source_schema"`
	// Table name in the source database. Optional: some source types (for
	// example streaming or message-bus connectors) do not use it, so it may be
	// absent from a pipeline's definition. Clients that assume it is always
	// present should handle its absence.
	SourceTable types.String `tfsdk:"source_table"`
	// Configuration settings to control the ingestion of tables. These settings
	// override the table_configuration defined in the
	// IngestionPipelineDefinition object and the SchemaSpec.
	TableConfiguration types.List `tfsdk:"table_configuration"`
}

func (to *TableSpec_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from TableSpec_SdkV2) {
	if !from.ConnectorOptions.IsNull() && !from.ConnectorOptions.IsUnknown() {
		if toConnectorOptions, ok := to.GetConnectorOptions(ctx); ok {
			if fromConnectorOptions, ok := from.GetConnectorOptions(ctx); ok {
				// Recursively sync the fields of ConnectorOptions
				toConnectorOptions.SyncFieldsDuringCreateOrUpdate(ctx, fromConnectorOptions)
				to.SetConnectorOptions(ctx, toConnectorOptions)
			}
		}
	}
	if !from.TableConfiguration.IsNull() && !from.TableConfiguration.IsUnknown() {
		if toTableConfiguration, ok := to.GetTableConfiguration(ctx); ok {
			if fromTableConfiguration, ok := from.GetTableConfiguration(ctx); ok {
				// Recursively sync the fields of TableConfiguration
				toTableConfiguration.SyncFieldsDuringCreateOrUpdate(ctx, fromTableConfiguration)
				to.SetTableConfiguration(ctx, toTableConfiguration)
			}
		}
	}
}

func (to *TableSpec_SdkV2) SyncFieldsDuringRead(ctx context.Context, from TableSpec_SdkV2) {
	if !from.ConnectorOptions.IsNull() && !from.ConnectorOptions.IsUnknown() {
		if toConnectorOptions, ok := to.GetConnectorOptions(ctx); ok {
			if fromConnectorOptions, ok := from.GetConnectorOptions(ctx); ok {
				toConnectorOptions.SyncFieldsDuringRead(ctx, fromConnectorOptions)
				to.SetConnectorOptions(ctx, toConnectorOptions)
			}
		}
	}
	if !from.TableConfiguration.IsNull() && !from.TableConfiguration.IsUnknown() {
		if toTableConfiguration, ok := to.GetTableConfiguration(ctx); ok {
			if fromTableConfiguration, ok := from.GetTableConfiguration(ctx); ok {
				toTableConfiguration.SyncFieldsDuringRead(ctx, fromTableConfiguration)
				to.SetTableConfiguration(ctx, toTableConfiguration)
			}
		}
	}
}

func (m TableSpec_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["connector_options"] = attrs["connector_options"].SetOptional()
	attrs["connector_options"] = attrs["connector_options"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["destination_catalog"] = attrs["destination_catalog"].SetRequired()
	attrs["destination_schema"] = attrs["destination_schema"].SetRequired()
	attrs["destination_table"] = attrs["destination_table"].SetOptional()
	attrs["source_catalog"] = attrs["source_catalog"].SetOptional()
	attrs["source_schema"] = attrs["source_schema"].SetOptional()
	attrs["source_table"] = attrs["source_table"].SetOptional()
	attrs["table_configuration"] = attrs["table_configuration"].SetOptional()
	attrs["table_configuration"] = attrs["table_configuration"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in TableSpec.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m TableSpec_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"connector_options":   reflect.TypeFor[ConnectorOptions_SdkV2](),
		"table_configuration": reflect.TypeFor[TableSpecificConfig_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, TableSpec_SdkV2
// only implements ToObjectValue() and Type().
func (m TableSpec_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"connector_options":   m.ConnectorOptions,
			"destination_catalog": m.DestinationCatalog,
			"destination_schema":  m.DestinationSchema,
			"destination_table":   m.DestinationTable,
			"source_catalog":      m.SourceCatalog,
			"source_schema":       m.SourceSchema,
			"source_table":        m.SourceTable,
			"table_configuration": m.TableConfiguration,
		})
}

// Type implements basetypes.ObjectValuable.
func (m TableSpec_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"connector_options": basetypes.ListType{
				ElemType: ConnectorOptions_SdkV2{}.Type(ctx),
			},
			"destination_catalog": types.StringType,
			"destination_schema":  types.StringType,
			"destination_table":   types.StringType,
			"source_catalog":      types.StringType,
			"source_schema":       types.StringType,
			"source_table":        types.StringType,
			"table_configuration": basetypes.ListType{
				ElemType: TableSpecificConfig_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetConnectorOptions returns the value of the ConnectorOptions field in TableSpec_SdkV2 as
// a ConnectorOptions_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *TableSpec_SdkV2) GetConnectorOptions(ctx context.Context) (ConnectorOptions_SdkV2, bool) {
	var e ConnectorOptions_SdkV2
	if m.ConnectorOptions.IsNull() || m.ConnectorOptions.IsUnknown() {
		return e, false
	}
	var v []ConnectorOptions_SdkV2
	d := m.ConnectorOptions.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetConnectorOptions sets the value of the ConnectorOptions field in TableSpec_SdkV2.
func (m *TableSpec_SdkV2) SetConnectorOptions(ctx context.Context, v ConnectorOptions_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["connector_options"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.ConnectorOptions = types.ListValueMust(t, vs)
}

// GetTableConfiguration returns the value of the TableConfiguration field in TableSpec_SdkV2 as
// a TableSpecificConfig_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *TableSpec_SdkV2) GetTableConfiguration(ctx context.Context) (TableSpecificConfig_SdkV2, bool) {
	var e TableSpecificConfig_SdkV2
	if m.TableConfiguration.IsNull() || m.TableConfiguration.IsUnknown() {
		return e, false
	}
	var v []TableSpecificConfig_SdkV2
	d := m.TableConfiguration.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetTableConfiguration sets the value of the TableConfiguration field in TableSpec_SdkV2.
func (m *TableSpec_SdkV2) SetTableConfiguration(ctx context.Context, v TableSpecificConfig_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["table_configuration"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.TableConfiguration = types.ListValueMust(t, vs)
}

type TableSpecificConfig_SdkV2 struct {
	// (Optional, Mutable) Policy for auto full refresh, if enabled pipeline
	// will automatically try to fix issues by doing a full refresh on the table
	// in the retry run. auto_full_refresh_policy in table configuration will
	// override the above level auto_full_refresh_policy. For example, {
	// "auto_full_refresh_policy": { "enabled": true, "min_interval_hours": 23,
	// } } If unspecified, auto full refresh is disabled.
	AutoFullRefreshPolicy types.List `tfsdk:"auto_full_refresh_policy"`
	// List of column names to use for clustering the destination table. When
	// specified, the destination Delta table will be clustered by these
	// columns. This can improve query performance when filtering on these
	// columns. Note: clustering_columns in table specific configuration will
	// override the pipeline definition. Note: we can only provide
	// enable_auto_clustering or clustering_columns, added as separate fields as
	// we cannot have repeated field in oneof.
	ClusteringColumns types.List `tfsdk:"clustering_columns"`
	// Whether to enable auto clustering on the destination table. When enabled,
	// Delta will automatically optimize the data layout based on the clustering
	// columns for improved query performance. Note: enable_auto_clustering in
	// table specific configuration will override the pipeline definition. Note:
	// we can only provide enable_auto_clustering or clustering_columns, added
	// as separate fields as we cannot have repeated field in oneof.
	EnableAutoClustering types.Bool `tfsdk:"enable_auto_clustering"`
	// A list of column names to be excluded for the ingestion. When not
	// specified, include_columns fully controls what columns to be ingested.
	// When specified, all other columns including future ones will be
	// automatically included for ingestion. This field in mutually exclusive
	// with `include_columns`.
	ExcludeColumns types.List `tfsdk:"exclude_columns"`
	// A list of column names to be included for the ingestion. When not
	// specified, all columns except ones in exclude_columns will be included.
	// Future columns will be automatically included. When specified, all other
	// future columns will be automatically excluded from ingestion. This field
	// in mutually exclusive with `exclude_columns`.
	IncludeColumns types.List `tfsdk:"include_columns"`
	// The primary key of the table used to apply changes.
	PrimaryKeys types.List `tfsdk:"primary_keys"`

	QueryBasedConnectorConfig types.List `tfsdk:"query_based_connector_config"`
	// (Optional, Immutable) The row filter condition to be applied to the
	// table. It must not contain the WHERE keyword, only the actual filter
	// condition. It must be in DBSQL format.
	RowFilter types.String `tfsdk:"row_filter"`
	// If true, formula fields defined in the table are included in the
	// ingestion. This setting is only valid for the Salesforce connector
	SalesforceIncludeFormulaFields types.Bool `tfsdk:"salesforce_include_formula_fields"`

	ScdType types.String `tfsdk:"scd_type"`
	// The column names specifying the logical order of events in the source
	// data. Spark Declarative Pipelines uses this sequencing to handle change
	// events that arrive out of order.
	SequenceBy types.List `tfsdk:"sequence_by"`
	// (Optional) Name of the struct column added to each ingested record to
	// hold per row source metadata.
	SourceMetadataColumn types.String `tfsdk:"source_metadata_column"`
	// Table properties to set on the destination table. These are key-value
	// pairs that configure various Delta table behaviors or any user defined
	// properties. Example: {"delta.feature.variantType": "supported",
	// "delta.enableTypeWidening": "true"} Note: table_properties in table
	// specific configuration will override the table_properties of the pipeline
	// definition.
	TableProperties types.Map `tfsdk:"table_properties"`
	// (Optional) Additional custom parameters for Workday Report
	WorkdayReportParameters types.List `tfsdk:"workday_report_parameters"`
}

func (to *TableSpecificConfig_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from TableSpecificConfig_SdkV2) {
	if !from.AutoFullRefreshPolicy.IsNull() && !from.AutoFullRefreshPolicy.IsUnknown() {
		if toAutoFullRefreshPolicy, ok := to.GetAutoFullRefreshPolicy(ctx); ok {
			if fromAutoFullRefreshPolicy, ok := from.GetAutoFullRefreshPolicy(ctx); ok {
				// Recursively sync the fields of AutoFullRefreshPolicy
				toAutoFullRefreshPolicy.SyncFieldsDuringCreateOrUpdate(ctx, fromAutoFullRefreshPolicy)
				to.SetAutoFullRefreshPolicy(ctx, toAutoFullRefreshPolicy)
			}
		}
	}
	if !from.ClusteringColumns.IsNull() && !from.ClusteringColumns.IsUnknown() && to.ClusteringColumns.IsNull() && len(from.ClusteringColumns.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for ClusteringColumns, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.ClusteringColumns = from.ClusteringColumns
	}
	if !from.ExcludeColumns.IsNull() && !from.ExcludeColumns.IsUnknown() && to.ExcludeColumns.IsNull() && len(from.ExcludeColumns.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for ExcludeColumns, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.ExcludeColumns = from.ExcludeColumns
	}
	if !from.IncludeColumns.IsNull() && !from.IncludeColumns.IsUnknown() && to.IncludeColumns.IsNull() && len(from.IncludeColumns.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for IncludeColumns, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.IncludeColumns = from.IncludeColumns
	}
	if !from.PrimaryKeys.IsNull() && !from.PrimaryKeys.IsUnknown() && to.PrimaryKeys.IsNull() && len(from.PrimaryKeys.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for PrimaryKeys, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.PrimaryKeys = from.PrimaryKeys
	}
	if !from.QueryBasedConnectorConfig.IsNull() && !from.QueryBasedConnectorConfig.IsUnknown() {
		if toQueryBasedConnectorConfig, ok := to.GetQueryBasedConnectorConfig(ctx); ok {
			if fromQueryBasedConnectorConfig, ok := from.GetQueryBasedConnectorConfig(ctx); ok {
				// Recursively sync the fields of QueryBasedConnectorConfig
				toQueryBasedConnectorConfig.SyncFieldsDuringCreateOrUpdate(ctx, fromQueryBasedConnectorConfig)
				to.SetQueryBasedConnectorConfig(ctx, toQueryBasedConnectorConfig)
			}
		}
	}
	if !from.SequenceBy.IsNull() && !from.SequenceBy.IsUnknown() && to.SequenceBy.IsNull() && len(from.SequenceBy.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for SequenceBy, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.SequenceBy = from.SequenceBy
	}
	if !from.TableProperties.IsNull() && !from.TableProperties.IsUnknown() && to.TableProperties.IsNull() && len(from.TableProperties.Elements()) == 0 {
		// The default representation of an empty map for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty map for TableProperties, and the deserialized field value is Null,
		// set the resulting resource state to the empty map to match the planned value.
		to.TableProperties = from.TableProperties
	}
	if !from.WorkdayReportParameters.IsNull() && !from.WorkdayReportParameters.IsUnknown() {
		if toWorkdayReportParameters, ok := to.GetWorkdayReportParameters(ctx); ok {
			if fromWorkdayReportParameters, ok := from.GetWorkdayReportParameters(ctx); ok {
				// Recursively sync the fields of WorkdayReportParameters
				toWorkdayReportParameters.SyncFieldsDuringCreateOrUpdate(ctx, fromWorkdayReportParameters)
				to.SetWorkdayReportParameters(ctx, toWorkdayReportParameters)
			}
		}
	}
}

func (to *TableSpecificConfig_SdkV2) SyncFieldsDuringRead(ctx context.Context, from TableSpecificConfig_SdkV2) {
	if !from.AutoFullRefreshPolicy.IsNull() && !from.AutoFullRefreshPolicy.IsUnknown() {
		if toAutoFullRefreshPolicy, ok := to.GetAutoFullRefreshPolicy(ctx); ok {
			if fromAutoFullRefreshPolicy, ok := from.GetAutoFullRefreshPolicy(ctx); ok {
				toAutoFullRefreshPolicy.SyncFieldsDuringRead(ctx, fromAutoFullRefreshPolicy)
				to.SetAutoFullRefreshPolicy(ctx, toAutoFullRefreshPolicy)
			}
		}
	}
	if !from.ClusteringColumns.IsNull() && !from.ClusteringColumns.IsUnknown() && to.ClusteringColumns.IsNull() && len(from.ClusteringColumns.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for ClusteringColumns, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.ClusteringColumns = from.ClusteringColumns
	}
	if !from.ExcludeColumns.IsNull() && !from.ExcludeColumns.IsUnknown() && to.ExcludeColumns.IsNull() && len(from.ExcludeColumns.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for ExcludeColumns, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.ExcludeColumns = from.ExcludeColumns
	}
	if !from.IncludeColumns.IsNull() && !from.IncludeColumns.IsUnknown() && to.IncludeColumns.IsNull() && len(from.IncludeColumns.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for IncludeColumns, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.IncludeColumns = from.IncludeColumns
	}
	if !from.PrimaryKeys.IsNull() && !from.PrimaryKeys.IsUnknown() && to.PrimaryKeys.IsNull() && len(from.PrimaryKeys.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for PrimaryKeys, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.PrimaryKeys = from.PrimaryKeys
	}
	if !from.QueryBasedConnectorConfig.IsNull() && !from.QueryBasedConnectorConfig.IsUnknown() {
		if toQueryBasedConnectorConfig, ok := to.GetQueryBasedConnectorConfig(ctx); ok {
			if fromQueryBasedConnectorConfig, ok := from.GetQueryBasedConnectorConfig(ctx); ok {
				toQueryBasedConnectorConfig.SyncFieldsDuringRead(ctx, fromQueryBasedConnectorConfig)
				to.SetQueryBasedConnectorConfig(ctx, toQueryBasedConnectorConfig)
			}
		}
	}
	if !from.SequenceBy.IsNull() && !from.SequenceBy.IsUnknown() && to.SequenceBy.IsNull() && len(from.SequenceBy.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for SequenceBy, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.SequenceBy = from.SequenceBy
	}
	if !from.TableProperties.IsNull() && !from.TableProperties.IsUnknown() && to.TableProperties.IsNull() && len(from.TableProperties.Elements()) == 0 {
		// The default representation of an empty map for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty map for TableProperties, and the deserialized field value is Null,
		// set the resulting resource state to the empty map to match the planned value.
		to.TableProperties = from.TableProperties
	}
	if !from.WorkdayReportParameters.IsNull() && !from.WorkdayReportParameters.IsUnknown() {
		if toWorkdayReportParameters, ok := to.GetWorkdayReportParameters(ctx); ok {
			if fromWorkdayReportParameters, ok := from.GetWorkdayReportParameters(ctx); ok {
				toWorkdayReportParameters.SyncFieldsDuringRead(ctx, fromWorkdayReportParameters)
				to.SetWorkdayReportParameters(ctx, toWorkdayReportParameters)
			}
		}
	}
}

func (m TableSpecificConfig_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["auto_full_refresh_policy"] = attrs["auto_full_refresh_policy"].SetOptional()
	attrs["auto_full_refresh_policy"] = attrs["auto_full_refresh_policy"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["clustering_columns"] = attrs["clustering_columns"].SetOptional()
	attrs["enable_auto_clustering"] = attrs["enable_auto_clustering"].SetOptional()
	attrs["exclude_columns"] = attrs["exclude_columns"].SetOptional()
	attrs["include_columns"] = attrs["include_columns"].SetOptional()
	attrs["primary_keys"] = attrs["primary_keys"].SetOptional()
	attrs["query_based_connector_config"] = attrs["query_based_connector_config"].SetOptional()
	attrs["query_based_connector_config"] = attrs["query_based_connector_config"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["row_filter"] = attrs["row_filter"].SetOptional()
	attrs["salesforce_include_formula_fields"] = attrs["salesforce_include_formula_fields"].SetOptional()
	attrs["scd_type"] = attrs["scd_type"].SetOptional()
	attrs["sequence_by"] = attrs["sequence_by"].SetOptional()
	attrs["source_metadata_column"] = attrs["source_metadata_column"].SetOptional()
	attrs["table_properties"] = attrs["table_properties"].SetOptional()
	attrs["workday_report_parameters"] = attrs["workday_report_parameters"].SetOptional()
	attrs["workday_report_parameters"] = attrs["workday_report_parameters"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in TableSpecificConfig.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m TableSpecificConfig_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"auto_full_refresh_policy":     reflect.TypeFor[AutoFullRefreshPolicy_SdkV2](),
		"clustering_columns":           reflect.TypeFor[types.String](),
		"exclude_columns":              reflect.TypeFor[types.String](),
		"include_columns":              reflect.TypeFor[types.String](),
		"primary_keys":                 reflect.TypeFor[types.String](),
		"query_based_connector_config": reflect.TypeFor[IngestionPipelineDefinitionTableSpecificConfigQueryBasedConnectorConfig_SdkV2](),
		"sequence_by":                  reflect.TypeFor[types.String](),
		"table_properties":             reflect.TypeFor[types.String](),
		"workday_report_parameters":    reflect.TypeFor[IngestionPipelineDefinitionWorkdayReportParameters_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, TableSpecificConfig_SdkV2
// only implements ToObjectValue() and Type().
func (m TableSpecificConfig_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"auto_full_refresh_policy":          m.AutoFullRefreshPolicy,
			"clustering_columns":                m.ClusteringColumns,
			"enable_auto_clustering":            m.EnableAutoClustering,
			"exclude_columns":                   m.ExcludeColumns,
			"include_columns":                   m.IncludeColumns,
			"primary_keys":                      m.PrimaryKeys,
			"query_based_connector_config":      m.QueryBasedConnectorConfig,
			"row_filter":                        m.RowFilter,
			"salesforce_include_formula_fields": m.SalesforceIncludeFormulaFields,
			"scd_type":                          m.ScdType,
			"sequence_by":                       m.SequenceBy,
			"source_metadata_column":            m.SourceMetadataColumn,
			"table_properties":                  m.TableProperties,
			"workday_report_parameters":         m.WorkdayReportParameters,
		})
}

// Type implements basetypes.ObjectValuable.
func (m TableSpecificConfig_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"auto_full_refresh_policy": basetypes.ListType{
				ElemType: AutoFullRefreshPolicy_SdkV2{}.Type(ctx),
			},
			"clustering_columns": basetypes.ListType{
				ElemType: types.StringType,
			},
			"enable_auto_clustering": types.BoolType,
			"exclude_columns": basetypes.ListType{
				ElemType: types.StringType,
			},
			"include_columns": basetypes.ListType{
				ElemType: types.StringType,
			},
			"primary_keys": basetypes.ListType{
				ElemType: types.StringType,
			},
			"query_based_connector_config": basetypes.ListType{
				ElemType: IngestionPipelineDefinitionTableSpecificConfigQueryBasedConnectorConfig_SdkV2{}.Type(ctx),
			},
			"row_filter":                        types.StringType,
			"salesforce_include_formula_fields": types.BoolType,
			"scd_type":                          types.StringType,
			"sequence_by": basetypes.ListType{
				ElemType: types.StringType,
			},
			"source_metadata_column": types.StringType,
			"table_properties": basetypes.MapType{
				ElemType: types.StringType,
			},
			"workday_report_parameters": basetypes.ListType{
				ElemType: IngestionPipelineDefinitionWorkdayReportParameters_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetAutoFullRefreshPolicy returns the value of the AutoFullRefreshPolicy field in TableSpecificConfig_SdkV2 as
// a AutoFullRefreshPolicy_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *TableSpecificConfig_SdkV2) GetAutoFullRefreshPolicy(ctx context.Context) (AutoFullRefreshPolicy_SdkV2, bool) {
	var e AutoFullRefreshPolicy_SdkV2
	if m.AutoFullRefreshPolicy.IsNull() || m.AutoFullRefreshPolicy.IsUnknown() {
		return e, false
	}
	var v []AutoFullRefreshPolicy_SdkV2
	d := m.AutoFullRefreshPolicy.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetAutoFullRefreshPolicy sets the value of the AutoFullRefreshPolicy field in TableSpecificConfig_SdkV2.
func (m *TableSpecificConfig_SdkV2) SetAutoFullRefreshPolicy(ctx context.Context, v AutoFullRefreshPolicy_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["auto_full_refresh_policy"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.AutoFullRefreshPolicy = types.ListValueMust(t, vs)
}

// GetClusteringColumns returns the value of the ClusteringColumns field in TableSpecificConfig_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *TableSpecificConfig_SdkV2) GetClusteringColumns(ctx context.Context) ([]types.String, bool) {
	if m.ClusteringColumns.IsNull() || m.ClusteringColumns.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.ClusteringColumns.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetClusteringColumns sets the value of the ClusteringColumns field in TableSpecificConfig_SdkV2.
func (m *TableSpecificConfig_SdkV2) SetClusteringColumns(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["clustering_columns"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.ClusteringColumns = types.ListValueMust(t, vs)
}

// GetExcludeColumns returns the value of the ExcludeColumns field in TableSpecificConfig_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *TableSpecificConfig_SdkV2) GetExcludeColumns(ctx context.Context) ([]types.String, bool) {
	if m.ExcludeColumns.IsNull() || m.ExcludeColumns.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.ExcludeColumns.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetExcludeColumns sets the value of the ExcludeColumns field in TableSpecificConfig_SdkV2.
func (m *TableSpecificConfig_SdkV2) SetExcludeColumns(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["exclude_columns"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.ExcludeColumns = types.ListValueMust(t, vs)
}

// GetIncludeColumns returns the value of the IncludeColumns field in TableSpecificConfig_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *TableSpecificConfig_SdkV2) GetIncludeColumns(ctx context.Context) ([]types.String, bool) {
	if m.IncludeColumns.IsNull() || m.IncludeColumns.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.IncludeColumns.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetIncludeColumns sets the value of the IncludeColumns field in TableSpecificConfig_SdkV2.
func (m *TableSpecificConfig_SdkV2) SetIncludeColumns(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["include_columns"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.IncludeColumns = types.ListValueMust(t, vs)
}

// GetPrimaryKeys returns the value of the PrimaryKeys field in TableSpecificConfig_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *TableSpecificConfig_SdkV2) GetPrimaryKeys(ctx context.Context) ([]types.String, bool) {
	if m.PrimaryKeys.IsNull() || m.PrimaryKeys.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.PrimaryKeys.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetPrimaryKeys sets the value of the PrimaryKeys field in TableSpecificConfig_SdkV2.
func (m *TableSpecificConfig_SdkV2) SetPrimaryKeys(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["primary_keys"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.PrimaryKeys = types.ListValueMust(t, vs)
}

// GetQueryBasedConnectorConfig returns the value of the QueryBasedConnectorConfig field in TableSpecificConfig_SdkV2 as
// a IngestionPipelineDefinitionTableSpecificConfigQueryBasedConnectorConfig_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *TableSpecificConfig_SdkV2) GetQueryBasedConnectorConfig(ctx context.Context) (IngestionPipelineDefinitionTableSpecificConfigQueryBasedConnectorConfig_SdkV2, bool) {
	var e IngestionPipelineDefinitionTableSpecificConfigQueryBasedConnectorConfig_SdkV2
	if m.QueryBasedConnectorConfig.IsNull() || m.QueryBasedConnectorConfig.IsUnknown() {
		return e, false
	}
	var v []IngestionPipelineDefinitionTableSpecificConfigQueryBasedConnectorConfig_SdkV2
	d := m.QueryBasedConnectorConfig.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetQueryBasedConnectorConfig sets the value of the QueryBasedConnectorConfig field in TableSpecificConfig_SdkV2.
func (m *TableSpecificConfig_SdkV2) SetQueryBasedConnectorConfig(ctx context.Context, v IngestionPipelineDefinitionTableSpecificConfigQueryBasedConnectorConfig_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["query_based_connector_config"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.QueryBasedConnectorConfig = types.ListValueMust(t, vs)
}

// GetSequenceBy returns the value of the SequenceBy field in TableSpecificConfig_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *TableSpecificConfig_SdkV2) GetSequenceBy(ctx context.Context) ([]types.String, bool) {
	if m.SequenceBy.IsNull() || m.SequenceBy.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.SequenceBy.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetSequenceBy sets the value of the SequenceBy field in TableSpecificConfig_SdkV2.
func (m *TableSpecificConfig_SdkV2) SetSequenceBy(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["sequence_by"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.SequenceBy = types.ListValueMust(t, vs)
}

// GetTableProperties returns the value of the TableProperties field in TableSpecificConfig_SdkV2 as
// a map of string to types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *TableSpecificConfig_SdkV2) GetTableProperties(ctx context.Context) (map[string]types.String, bool) {
	if m.TableProperties.IsNull() || m.TableProperties.IsUnknown() {
		return nil, false
	}
	var v map[string]types.String
	d := m.TableProperties.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetTableProperties sets the value of the TableProperties field in TableSpecificConfig_SdkV2.
func (m *TableSpecificConfig_SdkV2) SetTableProperties(ctx context.Context, v map[string]types.String) {
	vs := make(map[string]attr.Value, len(v))
	for k, e := range v {
		vs[k] = e
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["table_properties"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.TableProperties = types.MapValueMust(t, vs)
}

// GetWorkdayReportParameters returns the value of the WorkdayReportParameters field in TableSpecificConfig_SdkV2 as
// a IngestionPipelineDefinitionWorkdayReportParameters_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *TableSpecificConfig_SdkV2) GetWorkdayReportParameters(ctx context.Context) (IngestionPipelineDefinitionWorkdayReportParameters_SdkV2, bool) {
	var e IngestionPipelineDefinitionWorkdayReportParameters_SdkV2
	if m.WorkdayReportParameters.IsNull() || m.WorkdayReportParameters.IsUnknown() {
		return e, false
	}
	var v []IngestionPipelineDefinitionWorkdayReportParameters_SdkV2
	d := m.WorkdayReportParameters.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetWorkdayReportParameters sets the value of the WorkdayReportParameters field in TableSpecificConfig_SdkV2.
func (m *TableSpecificConfig_SdkV2) SetWorkdayReportParameters(ctx context.Context, v IngestionPipelineDefinitionWorkdayReportParameters_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["workday_report_parameters"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.WorkdayReportParameters = types.ListValueMust(t, vs)
}

// TikTok Ads specific options for ingestion
type TikTokAdsOptions_SdkV2 struct {
	// (Optional) Custom report definition. When set, the table is treated as a
	// user-defined TikTok Ads custom report: the connector synthesizes a report
	// request from the dimensions, metrics, report type, and data level
	// specified here. Supersedes the deprecated top-level
	// dimensions/metrics/report_type/ data_level/query_lifetime fields above.
	CustomReportOptions types.List `tfsdk:"custom_report_options"`
	// Deprecated. Use custom_report_options.data_level instead.
	DataLevel types.String `tfsdk:"data_level"`
	// Deprecated. Use custom_report_options.dimensions instead.
	Dimensions types.List `tfsdk:"dimensions"`
	// (Optional) Number of days to look back for report tables during
	// incremental sync to capture late-arriving conversions and attribution
	// data.
	LookbackWindowDays types.Int64 `tfsdk:"lookback_window_days"`
	// Deprecated. Use custom_report_options.metrics instead.
	Metrics types.List `tfsdk:"metrics"`
	// Deprecated. Use custom_report_options.query_lifetime instead.
	QueryLifetime types.Bool `tfsdk:"query_lifetime"`
	// Deprecated. Use custom_report_options.report_type instead.
	ReportType types.String `tfsdk:"report_type"`
	// (Optional) Start date for the initial sync of report tables in YYYY-MM-DD
	// format. This determines the earliest date from which to sync historical
	// data.
	SyncStartDate types.String `tfsdk:"sync_start_date"`
}

func (to *TikTokAdsOptions_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from TikTokAdsOptions_SdkV2) {
	if !from.CustomReportOptions.IsNull() && !from.CustomReportOptions.IsUnknown() {
		if toCustomReportOptions, ok := to.GetCustomReportOptions(ctx); ok {
			if fromCustomReportOptions, ok := from.GetCustomReportOptions(ctx); ok {
				// Recursively sync the fields of CustomReportOptions
				toCustomReportOptions.SyncFieldsDuringCreateOrUpdate(ctx, fromCustomReportOptions)
				to.SetCustomReportOptions(ctx, toCustomReportOptions)
			}
		}
	}
	if !from.Dimensions.IsNull() && !from.Dimensions.IsUnknown() && to.Dimensions.IsNull() && len(from.Dimensions.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Dimensions, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Dimensions = from.Dimensions
	}
	if !from.Metrics.IsNull() && !from.Metrics.IsUnknown() && to.Metrics.IsNull() && len(from.Metrics.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Metrics, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Metrics = from.Metrics
	}
}

func (to *TikTokAdsOptions_SdkV2) SyncFieldsDuringRead(ctx context.Context, from TikTokAdsOptions_SdkV2) {
	if !from.CustomReportOptions.IsNull() && !from.CustomReportOptions.IsUnknown() {
		if toCustomReportOptions, ok := to.GetCustomReportOptions(ctx); ok {
			if fromCustomReportOptions, ok := from.GetCustomReportOptions(ctx); ok {
				toCustomReportOptions.SyncFieldsDuringRead(ctx, fromCustomReportOptions)
				to.SetCustomReportOptions(ctx, toCustomReportOptions)
			}
		}
	}
	if !from.Dimensions.IsNull() && !from.Dimensions.IsUnknown() && to.Dimensions.IsNull() && len(from.Dimensions.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Dimensions, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Dimensions = from.Dimensions
	}
	if !from.Metrics.IsNull() && !from.Metrics.IsUnknown() && to.Metrics.IsNull() && len(from.Metrics.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Metrics, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Metrics = from.Metrics
	}
}

func (m TikTokAdsOptions_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["custom_report_options"] = attrs["custom_report_options"].SetOptional()
	attrs["custom_report_options"] = attrs["custom_report_options"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["data_level"] = attrs["data_level"].SetOptional()
	attrs["dimensions"] = attrs["dimensions"].SetOptional()
	attrs["lookback_window_days"] = attrs["lookback_window_days"].SetOptional()
	attrs["metrics"] = attrs["metrics"].SetOptional()
	attrs["query_lifetime"] = attrs["query_lifetime"].SetOptional()
	attrs["report_type"] = attrs["report_type"].SetOptional()
	attrs["sync_start_date"] = attrs["sync_start_date"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in TikTokAdsOptions.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m TikTokAdsOptions_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"custom_report_options": reflect.TypeFor[TikTokAdsOptionsTikTokAdsCustomReportOptions_SdkV2](),
		"dimensions":            reflect.TypeFor[types.String](),
		"metrics":               reflect.TypeFor[types.String](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, TikTokAdsOptions_SdkV2
// only implements ToObjectValue() and Type().
func (m TikTokAdsOptions_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"custom_report_options": m.CustomReportOptions,
			"data_level":            m.DataLevel,
			"dimensions":            m.Dimensions,
			"lookback_window_days":  m.LookbackWindowDays,
			"metrics":               m.Metrics,
			"query_lifetime":        m.QueryLifetime,
			"report_type":           m.ReportType,
			"sync_start_date":       m.SyncStartDate,
		})
}

// Type implements basetypes.ObjectValuable.
func (m TikTokAdsOptions_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"custom_report_options": basetypes.ListType{
				ElemType: TikTokAdsOptionsTikTokAdsCustomReportOptions_SdkV2{}.Type(ctx),
			},
			"data_level": types.StringType,
			"dimensions": basetypes.ListType{
				ElemType: types.StringType,
			},
			"lookback_window_days": types.Int64Type,
			"metrics": basetypes.ListType{
				ElemType: types.StringType,
			},
			"query_lifetime":  types.BoolType,
			"report_type":     types.StringType,
			"sync_start_date": types.StringType,
		},
	}
}

// GetCustomReportOptions returns the value of the CustomReportOptions field in TikTokAdsOptions_SdkV2 as
// a TikTokAdsOptionsTikTokAdsCustomReportOptions_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *TikTokAdsOptions_SdkV2) GetCustomReportOptions(ctx context.Context) (TikTokAdsOptionsTikTokAdsCustomReportOptions_SdkV2, bool) {
	var e TikTokAdsOptionsTikTokAdsCustomReportOptions_SdkV2
	if m.CustomReportOptions.IsNull() || m.CustomReportOptions.IsUnknown() {
		return e, false
	}
	var v []TikTokAdsOptionsTikTokAdsCustomReportOptions_SdkV2
	d := m.CustomReportOptions.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetCustomReportOptions sets the value of the CustomReportOptions field in TikTokAdsOptions_SdkV2.
func (m *TikTokAdsOptions_SdkV2) SetCustomReportOptions(ctx context.Context, v TikTokAdsOptionsTikTokAdsCustomReportOptions_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["custom_report_options"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.CustomReportOptions = types.ListValueMust(t, vs)
}

// GetDimensions returns the value of the Dimensions field in TikTokAdsOptions_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *TikTokAdsOptions_SdkV2) GetDimensions(ctx context.Context) ([]types.String, bool) {
	if m.Dimensions.IsNull() || m.Dimensions.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.Dimensions.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetDimensions sets the value of the Dimensions field in TikTokAdsOptions_SdkV2.
func (m *TikTokAdsOptions_SdkV2) SetDimensions(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["dimensions"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Dimensions = types.ListValueMust(t, vs)
}

// GetMetrics returns the value of the Metrics field in TikTokAdsOptions_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *TikTokAdsOptions_SdkV2) GetMetrics(ctx context.Context) ([]types.String, bool) {
	if m.Metrics.IsNull() || m.Metrics.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.Metrics.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetMetrics sets the value of the Metrics field in TikTokAdsOptions_SdkV2.
func (m *TikTokAdsOptions_SdkV2) SetMetrics(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["metrics"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Metrics = types.ListValueMust(t, vs)
}

// User-defined custom report for the TikTok Ads connector. Groups the
// dimensions + metrics + report type + data level that define a TikTok Ads
// custom report request.
type TikTokAdsOptionsTikTokAdsCustomReportOptions_SdkV2 struct {
	// (Optional) Data level for the report. If not specified, defaults to
	// AUCTION_CAMPAIGN.
	DataLevel types.String `tfsdk:"data_level"`
	// (Optional) Dimensions to include in the report (e.g. "campaign_id",
	// "adgroup_id", "ad_id", "stat_time_day", "stat_time_hour").
	Dimensions types.List `tfsdk:"dimensions"`
	// (Optional) Metrics to include in the report (e.g. "spend", "impressions",
	// "clicks", "conversion", "cpc").
	Metrics types.List `tfsdk:"metrics"`
	// (Optional) Whether to request lifetime metrics (all-time aggregated
	// data). When true, the report returns all-time data. If not specified,
	// defaults to false.
	QueryLifetime types.Bool `tfsdk:"query_lifetime"`
	// (Optional) Report type for the TikTok Ads API. If not specified, defaults
	// to BASIC.
	ReportType types.String `tfsdk:"report_type"`
}

func (to *TikTokAdsOptionsTikTokAdsCustomReportOptions_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from TikTokAdsOptionsTikTokAdsCustomReportOptions_SdkV2) {
	if !from.Dimensions.IsNull() && !from.Dimensions.IsUnknown() && to.Dimensions.IsNull() && len(from.Dimensions.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Dimensions, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Dimensions = from.Dimensions
	}
	if !from.Metrics.IsNull() && !from.Metrics.IsUnknown() && to.Metrics.IsNull() && len(from.Metrics.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Metrics, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Metrics = from.Metrics
	}
}

func (to *TikTokAdsOptionsTikTokAdsCustomReportOptions_SdkV2) SyncFieldsDuringRead(ctx context.Context, from TikTokAdsOptionsTikTokAdsCustomReportOptions_SdkV2) {
	if !from.Dimensions.IsNull() && !from.Dimensions.IsUnknown() && to.Dimensions.IsNull() && len(from.Dimensions.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Dimensions, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Dimensions = from.Dimensions
	}
	if !from.Metrics.IsNull() && !from.Metrics.IsUnknown() && to.Metrics.IsNull() && len(from.Metrics.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Metrics, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Metrics = from.Metrics
	}
}

func (m TikTokAdsOptionsTikTokAdsCustomReportOptions_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["data_level"] = attrs["data_level"].SetOptional()
	attrs["dimensions"] = attrs["dimensions"].SetOptional()
	attrs["metrics"] = attrs["metrics"].SetOptional()
	attrs["query_lifetime"] = attrs["query_lifetime"].SetOptional()
	attrs["report_type"] = attrs["report_type"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in TikTokAdsOptionsTikTokAdsCustomReportOptions.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m TikTokAdsOptionsTikTokAdsCustomReportOptions_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"dimensions": reflect.TypeFor[types.String](),
		"metrics":    reflect.TypeFor[types.String](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, TikTokAdsOptionsTikTokAdsCustomReportOptions_SdkV2
// only implements ToObjectValue() and Type().
func (m TikTokAdsOptionsTikTokAdsCustomReportOptions_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"data_level":     m.DataLevel,
			"dimensions":     m.Dimensions,
			"metrics":        m.Metrics,
			"query_lifetime": m.QueryLifetime,
			"report_type":    m.ReportType,
		})
}

// Type implements basetypes.ObjectValuable.
func (m TikTokAdsOptionsTikTokAdsCustomReportOptions_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"data_level": types.StringType,
			"dimensions": basetypes.ListType{
				ElemType: types.StringType,
			},
			"metrics": basetypes.ListType{
				ElemType: types.StringType,
			},
			"query_lifetime": types.BoolType,
			"report_type":    types.StringType,
		},
	}
}

// GetDimensions returns the value of the Dimensions field in TikTokAdsOptionsTikTokAdsCustomReportOptions_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *TikTokAdsOptionsTikTokAdsCustomReportOptions_SdkV2) GetDimensions(ctx context.Context) ([]types.String, bool) {
	if m.Dimensions.IsNull() || m.Dimensions.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.Dimensions.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetDimensions sets the value of the Dimensions field in TikTokAdsOptionsTikTokAdsCustomReportOptions_SdkV2.
func (m *TikTokAdsOptionsTikTokAdsCustomReportOptions_SdkV2) SetDimensions(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["dimensions"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Dimensions = types.ListValueMust(t, vs)
}

// GetMetrics returns the value of the Metrics field in TikTokAdsOptionsTikTokAdsCustomReportOptions_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *TikTokAdsOptionsTikTokAdsCustomReportOptions_SdkV2) GetMetrics(ctx context.Context) ([]types.String, bool) {
	if m.Metrics.IsNull() || m.Metrics.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.Metrics.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetMetrics sets the value of the Metrics field in TikTokAdsOptionsTikTokAdsCustomReportOptions_SdkV2.
func (m *TikTokAdsOptionsTikTokAdsCustomReportOptions_SdkV2) SetMetrics(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["metrics"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Metrics = types.ListValueMust(t, vs)
}

// One step that transforms a column: either decodes data into structured data
// (`format`) or reshapes an already-decoded column (`operation`).
type Transformer_SdkV2 struct {
	AvroOptions types.List `tfsdk:"avro_options"`
	// The format to decode the input column from.
	Format types.String `tfsdk:"format"`
	// Optional input column to transform. When set, the transformer reads from
	// this column instead of the default source column.
	InputColumn types.String `tfsdk:"input_column"`

	JsonOptions types.List `tfsdk:"json_options"`
	// Optional output column name. When set, the transformed result is written
	// to this column instead of replacing the input column.
	OutputColumn types.String `tfsdk:"output_column"`

	ProtobufOptions types.List `tfsdk:"protobuf_options"`
}

func (to *Transformer_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from Transformer_SdkV2) {
	if !from.AvroOptions.IsNull() && !from.AvroOptions.IsUnknown() {
		if toAvroOptions, ok := to.GetAvroOptions(ctx); ok {
			if fromAvroOptions, ok := from.GetAvroOptions(ctx); ok {
				// Recursively sync the fields of AvroOptions
				toAvroOptions.SyncFieldsDuringCreateOrUpdate(ctx, fromAvroOptions)
				to.SetAvroOptions(ctx, toAvroOptions)
			}
		}
	}
	if !from.JsonOptions.IsNull() && !from.JsonOptions.IsUnknown() {
		if toJsonOptions, ok := to.GetJsonOptions(ctx); ok {
			if fromJsonOptions, ok := from.GetJsonOptions(ctx); ok {
				// Recursively sync the fields of JsonOptions
				toJsonOptions.SyncFieldsDuringCreateOrUpdate(ctx, fromJsonOptions)
				to.SetJsonOptions(ctx, toJsonOptions)
			}
		}
	}
	if !from.ProtobufOptions.IsNull() && !from.ProtobufOptions.IsUnknown() {
		if toProtobufOptions, ok := to.GetProtobufOptions(ctx); ok {
			if fromProtobufOptions, ok := from.GetProtobufOptions(ctx); ok {
				// Recursively sync the fields of ProtobufOptions
				toProtobufOptions.SyncFieldsDuringCreateOrUpdate(ctx, fromProtobufOptions)
				to.SetProtobufOptions(ctx, toProtobufOptions)
			}
		}
	}
}

func (to *Transformer_SdkV2) SyncFieldsDuringRead(ctx context.Context, from Transformer_SdkV2) {
	if !from.AvroOptions.IsNull() && !from.AvroOptions.IsUnknown() {
		if toAvroOptions, ok := to.GetAvroOptions(ctx); ok {
			if fromAvroOptions, ok := from.GetAvroOptions(ctx); ok {
				toAvroOptions.SyncFieldsDuringRead(ctx, fromAvroOptions)
				to.SetAvroOptions(ctx, toAvroOptions)
			}
		}
	}
	if !from.JsonOptions.IsNull() && !from.JsonOptions.IsUnknown() {
		if toJsonOptions, ok := to.GetJsonOptions(ctx); ok {
			if fromJsonOptions, ok := from.GetJsonOptions(ctx); ok {
				toJsonOptions.SyncFieldsDuringRead(ctx, fromJsonOptions)
				to.SetJsonOptions(ctx, toJsonOptions)
			}
		}
	}
	if !from.ProtobufOptions.IsNull() && !from.ProtobufOptions.IsUnknown() {
		if toProtobufOptions, ok := to.GetProtobufOptions(ctx); ok {
			if fromProtobufOptions, ok := from.GetProtobufOptions(ctx); ok {
				toProtobufOptions.SyncFieldsDuringRead(ctx, fromProtobufOptions)
				to.SetProtobufOptions(ctx, toProtobufOptions)
			}
		}
	}
}

func (m Transformer_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["avro_options"] = attrs["avro_options"].SetOptional()
	attrs["avro_options"] = attrs["avro_options"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["format"] = attrs["format"].SetOptional()
	attrs["input_column"] = attrs["input_column"].SetOptional()
	attrs["json_options"] = attrs["json_options"].SetOptional()
	attrs["json_options"] = attrs["json_options"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["output_column"] = attrs["output_column"].SetOptional()
	attrs["protobuf_options"] = attrs["protobuf_options"].SetOptional()
	attrs["protobuf_options"] = attrs["protobuf_options"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in Transformer.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m Transformer_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"avro_options":     reflect.TypeFor[AvroTransformerOptions_SdkV2](),
		"json_options":     reflect.TypeFor[JsonTransformerOptions_SdkV2](),
		"protobuf_options": reflect.TypeFor[ProtobufTransformerOptions_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, Transformer_SdkV2
// only implements ToObjectValue() and Type().
func (m Transformer_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"avro_options":     m.AvroOptions,
			"format":           m.Format,
			"input_column":     m.InputColumn,
			"json_options":     m.JsonOptions,
			"output_column":    m.OutputColumn,
			"protobuf_options": m.ProtobufOptions,
		})
}

// Type implements basetypes.ObjectValuable.
func (m Transformer_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"avro_options": basetypes.ListType{
				ElemType: AvroTransformerOptions_SdkV2{}.Type(ctx),
			},
			"format":       types.StringType,
			"input_column": types.StringType,
			"json_options": basetypes.ListType{
				ElemType: JsonTransformerOptions_SdkV2{}.Type(ctx),
			},
			"output_column": types.StringType,
			"protobuf_options": basetypes.ListType{
				ElemType: ProtobufTransformerOptions_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetAvroOptions returns the value of the AvroOptions field in Transformer_SdkV2 as
// a AvroTransformerOptions_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *Transformer_SdkV2) GetAvroOptions(ctx context.Context) (AvroTransformerOptions_SdkV2, bool) {
	var e AvroTransformerOptions_SdkV2
	if m.AvroOptions.IsNull() || m.AvroOptions.IsUnknown() {
		return e, false
	}
	var v []AvroTransformerOptions_SdkV2
	d := m.AvroOptions.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetAvroOptions sets the value of the AvroOptions field in Transformer_SdkV2.
func (m *Transformer_SdkV2) SetAvroOptions(ctx context.Context, v AvroTransformerOptions_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["avro_options"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.AvroOptions = types.ListValueMust(t, vs)
}

// GetJsonOptions returns the value of the JsonOptions field in Transformer_SdkV2 as
// a JsonTransformerOptions_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *Transformer_SdkV2) GetJsonOptions(ctx context.Context) (JsonTransformerOptions_SdkV2, bool) {
	var e JsonTransformerOptions_SdkV2
	if m.JsonOptions.IsNull() || m.JsonOptions.IsUnknown() {
		return e, false
	}
	var v []JsonTransformerOptions_SdkV2
	d := m.JsonOptions.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetJsonOptions sets the value of the JsonOptions field in Transformer_SdkV2.
func (m *Transformer_SdkV2) SetJsonOptions(ctx context.Context, v JsonTransformerOptions_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["json_options"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.JsonOptions = types.ListValueMust(t, vs)
}

// GetProtobufOptions returns the value of the ProtobufOptions field in Transformer_SdkV2 as
// a ProtobufTransformerOptions_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *Transformer_SdkV2) GetProtobufOptions(ctx context.Context) (ProtobufTransformerOptions_SdkV2, bool) {
	var e ProtobufTransformerOptions_SdkV2
	if m.ProtobufOptions.IsNull() || m.ProtobufOptions.IsUnknown() {
		return e, false
	}
	var v []ProtobufTransformerOptions_SdkV2
	d := m.ProtobufOptions.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetProtobufOptions sets the value of the ProtobufOptions field in Transformer_SdkV2.
func (m *Transformer_SdkV2) SetProtobufOptions(ctx context.Context, v ProtobufTransformerOptions_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["protobuf_options"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.ProtobufOptions = types.ListValueMust(t, vs)
}

// Information about truncations applied to this event.
type Truncation_SdkV2 struct {
	// List of fields that were truncated from this event. If empty or absent,
	// no truncation occurred.
	TruncatedFields types.List `tfsdk:"truncated_fields"`
}

func (to *Truncation_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from Truncation_SdkV2) {
	if !from.TruncatedFields.IsNull() && !from.TruncatedFields.IsUnknown() && to.TruncatedFields.IsNull() && len(from.TruncatedFields.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for TruncatedFields, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.TruncatedFields = from.TruncatedFields
	}
	if !from.TruncatedFields.IsNull() && !from.TruncatedFields.IsUnknown() {
		if toTruncatedFields, ok := to.GetTruncatedFields(ctx); ok {
			if fromTruncatedFields, ok := from.GetTruncatedFields(ctx); ok {
				// Recursively sync the fields of each TruncatedFields element by position.
				for i := range toTruncatedFields {
					if i < len(fromTruncatedFields) {
						toTruncatedFields[i].SyncFieldsDuringCreateOrUpdate(ctx, fromTruncatedFields[i])
					}
				}
				to.SetTruncatedFields(ctx, toTruncatedFields)
			}
		}
	}
}

func (to *Truncation_SdkV2) SyncFieldsDuringRead(ctx context.Context, from Truncation_SdkV2) {
	if !from.TruncatedFields.IsNull() && !from.TruncatedFields.IsUnknown() && to.TruncatedFields.IsNull() && len(from.TruncatedFields.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for TruncatedFields, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.TruncatedFields = from.TruncatedFields
	}
	if !from.TruncatedFields.IsNull() && !from.TruncatedFields.IsUnknown() {
		if toTruncatedFields, ok := to.GetTruncatedFields(ctx); ok {
			if fromTruncatedFields, ok := from.GetTruncatedFields(ctx); ok {
				for i := range toTruncatedFields {
					if i < len(fromTruncatedFields) {
						toTruncatedFields[i].SyncFieldsDuringRead(ctx, fromTruncatedFields[i])
					}
				}
				to.SetTruncatedFields(ctx, toTruncatedFields)
			}
		}
	}
}

func (m Truncation_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["truncated_fields"] = attrs["truncated_fields"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in Truncation.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m Truncation_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"truncated_fields": reflect.TypeFor[TruncationTruncationDetail_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, Truncation_SdkV2
// only implements ToObjectValue() and Type().
func (m Truncation_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"truncated_fields": m.TruncatedFields,
		})
}

// Type implements basetypes.ObjectValuable.
func (m Truncation_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"truncated_fields": basetypes.ListType{
				ElemType: TruncationTruncationDetail_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetTruncatedFields returns the value of the TruncatedFields field in Truncation_SdkV2 as
// a slice of TruncationTruncationDetail_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *Truncation_SdkV2) GetTruncatedFields(ctx context.Context) ([]TruncationTruncationDetail_SdkV2, bool) {
	if m.TruncatedFields.IsNull() || m.TruncatedFields.IsUnknown() {
		return nil, false
	}
	var v []TruncationTruncationDetail_SdkV2
	d := m.TruncatedFields.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetTruncatedFields sets the value of the TruncatedFields field in Truncation_SdkV2.
func (m *Truncation_SdkV2) SetTruncatedFields(ctx context.Context, v []TruncationTruncationDetail_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["truncated_fields"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.TruncatedFields = types.ListValueMust(t, vs)
}

// Details about a specific field that was truncated.
type TruncationTruncationDetail_SdkV2 struct {
	// The name of the truncated field (e.g., "error"). Corresponds to field
	// names in PipelineEvent.
	FieldName types.String `tfsdk:"field_name"`
}

func (to *TruncationTruncationDetail_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from TruncationTruncationDetail_SdkV2) {
}

func (to *TruncationTruncationDetail_SdkV2) SyncFieldsDuringRead(ctx context.Context, from TruncationTruncationDetail_SdkV2) {
}

func (m TruncationTruncationDetail_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["field_name"] = attrs["field_name"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in TruncationTruncationDetail.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m TruncationTruncationDetail_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, TruncationTruncationDetail_SdkV2
// only implements ToObjectValue() and Type().
func (m TruncationTruncationDetail_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"field_name": m.FieldName,
		})
}

// Type implements basetypes.ObjectValuable.
func (m TruncationTruncationDetail_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"field_name": types.StringType,
		},
	}
}

type UpdateInfo_SdkV2 struct {
	// What triggered this update.
	Cause types.String `tfsdk:"cause"`
	// The ID of the cluster that the update is running on.
	ClusterId types.String `tfsdk:"cluster_id"`
	// The pipeline configuration with system defaults applied where unspecified
	// by the user. Not returned by ListUpdates.
	Config types.List `tfsdk:"config"`
	// The time when this update was created.
	CreationTime types.Int64 `tfsdk:"creation_time"`
	// If true, this update will reset all tables before running.
	FullRefresh types.Bool `tfsdk:"full_refresh"`
	// A list of tables to update with fullRefresh. If both refresh_selection
	// and full_refresh_selection are empty, this is a full graph update. Full
	// Refresh on a table means that the states of the table will be reset
	// before the refresh.
	FullRefreshSelection types.List `tfsdk:"full_refresh_selection"`
	// A list of file paths that identify the tables to update with a full
	// refresh.
	FullRefreshSelectionByPath types.List `tfsdk:"full_refresh_selection_by_path"`
	// Indicates whether the update is either part of a continuous job run, or
	// running in legacy continuous pipeline mode. Returned only for GetUpdate;
	// not populated in ListUpdates responses.
	Mode types.String `tfsdk:"mode"`
	// Key/value map of parameters used to initiate the update
	Parameters types.Map `tfsdk:"parameters"`
	// The ID of the pipeline.
	PipelineId types.String `tfsdk:"pipeline_id"`
	// A list of tables to update without fullRefresh. If both refresh_selection
	// and full_refresh_selection are empty, this is a full graph update. Full
	// Refresh on a table means that the states of the table will be reset
	// before the refresh.
	RefreshSelection types.List `tfsdk:"refresh_selection"`
	// A list of file paths that identify the tables to update.
	RefreshSelectionByPath types.List `tfsdk:"refresh_selection_by_path"`
	// The update state.
	State types.String `tfsdk:"state"`
	// If true, this update is a test-only update. False or absent for other
	// updates.
	TestOnly types.Bool `tfsdk:"test_only"`
	// The ID of this update.
	UpdateId types.String `tfsdk:"update_id"`
	// If true, this update only validates the correctness of pipeline source
	// code but does not materialize or publish any datasets.
	ValidateOnly types.Bool `tfsdk:"validate_only"`
}

func (to *UpdateInfo_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from UpdateInfo_SdkV2) {
	if !from.Config.IsNull() && !from.Config.IsUnknown() {
		if toConfig, ok := to.GetConfig(ctx); ok {
			if fromConfig, ok := from.GetConfig(ctx); ok {
				// Recursively sync the fields of Config
				toConfig.SyncFieldsDuringCreateOrUpdate(ctx, fromConfig)
				to.SetConfig(ctx, toConfig)
			}
		}
	}
	if !from.FullRefreshSelection.IsNull() && !from.FullRefreshSelection.IsUnknown() && to.FullRefreshSelection.IsNull() && len(from.FullRefreshSelection.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for FullRefreshSelection, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.FullRefreshSelection = from.FullRefreshSelection
	}
	if !from.FullRefreshSelectionByPath.IsNull() && !from.FullRefreshSelectionByPath.IsUnknown() && to.FullRefreshSelectionByPath.IsNull() && len(from.FullRefreshSelectionByPath.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for FullRefreshSelectionByPath, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.FullRefreshSelectionByPath = from.FullRefreshSelectionByPath
	}
	if !from.Parameters.IsNull() && !from.Parameters.IsUnknown() && to.Parameters.IsNull() && len(from.Parameters.Elements()) == 0 {
		// The default representation of an empty map for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty map for Parameters, and the deserialized field value is Null,
		// set the resulting resource state to the empty map to match the planned value.
		to.Parameters = from.Parameters
	}
	if !from.RefreshSelection.IsNull() && !from.RefreshSelection.IsUnknown() && to.RefreshSelection.IsNull() && len(from.RefreshSelection.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for RefreshSelection, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.RefreshSelection = from.RefreshSelection
	}
	if !from.RefreshSelectionByPath.IsNull() && !from.RefreshSelectionByPath.IsUnknown() && to.RefreshSelectionByPath.IsNull() && len(from.RefreshSelectionByPath.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for RefreshSelectionByPath, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.RefreshSelectionByPath = from.RefreshSelectionByPath
	}
}

func (to *UpdateInfo_SdkV2) SyncFieldsDuringRead(ctx context.Context, from UpdateInfo_SdkV2) {
	if !from.Config.IsNull() && !from.Config.IsUnknown() {
		if toConfig, ok := to.GetConfig(ctx); ok {
			if fromConfig, ok := from.GetConfig(ctx); ok {
				toConfig.SyncFieldsDuringRead(ctx, fromConfig)
				to.SetConfig(ctx, toConfig)
			}
		}
	}
	if !from.FullRefreshSelection.IsNull() && !from.FullRefreshSelection.IsUnknown() && to.FullRefreshSelection.IsNull() && len(from.FullRefreshSelection.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for FullRefreshSelection, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.FullRefreshSelection = from.FullRefreshSelection
	}
	if !from.FullRefreshSelectionByPath.IsNull() && !from.FullRefreshSelectionByPath.IsUnknown() && to.FullRefreshSelectionByPath.IsNull() && len(from.FullRefreshSelectionByPath.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for FullRefreshSelectionByPath, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.FullRefreshSelectionByPath = from.FullRefreshSelectionByPath
	}
	if !from.Parameters.IsNull() && !from.Parameters.IsUnknown() && to.Parameters.IsNull() && len(from.Parameters.Elements()) == 0 {
		// The default representation of an empty map for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty map for Parameters, and the deserialized field value is Null,
		// set the resulting resource state to the empty map to match the planned value.
		to.Parameters = from.Parameters
	}
	if !from.RefreshSelection.IsNull() && !from.RefreshSelection.IsUnknown() && to.RefreshSelection.IsNull() && len(from.RefreshSelection.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for RefreshSelection, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.RefreshSelection = from.RefreshSelection
	}
	if !from.RefreshSelectionByPath.IsNull() && !from.RefreshSelectionByPath.IsUnknown() && to.RefreshSelectionByPath.IsNull() && len(from.RefreshSelectionByPath.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for RefreshSelectionByPath, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.RefreshSelectionByPath = from.RefreshSelectionByPath
	}
}

func (m UpdateInfo_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["cause"] = attrs["cause"].SetOptional()
	attrs["cluster_id"] = attrs["cluster_id"].SetOptional()
	attrs["config"] = attrs["config"].SetOptional()
	attrs["config"] = attrs["config"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["creation_time"] = attrs["creation_time"].SetOptional()
	attrs["full_refresh"] = attrs["full_refresh"].SetOptional()
	attrs["full_refresh_selection"] = attrs["full_refresh_selection"].SetOptional()
	attrs["full_refresh_selection_by_path"] = attrs["full_refresh_selection_by_path"].SetOptional()
	attrs["mode"] = attrs["mode"].SetOptional()
	attrs["parameters"] = attrs["parameters"].SetOptional()
	attrs["pipeline_id"] = attrs["pipeline_id"].SetOptional()
	attrs["refresh_selection"] = attrs["refresh_selection"].SetOptional()
	attrs["refresh_selection_by_path"] = attrs["refresh_selection_by_path"].SetOptional()
	attrs["state"] = attrs["state"].SetOptional()
	attrs["test_only"] = attrs["test_only"].SetOptional()
	attrs["update_id"] = attrs["update_id"].SetOptional()
	attrs["validate_only"] = attrs["validate_only"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in UpdateInfo.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m UpdateInfo_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"config":                         reflect.TypeFor[PipelineSpec_SdkV2](),
		"full_refresh_selection":         reflect.TypeFor[types.String](),
		"full_refresh_selection_by_path": reflect.TypeFor[types.String](),
		"parameters":                     reflect.TypeFor[types.String](),
		"refresh_selection":              reflect.TypeFor[types.String](),
		"refresh_selection_by_path":      reflect.TypeFor[types.String](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, UpdateInfo_SdkV2
// only implements ToObjectValue() and Type().
func (m UpdateInfo_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"cause":                          m.Cause,
			"cluster_id":                     m.ClusterId,
			"config":                         m.Config,
			"creation_time":                  m.CreationTime,
			"full_refresh":                   m.FullRefresh,
			"full_refresh_selection":         m.FullRefreshSelection,
			"full_refresh_selection_by_path": m.FullRefreshSelectionByPath,
			"mode":                           m.Mode,
			"parameters":                     m.Parameters,
			"pipeline_id":                    m.PipelineId,
			"refresh_selection":              m.RefreshSelection,
			"refresh_selection_by_path":      m.RefreshSelectionByPath,
			"state":                          m.State,
			"test_only":                      m.TestOnly,
			"update_id":                      m.UpdateId,
			"validate_only":                  m.ValidateOnly,
		})
}

// Type implements basetypes.ObjectValuable.
func (m UpdateInfo_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"cause":      types.StringType,
			"cluster_id": types.StringType,
			"config": basetypes.ListType{
				ElemType: PipelineSpec_SdkV2{}.Type(ctx),
			},
			"creation_time": types.Int64Type,
			"full_refresh":  types.BoolType,
			"full_refresh_selection": basetypes.ListType{
				ElemType: types.StringType,
			},
			"full_refresh_selection_by_path": basetypes.ListType{
				ElemType: types.StringType,
			},
			"mode": types.StringType,
			"parameters": basetypes.MapType{
				ElemType: types.StringType,
			},
			"pipeline_id": types.StringType,
			"refresh_selection": basetypes.ListType{
				ElemType: types.StringType,
			},
			"refresh_selection_by_path": basetypes.ListType{
				ElemType: types.StringType,
			},
			"state":         types.StringType,
			"test_only":     types.BoolType,
			"update_id":     types.StringType,
			"validate_only": types.BoolType,
		},
	}
}

// GetConfig returns the value of the Config field in UpdateInfo_SdkV2 as
// a PipelineSpec_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *UpdateInfo_SdkV2) GetConfig(ctx context.Context) (PipelineSpec_SdkV2, bool) {
	var e PipelineSpec_SdkV2
	if m.Config.IsNull() || m.Config.IsUnknown() {
		return e, false
	}
	var v []PipelineSpec_SdkV2
	d := m.Config.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetConfig sets the value of the Config field in UpdateInfo_SdkV2.
func (m *UpdateInfo_SdkV2) SetConfig(ctx context.Context, v PipelineSpec_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["config"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Config = types.ListValueMust(t, vs)
}

// GetFullRefreshSelection returns the value of the FullRefreshSelection field in UpdateInfo_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *UpdateInfo_SdkV2) GetFullRefreshSelection(ctx context.Context) ([]types.String, bool) {
	if m.FullRefreshSelection.IsNull() || m.FullRefreshSelection.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.FullRefreshSelection.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetFullRefreshSelection sets the value of the FullRefreshSelection field in UpdateInfo_SdkV2.
func (m *UpdateInfo_SdkV2) SetFullRefreshSelection(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["full_refresh_selection"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.FullRefreshSelection = types.ListValueMust(t, vs)
}

// GetFullRefreshSelectionByPath returns the value of the FullRefreshSelectionByPath field in UpdateInfo_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *UpdateInfo_SdkV2) GetFullRefreshSelectionByPath(ctx context.Context) ([]types.String, bool) {
	if m.FullRefreshSelectionByPath.IsNull() || m.FullRefreshSelectionByPath.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.FullRefreshSelectionByPath.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetFullRefreshSelectionByPath sets the value of the FullRefreshSelectionByPath field in UpdateInfo_SdkV2.
func (m *UpdateInfo_SdkV2) SetFullRefreshSelectionByPath(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["full_refresh_selection_by_path"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.FullRefreshSelectionByPath = types.ListValueMust(t, vs)
}

// GetParameters returns the value of the Parameters field in UpdateInfo_SdkV2 as
// a map of string to types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *UpdateInfo_SdkV2) GetParameters(ctx context.Context) (map[string]types.String, bool) {
	if m.Parameters.IsNull() || m.Parameters.IsUnknown() {
		return nil, false
	}
	var v map[string]types.String
	d := m.Parameters.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetParameters sets the value of the Parameters field in UpdateInfo_SdkV2.
func (m *UpdateInfo_SdkV2) SetParameters(ctx context.Context, v map[string]types.String) {
	vs := make(map[string]attr.Value, len(v))
	for k, e := range v {
		vs[k] = e
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["parameters"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Parameters = types.MapValueMust(t, vs)
}

// GetRefreshSelection returns the value of the RefreshSelection field in UpdateInfo_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *UpdateInfo_SdkV2) GetRefreshSelection(ctx context.Context) ([]types.String, bool) {
	if m.RefreshSelection.IsNull() || m.RefreshSelection.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.RefreshSelection.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetRefreshSelection sets the value of the RefreshSelection field in UpdateInfo_SdkV2.
func (m *UpdateInfo_SdkV2) SetRefreshSelection(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["refresh_selection"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.RefreshSelection = types.ListValueMust(t, vs)
}

// GetRefreshSelectionByPath returns the value of the RefreshSelectionByPath field in UpdateInfo_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *UpdateInfo_SdkV2) GetRefreshSelectionByPath(ctx context.Context) ([]types.String, bool) {
	if m.RefreshSelectionByPath.IsNull() || m.RefreshSelectionByPath.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.RefreshSelectionByPath.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetRefreshSelectionByPath sets the value of the RefreshSelectionByPath field in UpdateInfo_SdkV2.
func (m *UpdateInfo_SdkV2) SetRefreshSelectionByPath(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["refresh_selection_by_path"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.RefreshSelectionByPath = types.ListValueMust(t, vs)
}

type UpdateStateInfo_SdkV2 struct {
	// The time when the update was created, in ISO 8601 format.
	CreationTime types.String `tfsdk:"creation_time"`
	// The state of the update.
	State types.String `tfsdk:"state"`
	// The ID of the update.
	UpdateId types.String `tfsdk:"update_id"`
}

func (to *UpdateStateInfo_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from UpdateStateInfo_SdkV2) {
}

func (to *UpdateStateInfo_SdkV2) SyncFieldsDuringRead(ctx context.Context, from UpdateStateInfo_SdkV2) {
}

func (m UpdateStateInfo_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["creation_time"] = attrs["creation_time"].SetOptional()
	attrs["state"] = attrs["state"].SetOptional()
	attrs["update_id"] = attrs["update_id"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in UpdateStateInfo.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m UpdateStateInfo_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, UpdateStateInfo_SdkV2
// only implements ToObjectValue() and Type().
func (m UpdateStateInfo_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"creation_time": m.CreationTime,
			"state":         m.State,
			"update_id":     m.UpdateId,
		})
}

// Type implements basetypes.ObjectValuable.
func (m UpdateStateInfo_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"creation_time": types.StringType,
			"state":         types.StringType,
			"update_id":     types.StringType,
		},
	}
}

// Zendesk Support specific options for ingestion
type ZendeskSupportOptions_SdkV2 struct {
	// (Optional) Start date in YYYY-MM-DD format for the initial sync. This
	// determines the earliest date from which to sync historical data.
	StartDate types.String `tfsdk:"start_date"`
}

func (to *ZendeskSupportOptions_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ZendeskSupportOptions_SdkV2) {
}

func (to *ZendeskSupportOptions_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ZendeskSupportOptions_SdkV2) {
}

func (m ZendeskSupportOptions_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["start_date"] = attrs["start_date"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ZendeskSupportOptions.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ZendeskSupportOptions_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ZendeskSupportOptions_SdkV2
// only implements ToObjectValue() and Type().
func (m ZendeskSupportOptions_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"start_date": m.StartDate,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ZendeskSupportOptions_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"start_date": types.StringType,
		},
	}
}
