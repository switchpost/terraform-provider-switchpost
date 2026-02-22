# Contributing to the SwitchPost Terraform Provider

Thank you for considering contributing to the SwitchPost Terraform Provider.
This guide explains how to get started and what we expect from contributions.

## Getting Started

1. Fork the repository and clone your fork.
2. Verify the build and tests pass:
   ```bash
   go build ./...
   go test ./...
   ```
3. For local testing, build the provider and configure
   [dev overrides](https://developer.hashicorp.com/terraform/cli/config/config-file#development-overrides-for-provider-developers):
   ```bash
   go build -o terraform-provider-switchpost
   ```
   Add to `~/.terraformrc`:
   ```hcl
   provider_installation {
     dev_overrides {
       "switchpost/switchpost" = "/path/to/your/clone"
     }
     direct {}
   }
   ```

## Development Environment

| Dependency | Version |
| --- | --- |
| Go | 1.25+ (see `go.mod`) |
| Terraform | 1.0+ |
| SwitchPost API | Running instance required for acceptance tests |

## Making Changes

### Branch Naming

Use descriptive branch names prefixed with the change type:

- `feat/add-webhook-resource`
- `fix/tenant-import-display-name`
- `chore/update-plugin-framework`

### Commit Messages

We use [Conventional Commits](https://www.conventionalcommits.org/) because
semantic-release uses them to determine version bumps.

```
feat: add switchpost_webhook resource
fix: correct tenant display_name update handling
docs: add examples for iam_binding resource
chore: bump terraform-plugin-framework to v1.18
```

| Prefix | Version Bump | When to use |
| --- | --- | --- |
| `feat` | Minor | New resources, data sources, or provider features |
| `fix` | Patch | Bug fixes |
| `docs` | None | Documentation only |
| `chore` | None | Tooling, CI, dependencies |
| `BREAKING CHANGE` | Major | In the commit body or footer for breaking changes |

### Code Style

- Follow standard Go conventions and the
  [Terraform Plugin Framework best practices](https://developer.hashicorp.com/terraform/plugin/framework).
- Resources go in `internal/resources/`, data sources in `internal/datasources/`.
- API client methods go in `internal/client/client.go`.
- Use `plan modifiers` for computed or immutable fields (e.g., `RequiresReplace`
  for immutable attributes).
- Prefer descriptive error messages that include the resource type and ID.

### Adding a New Resource

1. Create `internal/resources/{name}.go` implementing `resource.Resource`.
2. Define the schema with appropriate attributes, validators, and plan modifiers.
3. Implement CRUD methods and import state.
4. Register the resource in `internal/provider/provider.go`.
5. Add the resource to the README resources table.
6. Write example HCL in the PR description.

### Adding a New Data Source

1. Create `internal/datasources/{name}.go` implementing `datasource.DataSource`.
2. Define the schema with lookup attributes and computed output attributes.
3. Implement the `Read` method.
4. Register the data source in `internal/provider/provider.go`.
5. Add the data source to the README data sources table.

### Testing

- Run all tests before opening a PR:
  ```bash
  go test ./...
  ```
- For acceptance tests that require a running API, use the `TF_ACC` environment
  variable:
  ```bash
  TF_ACC=1 go test ./... -v
  ```

## Pull Requests

1. Open an issue first for non-trivial changes to discuss the approach.
2. Create a PR against `main` using the provided PR template.
3. Ensure CI passes (lint, test, build).
4. Include example Terraform configurations for new resources or data sources.
5. Keep PRs focused. One resource or logical change per PR.

### What We Look For in Reviews

- Correct implementation of Terraform resource lifecycle (Create, Read, Update,
  Delete, Import).
- Proper use of plan modifiers and validators.
- No breaking changes to existing resource schemas without discussion.
- Clear error messages that help users diagnose configuration problems.

## Reporting Issues

- Use GitHub Issues for bug reports and feature requests.
- Include Terraform version, provider version, and relevant configuration for
  bugs.
- Check existing issues before opening a new one.

## Security

If you discover a security vulnerability, please report it privately via
GitHub's security advisory feature rather than opening a public issue.

## License

By contributing, you agree that your contributions will be licensed under the
Apache License 2.0.
