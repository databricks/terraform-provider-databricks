// Code generated from OpenAPI specs by Databricks SDK Generator. DO NOT EDIT.

// These APIs allow you to manage Experiments, Feature Engineering, Feature Store, Forecasting, Materialized Features, Model Registry, etc.
package ml

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/databricks/databricks-sdk-go/client"
	"github.com/databricks/databricks-sdk-go/experimental/api"
	"github.com/databricks/databricks-sdk-go/listing"
	"github.com/databricks/databricks-sdk-go/retries"
	"github.com/databricks/databricks-sdk-go/useragent"
)

type ExperimentsInterface interface {

	// Cancels an issue detection run that is running, whoever started it, and
	// returns the run. The caller needs CAN_EDIT on the experiment. The run stops
	// once its agent's session ends, which can take a moment; Issues it filed
	// before then are kept. Cancelling a run that has already ended returns it
	// unchanged.
	CancelIssueDetectionRun(ctx context.Context, request CancelIssueDetectionRunRequest) (*CancelIssueDetectionRunResponse, error)

	// Creates an experiment with a name. Returns the ID of the newly created
	// experiment. Validates that another experiment with the same name does not
	// already exist and fails if another experiment with the same name already
	// exists.
	//
	// Throws `RESOURCE_ALREADY_EXISTS` if an experiment with the given name exists.
	// Note: In some contexts, this error may be remapped to `ALREADY_EXISTS`. To be
	// safe, clients should check for both error codes.
	CreateExperiment(ctx context.Context, request CreateExperiment) (*CreateExperimentResponse, error)

	// Creates an issue in an experiment. An experiment can have at most 500 Issues,
	// of any status; creating one more fails with RESOURCE_EXHAUSTED, and deleting
	// Issues makes room.
	CreateIssue(ctx context.Context, request CreateIssueRequest) (*Issue, error)

	// Create a logged model.
	CreateLoggedModel(ctx context.Context, request CreateLoggedModelRequest) (*CreateLoggedModelResponse, error)

	// Creates a new run within an experiment. A run is usually a single execution
	// of a machine learning or data ETL pipeline. MLflow uses runs to track the
	// params, metrics, and tags associated with a single execution.
	CreateRun(ctx context.Context, request CreateRun) (*CreateRunResponse, error)

	// Marks an experiment and associated metadata, runs, metrics, params, and tags
	// for deletion. If the experiment uses FileStore, artifacts associated with the
	// experiment are also deleted. Only workspace experiments can be deleted
	// through this method.
	DeleteExperiment(ctx context.Context, request DeleteExperiment) error

	// Deletes an issue. Fails if assessments on the experiment's Unity Catalog
	// traces reference it, unless `force` is set to delete them too. An assessment
	// written shortly before the request might not be found yet, so it is neither
	// checked nor deleted.
	DeleteIssue(ctx context.Context, request DeleteIssueRequest) error

	// Delete a logged model.
	DeleteLoggedModel(ctx context.Context, request DeleteLoggedModelRequest) error

	// Delete a logged model.
	DeleteLoggedModelByModelId(ctx context.Context, modelId string) error

	// Delete a tag on a logged model.
	DeleteLoggedModelTag(ctx context.Context, request DeleteLoggedModelTagRequest) error

	// Delete a tag on a logged model.
	DeleteLoggedModelTagByModelIdAndTagKey(ctx context.Context, modelId string, tagKey string) error

	// Marks a run for deletion.
	DeleteRun(ctx context.Context, request DeleteRun) error

	// Bulk delete runs in an experiment that were created prior to or at the
	// specified timestamp. Deletes at most max_runs per request. See the
	// cloud-specific MLflow runs documentation for a Python client example.
	DeleteRuns(ctx context.Context, request DeleteRuns) (*DeleteRunsResponse, error)

	// Deletes a tag on a run. Tags are run metadata that can be updated during a
	// run and after a run completes.
	DeleteTag(ctx context.Context, request DeleteTag) error

	// Starts an issue detection run over the experiment's traces, and returns the
	// run as soon as it starts, before its analysis finishes. A Genie Code agent
	// analyzes the traces as the caller, which might take a long time. The run is a
	// Jobs run, and files its findings as Issues. The caller needs CAN_EDIT on the
	// experiment, which must store its traces in Unity Catalog; otherwise this
	// fails with BAD_REQUEST. The caller also needs SELECT on the trace tables and
	// MODIFY on the table that stores the traces' assessments, plus USE CATALOG and
	// USE SCHEMA on their catalogs and schemas; otherwise this fails with
	// PERMISSION_DENIED before any run starts. An experiment can have several runs
	// at once. Retrying a request with the same `idempotency_token` returns the run
	// the first request started.
	DetectIssues(ctx context.Context, request DetectIssuesRequest) (*DetectIssuesResponse, error)

	// Finalize a logged model.
	FinalizeLoggedModel(ctx context.Context, request FinalizeLoggedModelRequest) (*FinalizeLoggedModelResponse, error)

	// Gets metadata for an experiment.
	//
	// This endpoint will return deleted experiments, but prefers the active
	// experiment if an active and deleted experiment share the same name. If
	// multiple deleted experiments share the same name, the API will return one of
	// them.
	//
	// Throws `RESOURCE_DOES_NOT_EXIST` if no experiment with the specified name
	// exists.
	GetByName(ctx context.Context, request GetByNameRequest) (*GetExperimentByNameResponse, error)

	// Gets metadata for an experiment. This method works on deleted experiments.
	GetExperiment(ctx context.Context, request GetExperimentRequest) (*GetExperimentResponse, error)

	// Gets a list of all values for the specified metric for a given run.
	//
	// This method is generated by Databricks SDK Code Generator.
	GetHistory(ctx context.Context, request GetHistoryRequest) listing.Iterator[Metric]

	// Gets a list of all values for the specified metric for a given run.
	//
	// This method is generated by Databricks SDK Code Generator.
	GetHistoryAll(ctx context.Context, request GetHistoryRequest) ([]Metric, error)

	// Gets an issue.
	GetIssue(ctx context.Context, request GetIssueRequest) (*Issue, error)

	// Gets an issue detection run, which anyone who can read the experiment can
	// see, whoever started it.
	GetIssueDetectionRun(ctx context.Context, request GetIssueDetectionRunRequest) (*IssueDetectionRun, error)

	// Get a logged model.
	GetLoggedModel(ctx context.Context, request GetLoggedModelRequest) (*GetLoggedModelResponse, error)

	// Get a logged model.
	GetLoggedModelByModelId(ctx context.Context, modelId string) (*GetLoggedModelResponse, error)

	// Gets the permission levels that a user can have on an object.
	GetPermissionLevels(ctx context.Context, request GetExperimentPermissionLevelsRequest) (*GetExperimentPermissionLevelsResponse, error)

	// Gets the permission levels that a user can have on an object.
	GetPermissionLevelsByExperimentId(ctx context.Context, experimentId string) (*GetExperimentPermissionLevelsResponse, error)

	// Gets the permissions of an experiment. Experiments can inherit permissions
	// from their root object.
	GetPermissions(ctx context.Context, request GetExperimentPermissionsRequest) (*ExperimentPermissions, error)

	// Gets the permissions of an experiment. Experiments can inherit permissions
	// from their root object.
	GetPermissionsByExperimentId(ctx context.Context, experimentId string) (*ExperimentPermissions, error)

	// Gets the metadata, metrics, params, and tags for a run. In the case where
	// multiple metrics with the same key are logged for a run, return only the
	// value with the latest timestamp.
	//
	// If there are multiple values with the latest timestamp, return the maximum of
	// these values.
	GetRun(ctx context.Context, request GetRunRequest) (*GetRunResponse, error)

	// List artifacts for a run. Takes an optional `artifact_path` prefix which if
	// specified, the response contains only artifacts with the specified prefix. A
	// maximum of 1000 artifacts will be retrieved for UC Volumes. Please call
	// `/api/2.0/fs/directories{directory_path}` for listing artifacts in UC
	// Volumes, which supports pagination. See [List directory contents | Files
	// API](/api/workspace/files/listdirectorycontents).
	//
	// This method is generated by Databricks SDK Code Generator.
	ListArtifacts(ctx context.Context, request ListArtifactsRequest) listing.Iterator[FileInfo]

	// List artifacts for a run. Takes an optional `artifact_path` prefix which if
	// specified, the response contains only artifacts with the specified prefix. A
	// maximum of 1000 artifacts will be retrieved for UC Volumes. Please call
	// `/api/2.0/fs/directories{directory_path}` for listing artifacts in UC
	// Volumes, which supports pagination. See [List directory contents | Files
	// API](/api/workspace/files/listdirectorycontents).
	//
	// This method is generated by Databricks SDK Code Generator.
	ListArtifactsAll(ctx context.Context, request ListArtifactsRequest) ([]FileInfo, error)

	// Gets a list of all experiments, ordered by creation time with the newest
	// first.
	//
	// This method is generated by Databricks SDK Code Generator.
	ListExperiments(ctx context.Context, request ListExperimentsRequest) listing.Iterator[Experiment]

	// Gets a list of all experiments, ordered by creation time with the newest
	// first.
	//
	// This method is generated by Databricks SDK Code Generator.
	ListExperimentsAll(ctx context.Context, request ListExperimentsRequest) ([]Experiment, error)

	// Logs a batch of metrics, params, and tags for a run. If any data failed to be
	// persisted, the server will respond with an error (non-200 status code).
	//
	// In case of error (due to internal server error or an invalid request),
	// partial data may be written.
	//
	// You can write metrics, params, and tags in interleaving fashion, but within a
	// given entity type are guaranteed to follow the order specified in the request
	// body.
	//
	// The overwrite behavior for metrics, params, and tags is as follows:
	//
	// * Metrics: metric values are never overwritten. Logging a metric (key, value,
	// timestamp) appends to the set of values for the metric with the provided key.
	//
	// * Tags: tag values can be overwritten by successive writes to the same tag
	// key. That is, if multiple tag values with the same key are provided in the
	// same API request, the last-provided tag value is written. Logging the same
	// tag (key, value) is permitted. Specifically, logging a tag is idempotent.
	//
	// * Parameters: once written, param values cannot be changed (attempting to
	// overwrite a param value will result in an error). However, logging the same
	// param (key, value) is permitted. Specifically, logging a param is idempotent.
	//
	// Request Limits ------------------------------- A single JSON-serialized API
	// request may be up to 1 MB in size and contain:
	//
	// * No more than 1000 metrics, params, and tags in total
	//
	// * Up to 1000 metrics
	//
	// * Up to 100 params
	//
	// * Up to 100 tags
	//
	// For example, a valid request might contain 900 metrics, 50 params, and 50
	// tags, but logging 900 metrics, 50 params, and 51 tags is invalid.
	//
	// The following limits also apply to metric, param, and tag keys and values:
	//
	// * Metric keys, param keys, and tag keys can be up to 250 characters in length
	//
	// * Parameter and tag values can be up to 250 characters in length
	LogBatch(ctx context.Context, request LogBatch) error

	// Logs inputs, such as datasets and models, to an MLflow Run.
	LogInputs(ctx context.Context, request LogInputs) error

	// Logs params for a logged model. A param is a key-value pair (string key,
	// string value). Examples include hyperparameters used for ML model training. A
	// param can be logged only once for a logged model, and attempting to overwrite
	// an existing param with a different value will result in an error.
	LogLoggedModelParams(ctx context.Context, request LogLoggedModelParamsRequest) error

	// Log a metric for a run. A metric is a key-value pair (string key, float
	// value) with an associated timestamp. Examples include the various metrics
	// that represent ML model accuracy. A metric can be logged multiple times.
	LogMetric(ctx context.Context, request LogMetric) error

	// **Note:** the [Create a logged
	// model](/api/workspace/experiments/createloggedmodel) API replaces this
	// endpoint.
	//
	// Log a model to an MLflow Run.
	LogModel(ctx context.Context, request LogModel) error

	// Logs outputs, such as models, from an MLflow Run.
	LogOutputs(ctx context.Context, request LogOutputsRequest) error

	// Logs a param used for a run. A param is a key-value pair (string key, string
	// value). Examples include hyperparameters used for ML model training and
	// constant dates and values used in an ETL pipeline. A param can be logged only
	// once for a run.
	LogParam(ctx context.Context, request LogParam) error

	// Restore an experiment marked for deletion. This also restores associated
	// metadata, runs, metrics, params, and tags. If experiment uses FileStore,
	// underlying artifacts associated with experiment are also restored.
	//
	// Only workspace experiments can be restored through this method.
	//
	// Throws `RESOURCE_DOES_NOT_EXIST` if experiment was never created or was
	// permanently deleted.
	RestoreExperiment(ctx context.Context, request RestoreExperiment) error

	// Restores a deleted run. This also restores associated metadata, runs,
	// metrics, params, and tags.
	//
	// Throws `RESOURCE_DOES_NOT_EXIST` if the run was never created or was
	// permanently deleted.
	RestoreRun(ctx context.Context, request RestoreRun) error

	// Bulk restore runs in an experiment that were deleted no earlier than the
	// specified timestamp. Restores at most max_runs per request. See the
	// cloud-specific MLflow runs documentation for a Python client example.
	RestoreRuns(ctx context.Context, request RestoreRuns) (*RestoreRunsResponse, error)

	// Searches for experiments that satisfy specified search criteria.
	//
	// This method is generated by Databricks SDK Code Generator.
	SearchExperiments(ctx context.Context, request SearchExperiments) listing.Iterator[Experiment]

	// Searches for experiments that satisfy specified search criteria.
	//
	// This method is generated by Databricks SDK Code Generator.
	SearchExperimentsAll(ctx context.Context, request SearchExperiments) ([]Experiment, error)

	// Searches the issues in an experiment, filtered and sorted.
	//
	// This method is generated by Databricks SDK Code Generator.
	SearchIssues(ctx context.Context, request SearchIssuesRequest) listing.Iterator[Issue]

	// Searches the issues in an experiment, filtered and sorted.
	//
	// This method is generated by Databricks SDK Code Generator.
	SearchIssuesAll(ctx context.Context, request SearchIssuesRequest) ([]Issue, error)

	// Search for Logged Models that satisfy specified search criteria.
	SearchLoggedModels(ctx context.Context, request SearchLoggedModelsRequest) (*SearchLoggedModelsResponse, error)

	// Searches for runs that satisfy expressions.
	//
	// Search expressions can use metric, param, and tag keys.
	//
	// This method is generated by Databricks SDK Code Generator.
	SearchRuns(ctx context.Context, request SearchRuns) listing.Iterator[Run]

	// Searches for runs that satisfy expressions.
	//
	// Search expressions can use metric, param, and tag keys.
	//
	// This method is generated by Databricks SDK Code Generator.
	SearchRunsAll(ctx context.Context, request SearchRuns) ([]Run, error)

	// Sets a tag on an experiment. Experiment tags are metadata that can be
	// updated.
	SetExperimentTag(ctx context.Context, request SetExperimentTag) error

	// Set tags for a logged model.
	SetLoggedModelTags(ctx context.Context, request SetLoggedModelTagsRequest) error

	// Sets permissions on an object, replacing existing permissions if they exist.
	// Deletes all direct permissions if none are specified. Objects can inherit
	// permissions from their root object.
	SetPermissions(ctx context.Context, request ExperimentPermissionsRequest) (*ExperimentPermissions, error)

	// Sets a tag on a run. Tags are run metadata that can be updated during a run
	// and after a run completes.
	SetTag(ctx context.Context, request SetTag) error

	// Updates experiment metadata. Only workspace experiments can be updated; a
	// notebook experiment takes its name from its notebook.
	UpdateExperiment(ctx context.Context, request UpdateExperiment) error

	// Updates the fields of an issue named in `update_mask`.
	UpdateIssue(ctx context.Context, request UpdateIssueRequest) (*Issue, error)

	// Updates the permissions on an experiment. Experiments can inherit permissions
	// from their root object.
	UpdatePermissions(ctx context.Context, request ExperimentPermissionsRequest) (*ExperimentPermissions, error)

	// Updates run metadata.
	UpdateRun(ctx context.Context, request UpdateRun) (*UpdateRunResponse, error)
}

