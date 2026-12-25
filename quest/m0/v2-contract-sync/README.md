# Sync provider to the settled `/v1` contract and `kixel.ai`

## Goal

Align every resource, data source, validator, test, and endpoint default in
`moq-dev/terraform-provider-moq` with the settled `/v1` HTTP contract and
`kixel.ai` / `kixel.wtf` branding while fixing all audited CRUD state-safety
and drift bugs.

## Plan

Split into three parallel resource-surface quests backed by offline `httptest`
provider tests, followed by a single cutover quest that flips endpoint/env
defaults and acceptance CI to `kixel.wtf` / `kixel.ai` and closes issues
[#8](https://github.com/moq-dev/terraform-provider-moq/issues/8) and
[#10](https://github.com/moq-dev/terraform-provider-moq/issues/10).

## Required

- [Harden CI, linting, Nix dev shell, and dependency hygiene](/quest/m0/ci-dev-inner-loop.md) - pauses push-triggered legacy `moq.wtf` acceptance CI so contract-sync merges do not spam alerts before cutover, and enables `-race` + pinned linters
- [Harden HTTP client retries, Retry-After, and pagination](/quest/m0/client-resilience.md) - provides `Request.Safe`, `503 unavailable`/`409 held` retries, and safe `Idempotency-Key` retries used across the v2 resources
