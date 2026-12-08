// Code generated from OpenAPI specs by Databricks SDK Generator. DO NOT EDIT.

package workspace_setting_v2

import (
	"context"
	"reflect"

	"github.com/databricks/databricks-sdk-go/service/settingsv2"
	"github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/autogen"
	pluginfwcontext "github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/context"
	"github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/converters"
	"github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/tfschema"
	"github.com/databricks/terraform-provider-databricks/internal/service/settingsv2_tf"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
)

const dataSourceName = "workspace_setting_v2"

var _ datasource.DataSourceWithConfigure = &SettingDataSource{}

func DataSourceSetting() datasource.DataSource {
	return &SettingDataSource{}
}

type SettingDataSource struct {
	Client *autogen.DatabricksClient
}

// ProviderConfigData contains the fields to configure the provider.
type ProviderConfigData struct {
	WorkspaceID types.String `tfsdk:"workspace_id"`
}

// ApplySchemaCustomizations applies the schema customizations to the ProviderConfig type.
func (r ProviderConfigData) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["workspace_id"] = attrs["workspace_id"].SetOptional()
	attrs["workspace_id"] = attrs["workspace_id"].SetComputed()

	attrs["workspace_id"] = attrs["workspace_id"].(tfschema.StringAttributeBuilder).AddValidator(stringvalidator.LengthAtLeast(1))
	return attrs
}

// ProviderConfigDataWorkspaceIDPlanModifier is plan modifier for the workspace_id field.
// Resource requires replacement if the workspace_id changes from one non-empty value to another.
func ProviderConfigDataWorkspaceIDPlanModifier(ctx context.Context, req planmodifier.StringRequest, resp *stringplanmodifier.RequiresReplaceIfFuncResponse) {
	// Require replacement if workspace_id changes from one non-empty value to another
	oldValue := req.StateValue.ValueString()
	newValue := req.PlanValue.ValueString()

	if oldValue != "" && newValue != "" && oldValue != newValue {
		resp.RequiresReplace = true
	}
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in the extended
// ProviderConfigData struct. Container types (types.Map, types.List, types.Set) and
// object types (types.Object) do not carry the type information of their elements in the Go
// type system. This function provides a way to retrieve the type information of the elements in
// complex fields at runtime. The values of the map are the reflected types of the contained elements.
// They must be either primitive values from the plugin framework type system
// (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF SDK values.
func (r ProviderConfigData) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{}
}

// ToObjectValue returns the object value for the resource, combining attributes from the
// embedded TFSDK model and contains additional fields.
//
// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, ProviderConfigData
// only implements ToObjectValue() and Type().
func (r ProviderConfigData) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		r.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"workspace_id": r.WorkspaceID,
		},
	)
}

// Type returns the object type with attributes from both the embedded TFSDK model
// and contains additional fields.
func (r ProviderConfigData) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"workspace_id": types.StringType,
		},
	}
}

// SettingData extends the main model with additional fields.
type SettingData struct {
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
	WorkspaceLabel     types.Object `tfsdk:"workspace_label"`
	ProviderConfigData types.Object `tfsdk:"provider_config"`
}

// GetComplexFieldTypes returns a map of the types of elements in complex fields in the extended
// SettingData struct. Container types (types.Map, types.List, types.Set) and
// object types (types.Object) do not carry the type information of their elements in the Go
// type system. This function provides a way to retrieve the type information of the elements in
// complex fields at runtime. The values of the map are the reflected types of the contained elements.
// They must be either primitive values from the plugin framework type system
// (types.String{}, types.Bool{}, types.Int64{}, types.Float64{}) or TF SDK values.
func (m SettingData) GetComplexFieldTypes(ctx context.Context) map[string]reflect.Type {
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
		"provider_config":                                     reflect.TypeFor[ProviderConfigData](),
	}
}

// ToObjectValue returns the object value for the resource, combining attributes from the
// embedded TFSDK model and contains additional fields.
//
// TFSDK types cannot implement the ObjectValuable interface directly, as it would otherwise
// interfere with how the plugin framework retrieves and sets values in state. Thus, SettingData
// only implements ToObjectValue() and Type().
func (m SettingData) ToObjectValue(ctx context.Context) basetypes.ObjectValue {
	return types.ObjectValueMust(
		m.Type(ctx).(basetypes.ObjectType).AttrTypes,
		map[string]attr.Value{
			"aibi_dashboard_embedding_access_policy":              m.AibiDashboardEmbeddingAccessPolicy,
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

			"provider_config": m.ProviderConfigData,
		},
	)
}

// Type returns the object type with attributes from both the embedded TFSDK model
// and contains additional fields.
func (m SettingData) Type(ctx context.Context) attr.Type {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"aibi_dashboard_embedding_access_policy":              settingsv2_tf.AibiDashboardEmbeddingAccessPolicy{}.Type(ctx),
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

			"provider_config": ProviderConfigData{}.Type(ctx),
		},
	}
}

