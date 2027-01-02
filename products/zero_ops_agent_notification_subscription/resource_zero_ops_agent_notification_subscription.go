// Code generated from OpenAPI specs by Databricks SDK Generator. DO NOT EDIT.

package zero_ops_agent_notification_subscription

import (
	"context"
	"fmt"
	"reflect"
	"strings"

	"github.com/databricks/databricks-sdk-go/apierr"
	"github.com/databricks/databricks-sdk-go/common/types/fieldmask"
	"github.com/databricks/databricks-sdk-go/service/zeroops"
	"github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/autogen"
	pluginfwcommon "github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/common"
	pluginfwcontext "github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/context"
	"github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/converters"
	"github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/tfschema"
	"github.com/databricks/terraform-provider-databricks/internal/service/zeroops_tf"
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

const resourceName = "zero_ops_agent_notification_subscription"

var _ resource.ResourceWithConfigure = &ZeroOpsAgentNotificationSubscriptionResource{}
var _ resource.ResourceWithModifyPlan = &ZeroOpsAgentNotificationSubscriptionResource{}
var _ resource.ResourceWithIdentity = &ZeroOpsAgentNotificationSubscriptionResource{}

func ResourceZeroOpsAgentNotificationSubscription() resource.Resource {
	return &ZeroOpsAgentNotificationSubscriptionResource{}
}

type ZeroOpsAgentNotificationSubscriptionResource struct {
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

// ZeroOpsAgentNotificationSubscription extends the main model with additional fields.
type ZeroOpsAgentNotificationSubscription struct {
	// Receivers for each event type. Each event type may appear only once. An
	// empty list disables notifications.
	EventSubscriptions types.Set `tfsdk:"event_subscriptions"`
	// The notification subscription's resource name, in the format
	// `agents/{zero_ops_agent_id}/notificationSubscription`.
	Name types.String `tfsdk:"name"`
	// The resource name of the parent.
	Parent         types.String `tfsdk:"parent"`
	ProviderConfig types.Object `tfsdk:"provider_config"`
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in the extended
// ZeroOpsAgentNotificationSubscription struct. Container types (types.Map, types.List, types.Set) and
// object types (types.Object) do not carry the type information of their elements in the Go
// type system. This function provides a way to retrieve the type information of the elements in
// complex fields at runtime. The values of the map are the reflected types of the contained elements.
// They must be either primitive values from the plugin framework type system
// (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF SDK values.
func (m ZeroOpsAgentNotificationSubscription) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"event_subscriptions": reflect.TypeFor[zeroops_tf.EventSubscription](),
		"provider_config":     reflect.TypeFor[ProviderConfig](),
	}
}

// ToObjectValue returns the object value for the resource, combining attributes from the
// embedded TFSDK model and contains additional fields.
//
// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ZeroOpsAgentNotificationSubscription
// only implements ToObjectValue() and Type().
func (m ZeroOpsAgentNotificationSubscription) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{"event_subscriptions": m.EventSubscriptions,
			"name":   m.Name,
			"parent": m.Parent,

			"provider_config": m.ProviderConfig,
		},
	)
}

// Type returns the object type with attributes from both the embedded TFSDK model
// and contains additional fields.
func (m ZeroOpsAgentNotificationSubscription) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{"event_subscriptions": basetypes.SetType{
			ElemType: zeroops_tf.EventSubscription{}.Type(ctx),
		},
			"name":   types.StringType,
			"parent": types.StringType,

			"provider_config": ProviderConfig{}.Type(ctx),
		},
	}
}

// SyncFieldsDuringCreateOrUpdate copies values from the plan into the receiver,
// including both embedded model fields and additional fields. This method is called
// during create and update.
func (to *ZeroOpsAgentNotificationSubscription) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from ZeroOpsAgentNotificationSubscription) {
	if !from.EventSubscriptions.IsNull() && !from.EventSubscriptions.IsUnknown() && to.EventSubscriptions.IsNull() && len(from.EventSubscriptions.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for EventSubscriptions, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.EventSubscriptions = from.EventSubscriptions
	}
	if !from.Parent.IsUnknown() {
		to.Parent = from.Parent
	}
	to.ProviderConfig = from.ProviderConfig

}

