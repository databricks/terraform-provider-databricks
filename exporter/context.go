package exporter

import (
	"bufio"
	"context"
	"crypto/md5"
	"encoding/json"
	"fmt"
	"log"
	"maps"
	"os"
	"os/exec"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/databricks/databricks-sdk-go"
	"github.com/databricks/databricks-sdk-go/config"
	"github.com/databricks/databricks-sdk-go/service/catalog"
	"github.com/databricks/databricks-sdk-go/service/compute"
	"github.com/databricks/databricks-sdk-go/service/iam"
	"github.com/databricks/databricks-sdk-go/service/lakewatch"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	frameworkresource "github.com/hashicorp/terraform-plugin-framework/resource"
	frameworkschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	sdkv2diag "github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"

	"github.com/databricks/terraform-provider-databricks/commands"
	"github.com/databricks/terraform-provider-databricks/common"
	"github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw"
	"github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw/converters"
	"github.com/databricks/terraform-provider-databricks/internal/providers/sdkv2"
	"github.com/databricks/terraform-provider-databricks/scim"
	"github.com/databricks/terraform-provider-databricks/workspace"
)

/** High level overview of importer design:

                                    +----------+  Add  +--------------------+
                                    | resource +-------> stateApproximation |
                                    +--^-------+       +----|-------------|-+
                                       |                    |             |
  +------------------------+           | Emit               |             |
  | "normal provider flow" |    +------^-----+        +-----V-----+   +---V---+
  +------------^-----------+    | importable +--------> reference |   | scope |
               |                +------^-----+        +--------|--+   +---V---+
+--------------+--------------+        |                       |          |
|terraform-provider-databricks|        |                       |          |
+--------------+--------------+        |                       |          |
               |                       | List               +--V----------V---+
    +----------v---------+        +----^------------+       |                 |
    |                    |        |                 |       |    Generated    |
    |  importer command  +-------->  importContext  |       |    HCL Files    |
    |                    |        |                 |       |                 |
    +--------------------+        +-----------------+       +-----------------+
*/

type resourceChannel chan *resource

type gitInfoCacheEntry struct {
	IsPresent bool
	RepoId    int64
}

type importContext struct {
	// not modified/used only in single thread
	Module      string
	Context     context.Context
	Client      *common.DatabricksClient
	Importables map[string]importable
	Resources   map[string]*schema.Resource
	Directory   string

	// Plugin Framework support
	PluginFrameworkProvider  provider.Provider
	PluginFrameworkResources map[string]frameworkresource.Resource
	PluginFrameworkSchemas   map[string]frameworkschema.Schema
	nameFixes                []regexFix
	hclFixes                 []regexFix
	variables                map[string]string
	variableDefaults         map[string]string
	variablesLock            sync.Mutex
	workspaceConfKeys        map[string]any

	workspaceClient *databricks.WorkspaceClient
	accountClient   *databricks.AccountClient

	channels                 map[string]resourceChannel
	defaultChannel           resourceChannel
	defaultHanlerChannelSize int

	// mutable resources
	State *stateApproximation
	Scope importedResources

	// command-line resources (immutable, or set by the single thread)
	includeUserDomains       bool
	importAllUsers           bool
	exportDeletedUsersAssets bool
	// listErr is the first failed list of users or service principals. The run returns it.
	listErrMutex                            sync.Mutex
	listErr                                 error
	cancelRun                               context.CancelFunc
	incremental                             bool
	mounts                                  bool
	noFormat                                bool
	nativeImportSupported                   bool
	services                                map[string]struct{}
	listing                                 map[string]struct{}
	match                                   string
	matchRegexStr                           string
	matchRegex                              *regexp.Regexp
	excludeRegexStr                         string
	excludeRegex                            *regexp.Regexp
	filterDirectoriesDuringWorkspaceWalking bool
	lastActiveDays                          int64
	lastActiveMs                            int64
	generateDeclaration                     bool
	exportSecrets                           bool
	meAdmin                                 bool
	meUserName                              string
	prefix                                  string
	accountLevel                            bool
	shImports                               map[string]bool
	notebooksFormat                         string
	updatedSinceStr                         string
	updatedSinceMs                          int64
	targetCloud                             string
	nodeTypeMappings                        *nodeTypeMappings

	waitGroup *sync.WaitGroup

	// TODO: protect by mutex?
	mountMap map[string]mount

	testEmits      map[string]bool
	testEmitsMutex sync.Mutex

	allGroups   []scim.Group
	groupsMutex sync.Mutex

	allUsers        map[string]scim.User
	usersMutex      sync.RWMutex
	allUsersMapping map[string]string // maps user_name -> internal ID
	allUsersMutex   sync.RWMutex

	allSps        map[string]scim.User
	allSpsMapping map[string]string // maps application_id -> internal ID
	spsMutex      sync.RWMutex

	importing      map[string]bool
	importingMutex sync.RWMutex

	sqlDatasources      map[string]string
	sqlDatasourcesMutex sync.Mutex

	// workspace-related objects & corresponding mutex
	allDirectories            []workspace.ObjectStatus
	allWorkspaceObjects       []workspace.ObjectStatus
	wsObjectsMutex            sync.RWMutex
	oldWorkspaceObjects       []workspace.ObjectStatus
	oldWorkspaceObjectMapping map[int64]string

	gitInfoCache      map[string]gitInfoCacheEntry
	gitInfoCacheMutex sync.RWMutex

	builtInPolicies      map[string]compute.PolicyFamily
	builtInPoliciesMutex sync.Mutex

	// Lakewatch built-in parsers, keyed by parser ID
	lakewatchBuiltinParsers      map[string]lakewatch.BuiltinParser
	lakewatchBuiltinParsersMutex sync.RWMutex

	// Workspace-level UC Metastore information
	currentMetastore *catalog.GetMetastoreSummaryResponse

	// tracking ignored objects
	ignoredResourcesMutex sync.Mutex
	ignoredResources      map[string]struct{}

	deletedResources map[string]struct{}

	// emitting of users/SPs
	emittedUsers      map[string]struct{}
	emittedUsersMutex sync.RWMutex

	userOrSpDirectories      map[string]bool
	userOrSpDirectoriesMutex sync.RWMutex

	tfvarsMutex sync.Mutex
	tfvars      map[string]string
}

