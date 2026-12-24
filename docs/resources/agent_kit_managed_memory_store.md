---
subcategory: "Agent Bricks"
---
# databricks_agent_kit_managed_memory_store Resource
[![Public Beta](https://img.shields.io/badge/Release_Stage-Public_Beta-orange)](https://docs.databricks.com/aws/en/release-notes/release-types)

[API Documentation](https://docs.databricks.com/api/workspace/agentkit)



## Example Usage


## Arguments
The following arguments are supported:
* `managed_memory_store_id` (string, required) - Caller-provided, workspace-unique memory store ID. It must be 3-56 characters, begin
  with a lowercase letter, contain only lowercase letters, digits, and hyphens, and end with a
  letter or digit. It becomes the last segment of the store's `name` and cannot be changed
  after creation
* `description` (string, optional) - Human-readable description of the memory store
* `display_name` (string, optional, deprecated) - Deprecated compatibility alias for the caller-provided memory store ID. Canonical
  clients provide the ID through `CreateMemoryStoreRequest.managed_memory_store_id` and use
  `name` as the resource identifier
* `provider_config` (ProviderConfig, optional) - Configure the provider for management through account provider.

### ProviderConfig
* `workspace_id` (string,optional) - Workspace ID which the resource belongs to. This workspace must be part of the account which the provider is configured with.

## Attributes
In addition to the above arguments, the following attributes are exported:
* `create_time` (string) - Time when the store was created
* `creator_user_id` (string) - Workspace-local user ID of the authenticated principal that created the store. This is
  immutable server-set attribution and does not grant access; authorization is evaluated from
  the authenticated request context
* `name` (string) - Resource name in the form `memory-stores/{managed_memory_store_id}`
* `owner_user_id` (string, deprecated) - Deprecated alias for `creator_user_id`. This identifies the original creator, not a
  transferable owner. Use `creator_user_id` instead
* `storage_backend` (StorageBackend) - Service-managed storage backing this memory store
* `update_time` (string) - Time when the store was last updated
* `workspace_id` (integer) - Workspace that owns the memory store

### StorageBackend
* `backend_id` (string) - Backend-specific identifier. For Lakebase, this is the resource name of the database that
  holds the store's entries, in the form
  `projects/{project_id}/branches/{branch_id}/databases/{database_id}`
* `backend_type` (string) - Type of the storage backend. Possible values are: `STORAGE_BACKEND_TYPE_LAKEBASE`

## Import
As of Terraform v1.5, resources can be imported through configuration.
```hcl
import {
  id = "name"
  to = databricks_agent_kit_managed_memory_store.this
}
```

If you are using an older version of Terraform, import the resource using the `terraform import` command as follows:
```sh
terraform import databricks_agent_kit_managed_memory_store.this "name"
```

When using an account-level provider, Terraform does not pass `provider_config` to the provider during import, so pass the workspace ID in the resource identity instead of `id`. This requires Terraform 1.12 or later, and does not work with the `terraform import` command. Set the same workspace ID in the resource's `provider_config`. If the two differ, Terraform plans to replace the imported resource:
```hcl
import {
  to = databricks_agent_kit_managed_memory_store.this
  identity = {
    id           = "name"
    workspace_id = "<workspace-id>"
  }
}

resource "databricks_agent_kit_managed_memory_store" "this" {
  # ...
  provider_config = {
    workspace_id = "<workspace-id>"
  }
}
```