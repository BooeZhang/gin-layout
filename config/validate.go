package config

import (
	"fmt"
	"strings"
)

func (c *Config) Validate() error {
	if c == nil {
		return fmt.Errorf("config is nil")
	}

	if strings.TrimSpace(c.Server.Host) == "" {
		return fmt.Errorf("server.host must not be empty")
	}

	if c.Server.Port < 1 || c.Server.Port > 65535 {
		return fmt.Errorf("server.port must be between 1 and 65535")
	}

	switch c.Server.Mode {
	case "debug", "release", "test":
	default:
		return fmt.Errorf("server.mode must be debug, release or test")
	}

	if err := c.validateDatabase(); err != nil {
		return err
	}

	// Redis 为空时使用进程内令牌黑名单，适合单实例开发。
	if strings.TrimSpace(c.JWT.Secret) == "" {
		return fmt.Errorf("jwt.secret must not be empty")
	}

	if c.JWT.AccessExpired < 1 || c.JWT.RefreshExpired < 1 {
		return fmt.Errorf("jwt.accessExpired and jwt.refreshExpired must be positive")
	}

	if strings.TrimSpace(c.Casbin.ModelPath) == "" {
		return fmt.Errorf("casbin.modelPath must not be empty")
	}

	if err := c.APIDoc.Validate(); err != nil {
		return err
	}

	if err := c.Log.Validate(); err != nil {
		return err
	}

	return nil
}

// 先校验连接字段与驱动，再派生 DSN，避免用非法配置构建连接串
func (c *Config) validateDatabase() error {
	cfg := &c.Database
	if _, ok := dsnBuilders[cfg.Driver]; !ok {
		return fmt.Errorf("unsupported database driver %q", cfg.Driver)
	}

	if strings.TrimSpace(cfg.DSN) != "" {
		return nil
	}

	switch cfg.Driver {
	case "sqlite":
		if strings.TrimSpace(cfg.DBFile) == "" {
			return fmt.Errorf("database.dbFile must not be empty for sqlite")
		}
	default:
		if strings.TrimSpace(cfg.Host) == "" {
			return fmt.Errorf("database.host must not be empty")
		}
		if cfg.Port < 1 || cfg.Port > 65535 {
			return fmt.Errorf("database.port must be between 1 and 65535")
		}
		if strings.TrimSpace(cfg.User) == "" {
			return fmt.Errorf("database.user must not be empty")
		}
		if strings.TrimSpace(cfg.Database) == "" {
			return fmt.Errorf("database.database must not be empty")
		}
	}

	dsn, err := BuildDSN(*cfg)
	if err != nil {
		return fmt.Errorf("build database DSN: %w", err)
	}

	if strings.TrimSpace(dsn) == "" {
		return fmt.Errorf("database.dsn is empty after build")
	}

	cfg.DSN = dsn

	return nil
}
