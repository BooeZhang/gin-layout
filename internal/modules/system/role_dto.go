package system

type RoleItem struct {
	ID   int64  `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
}

type PermissionItem struct {
	Path   string `json:"path"`
	Method string `json:"method"`
}

type UpdatePermissionsReq struct {
	Permissions []PermissionItem `json:"permissions"`
}
