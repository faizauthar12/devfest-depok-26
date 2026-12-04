# Hairstyle try-on: DevFest Depok 2026 workshop

One-hour hands-on demo. The browser camera shows a live hairstyle filter. Gemma 4 reads the face and recommends styles from a fixed catalog. An image model renders one realistic result on request. Each attendee deploys their own copy with Terraform.

`master` holds these documents and the scaffold, nothing built. `final` holds the finished system; its documents flip to `as built` in the same commits as the code.

| Folder | Holds |
|---|---|
| [prd/](prd/README.md) | What it does, for whom, and why. |
| [trd/](trd/README.md) | How it is built, interfaces, invariants. |
| [templates/](templates/README.md) | PRD and TRD templates plus the agent guide. |

Sources checked 2026-12-04: Gemma 4 on the Gemini API (`gemma-4-26b-a4b-it`, `gemma-4-31b-it`; image and text in, text out), `gemini-nano-banana-2.1`, `gemini-3.5-flash-lite`, MediaPipe Face Landmarker and Hair Segmenter.

## Product type

Web app (Svelte) plus service/API (Go). Size: Small, one person, weeks. The documents are fuller than that size needs, on purpose: they are the talk material.

Checks skipped, each with a reason:

| Check | Why skipped |
|---|---|
| SEO | No public pages; every route needs sign-in except the catalog. |
| Offline sync | The live filter works offline once loaded; every API call needs the network and nothing is queued. |
| Session security | No cookies. Each call carries a Firebase ID token. |
| Observability beyond logs and a budget alert | The stack lives for a day and is destroyed after. |
| Binary size | No client binary ships. Model and WASM size is covered by PRD-01 NFR-4. |

Checks applied: authorization per resource (TRD-03), data retention and privacy (PRD-03), rate limiting (TRD-02, TRD-04), accessibility (PRD-01 NFR-3), page-load budget (PRD-01 NFR-4), browser support (PRD-01 NFR-5), repeat-safe calls (PRD-03 NFR-3).

## Evidence tags

Every unverified claim carries one tag, in the Evidence column of constraints and open items.

| Tag | Meaning |
|---|---|
| `assumed` | Believed, no source read, nothing run. |
| `read in docs (date)` | A current doc was read. Nothing was run. |
| `ran (date)` | Executed against the real service, with the date. |

Open items also name a Check by step. The Check by steps are the rehearsal checklist.
