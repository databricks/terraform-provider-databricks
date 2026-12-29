---
subcategory: "Settings"
---

# databricks_enhanced_security_monitoring_workspace_setting Resource

[API Documentation](https://docs.databricks.com/api/workspace/enhancedsecuritymonitoring)

The `databricks_enhanced_security_monitoring_workspace_setting` resource allows you to control whether enhanced security monitoring 
is enabled for the current workspace. If the compliance security profile is enabled, this is automatically enabled. By default, 
it is disabled. However, if the compliance security profile is enabled, this is automatically enabled. If the compliance security 
profile is disabled, you can enable or disable this setting and it is not permanent.

-> This resource needs a workspace-level provider, or an account-level provider with `provider_config.workspace_id` or the provider's `workspace_id` set.

~> On Azure you need to use [azurerm_databricks_workspace](https://registry.terraform.io/providers/hashicorp/azurerm/latest/docs/resources/databricks_workspace#enhanced_security_monitoring_enabled-1) resource to configure this setting.

## Example Usage

```hcl
resource "databricks_enhanced_security_monitoring_workspace_setting" "this" {
  enhanced_security_monitoring_workspace {
    is_enabled = true
  }
}
```

## Argument Reference

The resource supports the following arguments:

 - `enhanced_security_monitoring_workspace` block with following attributes:
   - `is_enabled` - (Required) Enable the Enhanced Security Monitoring on the workspace
 - `provider_config` - (Optional) Configure the provider for management through account provider. This block consists of the following fields:
   - `workspace_id` - (Required) Workspace ID which the resource belongs to. This workspace must be part of the account which the provider is configured with.

## Import

This resource can be imported by predefined name `global`:

```hcl
import {
  to = databricks_enhanced_security_monitoring_workspace_setting.this
  id = "global"
}
```

Alternatively, when using `terraform` version 1.4 or earlier, import using the `terraform import` command:

```bash
terraform import databricks_enhanced_security_monitoring_workspace_setting.this global
```
