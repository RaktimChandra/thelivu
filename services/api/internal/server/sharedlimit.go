package server

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/RaktimChandra/thelivu/services/api/internal/httpx"
)

// sharedLimit applies the sign-in budget across every API instance, using a
// counter in the database (migration 0023, GAP G-045). It runs after each
// instance's own in-memory limit. If the database cannot answer quickly, the
// attempt is let through: the in-memory limit still applies, and sign-in must not
// fail because a counter is slow.
func (s *Server) sharedLimit(prefixes []string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodOptions || s.db == nil || s.db.Pool == nil {
			next.ServeHTTP(w, r)
			return
		}
		for _, p := range prefixes {
			if !strings.HasPrefix(r.URL.Path, p) {
				continue
			}
			ctx, cancel := context.WithTimeout(r.Context(), 300*time.Millisecond)
			var ok bool
			err := s.db.Pool.QueryRow(ctx, `select rate_hit($1, $2, 60)`, "auth:"+httpx.ClientAddr(r, s.cfg.TrustProxy), s.cfg.AuthPerMin).Scan(&ok)
			cancel()
			if err != nil {
				s.log.Warn("shared rate limit unavailable; in-memory limit only", "err", err)
			} else if !ok {
				w.Header().Set("Retry-After", "60")
				httpx.Problem(w, r, http.StatusTooManyRequests, "Too many attempts", "please wait a minute and try again")
				return
			}
			break
		}
		next.ServeHTTP(w, r)
	})
}
