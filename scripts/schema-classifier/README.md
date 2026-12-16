# schema-classifier

Classifies deltas between two `terraform providers schema -json` dumps as **breaking** or **non-breaking**. Its `text` and `markdown` reports exit non-zero on any breaking change, and `scripts/diff-schema.sh` runs it after the existing `jd` JSON diff. Its `json` output lists every change entry for tools that render their own view of the diff, such as release notes, and doesn't gate.

## Scope

The classifier looks **only** at what Terraform Core sees in the JSON schema dump. Provider-side concepts that are not part of that dump (`ForceNew`, `ConflictsWith`, `ExactlyOneOf`, `ValidateFunc`, `DiffSuppressFunc`, `Default`, etc.) are intentionally out of scope. Catching those would require a different dump source (a custom Go-side dumper) and is tracked as future work.

## Rule taxonomy

Every rule below is encoded in `classify.go` and pinned by a unit test in `classify_test.go`. The rationale column says why we landed on the verdict.

### Breaking: these make the `text` and `markdown` reports exit non-zero

| Rule | Path-level signal | Rationale |
|---|---|---|
| `ProviderRemoved` | A provider disappears from the dump | Treated as breaking to be safe: every resource and data source of the provider disappears from the dump with it |
| `ResourceRemoved` / `DataSourceRemoved` | A resource or data source disappears from the dump | Configs referencing it fail to plan |
| `AttributeRemoved` | An attribute disappears from a resource / data source / nested block | Configs setting it fail with `Unsupported argument` |
| `RequiredAttributeAdded` | A new attribute appears with `required: true` | Existing configs that don't set it fail with `Missing required argument` |
| `OptionalToRequired` | Attribute went from `optional: true` to `required: true` | Configs missing it now error |
| `ComputedOnlyToRequired` | Attribute was computed-only (Computed=true, Optional=false, Required=false) and is now required | Users couldn't set it before; now they must. Existing configs that relied on the API default error |
| `BecameComputedOnly` | A previously-settable attribute is now computed-only | Configs that set it fail (the schema rejects writes) |
| `ComputedRemoved` | A still-settable attribute loses `computed: true` | Drift behavior changes — values previously sourced from the API now show as permanent diffs |
| `SensitiveRemoved` | `sensitive: true` → `sensitive: false` | Un-masks previously hidden values in plan output; secrets may leak to CI logs / screenshots / session recordings |
| `TypeChanged` | An attribute's cty `type` JSON differs, OR `nested_type` is added/removed on an existing attribute | HCL value coercion breaks (e.g. `string` → `number`, `list(string)` → `list(number)`). Sub-attribute changes within an existing nested type recurse via the normal rules below — only an overall shape change emits `TypeChanged`. |
| `BlockTypeRemoved` | A nested block disappears | Configs declaring the block fail with `Unsupported block type` |
| `RequiredBlockTypeAdded` | A new nested block appears with `min_items > 0` | Required-by-definition; existing configs without it fail |
| `NestingModeChanged` | `nesting_mode` changes (e.g. `list` → `set`, `single` → `list`) | Plan diffs and/or HCL syntax change |
| `MinItemsIncreased` | A block's `min_items` increased | Previously-valid configs may now fall short |
| `MaxItemsDecreased` | A block's `max_items` decreased (or a previously-unbounded cap was introduced and is lower than reality) | Previously-valid configs may now exceed |

### Non-breaking — surfaced for awareness, not blocking

