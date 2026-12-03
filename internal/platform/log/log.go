// Package log 提供 zerolog 初始化与上下文日志
package log

import (
	"context"
	"io"
	"os"
	"strings"
	"time"

	"github.com/rs/zerolog"

	"gin-layout/config"
	"gin-layout/internal/kernel/reqctx"
)

var logger = zerolog.New(os.Stdout).With().Timestamp().Logger()

func Init(cfg config.LogConfig) error {
	level := zerolog.InfoLevel
	if strings.TrimSpace(cfg.Level) != "" {
		parsed, err := zerolog.ParseLevel(strings.ToLower(cfg.Level))
		if err != nil {
			return err
		}

		level = parsed
	}

	zerolog.TimeFieldFormat = time.RFC3339Nano

	var out io.Writer = os.Stdout
	if strings.ToLower(cfg.Format) != "json" {
		out = zerolog.ConsoleWriter{Out: os.Stdout, TimeFormat: time.RFC3339}
	}

	logger = zerolog.New(out).
		Level(level).
		With().
		Timestamp().
		Caller().
		Logger()
	return nil
}

func Ctx(ctx context.Context) *zerolog.Logger {
	l := logger.With().
		Str("request_id", reqctx.RequestID(ctx)).
		Logger()

	return &l
}

// SetOutput 替换全局日志输出，主要用于测试和嵌入式场景。
func SetOutput(w io.Writer) {
	logger = logger.Output(w)
}

func Debug() *zerolog.Event { return logger.Debug() }

func Info() *zerolog.Event  { return logger.Info() }
func Warn() *zerolog.Event  { return logger.Warn() }
func Error() *zerolog.Event { return logger.Error() }
