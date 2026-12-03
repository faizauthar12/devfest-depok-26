# Hairstyle try-on: DevFest Depok 2026 workshop

A one-hour hands-on demo. The browser camera shows a live hairstyle filter on your head. Gemma 4 reads your face and recommends styles from a fixed catalog. An image model renders one realistic result on request. Each attendee deploys their own copy to their own GCP project with Terraform and claimed credits.

Branches: `master` holds these documents and the scaffold, nothing built. `final` holds the finished system; its TRDs flip to "as built" in the same commits as the code.

| Folder | Holds |
|---|---|
| [prd/](prd/README.md) | What it does and why, in product terms. |
| [trd/](trd/README.md) | How it is built, interfaces, invariants. |

Sources checked 2026-12-04: Gemma 4 on the Gemini API (`gemma-4-26b-a4b-it`, `gemma-4-31b-it`: image and text in, text out), Nano Banana 2 Lite (`gemini-3.1-flash-lite-image`), MediaPipe Face Landmarker and Hair Segmenter.
