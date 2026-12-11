// Package config loads service configuration from the environment.
package config

import (
	"github.com/RaktimChandra/thelivu/services/api/internal/appver"

	"errors"
	"net/mail"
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
	RequireStaff2FA bool          // every staff member must (GAP G-107); a clinic can also require it for its own staff
	DataKey         []byte        // key material for secrets at rest (two-factor); defaults to TokenSecret
	PortalURL       string        // public address of the clinic portal, used in email links
	Mail            string        // smtp | log (dev: print emails) | off (drop emails on purpose)
	SMTPHost        string
	SMTPPort        int
	SMTPUser        string
	SMTPPass        string
	MailFrom        string // e.g. "Thelivu <no-reply@thelivu.in>"
	MissedDays      int    // alert the clinic after this many days without play (0 = off)
	MetricsToken    string // bearer token for GET /metrics (empty = endpoint off)
	MinAppVersion   string // patient apps below this version are asked to update ("" = none)
	MailEventsToken string // shared secret in the SES/SNS bounce-and-complaint URL (empty = endpoint off)
	EscalateHours   int    // an alert open this long goes to the clinic's admins, twice as long to the owner (0 = off)
	// The previous signing key and data key during a rotation (empty otherwise).
	TokenSecretPrevious []byte
	DataKeyPrevious     []byte
}

// TokenKeys is the current signing key, then the previous one if rotating.
func (c Config) TokenKeys() [][]byte {
	if len(c.TokenSecretPrevious) > 0 {
		return [][]byte{c.TokenSecret, c.TokenSecretPrevious}
	}
	return [][]byte{c.TokenSecret}
}

// getenv reads a setting, or, when NAME is unset and NAME_FILE names a file, the
// file's contents (GAP G-044): secrets can come from Docker or Kubernetes secrets,
// or a secrets manager's mounted files, instead of sitting in an .env file.
func getenv(k string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	if f := os.Getenv(k + "_FILE"); f != "" {
		if b, err := os.ReadFile(f); err == nil {
			return strings.TrimSpace(string(b))
		}
	}
	return ""
}

func Load() (Config, error) {
	c := Config{
		Addr:            env("THELIVU_ADDR", ":8080"),
		DatabaseURL:     getenv("THELIVU_DATABASE_URL"),
		TokenSecret:     []byte(getenv("THELIVU_TOKEN_SECRET")),
		TokenTTL:        durationEnv("THELIVU_TOKEN_TTL", 8*time.Hour),
		PatientTTL:      durationEnv("THELIVU_PATIENT_TOKEN_TTL", 30*24*time.Hour),
		Env:             env("THELIVU_ENV", "dev"),
		TrustProxy:      getenv("THELIVU_TRUST_PROXY") == "1",
		AuthPerMin:      intEnv("THELIVU_AUTH_PER_MINUTE", 10),
		RequireAdmin2FA: getenv("THELIVU_REQUIRE_ADMIN_2FA") == "1",
		RequireStaff2FA: getenv("THELIVU_REQUIRE_STAFF_2FA") == "1",
		DataKey:         []byte(getenv("THELIVU_DATA_KEY")),
		PortalURL:       strings.TrimRight(env("THELIVU_PORTAL_URL", "http://localhost:5173"), "/"),
		SMTPHost:        getenv("THELIVU_SMTP_HOST"),
		SMTPPort:        intEnv("THELIVU_SMTP_PORT", 587),
		SMTPUser:        getenv("THELIVU_SMTP_USER"),
		SMTPPass:        getenv("THELIVU_SMTP_PASSWORD"),
		MailFrom:        getenv("THELIVU_MAIL_FROM"),
		MissedDays:      intEnv("THELIVU_MISSED_DAYS", 3),
		EscalateHours:   intEnv("THELIVU_ESCALATE_HOURS", 24),
		MailEventsToken: env("THELIVU_MAIL_EVENTS_TOKEN", ""),
		MinAppVersion:   strings.TrimSpace(env("THELIVU_MIN_APP_VERSION", "")),
		MetricsToken:    env("THELIVU_METRICS_TOKEN", ""),
		// Key rotation (GAP G-042, G-043): the key being replaced, accepted for
		// reading until every token signed with it has expired / every sealed
		// value has been sealed again (api rotate-data-key).
		TokenSecretPrevious: []byte(getenv("THELIVU_TOKEN_SECRET_PREVIOUS")),
		DataKeyPrevious:     []byte(getenv("THELIVU_DATA_KEY_PREVIOUS")),
	}
	c.Mail = getenv("THELIVU_MAIL")
	if c.Mail == "" {
		c.Mail = "log"
		if c.SMTPHost != "" {
			c.Mail = "smtp"
		}
	}
	switch c.Mail {
	case "smtp":
		if c.SMTPHost == "" || c.MailFrom == "" {
			return c, errors.New("THELIVU_MAIL=smtp needs THELIVU_SMTP_HOST and THELIVU_MAIL_FROM")
		}
		if _, err := mail.ParseAddress(c.MailFrom); err != nil {
			return c, errors.New("THELIVU_MAIL_FROM must be an address, e.g. Thelivu <no-reply@example.in>")
		}
	case "log", "off":
	default:
		return c, errors.New("THELIVU_MAIL is smtp, log or off")
	}
	explicitKey := len(c.DataKey) > 0
	if !explicitKey {
		c.DataKey = c.TokenSecret
	}
	if o := getenv("THELIVU_ALLOWED_ORIGINS"); o != "" {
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
		// Password-reset and alert emails must either really go out, or be switched
		// off on purpose; the development logger would print reset links to the logs.
		if c.Mail == "log" {
			return c, errors.New("in prod, set THELIVU_SMTP_HOST and THELIVU_MAIL_FROM, or THELIVU_MAIL=off to run without email")
		}
		if c.MetricsToken != "" && len(c.MetricsToken) < 32 {
			return c, errors.New("in prod, THELIVU_METRICS_TOKEN must be at least 32 characters")
		}
		if c.MailEventsToken != "" && len(c.MailEventsToken) < 32 {
			return c, errors.New("in prod, THELIVU_MAIL_EVENTS_TOKEN must be at least 32 characters (it is the only key to the bounce endpoint)")
		}
		if !strings.HasPrefix(c.PortalURL, "https://") {
			return c, errors.New("in prod, THELIVU_PORTAL_URL must be the portal's https:// address (it goes into email links)")
		}
	}
	if c.MinAppVersion != "" && !appver.Valid(c.MinAppVersion) {
		return c, errors.New("THELIVU_MIN_APP_VERSION must look like 0.3.4")
	}
	return c, nil
}

func env(k, def string) string {
	if v := getenv(k); v != "" {
		return v
	}
	return def
}

func durationEnv(k string, def time.Duration) time.Duration {
	if v := getenv(k); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return def
}

func intEnv(k string, def int) int {
	if v, err := strconv.Atoi(getenv(k)); err == nil && v >= 0 {
		return v
	}
	return def
}
