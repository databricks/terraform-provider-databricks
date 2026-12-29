---
subcategory: "Knowledge"
---
# databricks_knowledge_page Data Source
[![GA](https://img.shields.io/badge/Release_Stage-GA-green)](https://docs.databricks.com/aws/en/release-notes/release-types)

[API Documentation](https://docs.databricks.com/api/workspace/knowledge)

Retrieves a single knowledge page by its resource name (`pages/{page_id}`), including its body, synonyms, state, and owner.


## Example Usage
```hcl
data "databricks_knowledge_page" "revenue" {
  name = "pages/00000000-0000-0000-0000-000000000000"
}
```


## Arguments
The following arguments are supported:
* `name` (string, required) - Resource name in the form `pages/{page_id}`, where `page_id` is a
  server-generated UUID. Omit on create; required to identify the page on
  update. Get and Delete also address pages by this full resource name
* `provider_config` (ProviderConfig, optional) - Configure the provider for management through account provider.

### ProviderConfig
* `workspace_id` (string,optional) - Workspace ID which the resource belongs to. This workspace must be part of the account which the provider is configured with.

## Attributes
The following attributes are exported:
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