package config

import (
	"strings"
	"testing"
	"time"
)

func set(t *testing.T, kv map[string]string) {
	for _, k := range []string{"THELIVU_DATABASE_URL", "THELIVU_TOKEN_SECRET", "THELIVU_DATA_KEY", "THELIVU_ENV", "THELIVU_ALLOWED_ORIGINS",
		"THELIVU_TOKEN_TTL", "THELIVU_AUTH_PER_MINUTE", "THELIVU_TRUST_PROXY", "THELIVU_REQUIRE_ADMIN_2FA"} {
		t.Setenv(k, kv[k])
	}
}

const s32 = "0123456789abcdef0123456789abcdef"

func TestLoad(t *testing.T) {
	set(t, map[string]string{"THELIVU_DATABASE_URL": "postgres://x", "THELIVU_TOKEN_SECRET": s32, "THELIVU_TOKEN_TTL": "2h",
		"THELIVU_AUTH_PER_MINUTE": "5", "THELIVU_ALLOWED_ORIGINS": "https://a.in,https://b.in", "THELIVU_TRUST_PROXY": "1"})
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if c.TokenTTL != 2*time.Hour || c.AuthPerMin != 5 || len(c.AllowedOrigins) != 2 || !c.TrustProxy || c.Env != "dev" || c.Addr != ":8080" {
		t.Fatalf("%+v", c)
	}
	if string(c.DataKey) != s32 {
		t.Fatal("outside prod the data key may fall back to the token secret")
	}
}

func TestLoadRefuses(t *testing.T) {
	for name, kv := range map[string]map[string]string{
		"no database":         {"THELIVU_TOKEN_SECRET": s32},
		"short secret":        {"THELIVU_DATABASE_URL": "postgres://x", "THELIVU_TOKEN_SECRET": "short"},
		"prod without key":    {"THELIVU_DATABASE_URL": "postgres://x", "THELIVU_TOKEN_SECRET": s32, "THELIVU_ENV": "prod", "THELIVU_ALLOWED_ORIGINS": "https://a.in"},
		"prod same key":       {"THELIVU_DATABASE_URL": "postgres://x", "THELIVU_TOKEN_SECRET": s32, "THELIVU_DATA_KEY": s32, "THELIVU_ENV": "prod", "THELIVU_ALLOWED_ORIGINS": "https://a.in"},
		"prod without origin": {"THELIVU_DATABASE_URL": "postgres://x", "THELIVU_TOKEN_SECRET": s32, "THELIVU_DATA_KEY": strings.Repeat("k", 32), "THELIVU_ENV": "prod"},
	} {
		set(t, kv)
		if _, err := Load(); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
	set(t, map[string]string{"THELIVU_DATABASE_URL": "postgres://x", "THELIVU_TOKEN_SECRET": s32, "THELIVU_DATA_KEY": strings.Repeat("k", 32), "THELIVU_ENV": "prod", "THELIVU_ALLOWED_ORIGINS": "https://a.in"})
	if _, err := Load(); err != nil {
		t.Fatalf("a correct prod config must load: %v", err)
	}
}