func (m SettingData) ApplySchemaCustomizations(attrs map[string]tfschema.AttributeBuilder) map[string]tfschema.AttributeBuilder {
	attrs["aibi_dashboard_embedding_access_policy"] = attrs["aibi_dashboard_embedding_access_policy"].SetComputed()
	attrs["aibi_dashboard_embedding_approved_domains"] = attrs["aibi_dashboard_embedding_approved_domains"].SetComputed()
	attrs["allowed_apps_user_api_scopes"] = attrs["allowed_apps_user_api_scopes"].SetComputed()
	attrs["automatic_cluster_update_workspace"] = attrs["automatic_cluster_update_workspace"].SetComputed()
	attrs["boolean_val"] = attrs["boolean_val"].SetComputed()
	attrs["collaboration_platform_connectivity"] = attrs["collaboration_platform_connectivity"].SetComputed()
	attrs["effective_aibi_dashboard_embedding_access_policy"] = attrs["effective_aibi_dashboard_embedding_access_policy"].SetComputed()
	attrs["effective_aibi_dashboard_embedding_approved_domains"] = attrs["effective_aibi_dashboard_embedding_approved_domains"].SetComputed()
	attrs["effective_allowed_apps_user_api_scopes"] = attrs["effective_allowed_apps_user_api_scopes"].SetComputed()
	attrs["effective_automatic_cluster_update_workspace"] = attrs["effective_automatic_cluster_update_workspace"].SetComputed()
	attrs["effective_boolean_val"] = attrs["effective_boolean_val"].SetComputed()
	attrs["effective_collaboration_platform_connectivity"] = attrs["effective_collaboration_platform_connectivity"].SetComputed()
	attrs["effective_integer_val"] = attrs["effective_integer_val"].SetComputed()
	attrs["effective_operational_email_custom_recipient"] = attrs["effective_operational_email_custom_recipient"].SetComputed()
	attrs["effective_personal_compute"] = attrs["effective_personal_compute"].SetComputed()
	attrs["effective_repo_allowlist_permission"] = attrs["effective_repo_allowlist_permission"].SetComputed()
	attrs["effective_restrict_workspace_admins"] = attrs["effective_restrict_workspace_admins"].SetComputed()
	attrs["effective_string_val"] = attrs["effective_string_val"].SetComputed()
	attrs["effective_workspace_dashboard_theme"] = attrs["effective_workspace_dashboard_theme"].SetComputed()
	attrs["effective_workspace_label"] = attrs["effective_workspace_label"].SetComputed()
	attrs["integer_val"] = attrs["integer_val"].SetComputed()
	attrs["name"] = attrs["name"].SetRequired()
	attrs["operational_email_custom_recipient"] = attrs["operational_email_custom_recipient"].SetComputed()
	attrs["personal_compute"] = attrs["personal_compute"].SetComputed()
	attrs["repo_allowlist_permission"] = attrs["repo_allowlist_permission"].SetComputed()
	attrs["restrict_workspace_admins"] = attrs["restrict_workspace_admins"].SetComputed()
	attrs["string_val"] = attrs["string_val"].SetComputed()
	attrs["workspace_dashboard_theme"] = attrs["workspace_dashboard_theme"].SetComputed()
	attrs["workspace_label"] = attrs["workspace_label"].SetComputed()

	attrs["provider_config"] = attrs["provider_config"].SetOptional()

	return attrs
}

func (r *SettingDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = autogen.GetDatabricksProductionName(dataSourceName)
}

func (r *SettingDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	attrs, blocks := tfschema.DataSourceStructToSchemaMap(ctx, SettingData{}, nil)
	resp.Schema = schema.Schema{
		Description: "Terraform schema for Databricks Setting",
		Attributes:  attrs,
		Blocks:      blocks,
	}
}

func (r *SettingDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	r.Client = autogen.ConfigureDataSource(req, resp)
}

func (r *SettingDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	ctx = pluginfwcontext.SetUserAgentInDataSourceContext(ctx, dataSourceName)

	var config SettingData
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var readRequest settingsv2.GetPublicWorkspaceSettingRequest
	resp.Diagnostics.Append(converters.TfSdkToGoSdkStruct(ctx, config, &readRequest)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var namespace ProviderConfigData
	resp.Diagnostics.Append(config.ProviderConfigData.As(ctx, &namespace, basetypes.ObjectAsOptions{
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
		resp.Diagnostics.AddError("failed to get workspace_setting_v2", err.Error())
		return
	}

	var newState SettingData
	resp.Diagnostics.Append(converters.GoSdkToTfSdkStruct(ctx, response, &newState)...)
	if resp.Diagnostics.HasError() {
		return
	}
	// Preserve provider_config from config so state.Set has the correct type info
	newState.ProviderConfigData = config.ProviderConfigData

	resp.Diagnostics.Append(resp.State.Set(ctx, newState)...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(tfschema.PopulateProviderConfigInStateForDataSource(ctx, r.Client, config.ProviderConfigData, &resp.State)...)
}
