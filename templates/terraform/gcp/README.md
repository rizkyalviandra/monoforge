# Cloud data layer (Google Cloud)

Managed equivalents of `infra/docker-compose.yml`:

| Local | Google Cloud |
|---|---|
| `postgres` | Cloud SQL for PostgreSQL 18 (Enterprise edition, SSD, private IP, TLS only) |
| `redis` | Memorystore for Valkey 9.0 (Redis-compatible, TLS) |

Only the data layer is created: no compute for the apps.

## Defaults

- Network: a new VPC (`<project>-data`) with one subnet. Neither service has a public address, so only resources in this VPC can connect, for example Cloud Run with Direct VPC egress on the `subnet` output, or GKE.
- Cloud SQL uses private services access (a peered `/20` range); Memorystore uses Private Service Connect through a service connection policy.
- The Postgres password comes from `random_password` and is stored in the Terraform state, so treat the state as a secret.
- Memorystore for Valkey has no password authentication (only IAM), so it runs with `AUTH_DISABLED` and relies on the private network. Traffic is TLS: clients must trust the instance's server CA (see "In-transit encryption" in the Memorystore for Valkey docs).
- `deletion_protection = true` covers both Cloud SQL and Memorystore: set it to `false` and apply before `terraform destroy`.
- The required APIs are enabled by Terraform and stay enabled on destroy.
- State is local. `versions.tf` has a commented-out Cloud Storage backend for shared state.

## Usage

Needs Terraform 1.17+ and Google Cloud credentials (`gcloud auth application-default login`).

```sh
cp terraform.tfvars.example terraform.tfvars   # then set project_id
task infra:init
task infra:plan
task infra:apply
```

Connection strings for the apps (`.env` or your secret store):

```sh
terraform -chdir=infra/terraform output -raw database_url
terraform -chdir=infra/terraform output -raw redis_url
```

Both addresses are private to the VPC. Commit `.terraform.lock.hcl` after the first `init`.
