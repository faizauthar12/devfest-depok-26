# TRD-03: API, Firebase auth, Firestore, GCS

Status: planned, not built · PRD: [PRD-03](../prd/03-saved-looks-privacy.md)
Code (planned): `backend/cmd/main.go`, `backend/internal/{auth,store,httpapi}/`, `frontend/src/lib/firebase.ts`

## 1. Purpose and scope

The Go API shell: routing, sign-in check, data layout, upload limits. Out of scope: the Gemma call (TRD-02), render logic (TRD-04), infrastructure (TRD-05).

## 2. Requirements

| ID | Requirement |
|---|---|
| F1 | The browser signs in with Firebase Google sign-in and sends the ID token as `Authorization: Bearer`. |
| F2 | The API verifies the token on every `/api` call except `GET /api/catalog` and `GET /healthz`. No sessions, no custom claims. |
| F3 | The user id (`uid`) comes only from the verified token, never from the body or path. |
| F4 | Looks are Firestore documents `users/{uid}/looks/{id}`. A user's data is reachable only under their own `uid`. |
| F5 | Images are objects `looks/{uid}/{id}/snapshot.jpg` and `render.jpg` in one private bucket. |
| F6 | Images reach the browser only through `GET /api/looks/{id}/image/{kind}` after the owner check. No signed URLs. |
| F7 | Request bodies are capped (1 MB for images). Uploaded JPEGs are checked by magic bytes. |
| F8 | The runtime service account has the least roles: `datastore.user`, object admin on the one bucket, `secretmanager.secretAccessor` on the one secret. |
| F9 | Firestore documents carry `expiresAt`; a TTL policy deletes them. A bucket lifecycle rule deletes objects at the same age. |
| N1 | Auth failure is 401. A verification error is never treated as success. |
| N2 | The API logs uid and route, never image bytes or tokens. |

## 3. Design

```mermaid
flowchart LR
    T[ID token] --> V{Firebase Admin verify}
    V -->|ok, uid| H[handler]
    V -->|fail| X[401]
    H --> FS[(Firestore users/uid/looks)]
    H --> GCS[(bucket looks/uid/id)]
```

Firestore layout:

| Path | Fields |
|---|---|
| `users/{uid}` | `renders` int (successful renders used), `consentAt` timestamp |
| `users/{uid}/looks/{id}` | `styleId`, `analysis` map, `hasRender` bool, `createdAt`, `expiresAt` |

Key decisions:

- **Verify every call, no session cookie.** Stateless; a revoked token stops working at expiry.
- **No signed URLs.** They would need `serviceAccountTokenCreator` and a longer-lived leak. Image bytes through the API cost one hop and are small.
- **Path scoped by uid.** Isolation is the path, not a filter someone can forget.
- **TTL plus lifecycle.** Firestore TTL is not instant, so the API also ignores a look whose `expiresAt` has passed.
- **Open sign-in.** Any Google account may sign in. Each stack is one person's credits, so a user cap is dropped.

## 4. Interfaces

| Route | Auth | Purpose |
|---|---|---|
| `GET /healthz` | none | liveness |
| `GET /api/catalog` | none | catalog JSON |
| `POST /api/analyze` | yes | TRD-02 |
| `POST /api/looks` | yes | save a look (TRD-04) |
| `GET /api/looks` | yes | list own looks |
| `GET /api/looks/{id}/image/{kind}` | yes | `kind` is `snapshot` or `render` |
| `POST /api/looks/{id}/render` | yes | TRD-04 |
| `DELETE /api/looks/{id}` | yes | delete one |
| `DELETE /api/looks` | yes | delete all of the caller |

Errors share one JSON shape: `{ "error": "message" }`.

## 5. Verification

- Go test: middleware rejects a missing, bad or expired token; a look id from another uid returns 404.
- Rules for Firestore: deny all client access. The browser never talks to Firestore.

## 6. Options considered

| Option | Chosen | Why |
|---|---|---|
| Firebase Auth, Google provider | yes | Asked for; no password code. |
| Browser reads Firestore directly | no | A second set of rules to get wrong. |
| Signed URLs for images | no | Extra IAM role, longer leak window. |
