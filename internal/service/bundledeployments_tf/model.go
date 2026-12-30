// Code generated from OpenAPI specs by Databricks SDK Generator. DO NOT EDIT.
/*
These generated types are for terraform plugin framework to interact with the terraform state conveniently.

These types follow the same structure as the types in go-sdk.
The only difference is that the primitive types are no longer using the go-native types, but with tfsdk types.
Plus the json tags get converted into tfsdk tags.
We use go-native types for lists and maps intentionally for the ease for converting these types into the go-sdk types.
*/

package bundledeployments_tf

import (
	"context"
	"reflect"

	pluginfwcommon "github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/common"
	"github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/tfschema"

	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/objectplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
)

// A request to update operations in a single version atomically.
type BatchUpdateOperationsRequest struct {
	// The parent version. Format:
	// deployments/{deployment_id}/versions/{version_id}
	Parent types.String `tfsdk:"-"`
	// Provide between 1 and 20 updates. Operations must be distinct and belong
	// to parent. Clients should keep the total serialized request size below 1
	// MiB.
	Requests types.List `tfsdk:"requests"`
}

func (to *BatchUpdateOperationsRequest) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from BatchUpdateOperationsRequest) {
	if !from.Requests.IsNull() && !from.Requests.IsUnknown() {
		if toRequests, ok := to.GetRequests(ctx); ok {
			if fromRequests, ok := from.GetRequests(ctx); ok {
				// Recursively sync the fields of each Requests element by position.
				for i := range toRequests {
					if i < len(fromRequests) {
						toRequests[i].SyncFieldsDuringCreateOrUpdate(ctx, fromRequests[i])
					}
				}
				to.SetRequests(ctx, toRequests)
			}
		}
	}
}

func (to *BatchUpdateOperationsRequest) SyncFieldsDuringRead(ctx context.Context, from BatchUpdateOperationsRequest) {
	if !from.Requests.IsNull() && !from.Requests.IsUnknown() {
		if toRequests, ok := to.GetRequests(ctx); ok {
			if fromRequests, ok := from.GetRequests(ctx); ok {
				for i := range toRequests {
					if i < len(fromRequests) {
						toRequests[i].SyncFieldsDuringRead(ctx, fromRequests[i])
					}
				}
				to.SetRequests(ctx, toRequests)
			}
		}
	}
}

func (m BatchUpdateOperationsRequest) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["requests"] = attrs["requests"].SetRequired()
	attrs["parent"] = attrs["parent"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in BatchUpdateOperationsRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m BatchUpdateOperationsRequest) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"requests": reflect.TypeFor[UpdateOperationRequest](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, BatchUpdateOperationsRequest
// only implements ToObjectValue() and Type().
func (m BatchUpdateOperationsRequest) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"parent":   m.Parent,
			"requests": m.Requests,
		})
}

// Type implements basetypes.ObjectValuable.
func (m BatchUpdateOperationsRequest) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"parent": types.StringType,
			"requests": basetypes.ListType{
				ElemType: UpdateOperationRequest{}.Type(ctx),
			},
		},
	}
}

// GetRequests returns the value of the Requests field in BatchUpdateOperationsRequest as
// a slice of UpdateOperationRequest values.
// If the field is unknown or null, the boolean return value is false.
func (m *BatchUpdateOperationsRequest) GetRequests(ctx context.Context) ([]UpdateOperationRequest, bool) {
	if m.Requests.IsNull() || m.Requests.IsUnknown() {
		return nil, false
	}
	var v []UpdateOperationRequest
	d := m.Requests.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetRequests sets the value of the Requests field in BatchUpdateOperationsRequest.
func (m *BatchUpdateOperationsRequest) SetRequests(ctx context.Context, v []UpdateOperationRequest) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["requests"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Requests = types.ListValueMust(t, vs)
}

// The response contains updated operations in request order after every update
// succeeds.
type BatchUpdateOperationsResponse struct {
	// The updated operations in the same order as the requests. Like
	// UpdateOperation, returned operations omit state; read it from Resources.
	Operations types.List `tfsdk:"operations"`
}

func (to *BatchUpdateOperationsResponse) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from BatchUpdateOperationsResponse) {
	if !from.Operations.IsNull() && !from.Operations.IsUnknown() && to.Operations.IsNull() && len(from.Operations.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Operations, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Operations = from.Operations
	}
	if !from.Operations.IsNull() && !from.Operations.IsUnknown() {
		if toOperations, ok := to.GetOperations(ctx); ok {
			if fromOperations, ok := from.GetOperations(ctx); ok {
				// Recursively sync the fields of each Operations element by position.
				for i := range toOperations {
					if i < len(fromOperations) {
						toOperations[i].SyncFieldsDuringCreateOrUpdate(ctx, fromOperations[i])
					}
				}
				to.SetOperations(ctx, toOperations)
			}
		}
	}
}

func (to *BatchUpdateOperationsResponse) SyncFieldsDuringRead(ctx context.Context, from BatchUpdateOperationsResponse) {
	if !from.Operations.IsNull() && !from.Operations.IsUnknown() && to.Operations.IsNull() && len(from.Operations.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Operations, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Operations = from.Operations
	}
	if !from.Operations.IsNull() && !from.Operations.IsUnknown() {
		if toOperations, ok := to.GetOperations(ctx); ok {
			if fromOperations, ok := from.GetOperations(ctx); ok {
				for i := range toOperations {
					if i < len(fromOperations) {
						toOperations[i].SyncFieldsDuringRead(ctx, fromOperations[i])
					}
				}
				to.SetOperations(ctx, toOperations)
			}
		}
	}
}

func (m BatchUpdateOperationsResponse) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["operations"] = attrs["operations"].SetComputed()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in BatchUpdateOperationsResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m BatchUpdateOperationsResponse) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"operations": reflect.TypeFor[Operation](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, BatchUpdateOperationsResponse
// only implements ToObjectValue() and Type().
func (m BatchUpdateOperationsResponse) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"operations": m.Operations,
		})
}

// Type implements basetypes.ObjectValuable.
func (m BatchUpdateOperationsResponse) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"operations": basetypes.ListType{
				ElemType: Operation{}.Type(ctx),
			},
		},
	}
}

// GetOperations returns the value of the Operations field in BatchUpdateOperationsResponse as
// a slice of Operation values.
// If the field is unknown or null, the boolean return value is false.
func (m *BatchUpdateOperationsResponse) GetOperations(ctx context.Context) ([]Operation, bool) {
	if m.Operations.IsNull() || m.Operations.IsUnknown() {
		return nil, false
	}
	var v []Operation
	d := m.Operations.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetOperations sets the value of the Operations field in BatchUpdateOperationsResponse.
func (m *BatchUpdateOperationsResponse) SetOperations(ctx context.Context, v []Operation) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["operations"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Operations = types.ListValueMust(t, vs)
}

type CheckEnrollmentsRequest struct {
	// Names of the features to check, for example `record_history_auto`.
	// Provide at least 1 and at most 100 names. Duplicates are ignored.
	Features types.List `tfsdk:"-"`
}

func (to *CheckEnrollmentsRequest) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from CheckEnrollmentsRequest) {
}

func (to *CheckEnrollmentsRequest) SyncFieldsDuringRead(ctx context.Context, from CheckEnrollmentsRequest) {
}

func (m CheckEnrollmentsRequest) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["features"] = attrs["features"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in CheckEnrollmentsRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m CheckEnrollmentsRequest) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"features": reflect.TypeFor[types.String](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, CheckEnrollmentsRequest
// only implements ToObjectValue() and Type().
func (m CheckEnrollmentsRequest) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"features": m.Features,
		})
}

// Type implements basetypes.ObjectValuable.
func (m CheckEnrollmentsRequest) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"features": basetypes.ListType{
				ElemType: types.StringType,
			},
		},
	}
}

// GetFeatures returns the value of the Features field in CheckEnrollmentsRequest as
// a slice of types.String values.
// If the field is unknown or null, the boolean return value is false.
func (m *CheckEnrollmentsRequest) GetFeatures(ctx context.Context) ([]types.String, bool) {
	if m.Features.IsNull() || m.Features.IsUnknown() {
		return nil, false
	}
	var v []types.String
	d := m.Features.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetFeatures sets the value of the Features field in CheckEnrollmentsRequest.
func (m *CheckEnrollmentsRequest) SetFeatures(ctx context.Context, v []types.String) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e)
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["features"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Features = types.ListValueMust(t, vs)
}

// Reports, for each requested feature that the service recognizes, whether the
// calling workspace is enrolled in it.
type CheckEnrollmentsResponse struct {
	// Whether the workspace is enrolled in each requested feature that the
	// service recognizes, keyed by feature name. A feature the service does not
	// recognize is omitted; clients must treat a missing key as not enrolled.
	Enrollments types.Map `tfsdk:"enrollments"`
}

func (to *CheckEnrollmentsResponse) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from CheckEnrollmentsResponse) {
	if !from.Enrollments.IsNull() && !from.Enrollments.IsUnknown() && to.Enrollments.IsNull() && len(from.Enrollments.Elements()) == 0 {
		// The default representation of an empty map for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty map for Enrollments, and the deserialized field value is Null,
		// set the resulting resource state to the empty map to match the planned value.
		to.Enrollments = from.Enrollments
	}
}

func (to *CheckEnrollmentsResponse) SyncFieldsDuringRead(ctx context.Context, from CheckEnrollmentsResponse) {
	if !from.Enrollments.IsNull() && !from.Enrollments.IsUnknown() && to.Enrollments.IsNull() && len(from.Enrollments.Elements()) == 0 {
		// The default representation of an empty map for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty map for Enrollments, and the deserialized field value is Null,
		// set the resulting resource state to the empty map to match the planned value.
		to.Enrollments = from.Enrollments
	}
}

func (m CheckEnrollmentsResponse) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["enrollments"] = attrs["enrollments"].SetComputed()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in CheckEnrollmentsResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m CheckEnrollmentsResponse) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"enrollments": reflect.TypeFor[types.Bool](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, CheckEnrollmentsResponse
// only implements ToObjectValue() and Type().
func (m CheckEnrollmentsResponse) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"enrollments": m.Enrollments,
		})
}

// Type implements basetypes.ObjectValuable.
func (m CheckEnrollmentsResponse) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"enrollments": basetypes.MapType{
				ElemType: types.BoolType,
			},
		},
	}
}

// GetEnrollments returns the value of the Enrollments field in CheckEnrollmentsResponse as
// a map of string to types.Bool values.
// If the field is unknown or null, the boolean return value is false.
func (m *CheckEnrollmentsResponse) GetEnrollments(ctx context.Context) (map[string]types.Bool, bool) {
	if m.Enrollments.IsNull() || m.Enrollments.IsUnknown() {
		return nil, false
	}
	var v map[string]types.Bool
	d := m.Enrollments.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetEnrollments sets the value of the Enrollments field in CheckEnrollmentsResponse.
func (m *CheckEnrollmentsResponse) SetEnrollments(ctx context.Context, v map[string]types.Bool) {
	vs := make(map[string]attr.Value, len(v))
	for k, e := range v {
		vs[k] = e
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["enrollments"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Enrollments = types.MapValueMust(t, vs)
}

// A request to complete a Version.
type CompleteVersionRequest struct {
	// The reason for completing the version. Must be VERSION_COMPLETE_SUCCESS
	// or VERSION_COMPLETE_FAILURE.
	CompletionReason types.String `tfsdk:"completion_reason"`
	// If true, force-completes the version even if the caller is not the
	// original creator.
	Force types.Bool `tfsdk:"force"`
	// The name of the version to complete. Format:
	// deployments/{deployment_id}/versions/{version_id}
	Name types.String `tfsdk:"-"`
}

func (to *CompleteVersionRequest) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from CompleteVersionRequest) {
}

func (to *CompleteVersionRequest) SyncFieldsDuringRead(ctx context.Context, from CompleteVersionRequest) {
}

func (m CompleteVersionRequest) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["completion_reason"] = attrs["completion_reason"].SetRequired()
	attrs["force"] = attrs["force"].SetOptional()
	attrs["name"] = attrs["name"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in CompleteVersionRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m CompleteVersionRequest) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, CompleteVersionRequest
// only implements ToObjectValue() and Type().
func (m CompleteVersionRequest) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"completion_reason": m.CompletionReason,
			"force":             m.Force,
			"name":              m.Name,
		})
}

