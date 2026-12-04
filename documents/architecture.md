# Architecture

Status: built on `final`, deployed to `faiz-devfest-depok-26` · Last verified: 2026-12-05

Five diagrams of the hairstyle try-on app, written in Mermaid. Each has a PNG in [`architecture/`](architecture/) for slides. Detail lives in the TRDs under [`trd/`](trd/README.md).

To change a diagram, edit the block here, then run `scripts/render_diagrams.sh`.

## 1. System

One GCP project holds everything. The browser talks to one origin, so there is no CORS. Slide image: [`architecture/1-system.png`](architecture/1-system.png).

```mermaid
flowchart LR
    subgraph BR["Browser, phone or laptop"]
        direction TB
        SPA["SvelteKit app<br/>camera, style picker"]
        MP["MediaPipe Face Landmarker<br/>face found, face ratios"]
        SPA --- MP
    end

    subgraph GCP["One GCP project, asia-southeast1"]
        direction TB
        WEB["Cloud Run: devfest-web<br/>nginx, static files, /api proxy"]
        API["Cloud Run: devfest-api<br/>Go, token guard on every user route"]
        AUTH["Firebase Auth<br/>Google sign-in"]
        FS[("Firestore<br/>users, looks, renderDays")]
        GCS[("Cloud Storage<br/>snapshot and generated JPEG")]
        subgraph VX["Vertex AI, location global"]
            direction TB
            GEMMA["Gemma 4<br/>reads the face, picks styles"]
            FLASH["Gemini Flash‑Lite<br/>fallback for Gemma"]
            IMG["Gemini Flash‑Lite Image<br/>generates the haircut photo"]
        end
    end

    BR -->|"HTTPS, one origin"| WEB
    BR -->|"sign-in popup, gets ID token"| AUTH
    WEB -->|"/api/* with Bearer token"| API
    API -->|"verify ID token"| AUTH
    API --> FS
    API --> GCS
    API -->|"service account, no API key"| VX
```

## 2. Try a style on me

One tap. The camera frame is saved, then the image model returns the same photo with a new haircut. Slide image: [`architecture/2-try-a-style-on-me.png`](architecture/2-try-a-style-on-me.png).

```mermaid
sequenceDiagram
    autonumber
    actor U as User
    participant B as Browser
    participant A as Go API
    participant F as Firestore
    participant S as Cloud Storage
    participant V as Vertex AI<br/>image model

    U->>B: Tap "Try Fade on me"
    B->>B: Freeze one frame, 768 px
    B->>A: POST /api/looks (photo, style)
    A->>F: Consent given? Create look
    A->>S: Store the photo
    A-->>B: 201: look id
    B->>A: POST /api/looks/{id}/render
    A->>F: One transaction:<br/>user under 5, day under 300,<br/>add 1 to both
    alt A cap is reached
        A-->>B: 429: no model call, no cost
    else Both counts are under the cap
        A->>V: Photo plus<br/>"change only the hair"
        V-->>A: Generated photo
        A->>A: Recompress, under 400 KB
        A->>S: Store the generated photo
        A-->>B: 200: how many photos are left
        B->>A: GET the generated photo
        A-->>B: JPEG
        B->>U: Before and after, side by side
        Note over A,F: If the model fails,<br/>both counts are given back
    end
```

## 3. Find my match

The model only reads and recommends. It never draws, and its answer is never trusted as is. Slide image: [`architecture/3-find-my-match.png`](architecture/3-find-my-match.png).

