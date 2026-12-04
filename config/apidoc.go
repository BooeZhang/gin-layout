package config

import (
	"fmt"
	"strings"
)

// APIDocConfig 控制内嵌 OpenAPI 与 Swagger UI 的挂载。
type APIDocConfig struct {
	Enabled  bool   `mapstructure:"enabled"`
	SpecPath string `mapstructure:"specPath"`
	UIPath   string `mapstructure:"uiPath"`
}

func (c *APIDocConfig) Validate() error {
	c.SpecPath = normalizeRoutePath(c.SpecPath, "/openapi.yaml")
	c.UIPath = normalizeRoutePath(c.UIPath, "/docs")

	if c.Enabled && c.SpecPath == c.UIPath {
		return fmt.Errorf("apidoc.specPath and apidoc.uiPath must be different")
	}

	return nil
}

func normalizeRoutePath(path, fallback string) string {
	path = strings.TrimSpace(path)
	if path == "" {
		return fallback
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}

	return path
}
