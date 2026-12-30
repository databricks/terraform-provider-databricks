// Code generated from OpenAPI specs by Databricks SDK Generator. DO NOT EDIT.

package workspace_setting_v2

import (
	"context"
	"fmt"
	"reflect"
	"strings"

	"github.com/databricks/databricks-sdk-go/apierr"
	"github.com/databricks/databricks-sdk-go/service/settingsv2"
	"github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/autogen"
	pluginfwcommon "github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/common"
	pluginfwcontext "github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/context"
	"github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/converters"
	"github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/tfschema"
	"github.com/databricks/terraform-provider-databricks/internal/service/settingsv2_tf"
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

const resourceName = "workspace_setting_v2"

var _ resource.ResourceWithConfigure = &SettingResource{}
var _ resource.ResourceWithModifyPlan = &SettingResource{}
var _ resource.ResourceWithIdentity = &SettingResource{}

func ResourceSetting() resource.Resource {
	return &SettingResource{}
}

type SettingResource struct {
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

// Setting extends the main model with additional fields.
type Setting struct {
	// Setting value for aibi_dashboard_embedding_access_policy setting. This is
	// the setting value set by consumers, check
	// effective_aibi_dashboard_embedding_access_policy for final setting value.
	AibiDashboardEmbeddingAccessPolicy types.Object `tfsdk:"aibi_dashboard_embedding_access_policy"`
	// Setting value for aibi_dashboard_embedding_approved_domains setting. This
	// is the setting value set by consumers, check
	// effective_aibi_dashboard_embedding_approved_domains for final setting
	// value.
	AibiDashboardEmbeddingApprovedDomains types.Object `tfsdk:"aibi_dashboard_embedding_approved_domains"`
	// Setting value for allowed_apps_user_api_scopes setting. This is the
	// setting value set by consumers, check
	// effective_allowed_apps_user_api_scopes for final setting value.
	AllowedAppsUserApiScopes types.Object `tfsdk:"allowed_apps_user_api_scopes"`
	// Setting value for automatic_cluster_update_workspace setting. This is the
	// setting value set by consumers, check
	// effective_automatic_cluster_update_workspace for final setting value.
	AutomaticClusterUpdateWorkspace types.Object `tfsdk:"automatic_cluster_update_workspace"`
	// Setting value for boolean type setting. This is the setting value set by
	// consumers, check effective_boolean_val for final setting value.
	BooleanVal types.Object `tfsdk:"boolean_val"`
	// Setting value for collaboration_platform_connectivity setting. This is
	// the setting value set by consumers, check
	// effective_collaboration_platform_connectivity for final setting value.
	CollaborationPlatformConnectivity types.Object `tfsdk:"collaboration_platform_connectivity"`
	// Effective setting value for aibi_dashboard_embedding_access_policy
	// setting. This is the final effective value of setting. To set a value use
	// aibi_dashboard_embedding_access_policy.
	EffectiveAibiDashboardEmbeddingAccessPolicy types.Object `tfsdk:"effective_aibi_dashboard_embedding_access_policy"`
	// Effective setting value for aibi_dashboard_embedding_approved_domains
	// setting. This is the final effective value of setting. To set a value use
	// aibi_dashboard_embedding_approved_domains.
	EffectiveAibiDashboardEmbeddingApprovedDomains types.Object `tfsdk:"effective_aibi_dashboard_embedding_approved_domains"`
	// Effective setting value for allowed_apps_user_api_scopes setting. This is
	// the final effective value of setting. To set a value use
	// allowed_apps_user_api_scopes.
	EffectiveAllowedAppsUserApiScopes types.Object `tfsdk:"effective_allowed_apps_user_api_scopes"`
	// Effective setting value for automatic_cluster_update_workspace setting.
	// This is the final effective value of setting. To set a value use
	// automatic_cluster_update_workspace.
	EffectiveAutomaticClusterUpdateWorkspace types.Object `tfsdk:"effective_automatic_cluster_update_workspace"`
	// Effective setting value for boolean type setting. This is the final
	// effective value of setting. To set a value use boolean_val.
	EffectiveBooleanVal types.Object `tfsdk:"effective_boolean_val"`
	// Effective setting value for collaboration_platform_connectivity setting.
	// This is the final effective value of setting. To set a value use
	// collaboration_platform_connectivity.
	EffectiveCollaborationPlatformConnectivity types.Object `tfsdk:"effective_collaboration_platform_connectivity"`
	// Effective setting value for integer type setting. This is the final
	// effective value of setting. To set a value use integer_val.
	EffectiveIntegerVal types.Object `tfsdk:"effective_integer_val"`
	// Effective setting value for operational_email_custom_recipient setting.
	// This is the final effective value of setting. To set a value use
	// operational_email_custom_recipient.
	EffectiveOperationalEmailCustomRecipient types.Object `tfsdk:"effective_operational_email_custom_recipient"`
	// Effective setting value for personal_compute setting. This is the final
	// effective value of setting. To set a value use personal_compute.
	EffectivePersonalCompute types.Object `tfsdk:"effective_personal_compute"`
	// Evaluated Git folder allowlist permission. To set a value, use
	// repo_allowlist_permission.
	EffectiveRepoAllowlistPermission types.Object `tfsdk:"effective_repo_allowlist_permission"`
	// Effective setting value for restrict_workspace_admins setting. This is
	// the final effective value of setting. To set a value use
	// restrict_workspace_admins.
	EffectiveRestrictWorkspaceAdmins types.Object `tfsdk:"effective_restrict_workspace_admins"`
	// Effective setting value for string type setting. This is the final
	// effective value of setting. To set a value use string_val.
	EffectiveStringVal types.Object `tfsdk:"effective_string_val"`
	// Effective setting value for the workspace_dashboard_theme setting. This
	// is the final effective value of the setting. To set a value, use
	// workspace_dashboard_theme.
	EffectiveWorkspaceDashboardTheme types.Object `tfsdk:"effective_workspace_dashboard_theme"`
	// Effective setting value for workspace_label setting. This is the final
	// effective value of setting. To set a value use workspace_label.
	EffectiveWorkspaceLabel types.Object `tfsdk:"effective_workspace_label"`
	// Setting value for integer type setting. This is the setting value set by
	// consumers, check effective_integer_val for final setting value.
	IntegerVal types.Object `tfsdk:"integer_val"`
	// Name of the setting. The settings metadata endpoint lists the names
	// available at each scope.
	Name types.String `tfsdk:"name"`
	// Setting value for operational_email_custom_recipient setting. This is the
	// setting value set by consumers, check
	// effective_operational_email_custom_recipient for final setting value.
	OperationalEmailCustomRecipient types.Object `tfsdk:"operational_email_custom_recipient"`
	// Setting value for personal_compute setting. This is the setting value set
	// by consumers, check effective_personal_compute for final setting value.
	PersonalCompute types.Object `tfsdk:"personal_compute"`
	// Saved Git folder allowlist permission. Check
	// effective_repo_allowlist_permission for the evaluated value.
	RepoAllowlistPermission types.Object `tfsdk:"repo_allowlist_permission"`
	// Setting value for restrict_workspace_admins setting. This is the setting
	// value set by consumers, check effective_restrict_workspace_admins for
	// final setting value.
	RestrictWorkspaceAdmins types.Object `tfsdk:"restrict_workspace_admins"`
	// Setting value for string type setting. This is the setting value set by
	// consumers, check effective_string_val for final setting value.
	StringVal types.Object `tfsdk:"string_val"`
	// Setting value for the workspace_dashboard_theme setting. This is the
	// setting value set by consumers. Check effective_workspace_dashboard_theme
	// for the final setting value.
	WorkspaceDashboardTheme types.Object `tfsdk:"workspace_dashboard_theme"`
	// Setting value for workspace_label setting. This is the setting value set
	// by consumers, check effective_workspace_label for final setting value.
	WorkspaceLabel types.Object `tfsdk:"workspace_label"`
	ProviderConfig types.Object `tfsdk:"provider_config"`
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in the extended
// Setting struct. Container types (types.Map, types.List, types.Set) and
// object types (types.Object) do not carry the type information of their elements in the Go
// type system. This function provides a way to retrieve the type information of the elements in
// complex fields at runtime. The values of the map are the reflected types of the contained elements.
// They must be either primitive values from the plugin framework type system
// (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF SDK values.
func (m Setting) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"aibi_dashboard_embedding_access_policy":              reflect.TypeFor[settingsv2_tf.AibiDashboardEmbeddingAccessPolicy](),
		"aibi_dashboard_embedding_approved_domains":           reflect.TypeFor[settingsv2_tf.AibiDashboardEmbeddingApprovedDomains](),
		"allowed_apps_user_api_scopes":                        reflect.TypeFor[settingsv2_tf.AllowedAppsUserApiScopesMessage](),
		"automatic_cluster_update_workspace":                  reflect.TypeFor[settingsv2_tf.ClusterAutoRestartMessage](),
		"boolean_val":                                         reflect.TypeFor[settingsv2_tf.BooleanMessage](),
		"collaboration_platform_connectivity":                 reflect.TypeFor[settingsv2_tf.CollaborationPlatformConnectivityMessage](),
		"effective_aibi_dashboard_embedding_access_policy":    reflect.TypeFor[settingsv2_tf.AibiDashboardEmbeddingAccessPolicy](),
		"effective_aibi_dashboard_embedding_approved_domains": reflect.TypeFor[settingsv2_tf.AibiDashboardEmbeddingApprovedDomains](),
		"effective_allowed_apps_user_api_scopes":              reflect.TypeFor[settingsv2_tf.AllowedAppsUserApiScopesMessage](),
		"effective_automatic_cluster_update_workspace":        reflect.TypeFor[settingsv2_tf.ClusterAutoRestartMessage](),
		"effective_boolean_val":                               reflect.TypeFor[settingsv2_tf.BooleanMessage](),
		"effective_collaboration_platform_connectivity":       reflect.TypeFor[settingsv2_tf.CollaborationPlatformConnectivityMessage](),
		"effective_integer_val":                               reflect.TypeFor[settingsv2_tf.IntegerMessage](),
		"effective_operational_email_custom_recipient":        reflect.TypeFor[settingsv2_tf.OperationalEmailCustomRecipientMessage](),
		"effective_personal_compute":                          reflect.TypeFor[settingsv2_tf.PersonalComputeMessage](),
		"effective_repo_allowlist_permission":                 reflect.TypeFor[settingsv2_tf.ReposAllowListPermissionMessage](),
		"effective_restrict_workspace_admins":                 reflect.TypeFor[settingsv2_tf.RestrictWorkspaceAdminsMessage](),
		"effective_string_val":                                reflect.TypeFor[settingsv2_tf.StringMessage](),
		"effective_workspace_dashboard_theme":                 reflect.TypeFor[settingsv2_tf.DashboardTheme](),
		"effective_workspace_label":                           reflect.TypeFor[settingsv2_tf.WorkspaceLabelMessage](),
		"integer_val":                                         reflect.TypeFor[settingsv2_tf.IntegerMessage](),
		"operational_email_custom_recipient":                  reflect.TypeFor[settingsv2_tf.OperationalEmailCustomRecipientMessage](),
		"personal_compute":                                    reflect.TypeFor[settingsv2_tf.PersonalComputeMessage](),
		"repo_allowlist_permission":                           reflect.TypeFor[settingsv2_tf.ReposAllowListPermissionMessage](),
		"restrict_workspace_admins":                           reflect.TypeFor[settingsv2_tf.RestrictWorkspaceAdminsMessage](),
		"string_val":                                          reflect.TypeFor[settingsv2_tf.StringMessage](),
		"workspace_dashboard_theme":                           reflect.TypeFor[settingsv2_tf.DashboardTheme](),
		"workspace_label":                                     reflect.TypeFor[settingsv2_tf.WorkspaceLabelMessage](),
		"provider_config":                                     reflect.TypeFor[ProviderConfig](),
	}
}

// ToObjectValue returns the object value for the resource, combining attributes from the
// embedded TFSDK model and contains additional fields.
//
// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, Setting
// only implements ToObjectValue() and Type().
func (m Setting) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{"aibi_dashboard_embedding_access_policy": m.AibiDashboardEmbeddingAccessPolicy,
			"aibi_dashboard_embedding_approved_domains":           m.AibiDashboardEmbeddingApprovedDomains,
			"allowed_apps_user_api_scopes":                        m.AllowedAppsUserApiScopes,
			"automatic_cluster_update_workspace":                  m.AutomaticClusterUpdateWorkspace,
			"boolean_val":                                         m.BooleanVal,
			"collaboration_platform_connectivity":                 m.CollaborationPlatformConnectivity,
			"effective_aibi_dashboard_embedding_access_policy":    m.EffectiveAibiDashboardEmbeddingAccessPolicy,
			"effective_aibi_dashboard_embedding_approved_domains": m.EffectiveAibiDashboardEmbeddingApprovedDomains,
			"effective_allowed_apps_user_api_scopes":              m.EffectiveAllowedAppsUserApiScopes,
			"effective_automatic_cluster_update_workspace":        m.EffectiveAutomaticClusterUpdateWorkspace,
			"effective_boolean_val":                               m.EffectiveBooleanVal,
			"effective_collaboration_platform_connectivity":       m.EffectiveCollaborationPlatformConnectivity,
			"effective_integer_val":                               m.EffectiveIntegerVal,
			"effective_operational_email_custom_recipient":        m.EffectiveOperationalEmailCustomRecipient,
			"effective_personal_compute":                          m.EffectivePersonalCompute,
			"effective_repo_allowlist_permission":                 m.EffectiveRepoAllowlistPermission,
			"effective_restrict_workspace_admins":                 m.EffectiveRestrictWorkspaceAdmins,
			"effective_string_val":                                m.EffectiveStringVal,
			"effective_workspace_dashboard_theme":                 m.EffectiveWorkspaceDashboardTheme,
			"effective_workspace_label":                           m.EffectiveWorkspaceLabel,
			"integer_val":                                         m.IntegerVal,
			"name":                                                m.Name,
			"operational_email_custom_recipient":                  m.OperationalEmailCustomRecipient,
			"personal_compute":                                    m.PersonalCompute,
			"repo_allowlist_permission":                           m.RepoAllowlistPermission,
			"restrict_workspace_admins":                           m.RestrictWorkspaceAdmins,
			"string_val":                                          m.StringVal,
			"workspace_dashboard_theme":                           m.WorkspaceDashboardTheme,
			"workspace_label":                                     m.WorkspaceLabel,

			"provider_config": m.ProviderConfig,
		},
	)
}