```mermaid
flowchart LR
    REQ["Tap 'Find my match'<br/>POST /api/analyze<br/>one JPEG, two face ratios,<br/>Men, Women or All"]
    CHK{"Valid input?<br/>One call per user<br/>per 5 s?"}
    REJ["400 or 429<br/>no model call"]

    %% Arrows point at the subgraph, not at a node inside it: otherwise Mermaid ignores "direction TB".
    subgraph TRY["Vertex AI: prompt lists only catalog styles"]
        direction TB
        G1["1. Gemma 4"] -->|"error or bad answer"| G2["2. Gemma 4 again"]
        G2 -->|"error or bad answer"| G3["3. Gemini Flash‑Lite"]
    end

    VAL{"Checked in Go:<br/>face shape and hair type<br/>from fixed lists,<br/>style ids in the catalog"}
    OK["200: face shape, hair type,<br/>up to 3 styles with a reason"]
    ERR["502: could not analyze"]

    REQ --> CHK
    CHK -->|no| REJ
    CHK -->|yes| TRY
    TRY -->|"each answer"| VAL
    VAL -->|"unknown ids dropped,<br/>at most 3 kept"| OK
    VAL -->|"nothing valid<br/>after three tries"| ERR
```

## 4. Deploy and tear down

Terraform owns what does not change per release. Cloud Build owns the release. Slide image: [`architecture/4-deploy-and-tear-down.png`](architecture/4-deploy-and-tear-down.png).

```mermaid
flowchart LR
    DEV["Cloud Shell<br/>repo cloned"]

    subgraph TF["1. terraform apply, 22 resources"]
        direction TB
        APIS["8 APIs enabled"] ~~~ AR["Artifact Registry: devfest"]
        AR ~~~ DB["Firestore, TTL on expiresAt"]
        DB ~~~ BK["Bucket, lifecycle delete"]
        BK ~~~ SA["Service accounts:<br/>devfest‑run, devfest‑build"]
    end

    subgraph CB["2. gcloud builds submit"]
        direction TB
        B1["Build and test the Go API"] --> B2["Deploy devfest‑api"]
        B2 --> B3["Build the web image,<br/>fetch the face model"]
        B3 --> B4["Deploy devfest‑web<br/>with the API URL"]
    end

    FB["3. Firebase console:<br/>enable Google sign-in,<br/>add the web host"]
    LIVE["4. Open the web URL"]

    subgraph DOWN["After the event"]
        direction TB
        D1["Delete both Cloud Run services"] --> D2["terraform destroy"]
    end

    DEV --> TF --> CB --> FB --> LIVE --> DOWN
```

## 5. Backend layers

Lower layers never import upper ones. Every read and write carries the verified user id. Slide image: [`architecture/5-backend-layers.png`](architecture/5-backend-layers.png).

```mermaid
flowchart LR
    REQ["HTTP request"] --> GUARD["Token guard<br/>Firebase ID token to uid, else 401"]
    GUARD --> API["api<br/>route table, body caps, JSON in and out"]
    API --> SVC["services<br/>analyze, looks, render: rules and limits"]
    SVC --> REPO["repositories<br/>Firestore: users, looks, renderDays"]
    SVC --> UTIL["utils<br/>Vertex AI, Cloud Storage, JPEG recompress"]
    SVC --> CAT["catalog<br/>12 styles, embedded JSON"]
    REPO --> FS[("Firestore")]
    UTIL --> VX["Vertex AI"]
    UTIL --> GCS[("Cloud Storage")]
```

## Numbers for the slides

| Item | Value | Source |
|---|---|---|
| Styles in the catalog | 12, six tagged men and six tagged women | `backend/internal/catalog/catalog.json` |
| Generated photo | 3 to 6 s, about $0.034 each | ran 2026-12-04; price read on the Vertex pricing page |
| Caps | 5 photos per user, 300 a day per stack | `backend/cmd/main.go` |
| Saved looks | deleted after 7 days | Firestore TTL and bucket lifecycle |
| First page load | about 8.0 MB, mostly the face model and its runtime | TRD-01 |
| Cloud Run | 2 services, at most 2 instances each, none when idle | `cloudbuild.yaml` |
| Terraform | 22 resources, no secrets, no API key | `terraform apply`, 2026-12-04 |
