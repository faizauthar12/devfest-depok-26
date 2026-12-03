# PRD-02: Style matching

Status: planned, not built · TRD: [TRD-02](../trd/02-gemma-analysis.md)

## 1. Overview

One tap on "Find my match" sends one photo and a few face measurements to Gemma. Gemma describes face shape, hair type and texture, then ranks catalog styles with a reason each. The top picks are one tap from the live filter.

## 2. Users

| Actor | Wants |
|---|---|
| Attendee | A believable answer in under 8 seconds, in plain words, that they can try right now. |
| Presenter | A moment where the audience sees an open model's output become a UI. |

## 3. Goals and non-goals

Goals: face shape, hair type, hair texture, hair density, forehead height, ranked top 3 styles with reasons; every recommended style exists in the catalog.

Non-goals: gender, age, ethnicity or health inference; recommending styles outside the catalog; hair colour advice; chat.

## 4. User journeys

1. Attendee picks "All", taps "Find my match", sees a spinner for a few seconds.
2. Result: "Oval face, wavy medium-density hair, average forehead." Three cards: Curtains, Quiff, Shag, each with one sentence of reason.
3. Tapping a card switches the live overlay to that style.
4. Taps again within 5 seconds: "Please wait a moment."
5. Gemma returns an unusable answer: one automatic retry, then "Could not analyse, try again".

## 5. Requirements

| ID | Requirement |
|---|---|
| FR-1 | The user taps to analyse. Nothing is sent until then. |
| FR-2 | The request carries one JPEG frame of at most 768 px and the client measurements. |
| FR-3 | Gemma only sees catalog styles that match the user's Men, Women or All choice. |
| FR-4 | Every returned style id is checked against the catalog. An unknown id is dropped; fewer than one valid pick is an error. |
| FR-5 | Face shape, hair type, texture and density are values from fixed lists. |
| FR-6 | One analysis per user every 5 seconds. |
| NFR-1 | 8 seconds at most in the 95th percentile. |
| NFR-2 | The prompt says to describe visible hair and face only, never gender, age or ethnicity. |

## 6. Options considered

| Option | Chosen | Why |
|---|---|---|
| Gemma 4 on the Gemini API, key in Secret Manager | yes | Hosted, no GPU, matches the workshop theme. |
| Self-hosted Gemma on Cloud Run GPU | no | Cold start in minutes and GPU quota in 100 fresh projects. |
| Client-only rules from landmarks | no | No hair-type reading and no open-model story. |
