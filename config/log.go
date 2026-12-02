package config

import (
	"fmt"
	"slices"
	"strings"
)

type LogFormat string

const (
	LogFormatJSON    LogFormat = "json"
	LogFormatConsole LogFormat = "console"
)

var allowedLogLevels = []string{"trace", "debug", "info", "warn", "error", "fatal", "panic"}

// Validate 一次性校验日志配置
func (c *LogConfig) Validate() error {
	format := LogFormat(strings.ToLower(strings.TrimSpace(c.Format)))

	switch format {
	case "":
		format = LogFormatConsole
	case LogFormatJSON, LogFormatConsole:
	default:
		return fmt.Errorf("unsupported log.format %q", c.Format)
	}

	c.Format = string(format)

	level := strings.ToLower(strings.TrimSpace(c.Level))
	if level == "" {
		level = "info"
	}

	if !slices.Contains(allowedLogLevels, level) {
		return fmt.Errorf("unsupported log.level %q", c.Level)
	}

	c.Level = level

	return nil
}
