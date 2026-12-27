// Code generated from OpenAPI specs by Databricks SDK Generator. DO NOT EDIT.

package zeroops

import (
	"fmt"

	"github.com/databricks/databricks-sdk-go/common/types/fieldmask"
	"github.com/databricks/databricks-sdk-go/common/types/time"
	"github.com/databricks/databricks-sdk-go/marshal"
)

// Selects all eligible assets that the agent's execution identity can access,
// limited to the specified resource types.
type AllAccessibleSelector struct {
	// Asset types to select. If empty, selects every type supported by this
	// selector, including types added in the future. Specify types to restrict
	// selection to that set. Duplicate and unsupported values are invalid.
	ResourceTypes []AllAccessibleSelectorResourceType `json:"resource_types,omitempty"`
}

func (s *AllAccessibleSelector) UnmarshalJSON(b []byte) error {
	return marshal.Unmarshal(b, s)
}

// Asset types that support selection by visibility.
type AllAccessibleSelectorResourceType string

const AllAccessibleSelectorResourceTypeJob AllAccessibleSelectorResourceType = `JOB`

// String representation for [fmt.Print]
func (f *AllAccessibleSelectorResourceType) String() string {
	return string(*f)
}

// Set raw string value and validate it against allowed values
func (f *AllAccessibleSelectorResourceType) Set(v string) error {
	switch v {
	case `JOB`:
		*f = AllAccessibleSelectorResourceType(v)
		return nil
	default:
		return fmt.Errorf(`value "%s" is not one of "JOB"`, v)
	}
}

// Values returns all possible values for AllAccessibleSelectorResourceType.
//
// There is no guarantee on the order of the values in the slice.
func (f *AllAccessibleSelectorResourceType) Values() []AllAccessibleSelectorResourceType {
	return []AllAccessibleSelectorResourceType{
		AllAccessibleSelectorResourceTypeJob,
	}
}

// Type always returns AllAccessibleSelectorResourceType to satisfy [pflag.Value] interface
func (f *AllAccessibleSelectorResourceType) Type() string {
	return "AllAccessibleSelectorResourceType"
}

type CreateZeroOpsAgentRequest struct {
	// The configuration for the new agent. Its `name` and output-only fields
	// are ignored.
	ZeroOpsAgent ZeroOpsAgent `json:"zero_ops_agent"`
	// Optional client-chosen ID: 1-63 lowercase ASCII letters, digits, or
	// hyphens; for example, `daily-monitor` produces `agents/daily-monitor`. If
	// you omit the ID, the server generates one. If the ID is already in use,
	// the API returns either `ALREADY_EXISTS` or `RESOURCE_ALREADY_EXISTS`.
	ZeroOpsAgentId string `json:"-" url:"zero_ops_agent_id,omitempty"`

	ForceSendFields []string `json:"-" url:"-"`
}

func (s *CreateZeroOpsAgentRequest) UnmarshalJSON(b []byte) error {
	return marshal.Unmarshal(b, s)
}

func (s CreateZeroOpsAgentRequest) MarshalJSON() ([]byte, error) {
	return marshal.Marshal(s)
}

type DeleteZeroOpsAgentRequest struct {
	// The agent to remove, identified by its resource name:
	// `agents/{zero_ops_agent_id}`.
	Name string `json:"-" url:"-"`
}

func (s *DeleteZeroOpsAgentRequest) UnmarshalJSON(b []byte) error {
	return marshal.Unmarshal(b, s)
}

// Receivers to notify when one type of ZeroOps event occurs.
type EventSubscription struct {
	// The event that triggers notifications.
	EventType NotificationEventType `json:"event_type"`
	// A list of 1 to 25 unique notification destinations. To stop notifying
	// everyone about this event type, remove its entry.
	Receivers []Receiver `json:"receivers"`
}

func (s *EventSubscription) UnmarshalJSON(b []byte) error {
	return marshal.Unmarshal(b, s)
}

// Identifies assets to exclude from monitoring.
type ExcludeAssetSelector struct {
	// ID of a job to exclude. Supports up to 100 job exclusions per scope.
	JobId string `json:"job_id,omitempty"`

	ForceSendFields []string `json:"-" url:"-"`
}

func (s *ExcludeAssetSelector) UnmarshalJSON(b []byte) error {
	return marshal.Unmarshal(b, s)
}

func (s ExcludeAssetSelector) MarshalJSON() ([]byte, error) {
	return marshal.Marshal(s)
}

