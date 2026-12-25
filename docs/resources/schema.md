---
subcategory: "Unity Catalog"
---
# databricks_schema Resource

[API Documentation](https://docs.databricks.com/api/workspace/schemas)

Within a metastore, Unity Catalog provides a 3-level namespace for organizing data: Catalogs, Databases (also called Schemas), and Tables / Views.

-> This resource needs a workspace-level provider, or an account-level provider with `provider_config.workspace_id` or the provider's `workspace_id` set.

A `databricks_schema` is contained within [databricks_catalog](catalog.md) and can contain tables & views.

## Example Usage

```hcl
resource "databricks_catalog" "sandbox" {
  name    = "sandbox"
  comment = "this catalog is managed by terraform"
  properties = {
    purpose = "testing"
  }
}

resource "databricks_schema" "things" {
  catalog_name = databricks_catalog.sandbox.id
  name         = "things"
  comment      = "this database is managed by terraform"
  properties = {
    kind = "various"
  }
}
```

## Argument Reference

The following arguments are required:

* `name` - Name of Schema relative to parent catalog. Change forces creation of a new resource.
* `catalog_name` - Name of parent catalog. Change forces creation of a new resource.
* `storage_root` - (Optional) Managed location of the schema. Location in cloud storage where data for managed tables will be stored.  If the URL contains special characters, such as space, `&`, etc., they should be percent-encoded (space -> `%20`, etc.). If not specified, the location will default to the catalog root location. Change forces creation of a new resource.
* `owner` - (Optional) Username/groupname/sp application_id of the schema owner.
* `comment` - (Optional) User-supplied free-form text.
* `properties` - (Optional) Extensible Schema properties.
* `enable_predictive_optimization` - (Optional) Whether predictive optimization should be enabled for this object and objects under it. Can be `ENABLE`, `DISABLE` or `INHERIT`
* `force_destroy` - (Optional) Delete schema regardless of its contents.
* `secret_storage` - (Optional) Configuration for secrets stored in this schema. The block contains:
  * `storage_type` - (Required) `STORAGE_TYPE_MANAGED` for Databricks-managed secrets or `STORAGE_TYPE_EXTERNAL` for secrets imported through a secret-manager connection.
  * `connection_name` - Required for external storage and omitted for managed storage. The name of an existing AWS Secrets Manager, Azure Key Vault, or Google Cloud Secret Manager connection.
* `provider_config` - (Optional) Configure the provider for management through account provider. This block consists of the following fields:
  * `workspace_id` - (Required) Workspace ID which the resource belongs to. This workspace must be part of the account which the provider is configured with.

Omitting `secret_storage` on create or removing a previously configured block selects the Databricks-managed default. Removing an external storage block disconnects the schema from its external secret manager. Imported secrets become unavailable through the schema. Their values remain in the external secret manager.

A schema must contain no secrets before switching from managed to external storage. If a connection is renamed, Terraform plans to restore the configured name. Update the configuration to follow the rename. If another connection takes the old name, applying the plan can bind the schema to that connection.

For example, to import secrets through an existing secret-manager connection:

```hcl
resource "databricks_schema" "secrets" {
  catalog_name = databricks_catalog.sandbox.name
  name         = "application_secrets"

  secret_storage {
    storage_type    = "STORAGE_TYPE_EXTERNAL"
    connection_name = databricks_connection.secret_manager.name
  }
}
```

## Attribute Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of this schema in form of `<catalog_name>.<name>`.
* `schema_id` - The unique identifier of the schema.

## Import

This resource can be imported by its full name:

```hcl
import {
  to = databricks_schema.this
  id = "<catalog_name>.<name>"
}
```

Alternatively, when using `terraform` version 1.4 or earlier, import using the `terraform import` command:

```bash
terraform import databricks_schema.this "<catalog_name>.<name>"
```

## Related Resources

The following resources are used in the same context:

* [databricks_tables](../data-sources/tables.md) data to list tables within Unity Catalog.
* [databricks_schemas](../data-sources/schemas.md) data to list schemas within Unity Catalog.
* [databricks_catalogs](../data-sources/catalogs.md) data to list catalogs within Unity Catalog.
