---
subcategory: "AI Search"
---
# databricks_ai_search_endpoints Data Source
[![GA](https://img.shields.io/badge/Release_Stage-GA-green)](https://docs.databricks.com/aws/en/release-notes/release-types)

[API Documentation](https://docs.databricks.com/api/workspace/aisearch)

# Datasource (Plural) Artifact

This data source can be used to fetch the list of AI Search endpoints in a workspace.


## Example Usage
# Example: AI Search Endpoint Datasource (Plural)

```hcl
data "databricks_ai_search_endpoints" "all" {}
```


## Arguments
The following arguments are supported:
* `parent` (string, required) - The Workspace that owns this collection of endpoints.
  Format: `workspaces/{workspace_id}`
* `page_size` (integer, optional) - Maximum number of endpoints to return in one page. The server applies its own page size
  limit, so a page can hold fewer endpoints than `page_size` even when more remain
* `provider_config` (ProviderConfig, optional) - Configure the provider for management through account provider.

### ProviderConfig
* `workspace_id` (string,optional) - Workspace ID which the resource belongs to. This workspace must be part of the account which the provider is configured with.


## Attributes
This data source exports a single attribute, `endpoints`. It is a list of resources, each with the following attributes:
* `budget_policy_id` (string) - ID of the serverless budget policy to apply to the endpoint. The caller must have
  permission to use the policy. Set either this field or `usage_policy_id`, not both.
  Responses do not echo this field; they report the applied policy in
  `effective_budget_policy_id`
* `create_time` (string) - Time the endpoint was created
* `creator` (string) - User name of the principal that created the endpoint. For a user, it is the user's email
  address; for any other principal, it is the principal's unique name
* `custom_tags` (list of CustomTag) - Custom tags assigned to the endpoint. On update, the list replaces all of the endpoint's
  existing tags
* `effective_budget_policy_id` (string) - ID of the budget policy that is currently applied to the endpoint
* `endpoint_status` (EndpointStatus) - Current lifecycle state of the endpoint, with an optional message that explains it
* `endpoint_type` (string) - Type of endpoint. Required on create and immutable thereafter. Possible values are: `STANDARD`, `STORAGE_OPTIMIZED`
* `guidance` (EndpointGuidance) - Guidance for this endpoint: the guidance types that can apply to it, when Target QPS was last
  changed and, when the `GetEndpoint` request sets `include_target_qps_recommendation`, Target
  QPS recommendations. Returned by `GetEndpoint` and `UpdateEndpoint` when endpoint guidance is
  available in the workspace; unset otherwise
* `id` (string) - System-generated UUID that uniquely identifies the endpoint
* `index_count` (integer) - Number of indexes on the endpoint
* `last_updated_user` (string) - User name of the principal that last updated the endpoint, in the same format as `creator`
* `name` (string) - Full resource name of the endpoint, in the form
  `workspaces/{workspace_id}/endpoints/{endpoint_id}`. On create, the server composes it
  from `parent` and `endpoint_id` and ignores any value supplied in the request body
* `replica_count` (integer, deprecated) - Deprecated: use `target_qps` to size the endpoint by query throughput instead.
  The client-supplied desired number of replicas for the endpoint, applied at
  create/update time. Mutually exclusive with `target_qps`
* `scaling_info` (EndpointScalingInfo) - Scaling information for the endpoint
* `target_qps` (integer) - Target QPS for the endpoint. Mutually exclusive with `replica_count`. Best-effort;
  the system does not guarantee this QPS will be achieved. Responses report the requested
  value in `scaling_info.requested_target_qps`
* `throughput_info` (EndpointThroughputInfo) - Throughput information for the endpoint
* `update_time` (string) - Time the endpoint was last updated
* `usage_policy_id` (string) - ID of the usage policy to apply to the endpoint. The server treats it as the same setting
  as `budget_policy_id`, so set only one of the two
* `warnings` (list of EndpointWarning) - Advisory warnings about the endpoint's indexes that can limit its query throughput, covering
  only the indexes the caller can access. Returned only by `GetEndpoint` when the request sets
  `include_warnings`, and only for a Standard endpoint with a Target QPS set. Can be empty

### CustomTag
* `key` (string) - Key field for an AI Search endpoint tag
* `value` (string) - [Optional] Value field for an AI Search endpoint tag

### EndpointGuidance
* `applicable_types` (list of string) - Guidance types that can apply to this endpoint's type. Empty for Storage Optimized endpoints.
  When the endpoint's Target QPS can't be read, the Target QPS types (`TARGET_QPS_NOT_SET`,
  `RAISE_TARGET_QPS`, `REDUCE_TARGET_QPS` and `NEAR_TARGET_QPS`) are left out
* `target_qps_increase` (TargetQpsIncreaseRecommendation) - A higher or starting Target QPS for the endpoint's recent query traffic. Set only when the
  request sets `include_target_qps_recommendation`; best effort, so it can be unset even then
* `target_qps_recommendation` (TargetQpsRecommendation) - A lower Target QPS that would still serve the endpoint's recent peak query traffic. Set only
  when the request sets `include_target_qps_recommendation`; best effort, so it can be unset
  even then
* `target_qps_update_time` (string) - When Target QPS was last changed. Unset when it has never been changed or the time is not
  available

### EndpointScalingInfo
* `delayed_reason` (string) - Reason the in-progress scaling change is delayed. When set, `estimated_completion_time` is
  unset. Unset when the change is not delayed or no scaling change is in progress. Possible values are: `CAPACITY_UNAVAILABLE`, `SCALE_DOWN_BLOCKED`, `TAKING_LONGER_THAN_EXPECTED`
* `estimated_completion_time` (string) - Estimated time at which the in-progress scaling change will complete. The estimate may
  change as the scaling change progresses. Unset when no scaling change is in progress,
  when no current estimate is available, or when the change is delayed (see `delayed_reason`)
* `index_initialization_percentage` (integer) - Percentage of index initialization completed, from 0 to 100. Set only during the
  `INITIALIZING_INDEX` phase; unset in other phases or when progress is not available
* `phase` (string) - Current phase of the in-progress scaling change. Unset when no scaling change is in
  progress or the phase is not available. Possible values are: `ADJUSTING_CAPACITY`, `ESTIMATING`, `FINALIZING`, `INITIALIZING_INDEX`
* `requested_target_qps` (integer) - The requested QPS target for the endpoint. Best-effort; the system does not
  guarantee this QPS will be achieved
* `state` (string) - The current state of the scaling change request. Possible values are: `SCALING_CHANGE_APPLIED`, `SCALING_CHANGE_IN_PROGRESS`, `SCALING_CHANGE_UNSPECIFIED`
* `target_qps_change_allowed_after_time` (string) - Earliest time a new Target QPS change is accepted. Set only while a scaling change is in
  progress, the change lock is on, and the endpoint has a recorded last throughput change; may
  be in the past once the lock has expired

### EndpointStatus
* `message` (string) - Human-readable detail about the endpoint's current state or the reason for a state transition
* `state` (string) - Current lifecycle state of the endpoint. See `State` for the meaning of each value. Possible values are: `DELETED`, `OFFLINE`, `ONLINE`, `PROVISIONING`, `RED_STATE`, `STARTING`, `STOPPED`, `STOPPING`, `YELLOW_STATE`

### EndpointThroughputInfo
* `change_request_message` (string) - Additional information about the throughput change request
* `change_request_state` (string) - The state of the most recent throughput change request. Possible values are: `CHANGE_ADJUSTED`, `CHANGE_FAILED`, `CHANGE_IN_PROGRESS`, `CHANGE_REACHED_MAXIMUM`, `CHANGE_REACHED_MINIMUM`, `CHANGE_SUCCESS`
* `current_concurrency` (number) - The current concurrency (total CPU) allocated to the endpoint
* `current_concurrency_utilization_percentage` (number) - The current utilization of concurrency as a percentage (0-100)
* `current_num_replicas` (integer) - The current number of replicas allocated to the endpoint
* `maximum_concurrency_allowed` (number) - The maximum concurrency allowed for this endpoint
* `minimal_concurrency_allowed` (number) - The minimum concurrency allowed for this endpoint
* `requested_concurrency` (number) - The requested concurrency (total CPU) for the endpoint
* `requested_num_replicas` (integer) - The requested number of replicas for the endpoint

### EndpointWarning
* `index_names` (list of string) - Full names of the indexes the warning applies to, limited to indexes the caller can access
* `message` (string) - Human-readable detail about the warning, when available
* `status_code` (string) - Status code categorizing the warning. Possible values are: `ENDPOINT_HAS_INDEX_WITHOUT_OPTIMIZED_ROUTE`, `ENDPOINT_HAS_MANAGED_INDEX`

### TargetQpsIncreaseRecommendation
* `guidance_type` (string) - Guidance type this recommendation backs. Possible values are: `EDUCATION`, `EMBEDDING_BOTTLENECK`, `EXPENSIVE_QUERY_SHAPE`, `NEAR_TARGET_QPS`, `PAT_AUTH`, `RAISE_TARGET_QPS`, `REDUCE_TARGET_QPS`, `TARGET_QPS_NOT_SET`, `WORKSPACE_ROUTE_LIMIT`
* `limit` (string) - Why the suggestion is limited. Possible values are: `AT_MAX_TARGET_QPS`, `CAPACITY_LIMIT`, `MAX_TARGET_QPS`, `STEP_LIMIT`
* `peak_demand_qps` (number) - Highest hourly served plus capacity-rejected query rate in the evaluation window, in queries
  per second. For `NEAR_TARGET_QPS`, the served query rate only
* `peak_utilization_percent` (number) - Highest hourly endpoint utilization percentage in the evaluation window
* `rejected_query_count` (integer) - Capacity-rejected queries in the evaluation window
* `suggested_target_qps` (integer) - Suggested Target QPS; unset for `AT_MAX_TARGET_QPS` and `CAPACITY_LIMIT`

### TargetQpsRecommendation
* `level` (string) - Severity of this recommendation. Possible values are: `INFO`, `WARNING`
* `peak_qps` (number) - Highest hourly query rate over the last 7 days, in queries per second
* `peak_utilization_percent` (number) - Highest hourly endpoint utilization percentage over the last 7 days
* `suggested_target_qps` (integer) - Suggested Target QPS