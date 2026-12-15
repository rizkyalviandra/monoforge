# Managed equivalents of infra/docker-compose.yml: Cloud SQL for PostgreSQL
# and Memorystore for Valkey (Redis-compatible). No app compute.
#
# Both live on a private VPC created here: neither has a public address, so
# only resources in this network (for example Cloud Run with Direct VPC
# egress, or GKE) can connect.

locals {
  services = [
    "compute.googleapis.com",
    "servicenetworking.googleapis.com",
    "sqladmin.googleapis.com",
    "networkconnectivity.googleapis.com",
    "memorystore.googleapis.com",
  ]
}

resource "google_project_service" "this" {
  for_each = toset(local.services)

  service            = each.value
  disable_on_destroy = false
}

# Network

resource "google_compute_network" "this" {
  name                    = "${var.project}-data"
  auto_create_subnetworks = false

  depends_on = [google_project_service.this]
}

resource "google_compute_subnetwork" "this" {
  name                     = "${var.project}-data"
  network                  = google_compute_network.this.id
  region                   = var.region
  ip_cidr_range            = var.subnet_cidr
  private_ip_google_access = true
}

# Cloud SQL private IP: a peered range for Google-managed services.
resource "google_compute_global_address" "sql" {
  name          = "${var.project}-sql"
  network       = google_compute_network.this.id
  purpose       = "VPC_PEERING"
  address_type  = "INTERNAL"
  prefix_length = 20
}

resource "google_service_networking_connection" "sql" {
  network                 = google_compute_network.this.id
  service                 = "servicenetworking.googleapis.com"
  reserved_peering_ranges = [google_compute_global_address.sql.name]
  # Keep the peering on destroy: Google removes it with the network, and
  # deleting it first fails while Cloud SQL still holds the range.
  deletion_policy = "ABANDON"
}

# Alphanumeric only: safe in connection URLs. 32 characters is about 190 bits.
resource "random_password" "postgres" {
  length  = 32
  special = false
}

# Postgres

resource "google_sql_database_instance" "postgres" {
  name                = "${var.project}-postgres"
  database_version    = var.postgres_version
  region              = var.region
  deletion_protection = var.deletion_protection

  settings {
    edition                     = "ENTERPRISE"
    tier                        = var.postgres_tier
    availability_type           = var.postgres_high_availability ? "REGIONAL" : "ZONAL"
    disk_type                   = "PD_SSD"
    disk_size                   = var.postgres_disk_gb
    disk_autoresize             = true
    deletion_protection_enabled = var.deletion_protection

    ip_configuration {
      ipv4_enabled    = false
      private_network = google_compute_network.this.id
      ssl_mode        = "ENCRYPTED_ONLY"
    }

    backup_configuration {
      enabled                        = true
      point_in_time_recovery_enabled = true
    }
  }

  depends_on = [google_service_networking_connection.sql]
}

resource "google_sql_database" "app" {
  name     = var.database_name
  instance = google_sql_database_instance.postgres.name
}

resource "google_sql_user" "app" {
  name     = var.database_username
  instance = google_sql_database_instance.postgres.name
  password = random_password.postgres.result
}

# Cache

# Memorystore for Valkey connects through Private Service Connect, which needs
# a service connection policy for the network and region.
resource "google_network_connectivity_service_connection_policy" "cache" {
  name          = "${var.project}-cache"
  location      = var.region
  service_class = "gcp-memorystore"
  network       = google_compute_network.this.id

  psc_config {
    subnetworks = [google_compute_subnetwork.this.id]
  }
}

resource "google_memorystore_instance" "cache" {
  instance_id    = "${var.project}-cache"
  location       = var.region
  engine_version = var.cache_engine_version
  node_type      = var.cache_node_type
  shard_count    = 1
  replica_count  = var.cache_replicas
  mode           = "CLUSTER_DISABLED"

  # Memorystore for Valkey has no password auth (only IAM). Access is limited
  # by the private network; traffic is TLS.
  authorization_mode      = "AUTH_DISABLED"
  transit_encryption_mode = "SERVER_AUTHENTICATION"

  desired_auto_created_endpoints {
    network    = google_compute_network.this.id
    project_id = var.project_id
  }

  deletion_protection_enabled = var.deletion_protection

  depends_on = [google_network_connectivity_service_connection_policy.cache]
}
