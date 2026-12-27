---
subcategory: "Machine Learning"
---
# databricks_materialized_features_feature_tag Resource
[![Private Preview](https://img.shields.io/badge/Release_Stage-Private_Preview-blueviolet)](https://docs.databricks.com/aws/en/release-notes/release-types)



## Example Usage


## Arguments
The following arguments are supported:
* `key` (string, required)
* `value` (string, optional)
* `provider_config` (ProviderConfig, optional) - Configure the provider for management through account provider.

### ProviderConfig
* `workspace_id` (string,optional) - Workspace ID which the resource belongs to. This workspace must be part of the account which the provider is configured with.



## Import
As of Terraform v1.5, resources can be imported through configuration.
```hcl
import {
  id = "key"
  to = databricks_materialized_features_feature_tag.this
}
```

If you are using an older version of Terraform, import the resource using the `terraform import` command as follows:
```sh
terraform import databricks_materialized_features_feature_tag.this "key"
```

When using an account-level provider, Terraform does not pass `provider_config` to the provider during import, so pass the workspace ID in the resource identity instead of `id`. This requires Terraform 1.12 or later, and does not work with the `terraform import` command. Set the same workspace ID in the resource's `provider_config`. If the two differ, Terraform plans to replace the imported resource:
```hcl
import {
  to = databricks_materialized_features_feature_tag.this
  identity = {
    id           = "key"
    workspace_id = "<workspace-id>"
  }
}

resource "databricks_materialized_features_feature_tag" "this" {
  # ...
  provider_config = {
    workspace_id = "<workspace-id>"
  }
}
```