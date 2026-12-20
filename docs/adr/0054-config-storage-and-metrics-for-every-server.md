# 0054. Every server takes settings the same ways, reads and writes any storage, counts every read and write, and logs at five levels

- Status: Accepted (owner, 2026-12-19, with the AWS and Azure SDKs)
- Date: 2026-12-19
- Phase: 1 (decision); built in each part's phase
- Goals served (ADR-0012): static stability (a region keeps its own bucket in
  its own cloud), repeatability (one way to state each setting), scale (one
  storage model from a laptop to thousands of sites). Goal it costs:
  simplicity (two more cloud SDKs, a runtime settings API).

## Context

The owner asked that:

- every server (validator, publisher, executor, poller) takes every required
  setting from an env file, an API update or the command line at start;
- the source of each server is a local folder or a storage bucket in GCP, AWS
  or Azure;
- every output file goes to a local folder or one of those buckets;
- there are metrics for reads, writes and failed reads and writes of every
  item;
- every server logs at info, error, debug and trace levels, and the level is
  set or changed in the same ways as any other setting.

Today:

- `internal/config` resolves flags, then `GLEIP_*` variables, then a
  `--config` YAML file, then defaults. It covers the validator only. There is
  no env file and no API for settings.
- The plan names only GCS and local folders for bundles, indexes, baselines,
  backups, captures, results and locks, through a hand-written GCS client.
- `/metrics` is planned on every server. The plan lists only the poller's
  counts, and none of them is a storage read or write.
- The CLI mode of each part has no server, so it has no `/metrics` to scrape.
- Logs are JSON on stderr through `log/slog`, which has debug, info, warn and
  error levels but no trace level.

## Decision

**1. Settings.** Every setting of every part has one key, and can be given
five ways. From highest precedence to lowest:

1. A runtime update through `PUT /v1/config`, for reloadable keys only.
2. A command-line flag.
3. A `GLEIP_*` environment variable.
4. An env file named by `--env-file` (repeatable): `KEY=VALUE` lines, `#`
   comments. Only `GLEIP_*` keys are allowed. Unknown keys are errors.
5. The `--config` YAML file, then built-in defaults.

A table in `docs/reference/settings.md` is generated from one Go list of
keys. Each row has the key, flag, variable, YAML path, default, whether it is
required, and whether it is reloadable. A test fails when a key is missing
one of its forms. A required key with no value stops start-up with exit
code 3 and names every missing key.

The settings API:

- `GET /v1/config` returns every effective value and where it came from.
  Secret values are shown as their reference, never resolved.
- `PUT /v1/config` takes a partial document. It is validated as a whole and
  applied atomically, or not at all. Each change is logged with its request ID,
  the old value and the new value. A key that holds a secret accepts only a
  reference (`env://`, `file://`, `vault://`, `gsm://`); a literal value is
  rejected, and neither the error nor the log repeats it.
- Only reloadable keys change at runtime. These include log level, poll
  interval, worker and rate limits, sink lists, retry policy and timeouts.
  Restart-only keys return 409 and name the key. These include listen
  addresses, TLS files, region, and the storage root.
- `region` never changes at runtime (ADR-0004).
- `PUT /v1/config` needs an authenticated caller, by one of the methods in
  the amendment below. With no method enabled in `config_api.auth`, and
  always under the lab-only `insecure_http`, it returns 403 and settings are
  read-only at runtime. Who may call it is decided upstream (ADR-0001).
- The gRPC API gets the same get and update calls (ADR-0013).
- A runtime change lasts until restart. It is not written back to any file.

**2. Storage.** Every source, sink and output is a storage URL handled by
one `internal/storage` interface: `Get`, `Put`, `List`, `Delete`, and a
conditional `Put` (create-only, and replace-if-unchanged).

