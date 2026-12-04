package system

func Models() []any {
	return []any{
		&SysUserRow{},
		&SysUserRoleRow{},
		&SysRoleRow{},
		&SysRoleMenuRow{},
		&SysMenuRow{},
	}
}
