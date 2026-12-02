# terraform-provider-defectdojo

[DefectDojo API Terraform Provider](https://registry.terraform.io/providers/mkutlak/defectdojo)

Terraform provider for managing [DefectDojo](https://www.defectdojo.org/) resources. See the [provider documentation](https://registry.terraform.io/providers/mkutlak/defectdojo/latest/docs) for supported DefectDojo versions.

## Requirements

- [Terraform](https://www.terraform.io/downloads.html) >= 1.10
- [Go](https://golang.org/doc/install) >= 1.26.4 (for building from source)

### DefectDojo 2.x users

Current provider releases target DefectDojo 3.x. The last DefectDojo 2.x-compatible release is
v0.5.1 — if you run DefectDojo 2.x and need the resources removed in 3.x (RBAC
members/groups/global roles, credentials, the endpoint resource), pin the provider to `~> 0.5`.

## Using the provider

Configure the provider via environment variables:

```shell
export DEFECTDOJO_BASEURL="https://defectdojo.my-company.com"
export DEFECTDOJO_APIKEY="my-api-key"
```

Or with username/password:

```shell
export DEFECTDOJO_BASEURL="https://defectdojo.my-company.com"
export DEFECTDOJO_USERNAME="admin"
export DEFECTDOJO_PASSWORD="my-password"
```

Or in the Terraform configuration:

```hcl
provider "defectdojo" {
  base_url = "https://defectdojo.my-company.com"
  api_key  = var.dd_api_key
}
```

### Example usage

```hcl
data "defectdojo_product_type" "this" {
  name = "My Product Type"
}

resource "defectdojo_product" "this" {
  name            = "My Application"
  description     = "Managed by Terraform"
  product_type_id = data.defectdojo_product_type.this.id
}

resource "defectdojo_engagement" "security_assessment" {
  product      = defectdojo_product.this.id
  name         = "Security Assessment"
  target_start = "2025-01-01"
  target_end   = "2025-12-31"
}
```

## Supported Resources & Data Sources

### Core

| Resource                  | Data Source               |
| ------------------------- | ------------------------- |
| `defectdojo_product`      | `defectdojo_product`      |
| `defectdojo_product_type` | `defectdojo_product_type` |
| `defectdojo_metadata`     | `defectdojo_metadata`     |

### Infrastructure

| Resource                             | Data Source                          |
| ------------------------------------ | ------------------------------------ |
| `defectdojo_development_environment` | `defectdojo_development_environment` |
| `defectdojo_regulation`              | `defectdojo_regulation`              |
| `defectdojo_cicd_infrastructure`     | `defectdojo_cicd_infrastructure`     |
| `defectdojo_tool_type`               | `defectdojo_tool_type`               |
| `defectdojo_tool_configuration`      | `defectdojo_tool_configuration`      |
| `defectdojo_sla_configuration`       | `defectdojo_sla_configuration`       |
| `defectdojo_note_type`               | `defectdojo_note_type`               |
| `defectdojo_network_location`        | `defectdojo_network_location`        |
| `defectdojo_language_type`           | `defectdojo_language_type`           |

DefectDojo deprecated the Tool Type and Tool Configuration APIs in version 3.2.0. DefectDojo removes them in version 3.6.0.

### Security & Access Control

| Resource                       | Data Source                    |
| ------------------------------ | ------------------------------ |
| `defectdojo_user`              | `defectdojo_user`              |
| `defectdojo_user_contact_info` | `defectdojo_user_contact_info`         |
| —                              | `defectdojo_user_profile`              |
| —                              | `defectdojo_configuration_permission`  |

### Vulnerability Management

| Resource                       | Data Source                    |
| ------------------------------ | ------------------------------ |
| `defectdojo_engagement`        | `defectdojo_engagement`        |
| `defectdojo_engagement_preset` | `defectdojo_engagement_preset` |
| `defectdojo_test`              | `defectdojo_test`              |
| `defectdojo_finding_template`  | `defectdojo_finding_template`  |
| —                              | `defectdojo_test_type`         |
| —                              | `defectdojo_endpoint`          |

### Locations

| Resource                      | Data Source                   |
| ----------------------------- | ----------------------------- |
| `defectdojo_url`              | `defectdojo_url`              |
| `defectdojo_location_product` | `defectdojo_location_product` |
| —                             | `defectdojo_location`         |

### Administration

| Resource                   | Data Source                |
| -------------------------- | -------------------------- |
| `defectdojo_announcement`    | `defectdojo_announcement`  |
| `defectdojo_notifications`   | `defectdojo_notifications` |
| `defectdojo_system_settings` | —                          |

### Integrations

| Resource                                    | Data Source                                 |
| ------------------------------------------- | ------------------------------------------- |
| `defectdojo_jira_instance`                  | `defectdojo_jira_instance`                  |
| `defectdojo_jira_product_configuration`     | `defectdojo_jira_product_configuration`     |
| `defectdojo_tool_product_settings`          | `defectdojo_tool_product_settings`          |
| `defectdojo_product_api_scan_configuration` | `defectdojo_product_api_scan_configuration` |
| `defectdojo_risk_acceptance`                | `defectdojo_risk_acceptance`                |
| `defectdojo_notification_webhook`           | `defectdojo_notification_webhook`           |

DefectDojo deprecated the Product API Scan Configuration API in version 3.2.0. DefectDojo removes it in version 3.6.0. `defectdojo_tool_product_settings` needs a Tool Configuration.

## Developing the Provider

### Building

```shell
go install
```

### Running Tests

Unit tests (no DefectDojo instance required):

```shell
go test ./internal/provider/ -run Test -count=1
```

Acceptance tests (requires a live DefectDojo instance):

```shell
make testacc
```

Run a single test:

```shell
TESTARGS="-run TestFunctionName" make testacc
```

### Local DefectDojo for Testing

A Docker Compose setup is included for running a local DefectDojo instance:

```shell
make dd-up                  # Start DefectDojo (default v3.4.304)
DD_VERSION=3.4.304 make dd-up  # Start a specific version (3.x only; 2.x is unsupported)
DD_PORT=8081 make dd-up     # Use another host port (default 8080)
make dd-spec                # Fetch OpenAPI spec from running instance
make testacc-local          # Run acceptance tests against local instance
make dd-down                # Stop and clean up
make dd-compat              # Run compat checks against supported versions
make dd-compat-test         # Compat checks + acceptance tests
```

Default credentials: `admin` / `testpassword`

### Generating Documentation

```shell
go generate ./...
```

## Releasing

Releases use [release-please](https://github.com/googleapis/release-please) and [Conventional Commits](https://www.conventionalcommits.org/).

1. Merge PRs to `master` with rebase-merge. Each commit message must be a conventional commit.
2. release-please opens a Release PR with the changelog and the version bump. Do not edit `CHANGELOG.md` by hand.
3. Merge the Release PR. release-please creates the `vX.Y.Z` tag.
4. GoReleaser (via GitHub Actions) builds, signs, and publishes to the Terraform Registry.

## Acknowledgments

This project is a fork of the original [Doximity DefectDojo Terraform Provider](https://github.com/doximity/terraform-provider-defectdojo). We are grateful for their initial work and contributions to the community.

## License

Licensed under the Apache v2 license. See [LICENSE.md](./LICENSE.md).
