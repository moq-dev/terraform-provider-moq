# Sync provider to the settled `/v1` contract and `kixel.ai`

## Goal

Align every resource, data source, validator, test, and endpoint default in
`kixel-ai/terraform-provider-kixel` with the settled `/v1` HTTP contract and
`kixel.ai` / `kixel.wtf` branding while fixing all audited CRUD state-safety
and drift bugs.

## Plan

Split into three parallel resource-surface quests backed by offline `httptest`
provider tests, followed by a single cutover quest that flips endpoint
defaults and acceptance CI to `kixel.wtf` / `kixel.ai` and closes issues
[#8](https://github.com/moq-dev/terraform-provider-moq/issues/8) and
[#10](https://github.com/moq-dev/terraform-provider-moq/issues/10).

## Required

- [Move the repository and provider to kixel-ai/kixel](/quest/m0/kixel-rename.md) - settles the module path, `kixel_*` names, and `KIXEL_*` variables every sync quest edits
- [Harden CI, linting, Nix dev shell, and dependency hygiene](/quest/m0/ci-dev-inner-loop.md) - enables `-race` + pinned linters
- [Harden HTTP client retries, Retry-After, and pagination](/quest/m0/client-resilience.md) - provides `Request.Safe`, `503 unavailable`/`409 held` retries, and safe `Idempotency-Key` retries used across the v2 resources
