# TRD-01: Camera and overlay

Status: built on `final`, deployed to `faiz-devfest-depok-26` · Last verified: 2026-12-04 (camera and overlay not yet run in a browser)
Code: `frontend/src/lib/camera.ts`, `overlay.ts`, `measure.ts`, `vision.ts`, `frontend/static/styles/`, `frontend/static/mediapipe/` (built at image build, git-ignored)
Source: PRD `../prd/01-tryon-filter.md`

## 1. Purpose and scope

Everything the browser does with the video: capture, landmarks, hair mask, overlay drawing, measurements for Gemma. Out of scope: the analysis call (TRD-02) and saving (TRD-04).

## 2. How it works today

Built. `camera.ts` opens the front camera and returns typed errors. `vision.ts` loads the Face Landmarker and the Hair Segmenter. `overlay.ts` draws each frame. `measure.ts` returns ratios and head pose. The page is `frontend/src/routes/+page.svelte`.

## 3. Requirements

| ID | Requirement | PRD |
|---|---|---|
| F1 | `getUserMedia` opens the front camera, 720p ideal, on HTTPS only. | FR-1 |
| F2 | MediaPipe Face Landmarker runs in `VIDEO` mode with `numFaces: 1`, which turns on temporal smoothing. `detectForVideo(frame, timestampMs)` takes a rising timestamp and returns 478 landmarks. | FR-3 |
| F3 | MediaPipe `ImageSegmenter` with `hair_segmenter.tflite` runs in `VIDEO` mode with `outputCategoryMask: true` (0 background, 1 hair). `segmentForVideo` hands the mask to a callback, at most every 3rd frame; the compositor reuses the last mask between runs. | FR-4 |
| F4 | A style is an SVG with named anchors (`forehead`, `leftTemple`, `rightTemple`, `crown`) stored in the catalog. The canvas maps them to landmarks by scale, rotation and translation. | FR-2, FR-3 |
| F5 | The user's hair pixels are painted over with the nearby skin or background colour before the style draws. A toggle turns this off. | FR-4 |
| F6 | `measure()` returns face width to height, jaw to cheek width, and forehead height to face height. The last is `null` when no hair edge is found. | FR-1 |
| F7 | The segmenter uses the CPU delegate on iOS Safari. | NFR-1 |
| F8 | Model files and the WASM runtime are served by the web container, not a CDN. `FilesetResolver.forVisionTasks` points at the local WASM folder. | NFR-2 |
| N1 | Frame work stays under 40 ms on a mid-range phone. If it does not, mask runs drop to every 6th frame. | NFR-1 |
| N2 | No frame, landmark or mask leaves the browser. Only an explicit snapshot does. | FR-1 |
| N3 | First load transfers at most 10 MB (assumed budget) and caches models afterwards. Measured 2026-12-04: WASM 4.26 MB gzipped, face landmarker 3.76 MB, hair segmenter 0.78 MB, about 8.8 MB. nginx must gzip `application/wasm`. | NFR-4 |
| N4 | The supported browser list is written into section 8 after rehearsal. | NFR-5 |

## 4. Design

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

## 5. Interfaces

| Function | In | Out |
|---|---|---|
| `startCamera(video)` | video element | `MediaStream` or `CameraFailure` with kind `denied`, `no-camera`, `insecure` or `failed` |
| `track(vision, video, ts)` | frame | landmarks or `null` |
| `drawFrame(ctx, video, landmarks, mask, style, hideHair)` | per frame | canvas pixels |
| `measure(landmarks, hairTopY)` | one frame | `{ faceRatio, jawRatio, foreheadRatio }` |
| `snapshot(source, raw)` | canvas or video | 768 px JPEG blob |

## 6. Failure modes and limits

| Case | Behavior |
|---|---|
| Camera denied or missing | Message with the fix; the rest of the page works. |
| No face | Overlay hides; "Face not found". |
| Slow frames | Mask runs drop to every 6th frame. |
| Model files fail to load | The page shows an error and a retry button. |
| Several faces | The largest face is used. |

## 7. Security and privacy

Frames, landmarks and masks never leave the browser. `snapshot()` runs only on a user tap. The camera stream stops when the page closes.

## 8. Verification

Ran 2026-12-04: `bun run check`, eslint and prettier are clean; 5 unit tests on `measure()` and `headTransform()` pass. The static build works and the web image serves both model files with the right sizes (3,758,596 and 781,618 bytes).

Not run: a real camera, face tracking, overlay alignment, hair hiding, the 40 ms frame budget, any phone. The twelve style SVGs are flat placeholders drawn by hand and are not judged.

- Live site first answered 403 on both model files, so the camera page could not start. Cause and fix are in open item 7.

## 9. Open items

| # | Item | Evidence | Check by | Who decides | Status |
|---|---|---|---|---|---|
| 1 | Which two phones are the reference devices? | assumed | Pick two before rehearsal | Presenter | open |
| 2 | The face landmarker file `storage.googleapis.com/mediapipe-models/face_landmarker/face_landmarker/float16/latest/face_landmarker.task` exists and is 3,758,596 bytes. | ran (2026-12-04), HEAD request | Re-download at image build and check the size | Presenter | closed |
| 3 | The hair segmenter file `storage.googleapis.com/mediapipe-models/image_segmenter/hair_segmenter/float32/latest/hair_segmenter.tflite` exists and is 781,618 bytes. | ran (2026-12-04), HEAD request | Re-download at image build and check the size | Presenter | closed |
| 4 | The `@mediapipe/tasks-vision` 1.3.0 WASM files are 14,936,533 bytes each, 4,261,254 gzipped. The loader fetches one of the two; which one is not checked. | ran (2026-12-04), file sizes only | Load the page and read the network panel | Presenter | open |
| 5 | The 40 ms frame budget (N1). | assumed | Measure on both reference phones | Presenter | open |
| 6 | Anchor points per style are drawn by hand. An editor is not planned. | assumed | None, a decision | Presenter | open |
| 7 | `ADD <url>` in the web Dockerfile wrote the two model files with mode 600, so the nginx worker user got 403 and the camera never started. Fixed by `chmod -R a+rX` after the copy. The same build must not use `ADD --chmod`, because Cloud Build has no BuildKit. | ran (2026-12-04), 2 deploys | Re-run `curl -I` on both files after every web build | Presenter | closed |
| 8 | The page says "Face not found" when no face is in frame, as PRD-01 FR-5 requires. The overlay hides in that case. Behavior with two faces is the largest face only if MediaPipe orders them so; not checked. | read in code | Try two faces at rehearsal | Presenter | open |
| 9 | A screenshot of the first live run showed the overlay about 100 px too low and uneven, like a sticker. On a real photo it sat 20 to 28 px low and 30% narrow. The art now anchors 28% down its box, is 1.3 times the cheek width and is clipped above the brow line. Live webcam tilt is not tested. | ran (2026-12-04), 2 still-photo checks | Check on a webcam with the head tilted | Presenter | open |
| 10 | Flat SVG hair cannot look photorealistic. The realistic path is Render realistic (TRD-04). | ran (2026-12-04) | None, a decision | Presenter | closed |
