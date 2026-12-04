# AGENTS.md

Hairstyle try-on workshop. Svelte frontend, Go backend, Terraform, all on GCP. Design lives in `documents/`. `master` is documents plus scaffold; `final` is the product.

## Backend rules

- Layering: `api` calls `services`; `services` call `repositories` and `utils`. Lower layers never import upper ones.
- Service discipline: `NewXService` returns `IXService`; the struct is unexported. Each repository is its own constructor parameter named `<collection>Repository`.
  A service that needs transactions takes `repositories.ITransactionRunner` as `tx`.
- Models: one file per collection in `internal/models/`. DTOs go in `internal/requests` and `internal/responses`.
- Errors: `apperr.NewError(code, msg, origin)`; the HTTP status is the code's leading digits. A repository maps `ErrNoRows` to `ErrNotFound`. Never return a raw driver error. 5xx bodies read "Something Went Wrong".
- Success bodies are flat JSON through `RespondOK`; lists use a paginated response. No `{message, data}` envelope.
- Log at the boundary that decides the response (`RespondError`), not at every layer. Use `log/slog`. Never log tokens, API keys or image bytes.
- Routes live in `registeredRoutes` with an explicit auth class (`authPublic`, `authUser`). Extend the routing test. Add swagger annotations and run `go generate ./cmd`.
- Scope every read and write by the verified `uid`. A query without it leaks across users.
- Multi-document writes go through `Transact`. Rows that gate a decision are read inside the transaction. Pass `context.Context` through every layer.
- Best effort work (none planned today) runs after the commit and never rolls it back.
- Go style: `int64`, not `int`, for struct fields; order fields largest first; flat functions with no nested switches. Comments go on top of an implementation, never on an interface method.
- Check library and API usage with Context7 before relying on memory.
- Verification: `go vet ./...`, `go test ./...`, and keep `internal/services` and `internal/repositories` at 100% statement coverage (`go test ./internal/services ./internal/repositories -cover`). Run `mockery` when an interface changes. Format only files you touch.
- Ponytail: build the smallest complete change; no wrappers, config or helpers nobody needs.

## Frontend rules

- Package manager is bun. Follow `frontend/AGENTS.md`: use the Svelte MCP and run `svelte-autofixer` on every component. Run `bun run check` and `bun run test:unit`.

## Deploy checks

- Check the page title at `/`, `mediapipe/face_landmarker.task` (3,758,596 bytes), and `/api/catalog` after every web build. Run `scripts/smoke.py` after every API build. Read the body and the size, not only the status.
- The web image is built on Cloud Build with no BuildKit. Do not use `ADD --chmod`; run `chmod -R a+rX` after the copy.

## Terraform rules

- One file per GCP service; no `main.tf`, no modules. Names use `_`; values humans see use `-`. The resource type is not repeated in the name.
- Variables have `description`, `type`, `default`, `validation` in that order. Booleans are positive (`enable_x`), with `count = var.enable_x ? 1 : 0`.
- Every resource has a `#` comment: why it exists and which code depends on it.
- No secrets in tfvars or state. `*.tfvars` is gitignored; un-ignore each env file with `!<env>.tfvars`.
- State is local; see TRD-05 for the upgrade to a GCS backend.
- Run `terraform fmt -check -recursive && terraform validate`. Do not `apply` unless asked.

## Documents and changelog

- Before writing a PRD or TRD, read `documents/templates/README.md` and `AGENT-GUIDE.md`, then copy the template.
- Document integrity: change an endpoint, quota, status rule or deploy step, and update the matching TRD and PRD in the same commit. Paragraphs stay under 300 characters.
- Changelog: add an entry to `CHANGELOG.md` in the same commit when another engineer must notice a change. Newest first under `## YYYY-MM-DD HH:MM (GMT+7)`. Keep a Changelog types, `**Breaking:**` inside its type, `Area:` prefix, each paragraph under 300 characters. Skip internal refactors.

## Git workflow

- Check `git status --short` before edits and before reporting. Preserve unrelated changes; the user edits files by hand.
- Do not commit or push unless asked. One commit per concern. Message `prefix: text`, under 100 characters, prefixes `feat`, `fix`, `refactor`, `test`, `docs`, `chore`, `ci`. No Co-authored-by trailer.
- `.secrets.md` holds real keys and is git-ignored. Never print, copy into documents, or commit it. Read values from it only to set env vars or Secret Manager.
- Keep `.DS_Store`, `.idea/`, `.claude/settings.local.json` and `.env` files out of commits.
