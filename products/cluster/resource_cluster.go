package cluster

import (
	"context"
	"errors"
	"fmt"
	"log"
	"slices"
	"time"

	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

	"github.com/databricks/databricks-sdk-go/apierr"
	"github.com/databricks/databricks-sdk-go/service/compute"
	tfclusters "github.com/databricks/terraform-provider-databricks/clusters"
	"github.com/databricks/terraform-provider-databricks/common"
	"github.com/databricks/terraform-provider-databricks/libraries"
)

var clusterSchemaVersion = 4

func ResourceCluster() common.Resource {
	return common.Resource{
		CustomizeDiff: func(ctx context.Context, d *schema.ResourceDiff, c *common.DatabricksClient) error {
			return common.NamespaceCustomizeDiff(ctx, d, c)
		},
		Create:        resourceClusterCreate,
		Read:          resourceClusterRead,
		Update:        resourceClusterUpdate,
		Delete:        resourceClusterDelete,
		Schema:        tfclusters.ClusterSchema,
		SchemaVersion: clusterSchemaVersion,
		Timeouts:      resourceClusterTimeouts(),
		StateUpgraders: []schema.StateUpgrader{
			{
				Type:    clusterSchemaV0(),
				Version: 3,
				Upgrade: removeZeroAwsEbsVolumeAttributes,
			},
		},
	}
}

func clusterSchemaV0() cty.Type {
	return (&schema.Resource{
		Schema: tfclusters.ClusterSchema}).CoreConfigSchema().ImpliedType()
}

func removeZeroAwsEbsVolumeAttributes(ctx context.Context, rawState map[string]interface{}, meta interface{}) (map[string]interface{}, error) {
	newState := map[string]any{}
	for k, v := range rawState {
		switch k {
		case "aws_attributes":
			awsAttributes, ok := v.(map[string]any)
			if !ok {
				continue
			}

			if awsAttributes["ebs_volume_count"] == 0 {
				log.Printf("[INFO] remove zero ebs_volume_count")
				delete(awsAttributes, "ebs_volume_count")
			}
			if awsAttributes["ebs_volume_iops"] == 0 {
				log.Printf("[INFO] remove zero ebs_volume_iops")
				delete(awsAttributes, "ebs_volume_iops")
			}
			if awsAttributes["ebs_volume_size"] == 0 {
				log.Printf("[INFO] remove zero ebs_volume_size")
				delete(awsAttributes, "ebs_volume_size")
			}

			newState[k] = awsAttributes
		default:
			newState[k] = v
		}
	}
	return newState, nil
}

func resourceClusterTimeouts() *schema.ResourceTimeout {
	return &schema.ResourceTimeout{
		Create: schema.DefaultTimeout(tfclusters.DefaultProvisionTimeout),
		Update: schema.DefaultTimeout(tfclusters.DefaultProvisionTimeout),
		Delete: schema.DefaultTimeout(tfclusters.DefaultProvisionTimeout),
	}
}

