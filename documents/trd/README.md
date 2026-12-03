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

## Adding a document

1. Write `NN-short-feature-name.md` with the next free number, using the sections below.
2. Fill the header: `Status` (proposed, built on branch, deployed), `Last verified` date, `Code`, `Source` (the PRD).
3. Fill every required section; sections 1 and 3 to 9 are required.
4. Add a row to the table above.

## Template

Every document follows the same sections, loosely adapted from [arc42](https://arc42.org):

1. Purpose and scope, including what is out of scope
2. How it works today, or "None" for a new feature
3. Requirements: `F1..` and `N1..` as a table, each mapped to a PRD id
4. Design: a mermaid diagram, then the key decisions with the rejected alternative
5. Interfaces: endpoints, data, errors
6. Failure modes and limits
7. Security and privacy
8. Verification: state what ran and what did not
9. Open items, each with who decides
10. Appendix, only when needed

## Conventions

- **Status line.** `proposed` until code lands. `built on branch final` or `deployed` after, with the date and commit it was checked against. Flip it in the same commit as the code.
- **Short paragraphs.** Prose paragraphs stay under 300 characters. Detail goes in tables and diagrams.
- **Evidence.** Cite code paths or commands. Never claim a test passes without running it.
- **Fake data.** Examples use fake emails and ids. No credentials, tokens or faces.
- **Keep them current.** A change to behavior updates its TRD, its PRD, `AGENTS.md` and `CHANGELOG.md` in the same commit.
- **Audience.** Backend and frontend engineers. No product or business framing.
