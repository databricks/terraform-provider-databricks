---
subcategory: "Unity Catalog"
---
# databricks_storage_credential Resource

[API Documentation](https://docs.databricks.com/api/workspace/storagecredentials)

To work with external tables, Unity Catalog introduces two new objects to access and work with external cloud storage:

- `databricks_storage_credential` represents authentication methods to access cloud storage (e.g. an IAM role for Amazon S3 or a service principal/managed identity for Azure Storage). Storage credentials are access-controlled to determine which users can use the credential.
- [databricks_external_location](external_location.md) are objects that combine a cloud storage path with a storage credential that can be used to access the location.

-> This resource can be used with an account or workspace-level provider.

-> This resource manages only storage credentials. The [databricks_credential](credential.md) resource manages both storage credentials (`purpose = "STORAGE"`) and service credentials (`purpose = "SERVICE"`), which give access to external cloud services. Use `databricks_credential` to manage service credentials.

On AWS, the IAM role for a storage credential requires a trust policy. See [documentation](https://docs.databricks.com/en/connect/unity-catalog/cloud-storage/storage-credentials.html#step-1-create-an-iam-role) for more details. The data source [databricks_aws_unity_catalog_assume_role_policy](../data-sources/aws_unity_catalog_assume_role_policy.md) can be used to create the necessary AWS Unity Catalog assume role policy.

## Example Usage

For AWS

```hcl
resource "databricks_storage_credential" "external" {
  name = aws_iam_role.external_data_access.name
  aws_iam_role {
    role_arn = aws_iam_role.external_data_access.arn
  }
  comment = "Managed by TF"
}

resource "databricks_grants" "external_creds" {
  storage_credential = databricks_storage_credential.external.id
  grant {
    principal  = "Data Engineers"
    privileges = ["CREATE_EXTERNAL_TABLE"]
  }
}
```

For Azure

```hcl
resource "databricks_storage_credential" "external_mi" {
  name = "mi_credential"
  azure_managed_identity {
    access_connector_id = azurerm_databricks_access_connector.example.id
  }
  comment = "Managed identity credential managed by TF"
}

resource "databricks_grants" "external_creds" {
  storage_credential = databricks_storage_credential.external_mi.id
  grant {
    principal  = "Data Engineers"
    privileges = ["CREATE_EXTERNAL_TABLE"]
  }
}
```

For GCP

```hcl
resource "databricks_storage_credential" "external" {
  name = "the-creds"
  databricks_gcp_service_account {}
}

resource "databricks_grants" "external_creds" {
  storage_credential = databricks_storage_credential.external.id
  grant {
    principal  = "Data Engineers"
    privileges = ["CREATE_EXTERNAL_TABLE"]
  }
}
```

## Argument Reference

The following arguments are required:

- `name` - Name of the storage credential, which must be unique within the [databricks_metastore](metastore.md). Change forces creation of a new resource.
- `metastore_id` - (Required for account-level) Unique identifier of the parent Metastore. If set for workspace-level, it must match the ID of the metastore assigned to the worspace. When changing the metastore assigned to a workspace, this field becomes required.
- `owner` - (Optional) Username/groupname/sp application_id of the storage credential owner.
- `read_only` - (Optional) Indicates whether the storage credential is only usable for read operations.
- `skip_validation` - (Optional) Suppress validation errors if any & force save the storage credential.
- `force_destroy` - (Optional) Delete storage credential regardless of its dependencies.
- `force_update` - (Optional) Update storage credential regardless of its dependents.
- `isolation_mode` - (Optional) Whether the storage credential is accessible from all workspaces or a specific set of workspaces. Can be `ISOLATION_MODE_ISOLATED` or `ISOLATION_MODE_OPEN`. Setting the credential to `ISOLATION_MODE_ISOLATED` will automatically allow access from the current workspace.
- `api` - (Optional) Specifies whether to use account-level or workspace-level API. Valid values are `account` and `workspace`. When not set, the API level is inferred from the provider host.

`aws_iam_role` optional configuration block for credential details for AWS:

- `role_arn` - The Amazon Resource Name (ARN) of the AWS IAM role for S3 data access, of the form `arn:aws:iam::1234567890:role/MyRole-AJJHDSKSDF`.

`azure_managed_identity` optional configuration block for using managed identity as credential details for Azure (recommended over service principal):

- `access_connector_id` - The Resource ID of the Azure Databricks Access Connector resource, of the form `/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg-name/providers/Microsoft.Databricks/accessConnectors/connector-name`.

- `managed_identity_id` - (Optional) The Resource ID of the Azure User Assigned Managed Identity associated with Azure Databricks Access Connector, of the form `/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg-name/providers/Microsoft.ManagedIdentity/userAssignedIdentities/user-managed-identity-name`.

`databricks_gcp_service_account` optional configuration block for creating a Databricks-managed GCP Service Account:

- `email` (output only) - The email of the GCP service account created, to be granted access to relevant buckets.

`cloudflare_api_token` optional configuration block for using a Cloudflare API Token as credential details. This requires account admin access:

- `account_id` - R2 account ID
- `access_key_id` - R2 API token access key ID
- `secret_access_key` - R2 API token secret access key

`azure_service_principal` optional configuration block to use service principal as credential details for Azure (Legacy):

- `directory_id` - The directory ID corresponding to the Azure Active Directory (AAD) tenant of the application
- `application_id` - The application ID of the application registration within the referenced AAD tenant
- `client_secret` - The client secret generated for the above app ID in AAD. **This field is redacted on output**

* `provider_config` - (Optional) Configure the provider for management through account provider. This block consists of the following fields:
  * `workspace_id` - (Required) Workspace ID which the resource belongs to. This workspace must be part of the account which the provider is configured with.

## Attribute Reference

In addition to all arguments above, the following attributes are exported:

- `id` - ID of this storage credential - same as the `name`.
- `storage_credential_id` - Unique ID of storage credential.
- `aws_iam_role` exposes two additional attributes:

  - `external_id` - The external ID used in role assumption to prevent the confused deputy problem.
  - `unity_catalog_iam_arn` - The Amazon Resource Name (ARN) of the AWS IAM user managed by Databricks. This is the identity that is going to assume the AWS IAM role.

## Import

When using a workspace-level provider to manage storage credentials, this resource can be imported by name:

```hcl
import {
  to = databricks_storage_credential.this
  id = "<storage_credential_name>"
}
```

When using an account-level provider to manage storage credentials, use the format `<metastore_id>|<storage_credential_name>`:

```hcl
import {
  to = databricks_storage_credential.this
  id = "<metastore_id>|<storage_credential_name>"
}
```

Alternatively, when using `terraform` version 1.4 or earlier, import using the `terraform import` command:

```bash
# When using a workspace-level provider
terraform import databricks_storage_credential.this <storage_credential_name>

# When using an account-level provider
terraform import databricks_storage_credential.this '<metastore_id>|<storage_credential_name>'
```
