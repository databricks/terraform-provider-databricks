---
subcategory: "Deployment"
---
# databricks_mws_ncc_private_endpoint_rule Resource

[API Documentation](https://docs.databricks.com/api/account/networkconnectivity)

Allows you to create a private endpoint in a [Network Connectivity Config](mws_network_connectivity_config.md) that can be used to [configure private connectivity from serverless compute](https://learn.microsoft.com/en-us/azure/databricks/security/network/serverless-network-security/serverless-private-link).

-> This resource can only be used with an account-level provider!

-> This feature is available on Azure, and in Public Preview on AWS. GCP support described below requires the Plugin Framework implementation and access to the corresponding GCP feature.

## Plugin Framework Opt-In

A Plugin Framework implementation of this resource is available. The default remains the SDK V2 implementation; to opt in, set the environment variable `export DATABRICKS_TF_ENABLED_PF_RESOURCES="databricks_mws_ncc_private_endpoint_rule"`. Once opted in, `terraform apply` waits for the rule to leave `CREATING` before returning: `PENDING` and `ESTABLISHED` succeed, while a `CREATE_FAILED`, `REJECTED`, `DISCONNECTED`, or `EXPIRED` connection state surfaces as an apply-time error instead of on the next plan.

GCP support is provided only through Plugin Framework. The default SDKv2 implementation is unchanged and does not support updating GCP targets. Set the opt-in variable in every environment running Terraform, including CI:

```sh
export DATABRICKS_TF_ENABLED_PF_RESOURCES=databricks_mws_ncc_private_endpoint_rule
```

This selects Plugin Framework for every `databricks_mws_ncc_private_endpoint_rule` resource in the run, not for individual resource blocks. AWS and Azure remain supported.

To opt an existing SDKv2-managed GCP rule into Plugin Framework, keep its Terraform configuration and state, enable the opt-in, and run `terraform plan` to review the result before applying. SDKv2 stored `all_vpc_sc_services = false` and `service_attachment = ""` for selectors left out of the configuration, while Plugin Framework leaves them unset, so the first plan may show a one-time in-place update of those values to `null`. Applying it changes only Terraform state: it sends no API request and never replaces the rule. Selectors set explicitly, including `all_vpc_sc_services = false` or `service_attachment = ""`, are kept as written. No manual state editing or re-import is needed. Target validation is performed by the API when applying, not during planning.

## Example Usage

Create private endpoints to an Azure storage account and an Azure standard load balancer.

```hcl
variable "region" {}
variable "prefix" {}

resource "databricks_mws_network_connectivity_config" "ncc" {
  provider = databricks.account
  name     = "ncc-for-${var.prefix}"
  region   = var.region
}

resource "databricks_mws_ncc_private_endpoint_rule" "storage" {
  provider                       = databricks.account
  network_connectivity_config_id = databricks_mws_network_connectivity_config.ncc.network_connectivity_config_id
  resource_id                    = "/subscriptions/653bb673-1234-abcd-a90b-d064d5d53ca4/resourcegroups/example-resource-group/providers/Microsoft.Storage/storageAccounts/examplesa"
  group_id                       = "blob"
}

resource "databricks_mws_ncc_private_endpoint_rule" "slb" {
  provider                       = databricks.account
  network_connectivity_config_id = databricks_mws_network_connectivity_config.ncc.network_connectivity_config_id
  resource_id                    = "/subscriptions/653bb673-1234-abcd-a90b-d064d5d53ca4/resourcegroups/example-resource-group/providers/Microsoft.Network/privatelinkServices/example-private-link-service"
  domain_names                   = ["my-example.exampledomain.com"]
}

```

Create a private endpoint rule to an AWS VPC endpoint and to an S3 bucket.

```hcl
variable "region" {}
variable "prefix" {}

resource "databricks_mws_network_connectivity_config" "ncc" {
  provider = databricks.account
  name     = "ncc-for-${var.prefix}"
  region   = var.region
}

resource "databricks_mws_ncc_private_endpoint_rule" "storage" {
  provider                       = databricks.account
  network_connectivity_config_id = databricks_mws_network_connectivity_config.ncc.network_connectivity_config_id
  endpoint_service               = "com.amazonaws.us-east-1.s3"
  resource_names                 = ["bucket"]
}

resource "databricks_mws_ncc_private_endpoint_rule" "vpce" {
  provider                       = databricks.account
  network_connectivity_config_id = databricks_mws_network_connectivity_config.ncc.network_connectivity_config_id
  endpoint_service               = "com.amazonaws.vpce.us-west-2.vpce-svc-xyz"
  domain_names                   = ["subdomain.internal.net"]
}
```

Create a GCP Private Service Connect rule for selected Google APIs after enabling Plugin Framework as shown above.

```hcl
resource "databricks_mws_ncc_private_endpoint_rule" "google_apis" {
  provider                       = databricks.account
  network_connectivity_config_id = databricks_mws_network_connectivity_config.ncc.network_connectivity_config_id

  gcp_endpoint {
    google_api_endpoints {
      endpoints = ["storage.googleapis.com", "bigquery.googleapis.com"]
    }
  }
}
```

## Argument Reference

The following arguments are available:

* `network_connectivity_config_id` - Canonical unique identifier of Network Connectivity Config in Databricks Account. Change forces creation of a new resource.
* `resource_id` - (Azure only) The Azure resource ID of the target resource. Change forces creation of a new resource.
* `group_id` - (Azure only) Not used by customer-managed private endpoint services. The sub-resource type (group ID) of the target resource. Must be one of supported resource types (i.e., `blob`, `dfs`, `sqlServer` , etc. Consult the [Azure documentation](https://learn.microsoft.com/en-us/azure/private-link/private-endpoint-overview#private-link-resource) for full list of supported resources). Note that to connect to workspace root storage (root DBFS), you need two endpoints, one for `blob` and one for `dfs`. Change forces creation of a new resource. Conflicts with `domain_names`.
* `domain_names`
  * On Azure: List of domain names of target private link service. Only used by private endpoints to customer-managed private endpoint services. Conflicts with `group_id`.
  * On AWS: List of target resource FQDNs accessible via the VPC endpoint service. Only used by private endpoints towards a VPC endpoint service behind a customer-managed VPC endpoint service. Conflicts with `resource_names`.
* `endpoint_service` - (AWS only) Example `com.amazonaws.vpce.us-east-1.vpce-svc-123abcc1298abc123`. The full target AWS endpoint service name that connects to the destination resources of the private endpoint. Change forces creation of a new resource.
* `resource_names` - (AWS only) Only used by private endpoints towards AWS S3 service. List of globally unique S3 bucket names that will be accessed via the VPC endpoint. The bucket names must be in the same region as the NCC/endpoint service. Conflict with `domain_names`.
* `gcp_endpoint` - (GCP, Plugin Framework only) Private Service Connect target. Select one of the following targets. The API validates the selection on apply. Google API target changes are sent as in-place updates. Changing `service_attachment` forces a new resource.
  * `service_attachment` - Nonempty service attachment URL, for example `projects/my-project/regions/us-east4/serviceAttachments/my-attachment`.
  * `google_api_endpoints` - Block containing an `endpoints` list of Google API hostnames. The list is optional in the Terraform schema. The API requires a valid target on apply.
  * `all_vpc_sc_services` - Set to `true` to select all supported services.
* `enabled` - Activation status for AWS S3 endpoints and GCP Google API targets (`google_api_endpoints` or `all_vpc_sc_services = true`). GCP requires Plugin Framework. Can only be updated after the private endpoint rule is successfully created.

## Attribute Reference

In addition to all arguments above, the following attributes are exported:

* `rule_id`- the ID of a private endpoint rule.
* `endpoint_name` - The name of the Azure private endpoint resource, e.g. "databricks-088781b3-77fa-4132-b429-1af0d91bc593-pe-3cb31234"
* `connection_state` - The current status of this private endpoint. The private endpoint rules are effective only if the connection state is `ESTABLISHED`. Remember that you must approve new endpoints on your resources in the cloud console before they take effect.
The possible values are:
  * `PENDING`: The endpoint has been created and pending approval.
  * `ESTABLISHED`: The endpoint has been approved and is ready to be used in your serverless compute resources.
  * `REJECTED`: Connection was rejected by the private link resource owner.
  * `DISCONNECTED`: Connection was removed by the private link resource owner, the private endpoint becomes informative and should be deleted for clean-up.
  * `EXPIRED`: If the endpoint was created but not approved in 14 days, it will be EXPIRED.
  * `CREATING`: The endpoint creation is in progress. Once successfully created, the state transitions to `PENDING`.
  * `CREATE_FAILED`: The endpoint creation failed; see `error_message` for details.
* `account_id` - The Databricks account ID that owns this private endpoint rule.
* `error_message` - Error message describing why the rule is in a `CREATE_FAILED` or otherwise failed state, if any.
* `id` - The composite resource identifier, in the form `<network_connectivity_config_id>/<rule_id>`, used for import.
* `deactivated` - Whether this private endpoint is deactivated.
* `deactivated_at` - Time in epoch milliseconds when this object was deactivated.
* `creation_time` - Time in epoch milliseconds when this object was created.
* `updated_time` - Time in epoch milliseconds when this object was updated.
* `enabled` - Activation status for AWS S3 endpoints and GCP Google API targets (`google_api_endpoints` or `all_vpc_sc_services = true`). GCP requires Plugin Framework.
* `vpc_endpoint_id` - The AWS VPC endpoint ID. You can use this ID to identify the VPC endpoint created by Databricks.
* `gcp_endpoint.psc_endpoint_uri` - (GCP, Plugin Framework only) URI of the Private Service Connect endpoint created by Databricks.

## Import

This resource can be imported using the Network Connectivity Config ID and the rule ID, separated by a slash.

```hcl
import {
  to = databricks_mws_ncc_private_endpoint_rule.this
  id = "<network_connectivity_config_id>/<rule_id>"
}
```

Alternatively, when using `terraform` version 1.4 or earlier, import using the `terraform import` command:

```sh
terraform import databricks_mws_ncc_private_endpoint_rule.this "<network_connectivity_config_id>/<rule_id>"
```

## Related Resources

The following resources are used in the context:

* [databricks_mws_network_connectivity_config](mws_network_connectivity_config.md) to create Network Connectivity Config objects.
* [databricks_mws_ncc_binding](mws_ncc_binding.md) to attach an NCC to a workspace.
