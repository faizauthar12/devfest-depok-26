# TRD-05: Terraform and deploy

Status: built on `final`, deployed to `faiz-devfest-depok-26` · Last verified: 2026-12-04
Code: `terraform/*.tf`, `backend/Dockerfile`, `frontend/Dockerfile`, `frontend/nginx.conf.template`, `cloudbuild.yaml` 
Source: PRD `../prd/05-workshop-self-deploy.md`

## 1. Purpose and scope

How an empty GCP project becomes a running stack. Terraform is split one file per GCP service. Out of scope: application behavior.

## 2. How it works today

Built and applied on `faiz-devfest-depok-26`: 22 resources created, none destroyed. Two Cloud Run services run: `devfest-api` and `devfest-web`. Both deployed through `cloudbuild.yaml`.

## 3. Requirements

| ID | Requirement | PRD |
|---|---|---|
| F1 | One billed GCP project per attendee, with Firebase added to it. Variables: `project_id`, `region` (default `asia-southeast1`), `budget_amount`, `billing_account` (optional), `retention_days` (default 7). | FR-2 |
| F2 | Enable only the APIs in use: `run`, `cloudbuild`, `artifactregistry`, `firestore`, `aiplatform`, `identitytoolkit`, `billingbudgets`, `cloudbilling`. Never disable on destroy. | FR-2 |
| F3 | One `<service>.tf` per GCP service; no `main.tf`, no modules. Names use `_`; values humans see use `-`. | FR-2 |
| F4 | Terraform creates: Artifact Registry repo, bucket with a lifecycle rule, Firestore with a TTL policy on `expiresAt`, runtime and build service accounts with their roles. | FR-2 |
| F5 | No API key and no secret exist. The runtime service account calls Vertex AI, so nothing secret enters state, Git or the build. | FR-2 |
| F6 | Cloud Run services are created by the first `cloudbuild.yaml` deploy, not by Terraform. | FR-2 |
| F7 | `devfest-web` and `devfest-api` are public; every API call is token checked. Both run with `max_instances = 2`. | FR-4 |
| F8 | nginx proxies `/api/` to the API URL and serves `/config.json` from the Firebase web config. | FR-2 |
| F9 | Google sign-in and the authorized domain are set by hand in the Firebase console. Terraform-managed sign-in needs a hand-made OAuth client and puts its secret in state. | FR-2 |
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
    P --> CB[gcloud builds submit: build api and web, deploy both]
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
2. `gcloud builds submit` with `cloudbuild.yaml` and the substitutions from `terraform output` (full command in section 5).
3. Enable the Google provider in Firebase Authentication.
4. Open `web_url`.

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
gcloud builds submit --config cloudbuild.yaml --project <id> --substitutions "$(terraform output -raw build_substitutions)" .
gcloud run services delete devfest-web --region asia-southeast1 --project <id> --quiet
gcloud run services delete devfest-api --region asia-southeast1 --project <id> --quiet
terraform destroy -var project_id=<id>
```

Outputs: `web_url`, `api_url`, `firebase_console_url`, `build_substitutions`. Check with `terraform fmt -check -recursive && terraform validate`.

### Accounts and keys

No API key is needed. Models run on Vertex AI under the runtime service account and bill through Cloud Billing.

Firebase, in the console (the same billed project, non-production, no Terraform):

1. Open `console.firebase.google.com`, choose Add project, then pick the existing GCP project. Skip Analytics.
2. Build, Authentication, Get started, Sign-in method, enable Google, set a support email, Save.
3. Authentication, Settings, Authorized domains: add the `web_url` host after the first deploy.
4. Project settings, General, Your apps, add a web app. Copy the config (public values) into the build substitutions.
5. With billing linked the project is on the Blaze plan. Authentication stays free up to 50,000 monthly active users. Use the GCP bucket from Terraform, not Cloud Storage for Firebase.

## 6. Failure modes and limits

| Case | Behavior |
|---|---|
| Billing not linked | Apply fails on the first API; the checklist catches it. |
| Sign-in click skipped | The page loads and sign-in errors; the checklist lists it. |
| Org policy blocks public Cloud Run | Deploy succeeds, the URL answers 403; use the fallback URL. |
| Vertex returns 403 | The runtime account lacks `aiplatform.user`; check IAM, then retry. |

## 7. Security and privacy

Least roles. The runtime account gets `aiplatform.user`, `datastore.user` and object admin on one bucket. The build account gets registry writer, `run.admin` and `actAs` on the runtime account.

Do not `apply` or `push` unless asked.

## 8. Verification

Ran 2026-12-04: `terraform validate`, `plan` (21 to create), `apply` (22 added, 0 destroyed) and four Cloud Build runs. After the fixes below the live web service serves the app at `/`, both model files, the gzipped WASM and `/config.json`, and `/api/` reaches the API.

Ran on the live stack: the 11 step API check in `scripts/smoke.py` passes, with a real Firebase ID token.

`terraform plan -destroy` ran on 2026-12-05 and lists 22 resources to destroy with no error. A real destroy has not run.

Not run: a fresh project from zero, the 15 minute deploy budget, a real sign-in in a browser, a phone.

## 9. Open items

| # | Item | Evidence | Check by | Who decides | Status |
|---|---|---|---|---|---|
| 1 | Cloud Run printed `https://devfest-web-z7yv22e7xq-as.a.run.app`, not the documented `SERVICE-PROJECT_NUMBER.REGION.run.app` form. Read `status.url` and never build the URL by hand. | ran (2026-12-04) | None, the build reads `status.url` | Presenter | closed |
| 2 | Terraform can enable Google sign-in with `google_identity_platform_default_supported_idp_config`, but it needs a hand-made OAuth client id and secret (the secret would enter state) and the Blaze plan. The Firebase console click needs neither. | read in docs (2026-12-04) | None, a decision: keep the console click | Presenter | open |
| 3 | nginx gzips `application/wasm`: the live response carries `content-encoding: gzip`. First load stays near 8.8 MB (TRD-01 N3). | ran (2026-12-04), HEAD request | None | Presenter | closed |
| 4 | The total deploy time fits 15 minutes. | assumed | Stopwatch on a fresh project; write the result into section 8 | Presenter | open |
| 5 | State is local. A GCS backend is the upgrade if a stack is kept. | assumed | None, a decision | Presenter | open |
| 6 | Alerts beyond the budget are not planned. | assumed | None, a decision | Presenter | open |
| 7 | Superseded: the AI Studio key is not used. All model calls go through Vertex with the runtime service account. | ran (2026-12-04) | None | Presenter | closed |
| 8 | Authentication is set up in `faiz-devfest-depok-26` (project number 955921663793, support email set). Google is enabled. `createAuthUri` answers 200, and authorized domains are `localhost`, `faiz-devfest-depok-26.firebaseapp.com` and `faiz-devfest-depok-26.web.app`. The Cloud Run host is not yet in the list. | ran (2026-12-04), 3 probes | Add the `web_url` host after the first deploy | Presenter | open |
| 9 | Firestore in `faiz-devfest-depok-26` answers 403 PERMISSION_DENIED with the web key. It stays unused on purpose: data lives in `project_id`. | ran (2026-12-04), 2 probes | None, a decision | Presenter | closed |
| 10 | Billing is linked: `faiz-devfest-depok-26` uses open account `01F4D2-058B4D-3F4EB2` ("Google Devfest Depok 2026", IDR, you hold `billing.admin`). Cloud Run, Cloud Build, Secret Manager and Artifact Registry can be used. One project now holds Firebase and the app, so the Spark split is gone. | ran (2026-12-04), 6 gcloud calls | None | Presenter | closed |
| 13 | The APIs in F2 are what Terraform enables with `disable_on_destroy = false`. `terraform plan` on `faiz-devfest-depok-26` shows them and 13 other resources to create, none to destroy. | ran (2026-12-04), plan | Re-run after `terraform apply` | Presenter | closed |
| 14 | A budget `Firebase Project faiz-devfest-depok-26` already exists on the account at 100,000 IDR a month, counting credits. Terraform's budget would add a second one. | ran (2026-12-04), Budgets API | Decide: reuse it, or create a smaller one for the render cost | Presenter | open |
| 15 | Closed: the Developer API wants a Prepay balance (402 on `generateContent`), so the app uses Vertex only. | ran (2026-12-04), 4 calls | None | Presenter | closed |
| 16 | `aiplatform.googleapis.com` is enabled and Vertex calls with the project owner's token worked. The Cloud Run runtime service account needs `roles/aiplatform.user`. A deployed render and analyze call both returned 200 under that account. | ran (2026-12-04), 17 calls and a deployed run | None | Presenter | closed |
| 11 | Firebase Authentication on Spark has no daily active user limit unless the project is upgraded to Identity Platform (then 3,000 per day). 100 attendees fit either way. Sign-in creation is limited to 100 accounts per hour per IP, and venue wifi may share one IP. | read in docs (2026-12-04) | Watch for `auth/too-many-requests` at rehearsal | Presenter | open |
| 12 | The backend verifies tokens against `FIREBASE_PROJECT_ID` with no credentials. A real token was accepted from Cloud Run. | ran (2026-12-04), 11 calls | None | Presenter | closed |
| 17 | The first web deploy failed: the build account had no `actAs` on the default compute account. `deploy-web` now passes `--service-account` with the runtime account, as `deploy-api` does. | ran (2026-12-04) | None | Presenter | closed |
| 18 | The nginx image shows its own welcome page at `/` unless `index.html` is deleted and `index 200.html` is set. A status check passed while the wrong page served, so checks must read the body. | ran (2026-12-04) | Check the page title after every web build | Presenter | closed |
| 19 | Model files fetched with `ADD <url>` had mode 600 and returned 403 from nginx. `chmod -R a+rX` fixes it, and `ADD --chmod` fails on Cloud Build because it needs BuildKit. | ran (2026-12-04) | Check both model files after every web build | Presenter | closed |
| 20 | `signJwt` needs `iam.serviceAccountTokenCreator`, which the project owner lacks by default. `scripts/smoke.py` needs it granted on `firebase-adminsdk-fbsvc` for the run, then removed. | ran (2026-12-04) | None | Presenter | closed |
| 21 | The web host was added to Firebase authorized domains by API call. Each attendee project needs the same step after its first deploy. | ran (2026-12-04) | Add to the checklist | Presenter | closed |
| 22 | `terraform destroy` does not remove `devfest-web` or `devfest-api`. Cloud Build creates them, so they are not in state (0 Cloud Run resources of 22). Delete both with `gcloud run services delete` first, or they keep running. | ran (2026-12-05), `plan -destroy` and `state list` | Run the full teardown once and record the result | Presenter | open |
| 23 | After a destroy, the `(default)` Firestore database id cannot be reused for about 5 minutes, so a re-apply must wait. The Cloud Build source bucket `<project>_cloudbuild` is also left behind. | read in docs (2026-12-05); bucket seen in build logs | Check both on the first real teardown | Presenter | open |
