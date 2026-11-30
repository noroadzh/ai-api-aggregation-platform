package conf_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/conf"
)

func TestApplyEnvOverlays(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "c.yaml")
	if err := os.WriteFile(path, []byte("listen_addr: \":9\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("AIGW_POSTGRES_DSN", "postgres://x")
	t.Setenv("AIGW_REDIS_ADDR", "redis:6379")
	t.Setenv("AIGW_SECRETS_KEK", "kek")
	t.Setenv("AIGW_OIDC_ALLOW_DEV_BYPASS", "0")
	t.Setenv("AIGW_EXPOSE_VERIFY_TOKEN", "1")
	f, err := conf.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if f.Postgres.DSN != "postgres://x" || f.Redis.Addr != "redis:6379" || f.Secrets.KEK != "kek" {
		t.Fatalf("%+v", f)
	}
	if f.Auth.OIDC.AllowDevBypass {
		t.Fatal("bypass should be false")
	}
	if !f.Auth.ExposeVerifyToken {
		t.Fatal("expose token expected")
	}
}
