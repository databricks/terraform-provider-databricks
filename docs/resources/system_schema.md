---
subcategory: "Unity Catalog"
---
# databricks_system_schema Resource

[API Documentation](https://docs.databricks.com/api/workspace/systemschemas)

Manages system tables enablement. System tables are a Databricks-hosted analytical store of your account's operational data. System tables can be used for historical observability across your account. System tables must be enabled by an account admin.

-> This resource needs a workspace-level provider, or an account-level provider with `provider_config.workspace_id` or the provider's `workspace_id` set.

-> Certain system schemas (such as `billing`) may be auto-enabled once GA and should not be manually declared in Terraform configurations.  Certain schemas can't also be disabled completely.

## Example Usage

Enable the system schema `access`

```hcl
resource "databricks_system_schema" "this" {
  schema = "access"
}
```

## Argument Reference

The following arguments are available:

* `schema` - (Required) name of the system schema.
* `provider_config` - (Optional) Configure the provider for management through account provider. This block consists of the following fields:
  * `workspace_id` - (Required) Workspace ID which the resource belongs to. This workspace must be part of the account which the provider is configured with.

## Attribute Reference

In addition to all arguments above, the following attributes are exported:

* `id` - the ID of system schema in form of `metastore_id|schema_name`.
* `state` - The current state of enablement for the system schema.
* `full_name` - the full name of the system schema, in form of `system.<schema>`.

## Import

This resource can be imported by the metastore id and schema name:

```hcl
import {
  to = databricks_system_schema.this
  id = "<metastore_id>|<schema_name>"
}
```

Alternatively, when using `terraform` version 1.4 or earlier, import using the `terraform import` command:

```bash
terraform import databricks_system_schema.this '<metastore_id>|<schema_name>'
```
