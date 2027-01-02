---
subcategory: "Settings"
---
# databricks_account_network_policy Data Source
[![GA](https://img.shields.io/badge/Release_Stage-GA-green)](https://docs.databricks.com/aws/en/release-notes/release-types)

[API Documentation](https://docs.databricks.com/api/account/networkpolicies)

This data source can be used to get a single network policy.

-> **Note** This data source can only be used with an account-level provider!

## Example Usage
Referring to a network policy by id:

```hcl
data "databricks_account_network_policy" "this" {
  policy_id = "test"
}
```

## Arguments
The following arguments are supported:
* `network_policy_id` (string, required) - The unique identifier for the network policy

## Attributes
The following attributes are exported:
* `account_id` (string) - The associated account ID for this Network Policy object
* `cross_workspace_policy` (CrossWorkspacePolicy) - Access between workspaces, controlled independently from internet access
* `egress` (NetworkPolicyEgress) - The network policies applying for egress traffic
* `ingress` (CustomerFacingIngressNetworkPolicy) - The network policies applying for ingress traffic
* `ingress_dry_run` (CustomerFacingIngressNetworkPolicy) - The ingress policy for dry run mode. Dry run will always run even if the request
  is allowed by the ingress policy. When this field is set, the policy will be evaluated
  and emit logs only without blocking requests
* `network_policy_id` (string) - The unique identifier for the network policy

### CrossWorkspacePolicy
* `allow_rules` (list of CrossWorkspacePolicyCrossWorkspaceRule) - Rules that allow cross-workspace traffic in RESTRICTED_ACCESS mode. COMPATIBILITY_MODE accepts
  only the rule that Databricks creates when it migrates the workspace destinations previously
  allowed for egress, which keeps those destinations reachable
* `deny_rules` (list of CrossWorkspacePolicyCrossWorkspaceRule) - Evaluated at ingress only, before allow rules
* `restriction_mode` (string) - One mode for ingress and egress. Absent or unspecified means compatibility mode. Possible values are: `COMPATIBILITY_MODE`, `FULL_ACCESS`, `RESTRICTED_ACCESS`

### CrossWorkspacePolicyCrossWorkspaceRule
* `authentication` (CustomerFacingIngressNetworkPolicyAuthentication) - Principal constraint, evaluated only at ingress
* `destination_scope` (CustomerFacingIngressNetworkPolicyRequestDestination) - API constraint, evaluated only at ingress
* `destination_workspaces` (CrossWorkspacePolicyDestinationWorkspaces) - Destination workspaces to which the rule applies
* `label` (string) - Optional label identifying the rule in policy logs
* `source_workspaces` (CrossWorkspacePolicySourceWorkspaces) - Source workspaces to which the rule applies

### CrossWorkspacePolicyDestinationWorkspaces
* `all_workspaces` (boolean) - Match all destination workspaces. Must be true when selected
* `attached_workspaces` (boolean) - Match workspaces currently bound to this policy. Must be true when selected
* `selected_workspaces` (CrossWorkspacePolicyWorkspaceIdList) - Match an explicit list of destination workspaces

### CrossWorkspacePolicySourceWorkspaces
* `all_workspaces` (boolean) - Match all source workspaces. Must be true when selected
* `attached_workspaces` (boolean) - Match workspaces currently bound to this policy. Must be true when selected
* `selected_workspaces` (CrossWorkspacePolicyWorkspaceIdList) - Match an explicit list of source workspaces

### CrossWorkspacePolicyWorkspaceIdList
* `workspace_ids` (list of integer) - Workspace IDs selected by this rule

### CustomerFacingIngressNetworkPolicy
* `cross_workspace_access` (CustomerFacingIngressNetworkPolicyCrossWorkspaceAccess) - The network policy restrictions for cross-workspace access: which other workspaces may
  access this workspace
* `private_access` (CustomerFacingIngressNetworkPolicyPrivateAccess) - The network policy restrictions for private access.
  Configures how requests arriving over private connectivity are governed
* `public_access` (CustomerFacingIngressNetworkPolicyPublicAccess) - The network policy restrictions for public access to the workspace.
  Configures how public internet traffic is allowed or denied access

### CustomerFacingIngressNetworkPolicyAccountApiDestination
* `scope_qualifier` (string) - Qualifies the breadth of API access for the listed scopes. See ApiScopeQualifier. Possible values are: `API_SCOPE_QUALIFIER_ALL`, `API_SCOPE_QUALIFIER_READ`
* `scopes` (list of string) - The API scopes to match. Use "all-apis" to match any account-level API

### CustomerFacingIngressNetworkPolicyAccountDatabricksOneDestination
* `all_destinations` (boolean) - Must be set to true

### CustomerFacingIngressNetworkPolicyAccountUiDestination
* `all_destinations` (boolean) - Must be set to true

### CustomerFacingIngressNetworkPolicyAppsRuntimeDestination
* `all_destinations` (boolean) - Must be set to true

### CustomerFacingIngressNetworkPolicyAuthentication
* `identities` (list of CustomerFacingIngressNetworkPolicyAuthenticationIdentity) - Valid only when IdentityType is IDENTITY_TYPE_SELECTED_IDENTITIES
* `identity_type` (string) - Possible values are: `IDENTITY_TYPE_ALL_SERVICE_PRINCIPALS`, `IDENTITY_TYPE_ALL_USERS`, `IDENTITY_TYPE_SELECTED_IDENTITIES`

### CustomerFacingIngressNetworkPolicyAuthenticationIdentity
* `principal_id` (integer)
* `principal_type` (string) - Possible values are: `PRINCIPAL_TYPE_SERVICE_PRINCIPAL`, `PRINCIPAL_TYPE_USER`

### CustomerFacingIngressNetworkPolicyCrossWorkspaceAccess
* `allow_rules` (list of CustomerFacingIngressNetworkPolicyCrossWorkspaceIngressRule) - Allow rules are evaluated after deny rules. A request matching any allow rule is
  allowed; a request matching no rule is denied by default. Only applies when
  restriction_mode is RESTRICTED_ACCESS
* `deny_rules` (list of CustomerFacingIngressNetworkPolicyCrossWorkspaceIngressRule) - Deny rules are evaluated first. A request matching any deny rule is denied,
  regardless of allow rules. Only applies when restriction_mode is RESTRICTED_ACCESS
* `restriction_mode` (string) - The restriction mode for cross-workspace access. Possible values are: `FULL_ACCESS`, `LEGACY_MODE`, `RESTRICTED_ACCESS`

### CustomerFacingIngressNetworkPolicyCrossWorkspaceIngressRule
* `authentication` (CustomerFacingIngressNetworkPolicyAuthentication) - The authenticated identity the request must match. When unset, the rule matches
  all users and service principals
* `destination` (CustomerFacingIngressNetworkPolicyRequestDestination) - The destination the request must match — the resource being accessed, for example
  the workspace UI or workspace APIs. See RequestDestination
* `label` (string) - The label for this ingress rule
* `origin` (CustomerFacingIngressNetworkPolicyCrossWorkspaceRequestOrigin) - The origin the request must match — the source workspace the request comes from,
  either specific source workspaces or any source workspace in any account. See
  CrossWorkspaceRequestOrigin

### CustomerFacingIngressNetworkPolicyCrossWorkspaceRequestOrigin
* `all_source_workspaces` (boolean) - Matches all source workspaces
* `selected_workspaces` (CustomerFacingIngressNetworkPolicyWorkspaceIdList) - Specific source workspace IDs to match

### CustomerFacingIngressNetworkPolicyEndpoints
* `endpoint_ids` (list of string) - The IDs of the registered endpoints. Must contain at least one endpoint ID

### CustomerFacingIngressNetworkPolicyIpRanges
* `ip_ranges` (list of string) - We only support IPv4 and IPv4 CIDR notation for now

### CustomerFacingIngressNetworkPolicyLakebaseRuntimeDestination
* `all_destinations` (boolean) - Must be set to true

### CustomerFacingIngressNetworkPolicyManagedClientApplication
* `name` (string) - Name of the partner platform. Examples include "databricks-slack-app" and "powerbi"
* `regions` (list of string) - Partner regions to allow, e.g., ["EastUS", "WestEurope"]. Only supported for partners that
  connect from published IP ranges; must be empty for partners that connect through a
  Databricks-hosted integration, such as Slack and Microsoft Teams. Each region must belong
  to the partner named in `name`. Region casing matches the partner's source, so values are
  stored verbatim, not lowercased

### CustomerFacingIngressNetworkPolicyPrivateAccess
* `allow_rules` (list of CustomerFacingIngressNetworkPolicyPrivateIngressRule) - Allow rules are evaluated after deny rules. A request matching any allow rule is
  allowed; a request matching no rule is denied by default. Only applies when
  restriction_mode is RESTRICTED_ACCESS
* `deny_rules` (list of CustomerFacingIngressNetworkPolicyPrivateIngressRule) - Deny rules are evaluated first. A request matching any deny rule is denied,
  regardless of allow rules. Only applies when restriction_mode is RESTRICTED_ACCESS
* `restriction_mode` (string) - The restriction mode for private access. Possible values are: `ALLOW_ALL_REGISTERED_ENDPOINTS`, `RESTRICTED_ACCESS`

### CustomerFacingIngressNetworkPolicyPrivateIngressRule
* `authentication` (CustomerFacingIngressNetworkPolicyAuthentication) - The authenticated identity the request must match. When unset, the rule matches
  all users and service principals
* `destination` (CustomerFacingIngressNetworkPolicyRequestDestination) - The destination the request must match — the resource being accessed, for example
  the workspace UI, workspace APIs, or account-level APIs. See RequestDestination
* `label` (string) - The label for this ingress rule
* `origin` (CustomerFacingIngressNetworkPolicyPrivateRequestOrigin) - The origin the request must match — the private connectivity the request arrives
  through, for example a specific set of registered endpoints or any endpoint
  registered to the account. See PrivateRequestOrigin

### CustomerFacingIngressNetworkPolicyPrivateRequestOrigin
* `all_private_access` (boolean) - Matches requests arriving over any private connectivity, including registered
  endpoints and the workspace's Azure Private Link (ui-api) endpoints.
  Can only be used in deny rules of workspace-level network policies.
  Must be set to true when specified
* `all_registered_endpoints` (boolean) - Matches requests arriving through any endpoint registered to the account.
  Must be set to true when specified
* `azure_workspace_private_link` (boolean) - Matches requests arriving through the workspace's Azure Private Link (ui-api)
  endpoints. Can only be used in deny rules of workspace-level network policies.
  Must be set to true when specified
* `endpoints` (CustomerFacingIngressNetworkPolicyEndpoints) - Matches requests arriving through any of the specified registered endpoints

### CustomerFacingIngressNetworkPolicyPublicAccess
* `allow_rules` (list of CustomerFacingIngressNetworkPolicyPublicIngressRule)
* `deny_rules` (list of CustomerFacingIngressNetworkPolicyPublicIngressRule)
* `restriction_mode` (string) - Possible values are: `FULL_ACCESS`, `RESTRICTED_ACCESS`

### CustomerFacingIngressNetworkPolicyPublicIngressRule
* `authentication` (CustomerFacingIngressNetworkPolicyAuthentication)
* `destination` (CustomerFacingIngressNetworkPolicyRequestDestination)
* `label` (string) - The label for this ingress rule
* `origin` (CustomerFacingIngressNetworkPolicyPublicRequestOrigin)

### CustomerFacingIngressNetworkPolicyPublicRequestOrigin
* `all_ip_ranges` (boolean) - Matches all IPv4 and IPv6 ranges (both public and private)
* `excluded_ip_ranges` (CustomerFacingIngressNetworkPolicyIpRanges) - Excluded means: all public IP ranges except this one
* `included_ip_ranges` (CustomerFacingIngressNetworkPolicyIpRanges) - Will not allow IP ranges with private IPs
* `managed_client_application` (CustomerFacingIngressNetworkPolicyManagedClientApplication) - A Databricks-managed partner platform (e.g., Slack, Power BI), identified by name.
  OAuth-based partners (e.g., Slack, Microsoft Teams) are matched by their OAuth application
  and are supported in workspace-attached policies only. IP-based partners are matched by
  their published ranges and are supported in both workspace-attached policies and the
  account-policy. Supported in allow rules only

### CustomerFacingIngressNetworkPolicyRequestDestination
* `account_api` (CustomerFacingIngressNetworkPolicyAccountApiDestination) - Matches requests to account-level APIs.
  Can only be used in the account-level network policy
* `account_databricks_one` (CustomerFacingIngressNetworkPolicyAccountDatabricksOneDestination) - Account DatabricksOne destination is not supported
* `account_ui` (CustomerFacingIngressNetworkPolicyAccountUiDestination) - Matches requests to the account console UI.
  Can only be used in the account-level network policy
* `all_destinations` (boolean) - When true, match all destinations, no other destination fields can be set.
  When not set or false, at least one specific destination must be provided
* `apps_runtime` (CustomerFacingIngressNetworkPolicyAppsRuntimeDestination)
* `lakebase_runtime` (CustomerFacingIngressNetworkPolicyLakebaseRuntimeDestination)
* `workspace_api` (CustomerFacingIngressNetworkPolicyWorkspaceApiDestination)
* `workspace_ui` (CustomerFacingIngressNetworkPolicyWorkspaceUiDestination)

### CustomerFacingIngressNetworkPolicyWorkspaceApiDestination
* `excluded_scopes` (list of string) - Inverse of `scopes`: matches every API scope EXCEPT those listed here
  ("allow all except"). Mutually exclusive with `scopes` — a single
  destination may set at most one of the two
* `scope_qualifier` (string) - Qualifies the breadth of API access for the listed scopes. See ApiScopeQualifier. Possible values are: `API_SCOPE_QUALIFIER_ALL`, `API_SCOPE_QUALIFIER_READ`
* `scopes` (list of string)

### CustomerFacingIngressNetworkPolicyWorkspaceIdList
* `workspace_ids` (list of integer)

### CustomerFacingIngressNetworkPolicyWorkspaceUiDestination
* `all_destinations` (boolean) - Must be set to true

### EgressNetworkPolicyNetworkAccessPolicy
* `allowed_databricks_destinations` (list of EgressNetworkPolicyNetworkAccessPolicyDatabricksDestination) - List of Databricks workspace destinations that serverless workloads are
  allowed to access when in RESTRICTED_ACCESS mode
* `allowed_internet_destinations` (list of EgressNetworkPolicyNetworkAccessPolicyInternetDestination) - List of internet destinations that serverless workloads are allowed to access when in RESTRICTED_ACCESS mode
* `allowed_storage_destinations` (list of EgressNetworkPolicyNetworkAccessPolicyStorageDestination) - List of storage destinations that serverless workloads are allowed to access when in RESTRICTED_ACCESS mode
* `blocked_internet_destinations` (list of EgressNetworkPolicyNetworkAccessPolicyInternetDestination) - List of internet destinations that serverless workloads are blocked from accessing.
  These destinations are enforced when restriction mode is RESTRICTED_ACCESS or DRY_RUN.
  Currently supports DNS_NAME type only; IP_RANGE support is planned
* `policy_enforcement` (EgressNetworkPolicyNetworkAccessPolicyPolicyEnforcement) - Optional. When policy_enforcement is not provided, we default to ENFORCE_MODE_ALL_SERVICES
* `restriction_mode` (string) - The restriction mode that controls how serverless workloads can access the internet. Possible values are: `FULL_ACCESS`, `RESTRICTED_ACCESS`

### EgressNetworkPolicyNetworkAccessPolicyDatabricksDestination
* `workspace_ids` (list of integer) - The workspace IDs to allow egress traffic to

### EgressNetworkPolicyNetworkAccessPolicyInternetDestination
* `destination` (string) - The internet destination to which access will be allowed. Format dependent on the destination type
* `internet_destination_type` (string) - The type of internet destination. Currently only DNS_NAME is supported. Possible values are: `DNS_NAME`

### EgressNetworkPolicyNetworkAccessPolicyPolicyEnforcement
* `dry_run_mode_product_filter` (list of string) - When empty, it means dry run for all products.
  When non-empty, it means dry run for specific products and for the other products, they will run in enforced mode
* `enforcement_mode` (string) - The mode of policy enforcement. ENFORCED blocks traffic that violates policy,
  while DRY_RUN only logs violations without blocking. When not specified,
  defaults to ENFORCED. Possible values are: `DRY_RUN`, `ENFORCED`

### EgressNetworkPolicyNetworkAccessPolicyStorageDestination
* `azure_storage_account` (string) - The Azure storage account name
* `azure_storage_service` (string) - The Azure storage service type (blob, dfs, etc.)
* `bucket_name` (string)
* `region` (string)
* `storage_destination_type` (string) - The type of storage destination. Possible values are: `AWS_S3`, `AZURE_STORAGE`, `GOOGLE_CLOUD_STORAGE`

### NetworkPolicyEgress
* `network_access` (EgressNetworkPolicyNetworkAccessPolicy) - The access policy enforced for egress traffic to the internet