package exporter

import (
	"fmt"
	"io"
	"log"
	"regexp"
	"slices"
	"strings"

	"github.com/databricks/databricks-sdk-go/service/catalog"
	"github.com/databricks/databricks-sdk-go/service/dataclassification"
	"github.com/databricks/databricks-sdk-go/service/dataquality"
	"github.com/databricks/databricks-sdk-go/service/tags"
	"github.com/databricks/databricks-sdk-go/service/vectorsearch"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"

	"github.com/databricks/terraform-provider-databricks/catalog/uc"
	"github.com/databricks/terraform-provider-databricks/common"
	"github.com/databricks/terraform-provider-databricks/products/external_location"
	"github.com/databricks/terraform-provider-databricks/products/grant"
	rfa_access_request_destinations "github.com/databricks/terraform-provider-databricks/products/rfa_access_request_destinations"
	"github.com/databricks/terraform-provider-databricks/products/storage_credential"
)

func listUcCatalogs(ic *importContext) error {
	if ic.currentMetastore == nil {
		return fmt.Errorf("there is no UC metastore information")
	}
	it := ic.workspaceClient.Catalogs.List(ic.Context, catalog.ListCatalogsRequest{})
	for it.HasNext(ic.Context) {
		v, err := it.Next(ic.Context)
		if err != nil {
			return err
		}
		switch v.CatalogType {
		case "MANAGED_CATALOG", "FOREIGN_CATALOG", "DELTASHARING_CATALOG":
			{
				name := fmt.Sprintf("%s_%s_%s", v.Name, ic.currentMetastore.Name, v.CatalogType)
				ic.EmitIfUpdatedAfterMillisAndNameMatches(&resource{
					Resource: "databricks_catalog",
					ID:       v.Name,
					Name:     nameNormalizationRegex.ReplaceAllString(name, "_"),
				}, v.Name, v.UpdatedAt, fmt.Sprintf("catalog '%s'", v.Name))
			}
		default:
			// TODO: remove this skipping - we need to emit grants for all catalogs, but
			// we need to convert these catalog types to data sources
			log.Printf("[INFO] Skipping catalog %s of type %s", v.Name, v.CatalogType)
		}
	}
	return nil
}

func importUcCatalog(ic *importContext, r *resource) error {
	var cat catalog.CatalogInfo
	s := ic.Resources["databricks_catalog"].Schema
	common.DataToStructPointer(r.Data, s, &cat)

	// TODO: convert `main` catalog into the data source as it's automatically created?
	// Emit: UC Connection, List schemas, Catalog grants, ...
	owner, catalogGrantsResource := ic.emitUCGrantsWithOwner("catalog/"+cat.Name, r)
	dependsOn := []*resource{}
	if owner != "" && owner != ic.meUserName {
		dependsOn = append(dependsOn, catalogGrantsResource)
	}
	if cat.ConnectionName != "" {
		ic.Emit(&resource{
			Resource: "databricks_connection",
			ID:       cat.MetastoreId + "|" + cat.ConnectionName,
		})
	} else if cat.ShareName == "" {
		// TODO: We need to be careful here if we add more catalog types... Really we need to have CatalogType in resource
		if ic.isServiceInListing("uc-schemas") {
			ignoredSchemas := []string{"information_schema"}
			it := ic.workspaceClient.Schemas.List(ic.Context, catalog.ListSchemasRequest{CatalogName: r.ID})
			for it.HasNext(ic.Context) {
				schema, err := it.Next(ic.Context)
				if err != nil {
					return err
				}
				if schema.CatalogType != "MANAGED_CATALOG" || slices.Contains(ignoredSchemas, schema.Name) {
					continue
				}
				ic.EmitIfUpdatedAfterMillis(&resource{
					Resource:  "databricks_schema",
					ID:        schema.FullName,
					DependsOn: dependsOn,
				}, schema.UpdatedAt, fmt.Sprintf("schema '%s'", schema.FullName))
			}
		}
	}
	if cat.IsolationMode == "ISOLATED" {
		ic.emitWorkspaceBindings("catalog", cat.Name)
	}

	// Emit RFA access request destinations if configured
	ic.emitRfaAccessRequestDestinations("CATALOG", cat.Name)

	// Emit data classification catalog config if configured
	ic.emitDataClassificationCatalogConfig(cat.Name)

	// Emit Lakewatch rules, datasources & configurations bound to the catalog
	if cat.ConnectionName == "" && cat.ShareName == "" {
		ic.emitLakewatchResources(cat.Name)
	}

	return nil
}

// emitUcSchemaDependencies emits the catalog of a schema and, for a schema with external
// secret storage, the connection that holds its secrets.
func (ic *importContext) emitUcSchemaDependencies(r *resource, catalogName string) {
	// TODO: think if we need to emit upstream dependencies in case if we're going bottom-up
	ic.Emit(&resource{
		Resource: "databricks_catalog",
		ID:       catalogName,
	})
	if connectionName, ok := r.Data.GetOk("secret_storage.0.connection_name"); ok {
		ic.emitConnectionByName(connectionName.(string))
	}
}

