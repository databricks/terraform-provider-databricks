// Code generated from OpenAPI specs by Databricks SDK Generator. DO NOT EDIT.
package tfschema

import "maps"

// Blockable is an interface that can be implemented by an AttributeBuilder to convert it to a BlockBuilder.
type Blockable interface {
	// ToBlock converts the AttributeBuilder to a BlockBuilder.
	ToBlock() BlockBuilder
}

// convertAttributesToBlocks converts configurable Blockable attributes to blocks.
// Computed-only attributes remain attributes because blocks cannot be computed.
func convertAttributesToBlocks(attributes map[string]AttributeBuilder, blocks map[string]BlockBuilder) NestedBlockObject {
	newAttributes := make(map[string]AttributeBuilder)
	newBlocks := make(map[string]BlockBuilder)
	for name, attr := range attributes {
		if blockable, ok := attr.(Blockable); ok && !isComputedOnly(attr) {
			newBlocks[name] = blockable.ToBlock()
		} else {
			newAttributes[name] = attr
		}
	}
	maps.Copy(newBlocks, blocks)
	if len(newAttributes) == 0 {
		newAttributes = nil
	}
	if len(newBlocks) == 0 {
		newBlocks = nil
	}
	return NestedBlockObject{
		Attributes: newAttributes,
		Blocks:     newBlocks,
	}
}

func isComputedOnly(attr AttributeBuilder) bool {
	var computed, optional, required bool
	switch a := attr.(type) {
	case ListNestedAttributeBuilder:
		computed, optional, required = a.Computed, a.Optional, a.Required
	case SingleNestedAttributeBuilder:
		computed, optional, required = a.Computed, a.Optional, a.Required
	}
	return computed && !optional && !required
}
