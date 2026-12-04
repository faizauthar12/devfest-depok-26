# PRD-02: Style matching

Status: in build · Last updated: 2026-12-04
Owner: Muhammad Alfaiz Khisma Authar (presenter)
Source: workshop planning session, 2026-12-04
Related: TRD `../trd/02-gemma-analysis.md`

## 1. Overview

One tap on "Find my match" sends one photo and a few face measurements to Gemma. Gemma describes face shape, hair type and texture, then ranks catalog styles with a reason each. A pick is one tap from the live filter.

## 2. Problem

Picking a style that suits your face shape and hair type needs a stylist's eye. The live filter shows how a style looks, but not which one fits.

## 3. Goals and non-goals

| Goals | Non-goals |
|---|---|
| G1. face shape, hair type, texture, density | NG1. gender, age, ethnicity or health inference |
| G2. top 3 styles with reasons | NG2. styles outside the catalog |
| G3. every style exists in the catalog | NG3. hair colour advice |
|  | NG4. chat |

## 4. Users

| User | What they do | What they need |
|---|---|---|
| Attendee | Taps Find my match, reads the result, tries a pick | A believable answer in a few seconds, in plain words, that they can try now. |
| Presenter | Explains what the model sees and what it cannot do | A moment where an open model's output becomes a UI. |

## 5. Current and expected behavior

Today: none. This is a new product; nothing exists on `master` but documents and a scaffold.

Expected flow:

1. Attendee picks "All", taps "Find my match", sees a spinner.
2. Result: "Oval face, wavy hair, medium density." Three cards, each with one sentence of reason.
3. Tapping a card switches the live overlay to that style.
4. Taps again within 5 seconds: "Please wait a moment."
5. Gemma returns an unusable answer: one automatic retry, then "Could not analyse, try again".

## 6. User stories

- As an attendee, I want three styles that suit my face so that I do not browse all twelve.
- As a presenter, I want the answer to come from an open model so that I can show how a model output becomes a UI.

## 7. Requirements

IDs are permanent. Priorities are proposed; the presenter has not confirmed them.

### Functional

| ID | Requirement | Priority | Acceptance criteria |
|---|---|---|---|
| FR-1 | Nothing is sent until the user taps. | Must (proposed) | Given the page is open, when the user has not tapped, then no request to `/api/analyze` is made. |
| FR-2 | The request carries one JPEG frame of at most 768 px and the client measurements. | Must (proposed) | Given a tap, then the request holds one JPEG of at most 768 px and the measurements, and nothing else. |
| FR-3 | Gemma only sees catalog styles that match the Men, Women or All choice. | Must (proposed) | Given filter Women, then the prompt lists only women's styles. |
| FR-4 | Every returned style id is checked against the catalog. An unknown id is dropped. | Must (proposed) | Given the model returns an unknown style id, then the id is dropped and never shown. |
| FR-5 | Face shape, hair type, texture and density come from fixed lists. | Must (proposed) | Given a response with a face shape outside the list, then it is rejected and retried once. |
| FR-6 | One analysis per user every 5 seconds. | Must (proposed) | Given two taps within 5 seconds, then the second returns 429 and the UI says "Please wait a moment". |

### Non-functional

| ID | Requirement | Priority | How we check it |
|---|---|---|---|
| NFR-1 | 8 seconds at most for 95% of requests. | Should (proposed) | Time 20 calls on the presenter stack; 19 finish within 8 seconds. |
| NFR-2 | The prompt asks for visible hair and face only, never gender, age or ethnicity. | Should (proposed) | Read the prompt and the response schema: neither names gender, age or ethnicity. |

## 8. Constraints and assumptions

| # | Constraint or assumption | Evidence |
|---|---|---|
| C1 | Gemma 4 takes image and text and returns text only. It cannot draw. | read in docs (2026-12-04) |
| C2 | The Gemini API key lives in Secret Manager and is read by the API service. | assumed |
| C3 | Gemma 4 runs on Vertex AI under Cloud billing, where Google does not train on customer data. Abuse monitoring may still log prompts. | read in docs (2026-12-04) |
| C4 | Gemma 4 image requests worked on 2026-12-04 despite forum reports of 400 errors from 2026-11-01. The model often answers 503 "high demand". | ran (2026-12-04), 16 calls |

## 9. Success metrics

| Metric | Today | Target | How measured |
|---|---|---|---|
| Analyses with at least one valid pick | n/a (new) | 95% (assumed) | Count in the rehearsal log |
| Analyses finished within 8 seconds | n/a (new) | 95% (assumed) | Request timing in Cloud Run logs |

## 10. Scope and delivery

In scope: this PRD's requirements, built on branch `final`. Out of scope: the non-goals above. Dates: see the milestone table in PRD-05, section 10.

## 11. Decisions

| Decision | Why | Alternatives rejected |
|---|---|---|
| Gemma 4 on the Gemini API | Hosted, no GPU, fits the workshop theme. | Self-hosted Gemma on Cloud Run GPU (minutes of cold start; gpu quota in 100 new projects); Rules from landmarks only (no hair-type reading, no open-model story) |

## 12. Open questions and assumptions

| # | Question or assumption | Who decides | Status |
|---|---|---|---|
| Q1 | Which reads hair type better, `gemma-4-26b-a4b-it` or `gemma-4-31b-it`? Compare on five faces. | Presenter | open |
| Q2 | At the event hour, does Gemma 4 stay available? The fallback `gemini-3.5-flash-lite` answers when it does not. | Presenter | open |
| Q4 | Built. One deployed analyze call returned a valid answer on a cartoon image. Quality on real faces is not judged. | Presenter | open |