func importUcSchema(ic *importContext, r *resource) error {
	schemaFullName := r.ID
	catalogName := r.Data.Get("catalog_name").(string)
	schemaName := r.Data.Get("name").(string)
	owner, schemaGrantResource := ic.emitUCGrantsWithOwner("schema/"+schemaFullName, r)
	dependsOn := []*resource{}
	if owner != "" && owner != ic.meUserName {
		dependsOn = append(dependsOn, schemaGrantResource)
	}
	ic.emitUcSchemaDependencies(r, catalogName)
	if ic.isServiceInListing("uc-models") {
		it := ic.workspaceClient.RegisteredModels.List(ic.Context,
			catalog.ListRegisteredModelsRequest{
				CatalogName: catalogName,
				SchemaName:  schemaName,
			})
		for it.HasNext(ic.Context) {
			model, err := it.Next(ic.Context)
			if err != nil {
				return err // TODO: should we continue?
			}
			ic.EmitIfUpdatedAfterMillis(&resource{
				Resource:  "databricks_registered_model",
				ID:        model.FullName,
				DependsOn: dependsOn,
			}, model.UpdatedAt, fmt.Sprintf("registered model '%s'", model.FullName))
		}
	}
	if ic.isServiceInListing("uc-volumes") {
		// list volumes
		it := ic.workspaceClient.Volumes.List(ic.Context,
			catalog.ListVolumesRequest{
				CatalogName: catalogName,
				SchemaName:  schemaName,
			})
		for it.HasNext(ic.Context) {
			volume, err := it.Next(ic.Context)
			if err != nil {
				return err // TODO: should we continue?
			}
			ic.EmitIfUpdatedAfterMillis(&resource{
				Resource:  "databricks_volume",
				ID:        volume.FullName,
				DependsOn: dependsOn,
			}, volume.UpdatedAt, fmt.Sprintf("volume '%s'", volume.FullName))
		}
	}
	if ic.isServiceInListing("uc-connections") {
		// Schema-level (L3) connections live inside a schema, so they are listed per-schema via the
		// parent filter; metastore-level connections are listed separately by listUcConnections.
		it := ic.workspaceClient.Connections.List(ic.Context,
			catalog.ListConnectionsRequest{
				Parent: "schemas/" + catalogName + "." + schemaName,
			})
		for it.HasNext(ic.Context) {
			conn, err := it.Next(ic.Context)
			if err != nil {
				return err
			}
			ic.EmitIfUpdatedAfterMillis(&resource{
				Resource:  "databricks_connection",
				ID:        conn.MetastoreId + "|" + conn.FullName,
				DependsOn: dependsOn,
			}, conn.UpdatedAt, fmt.Sprintf("connection '%s'", conn.FullName))
		}
	}
	isTablesListingEnabled := ic.isServiceInListing("uc-tables")
	isOnlineTablesListingEnabled := ic.isServiceInListing("uc-online-tables")
	isVectorSearchListingEnabled := ic.isServiceInListing("vector-search")
	if isTablesListingEnabled || isOnlineTablesListingEnabled || isVectorSearchListingEnabled {
		it := ic.workspaceClient.Tables.List(ic.Context, catalog.ListTablesRequest{
			CatalogName: catalogName,
			SchemaName:  schemaName,
		})
		for it.HasNext(ic.Context) {
			table, err := it.Next(ic.Context)
			if err != nil {
				return err // TODO: should we continue?
			}
			switch table.TableType {
			case "MANAGED", "EXTERNAL", "VIEW":
				if isTablesListingEnabled {
					ic.EmitIfUpdatedAfterMillis(&resource{
						Resource:  "databricks_sql_table",
						ID:        table.FullName,
						DependsOn: dependsOn,
					}, table.UpdatedAt, fmt.Sprintf("table '%s'", table.FullName))
				}
			case "FOREIGN":
				// TODO: it's better to use SecurableKind if it will be added to the Go SDK
				switch table.DataSourceFormat {
				case "VECTOR_INDEX_FORMAT":
					if isVectorSearchListingEnabled {
						ic.Emit(&resource{
							Resource: "databricks_vector_search_index",
							ID:       table.FullName,
						})
					}
				case "MYSQL_FORMAT":
					if isOnlineTablesListingEnabled {
						ic.EmitIfUpdatedAfterMillis(&resource{
							Resource:  "databricks_online_table",
							ID:        table.FullName,
							DependsOn: dependsOn,
						}, table.UpdatedAt, fmt.Sprintf("table '%s'", table.FullName))
					}
				default:
					log.Printf("[DEBUG] Skipping foreign table %s of format %s", table.FullName, table.DataSourceFormat)
				}
			default:
				log.Printf("[DEBUG] Skipping table %s of type %s", table.FullName, table.TableType)
			}
		}
	}

	if ic.isServiceInListing("uc-secrets") {
		it := ic.workspaceClient.SecretsUc.ListSecrets(ic.Context, catalog.ListSecretsRequest{
			CatalogName: catalogName,
			SchemaName:  schemaName,
		})
		for it.HasNext(ic.Context) {
			secret, err := it.Next(ic.Context)
			if err != nil {
				return err // TODO: should we continue?
			}
			ic.Emit(&resource{
				Resource:  "databricks_secret_uc",
				ID:        secret.FullName,
				DependsOn: dependsOn,
			})
		}
	}

	// Emit RFA access request destinations if configured
	ic.emitRfaAccessRequestDestinations("SCHEMA", schemaFullName)

	return nil
}

// ucSecretReference returns a reference that replaces every `{{secrets/catalog.schema.secret}}`
// token in the attribute at path (or in each value of a map attribute) with a reference to
// the databricks_secret_uc resource.
func ucSecretReference(path string) reference {
	return reference{Path: path, Resource: "databricks_secret_uc", Match: "full_name",
		ContinueMatch: true, MultiMatch: true, MatchType: MatchRegexp, Regexp: ucSecretReferenceRegex,
		MultiMatchCaptureFunc: ucSecretNameCapture}
}

// ucSecretNameCapture looks up the secret by its lowercased name, the form in which
// emitUcSecret emits it, because UC names are case-insensitive.
func ucSecretNameCapture(value string, match []int) (start, end int, lookupValue string, ok bool) {
	if len(match) < 4 || match[2] < 0 {
		return 0, 0, "", false
	}
	return match[2], match[3], strings.ToLower(value[match[2]:match[3]]), true
}

// emitUcSecret emits the databricks_secret_uc with the given three-level name. UC names are
// case-insensitive, so the name is lowercased to emit each secret only once.
func (ic *importContext) emitUcSecret(fullName string) {
	if ucSecretFullNameRegex.MatchString(fullName) {
		ic.Emit(&resource{
			Resource: "databricks_secret_uc",
			ID:       strings.ToLower(fullName),
		})
	}
}

// emitUcSecretsFromString emits the databricks_secret_uc for every
// `{{secrets/catalog.schema.secret}}` token in v.
func (ic *importContext) emitUcSecretsFromString(v string) {
	for _, m := range ucSecretReferenceRegex.FindAllStringSubmatch(v, -1) {
		ic.emitUcSecret(m[1])
	}
}

