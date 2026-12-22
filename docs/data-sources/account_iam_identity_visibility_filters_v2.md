---
subcategory: "Identity and Access Management"
---
# databricks_account_iam_identity_visibility_filters_v2 Data Source
[![GA](https://img.shields.io/badge/Release_Stage-GA-green)](https://docs.databricks.com/aws/en/release-notes/release-types)

[API Documentation](https://docs.databricks.com/api/account/iamv2)

Lists the identity-visibility filters in an account. The data source returns the rules, not the groups they match.

-> **Note** This data source can only be used with an account-level provider, and requires account admin privileges.


## Example Usage
Example usage:

List all identity-visibility filters in an account.

```hcl
data "databricks_account_iam_identity_visibility_filters_v2" "all" {
  parent = "accounts/00000000-0000-0000-0000-000000000000"
}
```


## Arguments
The following arguments are supported:
* `parent` (string, required) - The resource name of the account, in the format `accounts/{account_id}`
* `page_size` (integer, optional) - The maximum number of filters to return, up to 1000. The default is 100. A page can contain
  fewer filters


## Attributes
This data source exports a single attribute, `identity_visibility_filters`. It is a list of resources, each with the following attributes:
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