package httpserver

import (
	"context"
	"errors"
	"net"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"gin-layout/config"
	"gin-layout/internal/platform/httpserver/middleware"
)

type Config struct {
	Host       string
	Port       int
	Mode       string
	RequestLog config.RequestLogConfig
}

type Server struct {
	server *http.Server
}

// NewServer 创建 http 服务器
func NewServer(cfg Config, mount func(*gin.RouterGroup)) *Server {
	gin.SetMode(cfg.Mode)

	engine := gin.New()
	engine.Use(middleware.RequestLifecycle(cfg.RequestLog))
	engine.Use(middleware.CORS())

	if mount != nil {
		mount(&engine.RouterGroup)
	}

	return &Server{server: &http.Server{
		Addr:              net.JoinHostPort(cfg.Host, strconv.Itoa(cfg.Port)),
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