// The user or service principal whose permissions the agent uses to investigate
// issues.
type ExecutionIdentity struct {
	// Service principal application ID (UUID).
	ServicePrincipalName string `json:"service_principal_name,omitempty"`
	// Workspace user's email address.
	UserName string `json:"user_name,omitempty"`

	ForceSendFields []string `json:"-" url:"-"`
}

func (s *ExecutionIdentity) UnmarshalJSON(b []byte) error {
	return marshal.Unmarshal(b, s)
}

func (s ExecutionIdentity) MarshalJSON() ([]byte, error) {
	return marshal.Marshal(s)
}

type GetZeroOpsAgentNotificationSubscriptionRequest struct {
	// The notification subscription to retrieve, identified by the resource
	// name `agents/{zero_ops_agent_id}/notificationSubscription`.
	Name string `json:"-" url:"-"`
}

func (s *GetZeroOpsAgentNotificationSubscriptionRequest) UnmarshalJSON(b []byte) error {
	return marshal.Unmarshal(b, s)
}

type GetZeroOpsAgentPermissionLevelsRequest struct {
	// The ZeroOps agent for which to get or manage permissions.
	AgentId string `json:"-" url:"-"`
}

func (s *GetZeroOpsAgentPermissionLevelsRequest) UnmarshalJSON(b []byte) error {
	return marshal.Unmarshal(b, s)
}

type GetZeroOpsAgentPermissionLevelsResponse struct {
	// Specific permission levels
	PermissionLevels []ZeroOpsAgentPermissionsDescription `json:"permission_levels,omitempty"`
}

func (s *GetZeroOpsAgentPermissionLevelsResponse) UnmarshalJSON(b []byte) error {
	return marshal.Unmarshal(b, s)
}

type GetZeroOpsAgentPermissionsRequest struct {
	// The ZeroOps agent for which to get or manage permissions.
	AgentId string `json:"-" url:"-"`
}

func (s *GetZeroOpsAgentPermissionsRequest) UnmarshalJSON(b []byte) error {
	return marshal.Unmarshal(b, s)
}

type GetZeroOpsAgentRequest struct {
	// The agent to retrieve, identified by its resource name:
	// `agents/{zero_ops_agent_id}`.
	Name string `json:"-" url:"-"`
}

func (s *GetZeroOpsAgentRequest) UnmarshalJSON(b []byte) error {
	return marshal.Unmarshal(b, s)
}

// A rule identifying assets whose health ZeroOps should maintain.
type IncludeAssetSelector struct {
	// Selects assets that the agent's execution identity can access (for
	// example, assets on which the identity has the `CAN_VIEW` permission
	// level, or all assets if the execution identity has admin privileges).
	// Supports one all-accessible selector per scope list.
	AllAccessible *AllAccessibleSelector `json:"all_accessible,omitempty"`
	// ID of a job to monitor. Supports up to 100 job selectors per scope list.
	// Use other selectors, such as `tag`, to monitor more jobs.
	JobId string `json:"job_id,omitempty"`
	// Selects assets owned by the specified identity. Supports one owner
	// selector per scope list.
	Owner *OwnerSelector `json:"owner,omitempty"`
	// Selects assets running as this identity. Supports up to 10 run-as
	// selectors per scope list.
	RunAs *RunAsSelector `json:"run_as,omitempty"`
	// Fully qualified name of a Unity Catalog schema whose tables the agent
	// monitors, in the format `catalog.schema`. Supports up to 500 schema
	// selectors per scope list.
	//
	// Newly added schemas must be accessible to the caller and have Data
	// Quality Monitoring (DQM) enabled. This API does not enable DQM. Without
	// DQM, ZeroOps cannot detect data quality issues in the schema.
	Schema string `json:"schema,omitempty"`
	// Selects assets carrying this tag. Supports up to 10 tag selectors per
	// scope list.
	Tag *TagSelector `json:"tag,omitempty"`

	ForceSendFields []string `json:"-" url:"-"`
}

func (s *IncludeAssetSelector) UnmarshalJSON(b []byte) error {
	return marshal.Unmarshal(b, s)
}

func (s IncludeAssetSelector) MarshalJSON() ([]byte, error) {
	return marshal.Marshal(s)
}

