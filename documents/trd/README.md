# Technical Requirements Documents

Engineering reference for `backend`, `frontend` and `terraform`. Each document covers one feature: what it must do, how it is built, how it fails, and what is still open. Product counterparts live in [`../prd/`](../prd/README.md) with the same numbers.

## Documents

| # | Document | Covers |
|---|---|---|
| 01 | [Camera and overlay](01-camera-and-overlay.md) | `getUserMedia`, Face Landmarker, Hair Segmenter, canvas compositor, measurements |
| 02 | [Gemma analysis](02-gemma-analysis.md) | `POST /api/analyze`, prompt, JSON validation, catalog check, rate limit |
| 03 | [API, auth, storage](03-api-auth-storage.md) | Layers, `registeredRoutes`, Firebase token guard, Firestore and GCS layout, delete |
| 04 | [Render and saved looks](04-render-and-saved-looks.md) | `POST /api/looks`, render counter, image model, expiry |
| 05 | [Terraform and deploy](05-terraform-and-deploy.md) | One file per GCP service, Cloud Build, nginx proxy, deploy order, destroy |

System diagram and cross-file decisions: [system.md](system.md).

## Template

Every document follows the same eight sections, loosely adapted from [arc42](https://arc42.org):

1. Purpose and scope
2. Requirements (functional and non-functional)
3. Design (diagram and key decisions)
4. Interfaces (endpoints, data, errors)
5. Failure modes and limits
6. Security and privacy
7. Verification
8. Open items

## Conventions

- **Status line.** `as built` means the code does this today, checked against the code. `planned, not built` means the design is agreed and the code is not written; flip the line and re-verify when it lands.
- **Short paragraphs.** Prose paragraphs stay under 300 characters. Detail goes in tables and diagrams.
- **Keep them current.** A change to behavior updates its TRD, its PRD, `AGENTS.md` and `CHANGELOG.md` in the same commit.
- **Audience.** Backend and frontend engineers. No product or business framing.