// Type returns the object type with attributes from both the embedded TFSDK model
// and contains additional fields.
func (m Setting) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{"aibi_dashboard_embedding_access_policy": settingsv2_tf.AibiDashboardEmbeddingAccessPolicy{}.Type(ctx),
			"aibi_dashboard_embedding_approved_domains":           settingsv2_tf.AibiDashboardEmbeddingApprovedDomains{}.Type(ctx),
			"allowed_apps_user_api_scopes":                        settingsv2_tf.AllowedAppsUserApiScopesMessage{}.Type(ctx),
			"automatic_cluster_update_workspace":                  settingsv2_tf.ClusterAutoRestartMessage{}.Type(ctx),
			"boolean_val":                                         settingsv2_tf.BooleanMessage{}.Type(ctx),
			"collaboration_platform_connectivity":                 settingsv2_tf.CollaborationPlatformConnectivityMessage{}.Type(ctx),
			"effective_aibi_dashboard_embedding_access_policy":    settingsv2_tf.AibiDashboardEmbeddingAccessPolicy{}.Type(ctx),
			"effective_aibi_dashboard_embedding_approved_domains": settingsv2_tf.AibiDashboardEmbeddingApprovedDomains{}.Type(ctx),
			"effective_allowed_apps_user_api_scopes":              settingsv2_tf.AllowedAppsUserApiScopesMessage{}.Type(ctx),
			"effective_automatic_cluster_update_workspace":        settingsv2_tf.ClusterAutoRestartMessage{}.Type(ctx),
			"effective_boolean_val":                               settingsv2_tf.BooleanMessage{}.Type(ctx),
			"effective_collaboration_platform_connectivity":       settingsv2_tf.CollaborationPlatformConnectivityMessage{}.Type(ctx),
			"effective_integer_val":                               settingsv2_tf.IntegerMessage{}.Type(ctx),
			"effective_operational_email_custom_recipient":        settingsv2_tf.OperationalEmailCustomRecipientMessage{}.Type(ctx),
			"effective_personal_compute":                          settingsv2_tf.PersonalComputeMessage{}.Type(ctx),
			"effective_repo_allowlist_permission":                 settingsv2_tf.ReposAllowListPermissionMessage{}.Type(ctx),
			"effective_restrict_workspace_admins":                 settingsv2_tf.RestrictWorkspaceAdminsMessage{}.Type(ctx),
			"effective_string_val":                                settingsv2_tf.StringMessage{}.Type(ctx),
			"effective_workspace_dashboard_theme":                 settingsv2_tf.DashboardTheme{}.Type(ctx),
			"effective_workspace_label":                           settingsv2_tf.WorkspaceLabelMessage{}.Type(ctx),
			"integer_val":                                         settingsv2_tf.IntegerMessage{}.Type(ctx),
			"name":                                                types.StringType,
			"operational_email_custom_recipient":                  settingsv2_tf.OperationalEmailCustomRecipientMessage{}.Type(ctx),
			"personal_compute":                                    settingsv2_tf.PersonalComputeMessage{}.Type(ctx),
			"repo_allowlist_permission":                           settingsv2_tf.ReposAllowListPermissionMessage{}.Type(ctx),
			"restrict_workspace_admins":                           settingsv2_tf.RestrictWorkspaceAdminsMessage{}.Type(ctx),
			"string_val":                                          settingsv2_tf.StringMessage{}.Type(ctx),
			"workspace_dashboard_theme":                           settingsv2_tf.DashboardTheme{}.Type(ctx),
			"workspace_label":                                     settingsv2_tf.WorkspaceLabelMessage{}.Type(ctx),

			"provider_config": ProviderConfig{}.Type(ctx),
		},
	}
}

