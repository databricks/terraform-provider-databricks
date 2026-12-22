---
subcategory: "Identity and Access Management"
---
# databricks_account_iam_identity_visibility_filter_v2 Resource
[![GA](https://img.shields.io/badge/Release_Stage-GA-green)](https://docs.databricks.com/aws/en/release-notes/release-types)

[API Documentation](https://docs.databricks.com/api/account/iamv2)

Manages an identity-visibility filter, an account-level rule that controls which groups from your identity provider (IdP) can be found in directory search and group pickers when automatic identity management is on. A filter applies to every workspace in the account.

Set `principal_type` to `GROUP` and set exactly one of `exact`, `prefix`, or `regex`. A filter can't be updated, so any change to it replaces the filter.

If the account has no group filters, all groups are visible. Deleting the last filter makes every group visible again.

-> **Note** This resource can only be used with an account-level provider, and requires account admin privileges.


## Example Usage
Example usage:

Makes groups whose display name starts with `data-` visible. Matching is case-sensitive, so `data-platform` matches and `Data-platform` doesn't.

```hcl
resource "databricks_account_iam_identity_visibility_filter_v2" "this" {
  parent         = "accounts/00000000-0000-0000-0000-000000000000"
  principal_type = "GROUP"
  prefix = {
    display_name_prefix = "data-"
  }
}
```

### Match a group by its IdP ID

Matches one group by its ID in your IdP, not its Databricks ID. The ID is matched exactly, including case.

```hcl
resource "databricks_account_iam_identity_visibility_filter_v2" "exact" {
  parent         = "accounts/00000000-0000-0000-0000-000000000000"
  principal_type = "GROUP"
  exact = {
    external_id = "<group-id-in-your-idp>"
  }
}
```

### Match group names with a regular expression

Matches groups whose whole display name matches an RE2 regular expression. Matching is case-sensitive and the expression can be at most 255 characters. To match part of a name, add `.*`, as in `.*-admins`.

```hcl
resource "databricks_account_iam_identity_visibility_filter_v2" "regex" {
  parent         = "accounts/00000000-0000-0000-0000-000000000000"
  principal_type = "GROUP"
  regex = {
    display_name_regex = ".*-admins"
  }
}
```


## Arguments
The following arguments are supported:
* `parent` (string, required) - The resource name of the account, in the format `accounts/{account_id}`
* `principal_type` (string, required) - The type of principal the filter applies to. Set it to `GROUP`. Other types aren't supported. Possible values are: `GROUP`, `SERVICE_PRINCIPAL`, `USER`
* `exact` (ExactMatchRule, optional) - Matches a group by its ID in your IdP
* `identity_visibility_filter_id` (string, optional) - The ID to give the filter, which becomes the last part of its resource name. If you leave it
  empty, Databricks generates one. It can't contain `/`
* `prefix` (PrefixMatchRule, optional) - Matches groups whose display name starts with a prefix
* `regex` (RegexMatchRule, optional) - Matches groups whose display name matches a regular expression

### ExactMatchRule
* `external_id` (string, required) - The ID of the group in your IdP, not its Databricks ID. It's matched exactly, including case

### PrefixMatchRule
* `display_name_prefix` (string, required) - The prefix to match. It must contain at least one non-whitespace character. Leading and
  trailing spaces are kept

### RegexMatchRule
* `display_name_regex` (string, required) - The RE2 regular expression to match against the whole display name. At most 255 characters

## Attributes
In addition to the above arguments, the following attributes are exported:
* `name` (string) - The resource name of the filter, in the format
  `accounts/{account_id}/identity-visibility-filters/{identity_visibility_filter_id}`

## Import
As of Terraform v1.5, resources can be imported through configuration.
```hcl
import {
  id = "name"
  to = databricks_account_iam_identity_visibility_filter_v2.this
}
```

If you are using an older version of Terraform, import the resource using the `terraform import` command as follows:
```sh
terraform import databricks_account_iam_identity_visibility_filter_v2.this "name"
```