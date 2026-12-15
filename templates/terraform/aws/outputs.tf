output "database_url" {
  description = "Postgres connection URL (DATABASE_URL). Read with `terraform output -raw database_url`."
  value       = "postgres://${aws_db_instance.postgres.username}:${random_password.postgres.result}@${aws_db_instance.postgres.address}:${aws_db_instance.postgres.port}/${aws_db_instance.postgres.db_name}?sslmode=require"
  sensitive   = true
}

output "redis_url" {
  description = "Cache connection URL over TLS (REDIS_URL). Read with `terraform output -raw redis_url`."
  value       = "rediss://default:${random_password.cache.result}@${aws_elasticache_replication_group.cache.primary_endpoint_address}:${aws_elasticache_replication_group.cache.port}/0"
  sensitive   = true
}

output "postgres_host" {
  description = "Postgres host name."
  value       = aws_db_instance.postgres.address
}

output "cache_host" {
  description = "Cache primary endpoint."
  value       = aws_elasticache_replication_group.cache.primary_endpoint_address
}

output "security_group_id" {
  description = "Security group of Postgres and the cache."
  value       = aws_security_group.data.id
}
