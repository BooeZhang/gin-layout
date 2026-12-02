package example

import "gin-layout/internal/contract/transport"

type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) List(c transport.Context, _ struct{}) ([]Item, error) {
	return h.svc.List(c.Context())
}

func (h *Handler) Create(c transport.Context, req CreateItemReq) (*Item, error) {
	return h.svc.Create(c.Context(), req.Name)
}