// SyncFieldsDuringRead copies values from the existing state into the receiver,
// including both embedded model fields and additional fields. This method is called
// during read.
func (to *ZeroOpsAgentNotificationSubscription) SyncFieldsDuringRead(ctx context.Context, from ZeroOpsAgentNotificationSubscription) {
	if !from.EventSubscriptions.IsNull() && !from.EventSubscriptions.IsUnknown() && to.EventSubscriptions.IsNull() && len(from.EventSubscriptions.Elements()) == 0 {
		// The default representation of an empty list for TF autogenerated resources in the resource state is Null.
		// If a user specified a non-Null, empty list for EventSubscriptions, and the deserialized field value is Null,
		// set the resulting resource state to the empty list to match the planned value.
		to.EventSubscriptions = from.EventSubscriptions
	}
	if !from.Parent.IsUnknown() {
		to.Parent = from.Parent
	}
	to.ProviderConfig = from.ProviderConfig

	to.Parent = types.StringValue(strings.TrimSuffix(to.Name.ValueString(), "/notificationSubscription"))
}

func (m ZeroOpsAgentNotificationSubscription) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["event_subscriptions"] = attrs["event_subscriptions"].SetOptional()
	attrs["name"] = attrs["name"].SetComputed()
	attrs["parent"] = attrs["parent"].SetRequired()
	attrs["parent"] = attrs["parent"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.RequiresReplace()).(tfschema.AttributeBuilder)

	attrs["name"] = attrs["name"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.UseStateForUnknown()).(tfschema.AttributeBuilder)
	attrs["provider_config"] = attrs["provider_config"].SetOptional()
	attrs["provider_config"] = attrs["provider_config"].SetComputed()
	attrs["provider_config"] = attrs["provider_config"].(tfschema.SingleNestedAttributeBuilder).AddPlanModifier(tfschema.ProviderConfigPlanModifier{})

	return attrs
}