type ListZeroOpsAgentsRequest struct {
	// Maximum number of agents to return. If `page_size` is omitted or set to
	// 0, the default is 20. Values greater than 20 are reduced to 20; negative
	// values return `INVALID_PARAMETER_VALUE`. The service may return fewer
	// results, including zero, with a next-page token.
	PageSize int `json:"-" url:"page_size,omitempty"`
	// The `next_page_token` returned by the previous list response. Omit it to
	// retrieve the first page. Tokens are opaque and at most 4,096 ASCII
	// characters. Use the same workspace, caller, and request parameters; only
	// `page_size` may change. Invalid or expired tokens return
	// `INVALID_PARAMETER_VALUE`; restart listing without a token. Tokens grant
	// no access.
	PageToken string `json:"-" url:"page_token,omitempty"`

	ForceSendFields []string `json:"-" url:"-"`
}

func (s *ListZeroOpsAgentsRequest) UnmarshalJSON(b []byte) error {
	return marshal.Unmarshal(b, s)
}

func (s ListZeroOpsAgentsRequest) MarshalJSON() ([]byte, error) {
	return marshal.Marshal(s)
}

// A page of ZeroOps Agents the caller can view, with a token for the next page.
type ListZeroOpsAgentsResponse struct {
	// Pass this token as `page_token` in the next request to continue listing.
	// At most 4,096 ASCII characters. Empty only when there are no more
	// results.
	NextPageToken string `json:"next_page_token,omitempty"`
	// Agents with their full configuration. Result order is not guaranteed.
	ZeroOpsAgents []ZeroOpsAgent `json:"zero_ops_agents,omitempty"`

	ForceSendFields []string `json:"-" url:"-"`
}

func (s *ListZeroOpsAgentsResponse) UnmarshalJSON(b []byte) error {
	return marshal.Unmarshal(b, s)
}

func (s ListZeroOpsAgentsResponse) MarshalJSON() ([]byte, error) {
	return marshal.Marshal(s)
}

// ZeroOps events that can trigger notifications.
type NotificationEventType string

const NotificationEventTypeZeroOpsNewInsight NotificationEventType = `ZERO_OPS_NEW_INSIGHT`

// String representation for [fmt.Print]
func (f *NotificationEventType) String() string {
	return string(*f)
}

// Set raw string value and validate it against allowed values
func (f *NotificationEventType) Set(v string) error {
	switch v {
	case `ZERO_OPS_NEW_INSIGHT`:
		*f = NotificationEventType(v)
		return nil
	default:
		return fmt.Errorf(`value "%s" is not one of "ZERO_OPS_NEW_INSIGHT"`, v)
	}
}

// Values returns all possible values for NotificationEventType.
//
// There is no guarantee on the order of the values in the slice.
func (f *NotificationEventType) Values() []NotificationEventType {
	return []NotificationEventType{
		NotificationEventTypeZeroOpsNewInsight,
	}
}

// Type always returns NotificationEventType to satisfy [pflag.Value] interface
func (f *NotificationEventType) Type() string {
	return "NotificationEventType"
}

// Selects assets owned by a particular user or service principal. Ownership
// selection does not change the agent's execution identity.
type OwnerSelector struct {
	// Asset types to select. If empty, selects every type supported by this
	// selector, including types added in the future. Specify types to restrict
	// selection to that set. Duplicate and unsupported values are invalid.
	ResourceTypes []OwnerSelectorResourceType `json:"resource_types,omitempty"`
	// Service principal application ID (UUID).
	ServicePrincipalName string `json:"service_principal_name,omitempty"`
	// Workspace user's email address, at most 320 characters.
	UserName string `json:"user_name,omitempty"`

	ForceSendFields []string `json:"-" url:"-"`
}

func (s *OwnerSelector) UnmarshalJSON(b []byte) error {
	return marshal.Unmarshal(b, s)
}

func (s OwnerSelector) MarshalJSON() ([]byte, error) {
	return marshal.Marshal(s)
}

// Asset types that support owner selection.
type OwnerSelectorResourceType string

const OwnerSelectorResourceTypeJob OwnerSelectorResourceType = `JOB`

// String representation for [fmt.Print]
func (f *OwnerSelectorResourceType) String() string {
	return string(*f)
}

// Set raw string value and validate it against allowed values
func (f *OwnerSelectorResourceType) Set(v string) error {
	switch v {
	case `JOB`:
		*f = OwnerSelectorResourceType(v)
		return nil
	default:
		return fmt.Errorf(`value "%s" is not one of "JOB"`, v)
	}
}

