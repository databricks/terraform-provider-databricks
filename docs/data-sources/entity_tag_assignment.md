---
subcategory: "Unity Catalog"
---
# databricks_entity_tag_assignment Data Source
[![GA](https://img.shields.io/badge/Release_Stage-GA-green)](https://docs.databricks.com/aws/en/release-notes/release-types)

[API Documentation](https://docs.databricks.com/api/workspace/entitytagassignments)

This data source allows you to get information about a tag assignment for a specific entity using the entity type, entity name, and tag key.

## Example Usage
### Get environment tag from a catalog

```hcl
data "databricks_entity_tag_assignment" "catalog_tag" {
  entity_type = "catalogs"
  entity_name = "production_catalog"
  tag_key     = "environment"
}

data "databricks_entity_tag_assignment" "schema_tag" {
  entity_type = "schemas"
  entity_name = "production_catalog.analytics_data"
  tag_key     = "cost_center"
}

data "databricks_entity_tag_assignment" "table_tag" {
  entity_type = "tables"
  entity_name = "production_catalog.sales_data.customer_orders"
  tag_key     = "owner"
}

data "databricks_entity_tag_assignment" "column_tag" {
  entity_type = "columns"
  entity_name = "production_catalog.customer_data.users.email_address"
  tag_key     = "pii_classification"
}

data "databricks_entity_tag_assignment" "volume_tag" {
  entity_type = "volumes"
  entity_name = "production_catalog.raw_data.landing_zone"
  tag_key     = "purpose"
}
```

## Arguments
The following arguments are supported:
* `entity_name` (string, required) - The fully qualified name of the entity to which the tag is assigned
* `entity_type` (string, required) - The type of the entity to which the tag is assigned. Canonical values are
  plural, kebab-case strings, e.g. "catalogs", "schemas", "tables",
  "volumes", "model-versions", "model-services", "mcp-services"
* `tag_key` (string, required) - The key of the tag
* `provider_config` (ProviderConfig, optional) - Configure the provider for management through account provider.

### ProviderConfig
* `workspace_id` (string,optional) - Workspace ID which the resource belongs to. This workspace must be part of the account which the provider is configured with.

## Attributes
The following attributes are exported:
* `entity_name` (string) - The fully qualified name of the entity to which the tag is assigned
* `entity_type` (string) - The type of the entity to which the tag is assigned. Canonical values are
  plural, kebab-case strings, e.g. "catalogs", "schemas", "tables",
  "volumes", "model-versions", "model-services", "mcp-services"
* `source_type` (string) - The source type of the tag assignment, e.g., user-assigned or system-assigned. Possible values are: `TAG_ASSIGNMENT_SOURCE_TYPE_SYSTEM_DATA_CLASSIFICATION`
* `tag_key` (string) - The key of the tag
* `tag_value` (string) - The value of the tag
* `update_time` (string) - The timestamp when the tag assignment was last updated
* `updated_by` (string) - The user or principal who updated the tag assignment