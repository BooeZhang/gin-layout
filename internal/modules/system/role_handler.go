package system

import (
	"strconv"

	"github.com/gin-gonic/gin"
)

type RoleHandler struct {
	svc  *RoleService
	perm *PermissionService
}

func NewRoleHandler(svc *RoleService, perm *PermissionService) *RoleHandler {
	return &RoleHandler{svc: svc, perm: perm}
}

func (h *RoleHandler) List(c *gin.Context, _ struct{}) ([]RoleItem, error) {
	roles, err := h.svc.ListAll(c.Request.Context())
	if err != nil {
		return nil, err
	}

	items := make([]RoleItem, 0, len(roles))
	for _, r := range roles {
		items = append(items, RoleItem{ID: r.ID, Code: r.Code, Name: r.Name})
	}
	return items, nil
}

func (h *RoleHandler) GetPermissions(c *gin.Context, _ struct{}) ([]PermissionItem, error) {
	roleID, err := parseRoleID(c)
	if err != nil {
		return nil, err
	}
	return h.perm.List(c.Request.Context(), roleID)
}

func (h *RoleHandler) UpdatePermissions(c *gin.Context, req UpdatePermissionsReq) (struct{}, error) {
	roleID, err := parseRoleID(c)
	if err != nil {
		return struct{}{}, err
	}
	if err := h.perm.Replace(c.Request.Context(), roleID, req.Permissions); err != nil {
		return struct{}{}, err
	}
	return struct{}{}, nil
}

func parseRoleID(c *gin.Context) (int64, error) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		return 0, ErrInvalidRoleID
	}
	return id, nil
}