// Type implements basetypes.ObjectValuable.
func (m CompleteVersionRequest) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"completion_reason": types.StringType,
			"force":             types.BoolType,
			"name":              types.StringType,
		},
	}
}

type CreateDeploymentRequest struct {
	// The deployment to create. `initial_parent_path` is required.
	// `display_name`, `target_name`, `deployment_mode`, and `workspace_info`
	// may be set; every other field is assigned by the service and ignored on
	// input.
	Deployment types.Object `tfsdk:"deployment"`
}

func (to *CreateDeploymentRequest) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from CreateDeploymentRequest) {
	if !from.Deployment.IsNull() && !from.Deployment.IsUnknown() {
		if toDeployment, ok := to.GetDeployment(ctx); ok {
			if fromDeployment, ok := from.GetDeployment(ctx); ok {
				// Recursively sync the fields of Deployment
				toDeployment.SyncFieldsDuringCreateOrUpdate(ctx, fromDeployment)
				to.SetDeployment(ctx, toDeployment)
			}
		}
	}
}

func (to *CreateDeploymentRequest) SyncFieldsDuringRead(ctx context.Context, from CreateDeploymentRequest) {
	if !from.Deployment.IsNull() && !from.Deployment.IsUnknown() {
		if toDeployment, ok := to.GetDeployment(ctx); ok {
			if fromDeployment, ok := from.GetDeployment(ctx); ok {
				toDeployment.SyncFieldsDuringRead(ctx, fromDeployment)
				to.SetDeployment(ctx, toDeployment)
			}
		}
	}
}

func (m CreateDeploymentRequest) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["deployment"] = attrs["deployment"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in CreateDeploymentRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m CreateDeploymentRequest) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"deployment": reflect.TypeFor[Deployment](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, CreateDeploymentRequest
// only implements ToObjectValue() and Type().
func (m CreateDeploymentRequest) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"deployment": m.Deployment,
		})
}

// Type implements basetypes.ObjectValuable.
func (m CreateDeploymentRequest) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"deployment": Deployment{}.Type(ctx),
		},
	}
}

// GetDeployment returns the value of the Deployment field in CreateDeploymentRequest as
// a Deployment value.
// If the field is unknown or null, the boolean return value is false.
func (m *CreateDeploymentRequest) GetDeployment(ctx context.Context) (Deployment, bool) {
	var e Deployment
	if m.Deployment.IsNull() || m.Deployment.IsUnknown() {
		return e, false
	}
	var v Deployment
	d := m.Deployment.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetDeployment sets the value of the Deployment field in CreateDeploymentRequest.
func (m *CreateDeploymentRequest) SetDeployment(ctx context.Context, v Deployment) {
	vs := v.ToObjectValue(ctx)
	m.Deployment = vs
}

type CreateVersionRequest struct {
	// The parent deployment where this version will be created. Format:
	// deployments/{deployment_id}
	Parent types.String `tfsdk:"-"`
	// The version to create.
	Version types.Object `tfsdk:"version"`
	// The ID to use for the version, which becomes the final component of the
	// version's resource name. A numeric string (base-10, fits in a signed
	// 64-bit integer) chosen by the caller; must be greater than or equal to 1.
	// Must be numerically greater than the deployment's most recent version
	// (see `version.previous_version_id`); it does not need to start at 1 or
	// increase by exactly 1. If the value is not numerically greater, the
	// server returns `INVALID_PARAMETER_VALUE`.
	VersionId types.String `tfsdk:"-"`
}

func (to *CreateVersionRequest) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from CreateVersionRequest) {
	if !from.Version.IsNull() && !from.Version.IsUnknown() {
		if toVersion, ok := to.GetVersion(ctx); ok {
			if fromVersion, ok := from.GetVersion(ctx); ok {
				// Recursively sync the fields of Version
				toVersion.SyncFieldsDuringCreateOrUpdate(ctx, fromVersion)
				to.SetVersion(ctx, toVersion)
			}
		}
	}
}

func (to *CreateVersionRequest) SyncFieldsDuringRead(ctx context.Context, from CreateVersionRequest) {
	if !from.Version.IsNull() && !from.Version.IsUnknown() {
		if toVersion, ok := to.GetVersion(ctx); ok {
			if fromVersion, ok := from.GetVersion(ctx); ok {
				toVersion.SyncFieldsDuringRead(ctx, fromVersion)
				to.SetVersion(ctx, toVersion)
			}
		}
	}
}

func (m CreateVersionRequest) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["version"] = attrs["version"].SetRequired()
	attrs["parent"] = attrs["parent"].SetRequired()
	attrs["version_id"] = attrs["version_id"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in CreateVersionRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m CreateVersionRequest) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"version": reflect.TypeFor[Version](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, CreateVersionRequest
// only implements ToObjectValue() and Type().
func (m CreateVersionRequest) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"parent":     m.Parent,
			"version":    m.Version,
			"version_id": m.VersionId,
		})
}

// Type implements basetypes.ObjectValuable.
func (m CreateVersionRequest) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"parent":     types.StringType,
			"version":    Version{}.Type(ctx),
			"version_id": types.StringType,
		},
	}
}

// GetVersion returns the value of the Version field in CreateVersionRequest as
// a Version value.
// If the field is unknown or null, the boolean return value is false.
func (m *CreateVersionRequest) GetVersion(ctx context.Context) (Version, bool) {
	var e Version
	if m.Version.IsNull() || m.Version.IsUnknown() {
		return e, false
	}
	var v Version
	d := m.Version.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetVersion sets the value of the Version field in CreateVersionRequest.
func (m *CreateVersionRequest) SetVersion(ctx context.Context, v Version) {
	vs := v.ToObjectValue(ctx)
	m.Version = vs
}

// Dashboard-specific per-resource metadata. Set only for dashboard resources.
type DashboardMetadata struct {
	// Path of the file that declares this dashboard, relative to the bundle's
	// workspace.file_path (Deployment.workspace_info.file_path) — join the
	// two to get the file's absolute workspace path.
	//
	// For now this lives only on the dashboard metadata, and is a single string
	// because it was a single string (`relative_path`) in the legacy bundle
	// metadata.json. We may generalize it in the future: lifting it to a
	// top-level field on Resource/Operation (every resource type has a
	// definition location) and converting it to a repeated field, since a
	// resource can be declared across multiple files/locations.
	DefinitionPath types.String `tfsdk:"definition_path"`
	// Path of the dashboard's source artifact (its `.lvdash.json`), relative to
	// the deployment root.
	SourcePath types.String `tfsdk:"source_path"`
}

func (to *DashboardMetadata) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from DashboardMetadata) {
}

func (to *DashboardMetadata) SyncFieldsDuringRead(ctx context.Context, from DashboardMetadata) {
}

func (m DashboardMetadata) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["definition_path"] = attrs["definition_path"].SetOptional()
	attrs["source_path"] = attrs["source_path"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in DashboardMetadata.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m DashboardMetadata) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, DashboardMetadata
// only implements ToObjectValue() and Type().
func (m DashboardMetadata) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"definition_path": m.DefinitionPath,
			"source_path":     m.SourcePath,
		})
}

// Type implements basetypes.ObjectValuable.
func (m DashboardMetadata) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"definition_path": types.StringType,
			"source_path":     types.StringType,
		},
	}
}

type DeleteDeploymentRequest struct {
	// Resource name of the deployment to delete. Format:
	// deployments/{deployment_id}
	Name types.String `tfsdk:"-"`
}

func (to *DeleteDeploymentRequest) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from DeleteDeploymentRequest) {
}

func (to *DeleteDeploymentRequest) SyncFieldsDuringRead(ctx context.Context, from DeleteDeploymentRequest) {
}

func (m DeleteDeploymentRequest) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["name"] = attrs["name"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in DeleteDeploymentRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m DeleteDeploymentRequest) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, DeleteDeploymentRequest
// only implements ToObjectValue() and Type().
func (m DeleteDeploymentRequest) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"name": m.Name,
		})
}

// Type implements basetypes.ObjectValuable.
func (m DeleteDeploymentRequest) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"name": types.StringType,
		},
	}
}

// A bundle deployment registered with the control plane.
type Deployment struct {
	// When the deployment was created.
	CreateTime timetypes.RFC3339 `tfsdk:"create_time"`
	// The user who created the deployment (email or principal name). Empty if
	// authoritative deployment metadata does not identify a creator or the
	// principal cannot be resolved.
	CreatedBy types.String `tfsdk:"created_by"`
	// Bundle target deployment mode (development or production).
	DeploymentMode types.String `tfsdk:"deployment_mode"`
	// When deletion was recorded. Unset if deletion has not been recorded. This
	// response metadata does not determine the deployment's lifecycle status.
	DestroyTime timetypes.RFC3339 `tfsdk:"destroy_time"`
	// The user who destroyed the deployment (email or principal name). Unset if
	// the deployment has not been destroyed.
	DestroyedBy types.String `tfsdk:"destroyed_by"`
	// Human-readable name for the deployment, up to 256 characters.
	DisplayName types.String `tfsdk:"display_name"`
	// Git provenance of the deployment's source, derived from the latest
	// version.
	GitInfo types.Object `tfsdk:"git_info"`
	// Absolute path of the existing parent folder. Repeated slashes collapse
	// and a trailing slash is removed except for `/`. `.` and `..` segments are
	// invalid. At most 24 segments are allowed, excluding a leading
	// `/Workspace`. The limit is 1,024 characters total and 511 per segment.
	// This is input only.
	InitialParentPath types.String `tfsdk:"initial_parent_path"`
	// The version_id of the most recent version that completed successfully.
	// Unset until a version has completed successfully. Unlike last_version_id,
	// it is not advanced when a version fails, so it always points at the last
	// known-good deployment state (or is unset if there has never been one).
	LastSuccessfulVersionId types.String `tfsdk:"last_successful_version_id"`
	// The version_id of the most recent deployment version.
	LastVersionId types.String `tfsdk:"last_version_id"`
	// Resource name of the deployment. Format: deployments/{deployment_id}
	Name types.String `tfsdk:"name"`
	// Current status of the deployment.
	Status types.String `tfsdk:"status"`
	// The bundle target name associated with this deployment.
	TargetName types.String `tfsdk:"target_name"`
	// When the deployment was last updated.
	UpdateTime timetypes.RFC3339 `tfsdk:"update_time"`
	// The user who most recently updated the deployment (email or principal
	// name). Empty if authoritative deployment metadata does not identify a
	// modifier or the principal cannot be resolved.
	UpdatedBy types.String `tfsdk:"updated_by"`
	// Workspace location of the deployment. Repeated slashes in absolute paths
	// are collapsed, and a trailing slash is removed except for `/`.
	WorkspaceInfo types.Object `tfsdk:"workspace_info"`
}

