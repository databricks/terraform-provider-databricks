package aws_assume_role_policy

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/databricks/terraform-provider-databricks/aws"
	"github.com/databricks/terraform-provider-databricks/common"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

// DataAwsAssumeRolePolicy ...
func DataAwsAssumeRolePolicy() common.Resource {
	return common.Resource{
		Read: func(ctx context.Context, d *schema.ResourceData, m *common.DatabricksClient) error {
			externalID := d.Get("external_id").(string)
			awsPartition := d.Get("aws_partition").(string)
			databricksAwsAccountId := d.Get("databricks_account_id").(string)
			awsNamespace := aws.AwsConfig[awsPartition]["awsNamespace"]

			if databricksAwsAccountId == "" {
				databricksAwsAccountId = aws.AwsConfig[awsPartition]["accountId"]
			}

			policy := aws.IamPolicy{
				Version: "2012-10-17",
				Statements: []*aws.IamPolicyStatement{
					{
						Effect:  "Allow",
						Actions: "sts:AssumeRole",
						Condition: map[string]map[string]string{
							"StringEquals": {
								"sts:ExternalId": externalID,
							},
						},
						Principal: map[string]string{
							"AWS": fmt.Sprintf("arn:%s:iam::%s:root", awsNamespace, databricksAwsAccountId),
						},
					},
				},
			}
			if v, ok := d.GetOk("for_log_delivery"); ok {
				if v.(bool) {
					policy.Statements[0].Principal["AWS"] = aws.AwsConfig[awsPartition]["logDeliveryIamArn"]
				}
			}
			policyJSON, err := json.MarshalIndent(policy, "", "  ")
			if err != nil {
				return err
			}
			d.SetId(externalID)
			// nolint
			d.Set("json", string(policyJSON))
			return nil
		},
		Schema: map[string]*schema.Schema{
			"aws_partition": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validation.StringInSlice(aws.AwsPartitions, false),
				Default:      "aws",
			},
			"databricks_account_id": {
				Type:       schema.TypeString,
				Optional:   true,
				Deprecated: "databricks_account_id will be will be removed in the next major release.",
			},
			"for_log_delivery": {
				Type:        schema.TypeBool,
				Description: "Grant AssumeRole to Databricks SaasUsageDeliveryRole instead of root account",
				Optional:    true,
				Default:     false,
			},
			"external_id": {
				Type:     schema.TypeString,
				Required: true,
			},
			"json": {
				Type:     schema.TypeString,
				Computed: true,
				ForceNew: true,
			},
		},
	}
}
