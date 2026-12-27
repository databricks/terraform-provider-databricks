---
subcategory: "Quality Monitor"
---
# databricks_quality_monitor_v2 Resource
[![Public Beta](https://img.shields.io/badge/Release_Stage-Public_Beta-orange)](https://docs.databricks.com/aws/en/release-notes/release-types)

[API Documentation](https://docs.databricks.com/api/workspace/qualitymonitorv2)

~> **Deprecated** This resource is deprecated. Please use `databricks_data_quality_monitor` instead.

Users with MANAGE Schema can use quality monitor v2 to set up data quality monitoring checks for UC objects, currently support schema. 


-> **Note** This resource can only be used with an workspace-level provider!


## Example Usage
~> **Deprecated** This resource is deprecated. Please use `databricks_data_quality_monitor` instead.

```hcl
resource "databricks_schema" "this" {
  catalog_name = "my_catalog"
  name = "my_schema"
}
resource "databricks_quality_monitor_v2" "this" {
  object_type = "schema"
  object_id = databricks_schema.this.schema_id
}
```


## Arguments
The following arguments are supported:
* `object_id` (string, required) - The uuid of the request object. For example, schema id
* `object_type` (string, required) - The type of the monitored object. Can be one of the following: schema
* `validity_check_configurations` (list of ValidityCheckConfiguration, optional) - Validity check configurations for anomaly detection
* `provider_config` (ProviderConfig, optional) - Configure the provider for management through account provider.

### ProviderConfig
* `workspace_id` (string,optional) - Workspace ID which the resource belongs to. This workspace must be part of the account which the provider is configured with.

### AnomalyDetectionConfig
* `excluded_table_full_names` (list of string, optional) - List of fully qualified table names to exclude from anomaly detection

### PercentNullValidityCheck
* `column_names` (list of string, optional) - List of column names to check for null percentage
* `upper_bound` (number, optional) - Optional upper bound; we should use auto determined bounds for now

### RangeValidityCheck
* `column_names` (list of string, optional) - List of column names to check for range validity
* `lower_bound` (number, optional) - Lower bound for the range
* `upper_bound` (number, optional) - Upper bound for the range

### UniquenessValidityCheck
* `column_names` (list of string, optional) - List of column names to check for uniqueness

### ValidityCheckConfiguration
* `name` (string, optional) - Can be set by system. Does not need to be user facing
* `percent_null_validity_check` (PercentNullValidityCheck, optional)
* `range_validity_check` (RangeValidityCheck, optional)
* `uniqueness_validity_check` (UniquenessValidityCheck, optional)

## Attributes
In addition to the above arguments, the following attributes are exported:
* `anomaly_detection_config` (AnomalyDetectionConfig)

### AnomalyDetectionConfig
* `last_run_id` (string) - Run id of the last run of the workflow
* `latest_run_status` (string) - The status of the last run of the workflow. Possible values are: `ANOMALY_DETECTION_RUN_STATUS_CANCELED`, `ANOMALY_DETECTION_RUN_STATUS_FAILED`, `ANOMALY_DETECTION_RUN_STATUS_JOB_DELETED`, `ANOMALY_DETECTION_RUN_STATUS_PENDING`, `ANOMALY_DETECTION_RUN_STATUS_RUNNING`, `ANOMALY_DETECTION_RUN_STATUS_SUCCESS`, `ANOMALY_DETECTION_RUN_STATUS_UNKNOWN`, `ANOMALY_DETECTION_RUN_STATUS_WORKSPACE_MISMATCH_ERROR`

## Import
As of Terraform v1.5, resources can be imported through configuration.
```hcl
import {
  id = "object_type,object_id"
  to = databricks_quality_monitor_v2.this
}
```

If you are using an older version of Terraform, import the resource using the `terraform import` command as follows:
```sh
terraform import databricks_quality_monitor_v2.this "object_type,object_id"
```

When using an account-level provider, Terraform does not pass `provider_config` to the provider during import, so pass the workspace ID in the resource identity instead of `id`. This requires Terraform 1.12 or later, and does not work with the `terraform import` command. Set the same workspace ID in the resource's `provider_config`. If the two differ, Terraform plans to replace the imported resource:
```hcl
import {
  to = databricks_quality_monitor_v2.this
  identity = {
    id           = "object_type,object_id"
    workspace_id = "<workspace-id>"
  }
}

resource "databricks_quality_monitor_v2" "this" {
  # ...
  provider_config = {
    workspace_id = "<workspace-id>"
  }
}
```