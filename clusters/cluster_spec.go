package clusters

import (
	"fmt"
	"log"
	"time"

	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"

	"github.com/databricks/databricks-sdk-go/service/compute"
	"github.com/databricks/terraform-provider-databricks/common"
	"github.com/databricks/terraform-provider-databricks/libraries"
)

const DefaultProvisionTimeout = 30 * time.Minute
const DbfsDeprecationWarning = "For init scripts use 'volumes', 'workspace' or cloud storage location instead of 'dbfs'."

// ClusterSchema is the schema of the cluster resource. It is built in this
// package, before init registers ClusterSpec and LibraryResource, as it was
// when the cluster resource was part of this package.
var ClusterSchema = resourceClusterSchema()

const (
	unsupportedExceptCreateEditClusterSpecErr = "unsupported type %T, must be one of %scompute.CreateCluster, %scompute.ClusterSpec or %scompute.EditCluster. Please report this issue to the GitHub repo"
)

func SparkConfDiffSuppressFunc(k, old, new string, d *schema.ResourceData) bool {
	isPossiblyLegacyConfig := k == "spark_conf.%" && old == "1" && new == "0"
	isLegacyConfig := k == "spark_conf.spark.databricks.delta.preview.enabled"
	if isPossiblyLegacyConfig || isLegacyConfig {
		log.Printf("[DEBUG] Suppressing diff for k=%#v old=%#v new=%#v", k, old, new)
		return true
	}
	return false
}

// These are aliases which is the reason why we suppress these changes
func DataSecurityModeDiffSuppressFunc(k, old, new string, d *schema.ResourceData) bool {
	if (old != "" && new == "") ||
		(old == "SINGLE_USER" && new == "DATA_SECURITY_MODE_DEDICATED") ||
		(old == "USER_ISOLATION" && new == "DATA_SECURITY_MODE_STANDARD") ||
		((old == "SINGLE_USER" || old == "USER_ISOLATION") && new == "DATA_SECURITY_MODE_AUTO") {
		log.Printf("[DEBUG] Suppressing diff for k=%#v old=%#v new=%#v", k, old, new)
		return true
	}
	return false
}

// suppressUnlessBlockDeleted is the enable predicate for a cloud-attributes
// block (aws_attributes, azure_attributes, gcp_attributes). It suppresses diffs
// by default, which hides the platform echoing cloud attributes the user never
// set, and stops suppressing only when clear_cloud_attributes_on_remove is true
// and the block has been removed from configuration entirely; that produces a
// real diff so the Edit clears the block.
//
// A block that is still present, even partially specified, stays suppressed: the
// predicate keys on block deletion rather than on the flag alone, because the
// flag cannot distinguish a deleted block from a partial one, and suppressing the
// partial case avoids a perpetual diff against platform-defaulted siblings
// (availability, zone_id, ...) the user never set.
func suppressUnlessBlockDeleted(block string) common.DiffSuppressorFn {
	return func(_, _, _ string, d *schema.ResourceData) bool {
		raw, diags := d.GetRawConfigAt(cty.Path{cty.GetAttrStep{Name: "clear_cloud_attributes_on_remove"}})
		if diags.HasError() || raw.IsNull() || !raw.IsKnown() || raw.Type() != cty.Bool || !raw.True() {
			return true // clear_cloud_attributes_on_remove not set: suppress as before
		}
		// A block removed from configuration is represented in raw config as null
		// or, for a TypeList block, an empty list. A present block (even an empty
		// `aws_attributes {}`) is a one-element list, so it is not treated as
		// deleted and suppression is preserved.
		b, bdiags := d.GetRawConfigAt(cty.Path{cty.GetAttrStep{Name: block}})
		if bdiags.HasError() {
			return true
		}
		deleted := b.IsNull() || (b.IsKnown() && b.CanIterateElements() && b.LengthInt() == 0)
		if !deleted {
			return true // block still present in config: suppress (no behavior change)
		}
		return false // clear_cloud_attributes_on_remove set and block deleted: stop suppressing, clear it
	}
}

