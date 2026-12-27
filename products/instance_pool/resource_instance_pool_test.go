package instance_pool

import (
	"testing"

	"github.com/databricks/databricks-sdk-go/apierr"
	"github.com/databricks/terraform-provider-databricks/qa"
	"github.com/stretchr/testify/assert"
)

func TestResourceInstancePoolCreate(t *testing.T) {
	qa.ResourceFixture{
		Fixtures: []qa.HTTPFixture{
			{
				Method:   "POST",
				Resource: "/api/2.0/instance-pools/create",
				ExpectedRequest: InstancePool{
					InstancePoolName:                   "Shared Pool",
					MinIdleInstances:                   10,
					MaxCapacity:                        1000,
					NodeTypeID:                         "i3.xlarge",
					IdleInstanceAutoTerminationMinutes: 15,
					EnableElasticDisk:                  true,
				},
				Response: InstancePoolAndStats{
					InstancePoolID: "abc",
				},
			},
			{
				Method:   "GET",
				Resource: "/api/2.0/instance-pools/get?instance_pool_id=abc",
				Response: InstancePoolAndStats{
					InstancePoolID:                     "abc",
					InstancePoolName:                   "Shared Pool",
					MinIdleInstances:                   10,
					MaxCapacity:                        1000,
					NodeTypeID:                         "i3.xlarge",
					IdleInstanceAutoTerminationMinutes: 15,
					EnableElasticDisk:                  true,
				},
			},
		},
		Resource: ResourceInstancePool(),
		State: map[string]any{
			"idle_instance_autotermination_minutes": 15,
			"instance_pool_name":                    "Shared Pool",
			"max_capacity":                          1000,
			"min_idle_instances":                    10,
			"node_type_id":                          "i3.xlarge",
		},
		Create: true,
	}.ApplyAndExpectData(t, map[string]any{
		"id":                                    "abc",
		"idle_instance_autotermination_minutes": 15,
		"instance_pool_name":                    "Shared Pool",
		"max_capacity":                          1000,
		"min_idle_instances":                    10,
		"node_type_id":                          "i3.xlarge",
		"enable_elastic_disk":                   true,
	})
}

func TestResourceInstancePoolCreate_Error(t *testing.T) {
	d, err := qa.ResourceFixture{
		Fixtures: []qa.HTTPFixture{
			{
				Method:   "POST",
				Resource: "/api/2.0/instance-pools/create",
				Response: apierr.APIError{
					ErrorCode: "INVALID_REQUEST",
					Message:   "Internal error happened",
				},
				Status: 400,
			},
		},
		Resource: ResourceInstancePool(),
		State: map[string]any{
			"idle_instance_autotermination_minutes": 15,
			"instance_pool_name":                    "Shared Pool",
			"max_capacity":                          1000,
			"min_idle_instances":                    10,
			"node_type_id":                          "i3.xlarge",
		},
		Create: true,
	}.Apply(t)
	qa.AssertErrorStartsWith(t, err, "Internal error happened")
	assert.Equal(t, "", d.Id(), "Id should be empty for error creates")
}

func TestResourceInstancePoolRead(t *testing.T) {
	qa.ResourceFixture{
		Fixtures: []qa.HTTPFixture{
			{
				Method:   "GET",
				Resource: "/api/2.0/instance-pools/get?instance_pool_id=abc",
				Response: InstancePoolAndStats{
					InstancePoolID:                     "abc",
					InstancePoolName:                   "Shared Pool",
					MinIdleInstances:                   10,
					MaxCapacity:                        1000,
					NodeTypeID:                         "i3.xlarge",
					IdleInstanceAutoTerminationMinutes: 15,
					EnableElasticDisk:                  true,
				},
			},
		},
		Resource: ResourceInstancePool(),
		Read:     true,
		New:      true,
		ID:       "abc",
	}.ApplyAndExpectData(t, map[string]any{
		"id":                                    "abc",
		"idle_instance_autotermination_minutes": 15,
		"instance_pool_name":                    "Shared Pool",
		"max_capacity":                          1000,
		"min_idle_instances":                    10,
		"node_type_id":                          "i3.xlarge",
		"enable_elastic_disk":                   true,
	})
}

func TestResourceInstancePoolRead_NotFound(t *testing.T) {
	qa.ResourceFixture{
		Fixtures: []qa.HTTPFixture{
			{
				Method:   "GET",
				Resource: "/api/2.0/instance-pools/get?instance_pool_id=abc",
				Response: apierr.APIError{
					ErrorCode: "NOT_FOUND",
					Message:   "Item not found",
				},
				Status: 404,
			},
		},
		Resource: ResourceInstancePool(),
		Read:     true,
		Removed:  true,
		ID:       "abc",
	}.ApplyNoError(t)
}

func TestResourceInstancePoolRead_Error(t *testing.T) {
	d, err := qa.ResourceFixture{
		Fixtures: []qa.HTTPFixture{
			{
				Method:   "GET",
				Resource: "/api/2.0/instance-pools/get?instance_pool_id=abc",
				Response: apierr.APIError{
					ErrorCode: "INVALID_REQUEST",
					Message:   "Internal error happened",
				},
				Status: 400,
			},
		},
		Resource: ResourceInstancePool(),
		Read:     true,
		ID:       "abc",
	}.Apply(t)
	qa.AssertErrorStartsWith(t, err, "Internal error happened")
	assert.Equal(t, "abc", d.Id(), "Id should not be empty for error reads")
}

