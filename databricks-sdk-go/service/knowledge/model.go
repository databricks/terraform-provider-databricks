// Code generated from OpenAPI specs by Databricks SDK Generator. DO NOT EDIT.

package knowledge

import (
	"fmt"

	"github.com/databricks/databricks-sdk-go/common/types/fieldmask"
	"github.com/databricks/databricks-sdk-go/common/types/time"
	"github.com/databricks/databricks-sdk-go/marshal"
)

// A reference or provenance link from a page to an asset. Links are immutable;
// to change the target, delete and re-create the link.
type AssetLink struct {
	// Target identifier within `asset_scope_id`. Required on create. The
	// accepted format depends on `asset_type`; see the identifier rules on each
	// AssetType. For Databricks assets, pass the bare identifier rather than a
	// resource name such as `pages/{page_id}` or `queries/{query_id}`. External
	// assets use the full URL. Create and Get return table FQNs, app UUIDs,
	// query UUIDs, and native Genie space IDs.
	AssetId string `json:"asset_id"`
	// Containing scope of the asset. Required on create for every asset type: -
	// UC table: metastore UUID. - Workspace asset: decimal workspace ID string.
	// - Account page or external URL: the calling account UUID. Pass the bare
	// ID, without a resource-name prefix. Query and Genie links, dashboard UUID
	// inputs, and app-name inputs require this scope to match the caller's
	// workspace.
	AssetScopeId string `json:"asset_scope_id"`
	// Kind of asset this link points to. Required on create;
	// `ASSET_TYPE_UNSPECIFIED` is not a valid target type.
	AssetType AssetType `json:"asset_type"`
	// Server-assigned creation time, formatted as an RFC 3339 timestamp in
	// JSON.
	CreateTime *time.Time `json:"create_time,omitempty"`
	// Resource name of the link. Server-assigned on create, immutable
	// thereafter. Format:
	// `pages/{page_id}/asset-link-categories/{category}/asset-links/{link_id}`,
	// where `category` is `SOURCE` or `RELATED_ASSETS` and `link_id` is a
	// server-generated UUID. Omit on create; use the returned name for
	// Get/Delete.
	Name string `json:"name,omitempty"`

	ForceSendFields []string `json:"-" url:"-"`
}

func (s *AssetLink) UnmarshalJSON(b []byte) error {
	return marshal.Unmarshal(b, s)
}

func (s AssetLink) MarshalJSON() ([]byte, error) {
	return marshal.Marshal(s)
}

// Kind of asset an AssetLink points to.
type AssetType string

const AssetTypeAssetTypeAccountPage AssetType = `ASSET_TYPE_ACCOUNT_PAGE`

const AssetTypeAssetTypeAccountUser AssetType = `ASSET_TYPE_ACCOUNT_USER`

const AssetTypeAssetTypeExternalUrl AssetType = `ASSET_TYPE_EXTERNAL_URL`

const AssetTypeAssetTypeUcTable AssetType = `ASSET_TYPE_UC_TABLE`

const AssetTypeAssetTypeWorkspaceApp AssetType = `ASSET_TYPE_WORKSPACE_APP`

const AssetTypeAssetTypeWorkspaceDashboard AssetType = `ASSET_TYPE_WORKSPACE_DASHBOARD`

const AssetTypeAssetTypeWorkspaceDbsqlQuery AssetType = `ASSET_TYPE_WORKSPACE_DBSQL_QUERY`

const AssetTypeAssetTypeWorkspaceGenieAgent AssetType = `ASSET_TYPE_WORKSPACE_GENIE_AGENT`

const AssetTypeAssetTypeWorkspaceNotebook AssetType = `ASSET_TYPE_WORKSPACE_NOTEBOOK`

// String representation for [fmt.Print]
func (f *AssetType) String() string {
	return string(*f)
}

