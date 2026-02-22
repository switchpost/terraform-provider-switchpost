# Terraform Provider for SwitchPost

The SwitchPost Terraform provider enables infrastructure-as-code management of
[SwitchPost](https://github.com/switchpost/switchpost) resources. Manage
tenants, principals, tasks, triggers, settings, and IAM bindings declaratively.

## Requirements

- [Terraform](https://developer.hashicorp.com/terraform/downloads) >= 1.0
- [Go](https://go.dev/dl/) >= 1.25 (for building from source)

## Installation

The provider is available on the
[Terraform Registry](https://registry.terraform.io/providers/switchpost/switchpost/latest).
Terraform will download it automatically when you run `terraform init`.

## Provider Configuration

```hcl
terraform {
  required_providers {
    switchpost = {
      source  = "switchpost/switchpost"
      version = "~> 1.0"
    }
  }
}

provider "switchpost" {
  endpoint = "https://api.switchpost.io"  # or SWITCHPOST_ENDPOINT
  api_key  = var.switchpost_api_key        # or SWITCHPOST_API_KEY
}
```

### Authentication

The provider authenticates to the SwitchPost API using an API key. You can
supply credentials in the provider block or via environment variables:

| Provider Attribute | Environment Variable    | Description                  |
|--------------------|-------------------------|------------------------------|
| `endpoint`         | `SWITCHPOST_ENDPOINT`   | SwitchPost API base URL      |
| `api_key`          | `SWITCHPOST_API_KEY`    | API key for authentication   |

Environment variables are used as fallbacks when provider attributes are not
set.

## Resources

| Resource                    | Description                                                        |
|-----------------------------|--------------------------------------------------------------------|
| `switchpost_tenant`         | Manages a tenant (name is immutable after creation)                |
| `switchpost_principal`      | Manages an API principal (service account or user)                 |
| `switchpost_task`           | Manages a task definition                                          |
| `switchpost_trigger`        | Manages a trigger (cron, event, or queue) attached to a task       |
| `switchpost_settings`       | Manages tenant-level settings                                      |
| `switchpost_iam_member`     | Adds a single principal to a role on a resource                    |
| `switchpost_iam_binding`    | Authoritative: manages ALL principals for a role on a resource     |

## Data Sources

| Data Source                      | Description                    |
|----------------------------------|--------------------------------|
| `switchpost_tenant`              | Look up a tenant by name       |
| `switchpost_principal`           | Look up a principal by ID      |
| `switchpost_task`                | Look up a task by ID           |
| `switchpost_trigger`             | Look up a trigger by ID        |

## Example Usage

```hcl
# Create a tenant
resource "switchpost_tenant" "production" {
  name         = "production"
  display_name = "Production Environment"
}

# Define a task
resource "switchpost_task" "daily_report" {
  tenant_id       = switchpost_tenant.production.id
  name            = "daily-report"
  http_target_url = "https://api.example.com/reports/generate"
  http_method     = "POST"
}

# Attach a cron trigger
resource "switchpost_trigger" "daily_at_9am" {
  tenant_id = switchpost_tenant.production.id
  task_id   = switchpost_task.daily_report.id
  type      = "CRON"
  cron_expr = "0 9 * * *"
  timezone  = "America/New_York"
}

# Grant task.admin to multiple principals (authoritative for this role)
resource "switchpost_iam_binding" "task_admins" {
  role          = "task.admin"
  resource_type = "tenant"
  resource_id   = switchpost_tenant.production.id
  members = [
    switchpost_principal.ci_bot.id,
    switchpost_principal.admin_user.id,
  ]
}
```

## Development

### Building

```bash
go build ./...
```

### Testing

```bash
go test ./...
```

### Local Provider Testing

Build and install the provider binary, then add a `dev_overrides` block to your
`~/.terraformrc` to tell Terraform to use the local build instead of fetching
from the registry:

```hcl
provider_installation {
  dev_overrides {
    "switchpost/switchpost" = "/path/to/binary"
  }
  direct {}
}
```

With `dev_overrides` active, `terraform init` is not required. Terraform will
use the local binary directly.

## Contributing

Contributions are welcome. Please open an issue to discuss proposed changes
before submitting a pull request. Follow the pull request template when
submitting changes.

## Related Projects

- [switchpost](https://github.com/switchpost/switchpost) -- API server
- [switchpost-dashboard](https://github.com/switchpost/switchpost-dashboard) -- Web UI

## License

Apache 2.0 -- see [LICENSE](LICENSE) for details.
