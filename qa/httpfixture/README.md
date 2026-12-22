# HTTP fixture replay

`NewCaptureTransport(base)` collects the same exchange format from an HTTP
transport. Call `StartStep(label)` before dispatch, then `Snapshot()` after
requests finish. Concurrent calls retain dispatch order, without enabling
ordered replay. Transport/body-read failures invalidate the entire recording.
Bodies remain readable by the SDK; multipart boundaries are omitted, and binary
content uses base64. Valid JSON is captured semantically only for declared
`application/json` or `application/*+json` media types; other bodies retain exact
bytes, including when the media type is missing or malformed. Response `Location`
headers are retained verbatim; the recorder must normalize same-host absolute
redirects before replay. Authentication and cookie headers are excluded. API
payloads are retained in memory: the recorder must redact secrets and normalize
profile-specific values before saving them. This transport does not load
profiles, enable live requests, or write fixtures itself.

`NewHandler()` creates an empty handler for stateless request/response exchanges.
`SetReusableFixtures(calls)` replaces the test-wide reusable fallbacks; `nil`
clears them. Invalid replacements leave the old fixtures intact. Replacing
reusable fixtures does not reset the current step or its failures.
`StartStep` installs a step's consumable fixtures and returns any failures from
the previous step.
`Verify` checks the current step for unexpected calls and unused fixtures.

`SetHosts(hosts, defaultHost)` names hosts by the authority (`host` or `host:port`) that requests carry in their `Host` header. A call's `Request.Host` (`host` in YAML) names the host it must match; a call without one matches `defaultHost`, or requests to unnamed authorities when `defaultHost` is empty. Without hosts, every request is on the unnamed host, as before. Calls naming an unknown host fail when installed, so set hosts first. Unexpected and unused calls name their host in errors. The handler only reads the `Host` header; the client's transport decides which hosts reach the server.

Matching includes the method, escaped path, query parameters, JSON body, and
listed request headers. JSON object key order and whitespace are ignored;
array order and values matter. An absent body differs from JSON `null`.

A listed header with an empty value, such as `X-Databricks-Workspace-Id: ""`,
requires the request to omit that header, unless an `any_string` matcher
overrides it. A request that sends the header, even with an empty value, fails
it. Other listed values compare with the header's first value. To accept any
single value, including an empty one, use an `any_string` matcher. A literal
cannot require a header that is present and empty. `NewCaptureTransport`
captures such a header as `""`, so its replay fails until an `any_string`
matcher relaxes it. `Host`, `Transfer-Encoding` and `Trailer` cannot be listed
or matched, because `net/http` moves them out of the request's headers before
the handler runs.

A capture never holds a header the provider omits, so `PreserveMatchers`, which
refreshes calls from a capture, copies these absence expectations from the old
call into the new one. A new call that takes an old call's matchers takes its
absence checks too. Each other new call first takes the first old call that it
matches as sent and that no other new call took, the order in which replay
consumes them, so an extra identical read leaves a later call's checks to that
call. A new call left over takes an old call that it matches once that call's
absence checks are ignored, else one it matches as sent, preferring old calls
that no other new call took. When it matches no old call,
because a body or query changed, it keeps the absence checks that every old
call with its method and path shares. When the new capture sends a header that
its old call requires absent, even with an empty value, refresh fails with an
error that names the call and the header. An empty value that an `any_string`
matcher overrides is not an absence expectation.

## Volatile request values

Use explicit `request.matchers` annotations rather than wildcard strings:

```yaml
request:
  method: POST
  path: /requests
  headers:
    X-Request-ID: captured-header-id
  query:
    request_id: [captured-query-id]
  body:
    json:
      request_id: captured-body-id
      name: fixed-name
  matchers:
    headers:
      X-Request-ID: any_string
    query:
      request_id: any_string
    json:
      - path: [request_id]
        type: any_string
response:
  status: 200
```

`any_string` requires a present string, including an empty string; it does not
match a missing value, JSON null, or another JSON type. Header names are
case-insensitive. Header/query matchers require exactly one value and override
the corresponding sample if supplied; the sample may also be omitted.
Unlisted headers remain ignored. Unmatched query keys/values remain exact,
including multiplicity and value order; extra query keys fail.

A pattern requires a present string that the Go regular expression matches in full, as if wrapped in `^(?:...)$`. Write `{pattern: <regular expression>}` as a header or query matcher, and `pattern: <regular expression>` in place of `type` in a JSON matcher. A matcher sets either a type or a pattern. Header and query patterns, like `any_string`, require exactly one value; JSON patterns require a string, not null.

`absent` requires a header to be missing, as a listed empty value does; a header with an empty value fails. It rejects a sample for the same header in `headers`. Query and JSON matchers reject `absent`, because unlisted query keys and JSON fields already fail to match. A call's `host`, not a `Host` matcher, matches the host.