type mount struct {
	URL             string
	InstanceProfile string
	ClusterID       string
}

var nameFixes = []regexFix{
	{regexp.MustCompile(`[0-9a-f]{8}[_-][0-9a-f]{4}[_-][0-9a-f]{4}` +
		`[_-][0-9a-f]{4}[_-][0-9a-f]{12}[_-]`), ""},
	{regexp.MustCompile(`[-\s\.\|]`), "_"},
	{regexp.MustCompile(`\W+`), "_"},
	{regexp.MustCompile(`[_]{2,}`), "_"},
}

// less aggressive name normalizations
var simpleNameFixes = []regexFix{
	{nameNormalizationRegex, "_"},
}

var workspaceConfKeys = map[string]any{
	"enableIpAccessLists":                              false,
	"enableTokensConfig":                               false,
	"maxTokenLifetimeDays":                             0,
	"maxUserInactiveDays":                              0,
	"storeInteractiveNotebookResultsInCustomerAccount": false,
	"enableDeprecatedClusterNamedInitScripts":          false,
	"enableDeprecatedGlobalInitScripts":                false,
	"enforceWorkspaceViewAcls":                         false,
	"enforceUserIsolation":                             false,
	"enableProjectTypeInWorkspace":                     false,
	"enableWorkspaceFilesystem":                        false,
	"enableProjectsAllowList":                          false,
	"projectsAllowList":                                "",
	"reposIpynbResultsExportPermissions":               "ALLOW",
	"enable-X-Frame-Options":                           false,
	"enable-X-Content-Type-Options":                    false,
	"enable-X-XSS-Protection":                          false,
	"enableResultsDownloading":                         false,
	"enableUploadDataUis":                              false,
	"enableExportNotebook":                             false,
	"enableNotebookTableClipboard":                     false,
	"enableWebTerminal":                                false,
	"enableDbfsFileBrowser":                            false,
	"enableDatabricksAutologgingAdminConf":             false,
	"mlflowRunArtifactDownloadEnabled":                 false,
	"mlflowModelServingEndpointCreationEnabled":        false,
	"mlflowModelRegistryEmailNotificationsEnabled":     false,
	"rStudioUserDefaultHomeBase":                       false,
	"enableVerboseAuditLogs":                           false,
	"enableEnforceImdsV2":                              false,
	"enableLibraryAndInitScriptOnSharedCluster":        false,
	"enablePipelinesDataSample":                        false,
	"customerApprovedWSLoginExpirationTime":            false,
	"enableLegacyNotebookVisualizations":               "indefinite",
	"enableJobViewAcls":                                false,
	"enforceClusterViewAcls":                           false,
}

const (
	defaultChannelSize = 100000
	defaultNumRoutines = 2
	envVariablePrefix  = "EXPORTER_PARALLELISM_"
)

// increased concurrency limits, could be also overridden via environment variables with name: envVariablePrefix + resource type
var goroutinesNumber = map[string]int{
	"databricks_notebook":          10,
	"databricks_directory":         5,
	"databricks_workspace_file":    5,
	"databricks_dbfs_file":         3,
	"databricks_user":              1,
	"databricks_service_principal": 1,
	"databricks_dashboard":         4,
	"databricks_sql_dashboard":     3,
	"databricks_sql_widget":        4,
	"databricks_sql_visualization": 4,
	"databricks_query":             6,
	"databricks_alert":             2,
	"databricks_permissions":       11,
}

func makeResourcesChannels() map[string]resourceChannel {
	resources := []string{"databricks_user", "databricks_service_principal", "databricks_group"}
	if val, exists := os.LookupEnv("EXPORTER_DEDICATED_RESOURCES_CHANNELS"); exists {
		resources = strings.Split(val, ",")
	} else if val, exists := os.LookupEnv("EXPORTER_DEDICATED_RESOUSE_CHANNELS"); exists {
		// Support legacy typo with deprecation warning
		log.Printf("[WARN] Environment variable 'EXPORTER_DEDICATED_RESOUSE_CHANNELS' is deprecated due to typo. Please use 'EXPORTER_DEDICATED_RESOURCES_CHANNELS' instead.")
		resources = strings.Split(val, ",")
	}
	channels := make(map[string]resourceChannel, len(resources))
	for _, r := range resources {
		channels[r] = make(resourceChannel, defaultChannelSize)
	}
	return channels
}

