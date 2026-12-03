# gin-layout

面向业务交付的 Go 模块化单体脚手架。业务按垂直切片写在 `internal/modules/<name>`，一个功能只在一个目录里完成。

## 设计原则

- **垂直切片**：一个模块拥有自己的模型、仓储、服务、DTO、HTTP 适配、路由与权限码。
- **框架适配在切片内**：`handler.go` / `module.go` 是接触 gin 的文件；`repository.go` 接触 GORM。业务逻辑仍集中在 `service.go`。
- **模块可协作**：跨模块优先依赖对方导出的 Service/Repository；在消费方定义最小接口并写本地适配器。模块不得 import `bootstrap`，循环依赖由 Go 编译器拒绝。
- **显式组合**：模块实例由 `module.Build` 根据 `Definition.New` 自动构造；`bootstrap` 只提供共享基础设施与模块清单。
- **显式事务**：Service 用 `db.Transaction` 开事务，事务内通过 `repo.WithTx(tx)` 取仓储。
- **依赖可验证**：`internal/arch` 用 `go list` 守住依赖方向。

## 目录

```text
cmd/app                 # HTTP 服务入口
cmd/migrate             # GORM AutoMigrate 入口
config/                 # 基础设施配置（叶子包）
internal/kernel/        # 契约：module/auth/policy/page/apperr/reqctx
internal/platform/      # 契约实现：httpserver(+middleware/response)/db/redis/jwt/auth/casbin/log
internal/modules/       # 业务垂直切片
internal/bootstrap/     # 组合根、模块清单、启动 seed
tools/scaffold/         # new-module 生成器 + _template
```

一个模块的典型结构：

```text
internal/modules/orders/
    item.go            # 实体与领域行为
    repository.go      # Repository + GORM 实现
    service.go         # 用例、事务
    dto.go             # 请求/响应结构
    handler.go         # gin 绑定与响应映射
    module.go          # Definition + New + Mount
    errors.go
```

## 依赖规则

```text
cmd -> bootstrap -> {modules, platform, kernel, config}
modules -> kernel, platform, config, 其他模块（无环）
platform -> kernel, config
kernel -> 标准库/第三方/config
module 禁止 import bootstrap
```

跨模块协作：本仓库中 `user`、`role`、用户-角色关系属于同一个 system 业务域，已合并为 `internal/modules/system`，不存在模块间来回依赖。

确实需要跨模块时，优先：

- 消费方定义最小接口 + 本地适配器，不修改 `bootstrap`；
- 频繁或双向依赖则合并模块，或增加编排服务，避免让两个模块 service 互相 import；
- 模块间循环依赖由 `go build` 拒绝。

`internal/arch` 会校验：模块不得 import `bootstrap`、platform 不得 import 模块。

## 快速开始

要求：Go 1.26+；默认数据库为 SQLite。Redis 可选：用于令牌吊销黑名单，不配置时使用进程内实现。Casbin 当前为单实例内存策略，不需要 Redis。

```bash
go mod download
make migrate
make dev
```

默认账号：`admin / admin123`。健康检查：`GET /health`。

> `web/` 是独立前端项目，未跟随本次后端接口重构；接入时按新路由调整。

## 新增业务模块

```bash
make new-module name=orders
```

生成器会：

1. 复制 `tools/scaffold/_template` 到 `internal/modules/orders`；
2. 替换包名与类型名；
3. 在 `internal/bootstrap/registry.go` 注册 `orders.Definition`。

框架层无需任何修改。生成后：

```bash
make check
```

## 模块契约

```go
var Definition = module.Definition{
    Models: Models(),
    New:    New,
}

func New(deps module.Deps) (module.Module, error) { ... }

func (m *Module) Mount(root *gin.RouterGroup) { ... }
```