JSON paths use literal string keys and zero-based integer array indices, for
example `[items, 0, request_id]`. An explicit `path: []` selects a scalar JSON
body. The target must exist as a string or null sample in `body.json`; null is
only a placeholder and does not make null match. Other fields, object keys,
array lengths/order, and numeric values remain exact. Invalid matcher types,
duplicate targets, and paths absent from the sample fail when fixtures are loaded.

In Go, use `Request.Matchers` with `AnyString` and `JSONMatcher` paths. Matchers
do not modify the original samples, so a future recorder can keep captured
values alongside these annotations. Response payloads remain literal; there
are no captures, substitutions, regexes, or magic payload strings/objects.
`"any_string"` and `"****"` without annotations still match only those strings.
`AnyString` and `Absent` go in a `Matcher`'s `Type`, as in `Matcher{Type: AnyString}`, and `Matcher{Pattern: ...}` sets a regular expression; patterns exist only in matchers, never in payloads.

## Consumption and ordering

Independent request signatures may interleave. Identical signatures consume
responses FIFO. Requests and fixture consumption are protected by a mutex.
If matcher signatures overlap, the first matching unconsumed fixture wins;
there is no preference for a more specific fixture. Different captured samples
overridden by the same matchers therefore consume responses FIFO too.
`SetEnforceCallOrder(true)` optionally requires all consumable calls in their
listed order within each step. Out-of-order requests fail without consuming
their fixture. The setting survives step transitions; changing it does not
clear consumption or failures. Reusable fallbacks remain outside ordering,
but cannot bypass an out-of-order matching consumable call.
Test-wide reusable exchanges are intended for invariant client initialization,
such as host metadata; they are not required to be consumed.

## Files and non-JSON bodies

A non-null body selects exactly one representation:

```yaml
body:
  text: |
    # comment
# Or: body: {base64: "AP8K"} for the bytes 00 ff 0a.
```

`json` compares parsed JSON; `text` and `base64` compare exact bytes, including
whitespace. An empty text/binary body matches zero bytes. Use base64 for bytes
that cannot be represented as UTF-8. Responses support these same three modes,
with default content types `application/json`, `text/plain; charset=utf-8`, and
`application/octet-stream`, respectively. Explicit response headers override them.

Multipart requests describe the decoded form rather than its random boundary:

```yaml
body:
  multipart:
    - name: path
      body: {text: /Shared/script.py}
    - name: content
      filename: content
      headers: {Content-Type: application/octet-stream}
      body:
        text: |
          # comment
```

Every part needs a name and a `body.text` or `body.base64`. Matchers compare
names, filenames, bytes, multiplicity, and explicitly listed part headers.
Additional part headers are ignored. Part order and the transport boundary are
ignored; missing or extra parts fail. The request must use `multipart/form-data`.
Multipart responses and JSON matchers on non-JSON bodies are unsupported.
Header and query matchers work with every body representation.

## Wire behavior

`Response.Delay` is a Go duration string, such as `"2s"`, waited before writing
anything; the wait ends when the client closes the connection. The wait runs
outside the handler lock, so other requests are served meanwhile.
`Response.Fault` hijacks the connection: `FaultReset` closes it with linger 0,
`FaultClose` closes it without a response, `FaultTruncateBody` declares the full
`Content-Length` but writes half the body, and `FaultStallBody` writes half the
body, then waits until the client closes the connection. `Response.StatusLine`
writes a literal HTTP/1.0 or HTTP/1.1 status line, such as `HTTP/1.1 404`,
whose code must equal `Status`; a HEAD response keeps the fixture's
`Content-Length`. Reset and close responses omit status, headers, body and status line.
Body faults need a nonempty body and reject `HEAD` requests and 1xx, 204 and
304 statuses, because `net/http` never reads those bodies.
Invalid values fail when fixtures are loaded.

Go's client silently resends a replayable request, such as a GET, that fails
on a reused connection. Clients should therefore use `NewClientTransport`, as
`qa/terraformtest` and `qa/replay/clienttest` do: it opens one connection per
request and sends a copy of each request body with its declared length. Faults
and status lines close the connection and frame the body by its
`Content-Length`, replacing fixture `Connection`, `Content-Length` and
`Transfer-Encoding` headers. They need a server that supports hijacking, such
as `httptest.NewServer`; otherwise the client gets a 400 and `Verify` reports
the failure. Faulted calls are consumed and ordered like any other call.

## Authentication configuration tests

`NewOfflineAuthTransport(t)` can be assigned to an SDK config's `HTTPTransport`
when testing credential selection against example hosts. It returns 404 for
external host-metadata and OAuth discovery requests, allows HTTP requests to
local fixture servers, and fails the test on any other external request.
This keeps the default authentication chain active without contacting real
Databricks workspaces.
