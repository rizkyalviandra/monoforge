terraform {
  required_version = "~> 1.17"

  # Provider versions are exact pins; commit .terraform.lock.hcl after `terraform init`.
  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "6.75.0"
    }
    random = {
      source  = "hashicorp/random"
      version = "3.9.1"
    }
  }

  # State is local (terraform.tfstate, git-ignored) by default. To share it,
  # create an S3 bucket and uncomment this block, then run `terraform init -migrate-state`.
  #
  # backend "s3" {
  #   bucket       = "my-terraform-state"
  #   key          = "data/terraform.tfstate"
  #   region       = "us-east-1"
  #   encrypt      = true
  #   use_lockfile = true
  # }
}

provider "aws" {
  region = var.region

  default_tags {
    tags = {
      Project   = var.project
      ManagedBy = "terraform"
    }
  }
}
