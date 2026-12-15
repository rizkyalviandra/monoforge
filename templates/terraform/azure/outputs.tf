output "database_url" {
  description = "Postgres connection URL (DATABASE_URL). Read with `terraform output -raw database_url`."
  value       = "postgres://${azurerm_postgresql_flexible_server.postgres.administrator_login}:${random_password.postgres.result}@${azurerm_postgresql_flexible_server.postgres.fqdn}:5432/${azurerm_postgresql_flexible_server_database.app.name}?sslmode=require"
  sensitive   = true
}

output "redis_url" {
  description = "Cache connection URL over TLS (REDIS_URL). Read with `terraform output -raw redis_url`."
  value       = "rediss://:${azurerm_managed_redis.cache.default_database[0].primary_access_key}@${azurerm_managed_redis.cache.hostname}:${azurerm_managed_redis.cache.default_database[0].port}/0"
  sensitive   = true
}

output "postgres_host" {
  description = "Postgres host name (resolves only inside the virtual network)."
  value       = azurerm_postgresql_flexible_server.postgres.fqdn
}

output "cache_host" {
  description = "Cache host name (resolves to the private endpoint inside the virtual network)."
  value       = azurerm_managed_redis.cache.hostname
}

output "virtual_network_id" {
  description = "Virtual network the apps must join to reach Postgres and the cache."
  value       = azurerm_virtual_network.this.id
}
