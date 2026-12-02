package health

import (
	"context"
	"time"

	"github.com/gin-gonic/gin"

	domainhealth "gin-layout/internal/domain/health"
)

type Handler struct{ svc *domainhealth.Service }

func NewHandler(svc *domainhealth.Service) *Handler { return &Handler{svc: svc} }

type CheckResult struct {
	Status  string `json:"status"`
	Details Detail `json:"details"`
}

type Detail struct {
	Database string `json:"database"`
	Redis    string `json:"redis"`
}

func (h *Handler) Check(c *gin.Context, _ struct{}) (CheckResult, error) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancel()

	status, err := h.svc.Check(ctx)
	if err != nil {
		return CheckResult{}, err
	}

	return CheckResult{
		Status:  "ok",
		Details: Detail{Database: status.Database, Redis: status.Redis},
	}, nil
}
