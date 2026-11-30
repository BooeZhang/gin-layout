# gin-layout

基于 **Gin 框架**的标准分层 Go 后端项目模板，提供开箱即用的 RBAC 权限管理、JWT 双令牌认证、多数据库 ORM 支持、结构化日志。

## 📋 核心特性

### 架构设计

- **分层架构** — Handler → Service → Repository 三层模式，清晰的职责分离
- **依赖注入** — bootstrap 模块手动管理依赖，无第三方 DI 框架，依赖关系一目了然
- **按 feature 聚合** — `domain/access` 内聚用户、角色、菜单与权限；`domain` 是垂直切片，跨模块只依赖对方 `api/`，事务边界在 service，Repo 不自行开事务

### 身份认证与权限

- **JWT 双令牌认证** — Access Token (5分钟) + Refresh Token (12小时)，支持令牌撤销黑名单
- **RBAC 权限管理** — 基于 Casbin v3，支持角色、权限、菜单的灵活配置，GORM 持久化
- **默认超级管理员** — 首次启动自动创建超管角色、账号 (admin/admin123) 和权限

### 数据访问

- **多数据库支持** — 开箱即用支持 MySQL、PostgreSQL、SQLite、SQL Server
- **独立表迁移命令** — 通过 `cmd/migrate` 执行 GORM AutoMigrate，服务启动不修改表结构
- **类型安全的查询** — 完整的错误转换和类型检查

### 错误处理与日志

- **业务错误体系** — 五位错误码（前三位即 HTTP 状态码），状态由码推导，`errors.Is/As` 可判定
- **统一响应格式** — 所有 HTTP 响应统一为 `{code, message, data}` 结构
- **结构化日志** — 基于 zerolog，支持控制台/JSON 格式、灵活的日志级别控制
- **请求日志中间件** — 自动记录请求/响应信息，支持请求 ID 链路追踪

### 安全与操作

- **密码加密** — 采用 bcrypt 哈希存储，安全等级高
- **CORS 中间件** — 可配置的跨域资源共享
- **优雅关闭** — 支持 SIGINT/SIGTERM 信号处理，安全关闭 HTTP 服务
- **Docker 部署** — 完整的 Dockerfile (多阶段构建) + docker-compose 配置

### 文档与接口

- **路由即契约** — 路由集中在模块的 `Mount` 中声明，接口路径与中间件一目了然

## 🛠 技术栈

| 分类           | 技术                               | 版本  | 用途           |
| -------------- | ---------------------------------- | ----- | -------------- |
| **Web 框架**   | Gin                                | v1.12 | HTTP 服务器    |
| **ORM**        | GORM                               | v1.31 | 数据库操作     |
| **数据库驱动** | MySQL/PostgreSQL/SQLite/SQL Server | -     | 多数据库支持   |
| **权限控制**   | Casbin                             | v3    | RBAC 权限模型  |
| **JWT 认证**   | golang-jwt/jwt                     | v5    | 令牌生成和验证 |
| **缓存**       | Redis                              | v9    | 令牌黑名单和缓存 |
| **日志**       | rs/zerolog                         | v1.33 | 结构化日志     |
| **配置管理**   | spf13/viper                        | v1.21 | TOML 配置加载  |
| **密码加密**   | golang.org/x/crypto                | -     | bcrypt 算法    |
| **工具库**     | samber/lo                          | -     | 函数式工具集   |
| **类型转换**   | spf13/cast                         | v1.10 | 类型安全转换   |

**Go 版本**：1.26.10 或更高

## 📂 项目结构

