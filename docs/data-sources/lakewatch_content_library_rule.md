---
subcategory: "Lakewatch"
---
# databricks_lakewatch_content_library_rule Data Source
[![Public Beta](https://img.shields.io/badge/Release_Stage-Public_Beta-orange)](https://docs.databricks.com/aws/en/release-notes/release-types)

[API Documentation](https://docs.databricks.com/api/workspace/lakewatch)

Reads one detection rule template from the Lakewatch Content Library, with its `template`, the settings that an install sends to create a detection rule, and its `revision` and `release_notes`. Databricks publishes Content Library rules. They cannot be modified or deleted.

This data source can only be used with a workspace-level provider.


## Example Usage
Read one Content Library rule with its `template`, to review what it detects and what it needs before you deploy it. Use `databricks_lakewatch_content_library_rules` to find the `content_resource_id` of a rule.

The query of a scheduled rule is in `template.batch.sql.query`. Streaming rules have `template.streaming` instead. Each `{{table.<name>}}` placeholder in the query has an entry in `template.table_parameters`, with the parsers whose tables can fill it.

`revision` goes up when Databricks publishes a change to this rule, and `release_notes` describes that change when the publisher wrote notes. Compare `revision` with the revision you last reviewed to see whether the rule changed.

```hcl
variable "content_library_rule_id" {
  type        = string
  description = "The content_resource_id of the Content Library rule."
}

data "databricks_lakewatch_content_library_rule" "this" {
  name = "content-library/rules/${var.content_library_rule_id}"
}

locals {
  library_rule = data.databricks_lakewatch_content_library_rule.this
}

output "display_name" {
  value = local.library_rule.display_name
}

output "detection_sql" {
  description = "The query of a scheduled rule, with its {{table.<name>}} placeholders. Null for a streaming rule."
  value       = try(local.library_rule.template.batch.sql.query, null)
}

output "table_parameters" {
  description = "For each table placeholder, the parsers whose tables can fill it."
  value = {
    for name, parameter in local.library_rule.template.table_parameters :
    name => parameter.parser_ids
  }
}

output "revision" {
  value = local.library_rule.revision
}

output "release_notes" {
  value = local.library_rule.release_notes
}

output "mitre_technique_ids" {
  value = local.library_rule.mitre_technique_ids
}

output "mitre_techniques" {
  description = "The MITRE ATT&CK technique names. Not paired by position with mitre_technique_ids."
  value       = local.library_rule.mitre_techniques
}
```


## Arguments
The following arguments are supported:
* `name` (string, required) - Resource name. Format: `content-library/rules/{content_resource_id}`
* `provider_config` (ProviderConfig, optional) - Configure the provider for management through account provider.

### ProviderConfig
* `workspace_id` (string,optional) - Workspace ID which the resource belongs to. This workspace must be part of the account which the provider is configured with.

## Attributes
The following attributes are exported:
* `content_resource_id` (string) - The immutable UUID identifies the authored rule
* `display_name` (string) - Name shown in the library
* `mitre_tactics` (list of string) - MITRE ATT&CK tactics. An independent flattened list, not paired with technique IDs; use
  `template.mitre` for the authored groupings
* `mitre_technique_ids` (list of string) - MITRE ATT&CK technique IDs, such as `T1078`. They are flattened independently of `mitre_tactics`
* `mitre_techniques` (list of string) - Published MITRE ATT&CK technique names. The list is flattened independently from the authored
  mappings and is not paired by position with `mitre_technique_ids`. Names can be present without
  IDs. Empty when the publisher indexed no technique names
* `name` (string) - Resource name. Format: `content-library/rules/{content_resource_id}`
* `parser_ids` (list of string) - Parser IDs the rule uses. Flat union of the parser IDs in `template.table_parameters`
* `release_notes` (string) - Release notes for `revision`, when the publisher wrote them. Set by GetContentLibraryRule;
  List omits it
* `resource` (string) - The rule's authored name in the Content Library. A rule created from it may have a different
  name
* `revision` (integer) - The rule's own revision in the Content Library. It goes up only when this rule's published
  content changes. Set by GetContentLibraryRule; List omits it
* `rule_type` (string) - How the rule runs: on a schedule or on a stream. List includes this field but omits
  `template.streaming`. Possible values are: `SCHEDULED`, `STREAMING`
* `severity` (string) - Free-form severity label. Unset when no severity is provided
* `template` (ContentLibraryRuleTemplate) - Template for creating a rule. List omits it; GetContentLibraryRule always returns it

### ContentLibraryRuleTemplate
* `annotations` (object) - Free-form key/value annotations carried from the authored rule
* `batch` (RuleInputBatch) - Scheduled detection (also known as batch detection) input
* `catalog_name` (string) - Default Unity Catalog catalog of the authored rule. When unset, a client can supply it when
  creating a rule
* `category` (string) - Free-form rule category
* `deduplication` (string) - Signal deduplication mode. Possible values are: `DEDUPLICATION_DEFAULT`, `DEDUPLICATION_DISABLED`, `DEDUPLICATION_ENABLED`
* `deduplication_time_window` (string) - Time window for deduplication, such as `1h`, `24h`, `7d`, or `automatic`
* `description` (string) - Free-form description
* `fidelity` (string) - Signal quality for this rule. Possible values are: `FIDELITY_DEVELOPMENT`, `FIDELITY_HIGH`, `FIDELITY_INVESTIGATIVE`, `FIDELITY_MEDIUM`
* `mitre` (list of RuleMitreMapping) - Up to 64 MITRE ATT&CK mappings, as authored. Each mapping groups a tactic with its technique
  and sub-technique, which the flattened `mitre_tactics` and `mitre_technique_ids` lists on
  `ContentLibraryRule` do not keep
* `objective` (string) - Long-form description of what this rule detects
* `output` (RuleOutput) - What to record in each signal
* `references` (list of string) - Ordered reference URLs carried from the authored rule metadata: at most three, of up to 512
  characters each
* `runbook` (string) - Long-form operational guidance carried from the authored rule metadata, of up to 4096
  characters. Supports Markdown; analysts and the investigation agent follow it when triaging
  this rule's alerts
* `schedule` (RuleSchedule) - When the rule executes. Set for scheduled rules. A streaming rule carries only `enabled`, and
  an omitted schedule means enabled
* `schema_name` (string) - Default Unity Catalog schema of the authored rule. When unset, a client can supply it when
  creating a rule
* `streaming` (RuleInputStreaming) - Native streaming rule input: one source table filtered by one stateless row predicate
* `suppress_until_time` (string) - If set, the authored rule ships muted: its signals do not open new alerts until the given
  time. A far-future time marks a signal-only or experimental rule. To keep a created rule
  muted, a client must send this value to CreateRule
* `table_parameters` (object) - Batch-SQL table parameters this rule declares, keyed by placeholder name
* `timerange` (RuleTimeRange) - Time-range configuration for scheduled detections. If unset, the execution time range is
  extended by a fixed `15m` lookback

### ContentLibraryTableParameter
* `display_name` (string) - Friendly label for the placeholder
* `parser_ids` (list of string) - Parser IDs whose tables may satisfy this placeholder. Always non-empty

### RuleInputBatch
* `custom` (RuleInputCustomNotebook) - Custom-notebook user function. The output is used as input data for the
  rule
* `sql` (RuleInputBatchSql) - SQL query evaluated as the rule input
* `warehouse_id` (string) - SQL warehouse that runs this scheduled detection

### RuleInputBatchSql
* `default_catalog_name` (string) - Default catalog used to resolve unqualified identifiers in `query`. If
  unset, the rule's `catalog_name` is used
* `default_schema_name` (string) - Default schema used to resolve unqualified identifiers in `query`. If
  unset, the rule's `schema_name` is used
* `query` (string) - SQL query evaluated as the rule input

### RuleInputCustomNotebook
* `notebook` (string) - Fully-qualified notebook path, or a path relative to the configured base
  notebook directory
* `options` (object) - Optional arguments supplied when invoking the custom function

### RuleInputStreaming
* `predicate` (StreamingPredicate) - Row predicate that selects matching rows
* `source` (StreamingSource) - Source table whose rows are evaluated

### RuleMitreMapping
* `sub_technique` (string) - Human-readable MITRE sub-technique name
* `sub_technique_id` (string) - MITRE sub-technique ID, such as `T1078.001`
* `tactic` (string) - Adversary objective during this attack, such as `Command and Control`
* `taxonomy` (string) - Structured framework that organizes adversary behaviors, such as
  `mitre-attack`
* `technique` (string) - Human-readable MITRE technique name
* `technique_id` (string) - MITRE technique ID, such as `T1078`

### RuleOutput
* `context` (object) - Key/value context to record from the input row. Values may contain SQL
  expressions in braces
* `default_context` (boolean) - If true, also record every column of the triggering input row. Custom
  context wins on key collision
* `event_time_column` (string) - Column in the rule output that holds the event timestamp
* `summary` (string) - Signal summary. May contain SQL expressions in braces that the
  server substitutes from the input row

### RuleSchedule
* `at_least_every` (string) - Defines the minimum cadence as a duration string. It may contain components
  for days, hours, minutes, and seconds (e.g. `5d`, `5d3h`, `3d2h5m12s`,
  `12m16s`)
* `cron_expression` (string) - Defines the schedule using a Quartz cron expression
* `enabled` (boolean, deprecated) - Deprecated: use the rule's top-level `enabled`. Whether the rule is active; defaults to true.
  While both are accepted, the two always hold the same value

### RuleTimeRange
* `extend_lookback` (string) - Extends the start of the execution time range by a compact duration with integer
  days, hours, minutes, and seconds in that order, such as `1h30m` or `15m`.
  Zero duration disables extension. Unset or empty uses a fixed `15m` at execution
  time. Only the start moves; the end is unchanged. Has no effect on a detection
  query that does not use `IN_TIMERANGE`. Values must fit signed 64-bit microseconds

### StreamingPredicate
* `expression` (string) - A SQL expression suitable for a WHERE clause, not a SELECT query. Evaluated
  per input row; only stateless, row-local expressions are accepted

### StreamingSource
* `table` (string) - Fully-qualified Unity Catalog table in `catalog.schema.table` form