// This method is a duplicate of ModifyRequestOnInstancePool() in clusters/clusters_api.go that uses Go SDK.
// Long term, ModifyRequestOnInstancePool() in clusters_api.go will be removed once all the resources using clusters are migrated to Go SDK.
func ModifyRequestOnInstancePool(cluster any) error {
	switch c := cluster.(type) {
	case *compute.ClusterSpec:
		// Instance profile id does not exist or not set
		if c.InstancePoolId == "" {
			// Worker must use an instance pool if driver uses an instance pool,
			// therefore empty the computed value for driver instance pool.
			c.DriverInstancePoolId = ""
			return nil
		}
		if c.AwsAttributes != nil {
			// Reset AwsAttributes
			awsAttributes := compute.AwsAttributes{
				InstanceProfileArn: c.AwsAttributes.InstanceProfileArn,
			}
			c.AwsAttributes = &awsAttributes
		}
		if c.AzureAttributes != nil {
			c.AzureAttributes = &compute.AzureAttributes{}
		}
		if c.GcpAttributes != nil {
			gcpAttributes := compute.GcpAttributes{
				GoogleServiceAccount: c.GcpAttributes.GoogleServiceAccount,
			}
			c.GcpAttributes = &gcpAttributes
		}
		c.EnableElasticDisk = false
		c.NodeTypeId = ""
		c.DriverNodeTypeId = ""
		return nil
	case *compute.CreateCluster:
		// Instance profile id does not exist or not set
		if c.InstancePoolId == "" {
			// Worker must use an instance pool if driver uses an instance pool,
			// therefore empty the computed value for driver instance pool.
			c.DriverInstancePoolId = ""
			return nil
		}
		if c.AwsAttributes != nil {
			// Reset AwsAttributes
			awsAttributes := compute.AwsAttributes{
				InstanceProfileArn: c.AwsAttributes.InstanceProfileArn,
			}
			c.AwsAttributes = &awsAttributes
		}
		if c.AzureAttributes != nil {
			c.AzureAttributes = &compute.AzureAttributes{}
		}
		if c.GcpAttributes != nil {
			gcpAttributes := compute.GcpAttributes{
				GoogleServiceAccount: c.GcpAttributes.GoogleServiceAccount,
			}
			c.GcpAttributes = &gcpAttributes
		}
		c.EnableElasticDisk = false
		c.NodeTypeId = ""
		c.DriverNodeTypeId = ""
		return nil
	case *compute.EditCluster:
		// Instance profile id does not exist or not set
		if c.InstancePoolId == "" {
			// Worker must use an instance pool if driver uses an instance pool,
			// therefore empty the computed value for driver instance pool.
			c.DriverInstancePoolId = ""
			return nil
		}
		if c.AwsAttributes != nil {
			// Reset AwsAttributes
			awsAttributes := compute.AwsAttributes{
				InstanceProfileArn: c.AwsAttributes.InstanceProfileArn,
			}
			c.AwsAttributes = &awsAttributes
		}
		if c.AzureAttributes != nil {
			c.AzureAttributes = &compute.AzureAttributes{}
		}
		if c.GcpAttributes != nil {
			gcpAttributes := compute.GcpAttributes{
				GoogleServiceAccount: c.GcpAttributes.GoogleServiceAccount,
			}
			c.GcpAttributes = &gcpAttributes
		}
		c.EnableElasticDisk = false
		c.NodeTypeId = ""
		c.DriverNodeTypeId = ""
		return nil
	default:
		return fmt.Errorf(unsupportedExceptCreateEditClusterSpecErr, cluster, "*", "*", "*")
	}
}

// This method is a duplicate of FixInstancePoolChangeIfAny(d *schema.ResourceData) in clusters/clusters_api.go that uses Go SDK.
// Long term, FixInstancePoolChangeIfAny(d *schema.ResourceData) in clusters_api.go will be removed once all the resources using clusters are migrated to Go SDK.
// https://github.com/databricks/terraform-provider-databricks/issues/824
func FixInstancePoolChangeIfAny(d *schema.ResourceData, cluster any) error {
	switch c := cluster.(type) {
	case *compute.ClusterSpec:
		oldInstancePool, newInstancePool := d.GetChange("instance_pool_id")
		oldDriverPool, newDriverPool := d.GetChange("driver_instance_pool_id")
		if oldInstancePool != newInstancePool &&
			oldDriverPool == oldInstancePool &&
			oldDriverPool == newDriverPool {
			c.DriverInstancePoolId = c.InstancePoolId
		}
		return nil
	case *compute.EditCluster:
		oldInstancePool, newInstancePool := d.GetChange("instance_pool_id")
		oldDriverPool, newDriverPool := d.GetChange("driver_instance_pool_id")
		if oldInstancePool != newInstancePool &&
			oldDriverPool == oldInstancePool &&
			oldDriverPool == newDriverPool {
			c.DriverInstancePoolId = c.InstancePoolId
		}
		return nil
	default:
		return fmt.Errorf(unsupportedExceptCreateEditClusterSpecErr, cluster, "*", "*", "*")
	}
}

