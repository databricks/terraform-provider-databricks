---
subcategory: "Agent Bricks"
---
# databricks_supervisor_agent_tool Resource
[![Public Beta](https://img.shields.io/badge/Release_Stage-Public_Beta-orange)](https://docs.databricks.com/aws/en/release-notes/release-types)

[API Documentation](https://docs.databricks.com/api/workspace/supervisoragents)



## Example Usage


## Arguments
The following arguments are supported:
* `parent` (string, required) - Parent resource where this tool will be created.
  Format: supervisor-agents/{supervisor_agent_id}
* `tool_id` (string, required) - The ID of the tool. It is the last segment of `name`
* `tool_type` (string, required) - The type of tool to attach. It must match the spec field that is set in the same request:
  "genie_space", "knowledge_assistant", "uc_function", "uc_connection", "app", or "volume"
* `app` (App, optional)
* `description` (string, optional) - A description of what the tool does. It is shown to users of the Supervisor Agent
* `genie_space` (GenieSpace, optional)
* `knowledge_assistant` (KnowledgeAssistant, optional)
* `uc_connection` (UcConnection, optional)
* `uc_function` (UcFunction, optional)
* `volume` (Volume, optional)
* `provider_config` (ProviderConfig, optional) - Configure the provider for management through account provider.

### ProviderConfig
* `workspace_id` (string,optional) - Workspace ID which the resource belongs to. This workspace must be part of the account which the provider is configured with.

### App
* `name` (string, required) - The name of the Databricks app

### GenieSpace
* `id` (string, required, deprecated) - Deprecated: The ID of the Genie space to attach

### KnowledgeAssistant
* `knowledge_assistant_id` (string, required) - The ID of the knowledge assistant
* `serving_endpoint_name` (string, optional, deprecated) - Deprecated: use knowledge_assistant_id instead

### UcConnection
* `name` (string, required) - The name of the Unity Catalog connection

### UcFunction
* `name` (string, required) - The full name of the Unity Catalog function, in the format catalog.schema.function_name

### Volume
* `name` (string, required) - The full name of the Unity Catalog volume, in the format catalog.schema.volume_name

## Attributes
In addition to the above arguments, the following attributes are exported:
* `id` (string, deprecated) - Deprecated: Use tool_id instead
* `name` (string) - The resource name of the Tool.
  Format: supervisor-agents/{supervisor_agent_id}/tools/{tool_id}
  The server builds the name from the parent agent and the tool ID

## Import
As of Terraform v1.5, resources can be imported through configuration.
```hcl
import {
  id = "name"
  to = databricks_supervisor_agent_tool.this
}
```

If you are using an older version of Terraform, import the resource using the `terraform import` command as follows:
```sh
terraform import databricks_supervisor_agent_tool.this "name"
```

When using an account-level provider, Terraform does not pass `provider_config` to the provider during import, so pass the workspace ID in the resource identity instead of `id`. This requires Terraform 1.12 or later, and does not work with the `terraform import` command. Set the same workspace ID in the resource's `provider_config`. If the two differ, Terraform plans to replace the imported resource:
```hcl
import {
  to = databricks_supervisor_agent_tool.this
  identity = {
    id           = "name"
    workspace_id = "<workspace-id>"
  }
}

resource "databricks_supervisor_agent_tool" "this" {
  # ...
  provider_config = {
    workspace_id = "<workspace-id>"
  }
}
```