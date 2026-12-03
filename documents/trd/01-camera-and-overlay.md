# TRD-01: Camera, landmarks and hair overlay

Status: planned, not built · PRD: [PRD-01](../prd/01-tryon-filter.md)
Code (planned): `frontend/src/lib/camera.ts`, `overlay.ts`, `measure.ts`, `frontend/static/styles/`, `frontend/static/models/`

## 1. Purpose and scope

Everything the browser does with the video: capture, landmark tracking, hair mask, overlay drawing, measurement for Gemma. Out of scope: the analysis call (TRD-02), saving (TRD-04).

## 2. Requirements

| ID | Requirement |
|---|---|
| F1 | `getUserMedia` with the front camera, 720p ideal, on HTTPS only. |
| F2 | MediaPipe Face Landmarker in `VIDEO` mode gives 478 landmarks per frame. |
| F3 | MediaPipe Hair Segmenter gives a hair mask at most every 3rd frame; the overlay reuses the last mask between runs. |
| F4 | A style is an SVG with named anchors (`forehead`, `leftTemple`, `rightTemple`, `crown`). The canvas maps those anchors to landmarks with scale, rotation and translation. |
| F5 | The user's hair pixels are painted over with the nearby skin-or-background colour before the style draws. A toggle turns this off. |
| F6 | `measure.ts` returns face width to height, jaw to cheek width, and forehead height to face height. Forehead height uses the hair mask edge above landmark 10. It is `null` if no hair is found. |
| F7 | The segmenter uses the CPU delegate on iOS Safari. A known bug scrambles GPU categories there. |
| F8 | Model files and the WASM runtime are served from the web container, not a CDN. |
| N1 | Frame work stays under 40 ms on a mid-range phone. If it does not, mask runs drop to every 6th frame. |
| N2 | No frame, landmark or mask leaves the browser. Only an explicit snapshot does (TRD-03). |

## 3. Design

```mermaid
flowchart LR
    C[getUserMedia video] --> L[Face Landmarker]
    C --> H[Hair Segmenter, every 3rd frame]
    L --> O[Canvas compositor]
    H --> O
    S[Style SVG and anchors] --> O
    L --> M[measure.ts]
    H --> M
    M --> P[Payload for /api/analyze]
```

Key decisions:

- **Flat SVG art, anchors in the catalog.** Photo assets would bring licensing and size. The anchors are in `catalog.json`, so art and fit data do not drift apart.
- **Reuse the last hair mask.** Hair moves slower than the overlay needs to; this keeps the budget.
- **No server in the loop.** Latency and cost per frame are zero, and venue wifi does not matter after model load.
- **Self-hosted models.** `face_landmarker.task` and `hair_segmenter.tflite` are fetched at image build, so attendees' phones do not depend on a CDN.

## 4. Interfaces

| Function | In | Out |
|---|---|---|
| `startCamera()` | none | `MediaStream` or a typed error (`denied`, `no-camera`, `insecure`) |
| `track(video)` | frame | landmarks or `null` |
| `draw(ctx, landmarks, mask, style)` | per frame | canvas pixels |
| `measure(landmarks, mask)` | one frame | `{ faceRatio, jawRatio, foreheadRatio \| null }` |
| `snapshot()` | canvas | 768 px JPEG blob |

## 5. Verification

- Unit: `measure()` on a fixed landmark fixture returns known ratios (vitest).
- Manual: the checklist in PRD-01 on one iPhone and one Android.

## 6. Options considered

| Option | Chosen | Why |
|---|---|---|
| Landmarks plus flat SVG | yes | Smallest thing that looks like a filter. |
| WebGL mesh warp | no | More code, same demo value. |
| Selfie multiclass segmenter | no | Heavier; only hair is needed. |