func SetForceSendFieldsForCluster(cluster any, d *schema.ResourceData) error {
	switch c := cluster.(type) {
	case *compute.ClusterSpec:
		// Used in jobs.
		if c.Autoscale == nil {
			c.ForceSendFields = append(c.ForceSendFields, "NumWorkers")
		}
		// Workload type is not relevant in jobs clusters.
		return nil
	case *compute.CreateCluster:
		if c.Autoscale == nil {
			c.ForceSendFields = append(c.ForceSendFields, "NumWorkers")
		}
		// If workload type is set by the user, the fields within Clients should always be sent.
		// These default to true if not set.
		if c.WorkloadType != nil {
			c.WorkloadType.Clients.ForceSendFields = []string{"Jobs", "Notebooks"}
		}
		return nil
	case *compute.EditCluster:
		if c.Autoscale == nil {
			c.ForceSendFields = append(c.ForceSendFields, "NumWorkers")
		}
		// If workload type is set by the user, the fields within Clients should always be sent.
		// These default to true if not set.
		if c.WorkloadType != nil {
			c.WorkloadType.Clients.ForceSendFields = []string{"Jobs", "Notebooks"}
		}
		return nil
	default:
		return fmt.Errorf(unsupportedExceptCreateEditClusterSpecErr, cluster, "*", "*", "*")
	}
}

type LibraryWithAlias struct {
	Libraries []compute.Library `json:"libraries,omitempty" tf:"slice_set,alias:library"`
}

type ClusterSpec struct {
	compute.ClusterSpec
	common.Namespace
	LibraryWithAlias
}

func (ClusterSpec) CustomizeSchemaResourceSpecific(s *common.CustomizableSchema) *common.CustomizableSchema {
	s.AddNewField("default_tags", &schema.Schema{
		Type:     schema.TypeMap,
		Computed: true,
	})
	s.AddNewField("is_pinned", &schema.Schema{
		Type:     schema.TypeBool,
		Optional: true,
		Default:  false,
		DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
			if old == "" && new == "false" {
				return true
			}
			return old == new
		},
	})
	s.AddNewField("no_wait", &schema.Schema{
		Type:     schema.TypeBool,
		Optional: true,
		Default:  false,
		DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
			if old == "" && new == "false" {
				return true
			}
			return old == new
		},
	})
	s.AddNewField("state", &schema.Schema{
		Type:     schema.TypeString,
		Computed: true,
	})
	s.AddNewField("url", &schema.Schema{
		Type:     schema.TypeString,
		Computed: true,
	})
	s.AddNewField("autotermination_minutes", &schema.Schema{
		Type:     schema.TypeInt,
		Optional: true,
		Default:  60,
	})
	// Opt-in flag: when true, removing a cloud-attributes block
	// (aws_attributes, azure_attributes, gcp_attributes) from config clears it
	// instead of the removal being suppressed. Keeping the block, even partially
	// specified, is unaffected; only removing the whole block clears.
	// Defaults to false to preserve backward-compatible diff suppression.
	s.AddNewField("clear_cloud_attributes_on_remove", &schema.Schema{
		Type:     schema.TypeBool,
		Optional: true,
		Default:  false,
	})
	s.SchemaPath("spark_version").SetRequired()
	return s
}

