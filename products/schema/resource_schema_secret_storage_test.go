package schema

import (
	"fmt"
	"testing"

	"github.com/databricks/databricks-sdk-go/experimental/mocks"
	"github.com/databricks/databricks-sdk-go/service/catalog"
	"github.com/databricks/terraform-provider-databricks/qa"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestCreateSchemaSecretStorage(t *testing.T) {
	for _, tc := range []struct {
		name    string
		storage *catalog.SchemaInfoSchemaSecretStorage
		owner   string
	}{
		{"external", &catalog.SchemaInfoSchemaSecretStorage{StorageType: "STORAGE_TYPE_EXTERNAL", ConnectionName: "secrets"}, ""},
		{"managed", &catalog.SchemaInfoSchemaSecretStorage{StorageType: "STORAGE_TYPE_MANAGED"}, ""},
		{"external with owner", &catalog.SchemaInfoSchemaSecretStorage{StorageType: "STORAGE_TYPE_EXTERNAL", ConnectionName: "secrets"}, "owner"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			qa.ResourceFixture{
				Resource: ResourceSchema(),
				Create:   true,
				MockWorkspaceClientFunc: func(w *mocks.MockWorkspaceClient) {
					e := w.GetMockSchemasAPI().EXPECT()
					e.Create(mock.Anything, catalog.CreateSchema{
						Name: "a", CatalogName: "b", SecretStorage: tc.storage,
					}).Return(&catalog.SchemaInfo{FullName: "b.a"}, nil)
					if tc.owner != "" {
						e.Update(mock.Anything, catalog.UpdateSchema{FullName: "b.a", Owner: tc.owner}).Return(&catalog.SchemaInfo{FullName: "b.a"}, nil)
					}
					e.GetByFullName(mock.Anything, "b.a").Return(&catalog.SchemaInfo{
						Name: "a", CatalogName: "b", FullName: "b.a", SecretStorage: tc.storage, Owner: tc.owner,
					}, nil)
				},
				HCL: fmt.Sprintf(`
				name = "a"
				catalog_name = "b"
				owner = %q
				secret_storage {
				  storage_type = %q
				  connection_name = %q
				}
				`, tc.owner, tc.storage.StorageType, tc.storage.ConnectionName),
			}.ApplyAndExpectData(t, map[string]any{
				"secret_storage.0.storage_type":    string(tc.storage.StorageType),
				"secret_storage.0.connection_name": tc.storage.ConnectionName,
			})
		})
	}
}

func TestUpdateSchemaSecretStorage(t *testing.T) {
	external := &catalog.SchemaInfoSchemaSecretStorage{StorageType: "STORAGE_TYPE_EXTERNAL", ConnectionName: "secrets"}
	managed := &catalog.SchemaInfoSchemaSecretStorage{StorageType: "STORAGE_TYPE_MANAGED"}
	reset := &catalog.SchemaInfoSchemaSecretStorage{}
	for _, tc := range []struct {
		name       string
		previous   *catalog.SchemaInfoSchemaSecretStorage
		configured *catalog.SchemaInfoSchemaSecretStorage
		update     *catalog.SchemaInfoSchemaSecretStorage
		comment    string
	}{
		{"managed to external", managed, external, external, "before"},
		{"external to managed", external, managed, managed, "before"},
		{"change connection", external, &catalog.SchemaInfoSchemaSecretStorage{StorageType: "STORAGE_TYPE_EXTERNAL", ConnectionName: "replacement"}, &catalog.SchemaInfoSchemaSecretStorage{StorageType: "STORAGE_TYPE_EXTERNAL", ConnectionName: "replacement"}, "before"},
		{"metadata only", external, external, nil, "after"},
		{"remove external block", external, nil, reset, "before"},
		{"remove managed block", managed, nil, reset, "before"},
		{"remove block and edit comment", external, nil, reset, "after"},
		{"remove dangling reference", &catalog.SchemaInfoSchemaSecretStorage{StorageType: "STORAGE_TYPE_EXTERNAL"}, nil, reset, "after"},
		{"edit comment without a storage block", nil, nil, nil, "after"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			storageHCL := ""
			if tc.configured != nil {
				storageHCL = fmt.Sprintf(`secret_storage { storage_type = %q connection_name = %q }`, tc.configured.StorageType, tc.configured.ConnectionName)
			}
			previousState := map[string]string{"name": "a", "catalog_name": "b", "comment": "before"}
			if tc.previous != nil {
				previousState["secret_storage.#"] = "1"
				previousState["secret_storage.0.storage_type"] = string(tc.previous.StorageType)
				previousState["secret_storage.0.connection_name"] = tc.previous.ConnectionName
			}
			expected := map[string]any{"secret_storage.#": 0}
			if tc.configured != nil {
				expected = map[string]any{
					"secret_storage.0.storage_type":    string(tc.configured.StorageType),
					"secret_storage.0.connection_name": tc.configured.ConnectionName,
				}
			}
			qa.ResourceFixture{
				Resource:      ResourceSchema(),
				Update:        true,
				ID:            "b.a",
				InstanceState: previousState,
				HCL:           fmt.Sprintf(`name = "a" catalog_name = "b" comment = %q %s`, tc.comment, storageHCL),
				MockWorkspaceClientFunc: func(w *mocks.MockWorkspaceClient) {
					e := w.GetMockSchemasAPI().EXPECT()
					e.Update(mock.Anything, catalog.UpdateSchema{
						FullName: "b.a", Comment: tc.comment, SecretStorage: tc.update,
					}).Return(&catalog.SchemaInfo{FullName: "b.a"}, nil)
					e.GetByFullName(mock.Anything, "b.a").Return(&catalog.SchemaInfo{
						Name: "a", CatalogName: "b", FullName: "b.a", Comment: tc.comment, SecretStorage: tc.configured,
					}, nil)
				},
			}.ApplyAndExpectData(t, expected)
		})
	}
}