// emitUcSecretsFromMap emits the UC secrets referenced in the values of a map attribute.
func (ic *importContext) emitUcSecretsFromMap(m any) {
	values, ok := m.(map[string]any)
	if !ok {
		return
	}
	for _, v := range values {
		if s, ok := v.(string); ok {
			ic.emitUcSecretsFromString(s)
		}
	}
}

func importUcSecret(ic *importContext, r *resource) error {
	// The secret may be emitted from a resource that refers to it, so emit its schema too.
	if parts := strings.SplitN(r.ID, ".", 3); len(parts) == 3 {
		schemaFullName := parts[0] + "." + parts[1]
		ic.Emit(ic.ucSchemaOfSecret(parts[0], schemaFullName))
		ic.addUcSchemaGrantsDependency(r, schemaFullName)
	}
	// The `value` field is input-only and not returned by the read API, so it's always
	// generated as a variable reference (see the `value` entry in Depends). When the
	// `-export-secrets` flag is set, we fetch the actual value and populate the variable;
	// otherwise the variable is emitted empty for the user to fill in.
	if ic.exportSecrets {
		resp, err := ic.workspaceClient.SecretsUc.GetSecret(ic.Context, catalog.GetSecretRequest{
			FullName:     r.ID,
			IncludeValue: true,
		})
		if err != nil {
			// Reading the value requires the READ_SECRET privilege, which the caller may
			// not have for every secret. Don't fail the whole resource export in that case:
			// the value is still emitted as a variable for the user to fill in manually.
			log.Printf("[WARN] Can't read value of the UC secret %s: %s", r.ID, err.Error())
			return nil
		}
		varName := ic.generateVariableName("value", ic.ResourceName(r))
		ic.addTfVar(varName, resp.EffectiveValue)
	}
	return nil
}

// ucSchemaOfSecret returns the schema to emit for a secret emitted from a resource that refers
// to it. Like the schemas that importUcCatalog lists, it depends on the catalog grants when the
// catalog is owned by someone else. A schema emitted first from the catalog listing is kept by
// Emit, and it has the same dependency.
func (ic *importContext) ucSchemaOfSecret(catalogName, schemaFullName string) *resource {
	schemaResource := &resource{Resource: "databricks_schema", ID: schemaFullName}
	if !ic.isServiceEnabled("uc-grants") || ic.meUserName == "" {
		return schemaResource
	}
	catalogInfo, err := ic.workspaceClient.Catalogs.GetByName(ic.Context, catalogName)
	if err != nil {
		log.Printf("[WARN] Can't read the catalog %s: %s", catalogName, err.Error())
		return schemaResource
	}
	if catalogInfo.Owner != "" && catalogInfo.Owner != ic.meUserName {
		schemaResource.DependsOn = []*resource{{Resource: "databricks_grants", ID: "catalog/" + catalogName}}
	}
	return schemaResource
}

// addUcSchemaGrantsDependency makes r depend on the grants of its schema when the schema
// is owned by someone else, as importUcSchema does for the objects it lists. A resource
// emitted from a resource that refers to it doesn't get that dependency from the listing.
func (ic *importContext) addUcSchemaGrantsDependency(r *resource, schemaFullName string) {
	if !ic.isServiceEnabled("uc-grants") || ic.meUserName == "" {
		return
	}
	for _, dr := range r.DependsOn {
		if dr.Resource == "databricks_grants" && dr.ID == "schema/"+schemaFullName {
			return
		}
	}
	schemaInfo, err := ic.workspaceClient.Schemas.GetByFullName(ic.Context, schemaFullName)
	if err != nil {
		log.Printf("[WARN] Can't read the schema %s: %s", schemaFullName, err.Error())
		return
	}
	if schemaInfo.Owner != "" && schemaInfo.Owner != ic.meUserName {
		r.DependsOn = append(r.DependsOn, &resource{Resource: "databricks_grants", ID: "schema/" + schemaFullName})
	}
}

func importUcVolume(ic *importContext, r *resource) error {
	volumeFullName := r.ID
	ic.emitUCGrantsWithOwner("volume/"+volumeFullName, r)

	schemaFullName := r.Data.Get("catalog_name").(string) + "." + r.Data.Get("schema_name").(string)
	ic.Emit(&resource{
		Resource: "databricks_schema",
		ID:       schemaFullName,
	})

	// Emit RFA access request destinations if configured
	ic.emitRfaAccessRequestDestinations("VOLUME", volumeFullName)

	return nil
}

// TODO: Should we try to make name unique?
// TODO: do we need to emit principals? Maybe only on account level? See comment for the owner...
func importUcGrants(ic *importContext, r *resource) error {
	if ic.meUserName == "" {
		return nil
	}
	// https://docs.databricks.com/en/data-governance/unity-catalog/manage-privileges/privileges.html#privilege-types-by-securable-object-in-unity-catalog
	var newPrivileges []string
	for k, v := range grantsPrivilegesToAdd {
		if r.Data.Get(k).(string) != "" {
			newPrivileges = append(newPrivileges, v...)
			break
		}
	}
	if len(newPrivileges) == 0 {
		return nil
	}

	owner, found := r.GetExtraData("owner")
	if !found || owner == "" || owner == ic.meUserName {
		// We don't need to change permissions if owner isn't set, or it's the same user
		return nil
	}

	var pList grant.PermissionsList
	s := ic.Resources["databricks_grants"].Schema
	common.DataToStructPointer(r.Data, s, &pList)
	foundExisting := false
	for i, v := range pList.Assignments {
		if v.Principal == ic.meUserName {
			pList.Assignments[i].Privileges = append(pList.Assignments[i].Privileges, newPrivileges...)
			slices.Sort(pList.Assignments[i].Privileges)
			pList.Assignments[i].Privileges = slices.Compact(pList.Assignments[i].Privileges)
			foundExisting = true
			break
		}
	}
	if !foundExisting {
		pList.Assignments = append(pList.Assignments, grant.PrivilegeAssignment{
			Principal:  ic.meUserName,
			Privileges: newPrivileges,
		})
	}
	return common.StructToData(pList, s, r.Data)
}

