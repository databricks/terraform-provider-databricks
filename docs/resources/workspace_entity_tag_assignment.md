---
subcategory: "Tags"
---
# databricks_workspace_entity_tag_assignment Resource
[![GA](https://img.shields.io/badge/Release_Stage-GA-green)](https://docs.databricks.com/aws/en/release-notes/release-types)

[API Documentation](https://docs.databricks.com/api/workspace/workspaceentitytagassignments)

This resource allows you to create, update, list, and delete tag assignments for workspace scoped entities.

## Example Usage
```hcl
resource "databricks_workspace_entity_tag_assignment" "notebook_tag" {
  entity_type = "notebooks"
  entity_id   = "2807324866692453"
  tag_key     = "sensitivity_level"
  tag_value   = "high"
}

resource "databricks_workspace_entity_tag_assignment" "app_tag" {
  entity_type = "apps"
  entity_id   = "myapp"
  tag_key     = "sensitivity_level"
  tag_value   = "high"
}

resource "databricks_workspace_entity_tag_assignment" "dashboard_tag" {
  entity_type = "dashboards"
  entity_id   = "2807324866692453"
  tag_key     = "sensitivity_level"
  tag_value   = "high"
}

resource "databricks_workspace_entity_tag_assignment" "geniespace_tag" {
  entity_type = "geniespaces"
  entity_id   = "2807324866692453"
  tag_key     = "sensitivity_level"
  tag_value   = "high"
}
```


## Arguments
The following arguments are supported:
* `entity_id` (string, required) - The identifier of the entity to which the tag is assigned. For apps, the entity_id is the app name
* `entity_type` (string, required) - The type of entity to which the tag is assigned. Allowed values are apps, dashboards, geniespaces, notebooks
* `tag_key` (string, required) - The key of the tag. The characters , . : / - = and leading/trailing spaces are not allowed
* `tag_value` (string, optional) - The value of the tag. If the value is omitted, the tag is assigned with its key only
* `provider_config` (ProviderConfig, optional) - Configure the provider for management through account provider.

### ProviderConfig
* `workspace_id` (string,optional) - Workspace ID which the resource belongs to. This workspace must be part of the account which the provider is configured with.



## Import
As of Terraform v1.5, resources can be imported through configuration.
```hcl
import {
  id = "entity_type,entity_id,tag_key"
  to = databricks_workspace_entity_tag_assignment.this
}
```

If you are using an older version of Terraform, import the resource using the `terraform import` command as follows:
```sh
terraform import databricks_workspace_entity_tag_assignment.this "entity_type,entity_id,tag_key"
```

When using an account-level provider, Terraform does not pass `provider_config` to the provider during import, so pass the workspace ID in the resource identity instead of `id`. This requires Terraform 1.12 or later, and does not work with the `terraform import` command. Set the same workspace ID in the resource's `provider_config`. If the two differ, Terraform plans to replace the imported resource:
```hcl
import {
  to = databricks_workspace_entity_tag_assignment.this
  identity = {
    id           = "entity_type,entity_id,tag_key"
    workspace_id = "<workspace-id>"
  }
}

resource "databricks_workspace_entity_tag_assignment" "this" {
  # ...
  provider_config = {
    workspace_id = "<workspace-id>"
  }
}
```