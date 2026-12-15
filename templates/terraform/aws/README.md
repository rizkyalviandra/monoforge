# Cloud data layer (AWS)

Managed equivalents of `infra/docker-compose.yml`:

| Local | AWS |
|---|---|
| `postgres` | RDS for PostgreSQL 18 (`db.t4g.micro`, gp3, encrypted) |
| `redis` | ElastiCache for Valkey 9.1 (Redis-compatible, TLS + AUTH token, encrypted) |

Only the data layer is created: no compute for the apps.

## Defaults

- Network: the region's default VPC and its subnets. To use your own VPC, replace the `aws_vpc` and `aws_subnets` data sources in `main.tf`.
- Not publicly accessible. Nothing can connect until you set `allowed_cidr_blocks` or `allowed_security_group_ids`.
- Passwords come from `random_password`; they are stored in the Terraform state, so treat the state as a secret.
- `deletion_protection = true`: set it to `false` and apply before `terraform destroy`. A final snapshot is taken unless `skip_final_snapshot = true`.
- State is local. `versions.tf` has a commented-out S3 backend for shared state.

## Usage

Needs Terraform 1.17+ and AWS credentials (for example `AWS_PROFILE`).

```sh
cp terraform.tfvars.example terraform.tfvars   # then edit
task infra:init
task infra:plan
task infra:apply
```

Connection strings for the apps (`.env` or your secret store):

```sh
terraform -chdir=infra/terraform output -raw database_url
terraform -chdir=infra/terraform output -raw redis_url
```

Both hosts resolve only inside the VPC. Commit `.terraform.lock.hcl` after the first `init`.
