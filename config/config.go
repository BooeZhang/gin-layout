// Package config 定义应用配置。
// 单体应用优先使用显式类型字段；不要为假想需求预置通用配置容器。
package config

import "time"

type Config struct {
	Server      ServerConfig      `mapstructure:"server"`
	Database    DatabaseConfig    `mapstructure:"database"`
	Redis       RedisConfig       `mapstructure:"redis"`
	JWT         JWTConfig         `mapstructure:"jwt"`
	Casbin      CasbinConfig      `mapstructure:"casbin"`
	Initializer InitializerConfig `mapstructure:"initializer"`
	APIDoc      APIDocConfig      `mapstructure:"apidoc"`
	Log         LogConfig         `mapstructure:"log"`
}

type ServerConfig struct {
	Host string `mapstructure:"host"`
	Port int    `mapstructure:"port"`
	Mode string `mapstructure:"mode"`
}

type DatabaseConfig struct {
	Driver string `mapstructure:"driver"`
	DSN    string `mapstructure:"dsn"`

	Host            string `mapstructure:"host"`
	Port            int    `mapstructure:"port"`
	User            string `mapstructure:"user"`
	Password        string `mapstructure:"password"`
	Database        string `mapstructure:"database"`
	SSLMode         string `mapstructure:"sslmode"`
	DBFile          string `mapstructure:"dbFile"`
	MaxOpenConns    int    `mapstructure:"maxOpenConns"`
	MaxIdleConns    int    `mapstructure:"maxIdleConns"`
	ConnMaxLifetime int    `mapstructure:"connMaxLifetime"`
	LogLevel        string `mapstructure:"logLevel"`
}

type RedisConfig struct {
	Mode     string   `mapstructure:"mode"`
	Addrs    []string `mapstructure:"addrs"`
	Password string   `mapstructure:"password"`
	DB       int      `mapstructure:"db"`
	PoolSize int      `mapstructure:"poolSize"`
}

type JWTConfig struct {
	Secret         string `mapstructure:"secret"`
	AccessExpired  int    `mapstructure:"accessExpired"`
	RefreshExpired int    `mapstructure:"refreshExpired"`
}

type CasbinConfig struct {
	ModelPath string `mapstructure:"modelPath"`
}

type InitializerConfig struct {
	AdminAccount  string `mapstructure:"adminAccount"`
	AdminPassword string `mapstructure:"adminPassword"`
	AdminRoleName string `mapstructure:"adminRoleName"`
	AdminRoleCode string `mapstructure:"adminRoleCode"`
}

type LogConfig struct {
	Level      string           `mapstructure:"level"`
	Format     string           `mapstructure:"format"`
	RequestLog RequestLogConfig `mapstructure:"requestLog"`
}

func (c DatabaseConfig) ConnMaxLifetimeDuration() time.Duration {
	return time.Duration(c.ConnMaxLifetime) * time.Second
}