// Values returns all possible values for OwnerSelectorResourceType.
//
// There is no guarantee on the order of the values in the slice.
func (f *OwnerSelectorResourceType) Values() []OwnerSelectorResourceType {
	return []OwnerSelectorResourceType{
		OwnerSelectorResourceTypeJob,
	}
}

// Type always returns OwnerSelectorResourceType to satisfy [pflag.Value] interface
func (f *OwnerSelectorResourceType) Type() string {
	return "OwnerSelectorResourceType"
}

// A destination for ZeroOps notifications.
type Receiver struct {
	// ID of an existing notification destination the caller is allowed to use.
	DestinationId string `json:"destination_id,omitempty"`

	ForceSendFields []string `json:"-" url:"-"`
}

func (s *Receiver) UnmarshalJSON(b []byte) error {
	return marshal.Unmarshal(b, s)
}

func (s Receiver) MarshalJSON() ([]byte, error) {
	return marshal.Marshal(s)
}

// Selects assets configured to run as a particular user or service principal.
type RunAsSelector struct {
	// Asset types to select. If empty, selects every type supported by this
	// selector, including types added in the future. Specify types to restrict
	// selection to that set. Duplicate and unsupported values are rejected.
	ResourceTypes []RunAsSelectorResourceType `json:"resource_types,omitempty"`
	// Service principal application ID (UUID).
	ServicePrincipalName string `json:"service_principal_name,omitempty"`
	// Workspace user's email address, at most 320 characters.
	UserName string `json:"user_name,omitempty"`

	ForceSendFields []string `json:"-" url:"-"`
}

func (s *RunAsSelector) UnmarshalJSON(b []byte) error {
	return marshal.Unmarshal(b, s)
}

func (s RunAsSelector) MarshalJSON() ([]byte, error) {
	return marshal.Marshal(s)
}

// Asset types that have a run-as identity.
type RunAsSelectorResourceType string

const RunAsSelectorResourceTypeJob RunAsSelectorResourceType = `JOB`

// String representation for [fmt.Print]
func (f *RunAsSelectorResourceType) String() string {
	return string(*f)
}

// Set raw string value and validate it against allowed values
func (f *RunAsSelectorResourceType) Set(v string) error {
	switch v {
	case `JOB`:
		*f = RunAsSelectorResourceType(v)
		return nil
	default:
		return fmt.Errorf(`value "%s" is not one of "JOB"`, v)
	}
}

// Values returns all possible values for RunAsSelectorResourceType.
//
// There is no guarantee on the order of the values in the slice.
func (f *RunAsSelectorResourceType) Values() []RunAsSelectorResourceType {
	return []RunAsSelectorResourceType{
		RunAsSelectorResourceTypeJob,
	}
}

// Type always returns RunAsSelectorResourceType to satisfy [pflag.Value] interface
func (f *RunAsSelectorResourceType) Type() string {
	return "RunAsSelectorResourceType"
}

// Selects assets with a matching tag. Keys and values are case-sensitive.
// Surrounding whitespace is removed when the agent is saved. Equivalent tag
// rules are rejected as duplicates. An unset value and an empty value are
// treated as equivalent.
type TagSelector struct {
	// Specifies the tag key, which must contain 1-127 characters.
	Key string `json:"key"`
	// Asset types to select. If empty, selects every type supported by this
	// selector, including types added in the future. Specify types to restrict
	// selection to that set. Duplicate and unsupported values are rejected.
	ResourceTypes []TagSelectorResourceType `json:"resource_types,omitempty"`
	// Specifies the tag value, which can contain at most 256 characters. If the
	// value is unset or empty, the selector matches any value for the specified
	// key.
	Value string `json:"value,omitempty"`

	ForceSendFields []string `json:"-" url:"-"`
}

func (s *TagSelector) UnmarshalJSON(b []byte) error {
	return marshal.Unmarshal(b, s)
}

func (s TagSelector) MarshalJSON() ([]byte, error) {
	return marshal.Marshal(s)
}

// Asset types that support selection by tag.
type TagSelectorResourceType string

const TagSelectorResourceTypeJob TagSelectorResourceType = `JOB`

// String representation for [fmt.Print]
func (f *TagSelectorResourceType) String() string {
	return string(*f)
}

// Set raw string value and validate it against allowed values
func (f *TagSelectorResourceType) Set(v string) error {
	switch v {
	case `JOB`:
		*f = TagSelectorResourceType(v)
		return nil
	default:
		return fmt.Errorf(`value "%s" is not one of "JOB"`, v)
	}
}

