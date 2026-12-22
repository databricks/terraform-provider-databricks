---
subcategory: "Unity Catalog"
---
# databricks_credential Resource

[API Documentation](https://docs.databricks.com/api/workspace/credentials)

A credential represents an authentication and authorization mechanism for accessing services on your cloud tenant. Each credential is subject to Unity Catalog access-control policies that control which users and groups can access the credential.

-> This resource needs a workspace-level provider, or an account-level provider with `provider_config.workspace_id` or the provider's `workspace_id` set.

The type of credential to be created is determined by the `purpose` field, which should be either `SERVICE` or `STORAGE`:

- `purpose = "SERVICE"` creates a service credential, which gives access to external cloud services.
- `purpose = "STORAGE"` creates a storage credential, which gives access to cloud storage, for example through a [databricks_external_location](external_location.md). The [databricks_storage_credential](storage_credential.md) resource also manages storage credentials, but not service credentials.

The caller must be a metastore admin or have the metastore privilege `CREATE_STORAGE_CREDENTIAL` for storage credentials, or `CREATE_SERVICE_CREDENTIAL` for service credentials. The user who creates the credential can delegate ownership to another user or group to manage permissions on it

On AWS, the IAM role for a credential requires a trust policy. See [documentation](https://docs.databricks.com/en/connect/unity-catalog/cloud-services/service-credentials.html#step-1-create-an-iam-role) for more details. The data source [databricks_aws_unity_catalog_assume_role_policy](../data-sources/aws_unity_catalog_assume_role_policy.md) can be used to create the necessary AWS Unity Catalog assume role policy.

## Example Usage

For AWS

```hcl
resource "databricks_credential" "external" {
  name = aws_iam_role.external_data_access.name
  aws_iam_role {
    role_arn = aws_iam_role.external_data_access.arn
  }
  purpose = "SERVICE"
  comment = "Managed by TF"
}

resource "databricks_grants" "external_creds" {
  credential = databricks_credential.external.id
  grant {
    principal  = "Data Engineers"
    privileges = ["ACCESS"]
  }
}
```

For AWS, to build the IAM role's trust policy from the credential's computed `external_id` and `unity_catalog_iam_arn`, create the credential with `skip_validation` first and the IAM role after it:

```hcl
locals {
  role_name = "example-service-credential"
}

resource "databricks_credential" "this" {
  name            = local.role_name
  purpose         = "SERVICE"
  skip_validation = true
  aws_iam_role {
    role_arn = "arn:aws:iam::${var.aws_account_id}:role/${local.role_name}"
  }
}

data "databricks_aws_unity_catalog_assume_role_policy" "this" {
  aws_account_id        = var.aws_account_id
  role_name             = local.role_name
  external_id           = databricks_credential.this.aws_iam_role[0].external_id
  unity_catalog_iam_arn = databricks_credential.this.aws_iam_role[0].unity_catalog_iam_arn
}

resource "aws_iam_role" "this" {
  name               = local.role_name
  assume_role_policy = data.databricks_aws_unity_catalog_assume_role_policy.this.json
}
```

For Azure

```hcl
resource "databricks_credential" "external_mi" {
  name = "mi_credential"
  azure_managed_identity {
    access_connector_id = azurerm_databricks_access_connector.example.id
  }
  purpose = "SERVICE"
  comment = "Managed identity credential managed by TF"
}

resource "databricks_grants" "external_creds" {
  credential = databricks_credential.external_mi.id
  grant {
    principal  = "Data Engineers"
    privileges = ["ACCESS"]
  }
}
```

For GCP 

```hcl
resource "databricks_credential" "external_gcp_sa" {
  name = "gcp_sa_credential"
  databricks_gcp_service_account {}
  purpose = "SERVICE"
  comment = "GCP SA credential managed by TF"
}

resource "databricks_grants" "external_creds" {
  credential = databricks_credential.external_gcp_sa.id
  grant {
    principal  = "Data Engineers"
    privileges = ["ACCESS"]
  }
}
```

## Argument Reference

The following arguments are required:

- `name` - Name of the credential, which must be unique within the [databricks_metastore](metastore.md). Change of the `name` forces creation of a new resource.
- `purpose` - Indicates the purpose of the credential. Can be `SERVICE` or `STORAGE`.
- `owner` - (Optional) Username/groupname/sp application_id of the credential owner.
- `read_only` - (Optional) Indicates whether the credential is only usable for read operations. Only applicable when purpose is `STORAGE`.
- `skip_validation` - (Optional) Suppress validation errors if any & force save the credential.
- `force_destroy` - (Optional) Delete credential regardless of its dependencies.
- `force_update` - (Optional) Update credential regardless of its dependents.
- `isolation_mode` - (Optional) Whether the credential is accessible from all workspaces or a specific set of workspaces. Can be `ISOLATION_MODE_ISOLATED` or `ISOLATION_MODE_OPEN`. Setting the credential to `ISOLATION_MODE_ISOLATED` will automatically restrict access to only from the current workspace.

`aws_iam_role` optional configuration block for credential details for AWS:

- `role_arn` - The Amazon Resource Name (ARN) of the AWS IAM role you want to use to setup the trust policy, of the form `arn:aws:iam::1234567890:role/MyRole-AJJHDSKSDF`

`azure_managed_identity` optional configuration block for using managed identity as credential details for Azure (recommended over `azure_service_principal`):

- `access_connector_id` - The Resource ID of the Azure Databricks Access Connector resource, of the form `/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg-name/providers/Microsoft.Databricks/accessConnectors/connector-name`.

- `managed_identity_id` - (Optional) The Resource ID of the Azure User Assigned Managed Identity associated with Azure Databricks Access Connector, of the form `/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg-name/providers/Microsoft.ManagedIdentity/userAssignedIdentities/user-managed-identity-name`.

`azure_service_principal` optional configuration block to use service principal as credential details for Azure. Only applicable when purpose is `STORAGE` (Legacy):

- `directory_id` - The directory ID corresponding to the Azure Active Directory (AAD) tenant of the application
- `application_id` - The application ID of the application registration within the referenced AAD tenant
- `client_secret` - The client secret generated for the above app ID in AAD. **This field is redacted on output**

`databricks_gcp_service_account` optional configuration block for creating a Databricks-managed GCP Service Account:

- `email` (output only) - The email of the GCP service account created, to be granted access to relevant buckets.

* `provider_config` - (Optional) Configure the provider for management through account provider. This block consists of the following fields:
  * `workspace_id` - (Required) Workspace ID which the resource belongs to. This workspace must be part of the account which the provider is configured with.

## Attribute Reference

In addition to all arguments above, the following attributes are exported:

- `id` - ID of this credential - same as the `name`.
- `credential_id` - Unique ID of the credential.
- `full_name` - The full name of the credential.
- `metastore_id` - Unique identifier of the parent metastore.
- `created_at` - Time at which this credential was created, in epoch milliseconds.
- `created_by` - Username of the credential creator.
- `updated_at` - Time at which this credential was last modified, in epoch milliseconds.
- `updated_by` - Username of the user who last modified the credential.
- `used_for_managed_storage` - Whether this credential is the current metastore's root storage credential. Only applicable when purpose is `STORAGE`.
- `aws_iam_role` exposes two additional attributes:

  - `external_id` - The external ID used in role assumption to prevent the confused deputy problem. Reference it as `databricks_credential.this.aws_iam_role[0].external_id`.
  - `unity_catalog_iam_arn` - The Amazon Resource Name (ARN) of the AWS IAM user managed by Databricks. This is the identity that is going to assume the AWS IAM role.

- `azure_managed_identity` exposes one additional attribute:

  - `credential_id` - The Databricks internal ID that represents this managed identity.

- `databricks_gcp_service_account` exposes these attributes:

  - `email` - The email of the GCP service account created, to be granted access to relevant buckets.
  - `credential_id` - The Databricks internal ID that represents this service account.
  - `private_key_id` - The ID that represents the private key for this service account.

## Import

This resource can be imported by name:

```hcl
import {
  to = databricks_credential.this
  id = "<name>"
}
```

Alternatively, when using `terraform` version 1.4 or earlier, import using the `terraform import` command:

```bash
terraform import databricks_credential.this <name>
```
