package mlflow

import (
	"github.com/databricks/databricks-sdk-go/service/ml"
	"github.com/databricks/sdk-go/modelregistry/v1"
)

func createRegisteredModelRequest(req ml.CreateModelRequest) modelregistry.CreateRegisteredModelRequest {
	out := modelregistry.CreateRegisteredModelRequest{
		Name:        new(req.Name),
		Description: nonEmptyString(req.Description),
	}
	for _, tag := range req.Tags {
		out.Tags = append(out.Tags, modelregistry.RegisteredModelTag{
			Key:   nonEmptyString(tag.Key),
			Value: nonEmptyString(tag.Value),
		})
	}
	return out
}

func updateRegisteredModelRequest(req ml.UpdateModelRequest) modelregistry.UpdateRegisteredModelRequest {
	return modelregistry.UpdateRegisteredModelRequest{
		Name:        new(req.Name),
		Description: nonEmptyString(req.Description),
	}
}

func nonEmptyString(s string) *string {
	if s == "" {
		return nil
	}
	return new(s)
}

func valueOrZero[T any](p *T) T {
	if p == nil {
		var zero T
		return zero
	}
	return *p
}

func classicModel(model *modelregistry.RegisteredModel) *ml.Model {
	if model == nil {
		return nil
	}
	return &ml.Model{
		Name:                 valueOrZero(model.Name),
		Description:          valueOrZero(model.Description),
		CreationTimestamp:    valueOrZero(model.CreationTimestamp),
		LastUpdatedTimestamp: valueOrZero(model.LastUpdatedTimestamp),
		UserId:               valueOrZero(model.UserId),
		Tags:                 classicTags(model.Tags),
		LatestVersions:       classicVersions(model.LatestVersions),
	}
}

func classicDatabricksModel(model *modelregistry.RegisteredModelDatabricks) *ml.ModelDatabricks {
	if model == nil {
		return nil
	}
	return &ml.ModelDatabricks{
		Name:                 valueOrZero(model.Name),
		Id:                   valueOrZero(model.Id),
		Description:          valueOrZero(model.Description),
		CreationTimestamp:    valueOrZero(model.CreationTimestamp),
		LastUpdatedTimestamp: valueOrZero(model.LastUpdatedTimestamp),
		UserId:               valueOrZero(model.UserId),
		PermissionLevel:      ml.PermissionLevel(model.PermissionLevel),
		Tags:                 classicTags(model.Tags),
		LatestVersions:       classicVersions(model.LatestVersions),
	}
}

func classicTags(tags []modelregistry.RegisteredModelTag) []ml.ModelTag {
	var out []ml.ModelTag
	for _, tag := range tags {
		out = append(out, ml.ModelTag{Key: valueOrZero(tag.Key), Value: valueOrZero(tag.Value)})
	}
	return out
}

func classicVersions(versions []modelregistry.ModelVersion) []ml.ModelVersion {
	var out []ml.ModelVersion
	for _, version := range versions {
		var tags []ml.ModelVersionTag
		for _, tag := range version.Tags {
			tags = append(tags, ml.ModelVersionTag{Key: valueOrZero(tag.Key), Value: valueOrZero(tag.Value)})
		}
		out = append(out, ml.ModelVersion{
			Name:                 valueOrZero(version.Name),
			Version:              valueOrZero(version.Version),
			CreationTimestamp:    valueOrZero(version.CreationTimestamp),
			LastUpdatedTimestamp: valueOrZero(version.LastUpdatedTimestamp),
			UserId:               valueOrZero(version.UserId),
			CurrentStage:         valueOrZero(version.CurrentStage),
			Description:          valueOrZero(version.Description),
			Source:               valueOrZero(version.Source),
			RunId:                valueOrZero(version.RunId),
			RunLink:              valueOrZero(version.RunLink),
			Status:               ml.ModelVersionStatus(version.Status),
			StatusMessage:        valueOrZero(version.StatusMessage),
			Tags:                 tags,
		})
	}
	return out
}