// initializePluginFrameworkProvider initializes the Plugin Framework provider and caches all resource schemas
func initializePluginFrameworkProvider(ctx context.Context) (provider.Provider, map[string]frameworkresource.Resource, map[string]frameworkschema.Schema) {
	pfProvider := pluginfw.GetDatabricksProviderPluginFramework()
	pfResources := make(map[string]frameworkresource.Resource)
	pfSchemas := make(map[string]frameworkschema.Schema)

	// Get all Plugin Framework resources
	resourceFuncs := pfProvider.Resources(ctx)
	for _, resourceFunc := range resourceFuncs {
		res := resourceFunc()

		// Get resource metadata to find its name
		metadataReq := frameworkresource.MetadataRequest{}
		metadataResp := frameworkresource.MetadataResponse{}
		res.Metadata(ctx, metadataReq, &metadataResp)

		// Store resource instance
		pfResources[metadataResp.TypeName] = res

		// Cache schema
		schemaReq := frameworkresource.SchemaRequest{}
		schemaResp := frameworkresource.SchemaResponse{}
		res.Schema(ctx, schemaReq, &schemaResp)
		pfSchemas[metadataResp.TypeName] = schemaResp.Schema
	}

	return pfProvider, pfResources, pfSchemas
}

func newImportContext(c *common.DatabricksClient) *importContext {
	p := sdkv2.DatabricksProvider()
	p.TerraformVersion = "exporter"
	p.SetMeta(c)
	ctx := context.WithValue(context.Background(), common.Provider, p)
	ctx = context.WithValue(ctx, common.ResourceName, "exporter")
	c.WithCommandExecutor(func(
		ctx context.Context,
		c *common.DatabricksClient) common.CommandExecutor {
		return commands.NewCommandsAPI(ctx, c)
	})

	defaultHanlerChannelSize := getEnvAsInt("EXPORTER_DEFAULT_HANDLER_CHANNEL_SIZE", defaultChannelSize*3)

	supportedResources := slices.Collect(maps.Keys(resourcesMap))

	// Initialize Plugin Framework provider
	pfProvider, pfResources, pfSchemas := initializePluginFrameworkProvider(ctx)

	return &importContext{
		Client:                    c,
		Context:                   ctx,
		State:                     newStateApproximation(supportedResources),
		Importables:               resourcesMap,
		Resources:                 p.ResourcesMap,
		PluginFrameworkProvider:   pfProvider,
		PluginFrameworkResources:  pfResources,
		PluginFrameworkSchemas:    pfSchemas,
		Scope:                     importedResources{},
		importing:                 map[string]bool{},
		nameFixes:                 nameFixes,
		hclFixes:                  []regexFix{}, // Be careful with that! it may break working code
		variables:                 map[string]string{},
		variableDefaults:          map[string]string{},
		allDirectories:            []workspace.ObjectStatus{},
		allWorkspaceObjects:       []workspace.ObjectStatus{},
		oldWorkspaceObjects:       []workspace.ObjectStatus{},
		oldWorkspaceObjectMapping: map[int64]string{},
		gitInfoCache:              map[string]gitInfoCacheEntry{},
		workspaceConfKeys:         workspaceConfKeys,
		shImports:                 map[string]bool{},
		notebooksFormat:           "SOURCE",
		allUsers:                  map[string]scim.User{},
		allSps:                    map[string]scim.User{},
		waitGroup:                 &sync.WaitGroup{},
		channels:                  makeResourcesChannels(),
		defaultHanlerChannelSize:  defaultHanlerChannelSize,
		defaultChannel:            make(resourceChannel, defaultHanlerChannelSize),
		ignoredResources:          map[string]struct{}{},
		deletedResources:          map[string]struct{}{},
		emittedUsers:              map[string]struct{}{},
		userOrSpDirectories:       map[string]bool{},
		services:                  map[string]struct{}{},
		listing:                   map[string]struct{}{},
		tfvars:                    map[string]string{},
	}
}

func getLastRunString(fileName string) string {
	var updatedSinceStr string
	statsData, err := os.ReadFile(fileName)
	if err == nil {
		var m map[string]any
		err = json.Unmarshal(statsData, &m)
		s, exists := m["startTime"]
		if err == nil && exists {
			updatedSinceStr = s.(string)
		} else {
			log.Printf("[WARN] Can't decode data: err=%v or startTime field doesn't exist. data: '%s'",
				err, string(statsData))
		}
	} else {
		log.Printf("[WARN] Can't load data from file %s: %v", fileName, err)
	}
	return updatedSinceStr
}

// ensureDirectory creates the output directory if it doesn't exist yet.
func (ic *importContext) ensureDirectory() error {
	info, err := os.Stat(ic.Directory)
	if os.IsNotExist(err) {
		err = os.MkdirAll(ic.Directory, 0755)
		if err != nil {
			return fmt.Errorf("can't create directory %s", ic.Directory)
		}
		return nil
	}
	if err != nil {
		return fmt.Errorf("can't access directory %s: %w", ic.Directory, err)
	}
	if !info.IsDir() {
		return fmt.Errorf("the path %s is not a directory", ic.Directory)
	}
	return nil
}

