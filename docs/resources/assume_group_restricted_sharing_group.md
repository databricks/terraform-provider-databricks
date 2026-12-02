---
subcategory: "Identity and Access Management"
---
# databricks_assume_group_restricted_sharing_group Resource
[![Public Beta](https://img.shields.io/badge/Release_Stage-Public_Beta-orange)](https://docs.databricks.com/aws/en/release-notes/release-types)

[API Documentation](https://docs.databricks.com/api/workspace/assumegroup)

Restricts sharing for a group by adding it to the workspace's restrict sharing list. The group must belong to the caller's account. A user or service principal acting as the group, or as a group nested under it, can't share workspace assets owned by that group, even with Can Manage permission on the asset. Users and service principals acting as their own identities aren't affected, even if they're members of the group. Privileges on Unity Catalog objects don't change.

The resource doesn't create or delete the group. System groups such as `account users`, `admins`, `users` and `account admins` can't be restricted. By default, a workspace can have up to 100 restricted sharing groups. Changing `restricted_sharing_group_id` replaces the resource.

-> **Note** This resource can only be used with a workspace-level provider, and the caller must be a workspace admin.


## Example Usage
Restricting sharing for an existing account group by its numeric id:

```hcl
resource "databricks_assume_group_restricted_sharing_group" "contractors" {
  restricted_sharing_group_id = "123"
}
```


## Arguments
The following arguments are supported:
* `restricted_sharing_group_id` (string, required) - The numeric id of the restricted group. The group must belong to the
  caller's account and can't be a system group
* `provider_config` (ProviderConfig, optional) - Configure the provider for management through account provider.

### ProviderConfig
* `workspace_id` (string,optional) - Workspace ID which the resource belongs to. This workspace must be part of the account which the provider is configured with.

## Attributes
In addition to the above arguments, the following attributes are exported:
* `group_display_name` (string) - The display name of the restricted group
* `name` (string) - The resource name of the restricted sharing group.
  Format: `restricted-sharing-groups/{restricted_sharing_group_id}`
  Example: `restricted-sharing-groups/123`

## Import
As of Terraform v1.5, resources can be imported through configuration.
```hcl
import {
  id = "name"
  to = databricks_assume_group_restricted_sharing_group.this
}
```

If you are using an older version of Terraform, import the resource using the `terraform import` command as follows:
```sh
terraform import databricks_assume_group_restricted_sharing_group.this "name"
```

When using an account-level provider, Terraform does not pass `provider_config` to the provider during import, so pass the workspace ID in the resource identity instead of `id`. This requires Terraform 1.12 or later, and does not work with the `terraform import` command. Set the same workspace ID in the resource's `provider_config`. If the two differ, Terraform plans to replace the imported resource:
```hcl
import {
  to = databricks_assume_group_restricted_sharing_group.this
  identity = {
    id           = "name"
    workspace_id = "<workspace-id>"
  }
}

resource "databricks_assume_group_restricted_sharing_group" "this" {
  # ...
  provider_config = {
    workspace_id = "<workspace-id>"
  }
}
```