// Set raw string value and validate it against allowed values
func (f *AssetType) Set(v string) error {
	switch v {
	case `ASSET_TYPE_ACCOUNT_PAGE`, `ASSET_TYPE_ACCOUNT_USER`, `ASSET_TYPE_EXTERNAL_URL`, `ASSET_TYPE_UC_TABLE`, `ASSET_TYPE_WORKSPACE_APP`, `ASSET_TYPE_WORKSPACE_DASHBOARD`, `ASSET_TYPE_WORKSPACE_DBSQL_QUERY`, `ASSET_TYPE_WORKSPACE_GENIE_AGENT`, `ASSET_TYPE_WORKSPACE_NOTEBOOK`:
		*f = AssetType(v)
		return nil
	default:
		return fmt.Errorf(`value "%s" is not one of "ASSET_TYPE_ACCOUNT_PAGE", "ASSET_TYPE_ACCOUNT_USER", "ASSET_TYPE_EXTERNAL_URL", "ASSET_TYPE_UC_TABLE", "ASSET_TYPE_WORKSPACE_APP", "ASSET_TYPE_WORKSPACE_DASHBOARD", "ASSET_TYPE_WORKSPACE_DBSQL_QUERY", "ASSET_TYPE_WORKSPACE_GENIE_AGENT", "ASSET_TYPE_WORKSPACE_NOTEBOOK"`, v)
	}
}

// Values returns all possible values for AssetType.
//
// There is no guarantee on the order of the values in the slice.
func (f *AssetType) Values() []AssetType {
	return []AssetType{
		AssetTypeAssetTypeAccountPage,
		AssetTypeAssetTypeAccountUser,
		AssetTypeAssetTypeExternalUrl,
		AssetTypeAssetTypeUcTable,
		AssetTypeAssetTypeWorkspaceApp,
		AssetTypeAssetTypeWorkspaceDashboard,
		AssetTypeAssetTypeWorkspaceDbsqlQuery,
		AssetTypeAssetTypeWorkspaceGenieAgent,
		AssetTypeAssetTypeWorkspaceNotebook,
	}
}

// Type always returns AssetType to satisfy [pflag.Value] interface
func (f *AssetType) Type() string {
	return "AssetType"
}

type CreateAssetLinkRequest struct {
	// The link to create. `asset_type`, `asset_scope_id`, and `asset_id` are
	// required. The server assigns `name` and `create_time`; the path supplies
	// the page and category. A duplicate target in that category returns the
	// existing link.
	AssetLink AssetLink `json:"asset_link"`
	// Category collection on the page in which to create the link. Format:
	// `pages/{page_id}/asset-link-categories/{category}`, where `{category}` is
	// a `LinkCategory` value (`SOURCE` or `RELATED_ASSETS`).
	Parent string `json:"-" url:"-"`
}

func (s *CreateAssetLinkRequest) UnmarshalJSON(b []byte) error {
	return marshal.Unmarshal(b, s)
}

type CreatePageRequest struct {
	// The page to create. `domain` and `display_name` are required; the server
	// assigns `name`, `create_time`, and `update_time`. Other fields follow the
	// defaults and format requirements documented on Page.
	Page Page `json:"page"`
	// Optional UUIDv4 scoped to the account and caller. Retries return the
	// current page without applying retry payload changes. Every retry must
	// pass request validation and current create permissions, plus view
	// permission on the returned page. Deletion releases the token; later
	// retries may create a new page.
	RequestId string `json:"-" url:"request_id,omitempty"`

	ForceSendFields []string `json:"-" url:"-"`
}

func (s *CreatePageRequest) UnmarshalJSON(b []byte) error {
	return marshal.Unmarshal(b, s)
}

func (s CreatePageRequest) MarshalJSON() ([]byte, error) {
	return marshal.Marshal(s)
}

type DeleteAssetLinkRequest struct {
	// Resource name of the link to delete. Format:
	// `pages/{page_id}/asset-link-categories/{category}/asset-links/{link_id}`
	Name string `json:"-" url:"-"`
}

