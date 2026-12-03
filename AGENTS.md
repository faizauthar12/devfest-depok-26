# AGENTS.md

Hairstyle try-on workshop. Svelte frontend, Go backend, Terraform, all on GCP. Design lives in `documents/`; `master` is documents plus scaffold, `final` is the product.

## Backend rules (from `thispatchable` and the telemetry backend)

- Layers: `api` calls `services`; `services` call `repositories` and `utils`. Lower layers never import upper ones.
- Service discipline: `NewXService` returns `IXService`; the struct is unexported. Each repository is its own constructor parameter named `<collection>Repository`. A service that needs transactions takes `repositories.ITransactionRunner` as `tx`.
- Models: one file per collection in `internal/models/`. DTOs go in `internal/requests` and `internal/responses`.
- Errors: `apperr.NewError(code, msg, origin)`; the HTTP status is the code's leading digits. Success is `responses.Response[T]`, failure is `responses.ErrorResponse`.
- Routes live in `registeredRoutes` with an explicit auth class; extend the routing test. Add swagger annotations and run `go generate ./cmd`.
- Scope every read and write by the verified `uid`. A query without it is a leak.
- Multi-document writes go through `Transact`. Pass `context.Context` through every layer.
- Logging is `log/slog`. Never log tokens, API keys or image bytes.
- Comments only on top of an implementation, never on interface methods.
- Verification: `go vet ./...` and `go test ./...`. Format only files you touch.

## Frontend rules

- Package manager is bun. Follow `frontend/AGENTS.md`: use the Svelte MCP and run `svelte-autofixer` on every component. Run `bun run check`.

## Terraform rules (from `thipostable/terraform`)

- One file per GCP service; no `main.tf`, no modules. Names use `_`; the resource type is not repeated in the name.
- Variables have `description`, `type`, `default`, `validation` in that order. Booleans are positive: `enable_x`.
- Every resource has a `#` comment: why it exists and which code depends on it.
- No secrets in tfvars or state. Do not `apply` or `push` unless asked.

## Documents and changelog

- Document integrity: change an endpoint, quota or pipeline, and update the matching TRD and PRD in the same commit. Paragraphs stay under 300 characters.
- Changelog: add an entry to `CHANGELOG.md` in the same commit when another engineer must notice a change. Newest first under `## YYYY-MM-DD HH:MM (GMT+7)`. Keep a Changelog types, `**Breaking:**` inside its type, `Area:` prefix, each paragraph under 300 characters.
- Commits: Conventional Commits, subject line only.
- Ponytail: build the smallest complete change; no wrappers, config or helpers nobody needs.
