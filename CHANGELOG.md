# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Planned

- Support for more CI engines (GitLab CI, GitHub Actions, CircleCI, Travis CI)
- Web UI management interface
- Distributed deployment support
- Log rotation functionality
- Monitoring and alerting mechanisms

## [3.0.0] - 2026-11-05

### Added

- Connect a compatible MCP client to the gateway's `/mcp` Streamable HTTP endpoint with an existing API key. The only tool is `trigger_build`, which uses the same validation, routing, and auditing as REST triggers. See the [client setup guide](README.md#remote-mcp-interface).
- Report accepted, rejected, or unknown trigger outcomes through MCP without automatically retrying CI requests.

### Changed

- Require each `jenkins.instances.<name>.url` to point to the final Jenkins base URL. The gateway no longer follows HTTP redirects, which could replay submissions or forward credentials.
- Propagate request cancellation and request IDs through Jenkins job discovery and submission.
- Require Go 1.25 or later for source builds. The published Docker image requires no local Go toolchain.

### Security

- Return an opaque caller identifier in the audit API's `api_key` field. Clients must no longer compare this field with the original credential. New audit rows store a one-way fingerprint; existing database rows and backups are not rewritten by the upgrade.

## [2.0.0] - 2026-09-29

### Added

- Support multiple named Jenkins instances in `jenkins.instances` and an explicit `jenkins` field in build requests.
- Discover jobs across instances when a request omits `jenkins`; reject missing, duplicate, or incomplete lookup results before triggering.

### Changed

- Require `jenkins.default` and `jenkins.instances`; remove the old single-instance format and the `jenkins_targets` and `job_targets` route tables.
- Include the selected instance in build responses and qualify non-default build IDs.

## [1.0.2] - 2026-09-29

### Added

- Route selected Jenkins jobs to separately configured instances while keeping existing jobs on the default instance.

### Changed

- Document per-job Jenkins configuration and require each instance's own API credentials.
- Publish version tags through one workflow with a multi-architecture Docker image.

## [1.0.0] - 2026-01-15

### Added

- **Unified HTTP Trigger API**: Provides a unified RESTful API interface for triggering CI builds
- **API Key Authentication**: Supports multiple API Key configuration, providing minimum security boundary
- **Jenkins Integration**:
  - Parameterized triggering of Jenkins Pipeline/Job
  - Jenkins Token encapsulation, not exposed externally
  - CSRF protection support
  - Configurable request timeout
- **Audit Logging**:
  - Records all trigger requests and results
  - Provides audit log query API
  - SQLite storage, supports smooth upgrade to PostgreSQL
- **Storage System**:
  - SQLite database support
  - Automatic database migration
  - Audit log persistent storage
- **Logging System**:
  - Structured logging based on Go official slog library
  - Supports log level configuration (debug, info, warn, error)
  - JSON format output
- **Configuration Management**:
  - YAML configuration file support
  - Environment variable override
  - Configuration validation and default value settings
- **Docker Support**:
  - Dockerfile multi-stage build
  - Docker Compose configuration
  - Production environment deployment support
- **Test Coverage**:
  - Unit tests (authentication, configuration, storage)
  - Integration tests (API, Jenkins integration)
  - End-to-end tests (complete trigger flow)
- **Documentation**:
  - Complete README documentation
  - API documentation
  - Configuration guide
  - Development guide

### Fixed

- Fixed security vulnerabilities and improved code quality
- Fixed golangci-lint errors in unit tests
- Fixed CI workflow duplicate step and restored code quality checks
- Fixed linter config error and unignore main package
- Resolved typecheck error with explicit yaml import alias
- Fixed GitHub Actions CI errors

### Changed

- Improved error handling and code quality
- Enhanced CI workflow for Go builds
- Updated Codecov action to v5 and added token support
- Updated golangci-lint configuration

### Test

- Improved test coverage and fixed test isolation issues
- Improved test reliability with mock Jenkins server and constants
- Fixed unit test golangci-lint errors

### CI/CD

- Added automated release workflow for Docker image publishing
- Enhanced CI workflow with better error handling

### Technical Details

- **Language**: Golang 1.21+
- **Database**: SQLite 3+ (can be smoothly upgraded to PostgreSQL)
- **Authentication**: API Key
- **Logging**: slog (Go official logging library)
- **Deployment**: Docker

### Installation

- Build and install from source
- Run directly from source
- Docker containerized deployment

### Breaking Changes

None (initial version)

### Security

- API Key authentication mechanism
- Jenkins Token secure encapsulation
- Input parameter validation

### Performance

- Lightweight design
- Efficient database operations
- Supports concurrent request handling

[1.0.0]: https://github.com/nesnilnehc/triggermesh/releases/tag/v1.0.0
[1.0.2]: https://github.com/nesnilnehc/triggermesh/releases/tag/v1.0.2
[2.0.0]: https://github.com/nesnilnehc/triggermesh/releases/tag/v2.0.0
[3.0.0]: https://github.com/nesnilnehc/triggermesh/releases/tag/v3.0.0