func (s *DeleteAssetLinkRequest) UnmarshalJSON(b []byte) error {
	return marshal.Unmarshal(b, s)
}

type DeletePageRequest struct {
	// Resource name of the page to delete. Format: `pages/{page_id}`
	Name string `json:"-" url:"-"`
}

func (s *DeletePageRequest) UnmarshalJSON(b []byte) error {
	return marshal.Unmarshal(b, s)
}

type GetAssetLinkRequest struct {
	// Resource name of the link to retrieve. Format:
	// `pages/{page_id}/asset-link-categories/{category}/asset-links/{link_id}`
	Name string `json:"-" url:"-"`
}

func (s *GetAssetLinkRequest) UnmarshalJSON(b []byte) error {
	return marshal.Unmarshal(b, s)
}

type GetPageRequest struct {
	// Resource name of the page to retrieve. Format: `pages/{page_id}`
	Name string `json:"-" url:"-"`
}

func (s *GetPageRequest) UnmarshalJSON(b []byte) error {
	return marshal.Unmarshal(b, s)
}

type ListPagesRequest struct {
	// Filter clauses with double-quoted values, joined by uppercase `AND`. Each
	// field may appear once: - `domain = "domains/{domain_id}"` includes that
	// domain and its subdomains. - `state = "DRAFT"` or `state = "PUBLISHED"`
	// matches that state exactly. For example: `domain = "domains/{domain_id}"
	// AND state = "PUBLISHED"`. Other fields and operators are not supported.
	// An omitted or blank filter lists visible pages across the account,
	// subject to ListPages permissions.
	Filter string `json:"-" url:"filter,omitempty"`
	// Maximum number of pages to return, from 1 to 100. Defaults to 50 when
	// omitted. The server may return fewer.
	PageSize int `json:"-" url:"page_size,omitempty"`
	// Opaque `next_page_token` from a previous ListPages response. Omit on the
	// first request; pass it unchanged and keep the same filter when
	// continuing.
	PageToken string `json:"-" url:"page_token,omitempty"`

	ForceSendFields []string `json:"-" url:"-"`
}

func (s *ListPagesRequest) UnmarshalJSON(b []byte) error {
	return marshal.Unmarshal(b, s)
}

func (s ListPagesRequest) MarshalJSON() ([]byte, error) {
	return marshal.Marshal(s)
}

// Response for ListPages.
type ListPagesResponse struct {
	// Opaque continuation token. Pass as `page_token` to continue, even if this
	// response contains fewer than `page_size` pages or no pages. An absent or
	// empty token means there are no more results.
	NextPageToken string `json:"next_page_token,omitempty"`
	// The requested pages. Each page includes only `name`, `display_name`,
	// `domain`, `state`, and `update_time`. Use GetPage for the full resource.
	// The list can be empty even when `next_page_token` is present.
	Pages []Page `json:"pages,omitempty"`

	ForceSendFields []string `json:"-" url:"-"`
}

func (s *ListPagesResponse) UnmarshalJSON(b []byte) error {
	return marshal.Unmarshal(b, s)
}

func (s ListPagesResponse) MarshalJSON() ([]byte, error) {
	return marshal.Marshal(s)
}

