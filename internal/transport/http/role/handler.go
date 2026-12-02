package role

import (
	"github.com/gin-gonic/gin"

	domainrole "gin-layout/internal/domain/system/role"
)

type Handler struct{ svc *domainrole.Service }

func NewHandler(svc *domainrole.Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) List(c *gin.Context, _ struct{}) ([]Item, error) {
	roles, err := h.svc.ListAll(c.Request.Context())
	if err != nil {
		return nil, err
	}

	items := make([]Item, 0, len(roles))
	for _, r := range roles {
		items = append(items, Item{ID: r.ID, Code: r.Code, Name: r.Name})
	}
	return items, nil
}
