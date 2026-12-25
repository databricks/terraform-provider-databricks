---
subcategory: "AI/BI"
---
# databricks_zero_ops_agent_notification_subscription Data Source
[![Public Beta](https://img.shields.io/badge/Release_Stage-Public_Beta-orange)](https://docs.databricks.com/aws/en/release-notes/release-types)

[API Documentation](https://docs.databricks.com/api/workspace/zeroops)



## Example Usage


## Arguments
The following arguments are supported:
* `name` (string, required) - The notification subscription's resource name, in the format
  `agents/{zero_ops_agent_id}/notificationSubscription`
* `provider_config` (ProviderConfig, optional) - Configure the provider for management through account provider.

### ProviderConfig
* `workspace_id` (string,optional) - Workspace ID which the resource belongs to. This workspace must be part of the account which the provider is configured with.

## Attributes
The following attributes are exported:
* `event_subscriptions` (list of EventSubscription) - Receivers for each event type. Each event type may appear only once.
  An empty list disables notifications
* `name` (string) - The notification subscription's resource name, in the format
  `agents/{zero_ops_agent_id}/notificationSubscription`

### EventSubscription
* `event_type` (string) - The event that triggers notifications. Possible values are: `ZERO_OPS_NEW_INSIGHT`
* `receivers` (list of Receiver) - A list of 1 to 25 unique notification destinations.
  To stop notifying everyone about this event type, remove its entry

### Receiver
* `destination_id` (string) - ID of an existing notification destination the caller is allowed to use