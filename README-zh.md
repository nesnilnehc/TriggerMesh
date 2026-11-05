# TriggerMesh

[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)
[![Go Version](https://img.shields.io/badge/Go-1.25+-00ADD8?style=flat&logo=go)](https://golang.org)
[![CI](https://github.com/nesnilnehc/triggermesh/workflows/CI/badge.svg)](https://github.com/nesnilnehc/triggermesh/actions)
[![Codecov](https://codecov.io/gh/nesnilnehc/triggermesh/branch/main/graph/badge.svg)](https://codecov.io/gh/nesnilnehc/triggermesh)

TriggerMesh 是一个 轻量级、可控、可审计的 CI Build 触发中枢服务。

## TriggerMesh 是什么？

- 一个 CI Trigger Gateway（CI 触发网关）
- 一个 面向未来多 CI 引擎的抽象层

## 核心能力

- **统一触发接口**：标准化的 HTTP REST API，用于触发 CI 构建，抽象化不同 CI 平台的实现细节
- **API Key 认证**：基于 Bearer Token 的 API Key 认证机制，提供访问控制
- **请求审计**：持久化记录所有触发请求（成功/失败），支持通过 API 查询历史记录
- **CI 引擎抽象层**：可插拔的 CI 引擎接口，支持扩展多种 CI 平台（目前支持 Jenkins，更多引擎规划中）
- **Jenkins 引擎**（当前实现）：支持参数化触发 Jenkins Pipeline/Job，凭证封装在服务内部（Jenkins Token 不对外暴露）

## 整体架构

```mermaid
flowchart TB
    Caller[调用系统] --> API[TriggerMesh API<br/>RESTful HTTP 接口]
    API --> Auth[API Key 认证]
    Auth --> Audit[审计日志]
    Audit --> Abstraction[CI 引擎抽象层]
    
    Abstraction --> Jenkins[Jenkins 引擎<br/>已实现]
    Abstraction --> GitLab[GitLab CI 引擎<br/>规划中]
    Abstraction --> GitHub[GitHub Actions 引擎<br/>规划中]
    Abstraction --> Others[其他 CI 引擎<br/>可扩展]
    
    Jenkins --> JenkinsAPI[Jenkins HTTP API]
    GitLab -.-> GitLabAPI[GitLab CI API]
    GitHub -.-> GitHubAPI[GitHub API]
    Others -.-> OtherAPIs[其他 CI API]
    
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

## 技术选型

- 语言：Golang
- 数据库：SQLite（可平滑升级 PostgreSQL）
- 认证：API Key
- 日志：slog（Go 官方日志库）
- 部署：Docker

## 快速开始

### 安装

#### 方式一：从源码直接运行（推荐用于开发调试）

```bash
# 克隆仓库
git clone https://github.com/nesnilnehc/triggermesh.git
cd triggermesh

# 切换到指定版本（可选）
git checkout v1.0.0

# 安装依赖（依赖都是公共的，无需特殊配置）
go mod tidy

# 直接编译并运行（不安装到系统）
go run ./cmd/triggermesh/main.go --config config.yaml
```

**特点：**

- ✅ 每次运行都会重新编译，自动使用最新代码
- ✅ 适合开发调试，修改代码后直接运行即可看到效果
- ✅ 不会在系统路径安装二进制文件
- ⚠️ 每次运行都需要重新编译，启动稍慢
- ⚠️ 必须在项目目录中运行

#### 方式二：使用 Docker（推荐用于生产环境）

Docker 方式适合生产环境部署和容器化测试。本地开发测试时，推荐使用方式一（从源码直接运行），便于快速修改和调试。

**生产环境部署：**

```bash
# 构建镜像
docker build -t triggermesh:1.0.0 .

# 运行容器
docker run -d -p 8080:8080 \
  -v $(pwd)/config.yaml:/app/config.yaml \
  -v $(pwd)/triggermesh.db:/app/triggermesh.db \
  triggermesh:1.0.0
```

**使用 Docker Compose（推荐）：**

```bash
# 启动服务
docker-compose up -d

# 查看日志
docker-compose logs -f

# 停止服务
docker-compose down
```

**服务器部署（生产环境）：**

生产环境推荐使用已发布的 Docker 镜像，而不是从源码构建。镜像会在 GitHub 发布 tag 时自动构建并推送到 GitHub Container Registry。

> **⚠️ 重要提示**：镜像 `v1.0.0` 存在 CGO 编译问题，运行时无法初始化数据库。请使用 `v1.0.1` 或更高版本。

**方式一：使用生产环境配置（推荐）**

```bash
# 1. 下载生产环境配置文件
# 可以从 GitHub 仓库下载 docker-compose.prod.yml 和 config.yaml.example
# 或者克隆仓库（仅需要配置文件，不需要完整源码）
git clone https://github.com/nesnilnehc/triggermesh.git
cd triggermesh

# 2. 创建配置文件
cp config.yaml.example config.yaml
# 编辑 config.yaml，填入你的配置信息（Jenkins URL、Token、API Keys 等）

# 3. 创建数据目录（用于存放数据库文件）
mkdir -p data

# 4. 拉取 Docker 镜像（可选，docker-compose 会自动拉取）
# 默认使用 v3.0.0，可通过环境变量 TRIGGERMESH_VERSION 指定其他版本
docker pull ghcr.io/nesnilnehc/triggermesh:v3.0.0

# 5. 启动服务（使用生产环境配置）
docker-compose -f docker-compose.prod.yml up -d

# 6. 查看日志确认服务正常运行
docker-compose -f docker-compose.prod.yml logs -f
```

**更新到新版本：**

```bash
# 1. 更新 docker-compose.prod.yml 中的镜像版本，或设置环境变量
export TRIGGERMESH_VERSION=v3.0.0  # 替换为实际的新版本号

# 2. 拉取新版本镜像
docker-compose -f docker-compose.prod.yml pull

# 3. 重启服务
docker-compose -f docker-compose.prod.yml up -d
```

**方式二：使用开发配置（仅用于开发测试）**

如果你需要在服务器上从源码构建（例如需要测试最新代码），可以使用默认的 `docker-compose.yml`：

```bash
# 1. 克隆仓库
git clone https://github.com/nesnilnehc/triggermesh.git
cd triggermesh

# 2. 创建配置文件
cp config.yaml.example config.yaml
# 编辑 config.yaml，填入你的配置信息

# 3. 启动服务（会从源码构建镜像）
docker-compose up -d

# 4. 查看日志
docker-compose logs -f
```

**关于 Docker 镜像：**

- **镜像地址**：`ghcr.io/nesnilnehc/triggermesh`
- **标签格式**：版本号（如 `v1.0.1`）或 `latest`
- **拉取镜像**：`docker pull ghcr.io/nesnilnehc/triggermesh:v3.0.0`
- **版本管理**：在 `docker-compose.prod.yml` 中通过环境变量 `TRIGGERMESH_VERSION` 指定版本，默认为 `v3.0.0`
- **镜像认证**：如果镜像设置为私有，需要先登录：
  ```bash
  # 使用 GitHub 用户名和 Personal Access Token
  echo $GITHUB_TOKEN | docker login ghcr.io -u $GITHUB_USERNAME --password-stdin
  ```
  大多数情况下，公开的镜像不需要认证即可拉取。

**本地 Docker 测试：**

```bash
# 构建并运行（用于测试容器化部署）
docker-compose up --build
```

> **版本信息**：当前最新稳定版本为 [v3.0.0](https://github.com/nesnilnehc/triggermesh/releases/tag/v3.0.0)（或查看 [最新发布](https://github.com/nesnilnehc/triggermesh/releases/latest)）
> 
> **⚠️ 注意**：`v1.0.0` 版本存在 CGO 编译问题，请勿使用。
> **关于模块路径**：本项目使用 `triggermesh` 作为模块路径，代码中的导入路径为 `triggermesh/internal/...`。由于项目依赖都是公共模块，使用方式一和方式二都无需特殊配置。

### 配置

创建 `config.yaml` 文件：

```yaml
server:
  port: 8080
database:
  path: ./data/triggermesh.db  # 推荐使用 data/ 目录存放数据库文件
# CI 引擎配置
# 目前仅支持 Jenkins。更多引擎将在未来版本中添加。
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

### 运行

```bash
triggermesh --config config.yaml
```

## API 文档

### 触发 CI 构建

目前 TriggerMesh 支持 Jenkins 作为第一个 CI 引擎实现。API 设计支持未来扩展多种 CI 引擎。

#### 触发 Jenkins 构建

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

`jenkins` 可省略，或设为 `jenkins.instances` 中的名称。指定时直接使用该实例；省略时在所有实例中查找任务，唯一匹配才触发。未找到返回 404、多个实例重名返回 409、任一实例查询失败返回 503；这三种情况都不会触发构建。只有一个实例时直接触发。非默认实例返回的 `build_id` 带实例名前缀，如 `secondary:my-job/26`。

### 响应示例

```json
{
  "id": "123e4567-e89b-12d3-a456-426614174000",
  "status": "success",
  "message": "Jenkins build triggered successfully",
  "buildUrl": "https://your-jenkins-url/job/your-job-name/123/"
}
```

## 远程 MCP 接口

网关内置 Streamable HTTP MCP 入口 **`https://your-triggermesh-gateway/mcp`**，仅提供一个工具 `trigger_build`。用户只需配置入口地址和现有 TriggerMesh API Key，无需本地程序或 Go 环境。

在支持远程 Streamable HTTP 和自定义认证请求头的 MCP 客户端中配置：

- URL：`https://your-triggermesh-gateway/mcp`
- 请求头：`Authorization: Bearer your-api-key`

如果客户端使用包含 `url` 和 `headers` 字段的 `mcpServers` JSON 配置，可参考：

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

API Key 应通过客户端安全存储配置，实际凭据不得提交到版本库。具体配置字段以客户端为准。此入口使用现有 API Key 鉴权，不提供 OAuth 发现流程；仅支持 OAuth 远程服务的客户端无法通过上述方式接入。

工具参数沿用 REST 触发接口：

```json
{
  "job": "team/build",
  "jenkins": "secondary",
  "parameters": { "REF": "abc123" }
}
```

只有 `job` 必填，`jenkins` 和 `parameters` 可省略；任务参数值必须为字符串。实例选择、校验、执行和审计与 REST 触发处理共用实现。可执行任务及其副作用取决于网关凭据和流水线，触发任务可能导致发布或部署。MCP 不增加项目级授权或审批策略。

工具同时返回结构化结果及内容一致的 JSON 文本：

| `status` | 含义 |
| --- | --- |
| `accepted` | 网关已确认触发请求，不代表构建或发布成功。 |
| `rejected` | 请求已被拒绝，可根据 `http_status` 和 `message` 排查。 |
| `unknown` | 无法确认是否已接受触发，例如 CI 请求超时或实例查询失败。再次提交前，应先核对 CI 系统。 |

错误结果设置 MCP `isError`。`http_status` 表示触发结果对应的状态，MCP HTTP 通信本身仍可能返回 200。`request_id` 用于定位本次 HTTP 请求；实例及构建引用仅在 CI 适配器提供时返回。已接受的触发请求可能尚无构建引用。网关不会自动重试触发，也不提供构建状态、日志、制品或发布管理 MCP 工具。

网关维护者需注意：

- 使用 Go 1.25+ 构建，或使用基于本次源码构建的镜像。网关二进制及容器均包含 `/mcp`，无需单独启动进程。
- 远程入口通过 HTTPS 提供。反向代理需透传 `Authorization` 请求头，允许 POST 和 OPTIONS，并根据 CI API 超时配置留足响应等待时间。
- 请求无状态，每次独立鉴权，无需会话粘滞。用于独立 SSE 流的 GET 及 DELETE 返回 405，不提供旧版 HTTP+SSE 传输。
- 请求携带 `Origin` 时，必须匹配网关同源地址或明确配置的 `server.allowed_origins`。浏览器来源需明确加入可信列表；由代理终止 TLS 时，也应配置对外 HTTPS 来源。原生客户端可不携带 `Origin`。
- `server.max_body_size` 同样限制 MCP 请求体；现有 API Key 的访问范围保持一致。
- 审计响应保留 `api_key` 字段，其值为不可用于鉴权的调用方标识。新记录不保存原始凭据，历史记录查询时也会脱敏。已有数据库及备份可能仍保存历史明文，需另行按运维策略清理；历史记录与新记录的标识可能不同。
- Jenkins 实例需配置最终 API 基础地址。客户端拒绝 HTTP 重定向，避免重复发送触发请求或将凭据转发到其他入口。

## 配置说明

### 服务器配置

| 配置项      | 类型   | 默认值    | 说明         |
|-----------|--------|-----------|--------------|
| server.port | int    | 8080      | 服务监听端口 |
| server.host | string | 0.0.0.0   | 服务监听地址 |

### 数据库配置

| 配置项        | 类型   | 默认值           | 说明                   |
|-------------|--------|------------------|------------------------|
| database.path | string | ./triggermesh.db | SQLite 数据库文件路径 |

### CI 引擎配置

目前仅支持 Jenkins 引擎。其他 CI 引擎的配置将在实现后添加。

#### Jenkins 配置

| 配置项        | 类型   | 默认值 | 说明              |
|-------------|--------|--------|-------------------|
| jenkins.default | string | - | 默认实例名称，须存在于 `instances` 中 |
| jenkins.instances | map | - | Jenkins 实例及各自的 URL、用户名、API Token 和超时设置 |

部署前，先用每个实例的 API 凭据只读查询目标任务，确认连接和权限。旧的 `jenkins.url/token` 配置需要迁移到 `jenkins.instances`。

### API 配置

| 配置项   | 类型      | 默认值 | 说明                    |
|---------|-----------|--------|-------------------------|
| api.keys | []string  | -      | 允许访问的 API Key 列表 |

## 开发指南

### 环境要求

- Go 1.25+ （MCP Go SDK 要求）
- SQLite 3+ （可选，用于本地开发）
- Docker （可选，用于容器化测试）

### 开发环境配置

> **说明**：使用方式一（从源码直接运行）和方式二（Docker）都**不需要**特殊配置，因为：
>
> - 已经通过 `git clone` 获取了源码
> - 项目依赖都是公共模块（github.com, gopkg.in），无需访问私有仓库
> - 代码中的导入路径使用模块路径，不涉及 Git 操作

#### 关于导入路径的说明

**关于模块路径：**

本项目使用 `triggermesh` 作为模块路径，代码中的导入路径为 `triggermesh/internal/...`。这是 Go 模块系统的标准做法，用于识别和管理模块。

### 开发流程

1. 克隆仓库
2. 安装依赖：`go mod tidy`
3. 运行测试：`go test ./...`
4. 启动开发服务器：`go run ./cmd/triggermesh/main.go --config config.yaml`

## 测试策略

### 1. 单元测试

- **测试范围**：核心功能模块，如认证、配置管理、CI引擎抽象层等
- **测试框架**：Go标准库`testing`
- **覆盖率目标**：核心功能覆盖率≥80%
- **执行命令**：`go test ./internal/... -cover`
- **Mock策略**：使用`gomock`或`testify/mock`模拟外部依赖

### 2. 集成测试

- **测试范围**：组件间集成，如API+数据库、API+CI引擎集成（目前为Jenkins）等
- **测试框架**：Go标准库`testing` + `testify/assert`
- **执行命令**：`go test ./tests/integration/...`
- **环境要求**：需要实际的SQLite数据库和CI引擎测试实例（目前为Jenkins）
- **测试数据**：使用独立的测试数据库，避免影响生产数据

### 3. 端到端测试

- **测试范围**：完整的请求流程，从API调用到CI引擎触发
- **测试工具**：`curl`或Go HTTP客户端
- **执行命令**：`go test ./tests/e2e/...`
- **环境要求**：完整的TriggerMesh服务实例
- **测试场景**：
  - 正常触发流程
  - 错误处理（无效API Key、无效参数等）
  - 并发请求处理
  - 边界条件测试

### 4. 测试文件结构

```text
tests/
├── unit/               # 单元测试
│   ├── auth_test.go    # 认证模块测试
│   ├── config_test.go  # 配置管理测试
│   └── engine_test.go  # CI引擎抽象层测试
├── integration/        # 集成测试
│   ├── api_test.go     # API集成测试
│   └── jenkins_test.go # Jenkins引擎集成测试
└── e2e/                # 端到端测试
    └── trigger_test.go # 触发流程测试
```

### 5. CI/CD集成

- **CI/CD 工具**：支持 GitLab CI、GitHub Actions 等 CI/CD 平台
- **测试阶段**：
  1. 代码检查（`golint`, `go vet`）
  2. 单元测试
  3. 集成测试（可选，需要测试环境）
  4. 构建Docker镜像
  5. 部署到测试环境

## 项目结构

```text
triggermesh/
├── cmd/
│   └── triggermesh/
│       └── main.go              # 程序入口
├── internal/
│   ├── api/                     # API相关代码
│   │   ├── handlers/            # 请求处理函数
│   │   ├── middleware/          # 中间件
│   │   └── router.go            # 路由配置
│   ├── config/                  # 配置管理
│   ├── engine/                  # CI引擎抽象层
│   │   ├── interface.go         # CI引擎接口
│   │   └── jenkins/             # Jenkins引擎实现
│   ├── logger/                  # 日志系统
│   ├── storage/                 # 存储层
│   │   ├── sqlite.go            # SQLite实现
│   │   └── models/              # 数据模型
│   └── utils/                   # 工具函数
├── pkg/                         # 公共包（未来可能对外暴露）
├── tests/                       # 测试目录
│   ├── unit/                    # 单元测试
│   ├── integration/             # 集成测试
│   └── e2e/                     # 端到端测试
├── config.yaml.example          # 配置示例
├── go.mod                       # 依赖管理
├── Dockerfile                   # Docker配置
├── docker-compose.yml           # Docker Compose配置
├── README.md                    # 项目文档
└── Makefile                     # 构建脚本
```

## 待办事项

### 近期目标

1. **添加测试用例**
   - 单元测试：测试核心功能模块
   - 集成测试：测试组件间的集成
   - 端到端测试：测试完整的请求流程

2. **完善日志系统**
   - 支持日志轮转
   - 支持不同的日志输出格式
   - 支持日志级别配置

3. **添加监控和告警**
   - 监控系统性能指标
   - 监控系统健康状态
   - 添加告警机制

### 远期目标

1. **支持更多CI引擎**
   - GitLab CI
   - GitHub Actions
   - CircleCI
   - Travis CI

2. **实现Web UI管理界面**
   - 配置管理
   - 触发历史查看
   - API Key管理

3. **支持分布式部署**
   - 多实例部署
   - 负载均衡
   - 高可用性

## 文档

**快速开始：**
- [快速开始](#快速开始) - 快速开始使用 TriggerMesh
- [详细教程](docs/tutorial.md) - 完整的中文用户指南
- [API 规范](docs/api/openapi.yaml) - OpenAPI 3.0 规范

**参与贡献：**
- [贡献指南](CONTRIBUTING.md) - 如何参与贡献
- [安全政策](SECURITY.md) - 安全漏洞报告
- [更新日志](CHANGELOG.md) - 版本历史

## 许可证

本项目采用 MIT 许可证。详见 [LICENSE](LICENSE) 文件。
