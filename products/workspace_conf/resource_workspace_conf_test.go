package workspace_conf

import (
	"net/http"
	"testing"

	"github.com/databricks/databricks-sdk-go/apierr"
	"github.com/databricks/databricks-sdk-go/experimental/mocks"
	"github.com/databricks/databricks-sdk-go/service/settings"
	"github.com/databricks/terraform-provider-databricks/qa"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestWorkspaceConfCreate(t *testing.T) {
	d, err := qa.ResourceFixture{
		Fixtures: []qa.HTTPFixture{
			{
				Method:   http.MethodPatch,
				Resource: "/api/2.0/workspace-conf",
				ExpectedRequest: map[string]string{
					"enableIpAccessLists": "true",
				},
			},
			{
				Method:   http.MethodGet,
				Resource: "/api/2.0/workspace-conf?keys=enableIpAccessLists",
				Response: map[string]any{
					"enableIpAccessLists": "true",
				},
			},
		},
		Resource: ResourceWorkspaceConf(),
		HCL: `custom_config {
			enableIpAccessLists = "true"
		}`,
		Create: true,
	}.Apply(t)
	assert.NoError(t, err)
	assert.Equal(t, "_", d.Id())
	assert.Equal(t, "true", d.Get("custom_config.enableIpAccessLists"))
}

func TestWorkspaceConfCreate_Error(t *testing.T) {
	d, err := qa.ResourceFixture{
		Fixtures: []qa.HTTPFixture{
			{
				Method:   http.MethodPatch,
				Resource: "/api/2.0/workspace-conf",
				ExpectedRequest: map[string]string{
					"enableIpAccessLists": "true",
				},
				Response: apierr.APIError{
					ErrorCode: "INVALID_REQUEST",
					Message:   "Internal error happened",
				},
				Status: 400,
			},
		},
		Resource: ResourceWorkspaceConf(),
		HCL: `custom_config {
			enableIpAccessLists = "true"
		}`,
		Create: true,
	}.Apply(t)
	qa.AssertErrorStartsWith(t, err, "Internal error happened")
	assert.Equal(t, "", d.Id(), "Id should be empty for error creates")
}

func TestWorkspaceConfUpdate(t *testing.T) {
	d, err := qa.ResourceFixture{
		MockWorkspaceClientFunc: func(w *mocks.MockWorkspaceClient) {
			api := w.GetMockWorkspaceConfAPI()
			api.EXPECT().SetStatus(mock.Anything, settings.WorkspaceConf{
				"enableIpAccessLists": "true",
				"enforceSomething":    "1",
				"enableSomething":     "false",
				"someProperty":        "",
			}).Return(nil).Once()
			response := map[string]string{"enableIpAccessLists": "true", "enforceSomething": "true"}
			api.EXPECT().GetStatus(mock.Anything, mock.MatchedBy(func(req settings.GetStatusRequest) bool {
				return req.Keys == "enableIpAccessLists,enforceSomething" || req.Keys == "enforceSomething,enableIpAccessLists"
			})).Return(&response, nil).Once()
		},
		Resource: ResourceWorkspaceConf(),
		InstanceState: map[string]string{
			"custom_config.enableSomething": "true",
			"custom_config.someProperty":    "thing",
		},
		HCL: `custom_config {
			enableIpAccessLists = "true"
			enforceSomething = true
		}`,
		Update: true,
		ID:     "_",
	}.Apply(t)
	assert.NoError(t, err)
	assert.Equal(t, "_", d.Id())
	assert.Equal(t, "true", d.Get("custom_config.enableIpAccessLists"))
}

func TestWorkspaceConfUpdate_Error(t *testing.T) {
	_, err := qa.ResourceFixture{
		Fixtures: []qa.HTTPFixture{
			{
				Method:   http.MethodPatch,
				Resource: "/api/2.0/workspace-conf",
				ExpectedRequest: map[string]string{
					"enableIpAccessLists": "true",
				},
				Response: apierr.APIError{
					ErrorCode: "INVALID_REQUEST",
					Message:   "Internal error happened",
				},
				Status: 400,
			},
		},
		Resource: ResourceWorkspaceConf(),
		HCL: `custom_config {
			enableIpAccessLists = "true"
		}`,
		Update: true,
		ID:     "_",
	}.Apply(t)
	qa.AssertErrorStartsWith(t, err, "Internal error happened")
}

func TestWorkspaceConfRead(t *testing.T) {
	d, err := qa.ResourceFixture{
		Fixtures: []qa.HTTPFixture{
			{
				Method:   http.MethodGet,
				Resource: "/api/2.0/workspace-conf?keys=enableIpAccessLists",
				Response: map[string]string{"enableIpAccessLists": "true"},
			},
		},
		Resource: ResourceWorkspaceConf(),
		HCL: `custom_config {
			enableIpAccessLists = "false"
		}`,
		Read: true,
		ID:   "_",
	}.Apply(t)
	assert.NoError(t, err)
	assert.Equal(t, "true", d.Get("custom_config.enableIpAccessLists"))
}

// Delete and key removal reset each key from the state Read stored, so the
// resets below run on that state rather than on the configured spelling. Key
// removal doesn't lowercase before parsing, so "TRue" in state would reset to "".
func TestWorkspaceConfResetUsesValueStoredByRead(t *testing.T) {
	d, err := qa.ResourceFixture{
		Fixtures: []qa.HTTPFixture{
			{
				Method:   http.MethodGet,
				Resource: "/api/2.0/workspace-conf?keys=enableFilesInWorkspace",
				Response: map[string]string{"enableFilesInWorkspace": "true"},
			},
		},
		Resource: ResourceWorkspaceConf(),
		HCL: `custom_config {
			enableFilesInWorkspace = "TRue"
		}`,
		Read: true,
		ID:   "_",
	}.Apply(t)
	require.NoError(t, err)
	require.Equal(t, "true", d.Get("custom_config.enableFilesInWorkspace"))
	storedState := d.State().Attributes
	storedConfig := map[string]any{"custom_config": d.Get("custom_config")}

	t.Run("delete", func(t *testing.T) {
		qa.ResourceFixture{
			Fixtures: []qa.HTTPFixture{
				{
					Method:   http.MethodPatch,
					Resource: "/api/2.0/workspace-conf",
					ExpectedRequest: map[string]string{
						"enableFilesInWorkspace": "false",
					},
				},
			},
			Resource:      ResourceWorkspaceConf(),
			InstanceState: storedState,
			State:         storedConfig,
			Delete:        true,
			ID:            "_",
		}.ApplyNoError(t)
	})

	t.Run("key removal", func(t *testing.T) {
		qa.ResourceFixture{
			Fixtures: []qa.HTTPFixture{
				{
					Method:   http.MethodPatch,
					Resource: "/api/2.0/workspace-conf",
					ExpectedRequest: map[string]string{
						"enableIpAccessLists":    "true",
						"enableFilesInWorkspace": "false",
					},
				},
				{
					Method:   http.MethodGet,
					Resource: "/api/2.0/workspace-conf?keys=enableIpAccessLists",
					Response: map[string]string{"enableIpAccessLists": "true"},
				},
			},
			Resource:      ResourceWorkspaceConf(),
			InstanceState: storedState,
			HCL: `custom_config {
				enableIpAccessLists = "true"
			}`,
			Update: true,
			ID:     "_",
		}.ApplyNoError(t)
	})
}

func TestWorkspaceConfRead_Error(t *testing.T) {
	d, err := qa.ResourceFixture{
		Fixtures: []qa.HTTPFixture{
			{
				Method:   http.MethodGet,
				Resource: "/api/2.0/workspace-conf?keys=enableIpAccessLists",
				Response: apierr.APIError{
					ErrorCode: "INVALID_REQUEST",
					Message:   "Internal error happened",
				},
				Status: 400,
			},
		},
		Resource: ResourceWorkspaceConf(),
		HCL: `custom_config {
			enableIpAccessLists = "false"
		}`,
		Read: true,
		ID:   "_",
	}.Apply(t)
	require.Error(t, err)
	qa.AssertErrorStartsWith(t, err, "Internal error happened")
	assert.Equal(t, "_", d.Id(), "Id should not be empty for error reads")
}

func TestWorkspaceConfDelete(t *testing.T) {
	d, err := qa.ResourceFixture{
		Fixtures: []qa.HTTPFixture{
			{
				Method:   http.MethodPatch,
				Resource: "/api/2.0/workspace-conf",
				ExpectedRequest: map[string]string{
					"enableFancyThing": "false",
				},
			},
			{
				Method:   http.MethodPatch,
				Resource: "/api/2.0/workspace-conf",
				ExpectedRequest: map[string]string{
					"enableSomething": "false",
				},
			},
			{
				Method:   http.MethodPatch,
				Resource: "/api/2.0/workspace-conf",
				ExpectedRequest: map[string]string{
					"enforceSomethingElse": "false",
				},
			},
			{
				Method:   http.MethodPatch,
				Resource: "/api/2.0/workspace-conf",
				ExpectedRequest: map[string]string{
					"someProperty": "",
				},
			},
		},
		HCL: `custom_config {
			enableSomething = true
			enforceSomethingElse = "true"
			enableFancyThing = "false"
			someProperty = "thing"
		}`,
		Resource: ResourceWorkspaceConf(),
		Delete:   true,
		ID:       "_",
	}.Apply(t)
	assert.NoError(t, err)
	assert.Equal(t, "_", d.Id())
}

func TestWorkspaceConfDelete_Error(t *testing.T) {
	d, err := qa.ResourceFixture{
		Fixtures: []qa.HTTPFixture{
			{
				Method:   http.MethodPatch,
				Resource: "/api/2.0/workspace-conf",
				Response: apierr.APIError{
					ErrorCode: "INVALID_REQUEST",
					Message:   "Internal error happened",
				},
				Status: 400,
			},
		},
		Resource: ResourceWorkspaceConf(),
		HCL: `custom_config {
			enableIpAccessLists = "true"
		}`,
		Delete: true,
		ID:     "_",
	}.Apply(t)
	require.Error(t, err)
	qa.AssertErrorStartsWith(t, err, "Internal error happened")
	assert.Equal(t, "_", d.Id())
}

func TestWorkspaceConfDelete_MixedCaseBooleanValue(t *testing.T) {
	qa.ResourceFixture{
		Fixtures: []qa.HTTPFixture{
			{
				Method:   http.MethodPatch,
				Resource: "/api/2.0/workspace-conf",
				ExpectedRequest: map[string]string{
					"enableIpAccessLists": "false",
				},
				Response: map[string]string{
					"enableIpAccessLists": "false",
				},
				Status: 200,
			},
		},
		Resource: ResourceWorkspaceConf(),
		Delete:   true,
		HCL: `custom_config {
			enableIpAccessLists = "TRue"
		}`,
		ID: "_",
	}.ApplyNoError(t)
}

func TestWorkspaceConfDelete_SomeValuesAreNotAllowed(t *testing.T) {
	qa.ResourceFixture{
		Fixtures: []qa.HTTPFixture{
			{
				Method:   http.MethodPatch,
				Resource: "/api/2.0/workspace-conf",
				ExpectedRequest: map[string]string{
					"enableGp3": "",
				},
				Response: apierr.APIError{
					ErrorCode: "INVALID_REQUEST",
					Message:   `Some values are not allowed: {"enableGp3":""}`,
				},
				Status: 400,
			},
			{
				Method:   http.MethodPatch,
				Resource: "/api/2.0/workspace-conf",
				ExpectedRequest: map[string]string{
					"enableTokens": "false",
				},
				Status: 200,
			},
		},
		Resource: ResourceWorkspaceConf(),
		Delete:   true,
		HCL: ` custom_config {
		    enableGp3 = ""
			enableTokens = "true"
		}`,
		ID: "_",
	}.ApplyNoError(t)
}

func TestWorkspaceConfUpdateOnInvalidConf(t *testing.T) {
	d, err := qa.ResourceFixture{
		Fixtures: []qa.HTTPFixture{
			{
				Method:   http.MethodPatch,
				Resource: "/api/2.0/workspace-conf",
				Status:   400,
				Response: apierr.APIError{
					ErrorCode: "INVALID_REQUEST",
					Message:   "some-invalid-conf is an invalid config key",
				},
				ExpectedRequest: map[string]string{
					"some-invalid-conf": "foo",
					"some-valid-conf":   "",
				},
			},
		},
		ID: "_",
		InstanceState: map[string]string{
			"custom_config.some-valid-conf": "bar",
		},
		Resource: ResourceWorkspaceConf(),
		HCL: `custom_config {
			some-invalid-conf = "foo"
		}`,
		Update: true,
	}.Apply(t)

	// Expect error returned during update
	assert.ErrorContains(t, err, "some-invalid-conf is an invalid config key")

	// Expect previous state of the resource to be preserved
	config := d.Get("custom_config")
	assert.Equal(t, map[string]any{
		"some-valid-conf": "bar",
	}, config)
}

func TestSafeGetStatus(t *testing.T) {
	type getStatusCall struct {
		keys string
		conf *map[string]string
		err  error
	}
	invalidKeyErr := &apierr.APIError{Message: `Invalid keys: ["invalidKey"]`}
	tests := []struct {
		name    string
		keys    []string
		calls   []getStatusCall
		want    map[string]string
		wantErr bool
	}{
		{
			name:  "valid keys",
			keys:  []string{"enableIpAccessLists"},
			calls: []getStatusCall{{keys: "enableIpAccessLists", conf: &map[string]string{"enableIpAccessLists": "true"}}},
			want:  map[string]string{"enableIpAccessLists": "true"},
		},
		{
			name: "invalid key is removed and the read is retried",
			keys: []string{"enableIpAccessLists", "invalidKey"},
			calls: []getStatusCall{
				{keys: "enableIpAccessLists,invalidKey", err: invalidKeyErr},
				{keys: "enableIpAccessLists", conf: &map[string]string{"enableIpAccessLists": "true"}},
			},
			want: map[string]string{"enableIpAccessLists": "true"},
		},
		{
			name:    "all keys are invalid",
			keys:    []string{"invalidKey"},
			calls:   []getStatusCall{{keys: "invalidKey", err: invalidKeyErr}},
			wantErr: true,
		},
		{
			name: "retry fails",
			keys: []string{"enableIpAccessLists", "invalidKey"},
			calls: []getStatusCall{
				{keys: "enableIpAccessLists,invalidKey", err: invalidKeyErr},
				{keys: "enableIpAccessLists", err: &apierr.APIError{StatusCode: 500, Message: "internal error"}},
			},
			wantErr: true,
		},
		{
			name:    "other API error",
			keys:    []string{"enableIpAccessLists"},
			calls:   []getStatusCall{{keys: "enableIpAccessLists", err: &apierr.APIError{StatusCode: 403, Message: "permission denied"}}},
			wantErr: true,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx := t.Context()
			w := mocks.NewMockWorkspaceClient(t)
			// The mock matches the context argument, so a call that does not
			// pass the caller's context is an unexpected call.
			for _, c := range tc.calls {
				w.GetMockWorkspaceConfAPI().EXPECT().
					GetStatus(ctx, settings.GetStatusRequest{Keys: c.keys}).
					Return(c.conf, c.err).
					Once()
			}

			got, err := SafeGetStatus(ctx, w.WorkspaceClient, tc.keys)

			if tc.wantErr {
				assert.Error(t, err, "SafeGetStatus(%q)", tc.keys)
				return
			}
			assert.NoError(t, err, "SafeGetStatus(%q)", tc.keys)
			assert.Equal(t, tc.want, got, "SafeGetStatus(%q)", tc.keys)
		})
	}
}
