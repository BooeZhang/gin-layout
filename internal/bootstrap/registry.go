package bootstrap

import (
	"gin-layout/internal/domain/access"
	"gin-layout/internal/http/router"
)

// registry 是应用内模块的唯一清单。
// 新增模块时只在这里追加一行；cmd/migrate 也复用同一份清单。
func registry(httpAPI *router.AdminRouter) []Module {
	return []Module{
		httpAPI,
	}
}

// mounterList 把 []Module 转成 []router.Mounter（Go 切片不协变）。
func mounterList(modules []Module) []router.Mounter {
	out := make([]router.Mounter, len(modules))
	for i, m := range modules {
		out[i] = m
	}
	return out
}

// Models 返回应用全部持久化模型，cmd/migrate 复用这份清单。
func Models() []any {
	return []any{
		&access.SysUser{},
		&access.SysUserRole{},
		&access.Role{},
		&access.RoleMenu{},
		&access.Menu{},
	}
}