func importUcStorageCredential(ic *importContext, r *resource) error {
	if r.ID == "__databricks_managed_storage_credential" {
		// it's created by default and can't be imported
		// TODO: add check for "securable_kind":"STORAGE_CREDENTIAL_DB_AWS_IAM" when we get it in the credential
		r.Mode = "data"
		data := storage_credential.ResourceStorageCredential().ToResource().TestResourceData()
		obj := uc.StorageCredentialInfo{Name: r.ID}
		r.Data = ic.generateNewData(data, "databricks_storage_credential", r.ID, obj)
	}
	ic.emitUCGrantsWithOwner("storage_credential/"+r.ID, r)
	if r.Data != nil {
		isolationMode := r.Data.Get("isolation_mode").(string)
		if isolationMode == "ISOLATION_MODE_ISOLATED" {
			ic.emitWorkspaceBindings("storage_credential", r.ID)
		}
	}

	// Emit RFA access request destinations if configured
	ic.emitRfaAccessRequestDestinations("STORAGE_CREDENTIAL", r.ID)
	return nil
}

func listUcStorageCredentials(ic *importContext) error {
	it := ic.workspaceClient.StorageCredentials.List(ic.Context, catalog.ListStorageCredentialsRequest{})
	for it.HasNext(ic.Context) {
		v, err := it.Next(ic.Context)
		if err != nil {
			return err
		}
		ic.EmitIfUpdatedAfterMillisAndNameMatches(&resource{
			Resource: "databricks_storage_credential",
			ID:       v.Name,
		}, v.Name, v.UpdatedAt, fmt.Sprintf("storage credential %s", v.Name))
	}
	return nil
}

func importUcCredential(ic *importContext, r *resource) error {
	ic.emitUCGrantsWithOwner("credential/"+r.ID, r)
	if r.Data != nil {
		isolationMode := r.Data.Get("isolation_mode").(string)
		if isolationMode == "ISOLATION_MODE_ISOLATED" {
			purpose := r.Data.Get("purpose").(string)
			switch purpose {
			case "SERVICE":
				ic.emitWorkspaceBindings("credential", r.ID)
			case "STORAGE":
				ic.emitWorkspaceBindings("storage_credential", r.ID)
			}
		}
	}

	// Emit RFA access request destinations if configured
	ic.emitRfaAccessRequestDestinations("CREDENTIAL", r.ID)

	return nil
}

func listUcCredentials(ic *importContext) error {
	it := ic.workspaceClient.Credentials.ListCredentials(ic.Context, catalog.ListCredentialsRequest{})
	for it.HasNext(ic.Context) {
		v, err := it.Next(ic.Context)
		if err != nil {
			return err
		}
		if v.Purpose == catalog.CredentialPurposeStorage {
			continue // we're handling storage credentials separately
		}
		ic.EmitIfUpdatedAfterMillisAndNameMatches(&resource{
			Resource: "databricks_credential",
			ID:       v.Name,
		}, v.Name, v.UpdatedAt, fmt.Sprintf("credential %s", v.Name))
	}
	return nil
}

func (ic *importContext) emitUCGrantsWithOwner(id string, parentResource *resource) (string, *resource) {
	gr := &resource{
		Resource: "databricks_grants",
		ID:       id,
	}
	var owner string
	if parentResource.Data != nil {
		ignoreFunc := ic.Importables[parentResource.Resource].Ignore
		if ignoreFunc != nil && ignoreFunc(ic, parentResource) {
			return "", nil
		}
		ownerRaw, ok := parentResource.Data.GetOk("owner")
		if ok {
			gr.AddExtraData("owner", ownerRaw)
			owner = ownerRaw.(string)
			emitUserSpOrGroup(ic, owner)
		}
	}
	ic.Emit(gr)
	return owner, gr
}

var (
	emailDomainRegex = regexp.MustCompile(`^.*@[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])(?:\.[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?)+\.?$`)
)

func emitUserSpOrGroup(ic *importContext, userOrSOrGroupPName string) {
	if common.StringIsUUID(userOrSOrGroupPName) {
		ic.Emit(&resource{
			Resource:  "databricks_service_principal",
			Attribute: "application_id",
			Value:     userOrSOrGroupPName,
		})
	} else if emailDomainRegex.MatchString(userOrSOrGroupPName) {
		ic.Emit(&resource{
			Resource:  "databricks_user",
			Attribute: "user_name",
			Value:     userOrSOrGroupPName,
		})
	} else {
		ic.Emit(&resource{
			Resource:  "databricks_group",
			Attribute: "display_name",
			Value:     userOrSOrGroupPName,
		})
	}
}

func shouldOmitForUnityCatalog(ic *importContext, pathString string, as *schema.Schema, d *schema.ResourceData, r *resource) bool {
	if pathString == "owner" {
		return d.Get(pathString).(string) == ""
	}
	return defaultShouldOmitFieldFunc(ic, pathString, as, d, r)
}

func shouldOmitWithIsolationMode(ic *importContext, pathString string, as *schema.Schema, d *schema.ResourceData, r *resource) bool {
	if pathString == "isolation_mode" {
		return d.Get(pathString).(string) != "ISOLATION_MODE_ISOLATED"
	}
	return shouldOmitForUnityCatalog(ic, pathString, as, d, r)
}

// resourceGetString reads a string attribute from a resource, working for both SDKv2
// (via res.Data) and Plugin Framework (via res.DataWrapper) resources. It returns an
// empty string if the attribute is missing or not a string.
func resourceGetString(res *resource, key string) string {
	if res.DataWrapper != nil {
		v, _ := res.DataWrapper.Get(key).(string)
		return v
	}
	if res.Data != nil {
		v, _ := res.Data.Get(key).(string)
		return v
	}
	return ""
}

