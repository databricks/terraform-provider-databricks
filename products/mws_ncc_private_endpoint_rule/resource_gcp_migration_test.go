package mws_ncc_private_endpoint_rule

import (
	"context"
	"strings"
	"testing"

	"github.com/databricks/databricks-sdk-go/config"
	"github.com/databricks/databricks-sdk-go/experimental/mocks"
	"github.com/databricks/databricks-sdk-go/service/settings"
	"github.com/databricks/terraform-provider-databricks/common"
	mws_ncc_private_endpoint_rule_sdkv2 "github.com/databricks/terraform-provider-databricks/products/mws_ncc_private_endpoint_rule/sdkv2"
	"github.com/databricks/terraform-provider-databricks/qa"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov5"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-mux/tf5to6server"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	sdkschema "github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	tfresource "github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/stretchr/testify/mock"
)

// A local Terraform CLI exercises real plan/apply/state handling; only the
// account API is mocked so these tests need neither preview access nor cloud resources.
// GCP support is Plugin Framework only; TestGcpSDKv2OptInPlan pins the plan
// shown when an SDKv2-managed rule opts in.
func TestGcpTerraformPluginFrameworkLifecycle(t *testing.T) {
	const pscURI = "projects/p/regions/r/forwardingRules/endpoint"
	for _, first := range []string{"omitted unused selectors", "explicit unused selectors"} {
		for _, tt := range []struct {
			name    string
			target  string
			gcp     settings.GcpEndpoint
			domains []string
		}{
			{
				name:   "Google APIs",
				target: `google_api_endpoints { endpoints = ["storage.googleapis.com"] }`,
				gcp: settings.GcpEndpoint{
					GoogleApiEndpoints: &settings.GoogleApiEndpoints{Endpoints: []string{"storage.googleapis.com"}},
				},
			},
			{
				name:   "all VPC-SC services",
				target: `all_vpc_sc_services = true`,
				gcp:    settings.GcpEndpoint{AllVpcScServices: true},
			},
			{
				name:    "service attachment",
				target:  `service_attachment = "projects/p/regions/r/serviceAttachments/a"`,
				gcp:     settings.GcpEndpoint{ServiceAttachment: "projects/p/regions/r/serviceAttachments/a"},
				domains: []string{"private.example.com"},
			},
		} {
			t.Run(first+"/"+tt.name, func(t *testing.T) {
				apiTarget := tt.gcp
				apiTarget.PscEndpointUri = pscURI
				rule := &settings.NccPrivateEndpointRule{
					NetworkConnectivityConfigId: "ncc_id",
					RuleId:                      "rule_id",
					ConnectionState:             "ESTABLISHED",
					Enabled:                     true,
					GcpEndpoint:                 &apiTarget,
					DomainNames:                 tt.domains,
				}
				var account *mocks.MockAccountClient
				qa.MockAccountsApply(t, func(a *mocks.MockAccountClient) {
					account = a
					a.AccountClient.Config = &config.Config{Host: "https://accounts.gcp.databricks.com", AccountID: "abc"}
					e := a.GetMockNetworkConnectivityAPI().EXPECT()
					e.CreatePrivateEndpointRule(mock.Anything, settings.CreatePrivateEndpointRuleRequest{
						NetworkConnectivityConfigId: "ncc_id",
						PrivateEndpointRule: settings.CreatePrivateEndpointRule{
							GcpEndpoint: &tt.gcp,
							DomainNames: tt.domains,
						},
					}).Return(rule, nil).Once()
					e.GetPrivateEndpointRule(mock.Anything, settings.GetPrivateEndpointRuleRequest{
						NetworkConnectivityConfigId: "ncc_id", PrivateEndpointRuleId: "rule_id",
					}).Return(rule, nil)
					e.DeletePrivateEndpointRule(mock.Anything, settings.DeletePrivateEndpointRuleRequest{
						NetworkConnectivityConfigId: "ncc_id", PrivateEndpointRuleId: "rule_id",
					}).Return(nil, nil).Once()
					if tt.gcp.ServiceAttachment == "" {
						for _, enabled := range []bool{false, true} {
							e.UpdatePrivateEndpointRule(mock.Anything, settings.UpdateNccPrivateEndpointRuleRequest{
								NetworkConnectivityConfigId: "ncc_id", PrivateEndpointRuleId: "rule_id",
								UpdateMask: "enabled", PrivateEndpointRule: settings.UpdatePrivateEndpointRule{Enabled: enabled},
							}).Run(func(_ context.Context, req settings.UpdateNccPrivateEndpointRuleRequest) {
								rule.Enabled = req.PrivateEndpointRule.Enabled
							}).Return(rule, nil).Once()
						}
					}
				}, func(ctx context.Context, client *common.DatabricksClient) {
					pfFactories := map[string]func() (tfprotov6.ProviderServer, error){
						"databricks": providerserver.NewProtocol6WithError(&privateEndpointRuleTestProvider{api: account.AccountClient.NetworkConnectivity}),
					}
					config := `resource "databricks_mws_ncc_private_endpoint_rule" "this" {
					network_connectivity_config_id = "ncc_id"
					gcp_endpoint {
						` + tt.target + `
					}
					}`
					if len(tt.domains) > 0 {
						config = strings.Replace(config, "network_connectivity_config_id", "domain_names = [\""+tt.domains[0]+"\"]\nnetwork_connectivity_config_id", 1)
					}
					omittedDefaultsConfig := config
					explicit := first == "explicit unused selectors"
					if explicit {
						defaults := ""
						if !tt.gcp.AllVpcScServices {
							defaults += "all_vpc_sc_services = false\n"
						}
						if tt.gcp.ServiceAttachment == "" {
							defaults += "service_attachment = \"\"\n"
						}
						config = strings.Replace(config, "gcp_endpoint {", "gcp_endpoint {\n"+defaults, 1)
					}
					const address = "databricks_mws_ncc_private_endpoint_rule.this"
					noChange := tfresource.ConfigPlanChecks{
						PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(address, plancheck.ResourceActionNoop)},
					}
					// Import has no prior value, so explicit false/"" import as null.
					var importIgnore []string
					if explicit {
						if !tt.gcp.AllVpcScServices {
							importIgnore = append(importIgnore, "gcp_endpoint.0.all_vpc_sc_services")
						}
						if tt.gcp.ServiceAttachment == "" {
							importIgnore = append(importIgnore, "gcp_endpoint.0.service_attachment")
						}
					}
					steps := []tfresource.TestStep{
						{
							ProtoV6ProviderFactories: pfFactories,
							Config:                   config,
							Check: tfresource.ComposeTestCheckFunc(
								tfresource.TestCheckResourceAttr(address, "id", "ncc_id/rule_id"),
								tfresource.TestCheckResourceAttr(address, "gcp_endpoint.0.psc_endpoint_uri", pscURI),
							),
						},
						{
							ProtoV6ProviderFactories: pfFactories,
							Config:                   config,
							ConfigPlanChecks:         noChange,
						},
						{
							ProtoV6ProviderFactories: pfFactories,
							ResourceName:             address,
							ImportState:              true,
							ImportStateId:            "ncc_id/rule_id",
							ImportStateVerify:        true,
							ImportStateVerifyIgnore:  importIgnore,
						},
						{
							ProtoV6ProviderFactories: pfFactories,
							Config:                   config,
							ConfigPlanChecks:         noChange,
						},
					}
					if explicit {
						// Removing or re-adding an explicit false/"" changes only the
						// state representation: an in-place plan that sends no API call
						// (no gcp_endpoint update is mocked), then no further diff.
						inPlace := tfresource.ConfigPlanChecks{
							PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(address, plancheck.ResourceActionUpdate)},
						}
						steps = append(steps,
							tfresource.TestStep{ProtoV6ProviderFactories: pfFactories, Config: omittedDefaultsConfig, ConfigPlanChecks: inPlace},
							tfresource.TestStep{ProtoV6ProviderFactories: pfFactories, Config: omittedDefaultsConfig, ConfigPlanChecks: noChange},
							tfresource.TestStep{ProtoV6ProviderFactories: pfFactories, Config: config, ConfigPlanChecks: inPlace},
							tfresource.TestStep{ProtoV6ProviderFactories: pfFactories, Config: config, ConfigPlanChecks: noChange},
						)
					}
					if tt.gcp.ServiceAttachment == "" {
						for _, enabled := range []string{"false", "true"} {
							steps = append(steps, tfresource.TestStep{
								ProtoV6ProviderFactories: pfFactories,
								Config:                   strings.Replace(config, "network_connectivity_config_id", "enabled = "+enabled+"\nnetwork_connectivity_config_id", 1),
								Check: tfresource.ComposeTestCheckFunc(
									tfresource.TestCheckResourceAttr(address, "id", "ncc_id/rule_id"),
									tfresource.TestCheckResourceAttr(address, "enabled", enabled),
									tfresource.TestCheckResourceAttr(address, "gcp_endpoint.0.psc_endpoint_uri", pscURI),
								),
							})
						}
						steps = append(steps, tfresource.TestStep{ProtoV6ProviderFactories: pfFactories, Config: config, ConfigPlanChecks: noChange})
					} else {
						steps = append(steps, tfresource.TestStep{
							ProtoV6ProviderFactories: pfFactories,
							Config:                   strings.Replace(config, "serviceAttachments/a", "serviceAttachments/b", 1),
							PlanOnly:                 true, ExpectNonEmptyPlan: true,
							ConfigPlanChecks: tfresource.ConfigPlanChecks{PostApplyPreRefresh: []plancheck.PlanCheck{
								plancheck.ExpectResourceAction(address, plancheck.ResourceActionDestroyBeforeCreate),
							}},
						})
						// Removing the attachment, whether to null or "", must replace
						// the rule.
						for _, replacement := range []struct {
							target            string
							serviceAttachment knownvalue.Check
						}{
							{`google_api_endpoints { endpoints = ["storage.googleapis.com"] }`, knownvalue.Null()},
							{"service_attachment = \"\"\ngoogle_api_endpoints { endpoints = [\"storage.googleapis.com\"] }", knownvalue.StringExact("")},
						} {
							steps = append(steps, tfresource.TestStep{
								ProtoV6ProviderFactories: pfFactories,
								Config:                   strings.Replace(config, tt.target, replacement.target, 1),
								PlanOnly:                 true, ExpectNonEmptyPlan: true,
								ConfigPlanChecks: tfresource.ConfigPlanChecks{PostApplyPreRefresh: []plancheck.PlanCheck{
									plancheck.ExpectResourceAction(address, plancheck.ResourceActionDestroyBeforeCreate),
									plancheck.ExpectKnownValue(address, tfjsonpath.New("gcp_endpoint").AtSliceIndex(0).AtMapKey("service_attachment"), replacement.serviceAttachment),
								}},
							})
						}
					}
					tfresource.UnitTest(t, tfresource.TestCase{Steps: steps})
				})
			})
		}
	}
}

