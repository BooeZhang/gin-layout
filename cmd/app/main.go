package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"gin-layout/config"
	"gin-layout/internal/bootstrap"
	"gin-layout/internal/platform/log"
)

func main() {
	configPath := flag.String("c", "etc/config.toml", "config file path")
	flag.Parse()

	cfg, err := config.Load(*configPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "load config: %v\n", err)
		os.Exit(1)
	}

	app, err := bootstrap.NewApp(cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "start app: %v\n", err)
		os.Exit(1)
	}
	defer app.Cleanup()

	serverErr := make(chan error, 1)
	go func() { serverErr <- app.HTTPServer.Start() }()

	log.Info().Str("host", cfg.Server.Host).Int("port", cfg.Server.Port).Msg("server started")
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	defer signal.Stop(quit)

	select {
	case err := <-serverErr:
		if err != nil {
			log.Error().Err(err).Msg("server stopped")
		}
		return
	case sig := <-quit:
		log.Info().Str("signal", sig.String()).Msg("shutdown signal received")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := app.HTTPServer.Shutdown(ctx); err != nil {
		log.Error().Err(err).Msg("server shutdown failed")
	}
	if err := <-serverErr; err != nil {
		log.Error().Err(err).Msg("server stopped with error")
	}
}
