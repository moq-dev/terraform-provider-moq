# Build, vet, unit tests, and lint.
check:
	go build ./...
	go vet ./...
	go test ./...
	go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@latest run

# Run what CI runs: the checks, then docs/ regenerated, which must match what is committed.
# Go and Terraform come from PATH when present, as on CI, and otherwise from nixpkgs, where
# Terraform is unfree; OpenTofu cannot stand in, as tfplugindocs needs registry.terraform.io.
ci:
	@if command -v go >/dev/null && command -v terraform >/dev/null; then {{ just_executable() }} _ci; else NIXPKGS_ALLOW_UNFREE=1 nix shell --impure nixpkgs#go nixpkgs#terraform -c {{ just_executable() }} _ci; fi

_ci: check docs
	@test -z "$(git status --porcelain --untracked-files=all -- docs examples)" || { git status --short --untracked-files=all -- docs examples; echo "Commit the regenerated docs/ and examples/."; exit 1; }

# Regenerate docs/ from the schema, templates/, and examples/.
docs:
	cd tools && go generate ./...

# Acceptance tests: create and destroy real projects on MOQ_ENDPOINT.
acc *args:
	TF_ACC=1 go test -v -timeout 15m ./internal/provider/ {{ args }}

# Delete tfacc-* projects a failed acceptance run left behind.
sweep:
	go test -v ./internal/provider/ -sweep=all -sweep-run=moq_project

# Install the provider into GOBIN for dev_overrides.
install:
	go install .
