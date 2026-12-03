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

const (
	RequestBodyModeAlways = "always"
	RequestBodyModeErrors = "errors"
	RequestBodyModeOff    = "off"
)

var allowedLogLevels = []string{"trace", "debug", "info", "warn", "error", "fatal", "panic"}

var defaultRedactKeys = []string{
	"password",
	"oldPassword",
	"newPassword",
	"token",
	"accessToken",
	"refreshToken",
	"authorization",
	"cookie",
	"set-cookie",
	"secret",
	"apiKey",
	"api-key",
}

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

	return c.RequestLog.Validate()
}

// RequestLogConfig 控制请求级日志的捕获与脱敏
type RequestLogConfig struct {
	Enabled        *bool    `mapstructure:"enabled"`
	BodyMode       string   `mapstructure:"bodyMode"` // always | errors | off
	MaxBodyBytes   int      `mapstructure:"maxBodyBytes"`
	MaxHeaderBytes int      `mapstructure:"maxHeaderBytes"`
	RedactKeys     []string `mapstructure:"redactKeys"`
	ExcludePaths   []string `mapstructure:"excludePaths"`
}

func (c RequestLogConfig) IsEnabled() bool {
	return c.Enabled == nil || *c.Enabled
}

func (c *RequestLogConfig) Validate() error {
	if c.Enabled == nil {
		enabled := true
		c.Enabled = &enabled
	}

	mode := strings.ToLower(strings.TrimSpace(c.BodyMode))
	if mode == "" {
		mode = RequestBodyModeAlways
	}

	switch mode {
	case RequestBodyModeAlways, RequestBodyModeErrors, RequestBodyModeOff:
	default:
		return fmt.Errorf("unsupported log.requestLog.bodyMode %q", c.BodyMode)
	}

	c.BodyMode = mode

	if c.MaxBodyBytes <= 0 {
		c.MaxBodyBytes = 32 * 1024
	}
	if c.MaxHeaderBytes <= 0 {
		c.MaxHeaderBytes = 8 * 1024
	}
	if len(c.RedactKeys) == 0 {
		c.RedactKeys = append([]string(nil), defaultRedactKeys...)
	}

	return nil
}
