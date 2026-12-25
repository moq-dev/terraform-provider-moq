# [S] Switch provider defaults and acceptance CI to kixel.ai / kixel.wtf

## Goal

Cut provider defaults, environment variables, error hints, and staging
acceptance CI over to `https://api.kixel.ai/v1` / `https://api.kixel.wtf/v1`
and `KIXEL_TOKEN` / `KIXEL_ENDPOINT`, verify the full Terraform and OpenTofu
acceptance matrix passes against `kixel.wtf`, and close issues #8 and #10.

## Plan

Decided 2026-12-25 (`quest-plan`, maintainer delegated decisions):

- ✅ Switch cleanly to `KIXEL_TOKEN` and `KIXEL_ENDPOINT` without keeping
  `MOQ_TOKEN` / `MOQ_ENDPOINT` fallback shims (rejected: dual-env-var shims —
  the provider has not published its first registry release yet).
- ✅ Keep the Terraform/OpenTofu provider address `moq-dev/moq` (`moq_*`
  resource prefix) while defaulting `endpoint` to `https://api.kixel.ai/v1` and
  linking `https://kixel.ai` / `https://doc.kixel.ai`.

Implementation:

- Update `client.DefaultEndpoint` in `internal/client/client.go` to
  `https://api.kixel.ai/v1` (staging comment `https://api.kixel.wtf/v1`).
- Update `internal/provider/provider.go` to read `KIXEL_TOKEN` and
  `KIXEL_ENDPOINT`, referencing `kixel_...` organization/project tokens and
  `https://kixel.ai/settings/tokens` in schema descriptions and diagnostics.
- Update `internal/provider/provider_test.go` (`preCheck`, sweeper) and
  `.github/workflows/test.yml` acceptance job (`KIXEL_ENDPOINT:
  https://api.kixel.wtf/v1`, `KIXEL_TOKEN: ${{ secrets.KIXEL_WTF_TOKEN }}`).
- Expand `internal/provider/resources_test.go` acceptance tests to cover all
  synced resources (`moq_project`, `moq_public_access`, `moq_session_limits`,
  `moq_auth_endpoint`, `moq_signing_key`, `moq_recording_rule`,
  `moq_sync_target`, `moq_webhook`) and data sources (`moq_project`,
  `moq_recordings`, `moq_usage`) against `https://api.kixel.wtf/v1` (`moq_bucket`
  remains covered by the offline `httptest` suite unless staging S3 credentials
  are provisioned), and run `just acc` locally + confirm green `Tests` CI on
  both Terraform and OpenTofu.
- Update `templates/index.md.tmpl`, `README.md`, `examples/provider/provider.tf`,
  and regenerate `docs/` with `just docs`.

## Waiting

- Maintainer (action): create a dedicated staging Organization API token (`kixel_...` with `write:projects`) on `https://kixel.wtf` and store it as `KIXEL_WTF_TOKEN` in the `acceptance` GitHub Actions environment of `moq-dev/terraform-provider-moq`. Verify with `gh api repos/moq-dev/terraform-provider-moq/environments/acceptance/secrets --jq '.secrets[].name'` containing `KIXEL_WTF_TOKEN`.

## Required

- [Harden HTTP client retries, Retry-After, and pagination](/quest/m0/client-resilience.md) - relies on `PUT` safety, `503 unavailable` / `409 held` retries, and `endpoint`/`token` validation
- [Sync projects and add public access, limits, and auth endpoint](/quest/m0/v2-contract-sync/projects-access-limits.md) - project, public access, session limits, and auth endpoint synced to `/v1`
- [Sync signing keys, sync targets, and webhooks to v2](/quest/m0/v2-contract-sync/keys-sync-webhooks.md) - signing key, sync target, and webhook resources synced to `/v1`
- [Add standalone buckets and sync recording rules, recordings, and usage](/quest/m0/v2-contract-sync/buckets-recordings-usage.md) - bucket, recording rule, recordings, and usage surfaces synced to `/v1`

## Closes

- [#8](https://github.com/moq-dev/terraform-provider-moq/issues/8)
- [#10](https://github.com/moq-dev/terraform-provider-moq/issues/10)
