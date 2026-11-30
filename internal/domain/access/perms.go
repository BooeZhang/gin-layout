package access

// API 权限码。与种子菜单中的 permCode 保持一致：
// 路由声明权限码，角色通过勾选菜单获得对应权限。
const (
	PermUserList   = "sys:user:list"
	PermUserCreate = "sys:user:create"
	PermUserUpdate = "sys:user:update"
	PermUserDelete = "sys:user:delete"

	PermRoleList    = "sys:role:list"
	PermRoleCreate  = "sys:role:create"
	PermRoleUpdate  = "sys:role:update"
	PermRoleDelete  = "sys:role:delete"
	PermRoleAddUser = "sys:role:addUser"

	PermMenuList   = "sys:menu:list"
	PermMenuCreate = "sys:menu:create"
	PermMenuUpdate = "sys:menu:update"
	PermMenuDelete = "sys:menu:delete"
)
