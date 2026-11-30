package config

import "testing"

func TestModuleConfig(t *testing.T) {
	cfg := &Config{
		Modules: map[string]any{
			"access": map[string]any{"pageSize": 50},
		},
	}

	type accessConfig struct {
		PageSize int `mapstructure:"pageSize"`
	}
	got, err := Module[accessConfig](cfg, "access")
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	if got.PageSize != 50 {
		t.Fatalf("pageSize = %d, want 50", got.PageSize)
	}

	missing, err := Module[accessConfig](cfg, "missing")
	if err != nil {
		t.Fatalf("missing module: %v", err)
	}
	if missing.PageSize != 0 {
		t.Fatalf("missing module should be zero value, got %+v", missing)
	}
}
