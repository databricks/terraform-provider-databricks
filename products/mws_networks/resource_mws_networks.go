package mws_networks

import (
	"context"

	"github.com/databricks/terraform-provider-databricks/common"
	"github.com/databricks/terraform-provider-databricks/internal/docs"
	"github.com/databricks/terraform-provider-databricks/mws"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

func ResourceMwsNetworks() common.Resource {
	s := common.StructToSchema(mws.Network{}, func(s map[string]*schema.Schema) map[string]*schema.Schema {
		s["account_id"].Sensitive = true
		// nolint
		s["network_name"].ValidateFunc = validation.StringLenBetween(4, 256)
		s["subnet_ids"].MinItems = 2
		s["security_group_ids"].MinItems = 1
		s["security_group_ids"].MaxItems = 5

		s["vpc_id"].ExactlyOneOf = []string{"vpc_id", "gcp_network_info"}
		s["subnet_ids"].ExactlyOneOf = []string{"subnet_ids", "gcp_network_info"}
		s["security_group_ids"].ExactlyOneOf = []string{"security_group_ids", "gcp_network_info"}
		s["gcp_network_info"].ConflictsWith = []string{"vpc_id", "subnet_ids", "security_group_ids"}
		docOptions := docs.DocOptions{
			Section:  docs.Guides,
			Slug:     "gcp-workspace",
			Fragment: "creating-a-vpc",
		}
		common.CustomizeSchemaPath(s, "gcp_network_info", "pod_ip_range_name").SetDeprecated(mws.GKEDeprecationMessage("gcp_network_info.pod_ip_range_name", docOptions))
		common.CustomizeSchemaPath(s, "gcp_network_info", "service_ip_range_name").SetDeprecated(mws.GKEDeprecationMessage("gcp_network_info.service_ip_range_name", docOptions))

		return s
	})
	p := common.NewPairSeparatedID("account_id", "network_id", "/")
	return common.Resource{
		Schema: s,
		Create: func(ctx context.Context, d *schema.ResourceData, c *common.DatabricksClient) error {
			var network mws.Network
			common.DataToStructPointer(d, s, &network)
			if err := mws.NewNetworksAPI(ctx, c).Create(&network); err != nil {
				return err
			}
			d.Set("network_id", network.NetworkID)
			p.Pack(d)
			return nil
		},
		Read: func(ctx context.Context, d *schema.ResourceData, c *common.DatabricksClient) error {
			accountID, networkID, err := p.Unpack(d)
			if err != nil {
				return err
			}
			network, err := mws.NewNetworksAPI(ctx, c).Read(accountID, networkID)
			if err != nil {
				return err
			}
			// If gcp_network_info.0.pod_ip_range_name or gcp_network_info.0.service_ip_range_name are
			// unset in the plan, remove them from the returned network so that they are not persisted
			// in state.
			if v, ok := d.Get("gcp_network_info.0.pod_ip_range_name").(string); ok && v == "" && network.GcpNetworkInfo != nil {
				network.GcpNetworkInfo.PodIpRangeName = ""
			}
			if v, ok := d.Get("gcp_network_info.0.service_ip_range_name").(string); ok && v == "" && network.GcpNetworkInfo != nil {
				network.GcpNetworkInfo.ServiceIpRangeName = ""
			}
			return common.StructToData(network, s, d)
		},
		Update: func(ctx context.Context, d *schema.ResourceData, c *common.DatabricksClient) error {
			// This will only be called when removing gcp_network_info.0.pod_ip_range_name or
			// gcp_network_info.0.service_ip_range_name. This is a no-op and doesn't require
			// making any API call.
			return nil
		},
		Delete: func(ctx context.Context, d *schema.ResourceData, c *common.DatabricksClient) error {
			accountID, networkID, err := p.Unpack(d)
			if err != nil {
				return err
			}
			return mws.NewNetworksAPI(ctx, c).Delete(accountID, networkID)
		},
		CustomizeDiff: func(ctx context.Context, d *schema.ResourceDiff, c *common.DatabricksClient) error {
			// For `gcp_network_info.0.pod_ip_range_name` or `gcp_network_info.0.service_ip_range_name`,
			// users should be able to remove these keys without recreating their networks as part of the
			// GKE deprecation process.
			//
			// Otherwise, any change for these keys will cause the network resource to be recreated.
			//
			// This should only run on update, thus we skip this check if the ID is not known.
			if d.Id() != "" {
				for _, key := range []string{"gcp_network_info.0.pod_ip_range_name", "gcp_network_info.0.service_ip_range_name"} {
					if !d.HasChange(key) {
						continue
					}
					v, ok := d.Get(key).(string)
					if ok && v == "" {
						continue
					}
					if err := d.ForceNew(key); err != nil {
						return err
					}
				}
			}
			return nil
		},
	}
}
