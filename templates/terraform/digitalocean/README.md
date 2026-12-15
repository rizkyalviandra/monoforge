# Cloud data layer (DigitalOcean)

Managed equivalents of `infra/docker-compose.yml`:

| Local | DigitalOcean |
|---|---|
| `postgres` | Managed PostgreSQL 18 (`db-s-1vcpu-1gb`) |
| `redis` | Managed Valkey 9 (Redis-compatible; DigitalOcean replaced Managed Redis with Valkey) |

Only the data layer is created: no compute for the apps.

## Defaults

- Network: the region's default VPC. Set `vpc_uuid` to use your own.
- Firewall on both clusters: only resources tagged with the project name (output `trusted_tag`) and the `trusted_sources` you add may connect.
- DigitalOcean generates the passwords; they are stored in the Terraform state, so treat the state as a secret. Connections use TLS.
- DigitalOcean has no deletion protection setting: see the `prevent_destroy` note in `main.tf` before using this for production data.
- State is local. `versions.tf` has a commented-out Spaces backend for shared state.

## Usage

Needs Terraform 1.17+ and an API token in `DIGITALOCEAN_TOKEN`.

```sh
cp terraform.tfvars.example terraform.tfvars   # then edit
task infra:init
task infra:plan
task infra:apply
```

Connection strings for the apps (`.env` or your secret store):

```sh
terraform -chdir=infra/terraform output -raw database_url   # private network
terraform -chdir=infra/terraform output -raw redis_url
```

`database_public_url` and `redis_public_url` are for trusted sources outside the VPC. Commit `.terraform.lock.hcl` after the first `init`.
