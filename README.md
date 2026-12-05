# Hairstyle try-on: DevFest Depok 2026 workshop

Browser camera app that overlays hairstyles on your face. Gemma 4 reads the face and picks from a fixed catalog; an image model renders one photo. Svelte, Go and Terraform on GCP.

Design lives in [documents/](documents/README.md); diagrams in [architecture](documents/architecture.md). This branch (`master`) holds the documents and a scaffold only. The finished system is on `final`.

Slides: [Building a production app with one engineer and a handful of agents](https://docs.google.com/presentation/d/1eNwVpe8kkqjSMf3ashXmmEP3JYmXa3EVKtNTFwRtV4w/edit?usp=sharing).

## Agent setup

The workshop builds `final` from this scaffold with a coding agent. Install these once. `AGENTS.md` already tells the agent to use Context7 and Ponytail.

| Tool | What it does | Install |
|---|---|---|
| [mattpocock/skills](https://github.com/mattpocock/skills/tree/main) | Grilling, specs, TDD, bug diagnosis | `npx skills@latest add mattpocock/skills`, then run `/setup-matt-pocock-skills` in the repo |
| [ponytail](https://github.com/dietrichgebert/ponytail) | Smallest complete change, no extra code | Claude Code: `/plugin marketplace add DietrichGebert/ponytail`, then `/plugin install ponytail@ponytail` |
| [anti-slop](https://github.com/miqdadbadjuber/anti-slop) | Filters generic UI, copy and comments | `npx antislop-ai` |
| [humanizer](https://github.com/blader/humanizer) | Removes AI tells from prose | `npx skills add blader/humanizer --global --agent '*'` |
| [Context7](https://context7.com/) (MCP) | Current library docs in the agent's context | `npx ctx7 setup`, or add the MCP server `https://mcp.context7.com/mcp` by hand |

Each repo lists the command for other agents (Codex, Gemini CLI, Cursor). A free Context7 API key raises the rate limit; keep it out of the repo.

## Before the workshop

Do these once, on your own Google account, before the event. Link billing to your GCP project first.

### 1. Firebase (Google sign-in, same project)

Add Firebase to the same GCP project that runs the app and holds your billing. One project keeps sign-in, Firestore and the bucket together.

1. Open [console.firebase.google.com](https://console.firebase.google.com), choose Add project, and pick your existing GCP project. Skip Analytics.
2. Build, Authentication, click Get started (until you do, Identity Toolkit answers CONFIGURATION_NOT_FOUND), then Sign-in method. Enable Google, set a support email, Save.
3. Project settings, General, Your apps, add a web app. Copy the config values. They are public and go into the build.
4. After the first deploy: Authentication, Settings, Authorized domains, add the host of your web URL. Without it, sign-in fails with `auth/unauthorized-domain`.

Use the bucket Terraform makes, not Cloud Storage for Firebase. Open the app in Chrome or Safari, because in-app browsers such as Instagram often block the sign-in popup.

### 2. Vertex AI

Analysis and rendering run on Vertex AI in your billed project. It uses Cloud Billing and your event credit, so you do not buy Gemini Prepay credits. There is no API key to manage.

Terraform enables the API. Region must be `global`. A `us-central1` call for the Flash-Lite image model returned 404.

## Deploy

Run these on the `final` branch; `master` has no `terraform/` or `cloudbuild.yaml`.

From Cloud Shell, with the Firebase web values from step 1:

```sh
cd terraform && terraform init && terraform apply -var project_id=<id>
gcloud builds submit --config cloudbuild.yaml --project <id> --substitutions "$(terraform output -raw build_substitutions),_FIREBASE_API_KEY=<apiKey>,_FIREBASE_APP_ID=<appId>" .
```

## Tear down

Run this right after the event so credits stop. Cloud Build created the two Cloud Run services, so Terraform does not remove them. Delete them first.

```sh
gcloud run services delete devfest-web --region asia-southeast1 --project <id> --quiet
gcloud run services delete devfest-api --region asia-southeast1 --project <id> --quiet
cd terraform && terraform destroy -var project_id=<id>
```

This deletes every saved look. The bucket `<id>_cloudbuild` with build sources stays; delete it by hand.

## Cost

Nearly all cost is generated photos, about $0.034 each. The app stops at 5 photos per user and 300 a day for the whole stack, about $10 a day at most. Reset one user with `python3 scripts/reset_renders.py <id> <email>`.

Details are in [TRD-05](documents/trd/05-terraform-and-deploy.md) and [TRD-04](documents/trd/04-render-and-saved-looks.md).

## Sources

- [github/gitignore](https://github.com/github/gitignore)
