# Private bucket for look snapshots and renders under looks/{uid}/{id}/. Used by utils.Store.
resource "google_storage_bucket" "looks" {
  name                        = "${var.project_id}-looks"
  location                    = var.region
  uniform_bucket_level_access = true
  public_access_prevention    = "enforced"
  force_destroy               = true

  # Removes images one day after the Firestore document expires, in case a delete call failed.
  lifecycle_rule {
    condition {
      age = var.retention_days + 1
    }
    action {
      type = "Delete"
    }
  }

  depends_on = [google_project_service.api]
}

# Gives the API its own bucket and no other.
resource "google_storage_bucket_iam_member" "runtime" {
  bucket = google_storage_bucket.looks.name
  role   = "roles/storage.objectAdmin"
  member = "serviceAccount:${google_service_account.runtime.email}"
}
