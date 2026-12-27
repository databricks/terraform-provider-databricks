---
subcategory: "Apps"
---
# databricks_app Resource

[API Documentation](https://docs.databricks.com/api/workspace/apps)

[Databricks Apps](https://docs.databricks.com/en/dev-tools/databricks-apps/index.html) run directly on a customer's Databricks instance, integrate with their data, use and extend Databricks services, and enable users to interact through single sign-on. This resource creates the application but does not handle app deployment, which should be handled separately as part of your CI/CD pipeline.

-> This resource needs a workspace-level provider, or an account-level provider with `provider_config.workspace_id` or the provider's `workspace_id` set.

## Example Usage

```hcl
resource "databricks_app" "this" {
  name        = "my-custom-app"
  description = "My app"

  resources = [{
    name = "sql-warehouse"
    sql_warehouse = {
      id         = "e9ca293f79a74b5c"
      permission = "CAN_MANAGE"
    }
    },
    {
      name = "serving-endpoint"
      serving_endpoint = {
        name       = "databricks-meta-llama-3-1-70b-instruct"
        permission = "CAN_MANAGE"
      }
    },
    {
      name = "job"
      job = {
        id         = "1234"
        permission = "CAN_MANAGE"
      }
  }]
}
```

### Setting a thumbnail

The image shown for the app in the Apps UI can be set from a local file:

```hcl
resource "databricks_app" "this" {
  name           = "my-custom-app"
  description    = "My app"
  thumbnail_path = "${path.module}/thumbnail.png"
}
```

## Argument Reference

The following arguments are required:

* `name` - (Required) The name of the app. The name must contain only lowercase alphanumeric characters and hyphens. It must be unique within the workspace.
* `description` - (Optional) The description of the app.
* `budget_policy_id` - (Optional) The Budget Policy ID set for this resource.
* `usage_policy_id` - (Optional) The Usage Policy ID set for this resource.
* `resources` - (Optional) A list of resources that the app have access to.
* `user_api_scopes` - (Optional) A list of api scopes granted to the user access token.  See [REST API docs](https://docs.databricks.com/api/workspace/api/scopes) for full list of supported scopes.
* `compute_size` - (Optional) A string specifying compute size for the App. Possible values are `MEDIUM`, `LARGE`. If omitted, the app uses `MEDIUM`.
* `compute_min_instances` - (Optional) Minimum number of app instances the app is configured to run. Must be set together with `compute_max_instances`.
* `compute_max_instances` - (Optional) Maximum number of app instances the app is configured to run. Must be set together with `compute_min_instances`. Omitting both disables horizontal scaling.
* `git_repository` - (Optional) Git repository configuration for app deployments (see [below](#git_repository-configuration-attribute)). When specified, deployments can reference code from this repository by providing only the git reference (branch, tag, or commit).
* `git_source` - (Optional) The Git source to deploy from, specifying the reference to check out and an optional path to the app source code within the repository configured in `git_repository` (see [below](#git_source-configuration-attribute)).
* `source_code_path` - (Optional) Workspace filesystem path of the source code to deploy from, as an alternative to Git-based deployment (`git_repository`/`git_source`). This value is not returned by the service; the workspace path of the last active deployment is exported as `default_source_code_path`.
* `telemetry_export_destinations` - (Optional) A list of destinations to which the app's telemetry (logs, metrics, traces) is exported (see [below](#telemetry_export_destinations-configuration-attribute)).
* `thumbnail_path` - (Optional) Path to a local PNG or JPEG file of at most 250 KB to show as the app's thumbnail in the Apps UI. The provider checks the file the way the Apps UI does and rejects other files at plan time, or at apply time if the file doesn't exist yet when Terraform plans, for example because another resource writes it. The image can't be read back from the service, so the provider keeps the file's MD5 hash in `thumbnail_md5` and uploads the file again when its content changes; changes made to the thumbnail outside of Terraform aren't detected. Removing the argument deletes the thumbnail.
* `provider_config` - (Optional) Configure the provider for management through account provider. It is an attribute, set as `provider_config = { workspace_id = "<workspace-id>" }`, and consists of the following fields:
  * `workspace_id` - (Optional) Workspace ID which the resource belongs to. This workspace must be part of the account which the provider is configured with. To use the workspace of the provider (its `workspace_id` for an account-level provider), omit the whole `provider_config`. When the workspace the app resolves to changes, including through the provider's `workspace_id` while `provider_config` is omitted, Terraform plans to replace the app.

-> Updates apply the whole configuration: an argument removed from the configuration is cleared or reset to its default, even if it was set outside Terraform. Enabling or disabling horizontal scaling (`compute_min_instances`/`compute_max_instances`) cannot be combined with a change to `compute_size` or `git_repository` in the same apply.

### resources Configuration Attribute

This attribute describes a resource used by the app.

* `name` - (Required) The name of the resource.
* `description` - (Optional) The description of the resource.

Exactly one of the following attributes must be provided:

* `secret` attribute
  * `scope` - Scope of the secret to grant permission on.
  * `key` - Key of the secret to grant permission on.
  * `permission` - Permission to grant on the secret scope. For secrets, only one permission is allowed. Permission must be one of: `READ`, `WRITE`, `MANAGE`.
* `sql_warehouse` attribute
  * `id` - Id of the SQL warehouse to grant permission on.
  * `permission` - Permission to grant on the SQL warehouse. Supported permissions are: `CAN_MANAGE`, `CAN_USE`, `IS_OWNER`.
* `serving_endpoint` attribute
  * `name` - Name of the serving endpoint to grant permission on.
  * `permission` - Permission to grant on the serving endpoint. Supported permissions are: `CAN_MANAGE`, `CAN_QUERY`, `CAN_VIEW`.
* `job` attribute
  * `id` - Id of the job to grant permission on.
  * `permission` - Permissions to grant on the Job. Supported permissions are: `CAN_MANAGE`, `IS_OWNER`, `CAN_MANAGE_RUN`, `CAN_VIEW`.
* `uc_securable` attribute (see the [API docs](https://docs.databricks.com/api/workspace/apps/create#resources-uc_securable) for full list of supported UC objects)
  * `securable_type` - The type of UC securable. Supported values are `CONNECTION`, `FUNCTION`, `TABLE`, `VOLUME`.
  * `securable_full_name` - The full name of UC securable, i.e. `my-catalog.my-schema.my-volume`.
  * `permission` - Permission to grant on UC securable. Supported values depend on `securable_type`: `READ_VOLUME` and `WRITE_VOLUME` for `VOLUME`, `SELECT` and `MODIFY` for `TABLE`, `EXECUTE` for `FUNCTION`, `USE_CONNECTION` for `CONNECTION`.
* `database` attribute
  * `database_name` - The name of database.
  * `instance_name` - The name of database instance.
  * `permission` - Permission to grant on database. Supported permissions are: `CAN_CONNECT_AND_CREATE`.
* `postgres` attribute
  * `branch` - The resource path of the Lakebase Autoscaling branch to grant permission on (e.g. `projects/proj-abc123/branches/branch-xyz789`).
  * `database` - (Optional) The resource path of a specific database within the branch to grant permission on (e.g. `projects/proj-abc123/branches/branch-xyz789/databases/db-456`). If omitted, permission applies to the branch.
  * `permission` - Permission to grant on the Lakebase Autoscaling branch or database. Supported permissions are: `CAN_CONNECT_AND_CREATE`.
* `genie_space` attribute
  * `name` - The name of Genie Space.
  * `permission` - Permission to grant on Genie Space. Supported permissions are `CAN_MANAGE`, `CAN_EDIT`, `CAN_RUN`, `CAN_VIEW`.
  * `space_id` - The unique ID of Genie Space.
* `app` attribute - reference to another Databricks App.
  * `name` - The name of the app to grant permission on.
  * `permission` - Permission to grant on the app. Supported permissions are: `CAN_USE`.
* `experiment` attribute
  * `experiment_id` - The ID of the MLflow experiment to grant permission on.
  * `permission` - Permission to grant on the experiment. Supported permissions are: `CAN_READ`, `CAN_EDIT`, `CAN_MANAGE`.

### git_repository Configuration Attribute

This block configures a Git repository associated with the app, allowing deployments to reference code from this repository:

* `url` - (Required) URL of the Git repository.
* `provider` - (Required) Git provider. Case insensitive. Supported values: `gitHub`, `gitHubEnterprise`, `bitbucketCloud`, `bitbucketServer`, `azureDevOpsServices`, `gitLab`, `gitLabEnterpriseEdition`, `awsCodeCommit`.
* `auto_deploy` - (Optional) When `true`, the app is automatically redeployed on push events to the branch configured in `git_source`. This requires `git_source` to specify a `branch`; a `tag` or `commit` cannot be used, because automatic deployment is triggered by pushes to a branch. Automatic deployment is currently supported only for the `gitHub` and `azureDevOpsServices` providers.
* `caller_credential_id` - (Optional) ID of a personal access token Git credential owned by the caller, used to grant the app's service principal access to this repository. This is only applied when the app is created and is not returned by the service; changing it on an existing app is not supported.

### git_source Configuration Attribute

This block selects the Git reference the app is deployed from. It is used together with `git_repository`. Specify exactly one of `branch`, `tag`, or `commit`:

* `branch` - (Optional) Git branch to check out and deploy from. Required when `git_repository.auto_deploy` is `true`, since automatic deployment tracks pushes to a branch.
* `tag` - (Optional) Git tag to check out and deploy from.
* `commit` - (Optional) Git commit SHA to check out and deploy from.
* `source_code_path` - (Optional) Path to the app source code within the repository. Defaults to the repository root.

### telemetry_export_destinations Configuration Attribute

Each item describes a single destination to which the app's telemetry (logs, metrics, traces) is exported. Exactly one of the following nested blocks must be provided per destination:

* `unity_catalog` attribute - export telemetry to Unity Catalog tables (must already exist and be writable by the app's service principal).
  * `logs_table` - (Required) Full name of the Unity Catalog table for OpenTelemetry logs.
  * `metrics_table` - (Required) Full name of the Unity Catalog table for OpenTelemetry metrics.
  * `traces_table` - (Required) Full name of the Unity Catalog table for OpenTelemetry traces (spans).

## Attribute Reference

In addition to all arguments above, the following attributes are exported:

* `id` - The unique identifier of the app.
* `compute_status` attribute
  * `state` - State of the app compute.
  * `message` - Compute status message
* `app_status` attribute
  * `state` - State of the application.
  * `message` - Application status message
* `url` - The URL of the app once it is deployed.
* `create_time` - The creation time of the app.
* `creator` - The email of the user that created the app.
* `update_time` - The update time of the app.
* `updater` - The email of the user that last updated the app.
* `service_principal_client_id` - client_id (application_id) of the app service principal
* `service_principal_id` - id of the app service principal
* `service_principal_name` - name of the app service principal
* `default_source_code_path` - The default workspace file system path of the source code from which app deployment are created. This field tracks the workspace source code path of the last active deployment.
* `effective_budget_policy_id` - The effective budget policy ID.
* `effective_usage_policy_id` - The effective usage policy ID.
* `effective_user_api_scopes` - A list of effective api scopes granted to the user access token.
* `oauth2_app_client_id` - The OAuth2 client ID of the app's integration, set when the app uses user authorization.
* `oauth2_app_integration_id` - The unique ID of the OAuth2 integration associated with the app.
* `thumbnail_url` - The URL of the thumbnail image for the app.
* `thumbnail_md5` - The MD5 hash of the file in `thumbnail_path` that was last uploaded as the app's thumbnail.
* `active_deployment` attribute - the active deployment of the app. A deployment is considered active when it has been deployed to the app compute.
  * `deployment_id` - The unique ID of the deployment.
  * `source_code_path` - The workspace file system path of the source code used to create the deployment.
  * `mode` - The deployment mode (`AUTO_SYNC` or `SNAPSHOT`).
  * `create_time` - The creation time of the deployment.
  * `creator` - The email of the user that created the deployment.
  * `update_time` - The update time of the deployment.
  * `status` attribute
    * `state` - The state of the deployment.
    * `message` - The status message of the deployment.
  * `deployment_artifacts` attribute
    * `source_code_path` - The snapshotted workspace file system path of the source code loaded by the deployed app.
* `pending_deployment` attribute - the pending deployment of the app. A deployment is considered pending when it is being prepared for deployment to the app compute. Schema is identical to `active_deployment`.

## Deletion

Destroying the app waits until the service has deleted it, for up to 20 minutes. Resources that can only be deleted once the app is gone, such as the `databricks_app_space` that contains it, can then be destroyed in the same run.

## Import

This resource can be imported by name:

```hcl
import {
  to = databricks_app.this
  id = "<app_name>"
}
```

Alternatively, when using `terraform` version 1.4 or earlier, import using the `terraform import` command:

```bash
terraform import databricks_app.this <app_name>
```

Importing by `id` reads the app from the provider's workspace, since Terraform does not pass `provider_config` to the provider during import. With an account-level provider, to import an app from a workspace other than the provider's `workspace_id`, or when the provider has no `workspace_id`, pass the workspace ID in the resource identity instead of `id`. This requires Terraform 1.12 or later, and does not work with the `terraform import` command. Set the same workspace ID in the resource's `provider_config`. If the two differ, Terraform plans to replace the imported resource. As with any import, write the app's current arguments, such as `resources`, into the configuration before you apply, since the apply sets the app to the configuration:

```hcl
import {
  to = databricks_app.this
  identity = {
    id           = "<app_name>"
    workspace_id = "<workspace-id>"
  }
}

resource "databricks_app" "this" {
  name = "<app_name>"
  # ... the app's other arguments
  provider_config = {
    workspace_id = "<workspace-id>"
  }
}
```

An imported app has no `thumbnail_md5`, so the next apply uploads the image in `thumbnail_path`, if it is set.

## Related Resources

The following resources are used in the same context:

* [databricks_sql_endpoint](sql_endpoint.md) to manage Databricks SQL [Endpoints](https://docs.databricks.com/sql/admin/sql-endpoints.html).
* [databricks_model_serving](model_serving.md) to serve this model on a Databricks serving endpoint.
* [databricks_secret](secret.md) to manage [secrets](https://docs.databricks.com/security/secrets/index.html#secrets-user-guide) in Databricks workspace.
* [databricks_job](job.md) to manage [Databricks Jobs](https://docs.databricks.com/jobs.html) to run non-interactive code.