func NewExperiments(client *client.DatabricksClient) *ExperimentsAPI {
	return &ExperimentsAPI{
		experimentsImpl: experimentsImpl{
			client: client,
		},
	}
}

// Experiments are the primary unit of organization in MLflow; all MLflow runs
// belong to an experiment. Each experiment lets you visualize, search, and
// compare runs, as well as download run artifacts or metadata for analysis in
// other tools. Experiments are maintained in a Databricks hosted MLflow
// tracking server.
//
// Experiments are located in the workspace file tree. You manage experiments
// using the same tools you use to manage other workspace objects such as
// folders, notebooks, and libraries.
type ExperimentsAPI struct {
	experimentsImpl
}

// Delete a logged model.
func (a *ExperimentsAPI) DeleteLoggedModelByModelId(ctx context.Context, modelId string) error {
	return a.experimentsImpl.DeleteLoggedModel(ctx, DeleteLoggedModelRequest{
		ModelId: modelId,
	})
}

// Delete a tag on a logged model.
func (a *ExperimentsAPI) DeleteLoggedModelTagByModelIdAndTagKey(ctx context.Context, modelId string, tagKey string) error {
	return a.experimentsImpl.DeleteLoggedModelTag(ctx, DeleteLoggedModelTagRequest{
		ModelId: modelId,
		TagKey:  tagKey,
	})
}

// Get a logged model.
func (a *ExperimentsAPI) GetLoggedModelByModelId(ctx context.Context, modelId string) (*GetLoggedModelResponse, error) {
	return a.experimentsImpl.GetLoggedModel(ctx, GetLoggedModelRequest{
		ModelId: modelId,
	})
}

// Gets the permission levels that a user can have on an object.
func (a *ExperimentsAPI) GetPermissionLevelsByExperimentId(ctx context.Context, experimentId string) (*GetExperimentPermissionLevelsResponse, error) {
	return a.experimentsImpl.GetPermissionLevels(ctx, GetExperimentPermissionLevelsRequest{
		ExperimentId: experimentId,
	})
}

// Gets the permissions of an experiment. Experiments can inherit permissions
// from their root object.
func (a *ExperimentsAPI) GetPermissionsByExperimentId(ctx context.Context, experimentId string) (*ExperimentPermissions, error) {
	return a.experimentsImpl.GetPermissions(ctx, GetExperimentPermissionsRequest{
		ExperimentId: experimentId,
	})
}

