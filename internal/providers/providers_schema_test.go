package providers

import (
	"context"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw"
	"github.com/databricks/terraform-provider-databricks/internal/providers/sdkv2"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/stretchr/testify/require"
)

// The mux reports a type name that both frameworks serve only when Terraform
// calls the server, not when GetProviderServer builds it. The rollout
// environment variables move type names between the frameworks, so each
// setting gets its own case.
func TestGetProviderServer_SchemaHasNoErrors(t *testing.T) {
	for _, tc := range []struct {
		name                              string
		useSdkV2Resources                 []string
		useSdkV2DataSources               []string
		enabledPluginFrameworkResources   []string
		enabledPluginFrameworkDataSources []string
	}{
		{name: "defaults"},
		{
			// Every SDKv2 name, so a resource migrated later is covered too;
			// the provider ignores names that are not migrated.
			name:                "all SDKv2 fallbacks",
			useSdkV2Resources:   slices.Sorted(maps.Keys(sdkv2.Resources())),
			useSdkV2DataSources: slices.Sorted(maps.Keys(sdkv2.DataSources())),
		},
		{
			name:                              "all Plugin Framework opt-ins",
			enabledPluginFrameworkResources:   pluginfw.PluginFrameworkOptInResourceNames(),
			enabledPluginFrameworkDataSources: pluginfw.PluginFrameworkOptInDataSourceNames(),
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// Set every variable, also the empty ones, so the environment of
			// the machine that runs the test cannot change the result.
			t.Setenv("USE_SDK_V2_RESOURCES", strings.Join(tc.useSdkV2Resources, ","))
			t.Setenv("USE_SDK_V2_DATA_SOURCES", strings.Join(tc.useSdkV2DataSources, ","))
			t.Setenv("DATABRICKS_TF_ENABLED_PF_RESOURCES", strings.Join(tc.enabledPluginFrameworkResources, ","))
			t.Setenv("DATABRICKS_TF_ENABLED_PF_DATA_SOURCES", strings.Join(tc.enabledPluginFrameworkDataSources, ","))
			server, err := GetProviderServer(context.Background())
			require.NoError(t, err, "GetProviderServer()")
			response, err := server.GetProviderSchema(context.Background(), &tfprotov6.GetProviderSchemaRequest{})
			require.NoError(t, err, "GetProviderSchema()")
			for _, diagnostic := range response.Diagnostics {
				if diagnostic.Severity == tfprotov6.DiagnosticSeverityError {
					t.Errorf("GetProviderSchema() returned error %q: %s; want no error diagnostics", diagnostic.Summary, diagnostic.Detail)
				}
			}
		})
	}
}
