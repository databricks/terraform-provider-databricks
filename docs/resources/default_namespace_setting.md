---
subcategory: "Settings"
---

# databricks_default_namespace_setting Resource

[API Documentation](https://docs.databricks.com/api/workspace/defaultnamespace)

The `databricks_default_namespace_setting` resource allows you to operate the setting configuration for the default namespace in the Databricks workspace.

-> This resource needs a workspace-level provider, or an account-level provider with `provider_config.workspace_id` or the provider's `workspace_id` set.

Setting the default catalog for the workspace determines the catalog that is used when queries do not reference
a fully qualified 3 level name. For example, if the default catalog is set to 'retail_prod' then a query
'SELECT * FROM myTable' would reference the object 'retail_prod.default.myTable'
(the schema 'default' is always assumed).
This setting requires a restart of clusters and SQL warehouses to take effect. Additionally, the default namespace only applies when using Unity Catalog-enabled compute.

## Example Usage

```hcl
resource "databricks_default_namespace_setting" "this" {
  namespace {
    value = "namespace_value"
  }
}
```

## Argument Reference

The resource supports the following arguments:

* `namespace` - (Required) The configuration details.
* `value` - (Required) The value for the setting.
* `provider_config` - (Optional) Configure the provider for management through account provider. This block consists of the following fields:
  * `workspace_id` - (Required) Workspace ID which the resource belongs to. This workspace must be part of the account which the provider is configured with.

## Import

This resource can be imported by predefined name `global`:

```hcl
import {
  to = databricks_default_namespace_setting.this
  id = "global"
}
```

Alternatively, when using `terraform` version 1.4 or earlier, import using the `terraform import` command:

```bash
terraform import databricks_default_namespace_setting.this global
```
