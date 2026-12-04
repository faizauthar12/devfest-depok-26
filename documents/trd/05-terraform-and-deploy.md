# TRD-05: Terraform and deploy

Status: proposed · Last verified: 2026-12-04 (design only, no code yet)
Code: `terraform/*.tf`, `terraform/secrets.sh`, `backend/Dockerfile`, `frontend/Dockerfile`, `frontend/nginx.conf.template`, `cloudbuild.yaml` (planned)
Source: PRD `../prd/05-workshop-self-deploy.md`

## 1. Purpose and scope

How an empty GCP project becomes a running stack. Terraform is split one file per GCP service. Out of scope: application behavior.

## 2. How it works today

None. New feature; nothing exists on `master`.

## 3. Requirements

| ID | Requirement | PRD |
|---|---|---|
| F1 | One GCP project per attendee, plus one Firebase project on the Spark plan that holds Authentication only. Variables: `project_id`, `firebase_project_id`, `region` (default `asia-southeast1`), `budget_amount`, `billing_account` (optional), `retention_days` (default 7). | FR-2 |
| F2 | Enable only the APIs in use in `project_id`: `run`, `cloudbuild`, `artifactregistry`, `secretmanager`, `firestore`, `apikeys`, `generativelanguage`, `billingbudgets`. Never disable on destroy. The Firebase project needs no API from Terraform. | FR-2 |
| F3 | One `<service>.tf` per GCP service; no `main.tf`, no modules. Names use `_`; values humans see use `-`. | FR-2 |
| F4 | Terraform creates, in `project_id`: Artifact Registry repo, bucket with a lifecycle rule, Firestore with a TTL policy on `expiresAt`, secret shell `gemini-api-key`, runtime and build service accounts. It creates nothing in the Firebase project. | FR-2 |
| F5 | Secret values never enter state. `secrets.sh` creates the restricted API key with `gcloud` and adds a secret version. | FR-2 |
| F6 | Cloud Run services are created by the first `cloudbuild.yaml` deploy, not by Terraform. | FR-2 |
| F7 | `devfest-web` and `devfest-api` are public; every API call is token checked. Both run with `max_instances = 2`. | FR-4 |
| F8 | nginx proxies `/api/` to the API URL and serves `/config.json` from the Firebase web config. | FR-2 |
| F9 | Google sign-in and the authorized domain are set by hand in the Firebase console, because the Firebase project is a separate Spark project that Terraform does not manage. | FR-2 |
| F10 | The budget alert is gated by `enable_budget` (a boolean, `count = var.enable_budget ? 1 : 0`). | FR-4 |
| F11 | `force_destroy = true` on the bucket and `deletion_protection = false` on Firestore make `terraform destroy` finish in one run. | FR-5 |
| F12 | Every resource carries a `#` comment saying why it exists and which code depends on it. | FR-2 |
| F13 | `*.tfvars` is gitignored; each env file is un-ignored with `!<env>.tfvars`. No secrets in tfvars or state. | FR-2 |
| F14 | The frontend builds with `adapter-static` and an SPA fallback, because nginx serves files and no Node server runs. `frontend/package.json` uses `adapter-auto` today. | FR-2 |
| N1 | Apply, secrets, build and sign-in click fit in 15 minutes. | NFR-1 |

## 4. Design

```mermaid
flowchart LR
    TF[terraform apply] --> P[APIs, registry, bucket, Firestore, accounts, secret shell]
    P --> SH[secrets.sh: API key into Secret Manager]
    SH --> CB[gcloud builds submit: build api and web, deploy both]
    CB --> CK[Console: enable Google sign-in]
    CK --> U[Open the web URL]
```

| File | Owns |
|---|---|
| `versions.tf`, `variables.tf`, `outputs.tf` | Provider, variables with `description`, `type`, `default`, `validation` in that order, outputs named `{name}_{type}_{attribute}`. |
| `platform.tf` | APIs, Artifact Registry, secret shell, service accounts and IAM, budget. |
| `firestore.tf` | Database and TTL policy. |
| `storage.tf` | Bucket and lifecycle rule. |

Order matters:

1. `terraform apply`.
2. `./secrets.sh <project_id>`.
3. `gcloud builds submit` with `cloudbuild.yaml` and the substitutions from `terraform output` (full command in section 4).
4. Enable the Google provider in Firebase Authentication.
5. Open `web_url`.

Key decisions:

- **Cloud Build owns the release.** Terraform owns what does not change per release.
- **API deploys first, web second.** `cloudbuild.yaml` reads the API URL and passes it to nginx, so Terraform needs no URL.
- **Firebase config through substitutions.** The web config is public; `terraform output` feeds it into the build.
- **Build in each project.** Quotas are per project, so 100 builds do not collide.
- **Local state.** Cloud Shell disk is enough for a workshop. A GCS backend with a workspace per environment is the upgrade.
- **Runtime sizing** is 1 CPU, 512Mi, concurrency 20, request timeout 60 seconds.

## 5. Interfaces

```sh
cd terraform && terraform init && terraform apply -var project_id=<id>
./secrets.sh <id>
gcloud builds submit --config cloudbuild.yaml --project <id> --substitutions "$(terraform output -raw build_substitutions)" .
terraform destroy -var project_id=<id>
```

Outputs: `web_url`, `api_url`, `firebase_console_url`, `build_substitutions`. Check with `terraform fmt -check -recursive && terraform validate`.

### Accounts and keys

Gemini API key, in AI Studio:

