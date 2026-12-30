---
subcategory: "Settings"
---
# databricks_account_network_policy Resource
[![GA](https://img.shields.io/badge/Release_Stage-GA-green)](https://docs.databricks.com/aws/en/release-notes/release-types)

[API Documentation](https://docs.databricks.com/api/account/networkpolicies)

Network policies control which network destinations can be accessed from the Databricks environment. 

Each Databricks account includes a default policy named `default-policy`. This policy is:

- Associated with any workspace lacking an explicit network policy assignment
- Automatically associated with each newly created workspace
- Reserved and cannot be deleted, but can be updated to customize the default network access rules for your account

The `default-policy` provides a baseline security configuration that ensures all workspaces have network access controls in place.

-> **Note** This resource can only be used with an account-level provider!

## Example Usage
```hcl
resource "databricks_account_network_policy" "example_network_policy" {
  network_policy_id    = "example-network-policy"
  egress = {
    network_access = {
      restriction_mode = "RESTRICTED_ACCESS"
      allowed_internet_destinations = [
        {
            destination = "example.com"
            internet_destination_type = "DNS_NAME"
        }
      ],
      allowed_storage_destinations = [
        {
          bucket_name = "example-aws-cloud-storage"
          region = "us-west-1"
          storage_destination_type = "AWS_S3"
        }
      ]
      policy_enforcement = {
        enforcement_mode = "ENFORCED"
      }
    }
  }
}
```

Restrict ingress to private connectivity by only allowing requests from registered private endpoints:

```hcl
resource "databricks_account_network_policy" "example_private_access_policy" {
  network_policy_id = "example-private-access-policy"
  ingress = {
    private_access = {
      # "ALLOW_ALL_REGISTERED_ENDPOINTS" allows every registered private endpoint.
      # "RESTRICTED_ACCESS" only allows the endpoints listed in allow_rules.
      restriction_mode = "RESTRICTED_ACCESS"
      allow_rules = [
        {
          origin = {
            endpoints = {
              endpoint_ids = ["example-private-endpoint-id"]
            }
          }
        }
      ]
    }
  }
}
```

## Arguments
The following arguments are supported:
* `cross_workspace_policy` (CrossWorkspacePolicy, optional) - Access between workspaces, controlled independently from internet access
* `egress` (NetworkPolicyEgress, optional) - The network policies applying for egress traffic
* `ingress` (CustomerFacingIngressNetworkPolicy, optional) - The network policies applying for ingress traffic
* `ingress_dry_run` (CustomerFacingIngressNetworkPolicy, optional) - The ingress policy for dry run mode. Dry run will always run even if the request
  is allowed by the ingress policy. When this field is set, the policy will be evaluated
  and emit logs only without blocking requests
* `network_policy_id` (string, optional) - The unique identifier for the network policy

### CrossWorkspacePolicy
* `allow_rules` (list of CrossWorkspacePolicyCrossWorkspaceRule, optional) - Rules that allow cross-workspace traffic in RESTRICTED_ACCESS mode. COMPATIBILITY_MODE accepts
  only the rule that Databricks creates when it migrates the workspace destinations previously
  allowed for egress, which keeps those destinations reachable
* `deny_rules` (list of CrossWorkspacePolicyCrossWorkspaceRule, optional) - Evaluated at ingress only, before allow rules
* `restriction_mode` (string, optional) - One mode for ingress and egress. Absent or unspecified means compatibility mode. Possible values are: `COMPATIBILITY_MODE`, `FULL_ACCESS`, `RESTRICTED_ACCESS`

### CrossWorkspacePolicyCrossWorkspaceRule
* `authentication` (CustomerFacingIngressNetworkPolicyAuthentication, optional) - Principal constraint, evaluated only at ingress
* `destination_scope` (CustomerFacingIngressNetworkPolicyRequestDestination, optional) - API constraint, evaluated only at ingress
* `destination_workspaces` (CrossWorkspacePolicyDestinationWorkspaces, optional) - Destination workspaces to which the rule applies
* `label` (string, optional) - Optional label identifying the rule in policy logs
* `source_workspaces` (CrossWorkspacePolicySourceWorkspaces, optional) - Source workspaces to which the rule applies

### CrossWorkspacePolicyDestinationWorkspaces
* `all_workspaces` (boolean, optional) - Match all destination workspaces. Must be true when selected
* `attached_workspaces` (boolean, optional) - Match workspaces currently bound to this policy. Must be true when selected
* `selected_workspaces` (CrossWorkspacePolicyWorkspaceIdList, optional) - Match an explicit list of destination workspaces

### CrossWorkspacePolicySourceWorkspaces
* `all_workspaces` (boolean, optional) - Match all source workspaces. Must be true when selected
* `attached_workspaces` (boolean, optional) - Match workspaces currently bound to this policy. Must be true when selected
* `selected_workspaces` (CrossWorkspacePolicyWorkspaceIdList, optional) - Match an explicit list of source workspaces

### CrossWorkspacePolicyWorkspaceIdList
* `workspace_ids` (list of integer, optional) - Workspace IDs selected by this rule

### CustomerFacingIngressNetworkPolicy
* `cross_workspace_access` (CustomerFacingIngressNetworkPolicyCrossWorkspaceAccess, optional) - The network policy restrictions for cross-workspace access: which other workspaces may
  access this workspace
* `private_access` (CustomerFacingIngressNetworkPolicyPrivateAccess, optional) - The network policy restrictions for private access.
  Configures how requests arriving over private connectivity are governed
* `public_access` (CustomerFacingIngressNetworkPolicyPublicAccess, optional) - The network policy restrictions for public access to the workspace.
  Configures how public internet traffic is allowed or denied access

### CustomerFacingIngressNetworkPolicyAccountApiDestination
* `scope_qualifier` (string, optional) - Qualifies the breadth of API access for the listed scopes. See ApiScopeQualifier. Possible values are: `API_SCOPE_QUALIFIER_ALL`, `API_SCOPE_QUALIFIER_READ`
* `scopes` (list of string, optional) - The API scopes to match. Use "all-apis" to match any account-level API

### CustomerFacingIngressNetworkPolicyAccountDatabricksOneDestination
* `all_destinations` (boolean, optional) - Must be set to true

### CustomerFacingIngressNetworkPolicyAccountUiDestination
* `all_destinations` (boolean, optional) - Must be set to true

### CustomerFacingIngressNetworkPolicyAppsRuntimeDestination
* `all_destinations` (boolean, optional) - Must be set to true

### CustomerFacingIngressNetworkPolicyAuthentication
* `identities` (list of CustomerFacingIngressNetworkPolicyAuthenticationIdentity, optional) - Valid only when IdentityType is IDENTITY_TYPE_SELECTED_IDENTITIES
* `identity_type` (string, optional) - Possible values are: `IDENTITY_TYPE_ALL_SERVICE_PRINCIPALS`, `IDENTITY_TYPE_ALL_USERS`, `IDENTITY_TYPE_SELECTED_IDENTITIES`

### CustomerFacingIngressNetworkPolicyAuthenticationIdentity
* `principal_id` (integer, optional)
* `principal_type` (string, optional) - Possible values are: `PRINCIPAL_TYPE_SERVICE_PRINCIPAL`, `PRINCIPAL_TYPE_USER`

### CustomerFacingIngressNetworkPolicyCrossWorkspaceAccess
* `restriction_mode` (string, required) - The restriction mode for cross-workspace access. Possible values are: `FULL_ACCESS`, `LEGACY_MODE`, `RESTRICTED_ACCESS`
* `allow_rules` (list of CustomerFacingIngressNetworkPolicyCrossWorkspaceIngressRule, optional) - Allow rules are evaluated after deny rules. A request matching any allow rule is
  allowed; a request matching no rule is denied by default. Only applies when
  restriction_mode is RESTRICTED_ACCESS
* `deny_rules` (list of CustomerFacingIngressNetworkPolicyCrossWorkspaceIngressRule, optional) - Deny rules are evaluated first. A request matching any deny rule is denied,
  regardless of allow rules. Only applies when restriction_mode is RESTRICTED_ACCESS

### CustomerFacingIngressNetworkPolicyCrossWorkspaceIngressRule
* `authentication` (CustomerFacingIngressNetworkPolicyAuthentication, optional) - The authenticated identity the request must match. When unset, the rule matches
  all users and service principals
* `destination` (CustomerFacingIngressNetworkPolicyRequestDestination, optional) - The destination the request must match — the resource being accessed, for example
  the workspace UI or workspace APIs. See RequestDestination
* `label` (string, optional) - The label for this ingress rule
* `origin` (CustomerFacingIngressNetworkPolicyCrossWorkspaceRequestOrigin, optional) - The origin the request must match — the source workspace the request comes from,
  either specific source workspaces or any source workspace in any account. See
  CrossWorkspaceRequestOrigin

### CustomerFacingIngressNetworkPolicyCrossWorkspaceRequestOrigin
* `all_source_workspaces` (boolean, optional) - Matches all source workspaces
* `selected_workspaces` (CustomerFacingIngressNetworkPolicyWorkspaceIdList, optional) - Specific source workspace IDs to match

### CustomerFacingIngressNetworkPolicyEndpoints
* `endpoint_ids` (list of string, optional) - The IDs of the registered endpoints. Must contain at least one endpoint ID

### CustomerFacingIngressNetworkPolicyIpRanges
* `ip_ranges` (list of string, optional) - We only support IPv4 and IPv4 CIDR notation for now

### CustomerFacingIngressNetworkPolicyLakebaseRuntimeDestination
* `all_destinations` (boolean, optional) - Must be set to true

### CustomerFacingIngressNetworkPolicyManagedClientApplication
* `name` (string, optional) - Name of the partner platform. Examples include "databricks-slack-app" and "powerbi"
* `regions` (list of string, optional) - Partner regions to allow, e.g., ["EastUS", "WestEurope"]. Only supported for partners that
  connect from published IP ranges; must be empty for partners that connect through a
  Databricks-hosted integration, such as Slack and Microsoft Teams. Each region must belong
  to the partner named in `name`. Region casing matches the partner's source, so values are
  stored verbatim, not lowercased

### CustomerFacingIngressNetworkPolicyPrivateAccess
* `restriction_mode` (string, required) - The restriction mode for private access. Possible values are: `ALLOW_ALL_REGISTERED_ENDPOINTS`, `RESTRICTED_ACCESS`
* `allow_rules` (list of CustomerFacingIngressNetworkPolicyPrivateIngressRule, optional) - Allow rules are evaluated after deny rules. A request matching any allow rule is
  allowed; a request matching no rule is denied by default. Only applies when
  restriction_mode is RESTRICTED_ACCESS
* `deny_rules` (list of CustomerFacingIngressNetworkPolicyPrivateIngressRule, optional) - Deny rules are evaluated first. A request matching any deny rule is denied,
  regardless of allow rules. Only applies when restriction_mode is RESTRICTED_ACCESS

### CustomerFacingIngressNetworkPolicyPrivateIngressRule
* `authentication` (CustomerFacingIngressNetworkPolicyAuthentication, optional) - The authenticated identity the request must match. When unset, the rule matches
  all users and service principals
* `destination` (CustomerFacingIngressNetworkPolicyRequestDestination, optional) - The destination the request must match — the resource being accessed, for example
  the workspace UI, workspace APIs, or account-level APIs. See RequestDestination
* `label` (string, optional) - The label for this ingress rule
* `origin` (CustomerFacingIngressNetworkPolicyPrivateRequestOrigin, optional) - The origin the request must match — the private connectivity the request arrives
  through, for example a specific set of registered endpoints or any endpoint
  registered to the account. See PrivateRequestOrigin

### CustomerFacingIngressNetworkPolicyPrivateRequestOrigin
* `all_private_access` (boolean, optional) - Matches requests arriving over any private connectivity, including registered
  endpoints and the workspace's Azure Private Link (ui-api) endpoints.
  Can only be used in deny rules of workspace-level network policies.
  Must be set to true when specified
* `all_registered_endpoints` (boolean, optional) - Matches requests arriving through any endpoint registered to the account.
  Must be set to true when specified
* `azure_workspace_private_link` (boolean, optional) - Matches requests arriving through the workspace's Azure Private Link (ui-api)
  endpoints. Can only be used in deny rules of workspace-level network policies.
  Must be set to true when specified
* `endpoints` (CustomerFacingIngressNetworkPolicyEndpoints, optional) - Matches requests arriving through any of the specified registered endpoints

### CustomerFacingIngressNetworkPolicyPublicAccess
* `restriction_mode` (string, required) - Possible values are: `FULL_ACCESS`, `RESTRICTED_ACCESS`
* `allow_rules` (list of CustomerFacingIngressNetworkPolicyPublicIngressRule, optional)
* `deny_rules` (list of CustomerFacingIngressNetworkPolicyPublicIngressRule, optional)

### CustomerFacingIngressNetworkPolicyPublicIngressRule
* `authentication` (CustomerFacingIngressNetworkPolicyAuthentication, optional)
* `destination` (CustomerFacingIngressNetworkPolicyRequestDestination, optional)
* `label` (string, optional) - The label for this ingress rule
* `origin` (CustomerFacingIngressNetworkPolicyPublicRequestOrigin, optional)

### CustomerFacingIngressNetworkPolicyPublicRequestOrigin
* `all_ip_ranges` (boolean, optional) - Matches all IPv4 and IPv6 ranges (both public and private)
* `excluded_ip_ranges` (CustomerFacingIngressNetworkPolicyIpRanges, optional) - Excluded means: all public IP ranges except this one
* `included_ip_ranges` (CustomerFacingIngressNetworkPolicyIpRanges, optional) - Will not allow IP ranges with private IPs
* `managed_client_application` (CustomerFacingIngressNetworkPolicyManagedClientApplication, optional) - A Databricks-managed partner platform (e.g., Slack, Power BI), identified by name.
  OAuth-based partners (e.g., Slack, Microsoft Teams) are matched by their OAuth application
  and are supported in workspace-attached policies only. IP-based partners are matched by
  their published ranges and are supported in both workspace-attached policies and the
  account-policy. Supported in allow rules only

### CustomerFacingIngressNetworkPolicyRequestDestination
* `account_api` (CustomerFacingIngressNetworkPolicyAccountApiDestination, optional) - Matches requests to account-level APIs.
  Can only be used in the account-level network policy
* `account_databricks_one` (CustomerFacingIngressNetworkPolicyAccountDatabricksOneDestination, optional) - Account DatabricksOne destination is not supported
* `account_ui` (CustomerFacingIngressNetworkPolicyAccountUiDestination, optional) - Matches requests to the account console UI.
  Can only be used in the account-level network policy
* `all_destinations` (boolean, optional) - When true, match all destinations, no other destination fields can be set.
  When not set or false, at least one specific destination must be provided
* `apps_runtime` (CustomerFacingIngressNetworkPolicyAppsRuntimeDestination, optional)
* `lakebase_runtime` (CustomerFacingIngressNetworkPolicyLakebaseRuntimeDestination, optional)
* `workspace_api` (CustomerFacingIngressNetworkPolicyWorkspaceApiDestination, optional)
* `workspace_ui` (CustomerFacingIngressNetworkPolicyWorkspaceUiDestination, optional)

### CustomerFacingIngressNetworkPolicyWorkspaceApiDestination
* `excluded_scopes` (list of string, optional) - Inverse of `scopes`: matches every API scope EXCEPT those listed here
  ("allow all except"). Mutually exclusive with `scopes` — a single
  destination may set at most one of the two
* `scope_qualifier` (string, optional) - Qualifies the breadth of API access for the listed scopes. See ApiScopeQualifier. Possible values are: `API_SCOPE_QUALIFIER_ALL`, `API_SCOPE_QUALIFIER_READ`
* `scopes` (list of string, optional)

### CustomerFacingIngressNetworkPolicyWorkspaceIdList
* `workspace_ids` (list of integer, optional)

### CustomerFacingIngressNetworkPolicyWorkspaceUiDestination
* `all_destinations` (boolean, optional) - Must be set to true

### EgressNetworkPolicyNetworkAccessPolicy
* `restriction_mode` (string, required) - The restriction mode that controls how serverless workloads can access the internet. Possible values are: `FULL_ACCESS`, `RESTRICTED_ACCESS`
* `allowed_databricks_destinations` (list of EgressNetworkPolicyNetworkAccessPolicyDatabricksDestination, optional) - List of Databricks workspace destinations that serverless workloads are
  allowed to access when in RESTRICTED_ACCESS mode
* `allowed_internet_destinations` (list of EgressNetworkPolicyNetworkAccessPolicyInternetDestination, optional) - List of internet destinations that serverless workloads are allowed to access when in RESTRICTED_ACCESS mode
* `allowed_storage_destinations` (list of EgressNetworkPolicyNetworkAccessPolicyStorageDestination, optional) - List of storage destinations that serverless workloads are allowed to access when in RESTRICTED_ACCESS mode
* `blocked_internet_destinations` (list of EgressNetworkPolicyNetworkAccessPolicyInternetDestination, optional) - List of internet destinations that serverless workloads are blocked from accessing.
  These destinations are enforced when restriction mode is RESTRICTED_ACCESS or DRY_RUN.
  Currently supports DNS_NAME type only; IP_RANGE support is planned
* `policy_enforcement` (EgressNetworkPolicyNetworkAccessPolicyPolicyEnforcement, optional) - Optional. When policy_enforcement is not provided, we default to ENFORCE_MODE_ALL_SERVICES

### EgressNetworkPolicyNetworkAccessPolicyDatabricksDestination
* `workspace_ids` (list of integer, optional) - The workspace IDs to allow egress traffic to

### EgressNetworkPolicyNetworkAccessPolicyInternetDestination
* `destination` (string, optional) - The internet destination to which access will be allowed. Format dependent on the destination type
* `internet_destination_type` (string, optional) - The type of internet destination. Currently only DNS_NAME is supported. Possible values are: `DNS_NAME`

### EgressNetworkPolicyNetworkAccessPolicyPolicyEnforcement
* `dry_run_mode_product_filter` (list of string, optional) - When empty, it means dry run for all products.
  When non-empty, it means dry run for specific products and for the other products, they will run in enforced mode
* `enforcement_mode` (string, optional) - The mode of policy enforcement. ENFORCED blocks traffic that violates policy,
  while DRY_RUN only logs violations without blocking. When not specified,
  defaults to ENFORCED. Possible values are: `DRY_RUN`, `ENFORCED`

### EgressNetworkPolicyNetworkAccessPolicyStorageDestination
* `azure_storage_account` (string, optional) - The Azure storage account name
* `azure_storage_service` (string, optional) - The Azure storage service type (blob, dfs, etc.)
* `bucket_name` (string, optional)
* `region` (string, optional)
* `storage_destination_type` (string, optional) - The type of storage destination. Possible values are: `AWS_S3`, `AZURE_STORAGE`, `GOOGLE_CLOUD_STORAGE`

### NetworkPolicyEgress
* `network_access` (EgressNetworkPolicyNetworkAccessPolicy, optional) - The access policy enforced for egress traffic to the internet

## Attributes
In addition to the above arguments, the following attributes are exported:
* `account_id` (string) - The associated account ID for this Network Policy object

## Import
As of Terraform v1.5, resources can be imported through configuration.
```hcl
import {
  id = "network_policy_id"
  to = databricks_account_network_policy.this
}
```

If you are using an older version of Terraform, import the resource using the `terraform import` command as follows:
```sh
terraform import databricks_account_network_policy.this "network_policy_id"
```