- `Models` 由 `cmd/migrate` 统一执行 GORM `AutoMigrate`，普通 CRUD 模块不需要手写迁移。
- 普通模块把 `New` 挂到 `Definition`，`module.Build` 自动构造；跨模块依赖在模块内部用本地端口/适配器解决，不需要修改 `bootstrap`。
- 可选实现 `module.Initializer` 做启动播种，必须幂等；系统管理员 seed 固定在 `bootstrap`。

## HTTP 与权限

模块直接使用 `httpserver` 的 `response` 与 `middleware` 子包：

```go
func (m *Module) Mount(root *gin.RouterGroup) {
    api := root.Group("/api/v1/orders")
    api.Use(middleware.Auth(m.tokens), middleware.RBAC(m.policy))
    api.GET("", response.Query(m.handler.List))
    api.POST("", response.JSON(m.handler.Create))
}
```

Casbin 使用 Gin 的 `FullPath()` + HTTP 方法作为 `obj`/`act`，模型支持 `keyMatch2` 路径参数：

```text
p, ADMIN, *, *
p, OPERATOR, /api/v1/orders, GET
p, OPERATOR, /api/v1/orders/:id, PUT
```

- 角色编码由登录时写入 JWT，RBAC 中间件按路径与方法执行 `Enforce(role, path, method)`。
- 管理后台通过角色权限接口维护策略：
  - `GET /api/v1/roles/:id/permissions`
  - `PUT /api/v1/roles/:id/permissions`
- 管理员角色由 seed 写入 `p, ADMIN, *, *` 通配策略；业务权限不再写进代码。
- 公开路由（登录、刷新、健康检查）不挂 RBAC；`/users/me` 只挂认证不挂 RBAC。

## 请求日志

`internal/platform/httpserver/middleware` 用一个 `RequestLifecycle` 中间件统一处理：

- request id
- panic recovery
- 错误响应写出
- 请求/响应捕获
- 每个请求一条结构化日志

```text
RequestLifecycle -> CORS -> Auth -> RBAC -> Handler
```

日志包含 method、route、path、query、headers、body、status、response body、用户、耗时、错误和 panic。敏感字段默认脱敏，body/header/query 有大小上限。

```toml
[log.requestLog]
enabled = true
bodyMode = "always"       # always | errors | off
maxBodyBytes = 32768
maxHeaderBytes = 8192
# excludePaths = ["/health"]
```

`bodyMode = "errors"` 时只记录 4xx/5xx 的请求和响应体；生产环境可配合 `excludePaths` 降低日志量。

## 事务约定

事务只在 Service 开启；Repository 不自己开事务。

```go
err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
    txRepo := s.repo.WithTx(tx)
    if err := txRepo.Create(ctx, entity); err != nil {
        return err
    }
    return txRepo.UpdateStatus(ctx, entity.ID, "pending")
})
```

事务块内只使用 `WithTx` 派生的仓储；网络调用、缓存、消息、权限同步放到提交之后。

## 配置

配置集中在 `config.Config`，使用显式字段与 `mapstructure` tag：

```go
type Config struct {
    Server   ServerConfig   `mapstructure:"server"`
    Database DatabaseConfig `mapstructure:"database"`
    // ...
}
```

单体应用不为“以后可能有”的模块预置通用配置容器。某个模块真正需要配置时，再在 `Config` 中增加一个显式字段并在 `Validate` 中校验；配置项与代码、IDE 跳转和启动校验保持一一对应。

## 测试

```bash
make test        # go test -race ./...
make check       # gofmt + vet + tests
make new-module name=demo
```

`internal/arch` 会校验模块边界；`internal/bootstrap/seed_test.go` 覆盖管理员 seed 的幂等性。

## 已内置

- JWT 双令牌 + Redis 吊销黑名单
- Casbin RBAC（角色 + 请求路径 + HTTP 方法）
- GORM 多数据库连接
- GORM AutoMigrate（`cmd/migrate`）
- 统一响应 `{code,message,data}` 与五位业务错误码
- 请求 ID、结构化日志、panic 恢复、CORS
- 模块生成器与架构测试
