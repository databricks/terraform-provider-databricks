---
subcategory: "Unity Catalog"
---
# databricks_entity_tag_assignment Resource
[![GA](https://img.shields.io/badge/Release_Stage-GA-green)](https://docs.databricks.com/aws/en/release-notes/release-types)

[API Documentation](https://docs.databricks.com/api/workspace/entitytagassignments)

This resource allows you to create, update, list, and delete tag assignments on Unity Catalog entities.

## Example Usage
### Basic tag assignment to a catalog

```hcl
resource "databricks_entity_tag_assignment" "catalog_tag" {
  entity_type = "catalogs"
  entity_name = "production_catalog"
  tag_key     = "environment"
  tag_value   = "production"
}

resource "databricks_entity_tag_assignment" "schema_tag" {
  entity_type = "schemas"
  entity_name = "production_catalog.sales_data"
  tag_key     = "owner"
  tag_value   = "sales-team"
}

resource "databricks_entity_tag_assignment" "table_tag" {
  entity_type = "tables"
  entity_name = "production_catalog.sales_data.customer_orders"
  tag_key     = "data_classification"
  tag_value   = "confidential"
}

resource "databricks_entity_tag_assignment" "column_tag" {
  entity_type = "columns"
  entity_name = "production_catalog.sales_data.customers.email_address"
  tag_key     = "pii"
  tag_value   = "email"
}

resource "databricks_entity_tag_assignment" "volume_tag" {
  entity_type = "volumes"
  entity_name = "production_catalog.raw_data.landing_zone"
  tag_key     = "purpose"
  tag_value   = "data_ingestion"
}
```

## Arguments
The following arguments are supported:
* `entity_name` (string, required) - The fully qualified name of the entity to which the tag is assigned
* `entity_type` (string, required) - The type of the entity to which the tag is assigned. Canonical values are
  plural, kebab-case strings, e.g. "catalogs", "schemas", "tables",
  "volumes", "model-versions", "model-services", "mcp-services"
* `tag_key` (string, required) - The key of the tag
* `tag_value` (string, optional) - The value of the tag
* `provider_config` (ProviderConfig, optional) - Configure the provider for management through account provider.

### ProviderConfig
* `workspace_id` (string,optional) - Workspace ID which the resource belongs to. This workspace must be part of the account which the provider is configured with.

## Attributes
In addition to the above arguments, the following attributes are exported:
* `source_type` (string) - The source type of the tag assignment, e.g., user-assigned or system-assigned. Possible values are: `TAG_ASSIGNMENT_SOURCE_TYPE_SYSTEM_DATA_CLASSIFICATION`
* `update_time` (string) - The timestamp when the tag assignment was last updated
* `updated_by` (string) - The user or principal who updated the tag assignment

## Import
As of Terraform v1.5, resources can be imported through configuration.
```hcl
import {
  id = "entity_type,entity_name,tag_key"
  to = databricks_entity_tag_assignment.this
}
```

If you are using an older version of Terraform, import the resource using the `terraform import` command as follows:
```sh
terraform import databricks_entity_tag_assignment.this "entity_type,entity_name,tag_key"
```

When using an account-level provider, Terraform does not pass `provider_config` to the provider during import, so pass the workspace ID in the resource identity instead of `id`. This requires Terraform 1.12 or later, and does not work with the `terraform import` command. Set the same workspace ID in the resource's `provider_config`. If the two differ, Terraform plans to replace the imported resource:
```hcl
import {
  to = databricks_entity_tag_assignment.this
  identity = {
    id           = "entity_type,entity_name,tag_key"
    workspace_id = "<workspace-id>"
  }
}

resource "databricks_entity_tag_assignment" "this" {
  # ...
  provider_config = {
    workspace_id = "<workspace-id>"
  }
}
```