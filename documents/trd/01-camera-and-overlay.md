# TRD-01: Camera and face tracking

Status: built on `final`, deployed to `faiz-devfest-depok-26` · Last verified: 2026-12-04 (camera and overlay not yet run in a browser)
Code: `frontend/src/lib/camera.ts`, `vision.ts`, `measure.ts`, `frontend/src/routes/+page.svelte`, `frontend/static/mediapipe/` (fetched at image build, git-ignored)
Source: PRD `../prd/01-tryon-filter.md`

## 1. Purpose and scope

How the browser opens the camera, finds a face and takes the one photo that is sent. Out of scope: the generated haircut photo, which is TRD-04.

The flat hair overlay is removed. A live run on 2026-12-04 showed it as a sticker on the head, and the presenter rejected it. The page now shows the plain camera and generates a real photo on tap.

## 2. How it works today

Built. `camera.ts` opens the front camera and returns typed errors. `vision.ts` loads the Face Landmarker only. `measure.ts` returns two face ratios. The page shows the mirrored video with nothing drawn on it.

## 3. Requirements

| ID | Requirement | PRD |
|---|---|---|
| F1 | `getUserMedia` opens the front camera, 720p ideal, on HTTPS only. | FR-1 |
| F2 | MediaPipe Face Landmarker runs in `VIDEO` mode with `numFaces: 1`, about four times a second. It decides face found or not, and feeds `measure()`. | FR-3 |
| F3 | Removed: hair segmentation. No hair mask is computed and `hair_segmenter.tflite` is not shipped. | FR-4 |
| F4 | Removed: SVG style art and anchors. A style is a name and a text description in the catalog (TRD-04). | FR-2 |
| F5 | Removed: painting over the user's hair. | FR-4 |
| F6 | `measure()` returns face width to height and jaw to cheek width. `foreheadRatio` is always `null`, because it needed the hair mask. | FR-1 |
| F7 | Removed: the iOS CPU delegate rule applied to the segmenter only. | NFR-1 |
| F8 | The model file and the WASM runtime are served by the web container, not a CDN. | NFR-2 |
| F9 | `snapshot(video, raw)` returns a 768 px JPEG of the true, unmirrored frame. The preview is mirrored by CSS only. | FR-1 |
| N1 | Tracking runs at most every 250 ms, so it costs little on a phone. | NFR-1 |
| N2 | No frame or landmark leaves the browser. Only a snapshot taken on a tap does. | FR-1 |
| N3 | First load is about 8.0 MB: WASM 4.26 MB gzipped and the face model 3.76 MB. The 0.78 MB hair model is gone. | NFR-4 |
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
| `loadVision()` | none | a `FaceLandmarker` |
| `track(landmarker, video, ts)` | frame | landmarks or `null` |
| `measure(landmarks)` | one frame | `{ faceRatio, jawRatio, foreheadRatio: null }` |
| `snapshot(source, raw)` | video | 768 px JPEG blob |

## 6. Failure modes and limits

| Case | Behavior |
|---|---|
| Camera denied or missing | Message with the fix; the rest of the page works. |
| No face | "Face not found"; Try on and Find my match answer with the same message. |
| Model file fails to load | The page shows an error and a retry button. |
| Several faces | The first face MediaPipe returns is measured. The photo still shows everyone. |

## 7. Security and privacy

Frames, landmarks and masks never leave the browser. `snapshot()` runs only on a user tap. The camera stream stops when the page closes.

## 8. Verification

Ran 2026-12-04: `bun run check`, eslint and prettier are clean; 2 unit tests on `measure()` pass. The web image serves the face model at 3,758,596 bytes. On a still photo the landmarker found a face with 478 landmarks.

Not run: a real camera session on the new page, and any phone.

## 9. Open items

| # | Item | Evidence | Check by | Who decides | Status |
|---|---|---|---|---|---|
| 1 | Which two phones are the reference devices? | assumed | Pick two before rehearsal | Presenter | open |
| 2 | The face landmarker file `storage.googleapis.com/mediapipe-models/face_landmarker/face_landmarker/float16/latest/face_landmarker.task` exists and is 3,758,596 bytes. | ran (2026-12-04), HEAD request | Re-download at image build and check the size | Presenter | closed |
| 3 | The hair segmenter is no longer used or shipped. | ran (2026-12-04) | None | Presenter | closed |
| 4 | The `@mediapipe/tasks-vision` 1.3.0 WASM files are 14,936,533 bytes each, 4,261,254 gzipped. The loader fetches one of the two; which one is not checked. | ran (2026-12-04), file sizes only | Load the page and read the network panel | Presenter | open |
| 5 | Superseded: no per-frame drawing remains, so the 40 ms budget is gone. | ran (2026-12-04) | None | Presenter | closed |
| 6 | Superseded: styles have no anchors. | ran (2026-12-04) | None | Presenter | closed |
| 7 | `ADD <url>` in the web Dockerfile wrote the two model files with mode 600, so the nginx worker user got 403 and the camera never started. Fixed by `chmod -R a+rX` after the copy. The same build must not use `ADD --chmod`, because Cloud Build has no BuildKit. | ran (2026-12-04), 2 deploys | Re-run `curl -I` on both files after every web build | Presenter | closed |
| 8 | The page says "Face not found" when no face is in frame. Behavior with two faces is not checked. | read in code | Try two faces at rehearsal | Presenter | open |
| 9 | The flat overlay looked like a sticker in the first live run and on still photos, even after it was raised and widened. It is removed. | ran (2026-12-04), 1 live run and 2 photo checks | None | Presenter | closed |
| 10 | Decision: no live filter. One tap generates a photo of the user with the chosen haircut (TRD-04). The cost is 3 to 6 s per try and a cap of 5 per user. | ran (2026-12-04) | None | Presenter | closed |