// GCP support is Plugin Framework only. SDKv2 stores false/"" for omitted
// unused selectors, and Plugin Framework keeps them null, so opting an
// SDKv2-managed rule in shows one in-place plan that sends no API call and
// never replaces the rule.
func TestGcpSDKv2OptInPlan(t *testing.T) {
	const address = "databricks_mws_ncc_private_endpoint_rule.this"
	const pscURI = "projects/p/regions/r/forwardingRules/endpoint"
	const attachment = "projects/p/regions/r/serviceAttachments/a"
	googleAPIs := `google_api_endpoints { endpoints = ["storage.googleapis.com"] }`
	for _, tt := range []struct {
		name   string
		target string
		gcp    settings.GcpEndpoint
		// wantPlan is nil when the opt-in plan must be a no-op.
		wantPlan []plancheck.PlanCheck
	}{
		{
			name:   "Google APIs",
			target: googleAPIs,
			gcp:    settings.GcpEndpoint{GoogleApiEndpoints: &settings.GoogleApiEndpoints{Endpoints: []string{"storage.googleapis.com"}}},
			wantPlan: []plancheck.PlanCheck{
				plancheck.ExpectResourceAction(address, plancheck.ResourceActionUpdate),
				plancheck.ExpectKnownValue(address, tfjsonpath.New("gcp_endpoint").AtSliceIndex(0).AtMapKey("all_vpc_sc_services"), knownvalue.Null()),
				plancheck.ExpectKnownValue(address, tfjsonpath.New("gcp_endpoint").AtSliceIndex(0).AtMapKey("service_attachment"), knownvalue.Null()),
			},
		},
		{
			name:   "all VPC-SC services",
			target: `all_vpc_sc_services = true`,
			gcp:    settings.GcpEndpoint{AllVpcScServices: true},
			wantPlan: []plancheck.PlanCheck{
				plancheck.ExpectResourceAction(address, plancheck.ResourceActionUpdate),
				plancheck.ExpectKnownValue(address, tfjsonpath.New("gcp_endpoint").AtSliceIndex(0).AtMapKey("all_vpc_sc_services"), knownvalue.Bool(true)),
				plancheck.ExpectKnownValue(address, tfjsonpath.New("gcp_endpoint").AtSliceIndex(0).AtMapKey("service_attachment"), knownvalue.Null()),
			},
		},
		{
			name:   "service attachment",
			target: `service_attachment = "` + attachment + `"`,
			gcp:    settings.GcpEndpoint{ServiceAttachment: attachment},
			wantPlan: []plancheck.PlanCheck{
				plancheck.ExpectResourceAction(address, plancheck.ResourceActionUpdate),
				plancheck.ExpectKnownValue(address, tfjsonpath.New("gcp_endpoint").AtSliceIndex(0).AtMapKey("all_vpc_sc_services"), knownvalue.Null()),
				plancheck.ExpectKnownValue(address, tfjsonpath.New("gcp_endpoint").AtSliceIndex(0).AtMapKey("service_attachment"), knownvalue.StringExact(attachment)),
			},
		},
		{
			name:   "Google APIs with explicit unused selectors",
			target: "all_vpc_sc_services = false\nservice_attachment = \"\"\n" + googleAPIs,
			gcp:    settings.GcpEndpoint{GoogleApiEndpoints: &settings.GoogleApiEndpoints{Endpoints: []string{"storage.googleapis.com"}}},
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			apiTarget := tt.gcp
			apiTarget.PscEndpointUri = pscURI
			rule := &settings.NccPrivateEndpointRule{
				NetworkConnectivityConfigId: "ncc_id",
				RuleId:                      "rule_id",
				ConnectionState:             "ESTABLISHED",
				GcpEndpoint:                 &apiTarget,
			}
			var account *mocks.MockAccountClient
			// No UpdatePrivateEndpointRule is mocked: applying the opt-in plan
			// must not call the API.
			qa.MockAccountsApply(t, func(a *mocks.MockAccountClient) {
				account = a
				a.AccountClient.Config = &config.Config{Host: "https://accounts.gcp.databricks.com", AccountID: "abc"}
				e := a.GetMockNetworkConnectivityAPI().EXPECT()
				e.CreatePrivateEndpointRule(mock.Anything, settings.CreatePrivateEndpointRuleRequest{
					NetworkConnectivityConfigId: "ncc_id",
					PrivateEndpointRule:         settings.CreatePrivateEndpointRule{GcpEndpoint: &tt.gcp},
				}).Return(rule, nil).Once()
				e.GetPrivateEndpointRuleByNetworkConnectivityConfigIdAndPrivateEndpointRuleId(mock.Anything, "ncc_id", "rule_id").Return(rule, nil)
				e.GetPrivateEndpointRule(mock.Anything, settings.GetPrivateEndpointRuleRequest{
					NetworkConnectivityConfigId: "ncc_id", PrivateEndpointRuleId: "rule_id",
				}).Return(rule, nil)
				e.DeletePrivateEndpointRule(mock.Anything, settings.DeletePrivateEndpointRuleRequest{
					NetworkConnectivityConfigId: "ncc_id", PrivateEndpointRuleId: "rule_id",
				}).Return(nil, nil).Once()
			}, func(ctx context.Context, client *common.DatabricksClient) {
				pfFactories := map[string]func() (tfprotov6.ProviderServer, error){
					"databricks": providerserver.NewProtocol6WithError(&privateEndpointRuleTestProvider{api: account.AccountClient.NetworkConnectivity}),
				}
				config := `resource "databricks_mws_ncc_private_endpoint_rule" "this" {
					network_connectivity_config_id = "ncc_id"
					gcp_endpoint {
						` + tt.target + `
					}
				}`
				noChange := []plancheck.PlanCheck{plancheck.ExpectResourceAction(address, plancheck.ResourceActionNoop)}
				optIn := tt.wantPlan
				if optIn == nil {
					optIn = noChange
				}
				tfresource.UnitTest(t, tfresource.TestCase{Steps: []tfresource.TestStep{
					{ProtoV6ProviderFactories: privateEndpointRuleSDKv2Factories(client), Config: config},
					{ProtoV6ProviderFactories: pfFactories, Config: config, ConfigPlanChecks: tfresource.ConfigPlanChecks{PreApply: optIn}},
					{ProtoV6ProviderFactories: pfFactories, Config: config, ConfigPlanChecks: tfresource.ConfigPlanChecks{PreApply: noChange}},
				}})
			})
		})
	}
}

func privateEndpointRuleSDKv2Factories(client *common.DatabricksClient) map[string]func() (tfprotov6.ProviderServer, error) {
	return map[string]func() (tfprotov6.ProviderServer, error){
		"databricks": func() (tfprotov6.ProviderServer, error) {
			p := &sdkschema.Provider{
				ResourcesMap: map[string]*sdkschema.Resource{
					"databricks_mws_ncc_private_endpoint_rule": mws_ncc_private_endpoint_rule_sdkv2.ResourceMwsNccPrivateEndpointRule().ToResource(),
				},
				ConfigureContextFunc: func(context.Context, *sdkschema.ResourceData) (any, diag.Diagnostics) {
					return client, nil
				},
			}
			return tf5to6server.UpgradeServer(context.Background(), func() tfprotov5.ProviderServer { return p.GRPCProvider() })
		},
	}
}
