package service_principal_secret

import (
	"testing"
	"time"

	"github.com/databricks/databricks-sdk-go/experimental/mocks"
	"github.com/databricks/databricks-sdk-go/service/oauth2"
	"github.com/databricks/terraform-provider-databricks/qa"
	"github.com/stretchr/testify/mock"
)

func TestServicePrincipalSecretCreate(t *testing.T) {
	expireTime := time.Now().Add(20 * time.Second).Format(time.RFC3339)
	currentTime := time.Now().Format(time.RFC3339)
	qa.ResourceFixture{
		MockAccountClientFunc: func(a *mocks.MockAccountClient) {
			e := a.GetMockServicePrincipalSecretsAPI().EXPECT()
			e.Create(mock.Anything, oauth2.CreateServicePrincipalSecretRequest{
				ServicePrincipalId: "123",
				Lifetime:           "20s",
			}).Return(&oauth2.CreateServicePrincipalSecretResponse{
				Secret:     "qwe",
				Id:         "003",
				Status:     "ACTIVE",
				ExpireTime: expireTime,
				CreateTime: currentTime,
				UpdateTime: currentTime,
				SecretHash: "abc",
			}, nil)
		},
		Resource:  ResourceServicePrincipalSecret(),
		Create:    true,
		AccountID: "xyz",
		Host:      "https://accounts.cloud.databricks.com",
		HCL: `
		service_principal_id = "123"
		lifetime  	  		 = "20s"
		`,
		New: true,
	}.ApplyAndExpectData(t, map[string]any{
		"secret":               "qwe",
		"status":               "ACTIVE",
		"service_principal_id": "123",
		"id":                   "003",
		"expire_time":          expireTime,
		"create_time":          currentTime,
		"update_time":          currentTime,
		"secret_hash":          "abc",
		"lifetime":             "20s",
	})
}

func TestServicePrincipalSecretDelete(t *testing.T) {
	qa.ResourceFixture{
		MockAccountClientFunc: func(a *mocks.MockAccountClient) {
			e := a.GetMockServicePrincipalSecretsAPI().EXPECT()
			e.Delete(mock.Anything, oauth2.DeleteServicePrincipalSecretRequest{
				ServicePrincipalId: "123",
				SecretId:           "003",
			}).Return(nil)
		},
		Resource:  ResourceServicePrincipalSecret(),
		ID:        "003",
		Delete:    true,
		AccountID: "xyz",
		Host:      "https://accounts.cloud.databricks.com",
		HCL: `
		service_principal_id = "123"
		`,
	}.ApplyNoError(t)
}

func TestServicePrincipalSecretRead(t *testing.T) {
	qa.ResourceFixture{
		MockAccountClientFunc: func(a *mocks.MockAccountClient) {
			e := a.GetMockServicePrincipalSecretsAPI().EXPECT()
			e.ListAll(mock.Anything, oauth2.ListServicePrincipalSecretsRequest{
				ServicePrincipalId: "123",
			}).Return([]oauth2.SecretInfo{
				{
					Id:         "003",
					SecretHash: "abc",
					Status:     "ACTIVE",
				},
			}, nil)
		},
		Resource:  ResourceServicePrincipalSecret(),
		ID:        "003",
		Read:      true,
		AccountID: "xyz",
		Host:      "https://accounts.cloud.databricks.com",
		HCL: `
		service_principal_id = "123"
		`,
	}.ApplyAndExpectData(t, map[string]any{
		"secret_hash": "abc",
		"status":      "ACTIVE",
	})
}

func TestServicePrincipalSecretReadRemoved(t *testing.T) {
	qa.ResourceFixture{
		MockAccountClientFunc: func(a *mocks.MockAccountClient) {
			e := a.GetMockServicePrincipalSecretsAPI().EXPECT()
			e.ListAll(mock.Anything, oauth2.ListServicePrincipalSecretsRequest{
				ServicePrincipalId: "123",
			}).Return([]oauth2.SecretInfo{
				{
					Id:         "004",
					SecretHash: "abc",
					Status:     "ACTIVE",
				},
			}, nil)
		},
		Resource:  ResourceServicePrincipalSecret(),
		ID:        "003",
		Read:      true,
		Removed:   true,
		AccountID: "xyz",
		Host:      "https://accounts.cloud.databricks.com",
		HCL: `
		service_principal_id = "123"
		`,
	}.ApplyNoError(t)
}