| Scheme | Backend | Conditional write | Credentials |
| --- | --- | --- | --- |
| `file://` | local folder | temp file, then rename; lock file | none |
| `gs://bucket/prefix` | Google Cloud Storage | `ifGenerationMatch` | ADC |
| `s3://bucket/prefix` | Amazon S3 | `If-None-Match: *`, `If-Match` ETag | default AWS chain |
| `azblob://account/container/prefix` | Azure Blob Storage | `If-None-Match: *`, `If-Match` ETag | default Azure chain, managed identity |

The same interface carries all of the following:

- publisher bundles and indexes;
- executor sources;
- baselines, backups and results;
- poller captures and reports;
- per-device locks;
- the validator's model catalog and its `validate -f` input.

Locks and index updates use only conditional writes. A backend or bucket
setting that cannot give them is refused at start-up. No backend silently
falls back to last-writer-wins.

Credentials come only from each cloud's default chain, or from `env://` or
`file://` references. A setting holds only the reference, never the
credential itself. Credentials never appear in logs. A region's executor and
poller should use a bucket in or near their own region. The README says so
(static stability, ADR-0012).

**3. Metrics.** Every part counts every read and write of every item. Item
kinds are config, bundle, index, baseline, backup, capture, report, result,
lock, model catalog, and device config. The metric names:

- `gleip_reads_total{part,region,kind,backend,result,reason}`
- `gleip_writes_total{part,region,kind,backend,result,reason}`
- `gleip_read_bytes_total` and `gleip_write_bytes_total`, with the same
  labels.
- `gleip_io_duration_seconds` (a histogram), with the same labels plus `op`.

The labels take these values:

- `result` is `ok` or `error`. A failure is a series with `result="error"`
  and a bounded `reason`: `not_found`, `denied`, `conflict`, `timeout`,
  `unavailable`, `invalid` or `other`.
- `backend` is `file`, `gcs`, `s3`, `azblob`, or a device transport.
- `region` is the part's `region` setting, or empty when it has none.

Labels never hold device names, paths or object keys, so cardinality stays
bounded. Per-device detail is in logs and results.

Servers serve these on `/metrics` in Prometheus text format. A CLI run writes
the same series to `--metrics-file`, which can be a storage URL, in
node-exporter textfile format, so batch jobs are counted too.

**4. Logging.** Every part logs JSON lines to stderr through `log/slog`. The
levels, from most to least detailed:

| Level | slog value | What it logs |
| --- | --- | --- |
| `trace` | -8 (custom) | every storage call and device request and response, redacted |
| `debug` | -4 | decisions: transport chosen, diff computed, lock taken, retry |
| `info` | 0 | default; start, stop, job and device outcomes, setting changes |
| `warn` | 4 | `tls_insecure`, drift warned, unverified profile |
| `error` | 8 | every failed read, write, apply or check |

- `log_level` sets the level for the whole process.
- `log_levels` sets a level per component, such as `driver=trace,storage=debug`.
  The component names are a fixed list, and an unknown name is an error.
- Both keys are reloadable. They take the same five forms as every other key:
  flag, variable, env file, config file and `PUT /v1/config`. A one-shot CLI
  run has no API, so it takes them from the other four forms.
- A level change is always logged, whatever the current level, with its old
  and new value and its source. Raising any component to `trace` also logs a `warn`, because trace
  output is large.
- Redaction runs at every level, `trace` included. A registered-secret scan
  test runs at `trace`, because trace logs the most.
- Each line carries `level`, `part`, `component`, `region` where set, and the
  request or job ID.
- A message is never built for a level that is turned off, so `trace` costs
  nothing when it is off.

## Amendment 1 (owner, 2026-12-20): config-API authentication methods and region

**Authentication.** `PUT /v1/config`, and the matching gRPC update call,
accept any one of the methods the operator enables in the `config_api.auth`
key. That key and every method's setting below are restart-only: they take
the four start-up forms, never `PUT /v1/config`.

