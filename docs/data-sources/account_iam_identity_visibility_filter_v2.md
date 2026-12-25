---
subcategory: "Identity and Access Management"
---
# databricks_account_iam_identity_visibility_filter_v2 Data Source
[![GA](https://img.shields.io/badge/Release_Stage-GA-green)](https://docs.databricks.com/aws/en/release-notes/release-types)

[API Documentation](https://docs.databricks.com/api/account/iamv2)

Reads a single identity-visibility filter by its resource name, `accounts/{account_id}/identity-visibility-filters/{identity_visibility_filter_id}`. The data source returns the filter's rule, not the groups it matches.

-> **Note** This data source can only be used with an account-level provider, and requires account admin privileges.


## Example Usage
Example usage:

Look up a single identity-visibility filter by its resource name.

```hcl
data "databricks_account_iam_identity_visibility_filter_v2" "this" {
  name = "accounts/00000000-0000-0000-0000-000000000000/identity-visibility-filters/finance-groups"
}
```


## Arguments
The following arguments are supported:
* `name` (string, required) - The resource name of the filter, in the format
  `accounts/{account_id}/identity-visibility-filters/{identity_visibility_filter_id}`

## Attributes
The following attributes are exported:
* `exact` (ExactMatchRule) - Matches a group by its ID in your IdP
* `name` (string) - The resource name of the filter, in the format
  `accounts/{account_id}/identity-visibility-filters/{identity_visibility_filter_id}`
* `prefix` (PrefixMatchRule) - Matches groups whose display name starts with a prefix
* `principal_type` (string) - The type of principal the filter applies to. Set it to `GROUP`. Other types aren't supported. Possible values are: `GROUP`, `SERVICE_PRINCIPAL`, `USER`
* `regex` (RegexMatchRule) - Matches groups whose display name matches a regular expression

### ExactMatchRule
* `external_id` (string) - The ID of the group in your IdP, not its Databricks ID. It's matched exactly, including case

### PrefixMatchRule
* `display_name_prefix` (string) - The prefix to match. It must contain at least one non-whitespace character. Leading and
  trailing spaces are kept

### RegexMatchRule
* `display_name_regex` (string) - The RE2 regular expression to match against the whole display name. At most 255 characters