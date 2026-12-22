package global_init_script

import (
	"encoding/base64"
	"errors"
	"strings"
	"testing"

	"github.com/databricks/databricks-sdk-go/apierr"
	"github.com/databricks/databricks-sdk-go/experimental/mocks"
	"github.com/databricks/databricks-sdk-go/service/compute"
	"github.com/databricks/terraform-provider-databricks/qa"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestResourceGlobalInitScriptRead(t *testing.T) {
	scriptID := "1234"
	qa.ResourceFixture{
		MockWorkspaceClientFunc: func(w *mocks.MockWorkspaceClient) {
			w.GetMockGlobalInitScriptsAPI().EXPECT().
				GetByScriptId(mock.Anything, scriptID).
				Return(&compute.GlobalInitScriptDetailsWithContent{
					ScriptId:  "1234",
					Name:      "Test",
					Position:  0,
					Enabled:   true,
					CreatedBy: "someuser@domain.com",
					CreatedAt: 1612520583493,
					UpdatedBy: "someuser@domain.com",
					UpdatedAt: 1612520583493,
					Script:    "ZWNobyBoZWxsbw==",
				}, nil)
		},
		Resource: ResourceGlobalInitScript(),
		Read:     true,
		New:      true,
		ID:       scriptID,
	}.ApplyAndExpectData(t, map[string]any{
		"id":       scriptID,
		"name":     "Test",
		"enabled":  true,
		"position": 0,
	})
}

func TestResourceGlobalInitScriptDelete(t *testing.T) {
	scriptID := "1234"
	qa.ResourceFixture{
		MockWorkspaceClientFunc: func(w *mocks.MockWorkspaceClient) {
			w.GetMockGlobalInitScriptsAPI().EXPECT().
				DeleteByScriptId(mock.Anything, scriptID).
				Return(nil)
		},
		Resource: ResourceGlobalInitScript(),
		Delete:   true,
		ID:       scriptID,
	}.ApplyAndExpectData(t, map[string]any{
		"id": scriptID,
	})
}

func TestResourceGlobalInitScriptRead_NotFound(t *testing.T) {
	qa.ResourceFixture{
		MockWorkspaceClientFunc: func(w *mocks.MockWorkspaceClient) {
			w.GetMockGlobalInitScriptsAPI().EXPECT().
				GetByScriptId(mock.Anything, "1234").
				Return(nil, apierr.ErrNotFound)
		},
		Resource: ResourceGlobalInitScript(),
		Read:     true,
		Removed:  true,
		ID:       "1234",
	}.ApplyNoError(t)
}

func TestResourceGlobalInitScriptCreate(t *testing.T) {
	qa.ResourceFixture{
		MockWorkspaceClientFunc: func(w *mocks.MockWorkspaceClient) {
			scriptsAPI := w.GetMockGlobalInitScriptsAPI().EXPECT()
			scriptsAPI.Create(mock.Anything, compute.GlobalInitScriptCreateRequest{
				Name:   "test",
				Script: "ZWNobyBoZWxsbw==",
			}).Return(&compute.CreateResponse{
				ScriptId: "1234",
			}, nil)

			scriptsAPI.GetByScriptId(mock.Anything, "1234").
				Return(&compute.GlobalInitScriptDetailsWithContent{
					ScriptId: "1234",
					Script:   "ZWNobyBoZWxsbw==",
					Name:     "test",
					Position: 0,
				}, nil)
		},
		Create:   true,
		Resource: ResourceGlobalInitScript(),
		State: map[string]any{
			"name":           "test",
			"content_base64": "ZWNobyBoZWxsbw==",
		},
	}.ApplyAndExpectData(t, map[string]any{
		"id":             "1234",
		"name":           "test",
		"content_base64": "ZWNobyBoZWxsbw==",
		"position":       0,
	})
}

func TestResourceGlobalInitScriptCreateSendsConfiguredZeroPosition(t *testing.T) {
	for _, tc := range []struct {
		name    string
		config  map[string]any
		request compute.GlobalInitScriptCreateRequest
		// remotePosition is where the API puts the script: it appends one whose position is omitted.
		remotePosition int
	}{
		{
			name: "position = 0 is force-sent",
			config: map[string]any{
				"name":           "test",
				"content_base64": "ZWNobyBoZWxsbw==",
				"position":       0,
			},
			request: compute.GlobalInitScriptCreateRequest{
				Name:            "test",
				Script:          "ZWNobyBoZWxsbw==",
				Position:        0,
				ForceSendFields: []string{"Position"},
			},
			remotePosition: 0,
		},
		{
			name: "unconfigured position is not force-sent",
			config: map[string]any{
				"name":           "test",
				"content_base64": "ZWNobyBoZWxsbw==",
			},
			request: compute.GlobalInitScriptCreateRequest{
				Name:   "test",
				Script: "ZWNobyBoZWxsbw==",
			},
			remotePosition: 3,
		},
		{
			// The API creates a script disabled when `enabled` is omitted, so false needs no force-send.
			name: "enabled = false is not force-sent",
			config: map[string]any{
				"name":           "test",
				"content_base64": "ZWNobyBoZWxsbw==",
				"enabled":        false,
				"position":       2,
			},
			request: compute.GlobalInitScriptCreateRequest{
				Name:     "test",
				Script:   "ZWNobyBoZWxsbw==",
				Position: 2,
			},
			remotePosition: 2,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			qa.ResourceFixture{
				MockWorkspaceClientFunc: func(w *mocks.MockWorkspaceClient) {
					scriptsAPI := w.GetMockGlobalInitScriptsAPI().EXPECT()
					scriptsAPI.Create(mock.Anything, tc.request).Return(&compute.CreateResponse{
						ScriptId: "1234",
					}, nil)
					scriptsAPI.GetByScriptId(mock.Anything, "1234").
						Return(&compute.GlobalInitScriptDetailsWithContent{
							ScriptId: "1234",
							Name:     tc.request.Name,
							Script:   tc.request.Script,
							Position: tc.remotePosition,
						}, nil)
				},
				Create:   true,
				Resource: ResourceGlobalInitScript(),
				State:    tc.config,
			}.ApplyAndExpectData(t, map[string]any{
				"id":       "1234",
				"name":     tc.request.Name,
				"enabled":  false,
				"position": tc.remotePosition,
			})
		})
	}
}