func (ic *importContext) Run() error {
	startTime := time.Now()
	statsFileName := ic.Directory + "/exporter-run-stats.json"
	wsObjectsFileName := ic.Directory + "/ws_objects.json"
	if len(ic.services) == 0 {
		return fmt.Errorf("no services to import")
	}

	// A failed list cancels the run context, which ends SDK calls that are still in flight.
	var cancelRun context.CancelFunc
	ic.Context, cancelRun = context.WithCancel(ic.Context)
	ic.setCancelRun(cancelRun)
	defer cancelRun()

	if ic.matchRegexStr != "" {
		log.Printf("[DEBUG] Using regex '%s' to filter resources", ic.matchRegexStr)
		re, err := regexp.Compile(ic.matchRegexStr)
		if err != nil {
			log.Printf("[ERROR] can't compile regex '%s': %v", ic.matchRegexStr, err)
			return err
		}
		ic.matchRegex = re
	}
	if ic.excludeRegexStr != "" {
		log.Printf("[DEBUG] Using regex '%s' to filter resources", ic.excludeRegexStr)
		re, err := regexp.Compile(ic.excludeRegexStr)
		if err != nil {
			log.Printf("[ERROR] can't compile regex '%s': %v", ic.excludeRegexStr, err)
			return err
		}
		ic.excludeRegex = re
	}
	if ic.incremental {
		if ic.updatedSinceStr == "" {
			ic.updatedSinceStr = getLastRunString(statsFileName)
		}
		if ic.updatedSinceStr == "" {
			return fmt.Errorf("-updated-since is required with -interactive parameter if %s file doesn't exist",
				statsFileName)
		}
		tm, err := time.Parse(time.RFC3339, ic.updatedSinceStr)
		if err != nil {
			return fmt.Errorf("can't parse value '%s' please specify it in ISO8601 format, i.e. 2023-07-01T00:00:00Z",
				ic.updatedSinceStr)
		}
		ic.updatedSinceStr = tm.UTC().Format(time.RFC3339)
		tm, _ = time.Parse(time.RFC3339, ic.updatedSinceStr)
		ic.updatedSinceMs = tm.UnixMilli()

		ic.loadOldWorkspaceObjects(wsObjectsFileName)
	}

	log.Printf("[INFO] Importing %s module into %s directory Databricks resources of %s services. Listing %s",
		ic.Module, ic.Directory, slices.Collect(maps.Keys(ic.services)), slices.Collect(maps.Keys(ic.listing)))

	ic.notebooksFormat = strings.ToUpper(ic.notebooksFormat)
	_, supportedFormat := fileExtensionFormatMapping[ic.notebooksFormat]
	if !supportedFormat && ic.notebooksFormat != "SOURCE" {
		return fmt.Errorf("unsupported notebook format: '%s'", ic.notebooksFormat)
	}

	err := ic.ensureDirectory()
	if err != nil {
		return err
	}

	ic.accountLevel = ic.Client.HostTypeForTerraform() == config.AccountHost
	if ic.accountLevel {
		ic.meAdmin = true
		// TODO: check if we can get the current user from the account client
		ic.accountClient, err = ic.Client.AccountClient()
		if err != nil {
			return err
		}
	} else {
		ic.workspaceClient, err = ic.Client.WorkspaceClient()
		if err != nil {
			return err
		}
		me, err := ic.workspaceClient.CurrentUser.Me(ic.Context, iam.MeRequest{ExcludedAttributes: "entitlements"})
		if err != nil {
			return err
		}
		ic.meUserName = me.UserName
		for _, g := range me.Groups {
			if g.Display == "admins" {
				ic.meAdmin = true
				break
			}
		}
		currentMetastore, err := ic.workspaceClient.Metastores.Summary(ic.Context)
		if err == nil {
			ic.currentMetastore = currentMetastore
		} else {
			log.Printf("[WARN] can't get current UC metastore: %v", err)
		}
	}
	// Concurrent execution part
	if ic.waitGroup == nil {
		ic.waitGroup = &sync.WaitGroup{}
	}
	// Start goroutines for each resource type
	ic.startImportChannels()

	// Start listing of objects
	listWorkspaceObjectsAlreadyRunning := false
	for rnLoop, irLoop := range ic.Importables {
		resourceName := rnLoop
		ir := irLoop
		// TODO: extend this to other services?  Like, Git Folders
		if !ic.accountLevel && (ir.Service == "notebooks" || ir.Service == "wsfiles" || (ir.Service == "directories" && !ic.incremental)) {
			if _, exists := ic.listing[ir.Service]; exists && !listWorkspaceObjectsAlreadyRunning {
				ic.waitGroup.Add(1)
				log.Printf("[DEBUG] Starting listing of workspace objects")
				go func() {
					if err := listWorkspaceObjects(ic); err != nil {
						log.Printf("[ERROR] listing of workspace objects failed %s", err)
					}
					log.Print("[DEBUG] Finished listing of workspace objects")
					ic.waitGroup.Done()
				}()
				listWorkspaceObjectsAlreadyRunning = true
			}
			continue
		}
		if ir.List == nil {
			continue
		}
		if _, exists := ic.listing[ir.Service]; !exists {
			log.Printf("[DEBUG] %s (%s service) is not part of listing", resourceName, ir.Service)
			continue
		}
		if ic.accountLevel && !ir.AccountLevel {
			log.Printf("[DEBUG] %s (%s service) is not a account level resource", resourceName, ir.Service)
			continue
		}
		if !ic.accountLevel && !ir.WorkspaceLevel {
			log.Printf("[DEBUG] %s (%s service) is not a workspace level resource", resourceName, ir.Service)
			continue
		}
		ic.waitGroup.Add(1)
		go func() {
			if err := ir.List(ic); err != nil {
				log.Printf("[ERROR] %s (%s service) listing failed: %s", resourceName, ir.Service, err)
			}
			log.Printf("[DEBUG] Finished listing for service %s", resourceName)
			ic.waitGroup.Done()
		}()
	}

	ic.waitGroup.Wait()
	// close channels
	ic.closeImportChannels()
	if err := ic.getListErr(); err != nil {
		// Nothing is written after this point, so a failed list leaves no output files.
		return err
	}

	// Generating the code
	ic.findDeletedResources()
	if ic.Scope.Len() == 0 && len(ic.deletedResources) == 0 {
		return fmt.Errorf("no resources to import or delete")
	}
	shFileName := fmt.Sprintf("%s/import.sh", ic.Directory)
	if ic.incremental {
		shFile, err := os.Open(shFileName)
		if err == nil {
			defer shFile.Close()
			fileScanner := bufio.NewScanner(shFile)
			fileScanner.Split(bufio.ScanLines)
			for fileScanner.Scan() {
				line := fileScanner.Text()
				if strings.HasPrefix(line, "terraform import ") {
					ic.shImports[strings.TrimRight(line, "\n")] = true
				}
			}
		} else {
			log.Printf("[ERROR] opening %s: %v", shFileName, err)
		}
	}
	sh, err := os.OpenFile(shFileName, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0755)
	if err != nil {
		return err
	}
	defer sh.Close()
	// nolint
	sh.WriteString("#!/bin/sh\n\nset -e\n\n")

	if ic.generateDeclaration {
		dcfile, err := os.Create(fmt.Sprintf("%s/databricks.tf", ic.Directory))
		if err != nil {
			return err
		}
		// nolint
		dcfile.WriteString(
			`terraform {
  required_providers {
    databricks = {
      source  = "databricks/databricks"
      version = "` + common.Version() + `"
    }
  }
}

provider "databricks" {
`)
		if ic.accountLevel {
			dcfile.WriteString(fmt.Sprintf(`  host       = "%s"
  account_id = var.%s
`, ic.Client.Config.Host, accountIdVariableName))
		}
		dcfile.WriteString(`}`)
		dcfile.Close()
	}
	//
	ic.generateAndWriteResources(sh)
	// Always emit the shared account ID variable for account-level exports, even
	// when no resource references it - the provider block references it, and it
	// keeps the generated configuration portable across accounts.
	if ic.accountLevel && ic.Client.Config.AccountID != "" {
		ic.registerVariableWithDefault(accountIdVariableName, accountIdVariableDescription, ic.Client.Config.AccountID)
	}
	err = ic.generateVariables()
	if err != nil {
		log.Printf("[ERROR] can't write variables file: %s", err.Error())
	}

	err = ic.generateTfvars()
	if err != nil {
		log.Printf("[ERROR] can't write terraform.tfvars file: %s", err.Error())
	}

	// Write stats file
	if stats, err := os.Create(statsFileName); err == nil {
		defer stats.Close()
		statsData := map[string]any{
			"startTime":       startTime.UTC().Format(time.RFC3339),
			"duration":        fmt.Sprintf("%f sec", time.Since(startTime).Seconds()),
			"exportedObjects": ic.Scope.Len(),
		}
		statsBytes, _ := json.Marshal(statsData)
		if _, err = stats.Write(statsBytes); err != nil {
			log.Printf("[ERROR] can't write stats into the %s: %s", statsFileName, err.Error())
		}
	}

	// Write workspace objects file
	if len(ic.allWorkspaceObjects) > 0 {
		if wsObjects, err := os.Create(wsObjectsFileName); err == nil {
			defer wsObjects.Close()
			wsObjectsBytes, _ := json.Marshal(ic.allWorkspaceObjects)
			if _, err = wsObjects.Write(wsObjectsBytes); err != nil {
				log.Printf("[ERROR] can't write workspace objects into the %s: %s", wsObjectsFileName, err.Error())
			}
		} else {
			log.Printf("[ERROR] can't open %s: %s", wsObjectsFileName, err.Error())
		}
	}

	// output ignored resources...
	ignoredResourcesFileName := fmt.Sprintf("%s/ignored_resources.txt", ic.Directory)
	if ignored, err := os.Create(ignoredResourcesFileName); err == nil {
		defer ignored.Close()
		ic.ignoredResourcesMutex.Lock()
		keys := slices.Sorted(maps.Keys(ic.ignoredResources))
		for _, s := range keys {
			ignored.WriteString(s + "\n")
		}
		ic.ignoredResourcesMutex.Unlock()
	} else {
		log.Printf("[ERROR] can't open %s: %s", ignoredResourcesFileName, err.Error())
	}

	if !ic.noFormat {
		// format generated source code
		cmd := exec.CommandContext(context.Background(), "terraform", "fmt")
		cmd.Dir = ic.Directory
		err = cmd.Run()
		if err != nil {
			log.Printf("[ERROR] problems when formatting the generated code: %v", err)
			return err
		}
	}
	log.Printf("[INFO] Done. Please edit the files and roll out new environment.")
	return nil
}

