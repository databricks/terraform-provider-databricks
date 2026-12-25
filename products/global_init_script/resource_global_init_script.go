package global_init_script

import (
	"context"
	"encoding/base64"
	"fmt"
	"regexp"

	"github.com/databricks/databricks-sdk-go/service/compute"
	"github.com/databricks/terraform-provider-databricks/common"
	"github.com/databricks/terraform-provider-databricks/workspace"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

const (
	defaultPosition = 10000
	maxScriptSize   = 64 * 1024
)

// ResourceGlobalInitScript manages notebooks
func ResourceGlobalInitScript() common.Resource {
	extra := map[string]*schema.Schema{
		"enabled": {
			Type:     schema.TypeBool,
			Optional: true,
			Default:  false,
		},
		"name": {
			Type:     schema.TypeString,
			Required: true,
			ValidateDiagFunc: validation.ToDiagFunc(
				validation.StringMatch(regexp.MustCompile("^[-a-zA-Z0-9_. ]{1,100}$"), "Name should match regex!")),
		},
		"position": {
			Type:             schema.TypeInt,
			Optional:         true,
			Computed:         true,
			ValidateDiagFunc: validation.ToDiagFunc(validation.IntAtLeast(0)),
			DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
				defaultPosString := fmt.Sprintf("%d", defaultPosition)
				return (old == new) || (old != "" && new == defaultPosString && old != defaultPosString)
			},
		},
	}
	s := workspace.FileContentSchemaWithoutPath(extra)
	common.AddNamespaceInSchema(s)
	common.NamespaceCustomizeSchemaMap(s)
	return common.Resource{
		CustomizeDiff: func(ctx context.Context, d *schema.ResourceDiff, c *common.DatabricksClient) error {
			return common.NamespaceCustomizeDiff(ctx, d, c)
		},
		Create: func(ctx context.Context, d *schema.ResourceData, c *common.DatabricksClient) error {
			content, err := workspace.ReadContent(d)
			if err != nil {
				return err
			}
			if contentLen := len(content); contentLen > maxScriptSize {
				return fmt.Errorf("size of the global init script (%d bytes) exceeds maximal allowed (%d bytes)",
					contentLen, maxScriptSize)
			}
			w, err := c.WorkspaceClientUnifiedProvider(ctx, d)
			if err != nil {
				return err
			}
			created, err := w.GlobalInitScripts.Create(ctx, newGlobalInitScriptCreateRequest(d, content))
			if err != nil {
				return err
			}
			d.SetId(created.ScriptId)
			return nil
		},
		Read: func(ctx context.Context, d *schema.ResourceData, c *common.DatabricksClient) error {
			w, err := c.WorkspaceClientUnifiedProvider(ctx, d)
			if err != nil {
				return err
			}
			scriptStatus, err := w.GlobalInitScripts.GetByScriptId(ctx, d.Id())
			if err != nil {
				return err
			}
			return common.StructToData(scriptStatus, s, d)
		},
		Update: func(ctx context.Context, d *schema.ResourceData, c *common.DatabricksClient) error {
			content, err := workspace.ReadContent(d)
			if err != nil {
				return err
			}
			if contentLen := len(content); contentLen > maxScriptSize {
				return fmt.Errorf("size of the global init script (%d bytes) exceeds maximal allowed (%d bytes)",
					contentLen, maxScriptSize)
			}
			w, err := c.WorkspaceClientUnifiedProvider(ctx, d)
			if err != nil {
				return err
			}
			request := compute.GlobalInitScriptUpdateRequest{
				ScriptId: d.Id(),
				Script:   base64.StdEncoding.EncodeToString(content),
				Enabled:  d.Get("enabled").(bool),
				Position: d.Get("position").(int),
				Name:     d.Get("name").(string),
			}
			// The API keeps the current value of an omitted field, so a configured false or 0 must be sent.
			// The raw config tells whether the user set the field: `enabled` has a default and `position` is
			// computed, so d.Get returns a value even when it isn't configured.
			config := d.GetRawConfig()
			var configuredFields []string
			for _, field := range []string{"enabled", "position"} {
				if !config.IsNull() && config.IsKnown() && !config.GetAttr(field).IsNull() {
					configuredFields = append(configuredFields, field)
				}
			}
			common.SetForceSendFields(&request, d, configuredFields)
			return w.GlobalInitScripts.Update(ctx, request)
		},
		Delete: func(ctx context.Context, d *schema.ResourceData, c *common.DatabricksClient) error {
			w, err := c.WorkspaceClientUnifiedProvider(ctx, d)
			if err != nil {
				return err
			}
			return w.GlobalInitScripts.DeleteByScriptId(ctx, d.Id())
		},
		Schema:        s,
		SchemaVersion: 1,
		Timeouts:      &schema.ResourceTimeout{},
	}
}

func newGlobalInitScriptCreateRequest(d *schema.ResourceData, content []byte) compute.GlobalInitScriptCreateRequest {
	request := compute.GlobalInitScriptCreateRequest{
		Script:   base64.StdEncoding.EncodeToString(content),
		Enabled:  d.Get("enabled").(bool),
		Position: d.Get("position").(int),
		Name:     d.Get("name").(string),
	}
	// The API appends a script whose position is omitted, so a configured 0 must be sent. `position` is
	// computed, so only the raw config tells whether the user set it. An omitted `enabled` already
	// creates a disabled script, so it isn't force-sent.
	config := d.GetRawConfig()
	if !config.IsNull() && config.IsKnown() && !config.GetAttr("position").IsNull() {
		common.SetForceSendFields(&request, d, []string{"position"})
	}
	return request
}
