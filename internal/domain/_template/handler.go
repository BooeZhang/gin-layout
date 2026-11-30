package example

import "github.com/gin-gonic/gin"

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) List(c *gin.Context, _ struct{}) ([]Item, error) {
	return h.svc.List(c.Request.Context())
}

func (h *Handler) Create(c *gin.Context, req CreateItemReq) (*Item, error) {
	return h.svc.Create(c.Request.Context(), req.Name)
}

type CreateItemReq struct {
	Name string `json:"name" binding:"required"`
}
