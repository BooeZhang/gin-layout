package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeConfig(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.toml")
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}
	return path
}

func validConfig(database string) string {
	return `
[server]
host = "127.0.0.1"
port = 8085
mode = "debug"

[database]
` + database + `

[redis]
addrs = []

[jwt]
secret = "test-secret"
accessExpired = 300
refreshExpired = 43200

[casbin]
modelPath = "etc/casbin_model.conf"

[log]
level = "debug"
format = "console"
`
}

func TestLoadBuildsDSNInsideValidate(t *testing.T) {
	path := writeConfig(t, validConfig(`driver = "sqlite"
dbFile = "test.db"`))

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if cfg.Database.DSN != "test.db" {
		t.Fatalf("DSN = %q, want %q", cfg.Database.DSN, "test.db")
	}
}

func TestLoadRejectsInvalidDatabaseBeforeBuildingDSN(t *testing.T) {
	path := writeConfig(t, validConfig(`driver = "mysql"
dbFile = "ignored.db"`))

	_, err := Load(path)
	if err == nil {
		t.Fatal("expected invalid database config to fail")
	}
	if !strings.Contains(err.Error(), "database.host") {
		t.Fatalf("err = %v, want database.host validation", err)
	}
}

func TestLoadRejectsUnsupportedDriver(t *testing.T) {
	path := writeConfig(t, validConfig(`driver = "oracle"
dsn = "ignored"`))

	_, err := Load(path)
	if err == nil || !strings.Contains(err.Error(), "unsupported database driver") {
		t.Fatalf("err = %v, want unsupported driver", err)
	}
}

func TestLoadKeepsExplicitDSN(t *testing.T) {
	path := writeConfig(t, validConfig(`driver = "mysql"
dsn = "user:pass@tcp(db:3306)/app"`))

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if cfg.Database.DSN != "user:pass@tcp(db:3306)/app" {
		t.Fatalf("DSN = %q, want explicit DSN", cfg.Database.DSN)
	}
}

func TestLoadNormalizesLogDefaults(t *testing.T) {
	body := strings.Replace(validConfig(`driver = "sqlite"
dbFile = "test.db"`), `
[log]
level = "debug"
format = "console"
`, "", 1)
	path := writeConfig(t, body)

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if cfg.Log.Format != string(LogFormatConsole) {
		t.Fatalf("format = %q, want %q", cfg.Log.Format, LogFormatConsole)
	}
	if cfg.Log.Level != "info" {
		t.Fatalf("level = %q, want info", cfg.Log.Level)
	}
	if !cfg.Log.RequestLog.IsEnabled() {
		t.Fatal("request log should be enabled by default")
	}
	if cfg.Log.RequestLog.BodyMode != RequestBodyModeAlways {
		t.Fatalf("bodyMode = %q, want %q", cfg.Log.RequestLog.BodyMode, RequestBodyModeAlways)
	}
	if cfg.Log.RequestLog.MaxBodyBytes <= 0 || cfg.Log.RequestLog.MaxHeaderBytes <= 0 {
		t.Fatalf("request log limits = %+v", cfg.Log.RequestLog)
	}
}

func TestLoadRejectsInvalidLogConfig(t *testing.T) {
	cases := []struct {
		name  string
		entry string
		want  string
	}{
		{name: "format", entry: `format = "yaml"`, want: "log.format"},
		{name: "level", entry: `level = "verbose"`, want: "log.level"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			body := strings.Replace(validConfig(`driver = "sqlite"
dbFile = "test.db"`), `[log]
level = "debug"
format = "console"`, "[log]\n"+tc.entry, 1)
			_, err := Load(writeConfig(t, body))
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("err = %v, want %s", err, tc.want)
			}
		})
	}
}

func TestLoadNormalizesAPIDocPaths(t *testing.T) {
	body := validConfig(`driver = "sqlite"
dbFile = "test.db"`) + `
[apidoc]
enabled = true
specPath = "openapi.yaml"
uiPath = "docs"
`
	cfg, err := Load(writeConfig(t, body))
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if !cfg.APIDoc.Enabled {
		t.Fatal("apidoc should be enabled")
	}
	if cfg.APIDoc.SpecPath != "/openapi.yaml" {
		t.Fatalf("specPath = %q", cfg.APIDoc.SpecPath)
	}
	if cfg.APIDoc.UIPath != "/docs" {
		t.Fatalf("uiPath = %q", cfg.APIDoc.UIPath)
	}
}

func TestLoadRejectsEqualAPIDocPaths(t *testing.T) {
	body := validConfig(`driver = "sqlite"
dbFile = "test.db"`) + `
[apidoc]
enabled = true
specPath = "/same"
uiPath = "/same"
`
	_, err := Load(writeConfig(t, body))
	if err == nil || !strings.Contains(err.Error(), "apidoc.specPath") {
		t.Fatalf("err = %v, want apidoc path validation", err)
	}
}
