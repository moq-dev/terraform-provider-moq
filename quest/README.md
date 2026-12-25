# Quests

## Goal

Ship a reliable, misuse-proof first Terraform and OpenTofu registry release of
`moq-dev/moq` synced with the settled `/v1` API contract and `kixel.ai`
branding, backed by fast offline provider tests and drift-proof docs.

## Plan

- `m0`: CI/dev inner-loop hardening, HTTP client resilience, and the full `/v1`
  contract + `kixel.ai` cutover (with CRUD state-safety fixes and offline mock
  acceptance tests).
- `m1`: Cold-start LLM docs, schema-generated `llms.txt`, and validated Registry
  guides and examples ahead of first publish.