func (ic *importContext) resourceHandler(num int, resourceType string, ch resourceChannel) {
	log.Printf("[DEBUG] Starting goroutine %d for resource %s", num, resourceType)
	for r := range ch {
		log.Printf("[DEBUG] channel for %s, channel size=%d got %v", resourceType, len(ch), r)
		if r != nil {
			r.ImportResource(ic)
			log.Printf("[DEBUG] Finished importing %s, %v", resourceType, r)
		}
	}
}

func (ic *importContext) startImportChannels() {
	for rt, c := range ic.channels {
		ch := c
		resourceType := rt
		numRoutines, exists := goroutinesNumber[resourceType]
		if !exists {
			numRoutines = defaultNumRoutines
		}
		numRoutines = getEnvAsInt(envVariablePrefix+resourceType, numRoutines)

		for i := 0; i < numRoutines; i++ {
			num := i
			go func() {
				ic.resourceHandler(num, resourceType, ch)
			}()
		}
	}

	numRoutines := getEnvAsInt(envVariablePrefix+"default", 15)
	for i := 0; i < numRoutines; i++ {
		num := i
		go func() {
			ic.resourceHandler(num, "default", ic.defaultChannel)
		}()
	}
}

func (ic *importContext) closeImportChannels() {
	for rt, ch := range ic.channels {
		log.Printf("[DEBUG] Closing channel for resource %s", rt)
		close(ch)
	}
	close(ic.defaultChannel)
}

