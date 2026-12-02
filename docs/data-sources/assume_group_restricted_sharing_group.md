---
subcategory: "Identity and Access Management"
---
# databricks_assume_group_restricted_sharing_group Data Source
[![Public Beta](https://img.shields.io/badge/Release_Stage-Public_Beta-orange)](https://docs.databricks.com/aws/en/release-notes/release-types)

[API Documentation](https://docs.databricks.com/api/workspace/assumegroup)

This data source can be used to get a single restricted sharing group by its resource name. It fails if the group isn't restricted in the workspace or no longer belongs to the caller's account.

The following resources are often used in the same context:

* [databricks_assume_group_restricted_sharing_group](../resources/assume_group_restricted_sharing_group.md) to restrict sharing for a group.

-> **Note** This data source can only be used with a workspace-level provider, and the caller must be a workspace admin.


## Example Usage
Referring to a restricted sharing group by its resource name:

```hcl
data "databricks_assume_group_restricted_sharing_group" "contractors" {
  name = "restricted-sharing-groups/123"
}
```


## Arguments
The following arguments are supported:
* `name` (string, required) - The resource name of the restricted sharing group.
  Format: `restricted-sharing-groups/{restricted_sharing_group_id}`
  Example: `restricted-sharing-groups/123`
* `provider_config` (ProviderConfig, optional) - Configure the provider for management through account provider.

### ProviderConfig
* `workspace_id` (string,optional) - Workspace ID which the resource belongs to. This workspace must be part of the account which the provider is configured with.

## Attributes
The following attributes are exported:
* `group_display_name` (string) - The display name of the restricted group
* `name` (string) - The resource name of the restricted sharing group.
  Format: `restricted-sharing-groups/{restricted_sharing_group_id}`
  Example: `restricted-sharing-groups/123`
* `restricted_sharing_group_id` (string) - The numeric id of the restricted group. The group must belong to the
  caller's account and can't be a system group