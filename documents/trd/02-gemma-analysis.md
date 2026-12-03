# TRD-02: Gemma analysis

Status: planned, not built · PRD: [PRD-02](../prd/02-style-matching.md)
Code (planned): `internal/api/api_analyze.go`, `internal/services/analyze_service.go`, `internal/utils/gemini_util.go`, `internal/catalog/`

## 1. Purpose and scope

One endpoint turns a photo and measurements into a validated result. Out of scope: sign-in and storage (TRD-03), rendering (TRD-04).

## 2. Requirements

| ID | Requirement |
|---|---|
| F1 | `POST /api/analyze` takes a JPEG up to 1 MB, a filter (`men`, `women`, `all`) and the measurements. |
| F2 | The JPEG magic bytes are checked. A body over 1 MB is refused before it is read in full. |
| F3 | Measurement ratios are range-checked. Out of range is a 400. |
| F4 | The prompt lists only catalog styles allowed by the filter: id, name, suited face shapes and hair types. |
| F5 | The model is `gemma-4-26b-a4b-it` by default. Env `GEMMA_MODEL` changes it. |
| F6 | The prompt asks for JSON only. The service parses it, checks every enum and drops style ids not in the filtered catalog. |
| F7 | Zero valid picks or unparseable output triggers one retry. A second failure is a 502. |
| F8 | At most 3 picks return, ranked, each with a reason of 200 characters or less. |
| F9 | One call per user per 5 seconds, held in memory. A call inside the window is a 429. |
| N1 | 8 seconds at p95 end to end. |
| N2 | The prompt forbids gender, age and ethnicity. The response has no field for them. |

## 3. Design

```mermaid
sequenceDiagram
    participant B as Browser
    participant A as Go API
    participant G as Gemini API
    B->>A: POST /api/analyze
    A->>A: verify token, rate limit, validate body
    A->>G: generateContent with image and catalog prompt
    G-->>A: JSON text
    A->>A: parse, check enums, drop unknown style ids
    alt invalid
        A->>G: retry once
    end
    A-->>B: analysis and ranked picks
```

Key decisions:

- **The catalog validates, not the model.** The model sees only allowed ids; the service rechecks. A made-up id never reaches the UI.
- **Ratios in the prompt.** They are cheaper and steadier than asking a model to read pixels.
- **One retry.** Output is text, so format slips are normal. A second retry doubles the wait.
- **In-memory rate limit.** With 2 instances it is approximate. It protects one person's credits, not against an attacker.
- **No model fallback chain.** One env var changes the model. A chain is code for a failure nobody has seen.

## 4. Interfaces

Request: multipart `image` (JPEG), `filter`, `measure` (JSON). Success body is `responses.Response[AnalyzeResponse]`.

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

| Code | HTTP | Case |
|---|---|---|
| 400001 | 400 | Bad body or ratio out of range |
| 401001 | 401 | No or bad token |
| 403001 | 403 | No consent recorded |
| 413001 | 413 | Body over 1 MB |
| 429001 | 429 | Called inside the 5 second window |
| 502001 | 502 | Model failed twice |

## 5. Failure modes and limits

| Case | Behavior |
|---|---|
| Model returns prose | One retry, then 502001. |
| Unknown style id | Dropped. If none remain, retry then 502001. |
| Gemini API quota or outage | 502001; the live filter still works. |
| Request cancelled | The context stops the model call. |

## 6. Security and privacy

The prompt never asks for gender, age or ethnicity. The image is sent to the Gemini API only on user tap. Logs hold uid and route, never image bytes, tokens or the API key.

## 7. Verification

- `go test ./...` with a fake Gemini client: unknown ids dropped, bad enums rejected, picks capped at 3, retry happens once.
- Route table test (TRD-03) lists `/api/analyze` as `authUser`.
- One real call with the real key before `final` is tagged. Model id and JSON behavior are not yet exercised.

## 8. Open items

- Not built. Whether `gemma-4-*` supports a native response schema is unchecked; Go validation stays either way.
- The rate limit resets on restart.