func TestResourceGlobalInitScriptCreateBigPayload(t *testing.T) {
	_, err := qa.ResourceFixture{
		Resource: ResourceGlobalInitScript(),
		Create:   true,
		State: map[string]any{
			"name":           "test",
			"content_base64": base64.StdEncoding.EncodeToString([]byte(strings.Repeat("12", maxScriptSize))),
		},
	}.Apply(t)
	require.Error(t, err)
	assert.Equal(t, "size of the global init script (131072 bytes) exceeds maximal allowed (65536 bytes)", err.Error())
}

func TestResourceGlobalInitScriptUpdateBigPayload(t *testing.T) {
	_, err := qa.ResourceFixture{
		Resource: ResourceGlobalInitScript(),
		Update:   true,
		ID:       "1234",
		State: map[string]any{
			"name":           "test",
			"content_base64": base64.StdEncoding.EncodeToString([]byte(strings.Repeat("12", maxScriptSize))),
		},
	}.Apply(t)
	require.Error(t, err)
	assert.Equal(t, "size of the global init script (131072 bytes) exceeds maximal allowed (65536 bytes)", err.Error())
}

func TestResourceGlobalInitScriptUpdate(t *testing.T) {
	qa.ResourceFixture{
		MockWorkspaceClientFunc: func(w *mocks.MockWorkspaceClient) {
			scriptsAPI := w.GetMockGlobalInitScriptsAPI().EXPECT()
			scriptsAPI.Update(mock.Anything, compute.GlobalInitScriptUpdateRequest{
				ScriptId: "1234",
				Name:     "test",
				Position: 0,
				Script:   "ZWNobyBoZWxsbw==",
				// The configuration sets position = 0.
				ForceSendFields: []string{"Position"},
			}).Return(nil)

			scriptsAPI.GetByScriptId(mock.Anything, "1234").
				Return(&compute.GlobalInitScriptDetailsWithContent{
					ScriptId: "1234",
					Script:   "ZWNobyBoZWxsbw==",
					Position: 0,
					Name:     "test",
				}, nil)
		},
		Update:   true,
		ID:       "1234",
		Resource: ResourceGlobalInitScript(),
		State: map[string]any{
			"name":           "test",
			"content_base64": "ZWNobyBoZWxsbw==",
			"position":       0,
		},
	}.ApplyAndExpectData(t, map[string]any{
		"id":             "1234",
		"name":           "test",
		"content_base64": "ZWNobyBoZWxsbw==",
		"position":       0,
	})
}

