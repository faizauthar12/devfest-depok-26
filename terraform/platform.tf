locals {
  apis = [
    "run.googleapis.com",
    "cloudbuild.googleapis.com",
    "artifactregistry.googleapis.com",
    "firestore.googleapis.com",
    "aiplatform.googleapis.com",
    "identitytoolkit.googleapis.com",
    "billingbudgets.googleapis.com",
    "cloudbilling.googleapis.com",
  ]
}

# Each API the stack calls. disable_on_destroy is false so a destroy never breaks the project's other uses.
resource "google_project_service" "api" {
  for_each           = toset(local.apis)
  service            = each.value
  disable_on_destroy = false
}

# Holds the api and web images that cloudbuild.yaml pushes and Cloud Run pulls.
resource "google_artifact_registry_repository" "images" {
  repository_id = "devfest"
  location      = var.region
  format        = "DOCKER"
  depends_on    = [google_project_service.api]
}

# Identity of the API container. Read by backend/cmd/main.go through Application Default Credentials.
resource "google_service_account" "runtime" {
  account_id   = "devfest-run"
  display_name = "devfest api runtime"
  depends_on   = [google_project_service.api]
}

# Lets the API call Gemma, Gemini and the image model on Vertex AI (utils.NewModel).
resource "google_project_iam_member" "runtime_vertex" {
  project = var.project_id
  role    = "roles/aiplatform.user"
  member  = "serviceAccount:${google_service_account.runtime.email}"
}

# Lets the API read and write looks and consent in Firestore (repositories package).
resource "google_project_iam_member" "runtime_firestore" {
  project = var.project_id
  role    = "roles/datastore.user"
  member  = "serviceAccount:${google_service_account.runtime.email}"
}

# Identity cloudbuild.yaml runs as, so the build needs no broad default account.
resource "google_service_account" "build" {
  account_id   = "devfest-build"
  display_name = "devfest build and deploy"
  depends_on   = [google_project_service.api]
}

# Roles the build needs: write logs, push images, read the uploaded source, deploy Cloud Run.
resource "google_project_iam_member" "build" {
  for_each = toset([
    "roles/logging.logWriter",
    "roles/artifactregistry.writer",
    "roles/storage.objectViewer",
    "roles/run.admin",
  ])
  project = var.project_id
  role    = each.value
  member  = "serviceAccount:${google_service_account.build.email}"
}

# Cloud Run deploys act as the runtime account, so the build must be allowed to.
resource "google_service_account_iam_member" "build_acts_as_runtime" {
  service_account_id = google_service_account.runtime.name
  role               = "roles/iam.serviceAccountUser"
  member             = "serviceAccount:${google_service_account.build.email}"
}

# Monthly spend alert for the render cost. Off by default because a project often has one already.
resource "google_billing_budget" "monthly" {
  count           = var.enable_budget ? 1 : 0
  billing_account = var.billing_account
  display_name    = "devfest-${var.project_id}"

  budget_filter {
    projects = ["projects/${var.project_id}"]
  }

  amount {
    specified_amount {
      units = tostring(var.budget_amount)
    }
  }

  threshold_rules {
    threshold_percent = 0.5
  }
  threshold_rules {
    threshold_percent = 1.0
  }
}
