# PRD-02: Style matching

Status: planned, not built · TRD: [TRD-02](../trd/02-gemma-analysis.md)

## 1. Overview

One tap on "Find my match" sends one photo and a few face measurements to Gemma. Gemma describes face shape, hair type and texture, then ranks catalog styles with a reason each. A pick is one tap from the live filter.

## 2. Users

| Actor | Wants |
|---|---|
| Attendee | A believable answer in a few seconds, in plain words, that they can try now. |
| Presenter | A moment where an open model's output becomes a UI. |

## 3. Goals and non-goals

Goals: face shape, hair type, texture, density; top 3 styles with reasons; every style exists in the catalog.

Non-goals: gender, age, ethnicity or health inference; styles outside the catalog; hair colour advice; chat.

## 4. User journeys

1. Attendee picks "All", taps "Find my match", sees a spinner.
2. Result: "Oval face, wavy hair, medium density." Three cards, each with one sentence of reason.
3. Tapping a card switches the live overlay to that style.
4. Taps again within 5 seconds: "Please wait a moment."
5. Gemma returns an unusable answer: one automatic retry, then "Could not analyse, try again".

## 5. Requirements

| ID | Requirement |
|---|---|
| FR-1 | Nothing is sent until the user taps. |
| FR-2 | The request carries one JPEG frame of at most 768 px and the client measurements. |
| FR-3 | Gemma only sees catalog styles that match the Men, Women or All choice. |
| FR-4 | Every returned style id is checked against the catalog. An unknown id is dropped. |
| FR-5 | Face shape, hair type, texture and density come from fixed lists. |
| FR-6 | One analysis per user every 5 seconds. |
| NFR-1 | 8 seconds at most for 95% of requests. |
| NFR-2 | The prompt asks for visible hair and face only, never gender, age or ethnicity. |

## 6. System constraints

Gemma 4 takes image and text and returns text only. It cannot draw. The Gemini API key lives in Secret Manager and is read by the API service.

## 7. Options considered

| Option | Chosen | Why |
|---|---|---|
| Gemma 4 on the Gemini API | yes | Hosted, no GPU, fits the workshop theme. |
| Self-hosted Gemma on Cloud Run GPU | no | Minutes of cold start; GPU quota in 100 new projects. |
| Rules from landmarks only | no | No hair-type reading, no open-model story. |

## 8. Success metrics

- 95% of analyses return at least one valid pick.
- 95% finish within 8 seconds.

## 9. Decisions

The catalog validates the answer, not the model. Ratios go in the prompt, because they are steadier than a model guessing pixels. One retry only.

## 10. Open questions

- Does `gemma-4-26b-a4b-it` or `gemma-4-31b-it` read hair type better? Compare on five faces.