func TestResourceGlobalInitScriptUpdateSendsConfiguredZeroValues(t *testing.T) {
	for _, tc := range []struct {
		name          string
		instanceState map[string]string
		config        map[string]any
		request       compute.GlobalInitScriptUpdateRequest
		// remoteEnabled is what the API returns after the update: it keeps its value when `enabled` is omitted.
		remoteEnabled bool
	}{
		{
			name: "enabled changes from true to false",
			instanceState: map[string]string{
				"name":           "test",
				"content_base64": "ZWNobyBoZWxsbw==",
				"enabled":        "true",
				"position":       "3",
			},
			config: map[string]any{
				"name":           "test",
				"content_base64": "ZWNobyBoZWxsbw==",
				"enabled":        false,
				"position":       3,
			},
			request: compute.GlobalInitScriptUpdateRequest{
				ScriptId:        "1234",
				Name:            "test",
				Script:          "ZWNobyBoZWxsbw==",
				Enabled:         false,
				Position:        3,
				ForceSendFields: []string{"Enabled"},
			},
			remoteEnabled: false,
		},
		{
			name: "position changes from 5 to 0",
			instanceState: map[string]string{
				"name":           "test",
				"content_base64": "ZWNobyBoZWxsbw==",
				"enabled":        "true",
				"position":       "5",
			},
			config: map[string]any{
				"name":           "test",
				"content_base64": "ZWNobyBoZWxsbw==",
				"enabled":        true,
				"position":       0,
			},
			request: compute.GlobalInitScriptUpdateRequest{
				ScriptId:        "1234",
				Name:            "test",
				Script:          "ZWNobyBoZWxsbw==",
				Enabled:         true,
				Position:        0,
				ForceSendFields: []string{"Position"},
			},
			remoteEnabled: true,
		},
		{
			// Known limitation: removing `enabled = true` doesn't send false, so the API keeps the script enabled
			// and the plan shows the change again. This keeps scripts enabled outside Terraform as they are.
			name: "removed enabled is not force-sent",
			instanceState: map[string]string{
				"name":           "test",
				"content_base64": "ZWNobyBoZWxsbw==",
				"enabled":        "true",
				"position":       "3",
			},
			config: map[string]any{
				"name":           "test",
				"content_base64": "ZWNobyBoZWxsbw==",
				"position":       3,
			},
			request: compute.GlobalInitScriptUpdateRequest{
				ScriptId: "1234",
				Name:     "test",
				Script:   "ZWNobyBoZWxsbw==",
				Enabled:  false,
				Position: 3,
			},
			remoteEnabled: true,
		},
		{
			name: "unconfigured enabled and position are not force-sent",
			instanceState: map[string]string{
				"name":           "old",
				"content_base64": "ZWNobyBoZWxsbw==",
				"enabled":        "false",
				"position":       "0",
			},
			config: map[string]any{
				"name":           "test",
				"content_base64": "ZWNobyBoZWxsbw==",
			},
			request: compute.GlobalInitScriptUpdateRequest{
				ScriptId: "1234",
				Name:     "test",
				Script:   "ZWNobyBoZWxsbw==",
			},
			remoteEnabled: false,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			qa.ResourceFixture{
				MockWorkspaceClientFunc: func(w *mocks.MockWorkspaceClient) {
					scriptsAPI := w.GetMockGlobalInitScriptsAPI().EXPECT()
					scriptsAPI.Update(mock.Anything, tc.request).Return(nil)
					scriptsAPI.GetByScriptId(mock.Anything, "1234").
						Return(&compute.GlobalInitScriptDetailsWithContent{
							ScriptId: "1234",
							Name:     tc.request.Name,
							Script:   tc.request.Script,
							Enabled:  tc.remoteEnabled,
							Position: tc.request.Position,
						}, nil)
				},
				Update:        true,
				ID:            "1234",
				Resource:      ResourceGlobalInitScript(),
				InstanceState: tc.instanceState,
				State:         tc.config,
			}.ApplyAndExpectData(t, map[string]any{
				"id":       "1234",
				"name":     tc.request.Name,
				"enabled":  tc.remoteEnabled,
				"position": tc.request.Position,
			})
		})
	}
}