func createIsMatchingCatalogAndSchema(catalog_name_attr, schema_name_attr string) func(ic *importContext, res *resource,
	ra *resourceApproximation, origPath string) bool {
	return func(ic *importContext, res *resource, ra *resourceApproximation, origPath string) bool {
		// catalog and schema names for the source resource. We need to copy the original catalog_name_attr
		// to a new variable because we're going to modify it
		new_catalog_name_attr := catalog_name_attr
		if strings.HasSuffix(origPath, "."+schema_name_attr) {
			new_catalog_name_attr = strings.TrimSuffix(origPath, schema_name_attr) + catalog_name_attr
		}
		res_catalog_name := resourceGetString(res, new_catalog_name_attr)
		res_schema_name := resourceGetString(res, origPath)
		// In some cases catalog or schema name could be empty, like, in non-UC DLT pipelines, so we need to skip it
		if res_catalog_name == "" || res_schema_name == "" {
			return false
		}
		// catalog and schema names for target resource approximation
		ra_catalog_name, cat_found := ra.Get("catalog_name")
		ra_schema_name, schema_found := ra.Get("name")
		if !cat_found || !schema_found {
			log.Printf("[WARN] Can't find attributes in approximation: %s %s, catalog='%v' (found? %v) schema='%v' (found? %v). Resource: %s, catalog='%s', schema='%s'",
				ra.Type, ra.Name, ra_catalog_name, cat_found, ra_schema_name, schema_found, res.Resource, res_catalog_name, res_schema_name)
			return false
		}
		result := ra_catalog_name.(string) == res_catalog_name && ra_schema_name.(string) == res_schema_name
		return result

	}
}

func createIsMatchingCatalogAndSchemaAndTable(catalog_name_attr, schema_name_attr, table_name_attr string) func(ic *importContext, res *resource,
	ra *resourceApproximation, origPath string) bool {
	return func(ic *importContext, res *resource, ra *resourceApproximation, origPath string) bool {
		// catalog and schema names for the source resource. We need to copy the original catalog_name_attr
		// to a new variable because we're going to modify it
		new_catalog_name_attr := catalog_name_attr
		new_schema_name_attr := schema_name_attr
		if strings.HasSuffix(origPath, "."+table_name_attr) {
			prefix := strings.TrimSuffix(origPath, table_name_attr)
			new_catalog_name_attr = prefix + catalog_name_attr
			new_schema_name_attr = prefix + schema_name_attr
		}
		res_catalog_name := resourceGetString(res, new_catalog_name_attr)
		res_schema_name := resourceGetString(res, new_schema_name_attr)
		res_table_name := resourceGetString(res, origPath)
		// In some cases catalog or schema name could be empty, like, in non-UC DLT pipelines, so we need to skip it
		if res_catalog_name == "" || res_schema_name == "" || res_table_name == "" {
			return false
		}
		// catalog and schema names for target resource approximation
		ra_catalog_name, cat_found := ra.Get("catalog_name")
		ra_schema_name, schema_found := ra.Get("schema_name")
		ra_table_name, table_found := ra.Get("name")
		if !cat_found || !schema_found || !table_found {
			log.Printf("[WARN] Can't find attributes in approximation: %s %s, catalog='%v' (found? %v) schema='%v' (found? %v) table='%v' (found? %v). Resource: %s, catalog='%s', schema='%s', table='%s'",
				ra.Type, ra.Name, ra_catalog_name, cat_found, ra_schema_name, schema_found, ra_table_name,
				table_found, res.Resource, res_catalog_name, res_schema_name, res_table_name)
			return false
		}
		result := ra_catalog_name.(string) == res_catalog_name && ra_schema_name.(string) == res_schema_name && ra_table_name.(string) == res_table_name
		return result

	}
}

func (ic *importContext) emitWorkspaceBindings(securableType, securableName string) {
	bindings, err := ic.workspaceClient.WorkspaceBindings.GetBindingsAll(ic.Context, catalog.GetBindingsRequest{
		SecurableName: securableName,
		SecurableType: string(securableType),
	})
	if err != nil {
		log.Printf("[ERROR] listing %s bindings for %s: %s", securableType, securableName, err.Error())
		return
	}
	for _, binding := range bindings {
		id := fmt.Sprintf("%d|%s|%s", binding.WorkspaceId, securableType, securableName)
		// We were creating Data instance explicitly because of the bug in the databricks_catalog_workspace_binding
		// implementation. Technically, after the fix is merged we can remove this, but we're keeping it as-is now
		// to decrease a number of API calls.
		d := ic.Resources["databricks_workspace_binding"].Data(
			&terraform.InstanceState{
				ID: id,
				Attributes: map[string]string{
					"workspace_id":   fmt.Sprintf("%d", binding.WorkspaceId),
					"securable_type": securableType,
					"securable_name": securableName,
					"binding_type":   binding.BindingType.String(),
				},
			})
		ic.Emit(&resource{
			Resource: "databricks_workspace_binding",
			ID:       id,
			Name:     fmt.Sprintf("%s_%s_ws_%d", securableType, securableName, binding.WorkspaceId),
			Data:     d,
		})
	}
}

func isMatchingSecurableTypeAndName(ic *importContext, res *resource, ra *resourceApproximation, origPath string) bool {
	res_securable_type := res.Data.Get("securable_type").(string)
	res_securable_name := res.Data.Get("securable_name").(string)
	ra_name, _ := ra.Get("name")
	return ra.Type == ("databricks_"+res_securable_type) && ra_name.(string) == res_securable_name
}

func isMatchingAllowListArtifact(ic *importContext, res *resource, ra *resourceApproximation, origPath string) bool {
	objPath := strings.Replace(origPath, ".artifact", ".match_type", 1)
	matchType, ok := res.Data.GetOk(objPath)
	artifactType := res.Data.Get("artifact_type").(string)
	return ok && matchType.(string) == "PREFIX_MATCH" && (artifactType == "LIBRARY_JAR" || artifactType == "INIT_SCRIPT")
}

