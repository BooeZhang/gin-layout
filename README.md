# gin-layout

面向业务交付的 Go 模块化单体脚手架。业务只写 `internal/domain`，框架层不随业务增长而修改。

## 设计原则

- **业务垂直切片**：一个模块拥有自己的模型、DTO、仓储、服务、HTTP 适配、迁移与种子。
- **框架可替换**：domain 只依赖 `internal/contract`，不 import gin。
- **显式注册**：模块清单只有 `internal/domain/registry.go` 一处。
- **显式事务**：Service 用 `db.Transaction` 开事务，事务内通过 `repo.WithTx(tx)` 取仓储。
- **依赖可验证**：`internal/arch` 用 `go list` 守住依赖方向。

## 目录

```text
cmd/app                 # HTTP 服务入口
cmd/migrate             # 迁移入口
config/                 # 基础设施配置（叶子包）
internal/contract/      # 契约：module/transport/auth/policy/migration/page/apperr/reqctx
internal/platform/      # 契约实现：httpserver/db/redis/jwt/auth/casbin/log
internal/domain/        # 业务垂直切片 + registry.go
internal/bootstrap/     # 组合根
tools/scaffold/         # new-module 生成器
```

## 依赖规则

```text
cmd -> bootstrap -> {domain registry, platform, contract, config}
domain -> contract, config
platform -> contract, config
contract -> 标准库/第三方
```

`domain` 禁止 import `platform`、`bootstrap`、gin。跨域协作通过 `contract` 契约或组合根注入，不允许 domain 之间直接 import。

## 快速开始

要求：Go 1.26+；默认数据库为 SQLite。Redis 可选：单实例开发不配 Redis 时使用进程内令牌黑名单；生产多副本必须配置 Redis。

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

1. 复制 `internal/domain/_template` 到 `internal/domain/orders`；
2. 替换包名与类型名；
3. 在 `internal/domain/registry.go` 注册 `orders.Definition`。

框架层无需任何修改。生成后：

```bash
make check
```

## 模块契约

```go
var Definition = module.Definition{
    Migrations: []migration.Step{
        {ID: "orders:0001", Up: func(db *gorm.DB) error { return db.AutoMigrate(&Order{}) }},
    },
    New: New,
}
```

- `Migrations` 供 `cmd/migrate` 静态读取，不构造模块。
- `New(deps)` 装配模块自己的 Repository / Service / Handler。
- 可选实现 `module.Initializer` 做启动播种，必须幂等。

## HTTP 与权限

domain 使用 `internal/contract/transport`，不接触 gin：

```go
func (m *Module) Mount(root transport.Router) {
    api := root.Group("/api/v1/orders", transport.Auth())
    api.GET("", transport.Query(m.handler.List), transport.Permit("orders:list"))
    api.POST("", transport.JSON(m.handler.Create), transport.Permit("orders:create"))
}
```

`transport.Auth()`、`transport.Permit(code)` 由 `platform/httpserver` 解释；认证管理器与 Casbin 都通过契约注入。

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

`internal/arch` 会校验：domain 不依赖 gin/platform/bootstrap，platform 不依赖 domain，contract 不依赖其他 internal 包。

## 已内置

- JWT 双令牌 + Redis 吊销黑名单
- Casbin RBAC（路由权限码）
- GORM 多数据库连接
- 版本化迁移（`schema_migrations`）
- 统一响应 `{code,message,data}` 与五位业务错误码
- 请求 ID、结构化日志、panic 恢复、CORS
- 模块生成器与架构测试
