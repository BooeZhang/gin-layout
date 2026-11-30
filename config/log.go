package config

import (
	"fmt"
	"time"

	"github.com/rs/zerolog"
)

type LogFormat string

const (
	LogFormatJSON    LogFormat = "json"
	LogFormatConsole LogFormat = "console"
)

// LogConfig 日志配置。放在 config 包内，避免 config 反向依赖 infra/log。
type LogConfig struct {
	Level       string          `mapstructure:"level"`
	Format      LogFormat       `mapstructure:"format"`
	Service     string          `mapstructure:"service"`
	Environment string          `mapstructure:"environment"`
	Version     string          `mapstructure:"version"`
	Caller      bool            `mapstructure:"caller"`
	Color       bool            `mapstructure:"color"`
	TimeFormat  string          `mapstructure:"time_format"`
	Output      LogOutputConfig `mapstructure:"output"`
}

type LogOutputConfig struct {
	Stdout bool           `mapstructure:"stdout"`
	Stderr bool           `mapstructure:"stderr"`
	File   *LogFileConfig `mapstructure:"file"`
}

type LogFileConfig struct {
	Filename   string `mapstructure:"filename"`
	MaxSize    int    `mapstructure:"max_size"`
	MaxBackups int    `mapstructure:"max_backups"`
	MaxAge     int    `mapstructure:"max_age"`
	Compress   bool   `mapstructure:"compress"`
	LocalTime  bool   `mapstructure:"local_time"`
}

// Validate 返回补全默认值后的配置。
func (c LogConfig) Validate() (LogConfig, error) {
	if c.TimeFormat == "" {
		c.TimeFormat = time.RFC3339Nano
	}

	switch c.Format {
	case LogFormatJSON, LogFormatConsole:
	default:
		return LogConfig{}, fmt.Errorf("unsupported log format %q", c.Format)
	}

	if c.Level == "" {
		return LogConfig{}, fmt.Errorf("log level must not be empty")
	}
	if _, err := zerolog.ParseLevel(c.Level); err != nil {
		return LogConfig{}, fmt.Errorf("invalid log level %q: %w", c.Level, err)
	}

	if !c.Output.Stdout && !c.Output.Stderr && c.Output.File == nil {
		return LogConfig{}, fmt.Errorf("at least one log output must be configured")
	}

	if c.Output.File != nil {
		f := c.Output.File
		if f.Filename == "" {
			return LogConfig{}, fmt.Errorf("log file filename must not be empty")
		}
		if f.MaxSize < 0 {
			return LogConfig{}, fmt.Errorf("log file max_size must be >= 0")
		}
		if f.MaxBackups < 0 {
			return LogConfig{}, fmt.Errorf("log file max_backups must be >= 0")
		}
		if f.MaxAge < 0 {
			return LogConfig{}, fmt.Errorf("log file max_age must be >= 0")
		}
	}

	return c, nil
}
