package external_location

import (
	"testing"

	"github.com/databricks/databricks-sdk-go/experimental/mocks"
	"github.com/databricks/databricks-sdk-go/service/catalog"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/databricks/terraform-provider-databricks/qa"
)

type fakeFileEventsData struct {
	raw       cty.Value
	rawErr    bool
	effective any
}

func (f fakeFileEventsData) GetRawConfigAt(cty.Path) (cty.Value, diag.Diagnostics) {
	if f.rawErr {
		return cty.DynamicVal, diag.Diagnostics{{Severity: diag.Error, Summary: "no raw config"}}
	}
	return f.raw, nil
}

func (f fakeFileEventsData) GetChange(string) (any, any) {
	// Computed values may have an unknown (nil) new value during planning.
	return f.effective, nil
}

func TestFileEventsDisableRequested(t *testing.T) {
	cases := []struct {
		name string
		data fakeFileEventsData
		want bool
	}{
		{"explicit false while enabled", fakeFileEventsData{raw: cty.False, effective: true}, true},
		{"explicit false while disabled", fakeFileEventsData{raw: cty.False, effective: false}, false},
		{"explicit true while enabled", fakeFileEventsData{raw: cty.True, effective: true}, false},
		{"explicit true while disabled", fakeFileEventsData{raw: cty.True, effective: false}, false},
		{"unset while enabled", fakeFileEventsData{raw: cty.NullVal(cty.Bool), effective: true}, false},
		{"unknown while enabled", fakeFileEventsData{raw: cty.UnknownVal(cty.Bool), effective: true}, false},
		{"wrong type", fakeFileEventsData{raw: cty.StringVal("false"), effective: true}, false},
		{"raw config unavailable", fakeFileEventsData{rawErr: true, effective: true}, false},
		{"no prior effective state", fakeFileEventsData{raw: cty.False}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, fileEventsDisableRequested(tc.data))
		})
	}
}

func TestUpdateExternalLocationDefaultFileEvents(t *testing.T) {
	cases := []struct {
		name      string
		config    string
		effective string
		want      catalog.UpdateExternalLocation
	}{
		{
			name:      "explicit false is sent despite unchanged input",
			config:    "enable_file_events = false",
			effective: "true",
			want: catalog.UpdateExternalLocation{
				Name: "abc", Url: "s3://foo/bar", CredentialName: "bcd", Comment: "updated",
				EffectiveEnableFileEvents: true,
				ForceSendFields:           []string{"EnableFileEvents"},
			},
		},
		{
			name:      "unset respects server default during unrelated update",
			effective: "true",
			want: catalog.UpdateExternalLocation{
				Name: "abc", Url: "s3://foo/bar", CredentialName: "bcd", Comment: "updated",
				EffectiveEnableFileEvents: true,
			},
		},
		{
			name:      "already disabled needs no extra force-send",
			config:    "enable_file_events = false",
			effective: "false",
			want: catalog.UpdateExternalLocation{
				Name: "abc", Url: "s3://foo/bar", CredentialName: "bcd", Comment: "updated",
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			qa.ResourceFixture{
				MockWorkspaceClientFunc: func(w *mocks.MockWorkspaceClient) {
					e := w.GetMockExternalLocationsAPI().EXPECT()
					e.Update(mock.Anything, tc.want).Return(&catalog.ExternalLocationInfo{Name: "abc"}, nil)
					e.GetByName(mock.Anything, "abc").Return(&catalog.ExternalLocationInfo{
						Name: "abc", Url: "s3://foo/bar", CredentialName: "bcd", Comment: "updated",
					}, nil)
				},
				Resource: ResourceExternalLocation(),
				Update:   true,
				ID:       "abc",
				InstanceState: map[string]string{
					"name": "abc", "url": "s3://foo/bar", "credential_name": "bcd", "comment": "old",
					"enable_file_events": "false", "effective_enable_file_events": tc.effective,
				},
				HCL: `
				name = "abc"
				url = "s3://foo/bar"
				credential_name = "bcd"
				comment = "updated"
				` + tc.config,
			}.ApplyAndExpectData(t, map[string]any{"comment": "updated"})
		})
	}
}

// The file-events diff must still delegate workspace-routing changes to the namespace diff.
func TestExternalLocationUpdate_ProviderConfigRemovedUsesProviderWorkspace(t *testing.T) {
	qa.ResourceFixture{
		MockWorkspaceClientFunc: func(w *mocks.MockWorkspaceClient) {
			e := w.GetMockExternalLocationsAPI().EXPECT()
			e.Update(mock.Anything, mock.Anything).Return(&catalog.ExternalLocationInfo{Name: "testLocationName"}, nil)
			e.GetByName(mock.Anything, "testLocationName").Return(&catalog.ExternalLocationInfo{
				Name:        "testLocationName",
				MetastoreId: "abc",
				Url:         "s3://foo/bar", CredentialName: "bcd",
			}, nil)
		},
		Resource:            ResourceExternalLocation(),
		ProviderWorkspaceID: "222",
		Update:              true,
		ID:                  "testLocationName",
		InstanceState: map[string]string{
			"name": "testLocationName",
			"url":  "s3://foo/bar", "credential_name": "bcd",
			"enable_file_events":             "false",
			"effective_enable_file_events":   "true",
			"provider_config.#":              "1",
			"provider_config.0.workspace_id": "111",
		},
		HCL: `
		name            = "testLocationName"
		url = "s3://foo/bar"
		credential_name = "bcd"
		enable_file_events = false`,
	}.ApplyAndExpectData(t, map[string]any{
		"provider_config.0.workspace_id": "222",
	})
}
