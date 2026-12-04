terraform {
  required_version = ">= 1.6"

  required_providers {
    google = {
      source  = "hashicorp/google"
      version = "~> 6.0"
    }
  }
}

# Every resource lands in the attendee's own project.
provider "google" {
  project = var.project_id
  region  = var.region
}
