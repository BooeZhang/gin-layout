package main

import (
	"flag"
	"fmt"
	"os"

	"gin-layout/config"
	"gin-layout/internal/kernel/module"
	"gin-layout/internal/modules"
	"gin-layout/internal/platform/db"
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
	if err := log.Init(cfg.Log); err != nil {
		fmt.Fprintf(os.Stderr, "init log: %v\n", err)
		os.Exit(1)
	}

	database, err := db.Open(cfg.Database)
	if err != nil {
		log.Error().Err(err).Msg("connect database failed")
		os.Exit(1)
	}
	defer func() {
		if err := db.Close(database); err != nil {
			log.Error().Err(err).Msg("close database failed")
		}
	}()

	models := module.Models(modules.Definitions...)
	if len(models) == 0 {
		log.Warn().Msg("no models to migrate")
		return
	}

	if err := database.AutoMigrate(models...); err != nil {
		log.Error().Err(err).Msg("auto migrate failed")
		os.Exit(1)
	}

	log.Info().Str("driver", cfg.Database.Driver).Msg("auto migrate completed")
}