func (ic *importContext) HasInState(r *resource) bool {
	return ic.State.Has(r)
}

func (ic *importContext) Add(r *resource) {
	if ic.HasInState(r) { // resource must exist in the state
		return
	}
	rString := r.String()
	ic.importingMutex.Lock()
	isAdded, ok := ic.importing[rString]
	if ok && isAdded {
		ic.importingMutex.Unlock()
		log.Printf("[DEBUG] %s is already added", rString)
		return
	}
	ic.importing[rString] = true // mark resource as added
	ic.importingMutex.Unlock()

	inst := instanceApproximation{
		Attributes: map[string]any{},
	}

	// For Plugin Framework resources, we need to extract attributes differently
	ir := ic.Importables[r.Resource]
	if (ir.PluginFramework || ir.DataSourceOnly) && r.Data == nil && r.DataWrapper != nil {
		// For Plugin Framework, we'll create a minimal approximation
		// The actual attributes will be generated from the wrapper during HCL generation
		// For now, we just need the ID and basic info for dependency resolution
		inst.Attributes["id"] = r.ID

		// Try to extract commonly used fields for dependency matching
		if wrapper := r.DataWrapper; wrapper != nil {
			// Extract all top-level string fields that might be used for matching
			schema := wrapper.GetSchema()
			for _, fieldName := range schema.GetFields() {
				if val, ok := wrapper.GetOk(fieldName); ok {
					// Only store simple types that can be used for matching
					switch v := val.(type) {
					case string:
						inst.Attributes[fieldName] = v
					case int, int32, int64, float32, float64, bool:
						// stored as strings, like in SDKv2 state, so they could be used for matching
						inst.Attributes[fieldName] = fmt.Sprint(v)
					}
				}
			}
		}
	} else {
		// SDKv2 resource - use existing logic
		state := r.Data.State()
		if state == nil {
			log.Printf("[ERROR] state is nil for %s", r)
			return
		}
		for k, v := range state.Attributes {
			inst.Attributes[k] = v
		}
		inst.Attributes["id"] = r.ID
	}

	if r.Mode == "" {
		r.Mode = "managed"
	}
	ic.State.Append(resourceApproximation{
		Mode:      r.Mode,
		Type:      r.Resource,
		Name:      r.Name,
		Instances: []instanceApproximation{inst},
		Resource:  r,
	})
	ic.Scope.Append(r)
}

func (ic *importContext) regexFix(s string, fixes []regexFix) string {
	for _, x := range fixes {
		s = x.Regex.ReplaceAllString(s, x.Replacement)
	}
	return s
}

func (ic *importContext) ResourceName(r *resource) string {
	name := r.Name
	ir := ic.Importables[r.Resource]

	// Try NameUnified first (works for both SDKv2 and Plugin Framework)
	if name == "" && ir.NameUnified != nil && r.DataWrapper != nil {
		name = ir.NameUnified(ic, r.DataWrapper)
	}
	// If name is still empty, try the legacy Name function
	if name == "" && ir.Name != nil && r.Data != nil {
		name = ir.Name(ic, r.Data)
	}
	if name == "" {
		name = r.ID
	}
	name = ic.prefix + name
	origCaseName := name
	name = strings.ToLower(name)
	name = ic.regexFix(name, ic.nameFixes)
	// this is either numeric id or all-non-ascii
	if regexp.MustCompile(`^\d`).MatchString(name) || name == "" {
		if name == "" {
			origCaseName = r.ID
		}
		name = fmt.Sprintf("r%x", md5.Sum([]byte(origCaseName)))[0:12]
	}
	return name
}

func (ic *importContext) EmitIfUpdatedAfterMillis(r *resource, modifiedAt int64, message string) {
	updatedSinceMs := ic.getUpdatedSinceMs()
	if ic.incremental && modifiedAt < updatedSinceMs {
		log.Printf("[DEBUG] skipping %s that was modified at %d (last active=%d)",
			message, modifiedAt, updatedSinceMs)
		return
	}
	ic.Emit(r)
}

