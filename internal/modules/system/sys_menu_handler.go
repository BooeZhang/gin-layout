package system

import (
	"strconv"

	"github.com/gin-gonic/gin"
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
	id, err := parseMenuID(c)
	if err != nil {
		return nil, err
	}

	return h.svc.GetOne(c.Request.Context(), id)
}

func (h *MenuHandler) Update(c *gin.Context, req UpdateMenuReq) (UpdateMenuRes, error) {
	id, err := parseMenuID(c)
	if err != nil {
		return UpdateMenuRes{}, err
	}

	req.MenuID = id

	return h.svc.Update(c.Request.Context(), req)
}

func (h *MenuHandler) Delete(c *gin.Context, _ struct{}) (struct{}, error) {
	id, err := parseMenuID(c)
	if err != nil {
		return struct{}{}, err
	}

	return struct{}{}, h.svc.Delete(c.Request.Context(), id)
}

func parseMenuID(c *gin.Context) (int64, error) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		return 0, ErrInvalidMenuID
	}

	return id, nil
}
