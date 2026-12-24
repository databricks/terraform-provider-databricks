---
subcategory: "Unity Catalog"
---
# databricks_ai_gateway_model_service Resource
[![GA](https://img.shields.io/badge/Release_Stage-GA-green)](https://docs.databricks.com/aws/en/release-notes/release-types)

[API Documentation](https://docs.databricks.com/api/workspace/aigateway)

Manages a Unity Catalog model service. A model service provides a stable endpoint that routes inference requests to one or more destinations, such as Databricks foundation models or external model provider services.

Model services are contained in a Unity Catalog schema and governed by Unity Catalog permissions.


## Example Usage
The following example creates a model service that sends all traffic to a Databricks foundation model:

```hcl
resource "databricks_ai_gateway_model_service" "example" {
  parent           = "schemas/main.default"
  model_service_id = "customer_support"
  comment          = "Routes customer support requests"

  config = {
    routing = {
      destinations = [{
        name                 = "primary"
        destination_type     = "DESTINATION_TYPE_PAY_PER_TOKEN_FOUNDATION_MODEL"
        pay_per_token_config = { model = "models/system.ai.databricks-gpt-5" }
        traffic_percentage   = 100
      }]
    }
  }
}
```


## Arguments
The following arguments are supported:
* `model_service_id` (string, required) - Name of the model service within the parent schema. The name must not
  contain periods, spaces, forward slashes, percent signs, or control characters,
  and it is stored in lowercase
* `parent` (string, required) - Name of the parent schema.
  Format: `schemas/{catalog}.{schema}`.
  Each `{...}` component is capped at 255 characters individually
* `comment` (string, optional) - User-provided description
* `config` (ModelServiceConfig, optional) - Destinations, routing, rate limits, and payload logging configuration.
  Required on Create. On Update, provide this field when `update_mask`
  contains `config` or one of its subpaths
* `provider_config` (ProviderConfig, optional) - Configure the provider for management through account provider.

### ProviderConfig
* `workspace_id` (string,optional) - Workspace ID which the resource belongs to. This workspace must be part of the account which the provider is configured with.

### InferenceTableConfig
* `parent` (string, required) - Parent Unity Catalog schema where the inference table is created, in the
  form `schemas/{catalog}.{schema}`. Required when configuring an inference
  table. After the inference table is created, this field cannot be changed
* `disabled` (boolean, optional) - Whether payload logging is disabled. Logging is enabled by default. Set
  this to `true` to pause logging without deleting the inference table or its
  configuration. `parent` remains required when logging is disabled
* `table_name_prefix` (string, optional) - Prefix used to form the inference table's registered name. AI Gateway
  appends `_payload`; for example, `table_name_prefix = "orders"` creates
  `orders_payload`. If unset, the prefix defaults to the service name. Read
  `table` from the response for the resulting resource name. After the
  inference table is created, this field cannot be changed

### ModelProviderServiceConfigModelTargetConfig
* `model` (string, required) - Provider-side model identifier, such as `gpt-5` or `claude-opus-4-7`.
  This identifies a model at the upstream provider; it is not a Unity
  Catalog model resource
* `endpoint_route` (string, optional) - Relative path appended to a custom provider's `base_url` for this model,
  such as `serve/openai/chat`. Nonempty values are only supported for
  custom model provider service targets; other provider types reject them.
  Model service destinations do not support this field. Do not include
  URI templates, queries, or fragments. When empty, `base_url` is used unchanged
* `native_api_types` (list of string, optional) - Provider-native API types supported by this model, such as
  `openai/v1/chat/completions`. A model provider service target requires at
  least one value. A model service destination may omit the list to use the
  matching provider service target's types when available. AI Gateway uses
  the selected types for translation. At most 64 entries of 256 characters
  each are allowed

### ModelServiceConfig
* `inference_table` (InferenceTableConfig, optional) - Configuration for logging request and response payloads to a Unity
  Catalog inference table. Omit this field to leave payload logging off
* `rate_limits` (list of RateLimit, optional) - Rate limits applied to requests routed through this model service
* `routing` (ModelServiceConfigRoutingConfig, optional) - Routing configuration: the primary destinations that receive traffic and
  the fallback destinations tried when a primary destination fails

### ModelServiceConfigDestinationConfig
* `destination_type` (string, required) - Backing-model category. Provide the matching type-specific configuration
  and leave the other type-specific configurations unset. Possible values are: `DESTINATION_TYPE_EXTERNAL_FOUNDATION_MODEL`, `DESTINATION_TYPE_PAY_PER_TOKEN_FOUNDATION_MODEL`, `DESTINATION_TYPE_PROVISIONED_THROUGHPUT_FOUNDATION_MODEL`
* `name` (string, required) - Label that identifies this destination. Names are compared
  case-insensitively and must be unique within the primary destinations and
  within the fallback destinations
* `external_model_config` (ModelServiceConfigExternalModelConfig, optional) - Configuration for an external model reached through a model provider service
* `pay_per_token_config` (ModelServiceConfigPayPerTokenConfig, optional) - Configuration for a pay-per-token Databricks foundation model
* `provisioned_throughput_config` (ModelServiceConfigProvisionedThroughputConfig, optional) - Configuration for a provisioned-throughput Databricks foundation model
* `traffic_percentage` (integer, optional) - Percentage of primary traffic sent to this destination, from 0 to 100.
  Required when there is more than one primary destination, in which case the
  primary percentages must sum to 100; a single primary destination receives
  all traffic. Fallback destinations are ordered and do not use this field

### ModelServiceConfigExternalModelConfig
* `model_provider_service` (string, required) - Resource name of the governed ModelProviderService that owns provider
  auth and provider-specific configuration.
  Format: `model-provider-services/{catalog}.{schema}.{model_provider_service}`.
  Each `{...}` component is capped at 255 characters individually
* `target` (ModelProviderServiceConfigModelTargetConfig, required) - Routing target for the destination: the provider-side model selected from
  the referenced ModelProviderService's `targets` catalog, plus the unified
  API types the platform should translate to/from at request time

### ModelServiceConfigFallbackConfig
* `destinations` (list of ModelServiceConfigDestinationConfig, optional) - Fallback destinations, tried in the listed order. At most 5 are allowed

### ModelServiceConfigPayPerTokenConfig
* `model` (string, required) - Resource name of the Unity Catalog foundation model. Pay-per-token
  foundation models live in the `system.ai` schema, so the name has the
  form `models/system.ai.{model}`

### ModelServiceConfigProvisionedThroughputConfig
* `model_serving_endpoint` (string, required) - Name of the backing Model Serving endpoint serving the provisioned-
  throughput foundation model, in the form `serving-endpoints/{name}`. The
  same Unity Catalog model can be served on multiple Model Serving endpoints
  with different throughput, regions, or configurations. The caller selects
  the endpoint to which this destination routes. The endpoint must exist at
  create time

### ModelServiceConfigRoutingConfig
* `destinations` (list of ModelServiceConfigDestinationConfig, optional) - Primary routing destinations. At most 10 are allowed. At least one is
  required on Create. On Update, provide this list when replacing the full
  `config` or updating `config.routing.destinations`; other granular routing
  updates do not require resending destinations. The intermediate
  `config.routing` mask path is not supported
* `fallback` (ModelServiceConfigFallbackConfig, optional) - Fallback routing applied after a primary destination fails. Fallback
  destinations are tried in the listed order

### RateLimit
* `key` (string, required) - Scope of the rate limit. Depending on this value, the limit applies to a
  principal, the service as a whole, or each user by default. Possible values are: `RATE_LIMIT_KEY_SERVICE`, `RATE_LIMIT_KEY_SERVICE_PRINCIPAL`, `RATE_LIMIT_KEY_USER`, `RATE_LIMIT_KEY_USER_DEFAULT`, `RATE_LIMIT_KEY_USER_GROUP`
* `renewal_period` (string, required) - Interval after which the request and token counters reset. Possible values are: `RATE_LIMIT_RENEWAL_PERIOD_HOUR`, `RATE_LIMIT_RENEWAL_PERIOD_MINUTE`
* `principal` (string, optional) - Principal this limit applies to: user email, group name, or service
  principal application ID. Required when `key` applies to a user, group, or
  service principal; otherwise it must be unset
* `requests` (integer, optional) - Maximum requests allowed in one renewal period. Leave unset for no request
  limit. Set to `0` to deny all requests
* `tokens` (integer, optional) - Maximum tokens allowed in one renewal period. Leave unset for no token
  limit. Set to `0` to deny all requests

## Attributes
In addition to the above arguments, the following attributes are exported:
* `create_time` (string) - Time the model service was created
* `created_by` (string) - Username of the user who created the model service
* `effective_owner` (string) - Username or group name of the model service owner
* `etag` (string) - Optimistic concurrency token returned on every read. To make an Update or
  Delete conditional, pass the last-read value in that request's `etag`
  field. In REST responses, this value is a base64 string; URL-encode it when
  setting the `etag` query parameter
* `metastore_id` (string) - Unique identifier of the metastore that contains the model service
* `name` (string) - Resource name of the model service.
  Format: `model-services/{catalog}.{schema}.{model_service}`.
  Each `{...}` component is capped at 255 characters individually.
  The server derives the name on Create from
  `parent` and `model_service_id`; it is required and immutable on Update,
  Get, and Delete
* `supported_api_types` (list of string) - API types supported across this service's destinations, such as
  `openai/v1/chat/completions`, `openai/v1/embeddings`, and
  `mlflow/v1/chat/completions`. Derived from the backing models and providers
  at read time
* `update_time` (string) - Time the model service was last modified
* `updated_by` (string) - Username of the user who last updated the model service

### InferenceTableConfig
* `is_deleted` (boolean) - Whether the referenced inference table has been deleted. The configuration
  remains visible so you can identify the broken dependency. Payload logging
  cannot continue until the table is restored or the configuration is updated
* `table` (string) - Resource name of the Unity Catalog table that receives the payload logs.
  Format: `tables/{catalog}.{schema}.{table}`

### ModelServiceConfigDestinationConfig
* `is_deleted` (boolean) - Whether the destination's backing model or model provider service has
  been deleted. The destination remains visible so you can identify the
  broken dependency. Requests cannot use this destination until the backing
  resource is restored or the destination is replaced

### ModelServiceConfigProvisionedThroughputConfig
* `model` (string) - Resource name of the Unity Catalog model served by the backing endpoint,
  in the form `models/{catalog}.{schema}.{model}`. Resolved from Model
  Serving when the model service is created or updated

## Import
As of Terraform v1.5, resources can be imported through configuration.
```hcl
import {
  id = "name"
  to = databricks_ai_gateway_model_service.this
}
```

If you are using an older version of Terraform, import the resource using the `terraform import` command as follows:
```sh
terraform import databricks_ai_gateway_model_service.this "name"
```

When using an account-level provider, Terraform does not pass `provider_config` to the provider during import, so pass the workspace ID in the resource identity instead of `id`. This requires Terraform 1.12 or later, and does not work with the `terraform import` command. Set the same workspace ID in the resource's `provider_config`. If the two differ, Terraform plans to replace the imported resource:
```hcl
import {
  to = databricks_ai_gateway_model_service.this
  identity = {
    id           = "name"
    workspace_id = "<workspace-id>"
  }
}

resource "databricks_ai_gateway_model_service" "this" {
  # ...
  provider_config = {
    workspace_id = "<workspace-id>"
  }
}
```