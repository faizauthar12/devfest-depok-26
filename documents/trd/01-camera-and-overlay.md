# TRD-01: Camera and overlay

Status: planned, not built · PRD: [PRD-01](../prd/01-tryon-filter.md)
Code (planned): `frontend/src/lib/camera.ts`, `overlay.ts`, `measure.ts`, `frontend/static/styles/`, `frontend/static/models/`

## 1. Purpose and scope

Everything the browser does with the video: capture, landmarks, hair mask, overlay drawing, measurements for Gemma. Out of scope: the analysis call (TRD-02) and saving (TRD-04).

## 2. Requirements

| ID | Requirement |
|---|---|
| F1 | `getUserMedia` opens the front camera, 720p ideal, on HTTPS only. |
| F2 | MediaPipe Face Landmarker in `VIDEO` mode returns 478 landmarks per frame. |
| F3 | MediaPipe Hair Segmenter returns a hair mask at most every 3rd frame; the compositor reuses the last mask between runs. |
| F4 | A style is an SVG with named anchors (`forehead`, `leftTemple`, `rightTemple`, `crown`) stored in the catalog. The canvas maps them to landmarks by scale, rotation and translation. |
| F5 | The user's hair pixels are painted over with the nearby skin or background colour before the style draws. A toggle turns this off. |
| F6 | `measure()` returns face width to height, jaw to cheek width, and forehead height to face height. The last is `null` when no hair edge is found. |
| F7 | The segmenter uses the CPU delegate on iOS Safari. |
| F8 | Model files and the WASM runtime are served by the web container, not a CDN. |
| N1 | Frame work stays under 40 ms on a mid-range phone. If it does not, mask runs drop to every 6th frame. |
| N2 | No frame, landmark or mask leaves the browser. Only an explicit snapshot does. |

## 3. Design

```mermaid
flowchart LR
    C[getUserMedia video] --> L[Face Landmarker]
    C --> H[Hair Segmenter]
    L --> O[Canvas compositor]
    H --> O
    S[Style SVG and anchors] --> O
    L --> M[measure]
    H --> M
    M --> P[Payload for /api/analyze]
```

Key decisions:

- **Flat SVG art, anchors in the catalog.** Photo assets bring licensing and size. Art and fit data cannot drift apart.
- **Reuse the last hair mask.** Hair moves slower than the overlay; this keeps the frame budget.
- **Self-hosted models.** The Docker build fetches `face_landmarker.task` and `hair_segmenter.tflite`, so phones do not depend on a CDN.
- **CPU delegate on iOS.** A known MediaPipe bug scrambles GPU segmentation categories on iOS Safari.
- **Svelte 5 and bun.** Follow `frontend/AGENTS.md`: use the Svelte MCP and run `svelte-autofixer` on every component.

## 4. Interfaces

| Function | In | Out |
|---|---|---|
| `startCamera()` | none | `MediaStream` or a typed error: `denied`, `no-camera`, `insecure` |
| `track(video)` | frame | landmarks or `null` |
| `draw(ctx, landmarks, mask, style)` | per frame | canvas pixels |
| `measure(landmarks, mask)` | one frame | `{ faceRatio, jawRatio, foreheadRatio }` |
| `snapshot()` | canvas | 768 px JPEG blob |

## 5. Failure modes and limits

| Case | Behavior |
|---|---|
| Camera denied or missing | Message with the fix; the rest of the page works. |
| No face | Overlay hides; "Face not found". |
| Slow frames | Mask runs drop to every 6th frame. |
| Model files fail to load | The page shows an error and a retry button. |
| Several faces | The largest face is used. |

## 6. Security and privacy

Frames, landmarks and masks never leave the browser. `snapshot()` runs only on a user tap. The camera stream stops when the page closes.

## 7. Verification

- `bun run test:unit`: `measure()` on a fixed landmark fixture returns known ratios.
- `bun run check` has no errors.
- Manual: PRD-01 journeys on one iPhone and one Android.

## 8. Open items

- Not built. The two reference phones are not chosen yet.
- Anchor points per style are drawn at build time; no editor is planned.