func resourceClusterCreate(ctx context.Context, d *schema.ResourceData, c *common.DatabricksClient) error {
	start := time.Now()
	timeout := d.Timeout(schema.TimeoutCreate)
	w, err := c.WorkspaceClientUnifiedProvider(ctx, d)
	if err != nil {
		return err
	}
	clusters := w.Clusters
	var createClusterRequest compute.CreateCluster
	common.DataToStructPointer(d, tfclusters.ClusterSchema, &createClusterRequest)
	if err = tfclusters.ModifyRequestOnInstancePool(&createClusterRequest); err != nil {
		return err
	}
	tfclusters.SetForceSendFieldsForCluster(&createClusterRequest, d)
	if createClusterRequest.GcpAttributes != nil {
		if _, ok := d.GetOkExists("gcp_attributes.0.local_ssd_count"); ok {
			createClusterRequest.GcpAttributes.ForceSendFields = []string{"LocalSsdCount"}
		}
	}
	clusterWaiter, err := clusters.Create(ctx, createClusterRequest)
	if err != nil {
		return err
	}

	d.SetId(clusterWaiter.ClusterId)
	d.Set("cluster_id", d.Id())
	isPinned, ok := d.GetOk("is_pinned")
	if ok && isPinned.(bool) {
		err = clusters.PinByClusterId(ctx, d.Id())
		if err != nil {
			return err
		}
	}

	var cluster tfclusters.ClusterSpec
	common.DataToStructPointer(d, tfclusters.ClusterSchema, &cluster)
	if len(cluster.Libraries) > 0 {
		if err = w.Libraries.Install(ctx, compute.InstallLibraries{
			ClusterId: d.Id(),
			Libraries: cluster.Libraries,
		}); err != nil {
			return err
		}
	}

	// If there is a no_wait flag set to true, don't wait for the cluster to be created
	noWait, ok := d.GetOk("no_wait")
	if ok && noWait.(bool) {
		return nil
	}

	clusterInfo, err := clusterWaiter.GetWithTimeout(timeout)
	if err != nil {
		// In case of "ERROR" or "TERMINATED" state, WaitGetClusterRunning returns an error and we should delete the cluster before returning
		deleteError := resourceClusterDelete(ctx, d, c)
		if deleteError != nil {
			return fmt.Errorf("failed to create cluster: %v and failed to delete it during cleanup: %v", err, deleteError)
		}
		return err
	}

	if len(cluster.Libraries) > 0 {
		_, err := libraries.WaitForLibrariesInstalledSdk(ctx, w, compute.Wait{
			ClusterID: d.Id(),
			IsRunning: clusterInfo.IsRunningOrResizing(),
			IsRefresh: false,
		}, timeout-time.Since(start))
		if err != nil {
			return err
		}
	}
	return nil
}

func setPinnedStatus(ctx context.Context, d *schema.ResourceData, clusterAPI compute.ClustersInterface) error {
	clusterDetails := clusterAPI.List(ctx, compute.ListClustersRequest{
		FilterBy: &compute.ListClustersFilterBy{
			IsPinned: true,
		},
		PageSize: 100, // pinned cluster limit - just get all of them
	})

	for clusterDetails.HasNext(ctx) {
		detail, err := clusterDetails.Next(ctx)
		if err != nil {
			return err
		}
		if detail.ClusterId == d.Id() {
			return d.Set("is_pinned", true)
		}
	}
	return d.Set("is_pinned", false)
}

func resourceClusterRead(ctx context.Context, d *schema.ResourceData, c *common.DatabricksClient) error {
	w, err := c.WorkspaceClientUnifiedProvider(ctx, d)
	if err != nil {
		return err
	}
	clusterAPI := w.Clusters
	clusterInfo, err := clusterAPI.GetByClusterId(ctx, d.Id())
	if err != nil {
		return tfclusters.WrapMissingClusterError(err, d.Id())
	}
	if err = common.StructToData(clusterInfo, tfclusters.ClusterSchema, d); err != nil {
		return err
	}
	if err = setPinnedStatus(ctx, d, clusterAPI); err != nil {
		return err
	}

	d.Set("url", c.FormatURL("#setting/clusters/", d.Id(), "/configuration"))
	shouldSkipLibrariesRead := !common.IsExporter(ctx)
	if d.Get("library.#").(int) == 0 && shouldSkipLibrariesRead {
		// don't add externally added libraries, if config has no `library {}` blocks
		// TODO: check if it still works fine with importing. Perhaps os.Setenv will do the trick
		return nil
	}

	libsClusterStatus, err := libraries.WaitForLibrariesInstalledSdk(ctx, w, compute.Wait{
		ClusterID: d.Id(),
		IsRunning: clusterInfo.IsRunningOrResizing(),
		IsRefresh: true,
	}, d.Timeout(schema.TimeoutRead))
	if err != nil {
		return err
	}
	libList := libsClusterStatus.ToLibraryList()
	return common.StructToData(tfclusters.LibraryWithAlias{
		Libraries: libList.Libraries,
	}, tfclusters.ClusterSchema, d)
}

var clusterConfigFieldsToIgnore = []string{
	"library",
	"is_pinned",
	"no_wait",
	"clear_cloud_attributes_on_remove",
}

