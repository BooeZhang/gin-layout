package config

import "fmt"

var dsnBuilders = map[string]func(DatabaseConfig) string{
	"mysql": func(c DatabaseConfig) string {
		return fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local", c.User, c.Password, c.Host, c.Port, c.Database)
	},
	"postgres": func(c DatabaseConfig) string {
		return fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s", c.Host, c.Port, c.User, c.Password, c.Database, c.SSLMode)
	},
	"sqlite": func(c DatabaseConfig) string { return c.DBFile },
	"sqlserver": func(c DatabaseConfig) string {
		return fmt.Sprintf("sqlserver://%s:%s@%s:%d?database=%s", c.User, c.Password, c.Host, c.Port, c.Database)
	},
}

func BuildDSN(cfg DatabaseConfig) (string, error) {
	builder, ok := dsnBuilders[cfg.Driver]
	if !ok {
		return "", fmt.Errorf("unsupported database driver %q", cfg.Driver)
	}

	return builder(cfg), nil
}
