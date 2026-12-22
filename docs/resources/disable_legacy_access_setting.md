---
subcategory: "Settings"
---

# databricks_disable_legacy_access_setting Resource

[API Documentation](https://docs.databricks.com/api/workspace/disablelegacyaccess)

The `databricks_disable_legacy_access_setting` resource allows you to disable legacy access. It has the following impact:

1. Disables direct access to Hive Metastores from the workspace. However, you can still access a Hive Metastore through Hive Metastore federation.
2. Disables Fallback Mode on any External Location access from the workspace.
3. Disables Databricks Runtime versions prior to 13.3LTS.

-> This resource needs a workspace-level provider, or an account-level provider with `provider_config.workspace_id` or the provider's `workspace_id` set.

-> It may take 5 minutes to take effect and requires a restart of clusters and SQL warehouses.

~> Please also set the default namespace using [databricks_default_namespace_setting](default_namespace_setting.md) to any value other than `hive_metastore` to avoid potential issues.

## Example Usage

```hcl
resource "databricks_disable_legacy_access_setting" "this" {
  disable_legacy_access {
    value = true
  }
}
```

## Argument Reference

The resource supports the following arguments:

* `disable_legacy_access` - (Required) The configuration details.
* `value` - (Required) The boolean value for the setting.
* `provider_config` - (Optional) Configure the provider for management through account provider. This block consists of the following fields:
  * `workspace_id` - (Required) Workspace ID which the resource belongs to. This workspace must be part of the account which the provider is configured with.

## Import

This resource can be imported by predefined name `global`:

```bash
terraform import databricks_disable_legacy_access_setting.this global
```
