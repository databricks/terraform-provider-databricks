// Code generated from OpenAPI specs by Databricks SDK Generator. DO NOT EDIT.

package rfa_access_request_destinations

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

const resourceName = "rfa_access_request_destinations"

var _ resource.ResourceWithConfigure = &AccessRequestDestinationResource{}
var _ resource.ResourceWithModifyPlan = &AccessRequestDestinationResource{}
var _ resource.ResourceWithIdentity = &AccessRequestDestinationResource{}

func ResourceAccessRequestDestination() resource.Resource {
	return &AccessRequestDestinationResource{}
}

type AccessRequestDestinationResource struct {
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

// AccessRequestDestinations extends the main model with additional fields.
type AccessRequestDestinations struct {
	// Indicates whether any destinations are hidden from the caller due to a
	// lack of permissions. This value is true if the caller does not have
	// permission to see all destinations.
	AreAnyDestinationsHidden types.Bool `tfsdk:"are_any_destinations_hidden"`
	// The source securable from which the destinations are inherited. Either
	// the same value as securable (if destination is set directly on the
	// securable) or the nearest parent securable with destinations set.
	DestinationSourceSecurable types.Object `tfsdk:"destination_source_securable"`
	// The access request destinations for the securable.
	Destinations types.Set `tfsdk:"destinations"`
	// The full name of the securable, repeated from **securable**.
	FullName types.String `tfsdk:"full_name"`
	// The securable for which the access request destinations are being
	// modified or read.
	Securable types.Object `tfsdk:"securable"`
	// The type of the securable, repeated from **securable** as a plain string.
	SecurableType types.String `tfsdk:"securable_type"`
	// The access request URLs shared by every workspace in the metastore. Only
	// set when the securable is a metastore. These URLs are used when neither
	// the requested securable nor its parents have an explicit destination or a
	// default owner email destination, and they take precedence over metastore
	// destinations.
	//
	// A **dynamic_url** and default owner email destinations cannot both be on:
	// saving one turns the other off. Saving a **dynamic_url** while they are
	// on requires a metastore admin.
	//
	// Setting this field removes the metastore destinations in this workspace.
	// The first save also removes the metastore URL destinations of other
	// workspaces. Once set, the configuration can be cleared but not removed.
	UrlConfiguration types.Object `tfsdk:"url_configuration"`
	ProviderConfig   types.Object `tfsdk:"provider_config"`
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in the extended
// AccessRequestDestinations struct. Container types (types.Map, types.List, types.Set) and
// object types (types.Object) do not carry the type information of their elements in the Go
// type system. This function provides a way to retrieve the type information of the elements in
// complex fields at runtime. The values of the map are the reflected types of the contained elements.
// They must be either primitive values from the plugin framework type system
// (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF SDK values.
func (m AccessRequestDestinations) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"destination_source_securable": reflect.TypeFor[catalog_tf.Securable](),
		"destinations":                 reflect.TypeFor[catalog_tf.NotificationDestination](),
		"securable":                    reflect.TypeFor[catalog_tf.Securable](),
		"url_configuration":            reflect.TypeFor[catalog_tf.UrlConfiguration](),
		"provider_config":              reflect.TypeFor[ProviderConfig](),
	}
}

// ToObjectValue returns the object value for the resource, combining attributes from the
// embedded TFSDK model and contains additional fields.
//
// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, AccessRequestDestinations
// only implements ToObjectValue() and Type().
func (m AccessRequestDestinations) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{"are_any_destinations_hidden": m.AreAnyDestinationsHidden,
			"destination_source_securable": m.DestinationSourceSecurable,
			"destinations":                 m.Destinations,
			"full_name":                    m.FullName,
			"securable":                    m.Securable,
			"securable_type":               m.SecurableType,
			"url_configuration":            m.UrlConfiguration,

			"provider_config": m.ProviderConfig,
		},
	)
}

// Type returns the object type with attributes from both the embedded TFSDK model
// and contains additional fields.
func (m AccessRequestDestinations) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{"are_any_destinations_hidden": types.BoolType,
			"destination_source_securable": catalog_tf.Securable{}.Type(ctx),
			"destinations": basetypes.SetType{
				ElemType: catalog_tf.NotificationDestination{}.Type(ctx),
			},
			"full_name":         types.StringType,
			"securable":         catalog_tf.Securable{}.Type(ctx),
			"securable_type":    types.StringType,
			"url_configuration": catalog_tf.UrlConfiguration{}.Type(ctx),

			"provider_config": ProviderConfig{}.Type(ctx),
		},
	}
}

