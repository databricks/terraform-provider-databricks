# YAML Terraform lifecycle tests

For a complete example and advice on choosing scenarios, fixtures, and state
assertions, see [Writing YAML replay tests](AUTHORING.md).

Use one small Go wrapper per fixture folder:

```go
func TestTerraform(t *testing.T) {
    terraformtest.Run(t, "testdata")
}
```

The runner discovers every `.yaml` and `.yml` file directly in that folder
(non-recursively), relative to the test package. Each file becomes a Go subtest
named after its filename without the extension. For example,
`testdata/TestTerraformGroupLifecycle.yaml` appears as
`TestTerraform/TestTerraformGroupLifecycle` in test output and CI reports.
Adding a YAML file requires no additional Go test function. Empty folders and
duplicate filename stems fail instead of silently skipping tests.

Subtests run sequentially in filename order, each with independent Terraform
state and an HTTP fixture server. A failing lifecycle does not prevent later
files from running. Select a single file with normal Go filtering:

```sh
go test ./qa/terraformtest -run '^TestTerraform$/^TestTerraformGroupLifecycle$'
```

Only selected files are loaded and validated. `go test -list` lists the Go
wrapper, not dynamically discovered subtests; `go test -v` shows each subtest.
Tests run the actual muxed Databricks provider, supporting both SDKv2 and
Plugin Framework resources.

Install Terraform on `PATH`, or set `TF_ACC_TERRAFORM_PATH` to its executable.
The normal GitHub Actions tests job installs Terraform 1.13.5 with its wrapper
disabled so the test runner can invoke the CLI directly.

CI runs lint, four non-replay shards, and eight replay shards in separate jobs.
The fixed matrix uses `.github/scripts/select_test_packages.py` to discover Go
packages, balancing non-replay shards by Go source size and replay shards by YAML
fixture count. New packages are included automatically, and packages without
tests stay in the non-replay coverage report. Each test job uploads its coverage
report, and the required `tests` check waits for every job to succeed.

These hermetic tests run in the normal Go test suite, including `-short`;
they do not require `TF_ACC`, live credentials, or `CLOUD_ENV`. The runner
does not download Terraform. Client configuration ignores ambient credential
profiles and environment defaults; SDK HTTP traffic is restricted to the
test's local fixture server. Do not use `t.Parallel`: Terraform CLI discovery is
configured through process environment variables.

## Refresh HTTP fixtures

Set `TEST_RECORDER_PROFILE_NAME` to a profile in `~/.databrickscfg` (or
`DATABRICKS_CONFIG_FILE`) and select one exact, anchored test path:

```sh
TEST_RECORDER_PROFILE_NAME=my-dev-profile \
  go test ./products/spark_version/replay -count=1 \
  -run '^TestSparkVersion$/^TestAccSparkVersion$'
```

The existing [Spark-version test](../../products/spark_version/replay/testdata/TestAccSparkVersion.yaml)
lists available runtimes without creating or deleting live resources. Its fixtures
were refreshed from Databricks using a workspace-host profile; its hostname is
anonymized.
Use the wrapper name in your own suite.

Recording makes real API calls and destroys the resources it manages. It
is rejected in CI, with broad selection, or with Terraform debug logging enabled,
and for journeys whose responses script a `delay`, `fault` or `status_line`.
Ordinary replay remains hermetic regardless of ambient Databricks credentials.
Recording an `initial_state` requires its setup template before loading a
profile or making requests; see below.

