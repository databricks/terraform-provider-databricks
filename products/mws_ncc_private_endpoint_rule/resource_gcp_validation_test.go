package mws_ncc_private_endpoint_rule

import (
	"context"
	"encoding/json"
	"testing"

	mws_ncc_private_endpoint_rule_sdkv2 "github.com/databricks/terraform-provider-databricks/products/mws_ncc_private_endpoint_rule/sdkv2"
	ctymsgpack "github.com/hashicorp/go-cty/cty/msgpack"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	providerschema "github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	tfresource "github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/stretchr/testify/require"
)

// Only the account API is mocked; validation and planning use the real resource.
type privateEndpointRuleTestProvider struct {
	api apiClient
}

func TestGcpTargetValidationDefersUnknownValues(t *testing.T) {
	for _, tt := range []struct {
		name string
		gcp  gcpEndpointModel
	}{
		{"attachment", gcpEndpointModel{ServiceAttachment: types.StringUnknown()}},
		{"all services", gcpEndpointModel{AllVpcScServices: types.BoolUnknown()}},
		{"API list", gcpEndpointModel{GoogleApiEndpoints: []googleApiEndpointsModel{{Endpoints: types.ListUnknown(types.StringType)}}}},
		{"API hostname", gcpEndpointModel{GoogleApiEndpoints: []googleApiEndpointsModel{{
			Endpoints: types.ListValueMust(types.StringType, []attr.Value{types.StringUnknown()}),
		}}}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			config := rawPlan(t, ctx, model{
				NetworkConnectivityConfigId: types.StringValue("ncc_id"),
				GcpEndpoint:                 []gcpEndpointModel{tt.gcp},
			})
			dynamic, err := tfprotov6.NewDynamicValue(config.Raw.Type(), config.Raw)
			require.NoError(t, err)
			server := providerserver.NewProtocol6(&privateEndpointRuleTestProvider{})()
			resp, err := server.ValidateResourceConfig(ctx, &tfprotov6.ValidateResourceConfigRequest{
				TypeName: "databricks_mws_ncc_private_endpoint_rule", Config: &dynamic,
			})
			require.NoError(t, err)
			require.Empty(t, resp.Diagnostics)

			sdkResource := mws_ncc_private_endpoint_rule_sdkv2.ResourceMwsNccPrivateEndpointRule().ToResource()
			block := sdkResource.CoreConfigSchema()
			value, err := ctymsgpack.Unmarshal(dynamic.MsgPack, block.ImpliedType())
			require.NoError(t, err)
			diags := sdkResource.Validate(terraform.NewResourceConfigShimmed(value, block))
			require.False(t, diags.HasError(), "%v", diags)
		})
	}
}

func (p *privateEndpointRuleTestProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "databricks"
}

func (p *privateEndpointRuleTestProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = providerschema.Schema{}
}

func (p *privateEndpointRuleTestProvider) Configure(context.Context, provider.ConfigureRequest, *provider.ConfigureResponse) {
}

func (p *privateEndpointRuleTestProvider) DataSources(context.Context) []func() datasource.DataSource {
	return nil
}

func (p *privateEndpointRuleTestProvider) Resources(context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		func() resource.Resource { return &resourcePrivateEndpointRule{api: p.api, backoff: tightBackoff} },
	}
}