func (to *Deployment) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from Deployment) {
	if !from.GitInfo.IsNull() && !from.GitInfo.IsUnknown() {
		if toGitInfo, ok := to.GetGitInfo(ctx); ok {
			if fromGitInfo, ok := from.GetGitInfo(ctx); ok {
				// Recursively sync the fields of GitInfo
				toGitInfo.SyncFieldsDuringCreateOrUpdate(ctx, fromGitInfo)
				to.SetGitInfo(ctx, toGitInfo)
			}
		}
	}
	if !from.InitialParentPath.IsUnknown() && !from.InitialParentPath.IsNull() {
		// InitialParentPath is an input only field and not returned by the service, so we keep the value from the prior state.
		to.InitialParentPath = from.InitialParentPath
	}
	if !from.WorkspaceInfo.IsNull() && !from.WorkspaceInfo.IsUnknown() {
		if toWorkspaceInfo, ok := to.GetWorkspaceInfo(ctx); ok {
			if fromWorkspaceInfo, ok := from.GetWorkspaceInfo(ctx); ok {
				// Recursively sync the fields of WorkspaceInfo
				toWorkspaceInfo.SyncFieldsDuringCreateOrUpdate(ctx, fromWorkspaceInfo)
				to.SetWorkspaceInfo(ctx, toWorkspaceInfo)
			}
		}
	}
}

func (to *Deployment) SyncFieldsDuringRead(ctx context.Context, from Deployment) {
	if !from.GitInfo.IsNull() && !from.GitInfo.IsUnknown() {
		if toGitInfo, ok := to.GetGitInfo(ctx); ok {
			if fromGitInfo, ok := from.GetGitInfo(ctx); ok {
				toGitInfo.SyncFieldsDuringRead(ctx, fromGitInfo)
				to.SetGitInfo(ctx, toGitInfo)
			}
		}
	}
	if !from.InitialParentPath.IsUnknown() && !from.InitialParentPath.IsNull() {
		// InitialParentPath is an input only field and not returned by the service, so we keep the value from the prior state.
		to.InitialParentPath = from.InitialParentPath
	}
	if !from.WorkspaceInfo.IsNull() && !from.WorkspaceInfo.IsUnknown() {
		if toWorkspaceInfo, ok := to.GetWorkspaceInfo(ctx); ok {
			if fromWorkspaceInfo, ok := from.GetWorkspaceInfo(ctx); ok {
				toWorkspaceInfo.SyncFieldsDuringRead(ctx, fromWorkspaceInfo)
				to.SetWorkspaceInfo(ctx, toWorkspaceInfo)
			}
		}
	}
}

func (m Deployment) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["create_time"] = attrs["create_time"].SetComputed()
	attrs["created_by"] = attrs["created_by"].SetComputed()
	attrs["deployment_mode"] = attrs["deployment_mode"].SetOptional()
	attrs["destroy_time"] = attrs["destroy_time"].SetComputed()
	attrs["destroyed_by"] = attrs["destroyed_by"].SetComputed()
	attrs["display_name"] = attrs["display_name"].SetOptional()
	attrs["git_info"] = attrs["git_info"].SetComputed()
	attrs["initial_parent_path"] = attrs["initial_parent_path"].SetOptional()
	attrs["initial_parent_path"] = attrs["initial_parent_path"].SetComputed()
	attrs["initial_parent_path"] = attrs["initial_parent_path"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.UseStateForUnknown()).(tfschema.AttributeBuilder)
	attrs["last_successful_version_id"] = attrs["last_successful_version_id"].SetComputed()
	attrs["last_version_id"] = attrs["last_version_id"].SetComputed()
	attrs["name"] = attrs["name"].SetOptional()
	attrs["status"] = attrs["status"].SetComputed()
	attrs["target_name"] = attrs["target_name"].SetOptional()
	attrs["update_time"] = attrs["update_time"].SetComputed()
	attrs["updated_by"] = attrs["updated_by"].SetComputed()
	attrs["workspace_info"] = attrs["workspace_info"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in Deployment.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m Deployment) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"git_info":       reflect.TypeFor[GitInfo](),
		"workspace_info": reflect.TypeFor[WorkspaceInfo](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, Deployment
// only implements ToObjectValue() and Type().
func (m Deployment) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"create_time":                m.CreateTime,
			"created_by":                 m.CreatedBy,
			"deployment_mode":            m.DeploymentMode,
			"destroy_time":               m.DestroyTime,
			"destroyed_by":               m.DestroyedBy,
			"display_name":               m.DisplayName,
			"git_info":                   m.GitInfo,
			"initial_parent_path":        m.InitialParentPath,
			"last_successful_version_id": m.LastSuccessfulVersionId,
			"last_version_id":            m.LastVersionId,
			"name":                       m.Name,
			"status":                     m.Status,
			"target_name":                m.TargetName,
			"update_time":                m.UpdateTime,
			"updated_by":                 m.UpdatedBy,
			"workspace_info":             m.WorkspaceInfo,
		})
}

// Type implements basetypes.ObjectValuable.
func (m Deployment) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"create_time":                timetypes.RFC3339{}.Type(ctx),
			"created_by":                 types.StringType,
			"deployment_mode":            types.StringType,
			"destroy_time":               timetypes.RFC3339{}.Type(ctx),
			"destroyed_by":               types.StringType,
			"display_name":               types.StringType,
			"git_info":                   GitInfo{}.Type(ctx),
			"initial_parent_path":        types.StringType,
			"last_successful_version_id": types.StringType,
			"last_version_id":            types.StringType,
			"name":                       types.StringType,
			"status":                     types.StringType,
			"target_name":                types.StringType,
			"update_time":                timetypes.RFC3339{}.Type(ctx),
			"updated_by":                 types.StringType,
			"workspace_info":             WorkspaceInfo{}.Type(ctx),
		},
	}
}

// GetGitInfo returns the value of the GitInfo field in Deployment as
// a GitInfo value.
// If the field is unknown or null, the boolean return value is false.
func (m *Deployment) GetGitInfo(ctx context.Context) (GitInfo, bool) {
	var e GitInfo
	if m.GitInfo.IsNull() || m.GitInfo.IsUnknown() {
		return e, false
	}
	var v GitInfo
	d := m.GitInfo.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetGitInfo sets the value of the GitInfo field in Deployment.
func (m *Deployment) SetGitInfo(ctx context.Context, v GitInfo) {
	vs := v.ToObjectValue(ctx)
	m.GitInfo = vs
}

// GetWorkspaceInfo returns the value of the WorkspaceInfo field in Deployment as
// a WorkspaceInfo value.
// If the field is unknown or null, the boolean return value is false.
func (m *Deployment) GetWorkspaceInfo(ctx context.Context) (WorkspaceInfo, bool) {
	var e WorkspaceInfo
	if m.WorkspaceInfo.IsNull() || m.WorkspaceInfo.IsUnknown() {
		return e, false
	}
	var v WorkspaceInfo
	d := m.WorkspaceInfo.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetWorkspaceInfo sets the value of the WorkspaceInfo field in Deployment.
func (m *Deployment) SetWorkspaceInfo(ctx context.Context, v WorkspaceInfo) {
	vs := v.ToObjectValue(ctx)
	m.WorkspaceInfo = vs
}

type GetDeploymentRequest struct {
	// Resource name of the deployment to retrieve. Format:
	// deployments/{deployment_id}
	Name types.String `tfsdk:"-"`
}

func (to *GetDeploymentRequest) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from GetDeploymentRequest) {
}

func (to *GetDeploymentRequest) SyncFieldsDuringRead(ctx context.Context, from GetDeploymentRequest) {
}

func (m GetDeploymentRequest) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["name"] = attrs["name"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in GetDeploymentRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m GetDeploymentRequest) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, GetDeploymentRequest
// only implements ToObjectValue() and Type().
func (m GetDeploymentRequest) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"name": m.Name,
		})
}

// Type implements basetypes.ObjectValuable.
func (m GetDeploymentRequest) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"name": types.StringType,
		},
	}
}

type GetOperationRequest struct {
	// The name of the resource operation to retrieve. Format:
	// deployments/{deployment_id}/versions/{version_id}/operations/{resource_key}
	Name types.String `tfsdk:"-"`
}

func (to *GetOperationRequest) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from GetOperationRequest) {
}

func (to *GetOperationRequest) SyncFieldsDuringRead(ctx context.Context, from GetOperationRequest) {
}

func (m GetOperationRequest) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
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
func (m GetOperationRequest) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, GetOperationRequest
// only implements ToObjectValue() and Type().
func (m GetOperationRequest) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"name": m.Name,
		})
}

// Type implements basetypes.ObjectValuable.
func (m GetOperationRequest) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"name": types.StringType,
		},
	}
}

type GetResourceRequest struct {
	// The name of the resource to retrieve. Format:
	// deployments/{deployment_id}/resources/{resource_key}
	Name types.String `tfsdk:"-"`
}

func (to *GetResourceRequest) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from GetResourceRequest) {
}

func (to *GetResourceRequest) SyncFieldsDuringRead(ctx context.Context, from GetResourceRequest) {
}

func (m GetResourceRequest) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["name"] = attrs["name"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in GetResourceRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m GetResourceRequest) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, GetResourceRequest
// only implements ToObjectValue() and Type().
func (m GetResourceRequest) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"name": m.Name,
		})
}

// Type implements basetypes.ObjectValuable.
func (m GetResourceRequest) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"name": types.StringType,
		},
	}
}

type GetVersionRequest struct {
	// The name of the version to retrieve. Format:
	// deployments/{deployment_id}/versions/{version_id}
	Name types.String `tfsdk:"-"`
}

func (to *GetVersionRequest) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from GetVersionRequest) {
}

func (to *GetVersionRequest) SyncFieldsDuringRead(ctx context.Context, from GetVersionRequest) {
}

func (m GetVersionRequest) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["name"] = attrs["name"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in GetVersionRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m GetVersionRequest) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, GetVersionRequest
// only implements ToObjectValue() and Type().
func (m GetVersionRequest) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"name": m.Name,
		})
}

// Type implements basetypes.ObjectValuable.
func (m GetVersionRequest) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"name": types.StringType,
		},
	}
}

// Git provenance of a bundle's source, captured at deploy time. Lets consumers
// link a deployed resource back to its source in version control.
type GitInfo struct {
	// Branch the source was deployed from.
	Branch types.String `tfsdk:"branch"`
	// Path of the bundle root (the directory containing databricks.yml)
	// relative to the Git repository root. Uses forward slashes, with "." for
	// the repository root. Up to 1,024 characters; must not start with `/` or
	// contain `..` segments. Unset when the path is unknown.
	BundleRootPath types.String `tfsdk:"bundle_root_path"`
	// Commit SHA of the deployed source.
	Commit types.String `tfsdk:"commit"`
	// URL of the git remote the source was deployed from.
	OriginUrl types.String `tfsdk:"origin_url"`
}

func (to *GitInfo) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from GitInfo) {
}

func (to *GitInfo) SyncFieldsDuringRead(ctx context.Context, from GitInfo) {
}

func (m GitInfo) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["branch"] = attrs["branch"].SetOptional()
	attrs["bundle_root_path"] = attrs["bundle_root_path"].SetOptional()
	attrs["commit"] = attrs["commit"].SetOptional()
	attrs["origin_url"] = attrs["origin_url"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in GitInfo.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m GitInfo) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, GitInfo
// only implements ToObjectValue() and Type().
func (m GitInfo) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"branch":           m.Branch,
			"bundle_root_path": m.BundleRootPath,
			"commit":           m.Commit,
			"origin_url":       m.OriginUrl,
		})
}

// Type implements basetypes.ObjectValuable.
func (m GitInfo) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"branch":           types.StringType,
			"bundle_root_path": types.StringType,
			"commit":           types.StringType,
			"origin_url":       types.StringType,
		},
	}
}

// A request to send a heartbeat for a Version.
type HeartbeatRequest struct {
	// The version whose lock to renew. Format:
	// deployments/{deployment_id}/versions/{version_id}
	Name types.String `tfsdk:"-"`
}

func (to *HeartbeatRequest) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from HeartbeatRequest) {
}

func (to *HeartbeatRequest) SyncFieldsDuringRead(ctx context.Context, from HeartbeatRequest) {
}

