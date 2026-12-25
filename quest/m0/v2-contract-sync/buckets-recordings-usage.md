# [M] Add standalone buckets and sync recording rules, recordings, and usage

## Goal

Add the standalone `kixel_bucket` resource with in-place credential rotation,
sync `kixel_recording_rule`, `data.kixel_recordings`, and `data.kixel_usage` to the
settled `/v1` contract, eliminate the `bucket` + `retention_days` apply crash
and non-empty rule delete trap, and add offline `httptest` provider tests.

## Plan

Advances [#8](https://github.com/moq-dev/terraform-provider-moq/issues/8)
(closed by [kixel-cutover.md](/quest/m0/v2-contract-sync/kixel-cutover.md)).
Decided 2026-12-25 (`quest-plan`, maintainer delegated decisions):

- ✅ Expose `/v1/projects/{pid}/buckets` as a first-class `kixel_bucket` resource
  (referencing `kixel_bucket.x.id` from `kixel_recording_rule.bucket_id`) rather
  than keeping an inline `bucket` block (rejected: inline bucket block, which
  the settled `/v1` recording-rule API removed and which forced destructive
  rule replacement on S3 key rotation).
- ✅ Rotate `kixel_bucket` credentials in place via
  `PUT /v1/projects/{pid}/buckets/{id}/credentials` (standard `Sensitive: true`
  attributes, no `RequiresReplace`) so rotating S3 keys never replaces buckets
  or rules.
- ✅ Add opt-in `force_destroy` (default `false`) on `kixel_recording_rule` to
  call `DELETE /v1/projects/{pid}/recordings?rule={id}` before deleting the
  rule, and otherwise surface a clear diagnostic on `409 invalid_state`
  explaining how to remove recordings first (rejected: silently deleting
  customer recordings on destroy, or leaving users trapped by `409` with no
  Terraform escape hatch).

Implementation:

- **New `kixel_bucket` resource (`internal/provider/bucket_resource.go`, registered in `provider.go`):**
  - CRUD + `ImportState` (`project_id/id`) against
    `/v1/projects/{pid}/buckets` (`POST`, `GET /{id}`, `PATCH /{id}`,
    `DELETE /{id}`, `PUT /{id}/credentials` with `Safe: true`).
  - Attributes: `project_id` (`RequiresReplace`), `id`, `endpoint` (HTTPS
    public-host URL without path/userinfo, max 2000), `bucket` (3–63
    `^[a-z0-9.-]+$`), `region` (optional/computed `""`, max 64
    `^[A-Za-z0-9_-]*$`), `prefix` (optional/computed `""`, canonical trailing
    `/` handling or validator preventing slash-normalization diffs), `readable`
    (bool, default `false`), `access_key_id` & `secret_access_key` (required,
    sensitive, 1–256 visible ASCII, updated in place via `PUT .../credentials`),
    `credentials_updated_at`, `created_at`, `updated_at`.
  - On partial failure in `Update` (e.g., `PATCH` succeeds and `PUT
    .../credentials` fails), persist the refreshed bucket state before
    returning the error so state stays accurate.
- **`internal/provider/recording_rule_resource.go` & `internal/client/types.go`:**
  - Update schema to `project_id` (`RequiresReplace`), `id`, `prefix`
    (optional/computed canonical string, default `""`, `RequiresReplace`),
    `format` (`archive` | `hls`, default `archive`), `bucket_id` (optional),
    `retention_days` (optional/computed `*int64`: `1|7|30|90|180|365` default
    `7` for managed `archive`; `1..3650` or `null` for `bucket_id` `hls`),
    `transcribe` (bool, default `false`), `enabled` (bool, default `true`),
    `force_destroy` (bool, default `false`), `refusal` (computed nested
    `{reason, by, since}` or null), `created_at`, `updated_at`. Drop `patterns`,
    `label`, inline `bucket`, `vod_enabled`, `upload_refusal`.
  - Add `ValidateConfig` enforcing `bucket_id != null` requires `format == "hls"`,
    `bucket_id == null` requires `format == "archive"`, and `retention_days`
    bounds per format (fixing the default-7 inconsistent-apply crash).
  - Switch `Read` from `client.Find` to `GET /v1/projects/{pid}/recording/rules/{id}`
    and always refresh `prefix` from the API (fixing silent drift).
  - In `Delete`: when `force_destroy = true`, call
    `DELETE /v1/projects/{pid}/recordings?rule={id}` first; then call
    `DELETE /v1/projects/{pid}/recording/rules/{id}` directly (no prior
    disable PATCH), turning `409 invalid_state` into an actionable error naming
    `force_destroy`.
- **`internal/provider/data_sources.go` & `internal/client/types.go`:**
  - Sync `data.kixel_recordings` to `GET /v1/projects/{pid}/recordings` with
    optional `rule_id` filter; expose `id`, `path`, `format`, `status`
    (`live`/`ended`), `rule_id`, `bucket_id`, `object_prefix`, `duration_ms`
    (nullable `Int64`), `storage_bytes` (`Int64`), `transcript_status`,
    `started_at`, `ended_at`, `expires_at`.
  - Sync `data.kixel_usage` to `GET /v1/projects/{pid}/usage` with `granularity`
    (`hour` | `day` | `month`), `from`/`to` (RFC 3339 validator + `from < to`
    cross-check), optional `meter` and `tier` filters, and long-format `items`
    (`start`, `project`, `meter`, `tier`, `quantity` string, `cost_micros`
    `Int64`).
- **Tests, examples, docs:**
  - Add offline `httptest` provider tests for `kixel_bucket` (including in-place
    credential rotation and partial-update state safety), `kixel_recording_rule`
    (managed `archive` vs BYOB `hls` validation, `retention_days` nullability,
    `force_destroy`, `409` delete refusal), `data.kixel_recordings`, and
    `data.kixel_usage` (RFC 3339 & `from < to` validation).
  - Update `TestAccRecordingRule`, affected `examples/`, and regenerate `docs/`.

Verification: `just ci` passes with offline mock tests covering `kixel_bucket`,
`kixel_recording_rule`, `data.kixel_recordings`, and `data.kixel_usage`.
