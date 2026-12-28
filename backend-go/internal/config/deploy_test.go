package config

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestExampleDevOrigins(t *testing.T) {
	t.Setenv("DJA_DATABASE_DSN", "postgres://example.invalid/test")
	t.Setenv("DJA_JWT_SECRET", strings.Repeat("x", 64))
	t.Setenv("DJA_SECURITY_CORS_ALLOWED_ORIGINS", "")
	t.Setenv("DJA_SECURITY_WS_ALLOWED_ORIGINS", "")
	cfg, err := Load(filepath.Join("..", "..", "configs", "config.example.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	for _, origin := range []string{"http://localhost:5173", "http://127.0.0.1:5173", "http://localhost:4173", "http://127.0.0.1:4173"} {
		if !slices.Contains(cfg.Security.CORSAllowedOrigins, origin) || !slices.Contains(cfg.Security.WSAllowedOrigins, origin) {
			t.Errorf("missing dev origin %s", origin)
		}
	}
}

func TestDeploymentConfig(t *testing.T) {
	// 用仓库实际交付的非敏感配置，避免 Viper 未登记的字段静默忽略环境变量。
	path := filepath.Join("..", "..", "..", "deploy", "config.yaml")
	const origin = "https://test.example.invalid,https://other.example.invalid"
	const dsn = "postgres://postgres.invalid/test"
	const cache = "redis://redis.invalid:6379/0"
	const component = "test-component-only"
	key := strings.Repeat("A", 43) + "="
	t.Setenv("DJA_DATABASE_DSN", dsn)
	t.Setenv("DJA_REDIS_URL", cache)
	t.Setenv("DJA_SECURITY_AES_KEY", key)
	t.Setenv("DJA_SECURITY_COMPONENT_SECRET", component)
	t.Setenv("DJA_SECURITY_CORS_ALLOWED_ORIGINS", origin)
	t.Setenv("DJA_SECURITY_WS_ALLOWED_ORIGINS", origin)
	t.Setenv("DJA_SECURITY_TRUST_PROXY_HEADERS", "true")
	t.Setenv("DJA_JWT_SECRET", "")
	if _, err := Load(path); err == nil {
		t.Fatal("empty JWT secret accepted")
	}
	t.Setenv("DJA_JWT_SECRET", strings.Repeat("x", 64))
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Server.BasePath != "/adminx" || cfg.Server.Port != 8000 || cfg.Server.Mode != "release" || cfg.Logging.Dir != "" {
		t.Error("API route, release mode or stdout contract changed")
	}
	if cfg.Database.Driver != DriverPostgres || cfg.Database.DSN != dsn || cfg.Redis.URL != cache {
		t.Error("database or cache not configured through environment")
	}
	s := cfg.Security
	if len(s.CORSAllowedOrigins) != 2 || len(s.WSAllowedOrigins) != 2 {
		t.Error("multiple deployment origins not split")
	}
	if s.AESKey != key || s.ComponentSecret != component || !s.TrustProxyHeaders ||
		strings.Join(s.CORSAllowedOrigins, ",") != origin || strings.Join(s.WSAllowedOrigins, ",") != origin {
		t.Error("security overrides ignored")
	}
}