| Method | Setting | The caller proves |
| --- | --- | --- |
| `mtls` | `client_ca` | a client certificate signed by that CA |
| `oidc` | `config_api.oidc.issuers` (Amendment 2) | a bearer JWT from a listed issuer, signed by a key from its JWKS, with its audience, not expired, and a subject or claims that issuer allows |
| `token` | `config_api_token` (secret reference only) | a bearer token equal to the referenced secret, compared in constant time |

- Several methods may be enabled at once; a request passing any one of them
  is authenticated.
- None enabled means the update call is off: 403 on HTTP, `PERMISSION_DENIED`
  on gRPC, and nothing changes. `insecure_http` always forces this, whatever
  is enabled, because a bearer credential must never cross plain HTTP.
- A missing or failed credential returns 401 on HTTP (`UNAUTHENTICATED` on
  gRPC). A client certificate the CA does not sign fails the TLS handshake
  instead. The log names each method tried, never the token or JWT; the
  response does not (see *401 responses* below).
- This is authentication only. Authorization stays upstream (ADR-0001); any
  authenticated caller may update any reloadable key.
- `GET /v1/config` follows the server's normal API transport rules and is not
  gated by these methods.
- The OIDC JWKS is fetched over verified TLS and cached; when it cannot be
  fetched and the cached keys have expired, OIDC checks fail closed while
  the other methods keep working (static stability).

**Region.** Every part has a `region` key. It is required for the executor
and the poller (ADR-0004). It is optional for the validator and the
publisher: when set, it labels their logs and metrics, and the validator
uses it as the default for `WithRegion`. It is restart-only for every part.

**Status codes.** Every API of every part uses only the standard HTTP
status codes (RFC 9110) and the canonical gRPC codes. Each case has one
HTTP status and one gRPC code; several statuses may share a gRPC code, as
the gRPC code set is smaller. No part invents its own. HTTP error bodies are `application/problem+json`
(RFC 9457) with `type`, `title`, `status`, `detail` and the request ID;
`detail` never holds a secret, token or rejected literal.

| Case | HTTP | gRPC |
| --- | --- | --- |
| Success with a body | 200 | `OK` |
| Success with no body | 204 | `OK` |
| Async job accepted | 202 | `OK` with a job ID |
| Body cannot be parsed | 400 | `INVALID_ARGUMENT` |
| Parsed, but a value or key is invalid, incl. a literal for a secret key | 422 | `INVALID_ARGUMENT` |
| No or failed authentication, with `WWW-Authenticate` | 401 | `UNAUTHENTICATED` |
| Update call disabled (no method, or `insecure_http`) | 403 | `PERMISSION_DENIED` |
| Unknown resource | 404 | `NOT_FOUND` |
| Restart-only key in an update | 409 | `FAILED_PRECONDITION` |
| Device lock held by another job or executor | 409 | `ABORTED` |
| Device not in this executor's or poller's region | 404 | `NOT_FOUND` |
| Method not allowed on the path, with `Allow` | 405 | `UNIMPLEMENTED` |
| `If-Match` or expected hash no longer matches | 412 | `ABORTED` |
| `If-Match` missing on a call that requires it | 428 | `FAILED_PRECONDITION` |
| Body too large | 413 | `RESOURCE_EXHAUSTED` |
| Wrong content type | 415 | `INVALID_ARGUMENT` |
| Rate limit | 429 with `Retry-After` | `RESOURCE_EXHAUSTED` |
| Unexpected fault | 500 | `INTERNAL` |
| Not ready, shutting down, or storage unreachable | 503 with `Retry-After` | `UNAVAILABLE` |
| Upstream, device or storage call timed out | 504 | `DEADLINE_EXCEEDED` |

The CLI exit codes 0–5 stay as they are (public API). Start-up settings
errors (a missing required key, a bad env file, an unknown `GLEIP_` key, a
backend without conditional writes) exit 3; storage unreachable at start-up
exits 4. A test checks every handler's errors against this table.

**Details settled with the GN-11 cases (owner, 2026-12-20).**

