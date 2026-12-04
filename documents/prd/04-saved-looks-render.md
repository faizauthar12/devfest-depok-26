# PRD-04: Saved looks and realistic render

Status: in build · Last updated: 2026-12-04
Owner: Muhammad Alfaiz Khisma Authar (presenter)
Source: workshop planning session, 2026-12-04
Related: TRD `../trd/04-render-and-saved-looks.md`

## 1. Overview

A user picks a style and taps once. The app saves the camera photo as a look and generates the same photo with that haircut. Each user gets 5 generated photos, and one stack stops at 300 a day.

## 2. Problem

The live filter is flat and cartoonish. People want one realistic picture to judge a style. Each render costs money from the attendee's own credits, so it needs a cap.

## 3. Goals and non-goals

| Goals | Non-goals |
|---|---|
| G1. save and list looks | NG1. more than one render per look |
| G2. render realistic on request | NG2. sharing |
| G3. 5 generated photos per user, 300 a day per stack | NG3. editing a render |
| G4. a failed render costs nothing | NG4. video |

## 4. Users

| User | What they do | What they need |
|---|---|---|
| Attendee | Saves a look, asks for a render, lists and deletes looks | Keep a few looks and see a realistic one. |
| Attendee, owner of the credits | Wants a cap on spend | A cap so one button mash does not burn them. |

## 5. Current and expected behavior

Today: none. This is a new product; nothing exists on `master` but documents and a scaffold.

Expected flow:

1. Saves "Curtains": a snapshot and the analysis are stored.
2. Opens "My looks" and sees the snapshot.
3. Taps "Render realistic". After 5 to 15 seconds an AI image appears beside the snapshot. "2 renders left."
4. Fourth try: "Live preview only". The filter still works.
5. A render fails: "Render failed, live preview still works". The counter does not drop.

## 6. User stories

- As an attendee, I want one realistic picture of a style on my face so that I can judge it.
- As the owner of the credits, I want a cap on renders so that a button mash does not burn them.

## 7. Requirements

IDs are permanent. Priorities are proposed; the presenter has not confirmed them.

### Functional

| ID | Requirement | Priority | Acceptance criteria |
|---|---|---|---|
| FR-1 | Save needs consent, a valid catalog style id and an analysis. | Must (proposed) | Given no consent, an unknown style id or no analysis, then save is refused. |
| FR-2 | Render sends the plain camera frame and the style name, not the overlay. | Must (proposed) | Given a render, then the model input holds the plain camera frame and the style text, with no overlay. |
| FR-3 | A user gets 3 successful renders. Deleting looks does not reset the count. | Must (proposed) | Given three successful renders, when the user deletes all looks and asks again, then the API answers 429. |
| FR-4 | A failed or refused render does not count. | Must (proposed) | Given the model fails or refuses, then the counter is unchanged and the UI says "Render failed, live preview still works". |
| FR-5 | A look has at most one render. | Must (proposed) | Given a look with a render, when a second render is asked for that look, then the API refuses. |
| FR-6 | The UI labels renders as AI generated. | Must (proposed) | Given a rendered image, then the UI shows an AI generated label next to it. |

### Non-functional

| ID | Requirement | Priority | How we check it |
|---|---|---|---|
| NFR-1 | A render finishes in 15 seconds or less for 95% of requests. | Should (proposed) | Time 10 renders; 9 finish within 15 seconds. |
| NFR-2 | Two parallel render clicks cannot pass the cap. | Should (proposed) | Fire two parallel renders at count 2; exactly one passes. |

## 8. Constraints and assumptions

| # | Constraint or assumption | Evidence |
|---|---|---|
| C1 | Renders run on Vertex AI in the billed project. Vertex bills through Cloud Billing, so it needs no Gemini Prepay balance. | ran (2026-12-04), 2 renders |
| C2 | The Gemini Developer API keeps its own Prepay balance, and Cloud Billing credit does not fund it. That path returned 402 with billing linked. | ran (2026-12-04), read in docs (2026-12-04) |
| C3 | The event gives each attendee a GCP credit, and the billing account is named "Google Devfest Depok 2026". | ran (2026-12-04), gcloud |
| C5 | Render needs a project with billing linked. On the Developer API free tier both image models returned 429 quota; Vertex returned images. | ran (2026-12-04), 2 calls |
| C6 | The event's GCP credit pays for Vertex AI image output. | assumed |
| C4 | Output carries a SynthID watermark. | read in docs (2026-12-04) |

## 9. Success metrics

| Metric | Today | Target | How measured |
|---|---|---|---|
| Render attempts after the third that succeed | n/a (new) | 0 (assumed) | Go test and a manual check |
| Failed renders that lower the counter | n/a (new) | 0 (assumed) | Go test with a fake model |

## 10. Scope and delivery

In scope: this PRD's requirements, built on branch `final`. Out of scope: the non-goals above. Dates: see the milestone table in PRD-05, section 10.

## 11. Decisions

| Decision | Why | Alternatives rejected |
|---|---|---|
| Plain frame plus style text | An overlay in the input confuses the model. | Overlay in the input (worse output); Count after success (parallel clicks beat the cap) |

## 12. Open questions and assumptions

| # | Question or assumption | Who decides | Status |
|---|---|---|---|
| Q1 | Does the Devfest credit cover Vertex AI image output? The presenter assumes it does not matter: the workshop shows how a product is built end to end. | Presenter | closed |
| Q2 | Who pays for renders: each attendee's own credit, the presenter stack only, or no render at all? | Presenter | open |
| Q4 | Built. A deployed render returned a 33 KB JPEG and the third render left 0 of 3. A render of a real face is not judged. | Presenter | open |
| Q5 | The generated photo is the main feature. Each try saves a look and spends one of 5 photos. One stack stops at 300 photos a day, about $10, because anyone with a Google account can sign in. | Presenter | closed |
