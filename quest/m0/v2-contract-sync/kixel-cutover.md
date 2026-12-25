# [S] Switch provider defaults and acceptance CI to kixel.ai / kixel.wtf

## Goal

Cut provider defaults, dashboard and docs links, error hints, and staging
acceptance CI over to `https://api.kixel.ai/v1` / `https://api.kixel.wtf/v1`,
verify the full Terraform and OpenTofu
acceptance matrix passes against `kixel.wtf`, and close issues #8 and #10.

## Plan

Decided 2026-12-25 (`quest-plan`, maintainer delegated decisions):

- ✅ Default `endpoint` to `https://api.kixel.ai/v1` and link
  `https://kixel.ai` / `https://doc.kixel.ai`.
- ✅ Publish as `kixel-ai/kixel` with the `kixel_*` prefix and `KIXEL_TOKEN` /
  `KIXEL_ENDPOINT`, without `moq` aliases (rejected: keep `moq-dev/moq` /
  `moq_*`). The rename quest this epic requires does that work; this quest only
  flips endpoints, links, and the staging token.

Implementation:

- Update `client.DefaultEndpoint` in `internal/client/client.go` to
  `https://api.kixel.ai/v1` (staging comment `https://api.kixel.wtf/v1`).
- Update `internal/provider/provider.go` schema descriptions and diagnostics to
  reference `kixel_...` organization/project tokens and
  `https://kixel.ai/settings/tokens`.
- Update the `.github/workflows/test.yml` acceptance job: switch to
  `KIXEL_ENDPOINT: https://api.kixel.wtf/v1` and
  `KIXEL_TOKEN: ${{ secrets.KIXEL_WTF_TOKEN }}`, and drop the
  job's `workflow_dispatch`-only condition so it runs on `push` to `main` again
  (and say so in `README.md`).
- Expand `internal/provider/resources_test.go` acceptance tests to cover all
  synced resources (`kixel_project`, `kixel_public_access`, `kixel_session_limits`,
  `kixel_auth_endpoint`, `kixel_signing_key`, `kixel_recording_rule`,
  `kixel_sync_target`, `kixel_webhook`) and data sources (`kixel_project`,
  `kixel_recordings`, `kixel_usage`) against `https://api.kixel.wtf/v1` (`kixel_bucket`
  remains covered by the offline `httptest` suite unless staging S3 credentials
  are provisioned), and run `just acc` locally + confirm green `Tests` CI on
  both Terraform and OpenTofu.
- Update `templates/index.md.tmpl`, `README.md`, `examples/provider/provider.tf`,
  and the remaining "MoQ Pro", `moq.pro`, and `moq.wtf` mentions, and regenerate
  `docs/` with `just docs`.

## Waiting

- moq-dev/moq.pro: production `https://kixel.ai` must serve the dashboard and `https://doc.kixel.ai` the docs before the provider links to them, which happens in Step 2 of its `quest/m2/v2/live-cutover.md`. On 2026-12-25 `https://kixel.ai/settings/tokens` returned 404 (staging `https://kixel.wtf/settings/tokens` returned 200) and `doc.kixel.ai` did not resolve, while `https://api.kixel.ai/v1` already answered. Cleared once `curl -s -o /dev/null -w '%{http_code}\n'` prints 200 for both `https://kixel.ai/settings/tokens` and `https://doc.kixel.ai/quickstart`.

## Required

- [Sync projects and add public access, limits, and auth endpoint](/quest/m0/v2-contract-sync/projects-access-limits.md) - project, public access, session limits, and auth endpoint synced to `/v1`
- [Sync signing keys, sync targets, and webhooks to v2](/quest/m0/v2-contract-sync/keys-sync-webhooks.md) - signing key, sync target, and webhook resources synced to `/v1`
- [Add standalone buckets and sync recording rules, recordings, and usage](/quest/m0/v2-contract-sync/buckets-recordings-usage.md) - bucket, recording rule, recordings, and usage surfaces synced to `/v1`

## Closes

- [#8](https://github.com/moq-dev/terraform-provider-moq/issues/8)
- [#10](https://github.com/moq-dev/terraform-provider-moq/issues/10)
