# TRD-03: API, auth and storage

Status: built on `final`, deployed to `faiz-devfest-depok-26` · Last verified: 2026-12-04
Code: `backend/cmd/`, `internal/api/`, `internal/services/`, `internal/repositories/`, `internal/models/`, `internal/apperr/`, `internal/utils/firebase_util.go`, `frontend/src/lib/auth.svelte.ts`, `frontend/src/lib/api.ts`
Source: PRD `../prd/03-account-privacy.md`

## 1. Purpose and scope

The Go API shape: layers, routes, token guard, Firestore and GCS layout, delete. Out of scope: the Gemma call (TRD-02), the render (TRD-04), infrastructure (TRD-05).

## 2. How it works today

Built. `registeredRoutes` in `internal/api/api.go` lists ten routes with an auth class. `guard` verifies the bearer token and puts the uid in the request context. Services never read a uid from a body or path.

## 3. Requirements

| ID | Requirement | PRD |
|---|---|---|
| F1 | The browser signs in with Firebase Google sign-in against the same project and sends the ID token as `Authorization: Bearer`. | FR-1 |
| F2 | The API verifies the token on every route except `authPublic` ones: `GET /healthz`, `GET /api/catalog`. It builds `firebase.NewApp` with `FIREBASE_PROJECT_ID`, then calls `VerifyIDToken`. It skips `VerifyIDTokenAndCheckRevoked`, which adds a user lookup per call, so a disabled user keeps access until the token expires. | FR-1 |
| F3 | `uid` comes only from the verified token, never from the body or path. | FR-2 |
| F4 | Every read and write passes `uid` from the principal down to the repository. A query without it is a bug. | FR-2 |
| F5 | Firestore: `users/{uid}` and `users/{uid}/looks/{id}`. GCS: `looks/{uid}/{id}/snapshot.jpg` and `render.jpg`. | FR-2 |
| F6 | Images reach the browser only through `GET /api/looks/{id}/image/{kind}` after the owner check. No signed URLs. | NFR-1 |
| F7 | Body caps and JPEG magic-byte checks apply at the handler. | FR-3 |
| F8 | Every route sits in `registeredRoutes` with an explicit `routeAuth`. A routing test asserts the table. | FR-1 |
| F9 | The runtime service account holds `datastore.user` and object admin on the one bucket. There is no secret. | NFR-1 |
| F10 | Looks carry `expiresAt`. A Firestore TTL policy and a bucket lifecycle rule delete them. The API treats an expired look as not found. | FR-5 |
| F11 | Delete one and delete all remove the look documents and both objects. | FR-6 |
| N1 | A verification error is 401, never an allow. | FR-1 |
| N2 | Logs use `log/slog`, hold uid and route, and never hold tokens, image bytes or the API key. | FR-3 |
| N3 | Delete all and a repeated delete are safe to repeat. `DELETE /api/looks` succeeds with nothing to remove; a repeated `DELETE /api/looks/{id}` answers 404001. | NFR-3 |

## 4. Design

```mermaid
flowchart LR
    T[ID token] --> V{Firebase Admin verify}
    V -->|ok, uid| H[api handler]
    V -->|fail| X[401001]
    H --> S[service]
    S --> R[repository]
    R --> FS[(Firestore)]
    S --> U[utils]
    U --> GCS[(GCS)]
```

Layering: `api` calls `services`; `services` call `repositories` and `utils`; the lower layers never import the upper.

| Layer | Path | Owns |
|---|---|---|
| Entry | `cmd/main.go`, `cmd/connection.go` | Mode `server`, connections, graceful drain. |
| API | `internal/api/` | Handlers `api_<area>.go`, token middleware, `registeredRoutes`. |
| Services | `internal/services/` | `NewXService` returns `IXService`; the struct is unexported; each repository is its own constructor parameter. |
| Repositories | `internal/repositories/` | Firestore access; `ITransactionRunner` for multi-document writes. |
| Models | `internal/models/` | One file per collection: `user_model.go`, `look_model.go`. |
| Utils | `internal/utils/` | Firebase Auth, GCS, Gemini wrappers. |
| DTOs | `internal/requests/`, `internal/responses/` | JSON shapes and envelopes. |

Key decisions:

