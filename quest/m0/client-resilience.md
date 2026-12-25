# [S] Harden HTTP client retries, Retry-After, and pagination

## Goal

Eliminate mid-body drop duplicate-creates, `Retry-After` parsing/abort bugs,
missing transient retry codes, unbounded body/pagination loops, and malformed
`endpoint`/`token` inputs in `internal/client` and provider configuration.

## Plan

Decided 2026-12-25 (`quest-plan`, maintainer delegated decisions):

- ✅ Drop `X-Moq-Bookmark` echoing (rejected: implementing read-your-own-writes
  bookmark headers — the settled `/v1` API no longer uses D1 replicas or emits
  `X-Moq-Bookmark`).
- ✅ Raise `Client.maxWait` from `5s` to `30s` (still bounded by request `ctx`)
  so realistic `429 Retry-After` windows succeed under Terraform's default
  `-parallelism=10` instead of failing on attempt 1 (rejected: keeping `5s`,
  which aborts immediately on common 10–30s rate-limit windows).
- ✅ Add an explicit `Safe bool` opt-in on `client.Request` (`safe := r.Safe ||
  r.Method == http.MethodGet || r.Method == http.MethodDelete ||
  r.IdempotencyKey != ""`) rather than blindly treating every `PUT` as safe
  (rejected: blanket `PUT` retries, which would lose one-time secrets on a
  creating `PUT` like `/auth/endpoint` if retried without `Idempotency-Key`,
  and which wouldn't cover read-like `POST` routes like `POST .../private`).
  Idempotent `PUT` updates and read-like `POST` calls set `Safe: true`;
  creating `PUT` calls send `Idempotency-Key`. Also retry `503` with
  `code == "unavailable"` on `PATCH` (transient transaction contention), retry
  `409` with `code == "held"` honoring `Retry-After`, and drop the retired
  `409 idempotency_in_progress` branch.

Implementation:

- **`internal/client/client.go`:**
  - Retry `io.ReadAll(res.Body)` errors on `safe` requests inside `Client.Do`
    with the same `Idempotency-Key` rather than aborting immediately.
  - Bound response reads with `io.LimitReader` (16 MiB cap, returning an
    explicit error if exceeded) instead of unbounded `io.ReadAll`.
  - Update `retryAfter` to parse both `delay-seconds` and RFC 9110 HTTP-date
    (`http.ParseTime`), rejecting `NaN`, `Inf`, negative values, and overflow
    before converting to `time.Duration`.
  - Add `Safe bool` to `Request` so idempotent `PUT`s and read-like `POST`s
    opt into retries explicitly while unkeyed creating `PUT`s never retry
    ambiguously; in `retryable()`, allow `PATCH` retries on `503` when
    `code == "unavailable"`, replace `code == "idempotency_in_progress"` with
    `code == "held"` (honoring `Retry-After`), and allow unquoted visible ASCII
    `Idempotency-Key` values matching `/v1` (`^[!-~]{1,255}$`).
  - Guard `each()` against infinite pagination loops: stop or error on empty
    (`""`) or repeated `nextCursor` values, and add a helper/option so callers
    can bound total pages when needed.
  - Tighten `client.New`: reject `endpoint` URLs with query strings, fragments,
    or userinfo, and reject `token` values containing whitespace or control
    characters (e.g., trailing newlines from `file("token")`).
- **`internal/provider/provider.go`:**
  - Add `ValidateConfig` (or schema validators) so malformed `endpoint` and
    whitespace-containing `token` fail at `terraform validate` instead of at
    first HTTP request.
- **`internal/client/client_test.go`:**
  - Add unit tests for mid-body EOF retry on keyed `POST`/`GET`, oversized body
    rejection, HTTP-date and `NaN`/overflow `Retry-After`, unkeyed `PUT` NOT
    retrying vs `Safe: true` `PUT`/`POST` retrying, `503 unavailable` on
    `PATCH`, `409 held`, repeating-cursor termination, and endpoint/token
    rejection.

Verification: `go test -race -v ./internal/client/...` passes all new and
existing cases; `just ci` passes.