// Values returns all possible values for TagSelectorResourceType.
//
// There is no guarantee on the order of the values in the slice.
func (f *TagSelectorResourceType) Values() []TagSelectorResourceType {
	return []TagSelectorResourceType{
		TagSelectorResourceTypeJob,
	}
}

// Type always returns TagSelectorResourceType to satisfy [pflag.Value] interface
func (f *TagSelectorResourceType) Type() string {
	return "TagSelectorResourceType"
}

type UpdateZeroOpsAgentNotificationSubscriptionRequest struct {
	// The notification subscription's resource name, in the format
	// `agents/{zero_ops_agent_id}/notificationSubscription`.
	Name string `json:"-" url:"-"`
	// Must be `*` or `event_subscriptions`. Either replaces the whole
	// `event_subscriptions` list.
	UpdateMask fieldmask.FieldMask `json:"-" url:"update_mask"`
	// The complete notification subscription. Set `name` to identify the
	// agent's notification subscription. An empty `event_subscriptions` list
	// disables notifications.
	ZeroOpsAgentNotificationSubscription ZeroOpsAgentNotificationSubscription `json:"zero_ops_agent_notification_subscription"`
}

func (s *UpdateZeroOpsAgentNotificationSubscriptionRequest) UnmarshalJSON(b []byte) error {
	return marshal.Unmarshal(b, s)
}

type UpdateZeroOpsAgentRequest struct {
	// The agent's immutable resource name, in the format
	// `agents/{zero_ops_agent_id}`. Ignored when creating an agent; identifies
	// the agent when updating it.
	Name string `json:"-" url:"-"`
	// Required, non-empty paths relative to `ZeroOpsAgent`. Supports `*` for
	// full replacement of mutable configuration. Repeated fields are replaced
	// as a whole. If an optional field is included in `update_mask` but omitted
	// from the request, it is cleared. Fields outside the mask are unchanged.
	// Output-only fields and their paths are ignored. Unknown fields, unknown
	// paths, and identifier changes return `INVALID_PARAMETER_VALUE`.
	//
	// Required configuration must remain valid after the update. Existing
	// `job_id` and `schema` selectors that reference deleted or inaccessible
	// assets don't block updates, including when the client sends an updated
	// scope. New references are rejected if the asset doesn't exist or the
	// caller doesn't have access to it. Note that if the run-as identity loses
	// access to an asset, the agent won't investigate any new issues with that
	// asset, even if it remains in scope.
	UpdateMask fieldmask.FieldMask `json:"-" url:"update_mask"`
	// The agent configuration with the desired changes. Set `name` to identify
	// the existing agent and `update_mask` to select the fields to update.
	ZeroOpsAgent ZeroOpsAgent `json:"zero_ops_agent"`
}

func (s *UpdateZeroOpsAgentRequest) UnmarshalJSON(b []byte) error {
	return marshal.Unmarshal(b, s)
}

