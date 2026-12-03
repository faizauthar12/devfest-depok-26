# PRD-03: Saved looks, realistic render, privacy

Status: planned, not built · TRD: [TRD-03](../trd/03-api-auth-storage.md), [TRD-04](../trd/04-render-and-saved-looks.md)

## 1. Overview

A user can save a look: a snapshot of the live overlay plus the analysis. They can also ask for one realistic render of a style on their own photo. Looks are private, expire in 7 days and can be deleted at any time.

## 2. Users

| Actor | Wants |
|---|---|
| Attendee | Keep a few looks, see them later, delete them. |
| Attendee, privacy | Know what leaves the phone, and be able to erase it. |

## 3. Goals and non-goals

Goals: opt-in saving; a visible consent line; per-user ownership; 7 day expiry; delete one or all; 3 renders per user.

Non-goals: sharing links; public galleries; looks that outlive 7 days; moderation tooling; export to other sites.

## 4. User journeys

1. First tap on "Find my match" or "Save": a short line says what is sent, where it is stored and for how long. The user accepts once.
2. Saves "Curtains": the app stores the overlay snapshot and the analysis.
3. Opens "My looks": sees the snapshots.
4. Taps "Render realistic" on one: waits 5 to 15 seconds, then sees an AI image beside the snapshot. The counter shows 2 of 3 left.
5. The fourth try shows "Live preview only", the live filter still works.
6. A render fails: "Render failed, live preview still works". The counter does not drop.
7. Taps "Delete all my looks". Everything is gone from the list and from storage.

## 5. Requirements

| ID | Requirement |
|---|---|
| FR-1 | Only a signed-in user can analyse, save, render, list or delete. Each sees only their own looks. |
| FR-2 | Camera frames stay in the browser. Only a frame the user taps (Find my match, Save, Render) is sent. |
| FR-3 | Saved looks and their images expire after 7 days. The value is a Terraform variable. |
| FR-4 | Delete one look and delete all remove the document and its images. |
| FR-5 | A user gets 3 successful renders. A failed render does not count. |
| FR-6 | Rendered images are labelled as AI generated in the UI. |
| NFR-1 | Images are never public. They load only through the API with the user's token. |
| NFR-2 | `terraform destroy` removes everything in the project. |

## 6. Options considered

| Option | Chosen | Why |
|---|---|---|
| Save snapshot plus analysis, opt-in | yes | The demo needs something to show; consent is explicit. |
| Save only the style choice | no | Nothing to look at. |
| Keep indefinitely | no | Face photos have no reason to outlive the event. |