- *Validation results are not errors.* `POST /v1/validate` returns 200 with
  the report, `valid: false` when it has errors, matching gRPC's `OK` with
  `valid: false`. 422 means the request itself is invalid. This changes the
  shipped validator (today 422 with a report): a follow-up issue changes it
  with its acceptance cases.
- *Errors are problem+json everywhere*, including the shipped validator.
  `/readyz` returns 503 with `Retry-After`.
- *Conditional requests.* `PUT /v1/config` and
  `POST /v1/devices/{name}/baseline/accept` take `If-Match` (the ETag from
  their GET); a mismatch is 412, and a request without it is 428.
- *Client certificates.* `tls.client_auth` is `none`, `optional` or
  `require`. It defaults to `require` when `client_ca` is set and to `none`
  when it is not; `optional` or `require` without `client_ca` stops start-up
  with exit 3. So today's
  server-wide mTLS is unchanged. `mtls` in `config_api.auth` needs `client_ca`
  and `optional` or `require`. With `optional`, a client that presents a
  certificate the CA does not sign fails the TLS handshake; a client that
  presents none goes on to the other methods.
- *List settings.* `config_api.auth` is a list: a YAML list, and a
  comma-separated value for the flag (`--config-api-auth mtls,oidc`), the
  variable and the env file (`GLEIP_CONFIG_API_AUTH=mtls,oidc`). An unknown
  method, an empty item or a duplicate stops start-up with exit 3; in an
  update it is a restart-only key, so 409.
- *401 responses* say only that authentication failed, with one
  `WWW-Authenticate` challenge per enabled bearer method. With `mtls` the
  only method, a client without a certificate gets 403, not 401, as no
  HTTP challenge exists for a client certificate. The log records
  each method tried and a bounded reason: `missing`, `malformed`,
  `bad_signature` (also an unknown `kid` or an algorithm off the allow-list),
  `expired`, `wrong_issuer`, `wrong_audience`, or `wrong_token` for a static
  token that does not match. An empty bearer value is `missing`; a JWT with
  no `exp` is `malformed`; one before its `nbf` or after its `exp` is
  `expired`. Never the credential.
- *Check order* for an update: transport, then the update call being
  disabled (403, before any credential is read), then authentication (401),
  then size (413), content type (415) and parsing (400), then `If-Match` (428, 412), then
  restart-only keys (409), then values (422).
  So a literal for `config_api_token`, which is restart-only, gets 409, and
  is never echoed.
- *OIDC keys* are cached for the response's `Cache-Control` max-age, held
  between 5 minutes and 24 hours, 1 hour when the header is missing.
  `no-store`, `no-cache` and `max-age=0` count as 5 minutes. An unknown `kid` triggers
  at most one refresh a minute. Expired keys are never used: once they
  expire and a refresh fails, OIDC checks fail closed.
- *Start-up checks, fail closed.* A server will not start (exit 3) when an
  enabled method lacks its settings, when `config_api_token` resolves to an
  empty value or one shorter than 32 bytes, or when an issuer URL is not an
  `https` URL. An empty bearer value never matches.
- *JWT rules.* `exp` is required and checked with at most 60 seconds of
  clock skew; `nbf` is checked when present. Only asymmetric algorithms from
  an allow-list (`RS256`, `PS256`, `ES256`, `ES384`, `EdDSA`) are accepted, and the
  key's type must match the algorithm, so `none` and HMAC never pass. The
  JWT and JWKS library is a new dependency: it needs its own Proposed ADR and
  owner approval before `oidc` is built. Until then `oidc` is specified but
  not built.
- *Validate with an unparseable document.* `POST /v1/validate` returns 200
  with a report holding the parse error (CV1xxx), like any other invalid
  config. 400 is only for a request the server cannot read as a request,
  such as a broken multipart body.
- *gRPC bearer credentials* travel in the `authorization` metadata as
  `Bearer <token>`.
