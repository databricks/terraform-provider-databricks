---
subcategory: "Unity Catalog"
---
# databricks_artifact_allowlist Resource

[API Documentation](https://docs.databricks.com/api/workspace/artifactallowlists)

In Databricks Runtime 13.3 and above, you can add libraries and init scripts to the allowlist in UC so that users can leverage these artifacts on compute configured with shared access mode.

An artifact allowlist belongs to the Unity Catalog metastore, not to a workspace, so every workspace assigned to the metastore shares it. Define one `databricks_artifact_allowlist` resource per metastore and artifact type, and list all of that type's matchers in it.

~> Each apply replaces the whole allowlist for the artifact type. If the same metastore and artifact type is defined in more than one resource, for example in the configurations of several workspaces on one metastore, each apply overwrites the others and Terraform reports drift.

-> This resource calls the API of a workspace assigned to the metastore. Use it with a workspace-level provider, or with an account-level provider and `provider_config`.

## Example Usage

```hcl
resource "databricks_artifact_allowlist" "init_scripts" {
  artifact_type = "INIT_SCRIPT"
  artifact_matcher {
    artifact   = "/Volumes/inits"
    match_type = "PREFIX_MATCH"
  }
}
```

## Argument Reference

The following arguments are required:

* `artifact_type` - The artifact type of the allowlist. Can be `INIT_SCRIPT`, `LIBRARY_JAR` or `LIBRARY_MAVEN`. Change forces creation of a new resource.

One or more `artifact_matcher` blocks with the following arguments:

* `artifact` - The artifact path or maven coordinate.
* `match_type` - The pattern matching type of the artifact. Only `PREFIX_MATCH` is supported.

The following arguments are optional:

* `provider_config` - (Optional) Configure the provider for management through account provider. This block consists of the following fields:
  * `workspace_id` - (Required) Workspace ID which the resource belongs to. This workspace must be part of the account which the provider is configured with.

## Attribute Reference

In addition to all arguments above, the following attributes are exported:

* `metastore_id` - ID of the parent metastore.
* `created_at` -  Time at which this artifact allowlist was set.
* `created_by` -  Identity that set the artifact allowlist.

## Attribute Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the artifact allow list in form of `metastore_id|artifact_type`.

## Import

This resource can be imported by name:

```hcl
import {
  to = databricks_artifact_allowlist.this
  id = "<metastore_id>|<artifact_type>"
}
```

Alternatively, when using `terraform` version 1.4 or earlier, import using the `terraform import` command:

```bash
terraform import databricks_artifact_allowlist.this "<metastore_id>|<artifact_type>"
```

## Related Resources

The following resources are used in the same context:

* [databricks_cluster](cluster.md) to create [Databricks Clusters](https://docs.databricks.com/clusters/index.html).
* [databricks_library](library.md) to install a [library](https://docs.databricks.com/libraries/index.html) on [databricks_cluster](cluster.md).
