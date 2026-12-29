package uc

import (
	"github.com/databricks/databricks-sdk-go/service/catalog"
)

// ToCreateAccountsStorageCredential converts a workspace-level create request to the account-level request.
func ToCreateAccountsStorageCredential(create *catalog.CreateStorageCredential) *catalog.CreateAccountsStorageCredential {
	return &catalog.CreateAccountsStorageCredential{
		AwsIamRole:                  create.AwsIamRole,
		AzureManagedIdentity:        create.AzureManagedIdentity,
		AzureServicePrincipal:       create.AzureServicePrincipal,
		CloudflareApiToken:          create.CloudflareApiToken,
		Comment:                     create.Comment,
		DatabricksGcpServiceAccount: create.DatabricksGcpServiceAccount,
		Name:                        create.Name,
		ReadOnly:                    create.ReadOnly,
		ForceSendFields:             create.ForceSendFields,
	}
}

// ToUpdateAccountsStorageCredential converts a workspace-level update request to the account-level request.
func ToUpdateAccountsStorageCredential(update *catalog.UpdateStorageCredential) *catalog.UpdateAccountsStorageCredential {
	return &catalog.UpdateAccountsStorageCredential{
		AwsIamRole:                  update.AwsIamRole,
		AzureManagedIdentity:        update.AzureManagedIdentity,
		AzureServicePrincipal:       update.AzureServicePrincipal,
		CloudflareApiToken:          update.CloudflareApiToken,
		Comment:                     update.Comment,
		DatabricksGcpServiceAccount: update.DatabricksGcpServiceAccount,
		IsolationMode:               update.IsolationMode,
		Owner:                       update.Owner,
		ReadOnly:                    update.ReadOnly,
		ForceSendFields:             update.ForceSendFields,
	}
}
