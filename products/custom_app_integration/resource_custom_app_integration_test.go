package custom_app_integration

import (
	"testing"
	"time"

	sdktime "github.com/databricks/databricks-sdk-go/common/types/time"
	"github.com/databricks/databricks-sdk-go/experimental/mocks"
	"github.com/databricks/databricks-sdk-go/service/oauth2"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/databricks/terraform-provider-databricks/qa"
)

func TestResourceCustomAppIntegrationCreate(t *testing.T) {
	qa.ResourceFixture{
		MockAccountClientFunc: func(a *mocks.MockAccountClient) {
			api := a.GetMockCustomAppIntegrationAPI().EXPECT()
			api.Create(mock.Anything, oauth2.CreateCustomAppIntegration{
				Name: "custom_integration_name",
				RedirectUrls: []string{
					"https://example.com",
				},
				Scopes: []string{
					"all",
				},
				TokenAccessPolicy: &oauth2.TokenAccessPolicy{
					AccessTokenTtlInMinutes:  60,
					RefreshTokenTtlInMinutes: 30,
				},
			}).Return(&oauth2.CreateCustomAppIntegrationOutput{
				ClientId:               "client_id",
				ClientSecret:           "client_secret",
				IntegrationId:          "integration_id",
				PrincipalId:            1234,
				ClientSecretExpireTime: sdktime.New(time.Date(2028, 12, 8, 19, 51, 24, 313000000, time.UTC)),
			}, nil)
			api.GetByIntegrationId(mock.Anything, "integration_id").Return(
				&oauth2.GetCustomAppIntegrationOutput{
					Name: "custom_integration_name",
					RedirectUrls: []string{
						"https://example.com",
					},
					Scopes: []string{
						"all",
					},
					TokenAccessPolicy: &oauth2.TokenAccessPolicy{
						AccessTokenTtlInMinutes:  60,
						RefreshTokenTtlInMinutes: 30,
					},
					ClientId:      "client_id",
					IntegrationId: "integration_id",
					PrincipalId:   1234,
				}, nil,
			)
		},
		Create:    true,
		AccountID: "account_id",
		Host:      "https://accounts.cloud.databricks.com",
		HCL: `
		name = "custom_integration_name"
		redirect_urls = ["https://example.com"]
		scopes = ["all"]
		token_access_policy {
			access_token_ttl_in_minutes = 60
			refresh_token_ttl_in_minutes = 30
		}`,
		Resource: ResourceCustomAppIntegration(),
	}.ApplyAndExpectData(t, map[string]any{
		"name":                      "custom_integration_name",
		"integration_id":            "integration_id",
		"client_id":                 "client_id",
		"client_secret":             "client_secret",
		"principal_id":              1234,
		"client_secret_expire_time": "2028-12-08T19:51:24Z",
	})
}

func TestResourceCustomAppIntegrationRead(t *testing.T) {
	qa.ResourceFixture{
		MockAccountClientFunc: func(a *mocks.MockAccountClient) {
			a.GetMockCustomAppIntegrationAPI().EXPECT().GetByIntegrationId(mock.Anything, "integration_id").Return(
				&oauth2.GetCustomAppIntegrationOutput{
					Name: "custom_integration_name",
					RedirectUrls: []string{
						"https://example.com",
					},
					Scopes: []string{
						"all",
					},
					TokenAccessPolicy: &oauth2.TokenAccessPolicy{
						AccessTokenTtlInMinutes:  60,
						RefreshTokenTtlInMinutes: 30,
					},
					ClientId:      "client_id",
					IntegrationId: "integration_id",
					PrincipalId:   1234,
				}, nil,
			)
		},
		Resource:  ResourceCustomAppIntegration(),
		Read:      true,
		New:       true,
		AccountID: "account_id",
		Host:      "https://accounts.cloud.databricks.com",
		ID:        "integration_id",
	}.ApplyAndExpectData(t, map[string]any{
		"name":           "custom_integration_name",
		"integration_id": "integration_id",
		"client_id":      "client_id",
		"principal_id":   1234,
	})
}

func TestResourceCustomAppIntegrationPrincipalIdIsReadOnly(t *testing.T) {
	s := ResourceCustomAppIntegration().Schema
	for _, k := range []string{"principal_id", "client_secret_expire_time"} {
		assert.True(t, s[k].Computed, k)
		assert.False(t, s[k].Optional, k)
	}
}

