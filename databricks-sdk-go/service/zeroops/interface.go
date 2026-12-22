// Code generated from OpenAPI specs by Databricks SDK Generator. DO NOT EDIT.

package zeroops

import (
	"context"
)

// Manage Genie ZeroOps Agents. ZeroOps Agents run in the background to discover
// issues, investigate root causes, and propose fixes to keep data and AI assets
// healthy.
//
// Deprecated: Do not use this interface, it will be removed in a future version of the SDK.
type ZeroOpsService interface {

	// Creates a ZeroOps Agent with the specified monitoring configuration. The
	// creator receives the `CAN_MANAGE` permission. New agents have no
	// notifications configured.
	//
	// To make creation idempotent, specify `zero_ops_agent_id` and reuse it on
	// retries. If an agent with that ID already exists, the request fails and
	// leaves the agent unchanged. If you omit the ID, a retry can create
	// another agent.
	//
	// The agent must run as the caller or as a service principal on which the
	// caller has the `CAN_USE` permission.
	CreateZeroOpsAgent(ctx context.Context, request CreateZeroOpsAgentRequest) (*ZeroOpsAgent, error)

	// Removes a ZeroOps Agent. Its insights will no longer be available.
	// Monitored assets are unaffected.
	//
	// The caller must have the `CAN_MANAGE` permission on the agent to call
	// this API.
	DeleteZeroOpsAgent(ctx context.Context, request DeleteZeroOpsAgentRequest) error

	// Gets the permission levels that a user can have on an object.
	GetPermissionLevels(ctx context.Context, request GetZeroOpsAgentPermissionLevelsRequest) (*GetZeroOpsAgentPermissionLevelsResponse, error)

	// Gets the permissions of a ZeroOps agent. ZeroOps agents can inherit
	// permissions from their root object.
	GetPermissions(ctx context.Context, request GetZeroOpsAgentPermissionsRequest) (*ZeroOpsAgentPermissions, error)

	// Retrieves details for a single ZeroOps Agent. The caller must have the
	// `CAN_VIEW` permission level or higher on the agent.
	GetZeroOpsAgent(ctx context.Context, request GetZeroOpsAgentRequest) (*ZeroOpsAgent, error)

	// Retrieves the notification subscription of a ZeroOps Agent. The caller
	// must have the `CAN_VIEW` permission level or higher on the agent.
	GetZeroOpsAgentNotificationSubscription(ctx context.Context, request GetZeroOpsAgentNotificationSubscriptionRequest) (*ZeroOpsAgentNotificationSubscription, error)

	// Lists ZeroOps Agents the caller can view (`CAN_VIEW` permission level or
	// higher). Result order may vary between listings. Following
	// `next_page_token` through all pages returns every agent that remains
	// visible throughout the listing.
	ListZeroOpsAgents(ctx context.Context, request ListZeroOpsAgentsRequest) (*ListZeroOpsAgentsResponse, error)

	// Sets permissions on an object, replacing existing permissions if they
	// exist. Deletes all direct permissions if none are specified. Objects can
	// inherit permissions from their root object.
	SetPermissions(ctx context.Context, request ZeroOpsAgentPermissionsRequest) (*ZeroOpsAgentPermissions, error)

	// Updates the permissions on a ZeroOps agent. ZeroOps agents can inherit
	// permissions from their root object.
	UpdatePermissions(ctx context.Context, request ZeroOpsAgentPermissionsRequest) (*ZeroOpsAgentPermissions, error)

	// Updates the configuration of a ZeroOps Agent. Set `update_mask` to the
	// fields to change, or `*` to replace all mutable configuration. Changes
	// are atomic.
	//
	// The caller must have the `CAN_MANAGE` permission on the agent. A request
	// that changes `run_as` must set it to the caller or to a service principal
	// on which the caller has the `CAN_USE` permission. Requests that update
	// other fields, including ones that resend the unchanged `run_as`, don't
	// validate `run_as`, so any user with the `CAN_MANAGE` permission on the
	// agent can make them.
	UpdateZeroOpsAgent(ctx context.Context, request UpdateZeroOpsAgentRequest) (*ZeroOpsAgent, error)

	// Updates the notification subscription of a ZeroOps Agent. Replaces all
	// event-to-receiver mappings. An empty list disables notifications.
	//
	// The caller must have the `CAN_MANAGE` permission on the agent and
	// permission to use each notification destination.
	UpdateZeroOpsAgentNotificationSubscription(ctx context.Context, request UpdateZeroOpsAgentNotificationSubscriptionRequest) (*ZeroOpsAgentNotificationSubscription, error)
}
