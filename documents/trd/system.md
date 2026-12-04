# System overview

Status: built on `final`, deployed to `faiz-devfest-depok-26` · Last verified: 2026-12-04

```mermaid
flowchart LR
    B[Browser: Svelte, MediaPipe] -->|one origin| W[Cloud Run devfest-web: nginx]
    W -->|/api proxy| A[Cloud Run devfest-api: Go]
    B -->|Google sign-in| FA[Firebase Auth]
    A -->|verify ID token| FA
    A --> FS[(Firestore)]
    A --> GCS[(GCS bucket)]
    A -->|service account, no API key| G[Vertex AI: Gemma 4, image model]
```

## Decisions across files

- Two Cloud Run services behind one nginx origin. The browser never calls the API host, so there is no CORS.
- Terraform owns what does not change per release. `cloudbuild.yaml` creates both services and swaps images.
- Gemma never draws and never guesses gender. The catalog is the only source of style ids.
- The catalog lives once, in `backend/internal/catalog/catalog.json`. `GET /api/catalog` serves it. Each style has a text description that goes into the render prompt.
- There is no live filter. The user's new haircut is a generated photo, made on tap from one camera frame.
- Each attendee runs one stack in their own project. Generated photos are capped at 5 per user and 300 a day per stack (TRD-04).
- Terraform state is local. See TRD-05 open items.
- All model calls go through Vertex AI under the runtime service account. There is no API key and no secret.
- Check a deploy by reading page bodies and file sizes, never only status codes. Two bugs passed a 200 check (TRD-05 items 18, 19).

## What is deployed

| Item | Value |
|---|---|
| Project | `faiz-devfest-depok-26`, region `asia-southeast1` |
| Web | `https://devfest-web-z7yv22e7xq-as.a.run.app` |
| API | reached only through the web `/api/` proxy |
| Smoke test | `scripts/smoke.py`, 11 steps, passes (TRD-05 item 20) |
| Not run in a browser | camera, tracking, overlay, sign-in popup, phones |
