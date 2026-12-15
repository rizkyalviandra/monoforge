output "database_url" {
  description = "Postgres connection URL (DATABASE_URL). Read with `terraform output -raw database_url`."
  value       = "postgres://${google_sql_user.app.name}:${random_password.postgres.result}@${google_sql_database_instance.postgres.private_ip_address}:5432/${google_sql_database.app.name}?sslmode=require"
  sensitive   = true
}

output "redis_url" {
  description = "Cache connection URL over TLS (REDIS_URL). Clients must trust the instance's server CA."
  value       = "rediss://${google_memorystore_instance.cache.endpoints[0].connections[0].psc_auto_connection[0].ip_address}:6379/0"
  sensitive   = true
}

output "postgres_host" {
  description = "Postgres private IP address."
  value       = google_sql_database_instance.postgres.private_ip_address
}

output "postgres_connection_name" {
  description = "Instance connection name, for the Cloud SQL Auth Proxy or connectors."
  value       = google_sql_database_instance.postgres.connection_name
}

output "network" {
  description = "VPC the apps must run in to reach Postgres and the cache."
  value       = google_compute_network.this.id
}

output "subnet" {
  description = "Subnet for the apps (for example Cloud Run Direct VPC egress)."
  value       = google_compute_subnetwork.this.id
}
