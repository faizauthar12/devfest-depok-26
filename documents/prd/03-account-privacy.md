# PRD-03: Account and privacy

Status: in build · Last updated: 2026-12-04
Owner: Muhammad Alfaiz Khisma Authar (presenter)
Source: workshop planning session, 2026-12-04
Related: TRD `../trd/03-api-auth-storage.md`

## 1. Overview

Users sign in with Google. A short consent line says what leaves the phone, where it is stored and for how long. Everything a user stores is private to them, expires in 7 days and can be deleted at any time.

## 2. Problem

The app sends a face photo to a model and stores it. Without sign-in, consent, expiry and delete, a workshop demo would keep faces nobody asked it to keep.

## 3. Goals and non-goals

| Goals | Non-goals |
|---|---|
| G1. Google sign-in | NG1. other sign-in providers |
| G2. one-time consent | NG2. sharing |
| G3. per-user isolation | NG3. public galleries |
| G4. 7 day expiry | NG4. admin tools |
| G5. delete one or all | NG5. keeping data past 7 days |

## 4. Users

| User | What they do | What they need |
|---|---|---|
| Attendee | Signs in with Google, accepts consent, deletes looks | Know what is stored, and erase it. |
| Presenter | Tells the room the data deletes itself | Say "it deletes itself" and be right. |

## 5. Current and expected behavior

Today: none. This is a new product; nothing exists on `master` but documents and a scaffold.

Expected flow:

1. Attendee taps "Sign in with Google" and lands on the camera page.
2. First tap on "Find my match" or "Save": the consent line appears. They accept once.
3. Opens "My looks" and sees only their own.
4. Taps "Delete all my looks". Everything is gone from the list and from storage.
5. Does nothing for 7 days. Their data is gone.

## 6. User stories

- As an attendee, I want to know what is stored and for how long so that I can decide to use it.
- As an attendee, I want to delete everything in one tap so that nothing stays after the event.

## 7. Requirements

IDs are permanent. Priorities are proposed; the presenter has not confirmed them.

### Functional

| ID | Requirement | Priority | Acceptance criteria |
|---|---|---|---|
| FR-1 | Only a signed-in user can analyse, save, render, list or delete. | Must (proposed) | Given no token, when any `authUser` route is called, then the API answers 401. |
| FR-2 | A user sees only their own looks. | Must (proposed) | Given user A's look id, when user B asks for it, then the API answers 404. |
| FR-3 | Only a frame the user taps is sent. Camera video never leaves the browser. | Must (proposed) | Given the camera runs, then no frame is sent until the user taps Find my match, Save or Render. |
| FR-4 | Consent is recorded before the first analyse or save. Without it the app asks again. The consent line says photos sent for analysis may be used by Google to improve its products. | Must (proposed) | Given no consent record, when the user taps Save, then the consent line shows first and the call is refused with 403 until accepted. The line names that use. |
| FR-5 | Looks and images expire after 7 days. The value is a Terraform variable. | Must (proposed) | Given a look older than the retention value, then the API treats it as not found and storage removes it. |
| FR-6 | Delete one and delete all remove the record and its images. | Must (proposed) | Given Delete all, then the list is empty and the bucket has no objects under the user's path. |

### Non-functional

| ID | Requirement | Priority | How we check it |
|---|---|---|---|
| NFR-1 | Images are never public. They load only through the API with the user's token. | Should (proposed) | Request an image URL without a token; the API answers 401. The bucket has no public access. |
| NFR-2 | `terraform destroy` removes everything in the project. | Should (proposed) | Run `terraform destroy` on the presenter project; it finishes in one run. |
| NFR-3 | Delete all is safe to repeat: the second call succeeds and removes nothing. Delete one answers 404 on repeat, and the UI treats that as done. The Save button is disabled while a save is in flight. | Should (proposed) | Call Delete all twice and expect two successes; double tap Save and expect one request. |

## 8. Constraints and assumptions

| # | Constraint or assumption | Evidence |
|---|---|---|
| C1 | Firebase Auth issues the identity. | assumed |
| C2 | The Google provider needs one console click, because Terraform cannot create its OAuth client. | assumed |
| C3 | Firestore TTL deletes late, so the API also ignores expired looks. | assumed |
| C4 | Photos go to Vertex AI, where Google states it does not train on customer data without permission. Abuse monitoring may log prompts. | read in docs (2026-12-04) |
| C5 | Sign-in, Firestore and the bucket sit in one billed project. Firestore TTL deletes need billing, which is now linked. | read in docs (2026-12-04), ran (2026-12-04) |

## 9. Success metrics

| Metric | Today | Target | How measured |
|---|---|---|---|
| Cross-user reads that succeed | n/a (new) | 0 (assumed) | Go test and a manual check with two accounts |
| Objects left after Delete all | n/a (new) | 0 (assumed) | Bucket listing after delete |

## 10. Scope and delivery

In scope: this PRD's requirements, built on branch `final`. Out of scope: the non-goals above. Dates: see the milestone table in PRD-05, section 10.

## 11. Decisions

| Decision | Why | Alternatives rejected |
|---|---|---|
| Firebase Auth, Google | Asked for; no password code. | Anonymous session token (weaker story for a gcp demo); Allowlist of emails (a public workshop, not a private tool) |

## 12. Open questions and assumptions

| # | Question or assumption | Who decides | Status |
|---|---|---|---|
| Q1 | Does the consent text need an Indonesian version? | Presenter | open |
| Q5 | Built. Consent gate, token guard, delete one and delete all pass on the deployed API with a real token. A real Google sign-in in a browser has not run. The web host is in Firebase authorized domains. | Presenter | open |
