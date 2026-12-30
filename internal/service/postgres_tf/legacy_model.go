// Code generated from OpenAPI specs by Databricks SDK Generator. DO NOT EDIT.
/*
These generated types are for terraform plugin framework to interact with the terraform state conveniently.

These types follow the same structure as the types in go-sdk.
The only difference is that the primitive types are no longer using the go-native types, but with tfsdk types.
Plus the json tags get converted into tfsdk tags.
We use go-native types for lists and maps intentionally for the ease for converting these types into the go-sdk types.
*/

package postgres_tf

import (
	"context"
	"reflect"

	pluginfwcommon "github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/common"
	"github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/tfschema"

	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
)

// Request to acknowledge assessment warnings.
type AcknowledgeAssessmentWarningsRequest_SdkV2 struct {
	// Required. The assessment resource name, in the format
	// `migrations/{migration}/assessments/{assessment}`.
	Name types.String `tfsdk:"-"`
}

func (to *AcknowledgeAssessmentWarningsRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from AcknowledgeAssessmentWarningsRequest_SdkV2) {
}

func (to *AcknowledgeAssessmentWarningsRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from AcknowledgeAssessmentWarningsRequest_SdkV2) {
}

func (m AcknowledgeAssessmentWarningsRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["name"] = attrs["name"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in AcknowledgeAssessmentWarningsRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m AcknowledgeAssessmentWarningsRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, AcknowledgeAssessmentWarningsRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m AcknowledgeAssessmentWarningsRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"name": m.Name,
		})
}

// Type implements basetypes.ObjectValuable.
func (m AcknowledgeAssessmentWarningsRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"name": types.StringType,
		},
	}
}

// Response produced after assessment warnings are acknowledged.
type AcknowledgeAssessmentWarningsResponse_SdkV2 struct {
	// The assessment after its warnings are acknowledged.
	Assessment types.List `tfsdk:"assessment"`
}

func (to *AcknowledgeAssessmentWarningsResponse_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from AcknowledgeAssessmentWarningsResponse_SdkV2) {
	if !from.Assessment.IsNull() && !from.Assessment.IsUnknown() {
		if toAssessment, ok := to.GetAssessment(ctx); ok {
			if fromAssessment, ok := from.GetAssessment(ctx); ok {
				// Recursively sync the fields of Assessment
				toAssessment.SyncFieldsDuringCreateOrUpdate(ctx, fromAssessment)
				to.SetAssessment(ctx, toAssessment)
			}
		}
	}
}

func (to *AcknowledgeAssessmentWarningsResponse_SdkV2) SyncFieldsDuringRead(ctx context.Context, from AcknowledgeAssessmentWarningsResponse_SdkV2) {
	if !from.Assessment.IsNull() && !from.Assessment.IsUnknown() {
		if toAssessment, ok := to.GetAssessment(ctx); ok {
			if fromAssessment, ok := from.GetAssessment(ctx); ok {
				toAssessment.SyncFieldsDuringRead(ctx, fromAssessment)
				to.SetAssessment(ctx, toAssessment)
			}
		}
	}
}

func (m AcknowledgeAssessmentWarningsResponse_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["assessment"] = attrs["assessment"].SetComputed()
	attrs["assessment"] = attrs["assessment"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in AcknowledgeAssessmentWarningsResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m AcknowledgeAssessmentWarningsResponse_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"assessment": reflect.TypeFor[Assessment_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, AcknowledgeAssessmentWarningsResponse_SdkV2
// only implements ToObjectValue() and Type().
func (m AcknowledgeAssessmentWarningsResponse_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"assessment": m.Assessment,
		})
}

// Type implements basetypes.ObjectValuable.
func (m AcknowledgeAssessmentWarningsResponse_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"assessment": basetypes.ListType{
				ElemType: Assessment_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetAssessment returns the value of the Assessment field in AcknowledgeAssessmentWarningsResponse_SdkV2 as
// a Assessment_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *AcknowledgeAssessmentWarningsResponse_SdkV2) GetAssessment(ctx context.Context) (Assessment_SdkV2, bool) {
	var e Assessment_SdkV2
	if m.Assessment.IsNull() || m.Assessment.IsUnknown() {
		return e, false
	}
	var v []Assessment_SdkV2
	d := m.Assessment.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetAssessment sets the value of the Assessment field in AcknowledgeAssessmentWarningsResponse_SdkV2.
func (m *AcknowledgeAssessmentWarningsResponse_SdkV2) SetAssessment(ctx context.Context, v Assessment_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["assessment"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Assessment = types.ListValueMust(t, vs)
}

// Request to assess a migration.
type AssessMigrationRequest_SdkV2 struct {
	// Required. The migration resource name, in the format
	// `migrations/{migration}`.
	Name types.String `tfsdk:"-"`
}

func (to *AssessMigrationRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from AssessMigrationRequest_SdkV2) {
}

func (to *AssessMigrationRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from AssessMigrationRequest_SdkV2) {
}

func (m AssessMigrationRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["name"] = attrs["name"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in AssessMigrationRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m AssessMigrationRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, AssessMigrationRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m AssessMigrationRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"name": m.Name,
		})
}

// Type implements basetypes.ObjectValuable.
func (m AssessMigrationRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"name": types.StringType,
		},
	}
}

// Response produced after an assessment run is created.
type AssessMigrationResponse_SdkV2 struct {
	// The assessment run created for the migration.
	Assessment types.List `tfsdk:"assessment"`
}

func (to *AssessMigrationResponse_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from AssessMigrationResponse_SdkV2) {
	if !from.Assessment.IsNull() && !from.Assessment.IsUnknown() {
		if toAssessment, ok := to.GetAssessment(ctx); ok {
			if fromAssessment, ok := from.GetAssessment(ctx); ok {
				// Recursively sync the fields of Assessment
				toAssessment.SyncFieldsDuringCreateOrUpdate(ctx, fromAssessment)
				to.SetAssessment(ctx, toAssessment)
			}
		}
	}
}

func (to *AssessMigrationResponse_SdkV2) SyncFieldsDuringRead(ctx context.Context, from AssessMigrationResponse_SdkV2) {
	if !from.Assessment.IsNull() && !from.Assessment.IsUnknown() {
		if toAssessment, ok := to.GetAssessment(ctx); ok {
			if fromAssessment, ok := from.GetAssessment(ctx); ok {
				toAssessment.SyncFieldsDuringRead(ctx, fromAssessment)
				to.SetAssessment(ctx, toAssessment)
			}
		}
	}
}

func (m AssessMigrationResponse_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["assessment"] = attrs["assessment"].SetComputed()
	attrs["assessment"] = attrs["assessment"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in AssessMigrationResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m AssessMigrationResponse_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"assessment": reflect.TypeFor[Assessment_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, AssessMigrationResponse_SdkV2
// only implements ToObjectValue() and Type().
func (m AssessMigrationResponse_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"assessment": m.Assessment,
		})
}

// Type implements basetypes.ObjectValuable.
func (m AssessMigrationResponse_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"assessment": basetypes.ListType{
				ElemType: Assessment_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetAssessment returns the value of the Assessment field in AssessMigrationResponse_SdkV2 as
// a Assessment_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *AssessMigrationResponse_SdkV2) GetAssessment(ctx context.Context) (Assessment_SdkV2, bool) {
	var e Assessment_SdkV2
	if m.Assessment.IsNull() || m.Assessment.IsUnknown() {
		return e, false
	}
	var v []Assessment_SdkV2
	d := m.Assessment.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetAssessment sets the value of the Assessment field in AssessMigrationResponse_SdkV2.
func (m *AssessMigrationResponse_SdkV2) SetAssessment(ctx context.Context, v Assessment_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["assessment"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Assessment = types.ListValueMust(t, vs)
}

// A server-managed assessment of a migration's source configuration. Completed
// check results are immutable.
type Assessment_SdkV2 struct {
	// Output-only. Results of the checks performed by this assessment.
	Checks types.List `tfsdk:"checks"`
	// Output-only. The time when the assessment completed.
	CompleteTime timetypes.RFC3339 `tfsdk:"complete_time"`
	// Output-only. The time when the assessment started.
	CreateTime timetypes.RFC3339 `tfsdk:"create_time"`
	// Output-only. The time when the assessment expires.
	ExpireTime timetypes.RFC3339 `tfsdk:"expire_time"`
	// The assessment resource name, in the format
	// `migrations/{migration}/assessments/{assessment}`.
	Name types.String `tfsdk:"name"`
	// Output-only. The aggregate assessment state.
	State types.String `tfsdk:"state"`
}

func (to *Assessment_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from Assessment_SdkV2) {
	if !from.Checks.IsNull() && !from.Checks.IsUnknown() && to.Checks.IsNull() && len(from.Checks.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Checks, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Checks = from.Checks
	}
	if !from.Checks.IsNull() && !from.Checks.IsUnknown() {
		if toChecks, ok := to.GetChecks(ctx); ok {
			if fromChecks, ok := from.GetChecks(ctx); ok {
				// Recursively sync the fields of each Checks element by position.
				for i := range toChecks {
					if i < len(fromChecks) {
						toChecks[i].SyncFieldsDuringCreateOrUpdate(ctx, fromChecks[i])
					}
				}
				to.SetChecks(ctx, toChecks)
			}
		}
	}
}

func (to *Assessment_SdkV2) SyncFieldsDuringRead(ctx context.Context, from Assessment_SdkV2) {
	if !from.Checks.IsNull() && !from.Checks.IsUnknown() && to.Checks.IsNull() && len(from.Checks.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Checks, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Checks = from.Checks
	}
	if !from.Checks.IsNull() && !from.Checks.IsUnknown() {
		if toChecks, ok := to.GetChecks(ctx); ok {
			if fromChecks, ok := from.GetChecks(ctx); ok {
				for i := range toChecks {
					if i < len(fromChecks) {
						toChecks[i].SyncFieldsDuringRead(ctx, fromChecks[i])
					}
				}
				to.SetChecks(ctx, toChecks)
			}
		}
	}
}

func (m Assessment_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["checks"] = attrs["checks"].SetComputed()
	attrs["complete_time"] = attrs["complete_time"].SetComputed()
	attrs["create_time"] = attrs["create_time"].SetComputed()
	attrs["expire_time"] = attrs["expire_time"].SetComputed()
	attrs["name"] = attrs["name"].SetOptional()
	attrs["state"] = attrs["state"].SetComputed()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in Assessment.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m Assessment_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"checks": reflect.TypeFor[AssessmentCheck_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, Assessment_SdkV2
// only implements ToObjectValue() and Type().
func (m Assessment_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"checks":        m.Checks,
			"complete_time": m.CompleteTime,
			"create_time":   m.CreateTime,
			"expire_time":   m.ExpireTime,
			"name":          m.Name,
			"state":         m.State,
		})
}

// Type implements basetypes.ObjectValuable.
func (m Assessment_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"checks": basetypes.ListType{
				ElemType: AssessmentCheck_SdkV2{}.Type(ctx),
			},
			"complete_time": timetypes.RFC3339{}.Type(ctx),
			"create_time":   timetypes.RFC3339{}.Type(ctx),
			"expire_time":   timetypes.RFC3339{}.Type(ctx),
			"name":          types.StringType,
			"state":         types.StringType,
		},
	}
}

// GetChecks returns the value of the Checks field in Assessment_SdkV2 as
// a slice of AssessmentCheck_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *Assessment_SdkV2) GetChecks(ctx context.Context) ([]AssessmentCheck_SdkV2, bool) {
	if m.Checks.IsNull() || m.Checks.IsUnknown() {
		return nil, false
	}
	var v []AssessmentCheck_SdkV2
	d := m.Checks.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetChecks sets the value of the Checks field in Assessment_SdkV2.
func (m *Assessment_SdkV2) SetChecks(ctx context.Context, v []AssessmentCheck_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["checks"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Checks = types.ListValueMust(t, vs)
}

// The result of one assessment check.
type AssessmentCheck_SdkV2 struct {
	// Output-only. Whether this result blocks migration from starting.
	BlocksMigration types.Bool `tfsdk:"blocks_migration"`
	// Output-only. Stable identifier of the check.
	CheckId types.String `tfsdk:"check_id"`
	// Output-only. The source database the check evaluated. Unset for checks
	// that assess the whole source server rather than a single database.
	Database types.String `tfsdk:"database"`
	// Output-only. Measurements observed by this check. Absent when
	// unavailable.
	Details types.List `tfsdk:"details"`
	// Output-only. Explanation of the result.
	Reason types.String `tfsdk:"reason"`
	// Output-only. The check verdict.
	Verdict types.String `tfsdk:"verdict"`
}

func (to *AssessmentCheck_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from AssessmentCheck_SdkV2) {
	if !from.Details.IsNull() && !from.Details.IsUnknown() {
		if toDetails, ok := to.GetDetails(ctx); ok {
			if fromDetails, ok := from.GetDetails(ctx); ok {
				// Recursively sync the fields of Details
				toDetails.SyncFieldsDuringCreateOrUpdate(ctx, fromDetails)
				to.SetDetails(ctx, toDetails)
			}
		}
	}
}

func (to *AssessmentCheck_SdkV2) SyncFieldsDuringRead(ctx context.Context, from AssessmentCheck_SdkV2) {
	if !from.Details.IsNull() && !from.Details.IsUnknown() {
		if toDetails, ok := to.GetDetails(ctx); ok {
			if fromDetails, ok := from.GetDetails(ctx); ok {
				toDetails.SyncFieldsDuringRead(ctx, fromDetails)
				to.SetDetails(ctx, toDetails)
			}
		}
	}
}

func (m AssessmentCheck_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["blocks_migration"] = attrs["blocks_migration"].SetComputed()
	attrs["check_id"] = attrs["check_id"].SetComputed()
	attrs["database"] = attrs["database"].SetComputed()
	attrs["details"] = attrs["details"].SetComputed()
	attrs["details"] = attrs["details"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["reason"] = attrs["reason"].SetComputed()
	attrs["verdict"] = attrs["verdict"].SetComputed()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in AssessmentCheck.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m AssessmentCheck_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"details": reflect.TypeFor[AssessmentCheckDetails_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, AssessmentCheck_SdkV2
// only implements ToObjectValue() and Type().
func (m AssessmentCheck_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"blocks_migration": m.BlocksMigration,
			"check_id":         m.CheckId,
			"database":         m.Database,
			"details":          m.Details,
			"reason":           m.Reason,
			"verdict":          m.Verdict,
		})
}

// Type implements basetypes.ObjectValuable.
func (m AssessmentCheck_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"blocks_migration": types.BoolType,
			"check_id":         types.StringType,
			"database":         types.StringType,
			"details": basetypes.ListType{
				ElemType: AssessmentCheckDetails_SdkV2{}.Type(ctx),
			},
			"reason":  types.StringType,
			"verdict": types.StringType,
		},
	}
}

// GetDetails returns the value of the Details field in AssessmentCheck_SdkV2 as
// a AssessmentCheckDetails_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *AssessmentCheck_SdkV2) GetDetails(ctx context.Context) (AssessmentCheckDetails_SdkV2, bool) {
	var e AssessmentCheckDetails_SdkV2
	if m.Details.IsNull() || m.Details.IsUnknown() {
		return e, false
	}
	var v []AssessmentCheckDetails_SdkV2
	d := m.Details.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetDetails sets the value of the Details field in AssessmentCheck_SdkV2.
func (m *AssessmentCheck_SdkV2) SetDetails(ctx context.Context, v AssessmentCheckDetails_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["details"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Details = types.ListValueMust(t, vs)
}

// Measurements observed when an assessment check ran. Unset for older
// assessments.
type AssessmentCheckDetails_SdkV2 struct {
	// Output-only. Physical size of the source database observed by this check.
	DatabaseSize types.List `tfsdk:"database_size"`
	// Output-only. Age of the oldest source transaction observed by this check.
	LongTransaction types.List `tfsdk:"long_transaction"`
}

func (to *AssessmentCheckDetails_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from AssessmentCheckDetails_SdkV2) {
	if !from.DatabaseSize.IsNull() && !from.DatabaseSize.IsUnknown() {
		if toDatabaseSize, ok := to.GetDatabaseSize(ctx); ok {
			if fromDatabaseSize, ok := from.GetDatabaseSize(ctx); ok {
				// Recursively sync the fields of DatabaseSize
				toDatabaseSize.SyncFieldsDuringCreateOrUpdate(ctx, fromDatabaseSize)
				to.SetDatabaseSize(ctx, toDatabaseSize)
			}
		}
	}
	if !from.LongTransaction.IsNull() && !from.LongTransaction.IsUnknown() {
		if toLongTransaction, ok := to.GetLongTransaction(ctx); ok {
			if fromLongTransaction, ok := from.GetLongTransaction(ctx); ok {
				// Recursively sync the fields of LongTransaction
				toLongTransaction.SyncFieldsDuringCreateOrUpdate(ctx, fromLongTransaction)
				to.SetLongTransaction(ctx, toLongTransaction)
			}
		}
	}
}

func (to *AssessmentCheckDetails_SdkV2) SyncFieldsDuringRead(ctx context.Context, from AssessmentCheckDetails_SdkV2) {
	if !from.DatabaseSize.IsNull() && !from.DatabaseSize.IsUnknown() {
		if toDatabaseSize, ok := to.GetDatabaseSize(ctx); ok {
			if fromDatabaseSize, ok := from.GetDatabaseSize(ctx); ok {
				toDatabaseSize.SyncFieldsDuringRead(ctx, fromDatabaseSize)
				to.SetDatabaseSize(ctx, toDatabaseSize)
			}
		}
	}
	if !from.LongTransaction.IsNull() && !from.LongTransaction.IsUnknown() {
		if toLongTransaction, ok := to.GetLongTransaction(ctx); ok {
			if fromLongTransaction, ok := from.GetLongTransaction(ctx); ok {
				toLongTransaction.SyncFieldsDuringRead(ctx, fromLongTransaction)
				to.SetLongTransaction(ctx, toLongTransaction)
			}
		}
	}
}

func (m AssessmentCheckDetails_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["database_size"] = attrs["database_size"].SetComputed()
	attrs["database_size"] = attrs["database_size"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["long_transaction"] = attrs["long_transaction"].SetComputed()
	attrs["long_transaction"] = attrs["long_transaction"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in AssessmentCheckDetails.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m AssessmentCheckDetails_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"database_size":    reflect.TypeFor[DatabaseSizeDetails_SdkV2](),
		"long_transaction": reflect.TypeFor[LongTransactionDetails_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, AssessmentCheckDetails_SdkV2
// only implements ToObjectValue() and Type().
func (m AssessmentCheckDetails_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"database_size":    m.DatabaseSize,
			"long_transaction": m.LongTransaction,
		})
}

// Type implements basetypes.ObjectValuable.
func (m AssessmentCheckDetails_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"database_size": basetypes.ListType{
				ElemType: DatabaseSizeDetails_SdkV2{}.Type(ctx),
			},
			"long_transaction": basetypes.ListType{
				ElemType: LongTransactionDetails_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetDatabaseSize returns the value of the DatabaseSize field in AssessmentCheckDetails_SdkV2 as
// a DatabaseSizeDetails_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *AssessmentCheckDetails_SdkV2) GetDatabaseSize(ctx context.Context) (DatabaseSizeDetails_SdkV2, bool) {
	var e DatabaseSizeDetails_SdkV2
	if m.DatabaseSize.IsNull() || m.DatabaseSize.IsUnknown() {
		return e, false
	}
	var v []DatabaseSizeDetails_SdkV2
	d := m.DatabaseSize.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetDatabaseSize sets the value of the DatabaseSize field in AssessmentCheckDetails_SdkV2.
func (m *AssessmentCheckDetails_SdkV2) SetDatabaseSize(ctx context.Context, v DatabaseSizeDetails_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["database_size"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.DatabaseSize = types.ListValueMust(t, vs)
}

// GetLongTransaction returns the value of the LongTransaction field in AssessmentCheckDetails_SdkV2 as
// a LongTransactionDetails_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *AssessmentCheckDetails_SdkV2) GetLongTransaction(ctx context.Context) (LongTransactionDetails_SdkV2, bool) {
	var e LongTransactionDetails_SdkV2
	if m.LongTransaction.IsNull() || m.LongTransaction.IsUnknown() {
		return e, false
	}
	var v []LongTransactionDetails_SdkV2
	d := m.LongTransaction.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetLongTransaction sets the value of the LongTransaction field in AssessmentCheckDetails_SdkV2.
func (m *AssessmentCheckDetails_SdkV2) SetLongTransaction(ctx context.Context, v LongTransactionDetails_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["long_transaction"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.LongTransaction = types.ListValueMust(t, vs)
}

type Branch_SdkV2 struct {
	// The part of the name, chosen by the user when the resource was created.
	BranchId types.String `tfsdk:"branch_id"`
	// A timestamp indicating when the branch was created.
	CreateTime timetypes.RFC3339 `tfsdk:"create_time"`
	// Output only. The full resource path of the branch. Format:
	// projects/{project_id}/branches/{branch_id}
	Name types.String `tfsdk:"name"`
	// The project containing this branch (API resource hierarchy). Format:
	// projects/{project_id}
	//
	// Note: This field indicates where the branch exists in the resource
	// hierarchy. For point-in-time branching from another branch, see
	// `status.source_branch`.
	Parent types.String `tfsdk:"parent"`
	// The spec contains the branch configuration.
	//
	// Read the resource's current values from `status`, rather than `spec`.
	// `spec` tracks field ownership for infrastructure-as-code tools and may
	// omit unmanaged fields.
	Spec types.List `tfsdk:"spec"`
	// The current status of a Branch.
	Status types.List `tfsdk:"status"`
	// System-generated unique ID for the branch.
	Uid types.String `tfsdk:"uid"`
	// A timestamp indicating when the branch was last updated.
	UpdateTime timetypes.RFC3339 `tfsdk:"update_time"`
}

func (to *Branch_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from Branch_SdkV2) {
	if !from.Spec.IsNull() && !from.Spec.IsUnknown() {
		if toSpec, ok := to.GetSpec(ctx); ok {
			if fromSpec, ok := from.GetSpec(ctx); ok {
				// Recursively sync the fields of Spec
				toSpec.SyncFieldsDuringCreateOrUpdate(ctx, fromSpec)
				to.SetSpec(ctx, toSpec)
			}
		}
	}
	if !from.Status.IsNull() && !from.Status.IsUnknown() {
		if toStatus, ok := to.GetStatus(ctx); ok {
			if fromStatus, ok := from.GetStatus(ctx); ok {
				// Recursively sync the fields of Status
				toStatus.SyncFieldsDuringCreateOrUpdate(ctx, fromStatus)
				to.SetStatus(ctx, toStatus)
			}
		}
	}
}

func (to *Branch_SdkV2) SyncFieldsDuringRead(ctx context.Context, from Branch_SdkV2) {
	if !from.Spec.IsNull() && !from.Spec.IsUnknown() {
		if toSpec, ok := to.GetSpec(ctx); ok {
			if fromSpec, ok := from.GetSpec(ctx); ok {
				toSpec.SyncFieldsDuringRead(ctx, fromSpec)
				to.SetSpec(ctx, toSpec)
			}
		}
	}
	if !from.Status.IsNull() && !from.Status.IsUnknown() {
		if toStatus, ok := to.GetStatus(ctx); ok {
			if fromStatus, ok := from.GetStatus(ctx); ok {
				toStatus.SyncFieldsDuringRead(ctx, fromStatus)
				to.SetStatus(ctx, toStatus)
			}
		}
	}
}

func (m Branch_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["branch_id"] = attrs["branch_id"].SetComputed()
	attrs["create_time"] = attrs["create_time"].SetComputed()
	attrs["name"] = attrs["name"].SetOptional()
	attrs["parent"] = attrs["parent"].SetComputed()
	attrs["spec"] = attrs["spec"].SetOptional()
	attrs["spec"] = attrs["spec"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["status"] = attrs["status"].SetComputed()
	attrs["status"] = attrs["status"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["uid"] = attrs["uid"].SetComputed()
	attrs["update_time"] = attrs["update_time"].SetComputed()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in Branch.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m Branch_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"spec":   reflect.TypeFor[BranchSpec_SdkV2](),
		"status": reflect.TypeFor[BranchStatus_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, Branch_SdkV2
// only implements ToObjectValue() and Type().
func (m Branch_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"branch_id":   m.BranchId,
			"create_time": m.CreateTime,
			"name":        m.Name,
			"parent":      m.Parent,
			"spec":        m.Spec,
			"status":      m.Status,
			"uid":         m.Uid,
			"update_time": m.UpdateTime,
		})
}

// Type implements basetypes.ObjectValuable.
func (m Branch_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"branch_id":   types.StringType,
			"create_time": timetypes.RFC3339{}.Type(ctx),
			"name":        types.StringType,
			"parent":      types.StringType,
			"spec": basetypes.ListType{
				ElemType: BranchSpec_SdkV2{}.Type(ctx),
			},
			"status": basetypes.ListType{
				ElemType: BranchStatus_SdkV2{}.Type(ctx),
			},
			"uid":         types.StringType,
			"update_time": timetypes.RFC3339{}.Type(ctx),
		},
	}
}

// GetSpec returns the value of the Spec field in Branch_SdkV2 as
// a BranchSpec_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *Branch_SdkV2) GetSpec(ctx context.Context) (BranchSpec_SdkV2, bool) {
	var e BranchSpec_SdkV2
	if m.Spec.IsNull() || m.Spec.IsUnknown() {
		return e, false
	}
	var v []BranchSpec_SdkV2
	d := m.Spec.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetSpec sets the value of the Spec field in Branch_SdkV2.
func (m *Branch_SdkV2) SetSpec(ctx context.Context, v BranchSpec_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["spec"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Spec = types.ListValueMust(t, vs)
}

// GetStatus returns the value of the Status field in Branch_SdkV2 as
// a BranchStatus_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *Branch_SdkV2) GetStatus(ctx context.Context) (BranchStatus_SdkV2, bool) {
	var e BranchStatus_SdkV2
	if m.Status.IsNull() || m.Status.IsUnknown() {
		return e, false
	}
	var v []BranchStatus_SdkV2
	d := m.Status.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetStatus sets the value of the Status field in Branch_SdkV2.
func (m *Branch_SdkV2) SetStatus(ctx context.Context, v BranchStatus_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["status"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Status = types.ListValueMust(t, vs)
}

type BranchOperationMetadata_SdkV2 struct {
}

func (to *BranchOperationMetadata_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from BranchOperationMetadata_SdkV2) {
}

func (to *BranchOperationMetadata_SdkV2) SyncFieldsDuringRead(ctx context.Context, from BranchOperationMetadata_SdkV2) {
}

func (m BranchOperationMetadata_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in BranchOperationMetadata.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m BranchOperationMetadata_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, BranchOperationMetadata_SdkV2
// only implements ToObjectValue() and Type().
func (m BranchOperationMetadata_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{})
}

// Type implements basetypes.ObjectValuable.
func (m BranchOperationMetadata_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{},
	}
}

type BranchSpec_SdkV2 struct {
	// Absolute expiration timestamp. When set, the branch will expire at this
	// time. Mutually exclusive with `ttl` and `no_expiry`.
	ExpireTime timetypes.RFC3339 `tfsdk:"expire_time"`
	// When set to true, protects the branch from deletion and reset. Associated
	// compute endpoints and the project cannot be deleted while the branch is
	// protected.
	IsProtected types.Bool `tfsdk:"is_protected"`
	// Explicitly disable expiration. When set to true, the branch will not
	// expire. If set to false, the request is invalid; provide either ttl or
	// expire_time instead. Mutually exclusive with `expire_time` and `ttl`.
	NoExpiry types.Bool `tfsdk:"no_expiry"`
	// The name of the source branch from which this branch was created (data
	// lineage for point-in-time recovery). If not specified, defaults to the
	// project's default branch. Format:
	// projects/{project_id}/branches/{branch_id}
	SourceBranch types.String `tfsdk:"source_branch"`
	// The Log Sequence Number (LSN) on the source branch from which this branch
	// was created.
	SourceBranchLsn types.String `tfsdk:"source_branch_lsn"`
	// The point in time on the source branch from which this branch was
	// created.
	SourceBranchTime timetypes.RFC3339 `tfsdk:"source_branch_time"`
	// The snapshot this branch was created from. When set, the branch's data
	// comes from the snapshot rather than a source branch, so source_branch,
	// source_branch_lsn, and source_branch_time must be empty. The snapshot
	// must be AVAILABLE and belong to this branch's project. Format:
	// projects/{project_id}/snapshots/{snapshot_id}
	SourceSnapshot types.String `tfsdk:"source_snapshot"`
	// Relative time-to-live duration. When set, the branch will expire at
	// creation_time + ttl. Mutually exclusive with `expire_time` and
	// `no_expiry`.
	Ttl timetypes.GoDuration `tfsdk:"ttl"`
}

func (to *BranchSpec_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from BranchSpec_SdkV2) {
	if !from.SourceBranch.IsUnknown() && !from.SourceBranch.IsNull() {
		// SourceBranch is an input only field and not returned by the service, so we keep the value from the prior state.
		to.SourceBranch = from.SourceBranch
	}
	if !from.SourceBranchLsn.IsUnknown() && !from.SourceBranchLsn.IsNull() {
		// SourceBranchLsn is an input only field and not returned by the service, so we keep the value from the prior state.
		to.SourceBranchLsn = from.SourceBranchLsn
	}
	if !from.SourceBranchTime.IsUnknown() && !from.SourceBranchTime.IsNull() {
		// SourceBranchTime is an input only field and not returned by the service, so we keep the value from the prior state.
		to.SourceBranchTime = from.SourceBranchTime
	}
}

func (to *BranchSpec_SdkV2) SyncFieldsDuringRead(ctx context.Context, from BranchSpec_SdkV2) {
	if !from.SourceBranch.IsUnknown() && !from.SourceBranch.IsNull() {
		// SourceBranch is an input only field and not returned by the service, so we keep the value from the prior state.
		to.SourceBranch = from.SourceBranch
	}
	if !from.SourceBranchLsn.IsUnknown() && !from.SourceBranchLsn.IsNull() {
		// SourceBranchLsn is an input only field and not returned by the service, so we keep the value from the prior state.
		to.SourceBranchLsn = from.SourceBranchLsn
	}
	if !from.SourceBranchTime.IsUnknown() && !from.SourceBranchTime.IsNull() {
		// SourceBranchTime is an input only field and not returned by the service, so we keep the value from the prior state.
		to.SourceBranchTime = from.SourceBranchTime
	}
}

func (m BranchSpec_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["expire_time"] = attrs["expire_time"].SetOptional()
	attrs["is_protected"] = attrs["is_protected"].SetOptional()
	attrs["no_expiry"] = attrs["no_expiry"].SetOptional()
	attrs["source_branch"] = attrs["source_branch"].SetOptional()
	attrs["source_branch"] = attrs["source_branch"].SetComputed()
	attrs["source_branch"] = attrs["source_branch"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.UseStateForUnknown()).(tfschema.AttributeBuilder)
	attrs["source_branch"] = attrs["source_branch"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.RequiresReplace()).(tfschema.AttributeBuilder)
	attrs["source_branch_lsn"] = attrs["source_branch_lsn"].SetOptional()
	attrs["source_branch_lsn"] = attrs["source_branch_lsn"].SetComputed()
	attrs["source_branch_lsn"] = attrs["source_branch_lsn"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.UseStateForUnknown()).(tfschema.AttributeBuilder)
	attrs["source_branch_lsn"] = attrs["source_branch_lsn"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.RequiresReplace()).(tfschema.AttributeBuilder)
	attrs["source_branch_time"] = attrs["source_branch_time"].SetOptional()
	attrs["source_branch_time"] = attrs["source_branch_time"].SetComputed()
	attrs["source_branch_time"] = attrs["source_branch_time"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.UseStateForUnknown()).(tfschema.AttributeBuilder)
	attrs["source_branch_time"] = attrs["source_branch_time"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.RequiresReplace()).(tfschema.AttributeBuilder)
	attrs["source_snapshot"] = attrs["source_snapshot"].SetOptional()
	attrs["source_snapshot"] = attrs["source_snapshot"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.RequiresReplace()).(tfschema.AttributeBuilder)
	attrs["ttl"] = attrs["ttl"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in BranchSpec.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m BranchSpec_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, BranchSpec_SdkV2
// only implements ToObjectValue() and Type().
func (m BranchSpec_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"expire_time":        m.ExpireTime,
			"is_protected":       m.IsProtected,
			"no_expiry":          m.NoExpiry,
			"source_branch":      m.SourceBranch,
			"source_branch_lsn":  m.SourceBranchLsn,
			"source_branch_time": m.SourceBranchTime,
			"source_snapshot":    m.SourceSnapshot,
			"ttl":                m.Ttl,
		})
}

// Type implements basetypes.ObjectValuable.
func (m BranchSpec_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"expire_time":        timetypes.RFC3339{}.Type(ctx),
			"is_protected":       types.BoolType,
			"no_expiry":          types.BoolType,
			"source_branch":      types.StringType,
			"source_branch_lsn":  types.StringType,
			"source_branch_time": timetypes.RFC3339{}.Type(ctx),
			"source_snapshot":    types.StringType,
			"ttl":                timetypes.GoDuration{}.Type(ctx),
		},
	}
}

type BranchStatus_SdkV2 struct {
	// Part of the resource name.
	BranchId types.String `tfsdk:"branch_id"`
	// The branch's state, indicating if it is initializing, ready for use, or
	// archived.
	CurrentState types.String `tfsdk:"current_state"`
	// Whether the branch is the project's default branch.
	Default types.Bool `tfsdk:"default"`
	// A timestamp indicating when the branch was deleted. Empty if the branch
	// is not deleted.
	DeleteTime timetypes.RFC3339 `tfsdk:"delete_time"`
	// Absolute expiration time for the branch. Empty if expiration is disabled.
	ExpireTime timetypes.RFC3339 `tfsdk:"expire_time"`
	// Whether the branch is protected.
	IsProtected types.Bool `tfsdk:"is_protected"`
	// The logical size of the branch.
	LogicalSizeBytes types.Int64 `tfsdk:"logical_size_bytes"`
	// The pending state of the branch, if a state transition is in progress.
	PendingState types.String `tfsdk:"pending_state"`
	// A timestamp indicating when the branch is scheduled to be purged. Empty
	// if the branch is not deleted, otherwise set to a timestamp in the future.
	PurgeTime timetypes.RFC3339 `tfsdk:"purge_time"`
	// The name of the source branch from which this branch was created. Format:
	// projects/{project_id}/branches/{branch_id}
	SourceBranch types.String `tfsdk:"source_branch"`
	// The Log Sequence Number (LSN) on the source branch from which this branch
	// was created.
	SourceBranchLsn types.String `tfsdk:"source_branch_lsn"`
	// The point in time on the source branch from which this branch was
	// created.
	SourceBranchTime timetypes.RFC3339 `tfsdk:"source_branch_time"`
	// The snapshot this branch was restored from. Set only for branches created
	// by restoring a snapshot; unset for all other branches. Format:
	// projects/{project_id}/snapshots/{snapshot_id}
	SourceSnapshot types.String `tfsdk:"source_snapshot"`
	// A timestamp indicating when the `current_state` began.
	StateChangeTime timetypes.RFC3339 `tfsdk:"state_change_time"`
}

func (to *BranchStatus_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from BranchStatus_SdkV2) {
}

func (to *BranchStatus_SdkV2) SyncFieldsDuringRead(ctx context.Context, from BranchStatus_SdkV2) {
}

func (m BranchStatus_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["branch_id"] = attrs["branch_id"].SetComputed()
	attrs["current_state"] = attrs["current_state"].SetComputed()
	attrs["default"] = attrs["default"].SetComputed()
	attrs["delete_time"] = attrs["delete_time"].SetComputed()
	attrs["expire_time"] = attrs["expire_time"].SetComputed()
	attrs["is_protected"] = attrs["is_protected"].SetComputed()
	attrs["logical_size_bytes"] = attrs["logical_size_bytes"].SetComputed()
	attrs["pending_state"] = attrs["pending_state"].SetComputed()
	attrs["purge_time"] = attrs["purge_time"].SetComputed()
	attrs["source_branch"] = attrs["source_branch"].SetComputed()
	attrs["source_branch_lsn"] = attrs["source_branch_lsn"].SetComputed()
	attrs["source_branch_time"] = attrs["source_branch_time"].SetComputed()
	attrs["source_snapshot"] = attrs["source_snapshot"].SetComputed()
	attrs["state_change_time"] = attrs["state_change_time"].SetComputed()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in BranchStatus.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m BranchStatus_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, BranchStatus_SdkV2
// only implements ToObjectValue() and Type().
func (m BranchStatus_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"branch_id":          m.BranchId,
			"current_state":      m.CurrentState,
			"default":            m.Default,
			"delete_time":        m.DeleteTime,
			"expire_time":        m.ExpireTime,
			"is_protected":       m.IsProtected,
			"logical_size_bytes": m.LogicalSizeBytes,
			"pending_state":      m.PendingState,
			"purge_time":         m.PurgeTime,
			"source_branch":      m.SourceBranch,
			"source_branch_lsn":  m.SourceBranchLsn,
			"source_branch_time": m.SourceBranchTime,
			"source_snapshot":    m.SourceSnapshot,
			"state_change_time":  m.StateChangeTime,
		})
}

// Type implements basetypes.ObjectValuable.
func (m BranchStatus_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"branch_id":          types.StringType,
			"current_state":      types.StringType,
			"default":            types.BoolType,
			"delete_time":        timetypes.RFC3339{}.Type(ctx),
			"expire_time":        timetypes.RFC3339{}.Type(ctx),
			"is_protected":       types.BoolType,
			"logical_size_bytes": types.Int64Type,
			"pending_state":      types.StringType,
			"purge_time":         timetypes.RFC3339{}.Type(ctx),
			"source_branch":      types.StringType,
			"source_branch_lsn":  types.StringType,
			"source_branch_time": timetypes.RFC3339{}.Type(ctx),
			"source_snapshot":    types.StringType,
			"state_change_time":  timetypes.RFC3339{}.Type(ctx),
		},
	}
}

type Catalog_SdkV2 struct {
	// The ID chosen when the catalog was created, which is also its name in
	// Unity Catalog. It is the last segment of the name field.
	CatalogId types.String `tfsdk:"catalog_id"`
	// A timestamp indicating when the catalog was created.
	CreateTime timetypes.RFC3339 `tfsdk:"create_time"`
	// Output only. The full resource path of the catalog.
	//
	// Format: "catalogs/{catalog_id}".
	Name types.String `tfsdk:"name"`
	// The desired state of the Catalog. The catalog has no update method, so
	// the spec is fixed when the catalog is created.
	Spec types.List `tfsdk:"spec"`
	// The observed state of the Catalog.
	Status types.List `tfsdk:"status"`
	// The immutable UUID that identifies the catalog, assigned when the catalog
	// is created.
	Uid types.String `tfsdk:"uid"`
	// A timestamp indicating when the catalog was last updated.
	UpdateTime timetypes.RFC3339 `tfsdk:"update_time"`
}

func (to *Catalog_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from Catalog_SdkV2) {
	if !from.Spec.IsUnknown() && !from.Spec.IsNull() {
		// Spec is an input only field and not returned by the service, so we keep the value from the prior state.
		to.Spec = from.Spec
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
	if !from.Status.IsNull() && !from.Status.IsUnknown() {
		if toStatus, ok := to.GetStatus(ctx); ok {
			if fromStatus, ok := from.GetStatus(ctx); ok {
				// Recursively sync the fields of Status
				toStatus.SyncFieldsDuringCreateOrUpdate(ctx, fromStatus)
				to.SetStatus(ctx, toStatus)
			}
		}
	}
}

func (to *Catalog_SdkV2) SyncFieldsDuringRead(ctx context.Context, from Catalog_SdkV2) {
	if !from.Spec.IsUnknown() && !from.Spec.IsNull() {
		// Spec is an input only field and not returned by the service, so we keep the value from the prior state.
		to.Spec = from.Spec
	}
	if !from.Spec.IsNull() && !from.Spec.IsUnknown() {
		if toSpec, ok := to.GetSpec(ctx); ok {
			if fromSpec, ok := from.GetSpec(ctx); ok {
				toSpec.SyncFieldsDuringRead(ctx, fromSpec)
				to.SetSpec(ctx, toSpec)
			}
		}
	}
	if !from.Status.IsNull() && !from.Status.IsUnknown() {
		if toStatus, ok := to.GetStatus(ctx); ok {
			if fromStatus, ok := from.GetStatus(ctx); ok {
				toStatus.SyncFieldsDuringRead(ctx, fromStatus)
				to.SetStatus(ctx, toStatus)
			}
		}
	}
}

func (m Catalog_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["catalog_id"] = attrs["catalog_id"].SetComputed()
	attrs["create_time"] = attrs["create_time"].SetComputed()
	attrs["name"] = attrs["name"].SetOptional()
	attrs["spec"] = attrs["spec"].SetOptional()
	attrs["spec"] = attrs["spec"].SetComputed()
	attrs["spec"] = attrs["spec"].(tfschema.ListNestedAttributeBuilder).AddPlanModifier(listplanmodifier.UseStateForUnknown()).(tfschema.AttributeBuilder)
	attrs["spec"] = attrs["spec"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["status"] = attrs["status"].SetComputed()
	attrs["status"] = attrs["status"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["uid"] = attrs["uid"].SetComputed()
	attrs["update_time"] = attrs["update_time"].SetComputed()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in Catalog.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m Catalog_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"spec":   reflect.TypeFor[CatalogCatalogSpec_SdkV2](),
		"status": reflect.TypeFor[CatalogCatalogStatus_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, Catalog_SdkV2
// only implements ToObjectValue() and Type().
func (m Catalog_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"catalog_id":  m.CatalogId,
			"create_time": m.CreateTime,
			"name":        m.Name,
			"spec":        m.Spec,
			"status":      m.Status,
			"uid":         m.Uid,
			"update_time": m.UpdateTime,
		})
}

// Type implements basetypes.ObjectValuable.
func (m Catalog_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"catalog_id":  types.StringType,
			"create_time": timetypes.RFC3339{}.Type(ctx),
			"name":        types.StringType,
			"spec": basetypes.ListType{
				ElemType: CatalogCatalogSpec_SdkV2{}.Type(ctx),
			},
			"status": basetypes.ListType{
				ElemType: CatalogCatalogStatus_SdkV2{}.Type(ctx),
			},
			"uid":         types.StringType,
			"update_time": timetypes.RFC3339{}.Type(ctx),
		},
	}
}

// GetSpec returns the value of the Spec field in Catalog_SdkV2 as
// a CatalogCatalogSpec_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *Catalog_SdkV2) GetSpec(ctx context.Context) (CatalogCatalogSpec_SdkV2, bool) {
	var e CatalogCatalogSpec_SdkV2
	if m.Spec.IsNull() || m.Spec.IsUnknown() {
		return e, false
	}
	var v []CatalogCatalogSpec_SdkV2
	d := m.Spec.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetSpec sets the value of the Spec field in Catalog_SdkV2.
func (m *Catalog_SdkV2) SetSpec(ctx context.Context, v CatalogCatalogSpec_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["spec"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Spec = types.ListValueMust(t, vs)
}

// GetStatus returns the value of the Status field in Catalog_SdkV2 as
// a CatalogCatalogStatus_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *Catalog_SdkV2) GetStatus(ctx context.Context) (CatalogCatalogStatus_SdkV2, bool) {
	var e CatalogCatalogStatus_SdkV2
	if m.Status.IsNull() || m.Status.IsUnknown() {
		return e, false
	}
	var v []CatalogCatalogStatus_SdkV2
	d := m.Status.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetStatus sets the value of the Status field in Catalog_SdkV2.
func (m *Catalog_SdkV2) SetStatus(ctx context.Context, v CatalogCatalogStatus_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["status"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Status = types.ListValueMust(t, vs)
}

// The desired state of the Catalog.
type CatalogCatalogSpec_SdkV2 struct {
	// The resource path of the branch that holds the Postgres database. The
	// branch must have a read-write compute endpoint.
	//
	// Format: projects/{project_id}/branches/{branch_id}.
	Branch types.String `tfsdk:"branch"`
	// If set to true, the specified postgres_database is created on behalf of
	// the calling user if it does not already exist. In this case, the calling
	// user has a role created for them in Postgres if they do not already have
	// one.
	//
	// Defaults to false, meaning that the request fails if the specified
	// postgres_database does not already exist.
	CreateDatabaseIfMissing types.Bool `tfsdk:"create_database_if_missing"`
	// The name of the Postgres database inside the specified Lakebase project
	// and branch to be associated with the UC catalog. This database must
	// already exist, unless create_database_if_missing is set to true on
	// creation. The system databases postgres, databricks_system, template0 and
	// template1 cannot be registered.
	//
	// A database can only be registered with one UC catalog at a time. To
	// re-register a database with a different catalog, the existing catalog
	// must be deleted first.
	//
	// A child branch inherits the fact of parent's registration. This means the
	// same-named database in a child branch cannot be registered with a second
	// catalog while the parent's registration exists. To allow registering the
	// database of a child branch, drop and recreate the database on the child
	// branch. This removes the fact of parent's registration from this branch
	// only.
	//
	// Doing Point In Time Restore (PITR) prior to the moment before the
	// Postgres DB was registered in the Catalog drops the fact of registration
	// of the database. So the user should avoid doing so.
	PostgresDatabase types.String `tfsdk:"postgres_database"`
}

func (to *CatalogCatalogSpec_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from CatalogCatalogSpec_SdkV2) {
}

func (to *CatalogCatalogSpec_SdkV2) SyncFieldsDuringRead(ctx context.Context, from CatalogCatalogSpec_SdkV2) {
}

func (m CatalogCatalogSpec_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["branch"] = attrs["branch"].SetOptional()
	attrs["create_database_if_missing"] = attrs["create_database_if_missing"].SetOptional()
	attrs["postgres_database"] = attrs["postgres_database"].SetRequired()
	attrs["postgres_database"] = attrs["postgres_database"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.RequiresReplace()).(tfschema.AttributeBuilder)

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in CatalogCatalogSpec.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m CatalogCatalogSpec_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, CatalogCatalogSpec_SdkV2
// only implements ToObjectValue() and Type().
func (m CatalogCatalogSpec_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"branch":                     m.Branch,
			"create_database_if_missing": m.CreateDatabaseIfMissing,
			"postgres_database":          m.PostgresDatabase,
		})
}

// Type implements basetypes.ObjectValuable.
func (m CatalogCatalogSpec_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"branch":                     types.StringType,
			"create_database_if_missing": types.BoolType,
			"postgres_database":          types.StringType,
		},
	}
}

// The observed state of the Catalog.
type CatalogCatalogStatus_SdkV2 struct {
	// The resource path of the branch associated with the catalog.
	//
	// Format: projects/{project_id}/branches/{branch_id}.
	Branch types.String `tfsdk:"branch"`
	// The name of the Postgres database associated with the catalog.
	PostgresDatabase types.String `tfsdk:"postgres_database"`
	// The resource path of the project associated with the catalog.
	//
	// Format: projects/{project_id}.
	Project types.String `tfsdk:"project"`
}

func (to *CatalogCatalogStatus_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from CatalogCatalogStatus_SdkV2) {
}

func (to *CatalogCatalogStatus_SdkV2) SyncFieldsDuringRead(ctx context.Context, from CatalogCatalogStatus_SdkV2) {
}

func (m CatalogCatalogStatus_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["branch"] = attrs["branch"].SetComputed()
	attrs["postgres_database"] = attrs["postgres_database"].SetComputed()
	attrs["project"] = attrs["project"].SetComputed()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in CatalogCatalogStatus.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m CatalogCatalogStatus_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, CatalogCatalogStatus_SdkV2
// only implements ToObjectValue() and Type().
func (m CatalogCatalogStatus_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"branch":            m.Branch,
			"postgres_database": m.PostgresDatabase,
			"project":           m.Project,
		})
}

// Type implements basetypes.ObjectValuable.
func (m CatalogCatalogStatus_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"branch":            types.StringType,
			"postgres_database": types.StringType,
			"project":           types.StringType,
		},
	}
}

type CatalogOperationMetadata_SdkV2 struct {
}

func (to *CatalogOperationMetadata_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from CatalogOperationMetadata_SdkV2) {
}

func (to *CatalogOperationMetadata_SdkV2) SyncFieldsDuringRead(ctx context.Context, from CatalogOperationMetadata_SdkV2) {
}

func (m CatalogOperationMetadata_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in CatalogOperationMetadata.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m CatalogOperationMetadata_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, CatalogOperationMetadata_SdkV2
// only implements ToObjectValue() and Type().
func (m CatalogOperationMetadata_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{})
}

// Type implements basetypes.ObjectValuable.
func (m CatalogOperationMetadata_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{},
	}
}

// A Lakebase CDF configuration (CdfConfig): one per Postgres schema per
// database, replicating that schema's tables into a Unity Catalog schema.
// Immutable once created.
type CdfConfig_SdkV2 struct {
	// The Unity Catalog catalog that replicated tables are written into. Set at
	// creation; the CdfConfig is immutable.
	Catalog types.String `tfsdk:"catalog"`
	// The user-specified id; equals the final segment of `name`. Defaults to
	// the Postgres schema name for configs without an explicit id.
	CdfConfigId types.String `tfsdk:"cdf_config_id"`
	// When the CdfConfig was created.
	CreateTime timetypes.RFC3339 `tfsdk:"create_time"`
	// Output only. The full resource name of the CdfConfig. Format:
	// projects/{project}/branches/{branch}/databases/{database}/cdf-configs/{cdf_config}
	Name types.String `tfsdk:"name"`
	// The Postgres schema this CdfConfig replicates from. Unique within the
	// parent database. Set at creation; the CdfConfig is immutable.
	PostgresSchema types.String `tfsdk:"postgres_schema"`
	// The Unity Catalog schema that replicated tables are written into. Set at
	// creation; the CdfConfig is immutable.
	Schema types.String `tfsdk:"schema"`
	// The service principal (application id) whose identity authorizes this
	// change data feed's ongoing writes to Unity Catalog. When unset, writes
	// are authorized as the creating identity. Changing it requires a new
	// CdfConfig, which writes to new Delta tables. Create rejects this field
	// unless run-as is enabled for Lakebase CDF in the workspace, and rejects
	// the caller's own identity. The caller also needs the Service Principal
	// User role on the service principal.
	ServicePrincipal types.String `tfsdk:"service_principal"`
}

func (to *CdfConfig_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from CdfConfig_SdkV2) {
}

func (to *CdfConfig_SdkV2) SyncFieldsDuringRead(ctx context.Context, from CdfConfig_SdkV2) {
}

func (m CdfConfig_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["catalog"] = attrs["catalog"].SetRequired()
	attrs["catalog"] = attrs["catalog"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.RequiresReplace()).(tfschema.AttributeBuilder)
	attrs["cdf_config_id"] = attrs["cdf_config_id"].SetComputed()
	attrs["create_time"] = attrs["create_time"].SetComputed()
	attrs["name"] = attrs["name"].SetOptional()
	attrs["postgres_schema"] = attrs["postgres_schema"].SetRequired()
	attrs["postgres_schema"] = attrs["postgres_schema"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.RequiresReplace()).(tfschema.AttributeBuilder)
	attrs["schema"] = attrs["schema"].SetRequired()
	attrs["schema"] = attrs["schema"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.RequiresReplace()).(tfschema.AttributeBuilder)
	attrs["service_principal"] = attrs["service_principal"].SetOptional()
	attrs["service_principal"] = attrs["service_principal"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.RequiresReplace()).(tfschema.AttributeBuilder)

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in CdfConfig.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m CdfConfig_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, CdfConfig_SdkV2
// only implements ToObjectValue() and Type().
func (m CdfConfig_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"catalog":           m.Catalog,
			"cdf_config_id":     m.CdfConfigId,
			"create_time":       m.CreateTime,
			"name":              m.Name,
			"postgres_schema":   m.PostgresSchema,
			"schema":            m.Schema,
			"service_principal": m.ServicePrincipal,
		})
}

// Type implements basetypes.ObjectValuable.
func (m CdfConfig_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"catalog":           types.StringType,
			"cdf_config_id":     types.StringType,
			"create_time":       timetypes.RFC3339{}.Type(ctx),
			"name":              types.StringType,
			"postgres_schema":   types.StringType,
			"schema":            types.StringType,
			"service_principal": types.StringType,
		},
	}
}

// Metadata for CdfConfig long-running operations. Intentionally empty today;
// fields (e.g. progress) may be added as the operation contract grows.
type CdfConfigOperationMetadata_SdkV2 struct {
}

func (to *CdfConfigOperationMetadata_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from CdfConfigOperationMetadata_SdkV2) {
}

func (to *CdfConfigOperationMetadata_SdkV2) SyncFieldsDuringRead(ctx context.Context, from CdfConfigOperationMetadata_SdkV2) {
}

func (m CdfConfigOperationMetadata_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in CdfConfigOperationMetadata.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m CdfConfigOperationMetadata_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, CdfConfigOperationMetadata_SdkV2
// only implements ToObjectValue() and Type().
func (m CdfConfigOperationMetadata_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{})
}

// Type implements basetypes.ObjectValuable.
func (m CdfConfigOperationMetadata_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{},
	}
}

// The read-only replication status of a single Postgres table replicated under
// a CdfConfig. One status exists per replicated table. It is created
// automatically and cannot be modified.
type CdfStatus_SdkV2 struct {
	// The high-watermark Log Sequence Number (LSN) committed to Delta Lake.
	CommittedLsn types.String `tfsdk:"committed_lsn"`
	// When replication for this table was first established. Omitted when no
	// Unity Catalog mapping is available to the caller.
	CreateTime timetypes.RFC3339 `tfsdk:"create_time"`
	// The last time changes for this table were written to Delta Lake. Omitted
	// until the table has a recorded write.
	LastSyncTime timetypes.RFC3339 `tfsdk:"last_sync_time"`
	// Output only. The full resource name of the CdfStatus. Format:
	// projects/{project}/branches/{branch}/databases/{database}/cdf-configs/{cdf_config}/cdf-statuses/{cdf_status}
	// The {cdf_status} segment is the Postgres table name.
	Name types.String `tfsdk:"name"`
	// The Postgres table being replicated.
	PostgresTable types.String `tfsdk:"postgres_table"`
	// The current replication state of this table.
	State types.String `tfsdk:"state"`
	// Human-readable detail for the current state (e.g. the skip/error reason).
	// Empty for healthy states.
	StatusDetail types.String `tfsdk:"status_detail"`
	// The Unity Catalog table receiving replicated data. Omitted when no Unity
	// Catalog mapping is available to the caller.
	UcTable types.String `tfsdk:"uc_table"`
}

func (to *CdfStatus_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from CdfStatus_SdkV2) {
}

func (to *CdfStatus_SdkV2) SyncFieldsDuringRead(ctx context.Context, from CdfStatus_SdkV2) {
}

func (m CdfStatus_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["committed_lsn"] = attrs["committed_lsn"].SetComputed()
	attrs["create_time"] = attrs["create_time"].SetComputed()
	attrs["last_sync_time"] = attrs["last_sync_time"].SetComputed()
	attrs["name"] = attrs["name"].SetOptional()
	attrs["postgres_table"] = attrs["postgres_table"].SetComputed()
	attrs["state"] = attrs["state"].SetComputed()
	attrs["status_detail"] = attrs["status_detail"].SetComputed()
	attrs["uc_table"] = attrs["uc_table"].SetComputed()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in CdfStatus.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m CdfStatus_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, CdfStatus_SdkV2
// only implements ToObjectValue() and Type().
func (m CdfStatus_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"committed_lsn":  m.CommittedLsn,
			"create_time":    m.CreateTime,
			"last_sync_time": m.LastSyncTime,
			"name":           m.Name,
			"postgres_table": m.PostgresTable,
			"state":          m.State,
			"status_detail":  m.StatusDetail,
			"uc_table":       m.UcTable,
		})
}

// Type implements basetypes.ObjectValuable.
func (m CdfStatus_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"committed_lsn":  types.StringType,
			"create_time":    timetypes.RFC3339{}.Type(ctx),
			"last_sync_time": timetypes.RFC3339{}.Type(ctx),
			"name":           types.StringType,
			"postgres_table": types.StringType,
			"state":          types.StringType,
			"status_detail":  types.StringType,
			"uc_table":       types.StringType,
		},
	}
}

type CreateBranchRequest_SdkV2 struct {
	// The Branch to create.
	Branch types.List `tfsdk:"branch"`
	// The ID to use for the Branch. This becomes the final component of the
	// branch's resource name. The ID is required and must be 1-63 characters
	// long, start with a lowercase letter, and contain only lowercase letters,
	// numbers, and hyphens. For example, `development` becomes
	// `projects/my-app/branches/development`.
	BranchId types.String `tfsdk:"-"`
	// The Project where this Branch will be created. Format:
	// projects/{project_id}
	Parent types.String `tfsdk:"-"`
	// If true, update the branch if it already exists instead of returning an
	// error.
	ReplaceExisting types.Bool `tfsdk:"-"`
}

func (to *CreateBranchRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from CreateBranchRequest_SdkV2) {
	if !from.Branch.IsNull() && !from.Branch.IsUnknown() {
		if toBranch, ok := to.GetBranch(ctx); ok {
			if fromBranch, ok := from.GetBranch(ctx); ok {
				// Recursively sync the fields of Branch
				toBranch.SyncFieldsDuringCreateOrUpdate(ctx, fromBranch)
				to.SetBranch(ctx, toBranch)
			}
		}
	}
	if !from.ReplaceExisting.IsUnknown() && !from.ReplaceExisting.IsNull() {
		// ReplaceExisting is an input only field and not returned by the service, so we keep the value from the prior state.
		to.ReplaceExisting = from.ReplaceExisting
	}
}

func (to *CreateBranchRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from CreateBranchRequest_SdkV2) {
	if !from.Branch.IsNull() && !from.Branch.IsUnknown() {
		if toBranch, ok := to.GetBranch(ctx); ok {
			if fromBranch, ok := from.GetBranch(ctx); ok {
				toBranch.SyncFieldsDuringRead(ctx, fromBranch)
				to.SetBranch(ctx, toBranch)
			}
		}
	}
	if !from.ReplaceExisting.IsUnknown() && !from.ReplaceExisting.IsNull() {
		// ReplaceExisting is an input only field and not returned by the service, so we keep the value from the prior state.
		to.ReplaceExisting = from.ReplaceExisting
	}
}

func (m CreateBranchRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["branch"] = attrs["branch"].SetRequired()
	attrs["branch"] = attrs["branch"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["parent"] = attrs["parent"].SetRequired()
	attrs["branch_id"] = attrs["branch_id"].SetRequired()
	attrs["replace_existing"] = attrs["replace_existing"].SetOptional()
	attrs["replace_existing"] = attrs["replace_existing"].SetComputed()
	attrs["replace_existing"] = attrs["replace_existing"].(tfschema.BoolAttributeBuilder).AddPlanModifier(boolplanmodifier.UseStateForUnknown()).(tfschema.AttributeBuilder)

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in CreateBranchRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m CreateBranchRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"branch": reflect.TypeFor[Branch_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, CreateBranchRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m CreateBranchRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"branch":           m.Branch,
			"branch_id":        m.BranchId,
			"parent":           m.Parent,
			"replace_existing": m.ReplaceExisting,
		})
}

// Type implements basetypes.ObjectValuable.
func (m CreateBranchRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"branch": basetypes.ListType{
				ElemType: Branch_SdkV2{}.Type(ctx),
			},
			"branch_id":        types.StringType,
			"parent":           types.StringType,
			"replace_existing": types.BoolType,
		},
	}
}

// GetBranch returns the value of the Branch field in CreateBranchRequest_SdkV2 as
// a Branch_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *CreateBranchRequest_SdkV2) GetBranch(ctx context.Context) (Branch_SdkV2, bool) {
	var e Branch_SdkV2
	if m.Branch.IsNull() || m.Branch.IsUnknown() {
		return e, false
	}
	var v []Branch_SdkV2
	d := m.Branch.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetBranch sets the value of the Branch field in CreateBranchRequest_SdkV2.
func (m *CreateBranchRequest_SdkV2) SetBranch(ctx context.Context, v Branch_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["branch"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Branch = types.ListValueMust(t, vs)
}

type CreateCatalogRequest_SdkV2 struct {
	Catalog types.List `tfsdk:"catalog"`
	// The ID of the catalog to create, which is also its name in Unity Catalog.
	// It becomes the last segment of the catalog's resource name,
	// catalogs/{catalog_id}.
	CatalogId types.String `tfsdk:"-"`
}

func (to *CreateCatalogRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from CreateCatalogRequest_SdkV2) {
	if !from.Catalog.IsNull() && !from.Catalog.IsUnknown() {
		if toCatalog, ok := to.GetCatalog(ctx); ok {
			if fromCatalog, ok := from.GetCatalog(ctx); ok {
				// Recursively sync the fields of Catalog
				toCatalog.SyncFieldsDuringCreateOrUpdate(ctx, fromCatalog)
				to.SetCatalog(ctx, toCatalog)
			}
		}
	}
}

func (to *CreateCatalogRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from CreateCatalogRequest_SdkV2) {
	if !from.Catalog.IsNull() && !from.Catalog.IsUnknown() {
		if toCatalog, ok := to.GetCatalog(ctx); ok {
			if fromCatalog, ok := from.GetCatalog(ctx); ok {
				toCatalog.SyncFieldsDuringRead(ctx, fromCatalog)
				to.SetCatalog(ctx, toCatalog)
			}
		}
	}
}

func (m CreateCatalogRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["catalog"] = attrs["catalog"].SetRequired()
	attrs["catalog"] = attrs["catalog"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["catalog_id"] = attrs["catalog_id"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in CreateCatalogRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m CreateCatalogRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"catalog": reflect.TypeFor[Catalog_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, CreateCatalogRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m CreateCatalogRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"catalog":    m.Catalog,
			"catalog_id": m.CatalogId,
		})
}

// Type implements basetypes.ObjectValuable.
func (m CreateCatalogRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"catalog": basetypes.ListType{
				ElemType: Catalog_SdkV2{}.Type(ctx),
			},
			"catalog_id": types.StringType,
		},
	}
}

// GetCatalog returns the value of the Catalog field in CreateCatalogRequest_SdkV2 as
// a Catalog_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *CreateCatalogRequest_SdkV2) GetCatalog(ctx context.Context) (Catalog_SdkV2, bool) {
	var e Catalog_SdkV2
	if m.Catalog.IsNull() || m.Catalog.IsUnknown() {
		return e, false
	}
	var v []Catalog_SdkV2
	d := m.Catalog.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetCatalog sets the value of the Catalog field in CreateCatalogRequest_SdkV2.
func (m *CreateCatalogRequest_SdkV2) SetCatalog(ctx context.Context, v Catalog_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["catalog"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Catalog = types.ListValueMust(t, vs)
}

type CreateCdfConfigRequest_SdkV2 struct {
	// The CdfConfig to create. The catalog, schema, and postgres_schema fields
	// are required; service_principal is optional. All other fields are output
	// only and ignored on input.
	CdfConfig types.List `tfsdk:"cdf_config"`
	// The user-specified id for the CdfConfig, forming the final segment of its
	// resource name. Must match the pattern `[a-z][a-z0-9_]{0,62}`. Defaults to
	// the Postgres schema name when omitted.
	CdfConfigId types.String `tfsdk:"-"`
	// The parent database under which to create the CdfConfig. Format:
	// projects/{project}/branches/{branch}/databases/{database}
	Parent types.String `tfsdk:"-"`
}

func (to *CreateCdfConfigRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from CreateCdfConfigRequest_SdkV2) {
	if !from.CdfConfig.IsNull() && !from.CdfConfig.IsUnknown() {
		if toCdfConfig, ok := to.GetCdfConfig(ctx); ok {
			if fromCdfConfig, ok := from.GetCdfConfig(ctx); ok {
				// Recursively sync the fields of CdfConfig
				toCdfConfig.SyncFieldsDuringCreateOrUpdate(ctx, fromCdfConfig)
				to.SetCdfConfig(ctx, toCdfConfig)
			}
		}
	}
}

func (to *CreateCdfConfigRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from CreateCdfConfigRequest_SdkV2) {
	if !from.CdfConfig.IsNull() && !from.CdfConfig.IsUnknown() {
		if toCdfConfig, ok := to.GetCdfConfig(ctx); ok {
			if fromCdfConfig, ok := from.GetCdfConfig(ctx); ok {
				toCdfConfig.SyncFieldsDuringRead(ctx, fromCdfConfig)
				to.SetCdfConfig(ctx, toCdfConfig)
			}
		}
	}
}

func (m CreateCdfConfigRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["cdf_config"] = attrs["cdf_config"].SetRequired()
	attrs["cdf_config"] = attrs["cdf_config"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["parent"] = attrs["parent"].SetRequired()
	attrs["cdf_config_id"] = attrs["cdf_config_id"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in CreateCdfConfigRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m CreateCdfConfigRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"cdf_config": reflect.TypeFor[CdfConfig_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, CreateCdfConfigRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m CreateCdfConfigRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"cdf_config":    m.CdfConfig,
			"cdf_config_id": m.CdfConfigId,
			"parent":        m.Parent,
		})
}

// Type implements basetypes.ObjectValuable.
func (m CreateCdfConfigRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"cdf_config": basetypes.ListType{
				ElemType: CdfConfig_SdkV2{}.Type(ctx),
			},
			"cdf_config_id": types.StringType,
			"parent":        types.StringType,
		},
	}
}

// GetCdfConfig returns the value of the CdfConfig field in CreateCdfConfigRequest_SdkV2 as
// a CdfConfig_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *CreateCdfConfigRequest_SdkV2) GetCdfConfig(ctx context.Context) (CdfConfig_SdkV2, bool) {
	var e CdfConfig_SdkV2
	if m.CdfConfig.IsNull() || m.CdfConfig.IsUnknown() {
		return e, false
	}
	var v []CdfConfig_SdkV2
	d := m.CdfConfig.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetCdfConfig sets the value of the CdfConfig field in CreateCdfConfigRequest_SdkV2.
func (m *CreateCdfConfigRequest_SdkV2) SetCdfConfig(ctx context.Context, v CdfConfig_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["cdf_config"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.CdfConfig = types.ListValueMust(t, vs)
}

type CreateDataApiRequest_SdkV2 struct {
	// The Data API configuration to create.
	DataApi types.List `tfsdk:"data_api"`
	// Parent database:
	// projects/{project_id}/branches/{branch_id}/databases/{database_id}
	Parent types.String `tfsdk:"-"`
}

func (to *CreateDataApiRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from CreateDataApiRequest_SdkV2) {
	if !from.DataApi.IsNull() && !from.DataApi.IsUnknown() {
		if toDataApi, ok := to.GetDataApi(ctx); ok {
			if fromDataApi, ok := from.GetDataApi(ctx); ok {
				// Recursively sync the fields of DataApi
				toDataApi.SyncFieldsDuringCreateOrUpdate(ctx, fromDataApi)
				to.SetDataApi(ctx, toDataApi)
			}
		}
	}
}

func (to *CreateDataApiRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from CreateDataApiRequest_SdkV2) {
	if !from.DataApi.IsNull() && !from.DataApi.IsUnknown() {
		if toDataApi, ok := to.GetDataApi(ctx); ok {
			if fromDataApi, ok := from.GetDataApi(ctx); ok {
				toDataApi.SyncFieldsDuringRead(ctx, fromDataApi)
				to.SetDataApi(ctx, toDataApi)
			}
		}
	}
}

func (m CreateDataApiRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["data_api"] = attrs["data_api"].SetRequired()
	attrs["data_api"] = attrs["data_api"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["parent"] = attrs["parent"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in CreateDataApiRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m CreateDataApiRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"data_api": reflect.TypeFor[DataApi_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, CreateDataApiRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m CreateDataApiRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"data_api": m.DataApi,
			"parent":   m.Parent,
		})
}

// Type implements basetypes.ObjectValuable.
func (m CreateDataApiRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"data_api": basetypes.ListType{
				ElemType: DataApi_SdkV2{}.Type(ctx),
			},
			"parent": types.StringType,
		},
	}
}

// GetDataApi returns the value of the DataApi field in CreateDataApiRequest_SdkV2 as
// a DataApi_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *CreateDataApiRequest_SdkV2) GetDataApi(ctx context.Context) (DataApi_SdkV2, bool) {
	var e DataApi_SdkV2
	if m.DataApi.IsNull() || m.DataApi.IsUnknown() {
		return e, false
	}
	var v []DataApi_SdkV2
	d := m.DataApi.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetDataApi sets the value of the DataApi field in CreateDataApiRequest_SdkV2.
func (m *CreateDataApiRequest_SdkV2) SetDataApi(ctx context.Context, v DataApi_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["data_api"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.DataApi = types.ListValueMust(t, vs)
}

type CreateDatabaseRequest_SdkV2 struct {
	// The desired specification of a Database.
	Database types.List `tfsdk:"database"`
	// The ID used to identify and manage the Database resource through the API.
	// The Postgres database name is specified in `spec.postgres_database`.
	//
	// This value should be 3-63 characters, start with a lowercase letter, end
	// with a lowercase letter or digit, and contain only lowercase letters,
	// digits, and hyphens.
	//
	// If database_id is not specified in the request, it is generated
	// automatically.
	DatabaseId types.String `tfsdk:"-"`
	// The Branch where this Database will be created. Format:
	// projects/{project_id}/branches/{branch_id}
	Parent types.String `tfsdk:"-"`
	// If true, update the database if it already exists instead of returning an
	// error. This requires `database_id` to be set. Without `database_id`, the
	// request follows the normal create path and fails if the database name
	// already exists.
	ReplaceExisting types.Bool `tfsdk:"-"`
}

func (to *CreateDatabaseRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from CreateDatabaseRequest_SdkV2) {
	if !from.Database.IsNull() && !from.Database.IsUnknown() {
		if toDatabase, ok := to.GetDatabase(ctx); ok {
			if fromDatabase, ok := from.GetDatabase(ctx); ok {
				// Recursively sync the fields of Database
				toDatabase.SyncFieldsDuringCreateOrUpdate(ctx, fromDatabase)
				to.SetDatabase(ctx, toDatabase)
			}
		}
	}
	if !from.ReplaceExisting.IsUnknown() && !from.ReplaceExisting.IsNull() {
		// ReplaceExisting is an input only field and not returned by the service, so we keep the value from the prior state.
		to.ReplaceExisting = from.ReplaceExisting
	}
}

func (to *CreateDatabaseRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from CreateDatabaseRequest_SdkV2) {
	if !from.Database.IsNull() && !from.Database.IsUnknown() {
		if toDatabase, ok := to.GetDatabase(ctx); ok {
			if fromDatabase, ok := from.GetDatabase(ctx); ok {
				toDatabase.SyncFieldsDuringRead(ctx, fromDatabase)
				to.SetDatabase(ctx, toDatabase)
			}
		}
	}
	if !from.ReplaceExisting.IsUnknown() && !from.ReplaceExisting.IsNull() {
		// ReplaceExisting is an input only field and not returned by the service, so we keep the value from the prior state.
		to.ReplaceExisting = from.ReplaceExisting
	}
}

func (m CreateDatabaseRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["database"] = attrs["database"].SetRequired()
	attrs["database"] = attrs["database"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["parent"] = attrs["parent"].SetRequired()
	attrs["database_id"] = attrs["database_id"].SetOptional()
	attrs["replace_existing"] = attrs["replace_existing"].SetOptional()
	attrs["replace_existing"] = attrs["replace_existing"].SetComputed()
	attrs["replace_existing"] = attrs["replace_existing"].(tfschema.BoolAttributeBuilder).AddPlanModifier(boolplanmodifier.UseStateForUnknown()).(tfschema.AttributeBuilder)

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in CreateDatabaseRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m CreateDatabaseRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"database": reflect.TypeFor[Database_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, CreateDatabaseRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m CreateDatabaseRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"database":         m.Database,
			"database_id":      m.DatabaseId,
			"parent":           m.Parent,
			"replace_existing": m.ReplaceExisting,
		})
}

// Type implements basetypes.ObjectValuable.
func (m CreateDatabaseRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"database": basetypes.ListType{
				ElemType: Database_SdkV2{}.Type(ctx),
			},
			"database_id":      types.StringType,
			"parent":           types.StringType,
			"replace_existing": types.BoolType,
		},
	}
}

// GetDatabase returns the value of the Database field in CreateDatabaseRequest_SdkV2 as
// a Database_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *CreateDatabaseRequest_SdkV2) GetDatabase(ctx context.Context) (Database_SdkV2, bool) {
	var e Database_SdkV2
	if m.Database.IsNull() || m.Database.IsUnknown() {
		return e, false
	}
	var v []Database_SdkV2
	d := m.Database.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetDatabase sets the value of the Database field in CreateDatabaseRequest_SdkV2.
func (m *CreateDatabaseRequest_SdkV2) SetDatabase(ctx context.Context, v Database_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["database"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Database = types.ListValueMust(t, vs)
}

type CreateEndpointRequest_SdkV2 struct {
	// The endpoint to create. Only `spec` is read from this message; the system
	// sets the other fields.
	Endpoint types.List `tfsdk:"endpoint"`
	// The ID to use for the endpoint. It becomes the final segment of the
	// endpoint's resource name,
	// `projects/{project_id}/branches/{branch_id}/endpoints/{endpoint_id}`. The
	// ID must be 3 to 63 characters long, start with a lowercase letter, end
	// with a lowercase letter or digit, and contain only lowercase letters,
	// digits, and hyphens.
	EndpointId types.String `tfsdk:"-"`
	// The Branch where this Endpoint will be created. Format:
	// projects/{project_id}/branches/{branch_id}
	Parent types.String `tfsdk:"-"`
	// If true, update the endpoint if it already exists instead of returning an
	// error. The request's `spec.endpoint_type` must match the existing
	// endpoint's type, and the other `spec` fields are applied as an update.
	// Use this to configure the read-write endpoint that was created together
	// with the branch.
	ReplaceExisting types.Bool `tfsdk:"-"`
}

func (to *CreateEndpointRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from CreateEndpointRequest_SdkV2) {
	if !from.Endpoint.IsNull() && !from.Endpoint.IsUnknown() {
		if toEndpoint, ok := to.GetEndpoint(ctx); ok {
			if fromEndpoint, ok := from.GetEndpoint(ctx); ok {
				// Recursively sync the fields of Endpoint
				toEndpoint.SyncFieldsDuringCreateOrUpdate(ctx, fromEndpoint)
				to.SetEndpoint(ctx, toEndpoint)
			}
		}
	}
	if !from.ReplaceExisting.IsUnknown() && !from.ReplaceExisting.IsNull() {
		// ReplaceExisting is an input only field and not returned by the service, so we keep the value from the prior state.
		to.ReplaceExisting = from.ReplaceExisting
	}
}

func (to *CreateEndpointRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from CreateEndpointRequest_SdkV2) {
	if !from.Endpoint.IsNull() && !from.Endpoint.IsUnknown() {
		if toEndpoint, ok := to.GetEndpoint(ctx); ok {
			if fromEndpoint, ok := from.GetEndpoint(ctx); ok {
				toEndpoint.SyncFieldsDuringRead(ctx, fromEndpoint)
				to.SetEndpoint(ctx, toEndpoint)
			}
		}
	}
	if !from.ReplaceExisting.IsUnknown() && !from.ReplaceExisting.IsNull() {
		// ReplaceExisting is an input only field and not returned by the service, so we keep the value from the prior state.
		to.ReplaceExisting = from.ReplaceExisting
	}
}

func (m CreateEndpointRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["endpoint"] = attrs["endpoint"].SetRequired()
	attrs["endpoint"] = attrs["endpoint"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["parent"] = attrs["parent"].SetRequired()
	attrs["endpoint_id"] = attrs["endpoint_id"].SetRequired()
	attrs["replace_existing"] = attrs["replace_existing"].SetOptional()
	attrs["replace_existing"] = attrs["replace_existing"].SetComputed()
	attrs["replace_existing"] = attrs["replace_existing"].(tfschema.BoolAttributeBuilder).AddPlanModifier(boolplanmodifier.UseStateForUnknown()).(tfschema.AttributeBuilder)

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in CreateEndpointRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m CreateEndpointRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"endpoint": reflect.TypeFor[Endpoint_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, CreateEndpointRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m CreateEndpointRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"endpoint":         m.Endpoint,
			"endpoint_id":      m.EndpointId,
			"parent":           m.Parent,
			"replace_existing": m.ReplaceExisting,
		})
}

// Type implements basetypes.ObjectValuable.
func (m CreateEndpointRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"endpoint": basetypes.ListType{
				ElemType: Endpoint_SdkV2{}.Type(ctx),
			},
			"endpoint_id":      types.StringType,
			"parent":           types.StringType,
			"replace_existing": types.BoolType,
		},
	}
}

// GetEndpoint returns the value of the Endpoint field in CreateEndpointRequest_SdkV2 as
// a Endpoint_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *CreateEndpointRequest_SdkV2) GetEndpoint(ctx context.Context) (Endpoint_SdkV2, bool) {
	var e Endpoint_SdkV2
	if m.Endpoint.IsNull() || m.Endpoint.IsUnknown() {
		return e, false
	}
	var v []Endpoint_SdkV2
	d := m.Endpoint.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetEndpoint sets the value of the Endpoint field in CreateEndpointRequest_SdkV2.
func (m *CreateEndpointRequest_SdkV2) SetEndpoint(ctx context.Context, v Endpoint_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["endpoint"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Endpoint = types.ListValueMust(t, vs)
}

type CreateMigrationRequest_SdkV2 struct {
	// Required. The migration to create.
	Migration types.List `tfsdk:"migration"`
	// Required. The ID to use for the migration. It becomes the final component
	// of the resource name (`migrations/{migration_id}`). It must be 1-63
	// characters long, start with a lowercase letter, and contain only
	// lowercase letters, numbers, and hyphens.
	MigrationId types.String `tfsdk:"-"`
}

func (to *CreateMigrationRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from CreateMigrationRequest_SdkV2) {
	if !from.Migration.IsNull() && !from.Migration.IsUnknown() {
		if toMigration, ok := to.GetMigration(ctx); ok {
			if fromMigration, ok := from.GetMigration(ctx); ok {
				// Recursively sync the fields of Migration
				toMigration.SyncFieldsDuringCreateOrUpdate(ctx, fromMigration)
				to.SetMigration(ctx, toMigration)
			}
		}
	}
}

func (to *CreateMigrationRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from CreateMigrationRequest_SdkV2) {
	if !from.Migration.IsNull() && !from.Migration.IsUnknown() {
		if toMigration, ok := to.GetMigration(ctx); ok {
			if fromMigration, ok := from.GetMigration(ctx); ok {
				toMigration.SyncFieldsDuringRead(ctx, fromMigration)
				to.SetMigration(ctx, toMigration)
			}
		}
	}
}

func (m CreateMigrationRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["migration"] = attrs["migration"].SetRequired()
	attrs["migration"] = attrs["migration"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["migration_id"] = attrs["migration_id"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in CreateMigrationRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m CreateMigrationRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"migration": reflect.TypeFor[Migration_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, CreateMigrationRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m CreateMigrationRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"migration":    m.Migration,
			"migration_id": m.MigrationId,
		})
}

// Type implements basetypes.ObjectValuable.
func (m CreateMigrationRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"migration": basetypes.ListType{
				ElemType: Migration_SdkV2{}.Type(ctx),
			},
			"migration_id": types.StringType,
		},
	}
}

// GetMigration returns the value of the Migration field in CreateMigrationRequest_SdkV2 as
// a Migration_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *CreateMigrationRequest_SdkV2) GetMigration(ctx context.Context) (Migration_SdkV2, bool) {
	var e Migration_SdkV2
	if m.Migration.IsNull() || m.Migration.IsUnknown() {
		return e, false
	}
	var v []Migration_SdkV2
	d := m.Migration.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetMigration sets the value of the Migration field in CreateMigrationRequest_SdkV2.
func (m *CreateMigrationRequest_SdkV2) SetMigration(ctx context.Context, v Migration_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["migration"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Migration = types.ListValueMust(t, vs)
}

type CreateProjectRequest_SdkV2 struct {
	// The Project to create.
	Project types.List `tfsdk:"project"`
	// The ID to use for the project. It becomes the final segment of the
	// project's resource name, `projects/{project_id}`. The ID must be 3 to 63
	// characters long, start with a lowercase letter, end with a lowercase
	// letter or digit, and contain only lowercase letters, digits, and hyphens.
	// The ID of a soft-deleted project stays reserved until that project is
	// permanently deleted.
	ProjectId types.String `tfsdk:"-"`
}

func (to *CreateProjectRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from CreateProjectRequest_SdkV2) {
	if !from.Project.IsNull() && !from.Project.IsUnknown() {
		if toProject, ok := to.GetProject(ctx); ok {
			if fromProject, ok := from.GetProject(ctx); ok {
				// Recursively sync the fields of Project
				toProject.SyncFieldsDuringCreateOrUpdate(ctx, fromProject)
				to.SetProject(ctx, toProject)
			}
		}
	}
}

func (to *CreateProjectRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from CreateProjectRequest_SdkV2) {
	if !from.Project.IsNull() && !from.Project.IsUnknown() {
		if toProject, ok := to.GetProject(ctx); ok {
			if fromProject, ok := from.GetProject(ctx); ok {
				toProject.SyncFieldsDuringRead(ctx, fromProject)
				to.SetProject(ctx, toProject)
			}
		}
	}
}

func (m CreateProjectRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["project"] = attrs["project"].SetRequired()
	attrs["project"] = attrs["project"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["project_id"] = attrs["project_id"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in CreateProjectRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m CreateProjectRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"project": reflect.TypeFor[Project_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, CreateProjectRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m CreateProjectRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"project":    m.Project,
			"project_id": m.ProjectId,
		})
}

// Type implements basetypes.ObjectValuable.
func (m CreateProjectRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"project": basetypes.ListType{
				ElemType: Project_SdkV2{}.Type(ctx),
			},
			"project_id": types.StringType,
		},
	}
}

// GetProject returns the value of the Project field in CreateProjectRequest_SdkV2 as
// a Project_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *CreateProjectRequest_SdkV2) GetProject(ctx context.Context) (Project_SdkV2, bool) {
	var e Project_SdkV2
	if m.Project.IsNull() || m.Project.IsUnknown() {
		return e, false
	}
	var v []Project_SdkV2
	d := m.Project.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetProject sets the value of the Project field in CreateProjectRequest_SdkV2.
func (m *CreateProjectRequest_SdkV2) SetProject(ctx context.Context, v Project_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["project"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Project = types.ListValueMust(t, vs)
}

type CreateRoleRequest_SdkV2 struct {
	// The Branch where this Role is created. Format:
	// projects/{project_id}/branches/{branch_id}
	Parent types.String `tfsdk:"-"`
	// If true, update the role if it already exists instead of returning an
	// error. This requires `role_id` to be set. Without `role_id`, the request
	// follows the normal create path and fails if the role name already exists.
	//
	// When the role already exists, only mutable fields are updated. Attributes
	// omitted from the request retain their current values. Set an attribute
	// explicitly to false to disable it. `identity_type`, `auth_method`, and
	// `postgres_role` retain their existing values. Omit these fields or supply
	// their current values. A differing supplied value returns
	// INVALID_PARAMETER_VALUE and rejects the entire request, including changes
	// to mutable fields. `membership_roles` is overwritten, not merged. Leaving
	// `membership_roles` empty clears all of the role's existing memberships,
	// including `DATABRICKS_SUPERUSER`. Always send the complete desired list
	// of memberships when using this field.
	ReplaceExisting types.Bool `tfsdk:"-"`
	// The desired specification of a Role.
	Role types.List `tfsdk:"role"`
	// The ID used to identify and manage the Role resource through the API. The
	// Postgres role name is specified in `spec.postgres_role`.
	//
	// This value should be 3-63 characters, start with a lowercase letter, end
	// with a lowercase letter or digit, and contain only lowercase letters,
	// digits, and hyphens.
	//
	// If role_id is not specified in the request, it is generated
	// automatically.
	RoleId types.String `tfsdk:"-"`
}

func (to *CreateRoleRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from CreateRoleRequest_SdkV2) {
	if !from.ReplaceExisting.IsUnknown() && !from.ReplaceExisting.IsNull() {
		// ReplaceExisting is an input only field and not returned by the service, so we keep the value from the prior state.
		to.ReplaceExisting = from.ReplaceExisting
	}
	if !from.Role.IsNull() && !from.Role.IsUnknown() {
		if toRole, ok := to.GetRole(ctx); ok {
			if fromRole, ok := from.GetRole(ctx); ok {
				// Recursively sync the fields of Role
				toRole.SyncFieldsDuringCreateOrUpdate(ctx, fromRole)
				to.SetRole(ctx, toRole)
			}
		}
	}
}

func (to *CreateRoleRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from CreateRoleRequest_SdkV2) {
	if !from.ReplaceExisting.IsUnknown() && !from.ReplaceExisting.IsNull() {
		// ReplaceExisting is an input only field and not returned by the service, so we keep the value from the prior state.
		to.ReplaceExisting = from.ReplaceExisting
	}
	if !from.Role.IsNull() && !from.Role.IsUnknown() {
		if toRole, ok := to.GetRole(ctx); ok {
			if fromRole, ok := from.GetRole(ctx); ok {
				toRole.SyncFieldsDuringRead(ctx, fromRole)
				to.SetRole(ctx, toRole)
			}
		}
	}
}

func (m CreateRoleRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["role"] = attrs["role"].SetRequired()
	attrs["role"] = attrs["role"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["parent"] = attrs["parent"].SetRequired()
	attrs["role_id"] = attrs["role_id"].SetOptional()
	attrs["replace_existing"] = attrs["replace_existing"].SetOptional()
	attrs["replace_existing"] = attrs["replace_existing"].SetComputed()
	attrs["replace_existing"] = attrs["replace_existing"].(tfschema.BoolAttributeBuilder).AddPlanModifier(boolplanmodifier.UseStateForUnknown()).(tfschema.AttributeBuilder)

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in CreateRoleRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m CreateRoleRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"role": reflect.TypeFor[Role_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, CreateRoleRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m CreateRoleRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"parent":           m.Parent,
			"replace_existing": m.ReplaceExisting,
			"role":             m.Role,
			"role_id":          m.RoleId,
		})
}

// Type implements basetypes.ObjectValuable.
func (m CreateRoleRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"parent":           types.StringType,
			"replace_existing": types.BoolType,
			"role": basetypes.ListType{
				ElemType: Role_SdkV2{}.Type(ctx),
			},
			"role_id": types.StringType,
		},
	}
}

// GetRole returns the value of the Role field in CreateRoleRequest_SdkV2 as
// a Role_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *CreateRoleRequest_SdkV2) GetRole(ctx context.Context) (Role_SdkV2, bool) {
	var e Role_SdkV2
	if m.Role.IsNull() || m.Role.IsUnknown() {
		return e, false
	}
	var v []Role_SdkV2
	d := m.Role.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetRole sets the value of the Role field in CreateRoleRequest_SdkV2.
func (m *CreateRoleRequest_SdkV2) SetRole(ctx context.Context, v Role_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["role"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Role = types.ListValueMust(t, vs)
}

type CreateSnapshotRequest_SdkV2 struct {
	// The project in which to create the snapshot. Format:
	// projects/{project_id}
	Parent types.String `tfsdk:"-"`
	// The snapshot to create. Only `spec` is read from this message; the system
	// sets the other fields.
	Snapshot types.List `tfsdk:"snapshot"`
	// Client-chosen ID for the snapshot. It becomes the final segment of the
	// snapshot resource name and cannot be changed after creation. The ID must
	// be 3 to 63 characters long, start with a lowercase letter, end with a
	// lowercase letter or digit, and contain only lowercase letters, digits,
	// and hyphens.
	SnapshotId types.String `tfsdk:"-"`
}

func (to *CreateSnapshotRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from CreateSnapshotRequest_SdkV2) {
	if !from.Snapshot.IsNull() && !from.Snapshot.IsUnknown() {
		if toSnapshot, ok := to.GetSnapshot(ctx); ok {
			if fromSnapshot, ok := from.GetSnapshot(ctx); ok {
				// Recursively sync the fields of Snapshot
				toSnapshot.SyncFieldsDuringCreateOrUpdate(ctx, fromSnapshot)
				to.SetSnapshot(ctx, toSnapshot)
			}
		}
	}
}

func (to *CreateSnapshotRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from CreateSnapshotRequest_SdkV2) {
	if !from.Snapshot.IsNull() && !from.Snapshot.IsUnknown() {
		if toSnapshot, ok := to.GetSnapshot(ctx); ok {
			if fromSnapshot, ok := from.GetSnapshot(ctx); ok {
				toSnapshot.SyncFieldsDuringRead(ctx, fromSnapshot)
				to.SetSnapshot(ctx, toSnapshot)
			}
		}
	}
}

func (m CreateSnapshotRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["snapshot"] = attrs["snapshot"].SetRequired()
	attrs["snapshot"] = attrs["snapshot"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["parent"] = attrs["parent"].SetRequired()
	attrs["snapshot_id"] = attrs["snapshot_id"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in CreateSnapshotRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m CreateSnapshotRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"snapshot": reflect.TypeFor[Snapshot_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, CreateSnapshotRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m CreateSnapshotRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"parent":      m.Parent,
			"snapshot":    m.Snapshot,
			"snapshot_id": m.SnapshotId,
		})
}

// Type implements basetypes.ObjectValuable.
func (m CreateSnapshotRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"parent": types.StringType,
			"snapshot": basetypes.ListType{
				ElemType: Snapshot_SdkV2{}.Type(ctx),
			},
			"snapshot_id": types.StringType,
		},
	}
}

// GetSnapshot returns the value of the Snapshot field in CreateSnapshotRequest_SdkV2 as
// a Snapshot_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *CreateSnapshotRequest_SdkV2) GetSnapshot(ctx context.Context) (Snapshot_SdkV2, bool) {
	var e Snapshot_SdkV2
	if m.Snapshot.IsNull() || m.Snapshot.IsUnknown() {
		return e, false
	}
	var v []Snapshot_SdkV2
	d := m.Snapshot.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetSnapshot sets the value of the Snapshot field in CreateSnapshotRequest_SdkV2.
func (m *CreateSnapshotRequest_SdkV2) SetSnapshot(ctx context.Context, v Snapshot_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["snapshot"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Snapshot = types.ListValueMust(t, vs)
}

type CreateSyncedTableRequest_SdkV2 struct {
	// The synced table to create. Its configuration is read from spec, and its
	// name comes from synced_table_id.
	SyncedTable types.List `tfsdk:"synced_table"`
	// The ID to use for the Synced Table. This becomes the final component of
	// the SyncedTable's resource name. ID is required and is the synced table
	// name, containing (catalog, schema, table) tuple. Elements of the tuple
	// are the UC entity names.
	//
	// Example: "{catalog}.{schema}.{table}"
	//
	// synced_table_id represents both of the following:
	//
	// 1. An online VIEW virtual table in the Unity Catalog accessible via the
	// Lakehouse Federation. 2. Postgres table named "{table}" in schema
	// "{schema}" in the connected Postgres database
	SyncedTableId types.String `tfsdk:"-"`
}

func (to *CreateSyncedTableRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from CreateSyncedTableRequest_SdkV2) {
	if !from.SyncedTable.IsNull() && !from.SyncedTable.IsUnknown() {
		if toSyncedTable, ok := to.GetSyncedTable(ctx); ok {
			if fromSyncedTable, ok := from.GetSyncedTable(ctx); ok {
				// Recursively sync the fields of SyncedTable
				toSyncedTable.SyncFieldsDuringCreateOrUpdate(ctx, fromSyncedTable)
				to.SetSyncedTable(ctx, toSyncedTable)
			}
		}
	}
}

func (to *CreateSyncedTableRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from CreateSyncedTableRequest_SdkV2) {
	if !from.SyncedTable.IsNull() && !from.SyncedTable.IsUnknown() {
		if toSyncedTable, ok := to.GetSyncedTable(ctx); ok {
			if fromSyncedTable, ok := from.GetSyncedTable(ctx); ok {
				toSyncedTable.SyncFieldsDuringRead(ctx, fromSyncedTable)
				to.SetSyncedTable(ctx, toSyncedTable)
			}
		}
	}
}

func (m CreateSyncedTableRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["synced_table"] = attrs["synced_table"].SetRequired()
	attrs["synced_table"] = attrs["synced_table"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["synced_table_id"] = attrs["synced_table_id"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in CreateSyncedTableRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m CreateSyncedTableRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"synced_table": reflect.TypeFor[SyncedTable_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, CreateSyncedTableRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m CreateSyncedTableRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"synced_table":    m.SyncedTable,
			"synced_table_id": m.SyncedTableId,
		})
}

// Type implements basetypes.ObjectValuable.
func (m CreateSyncedTableRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"synced_table": basetypes.ListType{
				ElemType: SyncedTable_SdkV2{}.Type(ctx),
			},
			"synced_table_id": types.StringType,
		},
	}
}

// GetSyncedTable returns the value of the SyncedTable field in CreateSyncedTableRequest_SdkV2 as
// a SyncedTable_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *CreateSyncedTableRequest_SdkV2) GetSyncedTable(ctx context.Context) (SyncedTable_SdkV2, bool) {
	var e SyncedTable_SdkV2
	if m.SyncedTable.IsNull() || m.SyncedTable.IsUnknown() {
		return e, false
	}
	var v []SyncedTable_SdkV2
	d := m.SyncedTable.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetSyncedTable sets the value of the SyncedTable field in CreateSyncedTableRequest_SdkV2.
func (m *CreateSyncedTableRequest_SdkV2) SetSyncedTable(ctx context.Context, v SyncedTable_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["synced_table"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.SyncedTable = types.ListValueMust(t, vs)
}

// Take a snapshot once per day, at the configured hour.
type DailySchedule_SdkV2 struct {
	// The hour of the day, in UTC, at which to take the snapshot, in [0, 23].
	Hour types.Int64 `tfsdk:"hour"`
}

func (to *DailySchedule_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from DailySchedule_SdkV2) {
}

func (to *DailySchedule_SdkV2) SyncFieldsDuringRead(ctx context.Context, from DailySchedule_SdkV2) {
}

func (m DailySchedule_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["hour"] = attrs["hour"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in DailySchedule.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m DailySchedule_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, DailySchedule_SdkV2
// only implements ToObjectValue() and Type().
func (m DailySchedule_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"hour": m.Hour,
		})
}

// Type implements basetypes.ObjectValuable.
func (m DailySchedule_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"hour": types.Int64Type,
		},
	}
}

// DataApi represents the Data API (PostgREST) configuration for a Database. At
// most one DataApi per database. Create enables Data API, Delete disables it.
type DataApi_SdkV2 struct {
	// A timestamp indicating when the Data API was first enabled.
	CreateTime timetypes.RFC3339 `tfsdk:"create_time"`
	// Resource name:
	// projects/{project_id}/branches/{branch_id}/databases/{database_id}/data-api
	Name types.String `tfsdk:"name"`
	// The database containing this Data API configuration. Format:
	// projects/{project_id}/branches/{branch_id}/databases/{database_id}
	Parent types.String `tfsdk:"parent"`
	// The desired Data API configuration.
	Spec types.List `tfsdk:"spec"`
	// The observed Data API state (read-only).
	Status types.List `tfsdk:"status"`
	// A timestamp indicating when the Data API configuration was last updated.
	UpdateTime timetypes.RFC3339 `tfsdk:"update_time"`
}

func (to *DataApi_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from DataApi_SdkV2) {
	if !from.Spec.IsUnknown() && !from.Spec.IsNull() {
		// Spec is an input only field and not returned by the service, so we keep the value from the prior state.
		to.Spec = from.Spec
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
	if !from.Status.IsNull() && !from.Status.IsUnknown() {
		if toStatus, ok := to.GetStatus(ctx); ok {
			if fromStatus, ok := from.GetStatus(ctx); ok {
				// Recursively sync the fields of Status
				toStatus.SyncFieldsDuringCreateOrUpdate(ctx, fromStatus)
				to.SetStatus(ctx, toStatus)
			}
		}
	}
}

func (to *DataApi_SdkV2) SyncFieldsDuringRead(ctx context.Context, from DataApi_SdkV2) {
	if !from.Spec.IsUnknown() && !from.Spec.IsNull() {
		// Spec is an input only field and not returned by the service, so we keep the value from the prior state.
		to.Spec = from.Spec
	}
	if !from.Spec.IsNull() && !from.Spec.IsUnknown() {
		if toSpec, ok := to.GetSpec(ctx); ok {
			if fromSpec, ok := from.GetSpec(ctx); ok {
				toSpec.SyncFieldsDuringRead(ctx, fromSpec)
				to.SetSpec(ctx, toSpec)
			}
		}
	}
	if !from.Status.IsNull() && !from.Status.IsUnknown() {
		if toStatus, ok := to.GetStatus(ctx); ok {
			if fromStatus, ok := from.GetStatus(ctx); ok {
				toStatus.SyncFieldsDuringRead(ctx, fromStatus)
				to.SetStatus(ctx, toStatus)
			}
		}
	}
}

func (m DataApi_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["create_time"] = attrs["create_time"].SetComputed()
	attrs["name"] = attrs["name"].SetOptional()
	attrs["parent"] = attrs["parent"].SetComputed()
	attrs["spec"] = attrs["spec"].SetOptional()
	attrs["spec"] = attrs["spec"].SetComputed()
	attrs["spec"] = attrs["spec"].(tfschema.ListNestedAttributeBuilder).AddPlanModifier(listplanmodifier.UseStateForUnknown()).(tfschema.AttributeBuilder)
	attrs["spec"] = attrs["spec"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["status"] = attrs["status"].SetComputed()
	attrs["status"] = attrs["status"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["update_time"] = attrs["update_time"].SetComputed()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in DataApi.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m DataApi_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"spec":   reflect.TypeFor[DataApiDataApiSpec_SdkV2](),
		"status": reflect.TypeFor[DataApiDataApiStatus_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, DataApi_SdkV2
// only implements ToObjectValue() and Type().
func (m DataApi_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"create_time": m.CreateTime,
			"name":        m.Name,
			"parent":      m.Parent,
			"spec":        m.Spec,
			"status":      m.Status,
			"update_time": m.UpdateTime,
		})
}

// Type implements basetypes.ObjectValuable.
func (m DataApi_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"create_time": timetypes.RFC3339{}.Type(ctx),
			"name":        types.StringType,
			"parent":      types.StringType,
			"spec": basetypes.ListType{
				ElemType: DataApiDataApiSpec_SdkV2{}.Type(ctx),
			},
			"status": basetypes.ListType{
				ElemType: DataApiDataApiStatus_SdkV2{}.Type(ctx),
			},
			"update_time": timetypes.RFC3339{}.Type(ctx),
		},
	}
}

// GetSpec returns the value of the Spec field in DataApi_SdkV2 as
// a DataApiDataApiSpec_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *DataApi_SdkV2) GetSpec(ctx context.Context) (DataApiDataApiSpec_SdkV2, bool) {
	var e DataApiDataApiSpec_SdkV2
	if m.Spec.IsNull() || m.Spec.IsUnknown() {
		return e, false
	}
	var v []DataApiDataApiSpec_SdkV2
	d := m.Spec.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetSpec sets the value of the Spec field in DataApi_SdkV2.
func (m *DataApi_SdkV2) SetSpec(ctx context.Context, v DataApiDataApiSpec_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["spec"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Spec = types.ListValueMust(t, vs)
}

// GetStatus returns the value of the Status field in DataApi_SdkV2 as
// a DataApiDataApiStatus_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *DataApi_SdkV2) GetStatus(ctx context.Context) (DataApiDataApiStatus_SdkV2, bool) {
	var e DataApiDataApiStatus_SdkV2
	if m.Status.IsNull() || m.Status.IsUnknown() {
		return e, false
	}
	var v []DataApiDataApiStatus_SdkV2
	d := m.Status.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetStatus sets the value of the Status field in DataApi_SdkV2.
func (m *DataApi_SdkV2) SetStatus(ctx context.Context, v DataApiDataApiStatus_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["status"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Status = types.ListValueMust(t, vs)
}

// Desired PostgREST configuration (input).
type DataApiDataApiSpec_SdkV2 struct {
	// Enable aggregate functions (count, sum, avg, etc.) in Data API responses.
	// Default: true.
	DbAggregatesEnabled types.Bool `tfsdk:"db_aggregates_enabled"`
	// Additional schemas to include in the PostgreSQL search path. Each entry
	// must be a valid PostgreSQL schema name.
	DbExtraSearchPath types.List `tfsdk:"db_extra_search_path"`
	// Maximum number of rows returned in a single Data API response. Must be a
	// positive integer.
	DbMaxRows types.Int64 `tfsdk:"db_max_rows"`
	// Database schemas exposed through the Data API. Each entry must be a valid
	// PostgreSQL schema name (1-63 chars, [a-zA-Z_][a-zA-Z0-9_$]*). Maximum 100
	// entries. Default: ["public"].
	DbSchemas types.List `tfsdk:"db_schemas"`
	// Maximum lifetime for cached JWT tokens. Zero duration disables caching.
	JwtCacheMaxLifetime timetypes.GoDuration `tfsdk:"jwt_cache_max_lifetime"`
	// JSON path to the role claim in JWT tokens (e.g., ".sub"). Default:
	// ".sub".
	JwtRoleClaimKey types.String `tfsdk:"jwt_role_claim_key"`
	// OpenAPI documentation mode for the Data API endpoint.
	OpenapiMode types.String `tfsdk:"openapi_mode"`
	// Allowed origins for CORS requests. Each entry should be a valid origin
	// URL, or use "*" to allow all origins.
	ServerCorsAllowedOrigins types.List `tfsdk:"server_cors_allowed_origins"`
	// Enable the Server-Timing header in Data API responses.
	ServerTimingEnabled types.Bool `tfsdk:"server_timing_enabled"`
}

func (to *DataApiDataApiSpec_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from DataApiDataApiSpec_SdkV2) {
	if !from.DbExtraSearchPath.IsNull() && !from.DbExtraSearchPath.IsUnknown() && to.DbExtraSearchPath.IsNull() && len(from.DbExtraSearchPath.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for DbExtraSearchPath, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.DbExtraSearchPath = from.DbExtraSearchPath
	}
	if !from.DbSchemas.IsNull() && !from.DbSchemas.IsUnknown() && to.DbSchemas.IsNull() && len(from.DbSchemas.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for DbSchemas, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.DbSchemas = from.DbSchemas
	}
	if !from.ServerCorsAllowedOrigins.IsNull() && !from.ServerCorsAllowedOrigins.IsUnknown() && to.ServerCorsAllowedOrigins.IsNull() && len(from.ServerCorsAllowedOrigins.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for ServerCorsAllowedOrigins, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.ServerCorsAllowedOrigins = from.ServerCorsAllowedOrigins
	}
}

func (to *DataApiDataApiSpec_SdkV2) SyncFieldsDuringRead(ctx context.Context, from DataApiDataApiSpec_SdkV2) {
	if !from.DbExtraSearchPath.IsNull() && !from.DbExtraSearchPath.IsUnknown() && to.DbExtraSearchPath.IsNull() && len(from.DbExtraSearchPath.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for DbExtraSearchPath, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.DbExtraSearchPath = from.DbExtraSearchPath
	}
	if !from.DbSchemas.IsNull() && !from.DbSchemas.IsUnknown() && to.DbSchemas.IsNull() && len(from.DbSchemas.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for DbSchemas, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.DbSchemas = from.DbSchemas
	}
	if !from.ServerCorsAllowedOrigins.IsNull() && !from.ServerCorsAllowedOrigins.IsUnknown() && to.ServerCorsAllowedOrigins.IsNull() && len(from.ServerCorsAllowedOrigins.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for ServerCorsAllowedOrigins, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.ServerCorsAllowedOrigins = from.ServerCorsAllowedOrigins
	}
}

func (m DataApiDataApiSpec_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["db_aggregates_enabled"] = attrs["db_aggregates_enabled"].SetOptional()
	attrs["db_extra_search_path"] = attrs["db_extra_search_path"].SetOptional()
	attrs["db_max_rows"] = attrs["db_max_rows"].SetOptional()
	attrs["db_schemas"] = attrs["db_schemas"].SetOptional()
	attrs["jwt_cache_max_lifetime"] = attrs["jwt_cache_max_lifetime"].SetOptional()
	attrs["jwt_role_claim_key"] = attrs["jwt_role_claim_key"].SetOptional()
	attrs["openapi_mode"] = attrs["openapi_mode"].SetOptional()
	attrs["server_cors_allowed_origins"] = attrs["server_cors_allowed_origins"].SetOptional()
	attrs["server_timing_enabled"] = attrs["server_timing_enabled"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in DataApiDataApiSpec.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m DataApiDataApiSpec_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"db_extra_search_path":        reflect.TypeFor[types.String](),
		"db_schemas":                  reflect.TypeFor[types.String](),
		"server_cors_allowed_origins": reflect.TypeFor[types.String](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, DataApiDataApiSpec_SdkV2
// only implements ToObjectValue() and Type().
func (m DataApiDataApiSpec_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"db_aggregates_enabled":       m.DbAggregatesEnabled,
			"db_extra_search_path":        m.DbExtraSearchPath,
			"db_max_rows":                 m.DbMaxRows,
			"db_schemas":                  m.DbSchemas,
			"jwt_cache_max_lifetime":      m.JwtCacheMaxLifetime,
			"jwt_role_claim_key":          m.JwtRoleClaimKey,
			"openapi_mode":                m.OpenapiMode,
			"server_cors_allowed_origins": m.ServerCorsAllowedOrigins,
			"server_timing_enabled":       m.ServerTimingEnabled,
		})
}

// Type implements basetypes.ObjectValuable.
func (m DataApiDataApiSpec_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"db_aggregates_enabled": types.BoolType,
			"db_extra_search_path": basetypes.ListType{
				ElemType: types.StringType,
			},
			"db_max_rows": types.Int64Type,
			"db_schemas": basetypes.ListType{
				ElemType: types.StringType,
			},
			"jwt_cache_max_lifetime": timetypes.GoDuration{}.Type(ctx),
			"jwt_role_claim_key":     types.StringType,
			"openapi_mode":           types.StringType,
			"server_cors_allowed_origins": basetypes.ListType{
				ElemType: types.StringType,
			},
			"server_timing_enabled": types.BoolType,
		},
	}
}

// GetDbExtraSearchPath returns the value of the DbExtraSearchPath field in DataApiDataApiSpec_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *DataApiDataApiSpec_SdkV2) GetDbExtraSearchPath(ctx context.Context) ([]types.String, bool) {
	if m.DbExtraSearchPath.IsNull() || m.DbExtraSearchPath.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.DbExtraSearchPath.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetDbExtraSearchPath sets the value of the DbExtraSearchPath field in DataApiDataApiSpec_SdkV2.
func (m *DataApiDataApiSpec_SdkV2) SetDbExtraSearchPath(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["db_extra_search_path"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.DbExtraSearchPath = types.ListValueMust(t, vs)
}

// GetDbSchemas returns the value of the DbSchemas field in DataApiDataApiSpec_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *DataApiDataApiSpec_SdkV2) GetDbSchemas(ctx context.Context) ([]types.String, bool) {
	if m.DbSchemas.IsNull() || m.DbSchemas.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.DbSchemas.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetDbSchemas sets the value of the DbSchemas field in DataApiDataApiSpec_SdkV2.
func (m *DataApiDataApiSpec_SdkV2) SetDbSchemas(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["db_schemas"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.DbSchemas = types.ListValueMust(t, vs)
}

// GetServerCorsAllowedOrigins returns the value of the ServerCorsAllowedOrigins field in DataApiDataApiSpec_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *DataApiDataApiSpec_SdkV2) GetServerCorsAllowedOrigins(ctx context.Context) ([]types.String, bool) {
	if m.ServerCorsAllowedOrigins.IsNull() || m.ServerCorsAllowedOrigins.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.ServerCorsAllowedOrigins.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetServerCorsAllowedOrigins sets the value of the ServerCorsAllowedOrigins field in DataApiDataApiSpec_SdkV2.
func (m *DataApiDataApiSpec_SdkV2) SetServerCorsAllowedOrigins(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["server_cors_allowed_origins"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.ServerCorsAllowedOrigins = types.ListValueMust(t, vs)
}

// Observed state (output-only).
type DataApiDataApiStatus_SdkV2 struct {
	// Schemas available in the database (for reference when configuring
	// db_schemas).
	AvailableSchemas types.List `tfsdk:"available_schemas"`
	// Actual aggregate function setting read from the database.
	DbAggregatesEnabled types.Bool `tfsdk:"db_aggregates_enabled"`
	// Actual extra search path schemas read from the database.
	DbExtraSearchPath types.List `tfsdk:"db_extra_search_path"`
	// Actual max rows setting read from the database.
	DbMaxRows types.Int64 `tfsdk:"db_max_rows"`
	// Actual exposed schemas read from the database.
	DbSchemas types.List `tfsdk:"db_schemas"`
	// Actual JWT cache max lifetime read from the database.
	JwtCacheMaxLifetime timetypes.GoDuration `tfsdk:"jwt_cache_max_lifetime"`
	// Actual JWT role claim key read from the database.
	JwtRoleClaimKey types.String `tfsdk:"jwt_role_claim_key"`
	// Actual OpenAPI mode read from the database.
	OpenapiMode types.String `tfsdk:"openapi_mode"`
	// Actual CORS allowed origins read from the database.
	ServerCorsAllowedOrigins types.List `tfsdk:"server_cors_allowed_origins"`
	// Actual Server-Timing header setting read from the database.
	ServerTimingEnabled types.Bool `tfsdk:"server_timing_enabled"`
	// Data API endpoint URL.
	Url types.String `tfsdk:"url"`
}

func (to *DataApiDataApiStatus_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from DataApiDataApiStatus_SdkV2) {
	if !from.AvailableSchemas.IsNull() && !from.AvailableSchemas.IsUnknown() && to.AvailableSchemas.IsNull() && len(from.AvailableSchemas.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for AvailableSchemas, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.AvailableSchemas = from.AvailableSchemas
	}
	if !from.DbExtraSearchPath.IsNull() && !from.DbExtraSearchPath.IsUnknown() && to.DbExtraSearchPath.IsNull() && len(from.DbExtraSearchPath.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for DbExtraSearchPath, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.DbExtraSearchPath = from.DbExtraSearchPath
	}
	if !from.DbSchemas.IsNull() && !from.DbSchemas.IsUnknown() && to.DbSchemas.IsNull() && len(from.DbSchemas.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for DbSchemas, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.DbSchemas = from.DbSchemas
	}
	if !from.ServerCorsAllowedOrigins.IsNull() && !from.ServerCorsAllowedOrigins.IsUnknown() && to.ServerCorsAllowedOrigins.IsNull() && len(from.ServerCorsAllowedOrigins.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for ServerCorsAllowedOrigins, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.ServerCorsAllowedOrigins = from.ServerCorsAllowedOrigins
	}
}

func (to *DataApiDataApiStatus_SdkV2) SyncFieldsDuringRead(ctx context.Context, from DataApiDataApiStatus_SdkV2) {
	if !from.AvailableSchemas.IsNull() && !from.AvailableSchemas.IsUnknown() && to.AvailableSchemas.IsNull() && len(from.AvailableSchemas.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for AvailableSchemas, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.AvailableSchemas = from.AvailableSchemas
	}
	if !from.DbExtraSearchPath.IsNull() && !from.DbExtraSearchPath.IsUnknown() && to.DbExtraSearchPath.IsNull() && len(from.DbExtraSearchPath.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for DbExtraSearchPath, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.DbExtraSearchPath = from.DbExtraSearchPath
	}
	if !from.DbSchemas.IsNull() && !from.DbSchemas.IsUnknown() && to.DbSchemas.IsNull() && len(from.DbSchemas.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for DbSchemas, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.DbSchemas = from.DbSchemas
	}
	if !from.ServerCorsAllowedOrigins.IsNull() && !from.ServerCorsAllowedOrigins.IsUnknown() && to.ServerCorsAllowedOrigins.IsNull() && len(from.ServerCorsAllowedOrigins.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for ServerCorsAllowedOrigins, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.ServerCorsAllowedOrigins = from.ServerCorsAllowedOrigins
	}
}

func (m DataApiDataApiStatus_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["available_schemas"] = attrs["available_schemas"].SetComputed()
	attrs["db_aggregates_enabled"] = attrs["db_aggregates_enabled"].SetComputed()
	attrs["db_extra_search_path"] = attrs["db_extra_search_path"].SetComputed()
	attrs["db_max_rows"] = attrs["db_max_rows"].SetComputed()
	attrs["db_schemas"] = attrs["db_schemas"].SetComputed()
	attrs["jwt_cache_max_lifetime"] = attrs["jwt_cache_max_lifetime"].SetComputed()
	attrs["jwt_role_claim_key"] = attrs["jwt_role_claim_key"].SetComputed()
	attrs["openapi_mode"] = attrs["openapi_mode"].SetComputed()
	attrs["server_cors_allowed_origins"] = attrs["server_cors_allowed_origins"].SetComputed()
	attrs["server_timing_enabled"] = attrs["server_timing_enabled"].SetComputed()
	attrs["url"] = attrs["url"].SetComputed()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in DataApiDataApiStatus.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m DataApiDataApiStatus_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"available_schemas":           reflect.TypeFor[types.String](),
		"db_extra_search_path":        reflect.TypeFor[types.String](),
		"db_schemas":                  reflect.TypeFor[types.String](),
		"server_cors_allowed_origins": reflect.TypeFor[types.String](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, DataApiDataApiStatus_SdkV2
// only implements ToObjectValue() and Type().
func (m DataApiDataApiStatus_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"available_schemas":           m.AvailableSchemas,
			"db_aggregates_enabled":       m.DbAggregatesEnabled,
			"db_extra_search_path":        m.DbExtraSearchPath,
			"db_max_rows":                 m.DbMaxRows,
			"db_schemas":                  m.DbSchemas,
			"jwt_cache_max_lifetime":      m.JwtCacheMaxLifetime,
			"jwt_role_claim_key":          m.JwtRoleClaimKey,
			"openapi_mode":                m.OpenapiMode,
			"server_cors_allowed_origins": m.ServerCorsAllowedOrigins,
			"server_timing_enabled":       m.ServerTimingEnabled,
			"url":                         m.Url,
		})
}

// Type implements basetypes.ObjectValuable.
func (m DataApiDataApiStatus_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"available_schemas": basetypes.ListType{
				ElemType: types.StringType,
			},
			"db_aggregates_enabled": types.BoolType,
			"db_extra_search_path": basetypes.ListType{
				ElemType: types.StringType,
			},
			"db_max_rows": types.Int64Type,
			"db_schemas": basetypes.ListType{
				ElemType: types.StringType,
			},
			"jwt_cache_max_lifetime": timetypes.GoDuration{}.Type(ctx),
			"jwt_role_claim_key":     types.StringType,
			"openapi_mode":           types.StringType,
			"server_cors_allowed_origins": basetypes.ListType{
				ElemType: types.StringType,
			},
			"server_timing_enabled": types.BoolType,
			"url":                   types.StringType,
		},
	}
}

// GetAvailableSchemas returns the value of the AvailableSchemas field in DataApiDataApiStatus_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *DataApiDataApiStatus_SdkV2) GetAvailableSchemas(ctx context.Context) ([]types.String, bool) {
	if m.AvailableSchemas.IsNull() || m.AvailableSchemas.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.AvailableSchemas.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetAvailableSchemas sets the value of the AvailableSchemas field in DataApiDataApiStatus_SdkV2.
func (m *DataApiDataApiStatus_SdkV2) SetAvailableSchemas(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["available_schemas"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.AvailableSchemas = types.ListValueMust(t, vs)
}

// GetDbExtraSearchPath returns the value of the DbExtraSearchPath field in DataApiDataApiStatus_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *DataApiDataApiStatus_SdkV2) GetDbExtraSearchPath(ctx context.Context) ([]types.String, bool) {
	if m.DbExtraSearchPath.IsNull() || m.DbExtraSearchPath.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.DbExtraSearchPath.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetDbExtraSearchPath sets the value of the DbExtraSearchPath field in DataApiDataApiStatus_SdkV2.
func (m *DataApiDataApiStatus_SdkV2) SetDbExtraSearchPath(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["db_extra_search_path"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.DbExtraSearchPath = types.ListValueMust(t, vs)
}

// GetDbSchemas returns the value of the DbSchemas field in DataApiDataApiStatus_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *DataApiDataApiStatus_SdkV2) GetDbSchemas(ctx context.Context) ([]types.String, bool) {
	if m.DbSchemas.IsNull() || m.DbSchemas.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.DbSchemas.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetDbSchemas sets the value of the DbSchemas field in DataApiDataApiStatus_SdkV2.
func (m *DataApiDataApiStatus_SdkV2) SetDbSchemas(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["db_schemas"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.DbSchemas = types.ListValueMust(t, vs)
}

// GetServerCorsAllowedOrigins returns the value of the ServerCorsAllowedOrigins field in DataApiDataApiStatus_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *DataApiDataApiStatus_SdkV2) GetServerCorsAllowedOrigins(ctx context.Context) ([]types.String, bool) {
	if m.ServerCorsAllowedOrigins.IsNull() || m.ServerCorsAllowedOrigins.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.ServerCorsAllowedOrigins.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetServerCorsAllowedOrigins sets the value of the ServerCorsAllowedOrigins field in DataApiDataApiStatus_SdkV2.
func (m *DataApiDataApiStatus_SdkV2) SetServerCorsAllowedOrigins(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["server_cors_allowed_origins"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.ServerCorsAllowedOrigins = types.ListValueMust(t, vs)
}

type DataApiOperationMetadata_SdkV2 struct {
}

func (to *DataApiOperationMetadata_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from DataApiOperationMetadata_SdkV2) {
}

func (to *DataApiOperationMetadata_SdkV2) SyncFieldsDuringRead(ctx context.Context, from DataApiOperationMetadata_SdkV2) {
}

func (m DataApiOperationMetadata_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in DataApiOperationMetadata.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m DataApiOperationMetadata_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, DataApiOperationMetadata_SdkV2
// only implements ToObjectValue() and Type().
func (m DataApiOperationMetadata_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{})
}

// Type implements basetypes.ObjectValuable.
func (m DataApiOperationMetadata_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{},
	}
}

// Database represents a Postgres database within a Branch.
type Database_SdkV2 struct {
	// A timestamp indicating when the database was created.
	CreateTime timetypes.RFC3339 `tfsdk:"create_time"`
	// The part of the name, chosen by the user when the resource was created.
	DatabaseId types.String `tfsdk:"database_id"`
	// The resource name of the database. Format:
	// projects/{project_id}/branches/{branch_id}/databases/{database_id}
	Name types.String `tfsdk:"name"`
	// The branch containing this database. Format:
	// projects/{project_id}/branches/{branch_id}
	Parent types.String `tfsdk:"parent"`
	// The desired state of the Database.
	//
	// Read the resource's current values from `status`, rather than `spec`.
	// `spec` tracks field ownership for infrastructure-as-code tools and may
	// omit unmanaged fields.
	Spec types.List `tfsdk:"spec"`
	// The observed state of the Database.
	Status types.List `tfsdk:"status"`
	// A timestamp indicating when the database was last updated.
	UpdateTime timetypes.RFC3339 `tfsdk:"update_time"`
}

func (to *Database_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from Database_SdkV2) {
	if !from.Spec.IsNull() && !from.Spec.IsUnknown() {
		if toSpec, ok := to.GetSpec(ctx); ok {
			if fromSpec, ok := from.GetSpec(ctx); ok {
				// Recursively sync the fields of Spec
				toSpec.SyncFieldsDuringCreateOrUpdate(ctx, fromSpec)
				to.SetSpec(ctx, toSpec)
			}
		}
	}
	if !from.Status.IsNull() && !from.Status.IsUnknown() {
		if toStatus, ok := to.GetStatus(ctx); ok {
			if fromStatus, ok := from.GetStatus(ctx); ok {
				// Recursively sync the fields of Status
				toStatus.SyncFieldsDuringCreateOrUpdate(ctx, fromStatus)
				to.SetStatus(ctx, toStatus)
			}
		}
	}
}

func (to *Database_SdkV2) SyncFieldsDuringRead(ctx context.Context, from Database_SdkV2) {
	if !from.Spec.IsNull() && !from.Spec.IsUnknown() {
		if toSpec, ok := to.GetSpec(ctx); ok {
			if fromSpec, ok := from.GetSpec(ctx); ok {
				toSpec.SyncFieldsDuringRead(ctx, fromSpec)
				to.SetSpec(ctx, toSpec)
			}
		}
	}
	if !from.Status.IsNull() && !from.Status.IsUnknown() {
		if toStatus, ok := to.GetStatus(ctx); ok {
			if fromStatus, ok := from.GetStatus(ctx); ok {
				toStatus.SyncFieldsDuringRead(ctx, fromStatus)
				to.SetStatus(ctx, toStatus)
			}
		}
	}
}

func (m Database_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["create_time"] = attrs["create_time"].SetComputed()
	attrs["database_id"] = attrs["database_id"].SetComputed()
	attrs["name"] = attrs["name"].SetOptional()
	attrs["parent"] = attrs["parent"].SetComputed()
	attrs["spec"] = attrs["spec"].SetOptional()
	attrs["spec"] = attrs["spec"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["status"] = attrs["status"].SetComputed()
	attrs["status"] = attrs["status"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["update_time"] = attrs["update_time"].SetComputed()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in Database.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m Database_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"spec":   reflect.TypeFor[DatabaseDatabaseSpec_SdkV2](),
		"status": reflect.TypeFor[DatabaseDatabaseStatus_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, Database_SdkV2
// only implements ToObjectValue() and Type().
func (m Database_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"create_time": m.CreateTime,
			"database_id": m.DatabaseId,
			"name":        m.Name,
			"parent":      m.Parent,
			"spec":        m.Spec,
			"status":      m.Status,
			"update_time": m.UpdateTime,
		})
}

// Type implements basetypes.ObjectValuable.
func (m Database_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"create_time": timetypes.RFC3339{}.Type(ctx),
			"database_id": types.StringType,
			"name":        types.StringType,
			"parent":      types.StringType,
			"spec": basetypes.ListType{
				ElemType: DatabaseDatabaseSpec_SdkV2{}.Type(ctx),
			},
			"status": basetypes.ListType{
				ElemType: DatabaseDatabaseStatus_SdkV2{}.Type(ctx),
			},
			"update_time": timetypes.RFC3339{}.Type(ctx),
		},
	}
}

// GetSpec returns the value of the Spec field in Database_SdkV2 as
// a DatabaseDatabaseSpec_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *Database_SdkV2) GetSpec(ctx context.Context) (DatabaseDatabaseSpec_SdkV2, bool) {
	var e DatabaseDatabaseSpec_SdkV2
	if m.Spec.IsNull() || m.Spec.IsUnknown() {
		return e, false
	}
	var v []DatabaseDatabaseSpec_SdkV2
	d := m.Spec.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetSpec sets the value of the Spec field in Database_SdkV2.
func (m *Database_SdkV2) SetSpec(ctx context.Context, v DatabaseDatabaseSpec_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["spec"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Spec = types.ListValueMust(t, vs)
}

// GetStatus returns the value of the Status field in Database_SdkV2 as
// a DatabaseDatabaseStatus_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *Database_SdkV2) GetStatus(ctx context.Context) (DatabaseDatabaseStatus_SdkV2, bool) {
	var e DatabaseDatabaseStatus_SdkV2
	if m.Status.IsNull() || m.Status.IsUnknown() {
		return e, false
	}
	var v []DatabaseDatabaseStatus_SdkV2
	d := m.Status.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetStatus sets the value of the Status field in Database_SdkV2.
func (m *Database_SdkV2) SetStatus(ctx context.Context, v DatabaseDatabaseStatus_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["status"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Status = types.ListValueMust(t, vs)
}

type DatabaseCredential_SdkV2 struct {
	// Timestamp in UTC of when this credential expires.
	ExpireTime timetypes.RFC3339 `tfsdk:"expire_time"`
	// The OAuth token that can be used as a password when connecting to a
	// database.
	Token types.String `tfsdk:"token"`
}

func (to *DatabaseCredential_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from DatabaseCredential_SdkV2) {
}

func (to *DatabaseCredential_SdkV2) SyncFieldsDuringRead(ctx context.Context, from DatabaseCredential_SdkV2) {
}

func (m DatabaseCredential_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["expire_time"] = attrs["expire_time"].SetOptional()
	attrs["token"] = attrs["token"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in DatabaseCredential.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m DatabaseCredential_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, DatabaseCredential_SdkV2
// only implements ToObjectValue() and Type().
func (m DatabaseCredential_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"expire_time": m.ExpireTime,
			"token":       m.Token,
		})
}

// Type implements basetypes.ObjectValuable.
func (m DatabaseCredential_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"expire_time": timetypes.RFC3339{}.Type(ctx),
			"token":       types.StringType,
		},
	}
}

type DatabaseDatabaseSpec_SdkV2 struct {
	// The name of the Postgres database.
	//
	// This expects a valid Postgres identifier as specified in the link below.
	// https://www.postgresql.org/docs/current/sql-syntax-lexical.html#SQL-SYNTAX-IDENTIFIERS
	// Required when creating the Database.
	//
	// To rename, pass a valid postgres identifier when updating the Database.
	PostgresDatabase types.String `tfsdk:"postgres_database"`
	// The name of the role that owns the database. Format:
	// projects/{project_id}/branches/{branch_id}/roles/{role_id}
	//
	// The role must be in the same branch as the database. To change the owner,
	// pass valid existing Role name when updating the Database
	//
	// Required when creating the Database.
	Role types.String `tfsdk:"role"`
}

func (to *DatabaseDatabaseSpec_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from DatabaseDatabaseSpec_SdkV2) {
}

func (to *DatabaseDatabaseSpec_SdkV2) SyncFieldsDuringRead(ctx context.Context, from DatabaseDatabaseSpec_SdkV2) {
}

func (m DatabaseDatabaseSpec_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["postgres_database"] = attrs["postgres_database"].SetOptional()
	attrs["role"] = attrs["role"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in DatabaseDatabaseSpec.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m DatabaseDatabaseSpec_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, DatabaseDatabaseSpec_SdkV2
// only implements ToObjectValue() and Type().
func (m DatabaseDatabaseSpec_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"postgres_database": m.PostgresDatabase,
			"role":              m.Role,
		})
}

// Type implements basetypes.ObjectValuable.
func (m DatabaseDatabaseSpec_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"postgres_database": types.StringType,
			"role":              types.StringType,
		},
	}
}

type DatabaseDatabaseStatus_SdkV2 struct {
	// Part of the resource name.
	DatabaseId types.String `tfsdk:"database_id"`
	// The name of the Postgres database.
	PostgresDatabase types.String `tfsdk:"postgres_database"`
	// The name of the role that owns the database. Format:
	// projects/{project_id}/branches/{branch_id}/roles/{role_id}
	Role types.String `tfsdk:"role"`
}

func (to *DatabaseDatabaseStatus_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from DatabaseDatabaseStatus_SdkV2) {
}

func (to *DatabaseDatabaseStatus_SdkV2) SyncFieldsDuringRead(ctx context.Context, from DatabaseDatabaseStatus_SdkV2) {
}

func (m DatabaseDatabaseStatus_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["database_id"] = attrs["database_id"].SetComputed()
	attrs["postgres_database"] = attrs["postgres_database"].SetOptional()
	attrs["role"] = attrs["role"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in DatabaseDatabaseStatus.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m DatabaseDatabaseStatus_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, DatabaseDatabaseStatus_SdkV2
// only implements ToObjectValue() and Type().
func (m DatabaseDatabaseStatus_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"database_id":       m.DatabaseId,
			"postgres_database": m.PostgresDatabase,
			"role":              m.Role,
		})
}

// Type implements basetypes.ObjectValuable.
func (m DatabaseDatabaseStatus_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"database_id":       types.StringType,
			"postgres_database": types.StringType,
			"role":              types.StringType,
		},
	}
}

// A mapping between one source and target database.
type DatabaseMapping_SdkV2 struct {
	// Output-only. The resolved target PostgreSQL database name. Equal to
	// `target_database` when provided; otherwise equal to `source_database`.
	EffectiveTargetDatabase types.String `tfsdk:"effective_target_database"`
	// Required. The exact PostgreSQL database name on the source server.
	SourceDatabase types.String `tfsdk:"source_database"`
	// The PostgreSQL database name to create on the target branch. When
	// omitted, the source database name is preserved.
	TargetDatabase types.String `tfsdk:"target_database"`
}

func (to *DatabaseMapping_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from DatabaseMapping_SdkV2) {
}

func (to *DatabaseMapping_SdkV2) SyncFieldsDuringRead(ctx context.Context, from DatabaseMapping_SdkV2) {
}

func (m DatabaseMapping_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["effective_target_database"] = attrs["effective_target_database"].SetComputed()
	attrs["source_database"] = attrs["source_database"].SetRequired()
	attrs["target_database"] = attrs["target_database"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in DatabaseMapping.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m DatabaseMapping_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, DatabaseMapping_SdkV2
// only implements ToObjectValue() and Type().
func (m DatabaseMapping_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"effective_target_database": m.EffectiveTargetDatabase,
			"source_database":           m.SourceDatabase,
			"target_database":           m.TargetDatabase,
		})
}

// Type implements basetypes.ObjectValuable.
func (m DatabaseMapping_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"effective_target_database": types.StringType,
			"source_database":           types.StringType,
			"target_database":           types.StringType,
		},
	}
}

type DatabaseOperationMetadata_SdkV2 struct {
}

func (to *DatabaseOperationMetadata_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from DatabaseOperationMetadata_SdkV2) {
}

func (to *DatabaseOperationMetadata_SdkV2) SyncFieldsDuringRead(ctx context.Context, from DatabaseOperationMetadata_SdkV2) {
}

func (m DatabaseOperationMetadata_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in DatabaseOperationMetadata.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m DatabaseOperationMetadata_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, DatabaseOperationMetadata_SdkV2
// only implements ToObjectValue() and Type().
func (m DatabaseOperationMetadata_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{})
}

// Type implements basetypes.ObjectValuable.
func (m DatabaseOperationMetadata_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{},
	}
}

// Physical database size, including indexes and bloat; not a dump archive size
// estimate.
type DatabaseSizeDetails_SdkV2 struct {
	// Size reported by pg_database_size, in bytes. Zero is a measured empty
	// size.
	SizeBytes types.Int64 `tfsdk:"size_bytes"`
}

func (to *DatabaseSizeDetails_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from DatabaseSizeDetails_SdkV2) {
}

func (to *DatabaseSizeDetails_SdkV2) SyncFieldsDuringRead(ctx context.Context, from DatabaseSizeDetails_SdkV2) {
}

func (m DatabaseSizeDetails_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["size_bytes"] = attrs["size_bytes"].SetComputed()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in DatabaseSizeDetails.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m DatabaseSizeDetails_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, DatabaseSizeDetails_SdkV2
// only implements ToObjectValue() and Type().
func (m DatabaseSizeDetails_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"size_bytes": m.SizeBytes,
		})
}

// Type implements basetypes.ObjectValuable.
func (m DatabaseSizeDetails_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"size_bytes": types.Int64Type,
		},
	}
}

// Databricks Error that is returned by all Databricks APIs.
type DatabricksServiceExceptionWithDetailsProto_SdkV2 struct {
	Details types.List `tfsdk:"details"`

	ErrorCode types.String `tfsdk:"error_code"`

	Message types.String `tfsdk:"message"`

	StackTrace types.String `tfsdk:"stack_trace"`
}

func (to *DatabricksServiceExceptionWithDetailsProto_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from DatabricksServiceExceptionWithDetailsProto_SdkV2) {
	if !from.Details.IsNull() && !from.Details.IsUnknown() && to.Details.IsNull() && len(from.Details.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Details, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Details = from.Details
	}
}

func (to *DatabricksServiceExceptionWithDetailsProto_SdkV2) SyncFieldsDuringRead(ctx context.Context, from DatabricksServiceExceptionWithDetailsProto_SdkV2) {
	if !from.Details.IsNull() && !from.Details.IsUnknown() && to.Details.IsNull() && len(from.Details.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Details, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Details = from.Details
	}
}

func (m DatabricksServiceExceptionWithDetailsProto_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["details"] = attrs["details"].SetOptional()
	attrs["error_code"] = attrs["error_code"].SetOptional()
	attrs["message"] = attrs["message"].SetOptional()
	attrs["stack_trace"] = attrs["stack_trace"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in DatabricksServiceExceptionWithDetailsProto.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m DatabricksServiceExceptionWithDetailsProto_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"details": reflect.TypeFor[types.Object](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, DatabricksServiceExceptionWithDetailsProto_SdkV2
// only implements ToObjectValue() and Type().
func (m DatabricksServiceExceptionWithDetailsProto_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"details":     m.Details,
			"error_code":  m.ErrorCode,
			"message":     m.Message,
			"stack_trace": m.StackTrace,
		})
}

// Type implements basetypes.ObjectValuable.
func (m DatabricksServiceExceptionWithDetailsProto_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"details": basetypes.ListType{
				ElemType: types.ObjectType{},
			},
			"error_code":  types.StringType,
			"message":     types.StringType,
			"stack_trace": types.StringType,
		},
	}
}

// GetDetails returns the value of the Details field in DatabricksServiceExceptionWithDetailsProto_SdkV2 as
// a slice of types.Object values.
// If the field is unknown or null, the boolean return value is false.
func (m *DatabricksServiceExceptionWithDetailsProto_SdkV2) GetDetails(ctx context.Context) ([]types.Object, bool) {
	if m.Details.IsNull() || m.Details.IsUnknown() {
		return nil, false
	}
	var v []types.Object
	d := m.Details.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetDetails sets the value of the Details field in DatabricksServiceExceptionWithDetailsProto_SdkV2.
func (m *DatabricksServiceExceptionWithDetailsProto_SdkV2) SetDetails(ctx context.Context, v []types.Object) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["details"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Details = types.ListValueMust(t, vs)
}

type DeleteBranchRequest_SdkV2 struct {
	// The full resource path of the branch to delete. Format:
	// projects/{project_id}/branches/{branch_id}
	Name types.String `tfsdk:"-"`
	// If true, permanently delete the branch; if false, soft delete.
	Purge types.Bool `tfsdk:"-"`
}

func (to *DeleteBranchRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from DeleteBranchRequest_SdkV2) {
}

func (to *DeleteBranchRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from DeleteBranchRequest_SdkV2) {
}

func (m DeleteBranchRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["name"] = attrs["name"].SetRequired()
	attrs["purge"] = attrs["purge"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in DeleteBranchRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m DeleteBranchRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, DeleteBranchRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m DeleteBranchRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"name":  m.Name,
			"purge": m.Purge,
		})
}

// Type implements basetypes.ObjectValuable.
func (m DeleteBranchRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"name":  types.StringType,
			"purge": types.BoolType,
		},
	}
}

type DeleteCatalogRequest_SdkV2 struct {
	// The full resource path of the catalog to delete.
	//
	// Format: "catalogs/{catalog_id}".
	Name types.String `tfsdk:"-"`
}

func (to *DeleteCatalogRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from DeleteCatalogRequest_SdkV2) {
}

func (to *DeleteCatalogRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from DeleteCatalogRequest_SdkV2) {
}

func (m DeleteCatalogRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["name"] = attrs["name"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in DeleteCatalogRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m DeleteCatalogRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, DeleteCatalogRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m DeleteCatalogRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"name": m.Name,
		})
}

// Type implements basetypes.ObjectValuable.
func (m DeleteCatalogRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"name": types.StringType,
		},
	}
}

type DeleteCdfConfigRequest_SdkV2 struct {
	// When true, also drops the replicated Delta tables in Unity Catalog. When
	// false (the default), the replicated tables are preserved at their last
	// synced state.
	Force types.Bool `tfsdk:"-"`
	// The resource name of the CdfConfig to delete. Format:
	// projects/{project}/branches/{branch}/databases/{database}/cdf-configs/{cdf_config}
	Name types.String `tfsdk:"-"`
}

func (to *DeleteCdfConfigRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from DeleteCdfConfigRequest_SdkV2) {
}

func (to *DeleteCdfConfigRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from DeleteCdfConfigRequest_SdkV2) {
}

func (m DeleteCdfConfigRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["name"] = attrs["name"].SetRequired()
	attrs["force"] = attrs["force"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in DeleteCdfConfigRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m DeleteCdfConfigRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, DeleteCdfConfigRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m DeleteCdfConfigRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"force": m.Force,
			"name":  m.Name,
		})
}

// Type implements basetypes.ObjectValuable.
func (m DeleteCdfConfigRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"force": types.BoolType,
			"name":  types.StringType,
		},
	}
}

type DeleteDataApiRequest_SdkV2 struct {
	// Resource name:
	// projects/{project_id}/branches/{branch_id}/databases/{database_id}/data-api
	Name types.String `tfsdk:"-"`
}

func (to *DeleteDataApiRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from DeleteDataApiRequest_SdkV2) {
}

func (to *DeleteDataApiRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from DeleteDataApiRequest_SdkV2) {
}

func (m DeleteDataApiRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["name"] = attrs["name"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in DeleteDataApiRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m DeleteDataApiRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, DeleteDataApiRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m DeleteDataApiRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"name": m.Name,
		})
}

// Type implements basetypes.ObjectValuable.
func (m DeleteDataApiRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"name": types.StringType,
		},
	}
}

type DeleteDatabaseRequest_SdkV2 struct {
	// The resource name of the postgres database. Format:
	// projects/{project_id}/branches/{branch_id}/databases/{database_id}
	Name types.String `tfsdk:"-"`
}

func (to *DeleteDatabaseRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from DeleteDatabaseRequest_SdkV2) {
}

func (to *DeleteDatabaseRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from DeleteDatabaseRequest_SdkV2) {
}

func (m DeleteDatabaseRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["name"] = attrs["name"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in DeleteDatabaseRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m DeleteDatabaseRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, DeleteDatabaseRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m DeleteDatabaseRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"name": m.Name,
		})
}

// Type implements basetypes.ObjectValuable.
func (m DeleteDatabaseRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"name": types.StringType,
		},
	}
}

type DeleteEndpointRequest_SdkV2 struct {
	// The full resource path of the endpoint to delete. Format:
	// projects/{project_id}/branches/{branch_id}/endpoints/{endpoint_id}
	Name types.String `tfsdk:"-"`
}

func (to *DeleteEndpointRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from DeleteEndpointRequest_SdkV2) {
}

func (to *DeleteEndpointRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from DeleteEndpointRequest_SdkV2) {
}

func (m DeleteEndpointRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["name"] = attrs["name"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in DeleteEndpointRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m DeleteEndpointRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, DeleteEndpointRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m DeleteEndpointRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"name": m.Name,
		})
}

// Type implements basetypes.ObjectValuable.
func (m DeleteEndpointRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"name": types.StringType,
		},
	}
}

type DeleteMigrationRequest_SdkV2 struct {
	// Required. The migration resource name, in the format
	// `migrations/{migration}`.
	Name types.String `tfsdk:"-"`
}

func (to *DeleteMigrationRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from DeleteMigrationRequest_SdkV2) {
}

func (to *DeleteMigrationRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from DeleteMigrationRequest_SdkV2) {
}

func (m DeleteMigrationRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["name"] = attrs["name"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in DeleteMigrationRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m DeleteMigrationRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, DeleteMigrationRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m DeleteMigrationRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"name": m.Name,
		})
}

// Type implements basetypes.ObjectValuable.
func (m DeleteMigrationRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"name": types.StringType,
		},
	}
}

type DeleteProjectRequest_SdkV2 struct {
	// The full resource path of the project to delete. Format:
	// projects/{project_id}
	Name types.String `tfsdk:"-"`
	// If true, permanently deletes the project and all of its data immediately.
	// If false or unset, the project is soft-deleted: it stops accepting
	// connections and is retained for 7 days, during which it can be restored
	// with Undelete, and is then permanently deleted. Deleting an already
	// soft-deleted project with `purge` set to true removes it immediately. See
	// https://docs.databricks.com/aws/en/oltp/projects/manage-projects for
	// details.
	Purge types.Bool `tfsdk:"-"`
}

func (to *DeleteProjectRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from DeleteProjectRequest_SdkV2) {
}

func (to *DeleteProjectRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from DeleteProjectRequest_SdkV2) {
}

func (m DeleteProjectRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["name"] = attrs["name"].SetRequired()
	attrs["purge"] = attrs["purge"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in DeleteProjectRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m DeleteProjectRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, DeleteProjectRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m DeleteProjectRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"name":  m.Name,
			"purge": m.Purge,
		})
}

// Type implements basetypes.ObjectValuable.
func (m DeleteProjectRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"name":  types.StringType,
			"purge": types.BoolType,
		},
	}
}

type DeleteRoleRequest_SdkV2 struct {
	// The full resource path of the role to delete. Format:
	// projects/{project_id}/branches/{branch_id}/roles/{role_id}
	Name types.String `tfsdk:"-"`
	// Reassign objects. If this is set, all objects owned by the role are
	// reassigned to the role specified in this parameter. The role must already
	// exist. Format: projects/{project_id}/branches/{branch_id}/roles/{role_id}
	//
	// NOTE: setting this requires spinning up a compute to succeed, since it
	// involves running SQL queries.
	ReassignOwnedTo types.String `tfsdk:"-"`
}

func (to *DeleteRoleRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from DeleteRoleRequest_SdkV2) {
}

func (to *DeleteRoleRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from DeleteRoleRequest_SdkV2) {
}

func (m DeleteRoleRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["name"] = attrs["name"].SetRequired()
	attrs["reassign_owned_to"] = attrs["reassign_owned_to"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in DeleteRoleRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m DeleteRoleRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, DeleteRoleRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m DeleteRoleRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"name":              m.Name,
			"reassign_owned_to": m.ReassignOwnedTo,
		})
}

// Type implements basetypes.ObjectValuable.
func (m DeleteRoleRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"name":              types.StringType,
			"reassign_owned_to": types.StringType,
		},
	}
}

type DeleteSnapshotRequest_SdkV2 struct {
	// The resource name of the snapshot to delete. Format:
	// projects/{project_id}/snapshots/{snapshot_id}
	Name types.String `tfsdk:"-"`
}

func (to *DeleteSnapshotRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from DeleteSnapshotRequest_SdkV2) {
}

func (to *DeleteSnapshotRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from DeleteSnapshotRequest_SdkV2) {
}

func (m DeleteSnapshotRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["name"] = attrs["name"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in DeleteSnapshotRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m DeleteSnapshotRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, DeleteSnapshotRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m DeleteSnapshotRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"name": m.Name,
		})
}

// Type implements basetypes.ObjectValuable.
func (m DeleteSnapshotRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"name": types.StringType,
		},
	}
}

type DeleteSyncedTableRequest_SdkV2 struct {
	// The Full resource name of the synced table, of the format
	// "synced_tables/{catalog}.{schema}.{table}", where (catalog, schema,
	// table) are the UC entity names.
	Name types.String `tfsdk:"-"`
}

func (to *DeleteSyncedTableRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from DeleteSyncedTableRequest_SdkV2) {
}

func (to *DeleteSyncedTableRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from DeleteSyncedTableRequest_SdkV2) {
}

func (m DeleteSyncedTableRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["name"] = attrs["name"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in DeleteSyncedTableRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m DeleteSyncedTableRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, DeleteSyncedTableRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m DeleteSyncedTableRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"name": m.Name,
		})
}

// Type implements basetypes.ObjectValuable.
func (m DeleteSyncedTableRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"name": types.StringType,
		},
	}
}

type DeltaTableSyncInfo_SdkV2 struct {
	// The timestamp when the above Delta version was committed in the source
	// Delta table. Note: This is the Delta commit time, not the time the data
	// was written to the synced table.
	DeltaCommitTime timetypes.RFC3339 `tfsdk:"delta_commit_time"`
	// The Delta Lake commit version that was last successfully synced.
	DeltaCommitVersion types.Int64 `tfsdk:"delta_commit_version"`
}

func (to *DeltaTableSyncInfo_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from DeltaTableSyncInfo_SdkV2) {
}

func (to *DeltaTableSyncInfo_SdkV2) SyncFieldsDuringRead(ctx context.Context, from DeltaTableSyncInfo_SdkV2) {
}

func (m DeltaTableSyncInfo_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["delta_commit_time"] = attrs["delta_commit_time"].SetComputed()
	attrs["delta_commit_version"] = attrs["delta_commit_version"].SetComputed()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in DeltaTableSyncInfo.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m DeltaTableSyncInfo_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, DeltaTableSyncInfo_SdkV2
// only implements ToObjectValue() and Type().
func (m DeltaTableSyncInfo_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"delta_commit_time":    m.DeltaCommitTime,
			"delta_commit_version": m.DeltaCommitVersion,
		})
}

// Type implements basetypes.ObjectValuable.
func (m DeltaTableSyncInfo_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"delta_commit_time":    timetypes.RFC3339{}.Type(ctx),
			"delta_commit_version": types.Int64Type,
		},
	}
}

// A compute endpoint of a Lakebase Postgres branch. An endpoint provides the
// compute that runs Postgres for the branch's data and the hostnames that
// clients connect to. Each branch has one read-write endpoint, created together
// with the branch, and can have additional read-only endpoints (read replicas).
type Endpoint_SdkV2 struct {
	// A timestamp indicating when the compute endpoint was created.
	CreateTime timetypes.RFC3339 `tfsdk:"create_time"`
	// The endpoint ID chosen when the endpoint was created. It is the final
	// segment of `name`.
	EndpointId types.String `tfsdk:"endpoint_id"`
	// Output only. The full resource path of the endpoint. Format:
	// projects/{project_id}/branches/{branch_id}/endpoints/{endpoint_id}
	Name types.String `tfsdk:"name"`
	// The branch containing this endpoint (API resource hierarchy). Format:
	// projects/{project_id}/branches/{branch_id}
	Parent types.String `tfsdk:"parent"`
	// The desired configuration of the endpoint. Every field under `spec`
	// except `endpoint_type` can be changed after creation. See `status` for
	// the configuration that is currently in effect.
	//
	// Read the resource's current values from `status`, rather than `spec`.
	// `spec` tracks field ownership for infrastructure-as-code tools and may
	// omit unmanaged fields.
	Spec types.List `tfsdk:"spec"`
	// The configuration and state of the endpoint that are currently in effect,
	// as reported by the system, including the hostnames to connect to.
	Status types.List `tfsdk:"status"`
	// A system-generated ID that identifies the endpoint. Unlike `name`, it is
	// not derived from the user-chosen endpoint ID. The endpoint's connection
	// hostnames are based on this ID.
	Uid types.String `tfsdk:"uid"`
	// A timestamp indicating when the compute endpoint was last updated.
	UpdateTime timetypes.RFC3339 `tfsdk:"update_time"`
}

func (to *Endpoint_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from Endpoint_SdkV2) {
	if !from.Spec.IsNull() && !from.Spec.IsUnknown() {
		if toSpec, ok := to.GetSpec(ctx); ok {
			if fromSpec, ok := from.GetSpec(ctx); ok {
				// Recursively sync the fields of Spec
				toSpec.SyncFieldsDuringCreateOrUpdate(ctx, fromSpec)
				to.SetSpec(ctx, toSpec)
			}
		}
	}
	if !from.Status.IsNull() && !from.Status.IsUnknown() {
		if toStatus, ok := to.GetStatus(ctx); ok {
			if fromStatus, ok := from.GetStatus(ctx); ok {
				// Recursively sync the fields of Status
				toStatus.SyncFieldsDuringCreateOrUpdate(ctx, fromStatus)
				to.SetStatus(ctx, toStatus)
			}
		}
	}
}

func (to *Endpoint_SdkV2) SyncFieldsDuringRead(ctx context.Context, from Endpoint_SdkV2) {
	if !from.Spec.IsNull() && !from.Spec.IsUnknown() {
		if toSpec, ok := to.GetSpec(ctx); ok {
			if fromSpec, ok := from.GetSpec(ctx); ok {
				toSpec.SyncFieldsDuringRead(ctx, fromSpec)
				to.SetSpec(ctx, toSpec)
			}
		}
	}
	if !from.Status.IsNull() && !from.Status.IsUnknown() {
		if toStatus, ok := to.GetStatus(ctx); ok {
			if fromStatus, ok := from.GetStatus(ctx); ok {
				toStatus.SyncFieldsDuringRead(ctx, fromStatus)
				to.SetStatus(ctx, toStatus)
			}
		}
	}
}

func (m Endpoint_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["create_time"] = attrs["create_time"].SetComputed()
	attrs["endpoint_id"] = attrs["endpoint_id"].SetComputed()
	attrs["name"] = attrs["name"].SetOptional()
	attrs["parent"] = attrs["parent"].SetComputed()
	attrs["spec"] = attrs["spec"].SetOptional()
	attrs["spec"] = attrs["spec"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["status"] = attrs["status"].SetComputed()
	attrs["status"] = attrs["status"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["uid"] = attrs["uid"].SetComputed()
	attrs["update_time"] = attrs["update_time"].SetComputed()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in Endpoint.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m Endpoint_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"spec":   reflect.TypeFor[EndpointSpec_SdkV2](),
		"status": reflect.TypeFor[EndpointStatus_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, Endpoint_SdkV2
// only implements ToObjectValue() and Type().
func (m Endpoint_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"create_time": m.CreateTime,
			"endpoint_id": m.EndpointId,
			"name":        m.Name,
			"parent":      m.Parent,
			"spec":        m.Spec,
			"status":      m.Status,
			"uid":         m.Uid,
			"update_time": m.UpdateTime,
		})
}

// Type implements basetypes.ObjectValuable.
func (m Endpoint_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"create_time": timetypes.RFC3339{}.Type(ctx),
			"endpoint_id": types.StringType,
			"name":        types.StringType,
			"parent":      types.StringType,
			"spec": basetypes.ListType{
				ElemType: EndpointSpec_SdkV2{}.Type(ctx),
			},
			"status": basetypes.ListType{
				ElemType: EndpointStatus_SdkV2{}.Type(ctx),
			},
			"uid":         types.StringType,
			"update_time": timetypes.RFC3339{}.Type(ctx),
		},
	}
}

// GetSpec returns the value of the Spec field in Endpoint_SdkV2 as
// a EndpointSpec_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *Endpoint_SdkV2) GetSpec(ctx context.Context) (EndpointSpec_SdkV2, bool) {
	var e EndpointSpec_SdkV2
	if m.Spec.IsNull() || m.Spec.IsUnknown() {
		return e, false
	}
	var v []EndpointSpec_SdkV2
	d := m.Spec.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetSpec sets the value of the Spec field in Endpoint_SdkV2.
func (m *Endpoint_SdkV2) SetSpec(ctx context.Context, v EndpointSpec_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["spec"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Spec = types.ListValueMust(t, vs)
}

// GetStatus returns the value of the Status field in Endpoint_SdkV2 as
// a EndpointStatus_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *Endpoint_SdkV2) GetStatus(ctx context.Context) (EndpointStatus_SdkV2, bool) {
	var e EndpointStatus_SdkV2
	if m.Status.IsNull() || m.Status.IsUnknown() {
		return e, false
	}
	var v []EndpointStatus_SdkV2
	d := m.Status.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetStatus sets the value of the Status field in Endpoint_SdkV2.
func (m *Endpoint_SdkV2) SetStatus(ctx context.Context, v EndpointStatus_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["status"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Status = types.ListValueMust(t, vs)
}

type EndpointGroupSpec_SdkV2 struct {
	// Whether to allow read-only connections to read-write endpoints. Only
	// relevant for read-write endpoints where `max` is greater than 1. When
	// enabled, the endpoint also reports a read-only host in `status.hosts`.
	EnableReadableSecondaries types.Bool `tfsdk:"enable_readable_secondaries"`
	// The maximum number of computes in the endpoint group. Currently, this
	// must be equal to min. Set to 1 for single compute endpoints, to disable
	// HA. To manually suspend all computes in an endpoint group, set disabled
	// to true on the EndpointSpec.
	Max types.Int64 `tfsdk:"max"`
	// The minimum number of computes in the endpoint group. Currently, this
	// must be equal to max. This must be greater than or equal to 1.
	Min types.Int64 `tfsdk:"min"`
}

func (to *EndpointGroupSpec_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from EndpointGroupSpec_SdkV2) {
}

func (to *EndpointGroupSpec_SdkV2) SyncFieldsDuringRead(ctx context.Context, from EndpointGroupSpec_SdkV2) {
}

func (m EndpointGroupSpec_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["enable_readable_secondaries"] = attrs["enable_readable_secondaries"].SetOptional()
	attrs["max"] = attrs["max"].SetRequired()
	attrs["min"] = attrs["min"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in EndpointGroupSpec.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m EndpointGroupSpec_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, EndpointGroupSpec_SdkV2
// only implements ToObjectValue() and Type().
func (m EndpointGroupSpec_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"enable_readable_secondaries": m.EnableReadableSecondaries,
			"max":                         m.Max,
			"min":                         m.Min,
		})
}

// Type implements basetypes.ObjectValuable.
func (m EndpointGroupSpec_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"enable_readable_secondaries": types.BoolType,
			"max":                         types.Int64Type,
			"min":                         types.Int64Type,
		},
	}
}

type EndpointGroupStatus_SdkV2 struct {
	// Whether read-only connections to read-write endpoints are allowed. Only
	// relevant if the endpoint has more than one compute (`max` greater than
	// 1).
	EnableReadableSecondaries types.Bool `tfsdk:"enable_readable_secondaries"`
	// The maximum number of computes in the endpoint group. Currently, this
	// must be equal to min. Set to 1 for single compute endpoints, to disable
	// HA. To manually suspend all computes in an endpoint group, set disabled
	// to true on the EndpointSpec.
	Max types.Int64 `tfsdk:"max"`
	// The minimum number of computes in the endpoint group. Currently, this
	// must be equal to max. This must be greater than or equal to 1.
	Min types.Int64 `tfsdk:"min"`
}

func (to *EndpointGroupStatus_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from EndpointGroupStatus_SdkV2) {
}

func (to *EndpointGroupStatus_SdkV2) SyncFieldsDuringRead(ctx context.Context, from EndpointGroupStatus_SdkV2) {
}

func (m EndpointGroupStatus_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["enable_readable_secondaries"] = attrs["enable_readable_secondaries"].SetComputed()
	attrs["max"] = attrs["max"].SetRequired()
	attrs["min"] = attrs["min"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in EndpointGroupStatus.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m EndpointGroupStatus_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, EndpointGroupStatus_SdkV2
// only implements ToObjectValue() and Type().
func (m EndpointGroupStatus_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"enable_readable_secondaries": m.EnableReadableSecondaries,
			"max":                         m.Max,
			"min":                         m.Min,
		})
}

// Type implements basetypes.ObjectValuable.
func (m EndpointGroupStatus_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"enable_readable_secondaries": types.BoolType,
			"max":                         types.Int64Type,
			"min":                         types.Int64Type,
		},
	}
}

// Encapsulates various hostnames (r/w or r/o, pooled or not) for an endpoint.
type EndpointHosts_SdkV2 struct {
	// The hostname to connect to this endpoint. For read-write endpoints, this
	// is a read-write hostname which connects to the primary compute. For
	// read-only endpoints, this is a read-only hostname which allows read-only
	// operations.
	Host types.String `tfsdk:"host"`
	// An optionally defined read-only host for the endpoint, without pooling.
	// For read-only endpoints, this attribute is always defined and is
	// equivalent to host. For read-write endpoints, this attribute is defined
	// if the enclosing endpoint is a group with greater than 1 computes
	// configured, and has readable secondaries enabled.
	ReadOnlyHost types.String `tfsdk:"read_only_host"`
	// The read-only hostname of the compute endpoint, with pooling. This
	// attribute is always defined for read-only endpoints, and may be defined
	// for read-write endpoints if configured with read replicas and allow
	// read-only connections.
	ReadOnlyPooledHost types.String `tfsdk:"read_only_pooled_host"`
	// The read-write hostname of the compute endpoint, with pooling. This
	// attribute is only defined for read-write endpoints.
	ReadWritePooledHost types.String `tfsdk:"read_write_pooled_host"`
}

func (to *EndpointHosts_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from EndpointHosts_SdkV2) {
}

func (to *EndpointHosts_SdkV2) SyncFieldsDuringRead(ctx context.Context, from EndpointHosts_SdkV2) {
}

func (m EndpointHosts_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["host"] = attrs["host"].SetComputed()
	attrs["read_only_host"] = attrs["read_only_host"].SetComputed()
	attrs["read_only_pooled_host"] = attrs["read_only_pooled_host"].SetComputed()
	attrs["read_write_pooled_host"] = attrs["read_write_pooled_host"].SetComputed()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in EndpointHosts.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m EndpointHosts_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, EndpointHosts_SdkV2
// only implements ToObjectValue() and Type().
func (m EndpointHosts_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"host":                   m.Host,
			"read_only_host":         m.ReadOnlyHost,
			"read_only_pooled_host":  m.ReadOnlyPooledHost,
			"read_write_pooled_host": m.ReadWritePooledHost,
		})
}

// Type implements basetypes.ObjectValuable.
func (m EndpointHosts_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"host":                   types.StringType,
			"read_only_host":         types.StringType,
			"read_only_pooled_host":  types.StringType,
			"read_write_pooled_host": types.StringType,
		},
	}
}

type EndpointOperationMetadata_SdkV2 struct {
}

func (to *EndpointOperationMetadata_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from EndpointOperationMetadata_SdkV2) {
}

func (to *EndpointOperationMetadata_SdkV2) SyncFieldsDuringRead(ctx context.Context, from EndpointOperationMetadata_SdkV2) {
}

func (m EndpointOperationMetadata_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in EndpointOperationMetadata.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m EndpointOperationMetadata_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, EndpointOperationMetadata_SdkV2
// only implements ToObjectValue() and Type().
func (m EndpointOperationMetadata_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{})
}

// Type implements basetypes.ObjectValuable.
func (m EndpointOperationMetadata_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{},
	}
}

// A collection of settings for a compute endpoint.
type EndpointSettings_SdkV2 struct {
	// Postgres server parameters to set on the compute endpoint, keyed by
	// parameter name. Each value is given as a string.
	PgSettings types.Map `tfsdk:"pg_settings"`
}

func (to *EndpointSettings_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from EndpointSettings_SdkV2) {
	if !from.PgSettings.IsNull() && !from.PgSettings.IsUnknown() && to.PgSettings.IsNull() && len(from.PgSettings.Elements()) == 0 {
		// The default representation of an empty map for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty map for PgSettings, and the deserialized field value is Null,
		// set the resulting resource state to the empty map to match the planned value.
		to.PgSettings = from.PgSettings
	}
}

func (to *EndpointSettings_SdkV2) SyncFieldsDuringRead(ctx context.Context, from EndpointSettings_SdkV2) {
	if !from.PgSettings.IsNull() && !from.PgSettings.IsUnknown() && to.PgSettings.IsNull() && len(from.PgSettings.Elements()) == 0 {
		// The default representation of an empty map for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty map for PgSettings, and the deserialized field value is Null,
		// set the resulting resource state to the empty map to match the planned value.
		to.PgSettings = from.PgSettings
	}
}

func (m EndpointSettings_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["pg_settings"] = attrs["pg_settings"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in EndpointSettings.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m EndpointSettings_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"pg_settings": reflect.TypeFor[types.String](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, EndpointSettings_SdkV2
// only implements ToObjectValue() and Type().
func (m EndpointSettings_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"pg_settings": m.PgSettings,
		})
}

// Type implements basetypes.ObjectValuable.
func (m EndpointSettings_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"pg_settings": basetypes.MapType{
				ElemType: types.StringType,
			},
		},
	}
}

// GetPgSettings returns the value of the PgSettings field in EndpointSettings_SdkV2 as
// a map of string to types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *EndpointSettings_SdkV2) GetPgSettings(ctx context.Context) (map[string]types.String, bool) {
	if m.PgSettings.IsNull() || m.PgSettings.IsUnknown() {
		return nil, false
	}
	var v map[string]types.String
	d := m.PgSettings.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetPgSettings sets the value of the PgSettings field in EndpointSettings_SdkV2.
func (m *EndpointSettings_SdkV2) SetPgSettings(ctx context.Context, v map[string]types.String) {
	vs := make(map[string]attr.Value, len(v))
	for k, e := range v {
		vs[k] = e
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["pg_settings"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.PgSettings = types.MapValueMust(t, vs)
}

type EndpointSpec_SdkV2 struct {
	// The maximum number of Compute Units. The maximum value is 64. The
	// difference between the minimum and maximum Compute Units (max - min) must
	// not exceed 16. Set it equal to `autoscaling_limit_min_cu` for a
	// fixed-size compute. When omitted at creation, the project's default
	// endpoint settings apply.
	AutoscalingLimitMaxCu types.Float64 `tfsdk:"autoscaling_limit_max_cu"`
	// The minimum number of Compute Units. Minimum value is 0.5, and it must
	// not exceed `autoscaling_limit_max_cu`. When omitted at creation, the
	// project's default endpoint settings apply.
	AutoscalingLimitMinCu types.Float64 `tfsdk:"autoscaling_limit_min_cu"`
	// Whether to restrict connections to the compute endpoint. Enabling this
	// option schedules a suspend compute operation. A disabled compute endpoint
	// cannot be enabled by a connection or console action. To accept
	// connections again, set this field back to false.
	Disabled types.Bool `tfsdk:"disabled"`
	// The endpoint type. A branch can only have one READ_WRITE endpoint.
	EndpointType types.String `tfsdk:"endpoint_type"`
	// Settings for optional HA configuration of the endpoint. If unspecified,
	// the endpoint defaults to non HA settings, with a single compute backing
	// the endpoint (and no readable secondaries for Read/Write endpoints).
	// Automatic suspension is not available for an endpoint with more than one
	// compute, so set `no_suspension` to true when configuring one.
	Group types.List `tfsdk:"group"`
	// When set to true, explicitly disables automatic suspension (never
	// suspend). The value must be true when provided. Mutually exclusive with
	// `suspend_timeout_duration`.
	NoSuspension types.Bool `tfsdk:"no_suspension"`
	// Postgres server parameters for the compute endpoint. On update, an empty
	// `pg_settings` map leaves the current parameters unchanged.
	Settings types.List `tfsdk:"settings"`
	// Duration of inactivity after which the compute endpoint is automatically
	// suspended. If specified, the value must be between 60s and 604800s (1
	// minute to 1 week). A suspended endpoint keeps its hostnames and
	// configuration, and the next connection attempt restarts it. When neither
	// this field nor `no_suspension` is set at creation, the project's default
	// endpoint settings apply. Mutually exclusive with `no_suspension`.
	SuspendTimeoutDuration timetypes.GoDuration `tfsdk:"suspend_timeout_duration"`
}

func (to *EndpointSpec_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from EndpointSpec_SdkV2) {
	if !from.Group.IsNull() && !from.Group.IsUnknown() {
		if toGroup, ok := to.GetGroup(ctx); ok {
			if fromGroup, ok := from.GetGroup(ctx); ok {
				// Recursively sync the fields of Group
				toGroup.SyncFieldsDuringCreateOrUpdate(ctx, fromGroup)
				to.SetGroup(ctx, toGroup)
			}
		}
	}
	if !from.Settings.IsNull() && !from.Settings.IsUnknown() {
		if toSettings, ok := to.GetSettings(ctx); ok {
			if fromSettings, ok := from.GetSettings(ctx); ok {
				// Recursively sync the fields of Settings
				toSettings.SyncFieldsDuringCreateOrUpdate(ctx, fromSettings)
				to.SetSettings(ctx, toSettings)
			}
		}
	}
}

func (to *EndpointSpec_SdkV2) SyncFieldsDuringRead(ctx context.Context, from EndpointSpec_SdkV2) {
	if !from.Group.IsNull() && !from.Group.IsUnknown() {
		if toGroup, ok := to.GetGroup(ctx); ok {
			if fromGroup, ok := from.GetGroup(ctx); ok {
				toGroup.SyncFieldsDuringRead(ctx, fromGroup)
				to.SetGroup(ctx, toGroup)
			}
		}
	}
	if !from.Settings.IsNull() && !from.Settings.IsUnknown() {
		if toSettings, ok := to.GetSettings(ctx); ok {
			if fromSettings, ok := from.GetSettings(ctx); ok {
				toSettings.SyncFieldsDuringRead(ctx, fromSettings)
				to.SetSettings(ctx, toSettings)
			}
		}
	}
}

func (m EndpointSpec_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["autoscaling_limit_max_cu"] = attrs["autoscaling_limit_max_cu"].SetOptional()
	attrs["autoscaling_limit_min_cu"] = attrs["autoscaling_limit_min_cu"].SetOptional()
	attrs["disabled"] = attrs["disabled"].SetOptional()
	attrs["endpoint_type"] = attrs["endpoint_type"].SetRequired()
	attrs["endpoint_type"] = attrs["endpoint_type"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.RequiresReplace()).(tfschema.AttributeBuilder)
	attrs["group"] = attrs["group"].SetOptional()
	attrs["group"] = attrs["group"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["no_suspension"] = attrs["no_suspension"].SetOptional()
	attrs["settings"] = attrs["settings"].SetOptional()
	attrs["settings"] = attrs["settings"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["suspend_timeout_duration"] = attrs["suspend_timeout_duration"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in EndpointSpec.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m EndpointSpec_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"group":    reflect.TypeFor[EndpointGroupSpec_SdkV2](),
		"settings": reflect.TypeFor[EndpointSettings_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, EndpointSpec_SdkV2
// only implements ToObjectValue() and Type().
func (m EndpointSpec_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"autoscaling_limit_max_cu": m.AutoscalingLimitMaxCu,
			"autoscaling_limit_min_cu": m.AutoscalingLimitMinCu,
			"disabled":                 m.Disabled,
			"endpoint_type":            m.EndpointType,
			"group":                    m.Group,
			"no_suspension":            m.NoSuspension,
			"settings":                 m.Settings,
			"suspend_timeout_duration": m.SuspendTimeoutDuration,
		})
}

// Type implements basetypes.ObjectValuable.
func (m EndpointSpec_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"autoscaling_limit_max_cu": types.Float64Type,
			"autoscaling_limit_min_cu": types.Float64Type,
			"disabled":                 types.BoolType,
			"endpoint_type":            types.StringType,
			"group": basetypes.ListType{
				ElemType: EndpointGroupSpec_SdkV2{}.Type(ctx),
			},
			"no_suspension": types.BoolType,
			"settings": basetypes.ListType{
				ElemType: EndpointSettings_SdkV2{}.Type(ctx),
			},
			"suspend_timeout_duration": timetypes.GoDuration{}.Type(ctx),
		},
	}
}

// GetGroup returns the value of the Group field in EndpointSpec_SdkV2 as
// a EndpointGroupSpec_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *EndpointSpec_SdkV2) GetGroup(ctx context.Context) (EndpointGroupSpec_SdkV2, bool) {
	var e EndpointGroupSpec_SdkV2
	if m.Group.IsNull() || m.Group.IsUnknown() {
		return e, false
	}
	var v []EndpointGroupSpec_SdkV2
	d := m.Group.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetGroup sets the value of the Group field in EndpointSpec_SdkV2.
func (m *EndpointSpec_SdkV2) SetGroup(ctx context.Context, v EndpointGroupSpec_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["group"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Group = types.ListValueMust(t, vs)
}

// GetSettings returns the value of the Settings field in EndpointSpec_SdkV2 as
// a EndpointSettings_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *EndpointSpec_SdkV2) GetSettings(ctx context.Context) (EndpointSettings_SdkV2, bool) {
	var e EndpointSettings_SdkV2
	if m.Settings.IsNull() || m.Settings.IsUnknown() {
		return e, false
	}
	var v []EndpointSettings_SdkV2
	d := m.Settings.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetSettings sets the value of the Settings field in EndpointSpec_SdkV2.
func (m *EndpointSpec_SdkV2) SetSettings(ctx context.Context, v EndpointSettings_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["settings"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Settings = types.ListValueMust(t, vs)
}

type EndpointStatus_SdkV2 struct {
	// The maximum number of Compute Units. The maximum value is 64. The
	// difference between the minimum and maximum Compute Units (max - min) must
	// not exceed 16.
	AutoscalingLimitMaxCu types.Float64 `tfsdk:"autoscaling_limit_max_cu"`
	// The minimum number of Compute Units.
	AutoscalingLimitMinCu types.Float64 `tfsdk:"autoscaling_limit_min_cu"`
	// The state the compute endpoint is in now.
	CurrentState types.String `tfsdk:"current_state"`
	// Whether to restrict connections to the compute endpoint. Enabling this
	// option schedules a suspend compute operation. A disabled compute endpoint
	// cannot be enabled by a connection or console action.
	Disabled types.Bool `tfsdk:"disabled"`
	// The endpoint ID, which is the final segment of the endpoint's resource
	// name.
	EndpointId types.String `tfsdk:"endpoint_id"`
	// The endpoint type. A branch can only have one READ_WRITE endpoint.
	EndpointType types.String `tfsdk:"endpoint_type"`
	// Details on the HA configuration of the endpoint.
	Group types.List `tfsdk:"group"`
	// Contains host information for connecting to the endpoint.
	Hosts types.List `tfsdk:"hosts"`
	// A timestamp indicating when the compute endpoint was last active.
	LastActiveTime timetypes.RFC3339 `tfsdk:"last_active_time"`
	// The state the compute endpoint is transitioning to, if a transition is in
	// progress.
	PendingState types.String `tfsdk:"pending_state"`
	// The Postgres server parameters currently set on the compute endpoint.
	Settings types.List `tfsdk:"settings"`
	// Duration of inactivity after which the compute endpoint is automatically
	// suspended. Absent when automatic suspension is disabled.
	SuspendTimeoutDuration timetypes.GoDuration `tfsdk:"suspend_timeout_duration"`
}

func (to *EndpointStatus_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from EndpointStatus_SdkV2) {
	if !from.Group.IsNull() && !from.Group.IsUnknown() {
		if toGroup, ok := to.GetGroup(ctx); ok {
			if fromGroup, ok := from.GetGroup(ctx); ok {
				// Recursively sync the fields of Group
				toGroup.SyncFieldsDuringCreateOrUpdate(ctx, fromGroup)
				to.SetGroup(ctx, toGroup)
			}
		}
	}
	if !from.Hosts.IsNull() && !from.Hosts.IsUnknown() {
		if toHosts, ok := to.GetHosts(ctx); ok {
			if fromHosts, ok := from.GetHosts(ctx); ok {
				// Recursively sync the fields of Hosts
				toHosts.SyncFieldsDuringCreateOrUpdate(ctx, fromHosts)
				to.SetHosts(ctx, toHosts)
			}
		}
	}
	if !from.Settings.IsNull() && !from.Settings.IsUnknown() {
		if toSettings, ok := to.GetSettings(ctx); ok {
			if fromSettings, ok := from.GetSettings(ctx); ok {
				// Recursively sync the fields of Settings
				toSettings.SyncFieldsDuringCreateOrUpdate(ctx, fromSettings)
				to.SetSettings(ctx, toSettings)
			}
		}
	}
}

func (to *EndpointStatus_SdkV2) SyncFieldsDuringRead(ctx context.Context, from EndpointStatus_SdkV2) {
	if !from.Group.IsNull() && !from.Group.IsUnknown() {
		if toGroup, ok := to.GetGroup(ctx); ok {
			if fromGroup, ok := from.GetGroup(ctx); ok {
				toGroup.SyncFieldsDuringRead(ctx, fromGroup)
				to.SetGroup(ctx, toGroup)
			}
		}
	}
	if !from.Hosts.IsNull() && !from.Hosts.IsUnknown() {
		if toHosts, ok := to.GetHosts(ctx); ok {
			if fromHosts, ok := from.GetHosts(ctx); ok {
				toHosts.SyncFieldsDuringRead(ctx, fromHosts)
				to.SetHosts(ctx, toHosts)
			}
		}
	}
	if !from.Settings.IsNull() && !from.Settings.IsUnknown() {
		if toSettings, ok := to.GetSettings(ctx); ok {
			if fromSettings, ok := from.GetSettings(ctx); ok {
				toSettings.SyncFieldsDuringRead(ctx, fromSettings)
				to.SetSettings(ctx, toSettings)
			}
		}
	}
}

func (m EndpointStatus_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["autoscaling_limit_max_cu"] = attrs["autoscaling_limit_max_cu"].SetComputed()
	attrs["autoscaling_limit_min_cu"] = attrs["autoscaling_limit_min_cu"].SetComputed()
	attrs["current_state"] = attrs["current_state"].SetComputed()
	attrs["disabled"] = attrs["disabled"].SetComputed()
	attrs["endpoint_id"] = attrs["endpoint_id"].SetComputed()
	attrs["endpoint_type"] = attrs["endpoint_type"].SetComputed()
	attrs["group"] = attrs["group"].SetComputed()
	attrs["group"] = attrs["group"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["hosts"] = attrs["hosts"].SetComputed()
	attrs["hosts"] = attrs["hosts"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["last_active_time"] = attrs["last_active_time"].SetComputed()
	attrs["pending_state"] = attrs["pending_state"].SetComputed()
	attrs["settings"] = attrs["settings"].SetComputed()
	attrs["settings"] = attrs["settings"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["suspend_timeout_duration"] = attrs["suspend_timeout_duration"].SetComputed()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in EndpointStatus.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m EndpointStatus_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"group":    reflect.TypeFor[EndpointGroupStatus_SdkV2](),
		"hosts":    reflect.TypeFor[EndpointHosts_SdkV2](),
		"settings": reflect.TypeFor[EndpointSettings_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, EndpointStatus_SdkV2
// only implements ToObjectValue() and Type().
func (m EndpointStatus_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"autoscaling_limit_max_cu": m.AutoscalingLimitMaxCu,
			"autoscaling_limit_min_cu": m.AutoscalingLimitMinCu,
			"current_state":            m.CurrentState,
			"disabled":                 m.Disabled,
			"endpoint_id":              m.EndpointId,
			"endpoint_type":            m.EndpointType,
			"group":                    m.Group,
			"hosts":                    m.Hosts,
			"last_active_time":         m.LastActiveTime,
			"pending_state":            m.PendingState,
			"settings":                 m.Settings,
			"suspend_timeout_duration": m.SuspendTimeoutDuration,
		})
}

// Type implements basetypes.ObjectValuable.
func (m EndpointStatus_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"autoscaling_limit_max_cu": types.Float64Type,
			"autoscaling_limit_min_cu": types.Float64Type,
			"current_state":            types.StringType,
			"disabled":                 types.BoolType,
			"endpoint_id":              types.StringType,
			"endpoint_type":            types.StringType,
			"group": basetypes.ListType{
				ElemType: EndpointGroupStatus_SdkV2{}.Type(ctx),
			},
			"hosts": basetypes.ListType{
				ElemType: EndpointHosts_SdkV2{}.Type(ctx),
			},
			"last_active_time": timetypes.RFC3339{}.Type(ctx),
			"pending_state":    types.StringType,
			"settings": basetypes.ListType{
				ElemType: EndpointSettings_SdkV2{}.Type(ctx),
			},
			"suspend_timeout_duration": timetypes.GoDuration{}.Type(ctx),
		},
	}
}

// GetGroup returns the value of the Group field in EndpointStatus_SdkV2 as
// a EndpointGroupStatus_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *EndpointStatus_SdkV2) GetGroup(ctx context.Context) (EndpointGroupStatus_SdkV2, bool) {
	var e EndpointGroupStatus_SdkV2
	if m.Group.IsNull() || m.Group.IsUnknown() {
		return e, false
	}
	var v []EndpointGroupStatus_SdkV2
	d := m.Group.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetGroup sets the value of the Group field in EndpointStatus_SdkV2.
func (m *EndpointStatus_SdkV2) SetGroup(ctx context.Context, v EndpointGroupStatus_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["group"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Group = types.ListValueMust(t, vs)
}

// GetHosts returns the value of the Hosts field in EndpointStatus_SdkV2 as
// a EndpointHosts_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *EndpointStatus_SdkV2) GetHosts(ctx context.Context) (EndpointHosts_SdkV2, bool) {
	var e EndpointHosts_SdkV2
	if m.Hosts.IsNull() || m.Hosts.IsUnknown() {
		return e, false
	}
	var v []EndpointHosts_SdkV2
	d := m.Hosts.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetHosts sets the value of the Hosts field in EndpointStatus_SdkV2.
func (m *EndpointStatus_SdkV2) SetHosts(ctx context.Context, v EndpointHosts_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["hosts"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Hosts = types.ListValueMust(t, vs)
}

// GetSettings returns the value of the Settings field in EndpointStatus_SdkV2 as
// a EndpointSettings_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *EndpointStatus_SdkV2) GetSettings(ctx context.Context) (EndpointSettings_SdkV2, bool) {
	var e EndpointSettings_SdkV2
	if m.Settings.IsNull() || m.Settings.IsUnknown() {
		return e, false
	}
	var v []EndpointSettings_SdkV2
	d := m.Settings.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetSettings sets the value of the Settings field in EndpointStatus_SdkV2.
func (m *EndpointStatus_SdkV2) SetSettings(ctx context.Context, v EndpointSettings_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["settings"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Settings = types.ListValueMust(t, vs)
}

type GenerateDatabaseCredentialRequest_SdkV2 struct {
	// The returned token will be scoped to UC tables with the specified
	// permissions. A token that carries claims cannot connect through the
	// built-in connection pooler, so it needs a direct connection to the
	// endpoint.
	Claims types.List `tfsdk:"claims"`
	// The endpoint resource name for which this credential will be generated.
	// Format:
	// projects/{project_id}/branches/{branch_id}/endpoints/{endpoint_id} The
	// endpoint must exist in the caller's workspace.
	Endpoint types.String `tfsdk:"endpoint"`
	// Timestamp in UTC of when this credential should expire. Must be at least
	// 300 seconds (5 minutes) and at most 1 hour from the current time.
	ExpireTime timetypes.RFC3339 `tfsdk:"expire_time"`
	// The display name of a `Databricks` workspace group. When set, the
	// returned credential is scoped to this group, so the caller connects
	// directly as the group's Postgres role, and the role's Postgres grants
	// apply. The caller must be a member of the group. When omitted, the
	// credential is scoped to the caller's own identity.
	GroupName types.String `tfsdk:"group_name"`
	// The requested time-to-live for the generated credential token. Must be at
	// least 300 seconds (5 minutes) and at most 3600 seconds (1 hour).
	Ttl timetypes.GoDuration `tfsdk:"ttl"`
}

func (to *GenerateDatabaseCredentialRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from GenerateDatabaseCredentialRequest_SdkV2) {
	if !from.Claims.IsNull() && !from.Claims.IsUnknown() && to.Claims.IsNull() && len(from.Claims.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Claims, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Claims = from.Claims
	}
	if !from.Claims.IsNull() && !from.Claims.IsUnknown() {
		if toClaims, ok := to.GetClaims(ctx); ok {
			if fromClaims, ok := from.GetClaims(ctx); ok {
				// Recursively sync the fields of each Claims element by position.
				for i := range toClaims {
					if i < len(fromClaims) {
						toClaims[i].SyncFieldsDuringCreateOrUpdate(ctx, fromClaims[i])
					}
				}
				to.SetClaims(ctx, toClaims)
			}
		}
	}
}

func (to *GenerateDatabaseCredentialRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from GenerateDatabaseCredentialRequest_SdkV2) {
	if !from.Claims.IsNull() && !from.Claims.IsUnknown() && to.Claims.IsNull() && len(from.Claims.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Claims, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Claims = from.Claims
	}
	if !from.Claims.IsNull() && !from.Claims.IsUnknown() {
		if toClaims, ok := to.GetClaims(ctx); ok {
			if fromClaims, ok := from.GetClaims(ctx); ok {
				for i := range toClaims {
					if i < len(fromClaims) {
						toClaims[i].SyncFieldsDuringRead(ctx, fromClaims[i])
					}
				}
				to.SetClaims(ctx, toClaims)
			}
		}
	}
}

func (m GenerateDatabaseCredentialRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["claims"] = attrs["claims"].SetOptional()
	attrs["endpoint"] = attrs["endpoint"].SetRequired()
	attrs["expire_time"] = attrs["expire_time"].SetOptional()
	attrs["group_name"] = attrs["group_name"].SetOptional()
	attrs["ttl"] = attrs["ttl"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in GenerateDatabaseCredentialRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m GenerateDatabaseCredentialRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"claims": reflect.TypeFor[RequestedClaims_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, GenerateDatabaseCredentialRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m GenerateDatabaseCredentialRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"claims":      m.Claims,
			"endpoint":    m.Endpoint,
			"expire_time": m.ExpireTime,
			"group_name":  m.GroupName,
			"ttl":         m.Ttl,
		})
}

// Type implements basetypes.ObjectValuable.
func (m GenerateDatabaseCredentialRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"claims": basetypes.ListType{
				ElemType: RequestedClaims_SdkV2{}.Type(ctx),
			},
			"endpoint":    types.StringType,
			"expire_time": timetypes.RFC3339{}.Type(ctx),
			"group_name":  types.StringType,
			"ttl":         timetypes.GoDuration{}.Type(ctx),
		},
	}
}

// GetClaims returns the value of the Claims field in GenerateDatabaseCredentialRequest_SdkV2 as
// a slice of RequestedClaims_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *GenerateDatabaseCredentialRequest_SdkV2) GetClaims(ctx context.Context) ([]RequestedClaims_SdkV2, bool) {
	if m.Claims.IsNull() || m.Claims.IsUnknown() {
		return nil, false
	}
	var v []RequestedClaims_SdkV2
	d := m.Claims.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetClaims sets the value of the Claims field in GenerateDatabaseCredentialRequest_SdkV2.
func (m *GenerateDatabaseCredentialRequest_SdkV2) SetClaims(ctx context.Context, v []RequestedClaims_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["claims"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Claims = types.ListValueMust(t, vs)
}

type GetAssessmentRequest_SdkV2 struct {
	// Required. The assessment resource name, in the format
	// `migrations/{migration}/assessments/{assessment}`.
	Name types.String `tfsdk:"-"`
}

func (to *GetAssessmentRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from GetAssessmentRequest_SdkV2) {
}

func (to *GetAssessmentRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from GetAssessmentRequest_SdkV2) {
}

func (m GetAssessmentRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["name"] = attrs["name"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in GetAssessmentRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m GetAssessmentRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, GetAssessmentRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m GetAssessmentRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"name": m.Name,
		})
}

// Type implements basetypes.ObjectValuable.
func (m GetAssessmentRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"name": types.StringType,
		},
	}
}

type GetBranchRequest_SdkV2 struct {
	// The full resource path of the branch to retrieve. Format:
	// projects/{project_id}/branches/{branch_id}
	Name types.String `tfsdk:"-"`
}

func (to *GetBranchRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from GetBranchRequest_SdkV2) {
}

func (to *GetBranchRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from GetBranchRequest_SdkV2) {
}

func (m GetBranchRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["name"] = attrs["name"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in GetBranchRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m GetBranchRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, GetBranchRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m GetBranchRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"name": m.Name,
		})
}

// Type implements basetypes.ObjectValuable.
func (m GetBranchRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"name": types.StringType,
		},
	}
}

type GetCatalogRequest_SdkV2 struct {
	// The full resource path of the catalog to retrieve.
	//
	// Format: "catalogs/{catalog_id}".
	Name types.String `tfsdk:"-"`
}

func (to *GetCatalogRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from GetCatalogRequest_SdkV2) {
}

func (to *GetCatalogRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from GetCatalogRequest_SdkV2) {
}

func (m GetCatalogRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["name"] = attrs["name"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in GetCatalogRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m GetCatalogRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, GetCatalogRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m GetCatalogRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"name": m.Name,
		})
}

// Type implements basetypes.ObjectValuable.
func (m GetCatalogRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"name": types.StringType,
		},
	}
}

type GetCdfConfigRequest_SdkV2 struct {
	// The resource name of the CdfConfig to retrieve. Format:
	// projects/{project}/branches/{branch}/databases/{database}/cdf-configs/{cdf_config}
	Name types.String `tfsdk:"-"`
}

func (to *GetCdfConfigRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from GetCdfConfigRequest_SdkV2) {
}

func (to *GetCdfConfigRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from GetCdfConfigRequest_SdkV2) {
}

func (m GetCdfConfigRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["name"] = attrs["name"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in GetCdfConfigRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m GetCdfConfigRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, GetCdfConfigRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m GetCdfConfigRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"name": m.Name,
		})
}

// Type implements basetypes.ObjectValuable.
func (m GetCdfConfigRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"name": types.StringType,
		},
	}
}

type GetCdfStatusRequest_SdkV2 struct {
	// The resource name of the CdfStatus to retrieve. Format:
	// projects/{project}/branches/{branch}/databases/{database}/cdf-configs/{cdf_config}/cdf-statuses/{cdf_status}
	Name types.String `tfsdk:"-"`
}

func (to *GetCdfStatusRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from GetCdfStatusRequest_SdkV2) {
}

func (to *GetCdfStatusRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from GetCdfStatusRequest_SdkV2) {
}

func (m GetCdfStatusRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["name"] = attrs["name"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in GetCdfStatusRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m GetCdfStatusRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, GetCdfStatusRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m GetCdfStatusRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"name": m.Name,
		})
}

// Type implements basetypes.ObjectValuable.
func (m GetCdfStatusRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"name": types.StringType,
		},
	}
}

type GetDataApiRequest_SdkV2 struct {
	// Resource name:
	// projects/{project_id}/branches/{branch_id}/databases/{database_id}/data-api
	Name types.String `tfsdk:"-"`
}

func (to *GetDataApiRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from GetDataApiRequest_SdkV2) {
}

func (to *GetDataApiRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from GetDataApiRequest_SdkV2) {
}

func (m GetDataApiRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["name"] = attrs["name"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in GetDataApiRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m GetDataApiRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, GetDataApiRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m GetDataApiRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"name": m.Name,
		})
}

// Type implements basetypes.ObjectValuable.
func (m GetDataApiRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"name": types.StringType,
		},
	}
}

type GetDatabaseRequest_SdkV2 struct {
	// The name of the Database to retrieve. Format:
	// projects/{project_id}/branches/{branch_id}/databases/{database_id}
	Name types.String `tfsdk:"-"`
}

func (to *GetDatabaseRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from GetDatabaseRequest_SdkV2) {
}

func (to *GetDatabaseRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from GetDatabaseRequest_SdkV2) {
}

func (m GetDatabaseRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["name"] = attrs["name"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in GetDatabaseRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m GetDatabaseRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, GetDatabaseRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m GetDatabaseRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"name": m.Name,
		})
}

// Type implements basetypes.ObjectValuable.
func (m GetDatabaseRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"name": types.StringType,
		},
	}
}

type GetEndpointRequest_SdkV2 struct {
	// The full resource path of the endpoint to retrieve. Format:
	// projects/{project_id}/branches/{branch_id}/endpoints/{endpoint_id}
	Name types.String `tfsdk:"-"`
}

func (to *GetEndpointRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from GetEndpointRequest_SdkV2) {
}

func (to *GetEndpointRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from GetEndpointRequest_SdkV2) {
}

func (m GetEndpointRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["name"] = attrs["name"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in GetEndpointRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m GetEndpointRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, GetEndpointRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m GetEndpointRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"name": m.Name,
		})
}

// Type implements basetypes.ObjectValuable.
func (m GetEndpointRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"name": types.StringType,
		},
	}
}

type GetMigrationRequest_SdkV2 struct {
	// Required. The migration resource name, in the format
	// `migrations/{migration}`.
	Name types.String `tfsdk:"-"`
}

func (to *GetMigrationRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from GetMigrationRequest_SdkV2) {
}

func (to *GetMigrationRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from GetMigrationRequest_SdkV2) {
}

func (m GetMigrationRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["name"] = attrs["name"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in GetMigrationRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m GetMigrationRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, GetMigrationRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m GetMigrationRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"name": m.Name,
		})
}

// Type implements basetypes.ObjectValuable.
func (m GetMigrationRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"name": types.StringType,
		},
	}
}

type GetOperationRequest_SdkV2 struct {
	// The name of the operation resource.
	Name types.String `tfsdk:"-"`
}

func (to *GetOperationRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from GetOperationRequest_SdkV2) {
}

func (to *GetOperationRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from GetOperationRequest_SdkV2) {
}

func (m GetOperationRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["name"] = attrs["name"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in GetOperationRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m GetOperationRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, GetOperationRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m GetOperationRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"name": m.Name,
		})
}

// Type implements basetypes.ObjectValuable.
func (m GetOperationRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"name": types.StringType,
		},
	}
}

type GetProjectRequest_SdkV2 struct {
	// The full resource path of the project to retrieve. Format:
	// projects/{project_id}
	Name types.String `tfsdk:"-"`
}

func (to *GetProjectRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from GetProjectRequest_SdkV2) {
}

func (to *GetProjectRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from GetProjectRequest_SdkV2) {
}

func (m GetProjectRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["name"] = attrs["name"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in GetProjectRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m GetProjectRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, GetProjectRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m GetProjectRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"name": m.Name,
		})
}

// Type implements basetypes.ObjectValuable.
func (m GetProjectRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"name": types.StringType,
		},
	}
}

type GetRoleRequest_SdkV2 struct {
	// The full resource path of the role to retrieve. Format:
	// projects/{project_id}/branches/{branch_id}/roles/{role_id}
	Name types.String `tfsdk:"-"`
}

func (to *GetRoleRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from GetRoleRequest_SdkV2) {
}

func (to *GetRoleRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from GetRoleRequest_SdkV2) {
}

func (m GetRoleRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["name"] = attrs["name"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in GetRoleRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m GetRoleRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, GetRoleRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m GetRoleRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"name": m.Name,
		})
}

// Type implements basetypes.ObjectValuable.
func (m GetRoleRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"name": types.StringType,
		},
	}
}

type GetSnapshotRequest_SdkV2 struct {
	// The resource name of the snapshot to retrieve. Format:
	// projects/{project_id}/snapshots/{snapshot_id}
	Name types.String `tfsdk:"-"`
}

func (to *GetSnapshotRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from GetSnapshotRequest_SdkV2) {
}

func (to *GetSnapshotRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from GetSnapshotRequest_SdkV2) {
}

func (m GetSnapshotRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["name"] = attrs["name"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in GetSnapshotRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m GetSnapshotRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, GetSnapshotRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m GetSnapshotRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"name": m.Name,
		})
}

// Type implements basetypes.ObjectValuable.
func (m GetSnapshotRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"name": types.StringType,
		},
	}
}

type GetSnapshotScheduleRequest_SdkV2 struct {
	// The resource name of the branch's snapshot schedule. Format:
	// projects/{project_id}/branches/{branch_id}/snapshot-schedule
	Name types.String `tfsdk:"-"`
}

func (to *GetSnapshotScheduleRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from GetSnapshotScheduleRequest_SdkV2) {
}

func (to *GetSnapshotScheduleRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from GetSnapshotScheduleRequest_SdkV2) {
}

func (m GetSnapshotScheduleRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["name"] = attrs["name"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in GetSnapshotScheduleRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m GetSnapshotScheduleRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, GetSnapshotScheduleRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m GetSnapshotScheduleRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"name": m.Name,
		})
}

// Type implements basetypes.ObjectValuable.
func (m GetSnapshotScheduleRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"name": types.StringType,
		},
	}
}

type GetSyncedTableRequest_SdkV2 struct {
	// The Full resource name of the synced table. Format:
	// "synced_tables/{catalog}.{schema}.{table}", where (catalog, schema,
	// table) are the entity names in the Unity Catalog.
	Name types.String `tfsdk:"-"`
}

func (to *GetSyncedTableRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from GetSyncedTableRequest_SdkV2) {
}

func (to *GetSyncedTableRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from GetSyncedTableRequest_SdkV2) {
}

func (m GetSyncedTableRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["name"] = attrs["name"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in GetSyncedTableRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m GetSyncedTableRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, GetSyncedTableRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m GetSyncedTableRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"name": m.Name,
		})
}

// Type implements basetypes.ObjectValuable.
func (m GetSyncedTableRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"name": types.StringType,
		},
	}
}

// Configuration for the initial default branch created during project creation.
type InitialBranchSpec_SdkV2 struct {
	// Whether the initial default branch should be protected from deletion.
	IsProtected types.Bool `tfsdk:"is_protected"`
}

func (to *InitialBranchSpec_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from InitialBranchSpec_SdkV2) {
}

func (to *InitialBranchSpec_SdkV2) SyncFieldsDuringRead(ctx context.Context, from InitialBranchSpec_SdkV2) {
}

func (m InitialBranchSpec_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["is_protected"] = attrs["is_protected"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in InitialBranchSpec.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m InitialBranchSpec_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, InitialBranchSpec_SdkV2
// only implements ToObjectValue() and Type().
func (m InitialBranchSpec_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"is_protected": m.IsProtected,
		})
}

// Type implements basetypes.ObjectValuable.
func (m InitialBranchSpec_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"is_protected": types.BoolType,
		},
	}
}

// Configuration for the initial Read/Write endpoint created during project
// creation.
type InitialEndpointSpec_SdkV2 struct {
	// The maximum number of Compute Units for the initial endpoint. Minimum
	// value is 0.5.
	AutoscalingLimitMaxCu types.Float64 `tfsdk:"autoscaling_limit_max_cu"`
	// The minimum number of Compute Units for the initial endpoint. Minimum
	// value is 0.5, and it must not exceed autoscaling_limit_max_cu.
	AutoscalingLimitMinCu types.Float64 `tfsdk:"autoscaling_limit_min_cu"`
	// Settings for HA configuration of the endpoint.
	Group types.List `tfsdk:"group"`
	// When set to true, explicitly disables automatic suspension (never
	// suspend). Should be set to true when provided. Mutually exclusive with
	// `suspend_timeout_duration`.
	NoSuspension types.Bool `tfsdk:"no_suspension"`
	// Duration of inactivity after which the initial endpoint is automatically
	// suspended. If specified, should be between 60s and 604800s (1 minute to 1
	// week). Mutually exclusive with `no_suspension`.
	SuspendTimeoutDuration timetypes.GoDuration `tfsdk:"suspend_timeout_duration"`
}

func (to *InitialEndpointSpec_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from InitialEndpointSpec_SdkV2) {
	if !from.Group.IsNull() && !from.Group.IsUnknown() {
		if toGroup, ok := to.GetGroup(ctx); ok {
			if fromGroup, ok := from.GetGroup(ctx); ok {
				// Recursively sync the fields of Group
				toGroup.SyncFieldsDuringCreateOrUpdate(ctx, fromGroup)
				to.SetGroup(ctx, toGroup)
			}
		}
	}
}

func (to *InitialEndpointSpec_SdkV2) SyncFieldsDuringRead(ctx context.Context, from InitialEndpointSpec_SdkV2) {
	if !from.Group.IsNull() && !from.Group.IsUnknown() {
		if toGroup, ok := to.GetGroup(ctx); ok {
			if fromGroup, ok := from.GetGroup(ctx); ok {
				toGroup.SyncFieldsDuringRead(ctx, fromGroup)
				to.SetGroup(ctx, toGroup)
			}
		}
	}
}

func (m InitialEndpointSpec_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["autoscaling_limit_max_cu"] = attrs["autoscaling_limit_max_cu"].SetOptional()
	attrs["autoscaling_limit_min_cu"] = attrs["autoscaling_limit_min_cu"].SetOptional()
	attrs["group"] = attrs["group"].SetOptional()
	attrs["group"] = attrs["group"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["no_suspension"] = attrs["no_suspension"].SetOptional()
	attrs["suspend_timeout_duration"] = attrs["suspend_timeout_duration"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in InitialEndpointSpec.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m InitialEndpointSpec_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"group": reflect.TypeFor[EndpointGroupSpec_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, InitialEndpointSpec_SdkV2
// only implements ToObjectValue() and Type().
func (m InitialEndpointSpec_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"autoscaling_limit_max_cu": m.AutoscalingLimitMaxCu,
			"autoscaling_limit_min_cu": m.AutoscalingLimitMinCu,
			"group":                    m.Group,
			"no_suspension":            m.NoSuspension,
			"suspend_timeout_duration": m.SuspendTimeoutDuration,
		})
}

// Type implements basetypes.ObjectValuable.
func (m InitialEndpointSpec_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"autoscaling_limit_max_cu": types.Float64Type,
			"autoscaling_limit_min_cu": types.Float64Type,
			"group": basetypes.ListType{
				ElemType: EndpointGroupSpec_SdkV2{}.Type(ctx),
			},
			"no_suspension":            types.BoolType,
			"suspend_timeout_duration": timetypes.GoDuration{}.Type(ctx),
		},
	}
}

// GetGroup returns the value of the Group field in InitialEndpointSpec_SdkV2 as
// a EndpointGroupSpec_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *InitialEndpointSpec_SdkV2) GetGroup(ctx context.Context) (EndpointGroupSpec_SdkV2, bool) {
	var e EndpointGroupSpec_SdkV2
	if m.Group.IsNull() || m.Group.IsUnknown() {
		return e, false
	}
	var v []EndpointGroupSpec_SdkV2
	d := m.Group.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetGroup sets the value of the Group field in InitialEndpointSpec_SdkV2.
func (m *InitialEndpointSpec_SdkV2) SetGroup(ctx context.Context, v EndpointGroupSpec_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["group"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Group = types.ListValueMust(t, vs)
}

type ListAssessmentsRequest_SdkV2 struct {
	// The maximum number of assessments to return. The server default is 100;
	// values above 1000 are capped to 1000.
	PageSize types.Int64 `tfsdk:"-"`
	// A page token from a previous call.
	PageToken types.String `tfsdk:"-"`
	// Required. The parent migration resource name, in the format
	// `migrations/{migration}`.
	Parent types.String `tfsdk:"-"`
}

func (to *ListAssessmentsRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListAssessmentsRequest_SdkV2) {
}

func (to *ListAssessmentsRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ListAssessmentsRequest_SdkV2) {
}

func (m ListAssessmentsRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["parent"] = attrs["parent"].SetRequired()
	attrs["page_size"] = attrs["page_size"].SetOptional()
	attrs["page_token"] = attrs["page_token"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListAssessmentsRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListAssessmentsRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListAssessmentsRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m ListAssessmentsRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"page_size":  m.PageSize,
			"page_token": m.PageToken,
			"parent":     m.Parent,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListAssessmentsRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"page_size":  types.Int64Type,
			"page_token": types.StringType,
			"parent":     types.StringType,
		},
	}
}

// Response to list assessments.
type ListAssessmentsResponse_SdkV2 struct {
	// Assessment runs ordered from newest to oldest.
	Assessments types.List `tfsdk:"assessments"`
	// A token for retrieving the next page. Empty when there are no more
	// results.
	NextPageToken types.String `tfsdk:"next_page_token"`
}

func (to *ListAssessmentsResponse_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListAssessmentsResponse_SdkV2) {
	if !from.Assessments.IsNull() && !from.Assessments.IsUnknown() && to.Assessments.IsNull() && len(from.Assessments.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Assessments, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Assessments = from.Assessments
	}
	if !from.Assessments.IsNull() && !from.Assessments.IsUnknown() {
		if toAssessments, ok := to.GetAssessments(ctx); ok {
			if fromAssessments, ok := from.GetAssessments(ctx); ok {
				// Recursively sync the fields of each Assessments element by position.
				for i := range toAssessments {
					if i < len(fromAssessments) {
						toAssessments[i].SyncFieldsDuringCreateOrUpdate(ctx, fromAssessments[i])
					}
				}
				to.SetAssessments(ctx, toAssessments)
			}
		}
	}
}

func (to *ListAssessmentsResponse_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ListAssessmentsResponse_SdkV2) {
	if !from.Assessments.IsNull() && !from.Assessments.IsUnknown() && to.Assessments.IsNull() && len(from.Assessments.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Assessments, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Assessments = from.Assessments
	}
	if !from.Assessments.IsNull() && !from.Assessments.IsUnknown() {
		if toAssessments, ok := to.GetAssessments(ctx); ok {
			if fromAssessments, ok := from.GetAssessments(ctx); ok {
				for i := range toAssessments {
					if i < len(fromAssessments) {
						toAssessments[i].SyncFieldsDuringRead(ctx, fromAssessments[i])
					}
				}
				to.SetAssessments(ctx, toAssessments)
			}
		}
	}
}

func (m ListAssessmentsResponse_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["assessments"] = attrs["assessments"].SetOptional()
	attrs["next_page_token"] = attrs["next_page_token"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListAssessmentsResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListAssessmentsResponse_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"assessments": reflect.TypeFor[Assessment_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListAssessmentsResponse_SdkV2
// only implements ToObjectValue() and Type().
func (m ListAssessmentsResponse_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"assessments":     m.Assessments,
			"next_page_token": m.NextPageToken,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListAssessmentsResponse_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"assessments": basetypes.ListType{
				ElemType: Assessment_SdkV2{}.Type(ctx),
			},
			"next_page_token": types.StringType,
		},
	}
}

// GetAssessments returns the value of the Assessments field in ListAssessmentsResponse_SdkV2 as
// a slice of Assessment_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *ListAssessmentsResponse_SdkV2) GetAssessments(ctx context.Context) ([]Assessment_SdkV2, bool) {
	if m.Assessments.IsNull() || m.Assessments.IsUnknown() {
		return nil, false
	}
	var v []Assessment_SdkV2
	d := m.Assessments.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetAssessments sets the value of the Assessments field in ListAssessmentsResponse_SdkV2.
func (m *ListAssessmentsResponse_SdkV2) SetAssessments(ctx context.Context, v []Assessment_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["assessments"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Assessments = types.ListValueMust(t, vs)
}

type ListBranchesRequest_SdkV2 struct {
	// Upper bound for items returned. Cannot be negative.
	PageSize types.Int64 `tfsdk:"-"`
	// Page token from a previous response. If not provided, returns the first
	// page.
	PageToken types.String `tfsdk:"-"`
	// The Project that owns this collection of branches. Format:
	// projects/{project_id}
	Parent types.String `tfsdk:"-"`
	// Whether to include soft-deleted branches in the response. When true,
	// deleted branches are included alongside active branches. Purged branches
	// are never returned.
	ShowDeleted types.Bool `tfsdk:"-"`
}

func (to *ListBranchesRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListBranchesRequest_SdkV2) {
}

func (to *ListBranchesRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ListBranchesRequest_SdkV2) {
}

func (m ListBranchesRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["parent"] = attrs["parent"].SetRequired()
	attrs["page_token"] = attrs["page_token"].SetOptional()
	attrs["page_size"] = attrs["page_size"].SetOptional()
	attrs["show_deleted"] = attrs["show_deleted"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListBranchesRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListBranchesRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListBranchesRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m ListBranchesRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"page_size":    m.PageSize,
			"page_token":   m.PageToken,
			"parent":       m.Parent,
			"show_deleted": m.ShowDeleted,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListBranchesRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"page_size":    types.Int64Type,
			"page_token":   types.StringType,
			"parent":       types.StringType,
			"show_deleted": types.BoolType,
		},
	}
}

type ListBranchesResponse_SdkV2 struct {
	// List of branches in the project.
	Branches types.List `tfsdk:"branches"`
	// Token to request the next page of branches.
	NextPageToken types.String `tfsdk:"next_page_token"`
}

func (to *ListBranchesResponse_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListBranchesResponse_SdkV2) {
	if !from.Branches.IsNull() && !from.Branches.IsUnknown() && to.Branches.IsNull() && len(from.Branches.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Branches, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Branches = from.Branches
	}
	if !from.Branches.IsNull() && !from.Branches.IsUnknown() {
		if toBranches, ok := to.GetBranches(ctx); ok {
			if fromBranches, ok := from.GetBranches(ctx); ok {
				// Recursively sync the fields of each Branches element by position.
				for i := range toBranches {
					if i < len(fromBranches) {
						toBranches[i].SyncFieldsDuringCreateOrUpdate(ctx, fromBranches[i])
					}
				}
				to.SetBranches(ctx, toBranches)
			}
		}
	}
}

func (to *ListBranchesResponse_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ListBranchesResponse_SdkV2) {
	if !from.Branches.IsNull() && !from.Branches.IsUnknown() && to.Branches.IsNull() && len(from.Branches.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Branches, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Branches = from.Branches
	}
	if !from.Branches.IsNull() && !from.Branches.IsUnknown() {
		if toBranches, ok := to.GetBranches(ctx); ok {
			if fromBranches, ok := from.GetBranches(ctx); ok {
				for i := range toBranches {
					if i < len(fromBranches) {
						toBranches[i].SyncFieldsDuringRead(ctx, fromBranches[i])
					}
				}
				to.SetBranches(ctx, toBranches)
			}
		}
	}
}

func (m ListBranchesResponse_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["branches"] = attrs["branches"].SetOptional()
	attrs["next_page_token"] = attrs["next_page_token"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListBranchesResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListBranchesResponse_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"branches": reflect.TypeFor[Branch_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListBranchesResponse_SdkV2
// only implements ToObjectValue() and Type().
func (m ListBranchesResponse_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"branches":        m.Branches,
			"next_page_token": m.NextPageToken,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListBranchesResponse_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"branches": basetypes.ListType{
				ElemType: Branch_SdkV2{}.Type(ctx),
			},
			"next_page_token": types.StringType,
		},
	}
}

// GetBranches returns the value of the Branches field in ListBranchesResponse_SdkV2 as
// a slice of Branch_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *ListBranchesResponse_SdkV2) GetBranches(ctx context.Context) ([]Branch_SdkV2, bool) {
	if m.Branches.IsNull() || m.Branches.IsUnknown() {
		return nil, false
	}
	var v []Branch_SdkV2
	d := m.Branches.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetBranches sets the value of the Branches field in ListBranchesResponse_SdkV2.
func (m *ListBranchesResponse_SdkV2) SetBranches(ctx context.Context, v []Branch_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["branches"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Branches = types.ListValueMust(t, vs)
}

type ListCdfConfigsRequest_SdkV2 struct {
	// Maximum number of CdfConfigs to return. Defaults to 50 when unset or
	// zero, and larger values are capped at 50. Negative values are rejected.
	PageSize types.Int64 `tfsdk:"-"`
	// Pagination token returned by a previous ListCdfConfigs call. Empty on the
	// first page.
	PageToken types.String `tfsdk:"-"`
	// The parent database to list CdfConfigs for. Format:
	// projects/{project}/branches/{branch}/databases/{database}
	Parent types.String `tfsdk:"-"`
}

func (to *ListCdfConfigsRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListCdfConfigsRequest_SdkV2) {
}

func (to *ListCdfConfigsRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ListCdfConfigsRequest_SdkV2) {
}

func (m ListCdfConfigsRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["parent"] = attrs["parent"].SetRequired()
	attrs["page_size"] = attrs["page_size"].SetOptional()
	attrs["page_token"] = attrs["page_token"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListCdfConfigsRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListCdfConfigsRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListCdfConfigsRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m ListCdfConfigsRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"page_size":  m.PageSize,
			"page_token": m.PageToken,
			"parent":     m.Parent,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListCdfConfigsRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"page_size":  types.Int64Type,
			"page_token": types.StringType,
			"parent":     types.StringType,
		},
	}
}

// Response to a ListCdfConfigs request, containing a page of CdfConfigs and a
// token for fetching the next page.
type ListCdfConfigsResponse_SdkV2 struct {
	// The CdfConfigs under the parent database.
	CdfConfigs types.List `tfsdk:"cdf_configs"`
	// Token to retrieve the next page of results; empty when there are no more.
	NextPageToken types.String `tfsdk:"next_page_token"`
}

func (to *ListCdfConfigsResponse_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListCdfConfigsResponse_SdkV2) {
	if !from.CdfConfigs.IsNull() && !from.CdfConfigs.IsUnknown() && to.CdfConfigs.IsNull() && len(from.CdfConfigs.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for CdfConfigs, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.CdfConfigs = from.CdfConfigs
	}
	if !from.CdfConfigs.IsNull() && !from.CdfConfigs.IsUnknown() {
		if toCdfConfigs, ok := to.GetCdfConfigs(ctx); ok {
			if fromCdfConfigs, ok := from.GetCdfConfigs(ctx); ok {
				// Recursively sync the fields of each CdfConfigs element by position.
				for i := range toCdfConfigs {
					if i < len(fromCdfConfigs) {
						toCdfConfigs[i].SyncFieldsDuringCreateOrUpdate(ctx, fromCdfConfigs[i])
					}
				}
				to.SetCdfConfigs(ctx, toCdfConfigs)
			}
		}
	}
}

func (to *ListCdfConfigsResponse_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ListCdfConfigsResponse_SdkV2) {
	if !from.CdfConfigs.IsNull() && !from.CdfConfigs.IsUnknown() && to.CdfConfigs.IsNull() && len(from.CdfConfigs.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for CdfConfigs, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.CdfConfigs = from.CdfConfigs
	}
	if !from.CdfConfigs.IsNull() && !from.CdfConfigs.IsUnknown() {
		if toCdfConfigs, ok := to.GetCdfConfigs(ctx); ok {
			if fromCdfConfigs, ok := from.GetCdfConfigs(ctx); ok {
				for i := range toCdfConfigs {
					if i < len(fromCdfConfigs) {
						toCdfConfigs[i].SyncFieldsDuringRead(ctx, fromCdfConfigs[i])
					}
				}
				to.SetCdfConfigs(ctx, toCdfConfigs)
			}
		}
	}
}

func (m ListCdfConfigsResponse_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["cdf_configs"] = attrs["cdf_configs"].SetOptional()
	attrs["next_page_token"] = attrs["next_page_token"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListCdfConfigsResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListCdfConfigsResponse_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"cdf_configs": reflect.TypeFor[CdfConfig_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListCdfConfigsResponse_SdkV2
// only implements ToObjectValue() and Type().
func (m ListCdfConfigsResponse_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"cdf_configs":     m.CdfConfigs,
			"next_page_token": m.NextPageToken,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListCdfConfigsResponse_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"cdf_configs": basetypes.ListType{
				ElemType: CdfConfig_SdkV2{}.Type(ctx),
			},
			"next_page_token": types.StringType,
		},
	}
}

// GetCdfConfigs returns the value of the CdfConfigs field in ListCdfConfigsResponse_SdkV2 as
// a slice of CdfConfig_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *ListCdfConfigsResponse_SdkV2) GetCdfConfigs(ctx context.Context) ([]CdfConfig_SdkV2, bool) {
	if m.CdfConfigs.IsNull() || m.CdfConfigs.IsUnknown() {
		return nil, false
	}
	var v []CdfConfig_SdkV2
	d := m.CdfConfigs.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetCdfConfigs sets the value of the CdfConfigs field in ListCdfConfigsResponse_SdkV2.
func (m *ListCdfConfigsResponse_SdkV2) SetCdfConfigs(ctx context.Context, v []CdfConfig_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["cdf_configs"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.CdfConfigs = types.ListValueMust(t, vs)
}

type ListCdfStatusesRequest_SdkV2 struct {
	// Maximum number of CdfStatuses to return. Defaults to 100 when unset or
	// zero, and larger values are capped at the server's maximum page size.
	// Negative values are rejected.
	PageSize types.Int64 `tfsdk:"-"`
	// Pagination token returned by a previous ListCdfStatuses call. Empty on
	// the first page.
	PageToken types.String `tfsdk:"-"`
	// The parent CdfConfig to list CdfStatuses for. Format:
	// projects/{project}/branches/{branch}/databases/{database}/cdf-configs/{cdf_config}
	Parent types.String `tfsdk:"-"`
}

func (to *ListCdfStatusesRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListCdfStatusesRequest_SdkV2) {
}

func (to *ListCdfStatusesRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ListCdfStatusesRequest_SdkV2) {
}

func (m ListCdfStatusesRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["parent"] = attrs["parent"].SetRequired()
	attrs["page_size"] = attrs["page_size"].SetOptional()
	attrs["page_token"] = attrs["page_token"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListCdfStatusesRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListCdfStatusesRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListCdfStatusesRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m ListCdfStatusesRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"page_size":  m.PageSize,
			"page_token": m.PageToken,
			"parent":     m.Parent,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListCdfStatusesRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"page_size":  types.Int64Type,
			"page_token": types.StringType,
			"parent":     types.StringType,
		},
	}
}

// Response to a ListCdfStatuses request, containing a page of replicated table
// statuses and a token for fetching the next page.
type ListCdfStatusesResponse_SdkV2 struct {
	// The replicated tables under the parent CdfConfig.
	CdfStatuses types.List `tfsdk:"cdf_statuses"`
	// Token to retrieve the next page of results; empty when there are no more.
	NextPageToken types.String `tfsdk:"next_page_token"`
}

func (to *ListCdfStatusesResponse_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListCdfStatusesResponse_SdkV2) {
	if !from.CdfStatuses.IsNull() && !from.CdfStatuses.IsUnknown() && to.CdfStatuses.IsNull() && len(from.CdfStatuses.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for CdfStatuses, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.CdfStatuses = from.CdfStatuses
	}
	if !from.CdfStatuses.IsNull() && !from.CdfStatuses.IsUnknown() {
		if toCdfStatuses, ok := to.GetCdfStatuses(ctx); ok {
			if fromCdfStatuses, ok := from.GetCdfStatuses(ctx); ok {
				// Recursively sync the fields of each CdfStatuses element by position.
				for i := range toCdfStatuses {
					if i < len(fromCdfStatuses) {
						toCdfStatuses[i].SyncFieldsDuringCreateOrUpdate(ctx, fromCdfStatuses[i])
					}
				}
				to.SetCdfStatuses(ctx, toCdfStatuses)
			}
		}
	}
}

func (to *ListCdfStatusesResponse_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ListCdfStatusesResponse_SdkV2) {
	if !from.CdfStatuses.IsNull() && !from.CdfStatuses.IsUnknown() && to.CdfStatuses.IsNull() && len(from.CdfStatuses.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for CdfStatuses, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.CdfStatuses = from.CdfStatuses
	}
	if !from.CdfStatuses.IsNull() && !from.CdfStatuses.IsUnknown() {
		if toCdfStatuses, ok := to.GetCdfStatuses(ctx); ok {
			if fromCdfStatuses, ok := from.GetCdfStatuses(ctx); ok {
				for i := range toCdfStatuses {
					if i < len(fromCdfStatuses) {
						toCdfStatuses[i].SyncFieldsDuringRead(ctx, fromCdfStatuses[i])
					}
				}
				to.SetCdfStatuses(ctx, toCdfStatuses)
			}
		}
	}
}

func (m ListCdfStatusesResponse_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["cdf_statuses"] = attrs["cdf_statuses"].SetOptional()
	attrs["next_page_token"] = attrs["next_page_token"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListCdfStatusesResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListCdfStatusesResponse_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"cdf_statuses": reflect.TypeFor[CdfStatus_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListCdfStatusesResponse_SdkV2
// only implements ToObjectValue() and Type().
func (m ListCdfStatusesResponse_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"cdf_statuses":    m.CdfStatuses,
			"next_page_token": m.NextPageToken,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListCdfStatusesResponse_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"cdf_statuses": basetypes.ListType{
				ElemType: CdfStatus_SdkV2{}.Type(ctx),
			},
			"next_page_token": types.StringType,
		},
	}
}

// GetCdfStatuses returns the value of the CdfStatuses field in ListCdfStatusesResponse_SdkV2 as
// a slice of CdfStatus_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *ListCdfStatusesResponse_SdkV2) GetCdfStatuses(ctx context.Context) ([]CdfStatus_SdkV2, bool) {
	if m.CdfStatuses.IsNull() || m.CdfStatuses.IsUnknown() {
		return nil, false
	}
	var v []CdfStatus_SdkV2
	d := m.CdfStatuses.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetCdfStatuses sets the value of the CdfStatuses field in ListCdfStatusesResponse_SdkV2.
func (m *ListCdfStatusesResponse_SdkV2) SetCdfStatuses(ctx context.Context, v []CdfStatus_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["cdf_statuses"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.CdfStatuses = types.ListValueMust(t, vs)
}

type ListDatabasesRequest_SdkV2 struct {
	// Upper bound for items returned.
	PageSize types.Int64 `tfsdk:"-"`
	// Pagination token to go to the next page of Databases. Requests first page
	// if absent.
	PageToken types.String `tfsdk:"-"`
	// The Branch that owns this collection of databases. Format:
	// projects/{project_id}/branches/{branch_id}
	Parent types.String `tfsdk:"-"`
}

func (to *ListDatabasesRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListDatabasesRequest_SdkV2) {
}

func (to *ListDatabasesRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ListDatabasesRequest_SdkV2) {
}

func (m ListDatabasesRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["parent"] = attrs["parent"].SetRequired()
	attrs["page_token"] = attrs["page_token"].SetOptional()
	attrs["page_size"] = attrs["page_size"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListDatabasesRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListDatabasesRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListDatabasesRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m ListDatabasesRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"page_size":  m.PageSize,
			"page_token": m.PageToken,
			"parent":     m.Parent,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListDatabasesRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"page_size":  types.Int64Type,
			"page_token": types.StringType,
			"parent":     types.StringType,
		},
	}
}

type ListDatabasesResponse_SdkV2 struct {
	// List of databases.
	Databases types.List `tfsdk:"databases"`
	// Pagination token to request the next page of databases.
	NextPageToken types.String `tfsdk:"next_page_token"`
}

func (to *ListDatabasesResponse_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListDatabasesResponse_SdkV2) {
	if !from.Databases.IsNull() && !from.Databases.IsUnknown() && to.Databases.IsNull() && len(from.Databases.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Databases, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Databases = from.Databases
	}
	if !from.Databases.IsNull() && !from.Databases.IsUnknown() {
		if toDatabases, ok := to.GetDatabases(ctx); ok {
			if fromDatabases, ok := from.GetDatabases(ctx); ok {
				// Recursively sync the fields of each Databases element by position.
				for i := range toDatabases {
					if i < len(fromDatabases) {
						toDatabases[i].SyncFieldsDuringCreateOrUpdate(ctx, fromDatabases[i])
					}
				}
				to.SetDatabases(ctx, toDatabases)
			}
		}
	}
}

func (to *ListDatabasesResponse_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ListDatabasesResponse_SdkV2) {
	if !from.Databases.IsNull() && !from.Databases.IsUnknown() && to.Databases.IsNull() && len(from.Databases.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Databases, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Databases = from.Databases
	}
	if !from.Databases.IsNull() && !from.Databases.IsUnknown() {
		if toDatabases, ok := to.GetDatabases(ctx); ok {
			if fromDatabases, ok := from.GetDatabases(ctx); ok {
				for i := range toDatabases {
					if i < len(fromDatabases) {
						toDatabases[i].SyncFieldsDuringRead(ctx, fromDatabases[i])
					}
				}
				to.SetDatabases(ctx, toDatabases)
			}
		}
	}
}

func (m ListDatabasesResponse_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["databases"] = attrs["databases"].SetOptional()
	attrs["next_page_token"] = attrs["next_page_token"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListDatabasesResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListDatabasesResponse_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"databases": reflect.TypeFor[Database_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListDatabasesResponse_SdkV2
// only implements ToObjectValue() and Type().
func (m ListDatabasesResponse_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"databases":       m.Databases,
			"next_page_token": m.NextPageToken,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListDatabasesResponse_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"databases": basetypes.ListType{
				ElemType: Database_SdkV2{}.Type(ctx),
			},
			"next_page_token": types.StringType,
		},
	}
}

// GetDatabases returns the value of the Databases field in ListDatabasesResponse_SdkV2 as
// a slice of Database_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *ListDatabasesResponse_SdkV2) GetDatabases(ctx context.Context) ([]Database_SdkV2, bool) {
	if m.Databases.IsNull() || m.Databases.IsUnknown() {
		return nil, false
	}
	var v []Database_SdkV2
	d := m.Databases.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetDatabases sets the value of the Databases field in ListDatabasesResponse_SdkV2.
func (m *ListDatabasesResponse_SdkV2) SetDatabases(ctx context.Context, v []Database_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["databases"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Databases = types.ListValueMust(t, vs)
}

type ListEndpointsRequest_SdkV2 struct {
	// Upper bound for the number of endpoints returned. If set, the value must
	// be at least 10.
	PageSize types.Int64 `tfsdk:"-"`
	// Page token from a previous response. If not provided, returns the first
	// page.
	PageToken types.String `tfsdk:"-"`
	// The Branch that owns this collection of endpoints. Format:
	// projects/{project_id}/branches/{branch_id}
	Parent types.String `tfsdk:"-"`
}

func (to *ListEndpointsRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListEndpointsRequest_SdkV2) {
}

func (to *ListEndpointsRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ListEndpointsRequest_SdkV2) {
}

func (m ListEndpointsRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["parent"] = attrs["parent"].SetRequired()
	attrs["page_token"] = attrs["page_token"].SetOptional()
	attrs["page_size"] = attrs["page_size"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListEndpointsRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListEndpointsRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListEndpointsRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m ListEndpointsRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"page_size":  m.PageSize,
			"page_token": m.PageToken,
			"parent":     m.Parent,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListEndpointsRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"page_size":  types.Int64Type,
			"page_token": types.StringType,
			"parent":     types.StringType,
		},
	}
}

type ListEndpointsResponse_SdkV2 struct {
	// List of compute endpoints in the branch.
	Endpoints types.List `tfsdk:"endpoints"`
	// Token to request the next page of compute endpoints.
	NextPageToken types.String `tfsdk:"next_page_token"`
}

func (to *ListEndpointsResponse_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListEndpointsResponse_SdkV2) {
	if !from.Endpoints.IsNull() && !from.Endpoints.IsUnknown() && to.Endpoints.IsNull() && len(from.Endpoints.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Endpoints, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Endpoints = from.Endpoints
	}
	if !from.Endpoints.IsNull() && !from.Endpoints.IsUnknown() {
		if toEndpoints, ok := to.GetEndpoints(ctx); ok {
			if fromEndpoints, ok := from.GetEndpoints(ctx); ok {
				// Recursively sync the fields of each Endpoints element by position.
				for i := range toEndpoints {
					if i < len(fromEndpoints) {
						toEndpoints[i].SyncFieldsDuringCreateOrUpdate(ctx, fromEndpoints[i])
					}
				}
				to.SetEndpoints(ctx, toEndpoints)
			}
		}
	}
}

func (to *ListEndpointsResponse_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ListEndpointsResponse_SdkV2) {
	if !from.Endpoints.IsNull() && !from.Endpoints.IsUnknown() && to.Endpoints.IsNull() && len(from.Endpoints.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Endpoints, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Endpoints = from.Endpoints
	}
	if !from.Endpoints.IsNull() && !from.Endpoints.IsUnknown() {
		if toEndpoints, ok := to.GetEndpoints(ctx); ok {
			if fromEndpoints, ok := from.GetEndpoints(ctx); ok {
				for i := range toEndpoints {
					if i < len(fromEndpoints) {
						toEndpoints[i].SyncFieldsDuringRead(ctx, fromEndpoints[i])
					}
				}
				to.SetEndpoints(ctx, toEndpoints)
			}
		}
	}
}

func (m ListEndpointsResponse_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["endpoints"] = attrs["endpoints"].SetComputed()
	attrs["next_page_token"] = attrs["next_page_token"].SetComputed()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListEndpointsResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListEndpointsResponse_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"endpoints": reflect.TypeFor[Endpoint_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListEndpointsResponse_SdkV2
// only implements ToObjectValue() and Type().
func (m ListEndpointsResponse_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"endpoints":       m.Endpoints,
			"next_page_token": m.NextPageToken,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListEndpointsResponse_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"endpoints": basetypes.ListType{
				ElemType: Endpoint_SdkV2{}.Type(ctx),
			},
			"next_page_token": types.StringType,
		},
	}
}

// GetEndpoints returns the value of the Endpoints field in ListEndpointsResponse_SdkV2 as
// a slice of Endpoint_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *ListEndpointsResponse_SdkV2) GetEndpoints(ctx context.Context) ([]Endpoint_SdkV2, bool) {
	if m.Endpoints.IsNull() || m.Endpoints.IsUnknown() {
		return nil, false
	}
	var v []Endpoint_SdkV2
	d := m.Endpoints.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetEndpoints sets the value of the Endpoints field in ListEndpointsResponse_SdkV2.
func (m *ListEndpointsResponse_SdkV2) SetEndpoints(ctx context.Context, v []Endpoint_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["endpoints"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Endpoints = types.ListValueMust(t, vs)
}

type ListMigrationsRequest_SdkV2 struct {
	// The maximum number of migrations to return. The server default is 100;
	// values above 1000 are capped to 1000.
	PageSize types.Int64 `tfsdk:"-"`
	// A page token from a previous call.
	PageToken types.String `tfsdk:"-"`
	// Whether to include soft-deleted migrations in the response. Hard-deleted
	// and already-purged migrations are never returned.
	ShowDeleted types.Bool `tfsdk:"-"`
}

func (to *ListMigrationsRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListMigrationsRequest_SdkV2) {
}

func (to *ListMigrationsRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ListMigrationsRequest_SdkV2) {
}

func (m ListMigrationsRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["page_size"] = attrs["page_size"].SetOptional()
	attrs["page_token"] = attrs["page_token"].SetOptional()
	attrs["show_deleted"] = attrs["show_deleted"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListMigrationsRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListMigrationsRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListMigrationsRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m ListMigrationsRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"page_size":    m.PageSize,
			"page_token":   m.PageToken,
			"show_deleted": m.ShowDeleted,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListMigrationsRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"page_size":    types.Int64Type,
			"page_token":   types.StringType,
			"show_deleted": types.BoolType,
		},
	}
}

// Response to list migrations.
type ListMigrationsResponse_SdkV2 struct {
	// Migrations visible to the caller.
	Migrations types.List `tfsdk:"migrations"`
	// A token for retrieving the next page. Empty when there are no more
	// results.
	NextPageToken types.String `tfsdk:"next_page_token"`
}

func (to *ListMigrationsResponse_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListMigrationsResponse_SdkV2) {
	if !from.Migrations.IsNull() && !from.Migrations.IsUnknown() && to.Migrations.IsNull() && len(from.Migrations.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Migrations, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Migrations = from.Migrations
	}
	if !from.Migrations.IsNull() && !from.Migrations.IsUnknown() {
		if toMigrations, ok := to.GetMigrations(ctx); ok {
			if fromMigrations, ok := from.GetMigrations(ctx); ok {
				// Recursively sync the fields of each Migrations element by position.
				for i := range toMigrations {
					if i < len(fromMigrations) {
						toMigrations[i].SyncFieldsDuringCreateOrUpdate(ctx, fromMigrations[i])
					}
				}
				to.SetMigrations(ctx, toMigrations)
			}
		}
	}
}

func (to *ListMigrationsResponse_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ListMigrationsResponse_SdkV2) {
	if !from.Migrations.IsNull() && !from.Migrations.IsUnknown() && to.Migrations.IsNull() && len(from.Migrations.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Migrations, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Migrations = from.Migrations
	}
	if !from.Migrations.IsNull() && !from.Migrations.IsUnknown() {
		if toMigrations, ok := to.GetMigrations(ctx); ok {
			if fromMigrations, ok := from.GetMigrations(ctx); ok {
				for i := range toMigrations {
					if i < len(fromMigrations) {
						toMigrations[i].SyncFieldsDuringRead(ctx, fromMigrations[i])
					}
				}
				to.SetMigrations(ctx, toMigrations)
			}
		}
	}
}

func (m ListMigrationsResponse_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["migrations"] = attrs["migrations"].SetOptional()
	attrs["next_page_token"] = attrs["next_page_token"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListMigrationsResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListMigrationsResponse_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"migrations": reflect.TypeFor[Migration_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListMigrationsResponse_SdkV2
// only implements ToObjectValue() and Type().
func (m ListMigrationsResponse_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"migrations":      m.Migrations,
			"next_page_token": m.NextPageToken,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListMigrationsResponse_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"migrations": basetypes.ListType{
				ElemType: Migration_SdkV2{}.Type(ctx),
			},
			"next_page_token": types.StringType,
		},
	}
}

// GetMigrations returns the value of the Migrations field in ListMigrationsResponse_SdkV2 as
// a slice of Migration_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *ListMigrationsResponse_SdkV2) GetMigrations(ctx context.Context) ([]Migration_SdkV2, bool) {
	if m.Migrations.IsNull() || m.Migrations.IsUnknown() {
		return nil, false
	}
	var v []Migration_SdkV2
	d := m.Migrations.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetMigrations sets the value of the Migrations field in ListMigrationsResponse_SdkV2.
func (m *ListMigrationsResponse_SdkV2) SetMigrations(ctx context.Context, v []Migration_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["migrations"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Migrations = types.ListValueMust(t, vs)
}

type ListProjectsRequest_SdkV2 struct {
	// The requested number of projects in one page. Cannot be negative. If not
	// set or 0, the default is 10. A value above 100 is lowered to 100 without
	// an error. A page can contain fewer projects, or none, while
	// `next_page_token` is set; keep reading pages until `next_page_token` is
	// empty. A page can contain more projects than this number when several
	// projects were created at the same time.
	PageSize types.Int64 `tfsdk:"-"`
	// Page token from a previous response. If not provided, returns the first
	// page.
	PageToken types.String `tfsdk:"-"`
	// Whether to include soft-deleted projects in the response. When true,
	// soft-deleted projects are included alongside active projects.
	// Hard-deleted and already-purged projects are never returned.
	ShowDeleted types.Bool `tfsdk:"-"`
}

func (to *ListProjectsRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListProjectsRequest_SdkV2) {
}

func (to *ListProjectsRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ListProjectsRequest_SdkV2) {
}

func (m ListProjectsRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["page_token"] = attrs["page_token"].SetOptional()
	attrs["page_size"] = attrs["page_size"].SetOptional()
	attrs["show_deleted"] = attrs["show_deleted"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListProjectsRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListProjectsRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListProjectsRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m ListProjectsRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"page_size":    m.PageSize,
			"page_token":   m.PageToken,
			"show_deleted": m.ShowDeleted,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListProjectsRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"page_size":    types.Int64Type,
			"page_token":   types.StringType,
			"show_deleted": types.BoolType,
		},
	}
}

type ListProjectsResponse_SdkV2 struct {
	// Token to request the next page of projects.
	NextPageToken types.String `tfsdk:"next_page_token"`
	// List of all projects in the workspace that the user has permission to
	// access.
	Projects types.List `tfsdk:"projects"`
}

func (to *ListProjectsResponse_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListProjectsResponse_SdkV2) {
	if !from.Projects.IsNull() && !from.Projects.IsUnknown() && to.Projects.IsNull() && len(from.Projects.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Projects, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Projects = from.Projects
	}
	if !from.Projects.IsNull() && !from.Projects.IsUnknown() {
		if toProjects, ok := to.GetProjects(ctx); ok {
			if fromProjects, ok := from.GetProjects(ctx); ok {
				// Recursively sync the fields of each Projects element by position.
				for i := range toProjects {
					if i < len(fromProjects) {
						toProjects[i].SyncFieldsDuringCreateOrUpdate(ctx, fromProjects[i])
					}
				}
				to.SetProjects(ctx, toProjects)
			}
		}
	}
}

func (to *ListProjectsResponse_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ListProjectsResponse_SdkV2) {
	if !from.Projects.IsNull() && !from.Projects.IsUnknown() && to.Projects.IsNull() && len(from.Projects.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Projects, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Projects = from.Projects
	}
	if !from.Projects.IsNull() && !from.Projects.IsUnknown() {
		if toProjects, ok := to.GetProjects(ctx); ok {
			if fromProjects, ok := from.GetProjects(ctx); ok {
				for i := range toProjects {
					if i < len(fromProjects) {
						toProjects[i].SyncFieldsDuringRead(ctx, fromProjects[i])
					}
				}
				to.SetProjects(ctx, toProjects)
			}
		}
	}
}

func (m ListProjectsResponse_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["next_page_token"] = attrs["next_page_token"].SetOptional()
	attrs["projects"] = attrs["projects"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListProjectsResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListProjectsResponse_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"projects": reflect.TypeFor[Project_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListProjectsResponse_SdkV2
// only implements ToObjectValue() and Type().
func (m ListProjectsResponse_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"next_page_token": m.NextPageToken,
			"projects":        m.Projects,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListProjectsResponse_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"next_page_token": types.StringType,
			"projects": basetypes.ListType{
				ElemType: Project_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetProjects returns the value of the Projects field in ListProjectsResponse_SdkV2 as
// a slice of Project_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *ListProjectsResponse_SdkV2) GetProjects(ctx context.Context) ([]Project_SdkV2, bool) {
	if m.Projects.IsNull() || m.Projects.IsUnknown() {
		return nil, false
	}
	var v []Project_SdkV2
	d := m.Projects.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetProjects sets the value of the Projects field in ListProjectsResponse_SdkV2.
func (m *ListProjectsResponse_SdkV2) SetProjects(ctx context.Context, v []Project_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["projects"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Projects = types.ListValueMust(t, vs)
}

type ListRolesRequest_SdkV2 struct {
	// Upper bound for items returned. Cannot be negative.
	PageSize types.Int64 `tfsdk:"-"`
	// Page token from a previous response. If not provided, returns the first
	// page.
	PageToken types.String `tfsdk:"-"`
	// The Branch that owns this collection of roles. Format:
	// projects/{project_id}/branches/{branch_id}
	Parent types.String `tfsdk:"-"`
}

func (to *ListRolesRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListRolesRequest_SdkV2) {
}

func (to *ListRolesRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ListRolesRequest_SdkV2) {
}

func (m ListRolesRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["parent"] = attrs["parent"].SetRequired()
	attrs["page_token"] = attrs["page_token"].SetOptional()
	attrs["page_size"] = attrs["page_size"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListRolesRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListRolesRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListRolesRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m ListRolesRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"page_size":  m.PageSize,
			"page_token": m.PageToken,
			"parent":     m.Parent,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListRolesRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"page_size":  types.Int64Type,
			"page_token": types.StringType,
			"parent":     types.StringType,
		},
	}
}

type ListRolesResponse_SdkV2 struct {
	// Token to request the next page of Postgres roles.
	NextPageToken types.String `tfsdk:"next_page_token"`
	// List of Postgres roles in the branch.
	Roles types.List `tfsdk:"roles"`
}

func (to *ListRolesResponse_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListRolesResponse_SdkV2) {
	if !from.Roles.IsNull() && !from.Roles.IsUnknown() && to.Roles.IsNull() && len(from.Roles.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Roles, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Roles = from.Roles
	}
	if !from.Roles.IsNull() && !from.Roles.IsUnknown() {
		if toRoles, ok := to.GetRoles(ctx); ok {
			if fromRoles, ok := from.GetRoles(ctx); ok {
				// Recursively sync the fields of each Roles element by position.
				for i := range toRoles {
					if i < len(fromRoles) {
						toRoles[i].SyncFieldsDuringCreateOrUpdate(ctx, fromRoles[i])
					}
				}
				to.SetRoles(ctx, toRoles)
			}
		}
	}
}

func (to *ListRolesResponse_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ListRolesResponse_SdkV2) {
	if !from.Roles.IsNull() && !from.Roles.IsUnknown() && to.Roles.IsNull() && len(from.Roles.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Roles, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Roles = from.Roles
	}
	if !from.Roles.IsNull() && !from.Roles.IsUnknown() {
		if toRoles, ok := to.GetRoles(ctx); ok {
			if fromRoles, ok := from.GetRoles(ctx); ok {
				for i := range toRoles {
					if i < len(fromRoles) {
						toRoles[i].SyncFieldsDuringRead(ctx, fromRoles[i])
					}
				}
				to.SetRoles(ctx, toRoles)
			}
		}
	}
}

func (m ListRolesResponse_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["next_page_token"] = attrs["next_page_token"].SetOptional()
	attrs["roles"] = attrs["roles"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListRolesResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListRolesResponse_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"roles": reflect.TypeFor[Role_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListRolesResponse_SdkV2
// only implements ToObjectValue() and Type().
func (m ListRolesResponse_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"next_page_token": m.NextPageToken,
			"roles":           m.Roles,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListRolesResponse_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"next_page_token": types.StringType,
			"roles": basetypes.ListType{
				ElemType: Role_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetRoles returns the value of the Roles field in ListRolesResponse_SdkV2 as
// a slice of Role_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *ListRolesResponse_SdkV2) GetRoles(ctx context.Context) ([]Role_SdkV2, bool) {
	if m.Roles.IsNull() || m.Roles.IsUnknown() {
		return nil, false
	}
	var v []Role_SdkV2
	d := m.Roles.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetRoles sets the value of the Roles field in ListRolesResponse_SdkV2.
func (m *ListRolesResponse_SdkV2) SetRoles(ctx context.Context, v []Role_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["roles"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Roles = types.ListValueMust(t, vs)
}

type ListSnapshotsRequest_SdkV2 struct {
	// Maximum number of snapshots to return per page.
	PageSize types.Int64 `tfsdk:"-"`
	// Page token from a previous response; omit for the first page.
	PageToken types.String `tfsdk:"-"`
	// The project that owns the snapshots. Format: projects/{project_id}
	Parent types.String `tfsdk:"-"`
}

func (to *ListSnapshotsRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListSnapshotsRequest_SdkV2) {
}

func (to *ListSnapshotsRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ListSnapshotsRequest_SdkV2) {
}

func (m ListSnapshotsRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["parent"] = attrs["parent"].SetRequired()
	attrs["page_token"] = attrs["page_token"].SetOptional()
	attrs["page_size"] = attrs["page_size"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListSnapshotsRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListSnapshotsRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListSnapshotsRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m ListSnapshotsRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"page_size":  m.PageSize,
			"page_token": m.PageToken,
			"parent":     m.Parent,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListSnapshotsRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"page_size":  types.Int64Type,
			"page_token": types.StringType,
			"parent":     types.StringType,
		},
	}
}

type ListSnapshotsResponse_SdkV2 struct {
	// Token to retrieve the next page; empty if there are no more pages.
	NextPageToken types.String `tfsdk:"next_page_token"`
	// The snapshots in the project.
	Snapshots types.List `tfsdk:"snapshots"`
}

func (to *ListSnapshotsResponse_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListSnapshotsResponse_SdkV2) {
	if !from.Snapshots.IsNull() && !from.Snapshots.IsUnknown() && to.Snapshots.IsNull() && len(from.Snapshots.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Snapshots, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Snapshots = from.Snapshots
	}
	if !from.Snapshots.IsNull() && !from.Snapshots.IsUnknown() {
		if toSnapshots, ok := to.GetSnapshots(ctx); ok {
			if fromSnapshots, ok := from.GetSnapshots(ctx); ok {
				// Recursively sync the fields of each Snapshots element by position.
				for i := range toSnapshots {
					if i < len(fromSnapshots) {
						toSnapshots[i].SyncFieldsDuringCreateOrUpdate(ctx, fromSnapshots[i])
					}
				}
				to.SetSnapshots(ctx, toSnapshots)
			}
		}
	}
}

func (to *ListSnapshotsResponse_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ListSnapshotsResponse_SdkV2) {
	if !from.Snapshots.IsNull() && !from.Snapshots.IsUnknown() && to.Snapshots.IsNull() && len(from.Snapshots.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Snapshots, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Snapshots = from.Snapshots
	}
	if !from.Snapshots.IsNull() && !from.Snapshots.IsUnknown() {
		if toSnapshots, ok := to.GetSnapshots(ctx); ok {
			if fromSnapshots, ok := from.GetSnapshots(ctx); ok {
				for i := range toSnapshots {
					if i < len(fromSnapshots) {
						toSnapshots[i].SyncFieldsDuringRead(ctx, fromSnapshots[i])
					}
				}
				to.SetSnapshots(ctx, toSnapshots)
			}
		}
	}
}

func (m ListSnapshotsResponse_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["next_page_token"] = attrs["next_page_token"].SetOptional()
	attrs["snapshots"] = attrs["snapshots"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListSnapshotsResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListSnapshotsResponse_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"snapshots": reflect.TypeFor[Snapshot_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListSnapshotsResponse_SdkV2
// only implements ToObjectValue() and Type().
func (m ListSnapshotsResponse_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"next_page_token": m.NextPageToken,
			"snapshots":       m.Snapshots,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListSnapshotsResponse_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"next_page_token": types.StringType,
			"snapshots": basetypes.ListType{
				ElemType: Snapshot_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetSnapshots returns the value of the Snapshots field in ListSnapshotsResponse_SdkV2 as
// a slice of Snapshot_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *ListSnapshotsResponse_SdkV2) GetSnapshots(ctx context.Context) ([]Snapshot_SdkV2, bool) {
	if m.Snapshots.IsNull() || m.Snapshots.IsUnknown() {
		return nil, false
	}
	var v []Snapshot_SdkV2
	d := m.Snapshots.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetSnapshots sets the value of the Snapshots field in ListSnapshotsResponse_SdkV2.
func (m *ListSnapshotsResponse_SdkV2) SetSnapshots(ctx context.Context, v []Snapshot_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["snapshots"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Snapshots = types.ListValueMust(t, vs)
}

// Oldest active source transaction at assessment time.
type LongTransactionDetails_SdkV2 struct {
	// Age of the oldest active transaction when assessed. Zero when none is
	// active.
	OldestTransactionAge timetypes.GoDuration `tfsdk:"oldest_transaction_age"`
}

func (to *LongTransactionDetails_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from LongTransactionDetails_SdkV2) {
}

func (to *LongTransactionDetails_SdkV2) SyncFieldsDuringRead(ctx context.Context, from LongTransactionDetails_SdkV2) {
}

func (m LongTransactionDetails_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["oldest_transaction_age"] = attrs["oldest_transaction_age"].SetComputed()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in LongTransactionDetails.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m LongTransactionDetails_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, LongTransactionDetails_SdkV2
// only implements ToObjectValue() and Type().
func (m LongTransactionDetails_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"oldest_transaction_age": m.OldestTransactionAge,
		})
}

// Type implements basetypes.ObjectValuable.
func (m LongTransactionDetails_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"oldest_transaction_age": timetypes.GoDuration{}.Type(ctx),
		},
	}
}

// A managed migration of PostgreSQL databases into a Lakebase branch.
type Migration_SdkV2 struct {
	// Output-only. The time when the migration was created.
	CreateTime timetypes.RFC3339 `tfsdk:"create_time"`
	// Required. Mappings from source databases to target databases.
	DatabaseMappings types.List `tfsdk:"database_mappings"`
	// Output-only. The time when the migration was soft-deleted. Empty if the
	// migration is active.
	DeleteTime timetypes.RFC3339 `tfsdk:"delete_time"`
	// Output-only. The current error preventing migration progress, if any.
	Error types.List `tfsdk:"error"`
	// Required. Immutable. The intended migration mode, selected when the
	// migration is created.
	MigrationType types.String `tfsdk:"migration_type"`
	// The migration resource name, in the format `migrations/{migration}`.
	Name types.String `tfsdk:"name"`
	// Output-only. The time when the soft-deleted migration is scheduled for
	// permanent deletion. Empty if the migration is active or permanent
	// deletion is not scheduled.
	PurgeTime timetypes.RFC3339 `tfsdk:"purge_time"`
	// Required. The name of the Unity Catalog connection (a UC securable name,
	// such as `my_postgres_connection`) used to connect to the source
	// PostgreSQL server.
	SourceConnection types.String `tfsdk:"source_connection"`
	// Output-only. The authoritative migration lifecycle state.
	State types.String `tfsdk:"state"`
	// The Lakebase branch receiving the migrated databases, in the format
	// `projects/{project_id}/branches/{branch_id}`. May be omitted during
	// assessment, but must be set before the migration starts, and may be
	// changed until then.
	TargetBranch types.String `tfsdk:"target_branch"`
	// Output-only. The time when the migration was last updated.
	UpdateTime timetypes.RFC3339 `tfsdk:"update_time"`
}

func (to *Migration_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from Migration_SdkV2) {
	if !from.DatabaseMappings.IsNull() && !from.DatabaseMappings.IsUnknown() {
		if toDatabaseMappings, ok := to.GetDatabaseMappings(ctx); ok {
			if fromDatabaseMappings, ok := from.GetDatabaseMappings(ctx); ok {
				// Recursively sync the fields of each DatabaseMappings element by position.
				for i := range toDatabaseMappings {
					if i < len(fromDatabaseMappings) {
						toDatabaseMappings[i].SyncFieldsDuringCreateOrUpdate(ctx, fromDatabaseMappings[i])
					}
				}
				to.SetDatabaseMappings(ctx, toDatabaseMappings)
			}
		}
	}
	if !from.Error.IsNull() && !from.Error.IsUnknown() {
		if toError, ok := to.GetError(ctx); ok {
			if fromError, ok := from.GetError(ctx); ok {
				// Recursively sync the fields of Error
				toError.SyncFieldsDuringCreateOrUpdate(ctx, fromError)
				to.SetError(ctx, toError)
			}
		}
	}
}

func (to *Migration_SdkV2) SyncFieldsDuringRead(ctx context.Context, from Migration_SdkV2) {
	if !from.DatabaseMappings.IsNull() && !from.DatabaseMappings.IsUnknown() {
		if toDatabaseMappings, ok := to.GetDatabaseMappings(ctx); ok {
			if fromDatabaseMappings, ok := from.GetDatabaseMappings(ctx); ok {
				for i := range toDatabaseMappings {
					if i < len(fromDatabaseMappings) {
						toDatabaseMappings[i].SyncFieldsDuringRead(ctx, fromDatabaseMappings[i])
					}
				}
				to.SetDatabaseMappings(ctx, toDatabaseMappings)
			}
		}
	}
	if !from.Error.IsNull() && !from.Error.IsUnknown() {
		if toError, ok := to.GetError(ctx); ok {
			if fromError, ok := from.GetError(ctx); ok {
				toError.SyncFieldsDuringRead(ctx, fromError)
				to.SetError(ctx, toError)
			}
		}
	}
}

func (m Migration_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["create_time"] = attrs["create_time"].SetComputed()
	attrs["database_mappings"] = attrs["database_mappings"].SetRequired()
	attrs["delete_time"] = attrs["delete_time"].SetComputed()
	attrs["error"] = attrs["error"].SetComputed()
	attrs["error"] = attrs["error"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["migration_type"] = attrs["migration_type"].SetRequired()
	attrs["migration_type"] = attrs["migration_type"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.RequiresReplace()).(tfschema.AttributeBuilder)
	attrs["name"] = attrs["name"].SetOptional()
	attrs["purge_time"] = attrs["purge_time"].SetComputed()
	attrs["source_connection"] = attrs["source_connection"].SetRequired()
	attrs["state"] = attrs["state"].SetComputed()
	attrs["target_branch"] = attrs["target_branch"].SetOptional()
	attrs["update_time"] = attrs["update_time"].SetComputed()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in Migration.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m Migration_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"database_mappings": reflect.TypeFor[DatabaseMapping_SdkV2](),
		"error":             reflect.TypeFor[MigrationError_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, Migration_SdkV2
// only implements ToObjectValue() and Type().
func (m Migration_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"create_time":       m.CreateTime,
			"database_mappings": m.DatabaseMappings,
			"delete_time":       m.DeleteTime,
			"error":             m.Error,
			"migration_type":    m.MigrationType,
			"name":              m.Name,
			"purge_time":        m.PurgeTime,
			"source_connection": m.SourceConnection,
			"state":             m.State,
			"target_branch":     m.TargetBranch,
			"update_time":       m.UpdateTime,
		})
}

// Type implements basetypes.ObjectValuable.
func (m Migration_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"create_time": timetypes.RFC3339{}.Type(ctx),
			"database_mappings": basetypes.ListType{
				ElemType: DatabaseMapping_SdkV2{}.Type(ctx),
			},
			"delete_time": timetypes.RFC3339{}.Type(ctx),
			"error": basetypes.ListType{
				ElemType: MigrationError_SdkV2{}.Type(ctx),
			},
			"migration_type":    types.StringType,
			"name":              types.StringType,
			"purge_time":        timetypes.RFC3339{}.Type(ctx),
			"source_connection": types.StringType,
			"state":             types.StringType,
			"target_branch":     types.StringType,
			"update_time":       timetypes.RFC3339{}.Type(ctx),
		},
	}
}

// GetDatabaseMappings returns the value of the DatabaseMappings field in Migration_SdkV2 as
// a slice of DatabaseMapping_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *Migration_SdkV2) GetDatabaseMappings(ctx context.Context) ([]DatabaseMapping_SdkV2, bool) {
	if m.DatabaseMappings.IsNull() || m.DatabaseMappings.IsUnknown() {
		return nil, false
	}
	var v []DatabaseMapping_SdkV2
	d := m.DatabaseMappings.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetDatabaseMappings sets the value of the DatabaseMappings field in Migration_SdkV2.
func (m *Migration_SdkV2) SetDatabaseMappings(ctx context.Context, v []DatabaseMapping_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["database_mappings"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.DatabaseMappings = types.ListValueMust(t, vs)
}

// GetError returns the value of the Error field in Migration_SdkV2 as
// a MigrationError_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *Migration_SdkV2) GetError(ctx context.Context) (MigrationError_SdkV2, bool) {
	var e MigrationError_SdkV2
	if m.Error.IsNull() || m.Error.IsUnknown() {
		return e, false
	}
	var v []MigrationError_SdkV2
	d := m.Error.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetError sets the value of the Error field in Migration_SdkV2.
func (m *Migration_SdkV2) SetError(ctx context.Context, v MigrationError_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["error"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Error = types.ListValueMust(t, vs)
}

// An error that prevents migration progress.
type MigrationError_SdkV2 struct {
	// A stable machine-readable error code.
	Code types.String `tfsdk:"code"`
	// A concise explanation of the failure.
	Message types.String `tfsdk:"message"`
}

func (to *MigrationError_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from MigrationError_SdkV2) {
}

func (to *MigrationError_SdkV2) SyncFieldsDuringRead(ctx context.Context, from MigrationError_SdkV2) {
}

func (m MigrationError_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["code"] = attrs["code"].SetComputed()
	attrs["message"] = attrs["message"].SetComputed()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in MigrationError.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m MigrationError_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, MigrationError_SdkV2
// only implements ToObjectValue() and Type().
func (m MigrationError_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"code":    m.Code,
			"message": m.Message,
		})
}

// Type implements basetypes.ObjectValuable.
func (m MigrationError_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"code":    types.StringType,
			"message": types.StringType,
		},
	}
}

// Metadata for a long-running operation that applies an action to a migration.
type MigrationOperationMetadata_SdkV2 struct {
}

func (to *MigrationOperationMetadata_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from MigrationOperationMetadata_SdkV2) {
}

func (to *MigrationOperationMetadata_SdkV2) SyncFieldsDuringRead(ctx context.Context, from MigrationOperationMetadata_SdkV2) {
}

func (m MigrationOperationMetadata_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in MigrationOperationMetadata.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m MigrationOperationMetadata_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, MigrationOperationMetadata_SdkV2
// only implements ToObjectValue() and Type().
func (m MigrationOperationMetadata_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{})
}

// Type implements basetypes.ObjectValuable.
func (m MigrationOperationMetadata_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{},
	}
}

// Take a snapshot once per month, on the configured day at the configured hour.
type MonthlySchedule_SdkV2 struct {
	// The day of the month on which to take the snapshot, in [1, 31]. In
	// shorter months the snapshot is taken on the last day instead (day 31 runs
	// on Feb 28 or 29, and on Apr 30), so every month gets exactly one
	// snapshot.
	Day types.Int64 `tfsdk:"day"`
	// The hour of the day, in UTC, at which to take the snapshot, in [0, 23].
	Hour types.Int64 `tfsdk:"hour"`
}

func (to *MonthlySchedule_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from MonthlySchedule_SdkV2) {
}

func (to *MonthlySchedule_SdkV2) SyncFieldsDuringRead(ctx context.Context, from MonthlySchedule_SdkV2) {
}

func (m MonthlySchedule_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["day"] = attrs["day"].SetRequired()
	attrs["hour"] = attrs["hour"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in MonthlySchedule.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m MonthlySchedule_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, MonthlySchedule_SdkV2
// only implements ToObjectValue() and Type().
func (m MonthlySchedule_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"day":  m.Day,
			"hour": m.Hour,
		})
}

// Type implements basetypes.ObjectValuable.
func (m MonthlySchedule_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"day":  types.Int64Type,
			"hour": types.Int64Type,
		},
	}
}

type NewPipelineSpec_SdkV2 struct {
	// Budget policy to set on the newly created pipeline.
	BudgetPolicyId types.String `tfsdk:"budget_policy_id"`
	// Release channel of the underlying pipeline's runtime. Some source table
	// configurations (e.g., read-time CDF) require PREVIEW. Defaults to CURRENT
	// if not specified.
	PipelineChannel types.String `tfsdk:"pipeline_channel"`
	// UC catalog for the pipeline to store intermediate files (checkpoints,
	// event logs etc). This needs to be a standard catalog where the user has
	// permissions to create Delta tables.
	StorageCatalog types.String `tfsdk:"storage_catalog"`
	// UC schema for the pipeline to store intermediate files (checkpoints,
	// event logs etc). This needs to be in the standard catalog where the user
	// has permissions to create Delta tables.
	StorageSchema types.String `tfsdk:"storage_schema"`
}

func (to *NewPipelineSpec_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from NewPipelineSpec_SdkV2) {
}

func (to *NewPipelineSpec_SdkV2) SyncFieldsDuringRead(ctx context.Context, from NewPipelineSpec_SdkV2) {
}

func (m NewPipelineSpec_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["budget_policy_id"] = attrs["budget_policy_id"].SetOptional()
	attrs["pipeline_channel"] = attrs["pipeline_channel"].SetOptional()
	attrs["storage_catalog"] = attrs["storage_catalog"].SetOptional()
	attrs["storage_schema"] = attrs["storage_schema"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in NewPipelineSpec.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m NewPipelineSpec_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, NewPipelineSpec_SdkV2
// only implements ToObjectValue() and Type().
func (m NewPipelineSpec_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"budget_policy_id": m.BudgetPolicyId,
			"pipeline_channel": m.PipelineChannel,
			"storage_catalog":  m.StorageCatalog,
			"storage_schema":   m.StorageSchema,
		})
}

// Type implements basetypes.ObjectValuable.
func (m NewPipelineSpec_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"budget_policy_id": types.StringType,
			"pipeline_channel": types.StringType,
			"storage_catalog":  types.StringType,
			"storage_schema":   types.StringType,
		},
	}
}

// This resource represents a long-running operation that is the result of a
// network API call.
type Operation_SdkV2 struct {
	// If the value is `false`, it means the operation is still in progress. If
	// `true`, the operation is completed, and either `error` or `response` is
	// available.
	Done types.Bool `tfsdk:"done"`
	// The error result of the operation in case of failure or cancellation.
	Error types.List `tfsdk:"error"`
	// Service-specific metadata associated with the operation. It typically
	// contains progress information and common metadata such as create time.
	// Some services might not provide such metadata.
	Metadata types.Object `tfsdk:"metadata"`
	// The server-assigned name, which is only unique within the same service
	// that originally returns it. If you use the default HTTP mapping, the
	// `name` should be a resource name ending with `operations/{unique_id}`.
	Name types.String `tfsdk:"name"`
	// The normal, successful response of the operation.
	Response types.Object `tfsdk:"response"`
}

func (to *Operation_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from Operation_SdkV2) {
	if !from.Error.IsNull() && !from.Error.IsUnknown() {
		if toError, ok := to.GetError(ctx); ok {
			if fromError, ok := from.GetError(ctx); ok {
				// Recursively sync the fields of Error
				toError.SyncFieldsDuringCreateOrUpdate(ctx, fromError)
				to.SetError(ctx, toError)
			}
		}
	}
}

func (to *Operation_SdkV2) SyncFieldsDuringRead(ctx context.Context, from Operation_SdkV2) {
	if !from.Error.IsNull() && !from.Error.IsUnknown() {
		if toError, ok := to.GetError(ctx); ok {
			if fromError, ok := from.GetError(ctx); ok {
				toError.SyncFieldsDuringRead(ctx, fromError)
				to.SetError(ctx, toError)
			}
		}
	}
}

func (m Operation_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["done"] = attrs["done"].SetOptional()
	attrs["error"] = attrs["error"].SetOptional()
	attrs["error"] = attrs["error"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["metadata"] = attrs["metadata"].SetOptional()
	attrs["name"] = attrs["name"].SetOptional()
	attrs["response"] = attrs["response"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in Operation.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m Operation_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"error": reflect.TypeFor[DatabricksServiceExceptionWithDetailsProto_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, Operation_SdkV2
// only implements ToObjectValue() and Type().
func (m Operation_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"done":     m.Done,
			"error":    m.Error,
			"metadata": m.Metadata,
			"name":     m.Name,
			"response": m.Response,
		})
}

// Type implements basetypes.ObjectValuable.
func (m Operation_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"done": types.BoolType,
			"error": basetypes.ListType{
				ElemType: DatabricksServiceExceptionWithDetailsProto_SdkV2{}.Type(ctx),
			},
			"metadata": types.ObjectType{},
			"name":     types.StringType,
			"response": types.ObjectType{},
		},
	}
}

// GetError returns the value of the Error field in Operation_SdkV2 as
// a DatabricksServiceExceptionWithDetailsProto_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *Operation_SdkV2) GetError(ctx context.Context) (DatabricksServiceExceptionWithDetailsProto_SdkV2, bool) {
	var e DatabricksServiceExceptionWithDetailsProto_SdkV2
	if m.Error.IsNull() || m.Error.IsUnknown() {
		return e, false
	}
	var v []DatabricksServiceExceptionWithDetailsProto_SdkV2
	d := m.Error.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetError sets the value of the Error field in Operation_SdkV2.
func (m *Operation_SdkV2) SetError(ctx context.Context, v DatabricksServiceExceptionWithDetailsProto_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["error"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Error = types.ListValueMust(t, vs)
}

type Project_SdkV2 struct {
	// A timestamp indicating when the project was created.
	CreateTime timetypes.RFC3339 `tfsdk:"create_time"`
	// A timestamp indicating when the project was soft-deleted. Empty if the
	// project is not deleted, otherwise set to a timestamp in the past.
	DeleteTime timetypes.RFC3339 `tfsdk:"delete_time"`
	// Configuration for the initial default branch created as part of project
	// creation. Allows overriding branch protection. These settings only apply
	// at creation time and do not affect resources created after project
	// creation.
	InitialBranchSpec types.List `tfsdk:"initial_branch_spec"`
	// Configuration settings for the initial Read/Write endpoint created inside
	// the initial branch for a newly created project. If omitted, the initial
	// endpoint created will have default settings, without high availability
	// configured. This field does not apply to any endpoints created after
	// project creation. Use spec.default_endpoint_settings to configure default
	// settings for endpoints created after project creation.
	InitialEndpointSpec types.List `tfsdk:"initial_endpoint_spec"`
	// Output only. The full resource path of the project. Format:
	// projects/{project_id}
	Name types.String `tfsdk:"name"`
	// The project ID chosen when the project was created. It is the final
	// segment of `name`.
	ProjectId types.String `tfsdk:"project_id"`
	// A timestamp indicating when the project is scheduled for permanent
	// deletion. Empty if the project is not deleted, otherwise set to a
	// timestamp in the future.
	PurgeTime timetypes.RFC3339 `tfsdk:"purge_time"`
	// The desired configuration of the project. The fields under `spec` are the
	// ones that can be changed after creation, except `pg_version`, which is
	// fixed when the project is created. See `status` for the configuration
	// that is currently in effect.
	//
	// Read the resource's current values from `status`, rather than `spec`.
	// `spec` tracks field ownership for infrastructure-as-code tools and may
	// omit unmanaged fields.
	Spec types.List `tfsdk:"spec"`
	// The configuration and state of the project that are currently in effect,
	// as reported by the system.
	Status types.List `tfsdk:"status"`
	// A system-generated UUID that identifies the project. Unlike `name`, it is
	// not derived from the user-chosen project ID.
	Uid types.String `tfsdk:"uid"`
	// A timestamp indicating when the project was last updated.
	UpdateTime timetypes.RFC3339 `tfsdk:"update_time"`
}

func (to *Project_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from Project_SdkV2) {
	if !from.InitialBranchSpec.IsUnknown() && !from.InitialBranchSpec.IsNull() {
		// InitialBranchSpec is an input only field and not returned by the service, so we keep the value from the prior state.
		to.InitialBranchSpec = from.InitialBranchSpec
	}
	if !from.InitialBranchSpec.IsNull() && !from.InitialBranchSpec.IsUnknown() {
		if toInitialBranchSpec, ok := to.GetInitialBranchSpec(ctx); ok {
			if fromInitialBranchSpec, ok := from.GetInitialBranchSpec(ctx); ok {
				// Recursively sync the fields of InitialBranchSpec
				toInitialBranchSpec.SyncFieldsDuringCreateOrUpdate(ctx, fromInitialBranchSpec)
				to.SetInitialBranchSpec(ctx, toInitialBranchSpec)
			}
		}
	}
	if !from.InitialEndpointSpec.IsUnknown() && !from.InitialEndpointSpec.IsNull() {
		// InitialEndpointSpec is an input only field and not returned by the service, so we keep the value from the prior state.
		to.InitialEndpointSpec = from.InitialEndpointSpec
	}
	if !from.InitialEndpointSpec.IsNull() && !from.InitialEndpointSpec.IsUnknown() {
		if toInitialEndpointSpec, ok := to.GetInitialEndpointSpec(ctx); ok {
			if fromInitialEndpointSpec, ok := from.GetInitialEndpointSpec(ctx); ok {
				// Recursively sync the fields of InitialEndpointSpec
				toInitialEndpointSpec.SyncFieldsDuringCreateOrUpdate(ctx, fromInitialEndpointSpec)
				to.SetInitialEndpointSpec(ctx, toInitialEndpointSpec)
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
	if !from.Status.IsNull() && !from.Status.IsUnknown() {
		if toStatus, ok := to.GetStatus(ctx); ok {
			if fromStatus, ok := from.GetStatus(ctx); ok {
				// Recursively sync the fields of Status
				toStatus.SyncFieldsDuringCreateOrUpdate(ctx, fromStatus)
				to.SetStatus(ctx, toStatus)
			}
		}
	}
}

func (to *Project_SdkV2) SyncFieldsDuringRead(ctx context.Context, from Project_SdkV2) {
	if !from.InitialBranchSpec.IsUnknown() && !from.InitialBranchSpec.IsNull() {
		// InitialBranchSpec is an input only field and not returned by the service, so we keep the value from the prior state.
		to.InitialBranchSpec = from.InitialBranchSpec
	}
	if !from.InitialBranchSpec.IsNull() && !from.InitialBranchSpec.IsUnknown() {
		if toInitialBranchSpec, ok := to.GetInitialBranchSpec(ctx); ok {
			if fromInitialBranchSpec, ok := from.GetInitialBranchSpec(ctx); ok {
				toInitialBranchSpec.SyncFieldsDuringRead(ctx, fromInitialBranchSpec)
				to.SetInitialBranchSpec(ctx, toInitialBranchSpec)
			}
		}
	}
	if !from.InitialEndpointSpec.IsUnknown() && !from.InitialEndpointSpec.IsNull() {
		// InitialEndpointSpec is an input only field and not returned by the service, so we keep the value from the prior state.
		to.InitialEndpointSpec = from.InitialEndpointSpec
	}
	if !from.InitialEndpointSpec.IsNull() && !from.InitialEndpointSpec.IsUnknown() {
		if toInitialEndpointSpec, ok := to.GetInitialEndpointSpec(ctx); ok {
			if fromInitialEndpointSpec, ok := from.GetInitialEndpointSpec(ctx); ok {
				toInitialEndpointSpec.SyncFieldsDuringRead(ctx, fromInitialEndpointSpec)
				to.SetInitialEndpointSpec(ctx, toInitialEndpointSpec)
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
	if !from.Status.IsNull() && !from.Status.IsUnknown() {
		if toStatus, ok := to.GetStatus(ctx); ok {
			if fromStatus, ok := from.GetStatus(ctx); ok {
				toStatus.SyncFieldsDuringRead(ctx, fromStatus)
				to.SetStatus(ctx, toStatus)
			}
		}
	}
}

func (m Project_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["create_time"] = attrs["create_time"].SetComputed()
	attrs["delete_time"] = attrs["delete_time"].SetComputed()
	attrs["initial_branch_spec"] = attrs["initial_branch_spec"].SetOptional()
	attrs["initial_branch_spec"] = attrs["initial_branch_spec"].SetComputed()
	attrs["initial_branch_spec"] = attrs["initial_branch_spec"].(tfschema.ListNestedAttributeBuilder).AddPlanModifier(listplanmodifier.UseStateForUnknown()).(tfschema.AttributeBuilder)
	attrs["initial_branch_spec"] = attrs["initial_branch_spec"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["initial_endpoint_spec"] = attrs["initial_endpoint_spec"].SetOptional()
	attrs["initial_endpoint_spec"] = attrs["initial_endpoint_spec"].SetComputed()
	attrs["initial_endpoint_spec"] = attrs["initial_endpoint_spec"].(tfschema.ListNestedAttributeBuilder).AddPlanModifier(listplanmodifier.UseStateForUnknown()).(tfschema.AttributeBuilder)
	attrs["initial_endpoint_spec"] = attrs["initial_endpoint_spec"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["name"] = attrs["name"].SetOptional()
	attrs["project_id"] = attrs["project_id"].SetComputed()
	attrs["purge_time"] = attrs["purge_time"].SetComputed()
	attrs["spec"] = attrs["spec"].SetOptional()
	attrs["spec"] = attrs["spec"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["status"] = attrs["status"].SetComputed()
	attrs["status"] = attrs["status"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["uid"] = attrs["uid"].SetComputed()
	attrs["update_time"] = attrs["update_time"].SetComputed()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in Project.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m Project_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"initial_branch_spec":   reflect.TypeFor[InitialBranchSpec_SdkV2](),
		"initial_endpoint_spec": reflect.TypeFor[InitialEndpointSpec_SdkV2](),
		"spec":                  reflect.TypeFor[ProjectSpec_SdkV2](),
		"status":                reflect.TypeFor[ProjectStatus_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, Project_SdkV2
// only implements ToObjectValue() and Type().
func (m Project_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"create_time":           m.CreateTime,
			"delete_time":           m.DeleteTime,
			"initial_branch_spec":   m.InitialBranchSpec,
			"initial_endpoint_spec": m.InitialEndpointSpec,
			"name":                  m.Name,
			"project_id":            m.ProjectId,
			"purge_time":            m.PurgeTime,
			"spec":                  m.Spec,
			"status":                m.Status,
			"uid":                   m.Uid,
			"update_time":           m.UpdateTime,
		})
}

// Type implements basetypes.ObjectValuable.
func (m Project_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"create_time": timetypes.RFC3339{}.Type(ctx),
			"delete_time": timetypes.RFC3339{}.Type(ctx),
			"initial_branch_spec": basetypes.ListType{
				ElemType: InitialBranchSpec_SdkV2{}.Type(ctx),
			},
			"initial_endpoint_spec": basetypes.ListType{
				ElemType: InitialEndpointSpec_SdkV2{}.Type(ctx),
			},
			"name":       types.StringType,
			"project_id": types.StringType,
			"purge_time": timetypes.RFC3339{}.Type(ctx),
			"spec": basetypes.ListType{
				ElemType: ProjectSpec_SdkV2{}.Type(ctx),
			},
			"status": basetypes.ListType{
				ElemType: ProjectStatus_SdkV2{}.Type(ctx),
			},
			"uid":         types.StringType,
			"update_time": timetypes.RFC3339{}.Type(ctx),
		},
	}
}

// GetInitialBranchSpec returns the value of the InitialBranchSpec field in Project_SdkV2 as
// a InitialBranchSpec_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *Project_SdkV2) GetInitialBranchSpec(ctx context.Context) (InitialBranchSpec_SdkV2, bool) {
	var e InitialBranchSpec_SdkV2
	if m.InitialBranchSpec.IsNull() || m.InitialBranchSpec.IsUnknown() {
		return e, false
	}
	var v []InitialBranchSpec_SdkV2
	d := m.InitialBranchSpec.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetInitialBranchSpec sets the value of the InitialBranchSpec field in Project_SdkV2.
func (m *Project_SdkV2) SetInitialBranchSpec(ctx context.Context, v InitialBranchSpec_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["initial_branch_spec"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.InitialBranchSpec = types.ListValueMust(t, vs)
}

// GetInitialEndpointSpec returns the value of the InitialEndpointSpec field in Project_SdkV2 as
// a InitialEndpointSpec_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *Project_SdkV2) GetInitialEndpointSpec(ctx context.Context) (InitialEndpointSpec_SdkV2, bool) {
	var e InitialEndpointSpec_SdkV2
	if m.InitialEndpointSpec.IsNull() || m.InitialEndpointSpec.IsUnknown() {
		return e, false
	}
	var v []InitialEndpointSpec_SdkV2
	d := m.InitialEndpointSpec.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetInitialEndpointSpec sets the value of the InitialEndpointSpec field in Project_SdkV2.
func (m *Project_SdkV2) SetInitialEndpointSpec(ctx context.Context, v InitialEndpointSpec_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["initial_endpoint_spec"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.InitialEndpointSpec = types.ListValueMust(t, vs)
}

// GetSpec returns the value of the Spec field in Project_SdkV2 as
// a ProjectSpec_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *Project_SdkV2) GetSpec(ctx context.Context) (ProjectSpec_SdkV2, bool) {
	var e ProjectSpec_SdkV2
	if m.Spec.IsNull() || m.Spec.IsUnknown() {
		return e, false
	}
	var v []ProjectSpec_SdkV2
	d := m.Spec.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetSpec sets the value of the Spec field in Project_SdkV2.
func (m *Project_SdkV2) SetSpec(ctx context.Context, v ProjectSpec_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["spec"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Spec = types.ListValueMust(t, vs)
}

// GetStatus returns the value of the Status field in Project_SdkV2 as
// a ProjectStatus_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *Project_SdkV2) GetStatus(ctx context.Context) (ProjectStatus_SdkV2, bool) {
	var e ProjectStatus_SdkV2
	if m.Status.IsNull() || m.Status.IsUnknown() {
		return e, false
	}
	var v []ProjectStatus_SdkV2
	d := m.Status.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetStatus sets the value of the Status field in Project_SdkV2.
func (m *Project_SdkV2) SetStatus(ctx context.Context, v ProjectStatus_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["status"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Status = types.ListValueMust(t, vs)
}

type ProjectCustomTag_SdkV2 struct {
	// The key of the custom tag.
	Key types.String `tfsdk:"key"`
	// The value of the custom tag.
	Value types.String `tfsdk:"value"`
}

func (to *ProjectCustomTag_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ProjectCustomTag_SdkV2) {
}

func (to *ProjectCustomTag_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ProjectCustomTag_SdkV2) {
}

func (m ProjectCustomTag_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["key"] = attrs["key"].SetOptional()
	attrs["value"] = attrs["value"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ProjectCustomTag.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ProjectCustomTag_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ProjectCustomTag_SdkV2
// only implements ToObjectValue() and Type().
func (m ProjectCustomTag_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"key":   m.Key,
			"value": m.Value,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ProjectCustomTag_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"key":   types.StringType,
			"value": types.StringType,
		},
	}
}

// A collection of settings for a compute endpoint.
type ProjectDefaultEndpointSettings_SdkV2 struct {
	// The maximum number of Compute Units. Minimum value is 0.5.
	AutoscalingLimitMaxCu types.Float64 `tfsdk:"autoscaling_limit_max_cu"`
	// The minimum number of Compute Units. Minimum value is 0.5.
	AutoscalingLimitMinCu types.Float64 `tfsdk:"autoscaling_limit_min_cu"`
	// When set to true, explicitly disables automatic suspension (never
	// suspend). Should be set to true when provided. Mutually exclusive with
	// `suspend_timeout_duration`.
	NoSuspension types.Bool `tfsdk:"no_suspension"`
	// A raw representation of Postgres settings.
	PgSettings types.Map `tfsdk:"pg_settings"`
	// Duration of inactivity after which the compute endpoint is automatically
	// suspended. If specified should be between 60s and 604800s (1 minute to 1
	// week). Mutually exclusive with `no_suspension`.
	SuspendTimeoutDuration timetypes.GoDuration `tfsdk:"suspend_timeout_duration"`
}

func (to *ProjectDefaultEndpointSettings_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ProjectDefaultEndpointSettings_SdkV2) {
	if !from.PgSettings.IsNull() && !from.PgSettings.IsUnknown() && to.PgSettings.IsNull() && len(from.PgSettings.Elements()) == 0 {
		// The default representation of an empty map for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty map for PgSettings, and the deserialized field value is Null,
		// set the resulting resource state to the empty map to match the planned value.
		to.PgSettings = from.PgSettings
	}
}

func (to *ProjectDefaultEndpointSettings_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ProjectDefaultEndpointSettings_SdkV2) {
	if !from.PgSettings.IsNull() && !from.PgSettings.IsUnknown() && to.PgSettings.IsNull() && len(from.PgSettings.Elements()) == 0 {
		// The default representation of an empty map for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty map for PgSettings, and the deserialized field value is Null,
		// set the resulting resource state to the empty map to match the planned value.
		to.PgSettings = from.PgSettings
	}
}

func (m ProjectDefaultEndpointSettings_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["autoscaling_limit_max_cu"] = attrs["autoscaling_limit_max_cu"].SetOptional()
	attrs["autoscaling_limit_min_cu"] = attrs["autoscaling_limit_min_cu"].SetOptional()
	attrs["no_suspension"] = attrs["no_suspension"].SetOptional()
	attrs["pg_settings"] = attrs["pg_settings"].SetOptional()
	attrs["suspend_timeout_duration"] = attrs["suspend_timeout_duration"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ProjectDefaultEndpointSettings.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ProjectDefaultEndpointSettings_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"pg_settings": reflect.TypeFor[types.String](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ProjectDefaultEndpointSettings_SdkV2
// only implements ToObjectValue() and Type().
func (m ProjectDefaultEndpointSettings_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"autoscaling_limit_max_cu": m.AutoscalingLimitMaxCu,
			"autoscaling_limit_min_cu": m.AutoscalingLimitMinCu,
			"no_suspension":            m.NoSuspension,
			"pg_settings":              m.PgSettings,
			"suspend_timeout_duration": m.SuspendTimeoutDuration,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ProjectDefaultEndpointSettings_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"autoscaling_limit_max_cu": types.Float64Type,
			"autoscaling_limit_min_cu": types.Float64Type,
			"no_suspension":            types.BoolType,
			"pg_settings": basetypes.MapType{
				ElemType: types.StringType,
			},
			"suspend_timeout_duration": timetypes.GoDuration{}.Type(ctx),
		},
	}
}

// GetPgSettings returns the value of the PgSettings field in ProjectDefaultEndpointSettings_SdkV2 as
// a map of string to types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *ProjectDefaultEndpointSettings_SdkV2) GetPgSettings(ctx context.Context) (map[string]types.String, bool) {
	if m.PgSettings.IsNull() || m.PgSettings.IsUnknown() {
		return nil, false
	}
	var v map[string]types.String
	d := m.PgSettings.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetPgSettings sets the value of the PgSettings field in ProjectDefaultEndpointSettings_SdkV2.
func (m *ProjectDefaultEndpointSettings_SdkV2) SetPgSettings(ctx context.Context, v map[string]types.String) {
	vs := make(map[string]attr.Value, len(v))
	for k, e := range v {
		vs[k] = e
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["pg_settings"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.PgSettings = types.MapValueMust(t, vs)
}

type ProjectOperationMetadata_SdkV2 struct {
}

func (to *ProjectOperationMetadata_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ProjectOperationMetadata_SdkV2) {
}

func (to *ProjectOperationMetadata_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ProjectOperationMetadata_SdkV2) {
}

func (m ProjectOperationMetadata_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ProjectOperationMetadata.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ProjectOperationMetadata_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ProjectOperationMetadata_SdkV2
// only implements ToObjectValue() and Type().
func (m ProjectOperationMetadata_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{})
}

// Type implements basetypes.ObjectValuable.
func (m ProjectOperationMetadata_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{},
	}
}

type ProjectSpec_SdkV2 struct {
	// The desired budget policy to associate with the project. See
	// status.budget_policy_id for the policy that is actually applied to the
	// project.
	BudgetPolicyId types.String `tfsdk:"budget_policy_id"`
	// Custom tags to associate with the project, used for billing and cost
	// tracking. To update tags, provide the new tag list and include
	// "spec.custom_tags" in the update_mask. To clear all tags, provide an
	// empty list and include "spec.custom_tags" in the update_mask. To preserve
	// existing tags, omit this field from the update_mask (or use wildcard "*"
	// which auto-excludes empty tags).
	CustomTags types.List `tfsdk:"custom_tags"`
	// The full resource path of the default branch of the project. Format:
	// projects/{project_id}/branches/{branch_id} At creation time, the branch
	// ID in this path names the initial branch, which is called `production`
	// when the field is omitted. On update, the path must name an existing
	// branch of this project, which then becomes the default branch.
	DefaultBranch types.String `tfsdk:"default_branch"`
	// Settings applied by default to compute endpoints created in this project.
	// The initial endpoint also takes these values for any setting that
	// initial_endpoint_spec does not provide.
	DefaultEndpointSettings types.List `tfsdk:"default_endpoint_settings"`
	// Human-readable project name. Length should be between 1 and 256
	// characters.
	DisplayName types.String `tfsdk:"display_name"`
	// Whether to enable PG native password login on all endpoints in this
	// project. Defaults to false.
	EnablePgNativeLogin types.Bool `tfsdk:"enable_pg_native_login"`
	// The number of seconds to retain the shared history for point in time
	// recovery for all branches in this project. Value should be between
	// 172800s (2 days) and 3024000s (35 days). Defaults to 604800s (7 days)
	// when omitted.
	HistoryRetentionDuration timetypes.GoDuration `tfsdk:"history_retention_duration"`
	// The major Postgres version number. Defaults to 17 when omitted. The set
	// of versions that new projects can use may change over time.
	PgVersion types.Int64 `tfsdk:"pg_version"`
}

func (to *ProjectSpec_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ProjectSpec_SdkV2) {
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
	if !from.DefaultEndpointSettings.IsNull() && !from.DefaultEndpointSettings.IsUnknown() {
		if toDefaultEndpointSettings, ok := to.GetDefaultEndpointSettings(ctx); ok {
			if fromDefaultEndpointSettings, ok := from.GetDefaultEndpointSettings(ctx); ok {
				// Recursively sync the fields of DefaultEndpointSettings
				toDefaultEndpointSettings.SyncFieldsDuringCreateOrUpdate(ctx, fromDefaultEndpointSettings)
				to.SetDefaultEndpointSettings(ctx, toDefaultEndpointSettings)
			}
		}
	}
	if !from.PgVersion.IsUnknown() && !from.PgVersion.IsNull() {
		// PgVersion is an input only field and not returned by the service, so we keep the value from the prior state.
		to.PgVersion = from.PgVersion
	}
}

func (to *ProjectSpec_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ProjectSpec_SdkV2) {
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
	if !from.DefaultEndpointSettings.IsNull() && !from.DefaultEndpointSettings.IsUnknown() {
		if toDefaultEndpointSettings, ok := to.GetDefaultEndpointSettings(ctx); ok {
			if fromDefaultEndpointSettings, ok := from.GetDefaultEndpointSettings(ctx); ok {
				toDefaultEndpointSettings.SyncFieldsDuringRead(ctx, fromDefaultEndpointSettings)
				to.SetDefaultEndpointSettings(ctx, toDefaultEndpointSettings)
			}
		}
	}
	if !from.PgVersion.IsUnknown() && !from.PgVersion.IsNull() {
		// PgVersion is an input only field and not returned by the service, so we keep the value from the prior state.
		to.PgVersion = from.PgVersion
	}
}

func (m ProjectSpec_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["budget_policy_id"] = attrs["budget_policy_id"].SetOptional()
	attrs["custom_tags"] = attrs["custom_tags"].SetOptional()
	attrs["default_branch"] = attrs["default_branch"].SetOptional()
	attrs["default_endpoint_settings"] = attrs["default_endpoint_settings"].SetOptional()
	attrs["default_endpoint_settings"] = attrs["default_endpoint_settings"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["display_name"] = attrs["display_name"].SetOptional()
	attrs["enable_pg_native_login"] = attrs["enable_pg_native_login"].SetOptional()
	attrs["history_retention_duration"] = attrs["history_retention_duration"].SetOptional()
	attrs["pg_version"] = attrs["pg_version"].SetOptional()
	attrs["pg_version"] = attrs["pg_version"].SetComputed()
	attrs["pg_version"] = attrs["pg_version"].(tfschema.Int64AttributeBuilder).AddPlanModifier(int64planmodifier.UseStateForUnknown()).(tfschema.AttributeBuilder)
	attrs["pg_version"] = attrs["pg_version"].(tfschema.Int64AttributeBuilder).AddPlanModifier(int64planmodifier.RequiresReplace()).(tfschema.AttributeBuilder)

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ProjectSpec.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ProjectSpec_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"custom_tags":               reflect.TypeFor[ProjectCustomTag_SdkV2](),
		"default_endpoint_settings": reflect.TypeFor[ProjectDefaultEndpointSettings_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ProjectSpec_SdkV2
// only implements ToObjectValue() and Type().
func (m ProjectSpec_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"budget_policy_id":           m.BudgetPolicyId,
			"custom_tags":                m.CustomTags,
			"default_branch":             m.DefaultBranch,
			"default_endpoint_settings":  m.DefaultEndpointSettings,
			"display_name":               m.DisplayName,
			"enable_pg_native_login":     m.EnablePgNativeLogin,
			"history_retention_duration": m.HistoryRetentionDuration,
			"pg_version":                 m.PgVersion,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ProjectSpec_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"budget_policy_id": types.StringType,
			"custom_tags": basetypes.ListType{
				ElemType: ProjectCustomTag_SdkV2{}.Type(ctx),
			},
			"default_branch": types.StringType,
			"default_endpoint_settings": basetypes.ListType{
				ElemType: ProjectDefaultEndpointSettings_SdkV2{}.Type(ctx),
			},
			"display_name":               types.StringType,
			"enable_pg_native_login":     types.BoolType,
			"history_retention_duration": timetypes.GoDuration{}.Type(ctx),
			"pg_version":                 types.Int64Type,
		},
	}
}

// GetCustomTags returns the value of the CustomTags field in ProjectSpec_SdkV2 as
// a slice of ProjectCustomTag_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *ProjectSpec_SdkV2) GetCustomTags(ctx context.Context) ([]ProjectCustomTag_SdkV2, bool) {
	if m.CustomTags.IsNull() || m.CustomTags.IsUnknown() {
		return nil, false
	}
	var v []ProjectCustomTag_SdkV2
	d := m.CustomTags.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetCustomTags sets the value of the CustomTags field in ProjectSpec_SdkV2.
func (m *ProjectSpec_SdkV2) SetCustomTags(ctx context.Context, v []ProjectCustomTag_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["custom_tags"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.CustomTags = types.ListValueMust(t, vs)
}

// GetDefaultEndpointSettings returns the value of the DefaultEndpointSettings field in ProjectSpec_SdkV2 as
// a ProjectDefaultEndpointSettings_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *ProjectSpec_SdkV2) GetDefaultEndpointSettings(ctx context.Context) (ProjectDefaultEndpointSettings_SdkV2, bool) {
	var e ProjectDefaultEndpointSettings_SdkV2
	if m.DefaultEndpointSettings.IsNull() || m.DefaultEndpointSettings.IsUnknown() {
		return e, false
	}
	var v []ProjectDefaultEndpointSettings_SdkV2
	d := m.DefaultEndpointSettings.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetDefaultEndpointSettings sets the value of the DefaultEndpointSettings field in ProjectSpec_SdkV2.
func (m *ProjectSpec_SdkV2) SetDefaultEndpointSettings(ctx context.Context, v ProjectDefaultEndpointSettings_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["default_endpoint_settings"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.DefaultEndpointSettings = types.ListValueMust(t, vs)
}

type ProjectStatus_SdkV2 struct {
	// The logical size limit for a branch.
	BranchLogicalSizeLimitBytes types.Int64 `tfsdk:"branch_logical_size_limit_bytes"`
	// The budget policy that is applied to the project.
	BudgetPolicyId types.String `tfsdk:"budget_policy_id"`
	// The most recent time when any endpoint of this project was active.
	ComputeLastActiveTime timetypes.RFC3339 `tfsdk:"compute_last_active_time"`
	// The compute policy that is applied to the project.
	ComputePolicyId types.String `tfsdk:"compute_policy_id"`
	// The effective custom tags associated with the project.
	CustomTags types.List `tfsdk:"custom_tags"`
	// The full resource path of the default branch of the project.
	DefaultBranch types.String `tfsdk:"default_branch"`
	// The effective default endpoint settings.
	DefaultEndpointSettings types.List `tfsdk:"default_endpoint_settings"`
	// The effective human-readable project name.
	DisplayName types.String `tfsdk:"display_name"`
	// Whether to enable PG native password login on all endpoints in this
	// project.
	EnablePgNativeLogin types.Bool `tfsdk:"enable_pg_native_login"`
	// The effective number of seconds to retain the shared history for point in
	// time recovery.
	HistoryRetentionDuration timetypes.GoDuration `tfsdk:"history_retention_duration"`
	// The email of the project owner.
	Owner types.String `tfsdk:"owner"`
	// The effective major Postgres version number.
	PgVersion types.Int64 `tfsdk:"pg_version"`
	// The project ID, which is the final segment of the project's resource
	// name.
	ProjectId types.String `tfsdk:"project_id"`
	// The current space occupied by the project in storage.
	SyntheticStorageSizeBytes types.Int64 `tfsdk:"synthetic_storage_size_bytes"`
}

func (to *ProjectStatus_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ProjectStatus_SdkV2) {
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
	if !from.DefaultEndpointSettings.IsNull() && !from.DefaultEndpointSettings.IsUnknown() {
		if toDefaultEndpointSettings, ok := to.GetDefaultEndpointSettings(ctx); ok {
			if fromDefaultEndpointSettings, ok := from.GetDefaultEndpointSettings(ctx); ok {
				// Recursively sync the fields of DefaultEndpointSettings
				toDefaultEndpointSettings.SyncFieldsDuringCreateOrUpdate(ctx, fromDefaultEndpointSettings)
				to.SetDefaultEndpointSettings(ctx, toDefaultEndpointSettings)
			}
		}
	}
}

func (to *ProjectStatus_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ProjectStatus_SdkV2) {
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
	if !from.DefaultEndpointSettings.IsNull() && !from.DefaultEndpointSettings.IsUnknown() {
		if toDefaultEndpointSettings, ok := to.GetDefaultEndpointSettings(ctx); ok {
			if fromDefaultEndpointSettings, ok := from.GetDefaultEndpointSettings(ctx); ok {
				toDefaultEndpointSettings.SyncFieldsDuringRead(ctx, fromDefaultEndpointSettings)
				to.SetDefaultEndpointSettings(ctx, toDefaultEndpointSettings)
			}
		}
	}
}

func (m ProjectStatus_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["branch_logical_size_limit_bytes"] = attrs["branch_logical_size_limit_bytes"].SetComputed()
	attrs["budget_policy_id"] = attrs["budget_policy_id"].SetComputed()
	attrs["compute_last_active_time"] = attrs["compute_last_active_time"].SetComputed()
	attrs["compute_policy_id"] = attrs["compute_policy_id"].SetComputed()
	attrs["custom_tags"] = attrs["custom_tags"].SetComputed()
	attrs["default_branch"] = attrs["default_branch"].SetComputed()
	attrs["default_endpoint_settings"] = attrs["default_endpoint_settings"].SetComputed()
	attrs["default_endpoint_settings"] = attrs["default_endpoint_settings"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["display_name"] = attrs["display_name"].SetComputed()
	attrs["enable_pg_native_login"] = attrs["enable_pg_native_login"].SetComputed()
	attrs["history_retention_duration"] = attrs["history_retention_duration"].SetComputed()
	attrs["owner"] = attrs["owner"].SetComputed()
	attrs["pg_version"] = attrs["pg_version"].SetComputed()
	attrs["project_id"] = attrs["project_id"].SetComputed()
	attrs["synthetic_storage_size_bytes"] = attrs["synthetic_storage_size_bytes"].SetComputed()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ProjectStatus.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ProjectStatus_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"custom_tags":               reflect.TypeFor[ProjectCustomTag_SdkV2](),
		"default_endpoint_settings": reflect.TypeFor[ProjectDefaultEndpointSettings_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ProjectStatus_SdkV2
// only implements ToObjectValue() and Type().
func (m ProjectStatus_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"branch_logical_size_limit_bytes": m.BranchLogicalSizeLimitBytes,
			"budget_policy_id":                m.BudgetPolicyId,
			"compute_last_active_time":        m.ComputeLastActiveTime,
			"compute_policy_id":               m.ComputePolicyId,
			"custom_tags":                     m.CustomTags,
			"default_branch":                  m.DefaultBranch,
			"default_endpoint_settings":       m.DefaultEndpointSettings,
			"display_name":                    m.DisplayName,
			"enable_pg_native_login":          m.EnablePgNativeLogin,
			"history_retention_duration":      m.HistoryRetentionDuration,
			"owner":                           m.Owner,
			"pg_version":                      m.PgVersion,
			"project_id":                      m.ProjectId,
			"synthetic_storage_size_bytes":    m.SyntheticStorageSizeBytes,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ProjectStatus_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"branch_logical_size_limit_bytes": types.Int64Type,
			"budget_policy_id":                types.StringType,
			"compute_last_active_time":        timetypes.RFC3339{}.Type(ctx),
			"compute_policy_id":               types.StringType,
			"custom_tags": basetypes.ListType{
				ElemType: ProjectCustomTag_SdkV2{}.Type(ctx),
			},
			"default_branch": types.StringType,
			"default_endpoint_settings": basetypes.ListType{
				ElemType: ProjectDefaultEndpointSettings_SdkV2{}.Type(ctx),
			},
			"display_name":                 types.StringType,
			"enable_pg_native_login":       types.BoolType,
			"history_retention_duration":   timetypes.GoDuration{}.Type(ctx),
			"owner":                        types.StringType,
			"pg_version":                   types.Int64Type,
			"project_id":                   types.StringType,
			"synthetic_storage_size_bytes": types.Int64Type,
		},
	}
}

// GetCustomTags returns the value of the CustomTags field in ProjectStatus_SdkV2 as
// a slice of ProjectCustomTag_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *ProjectStatus_SdkV2) GetCustomTags(ctx context.Context) ([]ProjectCustomTag_SdkV2, bool) {
	if m.CustomTags.IsNull() || m.CustomTags.IsUnknown() {
		return nil, false
	}
	var v []ProjectCustomTag_SdkV2
	d := m.CustomTags.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetCustomTags sets the value of the CustomTags field in ProjectStatus_SdkV2.
func (m *ProjectStatus_SdkV2) SetCustomTags(ctx context.Context, v []ProjectCustomTag_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["custom_tags"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.CustomTags = types.ListValueMust(t, vs)
}

// GetDefaultEndpointSettings returns the value of the DefaultEndpointSettings field in ProjectStatus_SdkV2 as
// a ProjectDefaultEndpointSettings_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *ProjectStatus_SdkV2) GetDefaultEndpointSettings(ctx context.Context) (ProjectDefaultEndpointSettings_SdkV2, bool) {
	var e ProjectDefaultEndpointSettings_SdkV2
	if m.DefaultEndpointSettings.IsNull() || m.DefaultEndpointSettings.IsUnknown() {
		return e, false
	}
	var v []ProjectDefaultEndpointSettings_SdkV2
	d := m.DefaultEndpointSettings.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetDefaultEndpointSettings sets the value of the DefaultEndpointSettings field in ProjectStatus_SdkV2.
func (m *ProjectStatus_SdkV2) SetDefaultEndpointSettings(ctx context.Context, v ProjectDefaultEndpointSettings_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["default_endpoint_settings"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.DefaultEndpointSettings = types.ListValueMust(t, vs)
}

type RequestedClaims_SdkV2 struct {
	// The level of access that the credential grants on the listed resources.
	// READ_ONLY covers SELECT on each table, along with USE SCHEMA on its
	// schema and USE CATALOG on its catalog.
	PermissionSet types.String `tfsdk:"permission_set"`
	// The Unity Catalog tables that the permission set applies to.
	Resources types.List `tfsdk:"resources"`
}

func (to *RequestedClaims_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from RequestedClaims_SdkV2) {
	if !from.Resources.IsNull() && !from.Resources.IsUnknown() && to.Resources.IsNull() && len(from.Resources.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Resources, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Resources = from.Resources
	}
	if !from.Resources.IsNull() && !from.Resources.IsUnknown() {
		if toResources, ok := to.GetResources(ctx); ok {
			if fromResources, ok := from.GetResources(ctx); ok {
				// Recursively sync the fields of each Resources element by position.
				for i := range toResources {
					if i < len(fromResources) {
						toResources[i].SyncFieldsDuringCreateOrUpdate(ctx, fromResources[i])
					}
				}
				to.SetResources(ctx, toResources)
			}
		}
	}
}

func (to *RequestedClaims_SdkV2) SyncFieldsDuringRead(ctx context.Context, from RequestedClaims_SdkV2) {
	if !from.Resources.IsNull() && !from.Resources.IsUnknown() && to.Resources.IsNull() && len(from.Resources.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Resources, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Resources = from.Resources
	}
	if !from.Resources.IsNull() && !from.Resources.IsUnknown() {
		if toResources, ok := to.GetResources(ctx); ok {
			if fromResources, ok := from.GetResources(ctx); ok {
				for i := range toResources {
					if i < len(fromResources) {
						toResources[i].SyncFieldsDuringRead(ctx, fromResources[i])
					}
				}
				to.SetResources(ctx, toResources)
			}
		}
	}
}

func (m RequestedClaims_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["permission_set"] = attrs["permission_set"].SetOptional()
	attrs["resources"] = attrs["resources"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in RequestedClaims.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m RequestedClaims_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"resources": reflect.TypeFor[RequestedResource_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, RequestedClaims_SdkV2
// only implements ToObjectValue() and Type().
func (m RequestedClaims_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"permission_set": m.PermissionSet,
			"resources":      m.Resources,
		})
}

// Type implements basetypes.ObjectValuable.
func (m RequestedClaims_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"permission_set": types.StringType,
			"resources": basetypes.ListType{
				ElemType: RequestedResource_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetResources returns the value of the Resources field in RequestedClaims_SdkV2 as
// a slice of RequestedResource_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *RequestedClaims_SdkV2) GetResources(ctx context.Context) ([]RequestedResource_SdkV2, bool) {
	if m.Resources.IsNull() || m.Resources.IsUnknown() {
		return nil, false
	}
	var v []RequestedResource_SdkV2
	d := m.Resources.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetResources sets the value of the Resources field in RequestedClaims_SdkV2.
func (m *RequestedClaims_SdkV2) SetResources(ctx context.Context, v []RequestedResource_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["resources"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Resources = types.ListValueMust(t, vs)
}

type RequestedResource_SdkV2 struct {
	// The full three-level Unity Catalog name of the table, in the form
	// catalog.schema.table.
	TableName types.String `tfsdk:"table_name"`
}

func (to *RequestedResource_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from RequestedResource_SdkV2) {
}

func (to *RequestedResource_SdkV2) SyncFieldsDuringRead(ctx context.Context, from RequestedResource_SdkV2) {
}

func (m RequestedResource_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["table_name"] = attrs["table_name"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in RequestedResource.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m RequestedResource_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, RequestedResource_SdkV2
// only implements ToObjectValue() and Type().
func (m RequestedResource_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"table_name": m.TableName,
		})
}

// Type implements basetypes.ObjectValuable.
func (m RequestedResource_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"table_name": types.StringType,
		},
	}
}

// Request to reveal the current password for a password-authenticated Postgres
// role.
type RevealRolePasswordRequest_SdkV2 struct {
	// The full resource path of the role whose password should be revealed.
	// Format: projects/{project_id}/branches/{branch_id}/roles/{role_id}
	Name types.String `tfsdk:"-"`
}

func (to *RevealRolePasswordRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from RevealRolePasswordRequest_SdkV2) {
}

func (to *RevealRolePasswordRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from RevealRolePasswordRequest_SdkV2) {
}

func (m RevealRolePasswordRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["name"] = attrs["name"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in RevealRolePasswordRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m RevealRolePasswordRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, RevealRolePasswordRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m RevealRolePasswordRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"name": m.Name,
		})
}

// Type implements basetypes.ObjectValuable.
func (m RevealRolePasswordRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"name": types.StringType,
		},
	}
}

// Response containing the password for a password-authenticated Postgres role.
type RevealRolePasswordResponse_SdkV2 struct {
	// The current password for the Postgres role.
	Password types.String `tfsdk:"password"`
}

func (to *RevealRolePasswordResponse_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from RevealRolePasswordResponse_SdkV2) {
}

func (to *RevealRolePasswordResponse_SdkV2) SyncFieldsDuringRead(ctx context.Context, from RevealRolePasswordResponse_SdkV2) {
}

func (m RevealRolePasswordResponse_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["password"] = attrs["password"].SetComputed()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in RevealRolePasswordResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m RevealRolePasswordResponse_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, RevealRolePasswordResponse_SdkV2
// only implements ToObjectValue() and Type().
func (m RevealRolePasswordResponse_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"password": m.Password,
		})
}

// Type implements basetypes.ObjectValuable.
func (m RevealRolePasswordResponse_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"password": types.StringType,
		},
	}
}

// Role represents a Postgres role within a Branch.
type Role_SdkV2 struct {
	// A timestamp indicating when the role was created.
	CreateTime timetypes.RFC3339 `tfsdk:"create_time"`
	// Output only. The full resource path of the role. Format:
	// projects/{project_id}/branches/{branch_id}/roles/{role_id}
	Name types.String `tfsdk:"name"`
	// The Branch where this Role exists. Format:
	// projects/{project_id}/branches/{branch_id}
	Parent types.String `tfsdk:"parent"`
	// The part of the name, chosen by the user when the resource was created.
	RoleId types.String `tfsdk:"role_id"`
	// The spec contains the role configuration, including identity type,
	// authentication method, and role attributes.
	//
	// Read the resource's current values from `status`, rather than `spec`.
	// `spec` tracks field ownership for infrastructure-as-code tools and may
	// omit unmanaged fields.
	Spec types.List `tfsdk:"spec"`
	// Current status of the role, including its identity type, authentication
	// method, and role attributes.
	Status types.List `tfsdk:"status"`
	// A timestamp indicating when the role was last updated.
	UpdateTime timetypes.RFC3339 `tfsdk:"update_time"`
}

func (to *Role_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from Role_SdkV2) {
	if !from.Spec.IsNull() && !from.Spec.IsUnknown() {
		if toSpec, ok := to.GetSpec(ctx); ok {
			if fromSpec, ok := from.GetSpec(ctx); ok {
				// Recursively sync the fields of Spec
				toSpec.SyncFieldsDuringCreateOrUpdate(ctx, fromSpec)
				to.SetSpec(ctx, toSpec)
			}
		}
	}
	if !from.Status.IsNull() && !from.Status.IsUnknown() {
		if toStatus, ok := to.GetStatus(ctx); ok {
			if fromStatus, ok := from.GetStatus(ctx); ok {
				// Recursively sync the fields of Status
				toStatus.SyncFieldsDuringCreateOrUpdate(ctx, fromStatus)
				to.SetStatus(ctx, toStatus)
			}
		}
	}
}

func (to *Role_SdkV2) SyncFieldsDuringRead(ctx context.Context, from Role_SdkV2) {
	if !from.Spec.IsNull() && !from.Spec.IsUnknown() {
		if toSpec, ok := to.GetSpec(ctx); ok {
			if fromSpec, ok := from.GetSpec(ctx); ok {
				toSpec.SyncFieldsDuringRead(ctx, fromSpec)
				to.SetSpec(ctx, toSpec)
			}
		}
	}
	if !from.Status.IsNull() && !from.Status.IsUnknown() {
		if toStatus, ok := to.GetStatus(ctx); ok {
			if fromStatus, ok := from.GetStatus(ctx); ok {
				toStatus.SyncFieldsDuringRead(ctx, fromStatus)
				to.SetStatus(ctx, toStatus)
			}
		}
	}
}

func (m Role_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["create_time"] = attrs["create_time"].SetComputed()
	attrs["name"] = attrs["name"].SetOptional()
	attrs["parent"] = attrs["parent"].SetComputed()
	attrs["role_id"] = attrs["role_id"].SetComputed()
	attrs["spec"] = attrs["spec"].SetOptional()
	attrs["spec"] = attrs["spec"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["status"] = attrs["status"].SetComputed()
	attrs["status"] = attrs["status"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["update_time"] = attrs["update_time"].SetComputed()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in Role.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m Role_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"spec":   reflect.TypeFor[RoleRoleSpec_SdkV2](),
		"status": reflect.TypeFor[RoleRoleStatus_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, Role_SdkV2
// only implements ToObjectValue() and Type().
func (m Role_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"create_time": m.CreateTime,
			"name":        m.Name,
			"parent":      m.Parent,
			"role_id":     m.RoleId,
			"spec":        m.Spec,
			"status":      m.Status,
			"update_time": m.UpdateTime,
		})
}

// Type implements basetypes.ObjectValuable.
func (m Role_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"create_time": timetypes.RFC3339{}.Type(ctx),
			"name":        types.StringType,
			"parent":      types.StringType,
			"role_id":     types.StringType,
			"spec": basetypes.ListType{
				ElemType: RoleRoleSpec_SdkV2{}.Type(ctx),
			},
			"status": basetypes.ListType{
				ElemType: RoleRoleStatus_SdkV2{}.Type(ctx),
			},
			"update_time": timetypes.RFC3339{}.Type(ctx),
		},
	}
}

// GetSpec returns the value of the Spec field in Role_SdkV2 as
// a RoleRoleSpec_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *Role_SdkV2) GetSpec(ctx context.Context) (RoleRoleSpec_SdkV2, bool) {
	var e RoleRoleSpec_SdkV2
	if m.Spec.IsNull() || m.Spec.IsUnknown() {
		return e, false
	}
	var v []RoleRoleSpec_SdkV2
	d := m.Spec.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetSpec sets the value of the Spec field in Role_SdkV2.
func (m *Role_SdkV2) SetSpec(ctx context.Context, v RoleRoleSpec_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["spec"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Spec = types.ListValueMust(t, vs)
}

// GetStatus returns the value of the Status field in Role_SdkV2 as
// a RoleRoleStatus_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *Role_SdkV2) GetStatus(ctx context.Context) (RoleRoleStatus_SdkV2, bool) {
	var e RoleRoleStatus_SdkV2
	if m.Status.IsNull() || m.Status.IsUnknown() {
		return e, false
	}
	var v []RoleRoleStatus_SdkV2
	d := m.Status.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetStatus sets the value of the Status field in Role_SdkV2.
func (m *Role_SdkV2) SetStatus(ctx context.Context, v RoleRoleStatus_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["status"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Status = types.ListValueMust(t, vs)
}

// Attributes that can be granted to a Postgres role. We are only implementing a
// subset for now, see xref:
// https://www.postgresql.org/docs/16/sql-createrole.html The values follow
// Postgres keyword naming e.g. CREATEDB, BYPASSRLS, etc. which is why they
// don't include typical underscores between words.
type RoleAttributes_SdkV2 struct {
	// Whether the role bypasses every row-level security policy (the Postgres
	// BYPASSRLS attribute).
	Bypassrls types.Bool `tfsdk:"bypassrls"`
	// Whether the role can create databases (the Postgres CREATEDB attribute).
	Createdb types.Bool `tfsdk:"createdb"`
	// Whether the role can create, alter and drop other roles (the Postgres
	// CREATEROLE attribute).
	Createrole types.Bool `tfsdk:"createrole"`
}

func (to *RoleAttributes_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from RoleAttributes_SdkV2) {
}

func (to *RoleAttributes_SdkV2) SyncFieldsDuringRead(ctx context.Context, from RoleAttributes_SdkV2) {
}

func (m RoleAttributes_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["bypassrls"] = attrs["bypassrls"].SetOptional()
	attrs["createdb"] = attrs["createdb"].SetOptional()
	attrs["createrole"] = attrs["createrole"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in RoleAttributes.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m RoleAttributes_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, RoleAttributes_SdkV2
// only implements ToObjectValue() and Type().
func (m RoleAttributes_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"bypassrls":  m.Bypassrls,
			"createdb":   m.Createdb,
			"createrole": m.Createrole,
		})
}

// Type implements basetypes.ObjectValuable.
func (m RoleAttributes_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"bypassrls":  types.BoolType,
			"createdb":   types.BoolType,
			"createrole": types.BoolType,
		},
	}
}

type RoleOperationMetadata_SdkV2 struct {
}

func (to *RoleOperationMetadata_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from RoleOperationMetadata_SdkV2) {
}

func (to *RoleOperationMetadata_SdkV2) SyncFieldsDuringRead(ctx context.Context, from RoleOperationMetadata_SdkV2) {
}

func (m RoleOperationMetadata_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in RoleOperationMetadata.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m RoleOperationMetadata_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, RoleOperationMetadata_SdkV2
// only implements ToObjectValue() and Type().
func (m RoleOperationMetadata_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{})
}

// Type implements basetypes.ObjectValuable.
func (m RoleOperationMetadata_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{},
	}
}

type RoleRoleSpec_SdkV2 struct {
	// The Postgres role attributes to grant to the role.
	Attributes types.List `tfsdk:"attributes"`
	// Controls how the Postgres role authenticates when a client opens a
	// database connection. Supported values:
	//
	// * LAKEBASE_OAUTH_V1: the role authenticates by presenting a Databricks
	// OAuth access token derived from the backing managed identity (the
	// Databricks user, service principal, or group named by the role's
	// `postgres_role`). No static password exists for roles using this method.
	// * PG_PASSWORD_SCRAM_SHA_256: the role authenticates with a Postgres
	// password verified server-side using the SCRAM-SHA-256 mechanism. Lakebase
	// generates a password for the role.
	//
	// NO_LOGIN is not currently supported for Role creation.
	//
	// If auth_method is left unspecified, a meaningful authentication method is
	// derived from the identity_type: * For the managed identities, OAUTH is
	// used. * For the regular postgres roles, authentication based on postgres
	// passwords is used.
	//
	// NOTE: for the Databricks identity type GROUP, LAKEBASE_OAUTH_V1 is the
	// default auth method (group can login as well).
	//
	// This value cannot be changed after creation.
	AuthMethod types.String `tfsdk:"auth_method"`
	// The type of Databricks identity that backs the role. Leave unset to
	// create a native Postgres role that is not associated with a Databricks
	// identity. When specifying a managed-identity, the chosen postgres_role
	// must be a valid:
	//
	// * application ID for SERVICE_PRINCIPAL * user email for USER * group name
	// for GROUP
	//
	// This value cannot be changed after creation.
	IdentityType types.String `tfsdk:"identity_type"`
	// An enum value for a standard role that this role is a member of. When
	// selected in update_mask, this field replaces all existing memberships. An
	// empty or omitted list clears all memberships, including
	// DATABRICKS_SUPERUSER.
	MembershipRoles types.List `tfsdk:"membership_roles"`
	// The name of the Postgres role.
	//
	// This expects a valid Postgres identifier as specified in the link below.
	// https://www.postgresql.org/docs/current/sql-syntax-lexical.html#SQL-SYNTAX-IDENTIFIERS
	//
	// Required when creating the Role.
	//
	// If you wish to create a Postgres Role backed by a managed Databricks
	// identity, then postgres_role must be one of the following:
	//
	// 1. user email for IdentityType.USER 2. app ID for
	// IdentityType.SERVICE_PRINCIPAL 3. group name for IdentityType.GROUP
	//
	// This value cannot be changed after creation.
	PostgresRole types.String `tfsdk:"postgres_role"`
}

func (to *RoleRoleSpec_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from RoleRoleSpec_SdkV2) {
	if !from.Attributes.IsNull() && !from.Attributes.IsUnknown() {
		if toAttributes, ok := to.GetAttributes(ctx); ok {
			if fromAttributes, ok := from.GetAttributes(ctx); ok {
				// Recursively sync the fields of Attributes
				toAttributes.SyncFieldsDuringCreateOrUpdate(ctx, fromAttributes)
				to.SetAttributes(ctx, toAttributes)
			}
		}
	}
	if !from.AuthMethod.IsUnknown() && !from.AuthMethod.IsNull() {
		// AuthMethod is an input only field and not returned by the service, so we keep the value from the prior state.
		to.AuthMethod = from.AuthMethod
	}
	if !from.IdentityType.IsUnknown() && !from.IdentityType.IsNull() {
		// IdentityType is an input only field and not returned by the service, so we keep the value from the prior state.
		to.IdentityType = from.IdentityType
	}
	if !from.MembershipRoles.IsNull() && !from.MembershipRoles.IsUnknown() && to.MembershipRoles.IsNull() && len(from.MembershipRoles.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for MembershipRoles, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.MembershipRoles = from.MembershipRoles
	}
	if !from.PostgresRole.IsUnknown() && !from.PostgresRole.IsNull() {
		// PostgresRole is an input only field and not returned by the service, so we keep the value from the prior state.
		to.PostgresRole = from.PostgresRole
	}
}

func (to *RoleRoleSpec_SdkV2) SyncFieldsDuringRead(ctx context.Context, from RoleRoleSpec_SdkV2) {
	if !from.Attributes.IsNull() && !from.Attributes.IsUnknown() {
		if toAttributes, ok := to.GetAttributes(ctx); ok {
			if fromAttributes, ok := from.GetAttributes(ctx); ok {
				toAttributes.SyncFieldsDuringRead(ctx, fromAttributes)
				to.SetAttributes(ctx, toAttributes)
			}
		}
	}
	if !from.AuthMethod.IsUnknown() && !from.AuthMethod.IsNull() {
		// AuthMethod is an input only field and not returned by the service, so we keep the value from the prior state.
		to.AuthMethod = from.AuthMethod
	}
	if !from.IdentityType.IsUnknown() && !from.IdentityType.IsNull() {
		// IdentityType is an input only field and not returned by the service, so we keep the value from the prior state.
		to.IdentityType = from.IdentityType
	}
	if !from.MembershipRoles.IsNull() && !from.MembershipRoles.IsUnknown() && to.MembershipRoles.IsNull() && len(from.MembershipRoles.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for MembershipRoles, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.MembershipRoles = from.MembershipRoles
	}
	if !from.PostgresRole.IsUnknown() && !from.PostgresRole.IsNull() {
		// PostgresRole is an input only field and not returned by the service, so we keep the value from the prior state.
		to.PostgresRole = from.PostgresRole
	}
}

func (m RoleRoleSpec_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["attributes"] = attrs["attributes"].SetOptional()
	attrs["attributes"] = attrs["attributes"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["auth_method"] = attrs["auth_method"].SetOptional()
	attrs["auth_method"] = attrs["auth_method"].SetComputed()
	attrs["auth_method"] = attrs["auth_method"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.UseStateForUnknown()).(tfschema.AttributeBuilder)
	attrs["identity_type"] = attrs["identity_type"].SetOptional()
	attrs["identity_type"] = attrs["identity_type"].SetComputed()
	attrs["identity_type"] = attrs["identity_type"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.UseStateForUnknown()).(tfschema.AttributeBuilder)
	attrs["membership_roles"] = attrs["membership_roles"].SetOptional()
	attrs["postgres_role"] = attrs["postgres_role"].SetOptional()
	attrs["postgres_role"] = attrs["postgres_role"].SetComputed()
	attrs["postgres_role"] = attrs["postgres_role"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.UseStateForUnknown()).(tfschema.AttributeBuilder)

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in RoleRoleSpec.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m RoleRoleSpec_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"attributes":       reflect.TypeFor[RoleAttributes_SdkV2](),
		"membership_roles": reflect.TypeFor[types.String](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, RoleRoleSpec_SdkV2
// only implements ToObjectValue() and Type().
func (m RoleRoleSpec_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"attributes":       m.Attributes,
			"auth_method":      m.AuthMethod,
			"identity_type":    m.IdentityType,
			"membership_roles": m.MembershipRoles,
			"postgres_role":    m.PostgresRole,
		})
}

// Type implements basetypes.ObjectValuable.
func (m RoleRoleSpec_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"attributes": basetypes.ListType{
				ElemType: RoleAttributes_SdkV2{}.Type(ctx),
			},
			"auth_method":   types.StringType,
			"identity_type": types.StringType,
			"membership_roles": basetypes.ListType{
				ElemType: types.StringType,
			},
			"postgres_role": types.StringType,
		},
	}
}

// GetAttributes returns the value of the Attributes field in RoleRoleSpec_SdkV2 as
// a RoleAttributes_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *RoleRoleSpec_SdkV2) GetAttributes(ctx context.Context) (RoleAttributes_SdkV2, bool) {
	var e RoleAttributes_SdkV2
	if m.Attributes.IsNull() || m.Attributes.IsUnknown() {
		return e, false
	}
	var v []RoleAttributes_SdkV2
	d := m.Attributes.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetAttributes sets the value of the Attributes field in RoleRoleSpec_SdkV2.
func (m *RoleRoleSpec_SdkV2) SetAttributes(ctx context.Context, v RoleAttributes_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["attributes"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Attributes = types.ListValueMust(t, vs)
}

// GetMembershipRoles returns the value of the MembershipRoles field in RoleRoleSpec_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *RoleRoleSpec_SdkV2) GetMembershipRoles(ctx context.Context) ([]types.String, bool) {
	if m.MembershipRoles.IsNull() || m.MembershipRoles.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.MembershipRoles.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetMembershipRoles sets the value of the MembershipRoles field in RoleRoleSpec_SdkV2.
func (m *RoleRoleSpec_SdkV2) SetMembershipRoles(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["membership_roles"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.MembershipRoles = types.ListValueMust(t, vs)
}

type RoleRoleStatus_SdkV2 struct {
	// The Postgres role attributes currently granted to the role.
	Attributes types.List `tfsdk:"attributes"`
	// How the role authenticates when it connects to Postgres.
	AuthMethod types.String `tfsdk:"auth_method"`
	// The type of Databricks identity that backs the role, if any.
	IdentityType types.String `tfsdk:"identity_type"`
	// The standard roles that the role is currently a member of.
	MembershipRoles types.List `tfsdk:"membership_roles"`
	// The name of the Postgres role.
	PostgresRole types.String `tfsdk:"postgres_role"`
	// Part of the resource name.
	RoleId types.String `tfsdk:"role_id"`
}

func (to *RoleRoleStatus_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from RoleRoleStatus_SdkV2) {
	if !from.Attributes.IsNull() && !from.Attributes.IsUnknown() {
		if toAttributes, ok := to.GetAttributes(ctx); ok {
			if fromAttributes, ok := from.GetAttributes(ctx); ok {
				// Recursively sync the fields of Attributes
				toAttributes.SyncFieldsDuringCreateOrUpdate(ctx, fromAttributes)
				to.SetAttributes(ctx, toAttributes)
			}
		}
	}
	if !from.MembershipRoles.IsNull() && !from.MembershipRoles.IsUnknown() && to.MembershipRoles.IsNull() && len(from.MembershipRoles.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for MembershipRoles, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.MembershipRoles = from.MembershipRoles
	}
}

func (to *RoleRoleStatus_SdkV2) SyncFieldsDuringRead(ctx context.Context, from RoleRoleStatus_SdkV2) {
	if !from.Attributes.IsNull() && !from.Attributes.IsUnknown() {
		if toAttributes, ok := to.GetAttributes(ctx); ok {
			if fromAttributes, ok := from.GetAttributes(ctx); ok {
				toAttributes.SyncFieldsDuringRead(ctx, fromAttributes)
				to.SetAttributes(ctx, toAttributes)
			}
		}
	}
	if !from.MembershipRoles.IsNull() && !from.MembershipRoles.IsUnknown() && to.MembershipRoles.IsNull() && len(from.MembershipRoles.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for MembershipRoles, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.MembershipRoles = from.MembershipRoles
	}
}

func (m RoleRoleStatus_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["attributes"] = attrs["attributes"].SetOptional()
	attrs["attributes"] = attrs["attributes"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["auth_method"] = attrs["auth_method"].SetOptional()
	attrs["identity_type"] = attrs["identity_type"].SetOptional()
	attrs["membership_roles"] = attrs["membership_roles"].SetOptional()
	attrs["postgres_role"] = attrs["postgres_role"].SetOptional()
	attrs["role_id"] = attrs["role_id"].SetComputed()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in RoleRoleStatus.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m RoleRoleStatus_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"attributes":       reflect.TypeFor[RoleAttributes_SdkV2](),
		"membership_roles": reflect.TypeFor[types.String](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, RoleRoleStatus_SdkV2
// only implements ToObjectValue() and Type().
func (m RoleRoleStatus_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"attributes":       m.Attributes,
			"auth_method":      m.AuthMethod,
			"identity_type":    m.IdentityType,
			"membership_roles": m.MembershipRoles,
			"postgres_role":    m.PostgresRole,
			"role_id":          m.RoleId,
		})
}

// Type implements basetypes.ObjectValuable.
func (m RoleRoleStatus_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"attributes": basetypes.ListType{
				ElemType: RoleAttributes_SdkV2{}.Type(ctx),
			},
			"auth_method":   types.StringType,
			"identity_type": types.StringType,
			"membership_roles": basetypes.ListType{
				ElemType: types.StringType,
			},
			"postgres_role": types.StringType,
			"role_id":       types.StringType,
		},
	}
}

// GetAttributes returns the value of the Attributes field in RoleRoleStatus_SdkV2 as
// a RoleAttributes_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *RoleRoleStatus_SdkV2) GetAttributes(ctx context.Context) (RoleAttributes_SdkV2, bool) {
	var e RoleAttributes_SdkV2
	if m.Attributes.IsNull() || m.Attributes.IsUnknown() {
		return e, false
	}
	var v []RoleAttributes_SdkV2
	d := m.Attributes.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetAttributes sets the value of the Attributes field in RoleRoleStatus_SdkV2.
func (m *RoleRoleStatus_SdkV2) SetAttributes(ctx context.Context, v RoleAttributes_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["attributes"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Attributes = types.ListValueMust(t, vs)
}

// GetMembershipRoles returns the value of the MembershipRoles field in RoleRoleStatus_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *RoleRoleStatus_SdkV2) GetMembershipRoles(ctx context.Context) ([]types.String, bool) {
	if m.MembershipRoles.IsNull() || m.MembershipRoles.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.MembershipRoles.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetMembershipRoles sets the value of the MembershipRoles field in RoleRoleStatus_SdkV2.
func (m *RoleRoleStatus_SdkV2) SetMembershipRoles(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["membership_roles"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.MembershipRoles = types.ListValueMust(t, vs)
}

// One cadence at which automatic snapshots are taken.
type ScheduleCadence_SdkV2 struct {
	// Take a snapshot once per day.
	DailySchedule types.List `tfsdk:"daily_schedule"`
	// Take a snapshot once per month.
	MonthlySchedule types.List `tfsdk:"monthly_schedule"`
	// How long snapshots from this cadence are kept before automatic deletion.
	// The retention must be between 1 hour and 35 days. It is applied when a
	// snapshot is taken and is not retroactive, so changing it affects only
	// later snapshots.
	Retention timetypes.GoDuration `tfsdk:"retention"`
	// Take a snapshot once per week.
	WeeklySchedule types.List `tfsdk:"weekly_schedule"`
}

func (to *ScheduleCadence_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ScheduleCadence_SdkV2) {
	if !from.DailySchedule.IsNull() && !from.DailySchedule.IsUnknown() {
		if toDailySchedule, ok := to.GetDailySchedule(ctx); ok {
			if fromDailySchedule, ok := from.GetDailySchedule(ctx); ok {
				// Recursively sync the fields of DailySchedule
				toDailySchedule.SyncFieldsDuringCreateOrUpdate(ctx, fromDailySchedule)
				to.SetDailySchedule(ctx, toDailySchedule)
			}
		}
	}
	if !from.MonthlySchedule.IsNull() && !from.MonthlySchedule.IsUnknown() {
		if toMonthlySchedule, ok := to.GetMonthlySchedule(ctx); ok {
			if fromMonthlySchedule, ok := from.GetMonthlySchedule(ctx); ok {
				// Recursively sync the fields of MonthlySchedule
				toMonthlySchedule.SyncFieldsDuringCreateOrUpdate(ctx, fromMonthlySchedule)
				to.SetMonthlySchedule(ctx, toMonthlySchedule)
			}
		}
	}
	if !from.WeeklySchedule.IsNull() && !from.WeeklySchedule.IsUnknown() {
		if toWeeklySchedule, ok := to.GetWeeklySchedule(ctx); ok {
			if fromWeeklySchedule, ok := from.GetWeeklySchedule(ctx); ok {
				// Recursively sync the fields of WeeklySchedule
				toWeeklySchedule.SyncFieldsDuringCreateOrUpdate(ctx, fromWeeklySchedule)
				to.SetWeeklySchedule(ctx, toWeeklySchedule)
			}
		}
	}
}

func (to *ScheduleCadence_SdkV2) SyncFieldsDuringRead(ctx context.Context, from ScheduleCadence_SdkV2) {
	if !from.DailySchedule.IsNull() && !from.DailySchedule.IsUnknown() {
		if toDailySchedule, ok := to.GetDailySchedule(ctx); ok {
			if fromDailySchedule, ok := from.GetDailySchedule(ctx); ok {
				toDailySchedule.SyncFieldsDuringRead(ctx, fromDailySchedule)
				to.SetDailySchedule(ctx, toDailySchedule)
			}
		}
	}
	if !from.MonthlySchedule.IsNull() && !from.MonthlySchedule.IsUnknown() {
		if toMonthlySchedule, ok := to.GetMonthlySchedule(ctx); ok {
			if fromMonthlySchedule, ok := from.GetMonthlySchedule(ctx); ok {
				toMonthlySchedule.SyncFieldsDuringRead(ctx, fromMonthlySchedule)
				to.SetMonthlySchedule(ctx, toMonthlySchedule)
			}
		}
	}
	if !from.WeeklySchedule.IsNull() && !from.WeeklySchedule.IsUnknown() {
		if toWeeklySchedule, ok := to.GetWeeklySchedule(ctx); ok {
			if fromWeeklySchedule, ok := from.GetWeeklySchedule(ctx); ok {
				toWeeklySchedule.SyncFieldsDuringRead(ctx, fromWeeklySchedule)
				to.SetWeeklySchedule(ctx, toWeeklySchedule)
			}
		}
	}
}

func (m ScheduleCadence_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["daily_schedule"] = attrs["daily_schedule"].SetOptional()
	attrs["daily_schedule"] = attrs["daily_schedule"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["monthly_schedule"] = attrs["monthly_schedule"].SetOptional()
	attrs["monthly_schedule"] = attrs["monthly_schedule"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["retention"] = attrs["retention"].SetRequired()
	attrs["weekly_schedule"] = attrs["weekly_schedule"].SetOptional()
	attrs["weekly_schedule"] = attrs["weekly_schedule"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ScheduleCadence.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ScheduleCadence_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"daily_schedule":   reflect.TypeFor[DailySchedule_SdkV2](),
		"monthly_schedule": reflect.TypeFor[MonthlySchedule_SdkV2](),
		"weekly_schedule":  reflect.TypeFor[WeeklySchedule_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ScheduleCadence_SdkV2
// only implements ToObjectValue() and Type().
func (m ScheduleCadence_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"daily_schedule":   m.DailySchedule,
			"monthly_schedule": m.MonthlySchedule,
			"retention":        m.Retention,
			"weekly_schedule":  m.WeeklySchedule,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ScheduleCadence_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"daily_schedule": basetypes.ListType{
				ElemType: DailySchedule_SdkV2{}.Type(ctx),
			},
			"monthly_schedule": basetypes.ListType{
				ElemType: MonthlySchedule_SdkV2{}.Type(ctx),
			},
			"retention": timetypes.GoDuration{}.Type(ctx),
			"weekly_schedule": basetypes.ListType{
				ElemType: WeeklySchedule_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetDailySchedule returns the value of the DailySchedule field in ScheduleCadence_SdkV2 as
// a DailySchedule_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *ScheduleCadence_SdkV2) GetDailySchedule(ctx context.Context) (DailySchedule_SdkV2, bool) {
	var e DailySchedule_SdkV2
	if m.DailySchedule.IsNull() || m.DailySchedule.IsUnknown() {
		return e, false
	}
	var v []DailySchedule_SdkV2
	d := m.DailySchedule.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetDailySchedule sets the value of the DailySchedule field in ScheduleCadence_SdkV2.
func (m *ScheduleCadence_SdkV2) SetDailySchedule(ctx context.Context, v DailySchedule_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["daily_schedule"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.DailySchedule = types.ListValueMust(t, vs)
}

// GetMonthlySchedule returns the value of the MonthlySchedule field in ScheduleCadence_SdkV2 as
// a MonthlySchedule_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *ScheduleCadence_SdkV2) GetMonthlySchedule(ctx context.Context) (MonthlySchedule_SdkV2, bool) {
	var e MonthlySchedule_SdkV2
	if m.MonthlySchedule.IsNull() || m.MonthlySchedule.IsUnknown() {
		return e, false
	}
	var v []MonthlySchedule_SdkV2
	d := m.MonthlySchedule.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetMonthlySchedule sets the value of the MonthlySchedule field in ScheduleCadence_SdkV2.
func (m *ScheduleCadence_SdkV2) SetMonthlySchedule(ctx context.Context, v MonthlySchedule_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["monthly_schedule"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.MonthlySchedule = types.ListValueMust(t, vs)
}

// GetWeeklySchedule returns the value of the WeeklySchedule field in ScheduleCadence_SdkV2 as
// a WeeklySchedule_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *ScheduleCadence_SdkV2) GetWeeklySchedule(ctx context.Context) (WeeklySchedule_SdkV2, bool) {
	var e WeeklySchedule_SdkV2
	if m.WeeklySchedule.IsNull() || m.WeeklySchedule.IsUnknown() {
		return e, false
	}
	var v []WeeklySchedule_SdkV2
	d := m.WeeklySchedule.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetWeeklySchedule sets the value of the WeeklySchedule field in ScheduleCadence_SdkV2.
func (m *ScheduleCadence_SdkV2) SetWeeklySchedule(ctx context.Context, v WeeklySchedule_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["weekly_schedule"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.WeeklySchedule = types.ListValueMust(t, vs)
}

// An immutable, point-in-time copy of a branch's data within a project. It
// remains available after the source branch is deleted. To restore a snapshot,
// create a new branch with `spec.source_snapshot` set to the snapshot's
// resource name. For an overview, see
// https://docs.databricks.com/aws/en/oltp/projects/snapshots.
type Snapshot_SdkV2 struct {
	// When the snapshot was created.
	CreateTime timetypes.RFC3339 `tfsdk:"create_time"`
	// The resource name of the snapshot. Format:
	// projects/{project_id}/snapshots/{snapshot_id}
	Name types.String `tfsdk:"name"`
	// The user-chosen ID; the final segment of `name`.
	SnapshotId types.String `tfsdk:"snapshot_id"`
	// Client-provided configuration of the snapshot. When you create a
	// snapshot, set exactly one of `expire_time`, `ttl`, or `no_expiry`.
	Spec types.List `tfsdk:"spec"`
	// Server-observed state of the snapshot.
	Status types.List `tfsdk:"status"`
	// Unique system-generated ID for the snapshot.
	Uid types.String `tfsdk:"uid"`
}

func (to *Snapshot_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from Snapshot_SdkV2) {
	if !from.Spec.IsNull() && !from.Spec.IsUnknown() {
		if toSpec, ok := to.GetSpec(ctx); ok {
			if fromSpec, ok := from.GetSpec(ctx); ok {
				// Recursively sync the fields of Spec
				toSpec.SyncFieldsDuringCreateOrUpdate(ctx, fromSpec)
				to.SetSpec(ctx, toSpec)
			}
		}
	}
	if !from.Status.IsNull() && !from.Status.IsUnknown() {
		if toStatus, ok := to.GetStatus(ctx); ok {
			if fromStatus, ok := from.GetStatus(ctx); ok {
				// Recursively sync the fields of Status
				toStatus.SyncFieldsDuringCreateOrUpdate(ctx, fromStatus)
				to.SetStatus(ctx, toStatus)
			}
		}
	}
}

func (to *Snapshot_SdkV2) SyncFieldsDuringRead(ctx context.Context, from Snapshot_SdkV2) {
	if !from.Spec.IsNull() && !from.Spec.IsUnknown() {
		if toSpec, ok := to.GetSpec(ctx); ok {
			if fromSpec, ok := from.GetSpec(ctx); ok {
				toSpec.SyncFieldsDuringRead(ctx, fromSpec)
				to.SetSpec(ctx, toSpec)
			}
		}
	}
	if !from.Status.IsNull() && !from.Status.IsUnknown() {
		if toStatus, ok := to.GetStatus(ctx); ok {
			if fromStatus, ok := from.GetStatus(ctx); ok {
				toStatus.SyncFieldsDuringRead(ctx, fromStatus)
				to.SetStatus(ctx, toStatus)
			}
		}
	}
}

func (m Snapshot_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["create_time"] = attrs["create_time"].SetComputed()
	attrs["name"] = attrs["name"].SetOptional()
	attrs["snapshot_id"] = attrs["snapshot_id"].SetComputed()
	attrs["spec"] = attrs["spec"].SetOptional()
	attrs["spec"] = attrs["spec"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["status"] = attrs["status"].SetComputed()
	attrs["status"] = attrs["status"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["uid"] = attrs["uid"].SetComputed()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in Snapshot.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m Snapshot_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"spec":   reflect.TypeFor[SnapshotSpec_SdkV2](),
		"status": reflect.TypeFor[SnapshotStatus_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, Snapshot_SdkV2
// only implements ToObjectValue() and Type().
func (m Snapshot_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"create_time": m.CreateTime,
			"name":        m.Name,
			"snapshot_id": m.SnapshotId,
			"spec":        m.Spec,
			"status":      m.Status,
			"uid":         m.Uid,
		})
}

// Type implements basetypes.ObjectValuable.
func (m Snapshot_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"create_time": timetypes.RFC3339{}.Type(ctx),
			"name":        types.StringType,
			"snapshot_id": types.StringType,
			"spec": basetypes.ListType{
				ElemType: SnapshotSpec_SdkV2{}.Type(ctx),
			},
			"status": basetypes.ListType{
				ElemType: SnapshotStatus_SdkV2{}.Type(ctx),
			},
			"uid": types.StringType,
		},
	}
}

// GetSpec returns the value of the Spec field in Snapshot_SdkV2 as
// a SnapshotSpec_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *Snapshot_SdkV2) GetSpec(ctx context.Context) (SnapshotSpec_SdkV2, bool) {
	var e SnapshotSpec_SdkV2
	if m.Spec.IsNull() || m.Spec.IsUnknown() {
		return e, false
	}
	var v []SnapshotSpec_SdkV2
	d := m.Spec.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetSpec sets the value of the Spec field in Snapshot_SdkV2.
func (m *Snapshot_SdkV2) SetSpec(ctx context.Context, v SnapshotSpec_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["spec"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Spec = types.ListValueMust(t, vs)
}

// GetStatus returns the value of the Status field in Snapshot_SdkV2 as
// a SnapshotStatus_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *Snapshot_SdkV2) GetStatus(ctx context.Context) (SnapshotStatus_SdkV2, bool) {
	var e SnapshotStatus_SdkV2
	if m.Status.IsNull() || m.Status.IsUnknown() {
		return e, false
	}
	var v []SnapshotStatus_SdkV2
	d := m.Status.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetStatus sets the value of the Status field in Snapshot_SdkV2.
func (m *Snapshot_SdkV2) SetStatus(ctx context.Context, v SnapshotStatus_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["status"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Status = types.ListValueMust(t, vs)
}

// Metadata for the long-running snapshot Create and Delete operations.
type SnapshotOperationMetadata_SdkV2 struct {
}

func (to *SnapshotOperationMetadata_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from SnapshotOperationMetadata_SdkV2) {
}

func (to *SnapshotOperationMetadata_SdkV2) SyncFieldsDuringRead(ctx context.Context, from SnapshotOperationMetadata_SdkV2) {
}

func (m SnapshotOperationMetadata_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in SnapshotOperationMetadata.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m SnapshotOperationMetadata_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, SnapshotOperationMetadata_SdkV2
// only implements ToObjectValue() and Type().
func (m SnapshotOperationMetadata_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{})
}

// Type implements basetypes.ObjectValuable.
func (m SnapshotOperationMetadata_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{},
	}
}

// The automatic snapshot cadences for a branch. There is exactly one schedule
// per branch (singleton); it is configured in place, not created or deleted.
//
// Name: projects/{project_id}/branches/{branch_id}/snapshot-schedule
type SnapshotSchedule_SdkV2 struct {
	// The resource name of the branch's snapshot schedule. Format:
	// projects/{project_id}/branches/{branch_id}/snapshot-schedule
	Name types.String `tfsdk:"name"`
	// The cadences at which automatic snapshots are taken. Update replaces the
	// whole set; an empty set disables automatic snapshots. Order is not
	// significant. When several cadences fire together, one snapshot is taken,
	// retained for the longest of their retentions.
	Schedule types.Set `tfsdk:"schedule"`
}

func (to *SnapshotSchedule_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from SnapshotSchedule_SdkV2) {
	if !from.Schedule.IsNull() && !from.Schedule.IsUnknown() && to.Schedule.IsNull() && len(from.Schedule.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Schedule, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Schedule = from.Schedule
	}
}

func (to *SnapshotSchedule_SdkV2) SyncFieldsDuringRead(ctx context.Context, from SnapshotSchedule_SdkV2) {
	if !from.Schedule.IsNull() && !from.Schedule.IsUnknown() && to.Schedule.IsNull() && len(from.Schedule.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Schedule, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Schedule = from.Schedule
	}
}

func (m SnapshotSchedule_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["name"] = attrs["name"].SetOptional()
	attrs["schedule"] = attrs["schedule"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in SnapshotSchedule.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m SnapshotSchedule_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"schedule": reflect.TypeFor[ScheduleCadence_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, SnapshotSchedule_SdkV2
// only implements ToObjectValue() and Type().
func (m SnapshotSchedule_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"name":     m.Name,
			"schedule": m.Schedule,
		})
}

// Type implements basetypes.ObjectValuable.
func (m SnapshotSchedule_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"name": types.StringType,
			"schedule": basetypes.SetType{
				ElemType: ScheduleCadence_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetSchedule returns the value of the Schedule field in SnapshotSchedule_SdkV2 as
// a slice of ScheduleCadence_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *SnapshotSchedule_SdkV2) GetSchedule(ctx context.Context) ([]ScheduleCadence_SdkV2, bool) {
	if m.Schedule.IsNull() || m.Schedule.IsUnknown() {
		return nil, false
	}
	var v []ScheduleCadence_SdkV2
	d := m.Schedule.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetSchedule sets the value of the Schedule field in SnapshotSchedule_SdkV2.
func (m *SnapshotSchedule_SdkV2) SetSchedule(ctx context.Context, v []ScheduleCadence_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["schedule"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Schedule = types.SetValueMust(t, vs)
}

// Metadata for the long-running snapshot schedule Update operation.
type SnapshotScheduleOperationMetadata_SdkV2 struct {
}

func (to *SnapshotScheduleOperationMetadata_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from SnapshotScheduleOperationMetadata_SdkV2) {
}

func (to *SnapshotScheduleOperationMetadata_SdkV2) SyncFieldsDuringRead(ctx context.Context, from SnapshotScheduleOperationMetadata_SdkV2) {
}

func (m SnapshotScheduleOperationMetadata_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in SnapshotScheduleOperationMetadata.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m SnapshotScheduleOperationMetadata_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, SnapshotScheduleOperationMetadata_SdkV2
// only implements ToObjectValue() and Type().
func (m SnapshotScheduleOperationMetadata_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{})
}

// Type implements basetypes.ObjectValuable.
func (m SnapshotScheduleOperationMetadata_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{},
	}
}

// Client-provided configuration of the snapshot.
type SnapshotSpec_SdkV2 struct {
	// Absolute time at which the snapshot is deleted. It must not be in the
	// past. Mutually exclusive with `ttl` and `no_expiry`.
	ExpireTime timetypes.RFC3339 `tfsdk:"expire_time"`
	// If true, the snapshot never expires. The value `false` is rejected; set
	// `expire_time` or `ttl` instead. Mutually exclusive with `ttl` and
	// `expire_time`.
	NoExpiry types.Bool `tfsdk:"no_expiry"`
	// The source branch to snapshot. The branch must belong to the same project
	// as the snapshot. Format: projects/{project_id}/branches/{branch_id}
	SourceBranch types.String `tfsdk:"source_branch"`
	// Postgres log sequence number (LSN) to snapshot from. It must fall within
	// the project's history retention window. If neither this field nor
	// `source_branch_time` is set, the snapshot captures the current head of
	// the source branch. Mutually exclusive with `source_branch_time`.
	SourceBranchLsn types.String `tfsdk:"source_branch_lsn"`
	// Timestamp to snapshot from. It must fall within the project's history
	// retention window. Mutually exclusive with `source_branch_lsn`.
	SourceBranchTime timetypes.RFC3339 `tfsdk:"source_branch_time"`
	// Time-to-live, as a positive duration in seconds with an `s` suffix. The
	// snapshot expires this long after it is created. Mutually exclusive with
	// `expire_time` and `no_expiry`. Reads report the resolved absolute
	// `expire_time` instead.
	Ttl timetypes.GoDuration `tfsdk:"ttl"`
}

func (to *SnapshotSpec_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from SnapshotSpec_SdkV2) {
	if !from.Ttl.IsUnknown() && !from.Ttl.IsNull() {
		// Ttl is an input only field and not returned by the service, so we keep the value from the prior state.
		to.Ttl = from.Ttl
	}
}

func (to *SnapshotSpec_SdkV2) SyncFieldsDuringRead(ctx context.Context, from SnapshotSpec_SdkV2) {
	if !from.Ttl.IsUnknown() && !from.Ttl.IsNull() {
		// Ttl is an input only field and not returned by the service, so we keep the value from the prior state.
		to.Ttl = from.Ttl
	}
}

func (m SnapshotSpec_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["expire_time"] = attrs["expire_time"].SetOptional()
	attrs["expire_time"] = attrs["expire_time"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.RequiresReplace()).(tfschema.AttributeBuilder)
	attrs["no_expiry"] = attrs["no_expiry"].SetOptional()
	attrs["no_expiry"] = attrs["no_expiry"].(tfschema.BoolAttributeBuilder).AddPlanModifier(boolplanmodifier.RequiresReplace()).(tfschema.AttributeBuilder)
	attrs["source_branch"] = attrs["source_branch"].SetRequired()
	attrs["source_branch"] = attrs["source_branch"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.RequiresReplace()).(tfschema.AttributeBuilder)
	attrs["source_branch_lsn"] = attrs["source_branch_lsn"].SetOptional()
	attrs["source_branch_lsn"] = attrs["source_branch_lsn"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.RequiresReplace()).(tfschema.AttributeBuilder)
	attrs["source_branch_time"] = attrs["source_branch_time"].SetOptional()
	attrs["source_branch_time"] = attrs["source_branch_time"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.RequiresReplace()).(tfschema.AttributeBuilder)
	attrs["ttl"] = attrs["ttl"].SetOptional()
	attrs["ttl"] = attrs["ttl"].SetComputed()
	attrs["ttl"] = attrs["ttl"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.UseStateForUnknown()).(tfschema.AttributeBuilder)
	attrs["ttl"] = attrs["ttl"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.RequiresReplace()).(tfschema.AttributeBuilder)

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in SnapshotSpec.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m SnapshotSpec_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, SnapshotSpec_SdkV2
// only implements ToObjectValue() and Type().
func (m SnapshotSpec_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"expire_time":        m.ExpireTime,
			"no_expiry":          m.NoExpiry,
			"source_branch":      m.SourceBranch,
			"source_branch_lsn":  m.SourceBranchLsn,
			"source_branch_time": m.SourceBranchTime,
			"ttl":                m.Ttl,
		})
}

// Type implements basetypes.ObjectValuable.
func (m SnapshotSpec_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"expire_time":        timetypes.RFC3339{}.Type(ctx),
			"no_expiry":          types.BoolType,
			"source_branch":      types.StringType,
			"source_branch_lsn":  types.StringType,
			"source_branch_time": timetypes.RFC3339{}.Type(ctx),
			"ttl":                timetypes.GoDuration{}.Type(ctx),
		},
	}
}

// Server-observed state of a snapshot.
type SnapshotStatus_SdkV2 struct {
	// Incremental storage size in bytes since the previous snapshot. Unset when
	// the snapshot is not billed on incremental usage.
	DiffSizeBytes types.Int64 `tfsdk:"diff_size_bytes"`
	// Absolute time at which the snapshot is deleted.
	ExpireTime timetypes.RFC3339 `tfsdk:"expire_time"`
	// Full logical size of the snapshot, in bytes.
	FullSizeBytes types.Int64 `tfsdk:"full_size_bytes"`
	// True if the snapshot never expires.
	NoExpiry types.Bool `tfsdk:"no_expiry"`
	// The source branch the snapshot was taken from. Format:
	// projects/{project_id}/branches/{branch_id}
	SourceBranch types.String `tfsdk:"source_branch"`
}

func (to *SnapshotStatus_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from SnapshotStatus_SdkV2) {
}

func (to *SnapshotStatus_SdkV2) SyncFieldsDuringRead(ctx context.Context, from SnapshotStatus_SdkV2) {
}

func (m SnapshotStatus_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["diff_size_bytes"] = attrs["diff_size_bytes"].SetComputed()
	attrs["expire_time"] = attrs["expire_time"].SetComputed()
	attrs["full_size_bytes"] = attrs["full_size_bytes"].SetComputed()
	attrs["no_expiry"] = attrs["no_expiry"].SetComputed()
	attrs["source_branch"] = attrs["source_branch"].SetComputed()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in SnapshotStatus.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m SnapshotStatus_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, SnapshotStatus_SdkV2
// only implements ToObjectValue() and Type().
func (m SnapshotStatus_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"diff_size_bytes": m.DiffSizeBytes,
			"expire_time":     m.ExpireTime,
			"full_size_bytes": m.FullSizeBytes,
			"no_expiry":       m.NoExpiry,
			"source_branch":   m.SourceBranch,
		})
}

// Type implements basetypes.ObjectValuable.
func (m SnapshotStatus_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"diff_size_bytes": types.Int64Type,
			"expire_time":     timetypes.RFC3339{}.Type(ctx),
			"full_size_bytes": types.Int64Type,
			"no_expiry":       types.BoolType,
			"source_branch":   types.StringType,
		},
	}
}

// Request to start a migration.
type StartMigrationRequest_SdkV2 struct {
	// Required. The migration resource name, in the format
	// `migrations/{migration}`.
	Name types.String `tfsdk:"-"`
}

func (to *StartMigrationRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from StartMigrationRequest_SdkV2) {
}

func (to *StartMigrationRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from StartMigrationRequest_SdkV2) {
}

func (m StartMigrationRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["name"] = attrs["name"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in StartMigrationRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m StartMigrationRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, StartMigrationRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m StartMigrationRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"name": m.Name,
		})
}

// Type implements basetypes.ObjectValuable.
func (m StartMigrationRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"name": types.StringType,
		},
	}
}

// Response produced after migration preparation has started.
type StartMigrationResponse_SdkV2 struct {
	// The migration after the start action is applied.
	Migration types.List `tfsdk:"migration"`
}

func (to *StartMigrationResponse_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from StartMigrationResponse_SdkV2) {
	if !from.Migration.IsNull() && !from.Migration.IsUnknown() {
		if toMigration, ok := to.GetMigration(ctx); ok {
			if fromMigration, ok := from.GetMigration(ctx); ok {
				// Recursively sync the fields of Migration
				toMigration.SyncFieldsDuringCreateOrUpdate(ctx, fromMigration)
				to.SetMigration(ctx, toMigration)
			}
		}
	}
}

func (to *StartMigrationResponse_SdkV2) SyncFieldsDuringRead(ctx context.Context, from StartMigrationResponse_SdkV2) {
	if !from.Migration.IsNull() && !from.Migration.IsUnknown() {
		if toMigration, ok := to.GetMigration(ctx); ok {
			if fromMigration, ok := from.GetMigration(ctx); ok {
				toMigration.SyncFieldsDuringRead(ctx, fromMigration)
				to.SetMigration(ctx, toMigration)
			}
		}
	}
}

func (m StartMigrationResponse_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["migration"] = attrs["migration"].SetComputed()
	attrs["migration"] = attrs["migration"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in StartMigrationResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m StartMigrationResponse_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"migration": reflect.TypeFor[Migration_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, StartMigrationResponse_SdkV2
// only implements ToObjectValue() and Type().
func (m StartMigrationResponse_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"migration": m.Migration,
		})
}

// Type implements basetypes.ObjectValuable.
func (m StartMigrationResponse_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"migration": basetypes.ListType{
				ElemType: Migration_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetMigration returns the value of the Migration field in StartMigrationResponse_SdkV2 as
// a Migration_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *StartMigrationResponse_SdkV2) GetMigration(ctx context.Context) (Migration_SdkV2, bool) {
	var e Migration_SdkV2
	if m.Migration.IsNull() || m.Migration.IsUnknown() {
		return e, false
	}
	var v []Migration_SdkV2
	d := m.Migration.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetMigration sets the value of the Migration field in StartMigrationResponse_SdkV2.
func (m *StartMigrationResponse_SdkV2) SetMigration(ctx context.Context, v Migration_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["migration"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Migration = types.ListValueMust(t, vs)
}

// A synced table is a read-only Postgres table that Databricks keeps up to date
// from a Unity Catalog source table through a managed pipeline. It is also
// registered in Unity Catalog under its three-part name. See
// https://docs.databricks.com/aws/en/oltp/projects/sync-tables.
type SyncedTable_SdkV2 struct {
	// The time when the synced table was created.
	CreateTime timetypes.RFC3339 `tfsdk:"create_time"`
	// The full resource name of the synced table, where (catalog, schema,
	// table) are the Unity Catalog names of the synced table.
	//
	// Format: "synced_tables/{catalog}.{schema}.{table}".
	//
	// For the corresponding source table in Unity Catalog, look for the
	// "source_table_full_name" attribute.
	Name types.String `tfsdk:"name"`
	// Configuration details of the synced table, such as the source table,
	// scheduling policy, etc.
	Spec types.List `tfsdk:"spec"`
	// Synced Table data synchronization status.
	Status types.List `tfsdk:"status"`
	// The three-part Unity Catalog name of the synced table, in the format
	// "{catalog}.{schema}.{table}". It is the synced_table_id that was used to
	// create the synced table and the last component of name.
	SyncedTableId types.String `tfsdk:"synced_table_id"`
	// The Unity Catalog table ID for this synced table.
	Uid types.String `tfsdk:"uid"`
}

func (to *SyncedTable_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from SyncedTable_SdkV2) {
	if !from.Spec.IsUnknown() && !from.Spec.IsNull() {
		// Spec is an input only field and not returned by the service, so we keep the value from the prior state.
		to.Spec = from.Spec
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
	if !from.Status.IsNull() && !from.Status.IsUnknown() {
		if toStatus, ok := to.GetStatus(ctx); ok {
			if fromStatus, ok := from.GetStatus(ctx); ok {
				// Recursively sync the fields of Status
				toStatus.SyncFieldsDuringCreateOrUpdate(ctx, fromStatus)
				to.SetStatus(ctx, toStatus)
			}
		}
	}
}

func (to *SyncedTable_SdkV2) SyncFieldsDuringRead(ctx context.Context, from SyncedTable_SdkV2) {
	if !from.Spec.IsUnknown() && !from.Spec.IsNull() {
		// Spec is an input only field and not returned by the service, so we keep the value from the prior state.
		to.Spec = from.Spec
	}
	if !from.Spec.IsNull() && !from.Spec.IsUnknown() {
		if toSpec, ok := to.GetSpec(ctx); ok {
			if fromSpec, ok := from.GetSpec(ctx); ok {
				toSpec.SyncFieldsDuringRead(ctx, fromSpec)
				to.SetSpec(ctx, toSpec)
			}
		}
	}
	if !from.Status.IsNull() && !from.Status.IsUnknown() {
		if toStatus, ok := to.GetStatus(ctx); ok {
			if fromStatus, ok := from.GetStatus(ctx); ok {
				toStatus.SyncFieldsDuringRead(ctx, fromStatus)
				to.SetStatus(ctx, toStatus)
			}
		}
	}
}

func (m SyncedTable_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["create_time"] = attrs["create_time"].SetComputed()
	attrs["name"] = attrs["name"].SetOptional()
	attrs["spec"] = attrs["spec"].SetOptional()
	attrs["spec"] = attrs["spec"].SetComputed()
	attrs["spec"] = attrs["spec"].(tfschema.ListNestedAttributeBuilder).AddPlanModifier(listplanmodifier.UseStateForUnknown()).(tfschema.AttributeBuilder)
	attrs["spec"] = attrs["spec"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["status"] = attrs["status"].SetComputed()
	attrs["status"] = attrs["status"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["synced_table_id"] = attrs["synced_table_id"].SetComputed()
	attrs["uid"] = attrs["uid"].SetComputed()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in SyncedTable.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m SyncedTable_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"spec":   reflect.TypeFor[SyncedTableSyncedTableSpec_SdkV2](),
		"status": reflect.TypeFor[SyncedTableSyncedTableStatus_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, SyncedTable_SdkV2
// only implements ToObjectValue() and Type().
func (m SyncedTable_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"create_time":     m.CreateTime,
			"name":            m.Name,
			"spec":            m.Spec,
			"status":          m.Status,
			"synced_table_id": m.SyncedTableId,
			"uid":             m.Uid,
		})
}

// Type implements basetypes.ObjectValuable.
func (m SyncedTable_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"create_time": timetypes.RFC3339{}.Type(ctx),
			"name":        types.StringType,
			"spec": basetypes.ListType{
				ElemType: SyncedTableSyncedTableSpec_SdkV2{}.Type(ctx),
			},
			"status": basetypes.ListType{
				ElemType: SyncedTableSyncedTableStatus_SdkV2{}.Type(ctx),
			},
			"synced_table_id": types.StringType,
			"uid":             types.StringType,
		},
	}
}

// GetSpec returns the value of the Spec field in SyncedTable_SdkV2 as
// a SyncedTableSyncedTableSpec_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *SyncedTable_SdkV2) GetSpec(ctx context.Context) (SyncedTableSyncedTableSpec_SdkV2, bool) {
	var e SyncedTableSyncedTableSpec_SdkV2
	if m.Spec.IsNull() || m.Spec.IsUnknown() {
		return e, false
	}
	var v []SyncedTableSyncedTableSpec_SdkV2
	d := m.Spec.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetSpec sets the value of the Spec field in SyncedTable_SdkV2.
func (m *SyncedTable_SdkV2) SetSpec(ctx context.Context, v SyncedTableSyncedTableSpec_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["spec"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Spec = types.ListValueMust(t, vs)
}

// GetStatus returns the value of the Status field in SyncedTable_SdkV2 as
// a SyncedTableSyncedTableStatus_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *SyncedTable_SdkV2) GetStatus(ctx context.Context) (SyncedTableSyncedTableStatus_SdkV2, bool) {
	var e SyncedTableSyncedTableStatus_SdkV2
	if m.Status.IsNull() || m.Status.IsUnknown() {
		return e, false
	}
	var v []SyncedTableSyncedTableStatus_SdkV2
	d := m.Status.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetStatus sets the value of the Status field in SyncedTable_SdkV2.
func (m *SyncedTable_SdkV2) SetStatus(ctx context.Context, v SyncedTableSyncedTableStatus_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["status"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Status = types.ListValueMust(t, vs)
}

// Metadata for SyncedTable long-running operations.
type SyncedTableOperationMetadata_SdkV2 struct {
}

func (to *SyncedTableOperationMetadata_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from SyncedTableOperationMetadata_SdkV2) {
}

func (to *SyncedTableOperationMetadata_SdkV2) SyncFieldsDuringRead(ctx context.Context, from SyncedTableOperationMetadata_SdkV2) {
}

func (m SyncedTableOperationMetadata_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in SyncedTableOperationMetadata.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m SyncedTableOperationMetadata_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, SyncedTableOperationMetadata_SdkV2
// only implements ToObjectValue() and Type().
func (m SyncedTableOperationMetadata_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{})
}

// Type implements basetypes.ObjectValuable.
func (m SyncedTableOperationMetadata_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{},
	}
}

// Progress information of the Synced Table data synchronization pipeline.
type SyncedTablePipelineProgress_SdkV2 struct {
	// The estimated time remaining to complete this update in seconds.
	EstimatedCompletionTimeSeconds types.Float64 `tfsdk:"estimated_completion_time_seconds"`
	// The source table Delta version that was last processed by the pipeline.
	// The pipeline may not have completely processed this version yet.
	LatestVersionCurrentlyProcessing types.Int64 `tfsdk:"latest_version_currently_processing"`
	// The completion ratio of this update. This is a number between 0 and 1.
	SyncProgressCompletion types.Float64 `tfsdk:"sync_progress_completion"`
	// The number of rows that have been synced in this update.
	SyncedRowCount types.Int64 `tfsdk:"synced_row_count"`
	// The total number of rows that need to be synced in this update. This
	// number may be an estimate.
	TotalRowCount types.Int64 `tfsdk:"total_row_count"`
}

func (to *SyncedTablePipelineProgress_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from SyncedTablePipelineProgress_SdkV2) {
}

func (to *SyncedTablePipelineProgress_SdkV2) SyncFieldsDuringRead(ctx context.Context, from SyncedTablePipelineProgress_SdkV2) {
}

func (m SyncedTablePipelineProgress_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["estimated_completion_time_seconds"] = attrs["estimated_completion_time_seconds"].SetComputed()
	attrs["latest_version_currently_processing"] = attrs["latest_version_currently_processing"].SetComputed()
	attrs["sync_progress_completion"] = attrs["sync_progress_completion"].SetComputed()
	attrs["synced_row_count"] = attrs["synced_row_count"].SetComputed()
	attrs["total_row_count"] = attrs["total_row_count"].SetComputed()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in SyncedTablePipelineProgress.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m SyncedTablePipelineProgress_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, SyncedTablePipelineProgress_SdkV2
// only implements ToObjectValue() and Type().
func (m SyncedTablePipelineProgress_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"estimated_completion_time_seconds":   m.EstimatedCompletionTimeSeconds,
			"latest_version_currently_processing": m.LatestVersionCurrentlyProcessing,
			"sync_progress_completion":            m.SyncProgressCompletion,
			"synced_row_count":                    m.SyncedRowCount,
			"total_row_count":                     m.TotalRowCount,
		})
}

// Type implements basetypes.ObjectValuable.
func (m SyncedTablePipelineProgress_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"estimated_completion_time_seconds":   types.Float64Type,
			"latest_version_currently_processing": types.Int64Type,
			"sync_progress_completion":            types.Float64Type,
			"synced_row_count":                    types.Int64Type,
			"total_row_count":                     types.Int64Type,
		},
	}
}

type SyncedTablePosition_SdkV2 struct {
	// The source Delta table version that the last successful sync read.
	DeltaTableSyncInfo types.List `tfsdk:"delta_table_sync_info"`
	// The end timestamp of the most recent successful synchronization. This is
	// the time when the data is available in the synced table.
	SyncEndTime timetypes.RFC3339 `tfsdk:"sync_end_time"`
	// The starting timestamp of the most recent successful synchronization from
	// the source table to the destination (synced) table. Note this is the
	// starting timestamp of the sync operation, not the end time. E.g., for a
	// batch, this is the time when the sync operation started.
	SyncStartTime timetypes.RFC3339 `tfsdk:"sync_start_time"`
}

func (to *SyncedTablePosition_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from SyncedTablePosition_SdkV2) {
	if !from.DeltaTableSyncInfo.IsNull() && !from.DeltaTableSyncInfo.IsUnknown() {
		if toDeltaTableSyncInfo, ok := to.GetDeltaTableSyncInfo(ctx); ok {
			if fromDeltaTableSyncInfo, ok := from.GetDeltaTableSyncInfo(ctx); ok {
				// Recursively sync the fields of DeltaTableSyncInfo
				toDeltaTableSyncInfo.SyncFieldsDuringCreateOrUpdate(ctx, fromDeltaTableSyncInfo)
				to.SetDeltaTableSyncInfo(ctx, toDeltaTableSyncInfo)
			}
		}
	}
}

func (to *SyncedTablePosition_SdkV2) SyncFieldsDuringRead(ctx context.Context, from SyncedTablePosition_SdkV2) {
	if !from.DeltaTableSyncInfo.IsNull() && !from.DeltaTableSyncInfo.IsUnknown() {
		if toDeltaTableSyncInfo, ok := to.GetDeltaTableSyncInfo(ctx); ok {
			if fromDeltaTableSyncInfo, ok := from.GetDeltaTableSyncInfo(ctx); ok {
				toDeltaTableSyncInfo.SyncFieldsDuringRead(ctx, fromDeltaTableSyncInfo)
				to.SetDeltaTableSyncInfo(ctx, toDeltaTableSyncInfo)
			}
		}
	}
}

func (m SyncedTablePosition_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["delta_table_sync_info"] = attrs["delta_table_sync_info"].SetComputed()
	attrs["delta_table_sync_info"] = attrs["delta_table_sync_info"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["sync_end_time"] = attrs["sync_end_time"].SetComputed()
	attrs["sync_start_time"] = attrs["sync_start_time"].SetComputed()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in SyncedTablePosition.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m SyncedTablePosition_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"delta_table_sync_info": reflect.TypeFor[DeltaTableSyncInfo_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, SyncedTablePosition_SdkV2
// only implements ToObjectValue() and Type().
func (m SyncedTablePosition_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"delta_table_sync_info": m.DeltaTableSyncInfo,
			"sync_end_time":         m.SyncEndTime,
			"sync_start_time":       m.SyncStartTime,
		})
}

// Type implements basetypes.ObjectValuable.
func (m SyncedTablePosition_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"delta_table_sync_info": basetypes.ListType{
				ElemType: DeltaTableSyncInfo_SdkV2{}.Type(ctx),
			},
			"sync_end_time":   timetypes.RFC3339{}.Type(ctx),
			"sync_start_time": timetypes.RFC3339{}.Type(ctx),
		},
	}
}

// GetDeltaTableSyncInfo returns the value of the DeltaTableSyncInfo field in SyncedTablePosition_SdkV2 as
// a DeltaTableSyncInfo_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *SyncedTablePosition_SdkV2) GetDeltaTableSyncInfo(ctx context.Context) (DeltaTableSyncInfo_SdkV2, bool) {
	var e DeltaTableSyncInfo_SdkV2
	if m.DeltaTableSyncInfo.IsNull() || m.DeltaTableSyncInfo.IsUnknown() {
		return e, false
	}
	var v []DeltaTableSyncInfo_SdkV2
	d := m.DeltaTableSyncInfo.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetDeltaTableSyncInfo sets the value of the DeltaTableSyncInfo field in SyncedTablePosition_SdkV2.
func (m *SyncedTablePosition_SdkV2) SetDeltaTableSyncInfo(ctx context.Context, v DeltaTableSyncInfo_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["delta_table_sync_info"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.DeltaTableSyncInfo = types.ListValueMust(t, vs)
}

type SyncedTableSyncedTableSpec_SdkV2 struct {
	// When true, enables accelerated sync mode for the initial data load. This
	// significantly improves performance for large tables. Requires
	// workspace-level enablement through Lakebase Accelerated Sync preview.
	AcceleratedSync types.Bool `tfsdk:"accelerated_sync"`
	// The full resource name of the branch that contains the synced table.
	//
	// Format: "projects/{project_id}/branches/{branch_id}".
	//
	// A value must be specified when creating a synced table inside a standard
	// catalog. Inside a Lakebase catalog it can be omitted, and if specified it
	// must match the branch of that catalog.
	Branch types.String `tfsdk:"branch"`
	// If true, the synced table's logical database and schema resources in PG
	// will be created if they do not already exist. The request will fail if
	// this is false and the database/schema do not exist.
	//
	// Defaults to true if omitted.
	CreateDatabaseObjectsIfMissing types.Bool `tfsdk:"create_database_objects_if_missing"`
	// ID of an existing pipeline to bin-pack this synced table into. The
	// pipeline must be a synced table pipeline that runs continuously if and
	// only if scheduling_policy is CONTINUOUS. At most one of
	// existing_pipeline_id and new_pipeline_spec should be defined.
	//
	// The pipeline used for the synced table is returned in status.pipeline_id.
	ExistingPipelineId types.String `tfsdk:"existing_pipeline_id"`
	// Extra PostgreSQL-only columns to add to the synced table.
	ExtraColumns types.List `tfsdk:"extra_columns"`
	// Specification for creating a new pipeline. At most one of
	// existing_pipeline_id and new_pipeline_spec should be defined.
	//
	// The pipeline used for the synced table is returned in status.pipeline_id.
	NewPipelineSpec types.List `tfsdk:"new_pipeline_spec"`
	// The name of the Postgres database where the synced table is created. A
	// value must be specified on creation. If the synced table is created
	// inside a Lakebase catalog, the value must match the Postgres database of
	// that catalog.
	PostgresDatabase types.String `tfsdk:"postgres_database"`
	// Primary Key columns to be used for data insert/update in the destination.
	// At least one column must be specified.
	PrimaryKeyColumns types.List `tfsdk:"primary_key_columns"`
	// Scheduling policy of the underlying pipeline. A value must be specified
	// on creation. See
	// https://docs.databricks.com/aws/en/oltp/projects/sync-tables for how to
	// choose a sync mode.
	SchedulingPolicy types.String `tfsdk:"scheduling_policy"`
	// Three-part (catalog, schema, table) name of the source Delta table.
	//
	// For the corresponding destination table, use any of the two:
	//
	// * synced_table_id used at the creation of the SyncedTable * "name"
	// consisting of "synced_tables/" prefix and the full name of the
	// destination table.
	SourceTableFullName types.String `tfsdk:"source_table_full_name"`
	// Time series key to deduplicate (tie-break) rows with the same primary
	// key.
	TimeseriesKey types.String `tfsdk:"timeseries_key"`
	// Override the default Delta->PG type mapping for specific columns. A
	// TypeOverride with PG_SPECIFIC_TYPE_UNSPECIFIED is rejected; a valid
	// pg_type must be set.
	TypeOverrides types.List `tfsdk:"type_overrides"`
}

func (to *SyncedTableSyncedTableSpec_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from SyncedTableSyncedTableSpec_SdkV2) {
	if !from.ExtraColumns.IsNull() && !from.ExtraColumns.IsUnknown() && to.ExtraColumns.IsNull() && len(from.ExtraColumns.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for ExtraColumns, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.ExtraColumns = from.ExtraColumns
	}
	if !from.ExtraColumns.IsNull() && !from.ExtraColumns.IsUnknown() {
		if toExtraColumns, ok := to.GetExtraColumns(ctx); ok {
			if fromExtraColumns, ok := from.GetExtraColumns(ctx); ok {
				// Recursively sync the fields of each ExtraColumns element by position.
				for i := range toExtraColumns {
					if i < len(fromExtraColumns) {
						toExtraColumns[i].SyncFieldsDuringCreateOrUpdate(ctx, fromExtraColumns[i])
					}
				}
				to.SetExtraColumns(ctx, toExtraColumns)
			}
		}
	}
	if !from.NewPipelineSpec.IsNull() && !from.NewPipelineSpec.IsUnknown() {
		if toNewPipelineSpec, ok := to.GetNewPipelineSpec(ctx); ok {
			if fromNewPipelineSpec, ok := from.GetNewPipelineSpec(ctx); ok {
				// Recursively sync the fields of NewPipelineSpec
				toNewPipelineSpec.SyncFieldsDuringCreateOrUpdate(ctx, fromNewPipelineSpec)
				to.SetNewPipelineSpec(ctx, toNewPipelineSpec)
			}
		}
	}
	if !from.PrimaryKeyColumns.IsNull() && !from.PrimaryKeyColumns.IsUnknown() && to.PrimaryKeyColumns.IsNull() && len(from.PrimaryKeyColumns.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for PrimaryKeyColumns, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.PrimaryKeyColumns = from.PrimaryKeyColumns
	}
	if !from.TypeOverrides.IsNull() && !from.TypeOverrides.IsUnknown() && to.TypeOverrides.IsNull() && len(from.TypeOverrides.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for TypeOverrides, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.TypeOverrides = from.TypeOverrides
	}
	if !from.TypeOverrides.IsNull() && !from.TypeOverrides.IsUnknown() {
		if toTypeOverrides, ok := to.GetTypeOverrides(ctx); ok {
			if fromTypeOverrides, ok := from.GetTypeOverrides(ctx); ok {
				// Recursively sync the fields of each TypeOverrides element by position.
				for i := range toTypeOverrides {
					if i < len(fromTypeOverrides) {
						toTypeOverrides[i].SyncFieldsDuringCreateOrUpdate(ctx, fromTypeOverrides[i])
					}
				}
				to.SetTypeOverrides(ctx, toTypeOverrides)
			}
		}
	}
}

func (to *SyncedTableSyncedTableSpec_SdkV2) SyncFieldsDuringRead(ctx context.Context, from SyncedTableSyncedTableSpec_SdkV2) {
	if !from.ExtraColumns.IsNull() && !from.ExtraColumns.IsUnknown() && to.ExtraColumns.IsNull() && len(from.ExtraColumns.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for ExtraColumns, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.ExtraColumns = from.ExtraColumns
	}
	if !from.ExtraColumns.IsNull() && !from.ExtraColumns.IsUnknown() {
		if toExtraColumns, ok := to.GetExtraColumns(ctx); ok {
			if fromExtraColumns, ok := from.GetExtraColumns(ctx); ok {
				for i := range toExtraColumns {
					if i < len(fromExtraColumns) {
						toExtraColumns[i].SyncFieldsDuringRead(ctx, fromExtraColumns[i])
					}
				}
				to.SetExtraColumns(ctx, toExtraColumns)
			}
		}
	}
	if !from.NewPipelineSpec.IsNull() && !from.NewPipelineSpec.IsUnknown() {
		if toNewPipelineSpec, ok := to.GetNewPipelineSpec(ctx); ok {
			if fromNewPipelineSpec, ok := from.GetNewPipelineSpec(ctx); ok {
				toNewPipelineSpec.SyncFieldsDuringRead(ctx, fromNewPipelineSpec)
				to.SetNewPipelineSpec(ctx, toNewPipelineSpec)
			}
		}
	}
	if !from.PrimaryKeyColumns.IsNull() && !from.PrimaryKeyColumns.IsUnknown() && to.PrimaryKeyColumns.IsNull() && len(from.PrimaryKeyColumns.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for PrimaryKeyColumns, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.PrimaryKeyColumns = from.PrimaryKeyColumns
	}
	if !from.TypeOverrides.IsNull() && !from.TypeOverrides.IsUnknown() && to.TypeOverrides.IsNull() && len(from.TypeOverrides.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for TypeOverrides, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.TypeOverrides = from.TypeOverrides
	}
	if !from.TypeOverrides.IsNull() && !from.TypeOverrides.IsUnknown() {
		if toTypeOverrides, ok := to.GetTypeOverrides(ctx); ok {
			if fromTypeOverrides, ok := from.GetTypeOverrides(ctx); ok {
				for i := range toTypeOverrides {
					if i < len(fromTypeOverrides) {
						toTypeOverrides[i].SyncFieldsDuringRead(ctx, fromTypeOverrides[i])
					}
				}
				to.SetTypeOverrides(ctx, toTypeOverrides)
			}
		}
	}
}

func (m SyncedTableSyncedTableSpec_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["accelerated_sync"] = attrs["accelerated_sync"].SetOptional()
	attrs["branch"] = attrs["branch"].SetOptional()
	attrs["create_database_objects_if_missing"] = attrs["create_database_objects_if_missing"].SetOptional()
	attrs["existing_pipeline_id"] = attrs["existing_pipeline_id"].SetOptional()
	attrs["extra_columns"] = attrs["extra_columns"].SetOptional()
	attrs["new_pipeline_spec"] = attrs["new_pipeline_spec"].SetOptional()
	attrs["new_pipeline_spec"] = attrs["new_pipeline_spec"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["postgres_database"] = attrs["postgres_database"].SetOptional()
	attrs["primary_key_columns"] = attrs["primary_key_columns"].SetOptional()
	attrs["scheduling_policy"] = attrs["scheduling_policy"].SetOptional()
	attrs["source_table_full_name"] = attrs["source_table_full_name"].SetOptional()
	attrs["timeseries_key"] = attrs["timeseries_key"].SetOptional()
	attrs["type_overrides"] = attrs["type_overrides"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in SyncedTableSyncedTableSpec.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m SyncedTableSyncedTableSpec_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"extra_columns":       reflect.TypeFor[SyncedTableSyncedTableSpecExtraColumn_SdkV2](),
		"new_pipeline_spec":   reflect.TypeFor[NewPipelineSpec_SdkV2](),
		"primary_key_columns": reflect.TypeFor[types.String](),
		"type_overrides":      reflect.TypeFor[SyncedTableSyncedTableSpecTypeOverride_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, SyncedTableSyncedTableSpec_SdkV2
// only implements ToObjectValue() and Type().
func (m SyncedTableSyncedTableSpec_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"accelerated_sync":                   m.AcceleratedSync,
			"branch":                             m.Branch,
			"create_database_objects_if_missing": m.CreateDatabaseObjectsIfMissing,
			"existing_pipeline_id":               m.ExistingPipelineId,
			"extra_columns":                      m.ExtraColumns,
			"new_pipeline_spec":                  m.NewPipelineSpec,
			"postgres_database":                  m.PostgresDatabase,
			"primary_key_columns":                m.PrimaryKeyColumns,
			"scheduling_policy":                  m.SchedulingPolicy,
			"source_table_full_name":             m.SourceTableFullName,
			"timeseries_key":                     m.TimeseriesKey,
			"type_overrides":                     m.TypeOverrides,
		})
}

// Type implements basetypes.ObjectValuable.
func (m SyncedTableSyncedTableSpec_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"accelerated_sync":                   types.BoolType,
			"branch":                             types.StringType,
			"create_database_objects_if_missing": types.BoolType,
			"existing_pipeline_id":               types.StringType,
			"extra_columns": basetypes.ListType{
				ElemType: SyncedTableSyncedTableSpecExtraColumn_SdkV2{}.Type(ctx),
			},
			"new_pipeline_spec": basetypes.ListType{
				ElemType: NewPipelineSpec_SdkV2{}.Type(ctx),
			},
			"postgres_database": types.StringType,
			"primary_key_columns": basetypes.ListType{
				ElemType: types.StringType,
			},
			"scheduling_policy":      types.StringType,
			"source_table_full_name": types.StringType,
			"timeseries_key":         types.StringType,
			"type_overrides": basetypes.ListType{
				ElemType: SyncedTableSyncedTableSpecTypeOverride_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetExtraColumns returns the value of the ExtraColumns field in SyncedTableSyncedTableSpec_SdkV2 as
// a slice of SyncedTableSyncedTableSpecExtraColumn_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *SyncedTableSyncedTableSpec_SdkV2) GetExtraColumns(ctx context.Context) ([]SyncedTableSyncedTableSpecExtraColumn_SdkV2, bool) {
	if m.ExtraColumns.IsNull() || m.ExtraColumns.IsUnknown() {
		return nil, false
	}
	var v []SyncedTableSyncedTableSpecExtraColumn_SdkV2
	d := m.ExtraColumns.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetExtraColumns sets the value of the ExtraColumns field in SyncedTableSyncedTableSpec_SdkV2.
func (m *SyncedTableSyncedTableSpec_SdkV2) SetExtraColumns(ctx context.Context, v []SyncedTableSyncedTableSpecExtraColumn_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["extra_columns"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.ExtraColumns = types.ListValueMust(t, vs)
}

// GetNewPipelineSpec returns the value of the NewPipelineSpec field in SyncedTableSyncedTableSpec_SdkV2 as
// a NewPipelineSpec_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *SyncedTableSyncedTableSpec_SdkV2) GetNewPipelineSpec(ctx context.Context) (NewPipelineSpec_SdkV2, bool) {
	var e NewPipelineSpec_SdkV2
	if m.NewPipelineSpec.IsNull() || m.NewPipelineSpec.IsUnknown() {
		return e, false
	}
	var v []NewPipelineSpec_SdkV2
	d := m.NewPipelineSpec.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetNewPipelineSpec sets the value of the NewPipelineSpec field in SyncedTableSyncedTableSpec_SdkV2.
func (m *SyncedTableSyncedTableSpec_SdkV2) SetNewPipelineSpec(ctx context.Context, v NewPipelineSpec_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["new_pipeline_spec"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.NewPipelineSpec = types.ListValueMust(t, vs)
}

// GetPrimaryKeyColumns returns the value of the PrimaryKeyColumns field in SyncedTableSyncedTableSpec_SdkV2 as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *SyncedTableSyncedTableSpec_SdkV2) GetPrimaryKeyColumns(ctx context.Context) ([]types.String, bool) {
	if m.PrimaryKeyColumns.IsNull() || m.PrimaryKeyColumns.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.PrimaryKeyColumns.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetPrimaryKeyColumns sets the value of the PrimaryKeyColumns field in SyncedTableSyncedTableSpec_SdkV2.
func (m *SyncedTableSyncedTableSpec_SdkV2) SetPrimaryKeyColumns(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["primary_key_columns"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.PrimaryKeyColumns = types.ListValueMust(t, vs)
}

// GetTypeOverrides returns the value of the TypeOverrides field in SyncedTableSyncedTableSpec_SdkV2 as
// a slice of SyncedTableSyncedTableSpecTypeOverride_SdkV2 values.
// If the field is unknown or null, the boolean return value is false.
func (m *SyncedTableSyncedTableSpec_SdkV2) GetTypeOverrides(ctx context.Context) ([]SyncedTableSyncedTableSpecTypeOverride_SdkV2, bool) {
	if m.TypeOverrides.IsNull() || m.TypeOverrides.IsUnknown() {
		return nil, false
	}
	var v []SyncedTableSyncedTableSpecTypeOverride_SdkV2
	d := m.TypeOverrides.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetTypeOverrides sets the value of the TypeOverrides field in SyncedTableSyncedTableSpec_SdkV2.
func (m *SyncedTableSyncedTableSpec_SdkV2) SetTypeOverrides(ctx context.Context, v []SyncedTableSyncedTableSpecTypeOverride_SdkV2) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["type_overrides"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.TypeOverrides = types.ListValueMust(t, vs)
}

// An extra PostgreSQL column to add to the synced table.
type SyncedTableSyncedTableSpecExtraColumn_SdkV2 struct {
	// Name of the column.
	ColumnName types.String `tfsdk:"column_name"`
	// PostgreSQL type of the column, for example "tsvector" or "vector(1024)".
	ColumnType types.String `tfsdk:"column_type"`
	// SQL expression used to compute the column's value, for example
	// "to_tsvector('english', content)".
	Compute types.String `tfsdk:"compute"`

	Maintenance types.String `tfsdk:"maintenance"`
}

func (to *SyncedTableSyncedTableSpecExtraColumn_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from SyncedTableSyncedTableSpecExtraColumn_SdkV2) {
}

func (to *SyncedTableSyncedTableSpecExtraColumn_SdkV2) SyncFieldsDuringRead(ctx context.Context, from SyncedTableSyncedTableSpecExtraColumn_SdkV2) {
}

func (m SyncedTableSyncedTableSpecExtraColumn_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["column_name"] = attrs["column_name"].SetRequired()
	attrs["column_type"] = attrs["column_type"].SetRequired()
	attrs["compute"] = attrs["compute"].SetOptional()
	attrs["maintenance"] = attrs["maintenance"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in SyncedTableSyncedTableSpecExtraColumn.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m SyncedTableSyncedTableSpecExtraColumn_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, SyncedTableSyncedTableSpecExtraColumn_SdkV2
// only implements ToObjectValue() and Type().
func (m SyncedTableSyncedTableSpecExtraColumn_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"column_name": m.ColumnName,
			"column_type": m.ColumnType,
			"compute":     m.Compute,
			"maintenance": m.Maintenance,
		})
}

// Type implements basetypes.ObjectValuable.
func (m SyncedTableSyncedTableSpecExtraColumn_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"column_name": types.StringType,
			"column_type": types.StringType,
			"compute":     types.StringType,
			"maintenance": types.StringType,
		},
	}
}

// Overrides the default Delta-to-PostgreSQL type mapping for a single column.
type SyncedTableSyncedTableSpecTypeOverride_SdkV2 struct {
	// Name of the source column whose target PostgreSQL type should be
	// overridden.
	ColumnName types.String `tfsdk:"column_name"`
	// PostgreSQL-specific target type to use for the column.
	PgType types.String `tfsdk:"pg_type"`
	// Size parameter for the target type, for types that take one (e.g. vector
	// dimension, varchar length). Required when the chosen pg_type needs a
	// size.
	Size types.Int64 `tfsdk:"size"`
}

func (to *SyncedTableSyncedTableSpecTypeOverride_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from SyncedTableSyncedTableSpecTypeOverride_SdkV2) {
}

func (to *SyncedTableSyncedTableSpecTypeOverride_SdkV2) SyncFieldsDuringRead(ctx context.Context, from SyncedTableSyncedTableSpecTypeOverride_SdkV2) {
}

func (m SyncedTableSyncedTableSpecTypeOverride_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["column_name"] = attrs["column_name"].SetRequired()
	attrs["pg_type"] = attrs["pg_type"].SetRequired()
	attrs["size"] = attrs["size"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in SyncedTableSyncedTableSpecTypeOverride.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m SyncedTableSyncedTableSpecTypeOverride_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, SyncedTableSyncedTableSpecTypeOverride_SdkV2
// only implements ToObjectValue() and Type().
func (m SyncedTableSyncedTableSpecTypeOverride_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"column_name": m.ColumnName,
			"pg_type":     m.PgType,
			"size":        m.Size,
		})
}

// Type implements basetypes.ObjectValuable.
func (m SyncedTableSyncedTableSpecTypeOverride_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"column_name": types.StringType,
			"pg_type":     types.StringType,
			"size":        types.Int64Type,
		},
	}
}

type SyncedTableSyncedTableStatus_SdkV2 struct {
	// The state of the synced table.
	DetailedState types.String `tfsdk:"detailed_state"`
	// The last source table Delta version that was successfully synced to the
	// synced table.
	LastProcessedCommitVersion types.Int64 `tfsdk:"last_processed_commit_version"`
	// Summary of the last successful synchronization from source to
	// destination.
	LastSync types.List `tfsdk:"last_sync"`
	// The end timestamp of the last time any data was synchronized from the
	// source table to the synced table. This is when the data is available in
	// the synced table.
	LastSyncTime timetypes.RFC3339 `tfsdk:"last_sync_time"`
	// A text description of the current state of the synced table.
	Message types.String `tfsdk:"message"`
	// Progress of the sync that is currently running, either the initial data
	// load or an update of a triggered or snapshot synced table.
	OngoingSyncProgress types.List `tfsdk:"ongoing_sync_progress"`
	// ID of the associated pipeline.
	PipelineId types.String `tfsdk:"pipeline_id"`
	// The full resource name of the project associated with the table.
	//
	// Format: "projects/{project_id}".
	Project types.String `tfsdk:"project"`
	// The current phase of the data synchronization pipeline.
	ProvisioningPhase types.String `tfsdk:"provisioning_phase"`
	// The provisioning state of the synced table entity in Unity Catalog.
	UnityCatalogProvisioningState types.String `tfsdk:"unity_catalog_provisioning_state"`
}

func (to *SyncedTableSyncedTableStatus_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from SyncedTableSyncedTableStatus_SdkV2) {
	if !from.LastSync.IsNull() && !from.LastSync.IsUnknown() {
		if toLastSync, ok := to.GetLastSync(ctx); ok {
			if fromLastSync, ok := from.GetLastSync(ctx); ok {
				// Recursively sync the fields of LastSync
				toLastSync.SyncFieldsDuringCreateOrUpdate(ctx, fromLastSync)
				to.SetLastSync(ctx, toLastSync)
			}
		}
	}
	if !from.OngoingSyncProgress.IsNull() && !from.OngoingSyncProgress.IsUnknown() {
		if toOngoingSyncProgress, ok := to.GetOngoingSyncProgress(ctx); ok {
			if fromOngoingSyncProgress, ok := from.GetOngoingSyncProgress(ctx); ok {
				// Recursively sync the fields of OngoingSyncProgress
				toOngoingSyncProgress.SyncFieldsDuringCreateOrUpdate(ctx, fromOngoingSyncProgress)
				to.SetOngoingSyncProgress(ctx, toOngoingSyncProgress)
			}
		}
	}
}

func (to *SyncedTableSyncedTableStatus_SdkV2) SyncFieldsDuringRead(ctx context.Context, from SyncedTableSyncedTableStatus_SdkV2) {
	if !from.LastSync.IsNull() && !from.LastSync.IsUnknown() {
		if toLastSync, ok := to.GetLastSync(ctx); ok {
			if fromLastSync, ok := from.GetLastSync(ctx); ok {
				toLastSync.SyncFieldsDuringRead(ctx, fromLastSync)
				to.SetLastSync(ctx, toLastSync)
			}
		}
	}
	if !from.OngoingSyncProgress.IsNull() && !from.OngoingSyncProgress.IsUnknown() {
		if toOngoingSyncProgress, ok := to.GetOngoingSyncProgress(ctx); ok {
			if fromOngoingSyncProgress, ok := from.GetOngoingSyncProgress(ctx); ok {
				toOngoingSyncProgress.SyncFieldsDuringRead(ctx, fromOngoingSyncProgress)
				to.SetOngoingSyncProgress(ctx, toOngoingSyncProgress)
			}
		}
	}
}

func (m SyncedTableSyncedTableStatus_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["detailed_state"] = attrs["detailed_state"].SetComputed()
	attrs["last_processed_commit_version"] = attrs["last_processed_commit_version"].SetComputed()
	attrs["last_sync"] = attrs["last_sync"].SetComputed()
	attrs["last_sync"] = attrs["last_sync"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["last_sync_time"] = attrs["last_sync_time"].SetComputed()
	attrs["message"] = attrs["message"].SetComputed()
	attrs["ongoing_sync_progress"] = attrs["ongoing_sync_progress"].SetComputed()
	attrs["ongoing_sync_progress"] = attrs["ongoing_sync_progress"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["pipeline_id"] = attrs["pipeline_id"].SetComputed()
	attrs["project"] = attrs["project"].SetComputed()
	attrs["provisioning_phase"] = attrs["provisioning_phase"].SetComputed()
	attrs["unity_catalog_provisioning_state"] = attrs["unity_catalog_provisioning_state"].SetComputed()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in SyncedTableSyncedTableStatus.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m SyncedTableSyncedTableStatus_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"last_sync":             reflect.TypeFor[SyncedTablePosition_SdkV2](),
		"ongoing_sync_progress": reflect.TypeFor[SyncedTablePipelineProgress_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, SyncedTableSyncedTableStatus_SdkV2
// only implements ToObjectValue() and Type().
func (m SyncedTableSyncedTableStatus_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"detailed_state":                   m.DetailedState,
			"last_processed_commit_version":    m.LastProcessedCommitVersion,
			"last_sync":                        m.LastSync,
			"last_sync_time":                   m.LastSyncTime,
			"message":                          m.Message,
			"ongoing_sync_progress":            m.OngoingSyncProgress,
			"pipeline_id":                      m.PipelineId,
			"project":                          m.Project,
			"provisioning_phase":               m.ProvisioningPhase,
			"unity_catalog_provisioning_state": m.UnityCatalogProvisioningState,
		})
}

// Type implements basetypes.ObjectValuable.
func (m SyncedTableSyncedTableStatus_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"detailed_state":                types.StringType,
			"last_processed_commit_version": types.Int64Type,
			"last_sync": basetypes.ListType{
				ElemType: SyncedTablePosition_SdkV2{}.Type(ctx),
			},
			"last_sync_time": timetypes.RFC3339{}.Type(ctx),
			"message":        types.StringType,
			"ongoing_sync_progress": basetypes.ListType{
				ElemType: SyncedTablePipelineProgress_SdkV2{}.Type(ctx),
			},
			"pipeline_id":                      types.StringType,
			"project":                          types.StringType,
			"provisioning_phase":               types.StringType,
			"unity_catalog_provisioning_state": types.StringType,
		},
	}
}

// GetLastSync returns the value of the LastSync field in SyncedTableSyncedTableStatus_SdkV2 as
// a SyncedTablePosition_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *SyncedTableSyncedTableStatus_SdkV2) GetLastSync(ctx context.Context) (SyncedTablePosition_SdkV2, bool) {
	var e SyncedTablePosition_SdkV2
	if m.LastSync.IsNull() || m.LastSync.IsUnknown() {
		return e, false
	}
	var v []SyncedTablePosition_SdkV2
	d := m.LastSync.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetLastSync sets the value of the LastSync field in SyncedTableSyncedTableStatus_SdkV2.
func (m *SyncedTableSyncedTableStatus_SdkV2) SetLastSync(ctx context.Context, v SyncedTablePosition_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["last_sync"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.LastSync = types.ListValueMust(t, vs)
}

// GetOngoingSyncProgress returns the value of the OngoingSyncProgress field in SyncedTableSyncedTableStatus_SdkV2 as
// a SyncedTablePipelineProgress_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *SyncedTableSyncedTableStatus_SdkV2) GetOngoingSyncProgress(ctx context.Context) (SyncedTablePipelineProgress_SdkV2, bool) {
	var e SyncedTablePipelineProgress_SdkV2
	if m.OngoingSyncProgress.IsNull() || m.OngoingSyncProgress.IsUnknown() {
		return e, false
	}
	var v []SyncedTablePipelineProgress_SdkV2
	d := m.OngoingSyncProgress.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetOngoingSyncProgress sets the value of the OngoingSyncProgress field in SyncedTableSyncedTableStatus_SdkV2.
func (m *SyncedTableSyncedTableStatus_SdkV2) SetOngoingSyncProgress(ctx context.Context, v SyncedTablePipelineProgress_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["ongoing_sync_progress"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.OngoingSyncProgress = types.ListValueMust(t, vs)
}

type UndeleteBranchRequest_SdkV2 struct {
	// The full resource path of the branch to undelete. Format:
	// projects/{project_id}/branches/{branch_id}
	Name types.String `tfsdk:"-"`
}

func (to *UndeleteBranchRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from UndeleteBranchRequest_SdkV2) {
}

func (to *UndeleteBranchRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from UndeleteBranchRequest_SdkV2) {
}

func (m UndeleteBranchRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["name"] = attrs["name"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in UndeleteBranchRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m UndeleteBranchRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, UndeleteBranchRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m UndeleteBranchRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"name": m.Name,
		})
}

// Type implements basetypes.ObjectValuable.
func (m UndeleteBranchRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"name": types.StringType,
		},
	}
}

// Request to restore a soft-deleted migration before it is permanently purged.
type UndeleteMigrationRequest_SdkV2 struct {
	// Required. The migration resource name, in the format
	// `migrations/{migration}`.
	Name types.String `tfsdk:"-"`
}

func (to *UndeleteMigrationRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from UndeleteMigrationRequest_SdkV2) {
}

func (to *UndeleteMigrationRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from UndeleteMigrationRequest_SdkV2) {
}

func (m UndeleteMigrationRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["name"] = attrs["name"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in UndeleteMigrationRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m UndeleteMigrationRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, UndeleteMigrationRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m UndeleteMigrationRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"name": m.Name,
		})
}

// Type implements basetypes.ObjectValuable.
func (m UndeleteMigrationRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"name": types.StringType,
		},
	}
}

// Response produced after a soft-deleted migration is restored.
type UndeleteMigrationResponse_SdkV2 struct {
	// The restored migration.
	Migration types.List `tfsdk:"migration"`
}

func (to *UndeleteMigrationResponse_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from UndeleteMigrationResponse_SdkV2) {
	if !from.Migration.IsNull() && !from.Migration.IsUnknown() {
		if toMigration, ok := to.GetMigration(ctx); ok {
			if fromMigration, ok := from.GetMigration(ctx); ok {
				// Recursively sync the fields of Migration
				toMigration.SyncFieldsDuringCreateOrUpdate(ctx, fromMigration)
				to.SetMigration(ctx, toMigration)
			}
		}
	}
}

func (to *UndeleteMigrationResponse_SdkV2) SyncFieldsDuringRead(ctx context.Context, from UndeleteMigrationResponse_SdkV2) {
	if !from.Migration.IsNull() && !from.Migration.IsUnknown() {
		if toMigration, ok := to.GetMigration(ctx); ok {
			if fromMigration, ok := from.GetMigration(ctx); ok {
				toMigration.SyncFieldsDuringRead(ctx, fromMigration)
				to.SetMigration(ctx, toMigration)
			}
		}
	}
}

func (m UndeleteMigrationResponse_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["migration"] = attrs["migration"].SetComputed()
	attrs["migration"] = attrs["migration"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in UndeleteMigrationResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m UndeleteMigrationResponse_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"migration": reflect.TypeFor[Migration_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, UndeleteMigrationResponse_SdkV2
// only implements ToObjectValue() and Type().
func (m UndeleteMigrationResponse_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"migration": m.Migration,
		})
}

// Type implements basetypes.ObjectValuable.
func (m UndeleteMigrationResponse_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"migration": basetypes.ListType{
				ElemType: Migration_SdkV2{}.Type(ctx),
			},
		},
	}
}

// GetMigration returns the value of the Migration field in UndeleteMigrationResponse_SdkV2 as
// a Migration_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *UndeleteMigrationResponse_SdkV2) GetMigration(ctx context.Context) (Migration_SdkV2, bool) {
	var e Migration_SdkV2
	if m.Migration.IsNull() || m.Migration.IsUnknown() {
		return e, false
	}
	var v []Migration_SdkV2
	d := m.Migration.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetMigration sets the value of the Migration field in UndeleteMigrationResponse_SdkV2.
func (m *UndeleteMigrationResponse_SdkV2) SetMigration(ctx context.Context, v Migration_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["migration"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Migration = types.ListValueMust(t, vs)
}

// Request to restore a soft-deleted project within its retention period.
type UndeleteProjectRequest_SdkV2 struct {
	// The full resource path of the project to undelete. Format:
	// projects/{project_id}
	Name types.String `tfsdk:"-"`
}

func (to *UndeleteProjectRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from UndeleteProjectRequest_SdkV2) {
}

func (to *UndeleteProjectRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from UndeleteProjectRequest_SdkV2) {
}

func (m UndeleteProjectRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["name"] = attrs["name"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in UndeleteProjectRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m UndeleteProjectRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, UndeleteProjectRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m UndeleteProjectRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"name": m.Name,
		})
}

// Type implements basetypes.ObjectValuable.
func (m UndeleteProjectRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"name": types.StringType,
		},
	}
}

type UpdateBranchRequest_SdkV2 struct {
	// The Branch to update.
	//
	// The branch's `name` field is used to identify the branch to update.
	// Format: projects/{project_id}/branches/{branch_id}
	Branch types.List `tfsdk:"branch"`
	// Output only. The full resource path of the branch. Format:
	// projects/{project_id}/branches/{branch_id}
	Name types.String `tfsdk:"-"`
	// The list of fields to update.
	UpdateMask types.String `tfsdk:"-"`
}

func (to *UpdateBranchRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from UpdateBranchRequest_SdkV2) {
	if !from.Branch.IsNull() && !from.Branch.IsUnknown() {
		if toBranch, ok := to.GetBranch(ctx); ok {
			if fromBranch, ok := from.GetBranch(ctx); ok {
				// Recursively sync the fields of Branch
				toBranch.SyncFieldsDuringCreateOrUpdate(ctx, fromBranch)
				to.SetBranch(ctx, toBranch)
			}
		}
	}
}

func (to *UpdateBranchRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from UpdateBranchRequest_SdkV2) {
	if !from.Branch.IsNull() && !from.Branch.IsUnknown() {
		if toBranch, ok := to.GetBranch(ctx); ok {
			if fromBranch, ok := from.GetBranch(ctx); ok {
				toBranch.SyncFieldsDuringRead(ctx, fromBranch)
				to.SetBranch(ctx, toBranch)
			}
		}
	}
}

func (m UpdateBranchRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["branch"] = attrs["branch"].SetRequired()
	attrs["branch"] = attrs["branch"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["name"] = attrs["name"].SetRequired()
	attrs["update_mask"] = attrs["update_mask"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in UpdateBranchRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m UpdateBranchRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"branch": reflect.TypeFor[Branch_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, UpdateBranchRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m UpdateBranchRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"branch":      m.Branch,
			"name":        m.Name,
			"update_mask": m.UpdateMask,
		})
}

// Type implements basetypes.ObjectValuable.
func (m UpdateBranchRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"branch": basetypes.ListType{
				ElemType: Branch_SdkV2{}.Type(ctx),
			},
			"name":        types.StringType,
			"update_mask": types.StringType,
		},
	}
}

// GetBranch returns the value of the Branch field in UpdateBranchRequest_SdkV2 as
// a Branch_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *UpdateBranchRequest_SdkV2) GetBranch(ctx context.Context) (Branch_SdkV2, bool) {
	var e Branch_SdkV2
	if m.Branch.IsNull() || m.Branch.IsUnknown() {
		return e, false
	}
	var v []Branch_SdkV2
	d := m.Branch.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetBranch sets the value of the Branch field in UpdateBranchRequest_SdkV2.
func (m *UpdateBranchRequest_SdkV2) SetBranch(ctx context.Context, v Branch_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["branch"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Branch = types.ListValueMust(t, vs)
}

type UpdateDataApiRequest_SdkV2 struct {
	// The Data API configuration to update. The data_api's `name` field
	// identifies the resource.
	DataApi types.List `tfsdk:"data_api"`
	// Resource name:
	// projects/{project_id}/branches/{branch_id}/databases/{database_id}/data-api
	Name types.String `tfsdk:"-"`
	// The list of fields to update.
	UpdateMask types.String `tfsdk:"-"`
}

func (to *UpdateDataApiRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from UpdateDataApiRequest_SdkV2) {
	if !from.DataApi.IsNull() && !from.DataApi.IsUnknown() {
		if toDataApi, ok := to.GetDataApi(ctx); ok {
			if fromDataApi, ok := from.GetDataApi(ctx); ok {
				// Recursively sync the fields of DataApi
				toDataApi.SyncFieldsDuringCreateOrUpdate(ctx, fromDataApi)
				to.SetDataApi(ctx, toDataApi)
			}
		}
	}
}

func (to *UpdateDataApiRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from UpdateDataApiRequest_SdkV2) {
	if !from.DataApi.IsNull() && !from.DataApi.IsUnknown() {
		if toDataApi, ok := to.GetDataApi(ctx); ok {
			if fromDataApi, ok := from.GetDataApi(ctx); ok {
				toDataApi.SyncFieldsDuringRead(ctx, fromDataApi)
				to.SetDataApi(ctx, toDataApi)
			}
		}
	}
}

func (m UpdateDataApiRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["data_api"] = attrs["data_api"].SetRequired()
	attrs["data_api"] = attrs["data_api"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["name"] = attrs["name"].SetRequired()
	attrs["update_mask"] = attrs["update_mask"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in UpdateDataApiRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m UpdateDataApiRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"data_api": reflect.TypeFor[DataApi_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, UpdateDataApiRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m UpdateDataApiRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"data_api":    m.DataApi,
			"name":        m.Name,
			"update_mask": m.UpdateMask,
		})
}

// Type implements basetypes.ObjectValuable.
func (m UpdateDataApiRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"data_api": basetypes.ListType{
				ElemType: DataApi_SdkV2{}.Type(ctx),
			},
			"name":        types.StringType,
			"update_mask": types.StringType,
		},
	}
}

// GetDataApi returns the value of the DataApi field in UpdateDataApiRequest_SdkV2 as
// a DataApi_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *UpdateDataApiRequest_SdkV2) GetDataApi(ctx context.Context) (DataApi_SdkV2, bool) {
	var e DataApi_SdkV2
	if m.DataApi.IsNull() || m.DataApi.IsUnknown() {
		return e, false
	}
	var v []DataApi_SdkV2
	d := m.DataApi.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetDataApi sets the value of the DataApi field in UpdateDataApiRequest_SdkV2.
func (m *UpdateDataApiRequest_SdkV2) SetDataApi(ctx context.Context, v DataApi_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["data_api"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.DataApi = types.ListValueMust(t, vs)
}

type UpdateDatabaseRequest_SdkV2 struct {
	// The Database to update.
	//
	// The database's `name` field is used to identify the database to update.
	// Format:
	// projects/{project_id}/branches/{branch_id}/databases/{database_id}
	Database types.List `tfsdk:"database"`
	// The resource name of the database. Format:
	// projects/{project_id}/branches/{branch_id}/databases/{database_id}
	Name types.String `tfsdk:"-"`
	// The list of fields to update. The updatable fields are `spec.role` and
	// `spec.postgres_database`.
	UpdateMask types.String `tfsdk:"-"`
}

func (to *UpdateDatabaseRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from UpdateDatabaseRequest_SdkV2) {
	if !from.Database.IsNull() && !from.Database.IsUnknown() {
		if toDatabase, ok := to.GetDatabase(ctx); ok {
			if fromDatabase, ok := from.GetDatabase(ctx); ok {
				// Recursively sync the fields of Database
				toDatabase.SyncFieldsDuringCreateOrUpdate(ctx, fromDatabase)
				to.SetDatabase(ctx, toDatabase)
			}
		}
	}
}

func (to *UpdateDatabaseRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from UpdateDatabaseRequest_SdkV2) {
	if !from.Database.IsNull() && !from.Database.IsUnknown() {
		if toDatabase, ok := to.GetDatabase(ctx); ok {
			if fromDatabase, ok := from.GetDatabase(ctx); ok {
				toDatabase.SyncFieldsDuringRead(ctx, fromDatabase)
				to.SetDatabase(ctx, toDatabase)
			}
		}
	}
}

func (m UpdateDatabaseRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["database"] = attrs["database"].SetRequired()
	attrs["database"] = attrs["database"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["name"] = attrs["name"].SetRequired()
	attrs["update_mask"] = attrs["update_mask"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in UpdateDatabaseRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m UpdateDatabaseRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"database": reflect.TypeFor[Database_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, UpdateDatabaseRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m UpdateDatabaseRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"database":    m.Database,
			"name":        m.Name,
			"update_mask": m.UpdateMask,
		})
}

// Type implements basetypes.ObjectValuable.
func (m UpdateDatabaseRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"database": basetypes.ListType{
				ElemType: Database_SdkV2{}.Type(ctx),
			},
			"name":        types.StringType,
			"update_mask": types.StringType,
		},
	}
}

// GetDatabase returns the value of the Database field in UpdateDatabaseRequest_SdkV2 as
// a Database_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *UpdateDatabaseRequest_SdkV2) GetDatabase(ctx context.Context) (Database_SdkV2, bool) {
	var e Database_SdkV2
	if m.Database.IsNull() || m.Database.IsUnknown() {
		return e, false
	}
	var v []Database_SdkV2
	d := m.Database.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetDatabase sets the value of the Database field in UpdateDatabaseRequest_SdkV2.
func (m *UpdateDatabaseRequest_SdkV2) SetDatabase(ctx context.Context, v Database_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["database"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Database = types.ListValueMust(t, vs)
}

type UpdateEndpointRequest_SdkV2 struct {
	// The Endpoint to update.
	//
	// The endpoint's `name` field is used to identify the endpoint to update.
	// Format:
	// projects/{project_id}/branches/{branch_id}/endpoints/{endpoint_id}
	Endpoint types.List `tfsdk:"endpoint"`
	// Output only. The full resource path of the endpoint. Format:
	// projects/{project_id}/branches/{branch_id}/endpoints/{endpoint_id}
	Name types.String `tfsdk:"-"`
	// The fields to update, as paths relative to the endpoint, for example
	// `spec.autoscaling_limit_max_cu`. Pass `spec` to update every field that
	// is set in `spec`. Only fields under `spec` can be updated. To change the
	// suspension setting, include `spec.suspension` or the specific suspension
	// field.
	UpdateMask types.String `tfsdk:"-"`
}

func (to *UpdateEndpointRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from UpdateEndpointRequest_SdkV2) {
	if !from.Endpoint.IsNull() && !from.Endpoint.IsUnknown() {
		if toEndpoint, ok := to.GetEndpoint(ctx); ok {
			if fromEndpoint, ok := from.GetEndpoint(ctx); ok {
				// Recursively sync the fields of Endpoint
				toEndpoint.SyncFieldsDuringCreateOrUpdate(ctx, fromEndpoint)
				to.SetEndpoint(ctx, toEndpoint)
			}
		}
	}
}

func (to *UpdateEndpointRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from UpdateEndpointRequest_SdkV2) {
	if !from.Endpoint.IsNull() && !from.Endpoint.IsUnknown() {
		if toEndpoint, ok := to.GetEndpoint(ctx); ok {
			if fromEndpoint, ok := from.GetEndpoint(ctx); ok {
				toEndpoint.SyncFieldsDuringRead(ctx, fromEndpoint)
				to.SetEndpoint(ctx, toEndpoint)
			}
		}
	}
}

func (m UpdateEndpointRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["endpoint"] = attrs["endpoint"].SetRequired()
	attrs["endpoint"] = attrs["endpoint"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["name"] = attrs["name"].SetRequired()
	attrs["update_mask"] = attrs["update_mask"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in UpdateEndpointRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m UpdateEndpointRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"endpoint": reflect.TypeFor[Endpoint_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, UpdateEndpointRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m UpdateEndpointRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"endpoint":    m.Endpoint,
			"name":        m.Name,
			"update_mask": m.UpdateMask,
		})
}

// Type implements basetypes.ObjectValuable.
func (m UpdateEndpointRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"endpoint": basetypes.ListType{
				ElemType: Endpoint_SdkV2{}.Type(ctx),
			},
			"name":        types.StringType,
			"update_mask": types.StringType,
		},
	}
}

// GetEndpoint returns the value of the Endpoint field in UpdateEndpointRequest_SdkV2 as
// a Endpoint_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *UpdateEndpointRequest_SdkV2) GetEndpoint(ctx context.Context) (Endpoint_SdkV2, bool) {
	var e Endpoint_SdkV2
	if m.Endpoint.IsNull() || m.Endpoint.IsUnknown() {
		return e, false
	}
	var v []Endpoint_SdkV2
	d := m.Endpoint.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetEndpoint sets the value of the Endpoint field in UpdateEndpointRequest_SdkV2.
func (m *UpdateEndpointRequest_SdkV2) SetEndpoint(ctx context.Context, v Endpoint_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["endpoint"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Endpoint = types.ListValueMust(t, vs)
}

type UpdateMigrationRequest_SdkV2 struct {
	// Required. The migration containing the user-owned fields to update.
	Migration types.List `tfsdk:"migration"`
	// The migration resource name, in the format `migrations/{migration}`.
	Name types.String `tfsdk:"-"`
	// Required. The fields to update.
	UpdateMask types.String `tfsdk:"-"`
}

func (to *UpdateMigrationRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from UpdateMigrationRequest_SdkV2) {
	if !from.Migration.IsNull() && !from.Migration.IsUnknown() {
		if toMigration, ok := to.GetMigration(ctx); ok {
			if fromMigration, ok := from.GetMigration(ctx); ok {
				// Recursively sync the fields of Migration
				toMigration.SyncFieldsDuringCreateOrUpdate(ctx, fromMigration)
				to.SetMigration(ctx, toMigration)
			}
		}
	}
}

func (to *UpdateMigrationRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from UpdateMigrationRequest_SdkV2) {
	if !from.Migration.IsNull() && !from.Migration.IsUnknown() {
		if toMigration, ok := to.GetMigration(ctx); ok {
			if fromMigration, ok := from.GetMigration(ctx); ok {
				toMigration.SyncFieldsDuringRead(ctx, fromMigration)
				to.SetMigration(ctx, toMigration)
			}
		}
	}
}

func (m UpdateMigrationRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["migration"] = attrs["migration"].SetRequired()
	attrs["migration"] = attrs["migration"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["name"] = attrs["name"].SetRequired()
	attrs["update_mask"] = attrs["update_mask"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in UpdateMigrationRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m UpdateMigrationRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"migration": reflect.TypeFor[Migration_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, UpdateMigrationRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m UpdateMigrationRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"migration":   m.Migration,
			"name":        m.Name,
			"update_mask": m.UpdateMask,
		})
}

// Type implements basetypes.ObjectValuable.
func (m UpdateMigrationRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"migration": basetypes.ListType{
				ElemType: Migration_SdkV2{}.Type(ctx),
			},
			"name":        types.StringType,
			"update_mask": types.StringType,
		},
	}
}

// GetMigration returns the value of the Migration field in UpdateMigrationRequest_SdkV2 as
// a Migration_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *UpdateMigrationRequest_SdkV2) GetMigration(ctx context.Context) (Migration_SdkV2, bool) {
	var e Migration_SdkV2
	if m.Migration.IsNull() || m.Migration.IsUnknown() {
		return e, false
	}
	var v []Migration_SdkV2
	d := m.Migration.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetMigration sets the value of the Migration field in UpdateMigrationRequest_SdkV2.
func (m *UpdateMigrationRequest_SdkV2) SetMigration(ctx context.Context, v Migration_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["migration"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Migration = types.ListValueMust(t, vs)
}

type UpdateProjectRequest_SdkV2 struct {
	// Output only. The full resource path of the project. Format:
	// projects/{project_id}
	Name types.String `tfsdk:"-"`
	// The Project to update.
	//
	// The project's `name` field is used to identify the project to update.
	// Format: projects/{project_id}
	Project types.List `tfsdk:"project"`
	// The fields to update, as paths relative to the project, for example
	// `spec.display_name`. Pass `*` to update every field that is set in the
	// request. Only fields under `spec` can be updated.
	UpdateMask types.String `tfsdk:"-"`
}

func (to *UpdateProjectRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from UpdateProjectRequest_SdkV2) {
	if !from.Project.IsNull() && !from.Project.IsUnknown() {
		if toProject, ok := to.GetProject(ctx); ok {
			if fromProject, ok := from.GetProject(ctx); ok {
				// Recursively sync the fields of Project
				toProject.SyncFieldsDuringCreateOrUpdate(ctx, fromProject)
				to.SetProject(ctx, toProject)
			}
		}
	}
}

func (to *UpdateProjectRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from UpdateProjectRequest_SdkV2) {
	if !from.Project.IsNull() && !from.Project.IsUnknown() {
		if toProject, ok := to.GetProject(ctx); ok {
			if fromProject, ok := from.GetProject(ctx); ok {
				toProject.SyncFieldsDuringRead(ctx, fromProject)
				to.SetProject(ctx, toProject)
			}
		}
	}
}

func (m UpdateProjectRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["project"] = attrs["project"].SetRequired()
	attrs["project"] = attrs["project"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["name"] = attrs["name"].SetRequired()
	attrs["update_mask"] = attrs["update_mask"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in UpdateProjectRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m UpdateProjectRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"project": reflect.TypeFor[Project_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, UpdateProjectRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m UpdateProjectRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"name":        m.Name,
			"project":     m.Project,
			"update_mask": m.UpdateMask,
		})
}

// Type implements basetypes.ObjectValuable.
func (m UpdateProjectRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"name": types.StringType,
			"project": basetypes.ListType{
				ElemType: Project_SdkV2{}.Type(ctx),
			},
			"update_mask": types.StringType,
		},
	}
}

// GetProject returns the value of the Project field in UpdateProjectRequest_SdkV2 as
// a Project_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *UpdateProjectRequest_SdkV2) GetProject(ctx context.Context) (Project_SdkV2, bool) {
	var e Project_SdkV2
	if m.Project.IsNull() || m.Project.IsUnknown() {
		return e, false
	}
	var v []Project_SdkV2
	d := m.Project.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetProject sets the value of the Project field in UpdateProjectRequest_SdkV2.
func (m *UpdateProjectRequest_SdkV2) SetProject(ctx context.Context, v Project_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["project"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Project = types.ListValueMust(t, vs)
}

type UpdateRoleRequest_SdkV2 struct {
	// Output only. The full resource path of the role. Format:
	// projects/{project_id}/branches/{branch_id}/roles/{role_id}
	Name types.String `tfsdk:"-"`
	// The Postgres Role to update.
	//
	// The role's `name` field is used to identify the role to update. Format:
	// projects/{project_id}/branches/{branch_id}/roles/{role_id}
	Role types.List `tfsdk:"role"`
	// The list of fields to update. Supported fields are
	// `spec.membership_roles`, `spec.attributes.createdb`,
	// `spec.attributes.createrole`, and `spec.attributes.bypassrls`.
	//
	// `spec.identity_type`, `spec.auth_method`, and `spec.postgres_role` cannot
	// be changed. Including an immutable field as an explicit path in
	// update_mask returns INVALID_PARAMETER_VALUE. With `*` or masks containing
	// only mutable fields, supplied values for these immutable fields are
	// ignored. `*` by itself selects all supported mutable fields. For this
	// mask, all three attributes (`createdb`, `createrole`, and `bypassrls`)
	// must be supplied; omitting any returns an INVALID_PARAMETER_VALUE error.
	// The `*` mask replaces `membership_roles`. Omitting it or supplying an
	// empty list clears all memberships, including `DATABRICKS_SUPERUSER`.
	UpdateMask types.String `tfsdk:"-"`
}

func (to *UpdateRoleRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from UpdateRoleRequest_SdkV2) {
	if !from.Role.IsNull() && !from.Role.IsUnknown() {
		if toRole, ok := to.GetRole(ctx); ok {
			if fromRole, ok := from.GetRole(ctx); ok {
				// Recursively sync the fields of Role
				toRole.SyncFieldsDuringCreateOrUpdate(ctx, fromRole)
				to.SetRole(ctx, toRole)
			}
		}
	}
}

func (to *UpdateRoleRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from UpdateRoleRequest_SdkV2) {
	if !from.Role.IsNull() && !from.Role.IsUnknown() {
		if toRole, ok := to.GetRole(ctx); ok {
			if fromRole, ok := from.GetRole(ctx); ok {
				toRole.SyncFieldsDuringRead(ctx, fromRole)
				to.SetRole(ctx, toRole)
			}
		}
	}
}

func (m UpdateRoleRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["role"] = attrs["role"].SetRequired()
	attrs["role"] = attrs["role"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["name"] = attrs["name"].SetRequired()
	attrs["update_mask"] = attrs["update_mask"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in UpdateRoleRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m UpdateRoleRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"role": reflect.TypeFor[Role_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, UpdateRoleRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m UpdateRoleRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"name":        m.Name,
			"role":        m.Role,
			"update_mask": m.UpdateMask,
		})
}

// Type implements basetypes.ObjectValuable.
func (m UpdateRoleRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"name": types.StringType,
			"role": basetypes.ListType{
				ElemType: Role_SdkV2{}.Type(ctx),
			},
			"update_mask": types.StringType,
		},
	}
}

// GetRole returns the value of the Role field in UpdateRoleRequest_SdkV2 as
// a Role_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *UpdateRoleRequest_SdkV2) GetRole(ctx context.Context) (Role_SdkV2, bool) {
	var e Role_SdkV2
	if m.Role.IsNull() || m.Role.IsUnknown() {
		return e, false
	}
	var v []Role_SdkV2
	d := m.Role.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetRole sets the value of the Role field in UpdateRoleRequest_SdkV2.
func (m *UpdateRoleRequest_SdkV2) SetRole(ctx context.Context, v Role_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["role"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Role = types.ListValueMust(t, vs)
}

type UpdateSnapshotScheduleRequest_SdkV2 struct {
	// The resource name of the branch's snapshot schedule. Format:
	// projects/{project_id}/branches/{branch_id}/snapshot-schedule
	Name types.String `tfsdk:"-"`
	// The snapshot schedule to set. Its `name` identifies the branch. Format:
	// projects/{project_id}/branches/{branch_id}/snapshot-schedule
	SnapshotSchedule types.List `tfsdk:"snapshot_schedule"`
	// Fields to update. The only updatable path is `schedule`, which replaces
	// the entire set of cadences.
	UpdateMask types.String `tfsdk:"-"`
}

func (to *UpdateSnapshotScheduleRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from UpdateSnapshotScheduleRequest_SdkV2) {
	if !from.SnapshotSchedule.IsNull() && !from.SnapshotSchedule.IsUnknown() {
		if toSnapshotSchedule, ok := to.GetSnapshotSchedule(ctx); ok {
			if fromSnapshotSchedule, ok := from.GetSnapshotSchedule(ctx); ok {
				// Recursively sync the fields of SnapshotSchedule
				toSnapshotSchedule.SyncFieldsDuringCreateOrUpdate(ctx, fromSnapshotSchedule)
				to.SetSnapshotSchedule(ctx, toSnapshotSchedule)
			}
		}
	}
}

func (to *UpdateSnapshotScheduleRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from UpdateSnapshotScheduleRequest_SdkV2) {
	if !from.SnapshotSchedule.IsNull() && !from.SnapshotSchedule.IsUnknown() {
		if toSnapshotSchedule, ok := to.GetSnapshotSchedule(ctx); ok {
			if fromSnapshotSchedule, ok := from.GetSnapshotSchedule(ctx); ok {
				toSnapshotSchedule.SyncFieldsDuringRead(ctx, fromSnapshotSchedule)
				to.SetSnapshotSchedule(ctx, toSnapshotSchedule)
			}
		}
	}
}

func (m UpdateSnapshotScheduleRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["snapshot_schedule"] = attrs["snapshot_schedule"].SetRequired()
	attrs["snapshot_schedule"] = attrs["snapshot_schedule"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["name"] = attrs["name"].SetRequired()
	attrs["update_mask"] = attrs["update_mask"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in UpdateSnapshotScheduleRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m UpdateSnapshotScheduleRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"snapshot_schedule": reflect.TypeFor[SnapshotSchedule_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, UpdateSnapshotScheduleRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m UpdateSnapshotScheduleRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"name":              m.Name,
			"snapshot_schedule": m.SnapshotSchedule,
			"update_mask":       m.UpdateMask,
		})
}

// Type implements basetypes.ObjectValuable.
func (m UpdateSnapshotScheduleRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"name": types.StringType,
			"snapshot_schedule": basetypes.ListType{
				ElemType: SnapshotSchedule_SdkV2{}.Type(ctx),
			},
			"update_mask": types.StringType,
		},
	}
}

// GetSnapshotSchedule returns the value of the SnapshotSchedule field in UpdateSnapshotScheduleRequest_SdkV2 as
// a SnapshotSchedule_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *UpdateSnapshotScheduleRequest_SdkV2) GetSnapshotSchedule(ctx context.Context) (SnapshotSchedule_SdkV2, bool) {
	var e SnapshotSchedule_SdkV2
	if m.SnapshotSchedule.IsNull() || m.SnapshotSchedule.IsUnknown() {
		return e, false
	}
	var v []SnapshotSchedule_SdkV2
	d := m.SnapshotSchedule.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetSnapshotSchedule sets the value of the SnapshotSchedule field in UpdateSnapshotScheduleRequest_SdkV2.
func (m *UpdateSnapshotScheduleRequest_SdkV2) SetSnapshotSchedule(ctx context.Context, v SnapshotSchedule_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["snapshot_schedule"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.SnapshotSchedule = types.ListValueMust(t, vs)
}

type UpdateSyncedTableRequest_SdkV2 struct {
	// The full resource name of the synced table, where (catalog, schema,
	// table) are the Unity Catalog names of the synced table.
	//
	// Format: "synced_tables/{catalog}.{schema}.{table}".
	//
	// For the corresponding source table in Unity Catalog, look for the
	// "source_table_full_name" attribute.
	Name types.String `tfsdk:"-"`

	SyncedTable types.List `tfsdk:"synced_table"`
	// The list of fields to update. Updatable paths include
	// spec.accelerated_sync and *.
	UpdateMask types.String `tfsdk:"-"`
}

func (to *UpdateSyncedTableRequest_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from UpdateSyncedTableRequest_SdkV2) {
	if !from.SyncedTable.IsNull() && !from.SyncedTable.IsUnknown() {
		if toSyncedTable, ok := to.GetSyncedTable(ctx); ok {
			if fromSyncedTable, ok := from.GetSyncedTable(ctx); ok {
				// Recursively sync the fields of SyncedTable
				toSyncedTable.SyncFieldsDuringCreateOrUpdate(ctx, fromSyncedTable)
				to.SetSyncedTable(ctx, toSyncedTable)
			}
		}
	}
}

func (to *UpdateSyncedTableRequest_SdkV2) SyncFieldsDuringRead(ctx context.Context, from UpdateSyncedTableRequest_SdkV2) {
	if !from.SyncedTable.IsNull() && !from.SyncedTable.IsUnknown() {
		if toSyncedTable, ok := to.GetSyncedTable(ctx); ok {
			if fromSyncedTable, ok := from.GetSyncedTable(ctx); ok {
				toSyncedTable.SyncFieldsDuringRead(ctx, fromSyncedTable)
				to.SetSyncedTable(ctx, toSyncedTable)
			}
		}
	}
}

func (m UpdateSyncedTableRequest_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["synced_table"] = attrs["synced_table"].SetRequired()
	attrs["synced_table"] = attrs["synced_table"].(tfschema.ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(tfschema.AttributeBuilder)
	attrs["name"] = attrs["name"].SetRequired()
	attrs["update_mask"] = attrs["update_mask"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in UpdateSyncedTableRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m UpdateSyncedTableRequest_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"synced_table": reflect.TypeFor[SyncedTable_SdkV2](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, UpdateSyncedTableRequest_SdkV2
// only implements ToObjectValue() and Type().
func (m UpdateSyncedTableRequest_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"name":         m.Name,
			"synced_table": m.SyncedTable,
			"update_mask":  m.UpdateMask,
		})
}

// Type implements basetypes.ObjectValuable.
func (m UpdateSyncedTableRequest_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"name": types.StringType,
			"synced_table": basetypes.ListType{
				ElemType: SyncedTable_SdkV2{}.Type(ctx),
			},
			"update_mask": types.StringType,
		},
	}
}

// GetSyncedTable returns the value of the SyncedTable field in UpdateSyncedTableRequest_SdkV2 as
// a SyncedTable_SdkV2 value.
// If the field is unknown or null, the boolean return value is false.
func (m *UpdateSyncedTableRequest_SdkV2) GetSyncedTable(ctx context.Context) (SyncedTable_SdkV2, bool) {
	var e SyncedTable_SdkV2
	if m.SyncedTable.IsNull() || m.SyncedTable.IsUnknown() {
		return e, false
	}
	var v []SyncedTable_SdkV2
	d := m.SyncedTable.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	if len(v) == 0 {
		return e, false
	}
	return v[0], true
}

// SetSyncedTable sets the value of the SyncedTable field in UpdateSyncedTableRequest_SdkV2.
func (m *UpdateSyncedTableRequest_SdkV2) SetSyncedTable(ctx context.Context, v SyncedTable_SdkV2) {
	vs := []attr.Value{v.ToObjectValue(ctx)}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["synced_table"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.SyncedTable = types.ListValueMust(t, vs)
}

// Take a snapshot once per week, on the configured day at the configured hour.
type WeeklySchedule_SdkV2 struct {
	// The day of the week on which to take the snapshot.
	DayOfWeek types.String `tfsdk:"day_of_week"`
	// The hour of the day, in UTC, at which to take the snapshot, in [0, 23].
	Hour types.Int64 `tfsdk:"hour"`
}

func (to *WeeklySchedule_SdkV2) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from WeeklySchedule_SdkV2) {
}

func (to *WeeklySchedule_SdkV2) SyncFieldsDuringRead(ctx context.Context, from WeeklySchedule_SdkV2) {
}

func (m WeeklySchedule_SdkV2) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["day_of_week"] = attrs["day_of_week"].SetRequired()
	attrs["hour"] = attrs["hour"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in WeeklySchedule.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m WeeklySchedule_SdkV2) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, WeeklySchedule_SdkV2
// only implements ToObjectValue() and Type().
func (m WeeklySchedule_SdkV2) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"day_of_week": m.DayOfWeek,
			"hour":        m.Hour,
		})
}

// Type implements basetypes.ObjectValuable.
func (m WeeklySchedule_SdkV2) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"day_of_week": types.StringType,
			"hour":        types.Int64Type,
		},
	}
}