func (m HeartbeatRequest) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["name"] = attrs["name"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in HeartbeatRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m HeartbeatRequest) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, HeartbeatRequest
// only implements ToObjectValue() and Type().
func (m HeartbeatRequest) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"name": m.Name,
		})
}

// Type implements basetypes.ObjectValuable.
func (m HeartbeatRequest) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"name": types.StringType,
		},
	}
}

// Response for Heartbeat.
type HeartbeatResponse struct {
	// The new lock expiry time after renewal.
	ExpireTime timetypes.RFC3339 `tfsdk:"expire_time"`
}

func (to *HeartbeatResponse) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from HeartbeatResponse) {
}

func (to *HeartbeatResponse) SyncFieldsDuringRead(ctx context.Context, from HeartbeatResponse) {
}

func (m HeartbeatResponse) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["expire_time"] = attrs["expire_time"].SetComputed()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in HeartbeatResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m HeartbeatResponse) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, HeartbeatResponse
// only implements ToObjectValue() and Type().
func (m HeartbeatResponse) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"expire_time": m.ExpireTime,
		})
}

// Type implements basetypes.ObjectValuable.
func (m HeartbeatResponse) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"expire_time": timetypes.RFC3339{}.Type(ctx),
		},
	}
}

type ListDeploymentsRequest struct {
	// The maximum number of deployments to return. The service may return fewer
	// than this value. If unspecified, at most 20 deployments will be returned.
	// The maximum value is 1000; values above 1000 will be coerced to 1000.
	PageSize types.Int64 `tfsdk:"-"`
	// A page token, received from a previous `ListDeployments` call. Provide
	// this to retrieve the subsequent page.
	PageToken types.String `tfsdk:"-"`
	// Whether to include soft-deleted deployments in the response. Defaults to
	// false. When true, returns both live and soft-deleted deployments visible
	// to the caller, subject to the filter. Soft-deleted deployments have
	// status `DEPLOYMENT_STATUS_DELETED`.
	ShowDeleted types.Bool `tfsdk:"-"`
}

func (to *ListDeploymentsRequest) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListDeploymentsRequest) {
}

func (to *ListDeploymentsRequest) SyncFieldsDuringRead(ctx context.Context, from ListDeploymentsRequest) {
}

func (m ListDeploymentsRequest) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["page_size"] = attrs["page_size"].SetOptional()
	attrs["page_token"] = attrs["page_token"].SetOptional()
	attrs["show_deleted"] = attrs["show_deleted"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListDeploymentsRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListDeploymentsRequest) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListDeploymentsRequest
// only implements ToObjectValue() and Type().
func (m ListDeploymentsRequest) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"page_size":    m.PageSize,
			"page_token":   m.PageToken,
			"show_deleted": m.ShowDeleted,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListDeploymentsRequest) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"page_size":    types.Int64Type,
			"page_token":   types.StringType,
			"show_deleted": types.BoolType,
		},
	}
}

// Response for ListDeployments.
type ListDeploymentsResponse struct {
	// The deployments from the queried workspace.
	Deployments types.List `tfsdk:"deployments"`
	// A token, which can be sent as `page_token` to retrieve the next page. If
	// this field is omitted, there are no subsequent pages.
	NextPageToken types.String `tfsdk:"next_page_token"`
}

func (to *ListDeploymentsResponse) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListDeploymentsResponse) {
	if !from.Deployments.IsNull() && !from.Deployments.IsUnknown() && to.Deployments.IsNull() && len(from.Deployments.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Deployments, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Deployments = from.Deployments
	}
	if !from.Deployments.IsNull() && !from.Deployments.IsUnknown() {
		if toDeployments, ok := to.GetDeployments(ctx); ok {
			if fromDeployments, ok := from.GetDeployments(ctx); ok {
				// Recursively sync the fields of each Deployments element by position.
				for i := range toDeployments {
					if i < len(fromDeployments) {
						toDeployments[i].SyncFieldsDuringCreateOrUpdate(ctx, fromDeployments[i])
					}
				}
				to.SetDeployments(ctx, toDeployments)
			}
		}
	}
}

func (to *ListDeploymentsResponse) SyncFieldsDuringRead(ctx context.Context, from ListDeploymentsResponse) {
	if !from.Deployments.IsNull() && !from.Deployments.IsUnknown() && to.Deployments.IsNull() && len(from.Deployments.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Deployments, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Deployments = from.Deployments
	}
	if !from.Deployments.IsNull() && !from.Deployments.IsUnknown() {
		if toDeployments, ok := to.GetDeployments(ctx); ok {
			if fromDeployments, ok := from.GetDeployments(ctx); ok {
				for i := range toDeployments {
					if i < len(fromDeployments) {
						toDeployments[i].SyncFieldsDuringRead(ctx, fromDeployments[i])
					}
				}
				to.SetDeployments(ctx, toDeployments)
			}
		}
	}
}

func (m ListDeploymentsResponse) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["deployments"] = attrs["deployments"].SetOptional()
	attrs["next_page_token"] = attrs["next_page_token"].SetComputed()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListDeploymentsResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListDeploymentsResponse) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"deployments": reflect.TypeFor[Deployment](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListDeploymentsResponse
// only implements ToObjectValue() and Type().
func (m ListDeploymentsResponse) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"deployments":     m.Deployments,
			"next_page_token": m.NextPageToken,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListDeploymentsResponse) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"deployments": basetypes.ListType{
				ElemType: Deployment{}.Type(ctx),
			},
			"next_page_token": types.StringType,
		},
	}
}

// GetDeployments returns the value of the Deployments field in ListDeploymentsResponse as
// a slice of Deployment values.
// If the field is unknown or null, the boolean return value is false.
func (m *ListDeploymentsResponse) GetDeployments(ctx context.Context) ([]Deployment, bool) {
	if m.Deployments.IsNull() || m.Deployments.IsUnknown() {
		return nil, false
	}
	var v []Deployment
	d := m.Deployments.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetDeployments sets the value of the Deployments field in ListDeploymentsResponse.
func (m *ListDeploymentsResponse) SetDeployments(ctx context.Context, v []Deployment) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["deployments"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Deployments = types.ListValueMust(t, vs)
}

type ListOperationsRequest struct {
	// The maximum number of operations to return. The service may return fewer
	// than this value. If unspecified, at most 50 operations will be returned.
	// The maximum value is 1000; values above 1000 will be coerced to 1000.
	PageSize types.Int64 `tfsdk:"-"`
	// A page token, received from a previous `ListOperations` call. Provide
	// this to retrieve the subsequent page.
	PageToken types.String `tfsdk:"-"`
	// The parent version. Format:
	// deployments/{deployment_id}/versions/{version_id}
	Parent types.String `tfsdk:"-"`
}

func (to *ListOperationsRequest) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListOperationsRequest) {
}

func (to *ListOperationsRequest) SyncFieldsDuringRead(ctx context.Context, from ListOperationsRequest) {
}

func (m ListOperationsRequest) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["parent"] = attrs["parent"].SetRequired()
	attrs["page_size"] = attrs["page_size"].SetOptional()
	attrs["page_token"] = attrs["page_token"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListOperationsRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListOperationsRequest) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListOperationsRequest
// only implements ToObjectValue() and Type().
func (m ListOperationsRequest) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"page_size":  m.PageSize,
			"page_token": m.PageToken,
			"parent":     m.Parent,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListOperationsRequest) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"page_size":  types.Int64Type,
			"page_token": types.StringType,
			"parent":     types.StringType,
		},
	}
}

// Response for ListOperations.
type ListOperationsResponse struct {
	// A token, which can be sent as `page_token` to retrieve the next page. If
	// this field is omitted, there are no subsequent pages.
	NextPageToken types.String `tfsdk:"next_page_token"`
	// The resource operations under the specified version.
	Operations types.List `tfsdk:"operations"`
}

func (to *ListOperationsResponse) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListOperationsResponse) {
	if !from.Operations.IsNull() && !from.Operations.IsUnknown() && to.Operations.IsNull() && len(from.Operations.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Operations, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Operations = from.Operations
	}
	if !from.Operations.IsNull() && !from.Operations.IsUnknown() {
		if toOperations, ok := to.GetOperations(ctx); ok {
			if fromOperations, ok := from.GetOperations(ctx); ok {
				// Recursively sync the fields of each Operations element by position.
				for i := range toOperations {
					if i < len(fromOperations) {
						toOperations[i].SyncFieldsDuringCreateOrUpdate(ctx, fromOperations[i])
					}
				}
				to.SetOperations(ctx, toOperations)
			}
		}
	}
}

func (to *ListOperationsResponse) SyncFieldsDuringRead(ctx context.Context, from ListOperationsResponse) {
	if !from.Operations.IsNull() && !from.Operations.IsUnknown() && to.Operations.IsNull() && len(from.Operations.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Operations, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Operations = from.Operations
	}
	if !from.Operations.IsNull() && !from.Operations.IsUnknown() {
		if toOperations, ok := to.GetOperations(ctx); ok {
			if fromOperations, ok := from.GetOperations(ctx); ok {
				for i := range toOperations {
					if i < len(fromOperations) {
						toOperations[i].SyncFieldsDuringRead(ctx, fromOperations[i])
					}
				}
				to.SetOperations(ctx, toOperations)
			}
		}
	}
}

func (m ListOperationsResponse) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["next_page_token"] = attrs["next_page_token"].SetComputed()
	attrs["operations"] = attrs["operations"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListOperationsResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListOperationsResponse) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"operations": reflect.TypeFor[Operation](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListOperationsResponse
// only implements ToObjectValue() and Type().
func (m ListOperationsResponse) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"next_page_token": m.NextPageToken,
			"operations":      m.Operations,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListOperationsResponse) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"next_page_token": types.StringType,
			"operations": basetypes.ListType{
				ElemType: Operation{}.Type(ctx),
			},
		},
	}
}

// GetOperations returns the value of the Operations field in ListOperationsResponse as
// a slice of Operation values.
// If the field is unknown or null, the boolean return value is false.
func (m *ListOperationsResponse) GetOperations(ctx context.Context) ([]Operation, bool) {
	if m.Operations.IsNull() || m.Operations.IsUnknown() {
		return nil, false
	}
	var v []Operation
	d := m.Operations.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetOperations sets the value of the Operations field in ListOperationsResponse.
func (m *ListOperationsResponse) SetOperations(ctx context.Context, v []Operation) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["operations"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Operations = types.ListValueMust(t, vs)
}

type ListResourcesRequest struct {
	// The maximum number of resources to return. The service may return fewer
	// than this value. If unspecified, at most 50 resources will be returned.
	// The maximum value is 1000; values above 1000 will be coerced to 1000.
	PageSize types.Int64 `tfsdk:"-"`
	// A page token, received from a previous `ListResources` call. Provide this
	// to retrieve the subsequent page.
	PageToken types.String `tfsdk:"-"`
	// The parent deployment. Format: deployments/{deployment_id}
	Parent types.String `tfsdk:"-"`
}

func (to *ListResourcesRequest) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListResourcesRequest) {
}

func (to *ListResourcesRequest) SyncFieldsDuringRead(ctx context.Context, from ListResourcesRequest) {
}

func (m ListResourcesRequest) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["parent"] = attrs["parent"].SetRequired()
	attrs["page_size"] = attrs["page_size"].SetOptional()
	attrs["page_token"] = attrs["page_token"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListResourcesRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListResourcesRequest) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListResourcesRequest
// only implements ToObjectValue() and Type().
func (m ListResourcesRequest) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"page_size":  m.PageSize,
			"page_token": m.PageToken,
			"parent":     m.Parent,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListResourcesRequest) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"page_size":  types.Int64Type,
			"page_token": types.StringType,
			"parent":     types.StringType,
		},
	}
}

