---
subcategory: "Postgres"
---
# databricks_postgres_database Resource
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

For an existing Database, replace `spec = null` with a spec containing its current owner Role:

```hcl
spec = {
  role = "projects/my-project/branches/dev/roles/app-owner"
}
```

Use the current owner's full Role resource name from the same Branch to preserve ownership. The Terraform schema requires `role` inside a non-null Database spec, so an empty object is insufficient. Specifying another Role transfers ownership.

Include `postgres_database` if you intend Terraform to manage the Postgres name; otherwise the existing name is preserved. Review and apply the plan, then run `terraform plan` again.

#### Reconcile an Initial Diff with an Existing Spec

A Database created before Lakebase supported drift detection can show an initial in-place update even when its current values already match your configured spec. Review the plan against your intended configuration. Apply the reviewed plan, then run `terraform plan` again.

#### Resolve a Persistent Diff

If differences remain after applying, follow the [shared reconciliation steps](https://docs.databricks.com/aws/en/oltp/projects/terraform-state-and-drift#reconcile-existing-resources-after-rollout) to choose between the values in your configuration and the current values returned by Lakebase, then review the resulting plan.

### Import limitations

See [Import](#import) for import commands.

Include `role` in the imported Database's spec. Use the current owner's full Role resource name to preserve ownership.

### Overview

A Postgres database is a logical database inside a Postgres branch. Each database is owned by exactly one Postgres role; that role holds the default privileges on the database's objects.

### Hierarchy Context

Databases exist within the Lakebase Autoscaling resource hierarchy:
- A **database** belongs to a **branch** within a **project**
- A **database** is owned by a **role** in the same branch
- A branch can contain multiple databases

### Use Cases

- **Application isolation**: Create one database per application so objects, schemas, and grants stay separate
- **Ownership management**: Transfer ownership between roles by updating `spec.role`
- **Renaming**: Change the underlying Postgres database name by updating `spec.postgres_database`


## Example Usage
### Managing Implicitly Created Database

A database named `databricks-postgres` (Postgres name `databricks_postgres`) is implicitly created on every branch. Since Terraform is declarative, managing an already-existing resource requires `replace_existing = true`: it lets Terraform represent the implicitly created database in Terraform state and immediately apply the provided configuration to it.

`replace_existing = true` only affects the initial adoption. After the database is in Terraform state, it is managed like any other resource: removing it from your configuration and running `terraform apply` **deletes the actual database** (and its data), not just the state entry. This is unlike the implicitly created root Branch, whose deletion is controlled by its parent Project. To stop managing the database without deleting it, remove it from state with `terraform state rm` before removing it from your configuration.

Include `spec.role` in a non-null Terraform spec. To preserve ownership, use the current owner's full Role resource name from the same branch, written as `<branch-name>/roles/<role_id>`.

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

resource "databricks_postgres_database" "databricks_postgres" {
  database_id = "databricks-postgres"
  parent      = databricks_postgres_branch.production.name
  spec = {
    postgres_database = "databricks_postgres"
    role              = "projects/my-project/branches/production/roles/jane-doe" # Current owner.
  }
  replace_existing = true
}
```

### Managing a Database Inherited by a Child Branch

A child branch created from a source branch (via `spec.source_branch`) shares the source's storage through copy-on-write, so every database on the source branch — including the implicit `databricks-postgres` database — already exists on the child at the branch point. These inherited databases are not created by Terraform, so managing one requires `replace_existing = true`, exactly as for the implicitly created database above.

You typically adopt an inherited database when you want to manage its configuration (for example, transfer ownership via `spec.role`) on the child branch independently of the source.

```hcl
resource "databricks_postgres_branch" "child" {
  branch_id = "feature-x"
  parent    = databricks_postgres_project.this.name
  spec = {
    source_branch = databricks_postgres_branch.production.name
    no_expiry     = true
  }
}

resource "databricks_postgres_database" "inherited" {
  database_id = "databricks-postgres"
  parent      = databricks_postgres_branch.child.name
  spec = {
    postgres_database = "databricks_postgres"
    role              = "${databricks_postgres_branch.child.name}/roles/jane-doe" # Current owner on the child branch.
  }
  replace_existing = true
}
```

### Database Owned by a Specific Role

`spec.role` is required when creating a database and must reference a role in the same branch.

```hcl
resource "databricks_postgres_role" "app_owner" {
  role_id = "app-owner"
  parent  = databricks_postgres_branch.main.name
  spec = {
    postgres_role = "app_owner"
  }
}

resource "databricks_postgres_database" "app" {
  database_id = "app"
  parent      = databricks_postgres_branch.main.name
  spec = {
    postgres_database = "app"
    role              = databricks_postgres_role.app_owner.name
  }
}
```

### Renaming a Database

Changing `spec.postgres_database` renames the underlying Postgres database without replacing the resource. The resource identifier (`database_id`) is separate from the Postgres database name, and stays intact in the example below.

```hcl
resource "databricks_postgres_database" "analytics" {
  database_id = "analytics"
  parent      = databricks_postgres_branch.main.name
  spec = {
    # Rename from "analytics_v1" to "analytics_v2" in Postgres by updating this field
    postgres_database = "analytics_v2"
    role              = "projects/my-project/branches/main/roles/app-owner" # Current owner.
  }
}
```

### Multiple databases in a branch

By default, Terraform creates resources in parallel if the dependency graph allows for that. However, Lakebase
doesn't allow the parallel management of resource inside a single branch. Only one of these resources can
be created at a time:

- Role
- Database
- Endpoint

If you try to create resources in parallel, you'll see a conflict error like:

> Your project already has conflicting operations in progress. Please wait until they are complete, and then try again.

Terraform serializes automatically when one resource references another, forming an edge in the dependency graph.
For example, if a database's `spec.role` points at a role, Terraform creates the role before the database.
For resources that don't reference each other, like two sibling databases in the same branch, add `depends_on` so
Terraform knows to wait for complete creation of the first resource, before starting the creation of the second one.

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

resource "databricks_postgres_database" "application1" {
  database_id = "application1"
  parent      = databricks_postgres_branch.test.name
  spec = {
    postgres_database = "application1"
    role              = databricks_postgres_role.schema_owner.name
  }
}

resource "databricks_postgres_database" "application2" {
  database_id = "application2"
  parent      = databricks_postgres_branch.test.name
  spec = {
    postgres_database = "application2"
    role              = databricks_postgres_role.schema_owner.name
  }

  depends_on = [databricks_postgres_database.application1]
}
```


## Arguments
The following arguments are supported:
* `parent` (string, required) - The branch containing this database.
  Format: projects/{project_id}/branches/{branch_id}
* `replace_existing` (boolean, optional) - If true, update the database if it already exists instead of returning an
  error. This requires `database_id` to be set. Without `database_id`, the request
  follows the normal create path and fails if the database name already exists
* `spec` (DatabaseDatabaseSpec, optional) - The desired state of the Database.
  
  Read the resource's current values from `status`, rather than `spec`.
  `spec` tracks field ownership for infrastructure-as-code tools and may omit
  unmanaged fields
* `provider_config` (ProviderConfig, optional) - Configure the provider for management through account provider.

### ProviderConfig
* `workspace_id` (string,optional) - Workspace ID which the resource belongs to. This workspace must be part of the account which the provider is configured with.

### DatabaseDatabaseSpec
* `role` (string, required) - The name of the role that owns the database.
  Format: projects/{project_id}/branches/{branch_id}/roles/{role_id}
  
  The role must be in the same branch as the database.
  To change the owner, pass valid existing Role name when updating the Database
  
  Required when creating the Database
* `postgres_database` (string, optional) - The name of the Postgres database.
  
  This expects a valid Postgres identifier as specified in the link below.
  https://www.postgresql.org/docs/current/sql-syntax-lexical.html#SQL-SYNTAX-IDENTIFIERS
  Required when creating the Database.
  
  To rename, pass a valid postgres identifier when updating the Database

### DatabaseDatabaseStatus
* `postgres_database` (string, optional) - The name of the Postgres database
* `role` (string, optional) - The name of the role that owns the database.
  Format: projects/{project_id}/branches/{branch_id}/roles/{role_id}

## Attributes
In addition to the above arguments, the following attributes are exported:
* `create_time` (string) - A timestamp indicating when the database was created
* `database_id` (string) - The part of the name, chosen by the user when the resource was created
* `name` (string) - The resource name of the database.
  Format: projects/{project_id}/branches/{branch_id}/databases/{database_id}
* `status` (DatabaseDatabaseStatus) - The observed state of the Database
* `update_time` (string) - A timestamp indicating when the database was last updated

### DatabaseDatabaseStatus
* `database_id` (string) - Part of the resource name

## Import
As of Terraform v1.5, resources can be imported through configuration.
```hcl
import {
  id = "name"
  to = databricks_postgres_database.this
}
```

If you are using an older version of Terraform, import the resource using the `terraform import` command as follows:
```sh
terraform import databricks_postgres_database.this "name"
```

When using an account-level provider, Terraform does not pass `provider_config` to the provider during import, so pass the workspace ID in the resource identity instead of `id`. This requires Terraform 1.12 or later, and does not work with the `terraform import` command. Set the same workspace ID in the resource's `provider_config`. If the two differ, Terraform plans to replace the imported resource:
```hcl
import {
  to = databricks_postgres_database.this
  identity = {
    id           = "name"
    workspace_id = "<workspace-id>"
  }
}

resource "databricks_postgres_database" "this" {
  # ...
  provider_config = {
    workspace_id = "<workspace-id>"
  }
}
```