// SyncFieldsDuringCreateOrUpdate copies values from the plan into the receiver,
// including both embedded model fields and additional fields. This method is called
// during create and update.
func (to *Setting) SyncFieldsDuringCreateOrUpdate(ctx context.Context, from Setting) {
	if !from.AibiDashboardEmbeddingAccessPolicy.IsNull() && !from.AibiDashboardEmbeddingAccessPolicy.IsUnknown() {
		if toAibiDashboardEmbeddingAccessPolicy, ok := to.GetAibiDashboardEmbeddingAccessPolicy(ctx); ok {
			if fromAibiDashboardEmbeddingAccessPolicy, ok := from.GetAibiDashboardEmbeddingAccessPolicy(ctx); ok {
				// Recursively sync the fields of AibiDashboardEmbeddingAccessPolicy
				toAibiDashboardEmbeddingAccessPolicy.SyncFieldsDuringCreateOrUpdate(ctx, fromAibiDashboardEmbeddingAccessPolicy)
				to.SetAibiDashboardEmbeddingAccessPolicy(ctx, toAibiDashboardEmbeddingAccessPolicy)
			}
		}
	}
	if !from.AibiDashboardEmbeddingApprovedDomains.IsNull() && !from.AibiDashboardEmbeddingApprovedDomains.IsUnknown() {
		if toAibiDashboardEmbeddingApprovedDomains, ok := to.GetAibiDashboardEmbeddingApprovedDomains(ctx); ok {
			if fromAibiDashboardEmbeddingApprovedDomains, ok := from.GetAibiDashboardEmbeddingApprovedDomains(ctx); ok {
				// Recursively sync the fields of AibiDashboardEmbeddingApprovedDomains
				toAibiDashboardEmbeddingApprovedDomains.SyncFieldsDuringCreateOrUpdate(ctx, fromAibiDashboardEmbeddingApprovedDomains)
				to.SetAibiDashboardEmbeddingApprovedDomains(ctx, toAibiDashboardEmbeddingApprovedDomains)
			}
		}
	}
	if !from.AllowedAppsUserApiScopes.IsNull() && !from.AllowedAppsUserApiScopes.IsUnknown() {
		if toAllowedAppsUserApiScopes, ok := to.GetAllowedAppsUserApiScopes(ctx); ok {
			if fromAllowedAppsUserApiScopes, ok := from.GetAllowedAppsUserApiScopes(ctx); ok {
				// Recursively sync the fields of AllowedAppsUserApiScopes
				toAllowedAppsUserApiScopes.SyncFieldsDuringCreateOrUpdate(ctx, fromAllowedAppsUserApiScopes)
				to.SetAllowedAppsUserApiScopes(ctx, toAllowedAppsUserApiScopes)
			}
		}
	}
	if !from.AutomaticClusterUpdateWorkspace.IsNull() && !from.AutomaticClusterUpdateWorkspace.IsUnknown() {
		if toAutomaticClusterUpdateWorkspace, ok := to.GetAutomaticClusterUpdateWorkspace(ctx); ok {
			if fromAutomaticClusterUpdateWorkspace, ok := from.GetAutomaticClusterUpdateWorkspace(ctx); ok {
				// Recursively sync the fields of AutomaticClusterUpdateWorkspace
				toAutomaticClusterUpdateWorkspace.SyncFieldsDuringCreateOrUpdate(ctx, fromAutomaticClusterUpdateWorkspace)
				to.SetAutomaticClusterUpdateWorkspace(ctx, toAutomaticClusterUpdateWorkspace)
			}
		}
	}
	if !from.BooleanVal.IsNull() && !from.BooleanVal.IsUnknown() {
		if toBooleanVal, ok := to.GetBooleanVal(ctx); ok {
			if fromBooleanVal, ok := from.GetBooleanVal(ctx); ok {
				// Recursively sync the fields of BooleanVal
				toBooleanVal.SyncFieldsDuringCreateOrUpdate(ctx, fromBooleanVal)
				to.SetBooleanVal(ctx, toBooleanVal)
			}
		}
	}
	if !from.CollaborationPlatformConnectivity.IsNull() && !from.CollaborationPlatformConnectivity.IsUnknown() {
		if toCollaborationPlatformConnectivity, ok := to.GetCollaborationPlatformConnectivity(ctx); ok {
			if fromCollaborationPlatformConnectivity, ok := from.GetCollaborationPlatformConnectivity(ctx); ok {
				// Recursively sync the fields of CollaborationPlatformConnectivity
				toCollaborationPlatformConnectivity.SyncFieldsDuringCreateOrUpdate(ctx, fromCollaborationPlatformConnectivity)
				to.SetCollaborationPlatformConnectivity(ctx, toCollaborationPlatformConnectivity)
			}
		}
	}
	if !from.EffectiveAibiDashboardEmbeddingAccessPolicy.IsNull() && !from.EffectiveAibiDashboardEmbeddingAccessPolicy.IsUnknown() {
		if toEffectiveAibiDashboardEmbeddingAccessPolicy, ok := to.GetEffectiveAibiDashboardEmbeddingAccessPolicy(ctx); ok {
			if fromEffectiveAibiDashboardEmbeddingAccessPolicy, ok := from.GetEffectiveAibiDashboardEmbeddingAccessPolicy(ctx); ok {
				// Recursively sync the fields of EffectiveAibiDashboardEmbeddingAccessPolicy
				toEffectiveAibiDashboardEmbeddingAccessPolicy.SyncFieldsDuringCreateOrUpdate(ctx, fromEffectiveAibiDashboardEmbeddingAccessPolicy)
				to.SetEffectiveAibiDashboardEmbeddingAccessPolicy(ctx, toEffectiveAibiDashboardEmbeddingAccessPolicy)
			}
		}
	}
	if !from.EffectiveAibiDashboardEmbeddingApprovedDomains.IsNull() && !from.EffectiveAibiDashboardEmbeddingApprovedDomains.IsUnknown() {
		if toEffectiveAibiDashboardEmbeddingApprovedDomains, ok := to.GetEffectiveAibiDashboardEmbeddingApprovedDomains(ctx); ok {
			if fromEffectiveAibiDashboardEmbeddingApprovedDomains, ok := from.GetEffectiveAibiDashboardEmbeddingApprovedDomains(ctx); ok {
				// Recursively sync the fields of EffectiveAibiDashboardEmbeddingApprovedDomains
				toEffectiveAibiDashboardEmbeddingApprovedDomains.SyncFieldsDuringCreateOrUpdate(ctx, fromEffectiveAibiDashboardEmbeddingApprovedDomains)
				to.SetEffectiveAibiDashboardEmbeddingApprovedDomains(ctx, toEffectiveAibiDashboardEmbeddingApprovedDomains)
			}
		}
	}
	if !from.EffectiveAllowedAppsUserApiScopes.IsNull() && !from.EffectiveAllowedAppsUserApiScopes.IsUnknown() {
		if toEffectiveAllowedAppsUserApiScopes, ok := to.GetEffectiveAllowedAppsUserApiScopes(ctx); ok {
			if fromEffectiveAllowedAppsUserApiScopes, ok := from.GetEffectiveAllowedAppsUserApiScopes(ctx); ok {
				// Recursively sync the fields of EffectiveAllowedAppsUserApiScopes
				toEffectiveAllowedAppsUserApiScopes.SyncFieldsDuringCreateOrUpdate(ctx, fromEffectiveAllowedAppsUserApiScopes)
				to.SetEffectiveAllowedAppsUserApiScopes(ctx, toEffectiveAllowedAppsUserApiScopes)
			}
		}
	}
	if !from.EffectiveAutomaticClusterUpdateWorkspace.IsNull() && !from.EffectiveAutomaticClusterUpdateWorkspace.IsUnknown() {
		if toEffectiveAutomaticClusterUpdateWorkspace, ok := to.GetEffectiveAutomaticClusterUpdateWorkspace(ctx); ok {
			if fromEffectiveAutomaticClusterUpdateWorkspace, ok := from.GetEffectiveAutomaticClusterUpdateWorkspace(ctx); ok {
				// Recursively sync the fields of EffectiveAutomaticClusterUpdateWorkspace
				toEffectiveAutomaticClusterUpdateWorkspace.SyncFieldsDuringCreateOrUpdate(ctx, fromEffectiveAutomaticClusterUpdateWorkspace)
				to.SetEffectiveAutomaticClusterUpdateWorkspace(ctx, toEffectiveAutomaticClusterUpdateWorkspace)
			}
		}
	}
	if !from.EffectiveBooleanVal.IsNull() && !from.EffectiveBooleanVal.IsUnknown() {
		if toEffectiveBooleanVal, ok := to.GetEffectiveBooleanVal(ctx); ok {
			if fromEffectiveBooleanVal, ok := from.GetEffectiveBooleanVal(ctx); ok {
				// Recursively sync the fields of EffectiveBooleanVal
				toEffectiveBooleanVal.SyncFieldsDuringCreateOrUpdate(ctx, fromEffectiveBooleanVal)
				to.SetEffectiveBooleanVal(ctx, toEffectiveBooleanVal)
			}
		}
	}
	if !from.EffectiveCollaborationPlatformConnectivity.IsNull() && !from.EffectiveCollaborationPlatformConnectivity.IsUnknown() {
		if toEffectiveCollaborationPlatformConnectivity, ok := to.GetEffectiveCollaborationPlatformConnectivity(ctx); ok {
			if fromEffectiveCollaborationPlatformConnectivity, ok := from.GetEffectiveCollaborationPlatformConnectivity(ctx); ok {
				// Recursively sync the fields of EffectiveCollaborationPlatformConnectivity
				toEffectiveCollaborationPlatformConnectivity.SyncFieldsDuringCreateOrUpdate(ctx, fromEffectiveCollaborationPlatformConnectivity)
				to.SetEffectiveCollaborationPlatformConnectivity(ctx, toEffectiveCollaborationPlatformConnectivity)
			}
		}
	}
	if !from.EffectiveIntegerVal.IsNull() && !from.EffectiveIntegerVal.IsUnknown() {
		if toEffectiveIntegerVal, ok := to.GetEffectiveIntegerVal(ctx); ok {
			if fromEffectiveIntegerVal, ok := from.GetEffectiveIntegerVal(ctx); ok {
				// Recursively sync the fields of EffectiveIntegerVal
				toEffectiveIntegerVal.SyncFieldsDuringCreateOrUpdate(ctx, fromEffectiveIntegerVal)
				to.SetEffectiveIntegerVal(ctx, toEffectiveIntegerVal)
			}
		}
	}
	if !from.EffectiveOperationalEmailCustomRecipient.IsNull() && !from.EffectiveOperationalEmailCustomRecipient.IsUnknown() {
		if toEffectiveOperationalEmailCustomRecipient, ok := to.GetEffectiveOperationalEmailCustomRecipient(ctx); ok {
			if fromEffectiveOperationalEmailCustomRecipient, ok := from.GetEffectiveOperationalEmailCustomRecipient(ctx); ok {
				// Recursively sync the fields of EffectiveOperationalEmailCustomRecipient
				toEffectiveOperationalEmailCustomRecipient.SyncFieldsDuringCreateOrUpdate(ctx, fromEffectiveOperationalEmailCustomRecipient)
				to.SetEffectiveOperationalEmailCustomRecipient(ctx, toEffectiveOperationalEmailCustomRecipient)
			}
		}
	}
	if !from.EffectivePersonalCompute.IsNull() && !from.EffectivePersonalCompute.IsUnknown() {
		if toEffectivePersonalCompute, ok := to.GetEffectivePersonalCompute(ctx); ok {
			if fromEffectivePersonalCompute, ok := from.GetEffectivePersonalCompute(ctx); ok {
				// Recursively sync the fields of EffectivePersonalCompute
				toEffectivePersonalCompute.SyncFieldsDuringCreateOrUpdate(ctx, fromEffectivePersonalCompute)
				to.SetEffectivePersonalCompute(ctx, toEffectivePersonalCompute)
			}
		}
	}
	if !from.EffectiveRepoAllowlistPermission.IsNull() && !from.EffectiveRepoAllowlistPermission.IsUnknown() {
		if toEffectiveRepoAllowlistPermission, ok := to.GetEffectiveRepoAllowlistPermission(ctx); ok {
			if fromEffectiveRepoAllowlistPermission, ok := from.GetEffectiveRepoAllowlistPermission(ctx); ok {
				// Recursively sync the fields of EffectiveRepoAllowlistPermission
				toEffectiveRepoAllowlistPermission.SyncFieldsDuringCreateOrUpdate(ctx, fromEffectiveRepoAllowlistPermission)
				to.SetEffectiveRepoAllowlistPermission(ctx, toEffectiveRepoAllowlistPermission)
			}
		}
	}
	if !from.EffectiveRestrictWorkspaceAdmins.IsNull() && !from.EffectiveRestrictWorkspaceAdmins.IsUnknown() {
		if toEffectiveRestrictWorkspaceAdmins, ok := to.GetEffectiveRestrictWorkspaceAdmins(ctx); ok {
			if fromEffectiveRestrictWorkspaceAdmins, ok := from.GetEffectiveRestrictWorkspaceAdmins(ctx); ok {
				// Recursively sync the fields of EffectiveRestrictWorkspaceAdmins
				toEffectiveRestrictWorkspaceAdmins.SyncFieldsDuringCreateOrUpdate(ctx, fromEffectiveRestrictWorkspaceAdmins)
				to.SetEffectiveRestrictWorkspaceAdmins(ctx, toEffectiveRestrictWorkspaceAdmins)
			}
		}
	}
	if !from.EffectiveStringVal.IsNull() && !from.EffectiveStringVal.IsUnknown() {
		if toEffectiveStringVal, ok := to.GetEffectiveStringVal(ctx); ok {
			if fromEffectiveStringVal, ok := from.GetEffectiveStringVal(ctx); ok {
				// Recursively sync the fields of EffectiveStringVal
				toEffectiveStringVal.SyncFieldsDuringCreateOrUpdate(ctx, fromEffectiveStringVal)
				to.SetEffectiveStringVal(ctx, toEffectiveStringVal)
			}
		}
	}
	if !from.EffectiveWorkspaceDashboardTheme.IsNull() && !from.EffectiveWorkspaceDashboardTheme.IsUnknown() {
		if toEffectiveWorkspaceDashboardTheme, ok := to.GetEffectiveWorkspaceDashboardTheme(ctx); ok {
			if fromEffectiveWorkspaceDashboardTheme, ok := from.GetEffectiveWorkspaceDashboardTheme(ctx); ok {
				// Recursively sync the fields of EffectiveWorkspaceDashboardTheme
				toEffectiveWorkspaceDashboardTheme.SyncFieldsDuringCreateOrUpdate(ctx, fromEffectiveWorkspaceDashboardTheme)
				to.SetEffectiveWorkspaceDashboardTheme(ctx, toEffectiveWorkspaceDashboardTheme)
			}
		}
	}
	if !from.EffectiveWorkspaceLabel.IsNull() && !from.EffectiveWorkspaceLabel.IsUnknown() {
		if toEffectiveWorkspaceLabel, ok := to.GetEffectiveWorkspaceLabel(ctx); ok {
			if fromEffectiveWorkspaceLabel, ok := from.GetEffectiveWorkspaceLabel(ctx); ok {
				// Recursively sync the fields of EffectiveWorkspaceLabel
				toEffectiveWorkspaceLabel.SyncFieldsDuringCreateOrUpdate(ctx, fromEffectiveWorkspaceLabel)
				to.SetEffectiveWorkspaceLabel(ctx, toEffectiveWorkspaceLabel)
			}
		}
	}
	if !from.IntegerVal.IsNull() && !from.IntegerVal.IsUnknown() {
		if toIntegerVal, ok := to.GetIntegerVal(ctx); ok {
			if fromIntegerVal, ok := from.GetIntegerVal(ctx); ok {
				// Recursively sync the fields of IntegerVal
				toIntegerVal.SyncFieldsDuringCreateOrUpdate(ctx, fromIntegerVal)
				to.SetIntegerVal(ctx, toIntegerVal)
			}
		}
	}
	if !from.OperationalEmailCustomRecipient.IsNull() && !from.OperationalEmailCustomRecipient.IsUnknown() {
		if toOperationalEmailCustomRecipient, ok := to.GetOperationalEmailCustomRecipient(ctx); ok {
			if fromOperationalEmailCustomRecipient, ok := from.GetOperationalEmailCustomRecipient(ctx); ok {
				// Recursively sync the fields of OperationalEmailCustomRecipient
				toOperationalEmailCustomRecipient.SyncFieldsDuringCreateOrUpdate(ctx, fromOperationalEmailCustomRecipient)
				to.SetOperationalEmailCustomRecipient(ctx, toOperationalEmailCustomRecipient)
			}
		}
	}
	if !from.PersonalCompute.IsNull() && !from.PersonalCompute.IsUnknown() {
		if toPersonalCompute, ok := to.GetPersonalCompute(ctx); ok {
			if fromPersonalCompute, ok := from.GetPersonalCompute(ctx); ok {
				// Recursively sync the fields of PersonalCompute
				toPersonalCompute.SyncFieldsDuringCreateOrUpdate(ctx, fromPersonalCompute)
				to.SetPersonalCompute(ctx, toPersonalCompute)
			}
		}
	}
	if !from.RepoAllowlistPermission.IsNull() && !from.RepoAllowlistPermission.IsUnknown() {
		if toRepoAllowlistPermission, ok := to.GetRepoAllowlistPermission(ctx); ok {
			if fromRepoAllowlistPermission, ok := from.GetRepoAllowlistPermission(ctx); ok {
				// Recursively sync the fields of RepoAllowlistPermission
				toRepoAllowlistPermission.SyncFieldsDuringCreateOrUpdate(ctx, fromRepoAllowlistPermission)
				to.SetRepoAllowlistPermission(ctx, toRepoAllowlistPermission)
			}
		}
	}
	if !from.RestrictWorkspaceAdmins.IsNull() && !from.RestrictWorkspaceAdmins.IsUnknown() {
		if toRestrictWorkspaceAdmins, ok := to.GetRestrictWorkspaceAdmins(ctx); ok {
			if fromRestrictWorkspaceAdmins, ok := from.GetRestrictWorkspaceAdmins(ctx); ok {
				// Recursively sync the fields of RestrictWorkspaceAdmins
				toRestrictWorkspaceAdmins.SyncFieldsDuringCreateOrUpdate(ctx, fromRestrictWorkspaceAdmins)
				to.SetRestrictWorkspaceAdmins(ctx, toRestrictWorkspaceAdmins)
			}
		}
	}
	if !from.StringVal.IsNull() && !from.StringVal.IsUnknown() {
		if toStringVal, ok := to.GetStringVal(ctx); ok {
			if fromStringVal, ok := from.GetStringVal(ctx); ok {
				// Recursively sync the fields of StringVal
				toStringVal.SyncFieldsDuringCreateOrUpdate(ctx, fromStringVal)
				to.SetStringVal(ctx, toStringVal)
			}
		}
	}
	if !from.WorkspaceDashboardTheme.IsNull() && !from.WorkspaceDashboardTheme.IsUnknown() {
		if toWorkspaceDashboardTheme, ok := to.GetWorkspaceDashboardTheme(ctx); ok {
			if fromWorkspaceDashboardTheme, ok := from.GetWorkspaceDashboardTheme(ctx); ok {
				// Recursively sync the fields of WorkspaceDashboardTheme
				toWorkspaceDashboardTheme.SyncFieldsDuringCreateOrUpdate(ctx, fromWorkspaceDashboardTheme)
				to.SetWorkspaceDashboardTheme(ctx, toWorkspaceDashboardTheme)
			}
		}
	}
	if !from.WorkspaceLabel.IsNull() && !from.WorkspaceLabel.IsUnknown() {
		if toWorkspaceLabel, ok := to.GetWorkspaceLabel(ctx); ok {
			if fromWorkspaceLabel, ok := from.GetWorkspaceLabel(ctx); ok {
				// Recursively sync the fields of WorkspaceLabel
				toWorkspaceLabel.SyncFieldsDuringCreateOrUpdate(ctx, fromWorkspaceLabel)
				to.SetWorkspaceLabel(ctx, toWorkspaceLabel)
			}
		}
	}
	to.ProviderConfig = from.ProviderConfig

}