- *Metrics* carry `region` (section 3). It has one value per process, so it
  adds no cardinality.

## Amendment 2 (owner, 2026-12-20): OIDC for workload identity federation

Amendment 1's `oidc` checks only the issuer, audience, signature and expiry.
With a public issuer such as `https://accounts.google.com`, any identity can
mint a token for any audience, so any account would pass. This amendment
makes `oidc` safe for workload identity federation (WIF), and replaces
Amendment 1's single `oidc_issuer` and `oidc_audience` settings.

**Issuers.** `config_api.oidc.issuers` is a list. Each entry has:

- `url`: the issuer, an `https` URL with no query, fragment or user info;
- `audience`: the `aud` the token must carry;
- `subjects`: exact `sub` values allowed; and/or
- `claims`: top-level claim names, each with a list of allowed exact values
  (for example GitHub's `repository_id` or Entra's `oid`). A name is never
  read as a path into a nested claim.

Allow-list identifiers that the caller cannot choose or reuse: `sub` or an
immutable ID. Not a display name, a repository name or an `email`.

**Discovery.** An entry's keys come from OIDC discovery: the document at
`url`, with one trailing `/` removed, plus `/.well-known/openid-configuration`.
Its `issuer` must equal `url` exactly, and its `jwks_uri` must be an `https`
URL. The `jwks_uri` may be on another host, as Google's and Entra's are. Both fetches use verified TLS and follow no
redirect. Nothing is fetched for an unlisted issuer. The token's `jku`,
`jwk` and `x5u` headers are ignored. Amendment 1's key cache, refresh limit
and fail-closed rule apply per issuer: a failed discovery fails closed for
that issuer only.

**Checks, in order.** A token passes only when each step passes:

1. Its `iss` is a string equal to one entry's `url` (exact match, no
   trailing-slash folding), else `wrong_issuer`. Only that entry is used
   from here on.
2. It meets every Amendment 1 JWT rule, checked with that entry's keys.
3. Its `aud` is a string equal to the entry's `audience`, or an array of
   strings with one element equal to it, else `wrong_audience`.
4. Its `sub` is present and a string, else `not_allowed`.
5. When the entry has `subjects`, the token's `sub` is in it; and when it
   has `claims`, every listed claim equals one of its allowed values. An
   entry with both needs both to pass. Else `not_allowed`.

A listed claim that is missing, or is an array, number, boolean, object or
null, never matches. Values compare byte for byte: no case folding,
wildcards, prefixes or patterns. `not_allowed` is a failed authentication,
so it is a 401 like any other; it is not authorization, which stays
upstream (ADR-0001).

**Fail closed at start-up (exit 3):** `oidc` enabled with no issuers; an
entry with neither `subjects` nor `claims`; an empty `subjects` list, an
empty `claims` map, or a claim with no values; an empty allowed value; a
missing or empty `url` or `audience`; a `url` that breaks the rule above;
two entries with the same `url`; or an unknown key in an entry.

**Settings forms.** `config_api.oidc.issuers` is one key (section 1). The
`--config` YAML holds the list inline. Its flag, variable and env-file forms
take the path of a YAML file that holds only the list:
`--config-api-oidc-file` and `GLEIP_CONFIG_API_OIDC_FILE`. A file path is
the flag, variable and env-file form of this one structured key, which
meets section 1's rule that every key has every form; the settings-page
test treats it as such.
The form with the highest precedence replaces the whole list; lists from two
forms are never merged. A file that cannot be read or parsed stops start-up
with exit 3. The key is restart-only, so an update that names it gets 409.
`GET /v1/config` shows the list and where it came from, as it holds no
secret.

**Log reasons.** Amendment 1's bounded list gains `not_allowed`.