type FeatureEngineeringInterface interface {
	BackfillFeatures(ctx context.Context, request BackfillFeaturesRequest) (BackfillFeaturesOperationInterface, error)

	// Batch create materialized features.
	BatchCreateMaterializedFeatures(ctx context.Context, request BatchCreateMaterializedFeaturesRequest) (*BatchCreateMaterializedFeaturesResponse, error)

	// Cancel an operation.
	CancelOperation(ctx context.Context, request CancelOperationRequest) error

	// Create a Feature.
	CreateFeature(ctx context.Context, request CreateFeatureRequest) (*Feature, error)

	// Create a feature spec.
	CreateFeatureSpec(ctx context.Context, request CreateFeatureSpecRequest) (*FeatureSpec, error)

	// Create a Kafka config. During PrPr, Kafka configs can be read and used when
	// creating features under the entire metastore. Only the creator of the Kafka
	// config can delete it.
	CreateKafkaConfig(ctx context.Context, request CreateKafkaConfigRequest) (*KafkaConfig, error)

	CreateMaterializationSet(ctx context.Context, request CreateMaterializationSetRequest) (CreateMaterializationSetOperationInterface, error)

	// Create a materialized feature.
	CreateMaterializedFeature(ctx context.Context, request CreateMaterializedFeatureRequest) (*MaterializedFeature, error)

	// Create a Stream, a governed UC entity representing an external streaming data
	// source.
	CreateStream(ctx context.Context, request CreateStreamRequest) (*Stream, error)

	// Delete a Feature.
	DeleteFeature(ctx context.Context, request DeleteFeatureRequest) error

	// Delete a feature spec.
	DeleteFeatureSpec(ctx context.Context, request DeleteFeatureSpecRequest) error

	// Delete a Kafka config. During PrPr, Kafka configs can be read and used when
	// creating features under the entire metastore. Only the creator of the Kafka
	// config can delete it.
	DeleteKafkaConfig(ctx context.Context, request DeleteKafkaConfigRequest) error

	DeleteMaterializationSet(ctx context.Context, request DeleteMaterializationSetRequest) (DeleteMaterializationSetOperationInterface, error)

	// Delete a materialized feature.
	DeleteMaterializedFeature(ctx context.Context, request DeleteMaterializedFeatureRequest) error

	// Delete a Stream by its full three-part name (catalog.schema.stream).
	DeleteStream(ctx context.Context, request DeleteStreamRequest) error

	// Get a Feature.
	GetFeature(ctx context.Context, request GetFeatureRequest) (*Feature, error)

	// Get a feature spec.
	GetFeatureSpec(ctx context.Context, request GetFeatureSpecRequest) (*FeatureSpec, error)

	// Get a Kafka config. During PrPr, Kafka configs can be read and used when
	// creating features under the entire metastore. Only the creator of the Kafka
	// config can delete it.
	GetKafkaConfig(ctx context.Context, request GetKafkaConfigRequest) (*KafkaConfig, error)

	// Get a materialization set and the materialized features in it. A set whose
	// materialized feature members have all been deleted is returned with an empty
	// member list.
	GetMaterializationSet(ctx context.Context, request GetMaterializationSetRequest) (*MaterializationSet, error)

	// Get a materialized feature.
	GetMaterializedFeature(ctx context.Context, request GetMaterializedFeatureRequest) (*MaterializedFeature, error)

	// Get an operation.
	GetOperation(ctx context.Context, request GetOperationRequest) (*Operation, error)

	// Get a Stream by its full three-part name (catalog.schema.stream).
	GetStream(ctx context.Context, request GetStreamRequest) (*Stream, error)

	// List Features.
	//
	// This method is generated by Databricks SDK Code Generator.
	ListFeatures(ctx context.Context, request ListFeaturesRequest) listing.Iterator[Feature]

	// List Features.
	//
	// This method is generated by Databricks SDK Code Generator.
	ListFeaturesAll(ctx context.Context, request ListFeaturesRequest) ([]Feature, error)

	// List Kafka configs. During PrPr, Kafka configs can be read and used when
	// creating features under the entire metastore. Only the creator of the Kafka
	// config can delete it.
	//
	// This method is generated by Databricks SDK Code Generator.
	ListKafkaConfigs(ctx context.Context, request ListKafkaConfigsRequest) listing.Iterator[KafkaConfig]

	// List Kafka configs. During PrPr, Kafka configs can be read and used when
	// creating features under the entire metastore. Only the creator of the Kafka
	// config can delete it.
	//
	// This method is generated by Databricks SDK Code Generator.
	ListKafkaConfigsAll(ctx context.Context, request ListKafkaConfigsRequest) ([]KafkaConfig, error)

	// List materialized features.
	//
	// This method is generated by Databricks SDK Code Generator.
	ListMaterializedFeatures(ctx context.Context, request ListMaterializedFeaturesRequest) listing.Iterator[MaterializedFeature]

	// List materialized features.
	//
	// This method is generated by Databricks SDK Code Generator.
	ListMaterializedFeaturesAll(ctx context.Context, request ListMaterializedFeaturesRequest) ([]MaterializedFeature, error)

	// List Streams under a given catalog.schema parent.
	//
	// This method is generated by Databricks SDK Code Generator.
	ListStreams(ctx context.Context, request ListStreamsRequest) listing.Iterator[Stream]

	// List Streams under a given catalog.schema parent.
	//
	// This method is generated by Databricks SDK Code Generator.
	ListStreamsAll(ctx context.Context, request ListStreamsRequest) ([]Stream, error)

	PurgeFeatureEntities(ctx context.Context, request PurgeFeatureEntitiesRequest) (PurgeFeatureEntitiesOperationInterface, error)

	TriggerMaterializationSet(ctx context.Context, request TriggerMaterializationSetRequest) (TriggerMaterializationSetOperationInterface, error)

	// Update a Feature.
	UpdateFeature(ctx context.Context, request UpdateFeatureRequest) (*Feature, error)

	// Update a Kafka config. During PrPr, Kafka configs can be read and used when
	// creating features under the entire metastore. Only the creator of the Kafka
	// config can delete it.
	UpdateKafkaConfig(ctx context.Context, request UpdateKafkaConfigRequest) (*KafkaConfig, error)

	UpdateMaterializationSet(ctx context.Context, request UpdateMaterializationSetRequest) (UpdateMaterializationSetOperationInterface, error)

	// Updates a materialized feature.
	UpdateMaterializedFeature(ctx context.Context, request UpdateMaterializedFeatureRequest) (*MaterializedFeature, error)

	// Update a Stream. Only fields listed in `update_mask` are mutated.
	UpdateStream(ctx context.Context, request UpdateStreamRequest) (*Stream, error)
}

func NewFeatureEngineering(client *client.DatabricksClient) *FeatureEngineeringAPI {
	return &FeatureEngineeringAPI{
		featureEngineeringImpl: featureEngineeringImpl{
			client: client,
		},
	}
}

// Feature Engineering provides APIs for managing features and materialized
// features.
type FeatureEngineeringAPI struct {
	featureEngineeringImpl
}

func (a *FeatureEngineeringAPI) BackfillFeatures(ctx context.Context, request BackfillFeaturesRequest) (BackfillFeaturesOperationInterface, error) {
	operation, err := a.featureEngineeringImpl.BackfillFeatures(ctx, request)
	if err != nil {
		return nil, err
	}
	return &backfillFeaturesOperation{
		impl:      &a.featureEngineeringImpl,
		operation: operation,
	}, nil
}

type BackfillFeaturesOperationInterface interface {

	// Wait blocks until the long-running operation is completed. If no timeout is
	// specified, this will poll indefinitely. If a timeout is provided and the operation
	// didn't finish within the timeout, this function will return an error, otherwise
	// returns successful response and any errors encountered.
	Wait(ctx context.Context, opts ...api.Option) (*BackfillFeaturesResponse, error)

	// Starts asynchronous cancellation on a long-running operation. The server
	// makes a best effort to cancel the operation, but success is not guaranteed.
	Cancel(ctx context.Context) error

	// Name returns the name of the long-running operation. The name is assigned
	// by the server and is unique within the service from which the operation is created.
	Name() string

	// Metadata returns metadata associated with the long-running operation.
	// If the metadata is not available, the returned metadata and error are both nil.
	Metadata() (*BackfillOperationMetadata, error)

	// Done reports whether the long-running operation has completed.
	Done() (bool, error)
}

type backfillFeaturesOperation struct {
	impl      *featureEngineeringImpl
	operation *Operation
}

// Wait blocks until the long-running operation is completed. If no timeout is
// specified, this will poll indefinitely. If a timeout is provided and the operation
// didn't finish within the timeout, this function will return an error, otherwise
// returns successful response and any errors encountered.
func (a *backfillFeaturesOperation) Wait(ctx context.Context, opts ...api.Option) (*BackfillFeaturesResponse, error) {
	ctx = useragent.InContext(ctx, "sdk-feature", "long-running")

	errOperationInProgress := errors.New("operation still in progress")
	var result *BackfillFeaturesResponse
	call := func(ctx context.Context) error {
		operation, err := a.impl.GetOperation(ctx, GetOperationRequest{
			Name: a.operation.Name,
		})
		if err != nil {
			return err
		}

		// Update local operation state
		a.operation = operation

		if !operation.Done {
			return errOperationInProgress
		}

		if operation.Error != nil {
			var errorMsg string
			if operation.Error.Message != "" {
				errorMsg = operation.Error.Message
			} else {
				errorMsg = "unknown error"
			}

			if operation.Error.ErrorCode != "" {
				errorMsg = fmt.Sprintf("[%s] %s", operation.Error.ErrorCode, errorMsg)
			}

			return fmt.Errorf("operation failed: %s", errorMsg)
		}

		// Operation completed successfully, unmarshal response
		if operation.Response == nil {
			return fmt.Errorf("operation completed but no response available")
		}

		var backfillFeaturesResponse BackfillFeaturesResponse
		err = json.Unmarshal(operation.Response, &backfillFeaturesResponse)
		if err != nil {
			return fmt.Errorf("failed to unmarshal backfillFeaturesResponse response: %w", err)
		}

		result = &backfillFeaturesResponse

		return nil
	}

	// Create a retrier that retries on errOperationInProgress with exponential backoff.
	retrier := api.RetryOn(api.BackoffPolicy{}, func(err error) bool {
		return errors.Is(err, errOperationInProgress)
	})

	// Add default retrier.
	defaultOpts := []api.Option{
		api.WithRetrier(func() api.Retrier { return retrier }),
	}
	allOpts := append(defaultOpts, opts...)

	err := api.Execute(ctx, call, allOpts...)

	if err != nil {
		return nil, err
	}
	return result, nil

}