func (ic *importContext) EmitIfUpdatedAfterMillisAndNameMatches(r *resource, name string, modifiedAt int64, message string) {
	if ic.MatchesName(name) {
		ic.EmitIfUpdatedAfterMillis(r, modifiedAt, message)
	}
}

func (ic *importContext) EmitIfUpdatedAfterIsoString(r *resource, updatedAt, message string) {
	updatedSinceStr := ic.getUpdatedSinceStr()
	if ic.incremental && updatedAt < updatedSinceStr {
		log.Printf("[DEBUG] skipping %s that was modified at %s (updatedSince=%s)", message,
			updatedAt, updatedSinceStr)
		return
	}
	ic.Emit(r)
}

func (ic *importContext) Emit(r *resource) {
	_, v := r.MatchPair()
	if v == "" {
		log.Printf("[DEBUG] %s has got empty identifier", r)
		return
	}
	ir, ok := ic.Importables[r.Resource]
	if !ok {
		log.Printf("[ERROR] %s is not available for import", r)
		return
	}
	if !ic.isServiceEnabled(ir.Service) {
		log.Printf("[DEBUG] %s (%s service) is not part of the import", r.Resource, ir.Service)
		return
	}
	rString := r.String()
	if ic.testEmits != nil {
		log.Printf("[INFO] %s is emitted in test mode", r)
		ic.testEmitsMutex.Lock()
		ic.testEmits[rString] = true
		ic.testEmitsMutex.Unlock()
		return
	}
	// we need to check that we're not importing the same resource twice - this may happen
	// under high concurrency for specific resources, for example, directories when they
	// aren't part of the listing
	ic.importingMutex.Lock()
	res, ok := ic.importing[rString]
	if ok {
		ic.importingMutex.Unlock()
		log.Printf("[DEBUG] %s already being imported: %v", rString, res)
		return
	}
	ic.importing[rString] = false // we're starting to add a new resource
	ic.importingMutex.Unlock()

	// Check if resource is available in either SDKv2 or Plugin Framework provider
	_, okSDKv2 := ic.Resources[r.Resource]
	_, okPluginFW := ic.PluginFrameworkResources[r.Resource]
	if !okSDKv2 && !okPluginFW && !ir.DataSourceOnly {
		log.Printf("[ERROR] %s is not available in provider", r)
		return
	}

	if ic.accountLevel && !ir.AccountLevel {
		log.Printf("[DEBUG] %s (%s service) is not part of the account level export",
			r.Resource, ir.Service)
		return
	}
	if !ic.accountLevel && !ir.WorkspaceLevel {
		log.Printf("[DEBUG] %s (%s service) is not part of the workspace level export",
			r.Resource, ir.Service)
		return
	}
	// from here, it should be done by the goroutine...  send resource into the channel
	ch, exists := ic.channels[r.Resource]
	if exists {
		log.Printf("[TRACE] increasing counter & sending to the channel for resource %s", r.Resource)
		ic.waitGroup.Add(1)
		ch <- r
	} else {
		log.Print("[TRACE] increasing counter & sending to the default channel")
		ic.waitGroup.Add(1)
		ic.defaultChannel <- r
	}
}

// readSDKv2Resource reads an SDKv2 resource and wraps it in ResourceDataWrapper
func (ic *importContext) readSDKv2Resource(r *resource, ir importable) ResourceDataWrapper {
	pr := ic.Resources[r.Resource]
	sdkData := pr.Data(&terraform.InstanceState{
		Attributes: map[string]string{},
		ID:         r.ID,
	})
	sdkData.MarkNewResource()

	resourceName := strings.ReplaceAll(r.Resource, "databricks_", "")
	ctx := context.WithValue(ic.Context, common.ResourceName, resourceName)
	if ir.ApiVersion != "" {
		ctx = context.WithValue(ctx, common.Api, ir.ApiVersion)
	}

	dia := runWithRetries(func() sdkv2diag.Diagnostics {
		return pr.ReadContext(ctx, sdkData, ic.Client)
	}, fmt.Sprintf("reading %s#%s", r.Resource, r.ID))

	if dia.HasError() {
		log.Printf("[ERROR] Error reading %s#%s: %v", r.Resource, r.ID, dia)
		return nil
	}

	if sdkData.Id() == "" {
		if r.Resource != "databricks_permissions" && r.Resource != "databricks_grants" {
			log.Printf("[WARN] %s %s has empty ID because it's deleted or empty", r.Resource, r.ID)
			ic.addIgnoredResource(fmt.Sprintf("%s. id=%s", r.Resource, r.ID))
		}
		return nil
	}

	return &SDKv2ResourceData{data: sdkData, schema: pr}
}

