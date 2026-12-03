# TRD-04: Render and saved looks

Status: planned, not built · PRD: [PRD-04](../prd/04-saved-looks-render.md)
Code (planned): `internal/api/api_looks.go`, `internal/services/look_service.go`, `internal/services/render_service.go`, `internal/repositories/look_repository.go`, `frontend/src/routes/looks/`

## 1. Purpose and scope

Save a look, render a realistic image, count renders, delete. Out of scope: routing and token guard (TRD-03).

## 2. Requirements

| ID | Requirement |
|---|---|
| F1 | `POST /api/looks` takes the snapshot JPEG, `styleId` and the analysis. It checks consent and the catalog id. |
| F2 | The first analyse or save records `consentAt`. A call without prior consent is a 403001. |
| F3 | `POST /api/looks/{id}/render` sends the plain camera frame and the style text to the image model. Default `gemini-3.1-flash-lite-image`; env `IMAGE_MODEL` changes it. |
| F4 | The render counter is a transaction on `users/{uid}.renders`. At 3 it returns 429002. |
| F5 | The counter is taken before the model call. A failed or refused call gives it back and the UI says "Render failed, live preview still works". |
| F6 | The render is stored as `render.jpg` and `hasRender` is set. A look has at most one render. |
| F7 | Delete does not reset `renders`. |
| N1 | A render takes 5 to 15 seconds. The API request timeout is 60 seconds. |
| N2 | Generated images keep the model's SynthID watermark. The UI labels them AI generated. |

## 3. Design

```mermaid
sequenceDiagram
    participant B as Browser
    participant A as Go API
    participant FS as Firestore
    participant G as Image model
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

## 4. Interfaces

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

## 5. Failure modes and limits

| Case | Behavior |
|---|---|
| Model refuses a face | 502002; counter restored. |
| Process dies mid-render | One render is lost; the look is unchanged. |
| GCS write fails after render | Counter restored, 502002. |
| Request cancelled | The context stops the model call; counter restored. |

## 6. Security and privacy

A render is the user's own frame sent to the Gemini API on a tap. Objects are private and read through the API only. Expiry follows TRD-03.

## 7. Verification

- `go test ./...` with a fake store and fake model: three renders pass, the fourth is 429002, a failed call restores the count, two goroutines at count 2 allow one.
- One real render on the Gemini API before `final` is tagged.
- Credit coverage of Gemini API image output is unverified.

## 8. Open items

- Not built.
- Only one render per look; a second needs a product decision.
