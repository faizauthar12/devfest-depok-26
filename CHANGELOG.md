# Changelog

Newest first. Format follows Keep a Changelog; see `AGENTS.md`.

## 2026-12-05 00:45 (GMT+7)

### Changed

- **Breaking:** Frontend: the live hair overlay, Hide my hair and Save look are gone. One button, "Try <style> on me", generates a real photo of you with that haircut and shows before and after.
- Backend: each catalog style has a `description` used in the render prompt. `anchors` is removed from `GET /api/catalog`.
- Deploy: the web image no longer ships the hair segmenter or style SVGs.

## 2026-12-05 00:20 (GMT+7)

### Changed

- Frontend: the hair overlay sits higher and wider, and stops at the brow line. It is still a flat shape, not a photo.
- Frontend: Render realistic now shows the result on the page.
- Backend: the default image model is `gemini-3.1-flash-lite-image`, 3 to 5 s per render.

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
