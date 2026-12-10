package config

import (
	"strings"
	"testing"
	"time"
)

func set(t *testing.T, kv map[string]string) {
	for _, k := range []string{"THELIVU_DATABASE_URL", "THELIVU_TOKEN_SECRET", "THELIVU_DATA_KEY", "THELIVU_ENV", "THELIVU_ALLOWED_ORIGINS",
		"THELIVU_TOKEN_TTL", "THELIVU_AUTH_PER_MINUTE", "THELIVU_TRUST_PROXY", "THELIVU_REQUIRE_ADMIN_2FA",
		"THELIVU_MAIL", "THELIVU_SMTP_HOST", "THELIVU_MAIL_FROM", "THELIVU_PORTAL_URL"} {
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
	prod := func(extra map[string]string) map[string]string {
		kv := map[string]string{"THELIVU_DATABASE_URL": "postgres://x", "THELIVU_TOKEN_SECRET": s32, "THELIVU_DATA_KEY": strings.Repeat("k", 32),
			"THELIVU_ENV": "prod", "THELIVU_ALLOWED_ORIGINS": "https://a.in", "THELIVU_PORTAL_URL": "https://a.in",
			"THELIVU_SMTP_HOST": "email-smtp.ap-south-1.amazonaws.com", "THELIVU_MAIL_FROM": "Thelivu <no-reply@a.in>"}
		for k, v := range extra {
			kv[k] = v
		}
		return kv
	}
	for name, kv := range map[string]map[string]string{
		"prod without mail":      prod(map[string]string{"THELIVU_SMTP_HOST": "", "THELIVU_MAIL_FROM": ""}),
		"prod http portal":       prod(map[string]string{"THELIVU_PORTAL_URL": "http://a.in"}),
		"smtp without from":      prod(map[string]string{"THELIVU_MAIL_FROM": ""}),
		"unknown mail mode":      prod(map[string]string{"THELIVU_MAIL": "carrier-pigeon"}),
		"from is not an address": prod(map[string]string{"THELIVU_MAIL_FROM": "no reply"}),
	} {
		set(t, kv)
		if _, err := Load(); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
	set(t, prod(nil))
	c, err := Load()
	if err != nil || c.Mail != "smtp" || c.SMTPPort != 587 {
		t.Fatalf("a correct prod config must load with SMTP: %v %+v", err, c.Mail)
	}
	set(t, prod(map[string]string{"THELIVU_SMTP_HOST": "", "THELIVU_MAIL_FROM": "", "THELIVU_MAIL": "off"}))
	if _, err := Load(); err != nil {
		t.Fatalf("prod may switch email off on purpose: %v", err)
	}
}
