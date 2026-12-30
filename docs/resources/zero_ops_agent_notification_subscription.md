---
subcategory: "AI/BI"
---
# databricks_zero_ops_agent_notification_subscription Resource
[![Public Beta](https://img.shields.io/badge/Release_Stage-Public_Beta-orange)](https://docs.databricks.com/aws/en/release-notes/release-types)

[API Documentation](https://docs.databricks.com/api/workspace/zeroops)



## Example Usage


## Arguments
The following arguments are supported:
* `parent` (string, required) - The resource name of the parent
* `event_subscriptions` (list of EventSubscription, optional) - Receivers for each event type. Each event type may appear only once.
  An empty list disables notifications
* `provider_config` (ProviderConfig, optional) - Configure the provider for management through account provider.

### ProviderConfig
* `workspace_id` (string,optional) - Workspace ID which the resource belongs to. This workspace must be part of the account which the provider is configured with.

### EventSubscription
* `event_type` (string, required) - The event that triggers notifications. Possible values are: `ZERO_OPS_NEW_INSIGHT`
* `receivers` (list of Receiver, required) - A list of 1 to 25 unique notification destinations.
  To stop notifying everyone about this event type, remove its entry

### Receiver
* `destination_id` (string, optional) - ID of an existing notification destination the caller is allowed to use

## Attributes
In addition to the above arguments, the following attributes are exported:
* `name` (string) - The notification subscription's resource name, in the format
  `agents/{zero_ops_agent_id}/notificationSubscription`

## Destroy
Destroying this resource removes it from the Terraform state and leaves its configuration unchanged in Databricks.

## Import
As of Terraform v1.5, resources can be imported through configuration.
```hcl
import {
  id = "name"
  to = databricks_zero_ops_agent_notification_subscription.this
}
```

If you are using an older version of Terraform, import the resource using the `terraform import` command as follows:
```sh
terraform import databricks_zero_ops_agent_notification_subscription.this "name"
```

When using an account-level provider, Terraform does not pass `provider_config` to the provider during import, so pass the workspace ID in the resource identity instead of `id`. This requires Terraform 1.12 or later, and does not work with the `terraform import` command. Set the same workspace ID in the resource's `provider_config`. If the two differ, Terraform plans to replace the imported resource:
```hcl
import {
  to = databricks_zero_ops_agent_notification_subscription.this
  identity = {
    id           = "name"
    workspace_id = "<workspace-id>"
  }
}

resource "databricks_zero_ops_agent_notification_subscription" "this" {
  # ...
  provider_config = {
    workspace_id = "<workspace-id>"
  }
}
```