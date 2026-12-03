# PRD-01: Live try-on filter

Status: planned, not built · TRD: [TRD-01](../trd/01-camera-and-overlay.md)

## 1. Overview

Point the phone or webcam at your face and see a hairstyle on your head, live, like a social media filter. The style sits on your real hairline and your own hair is hidden under it. Swap styles with one tap.

## 2. Users

| Actor | Wants |
|---|---|
| Attendee | Try styles on their own face in seconds, on their own phone, on venue wifi. |
| Presenter | A demo that works on stage and looks convincing from the back row. |

## 3. Goals and non-goals

Goals: 30 fps overlay on a mid-range phone; 12 styles (6 men, 6 women); a Men, Women or All toggle; the overlay follows head move, roll and distance; real hair hidden under the style.

Non-goals: photoreal live view (only the render button is photoreal, PRD-03); custom hair colour; beards; more than one face; gender guessing; native apps.

## 4. User journeys

1. Attendee opens the link, signs in with Google, allows the camera, sees themselves.
2. Picks "Women", taps "Wolf cut". The style appears on their head and follows it.
3. Turns their head left. The style turns with it. Their real short hair is not visible under a long style.
4. On a slow phone, turns off "hide my hair". The style stays, the real hair shows through.
5. Camera denied: a message says how to allow it. Nothing else breaks.

## 5. Requirements

| ID | Requirement |
|---|---|
| FR-1 | The camera preview and overlay run fully in the browser. No video leaves the device. |
| FR-2 | The catalog has 12 styles, each tagged men or women. The user picks Men, Women or All. The app never infers gender. |
| FR-3 | The overlay is anchored to the forehead, temples and head scale from face landmarks. |
| FR-4 | Hair segmentation hides the user's own hair under the overlay. A toggle turns it off. |
| FR-5 | No face found: the overlay hides and the screen says "face not found". |
| NFR-1 | 24 fps or better on an iPhone 12 or a 2022 mid-range Android over Chrome or Safari. |
| NFR-2 | Works on venue wifi. Models load once and are cached. |
| NFR-3 | Controls are keyboard reachable and labelled. The camera view has a text alternative. |

## 6. Options considered

| Option | Chosen | Why |
|---|---|---|
| Client landmarks plus pre-drawn flat SVG hair | yes | Free per frame, works offline of the API, honest about quality. |
| Server image model per frame | no | Not live, costs money per frame. |
| 3D hair meshes | no | Art cost far above a one-hour demo. |
