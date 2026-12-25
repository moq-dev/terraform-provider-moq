# [M] Sync projects and add public access, limits, and auth endpoint

## Goal

Sync `kixel_project` and `data.kixel_project` to the settled `/v1/projects`
contract, add standalone `kixel_public_access`, `kixel_session_limits`, and
`kixel_auth_endpoint` resources, fix `kixel_project` post-write state-corruption
and merge-patch bugs, and add an offline `httptest` provider test suite.

## Plan

Advances [#8](https://github.com/moq-dev/terraform-provider-moq/issues/8)
(closed by [kixel-cutover.md](/quest/m0/v2-contract-sync/kixel-cutover.md)).
Decided 2026-12-25 (`quest-plan`, maintainer delegated decisions):

- ✅ Model `/v1/projects/{pid}/public-access` (`kixel_public_access`) and
  `/v1/projects/{pid}/limits` (`kixel_session_limits`) as dedicated resources
  rather than nested attributes on `kixel_project` (rejected: multi-endpoint
  `kixel_project` CRUD, which causes partial-failure state drift and prevents
  project-scoped tokens from managing public access or limits without
  org-level `write:projects`).
- ✅ Drop `/v1/projects/{pid}/spend-cap` completely from `kixel_project` and
  `data.kixel_project` (spend caps are retired in `/v1`).
- ✅ Drop `Public.V` / `Public.V1()` glob conversion and remove `omitempty`
  from `PublicAccess.{Publish,Subscribe}` so empty sets serialize as `[]`
  rather than omitting the key.

Implementation:

- **`internal/client/types.go`:**
  - Replace `Project` with `{id, name, org, role, createdAt}`; remove
    `SpendCap` and `Public.V` / `V1()`.
  - Add `PublicAccess` (`publish`, `subscribe`, non-`omitempty` slices),
    `SessionLimits` (`token`, `remote` nullable `*int64`), and `AuthEndpoint`
    (`origin`, `timeoutMs`, `previousSecretExpiresAt`, `secret`).
- **`internal/provider/project_resource.go` & `data_sources.go`:**
  - Update `kixel_project` to `id` (`Optional`, `Computed`, `RequiresReplace`,
    4–32 lowercase alphanumeric/inner-hyphen, validator rejecting generated-pid
    shape `p[0-9a-hjkmnp-tv-z]{12}` and reserved slugs), `name` (`Optional`,
    `Computed`, 1–100 trimmed chars, mutable via `PATCH /v1/projects/{pid}`
    with `{name}`), `org` (`Optional`, `Computed`, `RequiresReplace`), `role`
    (`Computed`), and `created_at` (`Computed`). Drop `public`,
    `domain_access`, `domain_role`, `domain`, and `spend_cap_micros`.
  - Validate `ImportState` rejects empty IDs and `/` segments.
  - Fix `Create`/`Update` post-write `read()` handling: never call
    `resp.State.Set` with `Unknown` or null `ID` when `read()` errors or gets
    `404`.
  - Update `data.kixel_project` to drop `GET /spend-cap` and expose
    `id`, `name`, `org`, `role`, `created_at` with `id` `LengthAtLeast(1)`.
- **New resources registered in `internal/provider/provider.go`:**
  - `kixel_public_access` (`GET`/`PUT /v1/projects/{pid}/public-access` with
    `Safe: true`, `Delete` clears with `PUT {publish:[], subscribe:[]}`, import
    by `project_id`, `publish`/`subscribe` sets max 20 canonical prefixes each).
  - `kixel_session_limits` (`GET`/`PATCH /v1/projects/{pid}/limits`, `Delete`
    resets `{token:null, remote:null}`, import by `project_id`, `token`/`remote`
    optional `Int64` in `1..1_000_000`).
  - `kixel_auth_endpoint` (`GET`/`PUT`/`DELETE /v1/projects/{pid}/auth/endpoint`,
    import by `project_id`, `url` HTTPS public-host validator without IP or
    userinfo, optional `timeout_ms` in `100..10_000`, `origin` and
    `previous_secret_expires_at` computed, `secret` `Computed` + `Sensitive`.
    `Create` sends `PUT` with `IdempotencyKey: client.NewIdempotencyKey()` so a
    retry after a mid-body drop replays the one-time `secret`, and fails if the
    response omits `secret`; `Update` sends `PUT` with `Safe: true` and
    preserves `state.Secret`; `Read` removes resource on `404` or
    `origin == null` with normalized origin drift handling).
- **Offline tests (`internal/provider/mock_test.go`):**
  - Build a reusable `httptest.NewServer` + `terraform-plugin-testing` harness
    testing `kixel_project`, `data.kixel_project`, `kixel_public_access` (including
    clearing `publish` while keeping `subscribe`), `kixel_session_limits`, and
    `kixel_auth_endpoint` across CRUD, import, validation errors, `404`, `409`,
    `503`, and post-write read failure.
  - Update `TestAccProject` in `internal/provider/resources_test.go`, update
    affected `examples/`, and regenerate `docs/`.

Verification: `just ci` passes with offline mock tests exercising all 4
resources and `data.kixel_project`.
