# AGENTS.md

This file provides guidance to LLM-based agents when working with code in this repository.

The public GitHub repository is a read-only mirror and does not accept pull
requests. Provider changes are made in the provider's source checkout and
published to the mirror with each release. Do not open pull requests against
the mirror.

## Common Development Commands

### Building and Testing
- `make build` - Build the provider binary
- `make install` - Build and install the provider locally for Terraform development
- `make test` - Run unit tests with linting
- `make lint` - Run linting with staticcheck (always use this instead of running staticcheck directly)

### Code Quality
- `make fmt` - Format Go code with goimports and gofmt
- `make fmt-docs` - Format code samples in documentation (requires terrafmt)
- `make ws` - Validate whitespace in files

### Development Helpers
- `make vendor` - Populate vendor directory with dependencies
- `make schema` - Print provider schema
- `make diff-schema` - Compare current schema with previous version (useful for migration verification)

### Single Test Execution
For unit tests:
```bash
go test -v -run TestSpecificTest ./path/to/package
```

For integration tests:
- First, load the environment to use from `~/.databricks/debug-env.json`. The keys in this file are environments, and the values are
  maps of environment variable names to values. Based on the *Level test function used, load the appropriate environment:
  - WorkspaceLevel: "workspace"
  - AccountLevel: "account"
  - UnityWorkspaceLevel: "ucws"
  - UnityAccountLevel: "ucacct"
- Then, run the test.
```
go test -v -run TestAccResourceName ./path/to/package
```

## Code Architecture

### Dual Provider Implementation
This codebase implements two Terraform provider architectures that are muxed together:
- **SDKv2 Provider**: Legacy implementation
- **Plugin Framework Provider**: New implementation

Both keep each resource and its data sources in `products/{name}/`, where `{name}` is the Terraform type without the `databricks_` prefix.

### Key Architecture Components

#### Provider Structure (`internal/providers/`)
- `providers.go` - Main provider muxing logic combining SDKv2 and Plugin Framework
- `sdkv2/` - SDKv2-specific provider implementation
- `pluginfw/` - Plugin Framework provider implementation with auto-generated schemas
- `common/` - Shared utilities between both providers

#### Service Models (`internal/service/`)
Auto-generated Go structs from Databricks SDK:
- `*_tf/model.go` - Current Plugin Framework compatible structs
- `*_tf/legacy_model.go` - SDKv2 compatible structs with `_SdkV2` suffix

#### Resource Organization
- **`products/{name}/`**: One folder per resource with its data sources and tests, for SDKv2 and Plugin Framework. A type with both implementations keeps the SDKv2 one in `products/{name}/sdkv2/`
- **Root directories** (e.g., `catalog/`, `clusters/`, `scim/`): API clients and helpers that several resources share

### Migration Pattern
Resources are being migrated from SDKv2 to Plugin Framework. When migrating:
1. Use `_SdkV2` suffixed structs from `internal/service/` for schema compatibility
2. Call `cs.ConfigureAsSdkV2Compatible()` in schema definition
3. Ensure no schema breaking changes with `make diff-schema`

### Resource Development Patterns

#### Adding SDKv2 Resources
1. Create the resource file in its own folder (e.g., `products/new_thing/resource_new_thing.go`)
2. Use `common.Resource{}` helper with auto-generated schema from struct tags
3. Add to provider in `providers/sdkv2/sdkv2.go`

#### Adding Plugin Framework Resources
1. Create in `products/{name}/`
2. Use `ResourceStructToSchema()` with structs from `internal/service/{service}_tf/`
3. Implement required interfaces (`ResourceWithConfigure`, etc.)
4. Add to `internal/providers/pluginfw/pluginfw.go`

### Client Architecture
- `common.DatabricksClient` - Core client wrapper
- Access workspace client via `client.GetWorkspaceClientForUnifiedProvider()`
- Access account client via `client.GetAccountClient()`
- **Always use `c.WorkspaceClientUnifiedProvider()` instead of `c.WorkspaceClient()`** when contributing new or modified resources.
- Client automatically handles authentication and retries

### Testing Structure
- Unit tests: `*_test.go` files using `qa.ResourceFixture` for HTTP mocking
- Integration tests: `*_acc_test.go` files with live API testing
- Test naming conventions determine environment:
  - `TestAcc*` - Workspace-level tests across all clouds
  - `TestMwsAcc*` - Account-level tests across all clouds
  - `TestUcAcc*` - Unity Catalog tests across all clouds

### Terraform Exporter

The exporter (`exporter/` directory) generates Terraform configuration (`.tf` files) and import scripts from existing Databricks resources.

When working on exporter code, read `exporter/AGENTS.md` for additional instructions.

### Dual-Provider Resource Patterns

#### Import Handling for Account/Workspace Resources
Some Unity Catalog resources (e.g., storage credentials, external locations) work with both account-level and workspace-level providers but require different ID formats for imports:

**ID Parsing Pattern**: Implement a `parse{ResourceName}Id()` function that:
1. Splits composite IDs on "|" delimiter (format: `metastore_id|resource_name`)
2. For account-level providers: extracts metastore_id, sets it in state, updates resource ID to simple name
3. For workspace-level providers: uses the ID as-is (simple name)
4. Returns parsed components and any validation errors

**CRUD Method Consistency**: All CRUD methods (Create, Read, Update, Delete) must use the same ID parsing logic to ensure consistent behavior across operations.

**Testing Import Functionality**: Use `qa.ResourceFixture` with:
- `Read: true` to test import behavior
- Test both valid composite ID format and simple name format
- Test error conditions with exact error message matching
- Example: `"metastore123|my-credential"` and `"my-credential"`

**Documentation Pattern**: When documenting import formats, specify "when using a workspace-level/account-level provider" to clarify it's about provider configuration, not resource classification.

## Development Guidelines

### Code Organization
- Files should not exceed 600 lines
- don't make changes in files that have `DO NOT EDIT` in the first line
- Functions should fit on a 13" screen (max 40 lines, except tests)
- No unnecessary package exports (avoid public structs/types unless needed outside package)
- In acceptance tests, put HCL in `acceptance.Step.Template` and use its `{var.RANDOM}`, `{var.STICKY_RANDOM}`, `{var.RANDOM_UUID}` and `{env.NAME}` variables instead of complex `fmt.Sprintf` with >4 placeholders

### Writing unit tests for resources and data sources

For unit tests use the `MockWorkspaceClientFunc` from Databricks Go SDK instead of `HTTPFixture`.
Use `ApplyAndExpectData` where it's possible.

### Import Conventions
Order imports as: Go standard library, vendor packages, current provider packages.
Within each section, maintain alphabetical order.

### Documentation
- All resources and data sources require Terraform Registry compatible documentation in `docs/`
- Docs marked `linguist-generated=true` in `.gitattributes` (most files under `docs/resources/` and `docs/data-sources/`) are auto-generated. Do not edit them or open PRs against them — direct changes are overwritten on the next regeneration. They must be updated at their upstream source instead.
- Code samples must be formatted with `make fmt-docs`
- Cross-link integrity between markdown files is required
- Use Terraform Registry Doc Preview Tool for validation

### Changelog Requirements
Release notes are recorded in the provider's source checkout; follow
`.nextchanges/README.md` there. This public repository is a read-only mirror and
does not accept pull requests.

### Migration Verification
When migrating resources to Plugin Framework, always run `make diff-schema` to ensure no breaking changes to the Terraform schema.

- Always run `make fmt lint ws` before making any commit.
