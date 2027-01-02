---
subcategory: "Lakewatch"
---
# databricks_lakewatch_rule_config Resource
[![Public Beta](https://img.shields.io/badge/Release_Stage-Public_Beta-orange)](https://docs.databricks.com/aws/en/release-notes/release-types)

[API Documentation](https://docs.databricks.com/api/workspace/lakewatch)



## Example Usage


## Arguments
The following arguments are supported:
* `parent` (string, required) - The resource name of the parent
* `default_folder` (string, optional) - Schema name of the registered folder (in this catalog) that a new rule is
  placed in when the request does not specify a schema. Must name a schema
  registered as a folder. Omit to clear. Reads return the value as supplied; the
  folder's current schema name is reported in `effective_default_folder`
* `default_schedule` (RuleSchedule, optional) - Default schedule for rules that don't specify one
* `default_signal_collation_window` (string, optional) - Default duration string for signal deduplication when a rule
  doesn't override it — compact day/hour/minute/second components, e.g.
  `5d`, `1h`. Reads return the value as supplied; there is no server default,
  so it is unset until set. An empty value clears it
* `detection_categories` (list of string, optional) - Available detection categories a rule can be tagged with. Reads return the
  value as supplied. When empty, rules can be tagged with the default categories:
  `Static Signature`, `Fuzzy Signature`, `Behavioral`, `Statistical`, and
  `Learning (AI/ML)`. The categories in effect are reported in
  `effective_detection_categories`
* `provider_config` (ProviderConfig, optional) - Configure the provider for management through account provider.

### ProviderConfig
* `workspace_id` (string,optional) - Workspace ID which the resource belongs to. This workspace must be part of the account which the provider is configured with.

### Principal
* `display_name` (string, optional) - Display name (user or SP name)
* `email` (string, optional) - Email (regular users only)
* `id` (string, optional) - User / service-principal ID
* `principal_type` (string, optional) - Whether this principal is a regular user, service principal, or system principal. Possible values are: `REGULAR_USER`, `SERVICE_PRINCIPAL`, `SYSTEM_USER`

### RuleSchedule
* `at_least_every` (string, optional) - Defines the minimum cadence as a duration string. It may contain components
  for days, hours, minutes, and seconds (e.g. `5d`, `5d3h`, `3d2h5m12s`,
  `12m16s`)
* `cron_expression` (string, optional) - Defines the schedule using a Quartz cron expression
* `enabled` (boolean, optional, deprecated) - Deprecated: use the rule's top-level `enabled`. Whether the rule is active; defaults to true.
  While both are accepted, the two always hold the same value

## Attributes
In addition to the above arguments, the following attributes are exported:
* `effective_default_folder` (string) - The current schema name of the `default_folder` folder. Tracks UC schema
  renames. Unset when no default is configured, or when the folder's schema no
  longer exists or is not visible to the caller
* `effective_detection_categories` (list of string) - The detection categories in effect: `detection_categories` when set,
  otherwise the default categories
* `etag` (string) - Opaque entity tag for optimistic concurrency. Returned on every read;
  pass it back as the Update request's `etag` to make the update
  conditional on the resource being unchanged
* `name` (string)
* `update_time` (string)
* `updated_by` (Principal)
* `version` (integer) - Monotonic version, bumped on each update. Informational; use `etag` for
  optimistic concurrency

## Destroy
Destroying this resource removes it from the Terraform state and leaves its configuration unchanged in Databricks.

## Import
As of Terraform v1.5, resources can be imported through configuration.
```hcl
import {
  id = "name"
  to = databricks_lakewatch_rule_config.this
}
```

If you are using an older version of Terraform, import the resource using the `terraform import` command as follows:
```sh
terraform import databricks_lakewatch_rule_config.this "name"
```

When using an account-level provider, Terraform does not pass `provider_config` to the provider during import, so pass the workspace ID in the resource identity instead of `id`. This requires Terraform 1.12 or later, and does not work with the `terraform import` command. Set the same workspace ID in the resource's `provider_config`. If the two differ, Terraform plans to replace the imported resource:
```hcl
import {
  to = databricks_lakewatch_rule_config.this
  identity = {
    id           = "name"
    workspace_id = "<workspace-id>"
  }
}

resource "databricks_lakewatch_rule_config" "this" {
  # ...
  provider_config = {
    workspace_id = "<workspace-id>"
  }
}
```