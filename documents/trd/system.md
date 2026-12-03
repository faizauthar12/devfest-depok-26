# System overview

Status: proposed · Last verified: 2026-12-04 (design only, no code yet)

```mermaid
flowchart LR
    B[Browser: Svelte, MediaPipe] -->|one origin| W[Cloud Run devfest-web: nginx]
    W -->|/api proxy| A[Cloud Run devfest-api: Go]
    B -->|Google sign-in| FA[Firebase Auth]
    A -->|verify ID token| FA
    A --> FS[(Firestore)]
    A --> GCS[(GCS bucket)]
    A -->|key from Secret Manager| G[Gemini API: Gemma 4, image model]
```

## Decisions across files

- Two Cloud Run services behind one nginx origin. The browser never calls the API host, so there is no CORS.
- Terraform owns what does not change per release. `cloudbuild.yaml` creates both services and swaps images.
- Gemma never draws and never guesses gender. The catalog is the only source of style ids.
- The catalog lives once, in `backend/internal/catalog/catalog.json`. `GET /api/catalog` serves it. SVG art lives in `frontend/static/styles/`.
- Each attendee runs one stack in their own project. No shared user cap, no global counter.
- Terraform state is local. See TRD-05 open items.
