# TRD-04: Render and saved looks

Status: built on `final`, deployed to `faiz-devfest-depok-26` · Last verified: 2026-12-04
Code: `internal/api/api_looks.go`, `internal/services/look_service.go`, `internal/services/render_service.go`, `internal/repositories/`, `frontend/src/routes/looks/`
Source: PRD `../prd/04-saved-looks-render.md`

## 1. Purpose and scope

Save a look, render a realistic image, count renders, delete. Out of scope: routing and token guard (TRD-03).

## 2. How it works today

Built. One tap on "Try <style> on me" freezes the camera frame, saves it as a look, and asks the image model for the same photo with the chosen haircut. The page shows before and after side by side. `renderService` owns the counter, the model call and the stored JPEG.

## 3. Requirements

| ID | Requirement | PRD |
|---|---|---|
| F1 | `POST /api/looks` takes the snapshot JPEG, `styleId` and the analysis. It checks consent and the catalog id. | FR-1 |
| F2 | The first analyse or save records `consentAt`. A call without prior consent is a 403001. | FR-1 |
| F3 | `POST /api/looks/{id}/render` sends the user's plain camera frame and the style text to Vertex AI, location `global`, with the runtime service account's credentials. The model is `gemini-3.1-flash-lite-image`, about $0.034 per photo; env `IMAGE_MODEL` overrides it. The image is read from the response part's `inlineData`; a response with no inline part counts as a refusal. | FR-2 |
| F4 | The render counter is a Firestore transaction (`RunTransaction` in `cloud.google.com/go/firestore`; the Admin SDK only hands out that client) on `users/{uid}.renders` and `renderDays/{UTC date}.count`, both in one transaction. At 5 per user it returns 429002. At 300 a day across all users it returns 429003. | FR-3 |
| F5 | The counter is taken before the model call. A failed or refused call gives it back and the UI says "Render failed, live preview still works". | FR-4 |
| F6 | The render is stored as `render.jpg` and `hasRender` is set. A look has at most one render. | FR-5 |
| F7 | Delete does not reset `renders`. | FR-3 |
| N1 | A render takes 5 to 15 seconds. The API request timeout is 60 seconds. | NFR-1 |
| N2 | Generated images keep the model's SynthID watermark. The UI labels them AI generated. | FR-6 |

## 4. Design

```mermaid
sequenceDiagram
    participant B as Browser
    participant A as Go API
    participant FS as Firestore
    participant G as Vertex AI image model
    participant S as GCS
    B->>A: POST /looks/{id}/render
    A->>FS: transaction: renders < 3, then +1
    alt cap reached
        A-->>B: 429002
    else ok
        A->>G: edit prompt and frame
        alt model failed
            A->>FS: renders -1
            A-->>B: 502002
        else ok
            A->>S: write render.jpg
            A->>FS: hasRender true
            A-->>B: 200
        end
    end
```

Key decisions:

- **Plain frame, not the overlay.** An overlay in the input confuses the model; the text names the style.
- **Count first, give back on failure.** Counting after lets two parallel clicks pass the cap. The price is one lost render if the process dies between take and give-back.
- **Two caps.** Five per uid for life, and 300 a UTC day for the whole stack. Sign-in is open to any Google account, so only the daily cap bounds the bill, at about $10 a day.
- **Delete keeps the count.** Otherwise delete-and-retry would defeat the cap.
- **Multi-document writes use `Transact`.** The counter and the look update never run as loose writes.

## 5. Interfaces

`POST /api/looks`: multipart `snapshot`, `styleId`, `analysis` (JSON). Returns `{ "id": "..." }`.

`POST /api/looks/{id}/render`: multipart `frame`. Returns `{ "rendersLeft": 2 }`; the image is read from the image route.

| Code | HTTP | Case |
|---|---|---|
| 400001 | 400 | Bad body or unknown `styleId` |
| 403001 | 403 | No consent |
| 404001 | 404 | Look not found or not yours |
| 413001 | 413 | Body over 1 MB |
| 429002 | 429 | The user's 5 generated photos are used |
| 429003 | 429 | The stack's 300 photos for this UTC day are used |
| 502002 | 502 | Image model failed or refused |

## 6. Failure modes and limits

| Case | Behavior |
|---|---|
| Model refuses a face | 502002; counter restored. |
| Process dies mid-render | One render is lost; the look is unchanged. |
| GCS write fails after render | Counter restored, 502002. |
| Request cancelled | The context stops the model call; counter restored. |