func (ic *importContext) readPluginFrameworkResource(r *resource, ir importable) ResourceDataWrapper {
	pfResource := ic.PluginFrameworkResources[r.Resource]
	if pfResource == nil {
		log.Printf("[ERROR] Plugin Framework resource %s not found", r.Resource)
		return nil
	}

	pfSchema := ic.PluginFrameworkSchemas[r.Resource]

	// Configure the resource with client if it supports configuration
	if configurable, ok := pfResource.(frameworkresource.ResourceWithConfigure); ok {
		configureReq := frameworkresource.ConfigureRequest{
			ProviderData: ic.Client,
		}
		configureResp := frameworkresource.ConfigureResponse{}
		configurable.Configure(ic.Context, configureReq, &configureResp)

		if configureResp.Diagnostics.HasError() {
			log.Printf("[ERROR] Error configuring %s: %v", r.Resource, configureResp.Diagnostics)
			return nil
		}
	}

	// Create state with proper initialization
	// We need to initialize the Raw field with an ObjectType that matches the schema
	attrTypes := make(map[string]attr.Type)
	for name, attr := range pfSchema.GetAttributes() {
		attrTypes[name] = attr.GetType()
	}

	// Convert to tftypes.Value for the Raw field
	nullObj := types.ObjectNull(attrTypes)
	rawValue, err := nullObj.ToTerraformValue(ic.Context)
	if err != nil {
		log.Printf("[ERROR] Failed to convert null object to terraform value for %s: %v", r.Resource, err)
		return nil
	}

	// Initialize state with a null object of the correct type
	state := tfsdk.State{
		Schema: pfSchema,
		Raw:    rawValue,
	}

	// Set the ID in the state
	state.SetAttribute(ic.Context, path.Root("id"), types.StringValue(r.ID))

	// Call ImportState if the resource supports it (for composite IDs, etc.)
	if importableResource, ok := pfResource.(frameworkresource.ResourceWithImportState); ok {
		importReq := frameworkresource.ImportStateRequest{
			ID: r.ID,
		}
		importResp := frameworkresource.ImportStateResponse{
			State: state,
		}

		importableResource.ImportState(ic.Context, importReq, &importResp)

		if importResp.Diagnostics.HasError() {
			log.Printf("[ERROR] Error importing state for %s#%s: %v", r.Resource, r.ID, importResp.Diagnostics)
			return nil
		}

		// Use the state from ImportState for the Read call
		state = importResp.State
	}

	var finalState *tfsdk.State

	// Call Plugin Framework Read with retry logic
	err = runWithRetries(func() error {
		// Create a fresh response state for each retry
		respState := tfsdk.State{
			Schema: pfSchema,
			Raw:    rawValue,
		}

		readReq := frameworkresource.ReadRequest{
			State: state,
		}
		readResp := frameworkresource.ReadResponse{
			State: respState,
		}

		pfResource.Read(ic.Context, readReq, &readResp)

		if readResp.Diagnostics.HasError() {
			return fmt.Errorf("read failed: %v", readResp.Diagnostics)
		}

		finalState = &readResp.State
		return nil
	}, fmt.Sprintf("reading %s#%s", r.Resource, r.ID))

	if err != nil {
		log.Printf("[ERROR] Error reading %s#%s: %v", r.Resource, r.ID, err)
		return nil
	}

	// Check if resource still exists
	if finalState.Raw.IsNull() {
		log.Printf("[WARN] %s %s has been deleted", r.Resource, r.ID)
		ic.addIgnoredResource(fmt.Sprintf("%s. id=%s", r.Resource, r.ID))
		return nil
	}

	return &PluginFrameworkResourceData{
		state:      finalState,
		schema:     pfSchema,
		resourceId: r.ID,
	}
}

// convertPluginFrameworkToGoSdk is a generic helper that converts Plugin Framework state to Go SDK struct.
// It performs a two-step conversion:
// 1. Extracts the typed TF struct from the wrapper (Plugin Framework types)
// 2. Converts the TF struct to Go SDK struct (native Go types)
//
// Type parameters:
//   - TTF: The Terraform Plugin Framework struct type (e.g., alert_v2_resource.AlertV2)
//   - TGo: The Go SDK struct type (e.g., sql.AlertV2)
//
// Example usage:
//
//	var alert sql.AlertV2
//	err := ic.convertPluginFrameworkToGoSdk(
//	    wrapper,
//	    alert_v2_resource.AlertV2{},
//	    &alert,
//	)
func convertPluginFrameworkToGoSdk[TTF any, TGo any](
	ic *importContext,
	wrapper ResourceDataWrapper,
	_ TTF,
	goSdkTarget *TGo,
) error {
	if wrapper == nil {
		return fmt.Errorf("wrapper is nil")
	}

	// Step 1: Extract typed TF struct from state
	var tfStruct TTF
	if err := wrapper.GetTypedStruct(ic.Context, &tfStruct); err != nil {
		return fmt.Errorf("failed to extract TF struct: %w", err)
	}

	// Step 2: Convert TF struct to Go SDK struct
	diags := converters.TfSdkToGoSdkStruct(ic.Context, tfStruct, goSdkTarget)
	if diags.HasError() {
		return fmt.Errorf("failed to convert to Go SDK struct: %v", diags)
	}

	return nil
}

// setListErr records the first failed list of users or service principals and cancels the run context.
func (ic *importContext) setListErr(err error) {
	ic.listErrMutex.Lock()
	defer ic.listErrMutex.Unlock()
	if ic.listErr == nil {
		ic.listErr = err
		if ic.cancelRun != nil {
			ic.cancelRun()
		}
	}
}

// setCancelRun stores the cancel function of the run context.
func (ic *importContext) setCancelRun(cancel context.CancelFunc) {
	ic.listErrMutex.Lock()
	defer ic.listErrMutex.Unlock()
	ic.cancelRun = cancel
}

// getListErr returns the first failed list of users or service principals, or nil.
func (ic *importContext) getListErr() error {
	ic.listErrMutex.Lock()
	defer ic.listErrMutex.Unlock()
	return ic.listErr
}
