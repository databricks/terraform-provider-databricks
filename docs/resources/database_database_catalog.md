---
subcategory: "Database Instances"
---
# databricks_database_database_catalog Resource
[![Private Preview](https://img.shields.io/badge/Release_Stage-Private_Preview-blueviolet)](https://docs.databricks.com/aws/en/release-notes/release-types)

[API Documentation](https://docs.databricks.com/api/workspace/database)

Database Catalogs are databases inside a Lakebase Database Instance which are synced into a Postgres Catalog inside Unity Catalog.

For new workloads, Databricks recommends the `databricks_postgres_catalog` resource.

### Use Cases

Database Catalogs can be used to achieve governance of Postgres databases in Unity Catalog. It also allows access to underlying data via REST APIs and Feature Stores.

### Permissions

Users with CAN_USE permission on a Database Instance can create Database Catalogs.

## Example Usage
### Example

This example creates a Database Catalog based on an existing database in the Database Instance
```hcl
resource "databricks_database_database_catalog" "this" {
  name = "my_registered_catalog"
  database_instance_name = "my-database-instance"
  database_name = "databricks_postgres"
}
```

This example creates a Database Catalog along with a new database inside an existing Database Instance
```hcl
resource "databricks_database_database_catalog" "this" {
  name = "my_registered_catalog"
  database_instance_name = "my-database-instance"
  database_name = "new_registered_catalog_database"
  create_database_if_not_exists = true
}
```

This example creates a DatabaseInstance and then a Database Catalog inside it
```hcl
resource "databricks_database_instance" "instance" {
  name = "my-database-instance"
  capacity = "CU_1"
}

resource "databricks_database_database_catalog" "catalog" {
  name = "my_registered_catalog"
  database_instance_name = databricks_database_instance.instance.name
  database_name = "new_registered_catalog_database"
  create_database_if_not_exists = true
}
```

## Arguments
The following arguments are supported:
* `database_instance_name` (string, required) - The name of the DatabaseInstance housing the database
* `database_name` (string, required) - The name of the Postgres database in the instance that the catalog registers. The database must
  already exist unless create_database_if_not_exists is true. The system databases postgres,
  databricks_system, template0 and template1 cannot be registered
* `name` (string, required) - The name of the catalog in Unity Catalog
* `create_database_if_not_exists` (boolean, optional) - If true, the database named in database_name is created in the instance when it does not already
  exist, with the calling user as its owner. Defaults to false
* `provider_config` (ProviderConfig, optional) - Configure the provider for management through account provider.

### ProviderConfig
* `workspace_id` (string,optional) - Workspace ID which the resource belongs to. This workspace must be part of the account which the provider is configured with.

## Attributes
In addition to the above arguments, the following attributes are exported:
* `uid` (string) - An immutable UUID identifier for the catalog, assigned when the catalog is created

## Import
As of Terraform v1.5, resources can be imported through configuration.
```hcl
import {
  id = "name"
  to = databricks_database_database_catalog.this
}
```

If you are using an older version of Terraform, import the resource using the `terraform import` command as follows:
```sh
terraform import databricks_database_database_catalog.this "name"
```

When using an account-level provider, Terraform does not pass `provider_config` to the provider during import, so pass the workspace ID in the resource identity instead of `id`. This requires Terraform 1.12 or later, and does not work with the `terraform import` command. Set the same workspace ID in the resource's `provider_config`. If the two differ, Terraform plans to replace the imported resource:
```hcl
import {
  to = databricks_database_database_catalog.this
  identity = {
    id           = "name"
    workspace_id = "<workspace-id>"
  }
}

resource "databricks_database_database_catalog" "this" {
  # ...
  provider_config = {
    workspace_id = "<workspace-id>"
  }
}
```