// Starts asynchronous cancellation on a long-running operation. The server
// makes a best effort to cancel the operation, but success is not guaranteed.
func (a *backfillFeaturesOperation) Cancel(ctx context.Context) error {
	return a.impl.CancelOperation(ctx, CancelOperationRequest{
		Name: a.operation.Name,
	})
}

// Name returns the name of the long-running operation. The name is assigned
// by the server and is unique within the service from which the operation is created.
func (a *backfillFeaturesOperation) Name() string {
	return a.operation.Name
}

// Metadata returns metadata associated with the long-running operation.
// If the metadata is not available, the returned metadata and error are both nil.
func (a *backfillFeaturesOperation) Metadata() (*BackfillOperationMetadata, error) {
	if a.operation.Metadata == nil {
		return nil, nil
	}

	var metadata BackfillOperationMetadata
	err := json.Unmarshal(a.operation.Metadata, &metadata)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal operation metadata: %w", err)
	}

	return &metadata, nil
}

// Done reports whether the long-running operation has completed.
func (a *backfillFeaturesOperation) Done() (bool, error) {
	// Refresh the operation state first
	operation, err := a.impl.GetOperation(context.Background(), GetOperationRequest{
		Name: a.operation.Name,
	})
	if err != nil {
		return false, err
	}

	// Update local operation state
	a.operation = operation

	return operation.Done, nil
}

func (a *FeatureEngineeringAPI) CreateMaterializationSet(ctx context.Context, request CreateMaterializationSetRequest) (CreateMaterializationSetOperationInterface, error) {
	operation, err := a.featureEngineeringImpl.CreateMaterializationSet(ctx, request)
	if err != nil {
		return nil, err
	}
	return &createMaterializationSetOperation{
		impl:      &a.featureEngineeringImpl,
		operation: operation,
	}, nil
}

type CreateMaterializationSetOperationInterface interface {

	// Wait blocks until the long-running operation is completed. If no timeout is
	// specified, this will poll indefinitely. If a timeout is provided and the operation
	// didn't finish within the timeout, this function will return an error, otherwise
	// returns successful response and any errors encountered.
	Wait(ctx context.Context, opts ...api.Option) (*MaterializationSet, error)

	// Name returns the name of the long-running operation. The name is assigned
	// by the server and is unique within the service from which the operation is created.
	Name() string

	// Metadata returns metadata associated with the long-running operation.
	// If the metadata is not available, the returned metadata and error are both nil.
	Metadata() (*MaterializationSetOperationMetadata, error)

	// Done reports whether the long-running operation has completed.
	Done() (bool, error)
}

type createMaterializationSetOperation struct {
	impl      *featureEngineeringImpl
	operation *Operation
}

// Wait blocks until the long-running operation is completed. If no timeout is
// specified, this will poll indefinitely. If a timeout is provided and the operation
// didn't finish within the timeout, this function will return an error, otherwise
// returns successful response and any errors encountered.
func (a *createMaterializationSetOperation) Wait(ctx context.Context, opts ...api.Option) (*MaterializationSet, error) {
	ctx = useragent.InContext(ctx, "sdk-feature", "long-running")

	errOperationInProgress := errors.New("operation still in progress")
	var result *MaterializationSet
	call := func(ctx context.Context) error {
		operation, err := a.impl.GetOperation(ctx, GetOperationRequest{
			Name: a.operation.Name,
		})
		if err != nil {
			return err
		}

		// Update local operation state
		a.operation = operation

		if !operation.Done {
			return errOperationInProgress
		}

		if operation.Error != nil {
			var errorMsg string
			if operation.Error.Message != "" {
				errorMsg = operation.Error.Message
			} else {
				errorMsg = "unknown error"
			}

			if operation.Error.ErrorCode != "" {
				errorMsg = fmt.Sprintf("[%s] %s", operation.Error.ErrorCode, errorMsg)
			}

			return fmt.Errorf("operation failed: %s", errorMsg)
		}

		// Operation completed successfully, unmarshal response
		if operation.Response == nil {
			return fmt.Errorf("operation completed but no response available")
		}

		var materializationSet MaterializationSet
		err = json.Unmarshal(operation.Response, &materializationSet)
		if err != nil {
			return fmt.Errorf("failed to unmarshal materializationSet response: %w", err)
		}

		result = &materializationSet

		return nil
	}

	// Create a retrier that retries on errOperationInProgress with exponential backoff.
	retrier := api.RetryOn(api.BackoffPolicy{}, func(err error) bool {
		return errors.Is(err, errOperationInProgress)
	})

	// Add default retrier.
	defaultOpts := []api.Option{
		api.WithRetrier(func() api.Retrier { return retrier }),
	}
	allOpts := append(defaultOpts, opts...)

	err := api.Execute(ctx, call, allOpts...)

	if err != nil {
		return nil, err
	}
	return result, nil

}

// Name returns the name of the long-running operation. The name is assigned
// by the server and is unique within the service from which the operation is created.
func (a *createMaterializationSetOperation) Name() string {
	return a.operation.Name
}

// Metadata returns metadata associated with the long-running operation.
// If the metadata is not available, the returned metadata and error are both nil.
func (a *createMaterializationSetOperation) Metadata() (*MaterializationSetOperationMetadata, error) {
	if a.operation.Metadata == nil {
		return nil, nil
	}

	var metadata MaterializationSetOperationMetadata
	err := json.Unmarshal(a.operation.Metadata, &metadata)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal operation metadata: %w", err)
	}

	return &metadata, nil
}

// Done reports whether the long-running operation has completed.
func (a *createMaterializationSetOperation) Done() (bool, error) {
	// Refresh the operation state first
	operation, err := a.impl.GetOperation(context.Background(), GetOperationRequest{
		Name: a.operation.Name,
	})
	if err != nil {
		return false, err
	}

	// Update local operation state
	a.operation = operation

	return operation.Done, nil
}

func (a *FeatureEngineeringAPI) DeleteMaterializationSet(ctx context.Context, request DeleteMaterializationSetRequest) (DeleteMaterializationSetOperationInterface, error) {
	operation, err := a.featureEngineeringImpl.DeleteMaterializationSet(ctx, request)
	if err != nil {
		return nil, err
	}
	return &deleteMaterializationSetOperation{
		impl:      &a.featureEngineeringImpl,
		operation: operation,
	}, nil
}

type DeleteMaterializationSetOperationInterface interface {

	// Wait blocks until the long-running operation is completed. If no timeout is
	// specified, this will poll indefinitely. If a timeout is provided and the operation
	// didn't finish within the timeout, this function will return an error, otherwise
	// returns successful response and any errors encountered.
	Wait(ctx context.Context, opts ...api.Option) error

	// Name returns the name of the long-running operation. The name is assigned
	// by the server and is unique within the service from which the operation is created.
	Name() string

	// Metadata returns metadata associated with the long-running operation.
	// If the metadata is not available, the returned metadata and error are both nil.
	Metadata() (*MaterializationSetOperationMetadata, error)

	// Done reports whether the long-running operation has completed.
	Done() (bool, error)
}

type deleteMaterializationSetOperation struct {
	impl      *featureEngineeringImpl
	operation *Operation
}

// Wait blocks until the long-running operation is completed. If no timeout is
// specified, this will poll indefinitely. If a timeout is provided and the operation
// didn't finish within the timeout, this function will return an error, otherwise
// returns successful response and any errors encountered.
func (a *deleteMaterializationSetOperation) Wait(ctx context.Context, opts ...api.Option) error {
	ctx = useragent.InContext(ctx, "sdk-feature", "long-running")

	errOperationInProgress := errors.New("operation still in progress")

	call := func(ctx context.Context) error {
		operation, err := a.impl.GetOperation(ctx, GetOperationRequest{
			Name: a.operation.Name,
		})
		if err != nil {
			return err
		}

		// Update local operation state
		a.operation = operation

		if !operation.Done {
			return errOperationInProgress
		}

		if operation.Error != nil {
			var errorMsg string
			if operation.Error.Message != "" {
				errorMsg = operation.Error.Message
			} else {
				errorMsg = "unknown error"
			}

			if operation.Error.ErrorCode != "" {
				errorMsg = fmt.Sprintf("[%s] %s", operation.Error.ErrorCode, errorMsg)
			}

			return fmt.Errorf("operation failed: %s", errorMsg)
		}

		// Operation completed successfully, unmarshal response
		if operation.Response == nil {
			return fmt.Errorf("operation completed but no response available")
		}

		return nil
	}

	// Create a retrier that retries on errOperationInProgress with exponential backoff.
	retrier := api.RetryOn(api.BackoffPolicy{}, func(err error) bool {
		return errors.Is(err, errOperationInProgress)
	})

	// Add default retrier.
	defaultOpts := []api.Option{
		api.WithRetrier(func() api.Retrier { return retrier }),
	}
	allOpts := append(defaultOpts, opts...)

	err := api.Execute(ctx, call, allOpts...)

	return err

}

// Name returns the name of the long-running operation. The name is assigned
// by the server and is unique within the service from which the operation is created.
func (a *deleteMaterializationSetOperation) Name() string {
	return a.operation.Name
}

// Metadata returns metadata associated with the long-running operation.
// If the metadata is not available, the returned metadata and error are both nil.
func (a *deleteMaterializationSetOperation) Metadata() (*MaterializationSetOperationMetadata, error) {
	if a.operation.Metadata == nil {
		return nil, nil
	}

	var metadata MaterializationSetOperationMetadata
	err := json.Unmarshal(a.operation.Metadata, &metadata)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal operation metadata: %w", err)
	}

	return &metadata, nil
}

