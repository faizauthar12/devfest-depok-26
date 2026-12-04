# Changelog

Newest first. Format follows Keep a Changelog; see `AGENTS.md`.

## 2026-12-04 23:50 (GMT+7)

### Fixed

- Deploy: the web image served the stock nginx page at `/`. It now serves the app.
- Deploy: the model files returned 403, so the camera could not start. Check both after every web build.
- Deploy: `deploy-web` failed without `--service-account`. It now uses the runtime account.
- Frontend: no face now reads "Face not found", as PRD-01 requires.

### Changed

- Docs: all TRDs and PRDs now say what was built, deployed and run. No API key and no `secrets.sh` remain.

### Added

- Deploy: `scripts/smoke.py` runs 11 API steps against a deployed stack with a real token.

## 2026-12-04 22:30 (GMT+7)

### Added

- Backend: Go API with analyze, looks, render and a token guard on every user route. Analysis runs on Gemma with Flash-Lite as fallback.
- Frontend: live try-on with MediaPipe tracking, twelve style layers, saved looks and render.
- Deploy: Terraform, two Dockerfiles and `cloudbuild.yaml`. Applied to `faiz-devfest-depok-26`.

## 2026-12-04 12:00 (GMT+7)

### Added

- Docs: PRD-01 to 05 and TRD-01 to 05 for the hairstyle try-on workshop. Planned, not built.