## 7. Security and privacy

A render is the user's own frame sent to the Gemini API on a tap. Objects are private and read through the API only. Expiry follows TRD-03.

## 8. Verification

Ran 2026-12-05: service tests pass at 100% coverage with race detection. They cover the per-user cap, the daily cap stopping a third user, a new UTC day starting a new count, and a failed render giving both counts back.

Repository tests ran on the Firestore emulator: the daily cap is shared by every user, a refused take spends nothing, and eight parallel users get exactly three photos at a cap of three.

Ran on the deployed API: one render returned `rendersLeft` 4 and an 80 KB JPEG, and `renderDays/2026-12-04` read 1. The 429003 path was not triggered live, because that needs 300 real photos.

Not run: a render judged on the presenter's own face. The price was read on the Vertex pricing page, not on a billing report.

## 9. Open items

| # | Item | Evidence | Check by | Who decides | Status |
|---|---|---|---|---|---|
| 1 | Vertex AI renders on the billed project, with no Prepay balance: `gemini-3.1-flash-lite-image` returned a 42,819 byte JPEG in 5.7 s and `gemini-nano-banana-2.1` an 867,092 byte PNG in 13.0 s, both 200. Both kept the face, eyes and mouth and added dark short hair. The input was a synthetic cartoon, not a real face. | ran (2026-12-04), 2 calls, 2 images viewed | Repeat with 5 real faces at rehearsal and compare identity | Presenter | open |
| 2 | The Gemini Developer API path still returns 402 on the billed key because it needs its own Prepay balance. The Vertex path avoids it. A region `us-central1` call returned 404 for `gemini-3.1-flash-lite-image`, so use `global`. | ran (2026-12-04), 4 calls | None, a decision: use Vertex | Presenter | closed |
| 4 | Vertex output size varies: 43 KB JPEG against 867 KB PNG. The API recompresses to JPEG, capped at 400 KB, before it stores `render.jpg`. | ran (2026-12-04), 2 images | None, a decision | Presenter | closed |
| 3 | One render per look. A second needs a product decision. | assumed | None, a decision | Presenter | open |
| 7 | The render counter is per user and counts attempts that reached the model. A failure before the model call does not spend one. | ran (2026-12-04), tests | None | Presenter | closed |
| 8 | The image model is `gemini-3.1-flash-lite-image`: 3 to 6 s and about $0.034 per photo. `gemini-nano-banana-2.1` was three times slower and its price was not looked up, so it is not offered. | ran (2026-12-04), 4 renders; price read in docs (2026-12-05) | None | Presenter | closed |
| 9 | The page shows before and after side by side after a try, and keeps the look in My looks. | ran (2026-12-04), deployed | None | Presenter | closed |
| 10 | The render prompt uses the style's `description` from the catalog and tells the model to change only the hair. On a CC0 portrait four styles came back as photographs with the face, teeth, shirt, hand and background unchanged. | ran (2026-12-04), 4 renders and 1 deployed render | None | Presenter | closed |
| 11 | Weak spots seen: long hair on a short-haired man looks a little like a cutout, hair colour drifts cooler, and a quiff kept the sides longer than asked. Identity on the presenter's own face is not checked. | ran (2026-12-04), image review | Try all 12 styles on your own face | Presenter | open |
| 12 | The cap is 5 generated photos per user for life, set as `rendersPerUser` in `backend/cmd/main.go`. `scripts/reset_renders.py <project> <email>` sets one user back to 0. | ran (2026-12-05), script run once | None | Presenter | closed |
| 13 | Cost is almost all generated photos. One photo is about $0.034 and its input image about $0.0003, so 5 per user is about $0.17 and 300 a day is about $10. Cloud Run has no minimum instances. | read in docs (2026-12-05) | Read the billing report after the event | Presenter | open |
| 14 | The daily count is keyed by UTC date, so it resets at 07:00 in Jakarta. The message says "Try again tomorrow", which is off by up to seven hours. | read in code | None, accepted | Presenter | closed |
| 15 | Decided against: a registry cleanup policy and a second budget alert. Images grow about 60 MB a build, and an alert does not stop spend. | ran (2026-12-05), measured 406 MB in 13 images | None, a decision | Presenter | closed |