// Done reports whether the long-running operation has completed.
func (a *deleteMaterializationSetOperation) Done() (bool, error) {
	// Refresh the operation state first
	operation, err := a.impl.GetOperation(context.Background(), GetOperationRequest{
		Name: a.operation.Name,
	})
	if err != nil {
		return false, err
	}

	// Update local operation state
	a.operation = operation

	return operation.Done, nil
}

func (a *FeatureEngineeringAPI) PurgeFeatureEntities(ctx context.Context, request PurgeFeatureEntitiesRequest) (PurgeFeatureEntitiesOperationInterface, error) {
	operation, err := a.featureEngineeringImpl.PurgeFeatureEntities(ctx, request)
	if err != nil {
		return nil, err
	}
	return &purgeFeatureEntitiesOperation{
		impl:      &a.featureEngineeringImpl,
		operation: operation,
	}, nil
}

type PurgeFeatureEntitiesOperationInterface interface {

	// Wait blocks until the long-running operation is completed. If no timeout is
	// specified, this will poll indefinitely. If a timeout is provided and the operation
	// didn't finish within the timeout, this function will return an error, otherwise
	// returns successful response and any errors encountered.
	Wait(ctx context.Context, opts ...api.Option) (*PurgeFeatureEntitiesResponse, error)

	// Name returns the name of the long-running operation. The name is assigned
	// by the server and is unique within the service from which the operation is created.
	Name() string

	// Metadata returns metadata associated with the long-running operation.
	// If the metadata is not available, the returned metadata and error are both nil.
	Metadata() (*PurgeFeatureEntitiesMetadata, error)

	// Done reports whether the long-running operation has completed.
	Done() (bool, error)
}

type purgeFeatureEntitiesOperation struct {
	impl      *featureEngineeringImpl
	operation *Operation
}

// Wait blocks until the long-running operation is completed. If no timeout is
// specified, this will poll indefinitely. If a timeout is provided and the operation
// didn't finish within the timeout, this function will return an error, otherwise
// returns successful response and any errors encountered.
func (a *purgeFeatureEntitiesOperation) Wait(ctx context.Context, opts ...api.Option) (*PurgeFeatureEntitiesResponse, error) {
	ctx = useragent.InContext(ctx, "sdk-feature", "long-running")

	errOperationInProgress := errors.New("operation still in progress")
	var result *PurgeFeatureEntitiesResponse
	call := func(ctx context.Context) error {
		operation, err := a.impl.GetOperation(ctx, GetOperationRequest{
			Name: a.operation.Name,
		})
		if err != nil {
			return err
		}

		// Update local operation state
		a.operation = operation

		if !operation.Done {
			return errOperationInProgress
		}

		if operation.Error != nil {
			var errorMsg string
			if operation.Error.Message != "" {
				errorMsg = operation.Error.Message
			} else {
				errorMsg = "unknown error"
			}

			if operation.Error.ErrorCode != "" {
				errorMsg = fmt.Sprintf("[%s] %s", operation.Error.ErrorCode, errorMsg)
			}

			return fmt.Errorf("operation failed: %s", errorMsg)
		}

		// Operation completed successfully, unmarshal response
		if operation.Response == nil {
			return fmt.Errorf("operation completed but no response available")
		}

		var purgeFeatureEntitiesResponse PurgeFeatureEntitiesResponse
		err = json.Unmarshal(operation.Response, &purgeFeatureEntitiesResponse)
		if err != nil {
			return fmt.Errorf("failed to unmarshal purgeFeatureEntitiesResponse response: %w", err)
		}

		result = &purgeFeatureEntitiesResponse

		return nil
	}

	// Create a retrier that retries on errOperationInProgress with exponential backoff.
	retrier := api.RetryOn(api.BackoffPolicy{}, func(err error) bool {
		return errors.Is(err, errOperationInProgress)
	})

	// Add default retrier.
	defaultOpts := []api.Option{
		api.WithRetrier(func() api.Retrier { return retrier }),
	}
	allOpts := append(defaultOpts, opts...)

	err := api.Execute(ctx, call, allOpts...)

	if err != nil {
		return nil, err
	}
	return result, nil

}

// Name returns the name of the long-running operation. The name is assigned
// by the server and is unique within the service from which the operation is created.
func (a *purgeFeatureEntitiesOperation) Name() string {
	return a.operation.Name
}

// Metadata returns metadata associated with the long-running operation.
// If the metadata is not available, the returned metadata and error are both nil.
func (a *purgeFeatureEntitiesOperation) Metadata() (*PurgeFeatureEntitiesMetadata, error) {
	if a.operation.Metadata == nil {
		return nil, nil
	}

	var metadata PurgeFeatureEntitiesMetadata
	err := json.Unmarshal(a.operation.Metadata, &metadata)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal operation metadata: %w", err)
	}

	return &metadata, nil
}

// Done reports whether the long-running operation has completed.
func (a *purgeFeatureEntitiesOperation) Done() (bool, error) {
	// Refresh the operation state first
	operation, err := a.impl.GetOperation(context.Background(), GetOperationRequest{
		Name: a.operation.Name,
	})
	if err != nil {
		return false, err
	}

	// Update local operation state
	a.operation = operation

	return operation.Done, nil
}

func (a *FeatureEngineeringAPI) TriggerMaterializationSet(ctx context.Context, request TriggerMaterializationSetRequest) (TriggerMaterializationSetOperationInterface, error) {
	operation, err := a.featureEngineeringImpl.TriggerMaterializationSet(ctx, request)
	if err != nil {
		return nil, err
	}
	return &triggerMaterializationSetOperation{
		impl:      &a.featureEngineeringImpl,
		operation: operation,
	}, nil
}

type TriggerMaterializationSetOperationInterface interface {

	// Wait blocks until the long-running operation is completed. If no timeout is
	// specified, this will poll indefinitely. If a timeout is provided and the operation
	// didn't finish within the timeout, this function will return an error, otherwise
	// returns successful response and any errors encountered.
	Wait(ctx context.Context, opts ...api.Option) (*TriggerMaterializationSetResponse, error)

	// Starts asynchronous cancellation on a long-running operation. The server
	// makes a best effort to cancel the operation, but success is not guaranteed.
	Cancel(ctx context.Context) error

	// Name returns the name of the long-running operation. The name is assigned
	// by the server and is unique within the service from which the operation is created.
	Name() string

	// Metadata returns metadata associated with the long-running operation.
	// If the metadata is not available, the returned metadata and error are both nil.
	Metadata() (*MaterializationSetOperationMetadata, error)

	// Done reports whether the long-running operation has completed.
	Done() (bool, error)
}

type triggerMaterializationSetOperation struct {
	impl      *featureEngineeringImpl
	operation *Operation
}

// Wait blocks until the long-running operation is completed. If no timeout is
// specified, this will poll indefinitely. If a timeout is provided and the operation
// didn't finish within the timeout, this function will return an error, otherwise
// returns successful response and any errors encountered.
func (a *triggerMaterializationSetOperation) Wait(ctx context.Context, opts ...api.Option) (*TriggerMaterializationSetResponse, error) {
	ctx = useragent.InContext(ctx, "sdk-feature", "long-running")

	errOperationInProgress := errors.New("operation still in progress")
	var result *TriggerMaterializationSetResponse
	call := func(ctx context.Context) error {
		operation, err := a.impl.GetOperation(ctx, GetOperationRequest{
			Name: a.operation.Name,
		})
		if err != nil {
			return err
		}

		// Update local operation state
		a.operation = operation

		if !operation.Done {
			return errOperationInProgress
		}

		if operation.Error != nil {
			var errorMsg string
			if operation.Error.Message != "" {
				errorMsg = operation.Error.Message
			} else {
				errorMsg = "unknown error"
			}

			if operation.Error.ErrorCode != "" {
				errorMsg = fmt.Sprintf("[%s] %s", operation.Error.ErrorCode, errorMsg)
			}

			return fmt.Errorf("operation failed: %s", errorMsg)
		}

		// Operation completed successfully, unmarshal response
		if operation.Response == nil {
			return fmt.Errorf("operation completed but no response available")
		}

		var triggerMaterializationSetResponse TriggerMaterializationSetResponse
		err = json.Unmarshal(operation.Response, &triggerMaterializationSetResponse)
		if err != nil {
			return fmt.Errorf("failed to unmarshal triggerMaterializationSetResponse response: %w", err)
		}

		result = &triggerMaterializationSetResponse

		return nil
	}

	// Create a retrier that retries on errOperationInProgress with exponential backoff.
	retrier := api.RetryOn(api.BackoffPolicy{}, func(err error) bool {
		return errors.Is(err, errOperationInProgress)
	})

	// Add default retrier.
	defaultOpts := []api.Option{
		api.WithRetrier(func() api.Retrier { return retrier }),
	}
	allOpts := append(defaultOpts, opts...)

	err := api.Execute(ctx, call, allOpts...)

	if err != nil {
		return nil, err
	}
	return result, nil

}

// Starts asynchronous cancellation on a long-running operation. The server
// makes a best effort to cancel the operation, but success is not guaranteed.
func (a *triggerMaterializationSetOperation) Cancel(ctx context.Context) error {
	return a.impl.CancelOperation(ctx, CancelOperationRequest{
		Name: a.operation.Name,
	})
}

// Name returns the name of the long-running operation. The name is assigned
// by the server and is unique within the service from which the operation is created.
func (a *triggerMaterializationSetOperation) Name() string {
	return a.operation.Name
}

