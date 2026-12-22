---
subcategory: "Agent Bricks"
---
# databricks_agent_kit_session Resource
[![Public Beta](https://img.shields.io/badge/Release_Stage-Public_Beta-orange)](https://docs.databricks.com/aws/en/release-notes/release-types)

[API Documentation](https://docs.databricks.com/api/workspace/agentkit)



## Example Usage


## Arguments
The following arguments are supported:
* `actor_id` (string, required) - Opaque caller-provided identifier for the application actor associated with the session.
  
  This is application data and has no Databricks authentication or authorization semantics.
  Use the same value as the Managed Memory Entry `actor_id` when storing memories associated
  with this actor. Every session must set it. A child session must use the same value as its parent
* `parent` (string, required) - Resource name of the containing session store, in the form
  `session-stores/{session_store_id}`
* `metadata` (object, optional) - Mutable caller-defined string labels
* `parent_session_id` (string, optional) - Immediate parent session ID. Set only at creation for child sessions, immutable thereafter, and
  restricted to the same store
* `provider_config` (ProviderConfig, optional) - Configure the provider for management through account provider.

### ProviderConfig
* `workspace_id` (string,optional) - Workspace ID which the resource belongs to. This workspace must be part of the account which the provider is configured with.

## Attributes
In addition to the above arguments, the following attributes are exported:
* `create_time` (string) - Time when the session was created
* `last_activity_time` (string) - Time when the session's item history was last mutated
* `name` (string) - Resource name in the form `session-stores/{session_store_id}/sessions/{session_id}`
* `root_session_id` (string) - Top-level session ID in the spawn tree. This equals `session_id` for a root or fork and is
  inherited transitively by child sessions
* `session_id` (string) - Unique session ID. The service generates a UUID unless the caller supplies
  `CreateSessionRequest.session_id`
* `update_time` (string) - Time when session resource fields last changed

## Import
As of Terraform v1.5, resources can be imported through configuration.
```hcl
import {
  id = "name"
  to = databricks_agent_kit_session.this
}
```

If you are using an older version of Terraform, import the resource using the `terraform import` command as follows:
```sh
terraform import databricks_agent_kit_session.this "name"
```

When using an account-level provider, Terraform does not pass `provider_config` to the provider during import, so pass the workspace ID in the resource identity instead of `id`. This requires Terraform 1.12 or later, and does not work with the `terraform import` command. Set the same workspace ID in the resource's `provider_config`. If the two differ, Terraform plans to replace the imported resource:
```hcl
import {
  to = databricks_agent_kit_session.this
  identity = {
    id           = "name"
    workspace_id = "<workspace-id>"
  }
}

resource "databricks_agent_kit_session" "this" {
  # ...
  provider_config = {
    workspace_id = "<workspace-id>"
  }
}
```