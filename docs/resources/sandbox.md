---
subcategory: "Sandbox"
---
# databricks_sandbox Resource
[![Public Beta](https://img.shields.io/badge/Release_Stage-Public_Beta-orange)](https://docs.databricks.com/aws/en/release-notes/release-types)

[API Documentation](https://docs.databricks.com/api/workspace/sandbox)

Provisions and manages a Sandbox: an isolated, pre-configured, low-latency Serverless
compute environment for running code. Creating this resource provisions a sandbox with a
client-supplied id and optional compute and storage configuration; destroying it permanently
deletes the sandbox. Use the `spec.compute.inactivity_timeout` to have the sandbox
auto-terminate after an idle period.


## Example Usage
```hcl
resource "databricks_sandbox" "this" {
  sandbox_id   = "my-sandbox"
  display_name = "My sandbox"

  spec {
    compute {
      inactivity_timeout = "3600s"
    }
  }
}
```


## Arguments
The following arguments are supported:
* `sandbox_id` (string, required) - Client-supplied ID that becomes the final path segment of the resource name. It must
  start with a lowercase letter, contain only lowercase letters, digits and hyphens, end
  with a letter or digit, and be at most 63 characters long. Values shaped like a UUID are
  rejected
* `display_name` (string, optional) - Human-readable display label for the sandbox. At most 256 characters
* `metadata` (SandboxMetadata, optional) - Tags and other metadata associated with the sandbox
* `spec` (SandboxSpec, optional) - The desired configuration of the sandbox, supplied by the caller at creation time
* `provider_config` (ProviderConfig, optional) - Configure the provider for management through account provider.

### ProviderConfig
* `workspace_id` (string,optional) - Workspace ID which the resource belongs to. This workspace must be part of the account which the provider is configured with.

### ComputeSpec
* `cpu` (number, optional) - Requested vCPUs, for example 8. If this is unset and memory_mib is set, the sandbox gets one
  vCPU per 4096 MiB. Currently, CPU must be a whole number and CPU and memory must match a
  supported regional configuration at this ratio. Supported only for Lakebox MicroVM
  sandboxes. Cannot be combined with sandbox_size.
  Both fields are create-only. Reads return both resolved values for explicitly sized sandboxes
* `inactivity_timeout` (string, optional) - Idle time after which the sandbox is automatically stopped. Unset or 0 disables inactivity
  auto-stop. Negative values are rejected. Can be changed on an existing sandbox with
  UpdateSandbox
* `memory_mib` (integer, optional) - Requested memory in MiB. If this is unset and cpu is set, the sandbox gets 4096 MiB per vCPU.
  The same restrictions apply as for cpu

### EnvironmentSpec
* `image_uri` (string, optional) - The Unity Catalog container image to run the sandbox from, in the form
  `catalog.schema.artifact:tag`, or `catalog.schema.artifact@sha256:<digest>` to pin an
  exact version. When omitted, the sandbox runs the default sandbox image. See
  [custom images](https://docs.databricks.com/en/compute/serverless/sandbox-custom-image)

### NetworkSpec
* `internet_access` (boolean, optional) - Whether the sandbox can reach the public internet. Defaults to true. Control-plane,
  PrivateLink, and workspace/UC/Delta-shared storage stay reachable either way

### SandboxMetadata
* `custom_tags` (object, optional) - Key-value tags associated with the sandbox. Supports up to 54 tags. Keys must be between
  1 and 512 characters, and values must not exceed 256 characters

### SandboxSpec
* `compute` (ComputeSpec, optional) - Compute settings requested for the sandbox, such as the inactivity timeout
* `environment` (EnvironmentSpec, optional) - Software environment for the sandbox, such as the container image it runs
* `network` (NetworkSpec, optional) - Network configuration requested for the sandbox
* `storage` (StorageSpec, optional) - Persistence configuration requested for the sandbox at creation time

### StorageSpec
* `persistence_enabled` (boolean, optional) - Whether sandbox files persist across stop and start.
  If omitted, the service selects a default for the workspace and sandbox creator.
  This setting is fixed when the sandbox is created.
  When false, no persistent volume is allocated, and StopSandbox and StartSandbox
  are unavailable. Use CreateSandbox and DeleteSandbox for these sandboxes

## Attributes
In addition to the above arguments, the following attributes are exported:
* `create_time` (string) - Output only. The creation time of the sandbox
* `name` (string) - The sandbox resource name, in the form `sandboxes/{sandbox_id}`. Derived from
  `sandbox_id`; any value supplied in a create or update request body is ignored
* `status` (SandboxStatus) - The observed runtime state of the sandbox, populated by the server
* `update_time` (string) - Output only. The last update time of the sandbox metadata and spec

### SandboxStatus
* `state` (string) - Lifecycle state of the sandbox.
  
  - `SANDBOX_STATE_PENDING`: The sandbox is being provisioned after a create or start request
  and cannot run commands yet.
  - `SANDBOX_STATE_RUNNING`: The sandbox is ready and commands can run in it.
  - `SANDBOX_STATE_STOPPING`: The sandbox is shutting down. It settles to
  `SANDBOX_STATE_STOPPED`, or disappears if it is being deleted.
  - `SANDBOX_STATE_STOPPED`: The sandbox is stopped, by a stop request, inactivity auto-stop,
  or a failed provisioning. Its home directory is kept and it can be started again with
  StartSandbox. Possible values are: `SANDBOX_STATE_PENDING`, `SANDBOX_STATE_RUNNING`, `SANDBOX_STATE_STOPPED`, `SANDBOX_STATE_STOPPING`

## Import
As of Terraform v1.5, resources can be imported through configuration.
```hcl
import {
  id = "name"
  to = databricks_sandbox.this
}
```

If you are using an older version of Terraform, import the resource using the `terraform import` command as follows:
```sh
terraform import databricks_sandbox.this "name"
```

When using an account-level provider, Terraform does not pass `provider_config` to the provider during import, so pass the workspace ID in the resource identity instead of `id`. This requires Terraform 1.12 or later, and does not work with the `terraform import` command. Set the same workspace ID in the resource's `provider_config`. If the two differ, Terraform plans to replace the imported resource:
```hcl
import {
  to = databricks_sandbox.this
  identity = {
    id           = "name"
    workspace_id = "<workspace-id>"
  }
}

resource "databricks_sandbox" "this" {
  # ...
  provider_config = {
    workspace_id = "<workspace-id>"
  }
}
```