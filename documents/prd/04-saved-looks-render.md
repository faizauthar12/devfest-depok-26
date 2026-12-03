# PRD-04: Saved looks and realistic render

Status: planned, not built · TRD: [TRD-04](../trd/04-render-and-saved-looks.md)

## 1. Overview

A user can save a look: a snapshot of the live overlay and the analysis. They can ask for one realistic render of a style on their own photo. Each user gets 3 renders.

## 2. Users

| Actor | Wants |
|---|---|
| Attendee | Keep a few looks and see a realistic one. |
| Attendee, owner of the credits | A cap so one button mash does not burn them. |

## 3. Goals and non-goals

Goals: save and list looks; render realistic on request; 3 renders per user; a failed render costs nothing.

Non-goals: more than one render per look; sharing; editing a render; video.

## 4. User journeys

1. Saves "Curtains": a snapshot and the analysis are stored.
2. Opens "My looks" and sees the snapshot.
3. Taps "Render realistic". After 5 to 15 seconds an AI image appears beside the snapshot. "2 renders left."
4. Fourth try: "Live preview only". The filter still works.
5. A render fails: "Render failed, live preview still works". The counter does not drop.

## 5. Requirements

| ID | Requirement |
|---|---|
| FR-1 | Save needs consent, a valid catalog style id and an analysis. |
| FR-2 | Render sends the plain camera frame and the style name, not the overlay. |
| FR-3 | A user gets 3 successful renders. Deleting looks does not reset the count. |
| FR-4 | A failed or refused render does not count. |
| FR-5 | A look has at most one render. |
| FR-6 | The UI labels renders as AI generated. |
| NFR-1 | A render finishes in 15 seconds or less for 95% of requests. |
| NFR-2 | Two parallel render clicks cannot pass the cap. |

## 6. System constraints

The image model has no free tier; the project needs billing. Whether claimed credits cover Gemini API image output is unverified. Output carries a SynthID watermark.

## 7. Options considered

| Option | Chosen | Why |
|---|---|---|
| Plain frame plus style text | yes | An overlay in the input confuses the model. |
| Overlay in the input | no | Worse output. |
| Count after success | no | Parallel clicks beat the cap. |

## 8. Success metrics

- The fourth render attempt returns "Live preview only" in a test.
- A failed render leaves the count unchanged in a test.

## 9. Decisions

Cap by user, not globally, because each stack has one owner. Count first and give back on failure, because it is the only order that stops a race.

## 10. Open questions

- Do credits cover the image model? Check on a fresh claimed project before the event.