**What this covers.** Callers federated from GCP (service-account ID
tokens, whose `sub` is the account's unique ID), Azure (managed identity),
Kubernetes (projected service-account tokens, whose `sub` is
`system:serviceaccount:<namespace>:<name>`), GitHub Actions, AWS and any
other OIDC issuer. An AWS caller gets a JWT from STS `GetWebIdentityToken`
(IAM outbound identity federation), with the principal's ARN as `sub`;
its default `ES384` is on Amendment 1's allow-list. No
separate `wif` method is added.

Outbound storage access is to support WIF through each cloud's default
credential chain (section 2): GCP `external_account` credential files, AWS
web identity, and Azure workload identity. None of it is built yet. The
AWS and Azure SDKs do this themselves. The hand-written GCS client must
implement the `external_account` flow: read the subject token, exchange it
at Google STS, then impersonate the service account if configured, over
verified TLS. That is security code: `internal/gcs/` is a risky path.

## Consequences

- The owner approved two new dependencies with this ADR: the AWS SDK for Go
  v2 (`service/s3`, `config`) and the Azure SDK for Go
  (`storage/azblob`, `azidentity`). They are imported only under
  `internal/storage/`, never by `spec` or `validate`. A depguard rule and the
  dependency-boundary test enforce this. Storage clients verify TLS by
  default. `internal/storage/` is a risky path: it is added to
  `.githooks/risky-paths` when the package is created. The binary grows by an estimated
  10–15 MB and stays static.
- The planned hand-written GCS client (`internal/gcs/`) stays, behind the
  same interface.
- One conformance suite runs every backend against its fake:
  - `file`: a temp folder;
  - `gs`: an httptest GCS fake;
  - `s3`: an httptest fake;
  - `azblob`: an httptest fake.

  The suite covers conditional create and replace, lost races, not-found,
  denied and timeout, and the metric series each case emits. Real buckets
  are "could not test", as for GCS.
- `internal/config` grows from validator-only to every part, and gains
  `--env-file`, the key list and the generated settings page.
- New acceptance cases are needed for:
  - each settings source and the precedence between them;
  - a missing required key giving exit 3;
  - `PUT /v1/config` for a reloadable key, and 409 for a restart-only key;
  - `region` being immutable;
  - each config-API auth method passing and failing, several methods at once,
    403 with none enabled and always under `insecure_http`, 401 on a failed
    check, and no token or JWT in any response or log;
  - the optional `region` on the validator and publisher;
  - each OIDC issuer passing and failing, a public issuer with an unlisted
    subject, the claim allow-list, two issuers at once, an `aud` array, a
    listed claim that is not a string, a discovery `issuer` that differs
    from `url`, the file form and its precedence, and each start-up exit 3
    in Amendment 2;
  - each storage scheme as source and sink;
  - a refused non-conditional backend;
  - the metric series for a read, a write and each failure reason;
  - `--metrics-file` in CLI mode;
  - no secret in `GET /v1/config`;
  - each log level by each settings form, a runtime level change, a
    per-component level, and the secret scan at `trace`.

  ACC-PUB-026's precedence (flag > `GLEIP_PUBLISHER_SINKS` > file) extends to
  env file and API.
- The bundle and index layout (`bundles/`, `devices/<region>/...`) is the same
  on every backend, so moving between clouds is a copy.

## Rejected

- **`gocloud.dev/blob` as the one abstraction.** It pulls every cloud's SDK
  plus its own layer, and hides the conditional-write semantics the locks
  depend on.
- **Hand-written S3 and Azure REST clients, like the GCS one.** SigV4
  signing and the full AWS and Azure credential chains (IRSA, web identity,
  IMDS, managed identity) are security code we would own forever. The
  official SDKs already do this.
- **Runtime changes to every key.** Changing region, listen address, TLS or
  storage root on a running server breaks static stability and region
  binding. A restart is safer.
- **Writing API changes back to the config file.** This makes the file and
  the running state race. Infrastructure as code keeps the file as the
  source, and the API as a temporary override.
- **Per-device or per-path metric labels.** With thousands of sites, they
  give unbounded cardinality.
