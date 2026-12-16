package tfschema

import (
	"context"
	"fmt"
	"reflect"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/assert"
)

type TestTfSdk struct {
	Description       types.String `tfsdk:"description"`
	Nested            types.List   `tfsdk:"nested"`
	NestedSliceObject types.List   `tfsdk:"nested_slice_object"`
	Map               types.Map    `tfsdk:"map"`
}

func (TestTfSdk) ApplySchemaCustomizations(attrs map[string]AttributeBuilder) map[string]AttributeBuilder {
	attrs["nested_slice_object"] = attrs["nested_slice_object"].(ListNestedAttributeBuilder).AddValidator(listvalidator.SizeAtMost(1)).(AttributeBuilder)

	return attrs
}

func (TestTfSdk) GetComplexFieldTypes(context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"nested":              reflect.TypeOf(NestedTfSdk{}),
		"nested_slice_object": reflect.TypeOf(NestedTfSdk{}),
		"map":                 reflect.TypeOf(types.StringType),
	}
}

type NestedTfSdk struct {
	Name    types.String `tfsdk:"name"`
	Enabled types.Bool   `tfsdk:"enabled"`
}

type stringLengthBetweenValidator struct {
	Max int
	Min int
}

// Description returns a plain text description of the validator's behavior, suitable for a practitioner to understand its impact.
func (v stringLengthBetweenValidator) Description(ctx context.Context) string {
	return fmt.Sprintf("string length must be between %d and %d", v.Min, v.Max)
}

// MarkdownDescription returns a markdown formatted description of the validator's behavior, suitable for a practitioner to understand its impact.
func (v stringLengthBetweenValidator) MarkdownDescription(ctx context.Context) string {
	return fmt.Sprintf("string length must be between `%d` and `%d`", v.Min, v.Max)
}

// Validate runs the main validation logic of the validator, reading configuration data out of `req` and updating `resp` with diagnostics.
func (v stringLengthBetweenValidator) ValidateString(ctx context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	// If the value is unknown or null, there is nothing to validate.
	if req.ConfigValue.IsUnknown() || req.ConfigValue.IsNull() {
		return
	}

	strLen := len(req.ConfigValue.ValueString())

	if strLen < v.Min || strLen > v.Max {
		resp.Diagnostics.AddAttributeError(
			req.Path,
			"Invalid String Length",
			fmt.Sprintf("String length must be between %d and %d, got: %d.", v.Min, v.Max, strLen),
		)

		return
	}
}

func TestCustomizeSchemaSetRequired(t *testing.T) {
	scm := ResourceStructToSchema(context.Background(), TestTfSdk{}, func(c CustomizableSchema) CustomizableSchema {
		c.SetRequired("nested", "enabled")
		return c
	})

	assert.True(t, scm.Attributes["nested"].(schema.ListNestedAttribute).NestedObject.Attributes["enabled"].IsRequired())
}

func TestCustomizeSchemaSetOptional(t *testing.T) {
	scm := ResourceStructToSchema(context.Background(), TestTfSdk{}, func(c CustomizableSchema) CustomizableSchema {
		c.SetOptional("description")
		return c
	})

	assert.True(t, scm.Attributes["description"].IsOptional())
}

func TestCustomizeSchemaSetSensitive(t *testing.T) {
	scm := ResourceStructToSchema(context.Background(), TestTfSdk{}, func(c CustomizableSchema) CustomizableSchema {
		c.SetSensitive("nested", "name")
		return c
	})

	assert.True(t, scm.Attributes["nested"].(schema.ListNestedAttribute).NestedObject.Attributes["name"].IsSensitive())
}

func TestCustomizeSchemaSetDeprecated(t *testing.T) {
	scm := ResourceStructToSchema(context.Background(), TestTfSdk{}, func(c CustomizableSchema) CustomizableSchema {
		c.SetDeprecated("deprecated", "map")
		return c
	})

	assert.True(t, scm.Attributes["map"].GetDeprecationMessage() == "deprecated")
}

func TestCustomizeSchemaSetReadOnly(t *testing.T) {
	scm := ResourceStructToSchema(context.Background(), TestTfSdk{}, func(c CustomizableSchema) CustomizableSchema {
		c.SetReadOnly("map")
		return c
	})
	assert.True(t, !scm.Attributes["map"].IsOptional())
	assert.True(t, !scm.Attributes["map"].IsRequired())
	assert.True(t, scm.Attributes["map"].IsComputed())
}

