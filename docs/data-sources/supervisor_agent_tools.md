---
subcategory: "Agent Bricks"
---
# databricks_supervisor_agent_tools Data Source
[![Public Beta](https://img.shields.io/badge/Release_Stage-Public_Beta-orange)](https://docs.databricks.com/aws/en/release-notes/release-types)

[API Documentation](https://docs.databricks.com/api/workspace/supervisoragents)



## Example Usage


## Arguments
The following arguments are supported:
* `parent` (string, required) - Parent resource to list from.
  Format: supervisor-agents/{supervisor_agent_id}
* `page_size` (integer, optional) - The maximum number of tools to return.
  If unspecified, at most 100 tools will be returned.
  The maximum value is 100; values above 100 will be coerced to 100
* `provider_config` (ProviderConfig, optional) - Configure the provider for management through account provider.

### ProviderConfig
* `workspace_id` (string,optional) - Workspace ID which the resource belongs to. This workspace must be part of the account which the provider is configured with.


## Attributes
This data source exports a single attribute, `tools`. It is a list of resources, each with the following attributes:
* `app` (App)
* `description` (string) - A description of what the tool does. It is shown to users of the Supervisor Agent
* `genie_space` (GenieSpace)
* `id` (string, deprecated) - Deprecated: Use tool_id instead
* `knowledge_assistant` (KnowledgeAssistant)
* `name` (string) - The resource name of the Tool.
  Format: supervisor-agents/{supervisor_agent_id}/tools/{tool_id}
  The server builds the name from the parent agent and the tool ID
* `tool_id` (string) - The ID of the tool. It is the last segment of `name`
* `tool_type` (string) - The type of tool to attach. It must match the spec field that is set in the same request:
  "genie_space", "knowledge_assistant", "uc_function", "uc_connection", "app", or "volume"
* `uc_connection` (UcConnection)
* `uc_function` (UcFunction)
* `volume` (Volume)

### App
* `name` (string) - The name of the Databricks app

### GenieSpace
* `id` (string, deprecated) - Deprecated: The ID of the Genie space to attach

### KnowledgeAssistant
* `knowledge_assistant_id` (string) - The ID of the knowledge assistant
* `serving_endpoint_name` (string, deprecated) - Deprecated: use knowledge_assistant_id instead

### UcConnection
* `name` (string) - The name of the Unity Catalog connection

### UcFunction
* `name` (string) - The full name of the Unity Catalog function, in the format catalog.schema.function_name

### Volume
* `name` (string) - The full name of the Unity Catalog volume, in the format catalog.schema.volume_name