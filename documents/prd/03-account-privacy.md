# PRD-03: Account and privacy

Status: planned, not built · TRD: [TRD-03](../trd/03-api-auth-storage.md)

## 1. Overview

Users sign in with Google. A short consent line says what leaves the phone, where it is stored and for how long. Everything a user stores is private to them, expires in 7 days and can be deleted at any time.

## 2. Users

| Actor | Wants |
|---|---|
| Attendee | Know what is stored, and erase it. |
| Presenter | Say "it deletes itself" and be right. |

## 3. Goals and non-goals

Goals: Google sign-in; one-time consent; per-user isolation; 7 day expiry; delete one or all.

Non-goals: other sign-in providers; sharing; public galleries; admin tools; keeping data past 7 days.

## 4. User journeys

1. Attendee taps "Sign in with Google" and lands on the camera page.
2. First tap on "Find my match" or "Save": the consent line appears. They accept once.
3. Opens "My looks" and sees only their own.
4. Taps "Delete all my looks". Everything is gone from the list and from storage.
5. Does nothing for 7 days. Their data is gone.

## 5. Requirements

| ID | Requirement |
|---|---|
| FR-1 | Only a signed-in user can analyse, save, render, list or delete. |
| FR-2 | A user sees only their own looks. |
| FR-3 | Only a frame the user taps is sent. Camera video never leaves the browser. |
| FR-4 | Consent is recorded before the first analyse or save. Without it the app asks again. |
| FR-5 | Looks and images expire after 7 days. The value is a Terraform variable. |
| FR-6 | Delete one and delete all remove the record and its images. |
| NFR-1 | Images are never public. They load only through the API with the user's token. |
| NFR-2 | `terraform destroy` removes everything in the project. |

## 6. System constraints

Firebase Auth issues the identity. The Google provider needs one console click, because Terraform cannot create its OAuth client. Firestore TTL deletes late, so the API also ignores expired looks.

## 7. Options considered

| Option | Chosen | Why |
|---|---|---|
| Firebase Auth, Google | yes | Asked for; no password code. |
| Anonymous session token | no | Weaker story for a GCP demo. |
| Allowlist of emails | no | A public workshop, not a private tool. |

## 8. Success metrics

- No user can read another user's look in a test.
- A deleted look returns 404 and its objects are gone.

## 9. Decisions

Open sign-in for any Google account, because each stack is one person's credits. 7 days, because people may look after the event, but faces have no reason to stay.

## 10. Open questions

- Does the consent text need an Indonesian version? Ask before the event.