func TestResourceCustomAppIntegrationNoDiffOnComputedPrincipal(t *testing.T) {
	qa.ResourceFixture{
		Resource: ResourceCustomAppIntegration(),
		HCL: `
		name = "custom_integration_name"
		redirect_urls = ["https://example.com"]
		scopes = ["all"]`,
		InstanceState: map[string]string{
			"name":                      "custom_integration_name",
			"integration_id":            "integration_id",
			"client_id":                 "client_id",
			"principal_id":              "1234",
			"client_secret":             "client_secret",
			"client_secret_expire_time": "2028-12-08T19:51:24Z",
			"confidential":              "false",
			"create_time":               "2026-12-09T19:51:24Z",
			"created_by":                "1",
			"creator_username":          "creator",
			"scopes.#":                  "1",
			"scopes.0":                  "all",
			"redirect_urls.#":           "1",
			"redirect_urls.0":           "https://example.com",
		},
		ID:           "integration_id",
		ExpectedDiff: map[string]*terraform.ResourceAttrDiff{},
	}.ApplyNoError(t)
}

func TestResourceCustomAppIntegrationPrincipalIdUnknownOnCreatePlan(t *testing.T) {
	qa.ResourceFixture{
		Resource: ResourceCustomAppIntegration(),
		HCL: `
		name = "custom_integration_name"
		redirect_urls = ["https://example.com"]
		scopes = ["all"]`,
		ExpectedDiff: map[string]*terraform.ResourceAttrDiff{
			"client_id":                 {NewComputed: true},
			"client_secret":             {NewComputed: true, Sensitive: true},
			"client_secret_expire_time": {NewComputed: true},
			"create_time":               {NewComputed: true},
			"created_by":                {NewComputed: true},
			"creator_username":          {NewComputed: true},
			"integration_id":            {NewComputed: true},
			"name":                      {Old: "", New: "custom_integration_name", RequiresNew: true},
			"principal_id":              {NewComputed: true},
			"redirect_urls.#":           {Old: "", New: "1"},
			"redirect_urls.0":           {Old: "", New: "https://example.com"},
			"scopes.#":                  {Old: "", New: "1"},
			"scopes.0":                  {Old: "", New: "all"},
		},
	}.ApplyNoError(t)
}

func TestResourceCustomAppIntegrationUpdate(t *testing.T) {
	qa.ResourceFixture{
		MockAccountClientFunc: func(a *mocks.MockAccountClient) {
			api := a.GetMockCustomAppIntegrationAPI().EXPECT()
			api.Update(mock.Anything, oauth2.UpdateCustomAppIntegration{
				IntegrationId: "integration_id",
				RedirectUrls: []string{
					"https://example.com",
				},
				Scopes: []string{
					"all",
				},
				TokenAccessPolicy: &oauth2.TokenAccessPolicy{
					AccessTokenTtlInMinutes:  30,
					RefreshTokenTtlInMinutes: 30,
				},
			}).Return(nil)
			api.GetByIntegrationId(mock.Anything, "integration_id").Return(
				&oauth2.GetCustomAppIntegrationOutput{
					Name: "custom_integration_name",
					RedirectUrls: []string{
						"https://example.com",
					},
					Scopes: []string{
						"all",
					},
					TokenAccessPolicy: &oauth2.TokenAccessPolicy{
						AccessTokenTtlInMinutes:  30,
						RefreshTokenTtlInMinutes: 30,
					},
					ClientId:      "client_id",
					IntegrationId: "integration_id",
				}, nil,
			)
		},
		Resource: ResourceCustomAppIntegration(),
		Update:   true,
		HCL: `
		name = "custom_integration_name"
		redirect_urls = ["https://example.com"]
		scopes = ["all"]
		token_access_policy {
			access_token_ttl_in_minutes = 30
			refresh_token_ttl_in_minutes = 30
		}`,
		InstanceState: map[string]string{
			"name":            "custom_integration_name",
			"integration_id":  "integration_id",
			"client_id":       "client_id",
			"scopes.#":        "1",
			"scopes.0":        "all",
			"redirect_urls.#": "1",
			"redirect_urls.0": "https://example.com",
			"token_access_policy.access_token_ttl_in_minutes":  "30",
			"token_access_policy.refresh_token_ttl_in_minutes": "30",
		},
		AccountID: "account_id",
		Host:      "https://accounts.cloud.databricks.com",
		ID:        "integration_id",
	}.ApplyAndExpectData(t, map[string]any{
		"name": "custom_integration_name",
		"token_access_policy.0.access_token_ttl_in_minutes": 30,
	})
}

func TestResourceCustomAppIntegrationDelete(t *testing.T) {
	qa.ResourceFixture{
		MockAccountClientFunc: func(a *mocks.MockAccountClient) {
			a.GetMockCustomAppIntegrationAPI().EXPECT().DeleteByIntegrationId(mock.Anything, "integration_id").Return(nil)
		},
		Resource:  ResourceCustomAppIntegration(),
		AccountID: "account_id",
		Host:      "https://accounts.cloud.databricks.com",
		Delete:    true,
		ID:        "integration_id",
	}.ApplyAndExpectData(t, nil)
}
