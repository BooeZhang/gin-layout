package system

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"gin-layout/internal/kernel/page"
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

func (h *RoleHandler) GetAll(c *gin.Context, _ struct{}) ([]RoleItem, error) {
	return h.svc.GetAll(c.Request.Context())
}

func (h *RoleHandler) Create(c *gin.Context, req CreateRoleReq) (CreateRoleRes, error) {
	return h.svc.Create(c.Request.Context(), req)
}

func (h *RoleHandler) GetOne(c *gin.Context, _ struct{}) (*RoleItem, error) {
	roleID, err := parseRoleID(c)
	if err != nil {
		return nil, err
	}

	return h.svc.GetOne(c.Request.Context(), roleID)
}

func (h *RoleHandler) Update(c *gin.Context, req UpdateRoleReq) (UpdateRoleRes, error) {
	roleID, err := parseRoleID(c)
	if err != nil {
		return UpdateRoleRes{}, err
	}

	req.RoleID = roleID

	return h.svc.Update(c.Request.Context(), req)
}

func (h *RoleHandler) Delete(c *gin.Context, _ struct{}) (struct{}, error) {
	roleID, err := parseRoleID(c)
	if err != nil {
		return struct{}{}, err
	}

	return struct{}{}, h.svc.Delete(c.Request.Context(), roleID)
}

func (h *RoleHandler) UserAdd(c *gin.Context, req AssignRoleUsersReq) (AssignRoleUsersRes, error) {
	roleID, err := parseRoleID(c)
	if err != nil {
		return AssignRoleUsersRes{}, err
	}

	return h.svc.UserAdd(c.Request.Context(), roleID, req)
}

func (h *RoleHandler) UserRemove(c *gin.Context, req AssignRoleUsersReq) (AssignRoleUsersRes, error) {
	roleID, err := parseRoleID(c)
	if err != nil {
		return AssignRoleUsersRes{}, err
	}

	return h.svc.UserRemove(c.Request.Context(), roleID, req)
}

func parseRoleID(c *gin.Context) (int64, error) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		return 0, ErrInvalidRoleID
	}

	return id, nil
}