// Genie ZeroOps Agents run in the background to maintain jobs and other
// Databricks resources. They discover issues, investigate root causes, and
// propose fixes to keep data and AI assets healthy.
//
// A ZeroOps Agent defines which assets to monitor, which identity to use when
// investigating issues, and other maintenance settings.
type ZeroOpsAgent struct {
	// Configures automatic maintenance. This field must be explicitly set.
	//
	// Automatic maintenance is coming soon. `BASIC_RETRY_ONLY` will not trigger
	// retries yet.
	AutomaticMaintenance *ZeroOpsAgentAutomaticMaintenance `json:"automatic_maintenance,omitempty"`
	// Time the agent was created, in UTC.
	CreateTime *time.Time `json:"create_time,omitempty"`
	// Path to a workspace file containing custom instructions for the agent.
	//
	// Custom instructions may contain guidance for the agent, such as "Treat
	// failures in development jobs as low priority."
	//
	// Paths must start with `/Workspace/`, for example,
	// `/Workspace/Shared/zero_ops`. Backslashes and `.` or `..` path segments
	// are not supported.
	CustomInstructionsPath string `json:"custom_instructions_path,omitempty"`
	// User-provided description of the agent, at most 1,024 Unicode characters.
	// May be empty.
	Description string `json:"description,omitempty"`
	// User-provided display name for the agent, between 1 and 63 Unicode
	// characters. Must not be blank. Does not need to be unique. May be unset
	// on existing agents.
	DisplayName string `json:"display_name"`
	// The agent's immutable resource name, in the format
	// `agents/{zero_ops_agent_id}`. Ignored when creating an agent; identifies
	// the agent when updating it.
	Name string `json:"name,omitempty"`
	// Controls whether the agent investigates new issues. When unspecified, the
	// behavior defaults to `UNPAUSED`. If the agent was previously unpaused,
	// pausing it does not automatically disable data quality monitoring for
	// referenced schemas.
	PauseStatus ZeroOpsAgentPauseStatus `json:"pause_status,omitempty"`
	// The identity used to investigate issues. Create requests and update
	// requests that change this field must set it to the caller or to a service
	// principal for which the caller has the `CAN_USE` permission. Update
	// requests that resend the unchanged identity don't require this
	// permission.
	//
	// The agent can monitor assets and query data only if the `run_as` identity
	// can access them.
	RunAs *ExecutionIdentity `json:"run_as,omitempty"`
	// Rules defining which assets the agent monitors. If the scope is omitted
	// or its inclusion list is empty, the agent does not monitor any assets.
	// When determining the scope, all "include" rules are applied first, and
	// then all "exclude" rules are applied afterwards.
	Scope *ZeroOpsAgentScope `json:"scope,omitempty"`
	// Time the agent configuration last changed, in UTC.
	UpdateTime *time.Time `json:"update_time,omitempty"`

	ForceSendFields []string `json:"-" url:"-"`
}

func (s *ZeroOpsAgent) UnmarshalJSON(b []byte) error {
	return marshal.Unmarshal(b, s)
}

func (s ZeroOpsAgent) MarshalJSON() ([]byte, error) {
	return marshal.Marshal(s)
}

type ZeroOpsAgentAccessControlRequest struct {
	// name of the group
	GroupName string `json:"group_name,omitempty"`

	PermissionLevel ZeroOpsAgentPermissionLevel `json:"permission_level,omitempty"`
	// application ID of a service principal
	ServicePrincipalName string `json:"service_principal_name,omitempty"`
	// name of the user
	UserName string `json:"user_name,omitempty"`

	ForceSendFields []string `json:"-" url:"-"`
}

func (s *ZeroOpsAgentAccessControlRequest) UnmarshalJSON(b []byte) error {
	return marshal.Unmarshal(b, s)
}

func (s ZeroOpsAgentAccessControlRequest) MarshalJSON() ([]byte, error) {
	return marshal.Marshal(s)
}

type ZeroOpsAgentAccessControlResponse struct {
	// All permissions.
	AllPermissions []ZeroOpsAgentPermission `json:"all_permissions,omitempty"`
	// Display name of the user or service principal.
	DisplayName string `json:"display_name,omitempty"`
	// name of the group
	GroupName string `json:"group_name,omitempty"`
	// Name of the service principal.
	ServicePrincipalName string `json:"service_principal_name,omitempty"`
	// name of the user
	UserName string `json:"user_name,omitempty"`

	ForceSendFields []string `json:"-" url:"-"`
}

func (s *ZeroOpsAgentAccessControlResponse) UnmarshalJSON(b []byte) error {
	return marshal.Unmarshal(b, s)
}

func (s ZeroOpsAgentAccessControlResponse) MarshalJSON() ([]byte, error) {
	return marshal.Marshal(s)
}

// Controls which maintenance actions the agent may take automatically.
type ZeroOpsAgentAutomaticMaintenance struct {
	// Controls which maintenance actions the agent may take automatically. This
	// field must be explicitly set.
	//
	// Automatic maintenance is coming soon. `BASIC_RETRY_ONLY` will not trigger
	// retries yet.
	Mode ZeroOpsAgentAutomaticMaintenanceMode `json:"mode,omitempty"`
}

func (s *ZeroOpsAgentAutomaticMaintenance) UnmarshalJSON(b []byte) error {
	return marshal.Unmarshal(b, s)
}

// Controls which maintenance actions the agent may take automatically. A mode
// must be explicitly set.
type ZeroOpsAgentAutomaticMaintenanceMode string

const ZeroOpsAgentAutomaticMaintenanceModeBasicRetryOnly ZeroOpsAgentAutomaticMaintenanceMode = `BASIC_RETRY_ONLY`

