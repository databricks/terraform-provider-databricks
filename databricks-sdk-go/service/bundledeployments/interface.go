// Code generated from OpenAPI specs by Databricks SDK Generator. DO NOT EDIT.

package bundledeployments

import (
	"context"
)

// Service for managing bundle deployment metadata.
//
// Deprecated: Do not use this interface, it will be removed in a future version of the SDK.
type BundleDeploymentsService interface {

	// Updates between 1 and 20 operations belonging to the same in-progress
	// version atomically.
	//
	// Each request follows the update mask and sequence_id rules of
	// UpdateOperation. Every operation must be distinct and belong to parent.
	// If any update fails, none of the operations or their resources are
	// changed. Updated operations are returned in the same order as the
	// requests. Clients should keep the total serialized request below 1 MiB.
	BatchUpdateOperations(ctx context.Context, request BatchUpdateOperationsRequest) (*BatchUpdateOperationsResponse, error)

	// Reports which of the requested features the calling workspace is enrolled
	// in. If the call fails or the method is not available, treat the workspace
	// as not enrolled in any feature.
	CheckEnrollments(ctx context.Context, request CheckEnrollmentsRequest) (*CheckEnrollmentsResponse, error)

	// Marks a version as complete and releases the deployment lock.
	//
	// The server atomically: 1. Sets the version status to the provided
	// terminal status. 2. Sets `complete_time` to the current server timestamp.
	// 3. Releases the lock on the parent deployment. 4. Updates the parent
	// deployment's `status` and `last_version_id`.
	CompleteVersion(ctx context.Context, request CompleteVersionRequest) (*Version, error)

	// Creates a new deployment in the workspace.
	CreateDeployment(ctx context.Context, request CreateDeploymentRequest) (*Deployment, error)

	// Creates a new version under a deployment.
	//
	// Creating a version acquires an exclusive lock on the deployment,
	// preventing concurrent deploys. The caller provides a `version_id`, a
	// numeric string that must be numerically greater than the deployment's
	// most recent version, and sets the version's `previous_version_id` to the
	// deployment's most recent version (leaving it unset for the first
	// version), which the server validates to detect concurrent deploys.
	//
	// The caller also provides the full set of `operations` planned for this
	// version, each identified by a `resource_key` and an `action_type`. The
	// server records one operation per resource in `OPERATION_STATUS_PENDING`
	// in the same transaction as the version, so the plan is captured
	// atomically. The outcome of each operation is recorded later via
	// UpdateOperation as the resource is applied; the set of operations cannot
	// be changed after the version is created.
	CreateVersion(ctx context.Context, request CreateVersionRequest) (*Version, error)

	// Deletes a deployment.
	DeleteDeployment(ctx context.Context, request DeleteDeploymentRequest) error

	// Retrieves a deployment by its resource name.
	GetDeployment(ctx context.Context, request GetDeploymentRequest) (*Deployment, error)

	// Retrieves a resource operation by its resource name.
	GetOperation(ctx context.Context, request GetOperationRequest) (*Operation, error)

	// Retrieves a deployment resource by its resource name.
	GetResource(ctx context.Context, request GetResourceRequest) (*Resource, error)

	// Retrieves a version by its resource name.
	GetVersion(ctx context.Context, request GetVersionRequest) (*Version, error)

	// Sends a heartbeat to renew the lock held by a version.
	//
	// The server validates that the version is the active (non-terminal)
	// version on the parent deployment and resets the lock expiry. If the lock
	// has already expired or the version is no longer active, the server
	// returns `ABORTED`.
	Heartbeat(ctx context.Context, request HeartbeatRequest) (*HeartbeatResponse, error)

	// Lists deployments in the workspace.
	ListDeployments(ctx context.Context, request ListDeploymentsRequest) (*ListDeploymentsResponse, error)

	// Lists resource operations under a version.
	ListOperations(ctx context.Context, request ListOperationsRequest) (*ListOperationsResponse, error)

	// Lists resources under a deployment.
	ListResources(ctx context.Context, request ListResourcesRequest) (*ListResourcesResponse, error)

	// Lists versions under a deployment, ordered numerically by version_id
	// descending (most recent first).
	ListVersions(ctx context.Context, request ListVersionsRequest) (*ListVersionsResponse, error)

	// Updates a deployment.
	UpdateDeployment(ctx context.Context, request UpdateDeploymentRequest) (*Deployment, error)

	// Updates a resource operation's mutable fields.
	//
	// `state`, `error_message`, `resource_id`, `status`, and
	// `dashboard_metadata` may be updated, independently; `update_mask` must
	// contain only those paths. All other fields are immutable. The update is
	// guarded by an optimistic-concurrency check: the caller sets
	// `operation.sequence_id` to the value it last observed, and the server
	// rejects the update with `ABORTED` if the operation has been modified
	// since. On success the server increments `sequence_id`; updates to
	// `state`, `resource_id`, and `dashboard_metadata` are mirrored onto the
	// corresponding deployment-level resource. Listing `state` in `update_mask`
	// with no value clears it, which removes the tracked resource, so a delete
	// or unbind that succeeds must clear `state`. The parent version must be in
	// progress, and after the update is applied a succeeded operation cannot
	// carry an `error_message`. See the `state` and `resource_id` fields for
	// the rest.
	UpdateOperation(ctx context.Context, request UpdateOperationRequest) (*Operation, error)
}
