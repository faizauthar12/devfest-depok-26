# PRD-01: Try-on filter

Status: planned, not built · TRD: [TRD-01](../trd/01-camera-and-overlay.md)

## 1. Overview

Point the phone or webcam at your face and see a hairstyle on your head, live, like a social media filter. The style sits on your hairline and your own hair is hidden under it. One tap swaps styles.

## 2. Users

| Actor | Wants |
|---|---|
| Attendee | Try styles on their own face in seconds, on their own phone, on venue wifi. |
| Presenter | A demo that works on stage and reads from the back row. |

## 3. Goals and non-goals

Goals: smooth live overlay; 12 styles (6 men, 6 women); a Men, Women or All toggle; the style follows head move, tilt and distance; real hair hidden under it.

Non-goals: photoreal live view; hair colour; beards; more than one face; gender guessing; native apps.

## 4. User journeys

1. Attendee opens the link, signs in with Google, allows the camera, sees themselves.
2. Picks "Women", taps "Wolf cut". The style appears on their head and follows it.
3. Turns their head. The style turns with it. Short real hair does not poke out under a long style.
4. On a slow phone, turns off "hide my hair". The style stays and the real hair shows.
5. Camera denied: a message says how to allow it. Nothing else breaks.

## 5. Requirements

| ID | Requirement |
|---|---|
| FR-1 | Camera preview and overlay run in the browser. No video leaves the device. |
| FR-2 | The catalog has 12 styles, each tagged men or women. The user picks Men, Women or All. The app never infers gender. |
| FR-3 | The overlay anchors to forehead, temples and head scale from face landmarks. |
| FR-4 | Hair segmentation hides the user's own hair under the overlay. A toggle turns it off. |
| FR-5 | No face found: the overlay hides and the screen says "Face not found". |
| NFR-1 | 24 frames per second or better on an iPhone 12 or a 2022 mid-range Android. |
| NFR-2 | Models load once and are cached. Works on venue wifi. |
| NFR-3 | Controls are keyboard reachable and labelled. The camera view has a text alternative. |

## 6. System constraints

Browsers allow the camera only on HTTPS; Cloud Run gives that. In-app browsers (Instagram, LINE) often block Google sign-in popups, so attendees open the link in Chrome or Safari.

## 7. Options considered

| Option | Chosen | Why |
|---|---|---|
| Client landmarks plus flat SVG hair | yes | Free per frame, honest about quality. |
| Server image model per frame | no | Not live; costs money per frame. |
| 3D hair meshes | no | Art cost far above a one-hour demo. |

## 8. Success metrics

- 90% of attendees see a style on their head within 2 minutes of opening the link.
- Overlay holds 24 frames per second on the two reference phones.

## 9. Decisions

Flat SVG art, because photo assets bring licensing and size. Hair hiding is in v1, because without it the demo looks broken. Gender is a user toggle, because a wrong guess on stage is worse than a tap.

## 10. Open questions

- Is flat SVG quality good enough from the back row? Check at rehearsal.
