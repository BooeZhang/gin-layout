package access

// AdminPolicy 收敛超级管理员判定，避免业务服务持有整份配置。
type AdminPolicy struct {
	Account  string
	RoleCode string
}

func (p AdminPolicy) IsAdmin(account string) bool {
	return p.Account != "" && account == p.Account
}

func (p AdminPolicy) IsAdminRole(roleCode string) bool {
	return p.RoleCode != "" && roleCode == p.RoleCode
}