// Response for ListResources.
type ListResourcesResponse struct {
	// A token, which can be sent as `page_token` to retrieve the next page. If
	// this field is omitted, there are no subsequent pages.
	NextPageToken types.String `tfsdk:"next_page_token"`
	// The resources under the specified deployment.
	Resources types.List `tfsdk:"resources"`
}

func (to *ListResourcesResponse) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListResourcesResponse) {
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

func (to *ListResourcesResponse) SyncFieldsDuringRead(ctx context.Context, from ListResourcesResponse) {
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

func (m ListResourcesResponse) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["next_page_token"] = attrs["next_page_token"].SetComputed()
	attrs["resources"] = attrs["resources"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListResourcesResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListResourcesResponse) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"resources": reflect.TypeFor[Resource](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListResourcesResponse
// only implements ToObjectValue() and Type().
func (m ListResourcesResponse) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"next_page_token": m.NextPageToken,
			"resources":       m.Resources,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListResourcesResponse) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"next_page_token": types.StringType,
			"resources": basetypes.ListType{
				ElemType: Resource{}.Type(ctx),
			},
		},
	}
}

// GetResources returns the value of the Resources field in ListResourcesResponse as
// a slice of Resource values.
// If the field is unknown or null, the boolean return value is false.
func (m *ListResourcesResponse) GetResources(ctx context.Context) ([]Resource, bool) {
	if m.Resources.IsNull() || m.Resources.IsUnknown() {
		return nil, false
	}
	var v []Resource
	d := m.Resources.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetResources sets the value of the Resources field in ListResourcesResponse.
func (m *ListResourcesResponse) SetResources(ctx context.Context, v []Resource) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["resources"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Resources = types.ListValueMust(t, vs)
}

type ListVersionsRequest struct {
	// The maximum number of versions to return. The service may return fewer
	// than this value. If unspecified, at most 20 versions will be returned.
	// The maximum value is 100; values above 100 will be coerced to 100.
	PageSize types.Int64 `tfsdk:"-"`
	// A page token, received from a previous `ListVersions` call. Provide this
	// to retrieve the subsequent page.
	PageToken types.String `tfsdk:"-"`
	// The parent deployment. Format: deployments/{deployment_id}
	Parent types.String `tfsdk:"-"`
}

func (to *ListVersionsRequest) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListVersionsRequest) {
}

func (to *ListVersionsRequest) SyncFieldsDuringRead(ctx context.Context, from ListVersionsRequest) {
}

func (m ListVersionsRequest) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["parent"] = attrs["parent"].SetRequired()
	attrs["page_size"] = attrs["page_size"].SetOptional()
	attrs["page_token"] = attrs["page_token"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListVersionsRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListVersionsRequest) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListVersionsRequest
// only implements ToObjectValue() and Type().
func (m ListVersionsRequest) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"page_size":  m.PageSize,
			"page_token": m.PageToken,
			"parent":     m.Parent,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListVersionsRequest) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"page_size":  types.Int64Type,
			"page_token": types.StringType,
			"parent":     types.StringType,
		},
	}
}

// Response for ListVersions.
type ListVersionsResponse struct {
	// A token, which can be sent as `page_token` to retrieve the next page. If
	// this field is omitted, there are no subsequent pages.
	NextPageToken types.String `tfsdk:"next_page_token"`
	// The versions under the specified deployment.
	Versions types.List `tfsdk:"versions"`
}

func (to *ListVersionsResponse) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ListVersionsResponse) {
	if !from.Versions.IsNull() && !from.Versions.IsUnknown() && to.Versions.IsNull() && len(from.Versions.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Versions, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Versions = from.Versions
	}
	if !from.Versions.IsNull() && !from.Versions.IsUnknown() {
		if toVersions, ok := to.GetVersions(ctx); ok {
			if fromVersions, ok := from.GetVersions(ctx); ok {
				// Recursively sync the fields of each Versions element by position.
				for i := range toVersions {
					if i < len(fromVersions) {
						toVersions[i].SyncFieldsDuringCreateOrUpdate(ctx, fromVersions[i])
					}
				}
				to.SetVersions(ctx, toVersions)
			}
		}
	}
}

func (to *ListVersionsResponse) SyncFieldsDuringRead(ctx context.Context, from ListVersionsResponse) {
	if !from.Versions.IsNull() && !from.Versions.IsUnknown() && to.Versions.IsNull() && len(from.Versions.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Versions, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Versions = from.Versions
	}
	if !from.Versions.IsNull() && !from.Versions.IsUnknown() {
		if toVersions, ok := to.GetVersions(ctx); ok {
			if fromVersions, ok := from.GetVersions(ctx); ok {
				for i := range toVersions {
					if i < len(fromVersions) {
						toVersions[i].SyncFieldsDuringRead(ctx, fromVersions[i])
					}
				}
				to.SetVersions(ctx, toVersions)
			}
		}
	}
}

func (m ListVersionsResponse) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["next_page_token"] = attrs["next_page_token"].SetComputed()
	attrs["versions"] = attrs["versions"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in ListVersionsResponse.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m ListVersionsResponse) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"versions": reflect.TypeFor[Version](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ListVersionsResponse
// only implements ToObjectValue() and Type().
func (m ListVersionsResponse) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"next_page_token": m.NextPageToken,
			"versions":        m.Versions,
		})
}

// Type implements basetypes.ObjectValuable.
func (m ListVersionsResponse) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"next_page_token": types.StringType,
			"versions": basetypes.ListType{
				ElemType: Version{}.Type(ctx),
			},
		},
	}
}

// GetVersions returns the value of the Versions field in ListVersionsResponse as
// a slice of Version values.
// If the field is unknown or null, the boolean return value is false.
func (m *ListVersionsResponse) GetVersions(ctx context.Context) ([]Version, bool) {
	if m.Versions.IsNull() || m.Versions.IsUnknown() {
		return nil, false
	}
	var v []Version
	d := m.Versions.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetVersions sets the value of the Versions field in ListVersionsResponse.
func (m *ListVersionsResponse) SetVersions(ctx context.Context, v []Version) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["versions"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Versions = types.ListValueMust(t, vs)
}

// An operation on a single resource performed during a version. The full set of
// operations for a version is recorded when the version is created: each
// carries its `resource_key` and `action_type` and starts in
// `OPERATION_STATUS_PENDING`. As each resource is applied, its operation is
// updated (via UpdateOperation) to record the result of applying the change to
// the workspace. `state`, `error_message`, `resource_id`, `status`, and
// `dashboard_metadata` may be updated afterwards, guarded by `sequence_id` for
// optimistic concurrency control; all other fields are immutable once recorded.
type Operation struct {
	// The type of operation performed on this resource. Set when the version is
	// created and immutable thereafter.
	ActionType types.String `tfsdk:"action_type"`
	// When the operation was recorded.
	CreateTime timetypes.RFC3339 `tfsdk:"create_time"`
	// Dashboard-specific metadata; set only for dashboard resources. Mutable:
	// may be set or updated via UpdateOperation as the resource is applied, and
	// is mirrored onto the corresponding deployment-level resource.
	DashboardMetadata types.Object `tfsdk:"dashboard_metadata"`
	// Error message if the operation failed. Set when status is
	// OPERATION_STATUS_FAILED. Captures the error encountered while applying
	// the resource to the workspace. Mutable: may be updated after creation via
	// UpdateOperation; setting it to an empty string clears it. After an update
	// is applied, an operation whose status is OPERATION_STATUS_SUCCEEDED
	// cannot carry an error_message.
	ErrorMessage types.String `tfsdk:"error_message"`
	// Resource name of the operation. Format:
	// deployments/{deployment_id}/versions/{version_id}/operations/{resource_key}
	Name types.String `tfsdk:"name"`
	// ID of the actual resource in the workspace (e.g. the job ID, pipeline
	// ID). Required whenever `state` is set, because state records a resource
	// that exists. A CREATE or RECREATE that has not produced its resource yet
	// records neither. Mutable: may be filled in (or corrected) later via
	// UpdateOperation once the ID is known.
	ResourceId types.String `tfsdk:"resource_id"`
	// Resource identifier within the bundle (e.g. "jobs.foo", "pipelines.bar",
	// "jobs.foo.permissions", "files.<rel-path>"). Can be an arbitrary UTF-8
	// encoded string key. This key links the operation to the corresponding
	// deployment-level Resource. Set when the version is created and immutable
	// thereafter.
	ResourceKey types.String `tfsdk:"resource_key"`
	// The type of the deployment resource this operation applies to. Derived
	// from the `resource_key` prefix (e.g. "jobs" → JOB); the caller does not
	// set this field.
	ResourceType types.String `tfsdk:"resource_type"`
	// Monotonically increasing revision used for optimistic concurrency control
	// (the AIP-154 concurrency token for this resource, realized as a sequence
	// number rather than an opaque etag). The server assigns 0 when the
	// operation is created and increments it on every successful
	// UpdateOperation or BatchUpdateOperations. The first successful update
	// changes it from 0 to 1. It is OPTIONAL rather than OUTPUT_ONLY because it
	// is dual-purpose: reads return the current value, and updates require the
	// caller-supplied value as a precondition, including 0 for the first
	// update. The caller must echo the value it last observed; if it no longer
	// matches the server's value, the update is rejected with ABORTED so the
	// caller can re-read and retry.
	SequenceId types.Int64 `tfsdk:"sequence_id"`
	// Serialized local config state after the operation. Its presence records
	// whether the resource is still tracked by the deployment. Explicitly
	// clearing state removes the resource from the deployment; omitting it from
	// the update mask leaves resource state unchanged. State is stored only on
	// Resources. UpdateOperation accepts state but omits it from its response,
	// as do subsequent GetOperation and ListOperations.
	//
	// Mutable: may be updated after creation via UpdateOperation. When
	// updating, the caller must echo the last-observed `sequence_id` as a
	// concurrency precondition.
	//
	// The string is not parsed; it is projected onto the corresponding
	// Resource's state. It is deliberately not google.protobuf.Value, whose
	// only numeric case is `double number_value`, so parsing the client's JSON
	// into it rewrites every integer as a double - `1` reads back as `1.0`,
	// which no longer deserializes into an integer field - and silently loses
	// precision above 2^53, which is within range for IDs the client records.
	//
	// A string rather than bytes: the payload is always UTF-8 JSON, and proto3
	// JSON maps bytes to base64, which inflates every request and response by a
	// third and makes state unreadable in logs and API responses. Both generate
	// the same OpenAPI schema ("type": "string"), so the SDKs are identical
	// either way.
	State types.String `tfsdk:"state"`
	// Status of the operation. Starts as OPERATION_STATUS_PENDING when the
	// version is created and moves to a terminal status once the resource is
	// applied. Mutable: updated via UpdateOperation, e.g. when an operation
	// recorded as failed is retried and eventually succeeds.
	Status types.String `tfsdk:"status"`
	// When the operation was last updated. Set to `create_time` when the
	// operation is created and to the server timestamp on each successful
	// UpdateOperation or BatchUpdateOperations.
	UpdateTime timetypes.RFC3339 `tfsdk:"update_time"`
}

func (to *Operation) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from Operation) {
	if !from.DashboardMetadata.IsNull() && !from.DashboardMetadata.IsUnknown() {
		if toDashboardMetadata, ok := to.GetDashboardMetadata(ctx); ok {
			if fromDashboardMetadata, ok := from.GetDashboardMetadata(ctx); ok {
				// Recursively sync the fields of DashboardMetadata
				toDashboardMetadata.SyncFieldsDuringCreateOrUpdate(ctx, fromDashboardMetadata)
				to.SetDashboardMetadata(ctx, toDashboardMetadata)
			}
		}
	}
}