type testTfSdkListNestedAttribute struct {
	List types.List `tfsdk:"list"`
}

func (testTfSdkListNestedAttribute) GetComplexFieldTypes(context.Context) map[string]reflect.Type {
	return map[string]reflect.Type{
		"list": reflect.TypeOf(NestedTfSdk{}),
	}
}

func TestCustomizeSchemaSetReadOnly_RecursivelySetsFieldsOfListNestedAttributes(t *testing.T) {
	scm := ResourceStructToSchema(context.Background(), testTfSdkListNestedAttribute{}, func(c CustomizableSchema) CustomizableSchema {
		c.SetReadOnly("list")
		return c
	})
	for _, field := range []string{"name", "enabled"} {
		assert.True(t, !scm.Attributes["list"].(schema.ListNestedAttribute).NestedObject.Attributes[field].IsOptional())
		assert.True(t, !scm.Attributes["list"].(schema.ListNestedAttribute).NestedObject.Attributes[field].IsRequired())
		assert.True(t, scm.Attributes["list"].(schema.ListNestedAttribute).NestedObject.Attributes[field].IsComputed())
	}
}

func TestCustomizeSchemaAddValidator(t *testing.T) {
	scm := ResourceStructToSchema(context.Background(), TestTfSdk{}, func(c CustomizableSchema) CustomizableSchema {
		c.AddValidator(stringLengthBetweenValidator{}, "description")
		return c
	})

	assert.True(t, len(scm.Attributes["description"].(schema.StringAttribute).Validators) == 1)
}

func TestCustomizeSchemaAddPlanModifier(t *testing.T) {
	scm := ResourceStructToSchema(context.Background(), TestTfSdk{}, func(c CustomizableSchema) CustomizableSchema {
		c.AddPlanModifier(stringplanmodifier.RequiresReplace(), "description")
		return c
	})

	assert.True(t, len(scm.Attributes["description"].(schema.StringAttribute).PlanModifiers) == 1)
}

func TestCustomizeSchemaObjectTypeValidatorAdded(t *testing.T) {
	scm := ResourceStructToSchema(context.Background(), TestTfSdk{}, func(c CustomizableSchema) CustomizableSchema {
		return c
	})

	assert.True(t, len(scm.Attributes["nested_slice_object"].(schema.ListNestedAttribute).Validators) == 1)
}

func TestCustomizeSchema_SetRequired_PanicOnBlock(t *testing.T) {
	assert.Panics(t, func() {
		_ = ResourceStructToSchema(context.Background(), TestTfSdk{}, func(c CustomizableSchema) CustomizableSchema {
			c.ConfigureAsSdkV2Compatible()
			c.SetRequired("nested")
			return c
		})
	})
}

func TestCustomizeSchema_SetOptional_PanicOnBlock(t *testing.T) {
	assert.Panics(t, func() {
		_ = ResourceStructToSchema(context.Background(), TestTfSdk{}, func(c CustomizableSchema) CustomizableSchema {
			c.ConfigureAsSdkV2Compatible()
			c.SetOptional("nested")
			return c
		})
	})
}

func TestCustomizeSchema_SetSensitive_PanicOnBlock(t *testing.T) {
	assert.Panics(t, func() {
		_ = ResourceStructToSchema(context.Background(), TestTfSdk{}, func(c CustomizableSchema) CustomizableSchema {
			c.ConfigureAsSdkV2Compatible()
			c.SetSensitive("nested")
			return c
		})
	})
}

func TestCustomizeSchema_SetReadOnly_PanicOnBlock(t *testing.T) {
	assert.Panics(t, func() {
		_ = ResourceStructToSchema(context.Background(), TestTfSdk{}, func(c CustomizableSchema) CustomizableSchema {
			c.ConfigureAsSdkV2Compatible()
			c.SetReadOnly("nested")
			return c
		})
	})
}

func TestCustomizeSchema_SetComputed_PanicOnBlock(t *testing.T) {
	assert.Panics(t, func() {
		_ = ResourceStructToSchema(context.Background(), TestTfSdk{}, func(c CustomizableSchema) CustomizableSchema {
			c.ConfigureAsSdkV2Compatible()
			c.SetComputed("nested")
			return c
		})
	})
}

type mockPlanModifier struct{}

// Description implements planmodifier.List.
func (m mockPlanModifier) Description(context.Context) string {
	panic("unimplemented")
}

