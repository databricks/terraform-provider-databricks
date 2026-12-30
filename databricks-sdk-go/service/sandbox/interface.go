// Code generated from OpenAPI specs by Databricks SDK Generator. DO NOT EDIT.

package sandbox

import (
	"context"
)

// Create, manage, and control the lifecycle of sandboxes -- isolated,
// pre-configured, low-latency Serverless compute environments for running code.
//
// Deprecated: Do not use this interface, it will be removed in a future version of the SDK.
type SandboxService interface {

	// Creates a directory, including missing parent directories by default.
	CreateDirectory(ctx context.Context, request CreateDirectoryRequest) (*CreateDirectoryResponse, error)

	// Creates a sandbox with the given `sandbox_id` and starts provisioning it
	// asynchronously. The response includes the sandbox's current state in
	// `status.state`. If the state is `SANDBOX_STATE_RUNNING`, you can run
	// commands immediately. If the state is `SANDBOX_STATE_PENDING`, you can
	// poll GetSandbox to check when the sandbox is running. A sandbox that
	// fails to provision ends in `SANDBOX_STATE_STOPPED`. Returns
	// ALREADY_EXISTS if a sandbox with the same ID already exists in the
	// workspace.
	CreateSandbox(ctx context.Context, request CreateSandboxRequest) (*Sandbox, error)

	// Deletes a file or directory. Set `recursive` to delete a non-empty
	// directory. Succeeds if the file or directory does not exist.
	DeletePath(ctx context.Context, request DeletePathRequest) (*DeletePathResponse, error)

	// Deletes a sandbox, including the data in its home directory. A pending or
	// running sandbox is stopped first and is removed once the teardown
	// completes, after which GetSandbox returns NOT_FOUND. Deleting a sandbox
	// that is already being deleted succeeds.
	DeleteSandbox(ctx context.Context, request DeleteSandboxRequest) error

	// Downloads a file as raw bytes. Supports byte ranges and conditional
	// requests. Stopped sandboxes with persistence enabled start automatically.
	// Symbolic links are followed.
	DownloadFile(ctx context.Context, request DownloadFileRequest) (*DownloadFileResponse, error)

	// Runs a command in the sandbox and blocks until it exits, returning the
	// captured stdout, stderr and exit code in a single response.
	//
	// Captures the first 512 KiB of stdout and stderr independently, measured
	// as raw bytes before UTF-8 conversion. Excess output is discarded and
	// truncated is set without stopping the command.
	//
	// Requests are limited to 55 seconds. Use streaming command execution for
	// longer-running commands.
	ExecuteCommandSync(ctx context.Context, request ExecuteCommandSyncRequest) (*ExecuteCommandSyncResponse, error)

	// Gets file or directory metadata. For a symbolic link, returns the link's
	// own metadata.
	GetMetadata(ctx context.Context, request GetMetadataRequest) (*GetMetadataResponse, error)

	// Retrieves a Sandbox by name.
	GetSandbox(ctx context.Context, request GetSandboxRequest) (*Sandbox, error)

	// Lists the tracked command executions (running and completed) in a
	// sandbox, newest first.
	ListCommands(ctx context.Context, request ListCommandsRequest) (*ListCommandsResponse, error)

	// Lists a directory's immediate children in UTF-8 name order. Later pages
	// may reflect concurrent changes.
	ListDirectoryContents(ctx context.Context, request ListDirectoryContentsRequest) (*ListDirectoryContentsResponse, error)

	// Lists the sandboxes in the workspace that are visible to the caller,
	// including stopped sandboxes. Sandboxes that are being deleted are not
	// returned.
	ListSandboxes(ctx context.Context, request ListSandboxesRequest) (*ListSandboxesResponse, error)

	// Renames a file or directory. The destination must not exist and must be
	// on the same filesystem.
	RenamePath(ctx context.Context, request RenamePathRequest) (*RenamePathResponse, error)

	// Starts a stopped sandbox with persistence enabled, restoring its home
	// directory. Call GetSandbox until the state is `SANDBOX_STATE_RUNNING` or,
	// if startup fails, `SANDBOX_STATE_STOPPED`.
	StartSandbox(ctx context.Context, request StartSandboxRequest) (*Sandbox, error)

	// Stops a sandbox with persistence enabled, preserving its home directory
	// for the next start. Other local changes are discarded. Call GetSandbox
	// until the state is `SANDBOX_STATE_STOPPED`. Succeeds if the sandbox is
	// already stopped or stopping.
	StopSandbox(ctx context.Context, request StopSandboxRequest) (*Sandbox, error)

	// Updates mutable fields on an existing Sandbox. Allowlisted update_mask
	// paths today: display_name, spec.compute.inactivity_timeout. Returns
	// INVALID_PARAMETER_VALUE for empty masks or unknown paths; NOT_FOUND if
	// the sandbox does not exist.
	UpdateSandbox(ctx context.Context, request UpdateSandboxRequest) (*Sandbox, error)

	// Uploads raw bytes to a file, creating missing parent directories and
	// replacing existing contents by default. Stopped sandboxes with
	// persistence enabled start automatically. Returns 201 Created for a new
	// file or 204 No Content for a replacement.
	UploadFile(ctx context.Context, request UploadFileRequest) error
}
