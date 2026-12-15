terraform {
  required_version = "~> 1.17"

  # Provider versions are exact pins; commit .terraform.lock.hcl after `terraform init`.
  required_providers {
    digitalocean = {
      source  = "digitalocean/digitalocean"
      version = "2.111.0"
    }
  }

  # State is local (terraform.tfstate, git-ignored) by default. To share it,
  # create a Spaces bucket, export AWS_ACCESS_KEY_ID / AWS_SECRET_ACCESS_KEY
  # with a Spaces key, uncomment this block and run `terraform init -migrate-state`.
  #
  # backend "s3" {
  #   bucket                      = "my-terraform-state"
  #   key                         = "data/terraform.tfstate"
  #   region                      = "us-east-1" # ignored by Spaces, required by the backend
  #   endpoints                   = { s3 = "https://nyc3.digitaloceanspaces.com" }
  #   use_lockfile                = true
  #   skip_credentials_validation = true
  #   skip_metadata_api_check     = true
  #   skip_region_validation      = true
  #   skip_requesting_account_id  = true
  #   skip_s3_checksum            = true
  # }
}

# Reads the API token from DIGITALOCEAN_TOKEN.
provider "digitalocean" {}