// SyncFieldsDuringRead copies values from the existing state into the receiver,
// including both embedded model fields and additional fields. This method is called
// during read.
func (to *Setting) SyncFieldsDuringRead(ctx context.Context, from Setting) {
	if !from.AibiDashboardEmbeddingAccessPolicy.IsNull() && !from.AibiDashboardEmbeddingAccessPolicy.IsUnknown() {
		if toAibiDashboardEmbeddingAccessPolicy, ok := to.GetAibiDashboardEmbeddingAccessPolicy(ctx); ok {
			if fromAibiDashboardEmbeddingAccessPolicy, ok := from.GetAibiDashboardEmbeddingAccessPolicy(ctx); ok {
				toAibiDashboardEmbeddingAccessPolicy.SyncFieldsDuringRead(ctx, fromAibiDashboardEmbeddingAccessPolicy)
				to.SetAibiDashboardEmbeddingAccessPolicy(ctx, toAibiDashboardEmbeddingAccessPolicy)
			}
		}
	}
	if !from.AibiDashboardEmbeddingApprovedDomains.IsNull() && !from.AibiDashboardEmbeddingApprovedDomains.IsUnknown() {
		if toAibiDashboardEmbeddingApprovedDomains, ok := to.GetAibiDashboardEmbeddingApprovedDomains(ctx); ok {
			if fromAibiDashboardEmbeddingApprovedDomains, ok := from.GetAibiDashboardEmbeddingApprovedDomains(ctx); ok {
				toAibiDashboardEmbeddingApprovedDomains.SyncFieldsDuringRead(ctx, fromAibiDashboardEmbeddingApprovedDomains)
				to.SetAibiDashboardEmbeddingApprovedDomains(ctx, toAibiDashboardEmbeddingApprovedDomains)
			}
		}
	}
	if !from.AllowedAppsUserApiScopes.IsNull() && !from.AllowedAppsUserApiScopes.IsUnknown() {
		if toAllowedAppsUserApiScopes, ok := to.GetAllowedAppsUserApiScopes(ctx); ok {
			if fromAllowedAppsUserApiScopes, ok := from.GetAllowedAppsUserApiScopes(ctx); ok {
				toAllowedAppsUserApiScopes.SyncFieldsDuringRead(ctx, fromAllowedAppsUserApiScopes)
				to.SetAllowedAppsUserApiScopes(ctx, toAllowedAppsUserApiScopes)
			}
		}
	}
	if !from.AutomaticClusterUpdateWorkspace.IsNull() && !from.AutomaticClusterUpdateWorkspace.IsUnknown() {
		if toAutomaticClusterUpdateWorkspace, ok := to.GetAutomaticClusterUpdateWorkspace(ctx); ok {
			if fromAutomaticClusterUpdateWorkspace, ok := from.GetAutomaticClusterUpdateWorkspace(ctx); ok {
				toAutomaticClusterUpdateWorkspace.SyncFieldsDuringRead(ctx, fromAutomaticClusterUpdateWorkspace)
				to.SetAutomaticClusterUpdateWorkspace(ctx, toAutomaticClusterUpdateWorkspace)
			}
		}
	}
	if !from.BooleanVal.IsNull() && !from.BooleanVal.IsUnknown() {
		if toBooleanVal, ok := to.GetBooleanVal(ctx); ok {
			if fromBooleanVal, ok := from.GetBooleanVal(ctx); ok {
				toBooleanVal.SyncFieldsDuringRead(ctx, fromBooleanVal)
				to.SetBooleanVal(ctx, toBooleanVal)
			}
		}
	}
	if !from.CollaborationPlatformConnectivity.IsNull() && !from.CollaborationPlatformConnectivity.IsUnknown() {
		if toCollaborationPlatformConnectivity, ok := to.GetCollaborationPlatformConnectivity(ctx); ok {
			if fromCollaborationPlatformConnectivity, ok := from.GetCollaborationPlatformConnectivity(ctx); ok {
				toCollaborationPlatformConnectivity.SyncFieldsDuringRead(ctx, fromCollaborationPlatformConnectivity)
				to.SetCollaborationPlatformConnectivity(ctx, toCollaborationPlatformConnectivity)
			}
		}
	}
	if !from.EffectiveAibiDashboardEmbeddingAccessPolicy.IsNull() && !from.EffectiveAibiDashboardEmbeddingAccessPolicy.IsUnknown() {
		if toEffectiveAibiDashboardEmbeddingAccessPolicy, ok := to.GetEffectiveAibiDashboardEmbeddingAccessPolicy(ctx); ok {
			if fromEffectiveAibiDashboardEmbeddingAccessPolicy, ok := from.GetEffectiveAibiDashboardEmbeddingAccessPolicy(ctx); ok {
				toEffectiveAibiDashboardEmbeddingAccessPolicy.SyncFieldsDuringRead(ctx, fromEffectiveAibiDashboardEmbeddingAccessPolicy)
				to.SetEffectiveAibiDashboardEmbeddingAccessPolicy(ctx, toEffectiveAibiDashboardEmbeddingAccessPolicy)
			}
		}
	}
	if !from.EffectiveAibiDashboardEmbeddingApprovedDomains.IsNull() && !from.EffectiveAibiDashboardEmbeddingApprovedDomains.IsUnknown() {
		if toEffectiveAibiDashboardEmbeddingApprovedDomains, ok := to.GetEffectiveAibiDashboardEmbeddingApprovedDomains(ctx); ok {
			if fromEffectiveAibiDashboardEmbeddingApprovedDomains, ok := from.GetEffectiveAibiDashboardEmbeddingApprovedDomains(ctx); ok {
				toEffectiveAibiDashboardEmbeddingApprovedDomains.SyncFieldsDuringRead(ctx, fromEffectiveAibiDashboardEmbeddingApprovedDomains)
				to.SetEffectiveAibiDashboardEmbeddingApprovedDomains(ctx, toEffectiveAibiDashboardEmbeddingApprovedDomains)
			}
		}
	}
	if !from.EffectiveAllowedAppsUserApiScopes.IsNull() && !from.EffectiveAllowedAppsUserApiScopes.IsUnknown() {
		if toEffectiveAllowedAppsUserApiScopes, ok := to.GetEffectiveAllowedAppsUserApiScopes(ctx); ok {
			if fromEffectiveAllowedAppsUserApiScopes, ok := from.GetEffectiveAllowedAppsUserApiScopes(ctx); ok {
				toEffectiveAllowedAppsUserApiScopes.SyncFieldsDuringRead(ctx, fromEffectiveAllowedAppsUserApiScopes)
				to.SetEffectiveAllowedAppsUserApiScopes(ctx, toEffectiveAllowedAppsUserApiScopes)
			}
		}
	}
	if !from.EffectiveAutomaticClusterUpdateWorkspace.IsNull() && !from.EffectiveAutomaticClusterUpdateWorkspace.IsUnknown() {
		if toEffectiveAutomaticClusterUpdateWorkspace, ok := to.GetEffectiveAutomaticClusterUpdateWorkspace(ctx); ok {
			if fromEffectiveAutomaticClusterUpdateWorkspace, ok := from.GetEffectiveAutomaticClusterUpdateWorkspace(ctx); ok {
				toEffectiveAutomaticClusterUpdateWorkspace.SyncFieldsDuringRead(ctx, fromEffectiveAutomaticClusterUpdateWorkspace)
				to.SetEffectiveAutomaticClusterUpdateWorkspace(ctx, toEffectiveAutomaticClusterUpdateWorkspace)
			}
		}
	}
	if !from.EffectiveBooleanVal.IsNull() && !from.EffectiveBooleanVal.IsUnknown() {
		if toEffectiveBooleanVal, ok := to.GetEffectiveBooleanVal(ctx); ok {
			if fromEffectiveBooleanVal, ok := from.GetEffectiveBooleanVal(ctx); ok {
				toEffectiveBooleanVal.SyncFieldsDuringRead(ctx, fromEffectiveBooleanVal)
				to.SetEffectiveBooleanVal(ctx, toEffectiveBooleanVal)
			}
		}
	}
	if !from.EffectiveCollaborationPlatformConnectivity.IsNull() && !from.EffectiveCollaborationPlatformConnectivity.IsUnknown() {
		if toEffectiveCollaborationPlatformConnectivity, ok := to.GetEffectiveCollaborationPlatformConnectivity(ctx); ok {
			if fromEffectiveCollaborationPlatformConnectivity, ok := from.GetEffectiveCollaborationPlatformConnectivity(ctx); ok {
				toEffectiveCollaborationPlatformConnectivity.SyncFieldsDuringRead(ctx, fromEffectiveCollaborationPlatformConnectivity)
				to.SetEffectiveCollaborationPlatformConnectivity(ctx, toEffectiveCollaborationPlatformConnectivity)
			}
		}
	}
	if !from.EffectiveIntegerVal.IsNull() && !from.EffectiveIntegerVal.IsUnknown() {
		if toEffectiveIntegerVal, ok := to.GetEffectiveIntegerVal(ctx); ok {
			if fromEffectiveIntegerVal, ok := from.GetEffectiveIntegerVal(ctx); ok {
				toEffectiveIntegerVal.SyncFieldsDuringRead(ctx, fromEffectiveIntegerVal)
				to.SetEffectiveIntegerVal(ctx, toEffectiveIntegerVal)
			}
		}
	}
	if !from.EffectiveOperationalEmailCustomRecipient.IsNull() && !from.EffectiveOperationalEmailCustomRecipient.IsUnknown() {
		if toEffectiveOperationalEmailCustomRecipient, ok := to.GetEffectiveOperationalEmailCustomRecipient(ctx); ok {
			if fromEffectiveOperationalEmailCustomRecipient, ok := from.GetEffectiveOperationalEmailCustomRecipient(ctx); ok {
				toEffectiveOperationalEmailCustomRecipient.SyncFieldsDuringRead(ctx, fromEffectiveOperationalEmailCustomRecipient)
				to.SetEffectiveOperationalEmailCustomRecipient(ctx, toEffectiveOperationalEmailCustomRecipient)
			}
		}
	}
	if !from.EffectivePersonalCompute.IsNull() && !from.EffectivePersonalCompute.IsUnknown() {
		if toEffectivePersonalCompute, ok := to.GetEffectivePersonalCompute(ctx); ok {
			if fromEffectivePersonalCompute, ok := from.GetEffectivePersonalCompute(ctx); ok {
				toEffectivePersonalCompute.SyncFieldsDuringRead(ctx, fromEffectivePersonalCompute)
				to.SetEffectivePersonalCompute(ctx, toEffectivePersonalCompute)
			}
		}
	}
	if !from.EffectiveRepoAllowlistPermission.IsNull() && !from.EffectiveRepoAllowlistPermission.IsUnknown() {
		if toEffectiveRepoAllowlistPermission, ok := to.GetEffectiveRepoAllowlistPermission(ctx); ok {
			if fromEffectiveRepoAllowlistPermission, ok := from.GetEffectiveRepoAllowlistPermission(ctx); ok {
				toEffectiveRepoAllowlistPermission.SyncFieldsDuringRead(ctx, fromEffectiveRepoAllowlistPermission)
				to.SetEffectiveRepoAllowlistPermission(ctx, toEffectiveRepoAllowlistPermission)
			}
		}
	}
	if !from.EffectiveRestrictWorkspaceAdmins.IsNull() && !from.EffectiveRestrictWorkspaceAdmins.IsUnknown() {
		if toEffectiveRestrictWorkspaceAdmins, ok := to.GetEffectiveRestrictWorkspaceAdmins(ctx); ok {
			if fromEffectiveRestrictWorkspaceAdmins, ok := from.GetEffectiveRestrictWorkspaceAdmins(ctx); ok {
				toEffectiveRestrictWorkspaceAdmins.SyncFieldsDuringRead(ctx, fromEffectiveRestrictWorkspaceAdmins)
				to.SetEffectiveRestrictWorkspaceAdmins(ctx, toEffectiveRestrictWorkspaceAdmins)
			}
		}
	}
	if !from.EffectiveStringVal.IsNull() && !from.EffectiveStringVal.IsUnknown() {
		if toEffectiveStringVal, ok := to.GetEffectiveStringVal(ctx); ok {
			if fromEffectiveStringVal, ok := from.GetEffectiveStringVal(ctx); ok {
				toEffectiveStringVal.SyncFieldsDuringRead(ctx, fromEffectiveStringVal)
				to.SetEffectiveStringVal(ctx, toEffectiveStringVal)
			}
		}
	}
	if !from.EffectiveWorkspaceDashboardTheme.IsNull() && !from.EffectiveWorkspaceDashboardTheme.IsUnknown() {
		if toEffectiveWorkspaceDashboardTheme, ok := to.GetEffectiveWorkspaceDashboardTheme(ctx); ok {
			if fromEffectiveWorkspaceDashboardTheme, ok := from.GetEffectiveWorkspaceDashboardTheme(ctx); ok {
				toEffectiveWorkspaceDashboardTheme.SyncFieldsDuringRead(ctx, fromEffectiveWorkspaceDashboardTheme)
				to.SetEffectiveWorkspaceDashboardTheme(ctx, toEffectiveWorkspaceDashboardTheme)
			}
		}
	}
	if !from.EffectiveWorkspaceLabel.IsNull() && !from.EffectiveWorkspaceLabel.IsUnknown() {
		if toEffectiveWorkspaceLabel, ok := to.GetEffectiveWorkspaceLabel(ctx); ok {
			if fromEffectiveWorkspaceLabel, ok := from.GetEffectiveWorkspaceLabel(ctx); ok {
				toEffectiveWorkspaceLabel.SyncFieldsDuringRead(ctx, fromEffectiveWorkspaceLabel)
				to.SetEffectiveWorkspaceLabel(ctx, toEffectiveWorkspaceLabel)
			}
		}
	}
	if !from.IntegerVal.IsNull() && !from.IntegerVal.IsUnknown() {
		if toIntegerVal, ok := to.GetIntegerVal(ctx); ok {
			if fromIntegerVal, ok := from.GetIntegerVal(ctx); ok {
				toIntegerVal.SyncFieldsDuringRead(ctx, fromIntegerVal)
				to.SetIntegerVal(ctx, toIntegerVal)
			}
		}
	}
	if !from.OperationalEmailCustomRecipient.IsNull() && !from.OperationalEmailCustomRecipient.IsUnknown() {
		if toOperationalEmailCustomRecipient, ok := to.GetOperationalEmailCustomRecipient(ctx); ok {
			if fromOperationalEmailCustomRecipient, ok := from.GetOperationalEmailCustomRecipient(ctx); ok {
				toOperationalEmailCustomRecipient.SyncFieldsDuringRead(ctx, fromOperationalEmailCustomRecipient)
				to.SetOperationalEmailCustomRecipient(ctx, toOperationalEmailCustomRecipient)
			}
		}
	}
	if !from.PersonalCompute.IsNull() && !from.PersonalCompute.IsUnknown() {
		if toPersonalCompute, ok := to.GetPersonalCompute(ctx); ok {
			if fromPersonalCompute, ok := from.GetPersonalCompute(ctx); ok {
				toPersonalCompute.SyncFieldsDuringRead(ctx, fromPersonalCompute)
				to.SetPersonalCompute(ctx, toPersonalCompute)
			}
		}
	}
	if !from.RepoAllowlistPermission.IsNull() && !from.RepoAllowlistPermission.IsUnknown() {
		if toRepoAllowlistPermission, ok := to.GetRepoAllowlistPermission(ctx); ok {
			if fromRepoAllowlistPermission, ok := from.GetRepoAllowlistPermission(ctx); ok {
				toRepoAllowlistPermission.SyncFieldsDuringRead(ctx, fromRepoAllowlistPermission)
				to.SetRepoAllowlistPermission(ctx, toRepoAllowlistPermission)
			}
		}
	}
	if !from.RestrictWorkspaceAdmins.IsNull() && !from.RestrictWorkspaceAdmins.IsUnknown() {
		if toRestrictWorkspaceAdmins, ok := to.GetRestrictWorkspaceAdmins(ctx); ok {
			if fromRestrictWorkspaceAdmins, ok := from.GetRestrictWorkspaceAdmins(ctx); ok {
				toRestrictWorkspaceAdmins.SyncFieldsDuringRead(ctx, fromRestrictWorkspaceAdmins)
				to.SetRestrictWorkspaceAdmins(ctx, toRestrictWorkspaceAdmins)
			}
		}
	}
	if !from.StringVal.IsNull() && !from.StringVal.IsUnknown() {
		if toStringVal, ok := to.GetStringVal(ctx); ok {
			if fromStringVal, ok := from.GetStringVal(ctx); ok {
				toStringVal.SyncFieldsDuringRead(ctx, fromStringVal)
				to.SetStringVal(ctx, toStringVal)
			}
		}
	}
	if !from.WorkspaceDashboardTheme.IsNull() && !from.WorkspaceDashboardTheme.IsUnknown() {
		if toWorkspaceDashboardTheme, ok := to.GetWorkspaceDashboardTheme(ctx); ok {
			if fromWorkspaceDashboardTheme, ok := from.GetWorkspaceDashboardTheme(ctx); ok {
				toWorkspaceDashboardTheme.SyncFieldsDuringRead(ctx, fromWorkspaceDashboardTheme)
				to.SetWorkspaceDashboardTheme(ctx, toWorkspaceDashboardTheme)
			}
		}
	}
	if !from.WorkspaceLabel.IsNull() && !from.WorkspaceLabel.IsUnknown() {
		if toWorkspaceLabel, ok := to.GetWorkspaceLabel(ctx); ok {
			if fromWorkspaceLabel, ok := from.GetWorkspaceLabel(ctx); ok {
				toWorkspaceLabel.SyncFieldsDuringRead(ctx, fromWorkspaceLabel)
				to.SetWorkspaceLabel(ctx, toWorkspaceLabel)
			}
		}
	}
	to.ProviderConfig = from.ProviderConfig

}

