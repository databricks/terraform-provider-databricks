---
subcategory: "AI/BI"
---
# databricks_zero_ops_agent Resource
[![Public Beta](https://img.shields.io/badge/Release_Stage-Public_Beta-orange)](https://docs.databricks.com/aws/en/release-notes/release-types)

[API Documentation](https://docs.databricks.com/api/workspace/zeroops)

Manages a Genie ZeroOps Agent in the workspace.

Set `run_as` to yourself or to a service principal for which you have `CAN_USE`
permission. The agent monitors only assets this identity can access. It applies
all `scope.include` selectors first, then all `scope.exclude` selectors.

`custom_instructions_path` is the path to a workspace file with instructions for
the agent.

You must set `automatic_maintenance.mode` when you create an agent.

- `NO_AUTOMATIC_MAINTENANCE` lets the agent investigate issues without taking
  automatic action.
- `BASIC_RETRY_ONLY` opts the agent in to automatic retries (coming soon).
  When this feature becomes available in your workspace, ZeroOps will start
  retrying eligible jobs that fail with transient errors.

When you remove an agent, its insights will no longer be available.


## Example Usage
Create an agent that monitors a job, the jobs tagged `team: data-eng`, and the tables of a
Unity Catalog schema:

```hcl
variable "run_as_service_principal_id" {
  type        = string
  description = "Application ID of a service principal for which the caller has the CAN_USE permission."
}

resource "databricks_zero_ops_agent" "example" {
  display_name = "Data engineering monitoring"
  run_as = {
    service_principal_name = var.run_as_service_principal_id
  }
  automatic_maintenance = {
    # Opt in now for automatic retries when they become available.
    mode = "BASIC_RETRY_ONLY"
  }
  scope = {
    include = [
      {
        job_id = "123456789"
      },
      {
        tag = {
          key   = "team"
          value = "data-eng"
        }
      },
      {
        schema = "main.sales"
      }
    ]
  }
}
```


## Arguments
The following arguments are supported:
* `display_name` (string, required) - User-provided display name for the agent, between 1 and 63 Unicode characters.
  Must not be blank. Does not need to be unique. May be unset on existing agents
* `automatic_maintenance` (ZeroOpsAgentAutomaticMaintenance, optional) - Configures automatic maintenance. This field must be explicitly set.
  
  Automatic maintenance is coming soon. `BASIC_RETRY_ONLY` will not trigger retries yet
* `custom_instructions_path` (string, optional) - Path to a workspace file containing custom instructions for the agent.
  
  Custom instructions may contain guidance for the agent, such as
  "Treat failures in development jobs as low priority."
  
  Paths must start with `/Workspace/`, for example, `/Workspace/Shared/zero_ops`.
  Backslashes and `.` or `..` path segments are not supported
* `description` (string, optional) - User-provided description of the agent, at most 1,024 Unicode characters.
  May be empty
* `pause_status` (string, optional) - Controls whether the agent investigates new issues. When unspecified, the behavior
  defaults to `UNPAUSED`. If the agent was previously unpaused, pausing it does not
  automatically disable data quality monitoring for referenced schemas. Possible values are: `PAUSED`, `UNPAUSED`
* `run_as` (ExecutionIdentity, optional) - The identity used to investigate issues. Create requests and update requests
  that change this field must set it to the caller or to a service principal
  for which the caller has the `CAN_USE` permission. Update requests that resend
  the unchanged identity don't require this permission.
  
  The agent can monitor assets and query data only if the `run_as` identity can access them
* `scope` (ZeroOpsAgentScope, optional) - Rules defining which assets the agent monitors. If the scope is omitted or its
  inclusion list is empty, the agent does not monitor any assets. When determining
  the scope, all "include" rules are applied first, and then all "exclude" rules
  are applied afterwards
* `zero_ops_agent_id` (string, optional) - Optional client-chosen ID: 1-63 lowercase ASCII letters, digits, or hyphens;
  for example, `daily-monitor` produces `agents/daily-monitor`.
  If you omit the ID, the server generates one. If the ID is already in use,
  the API returns either `ALREADY_EXISTS` or `RESOURCE_ALREADY_EXISTS`
* `provider_config` (ProviderConfig, optional) - Configure the provider for management through account provider.

### ProviderConfig
* `workspace_id` (string,optional) - Workspace ID which the resource belongs to. This workspace must be part of the account which the provider is configured with.

### AllAccessibleSelector
* `resource_types` (list of string, optional) - Asset types to select. If empty, selects every type supported by this
  selector, including types added in the future. Specify types to restrict
  selection to that set. Duplicate and unsupported values are invalid

### ExcludeAssetSelector
* `job_id` (string, optional) - ID of a job to exclude. Supports up to 100 job exclusions per scope

### ExecutionIdentity
* `service_principal_name` (string, optional) - Service principal application ID (UUID)
* `user_name` (string, optional) - Workspace user's email address

### IncludeAssetSelector
* `all_accessible` (AllAccessibleSelector, optional) - Selects assets that the agent's execution identity can access
  (for example, assets on which the identity has the `CAN_VIEW` permission level,
  or all assets if the execution identity has admin privileges).
  Supports one all-accessible selector per scope list
* `job_id` (string, optional) - ID of a job to monitor. Supports up to 100 job selectors per scope list.
  Use other selectors, such as `tag`, to monitor more jobs
* `owner` (OwnerSelector, optional) - Selects assets owned by the specified identity. Supports one owner selector
  per scope list
* `run_as` (RunAsSelector, optional) - Selects assets running as this identity. Supports up to 10 run-as selectors
  per scope list
* `schema` (string, optional) - Fully qualified name of a Unity Catalog schema whose tables the agent monitors,
  in the format `catalog.schema`. Supports up to 500 schema selectors per scope list.
  
  Newly added schemas must be accessible to the caller and have Data Quality Monitoring
  (DQM) enabled. This API does not enable DQM. Without DQM, ZeroOps cannot detect
  data quality issues in the schema
* `tag` (TagSelector, optional) - Selects assets carrying this tag. Supports up to 10 tag selectors per
  scope list

### OwnerSelector
* `resource_types` (list of string, optional) - Asset types to select. If empty, selects every type supported by this
  selector, including types added in the future. Specify types to restrict
  selection to that set. Duplicate and unsupported values are invalid
* `service_principal_name` (string, optional) - Service principal application ID (UUID)
* `user_name` (string, optional) - Workspace user's email address, at most 320 characters

### RunAsSelector
* `resource_types` (list of string, optional) - Asset types to select. If empty, selects every type supported by this
  selector, including types added in the future. Specify types to restrict
  selection to that set. Duplicate and unsupported values are rejected
* `service_principal_name` (string, optional) - Service principal application ID (UUID)
* `user_name` (string, optional) - Workspace user's email address, at most 320 characters

### TagSelector
* `key` (string, required) - Specifies the tag key, which must contain 1-127 characters
* `resource_types` (list of string, optional) - Asset types to select. If empty, selects every type supported by this
  selector, including types added in the future. Specify types to restrict
  selection to that set. Duplicate and unsupported values are rejected
* `value` (string, optional) - Specifies the tag value, which can contain at most 256 characters. If the value
  is unset or empty, the selector matches any value for the specified key

### ZeroOpsAgentAutomaticMaintenance
* `mode` (string, optional) - Controls which maintenance actions the agent may take automatically.
  This field must be explicitly set.
  
  Automatic maintenance is coming soon. `BASIC_RETRY_ONLY` will not trigger retries yet. Possible values are: `BASIC_RETRY_ONLY`, `NO_AUTOMATIC_MAINTENANCE`

### ZeroOpsAgentScope
* `exclude` (list of ExcludeAssetSelector, optional) - Assets to exclude by ID, even if an inclusion rule matches
* `include` (list of IncludeAssetSelector, optional) - Rules that select assets to monitor. An asset can match any rule in this
  list; an empty list selects no assets

## Attributes
In addition to the above arguments, the following attributes are exported:
* `create_time` (string) - Time the agent was created, in UTC
* `name` (string) - The agent's immutable resource name, in the format `agents/{zero_ops_agent_id}`.
  Ignored when creating an agent; identifies the agent when updating it
* `update_time` (string) - Time the agent configuration last changed, in UTC

## Import
As of Terraform v1.5, resources can be imported through configuration.
```hcl
import {
  id = "name"
  to = databricks_zero_ops_agent.this
}
```

If you are using an older version of Terraform, import the resource using the `terraform import` command as follows:
```sh
terraform import databricks_zero_ops_agent.this "name"
```

When using an account-level provider, Terraform does not pass `provider_config` to the provider during import, so pass the workspace ID in the resource identity instead of `id`. This requires Terraform 1.12 or later, and does not work with the `terraform import` command. Set the same workspace ID in the resource's `provider_config`. If the two differ, Terraform plans to replace the imported resource:
```hcl
import {
  to = databricks_zero_ops_agent.this
  identity = {
    id           = "name"
    workspace_id = "<workspace-id>"
  }
}

resource "databricks_zero_ops_agent" "this" {
  # ...
  provider_config = {
    workspace_id = "<workspace-id>"
  }
}
```