func TestResourceInstancePoolUpdate(t *testing.T) {
	qa.ResourceFixture{
		Fixtures: []qa.HTTPFixture{
			{
				Method:   "POST",
				Resource: "/api/2.0/instance-pools/edit",
				ExpectedRequest: InstancePool{
					EnableElasticDisk:                  true,
					InstancePoolID:                     "abc",
					MaxCapacity:                        500,
					NodeTypeID:                         "i3.xlarge",
					IdleInstanceAutoTerminationMinutes: 20,
					InstancePoolName:                   "Restricted Pool",
					MinIdleInstances:                   5,
				},
			},
			{
				Method:   "GET",
				Resource: "/api/2.0/instance-pools/get?instance_pool_id=abc",
				Response: InstancePoolAndStats{
					EnableElasticDisk:                  true,
					InstancePoolID:                     "abc",
					MaxCapacity:                        500,
					NodeTypeID:                         "i3.xlarge",
					IdleInstanceAutoTerminationMinutes: 20,
					InstancePoolName:                   "Restricted Pool",
					MinIdleInstances:                   5,
				},
			},
		},
		Resource: ResourceInstancePool(),
		State: map[string]any{
			"idle_instance_autotermination_minutes": 20,
			"instance_pool_name":                    "Restricted Pool",
			"max_capacity":                          500,
			"min_idle_instances":                    5,
			"node_type_id":                          "i3.xlarge",
		},
		InstanceState: map[string]string{
			"node_type_id":        "i3.xlarge",
			"enable_elastic_disk": "true",
		},
		Update: true,
		ID:     "abc",
	}.ApplyAndExpectData(t, map[string]any{
		"id":                                    "abc",
		"idle_instance_autotermination_minutes": 20,
		"instance_pool_name":                    "Restricted Pool",
		"max_capacity":                          500,
		"min_idle_instances":                    5,
		"node_type_id":                          "i3.xlarge",
		"enable_elastic_disk":                   true,
	})
}
func TestResourceInstancePoolUpdate_Error(t *testing.T) {
	d, err := qa.ResourceFixture{
		Fixtures: []qa.HTTPFixture{
			{ // read log output for better stub url...
				Method:   "POST",
				Resource: "/api/2.0/instance-pools/edit",
				Response: apierr.APIError{
					ErrorCode: "INVALID_REQUEST",
					Message:   "Internal error happened",
				},
				Status: 400,
			},
		},
		Resource: ResourceInstancePool(),
		State: map[string]any{
			"idle_instance_autotermination_minutes": 20,
			"instance_pool_name":                    "Restricted Pool",
			"max_capacity":                          500,
			"min_idle_instances":                    5,
			"node_type_id":                          "i3.xlarge",
		},
		Update:      true,
		RequiresNew: true,
		ID:          "abc",
	}.Apply(t)
	qa.AssertErrorStartsWith(t, err, "Internal error happened")
	assert.Equal(t, "abc", d.Id())
}

func TestResourceInstancePoolDelete(t *testing.T) {
	qa.ResourceFixture{
		Fixtures: []qa.HTTPFixture{
			{
				Method:   "POST",
				Resource: "/api/2.0/instance-pools/delete",
				ExpectedRequest: map[string]string{
					"instance_pool_id": "abc",
				},
			},
		},
		Resource: ResourceInstancePool(),
		Delete:   true,
		ID:       "abc",
	}.ApplyAndExpectData(t, map[string]any{"id": "abc"})
}

func TestResourceInstancePoolDelete_Error(t *testing.T) {
	d, err := qa.ResourceFixture{
		Fixtures: []qa.HTTPFixture{
			{
				Method:   "POST",
				Resource: "/api/2.0/instance-pools/delete",
				Response: apierr.APIError{
					ErrorCode: "INVALID_REQUEST",
					Message:   "Internal error happened",
				},
				Status: 400,
			},
		},
		Resource: ResourceInstancePool(),
		Delete:   true,
		ID:       "abc",
	}.Apply(t)
	qa.AssertErrorStartsWith(t, err, "Internal error happened")
	assert.Equal(t, "abc", d.Id())
}

// Regression test: the Create request body must carry
// "enable_elastic_disk": false when the user opts out. A map[string]any
// ExpectedRequest is used so the comparison does not depend on the
// InstancePool struct's own JSON tags.
func TestResourceInstancePoolCreate_ElasticDiskDisabled(t *testing.T) {
	qa.ResourceFixture{
		Fixtures: []qa.HTTPFixture{
			{
				Method:   "POST",
				Resource: "/api/2.0/instance-pools/create",
				ExpectedRequest: map[string]any{
					"custom_tags":                           nil,
					"enable_elastic_disk":                   false,
					"idle_instance_autotermination_minutes": 15,
					"instance_pool_name":                    "Shared Pool",
					"max_capacity":                          1000,
					"min_idle_instances":                    10,
					"node_type_id":                          "i3.xlarge",
				},
				Response: InstancePoolAndStats{
					InstancePoolID: "abc",
				},
			},
			{
				Method:   "GET",
				Resource: "/api/2.0/instance-pools/get?instance_pool_id=abc",
				Response: InstancePoolAndStats{
					InstancePoolID:                     "abc",
					InstancePoolName:                   "Shared Pool",
					MinIdleInstances:                   10,
					MaxCapacity:                        1000,
					NodeTypeID:                         "i3.xlarge",
					IdleInstanceAutoTerminationMinutes: 15,
					EnableElasticDisk:                  false,
				},
			},
		},
		Resource: ResourceInstancePool(),
		State: map[string]any{
			"enable_elastic_disk":                   false,
			"idle_instance_autotermination_minutes": 15,
			"instance_pool_name":                    "Shared Pool",
			"max_capacity":                          1000,
			"min_idle_instances":                    10,
			"node_type_id":                          "i3.xlarge",
		},
		Create: true,
	}.ApplyAndExpectData(t, map[string]any{
		"id":                  "abc",
		"enable_elastic_disk": false,
	})
}
