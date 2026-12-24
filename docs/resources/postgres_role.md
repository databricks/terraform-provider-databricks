---
subcategory: "Postgres"
---
# databricks_postgres_role Resource
[![GA](https://img.shields.io/badge/Release_Stage-GA-green)](https://docs.databricks.com/aws/en/release-notes/release-types)

[API Documentation](https://docs.databricks.com/api/workspace/postgres)

### Lakebase Autoscaling Terraform Behavior

These resources use a spec/status model: the `spec` field defines the resource configuration Terraform manages, and `status` reports the resource's current state.

Provider versions without drift detection do not detect changes made through the UI, CLI, or API. They apply updates based on changes to your Terraform configuration.

With a provider version that supports drift detection, `terraform plan` detects changes to managed `spec` fields made outside Terraform.

For help resolving provider inconsistency errors or recovering from a partially completed apply, see [Terraform state and drift detection for Lakebase](https://docs.databricks.com/aws/en/oltp/projects/terraform-state-and-drift). Use shared Terraform state storage when collaborating on the same resources.

### Upgrading to a Provider with Drift Detection

When upgrading from a provider version without drift detection to one that supports it, follow the steps below to resolve initial or persistent diffs.

Prefer a complete `spec` that describes the resource's full desired configuration. The examples below show the minimal valid specs for an existing resource, not the recommended end state.

#### Replace a Null Spec

Null specs can produce persistent differences against the object returned during refresh; repeated applies do not resolve those differences.

For an existing Role with no memberships, replace `spec = null` with an empty object:

```hcl
spec = {}
```

To preserve existing `DATABRICKS_SUPERUSER` membership, include it in the spec:

```hcl
spec = {
  membership_roles = ["DATABRICKS_SUPERUSER"]
}
```

Existing Roles do not require identity fields in the spec. `postgres_role` is required when creating a new Role. Review and apply the plan, then run `terraform plan` again.

> **Important:** Applying a non-null spec with `membership_roles` omitted or set to `null` removes existing memberships. An empty spec is appropriate only when the Role has no memberships or you intend to remove them.

#### Reconcile an Initial Diff with an Existing Spec

A Role created before Lakebase supported drift detection can show an initial in-place update even when its current values already match your configured spec. Review the plan against your intended configuration. Include every membership you intend to keep in `membership_roles`. Apply the reviewed plan, then run `terraform plan` again.

#### Resolve a Persistent Diff

If differences remain after applying, follow the [shared reconciliation steps](https://docs.databricks.com/aws/en/oltp/projects/terraform-state-and-drift#reconcile-existing-resources-after-rollout) to choose between the values in your configuration and the current values returned by Lakebase, then review the resulting plan.

### Optional Fields and Memberships

Prefer `null` for unused optional nested objects, such as `attributes`. Keep the root `spec` non-null.

For `membership_roles`, omission or null means no memberships when a non-null spec is applied. Use `membership_roles = ["DATABRICKS_SUPERUSER"]` to retain that membership. Setting the whole `spec` to null preserves live memberships but can leave a persistent null/object difference.

### Import limitations

See [Import](#import) for import commands.

Identity fields can be omitted from an imported Role's spec. If included, they must match the existing Role.

### Overview

A Postgres role is an authentication and authorization principal inside a Postgres branch. A role can be a plain Postgres role (authenticating with a password) or can be backed by a Databricks managed identity (authenticating via OAuth).

### Hierarchy Context

Roles exist within the Lakebase Autoscaling resource hierarchy:
- A **role** belongs to a **branch** within a **project**
- A **role** can own one or more **databases** in the same branch
- A branch can contain multiple roles

### Identity Types

`spec.identity_type` controls whether the role is a plain Postgres role or is mapped to a Databricks managed identity:

- **Unset (default)**: Plain Postgres role. `spec.postgres_role` is a Postgres identifier of your choice.
- **`USER`**: Role is backed by a Databricks workspace user. `spec.postgres_role` must be the user's email (e.g., `jane@example.com`).
- **`SERVICE_PRINCIPAL`**: Role is backed by a Databricks service principal. `spec.postgres_role` must be the service principal's application ID.
- **`GROUP`**: Role is backed by a Databricks group. `spec.postgres_role` must be the group name. `GROUP` roles can log in directly via OAuth.

### Authentication Methods

`spec.auth_method` controls how the role authenticates to Postgres. If left unset, a reasonable default is inferred from `identity_type`:

- **`PG_PASSWORD_SCRAM_SHA_256`**: Default for plain Postgres roles (no identity type).
- **`LAKEBASE_OAUTH_V1`**: Default for managed identities (`USER`, `SERVICE_PRINCIPAL`, `GROUP`). The role logs in via Databricks OAuth.

`NO_LOGIN` is not currently supported for role creation.

### Fields Fixed at Creation

`spec.identity_type`, `spec.auth_method`, and `spec.postgres_role` are fixed when the Role is created. They can be omitted when updating an existing Role. If you include them, use the existing values. Setting `replace_existing = true` adopts an existing Role without changing these fixed values. You can still manage `spec.membership_roles` and the supported `spec.attributes` fields through Terraform.

If you need different fixed values, define a new `databricks_postgres_role` resource with a
different `role_id` and the desired configuration.

### Attributes

`spec.attributes` exposes a subset of Postgres role attributes:

- `createdb` — role can create databases
- `createrole` — role can create other roles
- `bypassrls` — role bypasses row-level security policies

See the [Postgres `CREATE ROLE` documentation](https://www.postgresql.org/docs/16/sql-createrole.html) for the authoritative semantics.

### Membership Roles

`spec.membership_roles` lets a role inherit privileges from Databricks-managed standard roles. The currently supported value is `DATABRICKS_SUPERUSER`, the highest set of privileges exposed to customers.

### Use Cases

- **Per-application service account**: Create a `SERVICE_PRINCIPAL`-backed role so an application authenticates to Postgres via OAuth without managing passwords
- **Human access**: Create a `USER`-backed role for each analyst or developer who needs direct SQL access
- **Team access**: Create a `GROUP`-backed role so a Databricks group can sign in collectively
- **Plain Postgres role**: Create a password-authenticated role for legacy workloads or tooling that cannot use OAuth


## Example Usage
### Managing Implicitly Created Owner Role

An owner role is implicitly created on every branch, starting with `DATABRICKS_SUPERUSER` membership. Its `role_id` is derived from the identity that created the branch:

- **User:** the part of the email before `@`, lowercased, with dots, underscores, and any other non-alphanumeric characters replaced by hyphens. For example, `Jane.Doe@databricks.com` becomes `jane-doe`.
- **Service principal:** `sp-` followed by the application ID (for example, `sp-00000000-0000-0000-0000-000000000000`).

If you're unsure of the exact value, find the role in the Lakebase UI (or list the branch's roles with the Postgres API) and read its `role_id` rather than deriving it by hand. Since Terraform is declarative, managing an already-existing resource requires `replace_existing = true`: it lets Terraform represent the implicitly created role in Terraform state and immediately apply the provided configuration to it.

`replace_existing = true` only affects the initial adoption. After the role is in Terraform state, it is managed like any other resource: removing it from your configuration and running `terraform apply` **deletes the actual role**, not just the state entry. This is unlike the implicitly created root Branch, whose deletion is controlled by its parent Project. To stop managing the role without deleting it, remove it from state with `terraform state rm` before removing it from your configuration — this is also required for the implicit owner role, which cannot be deleted while it still owns objects on the branch.

When Terraform updates a Role with a non-null spec, `spec.membership_roles` replaces its memberships. The list you provide fully replaces the previous one, it isn't merged. Keep `DATABRICKS_SUPERUSER` in the list; leaving it out removes all of the role's memberships.

```hcl
resource "databricks_postgres_project" "this" {
  project_id      = "my-project"
  spec = {
    pg_version   = 17
    display_name = "My Project"
  }

  lifecycle {
    prevent_destroy = true
  }
}

resource "databricks_postgres_branch" "production" {
  branch_id = "production"
  parent    = databricks_postgres_project.this.name
  spec = {
    no_expiry = true
  }
  replace_existing = true
}

resource "databricks_postgres_role" "owner" {
  role_id = "jane-doe" # normalized login of the creating identity
  parent  = databricks_postgres_branch.production.name
  spec = {
    postgres_role    = "jane.doe@databricks.com" # the raw login
    membership_roles = ["DATABRICKS_SUPERUSER"]  # mutable; leaving it empty wipes memberships
    attributes = {
      createdb   = true
      createrole = true
      bypassrls  = true
    }
  }
  replace_existing = true
}
```

### Managing a Role Inherited by a Child Branch

A child branch created from a source branch (via `spec.source_branch`) shares the source's storage through copy-on-write, so every role on the source branch — including the implicit owner role — already exists on the child at the branch point. These inherited roles are not created by Terraform, so managing one requires `replace_existing = true`, exactly as for the implicitly created owner role above.

You typically adopt an inherited role when you want to manage its configuration (for example, its `membership_roles` or `attributes`) on the child branch independently of the source.

```hcl
resource "databricks_postgres_branch" "child" {
  branch_id = "feature-x"
  parent    = databricks_postgres_project.this.name
  spec = {
    source_branch = databricks_postgres_branch.production.name
    no_expiry     = true
  }
}

resource "databricks_postgres_role" "inherited_owner" {
  role_id = "jane-doe" # same role_id as on the source branch
  parent  = databricks_postgres_branch.child.name
  spec = {
    postgres_role    = "jane.doe@databricks.com"
    membership_roles = ["DATABRICKS_SUPERUSER"] # mutable; leaving it empty wipes memberships
    attributes = {
      createdb   = true
      createrole = true
      bypassrls  = true
    }
  }
  replace_existing = true
}
```

### Role Backed by a Databricks User Identity

Create a role that is authenticated as a specific Databricks workspace user via OAuth. `auth_method` is left unset and defaults to `LAKEBASE_OAUTH_V1` for managed identities.

```hcl
resource "databricks_postgres_project" "this" {
  project_id      = "my-project"
  spec = {
    pg_version   = 17
    display_name = "My Project"
  }

  lifecycle {
    prevent_destroy = true
  }
}

resource "databricks_postgres_branch" "main" {
  branch_id = "main"
  parent    = databricks_postgres_project.this.name
  spec = {
    no_expiry = true
  }
}

resource "databricks_postgres_role" "jane" {
  role_id = "jane"
  parent  = databricks_postgres_branch.main.name
  spec = {
    identity_type = "USER"
    postgres_role = "jane@databricks.com" # Email of the user
  }
}
```

### Service Principal with `DATABRICKS_SUPERUSER` Membership

Create a role that is authenticated as a Databricks service principal via OAuth and grant it the highest customer-exposed privilege set via `DATABRICKS_SUPERUSER` membership.

```hcl
resource "databricks_postgres_role" "admin_sp" {
  role_id = "admin-sp"
  parent  = databricks_postgres_branch.main.name
  spec = {
    identity_type    = "SERVICE_PRINCIPAL"
    postgres_role    = "00000000-0000-0000-0000-000000000000" # application ID
    auth_method      = "LAKEBASE_OAUTH_V1"
    membership_roles = ["DATABRICKS_SUPERUSER"]
  }
}
```

### Multiple roles in a branch

By default, Terraform creates resources in parallel if the dependency graph allows. However, Lakebase
doesn't allow executing parallel manipulations inside a single branch. Only one of these resources can
be created or updated at a time:

- Role
- Database
- Endpoint

If you try to create resources in parallel, you'll see a conflict error like:

> Your project already has conflicting operations in progress. Please wait until they are complete, and then try again.

Terraform serializes execution automatically when one resource references another.
For example, when a database names a role as its owner via `spec.role`, Terraform creates the role before the database.
For resources that don't reference each other, like two sibling roles in the same branch, add `depends_on` so
Terraform knows to wait for creation of the first one to finish, before scheduling the creation of the second one.

For example:

```hcl
resource "databricks_postgres_role" "schema_owner" {
  role_id = "schemamigrator"
  parent  = databricks_postgres_branch.test.name # previously created branch, omitted for compactness
  spec = {
    postgres_role    = "schemamigrator"
    membership_roles = ["DATABRICKS_SUPERUSER"]
  }
}

resource "databricks_postgres_database" "application" {
  database_id = "application"
  parent      = databricks_postgres_branch.test.name
  spec = {
    postgres_database = "application"
    role              = databricks_postgres_role.schema_owner.name
  }
}

resource "databricks_postgres_role" "application" {
  role_id = "application"
  parent  = databricks_postgres_branch.test.name # previously created branch, omitted for compactness
  spec = {
    postgres_role = "application"
  }

  depends_on = [databricks_postgres_database.application]
}
```

Note: in a real setup, the `application` role would also need `GRANT` privileges, but that's out of scope for this example.


## Arguments
The following arguments are supported:
* `parent` (string, required) - The Branch where this Role exists.
  Format: projects/{project_id}/branches/{branch_id}
* `replace_existing` (boolean, optional) - If true, update the role if it already exists instead of returning an
  error. This requires `role_id` to be set. Without `role_id`, the request
  follows the normal create path and fails if the role name already exists.
  
  When the role already exists, only mutable fields are updated.
  Attributes omitted from the request retain their current values.
  Set an attribute explicitly to false to disable it.
  `identity_type`, `auth_method`, and `postgres_role` retain their
  existing values. Omit these fields or supply their current values.
  A differing supplied value returns INVALID_PARAMETER_VALUE and rejects
  the entire request, including changes to mutable fields.
  `membership_roles` is overwritten, not merged. Leaving
  `membership_roles` empty clears all of the role's existing memberships,
  including `DATABRICKS_SUPERUSER`. Always send the complete desired list
  of memberships when using this field
* `spec` (RoleRoleSpec, optional) - The spec contains the role configuration, including identity type, authentication method, and role attributes.
  
  Read the resource's current values from `status`, rather than `spec`.
  `spec` tracks field ownership for infrastructure-as-code tools and may omit
  unmanaged fields
* `provider_config` (ProviderConfig, optional) - Configure the provider for management through account provider.

### ProviderConfig
* `workspace_id` (string,optional) - Workspace ID which the resource belongs to. This workspace must be part of the account which the provider is configured with.

### RoleAttributes
* `bypassrls` (boolean, optional) - Whether the role bypasses every row-level security policy (the Postgres BYPASSRLS attribute)
* `createdb` (boolean, optional) - Whether the role can create databases (the Postgres CREATEDB attribute)
* `createrole` (boolean, optional) - Whether the role can create, alter and drop other roles (the Postgres CREATEROLE attribute)

### RoleRoleSpec
* `attributes` (RoleAttributes, optional) - The Postgres role attributes to grant to the role
* `auth_method` (string, optional) - Controls how the Postgres role authenticates when a client opens a database
  connection. Supported values:
  
  * LAKEBASE_OAUTH_V1: the role authenticates by presenting a Databricks
  OAuth access token derived from the backing managed identity (the
  Databricks user, service principal, or group named by the role's
  `postgres_role`). No static password exists for roles using this method.
  * PG_PASSWORD_SCRAM_SHA_256: the role authenticates with a Postgres
  password verified server-side using the SCRAM-SHA-256 mechanism.
  Lakebase generates a password for the role.
  
  NO_LOGIN is not currently supported for Role creation.
  
  If auth_method is left unspecified, a meaningful authentication method is derived from the identity_type:
  * For the managed identities, OAUTH is used.
  * For the regular postgres roles, authentication based on postgres passwords is used.
  
  NOTE: for the Databricks identity type GROUP, LAKEBASE_OAUTH_V1
  is the default auth method (group can login as well).
  
  This value cannot be changed after creation. Possible values are: `LAKEBASE_OAUTH_V1`, `NO_LOGIN`, `PG_PASSWORD_SCRAM_SHA_256`
* `identity_type` (string, optional) - The type of Databricks identity that backs the role. Leave unset to create a native Postgres
  role that is not associated with a Databricks identity.
  When specifying a managed-identity, the chosen postgres_role must be a valid:
  
  * application ID for SERVICE_PRINCIPAL
  * user email for USER
  * group name for GROUP
  
  This value cannot be changed after creation. Possible values are: `GROUP`, `SERVICE_PRINCIPAL`, `USER`
* `membership_roles` (list of string, optional) - An enum value for a standard role that this role is a member of.
  When selected in update_mask, this field replaces all existing memberships.
  An empty or omitted list clears all memberships, including DATABRICKS_SUPERUSER
* `postgres_role` (string, optional) - The name of the Postgres role.
  
  This expects a valid Postgres identifier as specified in the link below.
  https://www.postgresql.org/docs/current/sql-syntax-lexical.html#SQL-SYNTAX-IDENTIFIERS
  
  Required when creating the Role.
  
  If you wish to create a Postgres Role backed by a managed Databricks identity, then postgres_role
  must be one of the following:
  
  1. user email for IdentityType.USER
  2. app ID for IdentityType.SERVICE_PRINCIPAL
  3. group name for IdentityType.GROUP
  
  This value cannot be changed after creation

### RoleRoleStatus
* `attributes` (RoleAttributes, optional) - The Postgres role attributes currently granted to the role
* `auth_method` (string, optional) - How the role authenticates when it connects to Postgres. Possible values are: `LAKEBASE_OAUTH_V1`, `NO_LOGIN`, `PG_PASSWORD_SCRAM_SHA_256`
* `identity_type` (string, optional) - The type of Databricks identity that backs the role, if any. Possible values are: `GROUP`, `SERVICE_PRINCIPAL`, `USER`
* `membership_roles` (list of string, optional) - The standard roles that the role is currently a member of
* `postgres_role` (string, optional) - The name of the Postgres role

## Attributes
In addition to the above arguments, the following attributes are exported:
* `create_time` (string) - A timestamp indicating when the role was created
* `name` (string) - Output only. The full resource path of the role.
  Format: projects/{project_id}/branches/{branch_id}/roles/{role_id}
* `role_id` (string) - The part of the name, chosen by the user when the resource was created
* `status` (RoleRoleStatus) - Current status of the role, including its identity type, authentication method, and role attributes
* `update_time` (string) - A timestamp indicating when the role was last updated

### RoleRoleStatus
* `role_id` (string) - Part of the resource name

## Import
As of Terraform v1.5, resources can be imported through configuration.
```hcl
import {
  id = "name"
  to = databricks_postgres_role.this
}
```

If you are using an older version of Terraform, import the resource using the `terraform import` command as follows:
```sh
terraform import databricks_postgres_role.this "name"
```

When using an account-level provider, Terraform does not pass `provider_config` to the provider during import, so pass the workspace ID in the resource identity instead of `id`. This requires Terraform 1.12 or later, and does not work with the `terraform import` command. Set the same workspace ID in the resource's `provider_config`. If the two differ, Terraform plans to replace the imported resource:
```hcl
import {
  to = databricks_postgres_role.this
  identity = {
    id           = "name"
    workspace_id = "<workspace-id>"
  }
}

resource "databricks_postgres_role" "this" {
  # ...
  provider_config = {
    workspace_id = "<workspace-id>"
  }
}
```