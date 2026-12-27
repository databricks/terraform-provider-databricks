---
subcategory: "Security"
---

# databricks_access_control_rule_set Resource

[API Documentation](https://docs.databricks.com/api/workspace/accountaccesscontrolproxy)

This resource allows you to manage access rules on Databricks account level resources. For convenience we allow accessing this resource through the Databricks account and workspace.

-> This resource can be used with an account or workspace-level provider.

-> Currently, we only support managing access rules on specific object resources (service principal, group, budget policies and account) through `databricks_access_control_rule_set`.

!> `databricks_access_control_rule_set` cannot be used to manage access rules for resources supported by [databricks_permissions](permissions.md). Refer to its documentation for more information.

~> This resource is _authoritative_ for permissions on objects. Configuring this resource for an object will **OVERWRITE** any existing permissions of the same type unless imported, and changes made outside of Terraform will be reset.

## Service principal rule set usage

Through a Databricks workspace:

```hcl
locals {
  account_id = "00000000-0000-0000-0000-000000000000"
}

// account level group
data "databricks_group" "ds" {
  display_name = "Data Science"
}

resource "databricks_service_principal" "automation_sp" {
  display_name = "SP_FOR_AUTOMATION"
}

resource "databricks_access_control_rule_set" "automation_sp_rule_set" {
  name = "accounts/${local.account_id}/servicePrincipals/${databricks_service_principal.automation_sp.application_id}/ruleSets/default"

  grant_rules {
    principals = [data.databricks_group.ds.acl_principal_id]
    role       = "roles/servicePrincipal.user"
  }
}
```

Through AWS Databricks account:

```hcl
locals {
  account_id = "00000000-0000-0000-0000-000000000000"
}

// initialize provider at account-level
provider "databricks" {
  host          = "https://accounts.cloud.databricks.com"
  account_id    = local.account_id
  client_id     = var.client_id
  client_secret = var.client_secret
}

// account level group creation
resource "databricks_group" "ds" {
  display_name = "Data Science"
}

resource "databricks_service_principal" "automation_sp" {
  display_name = "SP_FOR_AUTOMATION"
}

resource "databricks_access_control_rule_set" "automation_sp_rule_set" {
  name = "accounts/${local.account_id}/servicePrincipals/${databricks_service_principal.automation_sp.application_id}/ruleSets/default"

  grant_rules {
    principals = [databricks_group.ds.acl_principal_id]
    role       = "roles/servicePrincipal.user"
  }
}
```

Through Azure Databricks account:

```hcl
locals {
  account_id = "00000000-0000-0000-0000-000000000000"
}

// initialize provider at Azure account-level
provider "databricks" {
  host       = "https://accounts.azuredatabricks.net"
  account_id = local.account_id
}

// account level group creation
resource "databricks_group" "ds" {
  display_name = "Data Science"
}

resource "databricks_service_principal" "automation_sp" {
  application_id = "00000000-0000-0000-0000-000000000000"
  display_name   = "SP_FOR_AUTOMATION"
}

resource "databricks_access_control_rule_set" "automation_sp_rule_set" {
  name = "accounts/${local.account_id}/servicePrincipals/${databricks_service_principal.automation_sp.application_id}/ruleSets/default"

  grant_rules {
    principals = [databricks_group.ds.acl_principal_id]
    role       = "roles/servicePrincipal.user"
  }
}
```

Through GCP Databricks account:

```hcl
locals {
  account_id = "00000000-0000-0000-0000-000000000000"
}

// initialize provider at account-level
provider "databricks" {
  host       = "https://accounts.gcp.databricks.com"
  account_id = local.account_id
}

// account level group creation
resource "databricks_group" "ds" {
  display_name = "Data Science"
}

resource "databricks_service_principal" "automation_sp" {
  display_name = "SP_FOR_AUTOMATION"
}

resource "databricks_access_control_rule_set" "automation_sp_rule_set" {
  name = "accounts/${local.account_id}/servicePrincipals/${databricks_service_principal.automation_sp.application_id}/ruleSets/default"

  grant_rules {
    principals = [databricks_group.ds.acl_principal_id]
    role       = "roles/servicePrincipal.user"
  }
}
```

## Group rule set usage

Refer to the appropriate provider configuration as shown in the examples for service principal rule set.

```hcl
locals {
  account_id = "00000000-0000-0000-0000-000000000000"
}

// account level group
data "databricks_group" "ds" {
  display_name = "Data Science"
}

data "databricks_user" "john" {
  user_name = "john.doe@example.com"
}

data "databricks_user" "jane" {
  user_name = "jane.doe@example.com"
}

resource "databricks_access_control_rule_set" "ds_group_rule_set" {
  name = "accounts/${local.account_id}/groups/${data.databricks_group.ds.id}/ruleSets/default"

  // user john can manage the group
  grant_rules {
    principals = [data.databricks_user.john.acl_principal_id]
    role       = "roles/group.manager"
  }

  // user jane can assume the group as a role
  grant_rules {
    principals = [data.databricks_user.jane.acl_principal_id]
    role       = "roles/group.assumer"
  }
}
```

## Account rule set usage

Refer to the appropriate provider configuration as shown in the examples for service principal rule set.

```hcl
locals {
  account_id = "00000000-0000-0000-0000-000000000000"
}

// account level group
data "databricks_group" "ds" {
  display_name = "Data Science"
}

// account level group
data "databricks_group" "marketplace_admins" {
  display_name = "Marketplace Admins"
}

data "databricks_user" "john" {
  user_name = "john.doe@example.com"
}

resource "databricks_access_control_rule_set" "account_rule_set" {
  name = "accounts/${local.account_id}/ruleSets/default"

  // user john is manager for all groups in the account
  grant_rules {
    principals = [data.databricks_user.john.acl_principal_id]
    role       = "roles/group.manager"
  }

  // group data science is manager for all service principals in the account
  grant_rules {
    principals = [data.databricks_group.ds.acl_principal_id]
    role       = "roles/servicePrincipal.manager"
  }

  grant_rules {
    principals = [data.databricks_group.marketplace_admins.acl_principal_id]
    role       = "roles/marketplace.admin"
  }
}
```

## Budget policy usage

Access to [budget policies](budget_policy.md) could be controlled with this resource:

```hcl
locals {
  account_id = "00000000-0000-0000-0000-000000000000"
}

// account level group
data "databricks_group" "ds" {
  display_name = "Data Science"
}

data "databricks_user" "john" {
  user_name = "john.doe@example.com"
}

resource "databricks_budget_policy" "this" {
  policy_name = "data-science-budget-policy"
  custom_tags = [{
    key   = "mykey"
    value = "myvalue"
  }]
}

resource "databricks_access_control_rule_set" "budget_policy_usage" {
  name = "accounts/${local.account_id}/budgetPolicies/${databricks_budget_policy.this.policy_id}/ruleSets/default"

  // user john is the manager of this budget policy
  grant_rules {
    principals = [data.databricks_user.john.acl_principal_id]
    role       = "roles/budgetPolicy.manager"
  }

  // group data science is the user of the given budget policy
  grant_rules {
    principals = [data.databricks_group.ds.acl_principal_id]
    role       = "roles/budgetPolicy.user"
  }
}
```

## Tag policy usage

Access to [tag policies](tag_policy.md) could be controlled with this resource:

```hcl
locals {
  account_id = "00000000-0000-0000-0000-000000000000"
}

// account level group
data "databricks_group" "ds" {
  display_name = "Data Science"
}

data "databricks_user" "john" {
  user_name = "john.doe@example.com"
}

resource "databricks_tag_policy" "this" {
  tag_key     = "example_tag_key"
  description = "Example description."
  values = [
    {
      name = "example_value_2"
    },
    {
      name = "example_value_3"
    }
  ]
}

resource "databricks_access_control_rule_set" "tag_policy_usage" {
  name = "accounts/${local.account_id}/tagPolicies/${databricks_tag_policy.this.id}/ruleSets/default"

  // user john is the manager of this tag policy
  grant_rules {
    principals = [data.databricks_user.john.acl_principal_id]
    role       = "roles/tagPolicy.manager"
  }

  // group data science is the assigner of the given tag policy
  grant_rules {
    principals = [data.databricks_group.ds.acl_principal_id]
    role       = "roles/tagPolicy.assigner"
  }
}
```

## Argument Reference

* `name` - (Required) Unique identifier of a rule set. The name determines the resource to which the rule set applies. **Changing the name recreates the resource!**. Currently, only default rule sets are supported. The following rule set formats are supported:
  * `accounts/{account_id}/ruleSets/default` - account-level access control.
  * `accounts/{account_id}/servicePrincipals/{service_principal_application_id}/ruleSets/default` - access control for a specific service principal.
  * `accounts/{account_id}/groups/{group_id}/ruleSets/default` - access control for a specific group.
  * `accounts/{account_id}/budgetPolicies/{budget_policy_id}/ruleSets/default` - access control for a specific [budget policy](budget_policy.md).
  * `accounts/{account_id}/tagPolicies/{tag_policy_id}/ruleSets/default` - access control for a specific [tag policy](tag_policy.md).

* `api` - (Optional) Specifies whether to use account-level or workspace-level API. Valid values are `account` and `workspace`. When not set, the API level is inferred from the provider host.

* `provider_config` - (Optional) Configure the provider for management through account provider. It is used only when the resource is managed at workspace level (`api = "workspace"`, or `api` is not set and the provider is configured with a workspace host), and is ignored when the resource is managed at account level. This block consists of the following fields:
  * `workspace_id` - (Required) Workspace ID which the resource belongs to. This workspace must be part of the account which the provider is configured with. Changing it recreates the resource in the new workspace.

* `grant_rules` - (Optional) The access control rules to be granted by this rule set, consisting of a set of principals and roles to be granted to them. A rule set without `grant_rules` blocks has no rules, so applying it removes every grant in this rule set. Grants that the object inherits from a parent rule set, such as the account's, still apply.

!> Name uniquely identifies a rule set resource. Ensure all the grant_rules blocks for a rule set name are present in one `databricks_access_control_rule_set` resource block. Otherwise, after applying changes, users might lose their role assignment even if that was not intended.

### grant_rules

Each `grant_rules` block grants one role to a set of principals. Because this resource is authoritative, a `databricks_access_control_rule_set` with no `grant_rules` blocks removes every grant in the rule set named by `name`.

```hcl
grant_rules {
  principals = [
    databricks_group.ds.acl_principal_id
  ]
  role = "roles/servicePrincipal.user"
}
```

Arguments of the `grant_rules` block are:

* `role` - (Required) Role to be granted. The supported roles are listed below. For more information about these roles, refer to [service principal roles](https://docs.databricks.com/security/auth-authz/access-control/service-principal-acl.html#service-principal-roles), [group roles](https://docs.databricks.com/en/administration-guide/users-groups/groups.html#manage-roles-on-an-account-group-using-the-workspace-admin-settings-page), [marketplace roles](https://docs.databricks.com/en/marketplace/get-started-provider.html#assign-the-marketplace-admin-role) or [budget policy permissions](https://docs.databricks.com/aws/en/admin/usage/budget-policies#manage-budget-policy-permissions), depending on the `name` defined:
  * `accounts/{account_id}/ruleSets/default`
    * `roles/marketplace.admin` - Databricks Marketplace administrator.
    * `roles/billing.admin` - Billing administrator.
    * `roles/tagPolicy.creator` - Creator of tag policies.
    * `roles/tagPolicy.manager` - Manager of tag policies.
    * `roles/tagPolicy.assigner` - Assigner of tag policies.
  * `accounts/{account_id}/servicePrincipals/{service_principal_application_id}/ruleSets/default`
    * `roles/servicePrincipal.manager` - Manager of a service principal.
    * `roles/servicePrincipal.user` - User of a service principal.
  * `accounts/{account_id}/groups/{group_id}/ruleSets/default`
    * `roles/group.manager` - Manager of a group.
    * `roles/group.assumer` - Assumer of a group, i.e. can assume the group as a role.
  * `accounts/{account_id}/budgetPolicies/{budget_policy_id}/ruleSets/default`
    * `roles/budgetPolicy.manager` - Manager of a budget policy.
    * `roles/budgetPolicy.user` - User of a budget policy.
  * `accounts/{account_id}/tagPolicies/{tag_policy_id}/ruleSets/default`
    * `roles/tagPolicy.manager` - Manager of a specific tag policy.
    * `roles/tagPolicy.assigner` - Assigner of a specific tag policy.
* `principals` - (Required) a list of principals who are granted a role. The following format is supported:
  * `users/{username}` (also exposed as `acl_principal_id` attribute of `databricks_user` resource).
  * `groups/{groupname}` (also exposed as `acl_principal_id` attribute of `databricks_group` resource).
  * `servicePrincipals/{applicationId}` (also exposed as `acl_principal_id` attribute of `databricks_service_principal` resource).

## Attribute Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the access control rule set - the same as `name`.

## Related Resources

The following resources are often used in the same context:

* [databricks_group](group.md)
* [databricks_user](user.md)
* [databricks_service_principal](service_principal.md)
