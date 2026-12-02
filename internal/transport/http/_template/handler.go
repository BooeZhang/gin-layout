package example

import (
	"github.com/gin-gonic/gin"

	domainexample "gin-layout/internal/domain/example"
)

type Handler struct{ svc *domainexample.Service }

func NewHandler(svc *domainexample.Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) List(c *gin.Context, _ struct{}) ([]Item, error) {
	items, err := h.svc.List(c.Request.Context())
	if err != nil {
		return nil, err
	}

	out := make([]Item, 0, len(items))
	for _, item := range items {
		out = append(out, fromDomain(item))
	}
	return out, nil
}

func (h *Handler) Create(c *gin.Context, req CreateItemReq) (Item, error) {
	item, err := h.svc.Create(c.Request.Context(), req.Name)
	if err != nil {
		return Item{}, err
	}
	return fromDomain(*item), nil
}
