---
subcategory: "Unity Catalog"
---
# databricks_ai_gateway_model_provider_service Resource
[![GA](https://img.shields.io/badge/Release_Stage-GA-green)](https://docs.databricks.com/aws/en/release-notes/release-types)

[API Documentation](https://docs.databricks.com/api/workspace/aigateway)

Manages a Unity Catalog model provider service. A model provider service defines how model services connect to an external model provider and which provider models they can access.

Model provider services are contained in a Unity Catalog schema and governed by Unity Catalog permissions. Supply provider credentials through a sensitive variable or another secure input instead of hardcoding them in your configuration.


## Example Usage
The following example creates a model provider service for a custom OpenAI-compatible provider. Pass `provider_api_key` through a secure input, such as the `TF_VAR_provider_api_key` environment variable.

```hcl
variable "provider_api_key" {
  type      = string
  sensitive = true
}

resource "databricks_ai_gateway_model_provider_service" "example" {
  parent                    = "schemas/main.default"
  model_provider_service_id = "custom_provider"
  comment                   = "Connects to a custom model provider"

  config = {
    provider_type = "EXTERNAL_MODEL_PROVIDER_TYPE_CUSTOM"

    targets = [{
      model            = "chat-model"
      native_api_types = ["openai/v1/chat/completions"]
    }]

    custom = {
      direct = {
        base_url = "https://api.example.com/v1"
        api_key  = { plaintext = var.provider_api_key }
      }
    }
  }
}
```


## Arguments
The following arguments are supported:
* `model_provider_service_id` (string, required) - Name of the model provider service within the parent schema. The name must
  not contain periods, spaces, forward slashes, percent signs, or control
  characters, must not end in `_DO_NOT_MODIFY`, and must not exceed 241
  characters. It is stored in lowercase
* `parent` (string, required) - Name of the parent schema.
  Format: `schemas/{catalog}.{schema}`.
  Each `{...}` component is capped at 255 characters individually
* `comment` (string, optional) - User-provided description
* `config` (ModelProviderServiceConfig, optional) - Provider authentication, exposed models, request-forwarding controls, rate
  limits, and payload logging. Required on Create. On Update, it is required
  only when `config` or one of its subpaths appears in `update_mask`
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

### ModelProviderServiceConfig
* `allow_all_targets` (boolean, optional) - When true, allows models from the provider's built-in model catalog in
  addition to explicit `targets`. When false, only models listed in `targets`
  are routable. Defaults to false. CUSTOM providers have no built-in model
  catalog and must leave this false and list their models in `targets`
* `amazon_bedrock` (ModelProviderServiceConfigAmazonBedrockProviderConfig, optional) - Configuration for Amazon Bedrock. Set this field when `provider_type` is
  `EXTERNAL_MODEL_PROVIDER_TYPE_AMAZON_BEDROCK`
* `anthropic` (ModelProviderServiceConfigAnthropicProviderConfig, optional) - Configuration for Anthropic. Set this field when `provider_type` is
  `EXTERNAL_MODEL_PROVIDER_TYPE_ANTHROPIC`
* `azure_openai` (ModelProviderServiceConfigAzureOpenAiProviderConfig, optional) - Configuration for Azure OpenAI. Set this field when `provider_type` is
  `EXTERNAL_MODEL_PROVIDER_TYPE_AZURE_OPENAI`
* `bedrock_mantle` (ModelProviderServiceConfigAmazonBedrockProviderConfig, optional) - Configuration for Amazon Bedrock Mantle, with the same fields as
  `amazon_bedrock`. Set this field when `provider_type` is
  `EXTERNAL_MODEL_PROVIDER_TYPE_BEDROCK_MANTLE`
* `custom` (ModelProviderServiceConfigCustomProviderConfig, optional) - Configuration for a custom OpenAI-compatible provider. Set this field when
  `provider_type` is `EXTERNAL_MODEL_PROVIDER_TYPE_CUSTOM`
* `forward_headers` (boolean, optional) - Whether to forward incoming HTTP headers to the upstream provider. Defaults
  to false and is configured for the entire provider service, not per request.
  Upstream authentication is configured separately in the provider-specific
  configuration
* `forward_query_parameters` (boolean, optional) - Whether to forward incoming query parameters to the upstream provider.
  Defaults to false and is configured for the entire provider service, not
  per request
* `forward_unmanaged_paths` (boolean, optional) - Whether to proxy paths that AI Gateway does not recognize as configured
  provider-native API types. Defaults to false. When true, these paths are
  forwarded unchanged to the upstream provider. When false, only
  recognized API paths are served. Enabling this broadens the upstream API
  surface exposed through the provider service. AI Gateway cannot evaluate
  Service Policies on opaque unmanaged requests, so unmanaged requests are
  rejected whenever Service Policies are attached to this securable
* `gemini_enterprise` (ModelProviderServiceConfigGeminiEnterpriseProviderConfig, optional) - Configuration for Google Gemini Enterprise. Set this field when
  `provider_type` is `EXTERNAL_MODEL_PROVIDER_TYPE_GEMINI_ENTERPRISE`
* `inference_table` (InferenceTableConfig, optional) - Payload logging configuration for requests sent directly to this provider
  service. Requests routed through a model service are captured by that model
  service's inference table instead
* `microsoft_foundry` (ModelProviderServiceConfigMicrosoftFoundryProviderConfig, optional) - Configuration for Microsoft Foundry. Set this field when
  `provider_type` is `EXTERNAL_MODEL_PROVIDER_TYPE_MICROSOFT_FOUNDRY`
* `openai` (ModelProviderServiceConfigOpenAiProviderConfig, optional) - Configuration for OpenAI. Set this field when `provider_type` is
  `EXTERNAL_MODEL_PROVIDER_TYPE_OPENAI`
* `pricing` (ModelProviderServiceConfigProviderPricingConfig, optional) - Pricing configuration for this provider service. An explicitly empty
  configuration is retained on Create and Update and applies no adjustment
* `provider_type` (string, optional) - External model provider. Required on Create and immutable thereafter. Set
  the matching provider-specific configuration, such as `openai`,
  `azure_openai`, or `amazon_bedrock`. Possible values are: `EXTERNAL_MODEL_PROVIDER_TYPE_AMAZON_BEDROCK`, `EXTERNAL_MODEL_PROVIDER_TYPE_ANTHROPIC`, `EXTERNAL_MODEL_PROVIDER_TYPE_AZURE_OPENAI`, `EXTERNAL_MODEL_PROVIDER_TYPE_BEDROCK_MANTLE`, `EXTERNAL_MODEL_PROVIDER_TYPE_CUSTOM`, `EXTERNAL_MODEL_PROVIDER_TYPE_GEMINI_ENTERPRISE`, `EXTERNAL_MODEL_PROVIDER_TYPE_MICROSOFT_FOUNDRY`, `EXTERNAL_MODEL_PROVIDER_TYPE_OPENAI`
* `rate_limits` (list of RateLimit, optional) - Rate limits for requests sent directly to this provider service. Requests
  routed through a model service use that model service's rate limits instead
* `targets` (list of ModelProviderServiceConfigModelTargetConfig, optional) - Models and provider-native API types exposed by this provider service. Each
  entry must include at least one `native_api_types` value. When
  `allow_all_targets` is false, at least one entry is required and model
  service destinations can reference only listed models. When
  `allow_all_targets` is true, models from the provider's built-in model
  catalog are also routable. CUSTOM providers must explicitly list their
  models here and cannot enable `allow_all_targets`

### ModelProviderServiceConfigAmazonBedrockProviderConfig
* `direct` (ModelProviderServiceConfigAmazonBedrockProviderDirectConfig, optional) - Amazon Bedrock region and authentication configuration

### ModelProviderServiceConfigAmazonBedrockProviderDirectConfig
* `aws_access_key` (ModelProviderServiceConfigAwsAccessKey, optional) - AWS access-key-pair authentication. Set `access_key_id` and
  `secret_access_key.plaintext`. Mutually exclusive with
  `service_credential`
* `region` (string, optional) - AWS region where the Bedrock endpoint is hosted (e.g., `us-east-1`).
  Required on Create
* `service_credential` (ModelProviderServiceConfigServiceCredential, optional) - Reference to a Unity Catalog service credential authorizing Bedrock
  requests. On Create, supply `service_credential.name` in the form
  `credentials/{name}`. Required on Create when using service-credential
  authentication; mutually exclusive with `aws_access_key`. The credential
  is referenced by name; its value is not carried here. Only
  supported on AWS-hosted workspaces

### ModelProviderServiceConfigAnthropicProviderConfig
* `direct` (ModelProviderServiceConfigAnthropicProviderDirectConfig, optional) - Direct authentication with an API key supplied in
  `direct.api_key.plaintext`. Required unless `relayed` is set
* `relayed` (ModelProviderServiceConfigAnthropicProviderRelayedConfig, optional) - Relayed authentication. Each inference request supplies the caller's
  OAuth token, which is forwarded to Anthropic. No Anthropic credential is
  stored. Mutually exclusive with `direct`

### ModelProviderServiceConfigAnthropicProviderDirectConfig
* `api_key` (ModelProviderServiceConfigProviderSecret, optional) - Anthropic API key. Required when creating the service. Supply the value
  in `api_key.plaintext`

### ModelProviderServiceConfigAwsAccessKey
* `access_key_id` (string, optional) - AWS access key ID. Required on Create when using access-key auth. Treated as
  username-equivalent (not a secret value): round-trips on reads and is
  scrubbed from audit logs
* `secret_access_key` (ModelProviderServiceConfigProviderSecret, optional) - AWS secret access key paired with `access_key_id`. Required when creating
  a service with access-key authentication. Supply the value in
  `secret_access_key.plaintext`

### ModelProviderServiceConfigAzureOpenAiProviderConfig
* `direct` (ModelProviderServiceConfigAzureOpenAiProviderDirectConfig, optional) - Azure OpenAI endpoint and authentication configuration

### ModelProviderServiceConfigAzureOpenAiProviderDirectConfig
* `api_key` (ModelProviderServiceConfigProviderSecret, optional) - Azure OpenAI API key. Supply the value in `api_key.plaintext`. Mutually
  exclusive with Entra ID and Unity Catalog service credential
  authentication
* `base_url` (string, optional) - Full Azure OpenAI endpoint base URL, e.g.
  `https://myresource.openai.azure.com`. Required on Create
* `entra_service_principal` (ModelProviderServiceConfigEntraServicePrincipal, optional) - Entra ID service-principal authentication. Set `tenant_id`, `client_id`,
  and `client_secret.plaintext`. Mutually exclusive with `api_key` and
  `service_credential`
* `service_credential` (ModelProviderServiceConfigServiceCredential, optional) - Reference to a Unity Catalog service credential authorizing Azure OpenAI
  requests. On Create, supply `service_credential.name` in the form
  `credentials/{name}`. Required on Create when using service-credential
  authentication; mutually exclusive with `api_key` and
  `entra_service_principal`. The credential is referenced by name; its value
  is not carried here. Only supported on Azure-hosted workspaces

### ModelProviderServiceConfigCustomProviderApiKeyHeaderAuth
* `api_key_name` (string, optional) - HTTP header name that carries the API key on outbound requests (e.g.,
  `Ocp-Apim-Subscription-Key`). The value forwarded under this header is
  supplied via `api_key_value`
* `api_key_value` (ModelProviderServiceConfigProviderSecret, optional) - Secret value forwarded under the `api_key_name` header on outbound
  requests. Supply the value in `api_key_value.plaintext`

### ModelProviderServiceConfigCustomProviderConfig
* `direct` (ModelProviderServiceConfigCustomProviderDirectConfig, optional) - Endpoint and authentication configuration for the custom provider

### ModelProviderServiceConfigCustomProviderDirectConfig
* `api_key` (ModelProviderServiceConfigProviderSecret, optional) - Bearer token forwarded in the `Authorization` header. Supply the value
  in `api_key.plaintext`
* `base_url` (string, optional) - Endpoint URL of the OpenAI-compatible service (e.g.,
  `https://api.example.com/v1`). Required on Create
* `header_auth` (ModelProviderServiceConfigCustomProviderApiKeyHeaderAuth, optional) - Header-based API-key auth: the secret is forwarded on outbound requests
  under a caller-chosen HTTP header rather than as an `Authorization`
  bearer token. Set this instead of `api_key` for header auth

### ModelProviderServiceConfigEntraServicePrincipal
* `client_id` (string, optional) - Entra ID client (application) ID. Required on Create
* `client_secret` (ModelProviderServiceConfigProviderSecret, optional) - Entra ID client secret. Supply the value in `client_secret.plaintext`
* `tenant_id` (string, optional) - Entra ID (Azure AD) tenant ID. Required on Create

### ModelProviderServiceConfigGeminiEnterpriseProviderConfig
* `direct` (ModelProviderServiceConfigGeminiEnterpriseProviderDirectConfig, optional) - Gemini Enterprise project, region, and authentication configuration

### ModelProviderServiceConfigGeminiEnterpriseProviderDirectConfig
* `api_key` (ModelProviderServiceConfigProviderSecret, optional) - Google Gemini Enterprise API key. Required when creating the service.
  Supply the value in `api_key.plaintext`
* `project_id` (string, optional) - GCP project ID hosting the Gemini Enterprise endpoint. Required on Create
* `region` (string, optional) - GCP region of the Gemini Enterprise endpoint (e.g., `us-central1`).
  Required on Create
* `service_credential` (ModelProviderServiceConfigServiceCredential, optional) - Reference to a Unity Catalog service credential authorizing Gemini
  Enterprise requests. On Create, supply `service_credential.name` as
  `credentials/{name}`; required when using service-credential
  authentication and mutually exclusive with `api_key`. The credential is
  referenced by name; its value is not carried here. On read, the resolved
  `id` and `is_deleted` are also populated. Supported only on GCP-hosted
  workspaces

### ModelProviderServiceConfigMicrosoftFoundryProviderConfig
* `direct` (ModelProviderServiceConfigMicrosoftFoundryProviderDirectConfig, optional) - Microsoft Foundry endpoint and authentication configuration

### ModelProviderServiceConfigMicrosoftFoundryProviderDirectConfig
* `api_key` (ModelProviderServiceConfigProviderSecret, optional) - Microsoft Foundry API key. Supply the value in `api_key.plaintext`.
  Mutually exclusive with Entra ID and Unity Catalog service credential
  authentication
* `base_url` (string, optional) - Microsoft Foundry endpoint URL. Required on Create
* `entra_service_principal` (ModelProviderServiceConfigEntraServicePrincipal, optional) - Entra ID service-principal authentication. Set `tenant_id`, `client_id`,
  and `client_secret.plaintext`. Mutually exclusive with `api_key` and
  `service_credential`
* `service_credential` (ModelProviderServiceConfigServiceCredential, optional) - Reference to a Unity Catalog service credential authorizing Microsoft
  Foundry requests. On Create, supply `service_credential.name` in the form
  `credentials/{name}`. Required on Create when using service-credential
  authentication; mutually exclusive with `api_key` and
  `entra_service_principal`. The credential is referenced by name; its value
  is not carried here. Only supported on Azure-hosted workspaces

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

### ModelProviderServiceConfigOpenAiProviderConfig
* `direct` (ModelProviderServiceConfigOpenAiProviderDirectConfig, optional) - OpenAI configuration with an API key supplied in the request

### ModelProviderServiceConfigOpenAiProviderDirectConfig
* `api_key` (ModelProviderServiceConfigProviderSecret, optional) - OpenAI API key. Required when creating the service. Supply the value in
  `api_key.plaintext`
* `base_url` (string, optional) - Optional custom base URL. Defaults to `https://api.openai.com/v1`. Use for
  OpenAI-API-compatible third-party endpoints or in-network proxies
* `organization` (string, optional) - Optional OpenAI organization ID. When set, the platform forwards it as
  the `OpenAI-Organization` header

### ModelProviderServiceConfigProviderPricingConfig
* `default_discount_basis_points` (integer, optional) - Provider-wide adjustment to external-model spend estimates in basis points:
  2000 = 20% off; -2000 = a 20% markup. Negative values have no lower bound
  beyond the int32 range. Values cannot exceed 10000 (100% off). An omitted
  value or zero leaves the estimate unchanged

### ModelProviderServiceConfigProviderSecret
* `plaintext` (string, optional) - Inline plaintext credential. The value is write-only and never
  round-trips on reads. Get and List responses omit `plaintext`; the
  enclosing secret object remains present to indicate that a secret is
  configured
* `secret_reference` (ModelProviderServiceConfigSecretReference, optional) - Reference to a customer-owned UC Secret that carries this secret value.
  The value is read at invoke time under the model provider service
  owner's access and is never copied onto the model provider service, so
  rotating the UC Secret takes effect with no change to the model provider
  service. On Create, supply `secret_reference.name` as
  `secrets/{catalog}.{schema}.{secret}`

### ModelProviderServiceConfigSecretReference
* `name` (string, required) - Resource name of the bound UC Secret, in the form
  `secrets/{catalog}.{schema}.{secret}`. On Create the caller supplies the
  name here. On read it reflects the secret's current name at read time

### ModelProviderServiceConfigServiceCredential
* `name` (string, required) - Resource name of the bound Unity Catalog service credential, in the form
  `credentials/{name}`. Supply this field when creating the service or
  rebinding its credential. On read, it reflects the credential's current
  name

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
* `create_time` (string) - Time the provider service was created
* `created_by` (string) - Username of the user who created the model provider service
* `effective_owner` (string) - Username or group name of the model provider service owner
* `etag` (string) - Optimistic concurrency token returned on every read. To make an Update or
  Delete conditional, pass the last-read value in that request's `etag`
  field. In REST responses, this value is a base64 string; URL-encode it when
  setting the `etag` query parameter
* `metastore_id` (string) - Unique identifier of the metastore that contains the model provider service
* `name` (string) - Resource name of the provider service.
  Format: `model-provider-services/{catalog}.{schema}.{model_provider_service}`.
  Each `{...}` component is capped at 255 characters individually.
  The server derives the name on Create from
  `parent` and `model_provider_service_id`; it is required and immutable on
  Update, Get, and Delete
* `update_time` (string) - Time the provider service was last modified
* `updated_by` (string) - Username of the user who last updated the model provider service

### InferenceTableConfig
* `is_deleted` (boolean) - Whether the referenced inference table has been deleted. The configuration
  remains visible so you can identify the broken dependency. Payload logging
  cannot continue until the table is restored or the configuration is updated
* `table` (string) - Resource name of the Unity Catalog table that receives the payload logs.
  Format: `tables/{catalog}.{schema}.{table}`

## Import
As of Terraform v1.5, resources can be imported through configuration.
```hcl
import {
  id = "name"
  to = databricks_ai_gateway_model_provider_service.this
}
```

If you are using an older version of Terraform, import the resource using the `terraform import` command as follows:
```sh
terraform import databricks_ai_gateway_model_provider_service.this "name"
```

When using an account-level provider, Terraform does not pass `provider_config` to the provider during import, so pass the workspace ID in the resource identity instead of `id`. This requires Terraform 1.12 or later, and does not work with the `terraform import` command. Set the same workspace ID in the resource's `provider_config`. If the two differ, Terraform plans to replace the imported resource:
```hcl
import {
  to = databricks_ai_gateway_model_provider_service.this
  identity = {
    id           = "name"
    workspace_id = "<workspace-id>"
  }
}

resource "databricks_ai_gateway_model_provider_service" "this" {
  # ...
  provider_config = {
    workspace_id = "<workspace-id>"
  }
}
```