package httpx

import (
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

// RateLimit caps requests per client address on the sign-in endpoints. Account
// lockout (5 wrong tries -> 15 minutes) protects one account; this stops one
// address trying a common PIN across many IDs. Limits are per API instance; with
// several instances behind a load balancer the effective limit is multiplied, so
// the ingress should also rate-limit (docs/operations/DEPLOYMENT.md).
type RateLimit struct {
	Burst      float64       // tokens in a full bucket
	Every      time.Duration // one token refills this often
	TrustProxy bool          // use the address the load balancer appended to X-Forwarded-For
	mu         sync.Mutex
	buckets    map[string]*bucket
	now        func() time.Time
}

type bucket struct {
	tokens float64
	seen   time.Time
}

func NewRateLimit(burst int, every time.Duration, trustProxy bool) *RateLimit {
	return &RateLimit{Burst: float64(burst), Every: every, TrustProxy: trustProxy, buckets: map[string]*bucket{}, now: time.Now}
}

// Allow takes one token for the key; false means wait.
func (l *RateLimit) Allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	b, ok := l.buckets[key]
	if !ok {
		if len(l.buckets) > 100_000 { // bounded memory under a flood of addresses
			l.sweep(now)
		}
		b = &bucket{tokens: l.Burst}
		l.buckets[key] = b
	} else {
		b.tokens = min(l.Burst, b.tokens+float64(now.Sub(b.seen))/float64(l.Every))
	}
	b.seen = now
	if b.tokens < 1 {
		return false
	}
	b.tokens--
	return true
}

func (l *RateLimit) sweep(now time.Time) {
	full := time.Duration(l.Burst) * l.Every
	for k, b := range l.buckets {
		if now.Sub(b.seen) > full {
			delete(l.buckets, k)
		}
	}
}

// ClientAddr is the caller's IP: the last X-Forwarded-For hop when behind our own
// load balancer (which appends the real client), otherwise the TCP peer.
func ClientAddr(r *http.Request, trustProxy bool) string {
	if trustProxy {
		if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
			parts := strings.Split(xff, ",")
			return strings.TrimSpace(parts[len(parts)-1])
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// Middleware applies the limit to the given path prefixes only.
func (l *RateLimit) Middleware(prefixes []string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		for _, p := range prefixes {
			if strings.HasPrefix(r.URL.Path, p) && r.Method != http.MethodOptions {
				if !l.Allow(ClientAddr(r, l.TrustProxy)) {
					w.Header().Set("Retry-After", "60")
					Problem(w, r, http.StatusTooManyRequests, "Too many attempts", "please wait a minute and try again")
					return
				}
				break
			}
		}
		next.ServeHTTP(w, r)
	})
}
