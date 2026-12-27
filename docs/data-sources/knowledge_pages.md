---
subcategory: "Knowledge"
---
# databricks_knowledge_pages Data Source
[![GA](https://img.shields.io/badge/Release_Stage-GA-green)](https://docs.databricks.com/aws/en/release-notes/release-types)

[API Documentation](https://docs.databricks.com/api/workspace/knowledge)

Lists the knowledge pages visible to the caller, optionally filtered by state and by domain. A domain filter includes its subdomains. Each item has values only for `name`, `display_name`, `domain`, `state`, and `update_time`. Use `databricks_knowledge_page` to read the full page. With a `domain` filter, the caller must administer that domain. Without one, the caller needs account-wide Manage Discover or Account Admin permission.


## Example Usage
```hcl
resource "databricks_domain" "finance" {
  tag_key = "finance"
}

data "databricks_knowledge_pages" "finance" {
  filter = "domain = \"${databricks_domain.finance.name}\" AND state = \"PUBLISHED\""
}

output "page_names" {
  value = [for p in data.databricks_knowledge_pages.finance.pages : p.name]
}
```


## Arguments
The following arguments are supported:
* `filter` (string, optional) - Filter clauses with double-quoted values, joined by uppercase `AND`.
  Each field may appear once:
  - `domain = "domains/{domain_id}"` includes that domain and its subdomains.
  - `state = "DRAFT"` or `state = "PUBLISHED"` matches that state exactly.
  For example: `domain = "domains/{domain_id}" AND state = "PUBLISHED"`.
  Other fields and operators are not supported. An omitted or blank filter
  lists visible pages across the account, subject to ListPages permissions
* `page_size` (integer, optional) - Maximum number of pages to return, from 1 to 100. Defaults to 50 when omitted.
  The server may return fewer
* `provider_config` (ProviderConfig, optional) - Configure the provider for management through account provider.

### ProviderConfig
* `workspace_id` (string,optional) - Workspace ID which the resource belongs to. This workspace must be part of the account which the provider is configured with.


## Attributes
This data source exports a single attribute, `pages`. It is a list of resources, each with the following attributes:
* `body` (string) - Page body as Markdown text. An update replaces the entire body when
  `body` is selected by `update_mask`
* `create_time` (string) - Server-assigned creation time, formatted as an RFC 3339 timestamp in JSON
* `description` (string) - Short description of the page. An update replaces the description when
  `description` is selected by `update_mask`
* `display_name` (string) - Human-readable title, 1 to 200 characters.
  Required on create and when selected by `update_mask`.
  Published titles must be unique within the domain
* `domain` (string) - Resource name of the domain this page belongs to; format `domains/{domain_id}`.
  Required on create and when selected by `update_mask`.
  Use the full resource name rather than a bare domain ID
* `name` (string) - Resource name in the form `pages/{page_id}`, where `page_id` is a
  server-generated UUID. Omit on create; required to identify the page on
  update. Get and Delete also address pages by this full resource name
* `owner_ids` (list of string) - Decimal principal ID strings for the page's single owner: a user, group,
  or service principal. Use principal IDs rather than email addresses or
  service-principal application UUIDs. On create, an omitted or empty list
  defaults to the caller; at most one ID may be supplied. An update selecting
  `owner_ids` in `update_mask` must supply exactly one ID to replace the owner
* `state` (string) - Lifecycle state. Omitting it on create defaults to `DRAFT`. Set `PUBLISHED`
  to publish or `DRAFT` to unpublish. An update selecting `state` in
  `update_mask` must explicitly supply `DRAFT` or `PUBLISHED`. Possible values are: `DRAFT`, `PUBLISHED`
* `synonyms` (list of string) - Alternate names or abbreviations. Accepts at most 50 entries, each 1 to
  200 characters. Values are trimmed, deduplicated, and sorted.
  An update replaces the entire list when `synonyms` is selected by
  `update_mask`; an empty list clears it
* `update_time` (string) - Server-assigned last-update time, formatted as an RFC 3339 timestamp in JSON