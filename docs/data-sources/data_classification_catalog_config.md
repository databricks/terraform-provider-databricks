---
subcategory: "Data Classification"
---
# databricks_data_classification_catalog_config Data Source
[![GA](https://img.shields.io/badge/Release_Stage-GA-green)](https://docs.databricks.com/aws/en/release-notes/release-types)

[API Documentation](https://docs.databricks.com/api/workspace/dataclassification)

This data source can be used to fetch the Data Classification configuration for a Unity Catalog catalog.

To read the Data Classification configuration, you must have browse permissions on the catalog.

-> **Note** This data source can only be used with a workspace-level provider.

-> **Note** The `auto_tag_configs` attribute is in [Public Preview](https://docs.databricks.com/release-notes/release-types.html). All other attributes of this data source are generally available.


## Example Usage
To get the Data Classification configuration for a catalog:

```hcl
data "databricks_catalog" "prod" {
  name = "prod_catalog"
}

data "databricks_data_classification_catalog_config" "prod_config" {
  name = "catalogs/${data.databricks_catalog.prod.name}/config"
}

# Use the fetched configuration
output "included_schemas" {
  value = data.databricks_data_classification_catalog_config.prod_config.included_schemas
}
```


## Arguments
The following arguments are supported:
* `name` (string, required) - Resource name in the format: catalogs/{catalog_name}/config
* `provider_config` (ProviderConfig, optional) - Configure the provider for management through account provider.

### ProviderConfig
* `workspace_id` (string,optional) - Workspace ID which the resource belongs to. This workspace must be part of the account which the provider is configured with.

## Attributes
The following attributes are exported:
* `auto_tag_configs` (list of AutoTaggingConfig) - Auto-tagging configurations that apply to this catalog. Each entry overrides the
  metastore-level auto-tagging setting for its classification tag; tags without an entry
  inherit the metastore-level setting
* `excluded_schemas` (CatalogConfigSchemaNames) - Schemas to exclude from the scan, each named relative to the parent catalog.
  If specified, all schemas except the specified ones will be scanned, including schemas
  created later.
  Mutually exclusive with `included_schemas`: only one may be set per request.
  If neither `included_schemas` nor `excluded_schemas` is set, all schemas are scanned
* `included_schemas` (CatalogConfigSchemaNames) - Schemas to include in the scan, each named relative to the parent catalog.
  If specified, only listed schemas will be scanned. Schemas created later are not scanned
  until you add them to the list.
  Mutually exclusive with `excluded_schemas`: only one may be set per request.
  If neither `included_schemas` nor `excluded_schemas` is set, all schemas are scanned
* `name` (string) - Resource name in the format: catalogs/{catalog_name}/config

### AutoTaggingConfig
* `auto_tagging_mode` (string) - Whether auto-tagging is enabled or disabled for this classification tag. Possible values are: `AUTO_TAGGING_DISABLED`, `AUTO_TAGGING_ENABLED`
* `classification_tag` (string) - The tag key that auto-tagging applies. A built-in class uses its system tag (e.g.,
  "class.name", "class.location") unless its classifier sets another key; a custom class uses a
  governance tag key. The built-in tags are listed at
  https://docs.databricks.com/aws/en/data-governance/unity-catalog/data-classification-tags

### CatalogConfigSchemaNames
* `names` (list of string) - Schema names, each relative to the parent catalog. Must not be empty