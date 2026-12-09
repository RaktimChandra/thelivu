// Package config loads service configuration from the environment.
package config

import (
	"errors"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Addr            string        // listen address, e.g. ":8080"
	DatabaseURL     string        // postgres://thelivu_app:...@host/db
	TokenSecret     []byte        // HMAC key for access tokens (>= 32 bytes)
	TokenTTL        time.Duration // staff token lifetime
	PatientTTL      time.Duration // patient token lifetime (devices stay signed in)
	AllowedOrigins  []string      // CORS origins for the clinic portal
	Env             string        // dev | staging | prod
	TrustProxy      bool          // behind our load balancer: client IP is the last X-Forwarded-For hop
	AuthPerMin      int           // sign-in attempts per client address per minute (0 = off)
	RequireAdmin2FA bool          // clinic and platform admins must sign in with an authenticator code
	DataKey         []byte        // key material for secrets at rest (two-factor); defaults to TokenSecret
}

func Load() (Config, error) {
	c := Config{
		Addr:            env("THELIVU_ADDR", ":8080"),
		DatabaseURL:     os.Getenv("THELIVU_DATABASE_URL"),
		TokenSecret:     []byte(os.Getenv("THELIVU_TOKEN_SECRET")),
		TokenTTL:        durationEnv("THELIVU_TOKEN_TTL", 8*time.Hour),
		PatientTTL:      durationEnv("THELIVU_PATIENT_TOKEN_TTL", 30*24*time.Hour),
		Env:             env("THELIVU_ENV", "dev"),
		TrustProxy:      os.Getenv("THELIVU_TRUST_PROXY") == "1",
		AuthPerMin:      intEnv("THELIVU_AUTH_PER_MINUTE", 10),
		RequireAdmin2FA: os.Getenv("THELIVU_REQUIRE_ADMIN_2FA") == "1",
		DataKey:         []byte(os.Getenv("THELIVU_DATA_KEY")),
	}
	explicitKey := len(c.DataKey) > 0
	if !explicitKey {
		c.DataKey = c.TokenSecret
	}
	if o := os.Getenv("THELIVU_ALLOWED_ORIGINS"); o != "" {
		c.AllowedOrigins = strings.Split(o, ",")
	}
	if c.DatabaseURL == "" {
		return c, errors.New("THELIVU_DATABASE_URL is required")
	}
	if len(c.TokenSecret) < 32 {
		return c, errors.New("THELIVU_TOKEN_SECRET must be at least 32 bytes")
	}
	if c.Env == "prod" {
		// In production the secrets must be separate, so a leaked token key does not
		// also open the encrypted two-factor secrets, and the portal origin must be set.
		if !explicitKey || len(c.DataKey) < 32 || string(c.DataKey) == string(c.TokenSecret) {
			return c, errors.New("in prod, THELIVU_DATA_KEY must be set, at least 32 bytes, and differ from THELIVU_TOKEN_SECRET")
		}
		if len(c.AllowedOrigins) == 0 {
			return c, errors.New("in prod, THELIVU_ALLOWED_ORIGINS must name the portal")
		}
	}
	return c, nil
}

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func durationEnv(k string, def time.Duration) time.Duration {
	if v := os.Getenv(k); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return def
}

func intEnv(k string, def int) int {
	if v, err := strconv.Atoi(os.Getenv(k)); err == nil && v >= 0 {
		return v
	}
	return def
}