| Rule | Path-level signal | Rationale |
|---|---|---|
| `ProviderAdded` | A new provider appears in the dump | Pure addition |
| `ResourceAdded` / `DataSourceAdded` | A new resource or data source appears | Pure addition |
| `OptionalAttributeAdded` | A new attribute appears with `optional: true` | Pure addition |
| `ComputedAttributeAdded` | A new attribute appears as computed-only | Pure addition; user can't set it |
| `RequiredToOptional` | Attribute went from `required: true` to `optional: true` | Strictly looser — every previously-valid config remains valid |
| `ComputedAdded` | A still-settable attribute gained `computed: true` | Strictly looser drift behavior |
| `SensitiveAdded` | `sensitive: false` → `sensitive: true` | Output is now masked; no config validity impact |
| `BlockTypeAdded` | A new nested block with `min_items=0` (or unset) | Pure addition |
| `MaxItemsRelaxed` | A block's `max_items` increased or was removed | Strictly looser |
| `MinItemsDecreased` | A block's `min_items` decreased | Strictly looser |
| _Description-only changes_ | `description` / `description_kind` / `deprecated` toggles | Cosmetic / advisory only. The classifier emits no change entry for them |

### What we do not detect (by design — out of scope)

These are real concerns but invisible in `terraform providers schema -json`. Reviewers must catch them manually until/unless we replace the dump source.

| Concern | Why we miss it |
|---|---|
| `ForceNew` flip on an existing attribute | Not in the schema dump; SDKv2 emits it as plan-time `RequiresReplace`, Plugin Framework as a `planmodifier.RequiresReplace()`. Terraform Core never needs the flag, so the dump strips it. |
| `ConflictsWith` / `ExactlyOneOf` / `AtLeastOneOf` / `RequiredWith` changes | Provider-side validation, not in the dump |
| `ValidateFunc` / `ValidateDiagFunc` tightening | Provider-side, not in the dump |
| `Default` value changes | Materialized at apply time on the provider side, not in the dump |
| `DiffSuppressFunc` changes | Provider-side, not in the dump |
| Resource rename | Indistinguishable from delete + add in the dump |

## Local use

```sh
make diff-schema            # prints the jd JSON diff and the classifier report; exits non-zero on breaking
ALLOW_BREAKING=1 make diff-schema   # same, but always exits 0 (handy for inspecting the report)
```

Or run the binary against pre-dumped schemas:

```sh
go build -mod=mod -o /tmp/schema-classifier ./scripts/schema-classifier
/tmp/schema-classifier --base BASE.json --head HEAD.json [--format text|markdown|json] [--allow-breaking]
```

Exit codes for `text` and `markdown`:

- `0`: no breaking changes, or `--allow-breaking` is set.
- `1`: breaking change(s) detected.
- `2`: invocation error, such as a missing flag or an input that is not a provider schema dump.

`json` exits `0` on any diff, breaking changes included, and `2` on an invocation error.

Both inputs must be `terraform providers schema -json` dumps. The classifier rejects an input with exit `2` when:

- it has no `format_version`, such as `null` or `{}`.
- its `format_version` is not `1.x`, the only dump format the classifier reads.
- a provider in `provider_schemas` is `null`.
- it has no providers and has a top-level key other than `format_version` and `provider_schemas`, as a `terraform show -json` plan or state does.

A dump with no providers, such as `{"format_version":"1.0"}`, is still valid. The `terraform show -json` output of an empty state looks the same, so the classifier can't reject it. Without these checks, `null`, `{}` or a plan would read as a schema with no providers. As `--head`, such an input would make the report list every base provider as removed.

## JSON output

`--format json` prints one JSON object with every change entry, breaking and non-breaking, sorted by `path`. The `text` and `markdown` reports list the same entries, but grouped with the breaking ones first. Nothing is filtered or grouped, so a consumer decides which entries to show and how to word them. Downstream tools decode this output, so treat its shape as a contract: add fields rather than rename or remove them, and add a row below for each new `kind`.

```json
{
  "changes": [
    {
      "kind": "OptionalAttributeAdded",
      "severity": "non-breaking",
      "provider": "registry.terraform.io/databricks/databricks",
      "artifact_kind": "resource",
      "artifact": "databricks_widget",
      "element": "attribute",
      "attribute_path": "spec.max_workers",
      "path": "registry.terraform.io/databricks/databricks.resource.databricks_widget.block_types.spec.attributes.max_workers",
      "message": "New optional attribute \"max_workers\" added"
    }
  ]
}
```

An empty diff prints an empty `changes` list, never `null`. Every field is always present and is a string:

