package httpserver

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"gin-layout/internal/contract/auth"
	"gin-layout/internal/contract/policy"
	"gin-layout/internal/contract/transport"
)

type Config struct {
	Host string
	Port int
	Mode string
}

type Server struct {
	server *http.Server
}

func NewServer(cfg Config, tokens auth.Manager, policies policy.Manager, mount func(transport.Router)) *Server {
	gin.SetMode(cfg.Mode)
	engine := gin.New()
	engine.Use(requestIDMiddleware())
	engine.Use(recoveryMiddleware())
	engine.Use(loggerMiddleware())
	engine.Use(errorMiddleware())
	engine.Use(corsMiddleware())

	if mount != nil {
		mount(NewGroup(engine, tokens, policies))
	}

	return &Server{server: &http.Server{
		Addr:              fmt.Sprintf("%s:%d", cfg.Host, cfg.Port),
		Handler:           engine,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       120 * time.Second,
	}}
}

func (s *Server) Start() error {
	if err := s.server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func (s *Server) Shutdown(ctx context.Context) error {
	return s.server.Shutdown(ctx)
}
