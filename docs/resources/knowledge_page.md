---
subcategory: "Knowledge"
---
# databricks_knowledge_page Resource
[![GA](https://img.shields.io/badge/Release_Stage-GA-green)](https://docs.databricks.com/aws/en/release-notes/release-types)

[API Documentation](https://docs.databricks.com/api/workspace/knowledge)

This resource allows you to create, read, update, and delete knowledge pages. A knowledge page is a domain-scoped document that describes a business term or concept in the account. The account must have the required preview enabled. Otherwise, the Knowledge API returns `NOT_FOUND`.

In Terraform, set `domain`, `display_name`, `owner_ids`, and `state`, because the server sets a default for an omitted `state` or `owner_ids` and each update sends every field. Set `owner_ids` to the decimal principal ID of the single owner (a user, group, or service principal), without leading zeros or a sign. Set `state` to `DRAFT` or `PUBLISHED`. Because `state` is in every update, each apply that changes a published page publishes a new version of it, also for a change to only `display_name`, `description`, or `owner_ids`.

The server normalizes some values, and a value in another form fails on apply. Write `display_name` without leading or trailing spaces. Write `synonyms` trimmed, without duplicates, and sorted.

The provider does not keep a create request ID across applies. If a create succeeds on the server but the response is lost, the next apply can create a second draft page. Import or delete the first page.

Import only pages that people create. The server manages some pages, for example pages that Genie shares or synthesizes. An external catalog owns each page that an import from that catalog creates. Terraform cannot update those pages and cannot destroy synthesized pages.

A change to `provider_config.workspace_id` replaces the page. A page belongs to the account, so a replace deletes the page for every workspace and creates a new one. Keep the workspace fixed for an existing page.


## Example Usage
```hcl
data "databricks_current_user" "me" {}

resource "databricks_domain" "finance" {
  tag_key = "finance"
}

resource "databricks_knowledge_page" "revenue" {
  domain       = databricks_domain.finance.name
  display_name = "Net revenue"
  description  = "Revenue after refunds and discounts."
  body         = "Net revenue is gross revenue minus refunds, returns, and discounts."
  synonyms     = ["NR", "net sales"]
  owner_ids    = [data.databricks_current_user.me.id]
  state        = "PUBLISHED"
}
```


## Arguments
The following arguments are supported:
* `body` (string, optional) - Page body as Markdown text. An update replaces the entire body when
  `body` is selected by `update_mask`
* `description` (string, optional) - Short description of the page. An update replaces the description when
  `description` is selected by `update_mask`
* `display_name` (string, optional) - Human-readable title, 1 to 200 characters.
  Required on create and when selected by `update_mask`.
  Published titles must be unique within the domain
* `domain` (string, optional) - Resource name of the domain this page belongs to; format `domains/{domain_id}`.
  Required on create and when selected by `update_mask`.
  Use the full resource name rather than a bare domain ID
* `owner_ids` (list of string, optional) - Decimal principal ID strings for the page's single owner: a user, group,
  or service principal. Use principal IDs rather than email addresses or
  service-principal application UUIDs. On create, an omitted or empty list
  defaults to the caller; at most one ID may be supplied. An update selecting
  `owner_ids` in `update_mask` must supply exactly one ID to replace the owner
* `state` (string, optional) - Lifecycle state. Omitting it on create defaults to `DRAFT`. Set `PUBLISHED`
  to publish or `DRAFT` to unpublish. An update selecting `state` in
  `update_mask` must explicitly supply `DRAFT` or `PUBLISHED`. Possible values are: `DRAFT`, `PUBLISHED`
* `synonyms` (list of string, optional) - Alternate names or abbreviations. Accepts at most 50 entries, each 1 to
  200 characters. Values are trimmed, deduplicated, and sorted.
  An update replaces the entire list when `synonyms` is selected by
  `update_mask`; an empty list clears it
* `provider_config` (ProviderConfig, optional) - Configure the provider for management through account provider.

### ProviderConfig
* `workspace_id` (string,optional) - Workspace ID which the resource belongs to. This workspace must be part of the account which the provider is configured with.

## Attributes
In addition to the above arguments, the following attributes are exported:
* `create_time` (string) - Server-assigned creation time, formatted as an RFC 3339 timestamp in JSON
* `name` (string) - Resource name in the form `pages/{page_id}`, where `page_id` is a
  server-generated UUID. Omit on create; required to identify the page on
  update. Get and Delete also address pages by this full resource name
* `update_time` (string) - Server-assigned last-update time, formatted as an RFC 3339 timestamp in JSON

## Import
As of Terraform v1.5, resources can be imported through configuration.
```hcl
import {
  id = "name"
  to = databricks_knowledge_page.this
}
```

If you are using an older version of Terraform, import the resource using the `terraform import` command as follows:
```sh
terraform import databricks_knowledge_page.this "name"
```

When using an account-level provider, Terraform does not pass `provider_config` to the provider during import, so pass the workspace ID in the resource identity instead of `id`. This requires Terraform 1.12 or later, and does not work with the `terraform import` command. Set the same workspace ID in the resource's `provider_config`. If the two differ, Terraform plans to replace the imported resource:
```hcl
import {
  to = databricks_knowledge_page.this
  identity = {
    id           = "name"
    workspace_id = "<workspace-id>"
  }
}

resource "databricks_knowledge_page" "this" {
  # ...
  provider_config = {
    workspace_id = "<workspace-id>"
  }
}
```