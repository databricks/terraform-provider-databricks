---
subcategory: "Unity Catalog"
---
# databricks_policy_info Resource
[![GA](https://img.shields.io/badge/Release_Stage-GA-green)](https://docs.databricks.com/aws/en/release-notes/release-types)

[API Documentation](https://docs.databricks.com/api/workspace/policies)

Attribute-Based Access Control (ABAC) policies in Unity Catalog provide high leverage governance for enforcing compliance policies. With ABAC policies, access is controlled in a hierarchical and scalable manner, based on data attributes rather than specific resources, enabling more flexible and comprehensive access control.

ABAC policies in Unity Catalog support conditions on governance tags and the user identity. Callers must have the `MANAGE` privilege on a securable to view, create, update, or delete ABAC policies.

### Policy Components

ABAC policies consist of:
- **Conditions**: Define when the policy applies based on governance tags and the user identity
- **Actions**: What operations to be taken when policy condition meets. Supported actions include applying a row filter or a column mask to a table
- **Scope**: The securable hierarchy (a catalog, a schema or a table) in which the policy could take effect.

### Supported Securables

ABAC policies can be applied to the following securable types:
- Catalogs
- Schemas
- Tables



## Example Usage
### Row Filter Policy

```hcl
resource "databricks_policy_info" "pii_row_filter" {
  on_securable_type     = "CATALOG"
  on_securable_fullname = "main"
  name                  = "pii_data_policy"

  policy_type           = "POLICY_TYPE_ROW_FILTER"
  for_securable_type    = "TABLE"
  to_principals         = ["account users"]
  
  # Condition for when the policy applies
  when_condition = "hasTag('pii')"
  
  # Match specific columns
  match_columns = [
    {
      condition = "hasTag('pii')"
      alias     = "pii_col"
    }
  ]
  
  # Row filter function to apply
  row_filter = {
    function_name = "main.filters.mask_pii_rows"
    using = [
      {
        alias = "pii_col"
      }
    ]
  }
}
```

### Column Mask Policy

```hcl
resource "databricks_policy_info" "sensitive_column_mask" {
  on_securable_type     = "SCHEMA"
  on_securable_fullname = "main.finance"
  name                  = "sensitive_data_mask"

  policy_type           = "POLICY_TYPE_COLUMN_MASK"
  for_securable_type    = "TABLE"
  to_principals         = ["account users"]
  except_principals     = ["finance_admins"]
  
  # Condition for when the policy applies
  when_condition = "hasTag('pii')"
  
  # Match columns to mask
  match_columns = [
    {
      condition = "hasTag('pii')"
      alias     = "sensitive_col"
    }
  ]
  
  # Column mask function to apply
  column_mask = {
    function_name = "main.masks.redact_sensitive"
    on_column     = "sensitive_col"
    using = [
      {
        constant = "4"
      }
    ]
  }
}
```



## Arguments
The following arguments are supported:
* `for_securable_type` (string, required) - Type of securables that the policy should take effect on.
  Required on create and optional on update. Possible values are: `AGENT_SERVICE`, `CATALOG`, `CLEAN_ROOM`, `CONNECTION`, `CREDENTIAL`, `EXTERNAL_LOCATION`, `EXTERNAL_METADATA`, `FEATURE`, `FUNCTION`, `MCP_SERVICE`, `METASTORE`, `MODEL`, `MODEL_PROVIDER_SERVICE`, `MODEL_SERVICE`, `PIPELINE`, `PROVIDER`, `RECIPIENT`, `SCHEMA`, `SHARE`, `SKILL`, `STAGING_TABLE`, `STORAGE_CREDENTIAL`, `TABLE`, `VOLUME`
* `policy_type` (string, required) - Type of the policy. Required on create. Possible values are: `POLICY_TYPE_COLUMN_MASK`, `POLICY_TYPE_DENY`, `POLICY_TYPE_GRANT`, `POLICY_TYPE_ROW_FILTER`, `POLICY_TYPE_SERVICE`
* `to_principals` (list of string, required) - List of user or group names that the policy applies to.
  Required on create and optional on update
* `column_mask` (ColumnMaskOptions, optional) - Options for column mask policies. Valid only if `policy_type` is `POLICY_TYPE_COLUMN_MASK`.
  Required on create and optional on update. When specified on update,
  the new options will replace the existing options as a whole
* `comment` (string, optional) - Optional description of the policy
* `deny` (DenyOptions, optional) - Options for deny policies. Valid only if `policy_type` is `POLICY_TYPE_DENY`.
  Required on create and optional on update. When specified on update,
  the new options will replace the existing options as a whole
* `except_principals` (list of string, optional) - Optional list of user or group names that should be excluded from the policy
* `grant` (GrantOptions, optional) - Options for grant policies. Valid only if `policy_type` is `POLICY_TYPE_GRANT`.
  Required on create and optional on update. When specified on update,
  the new options will replace the existing options as a whole
* `match_columns` (list of MatchColumn, optional) - Optional list of condition expressions used to match table columns.
  Only valid when `for_securable_type` is `TABLE`.
  When specified, the policy only applies to tables whose columns satisfy all match conditions
* `name` (string, optional) - Name of the policy. Required on create and optional on update.
  To rename the policy, set `name` to a different value on update
* `on_securable_fullname` (string, optional) - Full name of the securable on which the policy is defined.
  Required on create
* `on_securable_type` (string, optional) - Type of the securable on which the policy is defined. Supported types depend on
  `policy_type`:
  - Row filter and column mask policies support `METASTORE`, `CATALOG`, `SCHEMA` and `TABLE`.
  - Grant and deny policies support `METASTORE`, `CATALOG`, `SCHEMA`, `MODEL`,
  `MODEL_SERVICE`, `MODEL_PROVIDER_SERVICE`, `MCP_SERVICE`, `AGENT_SERVICE` and `SKILL`.
  - Service policies support `METASTORE`, `CATALOG`, `SCHEMA`, `MODEL_SERVICE`,
  `MODEL_PROVIDER_SERVICE` and `MCP_SERVICE`.
  Required on create. Possible values are: `AGENT_SERVICE`, `CATALOG`, `CLEAN_ROOM`, `CONNECTION`, `CREDENTIAL`, `EXTERNAL_LOCATION`, `EXTERNAL_METADATA`, `FEATURE`, `FUNCTION`, `MCP_SERVICE`, `METASTORE`, `MODEL`, `MODEL_PROVIDER_SERVICE`, `MODEL_SERVICE`, `PIPELINE`, `PROVIDER`, `RECIPIENT`, `SCHEMA`, `SHARE`, `SKILL`, `STAGING_TABLE`, `STORAGE_CREDENTIAL`, `TABLE`, `VOLUME`
* `row_filter` (RowFilterOptions, optional) - Options for row filter policies. Valid only if `policy_type` is `POLICY_TYPE_ROW_FILTER`.
  Required on create and optional on update. When specified on update,
  the new options will replace the existing options as a whole
* `service` (ServiceOptions, optional) - Options for service policies. Valid only if `policy_type` is `POLICY_TYPE_SERVICE`.
  Required on create and optional on update. When specified on update,
  the new options will replace the existing options as a whole
* `when_condition` (string, optional) - Optional condition when the policy should take effect
* `provider_config` (ProviderConfig, optional) - Configure the provider for management through account provider.

### ProviderConfig
* `workspace_id` (string,optional) - Workspace ID which the resource belongs to. This workspace must be part of the account which the provider is configured with.

### ColumnMaskOptions
* `function_name` (string, required) - The fully qualified name of the column mask function.
  The function is called on each row of the target table.
  The function's first argument and its return type should match the type of the masked column.
  Required on create and update
* `on_column` (string, required) - The alias of the column to be masked. The alias must refer to one of matched columns.
  The values of the column is passed to the column mask function as the first argument.
  Required on create and update
* `using` (list of FunctionArgument, optional) - Optional list of column aliases or constant literals to be passed as additional arguments to the column mask function.
  The type of each column should match the positional argument of the column mask function

### ColumnTagValueExtraction
* `column_alias` (string, required) - The alias from MATCH COLUMNS that identifies the column
* `tag_key` (string, required) - 1024 matches the max_length on FunctionArgument.constant above

### DenyOptions
* `privileges` (list of string, required) - List of privileges to deny.
  When any of these privileges are requested, the policy will deny access
  if the principal and condition match.
  Required on create and update

### FunctionArgExpression
* `tag_introspection` (TagIntrospectionExpression, optional) - An expression that introspects tags at query time

### FunctionArgument
* `alias` (string, optional) - The alias of a matched column
* `constant` (string, optional) - A constant literal
* `function_arg_expression` (FunctionArgExpression, optional) - An expression evaluated at query time. Wraps per-request expression variants
  (e.g., tag introspection) so new variants can be added without extending the
  FunctionArgument oneof

### GovernedTagReference
* `tag_key` (string, required) - The governed tag key
* `tag_value` (string, optional) - The governed tag value, when the policy references a specific value

### GrantOptions
* `privileges` (list of string, required) - List of privileges to grant.
  When any of these privileges are requested, the policy will grant access
  if the principal and condition match.
  Required on create and update

### MatchColumn
* `alias` (string, optional) - Optional alias of the matched column
* `condition` (string, optional) - The condition expression used to match a table column

### RowFilterOptions
* `function_name` (string, required) - The fully qualified name of the row filter function.
  The function is called on each row of the target table. It should return a boolean value
  indicating whether the row should be visible to the user.
  Required on create and update
* `using` (list of FunctionArgument, optional) - Optional list of column aliases or constant literals to be passed as arguments to the row filter function.
  The type of each column should match the positional argument of the row filter function

### ServiceOptions
* `mode` (string, required) - Whether policy outcomes are enforced or only recorded. Possible values are: `ENFORCE`, `LOG`
* `builtin` (ServiceOptionsBuiltin, optional) - A Databricks-provided policy
* `conversation_window` (ServiceOptionsConversationWindow, optional) - Conversation history made available to the policy evaluator. Supported only for policies on
  model services and model provider services, and requires the PRE_CALL phase unless the policy
  is external. Not supported for sensitive-data or HALLUCINATION policies.
  
  How the window applies depends on the policy:
  - LLM judges (built-in and custom) evaluate the windowed conversation in PRE_CALL. In
  POST_CALL they evaluate only the response.
  - External policies receive the model request trimmed to the window, in both phases.
  - SQL and Python functions receive the windowed conversation in `event.context.conversation`,
  in both phases. The rest of `event` is not trimmed.
  
  If unset, the entire conversation is made available, the same as an empty window
* `custom` (ServiceOptionsCustom, optional) - A user-defined policy, such as a Unity Catalog function or an LLM judge with your prompt
* `external` (ServiceOptionsExternal, optional) - A policy evaluated by a partner or another external provider
* `phases` (list of string, optional) - Invocation phases in which the policy runs. Required for every policy except SQL and Python
  function policies, which always run in both PRE_CALL and POST_CALL and distinguish them with
  `event.type`; for those, leave it unset or specify both
* `rank` (integer, optional) - Order in which policies that apply to the same invocation run, from 1 to 100. Lower ranks run
  first on the request and last on the response. If unset, the policy runs after all ranked
  policies on the request and before them on the response
* `stream_mode` (string, optional) - How POST_CALL policies are evaluated on streamed responses. If unset, responses use full
  response evaluation (FULLY_BUFFERED) and do not stream. Applies when the policy and request
  support streaming evaluation. Not supported for policies on MCP services. Possible values are: `FULLY_BUFFERED`, `WINDOWED_SYNC`

### ServiceOptionsBuiltin
* `llm_judge` (ServiceOptionsBuiltinLlmJudge, optional) - A Databricks-provided LLM judge
* `sensitive_data` (ServiceOptionsBuiltinSensitiveData, optional) - Deterministic sensitive-data detection

### ServiceOptionsBuiltinLlmJudge
* `guardrail` (string, required) - Databricks-provided guardrail to run. Possible values are: `HALLUCINATION`, `JAILBREAK`, `UNSAFE_CONTENT`
* `model_service_name` (string, required) - Resource name of the model service that evaluates the request or response, in the form
  `model-services/{catalog}.{schema}.{model_service}`

### ServiceOptionsBuiltinSensitiveData
* `action` (string, required) - Action taken when a selected data category is detected: BLOCK, MASK, or ASK. ASK is
  supported only for MCP services and only in the PRE_CALL phase. Possible values are: `ASK`, `BLOCK`, `MASK`
* `classifiers` (list of ServiceOptionsBuiltinSensitiveDataClassifier, required) - One to 15 data classifiers to apply. Classifier names must be unique.
  A PATCH request that selects only `service.builtin.sensitive_data.action` in the update
  mask can omit this field. The policy keeps its stored classifiers

### ServiceOptionsBuiltinSensitiveDataClassifier
* `classifier_name` (string, required) - Resource name of a built-in data classifier, in the form
  `classifiers/system.data_classification.{classifier}`, such as
  `classifiers/system.data_classification.us_ssn`. The classifier name must be lowercase

### ServiceOptionsConversationWindow
* `max_turns` (integer, optional) - Maximum number of recent conversation turns made available to the evaluator, from 1 to 100.
  Unset means the entire conversation

### ServiceOptionsCustom
* `llm_judge` (ServiceOptionsCustomLlmJudge, optional) - A Unity Catalog model service that evaluates requests or responses against your prompt
* `python_function` (ServiceOptionsCustomPythonFunction, optional) - A Python Unity Catalog function
* `sql_function` (ServiceOptionsCustomSqlFunction, optional) - A SQL Unity Catalog function

### ServiceOptionsCustomLlmJudge
* `action` (string, required) - Action taken when the judge detects a violation: BLOCK or ASK. ASK is supported only
  for MCP services and only in the PRE_CALL phase. Possible values are: `ASK`, `BLOCK`, `MASK`
* `model_service_name` (string, required) - Resource name of the model service that evaluates the request or response, in the form
  `model-services/{catalog}.{schema}.{model_service}`
* `prompt` (string, required) - Policy prompt evaluated by the LLM judge. Must not exceed 8 KiB

### ServiceOptionsCustomPythonFunction
* `function_name` (string, required) - Resource name of the existing Python Unity Catalog function, in the form
  `functions/{catalog}.{schema}.{function}`
* `config` (object, optional) - Configuration supplied to the Python function as its `config` argument. Up to 32 entries
  with keys of up to 256 characters; the serialized configuration must not exceed 8 KiB

### ServiceOptionsCustomSqlFunction
* `function_name` (string, required) - Resource name of the existing Unity Catalog function, in the form
  `functions/{catalog}.{schema}.{function}`. The function must take one VARIANT parameter
  (`event`) or two (`event`, `config`) and return VARIANT or STRUCT

### ServiceOptionsExternal
* `connection_name` (string, required) - Resource name of the Unity Catalog connection used to call the external provider, in the form
  `connections/{catalog}.{schema}.{connection}`
* `path` (string, optional) - Subpath appended to the connection's base URL. If unset, `/` is used
* `policy_config` (string, optional) - Provider-specific configuration supplied on every evaluation, as a JSON object
* `timeout` (string, optional) - Maximum external evaluation time, from 1ms to 10s. If unset, 5 seconds is used

### TagIntrospectionExpression
* `column_tag_value` (ColumnTagValueExtraction, optional) - Extracts the value of a column-level tag
* `tag_value` (TagValueExtraction, optional) - Extracts the value of a securable-level tag

### TagValueExtraction
* `tag_key` (string, required) - 1024 matches the max_length on FunctionArgument.constant above

## Attributes
In addition to the above arguments, the following attributes are exported:
* `created_at` (integer) - Time at which the policy was created, in epoch milliseconds. Output only
* `created_by` (string) - Username of the user who created the policy. Output only
* `governed_tags` (list of GovernedTagReference) - Governed tag keys and values referenced by this policy's conditions and function arguments. Output only
* `id` (string) - Unique identifier of the policy. This field is output only and is generated by the system
* `updated_at` (integer) - Time at which the policy was last modified, in epoch milliseconds. Output only
* `updated_by` (string) - Username of the user who last modified the policy. Output only

### ServiceOptionsBuiltinLlmJudge
* `is_deleted` (boolean) - Whether the referenced model service has been deleted or can no longer be found. If its
  name can no longer be determined, `model_service_name` is empty

### ServiceOptionsCustomLlmJudge
* `is_deleted` (boolean) - Whether the referenced model service has been deleted or can no longer be found. If its
  name can no longer be determined, `model_service_name` is empty

### ServiceOptionsCustomPythonFunction
* `is_deleted` (boolean) - Whether the referenced function has been deleted or can no longer be found. If its name
  can no longer be determined, `function_name` is empty

### ServiceOptionsCustomSqlFunction
* `is_deleted` (boolean) - Whether the referenced function has been deleted or can no longer be found. If its name
  can no longer be determined, `function_name` is empty

### ServiceOptionsExternal
* `is_deleted` (boolean) - Whether the referenced connection has been deleted or can no longer be found. If its name
  can no longer be determined, `connection_name` is empty

## Import
As of Terraform v1.5, resources can be imported through configuration.
```hcl
import {
  id = "on_securable_type,on_securable_fullname,name"
  to = databricks_policy_info.this
}
```

If you are using an older version of Terraform, import the resource using the `terraform import` command as follows:
```sh
terraform import databricks_policy_info.this "on_securable_type,on_securable_fullname,name"
```

When using an account-level provider, Terraform does not pass `provider_config` to the provider during import, so pass the workspace ID in the resource identity instead of `id`. This requires Terraform 1.12 or later, and does not work with the `terraform import` command. Set the same workspace ID in the resource's `provider_config`. If the two differ, Terraform plans to replace the imported resource:
```hcl
import {
  to = databricks_policy_info.this
  identity = {
    id           = "on_securable_type,on_securable_fullname,name"
    workspace_id = "<workspace-id>"
  }
}

resource "databricks_policy_info" "this" {
  # ...
  provider_config = {
    workspace_id = "<workspace-id>"
  }
}
```