func (ClusterSpec) CustomizeSchema(s *common.CustomizableSchema) *common.CustomizableSchema {
	common.NamespaceCustomizeSchema(s)
	s.SchemaPath("enable_elastic_disk").SetComputed()
	s.SchemaPath("enable_local_disk_encryption").SetComputed()
	s.SchemaPath("node_type_id").SetComputed().SetConflictsWith([]string{"driver_instance_pool_id", "instance_pool_id"})
	s.SchemaPath("driver_node_type_id").SetComputed().SetConflictsWith([]string{"driver_instance_pool_id", "instance_pool_id"})
	s.SchemaPath("driver_instance_pool_id").SetComputed().SetConflictsWith([]string{"driver_node_type_id", "node_type_id"})
	s.SchemaPath("ssh_public_keys").SetMaxItems(10)
	s.SchemaPath("init_scripts").SetMaxItems(10)
	s.SchemaPath("init_scripts", "dbfs").SetDeprecated(DbfsDeprecationWarning)
	s.SchemaPath("init_scripts", "dbfs", "destination").SetRequired()
	s.SchemaPath("init_scripts", "s3", "destination").SetRequired()
	s.SchemaPath("init_scripts", "volumes", "destination").SetRequired()
	s.SchemaPath("init_scripts", "workspace", "destination").SetRequired()
	s.SchemaPath("workload_type", "clients").SetRequired()
	s.SchemaPath("workload_type", "clients", "notebooks").SetDefault(true)
	s.SchemaPath("workload_type", "clients", "jobs").SetDefault(true)
	s.SchemaPath("library").Schema.Set = func(i any) int {
		lib := libraries.NewLibraryFromInstanceState(i)
		return schema.HashString(lib.String())
	}
	s.SchemaPath("library", "egg").SetDeprecated(EggDeprecationWarning)
	s.AddNewField("idempotency_token", &schema.Schema{
		Type:     schema.TypeString,
		Optional: true,
		ForceNew: true,
	})
	s.SchemaPath("data_security_mode").SetCustomSuppressDiff(DataSecurityModeDiffSuppressFunc)
	s.SchemaPath("docker_image", "url").SetRequired()
	s.SchemaPath("docker_image", "basic_auth", "password").SetRequired().SetSensitive()
	s.SchemaPath("docker_image", "basic_auth", "username").SetRequired()
	s.SchemaPath("spark_conf").SetCustomSuppressDiff(SparkConfDiffSuppressFunc)
	s.SchemaPath("aws_attributes").SetConditionalSuppressDiff(suppressUnlessBlockDeleted("aws_attributes")).SetConflictsWith([]string{"azure_attributes", "gcp_attributes"})
	s.SchemaPath("azure_attributes").SetConditionalSuppressDiff(suppressUnlessBlockDeleted("azure_attributes")).SetConflictsWith([]string{"aws_attributes", "gcp_attributes"})
	s.SchemaPath("gcp_attributes").SetConditionalSuppressDiff(suppressUnlessBlockDeleted("gcp_attributes")).SetConflictsWith([]string{"aws_attributes", "azure_attributes"})
	s.SchemaPath("autoscale", "max_workers").SetOptional()
	s.SchemaPath("autoscale", "min_workers").SetOptional()
	s.SchemaPath("cluster_log_conf", "dbfs", "destination").SetRequired()
	s.SchemaPath("cluster_log_conf", "s3", "destination").SetRequired()
	s.SchemaPath("cluster_log_conf", "volumes", "destination").SetRequired()
	s.AddNewField("cluster_id", &schema.Schema{
		Type:     schema.TypeString,
		Computed: true,
	})
	s.SchemaPath("instance_pool_id").SetConflictsWith([]string{"driver_node_type_id", "node_type_id"})
	s.SchemaPath("runtime_engine").SetValidateFunc(validation.StringInSlice([]string{"PHOTON", "STANDARD"}, false))
	s.SchemaPath("num_workers").SetDefault(0).SetValidateDiagFunc(validation.ToDiagFunc(validation.IntAtLeast(0)))
	s.AddNewField("cluster_mount_info", &schema.Schema{
		Type:     schema.TypeList,
		Optional: true,
		Elem: &schema.Resource{
			Schema: common.StructToSchema(MountInfo{}, nil),
		},
	})
	// Adding it back in the resource specific customization function because it is not relevant for other resources.
	s.RemoveField("autotermination_minutes")

	return s
}

func resourceClusterSchema() map[string]*schema.Schema {
	return common.StructToSchema(ClusterSpec{}, nil)
}

func init() {
	common.RegisterResourceProvider(compute.ClusterSpec{}, ClusterSpec{})
	common.RegisterResourceProvider(compute.Library{}, LibraryResource{})
}
