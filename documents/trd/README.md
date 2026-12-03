# TRD index

All files are planned, not built, on `master`.

| TRD | Topic | PRD |
|---|---|---|
| [01](01-camera-and-overlay.md) | Camera, landmarks, hair overlay | [PRD-01](../prd/01-tryon-filter.md) |
| [02](02-gemma-analysis.md) | Gemma analysis and catalog validation | [PRD-02](../prd/02-style-matching.md) |
| [03](03-api-auth-storage.md) | API, Firebase auth, Firestore, GCS | [PRD-03](../prd/03-saved-looks-privacy.md) |
| [04](04-render-and-saved-looks.md) | Image render, saved looks, caps | [PRD-03](../prd/03-saved-looks-privacy.md) |
| [05](05-terraform-and-deploy.md) | Terraform, Cloud Build, deploy order | [PRD-04](../prd/04-workshop-run-of-show.md) |

## System

```mermaid
flowchart LR
    B[Browser: Svelte, MediaPipe] -->|same origin| W[Cloud Run devfest-web: nginx]
    W -->|/api proxy| A[Cloud Run devfest-api: Go]
    B -->|Google sign-in| FA[Firebase Auth]
    A -->|verify ID token| FA
    A --> FS[(Firestore)]
    A --> GCS[(GCS bucket)]
    A -->|API key from Secret Manager| G[Gemini API: Gemma 4, image model]
```

## Decisions that cut across files

- Two Cloud Run services, one nginx origin. The browser never calls the API host, so no CORS.
- Terraform owns everything that does not change per release. Cloud Build only swaps the image.
- Gemma never draws and never guesses gender. The catalog is the only source of style ids.
- Local Terraform state. Upgrade path: a GCS backend if a stack is kept after the event.
- Catalog: `backend/internal/catalog/catalog.json` is the single source. The API serves it at `GET /api/catalog`. The SVG art lives in `frontend/static/styles/<id>.svg`.