| Field | Values | Meaning |
|---|---|---|
| `kind` | one of the kinds below | The rule that matched |
| `severity` | `breaking`, `non-breaking` | Whether the change breaks existing configurations, as the kind table says |
| `provider` | a provider source address | The provider the change belongs to |
| `artifact_kind` | `provider`, `resource`, `data_source` | The schema the change is in: the provider's own configuration schema (or the whole provider, for `ProviderAdded` and `ProviderRemoved`), a resource, or a data source |
| `artifact` | a type name, such as `databricks_widget` | The resource or data source type name. For `artifact_kind` `provider`, the provider source address |
| `element` | `artifact`, `attribute`, `block` | What changed: the artifact itself (added or removed), an attribute, or a nested block |
| `attribute_path` | a dotted path, such as `spec.max_workers` | The attribute or block inside the artifact, joining the names of the enclosing blocks and nested attributes. Empty when `element` is `artifact` |
| `path` | a dotted path | The change's full location, as the `text` and `markdown` reports print it. It identifies the change for display and sorting, but it is not a path through the dump's JSON: it writes `resource` for `resource_schemas.<name>.block`, for example. Use the fields above to locate the change |
| `message` | free text | A one-line description of the change for people. Don't parse it |

Each kind always has the same `severity`. Most kinds also have one `element`, but the last five can have either, so read `element` from the entry rather than infer it from `kind`:

| `kind` | `severity` | `element` |
|---|---|---|
| `ProviderAdded` | `non-breaking` | `artifact` |
| `ProviderRemoved` | `breaking` | `artifact` |
| `ResourceAdded` | `non-breaking` | `artifact` |
| `ResourceRemoved` | `breaking` | `artifact` |
| `DataSourceAdded` | `non-breaking` | `artifact` |
| `DataSourceRemoved` | `breaking` | `artifact` |
| `OptionalAttributeAdded` | `non-breaking` | `attribute` |
| `ComputedAttributeAdded` | `non-breaking` | `attribute` |
| `RequiredAttributeAdded` | `breaking` | `attribute` |
| `AttributeRemoved` | `breaking` | `attribute` |
| `TypeChanged` | `breaking` | `attribute` |
| `OptionalToRequired` | `breaking` | `attribute` |
| `ComputedOnlyToRequired` | `breaking` | `attribute` |
| `RequiredToOptional` | `non-breaking` | `attribute` |
| `ComputedAdded` | `non-breaking` | `attribute` |
| `ComputedRemoved` | `breaking` | `attribute` |
| `BecameComputedOnly` | `breaking` | `attribute` |
| `SensitiveAdded` | `non-breaking` | `attribute` |
| `SensitiveRemoved` | `breaking` | `attribute` |
| `BlockTypeAdded` | `non-breaking` | `block` |
| `RequiredBlockTypeAdded` | `breaking` | `block` |
| `BlockTypeRemoved` | `breaking` | `block` |
| `NestingModeChanged` | `breaking` | `attribute` or `block` |
| `MinItemsIncreased` | `breaking` | `attribute` or `block` |
| `MinItemsDecreased` | `non-breaking` | `attribute` or `block` |
| `MaxItemsRelaxed` | `non-breaking` | `attribute` or `block` |
| `MaxItemsDecreased` | `breaking` | `attribute` or `block` |

The last five kinds apply to a nested block or to a Plugin Framework attribute with a `nested_type`, and `element` tells them apart. The four item-limit kinds appear for a `nested_type` attribute only when the dump records its `min_items` or `max_items`, which Plugin Framework dumps may leave out. One schema delta can produce more than one entry with the same `path`, such as `TypeChanged` and `OptionalToRequired` for the same attribute. Description and deprecation changes produce no entry.

## Maintaining the taxonomy

When changing rules, update three things in lockstep:

1. The classifier in `classify.go` (the rule itself).
2. A passing test row in `classify_test.go` (so the verdict is pinned).
3. The matching rows in this README: the rule taxonomy and the JSON kind table.

The test file is the executable source of truth; this README is the human-readable spec.