1. Sign in at `aistudio.google.com` with a personal Google account and accept the terms.
2. Import the GCP project (Dashboard, Projects, Import projects), then open API keys and choose Create API key under that project.
3. Keys made in AI Studio are restricted to the Gemini API by default. An unrestricted key is rejected.
4. Gemma 4 and the Gemini Flash-Lite models are free tier and need no billing. The image models need billing on the project.
5. `secrets.sh` stores the key in Secret Manager. Never put it in the frontend or in Git.

Firebase, in the console (a separate non-production project on the Spark plan, Authentication only, no Terraform):

1. Open `console.firebase.google.com`, choose Add project, then pick the existing GCP project. Skip Analytics.
2. Build, Authentication, Get started, Sign-in method, enable Google, set a support email, Save.
3. Authentication, Settings, Authorized domains: add the `web_url` host after the first deploy.
4. Project settings, General, Your apps, add a web app. Copy the config (public values) into the build substitutions.
5. Do not link billing to this project and do not create Firestore or Storage in it. Linking billing makes it Blaze. Cloud Storage for Firebase is unavailable on Spark.
6. Terraform-managed sign-in needs Identity Platform and the Blaze plan, so it is not used.

## 6. Failure modes and limits

| Case | Behavior |
|---|---|
| Billing not linked | Apply fails on the first API; the checklist catches it. |
| API key step fails | The secret has no version; the API service fails to start with a clear log line. |
| Sign-in click skipped | The page loads and sign-in errors; the checklist lists it. |
| Org policy blocks public Cloud Run | Deploy succeeds, the URL answers 403; use the fallback URL. |
| Secret rotated | Add a version, then deploy a new revision; the secret is read at start. |

## 7. Security and privacy

Least roles. The runtime account gets `datastore.user`, object admin on one bucket and `secretAccessor` on one secret. The build account gets registry writer, `run.admin` and `actAs` on the runtime account. The API key is restricted to `generativelanguage.googleapis.com`.

Do not `apply` or `push` unless asked.

## 8. Verification

Nothing has run yet; every check below is planned.

- `terraform fmt -check -recursive`, `terraform validate` and `terraform plan` on the presenter project.
- Rehearse on a fresh project and record apply, build and click times here. Not done yet.
- The presenter stack is a normal run of this same code.

## 9. Open items

| # | Item | Evidence | Check by | Who decides | Status |
|---|---|---|---|---|---|
| 1 | The deterministic URL `https://SERVICE_NAME-PROJECT_NUMBER.REGION.run.app` is documented. It exists only when the DNS label is 63 characters or fewer. | read in docs (2026-12-04) | Compare with `gcloud run services describe` on a fresh project | Presenter | open |
| 2 | Terraform can enable Google sign-in with `google_identity_platform_default_supported_idp_config`, but it needs a hand-made OAuth client id and secret (the secret would enter state) and the Blaze plan. The Firebase console click needs neither. | read in docs (2026-12-04) | None, a decision: keep the console click | Presenter | open |
| 3 | nginx gzips `application/wasm`, so first load stays near 8.8 MB (TRD-01 N3). | assumed | `curl -I -H 'Accept-Encoding: gzip'` on the web URL | Presenter | open |
| 4 | The total deploy time fits 15 minutes. | assumed | Stopwatch on a fresh project; write the result into section 8 | Presenter | open |
| 5 | State is local. A GCS backend is the upgrade if a stack is kept. | assumed | None, a decision | Presenter | open |
| 6 | Alerts beyond the budget are not planned. | assumed | None, a decision | Presenter | open |
| 7 | The AI Studio key (prefix `AQ.`) works for `generateContent` on Gemma and `gemini-3.5-flash-lite`. It is not a `gcloud` restricted standard key. `secrets.sh` should store the AI Studio key, not create one. | ran (2026-12-04), 20 calls | Decide: store the AI Studio key, or create a Cloud key and retest | Presenter | open |
| 8 | Authentication in `faiz-devfest-depok-26` is not initialised: Identity Toolkit returns CONFIGURATION_NOT_FOUND on 3 probes, 2 of them after the first note. Click Get started, enable Google. | ran (2026-12-04), 5 probes | Re-run the probe after the click | Presenter | open |
| 9 | Firestore in `faiz-devfest-depok-26` answers 403 PERMISSION_DENIED with the web key. It stays unused on purpose: data lives in `project_id`. | ran (2026-12-04), 2 probes | None, a decision | Presenter | closed |
| 10 | Cloud Run, Cloud Build, Secret Manager and Artifact Registry need billing on the project. On 2026-12-04 `faiz-devfest-depok-26` had billing disabled, and both billing accounts on `faizauthar@gmail.com` (`01C13D-82AB07-AB3344`, `01CAC5-737E28-5E5C3D`) were closed. The project is the Firebase project too, so one billed project replaces the Spark split. | ran (2026-12-04), 4 gcloud calls | Open or reopen a billing account, redeem the event credit on it, link it to the project | Presenter | open |
| 11 | Firebase Authentication on Spark has no daily active user limit unless the project is upgraded to Identity Platform (then 3,000 per day). 100 attendees fit either way. Sign-in creation is limited to 100 accounts per hour per IP, and venue wifi may share one IP. | read in docs (2026-12-04) | Watch for `auth/too-many-requests` at rehearsal | Presenter | open |
| 12 | The backend verifies tokens against `FIREBASE_PROJECT_ID` with no credentials. Public certificates need none, but this was not run. | assumed | Call `VerifyIDToken` from Cloud Run with a real token | Presenter | open |
