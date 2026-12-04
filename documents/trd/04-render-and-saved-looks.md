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
| F3 | `POST /api/looks/{id}/render` sends the user's plain camera frame and the style text to Vertex AI, location `global`, with the runtime service account's credentials. Default `gemini-nano-banana-2.1`; env `IMAGE_MODEL` changes it; `gemini-3.1-flash-lite-image` is the faster, smaller swap. The image is read from the response part's `inlineData`; a response with no inline part counts as a refusal. | FR-2 |
| F4 | The render counter is a Firestore transaction (`RunTransaction` in `cloud.google.com/go/firestore`; the Admin SDK only hands out that client) on `users/{uid}.renders`. At 3 it returns 429002. | FR-3 |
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
- **Cap by uid.** It protects one owner's credits. There is no global counter.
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
| 429002 | 429 | Render cap reached |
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

Ran 2026-12-04: service tests pass at 100% coverage with race detection. They cover the fourth render (429002), a failed render restoring the count, two parallel clicks at count 2 allowing one, one render per look, another user's look returning 404 without spending a render, and a non-JPEG frame.

Ran live: the Go code called the Vertex image model and recompressed a 67 KB PNG to a 53 KB JPEG. On the deployed API a render returned 200 with `rendersLeft` 2 and a 33 KB JPEG, and the look listed `hasRender: true`.

Not run: a render of a real face. Credit coverage of Vertex image output is unconfirmed, and the presenter does not track it.

## 9. Open items

| # | Item | Evidence | Check by | Who decides | Status |
|---|---|---|---|---|---|
| 1 | Vertex AI renders on the billed project, with no Prepay balance: `gemini-3.1-flash-lite-image` returned a 42,819 byte JPEG in 5.7 s and `gemini-nano-banana-2.1` an 867,092 byte PNG in 13.0 s, both 200. Both kept the face, eyes and mouth and added dark short hair. The input was a synthetic cartoon, not a real face. | ran (2026-12-04), 2 calls, 2 images viewed | Repeat with 5 real faces at rehearsal and compare identity | Presenter | open |
| 2 | The Gemini Developer API path still returns 402 on the billed key because it needs its own Prepay balance. The Vertex path avoids it. A region `us-central1` call returned 404 for `gemini-3.1-flash-lite-image`, so use `global`. | ran (2026-12-04), 4 calls | None, a decision: use Vertex | Presenter | closed |
| 4 | Vertex output size varies: 43 KB JPEG against 867 KB PNG. The API recompresses to JPEG, capped at 400 KB, before it stores `render.jpg`. | ran (2026-12-04), 2 images | None, a decision | Presenter | closed |
| 3 | One render per look. A second needs a product decision. | assumed | None, a decision | Presenter | open |
| 7 | The render counter is per user and counts attempts that reached the model. A failure before the model call does not spend one. | ran (2026-12-04), tests | None | Presenter | closed |
| 8 | The default image model is `gemini-3.1-flash-lite-image` (`IMAGE_MODEL`): 3 to 5 s against 16 to 18 s for `gemini-nano-banana-2.1`. On a CC0 portrait both returned photorealistic hair with the shirt, hand and background kept. Identity match was not verified, because the image check cannot compare faces. | ran (2026-12-04), 4 renders | Compare both on your own face at rehearsal | Presenter | open |
| 9 | The page shows before and after side by side after a try, and keeps the look in My looks. | ran (2026-12-04), deployed | None | Presenter | closed |
| 10 | The render prompt uses the style's `description` from the catalog and tells the model to change only the hair. On a CC0 portrait four styles came back as photographs with the face, teeth, shirt, hand and background unchanged. | ran (2026-12-04), 4 renders and 1 deployed render | None | Presenter | closed |
| 11 | Weak spots seen: long hair on a short-haired man looks a little like a cutout, hair colour drifts cooler, and a quiff kept the sides longer than asked. Identity on the presenter's own face is not checked. | ran (2026-12-04), image review | Try all 12 styles on your own face | Presenter | open |
| 12 | Three generated photos per user is the cap. With no live preview, that is three tries in total. | read in code | Decide whether to raise it for the demo | Presenter | open |
