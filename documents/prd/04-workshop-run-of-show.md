# PRD-04: Workshop run-of-show and self-deploy

Status: planned, not built · TRD: [TRD-05](../trd/05-terraform-and-deploy.md)

## 1. Overview

A 60-minute session for about 100 people. The presenter demos and explains; nobody live-codes. Every attendee ends with their own working copy in their own GCP project, paid for by claimed credits.

## 2. Users

| Actor | Wants |
|---|---|
| Attendee | Leave with a deployed app and know how the pieces fit. |
| Presenter | A fixed agenda and a fallback when someone is not ready. |

## 3. Goals and non-goals

Goals: one command path from empty project to running app; the presenter explains how to claim credits; a fallback stack for attendees without billing.

Non-goals: live coding; shared central stack as the main path; production hardening; keeping the stack after the event.

## 4. Run of show

| Min | Block |
|---|---|
| 0-10 | Concept: what Gemma can and cannot do, why the filter is client side. |
| 10-30 | Architecture walk through the PRD and TRD diagrams, `master` versus `final`. |
| 30-45 | Live demo on the presenter stack: filter, match, save, render. |
| 45-60 | Deploy: `terraform apply`, `secrets.sh`, Cloud Build, Google sign-in click, open the URL. Then `terraform destroy`. |

The image builds take minutes. The presenter starts them before the demo block and returns to them at minute 45.

## 5. Requirements

| ID | Requirement |
|---|---|
| FR-1 | Before the event, attendees have a project with billing linked and credits claimed. The presenter explains the claim. A checklist is published. |
| FR-2 | Deploy is four steps plus one console click: `terraform apply`, `./secrets.sh`, `gcloud builds submit`, enable Google sign-in, open the URL. |
| FR-3 | A presenter-hosted stack from the same Terraform is the fallback URL. |
| FR-4 | Each stack caps spend: 3 renders per user, 2 instances per service, a $5 budget alert. |
| FR-5 | The README ends with `terraform destroy`. |
| NFR-1 | The presenter rehearses once on a fresh project and writes the timings into TRD-05. |

## 6. Options considered

| Option | Chosen | Why |
|---|---|---|
| One stack per attendee, own credits | yes | Shows the real GCP flow; one person's spend cannot hit another. |
| One shared stack | fallback only | Needs a user cap and one bill. |
| Public prebuilt image | no | Attendees build their own images with Cloud Build. Quotas are per project, so 100 builds do not collide. |