// SyncFieldsDuringCreateOrUpdate copies values from the plan into the receiver,
// including both embedded model fields and additional fields. This method is called
// during create and update.
func (to *AccessRequestDestinations) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from AccessRequestDestinations) {
	if !from.DestinationSourceSecurable.IsNull() && !from.DestinationSourceSecurable.IsUnknown() {
		if toDestinationSourceSecurable, ok := to.GetDestinationSourceSecurable(ctx); ok {
			if fromDestinationSourceSecurable, ok := from.GetDestinationSourceSecurable(ctx); ok {
				// Recursively sync the fields of DestinationSourceSecurable
				toDestinationSourceSecurable.SyncFieldsDuringCreateOrUpdate(ctx, fromDestinationSourceSecurable)
				to.SetDestinationSourceSecurable(ctx, toDestinationSourceSecurable)
			}
		}
	}
	if !from.Destinations.IsNull() && !from.Destinations.IsUnknown() && to.Destinations.IsNull() && len(from.Destinations.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Destinations, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Destinations = from.Destinations
	}
	if !from.Securable.IsNull() && !from.Securable.IsUnknown() {
		if toSecurable, ok := to.GetSecurable(ctx); ok {
			if fromSecurable, ok := from.GetSecurable(ctx); ok {
				// Recursively sync the fields of Securable
				toSecurable.SyncFieldsDuringCreateOrUpdate(ctx, fromSecurable)
				to.SetSecurable(ctx, toSecurable)
			}
		}
	}
	if !from.UrlConfiguration.IsNull() && !from.UrlConfiguration.IsUnknown() {
		if toUrlConfiguration, ok := to.GetUrlConfiguration(ctx); ok {
			if fromUrlConfiguration, ok := from.GetUrlConfiguration(ctx); ok {
				// Recursively sync the fields of UrlConfiguration
				toUrlConfiguration.SyncFieldsDuringCreateOrUpdate(ctx, fromUrlConfiguration)
				to.SetUrlConfiguration(ctx, toUrlConfiguration)
			}
		}
	}
	to.ProviderConfig = from.ProviderConfig

}

// SyncFieldsDuringRead copies values from the existing state into the receiver,
// including both embedded model fields and additional fields. This method is called
// during read.
func (to *AccessRequestDestinations) SyncFieldsDuringRead(ctx context.Context, from AccessRequestDestinations) {
	if !from.DestinationSourceSecurable.IsNull() && !from.DestinationSourceSecurable.IsUnknown() {
		if toDestinationSourceSecurable, ok := to.GetDestinationSourceSecurable(ctx); ok {
			if fromDestinationSourceSecurable, ok := from.GetDestinationSourceSecurable(ctx); ok {
				toDestinationSourceSecurable.SyncFieldsDuringRead(ctx, fromDestinationSourceSecurable)
				to.SetDestinationSourceSecurable(ctx, toDestinationSourceSecurable)
			}
		}
	}
	if !from.Destinations.IsNull() && !from.Destinations.IsUnknown() && to.Destinations.IsNull() && len(from.Destinations.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for Destinations, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.Destinations = from.Destinations
	}
	if !from.Securable.IsNull() && !from.Securable.IsUnknown() {
		if toSecurable, ok := to.GetSecurable(ctx); ok {
			if fromSecurable, ok := from.GetSecurable(ctx); ok {
				toSecurable.SyncFieldsDuringRead(ctx, fromSecurable)
				to.SetSecurable(ctx, toSecurable)
			}
		}
	}
	if !from.UrlConfiguration.IsNull() && !from.UrlConfiguration.IsUnknown() {
		if toUrlConfiguration, ok := to.GetUrlConfiguration(ctx); ok {
			if fromUrlConfiguration, ok := from.GetUrlConfiguration(ctx); ok {
				toUrlConfiguration.SyncFieldsDuringRead(ctx, fromUrlConfiguration)
				to.SetUrlConfiguration(ctx, toUrlConfiguration)
			}
		}
	}
	to.ProviderConfig = from.ProviderConfig

}

func (m AccessRequestDestinations) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["are_any_destinations_hidden"] = attrs["are_any_destinations_hidden"].SetComputed()
	attrs["destination_source_securable"] = attrs["destination_source_securable"].SetComputed()
	attrs["destinations"] = attrs["destinations"].SetOptional()
	attrs["full_name"] = attrs["full_name"].SetComputed()
	attrs["securable"] = attrs["securable"].SetRequired()
	attrs["securable_type"] = attrs["securable_type"].SetComputed()
	attrs["url_configuration"] = attrs["url_configuration"].SetOptional()

	attrs["securable_type"] = attrs["securable_type"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.UseStateForUnknown()).(tfschema.AttributeBuilder)
	attrs["full_name"] = attrs["full_name"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.UseStateForUnknown()).(tfschema.AttributeBuilder)
	attrs["provider_config"] = attrs["provider_config"].SetOptional()
	attrs["provider_config"] = attrs["provider_config"].SetComputed()
	attrs["provider_config"] = attrs["provider_config"].(tfschema.SingleNestedAttributeBuilder).AddPlanModifier(tfschema.ProviderConfigPlanModifier{})

	return attrs
}

