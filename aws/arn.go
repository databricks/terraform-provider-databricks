package aws

import (
	"fmt"
	"strings"

	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
)

// ValidArn validate if it's valid instance profile or role ARN
func ValidArn(v any, c cty.Path) diag.Diagnostics {
	s, ok := v.(string)
	if !ok {
		return diag.Diagnostics{
			diag.Diagnostic{
				AttributePath: c,
				Summary:       "Invalid ARN",
				Detail:        "Not a string",
			},
		}
	}
	var arnType string
	switch c[0].(cty.GetAttrStep).Name {
	case "instance_profile_arn", "instance_profile_id":
		arnType = "instance-profile"
	case "iam_role_arn":
		arnType = "role"
	default:
		return diag.Diagnostics{
			diag.Diagnostic{
				AttributePath: c,
				Summary:       "Unknown attribute",
				Detail:        "ARN type associated with attribute is not known",
			},
		}
	}
	if s == "" && arnType == "role" {
		return nil
	}
	if !strings.HasPrefix(s, "arn:") {
		return diag.Diagnostics{
			diag.Diagnostic{
				AttributePath: c,
				Summary:       "Invalid ARN",
				Detail:        "Invalid prefix",
			},
		}
	}
	arnSections := strings.SplitN(s, ":", 6)
	if len(arnSections) != 6 {
		return diag.Diagnostics{
			diag.Diagnostic{
				AttributePath: c,
				Summary:       "Invalid ARN",
				Detail:        "Incorrect number of sections",
			},
		}
	}
	if !strings.HasPrefix(arnSections[5], arnType) {
		return diag.Diagnostics{
			diag.Diagnostic{
				AttributePath: c,
				Summary:       "Invalid ARN",
				Detail:        fmt.Sprintf("Not a %s ARN: %s", arnType, v),
			},
		}
	}
	return nil
}