- **Verify every call, no session.** Stateless; a revoked user stops at token expiry.
- **No signed URLs.** They need `serviceAccountTokenCreator` and leak for longer. Bytes through the API cost one hop.
- **Path scoped by uid.** Isolation is the path, not a filter someone forgets.
- **TTL plus a check.** Firestore TTL is not instant, so the API also hides expired looks.
- **Browser never talks to Firestore.** Rules deny all client access; there is one policy to get right.
- **Open sign-in.** A user cap is dropped; each stack has one owner.

## 5. Interfaces

| Route | Auth | Purpose |
|---|---|---|
| `GET /healthz` | `authPublic` | Liveness |
| `GET /api/catalog` | `authPublic` | Catalog JSON |
| `POST /api/analyze` | `authUser` | TRD-02 |
| `POST /api/looks` | `authUser` | TRD-04 |
| `GET /api/looks` | `authUser` | List own looks |
| `GET /api/looks/{id}/image/{kind}` | `authUser` | `kind` is `snapshot` or `render` |
| `POST /api/looks/{id}/render` | `authUser` | TRD-04 |
| `DELETE /api/looks/{id}` | `authUser` | Delete one |
| `DELETE /api/looks` | `authUser` | Delete all of the caller |

Success bodies are flat JSON via `RespondOK`, with no envelope. Failures are `responses.ErrorResponse` via `RespondError`; 5xx bodies read "Something Went Wrong". The HTTP status is the code's leading digits. Handlers carry swagger annotations; `go generate ./cmd` rebuilds `docs/`.

| Collection | Fields |
|---|---|
| `users/{uid}` | `renders` int, `consentAt` timestamp |
| `users/{uid}/looks/{id}` | `styleId`, `analysis`, `hasRender`, `createdAt`, `expiresAt` |

## 6. Failure modes and limits

| Case | Behavior |
|---|---|
| Missing, bad or expired token | 401001. |
| Look belongs to someone else | 404001, same as missing. |
| Firestore error | 500001; never treated as success. |
| Delete half done | The call is repeatable; objects with no document are removed by the bucket rule. |
| Cloud Run restart | In-memory rate limits reset. Nothing else is lost. |

## 7. Security and privacy

Default deny and fail closed. The uid scope is a trust boundary: no repository method takes a look id without a uid. Images are private. Consent time is stored on `users/{uid}`.

## 8. Verification

Ran 2026-12-04: `go vet` and `go test -race` pass. The route test asserts all ten routes and that only `/healthz` and `/api/catalog` are public. Every user route answers 401 for a missing, bad or wrong-scheme token. 

Repository tests ran on the real Firestore emulator at 97.6% coverage, including eight parallel render takes capped at three.

Ran on the deployed stack with a real Firebase ID token: consent gate 403 then 200, save 201, list, image fetch, delete all 204, list empty. A look id from another uid returns 404001 in the service tests.

Not run: a real Google sign-in popup in a browser.

## 9. Open items

| # | Item | Evidence | Check by | Who decides | Status |
|---|---|---|---|---|---|
| 1 | Firestore TTL deletes expired documents typically within 24 hours, and expired documents still appear in queries until then. So the API must hide them. | read in docs (2026-12-04) | Measure the delay after apply | Presenter | open |
| 2 | An abandoned object is removed only at 7 days by the bucket rule. | assumed | Check the lifecycle rule after apply | Presenter | open |
| 3 | Tokens are not checked for revocation; a disabled user keeps access until the token expires. | read in docs (2026-12-04) | None, an accepted risk | Presenter | open |
| 4 | Firestore and the bucket live in the project that runs the service. TTL deletes and the bucket need billing, now linked. | read online (2026-12-04) | None, a decision | Presenter | closed |
| 13 | Token verification from Cloud Run works with no credentials: a real ID token was accepted and a junk token got 401. Closes item 12 of TRD-05. | ran (2026-12-04), 11 calls | None | Presenter | closed |
| 14 | Repository statement coverage is 97.6%, below the 100% rule in `AGENTS.md`. The two missing lines are Firestore failures inside a transaction and a per-document delete, which need a faulty server to trigger. | ran (2026-12-04) | Decide: accept, or add a fault proxy | Presenter | open |
