# ADR 0001: 模块化单体与硬边界

## 决策

采用模块化单体：

- `shared` 只放契约，禁止依赖其他 `internal` 包。
- `infra` 是技术实现，禁止 import `domain` / `http`。
- `http` 只放通用传输，除 `http/router` 组装层外禁止 import `domain`。
- `domain/<module>` 是垂直切片；模块之间禁止互相 import，需要只读能力时只允许依赖对方 `domain/<module>/api`，装配在 `bootstrap` 完成。
- `domain` 允许依赖 `infra` 与 `http/{server,middleware}`。这是为保持功能内聚而接受的取舍；复杂核心域可在模块内新增纯 `core/` 子包。
- 边界由 `internal/arch` 的 `go list` 测试强制执行。

## 模块契约

`bootstrap.Module` 只有 `Name / Models / Mount`。模块不是迷你进程：不持有 Start/Stop/Health，进程生命周期归 `bootstrap`，资源关闭归 `infra`。

## 后果

- 新增业务域只需新增目录并在 `bootstrap/registry.go` 注册一行。
- 新增域不会修改中央路由/迁移文件。
- 模块边界失效时 CI 直接失败，而不是靠约定。

## 表归属

- 每个模块只读写自己的表；禁止跨模块 SQL join 或直接写对方关联表。
- 新模块表名使用 `<module>_` 前缀（模板中的 `example_items` 会自动变成 `<module>_items`）。
- `access` 模块保留历史表名（`sys_user`、`roles`、`menus` 等），避免一次性数据迁移；新模块不再沿用无前缀命名。