func (to *Operation) SyncFieldsDuringRead(ctx context.Context, from Operation) {
	if !from.DashboardMetadata.IsNull() && !from.DashboardMetadata.IsUnknown() {
		if toDashboardMetadata, ok := to.GetDashboardMetadata(ctx); ok {
			if fromDashboardMetadata, ok := from.GetDashboardMetadata(ctx); ok {
				toDashboardMetadata.SyncFieldsDuringRead(ctx, fromDashboardMetadata)
				to.SetDashboardMetadata(ctx, toDashboardMetadata)
			}
		}
	}
}

func (m Operation) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["action_type"] = attrs["action_type"].SetOptional()
	attrs["action_type"] = attrs["action_type"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.RequiresReplace()).(tfschema.AttributeBuilder)
	attrs["create_time"] = attrs["create_time"].SetComputed()
	attrs["dashboard_metadata"] = attrs["dashboard_metadata"].SetOptional()
	attrs["error_message"] = attrs["error_message"].SetOptional()
	attrs["name"] = attrs["name"].SetOptional()
	attrs["resource_id"] = attrs["resource_id"].SetOptional()
	attrs["resource_key"] = attrs["resource_key"].SetOptional()
	attrs["resource_key"] = attrs["resource_key"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.RequiresReplace()).(tfschema.AttributeBuilder)
	attrs["resource_type"] = attrs["resource_type"].SetComputed()
	attrs["sequence_id"] = attrs["sequence_id"].SetOptional()
	attrs["state"] = attrs["state"].SetOptional()
	attrs["status"] = attrs["status"].SetOptional()
	attrs["update_time"] = attrs["update_time"].SetComputed()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in Operation.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m Operation) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"dashboard_metadata": reflect.TypeFor[DashboardMetadata](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, Operation
// only implements ToObjectValue() and Type().
func (m Operation) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"action_type":        m.ActionType,
			"create_time":        m.CreateTime,
			"dashboard_metadata": m.DashboardMetadata,
			"error_message":      m.ErrorMessage,
			"name":               m.Name,
			"resource_id":        m.ResourceId,
			"resource_key":       m.ResourceKey,
			"resource_type":      m.ResourceType,
			"sequence_id":        m.SequenceId,
			"state":              m.State,
			"status":             m.Status,
			"update_time":        m.UpdateTime,
		})
}

// Type implements basetypes.ObjectValuable.
func (m Operation) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"action_type":        types.StringType,
			"create_time":        timetypes.RFC3339{}.Type(ctx),
			"dashboard_metadata": DashboardMetadata{}.Type(ctx),
			"error_message":      types.StringType,
			"name":               types.StringType,
			"resource_id":        types.StringType,
			"resource_key":       types.StringType,
			"resource_type":      types.StringType,
			"sequence_id":        types.Int64Type,
			"state":              types.StringType,
			"status":             types.StringType,
			"update_time":        timetypes.RFC3339{}.Type(ctx),
		},
	}
}

// GetDashboardMetadata returns the value of the DashboardMetadata field in Operation as
// a DashboardMetadata value.
// If the field is unknown or null, the boolean return value is false.
func (m *Operation) GetDashboardMetadata(ctx context.Context) (DashboardMetadata, bool) {
	var e DashboardMetadata
	if m.DashboardMetadata.IsNull() || m.DashboardMetadata.IsUnknown() {
		return e, false
	}
	var v DashboardMetadata
	d := m.DashboardMetadata.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetDashboardMetadata sets the value of the DashboardMetadata field in Operation.
func (m *Operation) SetDashboardMetadata(ctx context.Context, v DashboardMetadata) {
	vs := v.ToObjectValue(ctx)
	m.DashboardMetadata = vs
}

// A resource managed by a deployment. Resources are implicitly created,
// updated, or deleted when operations are recorded on a version.
type Resource struct {
	// Dashboard-specific metadata; set only for dashboard resources.
	DashboardMetadata types.Object `tfsdk:"dashboard_metadata"`
	// The action performed on this resource during the last version.
	LastActionType types.String `tfsdk:"last_action_type"`
	// The version_id of the last version where this resource was updated.
	LastVersionId types.String `tfsdk:"last_version_id"`
	// Resource name. Format:
	// deployments/{deployment_id}/resources/{resource_key}
	Name types.String `tfsdk:"name"`
	// ID that references the actual resource in the workspace (e.g. the job ID,
	// pipeline ID).
	ResourceId types.String `tfsdk:"resource_id"`
	// Resource identifier within the bundle (e.g. "jobs.foo", "pipelines.bar",
	// "jobs.foo.permissions").
	ResourceKey types.String `tfsdk:"resource_key"`
	// The type of the deployment resource.
	ResourceType types.String `tfsdk:"resource_type"`
	// Serialized local config state (what the CLI deployed). Opaque to this
	// service; see Operation.state for why this is a string and not
	// google.protobuf.Value.
	State types.String `tfsdk:"state"`
	// When the last operation that updated this resource's recorded state was
	// applied. Pairs with last_action_type and last_version_id (all three
	// advance together on that write).
	UpdateTime timetypes.RFC3339 `tfsdk:"update_time"`
}

func (to *Resource) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from Resource) {
	if !from.DashboardMetadata.IsNull() && !from.DashboardMetadata.IsUnknown() {
		if toDashboardMetadata, ok := to.GetDashboardMetadata(ctx); ok {
			if fromDashboardMetadata, ok := from.GetDashboardMetadata(ctx); ok {
				// Recursively sync the fields of DashboardMetadata
				toDashboardMetadata.SyncFieldsDuringCreateOrUpdate(ctx, fromDashboardMetadata)
				to.SetDashboardMetadata(ctx, toDashboardMetadata)
			}
		}
	}
}

func (to *Resource) SyncFieldsDuringRead(ctx context.Context, from Resource) {
	if !from.DashboardMetadata.IsNull() && !from.DashboardMetadata.IsUnknown() {
		if toDashboardMetadata, ok := to.GetDashboardMetadata(ctx); ok {
			if fromDashboardMetadata, ok := from.GetDashboardMetadata(ctx); ok {
				toDashboardMetadata.SyncFieldsDuringRead(ctx, fromDashboardMetadata)
				to.SetDashboardMetadata(ctx, toDashboardMetadata)
			}
		}
	}
}

func (m Resource) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["dashboard_metadata"] = attrs["dashboard_metadata"].SetComputed()
	attrs["last_action_type"] = attrs["last_action_type"].SetComputed()
	attrs["last_version_id"] = attrs["last_version_id"].SetComputed()
	attrs["name"] = attrs["name"].SetOptional()
	attrs["resource_id"] = attrs["resource_id"].SetOptional()
	attrs["resource_key"] = attrs["resource_key"].SetOptional()
	attrs["resource_key"] = attrs["resource_key"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.RequiresReplace()).(tfschema.AttributeBuilder)
	attrs["resource_type"] = attrs["resource_type"].SetRequired()
	attrs["resource_type"] = attrs["resource_type"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.RequiresReplace()).(tfschema.AttributeBuilder)
	attrs["state"] = attrs["state"].SetOptional()
	attrs["update_time"] = attrs["update_time"].SetComputed()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in Resource.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m Resource) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"dashboard_metadata": reflect.TypeFor[DashboardMetadata](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, Resource
// only implements ToObjectValue() and Type().
func (m Resource) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"dashboard_metadata": m.DashboardMetadata,
			"last_action_type":   m.LastActionType,
			"last_version_id":    m.LastVersionId,
			"name":               m.Name,
			"resource_id":        m.ResourceId,
			"resource_key":       m.ResourceKey,
			"resource_type":      m.ResourceType,
			"state":              m.State,
			"update_time":        m.UpdateTime,
		})
}

// Type implements basetypes.ObjectValuable.
func (m Resource) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"dashboard_metadata": DashboardMetadata{}.Type(ctx),
			"last_action_type":   types.StringType,
			"last_version_id":    types.StringType,
			"name":               types.StringType,
			"resource_id":        types.StringType,
			"resource_key":       types.StringType,
			"resource_type":      types.StringType,
			"state":              types.StringType,
			"update_time":        timetypes.RFC3339{}.Type(ctx),
		},
	}
}

// GetDashboardMetadata returns the value of the DashboardMetadata field in Resource as
// a DashboardMetadata value.
// If the field is unknown or null, the boolean return value is false.
func (m *Resource) GetDashboardMetadata(ctx context.Context) (DashboardMetadata, bool) {
	var e DashboardMetadata
	if m.DashboardMetadata.IsNull() || m.DashboardMetadata.IsUnknown() {
		return e, false
	}
	var v DashboardMetadata
	d := m.DashboardMetadata.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetDashboardMetadata sets the value of the DashboardMetadata field in Resource.
func (m *Resource) SetDashboardMetadata(ctx context.Context, v DashboardMetadata) {
	vs := v.ToObjectValue(ctx)
	m.DashboardMetadata = vs
}

// A resource operation to record when a version is created. Each staged
// operation identifies the resource it applies to and the action planned for
// it; the server records the operation in `OPERATION_STATUS_PENDING`, and its
// outcome is filled in later via UpdateOperation.
type StagedOperation struct {
	// The type of operation planned for this resource.
	ActionType types.String `tfsdk:"action_type"`
	// The key identifying the resource this operation applies to (e.g.
	// "jobs.foo", "pipelines.bar"). Becomes the final component of the
	// operation's name and must be unique among the operations in the version.
	ResourceKey types.String `tfsdk:"resource_key"`
}

func (to *StagedOperation) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from StagedOperation) {
}

func (to *StagedOperation) SyncFieldsDuringRead(ctx context.Context, from StagedOperation) {
}

func (m StagedOperation) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["action_type"] = attrs["action_type"].SetRequired()
	attrs["resource_key"] = attrs["resource_key"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in StagedOperation.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m StagedOperation) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, StagedOperation
// only implements ToObjectValue() and Type().
func (m StagedOperation) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"action_type":  m.ActionType,
			"resource_key": m.ResourceKey,
		})
}

// Type implements basetypes.ObjectValuable.
func (m StagedOperation) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"action_type":  types.StringType,
			"resource_key": types.StringType,
		},
	}
}

type UpdateDeploymentRequest struct {
	// The deployment to update. Its `name` selects the deployment; the fields
	// named in `update_mask` carry the new values. All other fields are
	// ignored.
	Deployment types.Object `tfsdk:"deployment"`
	// Resource name of the deployment. Format: deployments/{deployment_id}
	Name types.String `tfsdk:"-"`
	// The fields to update; supported paths are `display_name`,
	// `deployment_mode`, `target_name`, `workspace_info`, and
	// `sibling_targets`. An empty mask or any other path returns
	// INVALID_PARAMETER_VALUE.
	UpdateMask types.String `tfsdk:"-"`
}

func (to *UpdateDeploymentRequest) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from UpdateDeploymentRequest) {
	if !from.Deployment.IsNull() && !from.Deployment.IsUnknown() {
		if toDeployment, ok := to.GetDeployment(ctx); ok {
			if fromDeployment, ok := from.GetDeployment(ctx); ok {
				// Recursively sync the fields of Deployment
				toDeployment.SyncFieldsDuringCreateOrUpdate(ctx, fromDeployment)
				to.SetDeployment(ctx, toDeployment)
			}
		}
	}
}

func (to *UpdateDeploymentRequest) SyncFieldsDuringRead(ctx context.Context, from UpdateDeploymentRequest) {
	if !from.Deployment.IsNull() && !from.Deployment.IsUnknown() {
		if toDeployment, ok := to.GetDeployment(ctx); ok {
			if fromDeployment, ok := from.GetDeployment(ctx); ok {
				toDeployment.SyncFieldsDuringRead(ctx, fromDeployment)
				to.SetDeployment(ctx, toDeployment)
			}
		}
	}
}

func (m UpdateDeploymentRequest) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["deployment"] = attrs["deployment"].SetRequired()
	attrs["name"] = attrs["name"].SetRequired()
	attrs["update_mask"] = attrs["update_mask"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in UpdateDeploymentRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m UpdateDeploymentRequest) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"deployment": reflect.TypeFor[Deployment](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, UpdateDeploymentRequest
// only implements ToObjectValue() and Type().
func (m UpdateDeploymentRequest) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"deployment":  m.Deployment,
			"name":        m.Name,
			"update_mask": m.UpdateMask,
		})
}

