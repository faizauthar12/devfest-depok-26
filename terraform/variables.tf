variable "project_id" {
  description = "GCP project that holds Firebase and the app. Billing must be linked."
  type        = string
  default     = ""

  validation {
    condition     = can(regex("^[a-z][a-z0-9-]{4,28}[a-z0-9]$", var.project_id))
    error_message = "project_id must be 6 to 30 lowercase letters, digits or hyphens."
  }
}

variable "region" {
  description = "Region for Cloud Run, Artifact Registry, Firestore and the bucket."
  type        = string
  default     = "asia-southeast1"

  validation {
    condition     = can(regex("^[a-z]+-[a-z]+[0-9]$", var.region))
    error_message = "region must look like asia-southeast1."
  }
}

variable "retention_days" {
  description = "Days a saved look lives before Firestore and the bucket delete it."
  type        = number
  default     = 7

  validation {
    condition     = var.retention_days >= 1 && var.retention_days <= 30
    error_message = "retention_days must be between 1 and 30."
  }
}

variable "enable_budget" {
  description = "Create a monthly budget alert. Needs billing_account."
  type        = bool
  default     = false
}

variable "billing_account" {
  description = "Billing account id, used only when enable_budget is true."
  type        = string
  default     = ""

  validation {
    condition     = var.billing_account == "" || can(regex("^[0-9A-F]{6}-[0-9A-F]{6}-[0-9A-F]{6}$", var.billing_account))
    error_message = "billing_account must look like 01ABCD-234567-89EFGH, or be empty."
  }
}

variable "budget_amount" {
  description = "Monthly budget in the billing account currency."
  type        = number
  default     = 100000

  validation {
    condition     = var.budget_amount > 0
    error_message = "budget_amount must be above zero."
  }
}
