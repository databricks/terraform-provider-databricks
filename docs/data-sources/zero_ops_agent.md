---
subcategory: "AI/BI"
---
# databricks_zero_ops_agent Data Source
[![Public Beta](https://img.shields.io/badge/Release_Stage-Public_Beta-orange)](https://docs.databricks.com/aws/en/release-notes/release-types)

[API Documentation](https://docs.databricks.com/api/workspace/zeroops)

Reads the configuration of a Genie ZeroOps Agent by its resource name.
The caller must have the `CAN_VIEW` permission level or higher on the agent.


## Example Usage
Read an existing agent:

```hcl
data "databricks_zero_ops_agent" "example" {
  name = "agents/11111111-1111-4111-8111-111111111111"
}
```


## Arguments
The following arguments are supported:
* `name` (string, required) - The agent's immutable resource name, in the format `agents/{zero_ops_agent_id}`.
  Ignored when creating an agent; identifies the agent when updating it
* `provider_config` (ProviderConfig, optional) - Configure the provider for management through account provider.

### ProviderConfig
* `workspace_id` (string,optional) - Workspace ID which the resource belongs to. This workspace must be part of the account which the provider is configured with.

## Attributes
The following attributes are exported:
* `automatic_maintenance` (ZeroOpsAgentAutomaticMaintenance) - Configures automatic maintenance. This field must be explicitly set.
  
  Automatic maintenance is coming soon. `BASIC_RETRY_ONLY` will not trigger retries yet
* `create_time` (string) - Time the agent was created, in UTC
* `custom_instructions_path` (string) - Path to a workspace file containing custom instructions for the agent.
  
  Custom instructions may contain guidance for the agent, such as
  "Treat failures in development jobs as low priority."
  
  Paths must start with `/Workspace/`, for example, `/Workspace/Shared/zero_ops`.
  Backslashes and `.` or `..` path segments are not supported
* `description` (string) - User-provided description of the agent, at most 1,024 Unicode characters.
  May be empty
* `display_name` (string) - User-provided display name for the agent, between 1 and 63 Unicode characters.
  Must not be blank. Does not need to be unique. May be unset on existing agents
* `name` (string) - The agent's immutable resource name, in the format `agents/{zero_ops_agent_id}`.
  Ignored when creating an agent; identifies the agent when updating it
* `pause_status` (string) - Controls whether the agent investigates new issues. When unspecified, the behavior
  defaults to `UNPAUSED`. If the agent was previously unpaused, pausing it does not
  automatically disable data quality monitoring for referenced schemas. Possible values are: `PAUSED`, `UNPAUSED`
* `run_as` (ExecutionIdentity) - The identity used to investigate issues. Create requests and update requests
  that change this field must set it to the caller or to a service principal
  for which the caller has the `CAN_USE` permission. Update requests that resend
  the unchanged identity don't require this permission.
  
  The agent can monitor assets and query data only if the `run_as` identity can access them
* `scope` (ZeroOpsAgentScope) - Rules defining which assets the agent monitors. If the scope is omitted or its
  inclusion list is empty, the agent does not monitor any assets. When determining
  the scope, all "include" rules are applied first, and then all "exclude" rules
  are applied afterwards
* `update_time` (string) - Time the agent configuration last changed, in UTC

### AllAccessibleSelector
* `resource_types` (list of string) - Asset types to select. If empty, selects every type supported by this
  selector, including types added in the future. Specify types to restrict
  selection to that set. Duplicate and unsupported values are invalid

### ExcludeAssetSelector
* `job_id` (string) - ID of a job to exclude. Supports up to 100 job exclusions per scope

### ExecutionIdentity
* `service_principal_name` (string) - Service principal application ID (UUID)
* `user_name` (string) - Workspace user's email address

### IncludeAssetSelector
* `all_accessible` (AllAccessibleSelector) - Selects assets that the agent's execution identity can access
  (for example, assets on which the identity has the `CAN_VIEW` permission level,
  or all assets if the execution identity has admin privileges).
  Supports one all-accessible selector per scope list
* `job_id` (string) - ID of a job to monitor. Supports up to 100 job selectors per scope list.
  Use other selectors, such as `tag`, to monitor more jobs
* `owner` (OwnerSelector) - Selects assets owned by the specified identity. Supports one owner selector
  per scope list
* `run_as` (RunAsSelector) - Selects assets running as this identity. Supports up to 10 run-as selectors
  per scope list
* `schema` (string) - Fully qualified name of a Unity Catalog schema whose tables the agent monitors,
  in the format `catalog.schema`. Supports up to 500 schema selectors per scope list.
  
  Newly added schemas must be accessible to the caller and have Data Quality Monitoring
  (DQM) enabled. This API does not enable DQM. Without DQM, ZeroOps cannot detect
  data quality issues in the schema
* `tag` (TagSelector) - Selects assets carrying this tag. Supports up to 10 tag selectors per
  scope list

### OwnerSelector
* `resource_types` (list of string) - Asset types to select. If empty, selects every type supported by this
  selector, including types added in the future. Specify types to restrict
  selection to that set. Duplicate and unsupported values are invalid
* `service_principal_name` (string) - Service principal application ID (UUID)
* `user_name` (string) - Workspace user's email address, at most 320 characters

### RunAsSelector
* `resource_types` (list of string) - Asset types to select. If empty, selects every type supported by this
  selector, including types added in the future. Specify types to restrict
  selection to that set. Duplicate and unsupported values are rejected
* `service_principal_name` (string) - Service principal application ID (UUID)
* `user_name` (string) - Workspace user's email address, at most 320 characters

### TagSelector
* `key` (string) - Specifies the tag key, which must contain 1-127 characters
* `resource_types` (list of string) - Asset types to select. If empty, selects every type supported by this
  selector, including types added in the future. Specify types to restrict
  selection to that set. Duplicate and unsupported values are rejected
* `value` (string) - Specifies the tag value, which can contain at most 256 characters. If the value
  is unset or empty, the selector matches any value for the specified key

### ZeroOpsAgentAutomaticMaintenance
* `mode` (string) - Controls which maintenance actions the agent may take automatically.
  This field must be explicitly set.
  
  Automatic maintenance is coming soon. `BASIC_RETRY_ONLY` will not trigger retries yet. Possible values are: `BASIC_RETRY_ONLY`, `NO_AUTOMATIC_MAINTENANCE`

### ZeroOpsAgentScope
* `exclude` (list of ExcludeAssetSelector) - Assets to exclude by ID, even if an inclusion rule matches
* `include` (list of IncludeAssetSelector) - Rules that select assets to monitor. An asset can match any rule in this
  list; an empty list selects no assets