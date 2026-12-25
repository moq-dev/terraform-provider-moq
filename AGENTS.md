Terraform and OpenTofu provider (`moq-dev/moq`, Plugin Framework Protocol 6) for the Kixel / MoQ Pro `/v1` management API.

# Rules

- The provider is unpublished (pre-1.0): change resource and data-source schemas directly for the best long-term shape rather than keeping legacy shims.
- Match the published `/v1` HTTP contract strictly (unknown JSON and query fields are refused with `400`); never invent endpoints, fields, or enum values.
- Keep `docs/` and `examples/` in sync with schemas via `just docs`.

# Development

- `just check`: build, vet, unit tests, lint.
- `just ci`: checks plus doc-generation drift check (also run by `.githooks/pre-push`).
- `just docs`: format `examples/` and regenerate `docs/`.
- `just acc`: real-API acceptance tests (`TF_ACC=1`); `just sweep` cleans up `tfacc-*` projects.

Quests: before any work, run `quest context` and follow it, or read https://github.com/kixel-ai/quest/blob/main/docs/context.md where `quest` is not installed, unless this session already holds its rules.