// Metadata returns metadata associated with the long-running operation.
// If the metadata is not available, the returned metadata and error are both nil.
func (a *triggerMaterializationSetOperation) Metadata() (*MaterializationSetOperationMetadata, error) {
	if a.operation.Metadata == nil {
		return nil, nil
	}

	var metadata MaterializationSetOperationMetadata
	err := json.Unmarshal(a.operation.Metadata, &metadata)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal operation metadata: %w", err)
	}

	return &metadata, nil
}

// Done reports whether the long-running operation has completed.
func (a *triggerMaterializationSetOperation) Done() (bool, error) {
	// Refresh the operation state first
	operation, err := a.impl.GetOperation(context.Background(), GetOperationRequest{
		Name: a.operation.Name,
	})
	if err != nil {
		return false, err
	}

	// Update local operation state
	a.operation = operation

	return operation.Done, nil
}

func (a *FeatureEngineeringAPI) UpdateMaterializationSet(ctx context.Context, request UpdateMaterializationSetRequest) (UpdateMaterializationSetOperationInterface, error) {
	operation, err := a.featureEngineeringImpl.UpdateMaterializationSet(ctx, request)
	if err != nil {
		return nil, err
	}
	return &updateMaterializationSetOperation{
		impl:      &a.featureEngineeringImpl,
		operation: operation,
	}, nil
}

type UpdateMaterializationSetOperationInterface interface {

	// Wait blocks until the long-running operation is completed. If no timeout is
	// specified, this will poll indefinitely. If a timeout is provided and the operation
	// didn't finish within the timeout, this function will return an error, otherwise
	// returns successful response and any errors encountered.
	Wait(ctx context.Context, opts ...api.Option) (*MaterializationSet, error)

	// Name returns the name of the long-running operation. The name is assigned
	// by the server and is unique within the service from which the operation is created.
	Name() string

	// Metadata returns metadata associated with the long-running operation.
	// If the metadata is not available, the returned metadata and error are both nil.
	Metadata() (*MaterializationSetOperationMetadata, error)

	// Done reports whether the long-running operation has completed.
	Done() (bool, error)
}

type updateMaterializationSetOperation struct {
	impl      *featureEngineeringImpl
	operation *Operation
}

// Wait blocks until the long-running operation is completed. If no timeout is
// specified, this will poll indefinitely. If a timeout is provided and the operation
// didn't finish within the timeout, this function will return an error, otherwise
// returns successful response and any errors encountered.
func (a *updateMaterializationSetOperation) Wait(ctx context.Context, opts ...api.Option) (*MaterializationSet, error) {
	ctx = useragent.InContext(ctx, "sdk-feature", "long-running")

	errOperationInProgress := errors.New("operation still in progress")
	var result *MaterializationSet
	call := func(ctx context.Context) error {
		operation, err := a.impl.GetOperation(ctx, GetOperationRequest{
			Name: a.operation.Name,
		})
		if err != nil {
			return err
		}

		// Update local operation state
		a.operation = operation

		if !operation.Done {
			return errOperationInProgress
		}

		if operation.Error != nil {
			var errorMsg string
			if operation.Error.Message != "" {
				errorMsg = operation.Error.Message
			} else {
				errorMsg = "unknown error"
			}

			if operation.Error.ErrorCode != "" {
				errorMsg = fmt.Sprintf("[%s] %s", operation.Error.ErrorCode, errorMsg)
			}

			return fmt.Errorf("operation failed: %s", errorMsg)
		}

		// Operation completed successfully, unmarshal response
		if operation.Response == nil {
			return fmt.Errorf("operation completed but no response available")
		}

		var materializationSet MaterializationSet
		err = json.Unmarshal(operation.Response, &materializationSet)
		if err != nil {
			return fmt.Errorf("failed to unmarshal materializationSet response: %w", err)
		}

		result = &materializationSet

		return nil
	}

	// Create a retrier that retries on errOperationInProgress with exponential backoff.
	retrier := api.RetryOn(api.BackoffPolicy{}, func(err error) bool {
		return errors.Is(err, errOperationInProgress)
	})

	// Add default retrier.
	defaultOpts := []api.Option{
		api.WithRetrier(func() api.Retrier { return retrier }),
	}
	allOpts := append(defaultOpts, opts...)

	err := api.Execute(ctx, call, allOpts...)

	if err != nil {
		return nil, err
	}
	return result, nil

}

// Name returns the name of the long-running operation. The name is assigned
// by the server and is unique within the service from which the operation is created.
func (a *updateMaterializationSetOperation) Name() string {
	return a.operation.Name
}

// Metadata returns metadata associated with the long-running operation.
// If the metadata is not available, the returned metadata and error are both nil.
func (a *updateMaterializationSetOperation) Metadata() (*MaterializationSetOperationMetadata, error) {
	if a.operation.Metadata == nil {
		return nil, nil
	}

	var metadata MaterializationSetOperationMetadata
	err := json.Unmarshal(a.operation.Metadata, &metadata)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal operation metadata: %w", err)
	}

	return &metadata, nil
}

// Done reports whether the long-running operation has completed.
func (a *updateMaterializationSetOperation) Done() (bool, error) {
	// Refresh the operation state first
	operation, err := a.impl.GetOperation(context.Background(), GetOperationRequest{
		Name: a.operation.Name,
	})
	if err != nil {
		return false, err
	}

	// Update local operation state
	a.operation = operation

	return operation.Done, nil
}

type FeatureStoreInterface interface {

	// Create an Online Feature Store.
	CreateOnlineStore(ctx context.Context, request CreateOnlineStoreRequest) (*OnlineStore, error)

	// Delete an Online Feature Store.
	DeleteOnlineStore(ctx context.Context, request DeleteOnlineStoreRequest) error

	// Delete an Online Feature Store.
	DeleteOnlineStoreByName(ctx context.Context, name string) error

	// Delete online table.
	DeleteOnlineTable(ctx context.Context, request DeleteOnlineTableRequest) error

	// Get an Online Feature Store.
	GetOnlineStore(ctx context.Context, request GetOnlineStoreRequest) (*OnlineStore, error)

	// Get an Online Feature Store.
	GetOnlineStoreByName(ctx context.Context, name string) (*OnlineStore, error)

	// List Online Feature Stores.
	//
	// This method is generated by Databricks SDK Code Generator.
	ListOnlineStores(ctx context.Context, request ListOnlineStoresRequest) listing.Iterator[OnlineStore]

	// List Online Feature Stores.
	//
	// This method is generated by Databricks SDK Code Generator.
	ListOnlineStoresAll(ctx context.Context, request ListOnlineStoresRequest) ([]OnlineStore, error)

	// Publish features.
	PublishTable(ctx context.Context, request PublishTableRequest) (*PublishTableResponse, error)

	// Update an Online Feature Store.
	//
	// This update is not guaranteed to be atomic: when a request changes multiple
	// fields, some may be applied while others fail. On a failed response, treat
	// the update as partially applied and retry until it succeeds.
	UpdateOnlineStore(ctx context.Context, request UpdateOnlineStoreRequest) (*OnlineStore, error)
}

func NewFeatureStore(client *client.DatabricksClient) *FeatureStoreAPI {
	return &FeatureStoreAPI{
		featureStoreImpl: featureStoreImpl{
			client: client,
		},
	}
}

// A feature store is a centralized repository that enables data scientists to
// find and share features. Using a feature store also ensures that the code
// used to compute feature values is the same during model training and when the
// model is used for inference.
//
// An online store is a low-latency database used for feature lookup during
// real-time model inference or serve feature for real-time applications.
type FeatureStoreAPI struct {
	featureStoreImpl
}

// Delete an Online Feature Store.
func (a *FeatureStoreAPI) DeleteOnlineStoreByName(ctx context.Context, name string) error {
	return a.featureStoreImpl.DeleteOnlineStore(ctx, DeleteOnlineStoreRequest{
		Name: name,
	})
}

// Get an Online Feature Store.
func (a *FeatureStoreAPI) GetOnlineStoreByName(ctx context.Context, name string) (*OnlineStore, error) {
	return a.featureStoreImpl.GetOnlineStore(ctx, GetOnlineStoreRequest{
		Name: name,
	})
}

type ForecastingInterface interface {

	// WaitGetExperimentForecastingSucceeded repeatedly calls [ForecastingAPI.GetExperiment] and waits to reach SUCCEEDED state
	WaitGetExperimentForecastingSucceeded(ctx context.Context, experimentId string,
		timeout time.Duration, callback func(*ForecastingExperiment)) (*ForecastingExperiment, error)

	// Creates a serverless forecasting experiment. Returns the experiment ID.
	CreateExperiment(ctx context.Context, createForecastingExperimentRequest CreateForecastingExperimentRequest) (*WaitGetExperimentForecastingSucceeded[CreateForecastingExperimentResponse], error)

	// Calls [ForecastingAPIInterface.CreateExperiment] and waits to reach SUCCEEDED state
	//
	// You can override the default timeout of 120 minutes by calling adding
	// retries.Timeout[ForecastingExperiment](60*time.Minute) functional option.
	//
	// Deprecated: use [ForecastingAPIInterface.CreateExperiment].Get() or [ForecastingAPIInterface.WaitGetExperimentForecastingSucceeded]
	CreateExperimentAndWait(ctx context.Context, createForecastingExperimentRequest CreateForecastingExperimentRequest, options ...retries.Option[ForecastingExperiment]) (*ForecastingExperiment, error)

	// Public RPC to get forecasting experiment
	GetExperiment(ctx context.Context, request GetForecastingExperimentRequest) (*ForecastingExperiment, error)

	// Public RPC to get forecasting experiment
	GetExperimentByExperimentId(ctx context.Context, experimentId string) (*ForecastingExperiment, error)
}

func NewForecasting(client *client.DatabricksClient) *ForecastingAPI {
	return &ForecastingAPI{
		forecastingImpl: forecastingImpl{
			client: client,
		},
	}
}

