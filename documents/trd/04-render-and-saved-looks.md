# TRD-04: Image render, saved looks, caps

Status: planned, not built · PRD: [PRD-03](../prd/03-saved-looks-privacy.md)
Code (planned): `backend/internal/looks/`, `backend/internal/gemini/image.go`, `frontend/src/routes/looks/`

## 1. Purpose and scope

Save a look, render a realistic image, count renders, delete. Out of scope: routing and auth (TRD-03).

## 2. Requirements

| ID | Requirement |
|---|---|
| F1 | `POST /api/looks` takes the snapshot JPEG, `styleId` and the analysis JSON. It checks the style id against the catalog and the consent flag. |
| F2 | The first save or analyze records `consentAt`. A call without prior consent is a 403. |
| F3 | `POST /api/looks/{id}/render` sends the user's plain camera frame, not the overlay, and a text prompt for the style, to the image model `gemini-3.1-flash-lite-image`. The id comes from env `IMAGE_MODEL`. |
| F4 | The render counter is a Firestore transaction on `users/{uid}.renders`. At 3 it returns 429 "live preview only". |
| F5 | The counter is taken before the model call. If the call fails or the model refuses, the counter is given back and the UI says "Render failed, live preview still works". |
| F6 | The render is stored as `render.jpg` and `hasRender` is set. A look has at most one render. |
| F7 | Delete one removes the document and both objects. Delete all lists the caller's looks and does the same. |
| F8 | The caller's render counter is not reset by delete. |
| N1 | A render finishes in 5 to 15 seconds. The API timeout is 60 seconds. |
| N2 | Generated images carry the model's SynthID watermark. The UI labels them AI generated. |

## 3. Design

```mermaid
sequenceDiagram
    participant B as Browser
    participant A as Go API
    participant FS as Firestore
    participant G as Image model
    participant S as GCS
    B->>A: POST /looks/{id}/render (frame)
    A->>FS: transaction: renders < 3, renders + 1
    alt cap reached
        A-->>B: 429
    else ok
        A->>G: edit prompt and frame
        alt model failed
            A->>FS: renders - 1
            A-->>B: 502
        else ok
            A->>S: write render.jpg
            A->>FS: hasRender true
            A-->>B: 200
        end
    end
```

Key decisions:

- **Plain frame, not the overlay.** An overlay in the input confuses the model. The text names the style.
- **Count first, give back on failure.** Counting after would let two parallel clicks pass the cap. Giving back is the price. A crash between take and give-back loses one render; accepted.
- **Cap by uid.** It protects one attendee's credits; there is no global counter in a one-owner stack.
- **Delete does not reset the cap.** Otherwise the cap would be a loop.

## 4. Interfaces

`POST /api/looks`: multipart `snapshot`, `styleId`, `analysis` (JSON). Returns `{ "id": "..." }`.

`POST /api/looks/{id}/render`: multipart `frame` (JPEG). Returns `{ "rendersLeft": 2 }` and the image is read from the image route.

Errors: 400, 403 no consent, 404 not yours, 413, 429 cap, 502 model failed.

## 5. Verification

- Go test with a fake store: three renders pass, the fourth is 429; a failed model call restores the count; two goroutines at count 2 allow only one.
- One real render on the Gemini API before `final` is tagged. Whether claimed GCP credits cover Gemini API image output is unverified.

## 6. Options considered

| Option | Chosen | Why |
|---|---|---|
| Frame only plus style text | yes | Steadier output. |
| Overlay in the input | no | Confuses the model. |
| Count after success | no | Parallel clicks beat the cap. |
