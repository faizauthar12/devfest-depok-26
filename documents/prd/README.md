# Product Requirements Documents

A PRD says what we are building, for whom, and how we will know it worked. It stays free of implementation. How it is built lives in the TRD (`../trd/`). Same numbering: PRD-NN pairs with TRD-NN.

## Documents

| # | PRD | TRD | Feature |
|---|---|---|---|
| 01 | [Try-on filter](01-tryon-filter.md) | [TRD-01](../trd/01-camera-and-overlay.md) | A live hairstyle on your own head in the camera |
| 02 | [Style matching](02-style-matching.md) | [TRD-02](../trd/02-gemma-analysis.md) | Gemma reads the face and ranks catalog styles |
| 03 | [Account and privacy](03-account-privacy.md) | [TRD-03](../trd/03-api-auth-storage.md) | Google sign-in, consent, 7 day expiry, delete |
| 04 | [Saved looks and render](04-saved-looks-render.md) | [TRD-04](../trd/04-render-and-saved-looks.md) | Save a look, one realistic render, 5 per user, 300 a day |
| 05 | [Workshop and self-deploy](05-workshop-self-deploy.md) | [TRD-05](../trd/05-terraform-and-deploy.md) | The 60 minute session; every attendee deploys their own stack |

## Adding a document

1. Write `NN-short-feature-name.md` with the next free number, using the sections below.
2. Fill the header block, then every section. Write "None" instead of deleting a section.
3. Add a row to the table above.
4. Once approved, write the TRD and link both to each other.

## Template

1. Overview: what this is and who it is for
2. Problem: what hurts today, with numbers when you have them
3. Goals and non-goals, as a table; every non-goal is a Won't
4. Users: who, what they do, what they need
5. Current and expected behavior, with the user journeys
6. User stories
7. Requirements: functional `FR-n` and non-functional `NFR-n`, each with a priority (Must, Should, Could, Won't) and an acceptance criterion
8. Constraints and assumptions
9. Success metrics: today, target, how measured
10. Scope and delivery
11. Decisions: what was chosen, why, what was rejected
12. Open questions and assumptions, each with who decides

## Conventions

- **Header.** `Status: draft | approved | in build | shipped · Last updated`, then `Owner`, `Source` and `Related`.
- **Short paragraphs.** Under 300 characters; tables for detail.
- **Plain words.** Say what happens and who does it. Name the screen, button or status exactly as it appears.
- **Requirement IDs.** FR-n and NFR-n are permanent, never renumbered. The TRD cites them.
- **Priority.** Priorities nobody confirmed are marked "proposed".
- **Open questions.** Every question names who decides it.
- **No customer data.** No real emails, names or screenshots of faces. Describe the screen in words.
- **Same commit.** A behavior change updates the PRD, the TRD, `AGENTS.md` and `CHANGELOG.md` together.