const ZeroOpsAgentAutomaticMaintenanceModeNoAutomaticMaintenance ZeroOpsAgentAutomaticMaintenanceMode = `NO_AUTOMATIC_MAINTENANCE`

// String representation for [fmt.Print]
func (f *ZeroOpsAgentAutomaticMaintenanceMode) String() string {
	return string(*f)
}

// Set raw string value and validate it against allowed values
func (f *ZeroOpsAgentAutomaticMaintenanceMode) Set(v string) error {
	switch v {
	case `BASIC_RETRY_ONLY`, `NO_AUTOMATIC_MAINTENANCE`:
		*f = ZeroOpsAgentAutomaticMaintenanceMode(v)
		return nil
	default:
		return fmt.Errorf(`value "%s" is not one of "BASIC_RETRY_ONLY", "NO_AUTOMATIC_MAINTENANCE"`, v)
	}
}

// Values returns all possible values for ZeroOpsAgentAutomaticMaintenanceMode.
//
// There is no guarantee on the order of the values in the slice.
func (f *ZeroOpsAgentAutomaticMaintenanceMode) Values() []ZeroOpsAgentAutomaticMaintenanceMode {
	return []ZeroOpsAgentAutomaticMaintenanceMode{
		ZeroOpsAgentAutomaticMaintenanceModeBasicRetryOnly,
		ZeroOpsAgentAutomaticMaintenanceModeNoAutomaticMaintenance,
	}
}

// Type always returns ZeroOpsAgentAutomaticMaintenanceMode to satisfy [pflag.Value] interface
func (f *ZeroOpsAgentAutomaticMaintenanceMode) Type() string {
	return "ZeroOpsAgentAutomaticMaintenanceMode"
}

// Configures who receives notifications for each ZeroOps event type. Each agent
// has one notification subscription resource, initially with no receivers
// configured.
type ZeroOpsAgentNotificationSubscription struct {
	// Receivers for each event type. Each event type may appear only once. An
	// empty list disables notifications.
	EventSubscriptions []EventSubscription `json:"event_subscriptions,omitempty"`
	// The notification subscription's resource name, in the format
	// `agents/{zero_ops_agent_id}/notificationSubscription`.
	Name string `json:"name,omitempty"`

	ForceSendFields []string `json:"-" url:"-"`
}

func (s *ZeroOpsAgentNotificationSubscription) UnmarshalJSON(b []byte) error {
	return marshal.Unmarshal(b, s)
}

func (s ZeroOpsAgentNotificationSubscription) MarshalJSON() ([]byte, error) {
	return marshal.Marshal(s)
}

// Controls whether the agent investigates new issues.
type ZeroOpsAgentPauseStatus string

const ZeroOpsAgentPauseStatusPaused ZeroOpsAgentPauseStatus = `PAUSED`

const ZeroOpsAgentPauseStatusUnpaused ZeroOpsAgentPauseStatus = `UNPAUSED`

// String representation for [fmt.Print]
func (f *ZeroOpsAgentPauseStatus) String() string {
	return string(*f)
}

// Set raw string value and validate it against allowed values
func (f *ZeroOpsAgentPauseStatus) Set(v string) error {
	switch v {
	case `PAUSED`, `UNPAUSED`:
		*f = ZeroOpsAgentPauseStatus(v)
		return nil
	default:
		return fmt.Errorf(`value "%s" is not one of "PAUSED", "UNPAUSED"`, v)
	}
}

// Values returns all possible values for ZeroOpsAgentPauseStatus.
//
// There is no guarantee on the order of the values in the slice.
func (f *ZeroOpsAgentPauseStatus) Values() []ZeroOpsAgentPauseStatus {
	return []ZeroOpsAgentPauseStatus{
		ZeroOpsAgentPauseStatusPaused,
		ZeroOpsAgentPauseStatusUnpaused,
	}
}

// Type always returns ZeroOpsAgentPauseStatus to satisfy [pflag.Value] interface
func (f *ZeroOpsAgentPauseStatus) Type() string {
	return "ZeroOpsAgentPauseStatus"
}

type ZeroOpsAgentPermission struct {
	Inherited bool `json:"inherited,omitempty"`

	InheritedFromObject []string `json:"inherited_from_object,omitempty"`

	PermissionLevel ZeroOpsAgentPermissionLevel `json:"permission_level,omitempty"`

	ForceSendFields []string `json:"-" url:"-"`
}

func (s *ZeroOpsAgentPermission) UnmarshalJSON(b []byte) error {
	return marshal.Unmarshal(b, s)
}

