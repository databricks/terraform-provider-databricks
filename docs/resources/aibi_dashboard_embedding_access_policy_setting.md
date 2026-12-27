---
subcategory: "Settings"
---

# databricks_aibi_dashboard_embedding_access_policy_setting Resource

[API Documentation](https://docs.databricks.com/api/workspace/aibidashboardembeddingaccesspolicy)

The `databricks_aibi_dashboard_embedding_access_policy_setting` resource allows you to control [embedding of AI/BI Dashboards](https://learn.microsoft.com/en-us/azure/databricks/dashboards/admin/#manage-dashboard-embedding) into other sites.

-> This resource needs a workspace-level provider, or an account-level provider with `provider_config.workspace_id` or the provider's `workspace_id` set.

## Example Usage

```hcl
resource "databricks_aibi_dashboard_embedding_access_policy_setting" "this" {
  aibi_dashboard_embedding_access_policy {
    access_policy_type = "ALLOW_APPROVED_DOMAINS"
  }
}
```

## Argument Reference

The resource supports the following arguments:

- `aibi_dashboard_embedding_access_policy` block with following attributes:
  - `access_policy_type` - (Required) Configured embedding policy. Possible values are `ALLOW_ALL_DOMAINS`, `ALLOW_APPROVED_DOMAINS`, `DENY_ALL_DOMAINS`.
- `provider_config` - (Optional) Configure the provider for management through account provider. This block consists of the following fields:
  - `workspace_id` - (Required) Workspace ID which the resource belongs to. This workspace must be part of the account which the provider is configured with.

## Import

This resource can be imported by predefined name `global`:

```hcl
import {
  to = databricks_aibi_dashboard_embedding_access_policy_setting.this
  id = "global"
}
```

Alternatively, when using `terraform` version 1.4 or earlier, import using the `terraform import` command:

```bash
terraform import databricks_aibi_dashboard_embedding_access_policy_setting.this global
```

## Related Resources

The following resources are often used in the same context:

- [databricks_aibi_dashboard_embedding_approved_domains_setting](aibi_dashboard_embedding_approved_domains_setting.md) is used to control approved domains.