// The Forecasting API allows you to create and get serverless forecasting
// experiments
type ForecastingAPI struct {
	forecastingImpl
}

// WaitGetExperimentForecastingSucceeded repeatedly calls [ForecastingAPI.GetExperiment] and waits to reach SUCCEEDED state
func (a *ForecastingAPI) WaitGetExperimentForecastingSucceeded(ctx context.Context, experimentId string,
	timeout time.Duration, callback func(*ForecastingExperiment)) (*ForecastingExperiment, error) {
	ctx = useragent.InContext(ctx, "sdk-feature", "long-running")
	return retries.Poll[ForecastingExperiment](ctx, timeout, func() (*ForecastingExperiment, *retries.Err) {
		forecastingExperiment, err := a.GetExperiment(ctx, GetForecastingExperimentRequest{
			ExperimentId: experimentId,
		})
		if err != nil {
			return nil, retries.Halt(err)
		}
		if callback != nil {
			callback(forecastingExperiment)
		}
		status := forecastingExperiment.State
		statusMessage := fmt.Sprintf("current status: %s", status)
		switch status {
		case ForecastingExperimentStateSucceeded: // target state
			return forecastingExperiment, nil
		case ForecastingExperimentStateFailed, ForecastingExperimentStateCancelled:
			err := fmt.Errorf("failed to reach %s, got %s: %s",
				ForecastingExperimentStateSucceeded, status, statusMessage)
			return nil, retries.Halt(err)
		default:
			return nil, retries.Continues(statusMessage)
		}
	})
}

// WaitGetExperimentForecastingSucceeded is a wrapper that calls [ForecastingAPI.WaitGetExperimentForecastingSucceeded] and waits to reach SUCCEEDED state.
type WaitGetExperimentForecastingSucceeded[R any] struct {
	Response     *R
	ExperimentId string `json:"experiment_id"`
	Poll         func(time.Duration, func(*ForecastingExperiment)) (*ForecastingExperiment, error)
	callback     func(*ForecastingExperiment)
	timeout      time.Duration
}

// OnProgress invokes a callback every time it polls for the status update.
func (w *WaitGetExperimentForecastingSucceeded[R]) OnProgress(callback func(*ForecastingExperiment)) *WaitGetExperimentForecastingSucceeded[R] {
	w.callback = callback
	return w
}

// Get the ForecastingExperiment with the default timeout of 120 minutes.
func (w *WaitGetExperimentForecastingSucceeded[R]) Get() (*ForecastingExperiment, error) {
	return w.Poll(w.timeout, w.callback)
}

// Get the ForecastingExperiment with custom timeout.
func (w *WaitGetExperimentForecastingSucceeded[R]) GetWithTimeout(timeout time.Duration) (*ForecastingExperiment, error) {
	return w.Poll(timeout, w.callback)
}

// Creates a serverless forecasting experiment. Returns the experiment ID.
func (a *ForecastingAPI) CreateExperiment(ctx context.Context, createForecastingExperimentRequest CreateForecastingExperimentRequest) (*WaitGetExperimentForecastingSucceeded[CreateForecastingExperimentResponse], error) {
	createForecastingExperimentResponse, err := a.forecastingImpl.CreateExperiment(ctx, createForecastingExperimentRequest)
	if err != nil {
		return nil, err
	}
	return &WaitGetExperimentForecastingSucceeded[CreateForecastingExperimentResponse]{
		Response:     createForecastingExperimentResponse,
		ExperimentId: createForecastingExperimentResponse.ExperimentId,
		Poll: func(timeout time.Duration, callback func(*ForecastingExperiment)) (*ForecastingExperiment, error) {
			return a.WaitGetExperimentForecastingSucceeded(ctx, createForecastingExperimentResponse.ExperimentId, timeout, callback)
		},
		timeout:  120 * time.Minute,
		callback: nil,
	}, nil
}

// Calls [ForecastingAPI.CreateExperiment] and waits to reach SUCCEEDED state
//
// You can override the default timeout of 120 minutes by calling adding
// retries.Timeout[ForecastingExperiment](60*time.Minute) functional option.
//
// Deprecated: use [ForecastingAPI.CreateExperiment].Get() or [ForecastingAPI.WaitGetExperimentForecastingSucceeded]
func (a *ForecastingAPI) CreateExperimentAndWait(ctx context.Context, createForecastingExperimentRequest CreateForecastingExperimentRequest, options ...retries.Option[ForecastingExperiment]) (*ForecastingExperiment, error) {
	wait, err := a.CreateExperiment(ctx, createForecastingExperimentRequest)
	if err != nil {
		return nil, err
	}
	tmp := &retries.Info[ForecastingExperiment]{Timeout: 120 * time.Minute}
	for _, o := range options {
		o(tmp)
	}
	wait.timeout = tmp.Timeout
	wait.callback = func(info *ForecastingExperiment) {
		for _, o := range options {
			o(&retries.Info[ForecastingExperiment]{
				Info:    info,
				Timeout: wait.timeout,
			})
		}
	}
	return wait.Get()
}

// Public RPC to get forecasting experiment
func (a *ForecastingAPI) GetExperimentByExperimentId(ctx context.Context, experimentId string) (*ForecastingExperiment, error) {
	return a.forecastingImpl.GetExperiment(ctx, GetForecastingExperimentRequest{
		ExperimentId: experimentId,
	})
}

type MaterializedFeaturesInterface interface {

	// Creates a FeatureTag.
	CreateFeatureTag(ctx context.Context, request CreateFeatureTagRequest) (*FeatureTag, error)

	// Deletes a FeatureTag.
	DeleteFeatureTag(ctx context.Context, request DeleteFeatureTagRequest) error

	// Deletes a FeatureTag.
	DeleteFeatureTagByTableNameAndFeatureNameAndKey(ctx context.Context, tableName string, featureName string, key string) error

	// Get Feature Lineage.
	GetFeatureLineage(ctx context.Context, request GetFeatureLineageRequest) (*FeatureLineage, error)

	// Get Feature Lineage.
	GetFeatureLineageByTableNameAndFeatureName(ctx context.Context, tableName string, featureName string) (*FeatureLineage, error)

	// Gets a FeatureTag.
	GetFeatureTag(ctx context.Context, request GetFeatureTagRequest) (*FeatureTag, error)

	// Gets a FeatureTag.
	GetFeatureTagByTableNameAndFeatureNameAndKey(ctx context.Context, tableName string, featureName string, key string) (*FeatureTag, error)

	// Lists FeatureTags.
	//
	// This method is generated by Databricks SDK Code Generator.
	ListFeatureTags(ctx context.Context, request ListFeatureTagsRequest) listing.Iterator[FeatureTag]

	// Lists FeatureTags.
	//
	// This method is generated by Databricks SDK Code Generator.
	ListFeatureTagsAll(ctx context.Context, request ListFeatureTagsRequest) ([]FeatureTag, error)

	// Lists FeatureTags.
	ListFeatureTagsByTableNameAndFeatureName(ctx context.Context, tableName string, featureName string) (*ListFeatureTagsResponse, error)

	// Updates a FeatureTag.
	UpdateFeatureTag(ctx context.Context, request UpdateFeatureTagRequest) (*FeatureTag, error)
}

func NewMaterializedFeatures(client *client.DatabricksClient) *MaterializedFeaturesAPI {
	return &MaterializedFeaturesAPI{
		materializedFeaturesImpl: materializedFeaturesImpl{
			client: client,
		},
	}
}

// Materialized Features are columns in tables and views that can be directly
// used as features to train and serve ML models.
type MaterializedFeaturesAPI struct {
	materializedFeaturesImpl
}

// Deletes a FeatureTag.
func (a *MaterializedFeaturesAPI) DeleteFeatureTagByTableNameAndFeatureNameAndKey(ctx context.Context, tableName string, featureName string, key string) error {
	return a.materializedFeaturesImpl.DeleteFeatureTag(ctx, DeleteFeatureTagRequest{
		TableName:   tableName,
		FeatureName: featureName,
		Key:         key,
	})
}

// Get Feature Lineage.
func (a *MaterializedFeaturesAPI) GetFeatureLineageByTableNameAndFeatureName(ctx context.Context, tableName string, featureName string) (*FeatureLineage, error) {
	return a.materializedFeaturesImpl.GetFeatureLineage(ctx, GetFeatureLineageRequest{
		TableName:   tableName,
		FeatureName: featureName,
	})
}

// Gets a FeatureTag.
func (a *MaterializedFeaturesAPI) GetFeatureTagByTableNameAndFeatureNameAndKey(ctx context.Context, tableName string, featureName string, key string) (*FeatureTag, error) {
	return a.materializedFeaturesImpl.GetFeatureTag(ctx, GetFeatureTagRequest{
		TableName:   tableName,
		FeatureName: featureName,
		Key:         key,
	})
}

// Lists FeatureTags.
func (a *MaterializedFeaturesAPI) ListFeatureTagsByTableNameAndFeatureName(ctx context.Context, tableName string, featureName string) (*ListFeatureTagsResponse, error) {
	return a.materializedFeaturesImpl.internalListFeatureTags(ctx, ListFeatureTagsRequest{
		TableName:   tableName,
		FeatureName: featureName,
	})
}

