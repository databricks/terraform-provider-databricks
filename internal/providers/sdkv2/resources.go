package sdkv2

import (
	"maps"

	"github.com/databricks/terraform-provider-databricks/products/access_control_rule_set"
	"github.com/databricks/terraform-provider-databricks/products/aibi_dashboard_embedding_access_policy_setting"
	"github.com/databricks/terraform-provider-databricks/products/aibi_dashboard_embedding_approved_domains_setting"
	"github.com/databricks/terraform-provider-databricks/products/alert"
	"github.com/databricks/terraform-provider-databricks/products/artifact_allowlist"
	"github.com/databricks/terraform-provider-databricks/products/automatic_cluster_update_workspace_setting"
	"github.com/databricks/terraform-provider-databricks/products/aws_assume_role_policy"
	"github.com/databricks/terraform-provider-databricks/products/aws_bucket_policy"
	"github.com/databricks/terraform-provider-databricks/products/aws_crossaccount_policy"
	"github.com/databricks/terraform-provider-databricks/products/aws_unity_catalog_assume_role_policy"
	"github.com/databricks/terraform-provider-databricks/products/aws_unity_catalog_policy"
	"github.com/databricks/terraform-provider-databricks/products/budget"
	"github.com/databricks/terraform-provider-databricks/products/catalog"
	"github.com/databricks/terraform-provider-databricks/products/catalog_workspace_binding"
	"github.com/databricks/terraform-provider-databricks/products/cluster"
	cluster_sdkv2 "github.com/databricks/terraform-provider-databricks/products/cluster/sdkv2"
	"github.com/databricks/terraform-provider-databricks/products/cluster_policy"
	"github.com/databricks/terraform-provider-databricks/products/compliance_security_profile_workspace_setting"
	"github.com/databricks/terraform-provider-databricks/products/connection"
	"github.com/databricks/terraform-provider-databricks/products/credential"
	"github.com/databricks/terraform-provider-databricks/products/current_config"
	"github.com/databricks/terraform-provider-databricks/products/current_user"
	"github.com/databricks/terraform-provider-databricks/products/custom_app_integration"
	"github.com/databricks/terraform-provider-databricks/products/dashboard"
	"github.com/databricks/terraform-provider-databricks/products/dbfs_file"
	"github.com/databricks/terraform-provider-databricks/products/default_namespace_setting"
	"github.com/databricks/terraform-provider-databricks/products/directory"
	"github.com/databricks/terraform-provider-databricks/products/disable_legacy_access_setting"
	"github.com/databricks/terraform-provider-databricks/products/disable_legacy_dbfs_setting"
	"github.com/databricks/terraform-provider-databricks/products/disable_legacy_features_setting"
	"github.com/databricks/terraform-provider-databricks/products/enhanced_security_monitoring_workspace_setting"
	"github.com/databricks/terraform-provider-databricks/products/entitlements"
	"github.com/databricks/terraform-provider-databricks/products/external_location"
	"github.com/databricks/terraform-provider-databricks/products/file"
	"github.com/databricks/terraform-provider-databricks/products/git_credential"
	"github.com/databricks/terraform-provider-databricks/products/global_init_script"
	"github.com/databricks/terraform-provider-databricks/products/grant"
	"github.com/databricks/terraform-provider-databricks/products/group"
	"github.com/databricks/terraform-provider-databricks/products/group_instance_profile"
	"github.com/databricks/terraform-provider-databricks/products/group_member"
	"github.com/databricks/terraform-provider-databricks/products/group_role"
	"github.com/databricks/terraform-provider-databricks/products/instance_pool"
	"github.com/databricks/terraform-provider-databricks/products/instance_profile"
	"github.com/databricks/terraform-provider-databricks/products/ip_access_list"
	"github.com/databricks/terraform-provider-databricks/products/job"
	library_sdkv2 "github.com/databricks/terraform-provider-databricks/products/library/sdkv2"
	"github.com/databricks/terraform-provider-databricks/products/metastore"
	"github.com/databricks/terraform-provider-databricks/products/metastore_assignment"
	"github.com/databricks/terraform-provider-databricks/products/metastore_data_access"
	"github.com/databricks/terraform-provider-databricks/products/mlflow_experiment"
	"github.com/databricks/terraform-provider-databricks/products/mlflow_model"
	"github.com/databricks/terraform-provider-databricks/products/mlflow_webhook"
	"github.com/databricks/terraform-provider-databricks/products/model_serving"
	"github.com/databricks/terraform-provider-databricks/products/mount"
	"github.com/databricks/terraform-provider-databricks/products/mws_credentials"
	"github.com/databricks/terraform-provider-databricks/products/mws_customer_managed_keys"
	"github.com/databricks/terraform-provider-databricks/products/mws_log_delivery"
	mws_ncc_private_endpoint_rule_sdkv2 "github.com/databricks/terraform-provider-databricks/products/mws_ncc_private_endpoint_rule/sdkv2"
	"github.com/databricks/terraform-provider-databricks/products/mws_network_connectivity_config"
	"github.com/databricks/terraform-provider-databricks/products/mws_networks"
	"github.com/databricks/terraform-provider-databricks/products/mws_permission_assignment"
	"github.com/databricks/terraform-provider-databricks/products/mws_private_access_settings"
	"github.com/databricks/terraform-provider-databricks/products/mws_storage_configurations"
	"github.com/databricks/terraform-provider-databricks/products/mws_vpc_endpoint"
	"github.com/databricks/terraform-provider-databricks/products/mws_workspaces"
	"github.com/databricks/terraform-provider-databricks/products/node_type"
	"github.com/databricks/terraform-provider-databricks/products/notebook"
	"github.com/databricks/terraform-provider-databricks/products/notification_destination"
	"github.com/databricks/terraform-provider-databricks/products/obo_token"
	"github.com/databricks/terraform-provider-databricks/products/online_table"
	"github.com/databricks/terraform-provider-databricks/products/permission_assignment"
	"github.com/databricks/terraform-provider-databricks/products/permissions"
	"github.com/databricks/terraform-provider-databricks/products/pipeline"
	"github.com/databricks/terraform-provider-databricks/products/provider"
	quality_monitor_sdkv2 "github.com/databricks/terraform-provider-databricks/products/quality_monitor/sdkv2"
	"github.com/databricks/terraform-provider-databricks/products/query"
	"github.com/databricks/terraform-provider-databricks/products/recipient"
	"github.com/databricks/terraform-provider-databricks/products/registered_model"
	"github.com/databricks/terraform-provider-databricks/products/repo"
	"github.com/databricks/terraform-provider-databricks/products/restrict_workspace_admins_setting"
	tf_schema "github.com/databricks/terraform-provider-databricks/products/schema"
	"github.com/databricks/terraform-provider-databricks/products/secret"
	"github.com/databricks/terraform-provider-databricks/products/secret_acl"
	"github.com/databricks/terraform-provider-databricks/products/secret_scope"
	"github.com/databricks/terraform-provider-databricks/products/service_principal"
	"github.com/databricks/terraform-provider-databricks/products/service_principal_role"
	"github.com/databricks/terraform-provider-databricks/products/service_principal_secret"
	share_sdkv2 "github.com/databricks/terraform-provider-databricks/products/share/sdkv2"
	"github.com/databricks/terraform-provider-databricks/products/spark_version"
	"github.com/databricks/terraform-provider-databricks/products/sql_alert"
	"github.com/databricks/terraform-provider-databricks/products/sql_dashboard"
	"github.com/databricks/terraform-provider-databricks/products/sql_endpoint"
	"github.com/databricks/terraform-provider-databricks/products/sql_global_config"
	"github.com/databricks/terraform-provider-databricks/products/sql_permissions"
	"github.com/databricks/terraform-provider-databricks/products/sql_query"
	"github.com/databricks/terraform-provider-databricks/products/sql_visualization"
	"github.com/databricks/terraform-provider-databricks/products/sql_widget"
	"github.com/databricks/terraform-provider-databricks/products/storage_credential"
	"github.com/databricks/terraform-provider-databricks/products/system_schema"
	"github.com/databricks/terraform-provider-databricks/products/table"
	"github.com/databricks/terraform-provider-databricks/products/token"
	"github.com/databricks/terraform-provider-databricks/products/user"
	"github.com/databricks/terraform-provider-databricks/products/user_instance_profile"
	"github.com/databricks/terraform-provider-databricks/products/user_role"
	"github.com/databricks/terraform-provider-databricks/products/vector_search_endpoint"
	"github.com/databricks/terraform-provider-databricks/products/vector_search_index"
	"github.com/databricks/terraform-provider-databricks/products/volume"
	volume_sdkv2 "github.com/databricks/terraform-provider-databricks/products/volume/sdkv2"
	"github.com/databricks/terraform-provider-databricks/products/workspace_conf"
	"github.com/databricks/terraform-provider-databricks/products/workspace_file"
	"github.com/databricks/terraform-provider-databricks/products/zones"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// DataSources returns a new map of all data sources in the provider.
func DataSources() map[string]*schema.Resource {
	return merge(WorkspaceDataSources(), AccountDataSources(), DualDataSources())
}

// Resources returns a new map of all resources in the provider.
func Resources() map[string]*schema.Resource {
	return merge(WorkspaceResources(), AccountResources(), DualResources())
}

// WorkspaceDataSources returns a new map of all workspace data sources in the
// provider.
//
// NOTE: this must build and return a fresh map of fresh *schema.Resource values
// on every call. DatabricksProvider() mutates each resource in place (see
// common.AddContextToAllResources), so a shared/cached resource would be
// re-wrapped on every provider build, growing the outgoing User-Agent without
// bound. The same applies to every group below.
func WorkspaceDataSources() map[string]*schema.Resource {
	return map[string]*schema.Resource{
		"databricks_aws_crossaccount_policy":              aws_crossaccount_policy.DataAwsCrossaccountPolicy().ToResource(),
		"databricks_aws_assume_role_policy":               aws_assume_role_policy.DataAwsAssumeRolePolicy().ToResource(),
		"databricks_aws_bucket_policy":                    aws_bucket_policy.DataAwsBucketPolicy().ToResource(),
		"databricks_aws_unity_catalog_assume_role_policy": aws_unity_catalog_assume_role_policy.DataAwsUnityCatalogAssumeRolePolicy().ToResource(),
		"databricks_aws_unity_catalog_policy":             aws_unity_catalog_policy.DataAwsUnityCatalogPolicy().ToResource(),
		"databricks_cluster":                              cluster_sdkv2.DataSourceCluster().ToResource(),
		"databricks_clusters":                             cluster.DataSourceClusters().ToResource(),
		"databricks_cluster_policy":                       cluster_policy.DataSourceClusterPolicy().ToResource(),
		"databricks_catalog":                              catalog.DataSourceCatalog().ToResource(),
		"databricks_catalogs":                             catalog.DataSourceCatalogs().ToResource(),
		"databricks_current_metastore":                    metastore.DataSourceCurrentMetastore().ToResource(),
		"databricks_current_user":                         current_user.DataSourceCurrentUser().ToResource(),
		"databricks_dbfs_file":                            dbfs_file.DataSourceDbfsFile().ToResource(),
		"databricks_dbfs_file_paths":                      dbfs_file.DataSourceDbfsFilePaths().ToResource(),
		"databricks_directory":                            directory.DataSourceDirectory().ToResource(),
		"databricks_external_location":                    external_location.DataSourceExternalLocation().ToResource(),
		"databricks_external_locations":                   external_location.DataSourceExternalLocations().ToResource(),
		"databricks_instance_pool":                        instance_pool.DataSourceInstancePool().ToResource(),
		"databricks_instance_profiles":                    instance_profile.DataSourceInstanceProfiles().ToResource(),
		"databricks_jobs":                                 job.DataSourceJobs().ToResource(),
		"databricks_job":                                  job.DataSourceJob().ToResource(),
		"databricks_mlflow_experiment":                    mlflow_experiment.DataSourceExperiment().ToResource(),
		"databricks_mlflow_model":                         mlflow_model.DataSourceModel().ToResource(),
		"databricks_mlflow_models":                        mlflow_model.DataSourceModels().ToResource(),
		"databricks_node_type":                            node_type.DataSourceNodeType().ToResource(),
		"databricks_notebook":                             notebook.DataSourceNotebook().ToResource(),
		"databricks_notebook_paths":                       notebook.DataSourceNotebookPaths().ToResource(),
		"databricks_pipelines":                            pipeline.DataSourcePipelines().ToResource(),
		"databricks_schema":                               tf_schema.DataSourceSchema().ToResource(),
		"databricks_schemas":                              tf_schema.DataSourceSchemas().ToResource(),
		"databricks_share":                                share_sdkv2.DataSourceShare().ToResource(),
		"databricks_shares":                               share_sdkv2.DataSourceShares().ToResource(),
		"databricks_spark_version":                        spark_version.DataSourceSparkVersion().ToResource(),
		"databricks_sql_warehouse":                        sql_endpoint.DataSourceWarehouse().ToResource(),
		"databricks_sql_warehouses":                       sql_endpoint.DataSourceWarehouses().ToResource(),
		"databricks_storage_credential":                   storage_credential.DataSourceStorageCredential().ToResource(),
		"databricks_storage_credentials":                  storage_credential.DataSourceStorageCredentials().ToResource(),
		"databricks_table":                                table.DataSourceTable().ToResource(),
		"databricks_tables":                               table.DataSourceTables().ToResource(),
		"databricks_views":                                table.DataSourceViews().ToResource(),
		"databricks_volume":                               volume.DataSourceVolume().ToResource(),
		"databricks_volumes":                              volume_sdkv2.DataSourceVolumes().ToResource(),
		"databricks_zones":                                zones.DataSourceClusterZones().ToResource(),
	}
}

// AccountDataSources returns a new map of all account data sources in the
// provider.
func AccountDataSources() map[string]*schema.Resource {
	return map[string]*schema.Resource{
		"databricks_metastore":                        metastore.DataSourceMetastore().ToResource(),
		"databricks_metastores":                       metastore.DataSourceMetastores().ToResource(),
		"databricks_mws_credentials":                  mws_credentials.DataSourceMwsCredentials().ToResource(),
		"databricks_mws_network_connectivity_config":  mws_network_connectivity_config.DataSourceMwsNetworkConnectivityConfig().ToResource(),
		"databricks_mws_network_connectivity_configs": mws_network_connectivity_config.DataSourceMwsNetworkConnectivityConfigs().ToResource(),
		"databricks_mws_workspaces":                   mws_workspaces.DataSourceMwsWorkspaces().ToResource(),
	}
}

// DualDataSources returns a new map of all dual data sources in the provider.
func DualDataSources() map[string]*schema.Resource {
	return map[string]*schema.Resource{
		"databricks_current_config":     current_config.DataSourceCurrentConfiguration().ToResource(),
		"databricks_group":              group.DataSourceGroup().ToResource(),
		"databricks_service_principal":  service_principal.DataSourceServicePrincipal().ToResource(),
		"databricks_service_principals": service_principal.DataSourceServicePrincipals().ToResource(),
		"databricks_user":               user.DataSourceUser().ToResource(),
	}
}

// WorkspaceResources returns a new map of all workspace resources in the
// provider.
func WorkspaceResources() map[string]*schema.Resource {
	return map[string]*schema.Resource{
		"databricks_alert":                                alert.ResourceAlert().ToResource(),
		"databricks_artifact_allowlist":                   artifact_allowlist.ResourceArtifactAllowlist().ToResource(),
		"databricks_aws_s3_mount":                         mount.ResourceAWSS3Mount().ToResource(),
		"databricks_azure_adls_gen1_mount":                mount.ResourceAzureAdlsGen1Mount().ToResource(),
		"databricks_azure_adls_gen2_mount":                mount.ResourceAzureAdlsGen2Mount().ToResource(),
		"databricks_azure_blob_mount":                     mount.ResourceAzureBlobMount().ToResource(),
		"databricks_catalog":                              catalog.ResourceCatalog().ToResource(),
		"databricks_catalog_workspace_binding":            catalog_workspace_binding.ResourceCatalogWorkspaceBinding().ToResource(),
		"databricks_credential":                           credential.ResourceCredential().ToResource(),
		"databricks_connection":                           connection.ResourceConnection().ToResource(),
		"databricks_cluster":                              cluster.ResourceCluster().ToResource(),
		"databricks_cluster_policy":                       cluster_policy.ResourceClusterPolicy().ToResource(),
		"databricks_dashboard":                            dashboard.ResourceDashboard().ToResource(),
		"databricks_dbfs_file":                            dbfs_file.ResourceDbfsFile().ToResource(),
		"databricks_directory":                            directory.ResourceDirectory().ToResource(),
		"databricks_entitlements":                         entitlements.ResourceEntitlements().ToResource(),
		"databricks_external_location":                    external_location.ResourceExternalLocation().ToResource(),
		"databricks_file":                                 file.ResourceFile().ToResource(),
		"databricks_git_credential":                       git_credential.ResourceGitCredential().ToResource(),
		"databricks_global_init_script":                   global_init_script.ResourceGlobalInitScript().ToResource(),
		"databricks_grant":                                grant.ResourceGrant().ToResource(),
		"databricks_grants":                               grant.ResourceGrants().ToResource(),
		"databricks_instance_pool":                        instance_pool.ResourceInstancePool().ToResource(),
		"databricks_instance_profile":                     instance_profile.ResourceInstanceProfile().ToResource(),
		"databricks_ip_access_list":                       ip_access_list.ResourceIPAccessList().ToResource(),
		"databricks_job":                                  job.ResourceJob().ToResource(),
		"databricks_lakehouse_monitor":                    quality_monitor_sdkv2.ResourceLakehouseMonitor().ToResource(),
		"databricks_library":                              library_sdkv2.ResourceLibrary().ToResource(),
		"databricks_mlflow_experiment":                    mlflow_experiment.ResourceMlflowExperiment().ToResource(),
		"databricks_mlflow_model":                         mlflow_model.ResourceMlflowModel().ToResource(),
		"databricks_mlflow_webhook":                       mlflow_webhook.ResourceMlflowWebhook().ToResource(),
		"databricks_model_serving":                        model_serving.ResourceModelServing().ToResource(),
		"databricks_model_serving_provisioned_throughput": model_serving.ResourceModelServingProvisionedThroughput().ToResource(),
		"databricks_mount":                                mount.ResourceMount().ToResource(),
		"databricks_notebook":                             notebook.ResourceNotebook().ToResource(),
		"databricks_notification_destination":             notification_destination.ResourceNotificationDestination().ToResource(),
		"databricks_obo_token":                            obo_token.ResourceOboToken().ToResource(),
		"databricks_online_table":                         online_table.ResourceOnlineTable().ToResource(),
		"databricks_permission_assignment":                permission_assignment.ResourcePermissionAssignment().ToResource(),
		"databricks_permissions":                          permissions.ResourcePermissions().ToResource(),
		"databricks_pipeline":                             pipeline.ResourcePipeline().ToResource(),
		"databricks_provider":                             provider.ResourceProvider().ToResource(),
		"databricks_quality_monitor":                      quality_monitor_sdkv2.ResourceQualityMonitor().ToResource(),
		"databricks_query":                                query.ResourceQuery().ToResource(),
		"databricks_recipient":                            recipient.ResourceRecipient().ToResource(),
		"databricks_registered_model":                     registered_model.ResourceRegisteredModel().ToResource(),
		"databricks_repo":                                 repo.ResourceRepo().ToResource(),
		"databricks_schema":                               tf_schema.ResourceSchema().ToResource(),
		"databricks_secret":                               secret.ResourceSecret().ToResource(),
		"databricks_secret_scope":                         secret_scope.ResourceSecretScope().ToResource(),
		"databricks_secret_acl":                           secret_acl.ResourceSecretACL().ToResource(),
		"databricks_share":                                share_sdkv2.ResourceShare().ToResource(),
		"databricks_sql_dashboard":                        sql_dashboard.ResourceSqlDashboard().ToResource(),
		"databricks_sql_endpoint":                         sql_endpoint.ResourceSqlEndpoint().ToResource(),
		"databricks_sql_global_config":                    sql_global_config.ResourceSqlGlobalConfig().ToResource(),
		"databricks_sql_permissions":                      sql_permissions.ResourceSqlPermissions().ToResource(),
		"databricks_sql_query":                            sql_query.ResourceSqlQuery().ToResource(),
		"databricks_sql_alert":                            sql_alert.ResourceSqlAlert().ToResource(),
		"databricks_sql_table":                            table.ResourceSqlTable().ToResource(),
		"databricks_sql_visualization":                    sql_visualization.ResourceSqlVisualization().ToResource(),
		"databricks_sql_widget":                           sql_widget.ResourceSqlWidget().ToResource(),
		"databricks_system_schema":                        system_schema.ResourceSystemSchema().ToResource(),
		"databricks_table":                                table.ResourceTable().ToResource(),
		"databricks_token":                                token.ResourceToken().ToResource(),
		"databricks_vector_search_endpoint":               vector_search_endpoint.ResourceVectorSearchEndpoint().ToResource(),
		"databricks_vector_search_index":                  vector_search_index.ResourceVectorSearchIndex().ToResource(),
		"databricks_volume":                               volume.ResourceVolume().ToResource(),
		"databricks_workspace_binding":                    catalog_workspace_binding.ResourceWorkspaceBinding().ToResource(),
		"databricks_workspace_conf":                       workspace_conf.ResourceWorkspaceConf().ToResource(),
		"databricks_workspace_file":                       workspace_file.ResourceWorkspaceFile().ToResource(),
	}
}

// AccountResources returns a new map of all account resources in the provider.
func AccountResources() map[string]*schema.Resource {
	return map[string]*schema.Resource{
		"databricks_budget":                          budget.ResourceBudget().ToResource(),
		"databricks_custom_app_integration":          custom_app_integration.ResourceCustomAppIntegration().ToResource(),
		"databricks_mws_credentials":                 mws_credentials.ResourceMwsCredentials().ToResource(),
		"databricks_mws_customer_managed_keys":       mws_customer_managed_keys.ResourceMwsCustomerManagedKeys().ToResource(),
		"databricks_mws_log_delivery":                mws_log_delivery.ResourceMwsLogDelivery().ToResource(),
		"databricks_mws_ncc_binding":                 mws_workspaces.ResourceMwsNccBinding().ToResource(),
		"databricks_mws_ncc_private_endpoint_rule":   mws_ncc_private_endpoint_rule_sdkv2.ResourceMwsNccPrivateEndpointRule().ToResource(),
		"databricks_mws_network_connectivity_config": mws_network_connectivity_config.ResourceMwsNetworkConnectivityConfig().ToResource(),
		"databricks_mws_networks":                    mws_networks.ResourceMwsNetworks().ToResource(),
		"databricks_mws_permission_assignment":       mws_permission_assignment.ResourceMwsPermissionAssignment().ToResource(),
		"databricks_mws_private_access_settings":     mws_private_access_settings.ResourceMwsPrivateAccessSettings().ToResource(),
		"databricks_mws_storage_configurations":      mws_storage_configurations.ResourceMwsStorageConfigurations().ToResource(),
		"databricks_mws_vpc_endpoint":                mws_vpc_endpoint.ResourceMwsVpcEndpoint().ToResource(),
		"databricks_mws_workspaces":                  mws_workspaces.ResourceMwsWorkspaces().ToResource(),
	}
}

// DualResources returns a new map of all dual resources in the provider.
func DualResources() map[string]*schema.Resource {
	return map[string]*schema.Resource{
		"databricks_access_control_rule_set":  access_control_rule_set.ResourceAccessControlRuleSet().ToResource(),
		"databricks_group":                    group.ResourceGroup().ToResource(),
		"databricks_group_instance_profile":   group_instance_profile.ResourceGroupInstanceProfile().ToResource(),
		"databricks_group_member":             group_member.ResourceGroupMember().ToResource(),
		"databricks_group_role":               group_role.ResourceGroupRole().ToResource(),
		"databricks_metastore":                metastore.ResourceMetastore().ToResource(),
		"databricks_metastore_assignment":     metastore_assignment.ResourceMetastoreAssignment().ToResource(),
		"databricks_metastore_data_access":    metastore_data_access.ResourceMetastoreDataAccess().ToResource(),
		"databricks_service_principal":        service_principal.ResourceServicePrincipal().ToResource(),
		"databricks_service_principal_role":   service_principal_role.ResourceServicePrincipalRole().ToResource(),
		"databricks_service_principal_secret": service_principal_secret.ResourceServicePrincipalSecret().ToResource(),
		"databricks_storage_credential":       storage_credential.ResourceStorageCredential().ToResource(),
		"databricks_user":                     user.ResourceUser().ToResource(),
		"databricks_user_instance_profile":    user_instance_profile.ResourceUserInstanceProfile().ToResource(),
		"databricks_user_role":                user_role.ResourceUserRole().ToResource(),
	}
}

// SettingResources returns the legacy setting resources. Each resource manages one
// setting of the settings v1 API through the shared code in the settings package.
// The provider adds them after it applies the Plugin Framework rollout to the other maps.
func SettingResources() map[string]*schema.Resource {
	return map[string]*schema.Resource{
		"databricks_aibi_dashboard_embedding_access_policy_setting":    aibi_dashboard_embedding_access_policy_setting.ResourceAibiDashboardEmbeddingAccessPolicySetting().ToResource(),
		"databricks_aibi_dashboard_embedding_approved_domains_setting": aibi_dashboard_embedding_approved_domains_setting.ResourceAibiDashboardEmbeddingApprovedDomainsSetting().ToResource(),
		"databricks_automatic_cluster_update_workspace_setting":        automatic_cluster_update_workspace_setting.ResourceAutomaticClusterUpdateWorkspaceSetting().ToResource(),
		"databricks_compliance_security_profile_workspace_setting":     compliance_security_profile_workspace_setting.ResourceComplianceSecurityProfileWorkspaceSetting().ToResource(),
		"databricks_default_namespace_setting":                         default_namespace_setting.ResourceDefaultNamespaceSetting().ToResource(),
		"databricks_disable_legacy_access_setting":                     disable_legacy_access_setting.ResourceDisableLegacyAccessSetting().ToResource(),
		"databricks_disable_legacy_dbfs_setting":                       disable_legacy_dbfs_setting.ResourceDisableLegacyDbfsSetting().ToResource(),
		"databricks_disable_legacy_features_setting":                   disable_legacy_features_setting.ResourceDisableLegacyFeaturesSetting().ToResource(),
		"databricks_enhanced_security_monitoring_workspace_setting":    enhanced_security_monitoring_workspace_setting.ResourceEnhancedSecurityMonitoringWorkspaceSetting().ToResource(),
		"databricks_restrict_workspace_admins_setting":                 restrict_workspace_admins_setting.ResourceRestrictWorkspaceAdminsSetting().ToResource(),
	}
}

func merge(groups ...map[string]*schema.Resource) map[string]*schema.Resource {
	result := make(map[string]*schema.Resource)
	for _, g := range groups {
		maps.Copy(result, g)
	}
	return result
}