// Type implements basetypes.ObjectValuable.
func (m UpdateDeploymentRequest) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"deployment":  Deployment{}.Type(ctx),
			"name":        types.StringType,
			"update_mask": types.StringType,
		},
	}
}

// GetDeployment returns the value of the Deployment field in UpdateDeploymentRequest as
// a Deployment value.
// If the field is unknown or null, the boolean return value is false.
func (m *UpdateDeploymentRequest) GetDeployment(ctx context.Context) (Deployment, bool) {
	var e Deployment
	if m.Deployment.IsNull() || m.Deployment.IsUnknown() {
		return e, false
	}
	var v Deployment
	d := m.Deployment.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetDeployment sets the value of the Deployment field in UpdateDeploymentRequest.
func (m *UpdateDeploymentRequest) SetDeployment(ctx context.Context, v Deployment) {
	vs := v.ToObjectValue(ctx)
	m.Deployment = vs
}

// A request to update an Operation. Only `state`, `error_message`,
// `resource_id`, `status`, and `dashboard_metadata` may be updated.
type UpdateOperationRequest struct {
	// Resource name of the operation. Format:
	// deployments/{deployment_id}/versions/{version_id}/operations/{resource_key}
	Name types.String `tfsdk:"-"`
	// The operation to update. Its `name` selects the operation; the fields
	// named in `update_mask` carry the new values; and `sequence_id` carries
	// the optimistic-concurrency precondition (see the field docs on
	// Operation). All other fields are ignored.
	Operation types.Object `tfsdk:"operation"`
	// The set of fields to update. Required; supported paths are `state`,
	// `error_message`, `resource_id`, `status`, and `dashboard_metadata`. An
	// empty mask or any other path is rejected with INVALID_PARAMETER_VALUE.
	//
	// The field mask must be a single string, with multiple fields separated by
	// commas (no spaces). The field path is relative to the resource object,
	// using a dot (`.`) to navigate sub-fields (e.g., `author.given_name`).
	// Specification of elements in sequence or map fields is not allowed, as
	// only the entire collection field can be specified. Field names must
	// exactly match the resource field names.
	//
	// A field mask of `*` indicates full replacement. It’s recommended to
	// always explicitly list the fields being updated and avoid using `*`
	// wildcards, as it can lead to unintended results if the API changes in the
	// future.
	UpdateMask types.String `tfsdk:"update_mask"`
}

func (to *UpdateOperationRequest) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from UpdateOperationRequest) {
	if !from.Operation.IsNull() && !from.Operation.IsUnknown() {
		if toOperation, ok := to.GetOperation(ctx); ok {
			if fromOperation, ok := from.GetOperation(ctx); ok {
				// Recursively sync the fields of Operation
				toOperation.SyncFieldsDuringCreateOrUpdate(ctx, fromOperation)
				to.SetOperation(ctx, toOperation)
			}
		}
	}
}

func (to *UpdateOperationRequest) SyncFieldsDuringRead(ctx context.Context, from UpdateOperationRequest) {
	if !from.Operation.IsNull() && !from.Operation.IsUnknown() {
		if toOperation, ok := to.GetOperation(ctx); ok {
			if fromOperation, ok := from.GetOperation(ctx); ok {
				toOperation.SyncFieldsDuringRead(ctx, fromOperation)
				to.SetOperation(ctx, toOperation)
			}
		}
	}
}

func (m UpdateOperationRequest) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["operation"] = attrs["operation"].SetRequired()
	attrs["update_mask"] = attrs["update_mask"].SetRequired()
	attrs["name"] = attrs["name"].SetRequired()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in UpdateOperationRequest.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m UpdateOperationRequest) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"operation": reflect.TypeFor[Operation](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, UpdateOperationRequest
// only implements ToObjectValue() and Type().
func (m UpdateOperationRequest) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"name":        m.Name,
			"operation":   m.Operation,
			"update_mask": m.UpdateMask,
		})
}

// Type implements basetypes.ObjectValuable.
func (m UpdateOperationRequest) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"name":        types.StringType,
			"operation":   Operation{}.Type(ctx),
			"update_mask": types.StringType,
		},
	}
}

// GetOperation returns the value of the Operation field in UpdateOperationRequest as
// a Operation value.
// If the field is unknown or null, the boolean return value is false.
func (m *UpdateOperationRequest) GetOperation(ctx context.Context) (Operation, bool) {
	var e Operation
	if m.Operation.IsNull() || m.Operation.IsUnknown() {
		return e, false
	}
	var v Operation
	d := m.Operation.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetOperation sets the value of the Operation field in UpdateOperationRequest.
func (m *UpdateOperationRequest) SetOperation(ctx context.Context, v Operation) {
	vs := v.ToObjectValue(ctx)
	m.Operation = vs
}

// A single invocation of a deploy or destroy command against a deployment.
// Creating a version acquires an exclusive lock on the parent deployment.
type Version struct {
	// CLI version used to initiate the version.
	CliVersion types.String `tfsdk:"cli_version"`
	// When the version completed. Unset while the version is in progress.
	CompleteTime timetypes.RFC3339 `tfsdk:"complete_time"`
	// The user who completed the version (email or principal name). May differ
	// from `created_by` when another user force-completes the version.
	CompletedBy types.String `tfsdk:"completed_by"`
	// Why the version was completed. Unset while in progress. Set when status
	// transitions to COMPLETED.
	CompletionReason types.String `tfsdk:"completion_reason"`
	// When the version was created.
	CreateTime timetypes.RFC3339 `tfsdk:"create_time"`
	// The user who created the version (email or principal name).
	CreatedBy types.String `tfsdk:"created_by"`
	// Bundle target deployment mode (development or production), captured at
	// the time of this version.
	DeploymentMode types.String `tfsdk:"deployment_mode"`
	// Display name for the deployment, captured at the time of this version. Up
	// to 256 characters. When present, creating the version updates the
	// deployment display name. An empty value clears it; an absent value leaves
	// the current deployment display name unchanged.
	DisplayName types.String `tfsdk:"display_name"`
	// Git provenance of the source, captured at the time of this version.
	GitInfo types.Object `tfsdk:"git_info"`
	// Resource name of the version. Format:
	// deployments/{deployment_id}/versions/{version_id}
	Name types.String `tfsdk:"name"`
	// The full operation plan for this version: one PENDING operation per
	// entry, recorded in the same transaction. Input only -- supplied on create
	// and never returned by create/get/list; read the recorded operations via
	// ListOperations.
	Operations types.List `tfsdk:"operations"`
	// The version_id this version was created on top of — the deployment's
	// most recent version at creation time. Leave unset when creating the first
	// version (the deployment has no prior versions). Set by the client on
	// creation and immutable thereafter.
	//
	// Acts as an optimistic-concurrency precondition: the server requires it to
	// equal the deployment's current most-recent version (and to be unset when
	// the deployment has no versions) and returns `INVALID_PARAMETER_VALUE` on
	// mismatch, so a deploy racing against a concurrent deploy is rejected
	// rather than silently overwriting it.
	PreviousVersionId types.String `tfsdk:"previous_version_id"`
	// What created this version, as the client reports it. Set by the client on
	// creation and immutable thereafter. Unset when the client does not report
	// it.
	Source types.Object `tfsdk:"source"`
	// Status of the version: IN_PROGRESS or COMPLETED.
	Status types.String `tfsdk:"status"`
	// Target name of the deployment, captured at the time of this version.
	TargetName types.String `tfsdk:"target_name"`
	// Version identifier within the parent deployment, assigned by the client
	// on creation. A numeric string (base-10, fits in a signed 64-bit integer)
	// that is greater than or equal to 1. Version IDs are strictly increasing
	// within a deployment but are not required to start at 1 or to be
	// contiguous.
	VersionId types.String `tfsdk:"version_id"`
	// Type of version (deploy or destroy).
	VersionType types.String `tfsdk:"version_type"`
	// Workspace location of the deployment, captured at the time of this
	// version.
	WorkspaceInfo types.Object `tfsdk:"workspace_info"`
}

func (to *Version) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from Version) {
	if !from.GitInfo.IsNull() && !from.GitInfo.IsUnknown() {
		if toGitInfo, ok := to.GetGitInfo(ctx); ok {
			if fromGitInfo, ok := from.GetGitInfo(ctx); ok {
				// Recursively sync the fields of GitInfo
				toGitInfo.SyncFieldsDuringCreateOrUpdate(ctx, fromGitInfo)
				to.SetGitInfo(ctx, toGitInfo)
			}
		}
	}
	if !from.Operations.IsUnknown() && !from.Operations.IsNull() {
		// Operations is an input only field and not returned by the service, so we keep the value from the prior state.
		to.Operations = from.Operations
	}
	if !from.Operations.IsNull() && !from.Operations.IsUnknown() && to.Operations.IsNull() && len(from.Operations.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Operations, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Operations = from.Operations
	}
	if !from.Operations.IsNull() && !from.Operations.IsUnknown() {
		if toOperations, ok := to.GetOperations(ctx); ok {
			if fromOperations, ok := from.GetOperations(ctx); ok {
				// Recursively sync the fields of each Operations element by position.
				for i := range toOperations {
					if i < len(fromOperations) {
						toOperations[i].SyncFieldsDuringCreateOrUpdate(ctx, fromOperations[i])
					}
				}
				to.SetOperations(ctx, toOperations)
			}
		}
	}
	if !from.Source.IsNull() && !from.Source.IsUnknown() {
		if toSource, ok := to.GetSource(ctx); ok {
			if fromSource, ok := from.GetSource(ctx); ok {
				// Recursively sync the fields of Source
				toSource.SyncFieldsDuringCreateOrUpdate(ctx, fromSource)
				to.SetSource(ctx, toSource)
			}
		}
	}
	if !from.WorkspaceInfo.IsNull() && !from.WorkspaceInfo.IsUnknown() {
		if toWorkspaceInfo, ok := to.GetWorkspaceInfo(ctx); ok {
			if fromWorkspaceInfo, ok := from.GetWorkspaceInfo(ctx); ok {
				// Recursively sync the fields of WorkspaceInfo
				toWorkspaceInfo.SyncFieldsDuringCreateOrUpdate(ctx, fromWorkspaceInfo)
				to.SetWorkspaceInfo(ctx, toWorkspaceInfo)
			}
		}
	}
}

func (to *Version) SyncFieldsDuringRead(ctx context.Context, from Version) {
	if !from.GitInfo.IsNull() && !from.GitInfo.IsUnknown() {
		if toGitInfo, ok := to.GetGitInfo(ctx); ok {
			if fromGitInfo, ok := from.GetGitInfo(ctx); ok {
				toGitInfo.SyncFieldsDuringRead(ctx, fromGitInfo)
				to.SetGitInfo(ctx, toGitInfo)
			}
		}
	}
	if !from.Operations.IsUnknown() && !from.Operations.IsNull() {
		// Operations is an input only field and not returned by the service, so we keep the value from the prior state.
		to.Operations = from.Operations
	}
	if !from.Operations.IsNull() && !from.Operations.IsUnknown() && to.Operations.IsNull() && len(from.Operations.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Operations, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Operations = from.Operations
	}
	if !from.Operations.IsNull() && !from.Operations.IsUnknown() {
		if toOperations, ok := to.GetOperations(ctx); ok {
			if fromOperations, ok := from.GetOperations(ctx); ok {
				for i := range toOperations {
					if i < len(fromOperations) {
						toOperations[i].SyncFieldsDuringRead(ctx, fromOperations[i])
					}
				}
				to.SetOperations(ctx, toOperations)
			}
		}
	}
	if !from.Source.IsNull() && !from.Source.IsUnknown() {
		if toSource, ok := to.GetSource(ctx); ok {
			if fromSource, ok := from.GetSource(ctx); ok {
				toSource.SyncFieldsDuringRead(ctx, fromSource)
				to.SetSource(ctx, toSource)
			}
		}
	}
	if !from.WorkspaceInfo.IsNull() && !from.WorkspaceInfo.IsUnknown() {
		if toWorkspaceInfo, ok := to.GetWorkspaceInfo(ctx); ok {
			if fromWorkspaceInfo, ok := from.GetWorkspaceInfo(ctx); ok {
				toWorkspaceInfo.SyncFieldsDuringRead(ctx, fromWorkspaceInfo)
				to.SetWorkspaceInfo(ctx, toWorkspaceInfo)
			}
		}
	}
}

