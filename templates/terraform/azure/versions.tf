terraform {
  required_version = "~> 1.17"

  # Provider versions are exact pins; commit .terraform.lock.hcl after `terraform init`.
  required_providers {
    azurerm = {
      source  = "hashicorp/azurerm"
      version = "5.16.0"
    }
    random = {
      source  = "hashicorp/random"
      version = "3.9.1"
    }
  }

  # State is local (terraform.tfstate, git-ignored) by default. To share it,
  # create a storage account and container and uncomment this block, then run
  # `terraform init -migrate-state`.
  #
  # backend "azurerm" {
  #   resource_group_name  = "my-terraform-state"
  #   storage_account_name = "mytfstate"
  #   container_name       = "tfstate"
  #   key                  = "data.tfstate"
  #   use_azuread_auth     = true
  # }
}

provider "azurerm" {
  features {}
  subscription_id = var.subscription_id
}
