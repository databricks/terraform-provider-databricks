---
subcategory: "Identity and Access Management"
---
# databricks_assume_group_restricted_sharing_groups Data Source
[![Public Beta](https://img.shields.io/badge/Release_Stage-Public_Beta-orange)](https://docs.databricks.com/aws/en/release-notes/release-types)

[API Documentation](https://docs.databricks.com/api/workspace/assumegroup)

This data source can be used to list all restricted sharing groups in the workspace. Only groups that still belong to the caller's account are returned.

The following resources are often used in the same context:

* [databricks_assume_group_restricted_sharing_group](../resources/assume_group_restricted_sharing_group.md) to restrict sharing for a group.

-> **Note** This data source can only be used with a workspace-level provider, and the caller must be a workspace admin.


## Example Usage
Listing the display names of all restricted sharing groups:

```hcl
data "databricks_assume_group_restricted_sharing_groups" "all" {}

output "restricted_group_names" {
  value = [for g in data.databricks_assume_group_restricted_sharing_groups.all.restricted_sharing_groups : g.group_display_name]
}
```


## Arguments
The following arguments are supported:
* `page_size` (integer, optional) - The maximum number of groups to return. The service may return fewer.
  If unspecified or 0, at most 100 groups are returned. Values above 100 are
  coerced to 100. Negative values are rejected
* `provider_config` (ProviderConfig, optional) - Configure the provider for management through account provider.

### ProviderConfig
* `workspace_id` (string,optional) - Workspace ID which the resource belongs to. This workspace must be part of the account which the provider is configured with.


## Attributes
This data source exports a single attribute, `restricted_sharing_groups`. It is a list of resources, each with the following attributes:
* `group_display_name` (string) - The display name of the restricted group
* `name` (string) - The resource name of the restricted sharing group.
  Format: `restricted-sharing-groups/{restricted_sharing_group_id}`
  Example: `restricted-sharing-groups/123`
* `restricted_sharing_group_id` (string) - The numeric id of the restricted group. The group must belong to the
  caller's account and can't be a system group