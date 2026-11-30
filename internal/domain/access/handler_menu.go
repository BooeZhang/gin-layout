package access

import (
	"github.com/gin-gonic/gin"
	"github.com/spf13/cast"
)

type MenuHandler struct {
	svc *MenuService
}

func NewMenuHandler(svc *MenuService) *MenuHandler {
	return &MenuHandler{svc: svc}
}

func (h *MenuHandler) List(c *gin.Context, _ struct{}) ([]MenuItem, error) {
	return h.svc.List(c.Request.Context())
}

func (h *MenuHandler) Create(c *gin.Context, req CreateMenuReq) (CreateMenuRes, error) {
	return h.svc.Create(c.Request.Context(), req)
}

func (h *MenuHandler) GetOne(c *gin.Context, _ struct{}) (*MenuItem, error) {
	id := cast.ToInt64(c.Param("id"))
	if id == 0 {
		return nil, ErrInvalidMenuID
	}
	return h.svc.GetOne(c.Request.Context(), id)
}

func (h *MenuHandler) Update(c *gin.Context, req UpdateMenuReq) (UpdateMenuRes, error) {
	id := cast.ToInt64(c.Param("id"))
	if id == 0 {
		return UpdateMenuRes{}, ErrInvalidMenuID
	}
	req.MenuID = id
	return h.svc.Update(c.Request.Context(), req)
}

func (h *MenuHandler) Delete(c *gin.Context, _ struct{}) (struct{}, error) {
	id := cast.ToInt64(c.Param("id"))
	if id == 0 {
		return struct{}{}, ErrInvalidMenuID
	}
	return struct{}{}, h.svc.Delete(c.Request.Context(), id)
}
