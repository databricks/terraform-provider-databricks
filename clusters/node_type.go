package clusters

import (
	"context"
	"fmt"
	"strings"

	"github.com/databricks/databricks-sdk-go"
	"github.com/databricks/databricks-sdk-go/service/compute"
	"github.com/databricks/terraform-provider-databricks/common"
)

// NodeTypeRequest is the schema of the node type data source and the request of
// ClustersAPI.GetSmallestNodeType.
type NodeTypeRequest struct {
	common.Namespace
	compute.NodeTypeRequest
	Arm bool `json:"arm,omitempty"`
}

// IsAws detects AWS by checking if any node_type_id contains a "." followed by "large" (e.g. "i3.xlarge").
func IsAws(nodeTypes *compute.ListNodeTypesResponse) bool {
	for _, nt := range nodeTypes.NodeTypes {
		dotIdx := strings.Index(nt.NodeTypeId, ".")
		if dotIdx >= 0 && strings.Contains(nt.NodeTypeId[dotIdx:], "large") {
			return true
		}
	}
	return false
}

// IsAzure detects Azure by checking if any node_type_id contains "Standard_" (e.g. "Standard_D4ds_v5").
func IsAzure(nodeTypes *compute.ListNodeTypesResponse) bool {
	for _, nt := range nodeTypes.NodeTypes {
		if strings.Contains(nt.NodeTypeId, "Standard_") {
			return true
		}
	}
	return false
}

// IsGcp detects GCP by checking if any node_type_id contains "-standard-" (e.g. "n1-standard-4").
func IsGcp(nodeTypes *compute.ListNodeTypesResponse) bool {
	for _, nt := range nodeTypes.NodeTypes {
		if strings.Contains(nt.NodeTypeId, "-standard-") {
			return true
		}
	}
	return false
}

func defaultSmallestNodeType(nodeTypes *compute.ListNodeTypesResponse, request NodeTypeRequest) string {
	if request.Arm || request.Graviton {
		if IsAws(nodeTypes) {
			if request.Fleet {
				return "rgd-fleet.xlarge"
			}
			return "m6g.xlarge"
		}
		if IsAzure(nodeTypes) {
			return "Standard_D4pds_v6"
		}
	}
	if IsAzure(nodeTypes) {
		return "Standard_D4ds_v5"
	}
	if IsGcp(nodeTypes) {
		return "n1-standard-4"
	}
	if request.Fleet {
		return "md-fleet.xlarge"
	}
	return "i3.xlarge"
}

// SmallestNodeType returns the id of the smallest node type of the workspace that
// matches the request. When no node type matches, it returns a default for the cloud.
func SmallestNodeType(ctx context.Context, request NodeTypeRequest, w *databricks.WorkspaceClient) (string, error) {
	nodeTypes, err := w.Clusters.ListNodeTypes(ctx)
	if err != nil {
		return "", fmt.Errorf("cannot determine smallest node type: %w", err)
	}
	// if arm is true, then graviton is true
	request.Graviton = request.Arm || request.Graviton
	nodeType, err := nodeTypes.Smallest(request.NodeTypeRequest)
	if err != nil {
		nodeType = defaultSmallestNodeType(nodeTypes, request)
	}
	return nodeType, nil
}

func (a ClustersAPI) GetSmallestNodeType(request NodeTypeRequest) (string, error) {
	w, err := a.client.WorkspaceClient()
	if err != nil {
		return "", fmt.Errorf("cannot get workspace client: %w", err)
	}
	return SmallestNodeType(a.context, request, w)
}
