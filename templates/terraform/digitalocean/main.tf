# Managed equivalents of infra/docker-compose.yml: Managed PostgreSQL and
# Managed Valkey (Redis-compatible). No app compute.
#
# DigitalOcean generates every password itself (it cannot be set), so this
# configuration needs no random_password. Connections always use TLS.

# Droplets (or Kubernetes nodes) with this tag may connect to both clusters.
resource "digitalocean_tag" "project" {
  name = var.project
}

locals {
  trusted_sources = concat(
    [{ type = "tag", value = digitalocean_tag.project.name }],
    var.trusted_sources,
  )
}

# Postgres

resource "digitalocean_database_cluster" "postgres" {
  name                 = "${var.project}-postgres"
  engine               = "pg"
  version              = var.postgres_version
  size                 = var.postgres_size
  region               = var.region
  node_count           = var.postgres_nodes
  private_network_uuid = var.vpc_uuid
  project_id           = var.project_id
  tags                 = [digitalocean_tag.project.name]

  # DigitalOcean has no deletion protection setting. To guard production data,
  # add: lifecycle { prevent_destroy = true }
}

resource "digitalocean_database_db" "app" {
  cluster_id = digitalocean_database_cluster.postgres.id
  name       = var.database_name
}

resource "digitalocean_database_user" "app" {
  cluster_id = digitalocean_database_cluster.postgres.id
  name       = var.database_username
}

resource "digitalocean_database_firewall" "postgres" {
  cluster_id = digitalocean_database_cluster.postgres.id

  dynamic "rule" {
    for_each = local.trusted_sources
    content {
      type  = rule.value.type
      value = rule.value.value
    }
  }
}

# Cache

resource "digitalocean_database_cluster" "cache" {
  name                 = "${var.project}-cache"
  engine               = "valkey"
  version              = var.cache_version
  size                 = var.cache_size
  region               = var.region
  node_count           = var.cache_nodes
  private_network_uuid = var.vpc_uuid
  project_id           = var.project_id
  tags                 = [digitalocean_tag.project.name]
}

resource "digitalocean_database_firewall" "cache" {
  cluster_id = digitalocean_database_cluster.cache.id

  dynamic "rule" {
    for_each = local.trusted_sources
    content {
      type  = rule.value.type
      value = rule.value.value
    }
  }
}
