# PRD-05: Workshop and self-deploy

Status: planned, not built · TRD: [TRD-05](../trd/05-terraform-and-deploy.md)

## 1. Overview

A 60 minute session for about 100 people. The presenter demos and explains; nobody live-codes. Each attendee ends with their own working copy in their own GCP project, paid by claimed credits.

## 2. Users

| Actor | Wants |
|---|---|
| Attendee | Leave with a deployed app and know how the pieces fit. |
| Presenter | A fixed agenda and a fallback for people who are not ready. |

## 3. Goals and non-goals

Goals: a short path from empty project to running app; a credit-claim walkthrough; a presenter stack as fallback.

Non-goals: live coding; a shared central stack as the main path; production hardening; keeping the stack after the event.

## 4. User journeys

1. Before the event the attendee follows the checklist: project, billing, credits, Cloud Shell, repo cloned.
2. In the room they run `terraform apply`, then `./secrets.sh`, then `gcloud builds submit`.
3. They enable Google sign-in in the Firebase console and open the URL.
4. An attendee without billing opens the presenter URL instead.
5. After the event they run `terraform destroy`.

## 5. Requirements

| ID | Requirement |
|---|---|
| FR-1 | A published checklist covers project, billing, credits and Cloud Shell. The presenter explains the credit claim. |
| FR-2 | Deploy is `terraform apply`, `./secrets.sh`, `gcloud builds submit`, one console click, open the URL. |
| FR-3 | A presenter stack from the same Terraform is the fallback. |
| FR-4 | Each stack caps spend: 3 renders per user, 2 instances per service, a budget alert of $5. |
| FR-5 | The README ends with `terraform destroy`. |
| NFR-1 | Deploy fits the 15 minute block. The rehearsal timing is written into TRD-05. |

## 6. System constraints

Cloud Build takes minutes per image and quotas are per project, so 100 builds do not collide. Builds start before the demo block. The presenter's own build is rehearsed once on a fresh project.

## 7. Options considered

| Option | Chosen | Why |
|---|---|---|
| One stack per attendee | yes | Real GCP flow; one person's spend cannot hit another. |
| One shared stack | fallback only | Needs a user cap and one bill. |
| Public prebuilt image | no | Attendees build their own images. |

## 8. Success metrics

- 80% of attendees reach a working URL within the block.
- Every stack is destroyed within a week.

## 9. Decisions

Local Terraform state, because Cloud Shell is enough for a workshop. Easy destroy on purpose, because credits matter more than data that expires in 7 days.

## 10. Open questions

- What is the real deploy time on a fresh project? Fill in after rehearsal.
- Does an organization policy block public Cloud Run in some attendee projects?

## Run of show

| Min | Block |
|---|---|
| 0-10 | Concept: what Gemma can and cannot do; why the filter runs in the browser. |
| 10-30 | Architecture: PRD and TRD diagrams; `master` versus `final`. |
| 30-45 | Live demo on the presenter stack: filter, match, save, render. |
| 45-60 | Deploy, then `terraform destroy`. |