func (m Setting) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["aibi_dashboard_embedding_access_policy"] = attrs["aibi_dashboard_embedding_access_policy"].SetOptional()
	attrs["aibi_dashboard_embedding_approved_domains"] = attrs["aibi_dashboard_embedding_approved_domains"].SetOptional()
	attrs["allowed_apps_user_api_scopes"] = attrs["allowed_apps_user_api_scopes"].SetOptional()
	attrs["automatic_cluster_update_workspace"] = attrs["automatic_cluster_update_workspace"].SetOptional()
	attrs["boolean_val"] = attrs["boolean_val"].SetOptional()
	attrs["collaboration_platform_connectivity"] = attrs["collaboration_platform_connectivity"].SetOptional()
	attrs["effective_aibi_dashboard_embedding_access_policy"] = attrs["effective_aibi_dashboard_embedding_access_policy"].SetOptional()
	attrs["effective_aibi_dashboard_embedding_approved_domains"] = attrs["effective_aibi_dashboard_embedding_approved_domains"].SetOptional()
	attrs["effective_allowed_apps_user_api_scopes"] = attrs["effective_allowed_apps_user_api_scopes"].SetComputed()
	attrs["effective_automatic_cluster_update_workspace"] = attrs["effective_automatic_cluster_update_workspace"].SetOptional()
	attrs["effective_boolean_val"] = attrs["effective_boolean_val"].SetComputed()
	attrs["effective_collaboration_platform_connectivity"] = attrs["effective_collaboration_platform_connectivity"].SetComputed()
	attrs["effective_integer_val"] = attrs["effective_integer_val"].SetComputed()
	attrs["effective_operational_email_custom_recipient"] = attrs["effective_operational_email_custom_recipient"].SetComputed()
	attrs["effective_personal_compute"] = attrs["effective_personal_compute"].SetOptional()
	attrs["effective_repo_allowlist_permission"] = attrs["effective_repo_allowlist_permission"].SetComputed()
	attrs["effective_restrict_workspace_admins"] = attrs["effective_restrict_workspace_admins"].SetOptional()
	attrs["effective_string_val"] = attrs["effective_string_val"].SetComputed()
	attrs["effective_workspace_dashboard_theme"] = attrs["effective_workspace_dashboard_theme"].SetComputed()
	attrs["effective_workspace_label"] = attrs["effective_workspace_label"].SetOptional()
	attrs["integer_val"] = attrs["integer_val"].SetOptional()
	attrs["name"] = attrs["name"].SetOptional()
	attrs["operational_email_custom_recipient"] = attrs["operational_email_custom_recipient"].SetOptional()
	attrs["personal_compute"] = attrs["personal_compute"].SetOptional()
	attrs["repo_allowlist_permission"] = attrs["repo_allowlist_permission"].SetOptional()
	attrs["restrict_workspace_admins"] = attrs["restrict_workspace_admins"].SetOptional()
	attrs["string_val"] = attrs["string_val"].SetOptional()
	attrs["workspace_dashboard_theme"] = attrs["workspace_dashboard_theme"].SetOptional()
	attrs["workspace_label"] = attrs["workspace_label"].SetOptional()

	attrs["name"] = attrs["name"].(tfschema.StringAttributeBuilder).AddPlanModifier(stringplanmodifier.UseStateForUnknown()).(tfschema.AttributeBuilder)
	attrs["provider_config"] = attrs["provider_config"].SetOptional()
	attrs["provider_config"] = attrs["provider_config"].SetComputed()
	attrs["provider_config"] = attrs["provider_config"].(tfschema.SingleNestedAttributeBuilder).AddPlanModifier(tfschema.ProviderConfigPlanModifier{})

	return attrs
}