// GetEventSubscriptions returns the value of the EventSubscriptions field in ZeroOpsAgentNotificationSubscription as
// a slice of zeroops_tf.EventSubscription values.
// If the field is unknown or null, the boolean return value is false.
func (m *ZeroOpsAgentNotificationSubscription) GetEventSubscriptions(ctx context.Context) ([]zeroops_tf.EventSubscription, bool) {
	if m.EventSubscriptions.IsNull() || m.EventSubscriptions.IsUnknown() {
		return nil, false
	}
	var v []zeroops_tf.EventSubscription
	d := m.EventSubscriptions.ElementsAs(ctx, &v, true)
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetEventSubscriptions sets the value of the EventSubscriptions field in ZeroOpsAgentNotificationSubscription.
func (m *ZeroOpsAgentNotificationSubscription) SetEventSubscriptions(ctx context.Context, v []zeroops_tf.EventSubscription) {
	vs := make([]attr.Value, 0, len(v))
	for _, e := range v {
		vs = append(vs, e.ToObjectValue(ctx))
	}
	t := m.Type(ctx).(basetypes.ObjectType).AttrTypes["event_subscriptions"]
	t = t.(attr.TypeWithElementType).ElementType()
	m.EventSubscriptions = types.SetValueMust(t, vs)
}

func (r *ZeroOpsAgentNotificationSubscriptionResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = autogen.GetDatabricksProductionName(resourceName)
	// The identity id holds the import ID fields, and some of those can change
	// in place. MutableIdentity turns off the framework check that the identity
	// never changes, see
	// https://developer.hashicorp.com/terraform/plugin/framework/resources/identity#mutable-identities
	resp.ResourceBehavior.MutableIdentity = true
}

func (r *ZeroOpsAgentNotificationSubscriptionResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	attrs, blocks := tfschema.ResourceStructToSchemaMap(ctx, ZeroOpsAgentNotificationSubscription{}, nil)
	resp.Schema = schema.Schema{
		Description: "Terraform schema for Databricks zero_ops_agent_notification_subscription",
		Attributes:  attrs,
		Blocks:      blocks,
	}
}

func (r *ZeroOpsAgentNotificationSubscriptionResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.Client = autogen.ConfigureResource(req, resp)
}

func (r *ZeroOpsAgentNotificationSubscriptionResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	// Skip entirely on destroy (no plan state).
	if req.Plan.Raw.IsNull() {
		return
	}
	if r.Client == nil {
		return
	}
	tfschema.WorkspaceDriftDetection(ctx, r.Client, req, resp)
}

func (r *ZeroOpsAgentNotificationSubscriptionResource) IdentitySchema(ctx context.Context, req resource.IdentitySchemaRequest, resp *resource.IdentitySchemaResponse) {
	resp.IdentitySchema = tfschema.WorkspaceResourceIdentitySchema()
}

// setIdentity sets the identity id from the import ID fields in state, in the
// import ID format.
func (r *ZeroOpsAgentNotificationSubscriptionResource) setIdentity(ctx context.Context, state tfsdk.State, identity *tfsdk.ResourceIdentity) diag.Diagnostics {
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

func (r *ZeroOpsAgentNotificationSubscriptionResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	ctx = pluginfwcontext.SetUserAgentInResourceContext(ctx, resourceName)

	var plan ZeroOpsAgentNotificationSubscription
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

func (r *ZeroOpsAgentNotificationSubscriptionResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	ctx = pluginfwcontext.SetUserAgentInResourceContext(ctx, resourceName)

	var existingState ZeroOpsAgentNotificationSubscription
	resp.Diagnostics.Append(req.State.Get(ctx, &existingState)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var readRequest zeroops.GetZeroOpsAgentNotificationSubscriptionRequest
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
	response, err := client.ZeroOps.GetZeroOpsAgentNotificationSubscription(ctx, readRequest)
	if err != nil {
		if apierr.IsMissing(err) {
			// Terraform requires an identity even when the resource is gone, and
			// state written before identity support has none.
			resp.Diagnostics.Append(r.setIdentity(ctx, req.State, resp.Identity)...)
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("failed to get zero_ops_agent_notification_subscription", err.Error())
		return
	}

	var newState ZeroOpsAgentNotificationSubscription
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

func (r *ZeroOpsAgentNotificationSubscriptionResource) update(ctx context.Context, plan ZeroOpsAgentNotificationSubscription, diags *diag.Diagnostics, state *tfsdk.State) {
	// AIP-156 singletons have no ID, so derive the computed name from the parent and static path segment.
	plan.Name = types.StringValue(plan.Parent.ValueString() + "/notificationSubscription")
	var zero_ops_agent_notification_subscription zeroops.ZeroOpsAgentNotificationSubscription

	diags.Append(converters.TfSdkToGoSdkStruct(ctx, plan, &zero_ops_agent_notification_subscription)...)
	if diags.HasError() {
		return
	}

	updateRequest := zeroops.UpdateZeroOpsAgentNotificationSubscriptionRequest{
		ZeroOpsAgentNotificationSubscription: zero_ops_agent_notification_subscription,
		Name:                                 plan.Name.ValueString(),
		UpdateMask:                           *fieldmask.New(strings.Split("event_subscriptions", ",")),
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
	response, err := client.ZeroOps.UpdateZeroOpsAgentNotificationSubscription(ctx, updateRequest)
	if err != nil {
		diags.AddError("failed to update zero_ops_agent_notification_subscription", err.Error())
		return
	}

	var newState ZeroOpsAgentNotificationSubscription

	diags.Append(converters.GoSdkToTfSdkStruct(ctx, response, &newState)...)

	if diags.HasError() {
		return
	}

	newState.SyncFieldsDuringCreateOrUpdate(ctx, plan)
	diags.Append(state.Set(ctx, newState)...)
}

func (r *ZeroOpsAgentNotificationSubscriptionResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	ctx = pluginfwcontext.SetUserAgentInResourceContext(ctx, resourceName)

	var plan ZeroOpsAgentNotificationSubscription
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

func (r *ZeroOpsAgentNotificationSubscriptionResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	resp.Diagnostics.AddWarning(
		autogen.GetDatabricksProductionName(resourceName)+" was not reset",
		"Removing this resource from Terraform does not reset or change its configuration in Databricks.",
	)
}

var _ resource.ResourceWithImportState = &ZeroOpsAgentNotificationSubscriptionResource{}

func (r *ZeroOpsAgentNotificationSubscriptionResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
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
