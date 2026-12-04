# PRD-05: Workshop and self-deploy

Status: in build · Last updated: 2026-12-04
Owner: Muhammad Alfaiz Khisma Authar (presenter)
Source: workshop planning session, 2026-12-04
Related: TRD `../trd/05-terraform-and-deploy.md`

## 1. Overview

A 60 minute session for about 100 people. The presenter demos and explains; nobody live-codes. Each attendee ends with their own working copy in their own GCP project, paid by claimed credits.

## 2. Problem

A hands-on cloud session fails when 100 people share one stack: one bill, one quota, one point of failure. Each attendee needs their own copy in their own project without a long setup.

## 3. Goals and non-goals

| Goals | Non-goals |
|---|---|
| G1. a short path from empty project to running app | NG1. live coding |
| G2. a credit-claim walkthrough | NG2. a shared central stack as the main path |
| G3. a presenter stack as fallback | NG3. production hardening |
|  | NG4. keeping the stack after the event |

## 4. Users

| User | What they do | What they need |
|---|---|---|
| Attendee | Prepares one billed GCP project that also holds Firebase, runs the deploy steps, destroys after | Leave with a deployed app and know how the pieces fit. |
| Presenter | Runs the agenda and the fallback stack | A fixed agenda and a fallback for people who are not ready. |

## 5. Current and expected behavior

Today: none. This is new; `master` holds only documents and a scaffold.

Expected flow:

1. Before the event the attendee follows the checklist: project, billing, credits, Cloud Shell, repo cloned.
2. In the room they run `terraform apply`, then `gcloud builds submit`.
3. They enable Google sign-in in the Firebase console and open the URL.
4. An attendee without billing opens the presenter URL instead.
5. After the event they delete both Cloud Run services, then run `terraform destroy`.

## 6. User stories

- As an attendee, I want my own working copy so that I keep what I deployed.
- As a presenter, I want a fallback URL so that someone without billing still sees the demo.

## 7. Requirements

IDs are permanent. Priorities are proposed; the presenter has not confirmed them.

### Functional

| ID | Requirement | Priority | Acceptance criteria |
|---|---|---|---|
| FR-1 | A published checklist covers project, billing, credits and Cloud Shell. The presenter explains the credit claim. | Must (proposed) | Given the checklist, when an attendee follows it, then their GCP project has billing linked and credits claimed, and Firebase added to it, before the session. |
| FR-2 | Deploy is `terraform apply`, `gcloud builds submit`, one console click, open the URL. | Must (proposed) | Given a fresh project, when the deploy steps run in order, then the web URL answers and sign-in works. |
| FR-3 | A presenter stack from the same Terraform is the fallback. | Must (proposed) | Given the presenter project, then the same Terraform and `cloudbuild.yaml` produce the fallback stack. |
| FR-4 | Each stack caps spend: 5 generated photos per user, 300 a day per stack, 2 instances per service, a budget alert. | Must (proposed) | Given a deployed stack, then `max_instances` is 2 on both services and a budget alert exists. |
| FR-5 | The README ends with `terraform destroy`. | Must (proposed) | Given the README, then its last section is `terraform destroy`. |

### Non-functional

| ID | Requirement | Priority | How we check it |
|---|---|---|---|
| NFR-1 | Deploy fits the 15 minute block. The rehearsal timing is written into TRD-05. | Should (proposed) | Rehearse on a fresh project with a stopwatch; the total is 15 minutes or less and is written into TRD-05. |

## 8. Constraints and assumptions

| # | Constraint or assumption | Evidence |
|---|---|---|
| C1 | Cloud Build quotas are per project, so 100 builds do not collide. | assumed |
| C2 | Builds start before the demo block. | assumed |
| C3 | The presenter rehearses once on a fresh project. | assumed |
| C4 | Renders use Vertex AI, billed through Cloud Billing, so no separate Gemini Prepay purchase is needed. | ran (2026-12-04), 2 renders |
| C5 | Cloud Run, Cloud Build and Secret Manager need billing on the project, and billing is linked on the presenter project. | ran (2026-12-04), gcloud |

## 9. Success metrics

| Metric | Today | Target | How measured |
|---|---|---|---|
| Attendees with a working URL by minute 60 | new | 80% (assumed) | Hand count at the end |
| Stacks destroyed within a week | new | 100% (assumed) | Billing export or a follow-up message |

## 10. Scope and delivery

In scope: the requirements above, built on branch `final`. Out of scope: the non-goals. The presenter gives the dates; none are invented here.

| Milestone | Date | Owner | Status |
|---|---|---|---|
| Event | 2026-12-05, 08:30 to 16:30 WIB, Gedung Dibaleka 2, Balaikota Depok (the venue changed from FT UI) | Presenter | read online (2026-12-04) |
| Checklist and credit-claim guide sent to attendees | TBD | Presenter | open |
| Code freeze on `final` | TBD | Presenter | open |
| Rehearsal on a fresh project | TBD | Presenter | open |

## 11. Decisions

| Decision | Why | Alternatives rejected |
|---|---|---|
| One stack per attendee | Real GCP flow; one person's spend cannot hit another. | Public prebuilt image (attendees build their own images) |
| One shared stack | Needs a user cap and one bill. |  |

## 12. Open questions and assumptions

| # | Question or assumption | Who decides | Status |
|---|---|---|---|
| Q1 | What is the real deploy time on a fresh project? Fill in after rehearsal. | Presenter | open |
| Q2 | Does an organization policy block public Cloud Run in some attendee projects? | Presenter | open |
| Q3 | The event date is 2026-12-05. | Organizer | closed |
| Q5 | The event is 2026-12-05, the day after this PRD was written. The stack is built and deployed once, but no attendee has used it. | Presenter | open |
| Q6 | Deployed once from this code: `terraform apply` added 22 resources, and four builds ran, two of them failed and were fixed. The 15 minute budget and a fresh-project run are not measured. | Presenter | open |
| Q7 | `terraform destroy` alone leaves both Cloud Run services running, because Cloud Build creates them and Terraform does not track them. The README now deletes them first. A real destroy has still never run. | Presenter | open |
| Q8 | Terraform's own budget alert stays off (`enable_budget` is false). The account already has a budget, and an alert does not stop spend. The daily photo cap does. | Presenter | closed |

## Run of show

| Min | Block |
|---|---|
| 0-10 | Concept: what Gemma can and cannot do; why the filter runs in the browser. |
| 10-30 | Architecture: PRD and TRD diagrams; `master` versus `final`. |
| 30-45 | Live demo on the presenter stack: filter, match, save, render. |
| 45-60 | Deploy, then `terraform destroy`. |