func TestReadSchemaSecretStorage(t *testing.T) {
	qa.ResourceFixture{
		Resource: ResourceSchema(),
		Read:     true,
		ID:       "b.a",
		HCL:      `name = "a" catalog_name = "b" secret_storage { storage_type = "STORAGE_TYPE_EXTERNAL" connection_name = "old" }`,
		MockWorkspaceClientFunc: func(w *mocks.MockWorkspaceClient) {
			w.GetMockSchemasAPI().EXPECT().GetByFullName(mock.Anything, "b.a").Return(&catalog.SchemaInfo{
				Name: "a", CatalogName: "b", FullName: "b.a",
				SecretStorage: &catalog.SchemaInfoSchemaSecretStorage{StorageType: "STORAGE_TYPE_EXTERNAL", ConnectionName: "renamed"},
			}, nil)
		},
	}.ApplyAndExpectData(t, map[string]any{
		"secret_storage.0.storage_type":    "STORAGE_TYPE_EXTERNAL",
		"secret_storage.0.connection_name": "renamed",
	})
}

func TestSchemaSecretStorageValidation(t *testing.T) {
	for name, tc := range map[string]struct{ block, expected string }{
		"unspecified":  {`storage_type = "STORAGE_TYPE_UNSPECIFIED"`, "storage_type"},
		"missing type": {`connection_name = "secrets"`, "storage_type"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := (qa.ResourceFixture{
				Resource: ResourceSchema(), Create: true,
				HCL: fmt.Sprintf(`name = "a" catalog_name = "b" secret_storage { %s }`, tc.block),
			}).Apply(t)
			require.Error(t, err)
			require.Contains(t, err.Error(), tc.expected)
		})
	}
}

func TestReadSchemaClearsOmittedSecretStorage(t *testing.T) {
	for _, tc := range []struct {
		name     string
		previous map[string]string
	}{
		{"default", nil},
		{"previously managed", map[string]string{
			"secret_storage.#": "1", "secret_storage.0.storage_type": "STORAGE_TYPE_MANAGED",
		}},
		{"previously external", map[string]string{
			"secret_storage.#": "1", "secret_storage.0.storage_type": "STORAGE_TYPE_EXTERNAL",
			"secret_storage.0.connection_name": "secrets",
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			qa.ResourceFixture{
				Resource: ResourceSchema(), Read: true, ID: "b.a", InstanceState: tc.previous,
				HCL: `name = "a" catalog_name = "b"`,
				MockWorkspaceClientFunc: func(w *mocks.MockWorkspaceClient) {
					w.GetMockSchemasAPI().EXPECT().GetByFullName(mock.Anything, "b.a").Return(&catalog.SchemaInfo{
						Name: "a", CatalogName: "b", FullName: "b.a",
					}, nil)
				},
			}.ApplyAndExpectData(t, map[string]any{"secret_storage.#": 0})
		})
	}
}
