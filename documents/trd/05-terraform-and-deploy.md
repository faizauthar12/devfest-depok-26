# TRD-05: Terraform, Cloud Build and deploy order

Status: planned, not built · PRD: [PRD-04](../prd/04-workshop-run-of-show.md)
Code (planned): `terraform/*.tf`, `terraform/secrets.sh`, `backend/Dockerfile`, `frontend/Dockerfile`, `frontend/nginx.conf.template`, `cloudbuild.yaml`

## 1. Purpose and scope

How one empty GCP project becomes a running stack. Follows `thipostable/terraform` conventions. Out of scope: application behaviour.

## 2. Requirements

| ID | Requirement |
|---|---|
| F1 | One GCP project per attendee. Variables: `project_id`, `region` (default `asia-southeast1`), `budget_amount` (default 5), `billing_account` (optional), `retention_days` (default 7). |
| F2 | Enable only the APIs used: `run`, `cloudbuild`, `artifactregistry`, `secretmanager`, `firestore`, `identitytoolkit`, `firebase`, `apikeys`, `generativelanguage`, `billingbudgets` (only when a billing account is set). Never disable on destroy. |
| F3 | Terraform creates: an Artifact Registry repo, a bucket with a lifecycle rule, a Firestore database with a TTL policy on `expiresAt`, a secret shell `gemini-api-key`, a runtime service account, a Cloud Build service account, both Cloud Run services, and Identity Platform config. |
| F4 | Secret values never enter Terraform state. `secrets.sh` creates the restricted API key with `gcloud` and adds it as a secret version. |
| F5 | Cloud Run services are created by Terraform with a placeholder image. Cloud Build only updates the image (`ignore_changes` on the image). |
| F6 | `devfest-web` is public. `devfest-api` is public; every call is token checked. Both have `max_instances = 2`. |
| F7 | The web container proxies `/api/` to the API URL and serves `/config.json` (Firebase web config) from environment values. |
| F8 | The Cloud Run URLs are deterministic from the project number. Terraform sets the Firebase authorized domain to the web URL before the service has an image. |
| F9 | `force_destroy = true` on the bucket and `deletion_protection = false` on Firestore and Cloud Run so `terraform destroy` finishes in one go. |
| F10 | State is local. |
| N1 | Apply, secrets, build and sign-in click fit in 15 minutes. The rehearsal timing is recorded in section 5. |

## 3. Design

```mermaid
flowchart LR
    TF[terraform apply] --> P[APIs, AR, bucket, Firestore, SA, secret shell, 2 Cloud Run placeholders]
    P --> SH[secrets.sh: API key into Secret Manager]
    SH --> CB[gcloud builds submit: build api and web, update images]
    CB --> CK[Console: enable Google sign-in]
    CK --> U[Open the web URL]
```

Order matters:

1. `terraform apply`. A placeholder first version of the secret keeps the API service creatable.
2. `./secrets.sh`. Adds the real version.
3. `gcloud builds submit`. Builds both images and creates new revisions, which read the secret at start.
4. Enable the Google provider in Firebase Authentication. Terraform cannot create the OAuth client for it.
5. Open the web URL.

Key decisions:

- **Two services, nginx proxy.** The browser sees one origin: no CORS and no circular URL between the services.
- **Placeholder image plus `ignore_changes`.** Terraform owns config; Cloud Build owns the release. Same split as `thispatchable`.
- **Build in each project.** Cloud Build quotas are per project, so 100 builds do not collide. It costs 4 to 6 minutes per attendee; builds start before the demo block.
- **Local state.** Cloud Shell disk is enough for a workshop. Upgrade: add a GCS backend if the stack is kept.
- **Destroy is easy on purpose.** Data expires in 7 days anyway; credits matter more.

## 4. Interfaces

```sh
cd terraform && terraform init && terraform apply -var project_id=<id>
./secrets.sh <id>
gcloud builds submit --config cloudbuild.yaml --project <id> .
terraform destroy -var project_id=<id>
```

Outputs: `web_url`, `api_url`, `firebase_console_url` (the click target).

## 5. Verification

- Rehearse on a fresh project and record: apply time, build time, click time. Not done yet.
- `terraform validate` and `terraform plan` clean on the presenter project.
- Fallback: the presenter stack is a normal run of this same code.

## 6. Options considered

| Option | Chosen | Why |
|---|---|---|
| Split services, nginx proxy | yes | Asked for; keeps one origin. |
| One service with `go:embed` | no | Less moving parts, but rejected by the requester. |
| Public prebuilt image | no | Attendees build their own. |
| Terraform creates the API key | no | The key would sit in state. |
| Terraform creates the Google OAuth client | no | Not supported cleanly; one console click. |