func (s ZeroOpsAgentPermission) MarshalJSON() ([]byte, error) {
	return marshal.Marshal(s)
}

// Permission level
type ZeroOpsAgentPermissionLevel string

const ZeroOpsAgentPermissionLevelCanManage ZeroOpsAgentPermissionLevel = `CAN_MANAGE`

const ZeroOpsAgentPermissionLevelCanManageInsights ZeroOpsAgentPermissionLevel = `CAN_MANAGE_INSIGHTS`

const ZeroOpsAgentPermissionLevelCanView ZeroOpsAgentPermissionLevel = `CAN_VIEW`

// String representation for [fmt.Print]
func (f *ZeroOpsAgentPermissionLevel) String() string {
	return string(*f)
}

// Set raw string value and validate it against allowed values
func (f *ZeroOpsAgentPermissionLevel) Set(v string) error {
	switch v {
	case `CAN_MANAGE`, `CAN_MANAGE_INSIGHTS`, `CAN_VIEW`:
		*f = ZeroOpsAgentPermissionLevel(v)
		return nil
	default:
		return fmt.Errorf(`value "%s" is not one of "CAN_MANAGE", "CAN_MANAGE_INSIGHTS", "CAN_VIEW"`, v)
	}
}

// Values returns all possible values for ZeroOpsAgentPermissionLevel.
//
// There is no guarantee on the order of the values in the slice.
func (f *ZeroOpsAgentPermissionLevel) Values() []ZeroOpsAgentPermissionLevel {
	return []ZeroOpsAgentPermissionLevel{
		ZeroOpsAgentPermissionLevelCanManage,
		ZeroOpsAgentPermissionLevelCanManageInsights,
		ZeroOpsAgentPermissionLevelCanView,
	}
}

// Type always returns ZeroOpsAgentPermissionLevel to satisfy [pflag.Value] interface
func (f *ZeroOpsAgentPermissionLevel) Type() string {
	return "ZeroOpsAgentPermissionLevel"
}

type ZeroOpsAgentPermissions struct {
	AccessControlList []ZeroOpsAgentAccessControlResponse `json:"access_control_list,omitempty"`

	ObjectId string `json:"object_id,omitempty"`

	ObjectType string `json:"object_type,omitempty"`

	ForceSendFields []string `json:"-" url:"-"`
}

func (s *ZeroOpsAgentPermissions) UnmarshalJSON(b []byte) error {
	return marshal.Unmarshal(b, s)
}

func (s ZeroOpsAgentPermissions) MarshalJSON() ([]byte, error) {
	return marshal.Marshal(s)
}

type ZeroOpsAgentPermissionsDescription struct {
	Description string `json:"description,omitempty"`

	PermissionLevel ZeroOpsAgentPermissionLevel `json:"permission_level,omitempty"`

	ForceSendFields []string `json:"-" url:"-"`
}

func (s *ZeroOpsAgentPermissionsDescription) UnmarshalJSON(b []byte) error {
	return marshal.Unmarshal(b, s)
}

func (s ZeroOpsAgentPermissionsDescription) MarshalJSON() ([]byte, error) {
	return marshal.Marshal(s)
}

type ZeroOpsAgentPermissionsRequest struct {
	AccessControlList []ZeroOpsAgentAccessControlRequest `json:"access_control_list,omitempty"`
	// The ZeroOps agent for which to get or manage permissions.
	AgentId string `json:"-" url:"-"`
}

func (s *ZeroOpsAgentPermissionsRequest) UnmarshalJSON(b []byte) error {
	return marshal.Unmarshal(b, s)
}

// Defines which assets are monitored by a ZeroOps Agent. An asset is selected
// when it matches any inclusion selector and no exclusion selector. The agent
// can monitor only eligible assets accessible to its execution identity.
//
// All selectors are limited to assets in the agent's workspace or its attached
// Unity Catalog metastore.
type ZeroOpsAgentScope struct {
	// Assets to exclude by ID, even if an inclusion rule matches.
	Exclude []ExcludeAssetSelector `json:"exclude,omitempty"`
	// Rules that select assets to monitor. An asset can match any rule in this
	// list; an empty list selects no assets.
	Include []IncludeAssetSelector `json:"include,omitempty"`
}

func (s *ZeroOpsAgentScope) UnmarshalJSON(b []byte) error {
	return marshal.Unmarshal(b, s)
}