func importUcExternalLocation(ic *importContext, r *resource) error {
	if r.ID == dbManagedExternalLocation {
		// it's created by default and can't be imported
		// TODO: add check for "securable_kind":"EXTERNAL_LOCATION_DB_STORAGE" when we get it in the credential
		r.Mode = "data"
		data := external_location.ResourceExternalLocation().ToResource().TestResourceData()
		obj := external_location.ExternalLocationInfo{ExternalLocationInfo: catalog.ExternalLocationInfo{Name: r.ID}}
		r.Data = ic.generateNewData(data, "databricks_external_location", r.ID, obj)
	}
	ic.emitUCGrantsWithOwner("external_location/"+r.ID, r)
	credentialName := r.Data.Get("credential_name").(string)
	ic.Emit(&resource{
		Resource: "databricks_storage_credential",
		ID:       credentialName,
	})

	// Emit RFA access request destinations if configured
	ic.emitRfaAccessRequestDestinations("EXTERNAL_LOCATION", r.ID)

	if r.Data != nil {
		isolationMode := r.Data.Get("isolation_mode").(string)
		if isolationMode == "ISOLATION_MODE_ISOLATED" {
			ic.emitWorkspaceBindings("external_location", r.ID)
		}
	}
	// r.AddDependsOn(&resource{Resource: "databricks_grants", ID: "storage_credential/" + credentialName})
	return nil
}

func listUcExternalLocations(ic *importContext) error {
	it := ic.workspaceClient.ExternalLocations.List(ic.Context, catalog.ListExternalLocationsRequest{})
	for it.HasNext(ic.Context) {
		v, err := it.Next(ic.Context)
		if err != nil {
			return err
		}
		if v.Name != "metastore_default_location" {
			ic.EmitIfUpdatedAfterMillisAndNameMatches(&resource{
				Resource: "databricks_external_location",
				ID:       v.Name,
			}, v.Name, v.UpdatedAt, fmt.Sprintf("external location %s", v.Name))
		}
	}
	return nil
}

func listUcConnections(ic *importContext) error {
	it := ic.workspaceClient.Connections.List(ic.Context, catalog.ListConnectionsRequest{})
	for it.HasNext(ic.Context) {
		conn, err := it.Next(ic.Context)
		if err != nil {
			return err
		}
		ic.EmitIfUpdatedAfterMillisAndNameMatches(&resource{
			Resource: "databricks_connection",
			// full_name (not the leaf name) so a schema-level connection's exported id is importable.
			ID: conn.MetastoreId + "|" + conn.FullName,
		}, conn.Name, conn.UpdatedAt, fmt.Sprintf("connection '%s'", conn.Name))
	}
	return nil
}

func listUcMetastores(ic *importContext) error {
	it := ic.accountClient.Metastores.List(ic.Context)
	for it.HasNext(ic.Context) {
		mstore, err := it.Next(ic.Context)
		if err != nil {
			return err
		}
		ic.EmitIfUpdatedAfterMillisAndNameMatches(&resource{
			Resource: "databricks_metastore",
			ID:       mstore.MetastoreId,
		}, mstore.Name, mstore.UpdatedAt, fmt.Sprintf("metastore '%s'", mstore.Name))
	}
	return nil
}

func importUcMetastores(ic *importContext, r *resource) error {
	ic.emitUCGrantsWithOwner("metastore/"+r.ID, r)

	// Emit RFA access request destinations if configured
	ic.emitRfaAccessRequestDestinations("METASTORE", r.ID)

	if ic.accountLevel {
		// emit metastore assignments
		assignments, err := ic.accountClient.MetastoreAssignments.ListByMetastoreId(ic.Context, r.ID)
		if err == nil {
			for _, workspaceID := range assignments.WorkspaceIds {
				ic.Emit(&resource{
					Resource: "databricks_metastore_assignment",
					ID:       fmt.Sprintf("%d|%s", workspaceID, r.ID),
				})
			}
		} else {
			log.Printf("[ERROR] listing metastore assignments: %s", err.Error())
		}
		// TODO: emit storage credentials associated with specific metastores, but we'll need to solve
		// a problem of importing a resource... This will require to changing ID from name to metastore ID + name.
	}
	return nil
}

func importUcVolumeFile(ic *importContext, r *resource) error {
	parts := strings.Split(r.ID, "/")
	// Converting /Volumes/<catalog>/<schema>/<table>/<file> to <catalog>.<schema>.<table>
	if len(parts) > 5 {
		volumeId := strings.Join(parts[2:5], ".")
		ic.Emit(&resource{
			Resource: "databricks_volume",
			ID:       volumeId,
		})
		// r.AddDependsOn(&resource{Resource: "databricks_grants", ID: "volume/" + volumeId})
	}

	// download & store file
	resp, err := ic.workspaceClient.Files.DownloadByFilePath(ic.Context, r.ID)
	if err != nil {
		return err
	}
	// write file
	fileName := ic.prefix + fileNameNormalizationRegex.ReplaceAllString(strings.TrimPrefix(r.ID, "/Volumes/"), "_")
	local, relativeName, err := ic.createFileIn("uc_files", fileName)
	if err != nil {
		return err
	}
	defer local.Close()
	defer resp.Contents.Close()
	_, err = io.Copy(local, resp.Contents)
	if err != nil {
		return err
	}
	r.Data.Set("source", relativeName)
	r.Data.Set("path", r.ID)

	return nil
}

func listSystemSchemas(ic *importContext) error {
	if ic.currentMetastore == nil {
		return fmt.Errorf("there is no UC metastore information")
	}
	currentMetastore := ic.currentMetastore.MetastoreId
	systemSchemas, err := ic.workspaceClient.SystemSchemas.ListAll(ic.Context,
		catalog.ListSystemSchemasRequest{MetastoreId: currentMetastore})
	if err != nil {
		return err
	}
	for _, v := range systemSchemas {
		if v.Schema == "information_schema" || v.Schema == "__internal_logging" {
			continue
		}
		if v.State == "ENABLE_COMPLETED" || v.State == "ENABLE_INITIALIZED" {
			id := fmt.Sprintf("%s|%s", currentMetastore, v.Schema)
			data := ic.Resources["databricks_system_schema"].Data(
				&terraform.InstanceState{
					ID: id,
					Attributes: map[string]string{
						"metastore_id": currentMetastore,
						"schema":       v.Schema,
					},
				})
			ic.Emit(&resource{
				Resource: "databricks_system_schema",
				ID:       id,
				Data:     data,
				Name:     nameNormalizationRegex.ReplaceAllString(id, "_"),
			})
		} else {
			log.Printf("[DEBUG] Skipping system schema %s with state %s", v.Schema, v.State)
		}
	}
	return nil
}

