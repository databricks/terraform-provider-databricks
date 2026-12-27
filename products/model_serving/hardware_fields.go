package model_serving

import (
	"reflect"
	"slices"
	"strings"

	"github.com/databricks/databricks-sdk-go/service/serving"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

	"github.com/databricks/terraform-provider-databricks/common"
)

// servingEndpointRequest builds the create or update request from the plan.
func servingEndpointRequest(d *schema.ResourceData, s map[string]*schema.Schema) serving.CreateServingEndpoint {
	var e serving.CreateServingEndpoint
	common.DataToStructPointer(d, s, &e)
	dropUnconfiguredWorkloadType(d, e.Config)
	return e
}

// dropUnconfiguredWorkloadType makes a served entity or model whose configuration sets compute_type but
// not workload_type send only compute_type. workload_type is computed, so the plan carries the value the
// API last returned, and sending it with an edited compute_type selects different compute, which the API
// rejects. A configuration that sets both sends both, so the API rejects a mismatch instead of the plan
// showing drift. The fields are found by JSON name, so this does nothing until the SDK has compute_type.
func dropUnconfiguredWorkloadType(d *schema.ResourceData, config *serving.EndpointCoreConfigInput) {
	if config == nil {
		return
	}
	rawConfig := ctyBlockList(d.GetRawConfig(), "config")
	if len(rawConfig) == 0 {
		return
	}
	dropUnconfiguredWorkloadTypeOfItems(ctyBlockList(rawConfig[0], "served_entities"), config.ServedEntities, "entity_name")
	dropUnconfiguredWorkloadTypeOfItems(ctyBlockList(rawConfig[0], "served_models"), config.ServedModels, "model_name")
}

// rawItems are the configuration blocks as written, which ignore_changes doesn't apply to.
func dropUnconfiguredWorkloadTypeOfItems[T any](rawItems []cty.Value, items []T, entityKey string) {
	for i := range items {
		raw, ok := configBlockForRequestItem(rawItems, i, &items[i], entityKey)
		if !ok || ctyAttrConfigured(raw, "workload_type") {
			continue
		}
		// Under ignore_changes the plan can carry the state's compute_type rather than the configured one;
		// the planned values are then sent as they are.
		computeType := stringFieldByJSONName(&items[i], "compute_type")
		if computeType == "" || computeType != ctyString(raw, "compute_type") {
			continue
		}
		clearStringFieldByJSONName(&items[i], "workload_type")
	}
}

// configBlockForRequestItem finds the configuration block a planned request item came from. The plan
// can differ from the configuration as written, for example under ignore_changes, so a block pairs with
// the item only when it names the item, or, when unnamed, sits at the item's position with its entity.
func configBlockForRequestItem(rawItems []cty.Value, i int, item any, entityKey string) (cty.Value, bool) {
	name := stringFieldByJSONName(item, "name")
	if name != "" {
		for _, raw := range rawItems {
			if ctyString(raw, "name") == name {
				return raw, true
			}
		}
	}
	if i < len(rawItems) && ctyString(rawItems[i], "name") == "" &&
		ctyString(rawItems[i], entityKey) == stringFieldByJSONName(item, entityKey) {
		return rawItems[i], true
	}
	return cty.NilVal, false
}

func ctyBlockList(block cty.Value, attr string) []cty.Value {
	if block.IsNull() || !block.IsKnown() || !block.Type().IsObjectType() || !block.Type().HasAttribute(attr) {
		return nil
	}
	v := block.GetAttr(attr)
	if v.IsNull() || !v.IsKnown() || !(v.Type().IsListType() || v.Type().IsSetType() || v.Type().IsTupleType()) {
		return nil
	}
	return v.AsValueSlice()
}

// An unknown value is set by an expression, so it counts as configured; an empty string does not.
func ctyAttrConfigured(block cty.Value, attr string) bool {
	if !block.Type().IsObjectType() || !block.Type().HasAttribute(attr) {
		return false
	}
	v := block.GetAttr(attr)
	if v.IsNull() {
		return false
	}
	return !v.IsKnown() || v.Type() != cty.String || v.AsString() != ""
}

func ctyString(block cty.Value, attr string) string {
	if !block.Type().IsObjectType() || !block.Type().HasAttribute(attr) {
		return ""
	}
	v := block.GetAttr(attr)
	if v.IsNull() || !v.IsKnown() || v.Type() != cty.String {
		return ""
	}
	return v.AsString()
}

func stringFieldByJSONName(structPtr any, jsonName string) string {
	v := reflect.ValueOf(structPtr).Elem()
	for i := 0; i < v.NumField(); i++ {
		f := v.Type().Field(i)
		if strings.Split(f.Tag.Get("json"), ",")[0] == jsonName && f.Type.Kind() == reflect.String {
			return v.Field(i).String()
		}
	}
	return ""
}

// clearStringFieldByJSONName also drops the field from ForceSendFields, so it is left out of the request.
func clearStringFieldByJSONName(structPtr any, jsonName string) {
	v := reflect.ValueOf(structPtr).Elem()
	for i := 0; i < v.NumField(); i++ {
		f := v.Type().Field(i)
		if strings.Split(f.Tag.Get("json"), ",")[0] != jsonName || f.Type.Kind() != reflect.String {
			continue
		}
		v.Field(i).SetString("")
		if fsf := v.FieldByName("ForceSendFields"); fsf.IsValid() && fsf.CanSet() {
			if fields, ok := fsf.Interface().([]string); ok {
				fsf.Set(reflect.ValueOf(slices.DeleteFunc(slices.Clone(fields), func(s string) bool { return s == f.Name })))
			}
		}
		return
	}
}
