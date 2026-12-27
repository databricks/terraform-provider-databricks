---
subcategory: "Security"
---
# databricks_obo_token Resource

[API Documentation](https://docs.databricks.com/api/workspace/tokenmanagement)

This resource creates [On-Behalf-Of tokens](https://docs.databricks.com/administration-guide/users-groups/service-principals.html#manage-personal-access-tokens-for-a-service-principal) for a [databricks_service_principal](service_principal.md) in Databricks workspaces on AWS and GCP.  In general it's best to use OAuth authentication using client ID and secret, and use this resource mostly for integrations that doesn't support OAuth.

-> This resource needs a workspace-level provider, or an account-level provider with `provider_config.workspace_id` or the provider's `workspace_id` set.

~> To create On-Behalf-Of token for Azure Service Principal, configure Terraform provider to use Azure service principal's client ID and secret, and use `databricks_token` resource to create a personal access token.

## Example Usage

Creating a token for a narrowly-scoped service principal, that would be the only one (besides admins) allowed to use PAT token in this given workspace, keeping your automated deployment highly secure.

-> A given declaration of `databricks_permissions.token_usage` would OVERWRITE permissions to use PAT tokens from any existing groups with token usage permissions such as the `users` group. To avoid this, be sure to include any desired groups in additional `access_control` blocks in the Terraform configuration file.

```hcl
resource "databricks_service_principal" "this" {
  display_name = "Automation-only SP"
}

resource "databricks_permissions" "token_usage" {
  authorization = "tokens"
  access_control {
    service_principal_name = databricks_service_principal.this.application_id
    permission_level       = "CAN_USE"
  }
}

resource "databricks_obo_token" "this" {
  depends_on       = [databricks_permissions.token_usage]
  application_id   = databricks_service_principal.this.application_id
  comment          = "PAT on behalf of ${databricks_service_principal.this.display_name}"
  lifetime_seconds = 3600
  scopes           = ["clusters", "sql"]
}

output "obo" {
  value     = databricks_obo_token.this.token_value
  sensitive = true
}
```

Creating a token for a service principal with admin privileges

```hcl
resource "databricks_service_principal" "this" {
  display_name = "Terraform"
}

data "databricks_group" "admins" {
  display_name = "admins"
}

resource "databricks_group_member" "this" {
  group_id  = data.databricks_group.admins.id
  member_id = databricks_service_principal.this.id
}

resource "databricks_obo_token" "this" {
  depends_on       = [databricks_group_member.this]
  application_id   = databricks_service_principal.this.application_id
  comment          = "PAT on behalf of ${databricks_service_principal.this.display_name}"
  lifetime_seconds = 3600
}
```

Autoscoping lets the workspace reduce unused token scopes. To request a token without autoscoping, set `disable_autoscoping` to `true` and omit `scopes`:

```hcl
resource "databricks_obo_token" "without_autoscoping" {
  application_id      = databricks_service_principal.this.application_id
  disable_autoscoping = true
}
```

## Argument Reference

The following arguments are required:

* `application_id` - Application ID of [databricks_service_principal](service_principal.md#application_id) to create a PAT token for.
* `lifetime_seconds` - (Integer, Optional) The number of seconds before the token expires. Token resource is re-created when it expires. If no lifetime is specified, the token remains valid indefinitely.
* `comment` - (String, Optional) Comment that describes the purpose of the token.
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

## Related Resources

The following resources are often used in the same context:

* [End to end workspace management](../guides/workspace-management.md) guide.
* [databricks_group](../data-sources/group.md) data to retrieve information about [databricks_group](group.md) members, entitlements and instance profiles.
* [databricks_group_member](group_member.md) to attach [users](user.md) and [groups](group.md) as group members.
* [databricks_permissions](permissions.md) to manage [access control](https://docs.databricks.com/security/access-control/index.html) in Databricks workspace.
* [databricks_service_principal](service_principal.md) to manage [Service Principals](https://docs.databricks.com/administration-guide/users-groups/service-principals.html) that could be added to [databricks_group](group.md) within workspace.
* [databricks_grants](grant.md) to manage data access in Unity Catalog.
