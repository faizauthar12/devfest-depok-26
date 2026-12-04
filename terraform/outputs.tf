output "bucket_name" {
  description = "Bucket the API writes looks to."
  value       = google_storage_bucket.looks.name
}

output "firebase_console_url" {
  description = "Where to enable Google sign-in and copy the web config."
  value       = "https://console.firebase.google.com/project/${var.project_id}/authentication"
}

output "build_substitutions" {
  description = "Static part of the gcloud builds submit substitutions. Add the Firebase web config values."
  value       = "_REGION=${var.region},_BUCKET=${google_storage_bucket.looks.name},_RETENTION_DAYS=${var.retention_days},_RUNTIME_SA=${google_service_account.runtime.email},_BUILD_SA=${google_service_account.build.email}"
}
