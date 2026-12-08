package mws

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/databricks/databricks-sdk-go/apierr"
	"github.com/databricks/terraform-provider-databricks/common"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// NewNetworksAPI creates NetworksAPI instance from provider meta
func NewNetworksAPI(ctx context.Context, m any) NetworksAPI {
	return NetworksAPI{m.(*common.DatabricksClient), ctx}
}

// NetworksAPI exposes the mws networks API
type NetworksAPI struct {
	client  *common.DatabricksClient
	context context.Context
}

// Create creates a set of MWS Networks for the BYOVPC
func (a NetworksAPI) Create(network *Network) error {
	networksAPIPath := fmt.Sprintf("/accounts/%s/networks", network.AccountID)
	return a.client.Post(a.context, networksAPIPath, network, &network)
}

// Read returns the network object along with metadata and any additional errors when attaching to workspace
func (a NetworksAPI) Read(mwsAcctID, networksID string) (Network, error) {
	var mwsNetwork Network
	networksAPIPath := fmt.Sprintf("/accounts/%s/networks/%s", mwsAcctID, networksID)
	err := a.client.Get(a.context, networksAPIPath, nil, &mwsNetwork)
	return mwsNetwork, err
}

// Delete deletes the network object given a network id
func (a NetworksAPI) Delete(mwsAcctID, networksID string) error {
	networksAPIPath := fmt.Sprintf("/accounts/%s/networks/%s", mwsAcctID, networksID)
	if err := a.client.Delete(a.context, networksAPIPath, nil); err != nil {
		return err
	}
	return resource.RetryContext(a.context, 60*time.Second, func() *resource.RetryError {
		network, err := a.Read(mwsAcctID, networksID)
		if apierr.IsMissing(err) {
			log.Printf("[INFO] Network %s/%s is removed.", mwsAcctID, networksID)
			return nil
		}
		if err != nil {
			return resource.NonRetryableError(err)
		}
		msg := fmt.Errorf("Network %s is not removed yet. VPC Status: %s", network.NetworkName, network.VPCStatus)
		log.Printf("[INFO] %s", msg)
		return resource.RetryableError(msg)
	})
}

// List lists all the available network objects in the mws account
func (a NetworksAPI) List(mwsAcctID string) ([]Network, error) {
	var mwsNetworkList []Network
	networksAPIPath := fmt.Sprintf("/accounts/%s/networks", mwsAcctID)
	err := a.client.Get(a.context, networksAPIPath, nil, &mwsNetworkList)
	return mwsNetworkList, err
}
