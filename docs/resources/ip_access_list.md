---
subcategory: "Security"
---
# databricks_ip_access_list Resource

[API Documentation](https://docs.databricks.com/api/workspace/ipaccesslists)

Security-conscious enterprises that use cloud SaaS applications need to restrict access to their own employees. Authentication helps to prove user identity, but that does not enforce network location of the users. Accessing a cloud service from an unsecured network can pose security risks to an enterprise, especially when the user may have authorized access to sensitive or personal data. Enterprise network perimeters apply security policies and limit access to external services (for example, firewalls, proxies, DLP, and logging), so access beyond these controls are assumed to be untrusted. Please see [IP Access List](https://docs.databricks.com/security/network/ip-access-list.html) for full feature documentation.

-> This resource needs a workspace-level provider, or an account-level provider with `provider_config.workspace_id` or the provider's `workspace_id` set.

-> The total number of IP addresses and CIDR scopes provided across all ACL Lists in a workspace can not exceed 1000.  Refer to the docs above for specifics.

## Example Usage

```hcl
resource "databricks_workspace_conf" "this" {
  custom_config = {
    "enableIpAccessLists" = true
  }
}

resource "databricks_ip_access_list" "allowed-list" {
  label     = "allow_in"
  list_type = "ALLOW"
  ip_addresses = [
    "1.1.1.1",
    "1.2.3.0/24",
    "1.2.5.0/24"
  ]
  depends_on = [databricks_workspace_conf.this]
}
```

## Argument Reference

The following arguments are supported:

* `list_type` -  Can only be "ALLOW" or "BLOCK".
* `ip_addresses` - A string list of IP addresses and CIDR ranges.
* `label` -  This is the display name for the given IP ACL List.
* `enabled` - (Optional) Boolean `true` or `false` indicating whether this list should be active.  Defaults to `true`
* `provider_config` - (Optional) Configure the provider for management through account provider. This block consists of the following fields:
  * `workspace_id` - (Required) Workspace ID which the resource belongs to. This workspace must be part of the account which the provider is configured with.

## Attribute Reference

In addition to all arguments above, the following attributes are exported:

* `id` - Canonical unique identifier for the IP Access List, same as `list_id`.
* `list_id` - Canonical unique identifier for the IP Access List.

## Import

The databricks_ip_access_list can be imported using its list ID.

To find the list ID, list the workspace's IP access lists and take the `list_id` of the entry whose `label` matches the list you want to import. With the [Databricks CLI](https://docs.databricks.com/dev-tools/cli/index.html):

```bash
databricks ip-access-lists list -o json | jq -r '.[] | select(.label == "allow_in") | .list_id'
```

Or call the [IP Access Lists API](https://docs.databricks.com/api/workspace/ipaccesslists/list) directly, here through the CLI's authenticated `api` command:

```bash
databricks api get /api/2.0/ip-access-lists | jq -r '.ip_access_lists[] | select(.label == "allow_in") | .list_id'
```

Then import the list using that ID:

```hcl
import {
  to = databricks_ip_access_list.this
  id = "<list-id>"
}
```

Alternatively, when using `terraform` version 1.4 or earlier, import using the `terraform import` command:

```bash
terraform import databricks_ip_access_list.this <list-id>
```

## Related Resources

The following resources are often used in the same context:

* [End to end workspace management](../guides/workspace-management.md) guide.
* [Provisioning AWS Databricks workspaces with a Hub & Spoke firewall for data exfiltration protection](../guides/aws-e2-firewall-hub-and-spoke.md) guide.
* [databricks_mws_networks](mws_networks.md) to [configure VPC](https://docs.databricks.com/administration-guide/cloud-configurations/aws/customer-managed-vpc.html) & subnets for new workspaces within AWS.
* [databricks_mws_private_access_settings](mws_private_access_settings.md) to create a [Private Access Setting](https://docs.databricks.com/administration-guide/cloud-configurations/aws/privatelink.html#step-5-create-a-private-access-settings-configuration-using-the-databricks-account-api) that can be used as part of a [databricks_mws_workspaces](mws_workspaces.md) resource to create a [Databricks Workspace that leverages AWS PrivateLink](https://docs.databricks.com/administration-guide/cloud-configurations/aws/privatelink.html).
* [databricks_permissions](permissions.md) to manage [access control](https://docs.databricks.com/security/access-control/index.html) in Databricks workspace.
* [databricks_grants](grant.md) to manage data access in Unity Catalog.
