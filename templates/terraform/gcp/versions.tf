terraform {
  required_version = "~> 1.17"

  # Provider versions are exact pins; commit .terraform.lock.hcl after `terraform init`.
  required_providers {
    google = {
      source  = "hashicorp/google"
      version = "8.12.0"
    }
    random = {
      source  = "hashicorp/random"
      version = "3.9.1"
    }
  }

  # State is local (terraform.tfstate, git-ignored) by default. To share it,
  # create a Cloud Storage bucket and uncomment this block, then run
  # `terraform init -migrate-state`.
  #
  # backend "gcs" {
  #   bucket = "my-terraform-state"
  #   prefix = "data"
  # }
}

provider "google" {
  project = var.project_id
  region  = var.region

  default_labels = {
    project    = var.project
    managed-by = "terraform"
  }
}
