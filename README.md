# Hairstyle try-on: DevFest Depok 2026 workshop

A live hairstyle filter in the browser camera. Gemma reads the face and picks styles from a fixed catalog. An image model can render one realistic result. Svelte frontend, Go backend, Terraform on GCP.

Design lives in [documents/](documents/README.md). This branch (`master`) holds the documents and a scaffold only. The finished system is on `final`.

## Before the workshop

Do these once, on your own Google account, before the event. Both are free to start.

### 1. Gemini API key (Google AI Studio)

You need a GCP project first. Create one in the [Cloud console](https://console.cloud.google.com/projectcreate) and link billing if your credits need it.

1. Open [aistudio.google.com](https://aistudio.google.com) and sign in with a personal Google account. Accept the terms.
2. Go to Dashboard, Projects, Import projects. Pick your GCP project.
3. Go to API keys, Create API key, and choose that project.
4. Copy the key. Keys made in AI Studio are limited to the Gemini API by default. A key with no limit is rejected.
5. Keep it out of Git and out of the frontend. The deploy step stores it in Secret Manager.

Free tier covers Gemma 4 and the Gemini Flash-Lite models, with no billing. Renders run on Vertex AI, which bills through your Cloud Billing account. Free tier content may be used by Google to improve its products, and the app says so before it sends a photo.

Check it works:

```sh
export GEMINI_API_KEY="<your key>"
curl -s "https://generativelanguage.googleapis.com/v1beta/models/gemma-4-26b-a4b-it:generateContent" \
  -H "x-goog-api-key: $GEMINI_API_KEY" -H "Content-Type: application/json" \
  -d '{"contents":[{"parts":[{"text":"Reply with one word."}]}]}'
```

A reply with `candidates` means the key works. Gemma answers images, but it often returns 503 "high demand". The app retries once, then falls back to `gemini-3.5-flash-lite`.

### 2. Firebase (Google sign-in, same project)

Add Firebase to the same GCP project that runs the app and holds your billing. One project keeps sign-in, Firestore and the bucket together.

1. Open [console.firebase.google.com](https://console.firebase.google.com), choose Add project, and pick your existing GCP project. Skip Analytics.
2. Build, Authentication, click Get started (until you do, Identity Toolkit answers CONFIGURATION_NOT_FOUND), then Sign-in method. Enable Google, set a support email, Save.
3. Project settings, General, Your apps, add a web app. Copy the config values. They are public and go into the build.
4. After the first deploy: Authentication, Settings, Authorized domains, add the host of your web URL. Without it, sign-in fails with `auth/unauthorized-domain`.

Use the bucket Terraform makes, not Cloud Storage for Firebase. Open the app in Chrome or Safari, because in-app browsers such as Instagram often block the sign-in popup.

### 3. Vertex AI for the render button

Rendering runs on Vertex AI in your billed project. It uses Cloud Billing and your event credit, so you do not buy Gemini Prepay credits. The Gemini Developer API needs a separate Prepay balance and returned 402 even with billing linked.

```sh
gcloud services enable aiplatform.googleapis.com --project <id>
```

Region must be `global`. A `us-central1` call for the Flash-Lite image model returned 404.

## Deploy

Planned for `final`, from Cloud Shell:

```sh
cd terraform && terraform init && terraform apply -var project_id=<id>
./secrets.sh <id>
gcloud builds submit --config cloudbuild.yaml --project <id> --substitutions "$(terraform output -raw build_substitutions)" .
terraform destroy -var project_id=<id>
```

The last line removes everything. Run it after the event so credits stop. Details are in [TRD-05](documents/trd/05-terraform-and-deploy.md).

## Sources

- [github/gitignore](https://github.com/github/gitignore)
