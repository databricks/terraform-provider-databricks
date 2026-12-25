---
subcategory: "Data Classification"
---
# databricks_data_classification_catalog_config Resource
[![GA](https://img.shields.io/badge/Release_Stage-GA-green)](https://docs.databricks.com/aws/en/release-notes/release-types)

[API Documentation](https://docs.databricks.com/api/workspace/dataclassification)

This resource allows you to manage the Data Classification configuration for Unity Catalog catalogs.

Data Classification automatically identifies and tags sensitive data (personally identifiable information, or PII) in Unity Catalog tables. Creating this resource enables Data Classification for the specified catalog, while deleting it disables Data Classification.

To manage Data Classification configuration, you must either:
1. be an owner of the catalog, OR
2. have **USE_CATALOG** and **MANAGE** permissions on the catalog

-> **Note** This resource can only be used with a workspace-level provider.

-> **Note** The `auto_tag_configs` attribute is in [Public Preview](https://docs.databricks.com/release-notes/release-types.html). All other attributes of this resource are generally available.


## Example Usage
```hcl
# Enable Data Classification for a set of schemas in a catalog
resource "databricks_data_classification_catalog_config" "example" {
  parent = "catalogs/prod_catalog"

  included_schemas = {
    names = ["sales", "marketing", "customer_data"]
  }
}

# Enable Data Classification for the entire catalog (all current and future schemas)
resource "databricks_data_classification_catalog_config" "all_schemas" {
  parent = "catalogs/staging_catalog"
}
```

To automatically tag columns detected with specific classes, set `auto_tag_configs`. This attribute is in [Public Preview](https://docs.databricks.com/release-notes/release-types.html).

```hcl
resource "databricks_data_classification_catalog_config" "auto_tagging" {
  parent = "catalogs/finance_catalog"

  auto_tag_configs = [
    {
      classification_tag = "class.credit_card"
      auto_tagging_mode  = "AUTO_TAGGING_ENABLED"
    },
    {
      classification_tag = "class.email"
      auto_tagging_mode  = "AUTO_TAGGING_ENABLED"
    }
  ]
}
```


## Arguments
The following arguments are supported:
* `parent` (string, required) - Name of the catalog to enable, in the format catalogs/{catalog_name}
* `auto_tag_configs` (list of AutoTaggingConfig, optional) - Auto-tagging configurations that apply to this catalog. Each entry overrides the
  metastore-level auto-tagging setting for its classification tag; tags without an entry
  inherit the metastore-level setting
* `excluded_schemas` (CatalogConfigSchemaNames, optional) - Schemas to exclude from the scan, each named relative to the parent catalog.
  If specified, all schemas except the specified ones will be scanned, including schemas
  created later.
  Mutually exclusive with `included_schemas`: only one may be set per request.
  If neither `included_schemas` nor `excluded_schemas` is set, all schemas are scanned
* `included_schemas` (CatalogConfigSchemaNames, optional) - Schemas to include in the scan, each named relative to the parent catalog.
  If specified, only listed schemas will be scanned. Schemas created later are not scanned
  until you add them to the list.
  Mutually exclusive with `excluded_schemas`: only one may be set per request.
  If neither `included_schemas` nor `excluded_schemas` is set, all schemas are scanned
* `provider_config` (ProviderConfig, optional) - Configure the provider for management through account provider.

### ProviderConfig
* `workspace_id` (string,optional) - Workspace ID which the resource belongs to. This workspace must be part of the account which the provider is configured with.

### AutoTaggingConfig
* `auto_tagging_mode` (string, required) - Whether auto-tagging is enabled or disabled for this classification tag. Possible values are: `AUTO_TAGGING_DISABLED`, `AUTO_TAGGING_ENABLED`
* `classification_tag` (string, required) - The tag key that auto-tagging applies. A built-in class uses its system tag (e.g.,
  "class.name", "class.location") unless its classifier sets another key; a custom class uses a
  governance tag key. The built-in tags are listed at
  https://docs.databricks.com/aws/en/data-governance/unity-catalog/data-classification-tags

### CatalogConfigSchemaNames
* `names` (list of string, required) - Schema names, each relative to the parent catalog. Must not be empty

## Attributes
In addition to the above arguments, the following attributes are exported:
* `name` (string) - Resource name in the format: catalogs/{catalog_name}/config

## Import
As of Terraform v1.5, resources can be imported through configuration.
```hcl
import {
  id = "name"
  to = databricks_data_classification_catalog_config.this
}
```

If you are using an older version of Terraform, import the resource using the `terraform import` command as follows:
```sh
terraform import databricks_data_classification_catalog_config.this "name"
```

When using an account-level provider, Terraform does not pass `provider_config` to the provider during import, so pass the workspace ID in the resource identity instead of `id`. This requires Terraform 1.12 or later, and does not work with the `terraform import` command. Set the same workspace ID in the resource's `provider_config`. If the two differ, Terraform plans to replace the imported resource:
```hcl
import {
  to = databricks_data_classification_catalog_config.this
  identity = {
    id           = "name"
    workspace_id = "<workspace-id>"
  }
}

resource "databricks_data_classification_catalog_config" "this" {
  # ...
  provider_config = {
    workspace_id = "<workspace-id>"
  }
}
```