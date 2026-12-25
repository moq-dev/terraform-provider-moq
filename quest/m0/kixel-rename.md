# [S] Move the repository and provider to kixel-ai/kixel

## Goal

Before any contract-sync work or registry release, the repository is
`kixel-ai/terraform-provider-kixel`, and its provider is `kixel-ai/kixel` with
`kixel_*` resources and data sources and `KIXEL_*` environment variables, with
no `moq` aliases.

## Plan

Decided 2026-12-25 (`quest-import`, maintainer picks):

- ✅ Rename the repository, provider address, resource prefix, and environment
  variables here, ahead of the contract sync (rejected: fold the rename into
  the kixel.ai cutover quest; rename under `moq-dev/kixel`; close #18 and keep
  `moq-dev/moq`). This reverses the `moq-dev/moq` / `moq_*` decision in
  [PR #19](https://github.com/moq-dev/terraform-provider-moq/pull/19).
- ✅ An agent may transfer and rename the repository on GitHub, then verify
  environments, secrets, rulesets, and `repo-settings` (rejected: keep the
  transfer as a `Maintainer (action):` wait).

**Step 1: GitHub transfer and rename.** Do this first, so the provider PR
merges into the renamed repository.

- Before the transfer, record the current settings to compare against:
  environments and their deployment branch/tag policies, secret names, and
  rulesets with their bypass actors.
- Transfer and rename in one operation: `gh api -X POST
  repos/moq-dev/terraform-provider-moq/transfer -f new_owner=kixel-ai -f
  new_name=terraform-provider-kixel`. It completes asynchronously. Never create
  a new `moq-dev/terraform-provider-moq`, which would break GitHub's redirect.
- Point this clone's `origin` at the new URL.
- Verify against the record, restoring whatever did not carry over:
  - `acceptance` environment: `MOQ_WTF_TOKEN` and `KIXEL_WTF_TOKEN`, deployable
    only from `main`.
  - `release` environment: `GPG_PRIVATE_KEY` and `PASSPHRASE`, deployable only
    from `v*` tags.
  - `ALERT_TOKEN` and `DISCORD_WEBHOOK` now come from `kixel-ai`'s organization
    secrets: `gh api
    repos/kixel-ai/terraform-provider-kixel/actions/organization-secrets`.
  - Rulesets `Pull request`, `Queue candidate`, and `Release tags`, with
    `moq-bot` (app `1039466`) still a bypass actor on the first two.
  - `repo-settings check --org kixel-ai` reports no drift for the repository.
- If a secret is lost and has no copy in `bws`, stop and add a `Maintainer
  (action):` wait naming it.

**Step 2: provider rename, in one PR.**

- Go: module path `github.com/kixel-ai/terraform-provider-kixel` (`go.mod:1`)
  and every import; provider address `registry.terraform.io/kixel-ai/kixel`
  (`main.go:22`); `TypeName: "kixel"` (`internal/provider/provider.go:35`), from
  which every resource and data source derives its name through
  `req.ProviderTypeName`; the `moqProvider` type, the "moq provider" diagnostic,
  and the `terraform-provider-moq/` user agents (`provider.go:84`,
  `provider_test.go:54`); the test factory key (`provider_test.go:24`); and
  `tfplugindocs --provider-name kixel` (`tools/tools.go:12`).
- Environment variables: `KIXEL_TOKEN` and `KIXEL_ENDPOINT` replace `MOQ_TOKEN`
  and `MOQ_ENDPOINT` in `provider.go` (reads, schema descriptions, and
  diagnostics), `provider_test.go` (`preCheck` and the sweeper), and
  `.github/workflows/test.yml`, with no fallback to the old names.
- Leave endpoints and URLs to the kixel.ai cutover quest:
  `client.DefaultEndpoint` stays `https://api.moq.pro/v1`
  (`internal/client/client.go:22-23`), as do the `moq.pro` dashboard and docs
  links and the `moqpro_` token prefix. Acceptance CI keeps
  `https://api.moq.wtf/v1` as `KIXEL_ENDPOINT` and passes
  `${{ secrets.MOQ_WTF_TOKEN }}` as `KIXEL_TOKEN`.
- Sweepers: rename the `moq_project` sweeper and both `-sweep-run=moq_project`
  callers (`justfile`, `.github/workflows/test.yml`) together, since a filter
  that matches no sweeper deletes nothing.
- Release: set `project_name: terraform-provider-kixel` in `.goreleaser.yml`
  instead of leaving it inferred, since the registries require that archive
  prefix.
- Docs and examples: `git mv` each `examples/{resources,data-sources}/moq_*`
  directory to `kixel_*` (`tfplugindocs` finds examples by that name), update
  their HCL and import commands, `examples/provider/`, `examples/quickstart/`,
  `templates/index.md.tmpl`, `README.md` (including the `dev_overrides`
  address), `AGENTS.md`, `justfile`, and `.gitignore`, then run `just docs`.
- Quests: point the remaining `moq-dev/terraform-provider-moq` links under
  `quest/`, `## Closes` included, at the new repository.

`git grep -il moq -- ':!quest'` listed 46 files on 2026-12-25: review each. The
other `m0` quests can run in parallel, so recheck the grep after merging the
base in case one landed new `moq` names.

Publishing is out of scope: registering the GPG key and the provider under the
`kixel-ai` namespace on the Terraform and OpenTofu registries happens at the
first release and does not block this quest.

Verification:

- `just ci` passes with zero doc drift, and `go test ./...` passes.
- `goreleaser release --snapshot --clean --skip=sign` names its archives
  `terraform-provider-kixel_*`.
- `git grep -i moq -- ':!quest'` leaves only the `moq.pro` / `moq.wtf` URLs, the
  "MoQ Pro" product name, the `moqpro_` token prefix, and the `MOQ_WTF_TOKEN`
  secret, all owned by the kixel.ai cutover quest.
- After merge, the `Tests` workflow's `build` and `generate` jobs pass on
  `main` in the new repository. The dispatch-only acceptance job still fails
  until the contract sync lands.

## Closes

- [#18](https://github.com/moq-dev/terraform-provider-moq/issues/18)

## Related

- [Harden CI, linting, Nix dev shell, and dependency hygiene](/quest/m0/ci-dev-inner-loop.md) - edits the same sweeper, `justfile`, and workflow
- [Harden HTTP client retries, Retry-After, and pagination](/quest/m0/client-resilience.md) - edits the same client package