// GetAibiDashboardEmbeddingAccessPolicy returns the value of the AibiDashboardEmbeddingAccessPolicy field in Setting as
// a settingsv2_tf.AibiDashboardEmbeddingAccessPolicy value.
// If the field is unknown or null, the boolean return value is false.
func (m *Setting) GetAibiDashboardEmbeddingAccessPolicy(ctx context.Context) (settingsv2_tf.AibiDashboardEmbeddingAccessPolicy, bool) {
	var e settingsv2_tf.AibiDashboardEmbeddingAccessPolicy
	if m.AibiDashboardEmbeddingAccessPolicy.IsNull() || m.AibiDashboardEmbeddingAccessPolicy.IsUnknown() {
		return e, false
	}
	var v settingsv2_tf.AibiDashboardEmbeddingAccessPolicy
	d := m.AibiDashboardEmbeddingAccessPolicy.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetAibiDashboardEmbeddingAccessPolicy sets the value of the AibiDashboardEmbeddingAccessPolicy field in Setting.
func (m *Setting) SetAibiDashboardEmbeddingAccessPolicy(ctx context.Context, v settingsv2_tf.AibiDashboardEmbeddingAccessPolicy) {
	vs := v.ToObjectValue(ctx)
	m.AibiDashboardEmbeddingAccessPolicy = vs
}

// GetAibiDashboardEmbeddingApprovedDomains returns the value of the AibiDashboardEmbeddingApprovedDomains field in Setting as
// a settingsv2_tf.AibiDashboardEmbeddingApprovedDomains value.
// If the field is unknown or null, the boolean return value is false.
func (m *Setting) GetAibiDashboardEmbeddingApprovedDomains(ctx context.Context) (settingsv2_tf.AibiDashboardEmbeddingApprovedDomains, bool) {
	var e settingsv2_tf.AibiDashboardEmbeddingApprovedDomains
	if m.AibiDashboardEmbeddingApprovedDomains.IsNull() || m.AibiDashboardEmbeddingApprovedDomains.IsUnknown() {
		return e, false
	}
	var v settingsv2_tf.AibiDashboardEmbeddingApprovedDomains
	d := m.AibiDashboardEmbeddingApprovedDomains.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetAibiDashboardEmbeddingApprovedDomains sets the value of the AibiDashboardEmbeddingApprovedDomains field in Setting.
func (m *Setting) SetAibiDashboardEmbeddingApprovedDomains(ctx context.Context, v settingsv2_tf.AibiDashboardEmbeddingApprovedDomains) {
	vs := v.ToObjectValue(ctx)
	m.AibiDashboardEmbeddingApprovedDomains = vs
}

// GetAllowedAppsUserApiScopes returns the value of the AllowedAppsUserApiScopes field in Setting as
// a settingsv2_tf.AllowedAppsUserApiScopesMessage value.
// If the field is unknown or null, the boolean return value is false.
func (m *Setting) GetAllowedAppsUserApiScopes(ctx context.Context) (settingsv2_tf.AllowedAppsUserApiScopesMessage, bool) {
	var e settingsv2_tf.AllowedAppsUserApiScopesMessage
	if m.AllowedAppsUserApiScopes.IsNull() || m.AllowedAppsUserApiScopes.IsUnknown() {
		return e, false
	}
	var v settingsv2_tf.AllowedAppsUserApiScopesMessage
	d := m.AllowedAppsUserApiScopes.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetAllowedAppsUserApiScopes sets the value of the AllowedAppsUserApiScopes field in Setting.
func (m *Setting) SetAllowedAppsUserApiScopes(ctx context.Context, v settingsv2_tf.AllowedAppsUserApiScopesMessage) {
	vs := v.ToObjectValue(ctx)
	m.AllowedAppsUserApiScopes = vs
}

// GetAutomaticClusterUpdateWorkspace returns the value of the AutomaticClusterUpdateWorkspace field in Setting as
// a settingsv2_tf.ClusterAutoRestartMessage value.
// If the field is unknown or null, the boolean return value is false.
func (m *Setting) GetAutomaticClusterUpdateWorkspace(ctx context.Context) (settingsv2_tf.ClusterAutoRestartMessage, bool) {
	var e settingsv2_tf.ClusterAutoRestartMessage
	if m.AutomaticClusterUpdateWorkspace.IsNull() || m.AutomaticClusterUpdateWorkspace.IsUnknown() {
		return e, false
	}
	var v settingsv2_tf.ClusterAutoRestartMessage
	d := m.AutomaticClusterUpdateWorkspace.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetAutomaticClusterUpdateWorkspace sets the value of the AutomaticClusterUpdateWorkspace field in Setting.
func (m *Setting) SetAutomaticClusterUpdateWorkspace(ctx context.Context, v settingsv2_tf.ClusterAutoRestartMessage) {
	vs := v.ToObjectValue(ctx)
	m.AutomaticClusterUpdateWorkspace = vs
}

// GetBooleanVal returns the value of the BooleanVal field in Setting as
// a settingsv2_tf.BooleanMessage value.
// If the field is unknown or null, the boolean return value is false.
func (m *Setting) GetBooleanVal(ctx context.Context) (settingsv2_tf.BooleanMessage, bool) {
	var e settingsv2_tf.BooleanMessage
	if m.BooleanVal.IsNull() || m.BooleanVal.IsUnknown() {
		return e, false
	}
	var v settingsv2_tf.BooleanMessage
	d := m.BooleanVal.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetBooleanVal sets the value of the BooleanVal field in Setting.
func (m *Setting) SetBooleanVal(ctx context.Context, v settingsv2_tf.BooleanMessage) {
	vs := v.ToObjectValue(ctx)
	m.BooleanVal = vs
}

// GetCollaborationPlatformConnectivity returns the value of the CollaborationPlatformConnectivity field in Setting as
// a settingsv2_tf.CollaborationPlatformConnectivityMessage value.
// If the field is unknown or null, the boolean return value is false.
func (m *Setting) GetCollaborationPlatformConnectivity(ctx context.Context) (settingsv2_tf.CollaborationPlatformConnectivityMessage, bool) {
	var e settingsv2_tf.CollaborationPlatformConnectivityMessage
	if m.CollaborationPlatformConnectivity.IsNull() || m.CollaborationPlatformConnectivity.IsUnknown() {
		return e, false
	}
	var v settingsv2_tf.CollaborationPlatformConnectivityMessage
	d := m.CollaborationPlatformConnectivity.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetCollaborationPlatformConnectivity sets the value of the CollaborationPlatformConnectivity field in Setting.
func (m *Setting) SetCollaborationPlatformConnectivity(ctx context.Context, v settingsv2_tf.CollaborationPlatformConnectivityMessage) {
	vs := v.ToObjectValue(ctx)
	m.CollaborationPlatformConnectivity = vs
}

// GetEffectiveAibiDashboardEmbeddingAccessPolicy returns the value of the EffectiveAibiDashboardEmbeddingAccessPolicy field in Setting as
// a settingsv2_tf.AibiDashboardEmbeddingAccessPolicy value.
// If the field is unknown or null, the boolean return value is false.
func (m *Setting) GetEffectiveAibiDashboardEmbeddingAccessPolicy(ctx context.Context) (settingsv2_tf.AibiDashboardEmbeddingAccessPolicy, bool) {
	var e settingsv2_tf.AibiDashboardEmbeddingAccessPolicy
	if m.EffectiveAibiDashboardEmbeddingAccessPolicy.IsNull() || m.EffectiveAibiDashboardEmbeddingAccessPolicy.IsUnknown() {
		return e, false
	}
	var v settingsv2_tf.AibiDashboardEmbeddingAccessPolicy
	d := m.EffectiveAibiDashboardEmbeddingAccessPolicy.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetEffectiveAibiDashboardEmbeddingAccessPolicy sets the value of the EffectiveAibiDashboardEmbeddingAccessPolicy field in Setting.
func (m *Setting) SetEffectiveAibiDashboardEmbeddingAccessPolicy(ctx context.Context, v settingsv2_tf.AibiDashboardEmbeddingAccessPolicy) {
	vs := v.ToObjectValue(ctx)
	m.EffectiveAibiDashboardEmbeddingAccessPolicy = vs
}

// GetEffectiveAibiDashboardEmbeddingApprovedDomains returns the value of the EffectiveAibiDashboardEmbeddingApprovedDomains field in Setting as
// a settingsv2_tf.AibiDashboardEmbeddingApprovedDomains value.
// If the field is unknown or null, the boolean return value is false.
func (m *Setting) GetEffectiveAibiDashboardEmbeddingApprovedDomains(ctx context.Context) (settingsv2_tf.AibiDashboardEmbeddingApprovedDomains, bool) {
	var e settingsv2_tf.AibiDashboardEmbeddingApprovedDomains
	if m.EffectiveAibiDashboardEmbeddingApprovedDomains.IsNull() || m.EffectiveAibiDashboardEmbeddingApprovedDomains.IsUnknown() {
		return e, false
	}
	var v settingsv2_tf.AibiDashboardEmbeddingApprovedDomains
	d := m.EffectiveAibiDashboardEmbeddingApprovedDomains.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetEffectiveAibiDashboardEmbeddingApprovedDomains sets the value of the EffectiveAibiDashboardEmbeddingApprovedDomains field in Setting.
func (m *Setting) SetEffectiveAibiDashboardEmbeddingApprovedDomains(ctx context.Context, v settingsv2_tf.AibiDashboardEmbeddingApprovedDomains) {
	vs := v.ToObjectValue(ctx)
	m.EffectiveAibiDashboardEmbeddingApprovedDomains = vs
}

// GetEffectiveAllowedAppsUserApiScopes returns the value of the EffectiveAllowedAppsUserApiScopes field in Setting as
// a settingsv2_tf.AllowedAppsUserApiScopesMessage value.
// If the field is unknown or null, the boolean return value is false.
func (m *Setting) GetEffectiveAllowedAppsUserApiScopes(ctx context.Context) (settingsv2_tf.AllowedAppsUserApiScopesMessage, bool) {
	var e settingsv2_tf.AllowedAppsUserApiScopesMessage
	if m.EffectiveAllowedAppsUserApiScopes.IsNull() || m.EffectiveAllowedAppsUserApiScopes.IsUnknown() {
		return e, false
	}
	var v settingsv2_tf.AllowedAppsUserApiScopesMessage
	d := m.EffectiveAllowedAppsUserApiScopes.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetEffectiveAllowedAppsUserApiScopes sets the value of the EffectiveAllowedAppsUserApiScopes field in Setting.
func (m *Setting) SetEffectiveAllowedAppsUserApiScopes(ctx context.Context, v settingsv2_tf.AllowedAppsUserApiScopesMessage) {
	vs := v.ToObjectValue(ctx)
	m.EffectiveAllowedAppsUserApiScopes = vs
}

// GetEffectiveAutomaticClusterUpdateWorkspace returns the value of the EffectiveAutomaticClusterUpdateWorkspace field in Setting as
// a settingsv2_tf.ClusterAutoRestartMessage value.
// If the field is unknown or null, the boolean return value is false.
func (m *Setting) GetEffectiveAutomaticClusterUpdateWorkspace(ctx context.Context) (settingsv2_tf.ClusterAutoRestartMessage, bool) {
	var e settingsv2_tf.ClusterAutoRestartMessage
	if m.EffectiveAutomaticClusterUpdateWorkspace.IsNull() || m.EffectiveAutomaticClusterUpdateWorkspace.IsUnknown() {
		return e, false
	}
	var v settingsv2_tf.ClusterAutoRestartMessage
	d := m.EffectiveAutomaticClusterUpdateWorkspace.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetEffectiveAutomaticClusterUpdateWorkspace sets the value of the EffectiveAutomaticClusterUpdateWorkspace field in Setting.
func (m *Setting) SetEffectiveAutomaticClusterUpdateWorkspace(ctx context.Context, v settingsv2_tf.ClusterAutoRestartMessage) {
	vs := v.ToObjectValue(ctx)
	m.EffectiveAutomaticClusterUpdateWorkspace = vs
}

// GetEffectiveBooleanVal returns the value of the EffectiveBooleanVal field in Setting as
// a settingsv2_tf.BooleanMessage value.
// If the field is unknown or null, the boolean return value is false.
func (m *Setting) GetEffectiveBooleanVal(ctx context.Context) (settingsv2_tf.BooleanMessage, bool) {
	var e settingsv2_tf.BooleanMessage
	if m.EffectiveBooleanVal.IsNull() || m.EffectiveBooleanVal.IsUnknown() {
		return e, false
	}
	var v settingsv2_tf.BooleanMessage
	d := m.EffectiveBooleanVal.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetEffectiveBooleanVal sets the value of the EffectiveBooleanVal field in Setting.
func (m *Setting) SetEffectiveBooleanVal(ctx context.Context, v settingsv2_tf.BooleanMessage) {
	vs := v.ToObjectValue(ctx)
	m.EffectiveBooleanVal = vs
}

// GetEffectiveCollaborationPlatformConnectivity returns the value of the EffectiveCollaborationPlatformConnectivity field in Setting as
// a settingsv2_tf.CollaborationPlatformConnectivityMessage value.
// If the field is unknown or null, the boolean return value is false.
func (m *Setting) GetEffectiveCollaborationPlatformConnectivity(ctx context.Context) (settingsv2_tf.CollaborationPlatformConnectivityMessage, bool) {
	var e settingsv2_tf.CollaborationPlatformConnectivityMessage
	if m.EffectiveCollaborationPlatformConnectivity.IsNull() || m.EffectiveCollaborationPlatformConnectivity.IsUnknown() {
		return e, false
	}
	var v settingsv2_tf.CollaborationPlatformConnectivityMessage
	d := m.EffectiveCollaborationPlatformConnectivity.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetEffectiveCollaborationPlatformConnectivity sets the value of the EffectiveCollaborationPlatformConnectivity field in Setting.
func (m *Setting) SetEffectiveCollaborationPlatformConnectivity(ctx context.Context, v settingsv2_tf.CollaborationPlatformConnectivityMessage) {
	vs := v.ToObjectValue(ctx)
	m.EffectiveCollaborationPlatformConnectivity = vs
}

// GetEffectiveIntegerVal returns the value of the EffectiveIntegerVal field in Setting as
// a settingsv2_tf.IntegerMessage value.
// If the field is unknown or null, the boolean return value is false.
func (m *Setting) GetEffectiveIntegerVal(ctx context.Context) (settingsv2_tf.IntegerMessage, bool) {
	var e settingsv2_tf.IntegerMessage
	if m.EffectiveIntegerVal.IsNull() || m.EffectiveIntegerVal.IsUnknown() {
		return e, false
	}
	var v settingsv2_tf.IntegerMessage
	d := m.EffectiveIntegerVal.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetEffectiveIntegerVal sets the value of the EffectiveIntegerVal field in Setting.
func (m *Setting) SetEffectiveIntegerVal(ctx context.Context, v settingsv2_tf.IntegerMessage) {
	vs := v.ToObjectValue(ctx)
	m.EffectiveIntegerVal = vs
}

// GetEffectiveOperationalEmailCustomRecipient returns the value of the EffectiveOperationalEmailCustomRecipient field in Setting as
// a settingsv2_tf.OperationalEmailCustomRecipientMessage value.
// If the field is unknown or null, the boolean return value is false.
func (m *Setting) GetEffectiveOperationalEmailCustomRecipient(ctx context.Context) (settingsv2_tf.OperationalEmailCustomRecipientMessage, bool) {
	var e settingsv2_tf.OperationalEmailCustomRecipientMessage
	if m.EffectiveOperationalEmailCustomRecipient.IsNull() || m.EffectiveOperationalEmailCustomRecipient.IsUnknown() {
		return e, false
	}
	var v settingsv2_tf.OperationalEmailCustomRecipientMessage
	d := m.EffectiveOperationalEmailCustomRecipient.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetEffectiveOperationalEmailCustomRecipient sets the value of the EffectiveOperationalEmailCustomRecipient field in Setting.
func (m *Setting) SetEffectiveOperationalEmailCustomRecipient(ctx context.Context, v settingsv2_tf.OperationalEmailCustomRecipientMessage) {
	vs := v.ToObjectValue(ctx)
	m.EffectiveOperationalEmailCustomRecipient = vs
}

// GetEffectivePersonalCompute returns the value of the EffectivePersonalCompute field in Setting as
// a settingsv2_tf.PersonalComputeMessage value.
// If the field is unknown or null, the boolean return value is false.
func (m *Setting) GetEffectivePersonalCompute(ctx context.Context) (settingsv2_tf.PersonalComputeMessage, bool) {
	var e settingsv2_tf.PersonalComputeMessage
	if m.EffectivePersonalCompute.IsNull() || m.EffectivePersonalCompute.IsUnknown() {
		return e, false
	}
	var v settingsv2_tf.PersonalComputeMessage
	d := m.EffectivePersonalCompute.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetEffectivePersonalCompute sets the value of the EffectivePersonalCompute field in Setting.
func (m *Setting) SetEffectivePersonalCompute(ctx context.Context, v settingsv2_tf.PersonalComputeMessage) {
	vs := v.ToObjectValue(ctx)
	m.EffectivePersonalCompute = vs
}

// GetEffectiveRepoAllowlistPermission returns the value of the EffectiveRepoAllowlistPermission field in Setting as
// a settingsv2_tf.ReposAllowListPermissionMessage value.
// If the field is unknown or null, the boolean return value is false.
func (m *Setting) GetEffectiveRepoAllowlistPermission(ctx context.Context) (settingsv2_tf.ReposAllowListPermissionMessage, bool) {
	var e settingsv2_tf.ReposAllowListPermissionMessage
	if m.EffectiveRepoAllowlistPermission.IsNull() || m.EffectiveRepoAllowlistPermission.IsUnknown() {
		return e, false
	}
	var v settingsv2_tf.ReposAllowListPermissionMessage
	d := m.EffectiveRepoAllowlistPermission.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetEffectiveRepoAllowlistPermission sets the value of the EffectiveRepoAllowlistPermission field in Setting.
func (m *Setting) SetEffectiveRepoAllowlistPermission(ctx context.Context, v settingsv2_tf.ReposAllowListPermissionMessage) {
	vs := v.ToObjectValue(ctx)
	m.EffectiveRepoAllowlistPermission = vs
}

// GetEffectiveRestrictWorkspaceAdmins returns the value of the EffectiveRestrictWorkspaceAdmins field in Setting as
// a settingsv2_tf.RestrictWorkspaceAdminsMessage value.
// If the field is unknown or null, the boolean return value is false.
func (m *Setting) GetEffectiveRestrictWorkspaceAdmins(ctx context.Context) (settingsv2_tf.RestrictWorkspaceAdminsMessage, bool) {
	var e settingsv2_tf.RestrictWorkspaceAdminsMessage
	if m.EffectiveRestrictWorkspaceAdmins.IsNull() || m.EffectiveRestrictWorkspaceAdmins.IsUnknown() {
		return e, false
	}
	var v settingsv2_tf.RestrictWorkspaceAdminsMessage
	d := m.EffectiveRestrictWorkspaceAdmins.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetEffectiveRestrictWorkspaceAdmins sets the value of the EffectiveRestrictWorkspaceAdmins field in Setting.
func (m *Setting) SetEffectiveRestrictWorkspaceAdmins(ctx context.Context, v settingsv2_tf.RestrictWorkspaceAdminsMessage) {
	vs := v.ToObjectValue(ctx)
	m.EffectiveRestrictWorkspaceAdmins = vs
}

// GetEffectiveStringVal returns the value of the EffectiveStringVal field in Setting as
// a settingsv2_tf.StringMessage value.
// If the field is unknown or null, the boolean return value is false.
func (m *Setting) GetEffectiveStringVal(ctx context.Context) (settingsv2_tf.StringMessage, bool) {
	var e settingsv2_tf.StringMessage
	if m.EffectiveStringVal.IsNull() || m.EffectiveStringVal.IsUnknown() {
		return e, false
	}
	var v settingsv2_tf.StringMessage
	d := m.EffectiveStringVal.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetEffectiveStringVal sets the value of the EffectiveStringVal field in Setting.
func (m *Setting) SetEffectiveStringVal(ctx context.Context, v settingsv2_tf.StringMessage) {
	vs := v.ToObjectValue(ctx)
	m.EffectiveStringVal = vs
}

// GetEffectiveWorkspaceDashboardTheme returns the value of the EffectiveWorkspaceDashboardTheme field in Setting as
// a settingsv2_tf.DashboardTheme value.
// If the field is unknown or null, the boolean return value is false.
func (m *Setting) GetEffectiveWorkspaceDashboardTheme(ctx context.Context) (settingsv2_tf.DashboardTheme, bool) {
	var e settingsv2_tf.DashboardTheme
	if m.EffectiveWorkspaceDashboardTheme.IsNull() || m.EffectiveWorkspaceDashboardTheme.IsUnknown() {
		return e, false
	}
	var v settingsv2_tf.DashboardTheme
	d := m.EffectiveWorkspaceDashboardTheme.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetEffectiveWorkspaceDashboardTheme sets the value of the EffectiveWorkspaceDashboardTheme field in Setting.
func (m *Setting) SetEffectiveWorkspaceDashboardTheme(ctx context.Context, v settingsv2_tf.DashboardTheme) {
	vs := v.ToObjectValue(ctx)
	m.EffectiveWorkspaceDashboardTheme = vs
}

// GetEffectiveWorkspaceLabel returns the value of the EffectiveWorkspaceLabel field in Setting as
// a settingsv2_tf.WorkspaceLabelMessage value.
// If the field is unknown or null, the boolean return value is false.
func (m *Setting) GetEffectiveWorkspaceLabel(ctx context.Context) (settingsv2_tf.WorkspaceLabelMessage, bool) {
	var e settingsv2_tf.WorkspaceLabelMessage
	if m.EffectiveWorkspaceLabel.IsNull() || m.EffectiveWorkspaceLabel.IsUnknown() {
		return e, false
	}
	var v settingsv2_tf.WorkspaceLabelMessage
	d := m.EffectiveWorkspaceLabel.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetEffectiveWorkspaceLabel sets the value of the EffectiveWorkspaceLabel field in Setting.
func (m *Setting) SetEffectiveWorkspaceLabel(ctx context.Context, v settingsv2_tf.WorkspaceLabelMessage) {
	vs := v.ToObjectValue(ctx)
	m.EffectiveWorkspaceLabel = vs
}

// GetIntegerVal returns the value of the IntegerVal field in Setting as
// a settingsv2_tf.IntegerMessage value.
// If the field is unknown or null, the boolean return value is false.
func (m *Setting) GetIntegerVal(ctx context.Context) (settingsv2_tf.IntegerMessage, bool) {
	var e settingsv2_tf.IntegerMessage
	if m.IntegerVal.IsNull() || m.IntegerVal.IsUnknown() {
		return e, false
	}
	var v settingsv2_tf.IntegerMessage
	d := m.IntegerVal.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetIntegerVal sets the value of the IntegerVal field in Setting.
func (m *Setting) SetIntegerVal(ctx context.Context, v settingsv2_tf.IntegerMessage) {
	vs := v.ToObjectValue(ctx)
	m.IntegerVal = vs
}

// GetOperationalEmailCustomRecipient returns the value of the OperationalEmailCustomRecipient field in Setting as
// a settingsv2_tf.OperationalEmailCustomRecipientMessage value.
// If the field is unknown or null, the boolean return value is false.
func (m *Setting) GetOperationalEmailCustomRecipient(ctx context.Context) (settingsv2_tf.OperationalEmailCustomRecipientMessage, bool) {
	var e settingsv2_tf.OperationalEmailCustomRecipientMessage
	if m.OperationalEmailCustomRecipient.IsNull() || m.OperationalEmailCustomRecipient.IsUnknown() {
		return e, false
	}
	var v settingsv2_tf.OperationalEmailCustomRecipientMessage
	d := m.OperationalEmailCustomRecipient.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetOperationalEmailCustomRecipient sets the value of the OperationalEmailCustomRecipient field in Setting.
func (m *Setting) SetOperationalEmailCustomRecipient(ctx context.Context, v settingsv2_tf.OperationalEmailCustomRecipientMessage) {
	vs := v.ToObjectValue(ctx)
	m.OperationalEmailCustomRecipient = vs
}

// GetPersonalCompute returns the value of the PersonalCompute field in Setting as
// a settingsv2_tf.PersonalComputeMessage value.
// If the field is unknown or null, the boolean return value is false.
func (m *Setting) GetPersonalCompute(ctx context.Context) (settingsv2_tf.PersonalComputeMessage, bool) {
	var e settingsv2_tf.PersonalComputeMessage
	if m.PersonalCompute.IsNull() || m.PersonalCompute.IsUnknown() {
		return e, false
	}
	var v settingsv2_tf.PersonalComputeMessage
	d := m.PersonalCompute.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetPersonalCompute sets the value of the PersonalCompute field in Setting.
func (m *Setting) SetPersonalCompute(ctx context.Context, v settingsv2_tf.PersonalComputeMessage) {
	vs := v.ToObjectValue(ctx)
	m.PersonalCompute = vs
}

// GetRepoAllowlistPermission returns the value of the RepoAllowlistPermission field in Setting as
// a settingsv2_tf.ReposAllowListPermissionMessage value.
// If the field is unknown or null, the boolean return value is false.
func (m *Setting) GetRepoAllowlistPermission(ctx context.Context) (settingsv2_tf.ReposAllowListPermissionMessage, bool) {
	var e settingsv2_tf.ReposAllowListPermissionMessage
	if m.RepoAllowlistPermission.IsNull() || m.RepoAllowlistPermission.IsUnknown() {
		return e, false
	}
	var v settingsv2_tf.ReposAllowListPermissionMessage
	d := m.RepoAllowlistPermission.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetRepoAllowlistPermission sets the value of the RepoAllowlistPermission field in Setting.
func (m *Setting) SetRepoAllowlistPermission(ctx context.Context, v settingsv2_tf.ReposAllowListPermissionMessage) {
	vs := v.ToObjectValue(ctx)
	m.RepoAllowlistPermission = vs
}

// GetRestrictWorkspaceAdmins returns the value of the RestrictWorkspaceAdmins field in Setting as
// a settingsv2_tf.RestrictWorkspaceAdminsMessage value.
// If the field is unknown or null, the boolean return value is false.
func (m *Setting) GetRestrictWorkspaceAdmins(ctx context.Context) (settingsv2_tf.RestrictWorkspaceAdminsMessage, bool) {
	var e settingsv2_tf.RestrictWorkspaceAdminsMessage
	if m.RestrictWorkspaceAdmins.IsNull() || m.RestrictWorkspaceAdmins.IsUnknown() {
		return e, false
	}
	var v settingsv2_tf.RestrictWorkspaceAdminsMessage
	d := m.RestrictWorkspaceAdmins.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetRestrictWorkspaceAdmins sets the value of the RestrictWorkspaceAdmins field in Setting.
func (m *Setting) SetRestrictWorkspaceAdmins(ctx context.Context, v settingsv2_tf.RestrictWorkspaceAdminsMessage) {
	vs := v.ToObjectValue(ctx)
	m.RestrictWorkspaceAdmins = vs
}

// GetStringVal returns the value of the StringVal field in Setting as
// a settingsv2_tf.StringMessage value.
// If the field is unknown or null, the boolean return value is false.
func (m *Setting) GetStringVal(ctx context.Context) (settingsv2_tf.StringMessage, bool) {
	var e settingsv2_tf.StringMessage
	if m.StringVal.IsNull() || m.StringVal.IsUnknown() {
		return e, false
	}
	var v settingsv2_tf.StringMessage
	d := m.StringVal.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetStringVal sets the value of the StringVal field in Setting.
func (m *Setting) SetStringVal(ctx context.Context, v settingsv2_tf.StringMessage) {
	vs := v.ToObjectValue(ctx)
	m.StringVal = vs
}

// GetWorkspaceDashboardTheme returns the value of the WorkspaceDashboardTheme field in Setting as
// a settingsv2_tf.DashboardTheme value.
// If the field is unknown or null, the boolean return value is false.
func (m *Setting) GetWorkspaceDashboardTheme(ctx context.Context) (settingsv2_tf.DashboardTheme, bool) {
	var e settingsv2_tf.DashboardTheme
	if m.WorkspaceDashboardTheme.IsNull() || m.WorkspaceDashboardTheme.IsUnknown() {
		return e, false
	}
	var v settingsv2_tf.DashboardTheme
	d := m.WorkspaceDashboardTheme.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetWorkspaceDashboardTheme sets the value of the WorkspaceDashboardTheme field in Setting.
func (m *Setting) SetWorkspaceDashboardTheme(ctx context.Context, v settingsv2_tf.DashboardTheme) {
	vs := v.ToObjectValue(ctx)
	m.WorkspaceDashboardTheme = vs
}

// GetWorkspaceLabel returns the value of the WorkspaceLabel field in Setting as
// a settingsv2_tf.WorkspaceLabelMessage value.
// If the field is unknown or null, the boolean return value is false.
func (m *Setting) GetWorkspaceLabel(ctx context.Context) (settingsv2_tf.WorkspaceLabelMessage, bool) {
	var e settingsv2_tf.WorkspaceLabelMessage
	if m.WorkspaceLabel.IsNull() || m.WorkspaceLabel.IsUnknown() {
		return e, false
	}
	var v settingsv2_tf.WorkspaceLabelMessage
	d := m.WorkspaceLabel.As(ctx, &v, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if d.HasError() {
		panic(pluginfwcommon.DiagToString(d))
	}
	return v, true
}

// SetWorkspaceLabel sets the value of the WorkspaceLabel field in Setting.
func (m *Setting) SetWorkspaceLabel(ctx context.Context, v settingsv2_tf.WorkspaceLabelMessage) {
	vs := v.ToObjectValue(ctx)
	m.WorkspaceLabel = vs
}

func (r *SettingResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = autogen.GetDatabricksProductionName(resourceName)
	// The identity id holds the import ID fields, and some of those can change
	// in place. MutableIdentity turns off the framework check that the identity
	// never changes, see
	// https://developer.hashicorp.com/terraform/plugin/framework/resources/identity#mutable-identities
	resp.ResourceBehavior.MutableIdentity = true
}

func (r *SettingResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	attrs, blocks := tfschema.ResourceStructToSchemaMap(ctx, Setting{}, nil)
	resp.Schema = schema.Schema{
		Description: "Terraform schema for Databricks workspace_setting_v2",
		Attributes:  attrs,
		Blocks:      blocks,
	}
}

func (r *SettingResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.Client = autogen.ConfigureResource(req, resp)
}

func (r *SettingResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	// Skip entirely on destroy (no plan state).
	if req.Plan.Raw.IsNull() {
		return
	}
	if r.Client == nil {
		return
	}
	tfschema.WorkspaceDriftDetection(ctx, r.Client, req, resp)
}

func (r *SettingResource) IdentitySchema(ctx context.Context, req resource.IdentitySchemaRequest, resp *resource.IdentitySchemaResponse) {
	resp.IdentitySchema = tfschema.WorkspaceResourceIdentitySchema()
}

// setIdentity sets the identity id from the import ID fields in state, in the
// import ID format.
func (r *SettingResource) setIdentity(ctx context.Context, state tfsdk.State, identity *tfsdk.ResourceIdentity) diag.Diagnostics {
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

func (r *SettingResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	ctx = pluginfwcontext.SetUserAgentInResourceContext(ctx, resourceName)

	var plan Setting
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

func (r *SettingResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	ctx = pluginfwcontext.SetUserAgentInResourceContext(ctx, resourceName)

	var existingState Setting
	resp.Diagnostics.Append(req.State.Get(ctx, &existingState)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var readRequest settingsv2.GetPublicWorkspaceSettingRequest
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
	response, err := client.WorkspaceSettingsV2.GetPublicWorkspaceSetting(ctx, readRequest)
	if err != nil {
		if apierr.IsMissing(err) {
			// Terraform requires an identity even when the resource is gone, and
			// state written before identity support has none.
			resp.Diagnostics.Append(r.setIdentity(ctx, req.State, resp.Identity)...)
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("failed to get workspace_setting_v2", err.Error())
		return
	}

	var newState Setting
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

func (r *SettingResource) update(ctx context.Context, plan Setting, diags *diag.Diagnostics, state *tfsdk.State) {
	var setting settingsv2.Setting

	diags.Append(converters.TfSdkToGoSdkStruct(ctx, plan, &setting)...)
	if diags.HasError() {
		return
	}

	updateRequest := settingsv2.PatchPublicWorkspaceSettingRequest{
		Setting: setting,
		Name:    plan.Name.ValueString(),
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
	response, err := client.WorkspaceSettingsV2.PatchPublicWorkspaceSetting(ctx, updateRequest)
	if err != nil {
		diags.AddError("failed to update workspace_setting_v2", err.Error())
		return
	}

	var newState Setting

	diags.Append(converters.GoSdkToTfSdkStruct(ctx, response, &newState)...)

	if diags.HasError() {
		return
	}

	newState.SyncFieldsDuringCreateOrUpdate(ctx, plan)
	diags.Append(state.Set(ctx, newState)...)
}

func (r *SettingResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	ctx = pluginfwcontext.SetUserAgentInResourceContext(ctx, resourceName)

	var plan Setting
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

func (r *SettingResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	resp.Diagnostics.AddWarning(
		autogen.GetDatabricksProductionName(resourceName)+" was not reset",
		"Removing this resource from Terraform does not reset or change its configuration in Databricks.",
	)
}

var _ resource.ResourceWithImportState = &SettingResource{}

func (r *SettingResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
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
