package mlflow

import (
	"testing"

	"github.com/databricks/databricks-sdk-go/service/ml"
	"github.com/databricks/sdk-go/modelregistry/v1"
	"github.com/google/go-cmp/cmp"
)

func TestCreateRegisteredModelRequest(t *testing.T) {
	cases := []struct {
		name string
		in   ml.CreateModelRequest
		want modelregistry.CreateRegisteredModelRequest
	}{
		{
			name: "name and description",
			in:   ml.CreateModelRequest{Name: "model", Description: "description", Tags: []ml.ModelTag{{Key: "team", Value: "ml"}}},
			want: modelregistry.CreateRegisteredModelRequest{
				Name: new("model"), Description: new("description"),
				Tags: []modelregistry.RegisteredModelTag{{Key: new("team"), Value: new("ml")}},
			},
		},
		{
			name: "empty name and omitted description",
			in:   ml.CreateModelRequest{},
			want: modelregistry.CreateRegisteredModelRequest{Name: new("")},
		},
		{
			name: "empty tag fields",
			in:   ml.CreateModelRequest{Name: "model", Tags: []ml.ModelTag{{}, {Key: "key"}, {Value: "value"}}},
			want: modelregistry.CreateRegisteredModelRequest{
				Name: new("model"),
				Tags: []modelregistry.RegisteredModelTag{{}, {Key: new("key")}, {Value: new("value")}},
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if diff := cmp.Diff(tc.want, createRegisteredModelRequest(tc.in)); diff != "" {
				t.Errorf("createRegisteredModelRequest() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestUpdateRegisteredModelRequest(t *testing.T) {
	cases := []struct {
		name string
		in   ml.UpdateModelRequest
		want modelregistry.UpdateRegisteredModelRequest
	}{
		{name: "description set", in: ml.UpdateModelRequest{Name: "model", Description: "new"}, want: modelregistry.UpdateRegisteredModelRequest{Name: new("model"), Description: new("new")}},
		{name: "description cleared", in: ml.UpdateModelRequest{Name: "model"}, want: modelregistry.UpdateRegisteredModelRequest{Name: new("model")}},
		{name: "empty name", in: ml.UpdateModelRequest{}, want: modelregistry.UpdateRegisteredModelRequest{Name: new("")}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if diff := cmp.Diff(tc.want, updateRegisteredModelRequest(tc.in)); diff != "" {
				t.Errorf("updateRegisteredModelRequest() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestClassicDatabricksModel(t *testing.T) {
	cases := []struct {
		name string
		in   *modelregistry.RegisteredModelDatabricks
		want *ml.ModelDatabricks
	}{
		{name: "missing envelope"},
		{name: "empty fields", in: &modelregistry.RegisteredModelDatabricks{}, want: &ml.ModelDatabricks{}},
		{
			name: "all returned fields",
			in: &modelregistry.RegisteredModelDatabricks{
				Name: new("model"), Id: new("id"), Description: new("description"),
				CreationTimestamp: new(int64(1)), LastUpdatedTimestamp: new(int64(2)), UserId: new("user"),
				PermissionLevel: modelregistry.PermissionLevel("CAN_MANAGE"),
				Tags:            []modelregistry.RegisteredModelTag{{Key: new("key"), Value: new("value")}, {}},
				LatestVersions: []modelregistry.ModelVersion{{
					Name: new("model"), Version: new("3"), CreationTimestamp: new(int64(4)),
					LastUpdatedTimestamp: new(int64(5)), UserId: new("user"), CurrentStage: new("None"),
					Description: new("version description"), Source: new("source"), RunId: new("run"),
					RunLink: new("link"), Status: modelregistry.ModelVersionStatus("READY"), StatusMessage: new("ready"),
					Tags: []modelregistry.ModelVersionTag{{Key: new("k"), Value: new("v")}},
				}},
			},
			want: &ml.ModelDatabricks{
				Name: "model", Id: "id", Description: "description", CreationTimestamp: 1, LastUpdatedTimestamp: 2,
				UserId: "user", PermissionLevel: ml.PermissionLevel("CAN_MANAGE"),
				Tags: []ml.ModelTag{{Key: "key", Value: "value"}, {}},
				LatestVersions: []ml.ModelVersion{{
					Name: "model", Version: "3", CreationTimestamp: 4, LastUpdatedTimestamp: 5,
					UserId: "user", CurrentStage: "None", Description: "version description", Source: "source",
					RunId: "run", RunLink: "link", Status: ml.ModelVersionStatus("READY"), StatusMessage: "ready",
					Tags: []ml.ModelVersionTag{{Key: "k", Value: "v"}},
				}},
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if diff := cmp.Diff(tc.want, classicDatabricksModel(tc.in)); diff != "" {
				t.Errorf("classicDatabricksModel() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
