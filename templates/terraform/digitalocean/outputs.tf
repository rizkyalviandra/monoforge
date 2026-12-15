locals {
  postgres = digitalocean_database_cluster.postgres
  user     = digitalocean_database_user.app
  db       = digitalocean_database_db.app.name
}

output "database_url" {
  description = "Postgres URL on the private network (DATABASE_URL for apps in the same VPC)."
  value       = "postgres://${local.user.name}:${local.user.password}@${local.postgres.private_host}:${local.postgres.port}/${local.db}?sslmode=require"
  sensitive   = true
}

output "database_public_url" {
  description = "Postgres URL on the public host, for trusted sources outside the VPC."
  value       = "postgres://${local.user.name}:${local.user.password}@${local.postgres.host}:${local.postgres.port}/${local.db}?sslmode=require"
  sensitive   = true
}

output "redis_url" {
  description = "Valkey URL over TLS on the private network (REDIS_URL for apps in the same VPC)."
  value       = digitalocean_database_cluster.cache.private_uri
  sensitive   = true
}

output "redis_public_url" {
  description = "Valkey URL over TLS on the public host, for trusted sources outside the VPC."
  value       = digitalocean_database_cluster.cache.uri
  sensitive   = true
}

output "trusted_tag" {
  description = "Tag a Droplet or Kubernetes node pool with this to let it connect."
  value       = digitalocean_tag.project.name
}