HCL and existing checks still execute. HTTP calls are captured per step,
including destroy. A local replay verifies the captured data before saving;
unexpected failures, failed cleanup or failed replay leave the source untouched.
The recorder writes the finished YAML atomically and refuses concurrent edits.
It refreshes calls and reusable host metadata, keeping HCL, checks, comments
outside refreshed fields, matcher annotations, request header absence checks
and `enforce_call_order` choices. An annotation that cannot be associated with
a new call fails refresh instead of being discarded, and so does a capture that
sends a header its old call requires absent. See
[header matching](../httpfixture/README.md#http-fixture-replay). Capture order alone does not enable ordered replay.

The profile supplies host, authentication and real workspace/account IDs. Use
stable replay IDs in `host_metadata` and literal provider fields; these must
agree. Unified-host tests must set stable `account_id` and `workspace_id` in the
provider HCL so replay has the same routing information without a profile.
Those two known IDs are mapped in both directions, preserving numeric versus
string JSON values. The profile's host is mapped to `example.databricks.com`
in captured metadata and payloads, and restored for recording. URL schemes and
paths are preserved; unrelated hosts are unchanged. Other IDs and author-selected
assertions may need manual updates before a refresh. Credential headers are excluded and
known profile secrets/common secret payload fields are redacted. Review every
generated diff for service-specific secrets before committing it.

Same-host absolute response `Location` headers become relative URLs so redirects
follow the local fixture server during replay. Escaped paths, queries and
fragments are preserved. Cross-host redirects are outside the recorder's scope;
the replay transport rejects destinations outside the fixture server and the
test's [named hosts](#named-hosts). Recording rejects tests with named hosts,
[`auth`](#authentication) or [`environment`](#environment-variables).

### Secret redaction and replay

Captured requests and responses use `[REDACTED]` for known secrets, even when
this changes a value needed for exact request matching, a state/plan assertion,
or Terraform's configuration/state consistency checks. We accept this known
tradeoff to keep secrets out of committed fixtures. A successful live lifecycle
does not guarantee that its redacted capture will replay; a failed verification
replay leaves the YAML unchanged.

The person or agent writing or refreshing the test must make it work with
redacted data. Use narrow `any_string` request matchers for incidental secret
strings, or align nonsecret HCL inputs and expectations with the redacted values.
HCL and assertions are not automatically rewritten, and response values remain
literal. Never retain a real secret or weaken redaction to make replay pass.
See [authoring tests with redacted values](AUTHORING.md#write-tests-that-survive-redaction)
for examples and the record/replay checklist.

### Recording setup and initial state

For `example.yaml`:

```yaml
recording:
  environment_template: |
    resource "databricks_group" "background" {
      display_name = "Background group"
    }
  initial_state_template: |
    resource "databricks_group" "this" {
      display_name = "Original group"
    }
initial_state:
  checkpoint: checkpoints/example.tfstate
# steps and destroy follow as usual
```

Both templates are optional and run only during recording. Environment resources
live in separate Terraform state: test steps cannot delete them, and the recorder
cleans them up after the tested journey, including on failure. Use this for
resources read by data sources. Resources in `initial_state_template` belong to
the test's state and its mandatory destroy. Initial setup uses files declared
by the first step. An initial-state template requires `initial_state.checkpoint`,
and recording an initial state requires the template.

Recording creates initial resources through Terraform, then executes the steps
and cleanup. After cleanup, a local replay of the sanitized setup transcript
generates a genuine Terraform checkpoint; no state JSON is constructed or edited.
A replay starting from that checkpoint must pass before files are saved. Replay
runs neither recording template: it reads only the saved checkpoint and fixtures.

Recording writes `checkpoints/<test_name>.tfstate` beside the YAML, using its
filename without the extension as the test name. Refresh overwrites that checkpoint
and updates the YAML reference; older checkpoint files are left in place. The
checkpoint is written first. If saving the YAML fails, rerun recording to refresh
both files. Regeneration uses the provider version in this checkout; preserve
historical migration checkpoints rather than refreshing them routinely.

The [rejected-update example](testdata/initial_state/rejected_update.yaml) creates
a group for its initial state, checks a reserved-name validation error, and
destroys the group. Refresh its fixtures and checkpoint with:

```sh
TEST_RECORDER_PROFILE_NAME=my-dev-profile \
  go test ./qa/terraformtest -count=1 \
  -run '^TestInitialStateReplay$/^rejected_update$'
```

## Test definition

Use `version: 1`, optional `initial_state`, followed by `steps` and `destroy`.
Apply and plan steps have a human `name`, literal HCL under `config` or a
[`config_file`](#hcl-in-a-file), `calls`, and optional
`state` expectations. State persists across steps. Destroy always runs using
the last successful configuration;
its HTTP exchanges belong under `destroy.calls`, and empty state is always
checked. The testing framework also attempts cleanup after an interrupted test.

Each exchange contains `request` and `response`. Requests specify `method`,
optional `host` (see [named hosts](#named-hosts)),
`path`, optional `query` (values are lists of strings), optional `headers`,
and `body`. Responses specify an explicit HTTP `status` (except `reset` and
`close` faults), optional `headers`, and `body`. Optional `delay`, `fault` and
`status_line` script slow responses, broken connections and literal status
lines; see [slow and broken connections](AUTHORING.md#test-slow-and-broken-connections).
Use `body: null` for no HTTP body and `body: {json: null}` for JSON
null. Other JSON values go under `body.json`; IDs are literal, without substitution.
A request header listed with an empty value, such as
`X-Databricks-Workspace-Id: ""`, asserts that the provider does not send that
header, and a request that sends it with an empty value fails, unless an
`any_string` matcher lists the same header. See
[header matching](../httpfixture/README.md#http-fixture-replay).
Non-JSON payloads use `body.text`, `body.base64`, or request-only
`body.multipart`; see the [payload reference](../httpfixture/README.md#files-and-non-json-bodies).

Optional `request.matchers` annotations allow selected volatile strings to
vary without ignoring their presence or type. For example:

```yaml
request:
  method: POST
  path: /example
  body:
    json:
      request_id: captured-id
      name: fixed-name
  matchers:
    headers:
      X-Request-ID: any_string
    query:
      trace_id: any_string
    json:
      - path: [request_id]
        type: any_string
```

`any_string` accepts any present string, including empty, but not null or a
missing field. Header names are case-insensitive; matched headers and query
parameters must each have exactly one value. JSON paths use literal string
keys/nonnegative integer indices and must select existing string/null samples
in `body.json`. Other request values remain exact; unlisted headers are ignored
as usual. No wildcard string has special meaning inside payloads. Responses
remain literal, without capture/substitution. See the
[HTTP matcher reference](../httpfixture/README.md#volatile-request-values) for
root paths, sample overrides, validation, and overlapping signatures.

Two more matchers tighten what a value may be. `absent` requires a header to be missing, so an empty value fails too; the header must not also have a sample in `headers`. A pattern requires a present string that a Go regular expression matches in full; write `{pattern: <regular expression>}` for a header or query parameter, and `pattern:` in place of `type:` for a JSON path:

```yaml
matchers:
  headers:
    Content-Type: absent
    traceparent: {pattern: '00-[0-9a-f]{32}-[0-9a-f]{16}-01'}
  query:
    trace_id: {pattern: '[0-9a-f]{32}'}
  json:
    - path: [request_id]
      pattern: '[0-9a-f-]{36}'
```

`absent` applies only to headers, because unlisted query parameters and JSON fields already fail to match. Invalid patterns, and a matcher with both `type` and `pattern`, fail when the test loads. [Check formats and absent headers](AUTHORING.md#check-formats-and-absent-headers) explains when to use them.

Runnable examples demonstrate [JSON body](testdata/matchers/group_create_body.yml),
[header](testdata/matchers/group_create_header.yml), and
[query](testdata/matchers/group_create_query.yml) matchers separately. Each creates
and destroys a group, with one request sample deliberately differing from the
actual value to demonstrate that only the annotated field is relaxed.
The [pattern example](testdata/matchers/group_create_pattern.yml) checks the `traceparent` and `User-Agent` formats, and the [absent example](testdata/matchers/directory_create_absent.yml) requires a read without `Content-Type`.

Matching uses the complete request signature. Independent signatures are
unordered; repeated identical signatures consume their responses FIFO.
Every HTTP call needs a consumable fixture, including Terraform's plan
refreshes and the testing framework's post-apply consistency reads.
Unexpected calls and unused fixtures fail with the step's index and name.

Optional test-level `enforce_call_order: true` requires consumable HTTP calls
in their listed order within every step, including destroy. The default is
`false`: Terraform may interleave independent resources. Ordering covers the
whole step, not per-resource lanes; a matching later call fails immediately
without consuming it. Reusable host metadata may occur between any calls.
Recorded call order can be preserved in the file without enabling enforcement.

Optional `host_metadata` supplies a reusable JSON response for
`GET /.well-known/databricks-config` on the provider host throughout the test,
keeping repeated client initialization out of the consumable resource exchanges.

State assertions are entirely optional. `state.resources` selects Terraform
instance addresses to check, including data sources, modules, and indexed
resources; it is not a complete inventory. Listed resources must exist, but
unlisted resources are allowed. Each resource's `attributes` is a list of
targeted checks using HashiCorp's `tfjsonpath` and `knownvalue` helpers:

```yaml
state:
  resources:
    databricks_group.this:
      attributes:
        - path: [id]
          equals: group-id
        - path: [settings, enabled]
          equals: true
        - path: [items, 0, name]
          equals: first
        - path: [optional_field]
          equals: null
```

These paths illustrate the syntax, not the schema of `databricks_group`.
Paths start with an attribute name. String segments are literal object/map
keys; nonnegative integer segments are zero-based list indices. Quote numeric
map keys (`[labels, "0"]`) to distinguish them from indices. Dots and brackets
inside string keys are not parsed as path syntax. Index paths are suitable for
lists, not Terraform sets, whose element order is not guaranteed.

`equals` is required for each check and accepts only a string, boolean, finite
number, or null. Values are compared with their types preserved, so `42` is
different from `"42"`. `equals: null` requires a present null value; it does not
match a missing attribute. Whole-object, list, and set assertions are deferred.
Unselected values and extra attributes are allowed. A resource entry with no
attributes checks only that the resource exists.

Omitting `state`, using `state: {}`, or using `state: {resources: {}}` adds no
explicit state checks to a step. Terraform's normal apply and post-apply
plan-consistency checks still run. Following
[HashiCorp's testing guidance](https://developer.hashicorp.com/terraform/plugin/testing/testing-patterns#basic-test-to-verify-attributes),
assert the attributes relevant to the behavior being tested, especially computed
values and response-to-state conversions, rather than snapshotting every field.

Destroy always requires an empty resource inventory, including data sources in
child modules. This is enforced by the engine; `destroy` accepts only `calls`,
with no configurable final-state assertion.

## HCL in a file

A step can read its HCL from a file with `config_file` instead of writing it
inline under `config`. Plan and state assertions stay in the YAML:

```yaml
steps:
  - name: update_existing_group
    config_file: configs/update_existing_group.tf
    calls: [...]
    state: {...}
```

The path is relative to the YAML file and must stay inside the YAML file's
directory, so `../shared.tf` and absolute paths are rejected. A step sets
either `config` or `config_file`, not both. The runner reads every step's file
before replay begins, so a missing or empty file fails before any apply.

The runner uses the file's contents as the step's `config`, so the rest of the
step behaves as it would with the same HCL inline. Recording maps replay IDs in
the file's HCL to the profile's IDs, as it does for inline HCL, and never
rewrites the file. The runner doesn't copy the file into Terraform's working
directory as a `.tf` file, because the testing framework rejects configuration
files in a test that sets `ExternalProviders`, as a test of a provider that
Terraform installs from a registry can.

The [config-file example](testdata/config_file/group_update.yaml) replays the
same fixtures as its [inline twin](testdata/plans/group_update.yaml).

## Named hosts

Optional test-level `hosts` names hosts besides the local fixture server, and optional `provider_host` picks the one the provider is configured with:

```yaml
provider_host: account
hosts:
  account:
    url: https://accounts.cloud.databricks.com
    metadata: {host_type: account, cloud: AWS, account_id: replay-account}
  workspace:
    url: https://replay-workspace-1002.cloud.databricks.com
    metadata: {host_type: workspace, cloud: AWS, workspace_id: "1002"}
```

Each `url` is an `http` or `https` origin without a path, query or fragment, and no two hosts may share a host and port. Optional `metadata` answers `GET /.well-known/databricks-config` on that host, like `host_metadata`. `host_metadata` answers the provider host, so the host that `provider_host` names cannot also set `metadata`. Without `provider_host`, the provider uses the local server.

The local server answers every named host. A request's `host` names the host it must reach, matched on the host the provider sent it to; a request without `host` matches only the provider host. Errors for unexpected and unused calls name the host. Requests to hosts that are not named fail in the transport, before reaching the server. A provider block may set `host` to a named host's URL, or to its host without `https://`, to move the provider there; any other HCL `host` fails, and without `hosts` the HCL `host` is ignored. The SDK takes the cloud from a named host's DNS zone, so Azure and GCP hosts keep their cloud in host metadata resolution and private-link errors.

[Test calls to several hosts](AUTHORING.md#test-calls-to-several-hosts) has a complete journey. Examples in [testdata/hosts](testdata/hosts) show a call that must reach a workspace host, a call rejected on an unnamed host, a provider moved to another host, and an Azure private-link redirect.

## Authentication

Optional test-level `auth` chooses the provider's credentials in place of the fixture PAT, `fixture-token`:

```yaml
auth:
  type: basic
  username: replay-user
  password: replay-password
```

`type` is required: `pat`, `basic`, `oauth-m2m`, `azure-client-secret` or `azure-msi`. The other keys are the SDK's credential attributes, named as in a provider block, such as `client_id`, `client_secret`, `azure_tenant_id` or `azure_use_msi`, with string values. The runner clears the credential attributes of every provider block, sets these and the auth type, and lets the SDK configure that type alone. Token requests are ordinary calls; token endpoints on other hosts, such as Azure AD, need [named hosts](#named-hosts). Unknown types and attributes, empty values and invalid booleans fail when the test loads, and recording rejects tests with `auth`.

[Choose the credentials](AUTHORING.md#choose-the-credentials) explains token calls and the auth types fixtures cannot serve. Examples in [testdata/auth](testdata/auth) cover basic auth, OAuth M2M, a failing token endpoint, an Azure client secret and Azure MSI.

## Environment variables

Optional test-level `environment` maps variable names to values that the runner sets with `t.Setenv` for the journey:

```yaml
environment:
  DATABRICKS_USER_AGENT_EXTRA: partner-a/1.2.3
  GITHUB_ACTIONS: "true"
```

Before setting them, the runner clears the variables that change the User-Agent or the client's configuration: every `DATABRICKS_*` variable, the SDK's configuration variables, the coding-agent, agent meta-harness and CI variables the SDK detects, and `USE_SDK_V2_RESOURCES` and `USE_SDK_V2_DATA_SOURCES`. `environment: {}` only clears them; without `environment`, the journey keeps the process's variables. A journey that sets `DATABRICKS_USER_AGENT_EXTRA`, which the provider reads when its process starts, runs in a new test process; `RunNative` rejects it. Variables the runner sets and the SDK's configuration variables, such as `DATABRICKS_HOST`, fail when the test loads, and recording rejects tests with `environment`.

[Set environment variables](AUTHORING.md#set-environment-variables) lists the cleared variables. Examples in [testdata/environment](testdata/environment) pin `DATABRICKS_USER_AGENT_EXTRA` and the CI, runtime and agent dimensions of the User-Agent.

## Schema validation

Unknown fields fail before Terraform operations. Strict attribute matching is
not supported; state assertions check only the selected paths.

## Local input files

A step's optional `files` map copies checked-in inputs into Terraform's isolated
working directory. Map each destination filename to a source path relative to
the YAML file:

```yaml
files:
  script.py: assets/script.py
config: |
  resource "databricks_workspace_file" "this" {
    source = abspath("${path.module}/script.py")
    path   = "/Shared/script.py"
  }
```

Use `abspath` for filenames passed to the provider: the provider runs in the Go
test process, whose current directory differs from Terraform's. Terraform's
own `file("${path.module}/script.py")` function can read relative paths normally.
No path substitution is performed by the runner.

Files persist through subsequent steps and destroy; mapping the same destination
again replaces its contents before that step. Sources for every step are loaded
before replay begins, so missing files fail before any apply. Original inputs
are never modified. Initial-state checkpoints and local inputs can be combined.

Destinations are top-level filenames because HashiCorp's `ConfigDirectory` API
does not copy nested directories. Terraform configuration, variable, state, and
framework filenames are reserved. Source paths may point into shared fixture
folders. File permissions are not preserved; these inputs are data, not scripts
executed by the runner. Keep them minimal, such as a comment-only Python file.

The [workspace-file example](testdata/files/workspace_file.yaml) creates a file,
changes its contents, and destroys it, with exact multipart upload expectations.

## Provider implementation selection

Each step can select a resource implementation by Terraform resource type:

```yaml
steps:
  - name: create_legacy_share
    provider_implementations:
      databricks_share: sdkv2
    config: |
      resource "databricks_share" "this" {
        name = "example"
      }
    # calls omitted
  - name: adopt_framework_share
    provider_implementations:
      databricks_share: plugin_framework
    config: |
      resource "databricks_share" "this" {
        name = "example"
      }
    # calls omitted
```

Values are `sdkv2` or `plugin_framework`. Keys name resource types, such as
`databricks_share`; every instance of that type uses the selected implementation.
Multiple resource types can select different implementations in the same step.
Unlisted resource types and all data sources use the production mux defaults.
Each step declares its own selection; an omitted map uses production defaults.
Invalid values and unavailable implementations fail instead of silently using
another implementation. This does not add an implementation that the provider
no longer ships.

Steps share ordinary Terraform state, including across implementation switches.
Destroy uses the selection retained with its cleanup configuration. Failed
updates, discarded imports, and plan-only steps following an apply leave that
selection unchanged. An import step can explicitly select its implementation.
Provider selection also works with initial checkpoints and local input files.
These settings are passed to provider constructors without changing process-wide
rollout environment variables.

## Expected errors

An optional step-level `expect_error` is a nonempty Go regular expression
matched against Terraform/provider diagnostics, using HashiCorp's
`TestStep.ExpectError`. The step fails if the operation succeeds or its error
does not match. Use a specific diagnostic rather than a broad pattern:

```yaml
steps:
  - name: reject_reserved_name
    config: |
      resource "databricks_group" "this" {
        display_name = "admins"
      }
    expect_error: 'expected display_name to not be any of'
    calls: []
destroy:
  calls: []
```

Errors before HTTP calls need no resource exchanges. Errors returned by APIs
still use ordinary HTTP fixtures. Unexpected calls and unused fixtures fail
independently, even if their resulting diagnostic matches `expect_error`.
Later steps still run after an expected failure.

Automatic destroy remains mandatory and uses the last successful apply configuration, so an invalid final configuration cannot prevent cleanup. If all steps
expect errors, cleanup uses an empty default provider configuration. Tests that
partially create resources before failing must still supply destroy fixtures.
Provider aliases or routing that exist only in an expected-error configuration
are not available to that fallback cleanup configuration.

State checks on expected-error steps are rejected: HashiCorp skips post-apply
checks when an operation fails. Add a subsequent successful step to inspect
state instead. Invalid or empty error patterns fail before Terraform runs.

## Import steps

An `import` step runs `terraform import` through HashiCorp's test framework,
using ordinary HTTP fixtures. Every import must explicitly set `persist`:

- `persist: false` imports into separate, empty state and discards it afterward.
  Later steps and destroy use the journey's original state. This exercises the
  importer without adopting the resource into the journey.
- `persist: true` imports into the journey's current state. Later steps can use
  or update the resource, and automatic destroy cleans it up alongside existing
  resources. Terraform rejects an address that is already managed.

```yaml
- name: verify_catalog_import
  import:
    resource: databricks_catalog.test
    persist: false
    verify: true
    ignore: [updated_at, updated_by]
  calls:
    # GET requests made by the importer and Terraform's import refresh.
```

`resource` is the Terraform instance address. A persistent import requires a
literal `id`. A nonpersistent import can omit `id` to use the resource's prior
state ID; without prior state, it also requires an explicit ID. Composite IDs
and alternate formats are literal strings, with no interpolation or state-editing
expressions. An import that is the journey's first step requires `config` or
`config_file`. An import in a later step may omit both to reuse the last
successful lifecycle configuration.

For example, a resource already present remotely can be adopted as the first
step without a create step or a checkpoint:

```yaml
- name: import_existing_group
  config: |
    resource "databricks_group" "this" {
      display_name = "Example group"
    }
  import:
    resource: databricks_group.this
    id: group-id
    persist: true
  calls:
    # Supply the importer's GET responses for group-id.
```

With `persist: false`, optional `verify: true` compares the imported attributes
against prior state using HashiCorp's strict import verification. `verify`
defaults to false. Verification requires prior state from an apply or checkpoint.
Optional `ignore` lists excluded attribute prefixes in HashiCorp's flattened
notation, such as `updated_at` or `options.bearer_token`. Use narrow prefixes:
`name` also matches other attributes beginning with `name`.
`identifier_attribute` selects the attribute used to match prior and imported
instances; it defaults to `id`. Both fields require `verify: true`.

Persistent imports use ordinary state or plan assertions in a following step;
`import.verify` is reserved for the separate-state comparison. Native import
skips ordinary `plan`, `plan_only`, and `state` checks, so those fields are rejected
on import steps. `expect_error` is supported with verification disabled.
Unexpected and unused HTTP calls fail independently of expected errors.

A successful persistent import retains its configuration for subsequent imports
and cleanup. A nonpersistent import leaves the lifecycle configuration unchanged.
Local input files and initial checkpoints work with both modes. Plan-based import
blocks are not exposed as a YAML operation.

Examples cover [group import followed by update](testdata/imports/group.yaml),
[app import by name](testdata/imports/app_by_name.yaml), and
[separate-state verification](testdata/imports/app_verification.yaml).

## Initial state

Reference a real Terraform-generated checkpoint, relative to the YAML file:

```yaml
initial_state:
  checkpoint: checkpoints/group.tfstate
```

The runner copies the original bytes into an isolated working directory using
HashiCorp's `TestStep.ConfigDirectory` API. It does not construct, decode, rewrite,
or merge internal state JSON. Terraform reads and upgrades state through the
provider as usual. The checkpoint is restored only before the first step; later
steps and automatic destroy use the resulting current state. The original file
is never updated. Missing, unreadable, and empty checkpoints fail before replay.

The checkpoint does not populate the HTTP server. Supply fixtures describing
the already-existing remote resources, including refresh reads. The test owns
the checkpoint's managed resources and must provide destroy fixtures for them,
including when the first step expects an error. Replay runs no setup templates.

Checkpoint tests use the default local backend and the provider address
`registry.terraform.io/databricks/databricks`. Explicit `backend` and `cloud`
blocks are rejected: an alternate state location could bypass the checkpoint
or access remote infrastructure. Provider configuration blocks remain optional;
if HCL includes a `terraform` block, it must include its own provider requirements,
as in ordinary replay tests.

Historical checkpoints work within the installed Terraform version's and current
provider's state-upgrade support; the runner cannot restore a removed resource
implementation. Keep historical fixtures unchanged and record their original
Terraform/provider versions. Review the entire checkpoint, including provider
private data, for secrets before committing it; prefer secret-free test scenarios.
Post-step assertions continue to use Terraform's supported inspection APIs,
not raw checkpoint comparisons.

## Plan assertions

Optional `plan` assertions inspect Terraform's supported plan API. For an apply
step, checks run on the saved pre-apply plan; Terraform then applies that same
plan. The normal post-apply empty-plan consistency checks remain enabled.
Omitting `plan` adds no custom assertions. `plan: {}` adds no expectations.

```yaml
plan:
  expect: non_empty
  changes:
    databricks_group.this:
      actions: [update]
      before:
        - path: [display_name]
          equals: Initial group
      after:
        - path: [display_name]
          equals: Updated group
  outputs:
    group_id:
      after:
        - path: []
          unknown: true
```

`expect` is optional for apply steps: `empty` requires no resource or output
changes; `non_empty` requires at least one. Omission ignores whole-plan emptiness.
`changes` maps full resource instance addresses, including modules, `count`, and
`for_each`. Quote addresses containing string keys. `outputs` maps root output
names. Nonempty maps select checks; unlisted addresses and attributes are allowed.
An explicitly empty `changes: {}` requires no resource changes, but permits output
changes. Likewise, `outputs: {}` requires no output changes. No-op entries do not
count as changes. Omitted maps impose no checks of that kind.

Optional `actions` lists use Terraform action names: `[no-op]`, `[create]`,
`[read]`, `[update]`, `[delete]`, `[forget]`, `[delete, create]`, or
`[create, delete]`. Replacement order matters. If omitted, an address need only
exist in the plan; any selected values still must match.

`before` and `after` are lists of path checks, using the same typed primitive/null
`equals` syntax as state checks. Resource paths start at an attribute; output
paths may use `[]` for the whole scalar output, or start with a map key/list index.
`unknown: true` replaces `equals` for an after value not yet known. Unknown is
not null, and missing is not null. Unknown ancestors also make selected children
unknown. Collection equality and set-element selection are not supported.

### Plan-only steps

Set step-level `plan_only: true` to skip apply. A successful plan-only step must
declare `plan.expect: empty` or `non_empty`, because HashiCorp's native harness
requires an emptiness expectation:

```yaml
plan_only: true
plan:
  expect: empty
  changes: {}
```

The harness runs a non-refresh plan followed by a refresh plan. Custom assertions
inspect the latter; API reads still consume ordinary step fixtures. Repeated
reads require repeated fixtures. With `expect: empty`, the harness also requires
the preceding non-refresh plan to be empty. This restricts drift scenarios where
the plan becomes empty only after refreshing; no hidden refresh/apply is added
to bypass that native restriction.

Optional plan-only `state` checks inspect the refreshed prior state exposed by
the plan API, not planned values. A plan does not persist that refreshed state or
apply proposed changes. Later steps continue from the last persisted state.
Automatic destroy still runs, including for tests containing only plan-only
steps or an initial checkpoint. After an apply, cleanup retains the last applied
configuration rather than a later preview's configuration. With no apply, it uses
the last successful preview configuration for provider routing.

`expect_error` cannot be combined with `plan` or `plan_only`; this prevents a
broad diagnostic pattern from accidentally accepting failed plan assertions or
harness emptiness checks. Use a separate ordinary diagnostic step instead.

Complete examples are in [testdata/plans](testdata/plans). They exercise
checkpoint update/apply, empty and nonempty previews, multiple resource instances,
known/unknown outputs, and automatic cleanup.

## Live endpoint mode

`RunLive` runs one journey file against a live API endpoint instead of the
local fixture server. Use it to check that a real service and the provider
agree across the same plan, apply, refresh, import and destroy lifecycle:

```go
func TestGroupLive(t *testing.T) {
    terraformtest.RunLive(t, "testdata/live/group.yaml", terraformtest.LiveTarget{
        Host:      endpointURL,
        Variables: config.Variables{"name_prefix": config.StringVariable("live")},
    })
}
```

`LiveTarget` has these fields:

- `Host` is the endpoint's base URL, with no path. It is required, and it must
  use `https` unless it names a loopback host such as `127.0.0.1`. The runner
  does not pin the provider's requests to `Host`, so the target the caller
  starts decides where they go.
- `Token` is the personal access token that the provider sends to `Host`,
  whichever provider build runs. When it is empty, the provider sends a
  placeholder token, for an endpoint that doesn't check it.
- `Provider` selects the provider build, as
  [Provider build selection](#provider-build-selection) describes. The zero
  value runs the provider built from this checkout.
- `Configure` customizes the client configuration of the provider that runs in
  the test process. The runner first sets `Host`, a loader that keeps ambient
  profiles and environment variables out, and `Token` or the placeholder
  token. To authenticate another way, set `Credentials` and `AuthType` for
  another strategy. `Configure` must not change `Host`, and must be nil when
  `Provider` selects a released provider.
- `Variables` are Terraform input variables, from
  `github.com/hashicorp/terraform-plugin-testing/config`, passed to every step
  and to the final destroy.
- `OnExecutionID` receives the run's execution ID before the first step.

Each run generates a fresh execution ID, logs it with every step label, and
passes it as the `tf_test_execution_id` Terraform variable. Declare the
variable in a step's HCL to use it, for example in a resource name, so that
concurrent runs don't collide and a cleanup job can find what a failed run
left behind. `LiveTarget.Variables` must not set `tf_test_execution_id`.

```hcl
variable "tf_test_execution_id" {
  type = string
}
resource "databricks_group" "this" {
  display_name = "example-${var.tf_test_execution_id}"
}
```

Live journeys use the format described above, with the same `plan`,
`plan_only`, `state`, `import`, `files`, `expect_error` and
`provider_implementations` fields. State carries across steps, and the final
destroy step runs with the last retained configuration. Plan and state check
failures name the step, and checks of one resource also name its address.

After an unexpected failure, the testing framework still destroys, but with
the failed step's configuration, as in replay. If that configuration is
invalid, cleanup can fail and leave objects behind. Put the execution ID in
resource names so that leftovers can be found.

HTTP calls are not checked, so features that need the fixture server are
rejected before any request: step or `destroy` calls, `initial_state`,
`host_metadata`, `recording` and `enforce_call_order`. An empty `calls: []`
is allowed.
Named `hosts`, `auth` and `environment` are rejected too, because only replay applies them.

Values that the endpoint assigns, such as IDs, differ from run to run unless
the endpoint makes them predictable. Assert them in `state` or `plan` checks
only when they are. The [live group journey](testdata/live/group.yaml) creates,
renames, previews and destroys a group against an in-test server. That server
assigns predictable IDs, so the journey's `id` checks hold only there.

### Provider build selection

`LiveTarget.Provider` selects which provider build runs the journey. Run the
same journey once with each selection to check that a released provider and
the code in this checkout behave the same against one endpoint. Each run has
its own state.

- The zero value, `checkout`, runs the provider built from this checkout in
  the test process, with the client configuration that `LiveTarget` gives it.
- `ReleaseVersion` with `MirrorDirectory` runs that exact released version,
  such as `1.84.0`, from a local
  [filesystem mirror](https://developer.hashicorp.com/terraform/cli/config/config-file#filesystem_mirror)
  that holds `registry.terraform.io/databricks/databricks` at that version.

```go
terraformtest.RunLive(t, journeyPath, terraformtest.LiveTarget{
    Host:      endpointURL,
    Token:     endpointToken,
    Variables: config.Variables{"name_prefix": config.StringVariable("live")},
    Provider: terraformtest.LiveProvider{
        ReleaseVersion:  "1.84.0",
        MirrorDirectory: mirrorPath,
    },
})
```

Terraform runs a released provider as a separate process, so the runner
configures it through the environment only. It sets `DATABRICKS_HOST`,
`DATABRICKS_TOKEN` and `DATABRICKS_AUTH_TYPE=pat`, points
`DATABRICKS_CONFIG_FILE` at an empty file and `HOME` at a temporary
directory, and clears every other `DATABRICKS_` variable and every other
variable the SDK reads, such as `ARM_USE_MSI`. A developer's profiles and
credentials are never used. The runner restores these variables when
`RunLive` returns. A journey's `provider "databricks"` block would take
precedence over the environment, so for a released provider it may set only
`account_id`, `workspace_id`, `alias`, `http_timeout_seconds`, `rate_limit`,
`retry_timeout_seconds`, `debug_headers` and `debug_truncate_bytes`.

The runner writes a Terraform CLI configuration whose only provider
installation method is the mirror, and points `TF_CLI_CONFIG_FILE` at it, so
`terraform init` never downloads a provider. A version that the mirror lacks
fails at init, before the provider sends any request. Init writes `.terraform.lock.hcl` in the run's working directory from the
mirrored package. The runner clears the `TF_CLI_ARGS` and `TF_PLUGIN_CACHE_`
variables and points `TF_DATA_DIR` at a fresh directory, so an ambient
`-lockfile=readonly`, plugin cache or `.terraform` directory can't change what
init installs or which workspace it selects. Don't check in a lock file for a
released provider. A mirror that holds only the binary has a different `h1:`
hash from the registry's package. That lock file records what the mirror holds,
not that it is the published release, so the released provider gets the
target's token only from a mirror that you trust.

A released provider rejects, before Terraform starts, the journey features
that need the in-process provider or a staged configuration directory:
`files`, `provider_implementations` and `initial_state`. It also rejects
what would reach the target's token without the runner checking it: `module`
blocks, provisioners, JSON configuration, and every provider but `databricks`.
Terraform passes its environment, with the token, to each provider it starts,
so a journey may not name another provider in `required_providers`, in a
`provider` block or in a `provider` argument, or use a resource or data source
of another provider, such as `data "external"`. Terraform's own
`terraform_data` and `terraform_remote_state` types are allowed. These checks read each step's
HCL, inline or from its `config_file`. A step whose HCL has its own
`terraform` block must declare `databricks` in `required_providers` with
source `databricks/databricks` and the selected version, such as
`version = "1.84.0"`, and write the block's header as `terraform {`.
Otherwise the run fails before init. Every other step gets a `terraform` block
that pins the selected version.

With either selection, the runner clears the variables that choose between the
SDKv2 and Plugin Framework implementations, `USE_SDK_V2_RESOURCES`,
`USE_SDK_V2_DATA_SOURCES`, `DATABRICKS_TF_ENABLED_PF_RESOURCES` and
`DATABRICKS_TF_ENABLED_PF_DATA_SOURCES`, so that a developer's shell doesn't
change what either run exercises. Each build then uses its own default
implementation of each resource, and a release from before a resource's
migration can default to another implementation than the checkout. A checkout
journey selects implementations with `provider_implementations`.

The run logs the Terraform CLI version and the selection, `checkout` or
`release <version>`, before the first step.

## Recording limitations

Existing plan and state expectations remain assertions; recording does not
refresh their values or add new assertion paths. Keep checks focused on the
behavior under test, and adjust server-generated IDs manually when necessary.

Identical concurrent request signatures with different responses remain
ambiguous under FIFO replay. Recording preserves dispatch order, but does not
infer resource ownership or enable ordered replay. Review these scenarios
before relying on a refreshed transcript.