// A knowledge page: a domain-scoped governance document describing a concept or
// term in the account.
type Page struct {
	// Page body as Markdown text. An update replaces the entire body when
	// `body` is selected by `update_mask`.
	Body string `json:"body,omitempty"`
	// Server-assigned creation time, formatted as an RFC 3339 timestamp in
	// JSON.
	CreateTime *time.Time `json:"create_time,omitempty"`
	// Short description of the page. An update replaces the description when
	// `description` is selected by `update_mask`.
	Description string `json:"description,omitempty"`
	// Human-readable title, 1 to 200 characters. Required on create and when
	// selected by `update_mask`. Published titles must be unique within the
	// domain.
	DisplayName string `json:"display_name,omitempty"`
	// Resource name of the domain this page belongs to; format
	// `domains/{domain_id}`. Required on create and when selected by
	// `update_mask`. Use the full resource name rather than a bare domain ID.
	Domain string `json:"domain,omitempty"`
	// Resource name in the form `pages/{page_id}`, where `page_id` is a
	// server-generated UUID. Omit on create; required to identify the page on
	// update. Get and Delete also address pages by this full resource name.
	Name string `json:"name,omitempty"`
	// Decimal principal ID strings for the page's single owner: a user, group,
	// or service principal. Use principal IDs rather than email addresses or
	// service-principal application UUIDs. On create, an omitted or empty list
	// defaults to the caller; at most one ID may be supplied. An update
	// selecting `owner_ids` in `update_mask` must supply exactly one ID to
	// replace the owner.
	OwnerIds []string `json:"owner_ids,omitempty"`
	// Lifecycle state. Omitting it on create defaults to `DRAFT`. Set
	// `PUBLISHED` to publish or `DRAFT` to unpublish. An update selecting
	// `state` in `update_mask` must explicitly supply `DRAFT` or `PUBLISHED`.
	State State `json:"state,omitempty"`
	// Alternate names or abbreviations. Accepts at most 50 entries, each 1 to
	// 200 characters. Values are trimmed, deduplicated, and sorted. An update
	// replaces the entire list when `synonyms` is selected by `update_mask`; an
	// empty list clears it.
	Synonyms []string `json:"synonyms,omitempty"`
	// Server-assigned last-update time, formatted as an RFC 3339 timestamp in
	// JSON.
	UpdateTime *time.Time `json:"update_time,omitempty"`

	ForceSendFields []string `json:"-" url:"-"`
}

func (s *Page) UnmarshalJSON(b []byte) error {
	return marshal.Unmarshal(b, s)
}

func (s Page) MarshalJSON() ([]byte, error) {
	return marshal.Marshal(s)
}

// Lifecycle state of a Page.
type State string

const StateDraft State = `DRAFT`

const StatePublished State = `PUBLISHED`

// String representation for [fmt.Print]
func (f *State) String() string {
	return string(*f)
}

// Set raw string value and validate it against allowed values
func (f *State) Set(v string) error {
	switch v {
	case `DRAFT`, `PUBLISHED`:
		*f = State(v)
		return nil
	default:
		return fmt.Errorf(`value "%s" is not one of "DRAFT", "PUBLISHED"`, v)
	}
}

// Values returns all possible values for State.
//
// There is no guarantee on the order of the values in the slice.
func (f *State) Values() []State {
	return []State{
		StateDraft,
		StatePublished,
	}
}

// Type always returns State to satisfy [pflag.Value] interface
func (f *State) Type() string {
	return "State"
}

type UpdatePageRequest struct {
	// Resource name in the form `pages/{page_id}`, where `page_id` is a
	// server-generated UUID. Omit on create; required to identify the page on
	// update. Get and Delete also address pages by this full resource name.
	Name string `json:"-" url:"-"`
	// The page to update. `name` is required in the form `pages/{page_id}`.
	// Only fields selected by `update_mask` are written.
	Page Page `json:"page"`
	// Nonempty set of Page fields to update. Supported paths are `domain`,
	// `display_name`, `body`, `synonyms`, `description`, `state`, and
	// `owner_ids`, without a `page.` prefix. Wildcards and server-assigned
	// fields are not supported. In REST requests, pass a comma-separated query
	// parameter, for example `update_mask=display_name,body`. There is no
	// implicit update of all fields.
	UpdateMask fieldmask.FieldMask `json:"-" url:"update_mask"`
}

func (s *UpdatePageRequest) UnmarshalJSON(b []byte) error {
	return marshal.Unmarshal(b, s)
}