```
gin-layout/
├── cmd/
│   ├── migrate/
│   │   └── main.go                      # 数据库迁移入口：加载配置 → 连接数据库 → 执行迁移
│   └── server/
│       └── main.go                      # 应用入口：加载配置 → 初始化应用 → 启动服务 → 优雅关闭
│
├── config/                              # 配置加载与定义
│   ├── conf.go                          # Viper 从 TOML 加载配置
│   ├── database.go                      # 数据库 DSN 构建器
│   └── types.go                         # 配置结构体定义
│
├── etc/                                 # 环境配置文件
│   ├── config.toml                      # 本地开发配置
│   ├── config.docker.toml               # Docker 环境配置
│   └── casbin_model.conf                # Casbin RBAC 权限模型
│
├── internal/                            # 核心业务代码（禁止外部导入）
│   ├── domain/                          # 业务模块（垂直切片）
│   │   ├── access/                      # 用户 / 角色 / 菜单 / 权限（一个限界上下文）
│   │   │   ├── model_*.go               # GORM 模型
│   │   │   ├── repo_*.go                # 单表/单聚合访问，写操作必须传 Tx
│   │   │   ├── service_*.go             # 业务规则与事务边界
│   │   │   ├── handler_*.go             # HTTP 适配器
│   │   │   ├── dto_*.go / errors_*.go   # 请求响应与业务错误
│   │   │   ├── ports_*.go               # 模块内接口
│   │   │   ├── perms.go                 # 路由权限码常量
│   │   │   └── admin.go                 # 超管判定
│   │   ├── health/                      # 健康检查
│   │   └── _template/                   # make new-module 模板
│   │
│   ├── infra/                           # 技术实现（禁止 import domain/http）
│   │   ├── db/                          # 数据库连接 + 事务 Runner / Tx / OnCommit
│   │   ├── cache.go                     # Redis
│   │   ├── jwt.go                       # JWT 签发/解析
│   │   ├── token/                       # Token Manager 实现
│   │   ├── token_blacklist.go           # Redis TTL 令牌黑名单
│   │   ├── policy.go                    # Casbin + 多副本刷新
│   │   ├── log/                         # zerolog
│   │   ├── dbtest/                      # 测试数据库夹具
│   │   └── migration/                   # 迁移执行
│   │
│   ├── http/                            # 通用 HTTP 传输（禁止 import domain，router 除外）
│   │   ├── server/                      # 引擎 / Group / TypedHandler
│   │   ├── middleware/                  # auth / require / cors / error / logger / recovery
│   │   ├── router/                      # 组装层：模块 Mount 列表
│   │   └── web/                         # 统一响应与错误解码
│   │
│   ├── arch/                            # 依赖边界测试（go list）
│   │
│   ├── bootstrap/                       # 组合根
│   │   ├── app.go                       # 初始化顺序与生命周期
│   │   ├── module.go                    # Module 接口（Name/Models/Mount）
│   │   ├── registry.go                  # 模块清单 + schema 清单
│   │   └── initializer/                 # 超管与菜单播种
│   │
│   └── shared/                          # 契约，禁止依赖其他 internal 包
│       ├── apperror/                    # 5 位错误码 + AST 校验
│       ├── page/                        # 分页
│       ├── policy/                      # RBAC 接口
│       ├── reqctx/                      # 当前用户/令牌/RequestID
│       └── token/                       # Token 契约
│
│
├── deploy/                              # 部署配置
│   ├── Dockerfile                       # 多阶段构建
│   └── docker-compose.yml               # 完整栈：应用 + MySQL + Redis
│
├── web/                                 # 前端项目（Vue 3 + Naive UI）
│   ├── package.json                     # 前端依赖
│   ├── vite.config.js                   # Vite 构建配置
│   ├── tsconfig.json                    # TypeScript 配置
│   ├── uno.config.js                    # UnoCSS 原子化 CSS 配置
│   ├── src/                             # 前端源代码
│   └── public/                          # 公开资源
│
├── docs/                                # 架构决策与规划
│   └── adr/                             # Architecture Decision Records
│
├── go.mod                               # Go 模块定义
├── Makefile                             # 构建命令
└── README.md                            # 本文件
```

## 🚀 快速开始

### 环境要求

- Go 1.26.10 或更高
- MySQL 5.7+ 或 PostgreSQL 12+ 或 SQLite 3 或 SQL Server 2017+
- Redis 6.0+（必需：令牌黑名单与 RBAC 多副本刷新）
- Node.js 18+ 和 pnpm（开发前端时）

### 本地开发

#### 1. 克隆项目

```bash
git clone <repository-url>
cd gin-layout
```

#### 2. 配置数据库

编辑 `etc/config.toml`，配置数据库连接：

```toml
[server]
host = "0.0.0.0"
port = 8085
mode = "debug"

[database]
driver = "mysql"
host = "127.0.0.1"
port = 3306
user = "root"
password = "root"
database = "gin_layout"

[redis]
mode = "single"
addrs = ["127.0.0.1:6379"]
```

#### 3. 安装依赖

```bash
go mod download
go mod tidy
```

#### 4. 迁移数据库表结构

```bash
make migrate
```

#### 5. 运行服务

```bash
# 开发模式
make dev

# 或编译后运行
make build
./bin/gin-layout -c etc/config.toml
```

#### 6. 访问服务

- **健康检查**：http://localhost:8085/health
- **默认登录**：admin / admin123

### Docker 部署

```bash
# 一键启动完整栈（迁移 + 应用 + MySQL + Redis）
make docker-build-up

# 查看日志
docker-compose -f deploy/docker-compose.yml logs -f app

# 停止所有服务
make docker-down
```

## 💡 使用示例

### 登录与获取令牌

```bash
POST /api/auth/login
Content-Type: application/json

{
  "account": "admin",
  "password": "admin123"
}

Response:
{
  "code": 0,
  "message": "ok",
  "data": {
    "accessToken": "eyJ...",
    "refreshToken": "eyJ..."
  }
}
```

### 调用受保护的 API

```bash
GET /api/v1/users?page=1&pageSize=10
Authorization: Bearer <accessToken>

Response:
{
  "code": 0,
  "message": "ok",
  "data": {
    "items": [...],
    "total": 100,
    "page": 1,
    "pageSize": 10
  }
}
```

### 刷新令牌

```bash
POST /api/auth/refresh-token
Content-Type: application/json

{
  "refresh_token": "<refreshToken>"
}

Response:
{
  "code": 0,
  "message": "ok",
  "data": {
    "accessToken": "eyJ...",
    "refreshToken": "eyJ..."
  }
}
```