// GetDestinationSourceSecurable returns the value of the DestinationSourceSecurable field in AccessRequestDestinations as
// a catalog_tf.Securable value.
// If the field is unknown or null, the boolean return value is false.
func (m *AccessRequestDestinations) GetDestinationSourceSecurable(ctx context.Context) (catalog_tf.Securable, bool) {
	var e catalog_tf.Securable
	if m.DestinationSourceSecurable.IsNull() || m.DestinationSourceSecurable.IsUnknown() {
		return e, false
	}
	var v catalog_tf.Securable
	d := m.DestinationSourceSecurable.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetDestinationSourceSecurable sets the value of the DestinationSourceSecurable field in AccessRequestDestinations.
func (m *AccessRequestDestinations) SetDestinationSourceSecurable(ctx context.Context, v catalog_tf.Securable) {
	vs := v.ToObjectValue(ctx)
	m.DestinationSourceSecurable = vs
}

// GetDestinations returns the value of the Destinations field in AccessRequestDestinations as
// a slice of catalog_tf.NotificationDestination values.
// If the field is unknown or null, the boolean return value is false.
func (m *AccessRequestDestinations) GetDestinations(ctx context.Context) ([]catalog_tf.NotificationDestination, bool) {
	if m.Destinations.IsNull() || m.Destinations.IsUnknown() {
		return nil, false
	}
	var v []catalog_tf.NotificationDestination
	d := m.Destinations.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetDestinations sets the value of the Destinations field in AccessRequestDestinations.
func (m *AccessRequestDestinations) SetDestinations(ctx context.Context, v []catalog_tf.NotificationDestination) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["destinations"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.Destinations = types.SetValueMust(t, vs)
}

// GetSecurable returns the value of the Securable field in AccessRequestDestinations as
// a catalog_tf.Securable value.
// If the field is unknown or null, the boolean return value is false.
func (m *AccessRequestDestinations) GetSecurable(ctx context.Context) (catalog_tf.Securable, bool) {
	var e catalog_tf.Securable
	if m.Securable.IsNull() || m.Securable.IsUnknown() {
		return e, false
	}
	var v catalog_tf.Securable
	d := m.Securable.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetSecurable sets the value of the Securable field in AccessRequestDestinations.
func (m *AccessRequestDestinations) SetSecurable(ctx context.Context, v catalog_tf.Securable) {
	vs := v.ToObjectValue(ctx)
	m.Securable = vs
}

// GetUrlConfiguration returns the value of the UrlConfiguration field in AccessRequestDestinations as
// a catalog_tf.UrlConfiguration value.
// If the field is unknown or null, the boolean return value is false.
func (m *AccessRequestDestinations) GetUrlConfiguration(ctx context.Context) (catalog_tf.UrlConfiguration, bool) {
	var e catalog_tf.UrlConfiguration
	if m.UrlConfiguration.IsNull() || m.UrlConfiguration.IsUnknown() {
		return e, false
	}
	var v catalog_tf.UrlConfiguration
	d := m.UrlConfiguration.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetUrlConfiguration sets the value of the UrlConfiguration field in AccessRequestDestinations.
func (m *AccessRequestDestinations) SetUrlConfiguration(ctx context.Context, v catalog_tf.UrlConfiguration) {
	vs := v.ToObjectValue(ctx)
	m.UrlConfiguration = vs
}

func (r *AccessRequestDestinationResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = autogen.GetDatabricksProductionName(resourceName)
	// The identity id holds the import ID fields, and some of those can change
	// in place. MutableIdentity turns off the framework check that the identity
	// never changes, see
	// https://developer.hashicorp.com/terraform/plugin/framework/resources/identity#mutable-identities
	resp.ResourceBehavior.MutableIdentity = true
}

func (r *AccessRequestDestinationResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	attrs, blocks := tfschema.ResourceStructToSchemaMap(ctx, AccessRequestDestinations{}, nil)
	resp.Schema = schema.Schema{
		Description: "Terraform schema for Databricks rfa_access_request_destinations",
		Attributes:  attrs,
		Blocks:      blocks,
	}
}

func (r *AccessRequestDestinationResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.Client = autogen.ConfigureResource(req, resp)
}

func (r *AccessRequestDestinationResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	// Skip entirely on destroy (no plan state).
	if req.Plan.Raw.IsNull() {
		return
	}
	if r.Client == nil {
		return
	}
	tfschema.WorkspaceDriftDetection(ctx, r.Client, req, resp)
}

func (r *AccessRequestDestinationResource) IdentitySchema(ctx context.Context, req resource.IdentitySchemaRequest, resp *resource.IdentitySchemaResponse) {
	resp.IdentitySchema = tfschema.WorkspaceResourceIdentitySchema()
}

// setIdentity sets the identity id from the import ID fields in state, in the
// import ID format.
func (r *AccessRequestDestinationResource) setIdentity(ctx context.Context, state tfsdk.State, identity *tfsdk.ResourceIdentity) diag.Diagnostics {
	var diags diag.Diagnostics
	var importIDParts []string

	var securableType types.String
	diags.Append(state.GetAttribute(ctx, path.Root("securable_type"), &securableType)...)
	importIDParts = append(importIDParts, securableType.ValueString())

	var fullName types.String
	diags.Append(state.GetAttribute(ctx, path.Root("full_name"), &fullName)...)
	importIDParts = append(importIDParts, fullName.ValueString())

	if diags.HasError() {
		return diags
	}
	diags.Append(tfschema.SetResourceIdentity(ctx, identity, strings.Join(importIDParts, ","))...)
	return diags
}

func (r *AccessRequestDestinationResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	ctx = pluginfwcontext.SetUserAgentInResourceContext(ctx, resourceName)

	var plan AccessRequestDestinations
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	r.update(ctx, plan, &resp.Diagnostics, &resp.State)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(tfschema.PopulateProviderConfigInState(ctx, r.Client, plan.ProviderConfig, &resp.State)...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(r.setIdentity(ctx, resp.State, resp.Identity)...)
}

func (r *AccessRequestDestinationResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	ctx = pluginfwcontext.SetUserAgentInResourceContext(ctx, resourceName)

	var existingState AccessRequestDestinations
	resp.Diagnostics.Append(req.State.Get(ctx, &existingState)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var readRequest catalog.GetAccessRequestDestinationsRequest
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
	response, err := client.Rfa.GetAccessRequestDestinations(ctx, readRequest)
	if err != nil {
		if apierr.IsMissing(err) {
			// Terraform requires an identity even when the resource is gone, and
			// state written before identity support has none.
			resp.Diagnostics.Append(r.setIdentity(ctx, req.State, resp.Identity)...)
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("failed to get rfa_access_request_destinations", err.Error())
		return
	}

	var newState AccessRequestDestinations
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

func (r *AccessRequestDestinationResource) update(ctx context.Context, plan AccessRequestDestinations, diags *diag.Diagnostics, state *tfsdk.State) {
	var access_request_destinations catalog.AccessRequestDestinations

	diags.Append(converters.TfSdkToGoSdkStruct(ctx, plan, &access_request_destinations)...)
	if diags.HasError() {
		return
	}

	updateRequest := catalog.UpdateAccessRequestDestinationsRequest{
		AccessRequestDestinations: access_request_destinations,
		UpdateMask:                "destinations,securable,url_configuration",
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
	response, err := client.Rfa.UpdateAccessRequestDestinations(ctx, updateRequest)
	if err != nil {
		diags.AddError("failed to update rfa_access_request_destinations", err.Error())
		return
	}

	var newState AccessRequestDestinations

	diags.Append(converters.GoSdkToTfSdkStruct(ctx, response, &newState)...)

	if diags.HasError() {
		return
	}

	newState.SyncFieldsDuringCreateOrUpdate(ctx, plan)
	diags.Append(state.Set(ctx, newState)...)
}

func (r *AccessRequestDestinationResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	ctx = pluginfwcontext.SetUserAgentInResourceContext(ctx, resourceName)

	var plan AccessRequestDestinations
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

func (r *AccessRequestDestinationResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	resp.Diagnostics.AddWarning(
		autogen.GetDatabricksProductionName(resourceName)+" was not reset",
		"Removing this resource from Terraform does not reset or change its configuration in Databricks.",
	)
}

var _ resource.ResourceWithImportState = &AccessRequestDestinationResource{}

func (r *AccessRequestDestinationResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	importID, workspaceID, identityDiags := tfschema.ResolveImportIdentity(ctx, req)
	resp.Diagnostics.Append(identityDiags...)
	if resp.Diagnostics.HasError() {
		return
	}
	parts := strings.Split(importID, ",")

	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		resp.Diagnostics.AddError(
			"Unexpected Import Identifier",
			fmt.Sprintf(
				"Expected import identifier with format: securable_type,full_name. Got: %q",
				importID,
			),
		)
		return
	}

	securableType := parts[0]
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("securable_type"), securableType)...)
	fullName := parts[1]
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("full_name"), fullName)...)

	resp.Diagnostics.Append(tfschema.SetImportWorkspaceID(ctx, &resp.State, workspaceID)...)
}