func hasClusterConfigChanged(d *schema.ResourceData) bool {
	for k := range tfclusters.ClusterSchema {
		if slices.Contains(clusterConfigFieldsToIgnore, k) {
			continue
		}
		if d.HasChange(k) {
			return true
		}
	}
	return false
}

func resourceClusterUpdate(ctx context.Context, d *schema.ResourceData, c *common.DatabricksClient) error {
	w, err := c.WorkspaceClientUnifiedProvider(ctx, d)
	if err != nil {
		return err
	}
	clusters := w.Clusters
	var cluster compute.EditCluster
	common.DataToStructPointer(d, tfclusters.ClusterSchema, &cluster)
	clusterId := d.Id()
	cluster.ClusterId = clusterId
	var clusterInfo *compute.ClusterDetails

	if hasClusterConfigChanged(d) {
		log.Printf("[DEBUG] Cluster state has changed!")
		if err = tfclusters.ModifyRequestOnInstancePool(&cluster); err != nil {
			return err
		}
		err = tfclusters.FixInstancePoolChangeIfAny(d, &cluster)
		if err != nil {
			return err
		}

		// We can only call the resize api if the cluster is in the running state
		// and only the cluster size (ie num_workers OR autoscale) is being changed
		hasNumWorkersChanged := d.HasChange("num_workers")
		hasAutoscaleChanged := d.HasChange("autoscale")
		hasOnlyResizeClusterConfigChanged := true
		for k := range tfclusters.ClusterSchema {
			// Resizing a running cluster only touches num_workers/autoscale, so
			// changes to those (and the non-config fields) don't disqualify it.
			if slices.Contains(clusterConfigFieldsToIgnore, k) || k == "num_workers" || k == "autoscale" {
				continue
			}
			if d.HasChange(k) {
				hasOnlyResizeClusterConfigChanged = false
			}
		}
		clusterInfo, err = clusters.GetByClusterId(ctx, clusterId)
		if err != nil {
			return tfclusters.WrapMissingClusterError(err, d.Id())
		}

		isNumWorkersResizeForNonAutoscalingCluster := hasOnlyResizeClusterConfigChanged &&
			hasNumWorkersChanged &&
			!hasAutoscaleChanged &&
			clusterInfo.State == tfclusters.ClusterStateRunning
		isAutoScalingToNonAutoscalingResize := hasOnlyResizeClusterConfigChanged &&
			hasAutoscaleChanged &&
			hasNumWorkersChanged &&
			cluster.Autoscale == nil &&
			clusterInfo.State == tfclusters.ClusterStateRunning
		isAutoscaleConfigResizeForAutoscalingCluster := hasOnlyResizeClusterConfigChanged &&
			hasAutoscaleChanged &&
			!hasNumWorkersChanged &&
			clusterInfo.State == tfclusters.ClusterStateRunning
		isNonAutoScalingToAutoscalingResize := hasOnlyResizeClusterConfigChanged &&
			hasAutoscaleChanged &&
			hasNumWorkersChanged &&
			cluster.Autoscale != nil &&
			clusterInfo.State == tfclusters.ClusterStateRunning

		// We prefer to use the resize API in cases when only the number of
		// workers is changed because a resizing cluster can still serve queries

		if isNumWorkersResizeForNonAutoscalingCluster ||
			isAutoScalingToNonAutoscalingResize {
			_, err = clusters.Resize(ctx, compute.ResizeCluster{
				ClusterId:       clusterId,
				NumWorkers:      cluster.NumWorkers,
				ForceSendFields: []string{"NumWorkers"},
			})
			if err != nil {
				return err
			}
		} else if isAutoscaleConfigResizeForAutoscalingCluster ||
			isNonAutoScalingToAutoscalingResize {
			_, err = clusters.Resize(ctx, compute.ResizeCluster{
				ClusterId: clusterId,
				Autoscale: cluster.Autoscale,
			})
		} else {
			tfclusters.SetForceSendFieldsForCluster(&cluster, d)

			err = retry.RetryContext(ctx, 15*time.Minute, func() *retry.RetryError {
				_, err = clusters.Edit(ctx, cluster)
				if err == nil {
					return nil
				}
				// Only Running and Terminated clusters can be modified. In particular, autoscaling clusters cannot be modified
				// while the resizing is ongoing. We retry in this case. Scaling can take several minutes.
				if apiErr, ok := errors.AsType[*apierr.APIError](err); ok && apiErr.ErrorCode == "INVALID_STATE" {
					return retry.RetryableError(fmt.Errorf("cluster %s cannot be modified in its current state", clusterId))
				}
				return retry.NonRetryableError(err)
			})

		}
		if err != nil {
			return err
		}
	} else {
		_, err = clusters.GetByClusterId(ctx, clusterId)
		if err != nil {
			return tfclusters.WrapMissingClusterError(err, d.Id())
		}
	}
	oldPinned, newPinned := d.GetChange("is_pinned")
	if oldPinned.(bool) != newPinned.(bool) {
		log.Printf("[DEBUG] Update: is_pinned. Old: %v, New: %v", oldPinned, newPinned)
		if newPinned.(bool) {
			err = clusters.PinByClusterId(ctx, clusterId)
		} else {
			err = clusters.UnpinByClusterId(ctx, clusterId)
		}
		if err != nil {
			return err
		}
	}
	oldNumLibs, newNumLibs := d.GetChange("library.#")
	if oldNumLibs == newNumLibs && oldNumLibs.(int) == 0 {
		// don't add externally added libraries, if config has no `library {}` blocks
		return nil
	}
	libsClusterStatus, err := w.Libraries.ClusterStatusByClusterId(ctx, clusterId)
	if err != nil {
		return err
	}

	var clusterLibraries tfclusters.LibraryWithAlias
	common.DataToStructPointer(d, tfclusters.ClusterSchema, &clusterLibraries)
	libsToInstall, libsToUninstall := GetLibrariesToInstallAndUninstall(clusterLibraries.Libraries, libsClusterStatus)
	// Install failed libraries again. An install request leaves the status of a
	// library on the cluster unchanged unless the library is marked for uninstall,
	// so uninstall them first. A running cluster doesn't retry every library type,
	// and UpdateAndWait then reports the library as failed again.
	failedLibs := failedLibraries(clusterLibraries.Libraries, libsClusterStatus)
	libsToUninstall = append(libsToUninstall, failedLibs...)
	libsToInstall = append(libsToInstall, failedLibs...)

	clusterInfo, err = clusters.GetByClusterId(ctx, clusterId)
	if err != nil {
		return tfclusters.WrapMissingClusterError(err, d.Id())
	}
	if len(libsToUninstall) > 0 || len(libsToInstall) > 0 {
		if !clusterInfo.IsRunningOrResizing() {
			if _, err = clusters.StartByClusterIdAndWait(ctx, clusterId); err != nil {
				return err
			}
		}
		// clusters.StartAndGetInfo() always returns a running cluster
		// or errors out, so we just know the cluster is active.
		err = w.Libraries.UpdateAndWait(ctx, compute.Update{
			ClusterId: clusterId,
			Install:   libsToInstall,
			Uninstall: libsToUninstall,
		})
		if err != nil {
			return err
		}
		if clusterInfo.State == tfclusters.ClusterStateTerminated {
			log.Printf("[INFO] %s was in TERMINATED state, so terminating it again", clusterId)
			if err = clusters.DeleteByClusterId(ctx, clusterId); err != nil {
				return err
			}
		}
	}
	return nil
}

func resourceClusterDelete(ctx context.Context, d *schema.ResourceData, c *common.DatabricksClient) error {
	w, err := c.WorkspaceClientUnifiedProvider(ctx, d)
	if err != nil {
		return err
	}
	err = w.Clusters.PermanentDeleteByClusterId(ctx, d.Id())
	if err == nil || apierr.IsMissing(err) {
		return nil
	}
	if !tfclusters.IsPinnedClusterError(err) {
		return err
	}
	err = w.Clusters.UnpinByClusterId(ctx, d.Id())
	if err != nil {
		return err
	}
	return w.Clusters.PermanentDeleteByClusterId(ctx, d.Id())
}