// MarkdownDescription implements planmodifier.List.
func (m mockPlanModifier) MarkdownDescription(context.Context) string {
	panic("unimplemented")
}

// PlanModifyList implements planmodifier.List.
func (m mockPlanModifier) PlanModifyList(context.Context, planmodifier.ListRequest, *planmodifier.ListResponse) {
	panic("unimplemented")
}

// PlanModifyObject implements planmodifier.Object.
func (m mockPlanModifier) PlanModifyObject(context.Context, planmodifier.ObjectRequest, *planmodifier.ObjectResponse) {
	panic("unimplemented")
}

var _ planmodifier.List = mockPlanModifier{}
var _ planmodifier.Object = mockPlanModifier{}

type mockValidator struct{}

// Description implements validator.List.
func (m mockValidator) Description(context.Context) string {
	panic("unimplemented")
}

// MarkdownDescription implements validator.List.
func (m mockValidator) MarkdownDescription(context.Context) string {
	panic("unimplemented")
}

// ValidateList implements validator.List.
func (m mockValidator) ValidateList(context.Context, validator.ListRequest, *validator.ListResponse) {
	panic("unimplemented")
}

// ValidateObject implements validator.Object.
func (m mockValidator) ValidateObject(context.Context, validator.ObjectRequest, *validator.ObjectResponse) {
	panic("unimplemented")
}

var _ validator.List = mockValidator{}
var _ validator.Object = mockValidator{}

