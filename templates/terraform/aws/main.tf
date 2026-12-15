# Managed equivalents of infra/docker-compose.yml: RDS PostgreSQL and
# ElastiCache (Valkey, Redis-compatible). No app compute.

locals {
  # ElastiCache IDs allow at most 40 characters.
  id = trim(substr(var.project, 0, 32), "-")

  ports = { postgres = 5432, cache = 6379 }

  # One ingress rule per (port, source) pair.
  ingress = merge(
    { for p in setproduct(keys(local.ports), var.allowed_cidr_blocks) : "${p[0]}-${p[1]}" => { port = local.ports[p[0]], cidr = p[1], sg = null } },
    { for p in setproduct(keys(local.ports), var.allowed_security_group_ids) : "${p[0]}-${p[1]}" => { port = local.ports[p[0]], cidr = null, sg = p[1] } },
  )
}

# Network: the region's default VPC. To use your own VPC, replace these two
# data sources with your VPC ID and private subnet IDs (for example from a
# terraform-aws-modules/vpc module) and keep the rest unchanged.
data "aws_vpc" "this" {
  default = true
}

data "aws_subnets" "this" {
  filter {
    name   = "vpc-id"
    values = [data.aws_vpc.this.id]
  }
}

resource "aws_security_group" "data" {
  name        = "${local.id}-data"
  description = "Postgres and cache for ${var.project}"
  vpc_id      = data.aws_vpc.this.id
}

resource "aws_vpc_security_group_ingress_rule" "data" {
  for_each = local.ingress

  security_group_id            = aws_security_group.data.id
  ip_protocol                  = "tcp"
  from_port                    = each.value.port
  to_port                      = each.value.port
  cidr_ipv4                    = each.value.cidr
  referenced_security_group_id = each.value.sg
}

# Alphanumeric only: safe in connection URLs and accepted by both RDS and
# ElastiCache. 32 characters is about 190 bits.
resource "random_password" "postgres" {
  length  = 32
  special = false
}

resource "random_password" "cache" {
  length  = 32
  special = false
}

# Postgres

resource "aws_db_subnet_group" "postgres" {
  name       = "${local.id}-postgres"
  subnet_ids = data.aws_subnets.this.ids
}

resource "aws_db_instance" "postgres" {
  identifier     = "${local.id}-postgres"
  engine         = "postgres"
  engine_version = var.postgres_version
  instance_class = var.postgres_instance_class

  allocated_storage = var.postgres_storage_gb
  storage_type      = "gp3"
  storage_encrypted = true

  db_name  = var.database_name
  username = var.database_username
  password = random_password.postgres.result

  db_subnet_group_name   = aws_db_subnet_group.postgres.name
  vpc_security_group_ids = [aws_security_group.data.id]
  publicly_accessible    = false
  multi_az               = var.postgres_multi_az

  auto_minor_version_upgrade = true
  backup_retention_period    = 7
  copy_tags_to_snapshot      = true
  deletion_protection        = var.deletion_protection
  skip_final_snapshot        = var.skip_final_snapshot
  final_snapshot_identifier  = "${local.id}-postgres-final"
}

# Cache

resource "aws_elasticache_subnet_group" "cache" {
  name       = "${local.id}-cache"
  subnet_ids = data.aws_subnets.this.ids
}

resource "aws_elasticache_replication_group" "cache" {
  replication_group_id = "${local.id}-cache"
  description          = "Cache for ${var.project}"
  engine               = "valkey"
  engine_version       = var.cache_engine_version
  node_type            = var.cache_node_type
  num_cache_clusters   = var.cache_nodes
  port                 = local.ports.cache

  subnet_group_name  = aws_elasticache_subnet_group.cache.name
  security_group_ids = [aws_security_group.data.id]

  at_rest_encryption_enabled = true
  transit_encryption_enabled = true
  auth_token                 = random_password.cache.result

  automatic_failover_enabled = var.cache_nodes > 1
  multi_az_enabled           = var.cache_nodes > 1
  snapshot_retention_limit   = 1
}
