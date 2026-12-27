---
subcategory: "Security"
---
# databricks_token Resource

[API Documentation](https://docs.databricks.com/api/workspace/tokens)

This resource creates [Personal Access Tokens](https://docs.databricks.com/sql/user/security/personal-access-tokens.html) for the same user that is authenticated with the provider. Most likely you should use [databricks_obo_token](obo_token.md) to create [On-Behalf-Of tokens](https://docs.databricks.com/administration-guide/users-groups/service-principals.html#manage-personal-access-tokens-for-a-service-principal) for a [databricks_service_principal](service_principal.md) in Databricks workspaces on AWS. Databricks workspaces on other clouds use their own native OAuth token flows.

-> This resource needs a workspace-level provider, or an account-level provider with `provider_config.workspace_id` or the provider's `workspace_id` set.

## Example Usage

```hcl
// initialize provider in normal mode
provider "databricks" {
  alias = "created_workspace"

  host = databricks_mws_workspaces.this.workspace_url
}

// create PAT token to provision entities within workspace
resource "databricks_token" "pat" {
  provider = databricks.created_workspace
  comment  = "Terraform Provisioning"
  // 100 day token
  lifetime_seconds = 8640000
  scopes           = ["clusters", "sql"]
}

// output token for other modules
output "databricks_token" {
  value     = databricks_token.pat.token_value
  sensitive = true
}
```

A token can be automatically rotated by taking a dependency on the `time_rotating` resource:

```hcl
resource "time_rotating" "this" {
  rotation_days = 30
}

resource "databricks_token" "pat" {
  comment = "Terraform (created: ${time_rotating.this.rfc3339})"

  # Token is valid for 60 days but is rotated after 30 days.
  # Run `terraform apply` within 60 days to refresh before it expires.
  lifetime_seconds = 60 * 24 * 60 * 60
}
```

Autoscoping lets the workspace reduce unused token scopes. To request a token without autoscoping, set `disable_autoscoping` to `true` and omit `scopes`:

```hcl
resource "databricks_token" "without_autoscoping" {
  disable_autoscoping = true
}
```

## Argument Reference

The following arguments are available:

* `lifetime_seconds` - (Optional) (Integer) The lifetime of the token, in seconds. If no lifetime is specified, then expire time will be set to maximum allowed by the workspace configuration or platform.
* `comment` - (Optional) (String) Comment that will appear on the user's settings page for this token.
* `scopes` - (Optional) The API scopes the token was created with, as reported by the workspace. An empty list is rejected. Omit `scopes` to create a token without declared scopes. Use the exact scope names the workspace stores, for example `sql:restricted-query`, not `sql:query`. A change forces a new token. The workspace can report scopes that differ from the configuration. The provider then replaces the token, even when the configuration omits `scopes`. If the create response has different scopes, apply fails and the provider attempts to delete the token. If deletion fails, revoke the token using the ID in the error. When Terraform replaces a token, it deletes the old token first by default. To keep the old token if the new create fails, add `lifecycle { create_before_destroy = true }`.
* `disable_autoscoping` - (Optional) When true, the provider asks the workspace not to reduce unused token scopes. The provider sends this field only when true. When false or omitted and `scopes` is unset, the workspace default applies. Changing this field forces a new token. This setting has no effect when `scopes` is set, because the workspace never reduces explicitly configured scopes. The workspace may ignore this setting for short-lived tokens or when autoscoping is unavailable. Create responses do not reliably report whether the workspace stored this setting, and reads never report it. The provider cannot confirm the setting or detect changes made outside Terraform.
* `provider_config` - (Optional) Configure the provider for management through account provider. This block consists of the following fields:
  * `workspace_id` - (Required) Workspace ID which the resource belongs to. This workspace must be part of the account which the provider is configured with.

## Attribute Reference

In addition to all arguments above, the following attributes are exported:

* `effective_scopes` - The API scopes enforced by the workspace, when reported. These can be narrower than `scopes`. A change in `effective_scopes` alone never replaces the token.
* `id` - Canonical unique identifier for the token.
* `token_value` - **Sensitive** value of the newly-created token.

## Import

!> Importing this resource is not currently supported.
