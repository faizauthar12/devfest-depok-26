# Hairstyle try-on: DevFest Depok 2026 workshop

One-hour hands-on demo. The browser camera shows a live hairstyle filter. Gemma 4 reads the face and recommends styles from a fixed catalog. An image model renders one realistic result on request. Each attendee deploys their own copy with Terraform.

`master` holds these documents and the scaffold, nothing built. `final` holds the finished system; its documents flip to `as built` in the same commits as the code.

| Folder | Holds |
|---|---|
| [prd/](prd/README.md) | What it does, for whom, and why. |
| [trd/](trd/README.md) | How it is built, interfaces, invariants. |
| [templates/](templates/README.md) | PRD and TRD templates plus the agent guide. |

Sources checked 2026-12-04: Gemma 4 on the Gemini API (`gemma-4-26b-a4b-it`, `gemma-4-31b-it`; image and text in, text out), `gemini-3.1-flash-lite-image`, MediaPipe Face Landmarker and Hair Segmenter.
