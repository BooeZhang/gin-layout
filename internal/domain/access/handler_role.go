package access

import (
	"github.com/gin-gonic/gin"
	"github.com/spf13/cast"

	"gin-layout/internal/shared/page"
)

type RoleHandler struct {
	svc *RoleService
}

func NewRoleHandler(svc *RoleService) *RoleHandler {
	return &RoleHandler{svc: svc}
}

func (h *RoleHandler) List(c *gin.Context, req ListRoleReq) (page.Result[RoleItem], error) {
	return h.svc.List(c.Request.Context(), req)
}

func (h *RoleHandler) Create(c *gin.Context, req CreateRoleReq) (CreateRoleRes, error) {
	return h.svc.Create(c.Request.Context(), req)
}

func (h *RoleHandler) GetOne(c *gin.Context, _ struct{}) (*RoleItem, error) {
	id := cast.ToInt64(c.Param("id"))
	if id == 0 {
		return nil, ErrInvalidRoleID
	}
	return h.svc.GetOne(c.Request.Context(), id)
}

func (h *RoleHandler) Update(c *gin.Context, req UpdateRoleReq) (UpdateRoleRes, error) {
	id := cast.ToInt64(c.Param("id"))
	if id == 0 {
		return UpdateRoleRes{}, ErrInvalidRoleID
	}
	req.RoleID = id
	return h.svc.Update(c.Request.Context(), req)
}

func (h *RoleHandler) Delete(c *gin.Context, _ struct{}) (struct{}, error) {
	id := cast.ToInt64(c.Param("id"))
	if id == 0 {
		return struct{}{}, ErrInvalidRoleID
	}
	return struct{}{}, h.svc.Delete(c.Request.Context(), id)
}

func (h *RoleHandler) GetAll(c *gin.Context, _ struct{}) ([]RoleItem, error) {
	return h.svc.GetAll(c.Request.Context())
}

func (h *RoleHandler) UserAdd(c *gin.Context, req UserAddReq) (UserAddRes, error) {
	roleID := cast.ToInt64(c.Param("id"))
	if roleID == 0 {
		return UserAddRes{}, ErrInvalidRoleID
	}
	req.RoleID = roleID
	return h.svc.UserAdd(c.Request.Context(), req)
}

func (h *RoleHandler) UserRemove(c *gin.Context, req UserRemoveReq) (UserRemoveRes, error) {
	roleID := cast.ToInt64(c.Param("id"))
	if roleID == 0 {
		return UserRemoveRes{}, ErrInvalidRoleID
	}
	req.RoleID = roleID
	return h.svc.UserRemove(c.Request.Context(), req)
}
