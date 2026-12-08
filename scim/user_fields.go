package scim

import (
	"fmt"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

const (
	// UserAttributes lists the SCIM attributes that the user and service
	// principal resources read.
	UserAttributes = "userName,displayName,active,externalId,entitlements"
)

// SetCommonUserFields sets the state fields that the user and service
// principal resources share.
func SetCommonUserFields(d *schema.ResourceData, user User, username string) {
	d.Set("display_name", user.DisplayName)
	d.Set("active", user.Active)
	d.Set("external_id", user.ExternalID)
	d.Set("home", fmt.Sprintf("/Users/%s", username))
	d.Set("repos", fmt.Sprintf("/Repos/%s", username))
}
