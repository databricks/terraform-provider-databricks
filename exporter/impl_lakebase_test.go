package exporter

import (
	"bytes"
	"context"
	"fmt"
	"log"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/databricks/databricks-sdk-go/apierr"
	sdkduration "github.com/databricks/databricks-sdk-go/common/types/duration"
	sdktime "github.com/databricks/databricks-sdk-go/common/types/time"
	"github.com/databricks/databricks-sdk-go/experimental/mocks"
	"github.com/databricks/databricks-sdk-go/service/catalog"
	"github.com/databricks/databricks-sdk-go/service/database"
	"github.com/databricks/databricks-sdk-go/service/iam"
	"github.com/databricks/databricks-sdk-go/service/postgres"
	"github.com/databricks/terraform-provider-databricks/common"
	"github.com/databricks/terraform-provider-databricks/products/permissions/entity"
	"github.com/databricks/terraform-provider-databricks/qa"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// emptyPostgresProjectsFixture is a reusable fixture for listing Postgres projects (empty list).
// Use it in tests that enable lakebase listing so listPostgresProjects does not hit an unmocked endpoint.
var emptyPostgresProjectsFixture = qa.HTTPFixture{
	Method:   "GET",
	Resource: "/api/2.0/postgres/projects?",
	Response: postgres.ListProjectsResponse{
		Projects: []postgres.Project{},
	},
}

var emptyPostgresCatalogsFixture = qa.HTTPFixture{
	Method:   "GET",
	Resource: "/api/2.1/unity-catalog/catalogs?max_results=0",
	Response: catalog.ListCatalogsResponse{
		Catalogs: []catalog.CatalogInfo{},
	},
}

func postgresCatalogsFixture(catalogs []catalog.CatalogInfo) qa.HTTPFixture {
	return qa.HTTPFixture{
		Method:       "GET",
		Resource:     "/api/2.1/unity-catalog/catalogs?max_results=0",
		ReuseRequest: true,
		Response: catalog.ListCatalogsResponse{
			Catalogs: catalogs,
		},
	}
}

func emptyPostgresDatabasesFixture(branchName string) qa.HTTPFixture {
	return qa.HTTPFixture{
		Method:   "GET",
		Resource: fmt.Sprintf("/api/2.0/postgres/%s/databases?", branchName),
		Response: postgres.ListDatabasesResponse{
			Databases: []postgres.Database{},
		},
	}
}

func emptyPostgresRolesFixture(branchName string) qa.HTTPFixture {
	return qa.HTTPFixture{
		Method:   "GET",
		Resource: fmt.Sprintf("/api/2.0/postgres/%s/roles?", branchName),
		Response: postgres.ListRolesResponse{
			Roles: []postgres.Role{},
		},
	}
}

// postgresNameWrapper is a minimal ResourceDataWrapper for testing Postgres name generation.
type postgresNameWrapper struct {
	name string
	id   string
}

func (w *postgresNameWrapper) GetOk(key string) (interface{}, bool) {
	if key == "name" {
		return w.name, w.name != ""
	}
	return nil, false
}

func (w *postgresNameWrapper) Get(key string) interface{} {
	if key == "name" {
		return w.name
	}
	return nil
}

func (w *postgresNameWrapper) Id() string { return w.id }

func (w *postgresNameWrapper) SetId(string) {}

func (w *postgresNameWrapper) Set(string, interface{}) error { return nil }

func (w *postgresNameWrapper) GetSchema() SchemaWrapper { return nil }

func (w *postgresNameWrapper) IsPluginFramework() bool { return true }

func (w *postgresNameWrapper) GetTypedStruct(context.Context, interface{}) error { return nil }

func TestPostgresResourceNameFromPath(t *testing.T) {
	tests := []struct {
		path string
		want string
	}{
		{"projects/my-app", "my_app"},
		{"projects/my_project", "my_project"},
		{"projects/my-app/branches/main", "my_app_main"},
		{"projects/demo/branches/dev", "demo_dev"},
		{"projects/my-app/branches/main/endpoints/primary", "my_app_main_primary"},
		{"projects/p1/branches/b2/endpoints/e3", "p1_b2_e3"},
		{"short", "short"},
		{"", ""},
	}
	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			got := postgresResourceNameFromPath(tt.path)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestPostgresProjectNameUnified(t *testing.T) {
	ic := importContextForTest()
	wrapper := &postgresNameWrapper{name: "projects/my-app", id: "projects/my-app"}
	name := resourcesMap["databricks_postgres_project"].NameUnified(ic, wrapper)
	assert.Equal(t, "my_app", name)
}

func TestPostgresBranchNameUnified(t *testing.T) {
	ic := importContextForTest()
	wrapper := &postgresNameWrapper{name: "projects/my-app/branches/main", id: "projects/my-app/branches/main"}
	name := resourcesMap["databricks_postgres_branch"].NameUnified(ic, wrapper)
	assert.Equal(t, "my_app_main", name)
}

func TestPostgresEndpointNameUnified(t *testing.T) {
	ic := importContextForTest()
	wrapper := &postgresNameWrapper{name: "projects/my-app/branches/main/endpoints/primary", id: "projects/my-app/branches/main/endpoints/primary"}
	name := resourcesMap["databricks_postgres_endpoint"].NameUnified(ic, wrapper)
	assert.Equal(t, "my_app_main_primary", name)
}

func TestPostgresRemainingResourceNamesUnified(t *testing.T) {
	ic := importContextForTest()
	tests := []struct {
		resource string
		path     string
		want     string
	}{
		{"databricks_postgres_catalog", "catalogs/app_catalog", "app_catalog"},
		{"databricks_postgres_database", "projects/my-app/branches/main/databases/app-db", "my_app_main_app_db"},
		{"databricks_postgres_role", "projects/my-app/branches/main/roles/app-owner", "my_app_main_app_owner"},
		{"databricks_postgres_data_api", "projects/my-app/branches/main/databases/app-db/data-api", "my_app_main_app_db_data_api"},
		{"databricks_postgres_cdf_config", "projects/my-app/branches/main/databases/app-db/cdf-configs/public", "my_app_main_app_db_public"},
		{"databricks_postgres_synced_table", "synced_tables/app_catalog.default.users_synced", "app_catalog_default_users_synced"},
	}
	for _, tt := range tests {
		t.Run(tt.resource, func(t *testing.T) {
			wrapper := &postgresNameWrapper{name: tt.path, id: tt.path}
			name := resourcesMap[tt.resource].NameUnified(ic, wrapper)
			assert.Equal(t, tt.want, name)
		})
	}
}

func TestPostgresProjectImport(t *testing.T) {
	qa.HTTPFixturesApply(t, []qa.HTTPFixture{
		meAdminFixture,
		noCurrentMetastoreAttached,
		{
			Method:   "GET",
			Resource: "/api/2.0/postgres/projects/my-app/branches?",
			Response: postgres.ListBranchesResponse{
				Branches: []postgres.Branch{
					{Name: "projects/my-app/branches/main"},
				},
			},
		},
	}, func(ctx context.Context, client *common.DatabricksClient) {
		ic := importContextForTestWithClient(ctx, client)
		ic.enableServices("lakebase,access")
		ic.meAdmin = true
		ic.testEmits = make(map[string]bool)

		r := &resource{
			Resource:    "databricks_postgres_project",
			ID:          "projects/my-app",
			Name:        "my_app",
			DataWrapper: &postgresNameWrapper{name: "projects/my-app", id: "projects/my-app"},
		}
		err := resourcesMap["databricks_postgres_project"].Import(ic, r)
		assert.NoError(t, err)
		assert.True(t, ic.testEmits["databricks_postgres_branch[<unknown>] (id: projects/my-app/branches/main)"])
		assert.True(t, ic.testEmits["databricks_permissions[postgres_project_my_app] (id: /database-projects/my-app)"])
	})
}

func TestPostgresBranchImport(t *testing.T) {
	qa.HTTPFixturesApply(t, []qa.HTTPFixture{
		meAdminFixture,
		noCurrentMetastoreAttached,
		{
			Method:   "GET",
			Resource: "/api/2.0/postgres/projects/my-app/branches/main/endpoints?",
			Response: postgres.ListEndpointsResponse{
				Endpoints: []postgres.Endpoint{
					{Name: "projects/my-app/branches/main/endpoints/primary"},
				},
			},
		},
		emptyPostgresDatabasesFixture("projects/my-app/branches/main"),
		emptyPostgresRolesFixture("projects/my-app/branches/main"),
	}, func(ctx context.Context, client *common.DatabricksClient) {
		ic := importContextForTestWithClient(ctx, client)
		ic.enableServices("lakebase")
		ic.testEmits = make(map[string]bool)

		r := &resource{
			Resource:    "databricks_postgres_branch",
			ID:          "projects/my-app/branches/main",
			DataWrapper: &postgresNameWrapper{name: "projects/my-app/branches/main", id: "projects/my-app/branches/main"},
		}
		err := resourcesMap["databricks_postgres_branch"].Import(ic, r)
		assert.NoError(t, err)
		assert.True(t, ic.testEmits["databricks_postgres_endpoint[<unknown>] (id: projects/my-app/branches/main/endpoints/primary)"])
	})
}

func postgresAPIError(status int, message string) error {
	return &apierr.APIError{StatusCode: status, Message: message}
}

// An error for a child resource of a database, such as CDF configurations when Lakebase CDF
// isn't enabled, must not fail the import of the database, or the database is dropped from the
// export. The skipped child resources are recorded as ignored. Errors that the exporter retries
// are returned, so that the retry can succeed.
func TestPostgresDatabaseImportChildErrors(t *testing.T) {
	const databaseName = "projects/my-app/branches/main/databases/app-db"
	cdfConfigID := "databricks_postgres_cdf_config[<unknown>] (id: " + databaseName + "/cdf-configs/public)"
	dataApiID := "databricks_postgres_data_api[<unknown>] (id: " + databaseName + "/data-api)"
	cdfConfigs := []postgres.CdfConfig{{Name: databaseName + "/cdf-configs/public"}}
	skippedCdf := "databricks_postgres_cdf_config of " + databaseName + ": "
	skippedDataApi := "databricks_postgres_data_api of " + databaseName + ": "
	tests := []struct {
		name        string
		cdfErr      error
		dataApiErr  error
		wantErr     bool
		wantEmitted []string
		wantIgnored string
	}{
		{"CDF APIs not enabled", postgresAPIError(400, "Lakebase CDF APIs are not enabled"), nil, false, []string{dataApiID}, skippedCdf + "Lakebase CDF APIs are not enabled"},
		{"CDF not implemented", postgresAPIError(501, "not implemented"), nil, false, []string{dataApiID}, skippedCdf + "not implemented"},
		{"CDF permission denied", postgresAPIError(403, "not allowed"), nil, false, []string{dataApiID}, skippedCdf + "not allowed"},
		{"CDF other bad request", postgresAPIError(400, "a config references a dropped schema"), nil, false, []string{dataApiID}, skippedCdf + "a config references a dropped schema"},
		{"CDF not found", postgresAPIError(404, "not found"), nil, false, []string{dataApiID}, skippedCdf + "not found"},
		{"CDF conflict", postgresAPIError(409, "conflict"), nil, false, []string{dataApiID}, skippedCdf + "conflict"},
		{"CDF server error", postgresAPIError(500, "boom"), nil, false, []string{dataApiID}, skippedCdf + "boom"},
		{"Data API not enabled", nil, postgresAPIError(400, "Data API is not enabled"), false, []string{cdfConfigID}, skippedDataApi + "Data API is not enabled"},
		{"Data API permission denied", nil, postgresAPIError(403, "not allowed"), false, []string{cdfConfigID}, skippedDataApi + "not allowed"},
		{"Data API server error", nil, postgresAPIError(500, "boom"), false, []string{cdfConfigID}, skippedDataApi + "boom"},
		{"Data API not configured is not an error", nil, postgresAPIError(404, "not found"), false, []string{cdfConfigID}, ""},
		{"retryable CDF error is returned", postgresAPIError(400, "Error handling request: temporary failure"), nil, true, nil, ""},
		{"retryable Data API error is returned", nil, postgresAPIError(500, "Operation timed out"), true, nil, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			qa.MockWorkspaceApply(t, func(mw *mocks.MockWorkspaceClient) {
				api := mw.GetMockPostgresAPI()
				if tt.cdfErr != nil {
					api.EXPECT().ListCdfConfigsAll(mock.Anything, postgres.ListCdfConfigsRequest{Parent: databaseName}).
						Return(nil, tt.cdfErr)
				} else {
					api.EXPECT().ListCdfConfigsAll(mock.Anything, postgres.ListCdfConfigsRequest{Parent: databaseName}).
						Return(cdfConfigs, nil)
				}
				if tt.wantErr && tt.cdfErr != nil {
					return // the import stops at the retryable CDF error
				}
				var dataApi *postgres.DataApi
				if tt.dataApiErr == nil {
					dataApi = &postgres.DataApi{Name: databaseName + "/data-api"}
				}
				api.EXPECT().GetDataApi(mock.Anything, postgres.GetDataApiRequest{Name: databaseName + "/data-api"}).
					Return(dataApi, tt.dataApiErr)
			}, func(ctx context.Context, client *common.DatabricksClient) {
				ic := importContextForTestWithClient(ctx, client)
				ic.enableServices("lakebase")
				ic.testEmits = make(map[string]bool)

				r := &resource{
					Resource:    "databricks_postgres_database",
					ID:          databaseName,
					DataWrapper: &postgresNameWrapper{name: databaseName, id: databaseName},
				}
				err := resourcesMap["databricks_postgres_database"].Import(ic, r)
				if tt.wantErr {
					// The retryable error is returned as is, so that runWithRetries recognizes it.
					wantErr := tt.cdfErr
					if wantErr == nil {
						wantErr = tt.dataApiErr
					}
					assert.Equal(t, wantErr, err)
					return
				}
				assert.NoError(t, err)
				wantEmits := map[string]bool{}
				for _, id := range tt.wantEmitted {
					wantEmits[id] = true
				}
				assert.Equal(t, wantEmits, ic.testEmits)
				wantIgnored := map[string]struct{}{}
				if tt.wantIgnored != "" {
					wantIgnored[tt.wantIgnored] = struct{}{}
				}
				assert.Equal(t, wantIgnored, ic.ignoredResources)
			})
		})
	}
}

// The exporter retries "Error handling request" failures, even when they come back as HTTP 400.
// They must not be mistaken for a feature that isn't enabled, or the CDF configurations that the
// next attempt returns would be missing from the export.
func TestPostgresDatabaseImportRetriesTransientBadRequest(t *testing.T) {
	const databaseName = "projects/my-app/branches/main/databases/app-db"
	qa.MockWorkspaceApply(t, func(mw *mocks.MockWorkspaceClient) {
		api := mw.GetMockPostgresAPI()
		request := postgres.ListCdfConfigsRequest{Parent: databaseName}
		api.EXPECT().ListCdfConfigsAll(mock.Anything, request).
			Return(nil, postgresAPIError(400, "Error handling request: temporary failure")).Once()
		api.EXPECT().ListCdfConfigsAll(mock.Anything, request).
			Return([]postgres.CdfConfig{{Name: databaseName + "/cdf-configs/public"}}, nil).Once()
		api.EXPECT().GetDataApi(mock.Anything, postgres.GetDataApiRequest{Name: databaseName + "/data-api"}).
			Return(nil, postgresAPIError(404, "not found")).Once()
	}, func(ctx context.Context, client *common.DatabricksClient) {
		ic := importContextForTestWithClient(ctx, client)
		ic.enableServices("lakebase")
		ic.testEmits = make(map[string]bool)

		r := &resource{
			Resource:    "databricks_postgres_database",
			ID:          databaseName,
			DataWrapper: &postgresNameWrapper{name: databaseName, id: databaseName},
		}
		err := runWithRetries(func() error {
			return resourcesMap["databricks_postgres_database"].Import(ic, r)
		}, "importing "+databaseName)
		assert.NoError(t, err)
		assert.True(t, ic.testEmits["databricks_postgres_cdf_config[<unknown>] (id: "+databaseName+"/cdf-configs/public)"],
			"expected the CDF configuration to be emitted by the retry, got %v", ic.testEmits)
		assert.Empty(t, ic.ignoredResources)
	})
}

const (
	testPostgresProjectName = "projects/my-app"
	testPostgresBranchName  = testPostgresProjectName + "/branches/main"
)

// mockPostgresBranchExport expects the SDK calls of a lakebase export of a workspace with one
// project, projects/my-app, whose only branch, main, has the given databases and roles. Reading
// each database and role, and listing their child resources, is left to the caller.
func mockPostgresBranchExport(mw *mocks.MockWorkspaceClient, databases []postgres.Database, roles []postgres.Role) {
	mw.GetMockCurrentUserAPI().EXPECT().Me(mock.Anything, iam.MeRequest{ExcludedAttributes: "entitlements"}).
		Return(&iam.User{Groups: []iam.ComplexValue{{Display: "admins"}}}, nil)
	mw.GetMockMetastoresAPI().EXPECT().Summary(mock.Anything).
		Return(nil, &apierr.APIError{ErrorCode: "NOT_FOUND", StatusCode: 404, Message: "nope"})
	mw.GetMockCatalogsAPI().EXPECT().ListAll(mock.Anything, catalog.ListCatalogsRequest{}).
		Return([]catalog.CatalogInfo{}, nil)
	mw.GetMockDatabaseAPI().EXPECT().ListDatabaseInstancesAll(mock.Anything, database.ListDatabaseInstancesRequest{}).
		Return([]database.DatabaseInstance{}, nil)
	api := mw.GetMockPostgresAPI()
	api.EXPECT().ListProjectsAll(mock.Anything, postgres.ListProjectsRequest{}).
		Return([]postgres.Project{{Name: testPostgresProjectName}}, nil)
	api.EXPECT().GetProject(mock.Anything, postgres.GetProjectRequest{Name: testPostgresProjectName}).
		Return(&postgres.Project{Name: testPostgresProjectName, Status: &postgres.ProjectStatus{DisplayName: "My Project", PgVersion: 17}}, nil)
	api.EXPECT().ListBranchesAll(mock.Anything, postgres.ListBranchesRequest{Parent: testPostgresProjectName}).
		Return([]postgres.Branch{{Name: testPostgresBranchName, Parent: testPostgresProjectName}}, nil)
	api.EXPECT().GetBranch(mock.Anything, postgres.GetBranchRequest{Name: testPostgresBranchName}).
		Return(&postgres.Branch{Name: testPostgresBranchName, Parent: testPostgresProjectName, Status: &postgres.BranchStatus{BranchId: "main"}}, nil)
	api.EXPECT().ListEndpointsAll(mock.Anything, postgres.ListEndpointsRequest{Parent: testPostgresBranchName}).
		Return([]postgres.Endpoint{}, nil)
	api.EXPECT().ListDatabasesAll(mock.Anything, postgres.ListDatabasesRequest{Parent: testPostgresBranchName}).
		Return(databases, nil)
	api.EXPECT().ListRolesAll(mock.Anything, postgres.ListRolesRequest{Parent: testPostgresBranchName}).
		Return(roles, nil)
}

// runPostgresExport runs a lakebase export into a temporary directory, and returns the content of
// the generated lakebase.tf and the directory, which is removed when the test ends.
func runPostgresExport(t *testing.T, ctx context.Context, client *common.DatabricksClient) (string, string) {
	tmpDir := t.TempDir()
	ic := newImportContext(client)
	ic.Context = ctx
	ic.noFormat = true
	ic.Directory = tmpDir
	ic.enableListing("lakebase")
	ic.enableServices("lakebase")
	assert.NoError(t, ic.Run())
	content, err := os.ReadFile(tmpDir + "/lakebase.tf")
	assert.NoError(t, err)
	return normalizeWhitespace(string(content)), tmpDir
}

// The whole export of a workspace without Lakebase CDF: the database must be in the generated
// code, and the skipped CDF configurations must be recorded in ignored_resources.txt.
func TestPostgresDatabaseExportWithoutCdf(t *testing.T) {
	const databaseName = testPostgresBranchName + "/databases/app-db"
	qa.MockWorkspaceApply(t, func(mw *mocks.MockWorkspaceClient) {
		mockPostgresBranchExport(mw, []postgres.Database{{Name: databaseName, Parent: testPostgresBranchName}}, []postgres.Role{})
		api := mw.GetMockPostgresAPI()
		api.EXPECT().GetDatabase(mock.Anything, postgres.GetDatabaseRequest{Name: databaseName}).
			Return(&postgres.Database{
				Name:   databaseName,
				Parent: testPostgresBranchName,
				Status: &postgres.DatabaseDatabaseStatus{DatabaseId: "app-db", PostgresDatabase: "app_db"},
			}, nil)
		api.EXPECT().ListCdfConfigsAll(mock.Anything, postgres.ListCdfConfigsRequest{Parent: databaseName}).
			Return(nil, &apierr.APIError{ErrorCode: "BAD_REQUEST", StatusCode: 400, Message: "Lakebase CDF APIs are not enabled"})
		api.EXPECT().GetDataApi(mock.Anything, postgres.GetDataApiRequest{Name: databaseName + "/data-api"}).
			Return(nil, &apierr.APIError{ErrorCode: "NOT_FOUND", StatusCode: 404, Message: "not found"})
	}, func(ctx context.Context, client *common.DatabricksClient) {
		var logs bytes.Buffer
		log.SetOutput(&logs)
		defer log.SetOutput(os.Stderr)
		contentStr, tmpDir := runPostgresExport(t, ctx, client)
		assert.Contains(t, logs.String(), "[WARN] Can't read databricks_postgres_cdf_config resources of "+databaseName+
			", they aren't exported: Lakebase CDF APIs are not enabled")

		assert.Contains(t, contentStr, `resource "databricks_postgres_database" "my_app_main_app_db"`)
		assert.Contains(t, contentStr, `postgres_database = "app_db"`)
		assert.NotContains(t, contentStr, "databricks_postgres_cdf_config")

		ignored, err := os.ReadFile(tmpDir + "/ignored_resources.txt")
		assert.NoError(t, err)
		assert.Equal(t, "databricks_postgres_cdf_config of "+databaseName+": Lakebase CDF APIs are not enabled\n", string(ignored))
	})
}

// The API returns IDENTITY_TYPE_UNSPECIFIED for a role created without an identity type, a
// regular Postgres role that isn't backed by a Databricks identity. The Go SDK doesn't have the
// value. Such a role must still be exported, without identity_type, while a known
// identity type is kept.
func TestPostgresRoleExportIdentityType(t *testing.T) {
	const roleName = testPostgresBranchName + "/roles/app-owner"
	const passwordRole = `resource "databricks_postgres_role" "my_app_main_app_owner" {
 spec = {
 auth_method = "PG_PASSWORD_SCRAM_SHA_256"
 postgres_role = "app_owner"
 }
 role_id = "app-owner"
 parent = databricks_postgres_branch.my_app_main.name
}`
	tests := []struct {
		name     string
		spec     *postgres.RoleRoleSpec
		status   *postgres.RoleRoleStatus
		wantRole string
	}{
		{
			name: "unspecified in status",
			status: &postgres.RoleRoleStatus{
				RoleId:       "app-owner",
				PostgresRole: "app_owner",
				IdentityType: "IDENTITY_TYPE_UNSPECIFIED",
				AuthMethod:   postgres.RoleAuthMethodPgPasswordScramSha256,
			},
			wantRole: passwordRole,
		},
		{
			name: "unspecified in spec and status",
			spec: &postgres.RoleRoleSpec{
				PostgresRole: "app_owner",
				IdentityType: "IDENTITY_TYPE_UNSPECIFIED",
				AuthMethod:   postgres.RoleAuthMethodPgPasswordScramSha256,
			},
			status: &postgres.RoleRoleStatus{
				RoleId:       "app-owner",
				PostgresRole: "app_owner",
				IdentityType: "IDENTITY_TYPE_UNSPECIFIED",
				AuthMethod:   postgres.RoleAuthMethodPgPasswordScramSha256,
			},
			wantRole: passwordRole,
		},
		{
			name: "known identity type is kept",
			status: &postgres.RoleRoleStatus{
				RoleId:       "app-owner",
				PostgresRole: "someone@example.com",
				IdentityType: postgres.RoleIdentityTypeUser,
				AuthMethod:   postgres.RoleAuthMethodLakebaseOauthV1,
			},
			wantRole: `resource "databricks_postgres_role" "my_app_main_app_owner" {
 spec = {
 auth_method = "LAKEBASE_OAUTH_V1"
 identity_type = "USER"
 postgres_role = "someone@example.com"
 }
 role_id = "app-owner"
 parent = databricks_postgres_branch.my_app_main.name
}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			qa.MockWorkspaceApply(t, func(mw *mocks.MockWorkspaceClient) {
				mockPostgresBranchExport(mw, []postgres.Database{}, []postgres.Role{{Name: roleName, Parent: testPostgresBranchName}})
				mw.GetMockPostgresAPI().EXPECT().GetRole(mock.Anything, postgres.GetRoleRequest{Name: roleName}).
					Return(&postgres.Role{Name: roleName, Parent: testPostgresBranchName, Spec: tt.spec, Status: tt.status}, nil)
			}, func(ctx context.Context, client *common.DatabricksClient) {
				contentStr, _ := runPostgresExport(t, ctx, client)
				start := strings.Index(contentStr, `resource "databricks_postgres_role"`)
				if !assert.GreaterOrEqual(t, start, 0, "no databricks_postgres_role in %s", contentStr) {
					return
				}
				roleBlock := contentStr[start:]
				roleBlock = roleBlock[:strings.Index(roleBlock, "\n}")+2]
				// The order of the attributes in spec changes from run to run.
				wantLines := strings.Split(tt.wantRole, "\n")
				gotLines := strings.Split(roleBlock, "\n")
				slices.Sort(wantLines)
				slices.Sort(gotLines)
				assert.Equal(t, wantLines, gotLines)
			})
		})
	}
}

func TestPostgresProjectExport(t *testing.T) {
	sourceBranchTime := sdktime.New(time.Date(2026, 8, 22, 11, 35, 52, 0, time.UTC))
	historyRetentionDuration := sdkduration.New(168 * time.Hour)
	qa.HTTPFixturesApply(t, []qa.HTTPFixture{
		meAdminFixture,
		noCurrentMetastoreAttached,
		postgresCatalogsFixture([]catalog.CatalogInfo{
			{
				Name:        "app_catalog",
				CatalogType: catalog.CatalogTypeManagedOnlineCatalog,
			},
		}),
		{
			Method:   "GET",
			Resource: "/api/2.0/database/instances?",
			Response: database.ListDatabaseInstancesResponse{
				DatabaseInstances: []database.DatabaseInstance{},
			},
		},
		{
			Method:   "GET",
			Resource: "/api/2.0/postgres/projects?",
			Response: postgres.ListProjectsResponse{
				Projects: []postgres.Project{
					{Name: "projects/my-app"},
				},
			},
		},
		{
			Method:   "GET",
			Resource: "/api/2.0/postgres/projects/my-app?",
			Response: postgres.Project{
				Name: "projects/my-app",
				Status: &postgres.ProjectStatus{
					DisplayName:              "My Project",
					HistoryRetentionDuration: historyRetentionDuration,
					PgVersion:                17,
				},
			},
		},
		{
			Method:   "GET",
			Resource: "/api/2.0/postgres/projects/my-app/branches?",
			Response: postgres.ListBranchesResponse{
				Branches: []postgres.Branch{
					{Name: "projects/my-app/branches/main", Parent: "projects/my-app"},
				},
			},
		},
		{
			Method:   "GET",
			Resource: "/api/2.0/postgres/projects/my-app/branches/main?",
			Response: postgres.Branch{
				Name:   "projects/my-app/branches/main",
				Parent: "projects/my-app",
				Status: &postgres.BranchStatus{
					BranchId:         "main",
					IsProtected:      true,
					SourceBranchTime: sourceBranchTime,
				},
			},
		},
		{
			Method:   "GET",
			Resource: "/api/2.0/postgres/projects/my-app/branches/main/endpoints?",
			Response: postgres.ListEndpointsResponse{
				Endpoints: []postgres.Endpoint{
					{Name: "projects/my-app/branches/main/endpoints/primary", Parent: "projects/my-app/branches/main"},
				},
			},
		},
		{
			Method:   "GET",
			Resource: "/api/2.0/postgres/projects/my-app/branches/main/endpoints/primary?",
			Response: postgres.Endpoint{
				Name:   "projects/my-app/branches/main/endpoints/primary",
				Parent: "projects/my-app/branches/main",
				Status: &postgres.EndpointStatus{
					AutoscalingLimitMaxCu: 4,
					AutoscalingLimitMinCu: 1,
					EndpointId:            "primary",
					EndpointType:          postgres.EndpointTypeEndpointTypeReadWrite,
				},
			},
		},
		{
			Method:   "GET",
			Resource: "/api/2.0/postgres/projects/my-app/branches/main/databases?",
			Response: postgres.ListDatabasesResponse{
				Databases: []postgres.Database{
					{
						Name:   "projects/my-app/branches/main/databases/app-db",
						Parent: "projects/my-app/branches/main",
					},
				},
			},
		},
		{
			Method:   "GET",
			Resource: "/api/2.0/postgres/projects/my-app/branches/main/databases/app-db?",
			Response: postgres.Database{
				Name:   "projects/my-app/branches/main/databases/app-db",
				Parent: "projects/my-app/branches/main",
				Status: &postgres.DatabaseDatabaseStatus{
					DatabaseId:       "app-db",
					PostgresDatabase: "app_db",
					Role:             "projects/my-app/branches/main/roles/app-owner",
				},
			},
		},
		{
			Method:   "GET",
			Resource: "/api/2.0/postgres/projects/my-app/branches/main/databases/app-db/cdf-configs?",
			Response: postgres.ListCdfConfigsResponse{
				CdfConfigs: []postgres.CdfConfig{
					{
						Name:           "projects/my-app/branches/main/databases/app-db/cdf-configs/public",
						Catalog:        "main",
						Schema:         "app_replicated",
						PostgresSchema: "public",
					},
				},
			},
		},
		{
			Method:       "GET",
			Resource:     "/api/2.0/postgres/projects/my-app/branches/main/databases/app-db/data-api?",
			ReuseRequest: true,
			Response: postgres.DataApi{
				Name:   "projects/my-app/branches/main/databases/app-db/data-api",
				Parent: "projects/my-app/branches/main/databases/app-db",
				Status: &postgres.DataApiDataApiStatus{
					DbSchemas:                []string{"public"},
					DbMaxRows:                1000,
					ServerCorsAllowedOrigins: []string{"https://app.example.com"},
					ServerTimingEnabled:      true,
				},
			},
		},
		{
			Method:   "GET",
			Resource: "/api/2.0/postgres/projects/my-app/branches/main/databases/app-db/cdf-configs/public?",
			Response: postgres.CdfConfig{
				Name:           "projects/my-app/branches/main/databases/app-db/cdf-configs/public",
				CdfConfigId:    "public",
				Catalog:        "main",
				Schema:         "app_replicated",
				PostgresSchema: "public",
			},
		},
		{
			Method:   "GET",
			Resource: "/api/2.0/postgres/projects/my-app/branches/main/roles?",
			Response: postgres.ListRolesResponse{
				Roles: []postgres.Role{
					{
						Name:   "projects/my-app/branches/main/roles/app-owner",
						Parent: "projects/my-app/branches/main",
					},
				},
			},
		},
		{
			Method:   "GET",
			Resource: "/api/2.0/postgres/projects/my-app/branches/main/roles/app-owner?",
			Response: postgres.Role{
				Name:   "projects/my-app/branches/main/roles/app-owner",
				Parent: "projects/my-app/branches/main",
				Status: &postgres.RoleRoleStatus{
					RoleId:          "app-owner",
					PostgresRole:    "app_owner",
					MembershipRoles: []postgres.RoleMembershipRole{postgres.RoleMembershipRoleDatabricksSuperuser},
					Attributes: &postgres.RoleAttributes{
						Createdb: true,
					},
				},
			},
		},
		{
			Method:   "GET",
			Resource: "/api/2.0/postgres/catalogs/app_catalog?",
			Response: postgres.Catalog{
				Name:      "catalogs/app_catalog",
				CatalogId: "app_catalog",
				Status: &postgres.CatalogCatalogStatus{
					Branch:           "projects/my-app/branches/main",
					PostgresDatabase: "app_db",
					Project:          "projects/my-app",
				},
			},
		},
	}, func(ctx context.Context, client *common.DatabricksClient) {
		tmpDir := fmt.Sprintf("/tmp/tf-%s", qa.RandomName())
		defer os.RemoveAll(tmpDir)

		ic := newImportContext(client)
		ic.Context = ctx
		ic.workspaceClient, _ = client.WorkspaceClient()
		ic.noFormat = true
		ic.Directory = tmpDir
		ic.enableListing("lakebase")
		ic.enableServices("lakebase")

		err := ic.Run()
		assert.NoError(t, err)

		content, err := os.ReadFile(tmpDir + "/lakebase.tf")
		assert.NoError(t, err)
		contentStr := normalizeWhitespace(string(content))

		assert.Contains(t, contentStr, `resource "databricks_postgres_project" "my_app"`)
		assert.Contains(t, contentStr, `project_id = "my-app"`)
		assert.Contains(t, contentStr, `display_name = "My Project"`)
		assert.Contains(t, contentStr, `history_retention_duration = "168h0m0s"`)
		assert.NotContains(t, contentStr, `history_retention_duration = "\"168h0m0s\""`)
		assert.Contains(t, contentStr, `pg_version = 17`)
		assert.Contains(t, contentStr, `resource "databricks_postgres_branch" "my_app_main"`)
		assert.Contains(t, contentStr, `branch_id = "main"`)
		assert.Contains(t, contentStr, `source_branch_time = "2026-08-22T11:35:52Z"`)
		assert.NotContains(t, contentStr, `source_branch_time = "\"2026-08-22T11:35:52Z\""`)
		assert.Contains(t, contentStr, `parent = databricks_postgres_project.my_app.name`)
		assert.Contains(t, contentStr, `resource "databricks_postgres_endpoint" "my_app_main_primary"`)
		assert.Contains(t, contentStr, `endpoint_id = "primary"`)
		assert.Contains(t, contentStr, `autoscaling_limit_max_cu = 4`)
		assert.Contains(t, contentStr, `parent = databricks_postgres_branch.my_app_main.name`)
		assert.Contains(t, contentStr, `resource "databricks_postgres_database" "my_app_main_app_db"`)
		assert.Contains(t, contentStr, `database_id = "app-db"`)
		assert.Contains(t, contentStr, `postgres_database = "app_db"`)
		assert.Contains(t, contentStr, `role = databricks_postgres_role.my_app_main_app_owner.name`)
		assert.Contains(t, contentStr, `resource "databricks_postgres_role" "my_app_main_app_owner"`)
		assert.Contains(t, contentStr, `role_id = "app-owner"`)
		assert.Contains(t, contentStr, `postgres_role = "app_owner"`)
		assert.Contains(t, contentStr, `membership_roles = ["DATABRICKS_SUPERUSER"]`)
		assert.Contains(t, contentStr, `resource "databricks_postgres_cdf_config" "my_app_main_app_db_public"`)
		assert.Contains(t, contentStr, `parent = databricks_postgres_database.my_app_main_app_db.name`)
		assert.Contains(t, contentStr, `postgres_schema = "public"`)
		assert.Contains(t, contentStr, `schema = "app_replicated"`)
		assert.Contains(t, contentStr, `resource "databricks_postgres_data_api" "my_app_main_app_db_data_api"`)
		assert.Contains(t, contentStr, `db_schemas = ["public"]`)
		assert.Contains(t, contentStr, `db_max_rows = 1000`)
		assert.Contains(t, contentStr, `server_cors_allowed_origins = ["https://app.example.com"]`)
		assert.Contains(t, contentStr, `resource "databricks_postgres_catalog" "app_catalog"`)
		assert.Contains(t, contentStr, `catalog_id = "app_catalog"`)
		assert.Contains(t, contentStr, `branch = databricks_postgres_branch.my_app_main.name`)
	})
}

func TestDatabaseInstanceName(t *testing.T) {
	ic := importContextForTest()
	d := schema.TestResourceDataRaw(t, map[string]*schema.Schema{
		"name": {
			Type:     schema.TypeString,
			Required: true,
		},
	}, map[string]any{
		"id":   "test-instance",
		"name": "test-instance",
	})
	d.SetId("test-instance")

	// Create wrapper for the resource data
	wrapper := &SDKv2ResourceData{
		data:   d,
		schema: &schema.Resource{Schema: map[string]*schema.Schema{"name": {Type: schema.TypeString, Required: true}}},
	}

	name := resourcesMap["databricks_database_instance"].NameUnified(ic, wrapper)
	assert.Equal(t, "test-instance", name)
}

func TestDatabaseInstanceImport(t *testing.T) {
	ic := importContextForTest()
	ic.enableServices("lakebase,access")
	ic.meAdmin = true
	d := schema.TestResourceDataRaw(t, map[string]*schema.Schema{
		"name": {
			Type:     schema.TypeString,
			Required: true,
		},
	}, map[string]any{
		"id":   "test-instance",
		"name": "test-instance",
	})
	d.SetId("test-instance")
	r := &resource{
		ID:   "test-instance",
		Name: "test-instance",
		Data: d,
	}
	err := resourcesMap["databricks_database_instance"].Import(ic, r)
	assert.NoError(t, err)
	assert.Len(t, ic.testEmits, 1)
	assert.True(t, ic.testEmits["databricks_permissions[database_instance_test-instance] (id: /database-instances/test-instance)"])
}

func TestDatabaseInstanceIgnore(t *testing.T) {
	ic := importContextForTest()

	// Test with empty name - should be ignored
	d := schema.TestResourceDataRaw(t, map[string]*schema.Schema{
		"name": {
			Type:     schema.TypeString,
			Optional: true,
		},
	}, map[string]any{})
	d.SetId("test-instance")
	r := &resource{
		ID:   "test-instance",
		Data: d,
	}
	ignore := resourcesMap["databricks_database_instance"].Ignore(ic, r)
	assert.True(t, ignore)

	// Test with valid name - should not be ignored
	d2 := schema.TestResourceDataRaw(t, map[string]*schema.Schema{
		"name": {
			Type:     schema.TypeString,
			Optional: true,
		},
	}, map[string]any{
		"name": "test-instance",
	})
	d2.SetId("test-instance")
	r2 := &resource{
		ID:   "test-instance",
		Data: d2,
	}
	ignore2 := resourcesMap["databricks_database_instance"].Ignore(ic, r2)
	assert.False(t, ignore2)
}

func TestDatabaseInstanceExport(t *testing.T) {
	qa.HTTPFixturesApply(t, []qa.HTTPFixture{
		meAdminFixture,
		noCurrentMetastoreAttached,
		emptyPostgresProjectsFixture,
		emptyPostgresCatalogsFixture,
		{
			Method:   "GET",
			Resource: "/api/2.0/database/instances?",
			Response: database.ListDatabaseInstancesResponse{
				DatabaseInstances: []database.DatabaseInstance{
					{
						Name:                      "prod-instance",
						Capacity:                  "CU_2",
						State:                     "AVAILABLE",
						NodeCount:                 2,
						EnableReadableSecondaries: true,
						UsagePolicyId:             "policy-123",
					},
				},
			},
		},
		{
			Method:   "GET",
			Resource: "/api/2.0/database/instances/prod-instance?",
			Response: database.DatabaseInstance{
				Name:                               "prod-instance",
				Capacity:                           "CU_2",
				EffectiveCapacity:                  "CU_2",
				State:                              "AVAILABLE",
				NodeCount:                          2,
				EffectiveNodeCount:                 2,
				EnableReadableSecondaries:          true,
				EffectiveEnableReadableSecondaries: true,
				UsagePolicyId:                      "policy-123",
				EffectiveUsagePolicyId:             "policy-123",
				EffectiveCustomTags: []database.CustomTag{
					{
						Key:   "Environment",
						Value: "Production",
					},
					{
						Key:   "Team",
						Value: "DataPlatform",
					},
				},
			},
		},
		{
			Method:       "GET",
			Resource:     "/api/2.0/permissions/database-instances/prod-instance?",
			ReuseRequest: true,
			Response: entity.PermissionsEntity{
				ObjectType:        "database-instances",
				AccessControlList: []iam.AccessControlRequest{},
			},
		},
	}, func(ctx context.Context, client *common.DatabricksClient) {
		client.Config.WorkspaceID = testProviderWorkspaceID
		tmpDir := fmt.Sprintf("/tmp/tf-%s", qa.RandomName())
		defer os.RemoveAll(tmpDir)

		ic := newImportContext(client)
		ic.noFormat = true
		ic.Directory = tmpDir
		ic.enableListing("lakebase")
		ic.enableServices("lakebase")

		err := ic.Run()
		assert.NoError(t, err)

		// Verify that the database instance was generated in the Terraform code
		content, err := os.ReadFile(tmpDir + "/lakebase.tf")
		assert.NoError(t, err)
		contentStr := normalizeWhitespace(string(content))

		// Check that the resource is generated with expected fields
		assert.Contains(t, contentStr, `resource "databricks_database_instance" "prod_instance"`)
		assert.Contains(t, contentStr, `name = "prod-instance"`)
		assert.Contains(t, contentStr, `capacity = "CU_2"`)
		// These simple-type fields are automatically exported from their effective_* counterparts
		assert.Contains(t, contentStr, `node_count = 2`)
		assert.Contains(t, contentStr, `enable_readable_secondaries = true`)
		assert.Contains(t, contentStr, `usage_policy_id = "policy-123"`)
		// Note: Complex types like custom_tags require deeper Plugin Framework integration
		// The conversion logic exists but wrapper.Set() validation is blocking it
		// This is documented in COMPLEX_TYPES_HANDLING.md as a known limitation
	})
}