func TestResourceGlobalInitScriptReadError(t *testing.T) {
	d, err := qa.ResourceFixture{
		MockWorkspaceClientFunc: func(w *mocks.MockWorkspaceClient) {
			w.GetMockGlobalInitScriptsAPI().EXPECT().
				GetByScriptId(mock.Anything, "1234").
				Return(nil, errors.New("internal server error"))
		},
		Resource: ResourceGlobalInitScript(),
		Read:     true,
		ID:       "1234",
	}.Apply(t)
	assert.Error(t, err)
	assert.Equal(t, "internal server error", err.Error())
	assert.Equal(t, "1234", d.Id())
}

func TestResourceGlobalInitScriptCreateError(t *testing.T) {
	d, err := qa.ResourceFixture{
		MockWorkspaceClientFunc: func(w *mocks.MockWorkspaceClient) {
			scriptsAPI := w.GetMockGlobalInitScriptsAPI().EXPECT()
			scriptsAPI.Create(mock.Anything, compute.GlobalInitScriptCreateRequest{
				Name:   "test",
				Script: "ZWNobyBoZWxsbw==",
			}).Return(nil, errors.New("creation failed"))
		},
		Create:   true,
		Resource: ResourceGlobalInitScript(),
		State: map[string]any{
			"name":           "test",
			"content_base64": "ZWNobyBoZWxsbw==",
		},
	}.Apply(t)
	assert.Error(t, err)
	assert.Equal(t, "creation failed", err.Error())
	assert.Equal(t, "", d.Id())
}

func TestResourceGlobalInitScriptUpdateError(t *testing.T) {
	d, err := qa.ResourceFixture{
		MockWorkspaceClientFunc: func(w *mocks.MockWorkspaceClient) {
			scriptsAPI := w.GetMockGlobalInitScriptsAPI().EXPECT()
			scriptsAPI.Update(mock.Anything, compute.GlobalInitScriptUpdateRequest{
				ScriptId: "1234",
				Name:     "test",
				Position: 0,
				Script:   "ZWNobyBoZWxsbw==",
				// The configuration sets position = 0.
				ForceSendFields: []string{"Position"},
			}).Return(errors.New("update failed"))
		},
		Update:   true,
		ID:       "1234",
		Resource: ResourceGlobalInitScript(),
		State: map[string]any{
			"name":           "test",
			"content_base64": "ZWNobyBoZWxsbw==",
			"position":       0,
		},
	}.Apply(t)
	assert.Error(t, err)
	assert.Equal(t, "update failed", err.Error())
	assert.Equal(t, "1234", d.Id())
}

func TestResourceGlobalInitScriptDeleteError(t *testing.T) {
	d, err := qa.ResourceFixture{
		MockWorkspaceClientFunc: func(w *mocks.MockWorkspaceClient) {
			w.GetMockGlobalInitScriptsAPI().EXPECT().
				DeleteByScriptId(mock.Anything, "1234").
				Return(errors.New("delete failed"))
		},
		Resource: ResourceGlobalInitScript(),
		Delete:   true,
		ID:       "1234",
	}.Apply(t)
	assert.Error(t, err)
	assert.Equal(t, "delete failed", err.Error())
	assert.Equal(t, "1234", d.Id())
}