func TestCustomizeSchema_ConfigureAsSdkV2Compatible(t *testing.T) {
	v := mockValidator{}
	pm := mockPlanModifier{}
	computedList := func() ListNestedAttributeBuilder {
		return ListNestedAttributeBuilder{
			Computed: true,
			NestedObject: NestedAttributeObject{Attributes: map[string]AttributeBuilder{
				"child": ListNestedAttributeBuilder{
					Optional: true,
					NestedObject: NestedAttributeObject{Attributes: map[string]AttributeBuilder{
						"value": StringAttributeBuilder{Computed: true},
					}},
				},
			}},
			DeprecationMessage: "deprecated",
			Validators:         []validator.List{v},
			PlanModifiers:      []planmodifier.List{pm},
		}
	}
	computedSingle := func() SingleNestedAttributeBuilder {
		return SingleNestedAttributeBuilder{
			Computed: true,
			Attributes: map[string]AttributeBuilder{
				"child": ListNestedAttributeBuilder{Optional: true},
			},
		}
	}
	testCases := []struct {
		name        string
		baseSchema  NestedBlockObject
		want        NestedBlockObject
		expectPanic bool
	}{
		{
			name: "ListNestedAttribute",
			baseSchema: NestedBlockObject{
				Attributes: map[string]AttributeBuilder{
					"list": ListNestedAttributeBuilder{
						NestedObject: NestedAttributeObject{
							Attributes: map[string]AttributeBuilder{
								"attr": StringAttributeBuilder{},
							},
						},
						DeprecationMessage: "deprecated",
						Validators:         []validator.List{v},
						PlanModifiers:      []planmodifier.List{pm},
					},
				},
			},
			want: NestedBlockObject{
				Blocks: map[string]BlockBuilder{
					"list": ListNestedBlockBuilder{
						NestedObject: NestedBlockObject{
							Attributes: map[string]AttributeBuilder{
								"attr": StringAttributeBuilder{},
							},
						},
						DeprecationMessage: "deprecated",
						Validators:         []validator.List{v},
						PlanModifiers:      []planmodifier.List{pm},
					},
				},
			},
		},
		{
			name: "ListNestedAttribute/RecursiveBlocks",
			baseSchema: NestedBlockObject{
				Attributes: map[string]AttributeBuilder{
					"list": ListNestedAttributeBuilder{
						NestedObject: NestedAttributeObject{
							Attributes: map[string]AttributeBuilder{
								"nested_block": ListNestedAttributeBuilder{
									NestedObject: NestedAttributeObject{
										Attributes: map[string]AttributeBuilder{
											"attr": StringAttributeBuilder{},
										},
									},
								},
							},
						},
					},
				},
			},
			want: NestedBlockObject{
				Blocks: map[string]BlockBuilder{
					"list": ListNestedBlockBuilder{
						NestedObject: NestedBlockObject{
							Blocks: map[string]BlockBuilder{
								"nested_block": ListNestedBlockBuilder{
									NestedObject: NestedBlockObject{
										Attributes: map[string]AttributeBuilder{
											"attr": StringAttributeBuilder{},
										},
									},
								},
							},
						},
					},
				},
			},
		},
		{
			name: "ListNestedAttribute/ComputedOnly",
			baseSchema: NestedBlockObject{Attributes: map[string]AttributeBuilder{
				"list": computedList(),
			}},
			want: NestedBlockObject{Attributes: map[string]AttributeBuilder{
				"list": computedList(),
			}},
		},
		{
			name: "ListNestedAttribute/ComputedOnlyInsideBlock",
			baseSchema: NestedBlockObject{Attributes: map[string]AttributeBuilder{
				"outer": ListNestedAttributeBuilder{
					Optional: true,
					NestedObject: NestedAttributeObject{Attributes: map[string]AttributeBuilder{
						"computed": computedList(),
						"single":   computedSingle(),
					}},
				},
			}},
			want: NestedBlockObject{Blocks: map[string]BlockBuilder{
				"outer": ListNestedBlockBuilder{NestedObject: NestedBlockObject{
					Attributes: map[string]AttributeBuilder{
						"computed": computedList(),
						"single":   computedSingle(),
					},
				}},
			}},
		},
		{
			name: "ListNestedAttribute/Configurable",
			baseSchema: NestedBlockObject{Attributes: map[string]AttributeBuilder{
				"optional":          ListNestedAttributeBuilder{Optional: true},
				"required":          ListNestedAttributeBuilder{Required: true},
				"optional_computed": ListNestedAttributeBuilder{Optional: true, Computed: true},
			}},
			want: NestedBlockObject{Blocks: map[string]BlockBuilder{
				"optional":          ListNestedBlockBuilder{},
				"required":          ListNestedBlockBuilder{},
				"optional_computed": ListNestedBlockBuilder{},
			}},
		},
		{
			name: "SingleNestedAttribute/ComputedOnly",
			baseSchema: NestedBlockObject{Attributes: map[string]AttributeBuilder{
				"single": computedSingle(),
			}},
			want: NestedBlockObject{Attributes: map[string]AttributeBuilder{
				"single": computedSingle(),
			}},
		},
		{
			name:        "SingleNestedAttribute/OptionalPanics",
			baseSchema:  NestedBlockObject{Attributes: map[string]AttributeBuilder{"single": SingleNestedAttributeBuilder{Optional: true}}},
			expectPanic: true,
		},
		{
			name:        "SingleNestedAttribute/RequiredPanics",
			baseSchema:  NestedBlockObject{Attributes: map[string]AttributeBuilder{"single": SingleNestedAttributeBuilder{Required: true}}},
			expectPanic: true,
		},
		{
			name:        "SingleNestedAttribute/OptionalComputedPanics",
			baseSchema:  NestedBlockObject{Attributes: map[string]AttributeBuilder{"single": SingleNestedAttributeBuilder{Optional: true, Computed: true}}},
			expectPanic: true,
		},
		{
			name: "SingleNestedBlock/Panics",
			baseSchema: NestedBlockObject{
				Attributes: map[string]AttributeBuilder{
					"single": SingleNestedAttributeBuilder{
						Attributes: map[string]AttributeBuilder{
							"attr": StringAttributeBuilder{},
						},
						DeprecationMessage: "deprecated",
						Validators:         []validator.Object{v},
						PlanModifiers:      []planmodifier.Object{pm},
					},
				},
			},
			expectPanic: true,
		},
	}
	for _, c := range testCases {
		t.Run(c.name, func(t *testing.T) {
			if c.expectPanic {
				assert.Panics(t, func() {
					convertAttributesToBlocks(c.baseSchema.Attributes, c.baseSchema.Blocks)
				})
				assert.Panics(t, func() {
					ConstructCustomizableSchema(c.baseSchema).ConfigureAsSdkV2Compatible()
				})
			} else {
				got := convertAttributesToBlocks(c.baseSchema.Attributes, c.baseSchema.Blocks)
				if diff := cmp.Diff(c.want, got); diff != "" {
					t.Errorf("convertAttributesToBlocks() mismatch (-want +got):\n%s", diff)
				}
				gotSchema := ConstructCustomizableSchema(c.baseSchema).ConfigureAsSdkV2Compatible()
				if diff := cmp.Diff(c.want, gotSchema.attr.(SingleNestedBlockBuilder).NestedObject); diff != "" {
					t.Errorf("ConfigureAsSdkV2Compatible() mismatch (-want +got):\n%s", diff)
				}
			}
		})
	}
}
