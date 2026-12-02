---
subcategory: "Environments"
---
# databricks_environments_workspace_base_environment Resource
[![GA](https://img.shields.io/badge/Release_Stage-GA-green)](https://docs.databricks.com/aws/en/release-notes/release-types)

[API Documentation](https://docs.databricks.com/api/workspace/environments)

A Workspace Base Environment is a shareable specification that defines a serverless environment version and additional Python dependencies for serverless notebooks and jobs.

By pre-materializing environments, Databricks reduces startup time and ensures consistent, reproducible environments across notebooks and jobs within the workspace.

**Note:** Each workspace is limited to 10 workspace base environments.

### CPU and GPU Environments

Workspace base environments can be created for either CPU or GPU serverless compute. Set `base_environment_type` to target GPU workloads.

### Environment YAML

The `filepath` field points to a WSFS or UC Volumes path containing the environment YAML file. Example:

```yaml
environment_version: "4"
dependencies:
  - --index-url https://pypi.org/simple
  - -r "/Workspace/Shared/requirements.txt"
  - my-library==6.1
  - /Workspace/Shared/Path/To/simplejson-3.19.3-py3-none-any.whl
  - git+https://github.com/databricks/databricks-cli
```

### Permissions

Workspace admins can create and manage workspace base environments. All workspace users can access and use them.


## Example Usage
### Basic Example

This example creates a Workspace Base Environment referencing an environment YAML file stored in a UC Volume.

```hcl
resource "databricks_environments_workspace_base_environment" "this" {
  display_name = "my-environment"
  filepath     = "/Volumes/catalog/schema/volume/environment.yaml"
}
```

### Example with GPU Compute Type

This example creates a GPU-specific Workspace Base Environment.

```hcl
resource "databricks_environments_workspace_base_environment" "gpu_env" {
  display_name          = "my-gpu-environment"
  filepath              = "/Volumes/catalog/schema/volume/gpu-environment.yaml"
  base_environment_type = "GPU"
}
```


## Arguments
The following arguments are supported:
* `display_name` (string, required) - Human-readable display name for the workspace base environment
* `base_environment_type` (string, optional) - The type of base environment (CPU or GPU). The default is `CPU`. Possible values are: `CPU`, `GPU`
* `filepath` (string, optional) - The workspace file or Unity Catalog volume path to the YAML file that defines the environment version and
  dependencies. The file name must end in `.yaml` or `.yml`. Create and update requests must set this field
* `workspace_base_environment_id` (string, optional) - The ID to use for the workspace base environment, which will become the final component of
  the resource name.
  This value should be 4-63 characters, and valid characters are /[a-z][0-9]-/
* `provider_config` (ProviderConfig, optional) - Configure the provider for management through account provider.

### ProviderConfig
* `workspace_id` (string,optional) - Workspace ID which the resource belongs to. This workspace must be part of the account which the provider is configured with.

### EnvironmentSpec
* `dependencies` (list of string, optional) - List of pip dependencies, as supported by the version of pip in this environment.
  Each dependency is a valid pip requirements file line per https://pip.pypa.io/en/stable/reference/requirements-file-format/.
  Allowed dependencies include a requirement specifier, an archive URL, a local project path (such as WSFS or UC Volumes in Databricks), or a VCS project URL
* `environment_version` (string, optional) - Environment version used by the environment.
  Each version comes with a specific Python version and a set of Python packages.
  The version is a string, consisting of an integer

## Attributes
In addition to the above arguments, the following attributes are exported:
* `create_time` (string) - Timestamp when the environment was created
* `creator_user_id` (string) - User ID of the creator
* `is_default` (boolean) - Whether this is the default environment for the workspace
* `last_updated_user_id` (string) - User ID of the last user who updated the environment
* `message` (string) - Status message providing additional details about the environment status.
  When the status is `FAILED`, the message contains the build error
* `name` (string) - The resource name of the workspace base environment.
  Format: workspace-base-environments/{workspace-base-environment}
  The server ignores this field on create and builds the name from `workspace_base_environment_id`, or from
  `display_name` plus a random suffix when no ID is given
* `spec` (EnvironmentSpec) - The environment specification containing version and dependencies, read from the YAML file at `filepath`
* `status` (string) - The status of the materialized workspace base environment, which the server builds from the YAML file.
  The status is `CREATED` once the build has succeeded. Possible values are: `CREATED`, `EXPIRED`, `FAILED`, `INVALID`, `PENDING`, `REFRESHING`
* `update_time` (string) - Timestamp when the environment was last updated

## Import
As of Terraform v1.5, resources can be imported through configuration.
```hcl
import {
  id = "name"
  to = databricks_environments_workspace_base_environment.this
}
```

If you are using an older version of Terraform, import the resource using the `terraform import` command as follows:
```sh
terraform import databricks_environments_workspace_base_environment.this "name"
```

When using an account-level provider, Terraform does not pass `provider_config` to the provider during import, so pass the workspace ID in the resource identity instead of `id`. This requires Terraform 1.12 or later, and does not work with the `terraform import` command. Set the same workspace ID in the resource's `provider_config`. If the two differ, Terraform plans to replace the imported resource:
```hcl
import {
  to = databricks_environments_workspace_base_environment.this
  identity = {
    id           = "name"
    workspace_id = "<workspace-id>"
  }
}

resource "databricks_environments_workspace_base_environment" "this" {
  # ...
  provider_config = {
    workspace_id = "<workspace-id>"
  }
}
```