package log

import "gin-layout/config"

// Config 与 Format 是 config 中日志配置的别名，保持 log 包内调用简洁。
type Config = config.LogConfig

type Format = config.LogFormat

const (
	FormatJSON    = config.LogFormatJSON
	FormatConsole = config.LogFormatConsole
)
