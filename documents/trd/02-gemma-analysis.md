# TRD-02: Gemma analysis

Status: built on `final`, deployed to `faiz-devfest-depok-26` · Last verified: 2026-12-04
Code: `internal/api/api.go` (`postAnalyze`), `internal/services/analyze_service.go`, `internal/services/limiter.go`, `internal/utils/genai_util.go`, `internal/catalog/`
Source: PRD `../prd/02-style-matching.md`

## 1. Purpose and scope

One endpoint turns a photo and measurements into a validated result. Out of scope: sign-in and storage (TRD-03), rendering (TRD-04).

## 2. How it works today

Built. `postAnalyze` reads the JPEG and the measurements, `analyzeService` validates, rate limits and calls the model, then drops unknown style ids. The model call is `utils.Model.Text`. The catalog is embedded from `internal/catalog/catalog.json`.

## 3. Requirements

| ID | Requirement | PRD |
|---|---|---|
| F1 | `POST /api/analyze` takes a JPEG up to 1 MB, a filter (`men`, `women`, `all`) and the measurements. | FR-2 |
| F2 | The JPEG magic bytes are checked. A body over 1 MB is refused before it is read in full. | FR-2 |
| F3 | Measurement ratios are range-checked. Out of range is a 400. | FR-2 |
| F4 | The prompt lists only catalog styles allowed by the filter: id, name, suited face shapes and hair types. | FR-3 |
| F5 | The model comes from env `ANALYZE_MODEL`, default `gemma-4-26b-a4b-it-maas`. Env `ANALYZE_FALLBACK_MODEL`, default `gemini-3.5-flash-lite`, answers when Gemma returns 503 twice. The client is `google.golang.org/genai` with `BackendVertexAI`, location `global`, and the runtime service account. The older `github.com/google/generative-ai-go` is deprecated and not used. | FR-4 |
| F6 | The prompt asks for JSON only and sets `ResponseMIMEType: application/json`; `ResponseSchema` is added only if `gemma-4-*` accepts it. The service parses the text, checks every enum and drops style ids not in the filtered catalog. | FR-4, FR-5 |
| F7 | Zero valid picks or unparseable output triggers one retry. A 503 from the model triggers one retry after 2 seconds, then the same fallback model. A second failure is a 502. | FR-5 |
| F8 | At most 3 picks return, ranked, each with a reason of 200 characters or less. | FR-4 |
| F9 | One call per user per 5 seconds, held in memory. A call inside the window is a 429. | FR-6 |
| N1 | 8 seconds at p95 end to end. | NFR-1 |
| N2 | The prompt forbids gender, age and ethnicity. The response has no field for them. | NFR-2 |

## 4. Design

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

## 5. Interfaces

Request: multipart `image` (JPEG), `filter`, `measure` (JSON). Success body is flat JSON through `RespondOK`, with no `{message, data}` envelope.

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

## 6. Failure modes and limits

| Case | Behavior |
|---|---|
| Model returns prose | One retry, then 502001. |
| Unknown style id | Dropped. If none remain, retry then 502001. |
| Gemini API quota or outage | 502001; the live filter still works. |
| Request cancelled | The context stops the model call. |

## 7. Security and privacy

The prompt never asks for gender, age or ethnicity. The image is sent to the Gemini API only on user tap. Logs hold uid and route, never image bytes, tokens or the API key.

## 8. Verification

Ran 2026-12-04: `go test ./internal/services -race` passes at 100% statement coverage. Tests cover unknown and duplicate ids, the cap of three picks, a women's style dropped under the Men filter, bad enums, fenced JSON, one retry then the fallback, the per-user limit and a cancelled context.

Ran against live Vertex: Gemma with the shape written in the prompt (no schema) returned all five fields in 8 of 8 calls. On the deployed API one analyze call returned 200 with a valid shape. The test image was a cartoon, so quality on real faces is not judged.

## 9. Open items

| # | Item | Evidence | Check by | Who decides | Status |
|---|---|---|---|---|---|
| 1 | `gemma-4-26b-a4b-it` accepts a JPEG on the Gemini API. A 512 px synthetic face returned 200 in 2 to 10 s. `gemma-4-31b-it` returned 503 on its one try. The 400 reported on the forum did not appear. | ran (2026-12-04), 1 image, 1 key | Repeat with 5 real faces at rehearsal | Presenter | open |
| 2 | `gemma-4-26b-a4b-it` returns 503 UNAVAILABLE ("high demand") often. In 16 calls over about 4 minutes, 8 returned 200 and 8 returned 503. The retry must cover 503 with a short wait, and the UI needs a "busy, try again" message. | ran (2026-12-04), 16 calls | Re-run at the event hour; add one retry with 2 s backoff | Presenter | open |
| 3 | `gemini-3.5-flash-lite` with `responseSchema` returned 200 in 4.3 s with valid JSON that matched the enums. It is the fallback when Gemma is busy. | ran (2026-12-04), 1 call | Wire the fallback in `final` | Presenter | open |
| 4 | Gemma 4 with `responseMimeType: application/json` and `responseSchema` returned parseable JSON in every 200 response (6 of 6). The schema is accepted. Go validation and one retry stay, because 503 is the common failure, not bad JSON. | ran (2026-12-04), 6 parseable replies | None | Presenter | closed |
| 5 | The rate limit resets on restart. Accepted for a workshop. | assumed | None, a decision | Presenter | open |
| 5 | Gemma 4 on Vertex (`gemma-4-26b-a4b-it-maas`, location `global` only) returned 200 in 11 of 11 calls in 1.2 to 4.7 s, with no 503. It ignored `responseSchema` and `responseJsonSchema` and replied with `face` and `hair` keys instead of the five fields. Gemini Flash-Lite on Vertex followed the schema. | ran (2026-12-04), 11 calls | Prompt Gemma with the exact JSON shape in text, or keep Gemma on the AI Studio path | Presenter | open |
| 6 | Vertex bills to the project's Cloud Billing account and the event credit, with no Prepay wallet. `gemini-3.5-flash-lite` on Vertex with a schema returned valid JSON in 1.9 s. | ran (2026-12-04), 1 call | Check the billing report after the event | Presenter | open |
| 7 | Gemma is the default and Flash-Lite the fallback, both on Vertex with no response schema. The shape is written in the prompt and checked in code. | ran (2026-12-04), 8 calls | None | Presenter | closed |
