---
subcategory: "Lakewatch"
---
# databricks_lakewatch_common_config Resource
[![Public Beta](https://img.shields.io/badge/Release_Stage-Public_Beta-orange)](https://docs.databricks.com/aws/en/release-notes/release-types)

[API Documentation](https://docs.databricks.com/api/workspace/lakewatch)



## Example Usage


## Arguments
The following arguments are supported:
* `parent` (string, required) - The resource name of the parent
* `per_resource_permissions_enabled` (boolean, optional) - Whether users may grant permissions on individual resources rather than
  only at the Folder level
* `provider_config` (ProviderConfig, optional) - Configure the provider for management through account provider.

### ProviderConfig
* `workspace_id` (string,optional) - Workspace ID which the resource belongs to. This workspace must be part of the account which the provider is configured with.

### Principal
* `display_name` (string, optional) - Display name (user or SP name)
* `email` (string, optional) - Email (regular users only)
* `id` (string, optional) - User / service-principal ID
* `principal_type` (string, optional) - Whether this principal is a regular user, service principal, or system principal. Possible values are: `REGULAR_USER`, `SERVICE_PRINCIPAL`, `SYSTEM_USER`

## Attributes
In addition to the above arguments, the following attributes are exported:
* `etag` (string) - Opaque entity tag for optimistic concurrency. Returned on every read;
  pass it back as the Update request's `etag` to make the update
  conditional on the resource being unchanged
* `name` (string)
* `update_time` (string)
* `updated_by` (Principal)
* `version` (integer) - Monotonic version, bumped on each update. Informational; use `etag` for
  optimistic concurrency

## Destroy
Destroying this resource removes it from the Terraform state and leaves its configuration unchanged in Databricks.

## Import
As of Terraform v1.5, resources can be imported through configuration.
```hcl
import {
  id = "name"
  to = databricks_lakewatch_common_config.this
}
```

If you are using an older version of Terraform, import the resource using the `terraform import` command as follows:
```sh
terraform import databricks_lakewatch_common_config.this "name"
```

When using an account-level provider, Terraform does not pass `provider_config` to the provider during import, so pass the workspace ID in the resource identity instead of `id`. This requires Terraform 1.12 or later, and does not work with the `terraform import` command. Set the same workspace ID in the resource's `provider_config`. If the two differ, Terraform plans to replace the imported resource:
```hcl
import {
  to = databricks_lakewatch_common_config.this
  identity = {
    id           = "name"
    workspace_id = "<workspace-id>"
  }
}

resource "databricks_lakewatch_common_config" "this" {
  # ...
  provider_config = {
    workspace_id = "<workspace-id>"
  }
}
```