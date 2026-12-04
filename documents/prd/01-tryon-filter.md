# PRD-01: Try-on filter

Status: in build · Last updated: 2026-12-04
Owner: Muhammad Alfaiz Khisma Authar (presenter)
Source: workshop planning session, 2026-12-04
Related: TRD `../trd/01-camera-and-overlay.md`

## 1. Overview

Point the phone or webcam at your face and see a hairstyle on your head, live, like a social media filter. The style sits on your hairline and your own hair is hidden under it. One tap swaps styles.

## 2. Problem

Hairstyle photos and catalogs show a style on a model, not on your face. People guess how a cut will sit on their own hairline until the barber has already cut. A phone camera filter can answer that in seconds.

## 3. Goals and non-goals

| Goals | Non-goals |
|---|---|
| G1. smooth live overlay | NG1. photoreal live view |
| G2. 12 styles (6 men, 6 women) | NG2. hair colour |
| G3. a Men, Women or All toggle | NG3. beards |
| G4. the style follows head move, tilt and distance | NG4. more than one face |
| G5. real hair hidden under it | NG5. gender guessing |
|  | NG6. native apps |

## 4. Users

| User | What they do | What they need |
|---|---|---|
| Attendee | Opens the link, picks Men, Women or All, taps styles | Try styles on their own face in seconds, on their own phone, on venue wifi. |
| Presenter | Runs the demo on stage | A demo that works on stage and reads from the back row. |

## 5. Current and expected behavior

Today: none. This is a new product; nothing exists on `master` but documents and a scaffold.

Expected flow:

1. Attendee opens the link, signs in with Google, allows the camera, sees themselves.
2. Picks "Women", taps "Wolf cut". The style appears on their head and follows it.
3. Turns their head. The style turns with it. Short real hair does not poke out under a long style.
4. On a slow phone, turns off "hide my hair". The style stays and the real hair shows.
5. Camera denied: a message says how to allow it. Nothing else breaks.

## 6. User stories

- As an attendee, I want to see a style on my own head live so that I can judge it before any cut.
- As a presenter, I want the demo to work on venue wifi so that the room sees it work.

## 7. Requirements

IDs are permanent. Priorities are proposed; the presenter has not confirmed them.

### Functional

| ID | Requirement | Priority | Acceptance criteria |
|---|---|---|---|
| FR-1 | Camera preview and overlay run in the browser. No video leaves the device. | Must (proposed) | Given the filter runs, when the network is cut after the page loads, then the preview keeps working and no video request leaves the browser. |
| FR-2 | The catalog has 12 styles, each tagged men or women. The user picks Men, Women or All. The app never infers gender. | Must (proposed) | Given the catalog loads, then it lists 12 styles tagged men or women, and the toggle shows only the chosen set. |
| FR-3 | The overlay anchors to forehead, temples and head scale from face landmarks. | Must (proposed) | Given a face is found, when the head turns or moves, then the style follows within one frame. |
| FR-4 | Hair segmentation hides the user's own hair under the overlay. A toggle turns it off. | Must (proposed) | Given hide-my-hair is on, then no real hair shows under the style; when off, it shows through. |
| FR-5 | No face found: the overlay hides and the screen says "Face not found". | Must (proposed) | Given no face is in frame, then the overlay hides and "Face not found" shows. |

### Non-functional

| ID | Requirement | Priority | How we check it |
|---|---|---|---|
| NFR-1 | 24 frames per second or better on an iPhone 12 or a 2022 mid-range Android. | Should (proposed) | Run the frame counter on both reference phones for 60 seconds; the average is 24 fps or higher. |
| NFR-2 | Models load once and are cached. Works on venue wifi. | Should (proposed) | Reload on the second visit with the network throttled; models come from cache. |
| NFR-3 | Controls are keyboard reachable and labelled. The camera view has a text alternative. | Should (proposed) | Tab through every control with the keyboard; each has a label and the camera view has a text alternative. |
| NFR-4 | First load transfers at most 10 MB and shows the first overlay within 15 seconds on venue wifi. | Should (proposed) | Size: measured 8.8 MB (C4). Time: load the page on a throttled link and time to first overlay. Both numbers are assumed budgets. |
| NFR-5 | A list of supported browsers exists and each journey passes on each one. | Should (proposed) | Run the section 5 journeys on every listed browser; iOS Safari runs the CPU segmenter. |

## 8. Constraints and assumptions

| # | Constraint or assumption | Evidence |
|---|---|---|
| C1 | Browsers allow the camera only on HTTPS; Cloud Run serves HTTPS. | assumed |
| C2 | In-app browsers (Instagram, LINE) often block Google sign-in popups, so attendees open the link in Chrome or Safari. | assumed |
| C3 | The hair segmenter scrambles GPU categories on iOS Safari, so iOS uses the CPU delegate. | read in docs (2026-12-04), an issue report |
| C4 | First load is about 8.8 MB if nginx gzips `.wasm`: WASM 4.26 MB gzipped (14.94 MB raw), face landmarker 3.76 MB, hair segmenter 0.78 MB. | ran (2026-12-04), file sizes only |

## 9. Success metrics

| Metric | Today | Target | How measured |
|---|---|---|---|
| Attendees who see a style on their head within 2 minutes | n/a (new) | 90% (assumed) | Hand count at the demo block |
| Frame rate on the reference phones | n/a (new) | 24 fps or higher (assumed) | Frame counter in the dev panel |

## 10. Scope and delivery

In scope: this PRD's requirements, built on branch `final`. Out of scope: the non-goals above. Dates: see the milestone table in PRD-05, section 10.

## 11. Decisions

| Decision | Why | Alternatives rejected |
|---|---|---|
| Client landmarks plus flat SVG hair | Free per frame, honest about quality. | Server image model per frame (not live; costs money per frame); 3D hair meshes (art cost far above a one-hour demo) |

## 12. Open questions and assumptions

| # | Question or assumption | Who decides | Status |
|---|---|---|---|
| Q1 | Closed: flat SVG quality was not good enough. Replaced by a generated photo. | Presenter | closed |
| Q2 | Which two phones are the reference devices? | Presenter | open |
| Q4 | Load size is measured (about 8.8 MB, see C4). Time to first overlay on venue wifi and the supported browser list are not set. | Presenter | open |
| Q3 | UI direction is not set: app name, logo, palette, typeface and the three dials (energy, rhythm, motion). Until `frontend/DESIGN.md` exists, any screen is a draft without direction. | Presenter | open |
| Q5 | The live overlay is removed. The presenter saw it and said it looked cartoonish. The product is now: camera, pick a style, tap, get a generated photo of yourself with that haircut. FR-3 and FR-4 no longer apply. | Presenter | closed |
| Q6 | This PRD's title and FR-1 to FR-5 still describe a live filter. They need a rewrite to match the generated photo. Until then section 12 and TRD-01 are the truth. | Presenter | open |
