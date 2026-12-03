# TRD-02: Gemma analysis and catalog validation

Status: planned, not built · PRD: [PRD-02](../prd/02-style-matching.md)
Code (planned): `backend/internal/analyze/`, `backend/internal/catalog/catalog.json`, `backend/internal/gemini/`

## 1. Purpose and scope

One endpoint turns a photo and measurements into a validated result. Out of scope: auth and storage (TRD-03), rendering (TRD-04).

## 2. Requirements

| ID | Requirement |
|---|---|
| F1 | `POST /api/analyze` takes a JPEG up to 1 MB, a gender filter (`men`, `women`, `all`) and the measurements. |
| F2 | The JPEG magic bytes are checked. A body over 1 MB is refused before it is read in full. |
| F3 | Measurement ratios are range-checked. Out of range is a 400. |
| F4 | The prompt contains only catalog styles allowed by the filter, with their id, name and suited face shapes and hair types. |
| F5 | The model is `gemma-4-26b-a4b-it` by default. The id comes from env `GEMMA_MODEL`. `gemma-4-31b-it` is the alternative. |
| F6 | The prompt asks for JSON only. Go parses it, checks every enum, and drops style ids not in the filtered catalog. |
| F7 | Zero valid picks, or unparseable output, triggers one retry. A second failure is a 502 with a plain message. |
| F8 | At most 3 picks are returned, ranked, each with a reason of 200 characters or less. |
| F9 | One call per user per 5 seconds, in memory. A second call inside the window is a 429. |
| N1 | 8 seconds at p95 end to end. |
| N2 | The prompt forbids gender, age and ethnicity. The response schema has no field for them. |

## 3. Design

```mermaid
sequenceDiagram
    participant B as Browser
    participant A as Go API
    participant G as Gemini API
    B->>A: POST /api/analyze (JPEG, filter, ratios, ID token)
    A->>A: verify token, rate limit, validate body
    A->>G: generateContent (Gemma 4, image and catalog prompt)
    G-->>A: JSON text
    A->>A: parse, check enums, drop unknown style ids
    alt invalid
        A->>G: retry once
    end
    A-->>B: analysis and ranked picks
```

Key decisions:

- **The catalog validates, not the model.** The model may only pick from ids it was given; Go rechecks. A made-up id never reaches the UI.
- **Ratios in the prompt.** Measured ratios are cheaper and steadier than asking a model to guess pixels.
- **One retry.** Output is text; formatting failures are normal. A second retry would double the wait.
- **In-memory rate limit.** With 2 instances the limit is approximate. Accepted: it protects one person's credits from button mashing, not from an attacker.
- **No model fallback chain.** One env var changes the model. A chain is code for a failure nobody has seen.

## 4. Interfaces

Request: multipart `image` (JPEG), field `filter`, field `measure` (JSON).

Response:

```json
{
  "faceShape": "oval",
  "hairType": "wavy",
  "hairTexture": "medium",
  "hairDensity": "medium",
  "picks": [{ "styleId": "curtains", "reason": "Soft sides balance an oval face." }]
}
```

Enums: `faceShape` oval, round, square, heart, oblong, diamond. `hairType` straight, wavy, curly, coily. `hairTexture` fine, medium, coarse. `hairDensity` thin, medium, thick.

Errors: 400 bad body, 401 no token, 413 too large, 429 too soon, 502 model failed.

## 5. Verification

- Go test: the validator drops unknown ids, rejects bad enums, caps picks at 3. A fake Gemini client returns canned text.
- One real call with the real key before `final` is tagged. Model id and JSON behaviour were not exercised when this was written.

## 6. Options considered

| Option | Chosen | Why |
|---|---|---|
| Prompt for JSON, validate in Go | yes | Works whether or not the model supports a schema mode. |
| Native response schema | later | Use it if `gemma-4-*` accepts it; Go validation stays. |
| Let the model name styles freely | no | Hallucinated styles. |
