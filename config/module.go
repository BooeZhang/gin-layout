package config

import "github.com/go-viper/mapstructure/v2"

// Module 解析 [modules.<name>] 配置段。
// 模块自带配置结构体，不把字段堆进全局 Config。
func Module[T any](cfg *Config, name string) (T, error) {
	var out T
	if cfg == nil || cfg.Modules == nil {
		return out, nil
	}
	raw, ok := cfg.Modules[name]
	if !ok {
		return out, nil
	}
	if err := mapstructure.Decode(raw, &out); err != nil {
		return out, err
	}
	return out, nil
}