## 🧪 测试

```bash
# 运行所有测试
make test

# 生成覆盖率报告
make test-cover

# 代码检查
make lint
make vet
```

## 📊 API 响应格式

### 成功响应

```json
{
  "code": 0,
  "message": "ok",
  "data": {}
}
```

### 错误响应

```json
{
  "code": 40401,
  "message": "用户不存在"
}
```

错误码固定为五位：**前三位就是 HTTP 状态码**（`40401` → 404），后两位区分同一状态内的具体失败（如 `40105` 令牌过期需静默刷新，`40107` 密码错误应停在登录页）。状态与码不会各说各话；文案可以随时改，码的含义不可改。完整规则见 `internal/shared/apperror/error.go` 的包注释。

## 🔐 默认用户

| 账号  | 密码     | 角色       |
| ----- | -------- | ---------- |
| admin | admin123 | 超级管理员 |

## 🔑 配置说明

### JWT 配置 (`etc/config.toml`)

```toml
[jwt]
secret = "your-secret-key-change-in-production"
accessExpired = 300        # Access Token 有效期（秒）
refreshExpired = 43200     # Refresh Token 有效期（秒）
```

### 日志配置

```toml
[log]
level = "debug"            # debug, info, warn, error
format = "console"         # console 或 json

[log.output]
stdout = true              # 也可配置 stderr / file
```

### 模块配置

模块自带配置结构体，从 `[modules.<name>]` 解码，不需要往全局 `Config` 添字段：

```go
type Config struct {
    PageSize int `mapstructure:"pageSize"`
}

cfg, err := config.Module[Config](appCfg, "access")
```

### CORS 配置

```toml
[cors]
allowOrigins = ["http://localhost:5173"]
allowMethods = ["GET", "POST", "PUT", "DELETE"]
allowHeaders = ["Content-Type", "Authorization"]
allowCredentials = true
```

## 📖 Makefile 命令

```bash
make build          # 编译项目
make run            # 编译并运行
make dev            # 开发模式（直接运行）
make migrate        # 执行数据库表结构迁移
make test           # 运行测试
make test-cover     # 生成覆盖率报告
make check          # gofmt + vet + 全量测试（CI 门禁）
make new-module name=order  # 生成新业务模块
make clean          # 清理构建产物
make lint           # 运行 golangci-lint
make vet            # 运行 go vet
make docker         # 构建 Docker 镜像
make docker-up      # 启动 Docker Compose
make docker-down    # 停止 Docker Compose
make docker-build-up # 构建镜像并启动
```

## 🏗 架构说明

### 分层架构

```
HTTP Handler
    ↓
Service (业务逻辑)
    ↓
Repository (数据访问)
    ↓
Database (GORM)
```

### 中间件顺序

1. RequestID - 生成请求 ID
2. Tracing - OTel span 与 trace 上下文
3. Recovery - 恐慌恢复
4. Error - 错误响应
5. Logger - 记录日志
6. CORS - 跨域处理
7. Auth - JWT 认证（受保护路由组）
8. Require - 路由级权限码校验（`Require(code)`）

### 目录归属判断（shared vs infra）

新增包时，判断该放 `internal/shared/` 还是 `internal/infra/`：

> **shared 装"契约和词汇"，infra 装"契约的实现和带状态的技术组件"。**

完整判断标准与依赖方向见 [docs/adr/0001-modular-monolith.md](docs/adr/0001-modular-monolith.md)。

### 迁移与启动顺序

1. 执行 `migrate` 命令：加载配置、连接数据库并迁移表结构
2. 启动服务：加载配置、初始化日志并连接数据库和 Redis
3. 创建数据访问层、安全组件和业务层
4. 初始化默认超管和菜单权限
5. 加载权限映射并注册路由
6. 启动 HTTP 服务

## 🐛 常见问题

**Q: 如何切换数据库？**
A: 修改 `etc/config.toml` 中的 `[database]` 配置，支持 mysql、postgresql、sqlite、sqlserver

**Q: JWT 令牌过期了怎么办？**
A: 使用 Refresh Token 调用 `/api/auth/refresh-token` 端点获取新的 Access Token

**Q: 如何自定义业务错误码？**
A: 在产生该判断的模块中（如 `internal/domain/access/errors_user.go`）用 `apperror.New(码, 文案)` 定义。先定 HTTP 状态，再在该状态段里取下一个空号；序号永不回收。`internal/shared/apperror/codes_test.go` 会自动扫描所有 `apperror.New` 调用，校验唯一性与状态段合法性，并输出当前码表。

**Q: 生产环境怎么部署？**
A:

1. 使用 Docker Compose，配置环境变量
2. 或先执行 `migrate` 二进制，再通过 systemd 启动服务二进制
3. 前置 Nginx 配置 HTTPS
4. 修改 JWT secret 为强密钥

## 📚 相关文档

- [GORM 文档](https://gorm.io)
- [Gin 文档](https://gin-gonic.com)
- [Casbin 文档](https://casbin.org)

## 📄 许可证

MIT License

## 🤝 贡献

欢迎提交 Issue 和 Pull Request！
