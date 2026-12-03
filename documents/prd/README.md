# Product Requirements Documents

Product-side counterpart of `documents/trd/`. A PRD says what a feature must do for whom and why; its TRD says how the code does it. Same numbering: PRD-NN pairs with TRD-NN.

## Documents

| # | PRD | TRD | Feature |
|---|---|---|---|
| 01 | [Try-on filter](01-tryon-filter.md) | [TRD-01](../trd/01-camera-and-overlay.md) | A live hairstyle on your own head in the camera |
| 02 | [Style matching](02-style-matching.md) | [TRD-02](../trd/02-gemma-analysis.md) | Gemma reads the face and ranks catalog styles |
| 03 | [Account and privacy](03-account-privacy.md) | [TRD-03](../trd/03-api-auth-storage.md) | Google sign-in, consent, 7 day expiry, delete |
| 04 | [Saved looks and render](04-saved-looks-render.md) | [TRD-04](../trd/04-render-and-saved-looks.md) | Save a look, one realistic render, 3 per user |
| 05 | [Workshop and self-deploy](05-workshop-self-deploy.md) | [TRD-05](../trd/05-terraform-and-deploy.md) | The 60 minute session; every attendee deploys their own stack |

## Template

Adapted from the same ten-section outline as the telemetry backend:

1. Overview: one paragraph, the problem and the value
2. Users: who touches the feature and what they want
3. Goals and non-goals
4. User journeys: numbered steps per actor
5. Functional requirements `FR-n` and non-functional `NFR-n`; IDs are permanent, never renumbered
6. System constraints: what the existing system forces on the feature
7. Options considered: table of alternatives with the chosen one marked
8. Success metrics
9. Decisions: what was chosen, why, what was rejected
10. Open questions

## Conventions

- **Status line.** `as shipped` or `planned, not built`. Future work beyond the plan sits under Open questions.
- **Short paragraphs.** Under 300 characters; tables for detail.
- **Same commit.** A behavior change updates the PRD, the TRD, `AGENTS.md` and `CHANGELOG.md` together.
- **Audience.** Product and engineering together. Plain words; code symbols only when they are the feature's name.
