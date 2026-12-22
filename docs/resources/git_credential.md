---
subcategory: "Workspace"
---
# databricks_git_credential Resource

[API Documentation](https://docs.databricks.com/api/workspace/gitcredentials)

This resource allows you to manage credentials for [Databricks Repos](https://docs.databricks.com/repos.html) using [Git Credentials API](https://docs.databricks.com/dev-tools/api/latest/gitcredentials.html).

-> This resource needs a workspace-level provider, or an account-level provider with `provider_config.workspace_id` or the provider's `workspace_id` set.

-> **Note** Write-Only argument `personal_access_token_wo` is available to use in place of `personal_access_token`. Write-Only arguments are supported in HashiCorp Terraform 1.11.0 and later. [Learn more](https://developer.hashicorp.com/terraform/language/manage-sensitive-data/ephemeral#write-only-arguments).

## Example Usage

### Git credential that uses personal access token

You can declare Terraform-managed Git credential using following code:

```hcl
resource "databricks_git_credential" "ado" {
  git_username          = "myuser"
  git_provider          = "azureDevOpsServices"
  personal_access_token = "sometoken"
}
```

### Git credential that uses a write-only personal access token

Use `personal_access_token_wo` to avoid storing the token in the Terraform state. The value can come from an ephemeral resource or a variable. Increment `personal_access_token_wo_version` whenever the token needs to be updated:

```hcl
resource "databricks_git_credential" "ado" {
  git_username                     = "myuser"
  git_provider                     = "azureDevOpsServices"
  personal_access_token_wo         = var.ado_pat
  personal_access_token_wo_version = 1
}
```

### Git credential configuration for Azure Service Principal and Azure DevOps

Databricks now supports Azure service principal federation to Azure DevOps.  Follow the [documentation](https://learn.microsoft.com/en-us/azure/databricks/repos/automate-with-ms-entra) on how to configure service principal federation, and after everything is configured, it could be used as simple as:

```hcl
resource "databricks_git_credential" "ado" {
  git_provider = "azureDevOpsServicesAad"
}
```

### Git credential for a service principal

You can manage Git credentials on behalf of a service principal by specifying `principal_id`:

```hcl
resource "databricks_git_credential" "spn" {
  git_provider          = "gitHub"
  git_username          = "my-service-principal"
  personal_access_token = var.github_pat
  principal_id          = var.databricks_spn_id
}
```

## Argument Reference

The following arguments are supported:

* `personal_access_token` - (Optional, required for some Git providers) The personal access token used to authenticate to the corresponding Git provider. If value is not provided, it's sourced from the first environment variable of [`GITHUB_TOKEN`](https://registry.terraform.io/providers/integrations/github/latest/docs#oauth--personal-access-token), [`GITLAB_TOKEN`](https://registry.terraform.io/providers/gitlabhq/gitlab/latest/docs#required), or [`AZDO_PERSONAL_ACCESS_TOKEN`](https://registry.terraform.io/providers/microsoft/azuredevops/latest/docs#argument-reference), that has a non-empty value. Conflicts with `personal_access_token_wo`.
* `personal_access_token_wo` - (Optional) Write-only alternative to `personal_access_token`: the token is sent to Databricks but never stored in the Terraform state. Requires Terraform 1.11.0 or later and must be used together with `personal_access_token_wo_version`. When set, `personal_access_token` is not sourced from environment variables, and a token previously stored in `personal_access_token` is removed from the state.
* `personal_access_token_wo_version` - (Optional) Use together with `personal_access_token_wo` to trigger an update. Increment this value (starting at 1) when an update to `personal_access_token_wo` is required.
* `git_username` - (Optional, required for some Git providers or when `git_email` is specified) user name at Git provider.  For most Git providers it is only used to set the Git committer & author names for commits, however it may be required for authentication depending on your Git provider / token requirements.
* `git_email` - (Optional, required for some Git providers) The email associated with your Git provider user account. Used for authentication with the remote repository and also sets the author & committer identity for commits.
* `git_provider` -  (Required) case insensitive name of the Git provider.  Following values are supported right now (could be a subject for a change, consult [Git Credentials API documentation](https://docs.databricks.com/dev-tools/api/latest/gitcredentials.html)): `gitHub`, `gitHubEnterprise`, `bitbucketCloud`, `bitbucketServer`, `azureDevOpsServices`, `gitLab`, `gitLabEnterpriseEdition`, `awsCodeCommit`, `azureDevOpsServicesAad`.
* `is_default_for_provider` - (Optional) boolean flag specifying if the credential is the default for the given provider type.
* `name` - (Optional) the name of the git credential, used for identification and ease of lookup.
* `principal_id` - (Optional) The ID of the service principal whose credentials will be managed. Only service principal managers can use this field. When specified, the git credential is created or updated for the given service principal instead of the calling user.
* `force` - (Optional) specify if settings need to be enforced (i.e., to overwrite previously set credential for service principals).
* `provider_config` - (Optional) Configure the provider for management through account provider. This block consists of the following fields:
  * `workspace_id` - (Required) Workspace ID which the resource belongs to. This workspace must be part of the account which the provider is configured with.

## Attribute Reference

In addition to all arguments above, the following attributes are exported:

* `id` - identifier of specific Git credential

## Import

The resource cluster can be imported using ID of Git credential that could be obtained via REST API:

```hcl
import {
  to = databricks_git_credential.this
  id = "<git-credential-id>"
}
```

Alternatively, when using `terraform` version 1.4 or earlier, import using the `terraform import` command:

```bash
terraform import databricks_git_credential.this <git-credential-id>
```

## Related Resources

The following resources are often used in the same context:

* [databricks_repo](repo.md) to manage Databricks Repos.