func TestGcpTargetValidationRemainsAPIOnly(t *testing.T) {
	googleAPIs := []any{map[string]any{"endpoints": []any{"storage.googleapis.com"}}}
	attachment := "projects/p/regions/r/serviceAttachments/a"
	tests := []struct {
		name string
		gcp  map[string]any
	}{
		{"non-GCP rule", nil},
		{"service attachment", map[string]any{"service_attachment": attachment}},
		{"Google APIs", map[string]any{"google_api_endpoints": googleAPIs}},
		{"all VPC-SC services", map[string]any{"all_vpc_sc_services": true}},
		{"empty target", map[string]any{}},
		{"explicit false", map[string]any{"all_vpc_sc_services": false}},
		{"empty attachment", map[string]any{"service_attachment": ""}},
		{"missing endpoints", map[string]any{"google_api_endpoints": []any{map[string]any{}}}},
		{"empty endpoints", map[string]any{"google_api_endpoints": []any{map[string]any{"endpoints": []any{}}}}},
		{"attachment and APIs", map[string]any{"service_attachment": attachment, "google_api_endpoints": googleAPIs}},
		{"attachment and all services", map[string]any{"service_attachment": attachment, "all_vpc_sc_services": true}},
		{"APIs and all services", map[string]any{"google_api_endpoints": googleAPIs, "all_vpc_sc_services": true}},
		{"APIs and explicit false", map[string]any{"google_api_endpoints": googleAPIs, "all_vpc_sc_services": false}},
		{"APIs and empty attachment", map[string]any{"google_api_endpoints": googleAPIs, "service_attachment": ""}},
		{"all services and empty APIs block", map[string]any{"all_vpc_sc_services": true, "google_api_endpoints": []any{map[string]any{}}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := map[string]any{"network_connectivity_config_id": "ncc_id"}
			if tt.gcp != nil {
				config["gcp_endpoint"] = []any{tt.gcp}
			} else {
				config["resource_id"] = "resource_id"
				config["group_id"] = "blob"
			}
			diags := mws_ncc_private_endpoint_rule_sdkv2.ResourceMwsNccPrivateEndpointRule().ToResource().Validate(terraform.NewResourceConfigRaw(config))
			// Preserve plan-only templates even if the API would reject them on apply.
			require.False(t, diags.HasError(), "SDKv2 diagnostics: %v", diags)

			// Terraform represents an omitted nested block as an empty list.
			if tt.gcp != nil && tt.gcp["google_api_endpoints"] == nil {
				tt.gcp["google_api_endpoints"] = []any{}
			}
			data, err := json.Marshal(config)
			require.NoError(t, err)
			server := providerserver.NewProtocol6(&privateEndpointRuleTestProvider{})()
			resp, err := server.ValidateResourceConfig(context.Background(), &tfprotov6.ValidateResourceConfigRequest{
				TypeName: "databricks_mws_ncc_private_endpoint_rule",
				Config:   &tfprotov6.DynamicValue{JSON: data},
			})
			require.NoError(t, err)
			hasError := false
			for _, d := range resp.Diagnostics {
				hasError = hasError || d.Severity == tfprotov6.DiagnosticSeverityError
			}
			require.False(t, hasError, "Plugin Framework diagnostics: %v", resp.Diagnostics)
		})
	}
}

func TestGcpTerraformPlanOnlyTemplates(t *testing.T) {
	for _, tt := range []struct {
		name   string
		target string
	}{
		{"empty target", ``},
		{"explicit defaults", "all_vpc_sc_services = false\nservice_attachment = \"\""},
		{"missing endpoints", `google_api_endpoints {}`},
		{"empty endpoints", `google_api_endpoints { endpoints = [] }`},
		{"conflicting targets", "all_vpc_sc_services = true\nservice_attachment = \"projects/p/regions/r/serviceAttachments/a\""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			// No API client: these templates must be usable without applying them.
			tfresource.UnitTest(t, tfresource.TestCase{Steps: []tfresource.TestStep{{
				ProtoV6ProviderFactories: map[string]func() (tfprotov6.ProviderServer, error){
					"databricks": providerserver.NewProtocol6WithError(&privateEndpointRuleTestProvider{}),
				},
				Config: `resource "databricks_mws_ncc_private_endpoint_rule" "this" {
					network_connectivity_config_id = "ncc_id"
					gcp_endpoint {
						` + tt.target + `
					}
				}`,
				PlanOnly: true, ExpectNonEmptyPlan: true,
				ConfigPlanChecks: tfresource.ConfigPlanChecks{PostApplyPreRefresh: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction("databricks_mws_ncc_private_endpoint_rule.this", plancheck.ResourceActionCreate),
				}},
			}}})
		})
	}
}
