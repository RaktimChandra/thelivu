package server

import (
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	"github.com/RaktimChandra/thelivu/services/api/internal/appver"
	"github.com/RaktimChandra/thelivu/services/api/internal/auth"
	"github.com/RaktimChandra/thelivu/services/api/internal/db"
	"github.com/RaktimChandra/thelivu/services/api/internal/httpx"
)

// Error reports from patients' phones and staff browsers (GAP G-006, G-083).
// No sign-in is needed (an app that cannot sign in must still be able to report
// why), so nothing about the sender is stored: the text is scrubbed of IDs, email
// addresses, long numbers, tokens and file paths outside the app, and identical
// errors are counted, not stored again.

var (
	scrubUUID   = regexp.MustCompile(`(?i)\b[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}\b`)
	scrubEmail  = regexp.MustCompile(`(?i)[a-z0-9._%+-]+@[a-z0-9.-]+\.[a-z]{2,}`)
	scrubToken  = regexp.MustCompile(`(?i)(bearer\s+|token=|access_token["':=\s]+)[A-Za-z0-9._~+/=-]{8,}`)
	scrubJWT    = regexp.MustCompile(`eyJ[A-Za-z0-9_-]{8,}\.[A-Za-z0-9_-]{8,}\.[A-Za-z0-9_-]{8,}`)
	scrubNumber = regexp.MustCompile(`\d{6,}`)
	scrubTID    = regexp.MustCompile(`\b[A-Z]{2,5}-\d{3,5}-[A-Z0-9]{2,4}\b`) // Thelivu IDs like SRM-0412-K7
	scrubPath   = regexp.MustCompile(`(?:/(?:home|Users|storage|data|sdcard)/|[A-Za-z]:\\)[^\s'"]+`)
	versionLike = regexp.MustCompile(`^[0-9A-Za-z.\- ]{0,20}$`)
)

// Scrub removes anything that could identify a person from an error text.
func Scrub(s string, max int) string {
	s = strings.ToValidUTF8(s, "")
	s = scrubJWT.ReplaceAllString(s, "<token>")
	s = scrubToken.ReplaceAllString(s, "${1}<token>")
	s = scrubEmail.ReplaceAllString(s, "<email>")
	s = scrubUUID.ReplaceAllString(s, "<id>")
	s = scrubTID.ReplaceAllString(s, "<thelivu-id>")
	s = scrubPath.ReplaceAllString(s, "<path>")
	s = scrubNumber.ReplaceAllString(s, "<n>")
	s = strings.Join(strings.Fields(s), " ")
	if utf8.RuneCountInString(s) > max {
		s = string([]rune(s)[:max])
	}
	return s
}

type clientErrorIn struct {
	Source   string `json:"source"`
	Platform string `json:"platform"`
	Errors   []struct {
		Message string `json:"message"`
		Place   string `json:"place"`
		Count   int    `json:"count"`
	} `json:"errors"`
}

func (s *Server) clientErrors(w http.ResponseWriter, r *http.Request) {
	var in clientErrorIn
	if !httpx.Decode(w, r, &in) {
		return
	}
	if (in.Source != "app" && in.Source != "portal") || len(in.Errors) == 0 || len(in.Errors) > 50 {
		httpx.Problem(w, r, 422, "Invalid report", "source is app or portal; send 1 to 50 errors")
		return
	}
	version := appver.From(r)
	if version == "" {
		if v := strings.TrimSpace(r.Header.Get("X-Thelivu-Portal")); versionLike.MatchString(v) {
			version = v
		}
	}
	platform := Scrub(in.Platform, 40)
	err := s.db.Tx(r.Context(), db.System, func(tx pgx.Tx) error {
		for _, e := range in.Errors {
			msg := Scrub(e.Message, 500)
			if msg == "" {
				continue
			}
			if _, err := tx.Exec(r.Context(), `select client_errors_record($1, $2, $3, $4, $5, $6)`,
				in.Source, version, platform, Scrub(e.Place, 200), msg, e.Count); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) listClientErrors(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.From(r.Context())
	days := 7
	if v := r.URL.Query().Get("days"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 1 && n <= 90 {
			days = n
		}
	}
	type row struct {
		Source   string    `json:"source"`
		Version  string    `json:"app_version"`
		Platform string    `json:"platform"`
		Place    string    `json:"place"`
		Message  string    `json:"message"`
		Count    int64     `json:"count"`
		FirstAt  time.Time `json:"first_at"`
		LastAt   time.Time `json:"last_at"`
	}
	var out []row
	err := s.db.Tx(r.Context(), p, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `select source, app_version, platform, place, message, count, first_at, last_at from client_errors_list($1)`, days)
		if err != nil {
			return err
		}
		out, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (row, error) {
			var x row
			return x, r.Scan(&x.Source, &x.Version, &x.Platform, &x.Place, &x.Message, &x.Count, &x.FirstAt, &x.LastAt)
		})
		return err
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	httpx.JSON(w, 200, map[string]any{"days": days, "errors": nonNil(out)})
}