func listArtifactAllowLists(ic *importContext) error {
	if ic.currentMetastore == nil {
		return fmt.Errorf("there is no UC metastore information")
	}
	artifactTypes := []string{"INIT_SCRIPT", "LIBRARY_JAR", "LIBRARY_MAVEN"}
	for _, v := range artifactTypes {
		id := fmt.Sprintf("%s|%s", ic.currentMetastore.MetastoreId, v)
		name := fmt.Sprintf("%s_%s_%s", v, ic.currentMetastore.Name, ic.currentMetastore.MetastoreId[:8])
		ic.Emit(&resource{
			Resource: "databricks_artifact_allowlist",
			ID:       id,
			Name:     nameNormalizationRegex.ReplaceAllString(name, "_"),
		})
	}
	return nil
}

func listTagPolicies(ic *importContext) error {
	tagPolicies, err := ic.workspaceClient.TagPolicies.ListTagPoliciesAll(ic.Context, tags.ListTagPoliciesRequest{})
	if err != nil {
		return err
	}
	i := 0
	for _, tagPolicy := range tagPolicies {
		i++
		if !ic.MatchesName(tagPolicy.TagKey) {
			continue
		}
		ic.Emit(&resource{
			Resource: "databricks_tag_policy",
			ID:       tagPolicy.TagKey,
		})
		if i%50 == 0 {
			log.Printf("[INFO] Imported %d Tag Policies", i)
		}
	}
	log.Printf("[INFO] Listed %d Tag Policies", i)
	return nil
}

func importSqlTable(ic *importContext, r *resource) error {
	tableFullName := r.ID
	ic.emitUCGrantsWithOwner("table/"+tableFullName, r)
	schemaFullName := r.Data.Get("catalog_name").(string) + "." + r.Data.Get("schema_name").(string)
	ic.Emit(&resource{
		Resource: "databricks_schema",
		ID:       schemaFullName,
	})

	// Emit RFA access request destinations if configured
	ic.emitRfaAccessRequestDestinations("TABLE", tableFullName)

	return nil
}

// emitRfaAccessRequestDestinations emits databricks_rfa_access_request_destinations resource
// for a given securable if it has access request destinations configured.
// This is a reusable function that can be called from Import functions of various UC resources.
func (ic *importContext) emitRfaAccessRequestDestinations(securableType, fullName string) {
	if !ic.isServiceEnabled("uc-rfa") {
		return
	}

	// Access request destinations are a workspace-level API, so there's no workspace
	// client in account-level exports. Skip instead of dereferencing a nil client.
	if ic.workspaceClient == nil {
		log.Printf("[DEBUG] Skipping RFA access request destinations for %s %s: no workspace client (account-level export)", securableType, fullName)
		return
	}

	// Try to get access request destinations for this securable
	destinations, err := ic.workspaceClient.Rfa.GetAccessRequestDestinations(ic.Context, catalog.GetAccessRequestDestinationsRequest{
		SecurableType: securableType,
		FullName:      fullName,
	})

	if err != nil {
		// Don't log error - most securables won't have destinations configured
		log.Printf("[DEBUG] No access request destinations for %s %s: %v", securableType, fullName, err)
		return
	}

	// Only emit if there are actual destinations configured
	if destinations != nil && len(destinations.Destinations) > 0 {
		log.Printf("[DEBUG] Emitting RFA access request destinations for %s %s", securableType, fullName)
		ic.Emit(&resource{
			Resource: "databricks_rfa_access_request_destinations",
			ID:       fmt.Sprintf("%s,%s", securableType, fullName),
		})
	}
}

func importRfaAccessRequestDestinations(ic *importContext, r *resource) error {
	// The resource is a Plugin Framework resource, so we need to convert its state
	var accessRequestDests catalog.AccessRequestDestinations
	if err := convertPluginFrameworkToGoSdk(ic, r.DataWrapper,
		rfa_access_request_destinations.AccessRequestDestinations{}, &accessRequestDests); err != nil {
		return err
	}

	// Emit dependencies based on destination types
	for _, dest := range accessRequestDests.Destinations {
		switch dest.DestinationType {
		case "EMAIL":
			// For EMAIL destinations, emit user or service principal
			if dest.DestinationId != "" {
				ic.emitUserOrServicePrincipal(dest.DestinationId)
			}
		case "SLACK", "MICROSOFT_TEAMS", "GENERIC_WEBHOOK":
			// These reference notification destinations
			if dest.DestinationId != "" {
				ic.Emit(&resource{
					Resource: "databricks_notification_destination",
					ID:       dest.DestinationId,
				})
			}
		}
	}

	return nil
}

// dataClassificationCatalogName extracts the catalog name from a data classification
// catalog config resource name in the format `catalogs/{catalog_name}/config`.
// It returns an empty string if the name doesn't match the expected format.
func dataClassificationCatalogName(name string) string {
	if strings.HasPrefix(name, "catalogs/") && strings.HasSuffix(name, "/config") {
		return strings.TrimSuffix(strings.TrimPrefix(name, "catalogs/"), "/config")
	}
	return ""
}

// emitDataClassificationCatalogConfig emits databricks_data_classification_catalog_config
// resource for a given catalog if a data classification configuration exists for it.
// There is no list API, so this is called from the databricks_catalog Import function.
func (ic *importContext) emitDataClassificationCatalogConfig(catalogName string) {
	if !ic.isServiceEnabled("uc-data-classification") {
		return
	}
	name := fmt.Sprintf("catalogs/%s/config", catalogName)
	_, err := ic.workspaceClient.DataClassification.GetCatalogConfig(ic.Context,
		dataclassification.GetCatalogConfigRequest{Name: name})
	if err != nil {
		// Most catalogs won't have a data classification config configured.
		log.Printf("[DEBUG] No data classification config for catalog %s: %v", catalogName, err)
		return
	}
	ic.Emit(&resource{
		Resource: "databricks_data_classification_catalog_config",
		ID:       name,
	})
}

