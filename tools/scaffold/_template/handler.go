package example

import (
	"github.com/gin-gonic/gin"
)

type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) List(c *gin.Context, _ struct{}) ([]ItemRes, error) {
	items, err := h.svc.List(c.Request.Context())
	if err != nil {
		return nil, err
	}

	out := make([]ItemRes, 0, len(items))
	for _, item := range items {
		out = append(out, fromItem(item))
	}
	return out, nil
}

func (h *Handler) Create(c *gin.Context, req CreateItemReq) (ItemRes, error) {
	item, err := h.svc.Create(c.Request.Context(), req.Name)
	if err != nil {
		return ItemRes{}, err
	}
	return fromItem(*item), nil
}
