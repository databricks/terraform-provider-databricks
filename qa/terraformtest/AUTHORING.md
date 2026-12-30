# Writing YAML replay tests

Use replay tests to exercise provider behavior through real Terraform and the
production SDKv2/Plugin Framework mux. HTTP fixtures replace Databricks API calls;
the provider and Terraform are not mocked. See the [format reference](README.md)
for supported fields.

## Choose the behavior first

Start with a small, common configuration. Add an update step when the resource
supports updates; a create/update test can cover both scenarios without a
separate duplicate create-only test. Keep one regression or behavior per file,
and include the issue link when reproducing a bug. These follow HashiCorp's
[basic, update, and regression patterns](https://developer.hashicorp.com/terraform/plugin/testing/testing-patterns).

Focus on provider-owned behavior: request construction, resource-specific client
logic, API response conversion, defaults, retries/polling, and cleanup. Use only
the HCL fields needed to exercise it. Do not turn each test into an exhaustive
resource schema or Terraform-internals test.

Verify that the provider sends the correct data and handles representative API
responses. Omit SDK readback assertions whose only purpose is to check that the
backend persisted a preceding request. HTTP fixtures already check that request;
reading a fixture response back does not validate the service. Keep checks
of provider-derived values and API-to-state conversion when those are the behavior
under test. Model out-of-band changes with later refresh responses.

## Add a test

Use a dedicated fixture folder in the resource's package, for example
`products/group/testdata/terraform/`. Add one wrapper for that folder, such as
`products/group/terraform_test.go`:

```go
package group_test

import (
    "testing"

    "github.com/databricks/terraform-provider-databricks/qa/terraformtest"
)

func TestTerraform(t *testing.T) {
    terraformtest.Run(t, "testdata/terraform")
}
```

Use the external test package (`group_test`, not `group`): the runner imports
the provider, which already imports resource packages. Do not call `t.Parallel`
in the wrapper or its ancestors. Discovery is non-recursive; each `.yaml`/`.yml`
file becomes a subtest, so further files need no new Go functions.

Save this complete example as
`products/group/testdata/terraform/group_create.yaml`:

```yaml
version: 1
host_metadata:
  workspace_id: "12345"
steps:
  - name: create
    config: |
      resource "databricks_group" "this" {
        display_name = "Example group"
      }
    calls:
      - request:
          method: POST
          path: /api/2.0/preview/scim/v2/Groups
          body:
            json:
              displayName: Example group
              schemas:
                - urn:ietf:params:scim:schemas:core:2.0:Group
              entitlements:
                - {}
        response:
          status: 201
          body:
            json:
              id: group-id
      - request:
          method: GET
          path: /api/2.0/preview/scim/v2/Groups/group-id
          query:
            attributes: ["displayName,externalId,entitlements"]
          body: null
        response:
          status: 200
          body:
            json:
              id: group-id
              displayName: Example group
      - request:
          method: GET
          path: /api/2.0/preview/scim/v2/Groups/group-id
          query:
            attributes: ["displayName,externalId,entitlements"]
          body: null
        response:
          status: 200
          body:
            json:
              id: group-id
              displayName: Example group
    state:
      resources:
        databricks_group.this:
          attributes:
            - path: [id]
              equals: group-id
            - path: [acl_principal_id]
              equals: groups/Example group
destroy:
  calls:
    - request:
        method: GET
        path: /api/2.0/preview/scim/v2/Groups/group-id
        query:
          attributes: ["displayName,externalId,entitlements"]
        body: null
      response:
        status: 200
        body:
          json:
            id: group-id
            displayName: Example group
    - request:
        method: DELETE
        path: /api/2.0/preview/scim/v2/Groups/group-id
        body: null
      response:
        status: 204
        body: null
```

Install Terraform on `PATH` (CI uses 1.13.5), or set `TF_ACC_TERRAFORM_PATH`.
From the repository root, run:

```sh
go test -short -v ./products/group -run '^TestTerraform$/^group_create$'
go test -race -short ./products/group -run '^TestTerraform$'
```

No provider binary installation, credentials, or `TF_ACC` are needed. Before
you submit a journey for a behavior change, record its calls against a real
workspace or account, as [Keep fixtures trustworthy](#keep-fixtures-trustworthy)
says. For an
update scenario, append another step with the same resource address and changed
HCL, add that step's refresh/update/read fixtures, and update destroy's fixtures
to reflect the last step. Terraform state carries over between steps, not files.

Omit the provider block unless the scenario needs explicit routing settings,
such as `account_id`. The runner supplies the local host and authentication.
For a data source reading an existing API object, supply its GET responses in
fixtures; no server-side setup or initial Terraform state is needed.

When a step's HCL is too long to read comfortably inside the YAML, move it to a
`.tf` file beside the journey, such as `configs/update_group.tf`, and replace
the step's `config` with `config_file: configs/update_group.tf`. Keep `calls`,
`plan` and `state` in the YAML. Give each step its own file when the HCL
changes between steps. See [HCL in a file](README.md#hcl-in-a-file) for the
path rules.

## Decide what to assert

Leave HTTP ordering disabled for ordinary scenarios: Terraform may run
independent resources concurrently. For a regression that specifically depends
on call order, set `enforce_call_order: true` at the test root. It applies to
every step and destroy, excluding reusable host metadata. Keep each observed
call in a future recorded transcript even when enforcement is disabled;
identical request signatures still consume responses FIFO.

Use `plan` when the behavior is the proposed diff: create versus update,
replacement order, computed values still unknown, or an unchanged configuration.
Use full instance addresses for multi-resource cases. Select only the relevant
actions and before/after paths; do not copy every provider attribute into an
expectation. The [plan format reference](README.md#plan-assertions) documents
output checks and `plan_only`, including the harness's empty-plan restriction.
Plan+apply assertions inspect the same saved plan that gets applied, without
disabling Terraform's post-apply consistency checks.

Plan-only HTTP reads belong in the step's ordinary `calls`. Plans do not create
the proposed resources, but initial-state or earlier applied resources still
require destroy fixtures. Plan-only state checks inspect the refreshed prior
state, not the unapplied planned values.

Use an [import step](README.md#import-steps) to exercise the provider's importer.
Always choose `import.persist` explicitly. Use `false` to verify import against a
previously created resource in separate, discarded state; enable `import.verify`
and ignore only attributes outside the comparison. Use `true` with an explicit
ID to adopt a remote resource into the journey, then plan, update, and destroy it
normally. No create step is needed when fixtures describe an existing resource.
An initial-state snapshot alone does not exercise the importer. Examples show
[group import and update](testdata/imports/group.yaml) and
[separate-state app verification](testdata/imports/app_verification.yaml).
Against a live endpoint, the ID of an object the caller created before the run
changes from run to run, so pass it in a variable and name that variable in
`import.id_variable`, as
[Import an object the caller created](README.md#import-an-object-the-caller-created)
shows.

HashiCorp's [resource state-check guide](https://developer.hashicorp.com/terraform/plugin/testing/acceptance-tests/state-checks/resource)
focuses state checks on computed attributes. Follow that default: check IDs,
provider-derived values, data-source outputs, and unconfigured optional/computed
values whose defaults or API-to-state conversions matter to the scenario.

In the example, `id` comes from the response and `acl_principal_id` is derived
by the provider. `display_name` is already configured in HCL and checked in the
outgoing HTTP body; repeating every configured value in `state` adds little.
Terraform performs plan/apply consistency checks and the testing framework
requires an empty post-apply plan. HashiCorp documents the Framework's
[configured-value consistency rules](https://developer.hashicorp.com/terraform/plugin/framework/resources/plan-modification#terraform-data-consistency-rules).

This is a testing guideline, not a restriction on YAML paths. A targeted
configured-value check can still be useful for a specific regression, especially
with legacy SDKv2 diff suppression or normalization; explain which behavior it
protects. Do not assume SDKv2 enforces every Framework consistency rule.

State checks are optional and partial. Omit `state` when the HTTP transcript and
normal Terraform checks already prove the behavior. Do not list unrelated
resources, snapshot all attributes, or assert that new optional fields are
absent. Use typed primitive/null expectations and explicit paths; numeric list
indices are not suitable for unordered sets. Destroy's empty-state check is
mandatory and needs no YAML state assertion.

## Keep fixtures trustworthy

- When a journey pins behavior that the change adds or changes, such as a new
  resource or field or a bug fix, record it with `TEST_RECORDER_PROFILE_NAME`
  against a real workspace or account, as [Refresh HTTP fixtures](README.md#refresh-http-fixtures)
  describes. A guessed response tests only the guess, and guessed fixtures leave
  out calls the provider really makes, such as a `GET /Me` or a refresh read.
  A change that must keep the provider's behavior, such as a migration between
  implementations or a refactor, needs no new recording: reuse the existing
  fixtures, and change them only where the provider's requests change.
  Before recording, add the matchers and make each check hold live, as
  [Write tests that survive redaction](#write-tests-that-survive-redaction)
  says: for example, drop an `equals` on a server-assigned ID, such as the
  `group-id` in the example above. After recording, edit only to anonymize
  IDs, names and hosts, except the IDs a recorded checkpoint holds; restore
  the checks you dropped, and any request check the refresh dropped, such as a
  header on a path whose ID changed, against the anonymized values; fix
  timestamps that would make the journey expire, such as a token's expiry;
  trim repeated in-progress polls; remove any secret the redaction missed; and
  update the header to say which calls are recorded. Destroy
  deletes an object that a persistent import step or an adopt-existing option
  took over, so record such a journey only against objects created for the
  test.
- Write by hand only what a live service can't produce on demand, and say in
  the file header which calls and responses you wrote or changed: calls whose
  responses script a `delay`, `fault` or `status_line`, which the recorder
  rejects (see [Test slow and broken connections](#test-slow-and-broken-connections));
  error responses, such as a `429` or `503`, injected to pin a retry or its
  exhaustion; a later refresh response that models an out-of-band change, with
  the corrective calls after it; and the calls of a journey the recorder can't
  run or must not refresh, such as one that `RunNative` loads or one that
  starts from a historical migration checkpoint, copied from a recorded
  journey that sends the same requests, with the request checks a recording
  can't capture, such as a fake `Authorization` header. Record the rest of
  such a journey without the assertions that depend on the hand-written part,
  such as an `expect_error`, or with `expect: empty` in place of a drift
  plan's expectation, then restore them.
- Review requests and responses against the API contract and the scenario, not
  just whatever makes the provider pass. The stateless server does not validate
  their relationship: a PUT fixture verifies what the provider sends, while a
  later GET returns exactly its supplied response. Review both sides
  independently.
- Use fixed, fake names and IDs. Each file has isolated state and a local server,
  so the random names in HashiCorp's examples are unnecessary here. Never commit
  credentials, real customer data, or machine-specific URLs.
- Keep the configuration small, so the recorded payloads stay small. Do not
  shrink recorded responses or replace them with `{}` just to avoid state
  checks. Use `host_metadata` for repeated client initialization calls.
- Include every consumable request, including plan refreshes, post-apply reads,
  retries, and destroy. The two identical create-step GETs above are deliberate.
  Match JSON semantically, not byte-for-byte; whitespace and object-key order
  do not matter, but extra fields and array order do.
- Leave behavior-specific fields exact. For an incidental volatile value such
  as a request ID, use explicit [`request.matchers`](README.md#test-definition)
  with `any_string`. It requires a present string; missing values and JSON null
  still fail. Do not mask names, IDs, or other values that the scenario should
  verify, and do not use `"****"` as a wildcard (it is just a literal string).
- For polling/retry scenarios, check meaningful requests and outcomes, not
  elapsed time or incidental scheduling.
  Bound elapsed time only when it is the behavior under test, such as a backoff; see [repeated calls and retry timing](#test-repeated-calls-and-retry-timing).
- Independent request signatures can interleave. Repeated identical signatures
  consume responses FIFO, so preserve their response order. Do not assume a
  global or per-resource request order is enforced.
- Overlapping matcher signatures consume the first matching unconsumed fixture,
  not the most specific one. Keep distinct behavior-specific fields exact so a
  broad matcher does not consume the response intended for another request.
- Diagnose failures before editing fixtures. An unexpected call may expose a
  provider regression; an unused call may mean an expected operation vanished.
  Do not automatically bless a changed transcript. Temporarily break the
  behavior-specific fixture or assertion to confirm the test detects it, then
  restore it before submitting a normal test.

Automatic cleanup is part of the test. Normal destroy may refresh first; cleanup
after an interrupted apply can have a different transcript. Missing cleanup
fixtures fail too. Empty Terraform state plus consumed DELETE fixtures verifies
the replayed cleanup flow, not the state of an independently simulated service.

## Write tests that survive redaction

The recorder redacts known secrets in both HTTP requests and responses, including
secret-named fields containing fake test values. `[REDACTED]` is a literal string,
not a wildcard. A live run can pass while replay fails because its outgoing
request still contains the HCL value, or because a redacted response no longer
matches an assertion or a configured value. This is an accepted tradeoff: keeping
secrets out of fixtures takes priority over replaying every capture unchanged.
The test author, including an agent updating a test, must resolve these mismatches.

Choose the approach that preserves the behavior under test:

- For an incidental secret string in a request, keep the redacted sample and add
  `any_string` only at that field. It checks presence and string type while
  allowing the nonsecret HCL input to differ. For example, a secret-write request
  can use:

  ```yaml
  request:
    method: POST
    path: /api/2.0/secrets/put
    body:
      json:
        scope: fixture-scope
        key: fixture-key
        string_value: "[REDACTED]"
    matchers:
      json:
        - path: [string_value]
          type: any_string
  ```

  Keep `scope`, `key`, and other behavior-specific fields exact. Header and query
  string matchers are also supported; JSON matchers require `body.json`, not
  text, base64, or multipart bodies. Matchers apply only to outgoing requests;
  they do not change responses, HCL, or plan/state checks.
- When exact equality matters, use a nonsecret HCL input matching the fixture's
  redacted value, such as `string_value = "[REDACTED]"`, and align relevant
  request/response samples and plan/state `equals` checks. This also avoids a
  configured-value consistency failure if the provider reads the redacted value
  back into state. For secret-read responses, preserve the API's encoding: the
  `/secrets/get` response contains base64-encoded `[REDACTED]`, and the decoded
  value is `[REDACTED]`. Live checks execute too; an expectation of `[REDACTED]`
  must also hold during recording. If the scenario cannot satisfy both modes,
  choose a secret-free scenario or test that behavior separately.

Before recording, add any needed matchers to the existing YAML and use fake
inputs in HCL and local files. The recorder preserves matching annotations but
does not invent them or rewrite HCL and assertions. If verification replay fails,
the source stays unchanged: adjust those inputs, matchers, or expectations and
record again. Never restore the original secret or disable redaction to fix a
failure, and do not mask fields that define the regression being tested.

After recording, review the whole diff for secrets, including text/base64
payloads, local files, and checkpoints; automatic redaction cannot identify every
service-specific secret. Then unset `TEST_RECORDER_PROFILE_NAME` and run the same
exact test path with `-count=1` to verify ordinary replay succeeds. Submit only
secret-free fixtures with passing replay.

## Test local files and uploads

Keep tiny inputs next to the YAML, such as `assets/script.py` containing only
`# comment`. Use the step's [`files` map](README.md#local-input-files) to stage
it, and pass `abspath("${path.module}/script.py")` to a provider's `source` field.
Change its mapping in a later step to test an update without changing the HCL.
Omitted mappings keep their previous contents through destroy.

Use `body.text` for exact text, `body.base64` for binary bytes, and
[`body.multipart`](../httpfixture/README.md#files-and-non-json-bodies) for uploads.
Keep content exact; multipart boundaries and part order are transport details
and are ignored. The [workspace-file showcase](testdata/files/workspace_file.yaml)
exercises staging, upload, replacement, and cleanup with comment-only inputs.

## Current limits

Strict attribute matching needs further engine support, as the
[format reference](README.md#schema-validation) says. Use the
documented YAML fields rather than copying arbitrary HashiCorp TestStep options.
Do not silently skip an assertion or treat an unexpected failure as a passing test.

## Test expected failures

Use [`expect_error`](README.md#expected-errors) on an individual step for a
specific Terraform/provider diagnostic. Local validation failures can use
`calls: []`; server-side failures still need normal HTTP error responses.
Keep the expression narrow so a different failure cannot accidentally pass.
The engine verifies HTTP consumption independently of the error assertion.

The minimal [validation-error example](testdata/expected_errors/group_validation.yaml)
has one failing configuration, its expected diagnostic, and no HTTP calls.
The [HTTP error example](testdata/expected_errors/api_error.yaml) covers an API
failure instead.

You can create a resource, exercise an invalid update, then let automatic destroy
clean it up using the last successful configuration. To check state after an
expected failure, follow it with a successful step and place state checks there;
state checks directly on the failing step are not supported.

## Test slow and broken connections

Optional `response` fields script what happens on the wire, so a journey can pin
timeouts, retries and malformed replies without a hand-written `httptest`
server. The fixture server applies them, so they behave the same whichever SDK
client the provider uses.

- `delay`: a Go duration, such as `2s`, to wait before writing anything. The
  wait ends early when the client closes the connection, so a timed-out request
  does not hold the server.
- `fault`: breaks the connection instead of completing the response.
  - `reset` closes it with linger 0, so the client sees `connection reset by peer`.
  - `close` closes it without writing anything, so the client sees `EOF`.
  - `truncate_body` writes the status line, the headers with the full
    `Content-Length` and the first half of the body, then closes it.
  - `stall_body` writes the same first half, then waits until the client closes
    the connection.
- `status_line`: the literal HTTP/1.0 or HTTP/1.1 status line, such as
  `HTTP/1.1 404` with no reason phrase. Its code must equal `status`; headers
  and body are written as usual, and a `HEAD` response keeps its fixture
  `Content-Length`.

`reset` and `close` write no response, so they omit `status`, `headers`, `body`
and `status_line`. The body faults need a nonempty `body` on a response that can
carry one: not a `HEAD` request or a 1xx, 204 or 304 status, whose bodies
`net/http` never reads. `delay` combines with every other field. Invalid values
fail when the journey loads, naming the file, step and call.

A faulted call is consumed like any other, so `enforce_call_order` and the
unused-fixture check still apply. Follow it with a normal call to pin a retry,
or with nothing to pin that there is none, because a retry then fails as an
unexpected call. This create is retried after a reset:

```yaml
calls:
  - request: &create
      method: POST
      path: /api/2.0/preview/scim/v2/Groups
      body:
        json:
          displayName: Example group
          schemas: [urn:ietf:params:scim:schemas:core:2.0:Group]
          entitlements: [{}]
    response:
      fault: reset
  - request: *create
    response:
      status: 201
      body: {json: {id: group-id}}
  # The read after create and the post-apply refresh follow.
```

Pair `delay` or `stall_body` with a short `http_timeout_seconds` in the provider
block and a delay longer than it. Each example in [testdata/faults](testdata/faults)
fails or retries a group create, with this classic SDK diagnostic:

| Response | Example | Diagnostic |
|---|---|---|
| `delay: 10s`, `http_timeout_seconds = 1` | [delay](testdata/faults/delay.yaml) | `request timed out after 1s of inactivity`, not retried |
| `fault: reset` | [reset](testdata/faults/reset.yaml) | `connection reset by peer`, retried |
| `fault: close` | [close](testdata/faults/close.yaml) | `EOF`, not retried |
| `fault: truncate_body` | [truncate_body](testdata/faults/truncate_body.yaml) | `response body: unexpected EOF`, not retried |
| `fault: stall_body`, `http_timeout_seconds = 1` | [stall_body](testdata/faults/stall_body.yaml) | `response body: context canceled`, not retried |
| `status: 404`, `status_line: HTTP/1.1 404` | [status_line](testdata/faults/status_line.yaml) | `Not Found` |

The replay transport, which `qa/replay/clienttest` shares, opens one connection
per request. Go's HTTP client silently resends a replayable request, such as a
GET, that fails on a reused connection, so a fresh connection is what lets each
fault reach the provider.
Faults and `status_line` close the connection and frame the body by its
`Content-Length`, replacing those headers in the fixture.

Connection refused is not supported: the server has already accepted the
connection by the time it matches a request. Recording rejects journeys that
use these fields, because a live service cannot reproduce them and a refresh
would replace them. Record the journey without these calls and without the
`expect_error` they cause. For a fault the provider retries, such as `reset`,
add the faulted call before the recorded call that retries it. For a fault
that ends the operation, replace that call's response, remove the calls the
failure prevents, and add the `expect_error` back. Say so in the file header.

## Test repeated calls and retry timing

Optional call fields, next to `request` and `response`, say how often a call repeats and how long the client waits between calls, so a retry sequence needs no copies of the call and its backoff can be pinned.

- `times: N` expects the call exactly N times in a row, each with the same response.
  It is shorthand for N copies of the call.
- `times: {min: 2, max: 3}` expects between `min` and `max` repetitions, for a count that depends on timing, such as retries that end with `retry_timeout_seconds`.
  The unused-fixture check needs `min`; a repetition past `max` is an unexpected call.
  A `min` of 0 makes the call optional.
- `min_gap` and `max_gap` are Go durations, such as `1s` or `1500ms`, bounding the time between arrivals at the fixture server, taken before each request's body is read.
  Without `times`, they bound the gap since the previous matched call in the step.
  With `times`, they bound the gap before each repetition since the previous one; the first repetition is not bounded, because it usually is the attempt that the retries follow.
  List it as its own call to bound it too.

A gap out of bounds fails the step with the observed gap, such as `call 2: POST /api/2.0/preview/scim/v2/Groups arrived 2.1s after call 1 (POST /api/2.0/preview/scim/v2/Groups), above max_gap 1s`.
The call is still answered, so the failure names the gap rather than whatever the provider does next.
A bounded call without `times` that arrives first in its step fails too, since nothing precedes it.
Host metadata is not a matched call and does not count.
Invalid values fail when the journey loads, naming the file, step and call.

This create gets 503 twice and succeeds on its second retry:

```yaml
calls:
  # The first attempt and the first retry.
  - request: &create
      method: POST
      path: /api/2.0/preview/scim/v2/Groups
      body:
        json:
          displayName: Example group
          schemas: [urn:ietf:params:scim:schemas:core:2.0:Group]
          entitlements: [{}]
    response:
      status: 503
      body: {json: {error_code: TEMPORARILY_UNAVAILABLE, message: Service unavailable from fixture}}
    times: 2
    min_gap: 1s
    max_gap: 3s
  # The second retry.
  - request: *create
    response:
      status: 201
      body: {json: {id: group-id}}
    min_gap: 2s
    max_gap: 4s
  # The read after create and the post-apply refresh follow.
```

This one gets 429 until `retry_timeout_seconds` ends, then fails with the last response:

```yaml
config: |
  provider "databricks" {
    retry_timeout_seconds = 5
  }
  resource "databricks_group" "this" {
    display_name = "Example group"
  }
expect_error: 'cannot create group: Too many requests from fixture'
calls:
  - request:
      method: POST
      path: /api/2.0/preview/scim/v2/Groups
      body:
        json:
          displayName: Example group
          schemas: [urn:ietf:params:scim:schemas:core:2.0:Group]
          entitlements: [{}]
    response:
      status: 429
      body: {json: {error_code: TOO_MANY_REQUESTS, message: Too many requests from fixture}}
    times: {min: 2, max: 3}
    min_gap: 1s
    max_gap: 4s
```

The complete journeys are [retry_503](testdata/repeats/retry_503.yaml) and [retry_429_until_timeout](testdata/repeats/retry_429_until_timeout.yaml).
The runner keeps `retry_timeout_seconds`, `http_timeout_seconds` and `rate_limit` from the journey's provider block.
Set a short `retry_timeout_seconds` for a journey that retries until the timeout: the provider's default retries indefinitely.

Choose bounds from the client's backoff, with room for a slow CI machine.
The classic SDK waits `min(n, 10)` seconds plus 50-750 ms of jitter before retry n: 1.05-1.75 s before the first, 2.05-2.75 s before the second, and 10.05-10.75 s from the tenth on.
The observed gap adds the time to answer the previous call and reconnect, so it is never shorter than the wait.

- Set `min_gap` to the shortest wait, rounded down, such as `1s` before the first retry.
  A slow machine only makes the gap longer.
- Set `max_gap` to the longest wait plus at least 1 s, such as `3s` before the first retry, because a slow machine can stall between calls.
- For a range, attempt n starts after the sum of the earlier waits: attempt 2 at 1.05-1.75 s, attempt 3 at 3.1-4.5 s and attempt 4 at 6.15-8.25 s.
  Set `max` to the attempts that can start before the timeout, and `min` to those that start well before it on a slow machine.

Repetitions match like copies of the call.
Without `enforce_call_order`, other calls can arrive between them.
With it, a call must reach its `min` before the next listed call, and cannot repeat once a later call arrives.
A range takes every matching request until it reaches `max`, so an identical call listed after a range answers only once the range is full; end a retry sequence with the range, as in the 429 example.
Recording rejects journeys with these fields, because a refresh would replace a repeated call with captured copies; edit such journeys by hand.

## Start from existing state

Add [`initial_state.checkpoint`](README.md#initial-state) to reference a
Terraform-generated state file next to the test. Keep it as an opaque artifact;
do not hand-build state JSON or edit IDs, schema versions, or provider-private
data. For migration regressions, capture the state with the older provider
version under test and keep that artifact fixed. Record how it was generated.

The server remains stateless: a checkpoint and HTTP fixtures describe different
things. Supply the existing object's read responses, update calls, and destroy
calls. You do not need a create step for a resource already in the checkpoint.
The [update showcase](testdata/initial_state/group_update.yaml) restores a real
group checkpoint, updates it in a single step, and destroys it.
The [expected-error showcase](testdata/initial_state/rejected_update.yaml)
proves cleanup still runs after rejecting the first update.

Review checkpoints for secrets, including encoded private data. Generate
secret-free scenarios rather than editing a checkpoint to sanitize it. Replay
is hermetic, and recording generates the checkpoint from an
`initial_state_template`, as
[Recording setup and initial state](README.md#recording-setup-and-initial-state)
describes.

The repository ignores `*.tfstate` by default to protect ordinary local state.
After reviewing a fixture for secrets, add that exact checkpoint explicitly with
`git add -f path/to/checkpoint.tfstate`; do not relax the global ignore rule.

## Native Go checks and provider selection

Use YAML for ordinary lifecycles. For a case that needs per-step provider
factories or a Go check, `RunNative(t, path, configure)` loads one fixture file
and lets Go customize its HashiCorp `resource.TestCase` before execution. It
supplies a config customizer that retains the runner's local HTTP boundary and
isolated authentication. Apply it to every custom provider and SDK client;
keep the generated step and cleanup hooks so fixtures are verified and destroy
still requires empty state.

See `qa/replay/features/provider_migration/replay_test.go` for factory switches
and `products/mws_workspaces/replay/native_test.go` for SDK checks and an
explicit local workspace-host alias. Native fixture files are registered by
their Go wrappers; do not also discover them through the ordinary YAML wrapper.