func TestServicePrincipalSecretReadWorkspace(t *testing.T) {
	qa.ResourceFixture{
		MockWorkspaceClientFunc: func(w *mocks.MockWorkspaceClient) {
			e := w.GetMockServicePrincipalSecretsProxyAPI().EXPECT()
			e.ListAll(mock.Anything, oauth2.ListServicePrincipalSecretsRequest{
				ServicePrincipalId: "123",
			}).Return([]oauth2.SecretInfo{
				{
					Id:         "003",
					SecretHash: "abc",
					Status:     "ACTIVE",
				},
			}, nil)
		},
		Resource: ResourceServicePrincipalSecret(),
		ID:       "003",
		Read:     true,
		HCL: `
		service_principal_id = "123"
		`,
	}.ApplyAndExpectData(t, map[string]any{
		"secret_hash": "abc",
		"status":      "ACTIVE",
	})
}

func TestServicePrincipalSecretReadRemovedWorkspace(t *testing.T) {
	qa.ResourceFixture{
		MockWorkspaceClientFunc: func(w *mocks.MockWorkspaceClient) {
			e := w.GetMockServicePrincipalSecretsProxyAPI().EXPECT()
			e.ListAll(mock.Anything, oauth2.ListServicePrincipalSecretsRequest{
				ServicePrincipalId: "123",
			}).Return([]oauth2.SecretInfo{
				{
					Id:         "004",
					SecretHash: "abc",
					Status:     "ACTIVE",
				},
			}, nil)
		},
		Resource: ResourceServicePrincipalSecret(),
		ID:       "003",
		Read:     true,
		Removed:  true,
		HCL: `
		service_principal_id = "123"
		`,
	}.ApplyNoError(t)
}

func TestServicePrincipalSecretCreateWorkspace(t *testing.T) {
	expireTime := time.Now().Add(30 * time.Second).Format(time.RFC3339)
	currentTime := time.Now().Format(time.RFC3339)
	qa.ResourceFixture{
		MockWorkspaceClientFunc: func(w *mocks.MockWorkspaceClient) {
			e := w.GetMockServicePrincipalSecretsProxyAPI().EXPECT()
			e.Create(mock.Anything, oauth2.CreateServicePrincipalSecretRequest{
				ServicePrincipalId: "123",
				Lifetime:           "30s",
			}).Return(&oauth2.CreateServicePrincipalSecretResponse{
				Secret:     "secret-value",
				Id:         "sp-secret-001",
				Status:     "ACTIVE",
				ExpireTime: expireTime,
				CreateTime: currentTime,
				UpdateTime: currentTime,
				SecretHash: "hash-001",
			}, nil)
		},
		Resource: ResourceServicePrincipalSecret(),
		Create:   true,
		HCL: `
		service_principal_id = "123"
		lifetime             = "30s"
		`,
		New: true,
	}.ApplyAndExpectData(t, map[string]any{
		"secret":               "secret-value",
		"status":               "ACTIVE",
		"service_principal_id": "123",
		"id":                   "sp-secret-001",
		"expire_time":          expireTime,
		"create_time":          currentTime,
		"update_time":          currentTime,
		"secret_hash":          "hash-001",
		"lifetime":             "30s",
	})
}

func TestServicePrincipalSecretDeleteWorkspace(t *testing.T) {
	qa.ResourceFixture{
		MockWorkspaceClientFunc: func(w *mocks.MockWorkspaceClient) {
			e := w.GetMockServicePrincipalSecretsProxyAPI().EXPECT()
			e.Delete(mock.Anything, oauth2.DeleteServicePrincipalSecretRequest{
				SecretId:           "sp-secret-001",
				ServicePrincipalId: "123",
			}).Return(nil)
		},
		Resource: ResourceServicePrincipalSecret(),
		ID:       "sp-secret-001",
		Delete:   true,
		HCL: `
		service_principal_id = "123"
		`,
	}.ApplyNoError(t)
}
