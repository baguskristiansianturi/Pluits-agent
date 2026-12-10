package config

import "testing"

func TestLoadRequiresDatabaseAndStrongOwnerToken(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	t.Setenv("AGENT_OWNER_TOKEN", "short")
	if _, err := Load(); err == nil { t.Fatal("expected missing database URL to fail") }

	t.Setenv("DATABASE_URL", "postgres://localhost/test")
	if _, err := Load(); err == nil { t.Fatal("expected short owner token to fail") }

	t.Setenv("AGENT_OWNER_TOKEN", "01234567890123456789012345678901")
	cfg, err := Load()
	if err != nil { t.Fatalf("Load() error = %v", err) }
	if cfg.HTTPAddr != ":8080" { t.Fatalf("default HTTP address = %q", cfg.HTTPAddr) }
}