type ModelRegistryInterface interface {

	// Approves a model version stage transition request.
	ApproveTransitionRequest(ctx context.Context, request ApproveTransitionRequest) (*ApproveTransitionRequestResponse, error)

	// Posts a comment on a model version. A comment can be submitted either by a
	// user or programmatically to display relevant information about the model. For
	// example, test results or deployment errors.
	CreateComment(ctx context.Context, request CreateComment) (*CreateCommentResponse, error)

	// Creates a new registered model with the name specified in the request body.
	// Throws `RESOURCE_ALREADY_EXISTS` if a registered model with the given name
	// exists.
	CreateModel(ctx context.Context, request CreateModelRequest) (*CreateModelResponse, error)

	// Creates a model version.
	CreateModelVersion(ctx context.Context, request CreateModelVersionRequest) (*CreateModelVersionResponse, error)

	// Creates a model version stage transition request.
	CreateTransitionRequest(ctx context.Context, request CreateTransitionRequest) (*CreateTransitionRequestResponse, error)

	// **NOTE:** This endpoint is in Public Preview. Creates a registry webhook.
	CreateWebhook(ctx context.Context, request CreateRegistryWebhook) (*CreateWebhookResponse, error)

	// Deletes a comment on a model version.
	DeleteComment(ctx context.Context, request DeleteCommentRequest) error

	// Deletes a registered model.
	DeleteModel(ctx context.Context, request DeleteModelRequest) error

	// Deletes the tag for a registered model.
	DeleteModelTag(ctx context.Context, request DeleteModelTagRequest) error

	// Deletes a model version.
	DeleteModelVersion(ctx context.Context, request DeleteModelVersionRequest) error

	// Deletes a model version tag.
	DeleteModelVersionTag(ctx context.Context, request DeleteModelVersionTagRequest) error

	// Cancels a model version stage transition request.
	DeleteTransitionRequest(ctx context.Context, request DeleteTransitionRequestRequest) (*DeleteTransitionRequestResponse, error)

	// **NOTE:** This endpoint is in Public Preview. Deletes a registry webhook.
	DeleteWebhook(ctx context.Context, request DeleteWebhookRequest) error

	// Gets the latest version of a registered model.
	//
	// This method is generated by Databricks SDK Code Generator.
	GetLatestVersions(ctx context.Context, request GetLatestVersionsRequest) listing.Iterator[ModelVersion]

	// Gets the latest version of a registered model.
	//
	// This method is generated by Databricks SDK Code Generator.
	GetLatestVersionsAll(ctx context.Context, request GetLatestVersionsRequest) ([]ModelVersion, error)

	// Get the details of a model. This is a Databricks workspace version of the
	// [MLflow endpoint] that also returns the model's Databricks workspace ID and
	// the permission level of the requesting user on the model.
	//
	// [MLflow endpoint]: https://www.mlflow.org/docs/latest/rest-api.html#get-registeredmodel
	GetModel(ctx context.Context, request GetModelRequest) (*GetModelResponse, error)

	// Get a model version.
	GetModelVersion(ctx context.Context, request GetModelVersionRequest) (*GetModelVersionResponse, error)

	// Gets a URI to download the model version.
	GetModelVersionDownloadUri(ctx context.Context, request GetModelVersionDownloadUriRequest) (*GetModelVersionDownloadUriResponse, error)

	// Gets the permission levels that a user can have on an object.
	GetPermissionLevels(ctx context.Context, request GetRegisteredModelPermissionLevelsRequest) (*GetRegisteredModelPermissionLevelsResponse, error)

	// Gets the permission levels that a user can have on an object.
	GetPermissionLevelsByRegisteredModelId(ctx context.Context, registeredModelId string) (*GetRegisteredModelPermissionLevelsResponse, error)

	// Gets the permissions of a registered model. Registered models can inherit
	// permissions from their root object.
	GetPermissions(ctx context.Context, request GetRegisteredModelPermissionsRequest) (*RegisteredModelPermissions, error)

	// Gets the permissions of a registered model. Registered models can inherit
	// permissions from their root object.
	GetPermissionsByRegisteredModelId(ctx context.Context, registeredModelId string) (*RegisteredModelPermissions, error)

	// Lists all available registered models, up to the limit specified in
	// __max_results__.
	//
	// This method is generated by Databricks SDK Code Generator.
	ListModels(ctx context.Context, request ListModelsRequest) listing.Iterator[Model]

	// Lists all available registered models, up to the limit specified in
	// __max_results__.
	//
	// This method is generated by Databricks SDK Code Generator.
	ListModelsAll(ctx context.Context, request ListModelsRequest) ([]Model, error)

	// Gets a list of all open stage transition requests for the model version.
	//
	// This method is generated by Databricks SDK Code Generator.
	ListTransitionRequests(ctx context.Context, request ListTransitionRequestsRequest) listing.Iterator[Activity]

	// Gets a list of all open stage transition requests for the model version.
	//
	// This method is generated by Databricks SDK Code Generator.
	ListTransitionRequestsAll(ctx context.Context, request ListTransitionRequestsRequest) ([]Activity, error)

	// **NOTE:** This endpoint is in Public Preview. Lists all registry webhooks.
	//
	// This method is generated by Databricks SDK Code Generator.
	ListWebhooks(ctx context.Context, request ListWebhooksRequest) listing.Iterator[RegistryWebhook]

	// **NOTE:** This endpoint is in Public Preview. Lists all registry webhooks.
	//
	// This method is generated by Databricks SDK Code Generator.
	ListWebhooksAll(ctx context.Context, request ListWebhooksRequest) ([]RegistryWebhook, error)

	// Rejects a model version stage transition request.
	RejectTransitionRequest(ctx context.Context, request RejectTransitionRequest) (*RejectTransitionRequestResponse, error)

	// Renames a registered model.
	RenameModel(ctx context.Context, request RenameModelRequest) (*RenameModelResponse, error)

	// Searches for specific model versions based on the supplied __filter__.
	//
	// This method is generated by Databricks SDK Code Generator.
	SearchModelVersions(ctx context.Context, request SearchModelVersionsRequest) listing.Iterator[ModelVersion]

	// Searches for specific model versions based on the supplied __filter__.
	//
	// This method is generated by Databricks SDK Code Generator.
	SearchModelVersionsAll(ctx context.Context, request SearchModelVersionsRequest) ([]ModelVersion, error)

	// Search for registered models based on the specified __filter__.
	//
	// This method is generated by Databricks SDK Code Generator.
	SearchModels(ctx context.Context, request SearchModelsRequest) listing.Iterator[Model]

	// Search for registered models based on the specified __filter__.
	//
	// This method is generated by Databricks SDK Code Generator.
	SearchModelsAll(ctx context.Context, request SearchModelsRequest) ([]Model, error)

	// Sets a tag on a registered model.
	SetModelTag(ctx context.Context, request SetModelTagRequest) error

	// Sets a model version tag.
	SetModelVersionTag(ctx context.Context, request SetModelVersionTagRequest) error

	// Sets permissions on an object, replacing existing permissions if they exist.
	// Deletes all direct permissions if none are specified. Objects can inherit
	// permissions from their root object.
	SetPermissions(ctx context.Context, request RegisteredModelPermissionsRequest) (*RegisteredModelPermissions, error)

	// **NOTE:** This endpoint is in Public Preview. Tests a registry webhook.
	TestRegistryWebhook(ctx context.Context, request TestRegistryWebhookRequest) (*TestRegistryWebhookResponse, error)

	// Transition a model version's stage. This is a Databricks workspace version of
	// the [MLflow endpoint] that also accepts a comment associated with the
	// transition to be recorded.
	//
	// [MLflow endpoint]: https://www.mlflow.org/docs/latest/rest-api.html#transition-modelversion-stage
	TransitionStage(ctx context.Context, request TransitionModelVersionStageDatabricks) (*TransitionStageResponse, error)

	// Post an edit to a comment on a model version.
	UpdateComment(ctx context.Context, request UpdateComment) (*UpdateCommentResponse, error)

	// Updates a registered model.
	UpdateModel(ctx context.Context, request UpdateModelRequest) (*UpdateModelResponse, error)

	// Updates the description of a model version.
	UpdateModelVersion(ctx context.Context, request UpdateModelVersionRequest) (*UpdateModelVersionResponse, error)

	// Updates the permissions on a registered model. Registered models can inherit
	// permissions from their root object.
	UpdatePermissions(ctx context.Context, request RegisteredModelPermissionsRequest) (*RegisteredModelPermissions, error)

	// **NOTE:** This endpoint is in Public Preview. Updates a registry webhook.
	UpdateWebhook(ctx context.Context, request UpdateRegistryWebhook) (*UpdateWebhookResponse, error)
}

func NewModelRegistry(client *client.DatabricksClient) *ModelRegistryAPI {
	return &ModelRegistryAPI{
		modelRegistryImpl: modelRegistryImpl{
			client: client,
		},
	}
}

// Note: This API reference documents APIs for the Workspace Model Registry.
// Databricks recommends using [Models in Unity
// Catalog](/api/workspace/registeredmodels) instead. Models in Unity Catalog
// provides centralized model governance, cross-workspace access, lineage, and
// deployment. Workspace Model Registry will be deprecated in the future.
//
// The Workspace Model Registry is a centralized model repository and a UI and
// set of APIs that enable you to manage the full lifecycle of MLflow Models.
type ModelRegistryAPI struct {
	modelRegistryImpl
}

// Gets the permission levels that a user can have on an object.
func (a *ModelRegistryAPI) GetPermissionLevelsByRegisteredModelId(ctx context.Context, registeredModelId string) (*GetRegisteredModelPermissionLevelsResponse, error) {
	return a.modelRegistryImpl.GetPermissionLevels(ctx, GetRegisteredModelPermissionLevelsRequest{
		RegisteredModelId: registeredModelId,
	})
}

// Gets the permissions of a registered model. Registered models can inherit
// permissions from their root object.
func (a *ModelRegistryAPI) GetPermissionsByRegisteredModelId(ctx context.Context, registeredModelId string) (*RegisteredModelPermissions, error) {
	return a.modelRegistryImpl.GetPermissions(ctx, GetRegisteredModelPermissionsRequest{
		RegisteredModelId: registeredModelId,
	})
}
