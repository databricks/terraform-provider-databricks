// Code generated from OpenAPI specs by Databricks SDK Generator. DO NOT EDIT.

package knowledge

import (
	"context"
)

// Create and manage knowledge pages — business terms and concepts organized
// by domain and linked to tables, dashboards, notebooks, and other assets so
// users can discover trusted, governed definitions.
//
// Deprecated: Do not use this interface, it will be removed in a future version of the SDK.
type KnowledgeService interface {

	// Create an asset link on a page. For REST, send AssetLink fields directly
	// as the JSON request body; the parent path supplies the page and category.
	// An existing target with the same asset type, scope, and resolved asset ID
	// in that page/category returns the original link and creation time.
	CreateAssetLink(ctx context.Context, request CreateAssetLinkRequest) (*AssetLink, error)

	// Create a knowledge page. Optional `request_id` makes retries idempotent
	// while the page exists; without it, retries can create duplicate drafts.
	// For REST, send Page fields as the JSON body and `request_id` as a query
	// parameter. When page permissions are enforced, creating a published page
	// or assigning another owner requires Page Manager or Domain Admin
	// permissions on the domain, including inherited grants. Creating your own
	// draft requires neither grant.
	//
	// Errors: `INVALID_PARAMETER_VALUE` (missing `page`/`domain` or field
	// validation), `NOT_FOUND` (the referenced `domain` does not exist),
	// `ALREADY_EXISTS` (a published page with the same `domain` and
	// `display_name` already exists), `PERMISSION_DENIED` (insufficient
	// permissions), `RESOURCE_EXHAUSTED` (rate limited), `INTERNAL_ERROR`
	// (unexpected failure).
	CreatePage(ctx context.Context, request CreatePageRequest) (*Page, error)

	// Delete an asset link by its full resource name. Returns NOT_FOUND if the
	// link does not exist, including when it has already been deleted.
	DeleteAssetLink(ctx context.Context, request DeleteAssetLinkRequest) error

	// Delete a knowledge page by resource name.
	//
	// Returns `NOT_FOUND` if no page with the given `name` exists.
	DeletePage(ctx context.Context, request DeletePageRequest) error

	// Get an asset link by its full resource name. Table links return the
	// table's current FQN and require access to that table. Query and Genie
	// links return native UUIDs and require access in the caller's workspace.
	// Returns NOT_FOUND if the link is missing or its target identifier cannot
	// be resolved.
	GetAssetLink(ctx context.Context, request GetAssetLinkRequest) (*AssetLink, error)

	// Get a knowledge page by resource name.
	//
	// Returns `NOT_FOUND` if no page with the given `name` exists.
	GetPage(ctx context.Context, request GetPageRequest) (*Page, error)

	// List visible knowledge pages in the account, optionally narrowed by
	// `domain` and `state`. With a domain filter, the caller must administer
	// that domain, including through inherited grants. Without a domain filter,
	// including when filtering only by state, account-wide Manage Discover or
	// Account Admin permission is required. List returns page metadata.
	ListPages(ctx context.Context, request ListPagesRequest) (*ListPagesResponse, error)

	// Update an existing knowledge page. For REST, send Page fields directly as
	// the JSON body and supply `update_mask` as a query parameter. The resource
	// `name` identifies the page; omitted mask fields retain their stored
	// values.
	//
	// Errors: `INVALID_PARAMETER_VALUE` (field validation or a nonexistent
	// target domain), `NOT_FOUND` (the page does not exist), `ALREADY_EXISTS`
	// (a rename or domain change would collide with another published page),
	// `PERMISSION_DENIED` (insufficient permissions), `RESOURCE_EXHAUSTED`,
	// `ABORTED`, `INTERNAL_ERROR`.
	UpdatePage(ctx context.Context, request UpdatePageRequest) (*Page, error)
}