func (m Version) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["cli_version"] = attrs["cli_version"].SetRequired()
	attrs["cli_version"] = attrs["cli_version"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.RequiresReplace()).(tfschema.AttributeBuilder)
	attrs["complete_time"] = attrs["complete_time"].SetComputed()
	attrs["completed_by"] = attrs["completed_by"].SetComputed()
	attrs["completion_reason"] = attrs["completion_reason"].SetComputed()
	attrs["create_time"] = attrs["create_time"].SetComputed()
	attrs["created_by"] = attrs["created_by"].SetComputed()
	attrs["deployment_mode"] = attrs["deployment_mode"].SetOptional()
	attrs["deployment_mode"] = attrs["deployment_mode"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.RequiresReplace()).(tfschema.AttributeBuilder)
	attrs["display_name"] = attrs["display_name"].SetOptional()
	attrs["display_name"] = attrs["display_name"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.RequiresReplace()).(tfschema.AttributeBuilder)
	attrs["git_info"] = attrs["git_info"].SetOptional()
	attrs["git_info"] = attrs["git_info"].(tfschema.SingleNestedAttributeBuilder).AddPlanModifier(objectplanmodifier.RequiresReplace()).(tfschema.AttributeBuilder)
	attrs["name"] = attrs["name"].SetOptional()
	attrs["operations"] = attrs["operations"].SetOptional()
	attrs["operations"] = attrs["operations"].SetComputed()
	attrs["operations"] = attrs["operations"].(tfschema.ListNestedAttributeBuilder).AddPlanModifier(listplanmodifier.UseStateForUnknown()).(tfschema.AttributeBuilder)
	attrs["previous_version_id"] = attrs["previous_version_id"].SetOptional()
	attrs["previous_version_id"] = attrs["previous_version_id"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.RequiresReplace()).(tfschema.AttributeBuilder)
	attrs["source"] = attrs["source"].SetOptional()
	attrs["status"] = attrs["status"].SetComputed()
	attrs["target_name"] = attrs["target_name"].SetOptional()
	attrs["target_name"] = attrs["target_name"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.RequiresReplace()).(tfschema.AttributeBuilder)
	attrs["version_id"] = attrs["version_id"].SetComputed()
	attrs["version_type"] = attrs["version_type"].SetRequired()
	attrs["version_type"] = attrs["version_type"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.RequiresReplace()).(tfschema.AttributeBuilder)
	attrs["workspace_info"] = attrs["workspace_info"].SetOptional()
	attrs["workspace_info"] = attrs["workspace_info"].(tfschema.SingleNestedAttributeBuilder).AddPlanModifier(objectplanmodifier.RequiresReplace()).(tfschema.AttributeBuilder)

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in Version.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m Version) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"git_info":       reflect.TypeFor[GitInfo](),
		"operations":     reflect.TypeFor[StagedOperation](),
		"source":         reflect.TypeFor[VersionSource](),
		"workspace_info": reflect.TypeFor[WorkspaceInfo](),
	}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, Version
// only implements ToObjectValue() and Type().
func (m Version) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"cli_version":         m.CliVersion,
			"complete_time":       m.CompleteTime,
			"completed_by":        m.CompletedBy,
			"completion_reason":   m.CompletionReason,
			"create_time":         m.CreateTime,
			"created_by":          m.CreatedBy,
			"deployment_mode":     m.DeploymentMode,
			"display_name":        m.DisplayName,
			"git_info":            m.GitInfo,
			"name":                m.Name,
			"operations":          m.Operations,
			"previous_version_id": m.PreviousVersionId,
			"source":              m.Source,
			"status":              m.Status,
			"target_name":         m.TargetName,
			"version_id":          m.VersionId,
			"version_type":        m.VersionType,
			"workspace_info":      m.WorkspaceInfo,
		})
}

// Type implements basetypes.ObjectValuable.
func (m Version) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"cli_version":       types.StringType,
			"complete_time":     timetypes.RFC3339{}.Type(ctx),
			"completed_by":      types.StringType,
			"completion_reason": types.StringType,
			"create_time":       timetypes.RFC3339{}.Type(ctx),
			"created_by":        types.StringType,
			"deployment_mode":   types.StringType,
			"display_name":      types.StringType,
			"git_info":          GitInfo{}.Type(ctx),
			"name":              types.StringType,
			"operations": basetypes.ListType{
				ElemType: StagedOperation{}.Type(ctx),
			},
			"previous_version_id": types.StringType,
			"source":              VersionSource{}.Type(ctx),
			"status":              types.StringType,
			"target_name":         types.StringType,
			"version_id":          types.StringType,
			"version_type":        types.StringType,
			"workspace_info":      WorkspaceInfo{}.Type(ctx),
		},
	}
}

// GetGitInfo returns the value of the GitInfo field in Version as
// a GitInfo value.
// If the field is unknown or null, the boolean return value is false.
func (m *Version) GetGitInfo(ctx context.Context) (GitInfo, bool) {
	var e GitInfo
	if m.GitInfo.IsNull() || m.GitInfo.IsUnknown() {
		return e, false
	}
	var v GitInfo
	d := m.GitInfo.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetGitInfo sets the value of the GitInfo field in Version.
func (m *Version) SetGitInfo(ctx context.Context, v GitInfo) {
	vs := v.ToObjectValue(ctx)
	m.GitInfo = vs
}

// GetOperations returns the value of the Operations field in Version as
// a slice of StagedOperation values.
// If the field is unknown or null, the boolean return value is false.
func (m *Version) GetOperations(ctx context.Context) ([]StagedOperation, bool) {
	if m.Operations.IsNull() || m.Operations.IsUnknown() {
		return nil, false
	}
	var v []StagedOperation
	d := m.Operations.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetOperations sets the value of the Operations field in Version.
func (m *Version) SetOperations(ctx context.Context, v []StagedOperation) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["operations"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Operations = types.ListValueMust(t, vs)
}

// GetSource returns the value of the Source field in Version as
// a VersionSource value.
// If the field is unknown or null, the boolean return value is false.
func (m *Version) GetSource(ctx context.Context) (VersionSource, bool) {
	var e VersionSource
	if m.Source.IsNull() || m.Source.IsUnknown() {
		return e, false
	}
	var v VersionSource
	d := m.Source.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetSource sets the value of the Source field in Version.
func (m *Version) SetSource(ctx context.Context, v VersionSource) {
	vs := v.ToObjectValue(ctx)
	m.Source = vs
}

// GetWorkspaceInfo returns the value of the WorkspaceInfo field in Version as
// a WorkspaceInfo value.
// If the field is unknown or null, the boolean return value is false.
func (m *Version) GetWorkspaceInfo(ctx context.Context) (WorkspaceInfo, bool) {
	var e WorkspaceInfo
	if m.WorkspaceInfo.IsNull() || m.WorkspaceInfo.IsUnknown() {
		return e, false
	}
	var v WorkspaceInfo
	d := m.WorkspaceInfo.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetWorkspaceInfo sets the value of the WorkspaceInfo field in Version.
func (m *Version) SetWorkspaceInfo(ctx context.Context, v WorkspaceInfo) {
	vs := v.ToObjectValue(ctx)
	m.WorkspaceInfo = vs
}

// What created a version, as the client reports it.
type VersionSource struct {
	// The auto-deploy attempt that created the version, in the format
	// `webhook-triggers/{trigger_id}/attempts/{attempt_id}`, where both IDs are
	// lowercase UUIDs. Requires `kind` to be `VERSION_SOURCE_KIND_AUTO_DEPLOY`.
	AutoDeployAttempt types.String `tfsdk:"auto_deploy_attempt"`
	// The kind of client that created the version.
	Kind types.String `tfsdk:"kind"`
}

func (to *VersionSource) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from VersionSource) {
}

func (to *VersionSource) SyncFieldsDuringRead(ctx context.Context, from VersionSource) {
}

func (m VersionSource) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["auto_deploy_attempt"] = attrs["auto_deploy_attempt"].SetOptional()
	attrs["kind"] = attrs["kind"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in VersionSource.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m VersionSource) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, VersionSource
// only implements ToObjectValue() and Type().
func (m VersionSource) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"auto_deploy_attempt": m.AutoDeployAttempt,
			"kind":                m.Kind,
		})
}

// Type implements basetypes.ObjectValuable.
func (m VersionSource) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"auto_deploy_attempt": types.StringType,
			"kind":                types.StringType,
		},
	}
}

// Workspace location of a bundle deployment, captured at deploy time.
type WorkspaceInfo struct {
	// Path of the bundle root (the directory containing databricks.yml)
	// relative to git_folder_path. Empty when the deployment is not from a
	// Databricks Git folder.
	BundleRootPath types.String `tfsdk:"bundle_root_path"`
	// Absolute workspace path where the deployed bundle files live. Mirrors the
	// workspace.file_path field in DABs bundle config.
	FilePath types.String `tfsdk:"file_path"`
	// When deployed from a Databricks Git folder, the absolute workspace path
	// of that folder; empty for local deploys.
	GitFolderPath types.String `tfsdk:"git_folder_path"`
	// Absolute workspace path of the deployment root — the base path the
	// deployed files live under. Mirrors workspace.root_path in the DABs bundle
	// config; file_path is its files subdirectory.
	RootPath types.String `tfsdk:"root_path"`
	// Whether files are served directly from the source sync root instead of
	// being copied into file_path.
	SourceLinked types.Bool `tfsdk:"source_linked"`
}

func (to *WorkspaceInfo) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from WorkspaceInfo) {
}

func (to *WorkspaceInfo) SyncFieldsDuringRead(ctx context.Context, from WorkspaceInfo) {
}

func (m WorkspaceInfo) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["bundle_root_path"] = attrs["bundle_root_path"].SetOptional()
	attrs["file_path"] = attrs["file_path"].SetOptional()
	attrs["git_folder_path"] = attrs["git_folder_path"].SetOptional()
	attrs["root_path"] = attrs["root_path"].SetOptional()
	attrs["source_linked"] = attrs["source_linked"].SetOptional()

	return attrs
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in WorkspaceInfo.
// Container types (types.Map, types.List, types.Set) and object types (types.Object) do not carry
// the type information of their elements in the Go type system. This function provides a way to
// retrieve the type information of the elements in complex fields at runtime. The values of the map
// are the reflected types of the contained elements. They must be either primitive values from the
// plugin framework type system (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF
// SDK values.
func (m WorkspaceInfo) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, WorkspaceInfo
// only implements ToObjectValue() and Type().
func (m WorkspaceInfo) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"bundle_root_path": m.BundleRootPath,
			"file_path":        m.FilePath,
			"git_folder_path":  m.GitFolderPath,
			"root_path":        m.RootPath,
			"source_linked":    m.SourceLinked,
		})
}

// Type implements basetypes.ObjectValuable.
func (m WorkspaceInfo) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"bundle_root_path": types.StringType,
			"file_path":        types.StringType,
			"git_folder_path":  types.StringType,
			"root_path":        types.StringType,
			"source_linked":    types.BoolType,
		},
	}
}
