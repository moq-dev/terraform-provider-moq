# [S] Harden CI, linting, Nix dev shell, and dependency hygiene

## Goal

Make `just check`, `just ci`, and GitHub Actions fast, deterministic,
race-checked, and low-churn so every subsequent PR lands cleanly on reproducible
tooling.

## Plan

Decided 2026-12-25 (`quest-plan`, maintainer delegated decisions):

- ✅ Pin `golangci-lint` in `tools/go.mod` (and `.github/workflows/test.yml`)
  instead of `go run ...@latest` / `version: latest` (rejected: unpinned
  `@latest`, which hits the network and breaks offline/reproducible checks).
- ✅ Add `flake.nix` matching `.githooks/pre-push` instead of keeping
  `nix shell --impure` in `justfile` (rejected: impure unpinned `nixpkgs`).
- ✅ Keep `tools/go.mod` separate from root `go.mod` so doc/lint dependencies
  stay out of the provider's module graph (rejected: merging into root `go.mod`).

Implementation:

- **`justfile` & `flake.nix`:**
  - Add a pinned `flake.nix` (`go`, `terraform`, `just`) so `.githooks/pre-push`
    uses `nix develop --command just ci` reproducibly; simplify `justfile`'s
    `ci` fallback accordingly.
  - Run `go test -race ./...` in `just check` and `.github/workflows/test.yml`.
  - Pin `golangci-lint` in `tools/go.mod` + `tools/tools.go` (or a Go `tool`
    directive in `tools/go.mod`) and invoke it from `just check` and CI with a
    matching pinned version.
  - Run `check` before `_committed` in `just _ci` (or check clean `docs/` &
    `examples/` only before `docs` regeneration) so developers can run `just
    check` without stashing doc edits first.
- **`.golangci.yml` & `.github/workflows/test.yml`:**
  - Enable `govet`, `bodyclose`, and `errorlint` in `.golangci.yml` (currently
    `default: none` skips `govet` in CI, and `test.yml` omits `go vet ./...`).
  - Pass `cache-dependency-path` covering both `go.sum` and `tools/go.sum` in
    the `generate` job, and pin `terraform_version` in `generate` to match
    `acceptance`.
  - Gate the `acceptance` job in `.github/workflows/test.yml` to
    `workflow_dispatch` while the `/v1` contract sync is in flight (main's
    `moq.wtf` acceptance run is already failing and firing `alert.yml` on every
    push); [kixel-cutover.md](/quest/m0/v2-contract-sync/kixel-cutover.md)
    re-enables push-triggered acceptance against `https://api.kixel.wtf/v1`.
- **Sweeper & Dependabot:**
  - Update the `moq_project` sweeper in `internal/provider/provider_test.go` to
    match `tfacc-` on either `p.ID` or `p.Name` so unnamed or slug-ID test
    projects are never leaked.
  - Add `groups:` rules in `.github/dependabot.yml` (grouping Go minor/patch
    bumps and GitHub Actions updates) and fold in the current open indirect Go
    dependency updates (`golang.org/x/crypto`, `golang.org/x/net`, `grpc`).

Verification: `just ci` passes cleanly with `-race` and pinned linters;
`git status` clean after doc regeneration.
