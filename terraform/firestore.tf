# Native-mode database for users/{uid} and users/{uid}/looks/{id}. Used by repositories.
resource "google_firestore_database" "default" {
  name                    = "(default)"
  location_id             = var.region
  type                    = "FIRESTORE_NATIVE"
  deletion_policy         = "DELETE"
  delete_protection_state = "DELETE_PROTECTION_DISABLED"
  depends_on              = [google_project_service.api]
}

# Deletes a look document once expiresAt passes. The API also hides expired looks because TTL runs late.
resource "google_firestore_field" "look_ttl" {
  database   = google_firestore_database.default.name
  collection = "looks"
  field      = "expiresAt"

  ttl_config {}

  index_config {}
  depends_on = [google_firestore_database.default]
}
