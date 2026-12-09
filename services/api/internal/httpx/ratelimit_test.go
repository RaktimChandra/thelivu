package httpx

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestRateLimitBucket(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	l := NewRateLimit(3, 10*time.Second, false)
	l.now = func() time.Time { return now }
	for i := 0; i < 3; i++ {
		if !l.Allow("a") {
			t.Fatalf("request %d refused inside the burst", i)
		}
	}
	if l.Allow("a") {
		t.Fatal("4th request allowed")
	}
	if !l.Allow("b") {
		t.Fatal("other address limited")
	}
	now = now.Add(10 * time.Second)
	if !l.Allow("a") || l.Allow("a") {
		t.Fatal("refill should give exactly one token after one interval")
	}
}

func TestRateLimitMiddleware(t *testing.T) {
	l := NewRateLimit(2, time.Minute, true)
	h := l.Middleware([]string{"/v1/auth/"}, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) }))
	hit := func(path, xff string) int {
		r := httptest.NewRequest("POST", path, nil)
		r.RemoteAddr = "10.0.0.9:5555" // the load balancer
		r.Header.Set("X-Forwarded-For", xff)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Code
	}
	if hit("/v1/auth/patient/login", "spoofed, 203.0.113.7") != 200 || hit("/v1/auth/patient/login", "203.0.113.7") != 200 {
		t.Fatal("first two allowed")
	}
	if hit("/v1/auth/patient/login", "other-spoof, 203.0.113.7") != 429 {
		t.Fatal("a spoofed left-most hop must not reset the limit")
	}
	if hit("/v1/telemetry/trials:batch", "203.0.113.7") != 200 {
		t.Fatal("other paths are not limited")
	}
}