func importDataClassificationCatalogConfig(ic *importContext, r *resource) error {
	// The read API doesn't return the `parent` field (it's only part of the create
	// request), so we derive it from the resource name (`catalogs/{catalog_name}/config`)
	// and set it explicitly. This also lets the `parent` -> databricks_catalog reference
	// resolve during code generation. The parent catalog itself doesn't need to be emitted
	// here: this resource is only emitted from the databricks_catalog Import function, so
	// the catalog is always already in scope.
	catalogName := dataClassificationCatalogName(r.ID)
	if catalogName == "" {
		return fmt.Errorf("unexpected data classification config name: %s", r.ID)
	}
	if r.DataWrapper != nil {
		if err := r.DataWrapper.Set("parent", "catalogs/"+catalogName); err != nil {
			return err
		}
	}
	return nil
}

// createIsMatchingSecurableType creates an IsValidApproximation function that checks if the
// securable.type field matches the expected securable type for a given resource type.
// This is used to disambiguate when there are objects with the same name but different types
// (e.g., a catalog and a credential with the same name).
func createIsMatchingSecurableType(expectedSecurableType string) func(ic *importContext, res *resource,
	ra *resourceApproximation, origPath string) bool {
	return func(ic *importContext, res *resource, ra *resourceApproximation, origPath string) bool {
		// Get the securable.type from the RFA resource using DataWrapper (Plugin Framework)
		if res.DataWrapper == nil {
			log.Printf("[DEBUG] DataWrapper is nil for resource %s", res.Resource)
			return false
		}

		securableTypeValue := res.DataWrapper.Get("securable.type")
		if securableTypeValue == nil {
			log.Printf("[DEBUG] securable.type is nil for resource %s", res.Resource)
			return false
		}

		securableType, ok := securableTypeValue.(string)
		if !ok {
			log.Printf("[DEBUG] securable.type is not a string for resource %s: %T", res.Resource, securableTypeValue)
			return false
		}

		match := securableType == expectedSecurableType
		log.Printf("[DEBUG] Matching securable type for %s: expected=%s, actual=%s, match=%v",
			res.Resource, expectedSecurableType, securableType, match)
		return match
	}
}

func listDataQualityMonitors(ic *importContext) error {
	it := ic.workspaceClient.DataQuality.ListMonitor(ic.Context, dataquality.ListMonitorRequest{})
	for it.HasNext(ic.Context) {
		monitor, err := it.Next(ic.Context)
		if err != nil {
			return err
		}
		ic.Emit(&resource{
			Resource: "databricks_data_quality_monitor",
			ID:       fmt.Sprintf("%s,%s", monitor.ObjectType, monitor.ObjectId),
		})
	}
	return nil
}

func listVectorSearchEndpoints(ic *importContext) error {
	endpoints, err := ic.workspaceClient.VectorSearchEndpoints.ListEndpointsAll(ic.Context, vectorsearch.ListEndpointsRequest{})
	if err != nil {
		log.Printf("[ERROR] listing vector search endpoints: %s", err.Error())
		return err
	}
	for _, ep := range endpoints {
		ic.EmitIfUpdatedAfterMillisAndNameMatches(&resource{
			Resource: "databricks_vector_search_endpoint",
			ID:       ep.Name,
		}, ep.Name, ep.LastUpdatedTimestamp, fmt.Sprintf("vector search endpoint '%s'", ep.Name))
	}
	return nil
}

func importVectorSearchEndpoint(ic *importContext, r *resource) error {
	indexes, err := ic.workspaceClient.VectorSearchIndexes.ListIndexesAll(ic.Context, vectorsearch.ListIndexesRequest{
		EndpointName: r.ID,
	})
	if err != nil {
		log.Printf("[ERROR] listing vector search indexes for endpoint %s: %s", r.ID, err.Error())
		return err
	}
	for _, idx := range indexes {
		ic.Emit(&resource{
			Resource: "databricks_vector_search_index",
			ID:       idx.Name,
		})
	}
	return nil
}

func importVectorSearchIndex(ic *importContext, r *resource) error {
	ic.emitUCGrantsWithOwner("table/"+r.ID, r)
	s := ic.Resources["databricks_vector_search_index"].Schema
	var vsi vectorsearch.VectorIndex
	common.DataToStructPointer(r.Data, s, &vsi)
	if vsi.EndpointName != "" {
		ic.Emit(&resource{
			Resource: "databricks_vector_search_endpoint",
			ID:       vsi.EndpointName,
		})
	}
	if vsi.DeltaSyncIndexSpec != nil {
		ic.Emit(&resource{
			Resource: "databricks_sql_table",
			ID:       vsi.DeltaSyncIndexSpec.SourceTable,
		})
		if vsi.DeltaSyncIndexSpec.EmbeddingWritebackTable != "" {
			ic.Emit(&resource{
				Resource: "databricks_sql_table",
				ID:       vsi.DeltaSyncIndexSpec.EmbeddingWritebackTable,
			})
		}
		for _, col := range vsi.DeltaSyncIndexSpec.EmbeddingSourceColumns {
			if col.EmbeddingModelEndpointName != "" {
				ic.Emit(&resource{
					Resource: "databricks_model_serving",
					ID:       col.EmbeddingModelEndpointName,
				})
			}
			if col.ModelEndpointNameForQuery != "" {
				ic.Emit(&resource{
					Resource: "databricks_model_serving",
					ID:       col.ModelEndpointNameForQuery,
				})
			}
		}
	}
	if vsi.DirectAccessIndexSpec != nil {
		for _, col := range vsi.DirectAccessIndexSpec.EmbeddingSourceColumns {
			if col.EmbeddingModelEndpointName != "" {
				ic.Emit(&resource{
					Resource: "databricks_model_serving",
					ID:       col.EmbeddingModelEndpointName,
				})
			}
			if col.ModelEndpointNameForQuery != "" {
				ic.Emit(&resource{
					Resource: "databricks_model_serving",
					ID:       col.ModelEndpointNameForQuery,
				})
			}
		}
	}
	return nil
}
