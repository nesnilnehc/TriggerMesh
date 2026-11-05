# TriggerMesh

[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)
[![Go Version](https://img.shields.io/badge/Go-1.25+-00ADD8?style=flat&logo=go)](https://golang.org)
[![CI](https://github.com/nesnilnehc/triggermesh/workflows/CI/badge.svg)](https://github.com/nesnilnehc/triggermesh/actions)
[![Codecov](https://codecov.io/gh/nesnilnehc/triggermesh/branch/main/graph/badge.svg)](https://codecov.io/gh/nesnilnehc/triggermesh)

TriggerMesh is a lightweight, controllable, and auditable CI Build trigger hub service.

## What is TriggerMesh?

- A CI Trigger Gateway
- An abstraction layer for future multi-CI engine support

## Core Capabilities

- **Unified Trigger API**: Standardized HTTP REST API for triggering CI builds, abstracting platform-specific implementations
- **API Key Authentication**: Bearer token-based API key authentication for secure access control
- **Request Auditing**: Persistent audit logging of all trigger requests (success/failure) with queryable history via API
- **CI Engine Abstraction**: Pluggable CI engine interface enabling support for multiple CI platforms (currently supports Jenkins, with more engines planned)
- **Jenkins Engine** (Current Implementation): Parameterized Jenkins Pipeline/Job triggering with credential encapsulation (Jenkins tokens stored internally, not exposed to clients)

## Architecture

```mermaid
flowchart TB
    Caller[Caller System] --> API[TriggerMesh API<br/>RESTful HTTP Interface]
    API --> Auth[API Key Authentication]
    Auth --> Audit[Audit Logging]
    Audit --> Abstraction[CI Engine Abstraction Layer]
    
    Abstraction --> Jenkins[Jenkins Engine<br/>Implemented]
    Abstraction --> GitLab[GitLab CI Engine<br/>Planned]
    Abstraction --> GitHub[GitHub Actions Engine<br/>Planned]
    Abstraction --> Others[Other CI Engines<br/>Extensible]
    
    Jenkins --> JenkinsAPI[Jenkins HTTP API]
    GitLab -.-> GitLabAPI[GitLab CI API]
    GitHub -.-> GitHubAPI[GitHub API]
    Others -.-> OtherAPIs[Other CI APIs]
    
    JenkinsAPI --> JenkinsAgents[Jenkins Agents]
    
    style Jenkins fill:#90EE90
    style JenkinsAPI fill:#90EE90
    style JenkinsAgents fill:#90EE90
    style GitLab fill:#FFE4B5
    style GitHub fill:#FFE4B5
    style Others fill:#FFE4B5
    style GitLabAPI stroke-dasharray: 5 5
    style GitHubAPI stroke-dasharray: 5 5
    style OtherAPIs stroke-dasharray: 5 5
```

## Technology Stack

- Language: Golang
- Database: SQLite (can be smoothly upgraded to PostgreSQL)
- Authentication: API Key
- Logging: slog (Go official logging library)
- Deployment: Docker

## Quick Start

### Installation

#### Method 1: Run from Source (Recommended for Development)

```bash
# Clone the repository
git clone https://github.com/nesnilnehc/triggermesh.git
cd triggermesh

# Checkout a specific version (optional)
git checkout v1.0.0

# Install dependencies (all dependencies are public, no special configuration needed)
go mod tidy

# Build and run directly (not installed to system)
go run ./cmd/triggermesh/main.go --config config.yaml
```

**Features:**

- ✅ Automatically recompiles on each run, uses latest code
- ✅ Suitable for development and debugging, see results immediately after code changes
- ✅ Binary files are not installed to system paths
- ⚠️ Requires recompilation on each run, slightly slower startup
- ⚠️ Must run from project directory

#### Method 2: Using Docker (Recommended for Production)

Docker method is suitable for production deployment and containerized testing. For local development and testing, Method 1 (run from source) is recommended for quick modifications and debugging.

**Production Deployment:**

```bash
# Build image
docker build -t triggermesh:1.0.0 .

# Run container
docker run -d -p 8080:8080 \
  -v $(pwd)/config.yaml:/app/config.yaml \
  -v $(pwd)/triggermesh.db:/app/triggermesh.db \
  triggermesh:1.0.0
```

**Using Docker Compose (Recommended):**

```bash
# Start service
docker-compose up -d

# View logs
docker-compose logs -f

# Stop service
docker-compose down
```

**Production Deployment:**

For production environments, it's recommended to use pre-built Docker images from GitHub Container Registry instead of building from source. Images are automatically built and pushed when tags are released on GitHub.

> **⚠️ Important**: Image `v1.0.0` has a CGO compilation issue and will fail to initialize the database at runtime. Please use `v1.0.1` or later versions.

**Method 1: Using Production Configuration (Recommended)**

```bash
# 1. Download production configuration files
# You can download docker-compose.prod.yml and config.yaml.example from the GitHub repo
# Or clone the repository (only need config files, not full source code)
git clone https://github.com/nesnilnehc/triggermesh.git
cd triggermesh

# 2. Create configuration file
cp config.yaml.example config.yaml
# Edit config.yaml with your settings (Jenkins URL, Token, API Keys, etc.)

# 3. Create data directory (for database files)
mkdir -p data

# 4. Pull Docker image (optional, docker-compose will pull automatically)
# Defaults to v3.0.0, can specify other version via TRIGGERMESH_VERSION env var
docker pull ghcr.io/nesnilnehc/triggermesh:v3.0.0

# 5. Start service (using production configuration)
docker-compose -f docker-compose.prod.yml up -d

# 6. View logs to confirm service is running
docker-compose -f docker-compose.prod.yml logs -f
```

**Updating to a New Version:**

```bash
# 1. Update image version in docker-compose.prod.yml, or set environment variable
export TRIGGERMESH_VERSION=v3.0.0  # Replace with actual new version

# 2. Pull new version image
docker-compose -f docker-compose.prod.yml pull

# 3. Restart service
docker-compose -f docker-compose.prod.yml up -d
```

**Method 2: Using Development Configuration (For Development/Testing Only)**

If you need to build from source on the server (e.g., to test latest code), use the default `docker-compose.yml`:

```bash
# 1. Clone repository
git clone https://github.com/nesnilnehc/triggermesh.git
cd triggermesh

# 2. Create configuration file
cp config.yaml.example config.yaml
# Edit config.yaml with your settings

# 3. Start service (will build image from source)
docker-compose up -d

# 4. View logs
docker-compose logs -f
```

**About Docker Images:**

- **Image Registry**: `ghcr.io/nesnilnehc/triggermesh`
- **Tag Format**: Version number (e.g., `v1.0.1`) or `latest`
- **Pull Image**: `docker pull ghcr.io/nesnilnehc/triggermesh:v3.0.0`
- **Version Management**: Specify version via `TRIGGERMESH_VERSION` environment variable in `docker-compose.prod.yml`, defaults to `v3.0.0`
- **Image Authentication**: If the image is set to private, you need to login first:
  ```bash
  # Use GitHub username and Personal Access Token
  echo $GITHUB_TOKEN | docker login ghcr.io -u $GITHUB_USERNAME --password-stdin
  ```
  In most cases, public images can be pulled without authentication.

**Local Docker Testing:**

```bash
# Build and run (for testing containerized deployment)
docker-compose up --build
```

> **Version Information**: Current latest stable version is [v3.0.0](https://github.com/nesnilnehc/triggermesh/releases/tag/v3.0.0) (or check [latest release](https://github.com/nesnilnehc/triggermesh/releases/latest))
> 
> **⚠️ Note**: Version `v1.0.0` has a CGO compilation issue and should not be used.
> **About Module Path**: This project uses `triggermesh` as the module path, with import paths in code as `triggermesh/internal/...`. Since all project dependencies are public modules, both Method 1 and Method 2 require no special configuration.

### Configuration

Create a `config.yaml` file:

```yaml
server:
  port: 8080
database:
  path: ./data/triggermesh.db  # Recommended: use data/ directory for database files
# CI Engine Configuration
# Currently only Jenkins is supported. More engines will be added in future releases.
jenkins:
  default: primary
  instances:
    primary:
      url: https://your-primary-jenkins-url
      username: your-primary-jenkins-username
      token: your-primary-jenkins-token
    secondary:
      url: https://your-secondary-jenkins-url
      username: your-secondary-jenkins-username
      token: your-secondary-jenkins-token
api:
  keys:
    - your-api-key
```

### Running

```bash
triggermesh --config config.yaml
```

## API Documentation

### Trigger CI Build

Currently, TriggerMesh supports Jenkins as the first CI engine implementation. The API is designed to support multiple CI engines in the future.

#### Trigger Jenkins Build

```http
POST /api/v1/trigger/jenkins
Content-Type: application/json
Authorization: Bearer your-api-key

{
  "job": "your-job-name",
  "jenkins": "secondary",
  "parameters": {
    "param1": "value1",
    "param2": "value2"
  }
}
```

`jenkins` may be omitted or set to a name in `jenkins.instances`. An explicit name selects that instance; otherwise, TriggerMesh discovers a unique job across all instances. Discovery returns 404 for no match, 409 for multiple matches, and 503 if any lookup fails; no build is triggered in those cases. A single instance triggers directly. Build IDs from non-default instances are qualified, for example `secondary:my-job/26`.

### Response Example

```json
{
  "id": "123e4567-e89b-12d3-a456-426614174000",
  "status": "success",
  "message": "Jenkins build triggered successfully",
  "buildUrl": "https://your-jenkins-url/job/your-job-name/123/"
}
```

## Remote MCP Interface

The gateway provides a Streamable HTTP MCP endpoint at **`https://your-triggermesh-gateway/mcp`**, exposing exactly one tool: `trigger_build`. Users need only the endpoint and an existing TriggerMesh API key. No local binary or Go installation is required.

In an MCP client supporting remote Streamable HTTP and custom authentication headers, configure:

- URL: `https://your-triggermesh-gateway/mcp`
- Header: `Authorization: Bearer your-api-key`

For clients using a JSON `mcpServers` configuration with `url` and `headers` fields:

```json
{
  "mcpServers": {
    "triggermesh": {
      "url": "https://your-triggermesh-gateway/mcp",
      "headers": {
        "Authorization": "Bearer your-api-key"
      }
    }
  }
}
```

Use the client's secret storage for the API key; never commit a real key. Client-specific configuration fields may differ. This endpoint uses the existing API key mechanism, not OAuth discovery; clients that only support OAuth-based remote servers cannot use this configuration.

Tool arguments follow the REST trigger API:

```json
{
  "job": "team/build",
  "jenkins": "secondary",
  "parameters": { "REF": "abc123" }
}
```

Only `job` is required. `jenkins` and `parameters` are optional; parameter values must be strings. Instance selection, validation, execution, and auditing are shared with the REST trigger handler. Available jobs and side effects depend on the gateway credentials and pipeline: triggering a job may publish or deploy. MCP adds no project-level authorization or approval policy.

The tool returns structured output and a matching JSON text result:

| `status` | Meaning |
| --- | --- |
| `accepted` | The gateway acknowledged the trigger. This is **not** build or publication success. |
| `rejected` | The request was refused. Check `http_status` and `message`. |
| `unknown` | Acceptance could not be confirmed, for example after a CI timeout or lookup failure. Check the CI system before submitting another trigger. |

Errors set MCP `isError`. `http_status` describes the trigger outcome, while the MCP HTTP exchange itself may return 200. `request_id` identifies the HTTP request; instance and build references are included only when supplied by the CI adapter. An accepted trigger may have no build reference yet. The gateway never automatically retries a trigger and exposes no MCP build-status, log, artifact, or release-management tools.

For gateway operators:

- Build with Go 1.25+ or use an image built from this source. `/mcp` is included in the gateway binary and container; no separate process is needed.
- Expose the endpoint over HTTPS. A reverse proxy must preserve the `Authorization` header and allow POST and OPTIONS, with a response timeout sufficient for the configured CI API timeouts.
- Requests are stateless and authenticated individually; no sticky sessions are required. GET for a standalone SSE stream and DELETE return 405. Legacy HTTP+SSE transport is not provided.
- If a request supplies `Origin`, it must match the gateway origin or an explicit `server.allowed_origins` entry. Configure trusted browser origins explicitly, including the public HTTPS origin when TLS terminates at a proxy. Native clients may omit `Origin`.
- `server.max_body_size` also limits MCP requests. Existing API keys retain their existing access scope.
- Audit responses retain the `api_key` field as an opaque caller identifier, not an authentication credential. New records do not store the raw key; legacy records are masked on read. Existing databases and backups may still hold historical plaintext and need separate operational cleanup. Legacy and newly written records may use different identifiers.
- Configure each Jenkins instance with its final API base URL. HTTP redirects are rejected to prevent replaying trigger requests or forwarding credentials to another endpoint.

## Configuration Reference

### Server Configuration

| Configuration | Type   | Default | Description         |
|---------------|--------|---------|---------------------|
| server.port   | int    | 8080    | Server listen port  |
| server.host   | string | 0.0.0.0 | Server listen host  |

### Database Configuration

| Configuration   | Type   | Default          | Description              |
|-----------------|--------|------------------|--------------------------|
| database.path   | string | ./triggermesh.db | SQLite database file path|

### CI Engine Configuration

Currently, only Jenkins engine is supported. Configuration for other CI engines will be added as they are implemented.

#### Jenkins Configuration

| Configuration   | Type   | Default | Description            |
|-----------------|--------|---------|------------------------|
| jenkins.default | string | - | Name of the default instance; must exist in `instances` |
| jenkins.instances | map | - | Named Jenkins instances with their own URL, username, API token, and timeout |

Before deployment, verify each instance's credentials with a read-only job lookup. Migrate the old `jenkins.url/token` configuration to `jenkins.instances`.

### API Configuration

| Configuration | Type      | Default | Description               |
|---------------|-----------|---------|---------------------------|
| api.keys      | []string  | -       | List of allowed API Keys  |

## Development Guide

### Requirements

- Go 1.25+ (required by the MCP Go SDK)
- SQLite 3+ (optional, for local development)
- Docker (optional, for containerized testing)

### Development Environment Setup

> **Note**: Both Method 1 (run from source) and Method 2 (Docker) require **no special configuration** because:
>
> - Source code is obtained via `git clone`
> - All project dependencies are public modules (github.com, gopkg.in), no access to private repositories needed
> - Import paths in code use module paths, no Git operations involved

#### About Import Paths

**Module Path:**

This project uses `triggermesh` as the module path, with import paths in code as `triggermesh/internal/...`. This is the standard Go module system practice for identifying and managing modules.

### Development Workflow

1. Clone the repository
2. Install dependencies: `go mod tidy`
3. Run tests: `go test ./...`
4. Start development server: `go run ./cmd/triggermesh/main.go --config config.yaml`

## Testing Strategy

### 1. Unit Tests

- **Scope**: Core functionality modules, such as authentication, configuration management, CI engine abstraction layer, etc.
- **Framework**: Go standard library `testing`
- **Coverage Goal**: Core functionality coverage ≥ 80%
- **Command**: `go test ./internal/... -cover`
- **Mock Strategy**: Use `gomock` or `testify/mock` to mock external dependencies

### 2. Integration Tests

- **Scope**: Component integration, such as API+Database, API+CI engine integration (currently Jenkins), etc.
- **Framework**: Go standard library `testing` + `testify/assert`
- **Command**: `go test ./tests/integration/...`
- **Requirements**: Requires actual SQLite database and CI engine test instance (currently Jenkins)
- **Test Data**: Use independent test database to avoid affecting production data

### 3. End-to-End Tests

- **Scope**: Complete request flow, from API call to CI engine trigger
- **Tools**: `curl` or Go HTTP client
- **Command**: `go test ./tests/e2e/...`
- **Requirements**: Complete TriggerMesh service instance
- **Test Scenarios**:
  - Normal trigger flow
  - Error handling (invalid API Key, invalid parameters, etc.)
  - Concurrent request handling
  - Boundary condition testing

### 4. Test File Structure

```text
tests/
├── unit/               # Unit tests
│   ├── auth_test.go    # Authentication module tests
│   ├── config_test.go  # Configuration management tests
│   └── engine_test.go  # CI engine abstraction layer tests
├── integration/        # Integration tests
│   ├── api_test.go     # API integration tests
│   └── jenkins_test.go # Jenkins engine integration tests
└── e2e/                # End-to-end tests
    └── trigger_test.go # Trigger flow tests
```

### 5. CI/CD Integration

- **CI/CD Tools**: Supports GitLab CI, GitHub Actions and other CI/CD platforms
- **Test Stages**:
  1. Code inspection (`golint`, `go vet`)
  2. Unit tests
  3. Integration tests (optional, requires test environment)
  4. Docker image building
  5. Deployment to test environment

## Project Structure

```text
triggermesh/
├── cmd/
│   └── triggermesh/
│       └── main.go              # Application entry point
├── internal/
│   ├── api/                     # API related code
│   │   ├── handlers/            # Request handlers
│   │   ├── middleware/          # Middleware
│   │   └── router.go            # Router configuration
│   ├── config/                  # Configuration management
│   ├── engine/                  # CI engine abstraction layer
│   │   ├── interface.go         # CI engine interface
│   │   └── jenkins/             # Jenkins engine implementation
│   ├── logger/                  # Logging system
│   ├── storage/                 # Storage layer
│   │   ├── sqlite.go            # SQLite implementation
│   │   └── models/              # Data models
│   └── utils/                   # Utility functions
├── pkg/                         # Public packages (may be exposed in the future)
├── tests/                       # Test directory
│   ├── unit/                    # Unit tests
│   ├── integration/             # Integration tests
│   └── e2e/                     # End-to-end tests
├── config.yaml.example          # Configuration example
├── go.mod                       # Dependency management
├── Dockerfile                   # Docker configuration
├── docker-compose.yml           # Docker Compose configuration
├── README.md                    # Project documentation
└── Makefile                     # Build scripts
```

## Roadmap

### Short-term Goals

1. **Add Test Cases**
   - Unit tests: Test core functionality modules
   - Integration tests: Test component integration
   - End-to-end tests: Test complete request flow

2. **Improve Logging System**
   - Support log rotation
   - Support different log output formats
   - Support log level configuration

3. **Add Monitoring and Alerting**
   - Monitor system performance metrics
   - Monitor system health status
   - Add alerting mechanisms

### Long-term Goals

1. **Support More CI Engines**
   - GitLab CI
   - GitHub Actions
   - CircleCI
   - Travis CI

2. **Implement Web UI Management Interface**
   - Configuration management
   - Trigger history viewing
   - API Key management

3. **Support Distributed Deployment**
   - Multi-instance deployment
   - Load balancing
   - High availability

## Documentation

**Getting Started:**
- [Quick Start](#quick-start) - Get started quickly
- [Full Tutorial (Chinese)](docs/tutorial.md) - Comprehensive Chinese user guide
- [API Specification](docs/api/openapi.yaml) - OpenAPI 3.0 specification

**For Contributors:**
- [Contributing](CONTRIBUTING.md) - How to contribute
- [Security Policy](SECURITY.md) - Security vulnerability reporting
- [Changelog](CHANGELOG.md) - Version history

## License

This project is licensed under the MIT License. See the [LICENSE](LICENSE) file for details.
