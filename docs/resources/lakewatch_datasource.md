---
subcategory: "Lakewatch"
---
# databricks_lakewatch_datasource Resource
[![Public Beta](https://img.shields.io/badge/Release_Stage-Public_Beta-orange)](https://docs.databricks.com/aws/en/release-notes/release-types)

[API Documentation](https://docs.databricks.com/api/workspace/lakewatch)



## Example Usage


## Arguments
The following arguments are supported:
* `catalog_name` (string, required) - Name of the Unity Catalog catalog that contains the datasource. Required on create and
  cannot be changed afterward. Reads return the value as supplied; the catalog's current name
  is reported in `effective_catalog_name`
* `datasource_name` (string, required) - Name of the datasource in Unity Catalog, unique within its schema. Required on create and
  can be updated within the same catalog and schema. Get synchronizes this field with the
  current Unity Catalog name, also reported in `effective_datasource_name`
* `schedule` (Schedule, required) - Schedule on which the datasource's ingestion job runs. A datasource cannot be paused, so a
  request that sets `schedule.enabled` to `false` is rejected. Continuous schedules are not
  supported for Unity Catalog connection datasources. For an existing-table datasource, runs
  must be no further apart than the shorter of the source table's
  `delta.deletedFileRetentionDuration` and `delta.logRetentionDuration`
* `schema_name` (string, required) - Name of the Unity Catalog schema that contains the datasource. Required on create and
  cannot be changed afterward. Reads return the value as supplied; the schema's current name
  is reported in `effective_schema_name`
* `annotations` (object, optional) - Free-form key-value annotations on the datasource, managed by the client
* `autoloader` (AutoLoader, optional)
* `compute_mode` (string, optional) - Compute mode for the datasource's ingestion job. If unset, the `default_compute_mode` of
  the catalog's datasource configuration applies, or `DS_COMPUTE_PERFORMANCE_OPTIMIZED` if
  the catalog has none. Possible values are: `DS_COMPUTE_PERFORMANCE_OPTIMIZED`, `DS_COMPUTE_STANDARD`
* `description` (string, optional) - Free-form description of the datasource
* `event_recovery_queue` (EventRecoveryQueue, optional) - Event recovery settings, returned exactly as supplied, including an omitted or empty stanza.
  The settings in effect are reported in `effective_event_recovery_queue`
* `existing_table` (ExistingTable, optional)
* `health_checks` (DatasourceHealth, optional) - Health check settings for the datasource, returned exactly as supplied. Only `no_data_check`
  is available. A value left unset keeps its default, and `effective_health_checks` reports the
  settings in effect. A request that changes `no_data_check` while the no-data check is not
  available in the workspace is rejected. When the datasource is managed by Terraform, an apply
  whose configuration has no `health_checks` block resets the no-data check to its defaults,
  replacing settings made in the UI
* `parsers` (list of ParserRef, optional) - Parsers that schematize the ingested data. Each record is matched against the parsers in
  order and written to the parsed table of the first parser that it matches. Existing-table
  and Unity Catalog connection datasources require at least one parser; an Auto Loader
  datasource with no parsers writes only its raw table
* `run_as_principal` (string, optional) - The user or service principal that the datasource runs as, given as a user email or
  service principal application ID. When it is supplied on create or update, the requester
  must be authorized to run the datasource as that principal, or the request is rejected.
  When it is omitted on create, the datasource runs as the requester. On update, a mask that
  includes `run_as_principal` without a value clears it, so the datasource runs as the
  requester; a mask that omits it keeps the current identity. Reads return the value as
  supplied; the identity the datasource runs as is reported in `effective_run_as_principal`
* `unity_catalog_connection` (UnityCatalogConnection, optional)
* `warehouse_id` (string, optional) - ID of the SQL warehouse that runs the checks Lakewatch performs to validate a create or update
  request, such as source and destination access checks. Required and non-blank on every create
  and update request except a rename-only PATCH; there is no default warehouse. The requester
  must be able to use the warehouse. It is not stored, is not returned on reads, and does
  not affect the compute that runs the ingestion job
* `provider_config` (ProviderConfig, optional) - Configure the provider for management through account provider.

### ProviderConfig
* `workspace_id` (string,optional) - Workspace ID which the resource belongs to. This workspace must be part of the account which the provider is configured with.

### AutoLoader
* `format` (string, required) - File format of the source files. Required. Possible values are: `AUTOLOADER_FORMAT_CSV`, `AUTOLOADER_FORMAT_JSON`, `AUTOLOADER_FORMAT_JSONL`, `AUTOLOADER_FORMAT_PARQUET`, `AUTOLOADER_FORMAT_XML`
* `location` (string, required) - URI of the source files: a path in a Unity Catalog volume or external location, or a
  cloud storage URL such as an Amazon S3 path. Required, including when new files are
  discovered through `queue_url`. Cannot be changed after creation
* `raw_table` (TableName, required) - Table that stores the raw data before parsers schematize it. Lakewatch manages this table. Do
  not write to it or alter it. When `status.ingestion_pipeline` is set, this is the pipeline's
  streaming table. Every Auto Loader datasource writes its raw rows to this table before any
  parser reads them. The table must be in the datasource's catalog and schema; an omitted
  `catalog_name` or `schema_name` defaults to them. Cannot be changed after creation. Reads
  return the value as supplied; the table the data is written to is reported in
  `effective_raw_table`
* `aws_secret_scope` (string, optional) - Name of the workspace secret scope that holds the AWS access key ID and secret access key,
  under the keys `awsAccessKeyId` and `awsSecretAccessKey`
* `envelope` (Envelope, optional) - How to unwrap a transport envelope around the source records before parsing. Supported only
  for the JSON and JSONL formats. If unset, each source record is treated as one event
* `format_options` (object, optional) - Format-specific parsing options, passed to Auto Loader. Supported for the CSV, JSON, JSONL,
  and XML formats, each of which accepts a fixed set of options. The XML format requires the
  `rowTag` option
* `include_existing_files` (boolean, optional) - Whether to ingest the files already present at `location` when ingestion
  first starts. Set true to ingest the existing files and then every new file.
  Set false, or leave unset, to ingest only files that arrive after the
  datasource starts. Defaults to false. Cannot be changed after creation.
  Reads return the value as supplied; the setting in effect is reported in
  `effective_include_existing_files`
* `override_partition_columns` (list of string, optional) - Hive-style partition columns to derive from the source file paths. If unset, no partition
  columns are derived
* `queue_url` (string, optional) - URL of a customer-managed Amazon SQS queue that receives file-arrival notifications. Set it
  to discover new files through the queue. If unset, new files are discovered through the
  file events of the source's Unity Catalog external location when it has them configured,
  and by directory listing otherwise. Cannot be changed after creation
* `service_credentials` (string, optional) - Name of the Unity Catalog service credential to use

### CloudWatchLogsEnvelope
* `header_retention` (boolean, optional) - Whether to keep the envelope's `owner`, `logGroup`, and `logStream` values in
  the `data.lw_header` field of each unwrapped row whose message is a JSON object.
  A message that is any other JSON value is kept without the field. Must be set
  explicitly to `true` or `false`

### CriblEnvelope
* `input_format` (CriblEnvelopeInputFormat, required) - Format-specific configuration for `_raw`. Must be specified explicitly
* `header_retention` (boolean, optional) - Whether to retain every field outside `_raw` under `data.lw_header`.
  The event in `_raw` remains at the root. When retained, this header replaces
  an existing `lw_header` field in that event. Must be set explicitly

### CriblEnvelopeInputFormat
* `csv` (CriblEnvelopeInputFormatCsv, optional) - `_raw` is a single CSV row with from_csv options
* `json_object` (CriblEnvelopeInputFormatJsonObject, optional) - `_raw` is already a JSON object
* `json_string` (CriblEnvelopeInputFormatJsonString, optional) - `_raw` is a string containing an encoded JSON object
* `xml` (CriblEnvelopeInputFormatXml, optional) - `_raw` is a single XML event with XML-specific options

### CriblEnvelopeInputFormatCsv
* `options` (object, optional) - Parsing options supported by the from_csv function

### CriblEnvelopeInputFormatXml
* `options` (object, optional) - Auto Loader XML parsing options

### DatasourceHealth
* `no_data_check` (DatasourceHealthNoDataCheck, optional) - The requested no-data check settings, returned exactly as supplied. A value left unset uses
  the default that `effective_health_checks.no_data_check` reports

### DatasourceHealthNoDataCheck
* `enabled` (boolean, optional) - Whether the check runs. If unset, the datasource keeps its default: on for a supported
  datasource created after the check became available in its workspace, and off otherwise.
  Setting it to `true` on a datasource the check does not support is rejected
* `threshold` (string, optional) - How long the datasource can go without new data before the check reports it, measured from
  the later of the last data received and the datasource's creation. Must be a whole number of
  hours from 1 to 720 (30 days), inclusive; any other value, including one with minutes or
  seconds, is rejected. If unset, the threshold is 24 hours. The check reports at its first
  hourly run after the threshold passes

### Envelope
* `cloud_watch_logs` (CloudWatchLogsEnvelope, optional)
* `cribl` (CriblEnvelope, optional)
* `json_array` (JsonArrayEnvelope, optional)

### EventRecoveryQueue
* `enabled` (boolean, optional) - Whether event recovery retains the records the datasource cannot parse or match. On create,
  an omitted value defaults to enabled for a datasource that supports event recovery, and to
  disabled otherwise. On update, clearing this value leaves the saved setting unchanged. A
  change takes effect on the next ingestion run. Turning event recovery on for a datasource
  that does not support it is rejected. With no parsers, only an Auto Loader datasource in the
  JSON, JSONL, CSV or XML format retains records: its malformed records and the records that
  could not be unwrapped. Any other datasource with no parsers retains nothing

### ExistingTable
* `name` (string, required) - Name of the source table or view. Required on create and cannot be changed.
  Reads return the value as supplied; the table's current name is reported in
  `effective_name`
* `catalog` (string, optional) - Name of the catalog the existing table lives in. Optional on create and
  defaults to the datasource's own catalog. Cannot be changed. Reads return
  the value as supplied; the catalog in use is reported in `effective_catalog`
* `include_existing_rows` (boolean, optional) - Whether to ingest the rows already present in the source table when
  ingestion first starts. Set true to ingest the existing rows and then every
  new commit. Set false, or leave unset, to ingest only rows written after the
  datasource starts. Defaults to false, and must be true for a Delta Sharing
  source table. Takes effect only at first start and cannot be changed. Reads
  return the value as supplied
* `schema` (string, optional) - Name of the schema the existing table lives in. Optional, but required when
  `catalog` is set; supplying `catalog` without `schema` is rejected. Defaults
  to the datasource's own schema. Cannot be changed. Reads return the value as
  supplied; the schema in use is reported in `effective_schema`

### FileArrivalSchedule
* `min_time_between_triggers` (string, required) - Minimum time since the trigger last fired before it starts another run, as a duration string
  (e.g. `10m`). Must be at least `1m`
* `wait_after_last_change` (string, optional) - How long no new files must arrive before a run starts, as a duration string (e.g. `5m`).
  Each new file restarts the wait. Must be at least `1m` when set; unset means no wait

### JsonArrayEnvelope
* `path` (string, optional) - Name of the root-level key that holds the array of events, for example
  `Records`. Leave empty or omit when the document itself is a JSON array.
  Nested paths are not supported

### ParserRef
* `id` (string, required) - Identifier of the parser. Stable across renames, unlike a parser name
* `version` (string, required) - Version of the parser to use, given as an explicit version number
* `target_table` (TableName, optional) - Table that this parser's data is written to. The table must be in the datasource's catalog
  and schema. If unset, the table name is derived from the parser name. Reads return the value
  as supplied; the table the data is written to is reported in `effective_target_table`

### Principal
* `display_name` (string, optional) - Display name (user or SP name)
* `email` (string, optional) - Email (regular users only)
* `id` (string, optional) - User / service-principal ID
* `principal_type` (string, optional) - Whether this principal is a regular user, service principal, or system principal. Possible values are: `REGULAR_USER`, `SERVICE_PRINCIPAL`, `SYSTEM_USER`

### Schedule
* `at_least_every` (string, optional) - Duration string defining the minimum cadence. May contain components
  for days, hours, minutes, seconds (e.g. `5d`, `5d3h`, `3d2h5m12s`,
  `12m16s`)
* `compute_group` (string, optional) - `dedicated`, `inherited`, `automatic`, or a custom group name. Reads return
  the value as supplied. A rule whose schedule omits it runs on `dedicated`
* `continuous` (boolean, optional) - Run continuously (sentinel — must be `true` when set in this branch)
* `cron_expression` (string, optional) - Quartz cron expression
* `enabled` (boolean, optional) - Whether the job is scheduled to run. Defaults to true
* `file_arrival` (FileArrivalSchedule, optional) - Run when new files arrive at the datasource's location. Only Auto Loader datasource
  schedules accept this timing. The source must be a Unity Catalog volume or external location.
  The request is rejected when Lakewatch finds file events unavailable on that external
  location. A successful request doesn't prove that file events are delivered. It cannot be
  combined with `autoloader.queue_url` or `autoloader.aws_secret_scope`. If file events stop
  working later, the Jobs file arrival trigger lists the folder to decide when to start a run,
  and Lakewatch raises an alert on the datasource. Exceeding the folder's listing limit fails
  the check, so no run starts until a check succeeds. Auto Loader keeps discovering files as it
  did when the datasource was saved, so a run that reads file events can fail until they work
  again

### TableName
* `table_name` (string, required) - Unity Catalog table name
* `catalog_name` (string, optional) - Name of the parent Unity Catalog catalog
* `schema_name` (string, optional) - Name of the parent Unity Catalog schema

### UnityCatalogConnection
* `connection_name` (string, required) - Name of the Unity Catalog connection to ingest through
* `configuration` (object, optional) - Free-form key-value configuration for the managed ingestion pipeline
* `ingest_historical_data` (boolean, optional) - Whether to ingest retained history, supported by `box_audit_logs` and
  `crowdstrike_event_stream`. New datasources default to false and start at first ingestion;
  true backfills retained events. Existing datasources without a stored choice keep the
  connector's default. Cannot be changed after creation
* `start_time` (string, optional) - Earliest source event time to ingest. Leave unset to start at creation time, with no
  history backfilled. Rejected if in the future, beyond the connector's history window, or
  for a connector without start-time support. Takes effect only at first start and cannot
  be changed. Reads return the value as supplied; the start time ingestion uses is reported
  in `effective_start_time`

## Attributes
In addition to the above arguments, the following attributes are exported:
* `compute_workspace_id` (string) - ID of the workspace whose compute runs this datasource's ingestion job and
  owns its associated resources, such as the storage the ingested data lands
  in. Server-assigned
* `create_time` (string)
* `created_by` (Principal)
* `datasource_id` (string) - Unity Catalog securable ID (a UUID) of the datasource. It never changes, including when the
  datasource is renamed in Unity Catalog, and is the final segment of `name`
* `effective_catalog_name` (string) - Current name of the Unity Catalog catalog that contains the datasource, which reflects
  catalog renames without a change to `catalog_name`. Populated on get, create, and update
  responses; list responses omit it
* `effective_datasource_name` (string) - Current UC leaf name of the datasource (server-owned). Tracks UC renames so
  callers can observe the live name without having to update the client-owned
  `datasource_name`; unset until resolved
* `effective_event_recovery_queue` (EffectiveEventRecoveryQueue) - Whether event recovery is in effect, and the table that retains the records the datasource
  cannot parse or match
* `effective_health_checks` (DatasourceEffectiveHealthChecks) - The health check settings in effect for the datasource: the settings in `health_checks`,
  with the default filled in for each value left unset. Returned only while the no-data check is
  available in the workspace, and omitted otherwise. A check that is off is still returned, with
  `enabled` false
* `effective_run_as_principal` (string) - The identity the datasource runs as: the resolved `run_as_principal`, or the requester's
  identity if `run_as_principal` was omitted on create or cleared on update. Given as a user
  email or service principal application ID, or as the numeric principal ID if the identity
  can no longer be resolved. Populated on get, create, and update responses; list responses
  omit it
* `effective_schema_name` (string) - Current name of the Unity Catalog schema that contains the datasource, which reflects
  schema renames without a change to `schema_name`. Populated on get, create, and update
  responses; list responses omit it
* `etag` (string) - Opaque entity tag for optimistic concurrency control. Returned by get, create, and update
  responses and by list responses in the `DATASOURCE_VIEW_FULL` view. To make an update
  conditional on the datasource not having changed since it was read, pass this value as the
  update request's `etag`. Changes to `status` do not change the etag
* `name` (string) - Resource name of the datasource, in the format `datasources/{datasource_id}`. Unlike the
  datasource's Unity Catalog location (`catalog_name`, `schema_name`, and `datasource_name`),
  the name does not change when the datasource or its catalog or schema is renamed in Unity
  Catalog
* `owner` (Principal) - Unity Catalog owner of the datasource, assigned by the server. Create responses omit it
* `status` (DatasourceStatus) - Runtime status of the jobs and pipelines that run this datasource
* `update_time` (string)
* `updated_by` (Principal)
* `version` (integer) - Version number of the datasource, incremented on each update. Informational only; use
  `etag` for optimistic concurrency control

### AutoLoader
* `effective_include_existing_files` (boolean) - Whether ingestion started with the files already present at `location`. Populated on get,
  create, and update responses
* `effective_raw_table` (TableName) - The table that the raw data is written to: `raw_table` in the datasource's catalog and
  schema, under their current Unity Catalog names. Populated on get, create, and update
  responses

### DatasourceEffectiveHealthChecks
* `no_data_check` (DatasourceEffectiveNoDataCheck) - The no-data check settings in effect, with defaults filled in for any value
  `health_checks.no_data_check` leaves unset

### DatasourceEffectiveNoDataCheck
* `enabled` (boolean) - Whether the check is on for the datasource. False when the check was turned off, is off by
  default for the datasource, or is not supported by it. It reports the settings in effect, not
  whether a check is running right now
* `threshold` (string) - How long the datasource can go without new data before the check reports it: the requested
  `health_checks.no_data_check.threshold`, or 24 hours if none was requested. Always a whole
  number of hours

### DatasourceStatus
* `ingestion_job` (ResourceStatus) - Status of the datasource's ingestion job. It can be a `SYSTEM_MANAGED` Job. In that case, the
  datasource's creator and the identity it runs as (`effective_run_as_principal`) have
  view-only access, and the default Jobs list doesn't show it. Lakewatch can replace this Job,
  so its `job_id` can change
* `ingestion_pipeline` (ResourceStatus) - Recorded status of the pipeline that runs the datasource, set once that pipeline exists.
  `pipeline_id` identifies it, and `lifecycle_state` and `run_state` report its state.
  `run_state` can be the state of the Job run that starts the pipeline, so it can be `FAILED`
  for a run that failed before any pipeline update started

### EffectiveEventRecoveryQueue
* `enabled` (boolean) - Whether event recovery is in effect for the datasource. False when event recovery is turned
  off or off by default for the datasource, or when the datasource does not support it. True
  for a datasource with no parsers even when it retains nothing, as described for
  `EventRecoveryQueue.enabled`
* `table` (TableName) - Recovery table, assigned when event recovery is first enabled. The table and its records
  are retained when event recovery is disabled or the datasource is deleted. Turning event
  recovery on again writes to this table while the datasource stays in the same schema.
  Renaming the datasource does not change this table's name. Get, create and update report its
  catalog and schema under their current names, so they follow renames of the datasource's
  catalog and schema; list reports the names stored when the table was assigned

### ExistingTable
* `effective_catalog` (string) - Current Unity Catalog catalog name of the source table, resolved from its
  stable table ID, so a rename of the source table is reported here without
  changing `catalog`
* `effective_name` (string) - Current Unity Catalog name of the source table, resolved from its stable
  table ID
* `effective_schema` (string) - Current Unity Catalog schema name of the source table, resolved from its
  stable table ID

### ParserRef
* `effective_target_table` (TableName) - The table this parser's data is written to: `target_table` when supplied, otherwise the
  table derived from the datasource's catalog and schema and the parser name. Fixed once
  resolved, so a later parser rename does not move it. Populated on get, create, and update
  responses with the resolved table

### ResourceStatus
* `create_time` (string)
* `job_id` (string) - ID of the Databricks Job behind this status. When `pipeline_id` is also set, this is the Job
  that starts the pipeline
* `last_complete_time` (string) - When the most recent run completed. Pairs with `run_state = SUCCEEDED`
* `last_error_message` (string) - Most recent error message or inactive event recovery capture diagnostic, if any.
  A capture diagnostic does not change the job or pipeline's `run_state`
* `last_start_time` (string) - When the most recent run started. Pairs with `run_state = RUNNING`
* `last_status_change_time` (string)
* `lifecycle_state` (string) - Scheduling lifecycle of the resource's underlying job/pipeline: whether it
  is unscheduled, scheduled, stopped, or deleted. Distinct from `run_state`,
  which reports the outcome of the most recent run. Possible values are: `DELETED`, `SCHEDULED`, `STOPPED`, `UNSCHEDULED`
* `pipeline_id` (string) - ID of the pipeline behind this status. Unset when only a Job backs it
* `run_state` (string) - Possible values are: `CANCELED`, `FAILED`, `RUNNING`, `SUCCEEDED`

### UnityCatalogConnection
* `connector` (string) - Connector type of the connection, such as `SLACK_AUDIT_LOGS`. Resolved by the server from
  `connection_name` through Unity Catalog; not accepted as input
* `effective_start_time` (string) - The start time ingestion uses: the supplied `start_time`, or the creation time when it was
  omitted. Always populated

## Import
As of Terraform v1.5, resources can be imported through configuration.
```hcl
import {
  id = "name"
  to = databricks_lakewatch_datasource.this
}
```

If you are using an older version of Terraform, import the resource using the `terraform import` command as follows:
```sh
terraform import databricks_lakewatch_datasource.this "name"
```

When using an account-level provider, Terraform does not pass `provider_config` to the provider during import, so pass the workspace ID in the resource identity instead of `id`. This requires Terraform 1.12 or later, and does not work with the `terraform import` command. Set the same workspace ID in the resource's `provider_config`. If the two differ, Terraform plans to replace the imported resource:
```hcl
import {
  to = databricks_lakewatch_datasource.this
  identity = {
    id           = "name"
    workspace_id = "<workspace-id>"
  }
}

resource "databricks_lakewatch_datasource" "this" {
  # ...
  provider_config = {
    workspace_id = "<workspace-id>"
  }
}
```