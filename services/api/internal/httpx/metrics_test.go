package httpx

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestMetrics(t *testing.T) {
	m := NewMetrics()
	h := m.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/bad" {
			w.WriteHeader(500)
		}
	}))
	for _, p := range []string{"/ok", "/ok", "/bad"} {
		h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", p, nil))
	}
	m.Observe(200, 3*time.Second)
	var b strings.Builder
	m.Write(&b)
	out := b.String()
	for _, want := range []string{`thelivu_http_requests_total{class="2xx"} 3`, `thelivu_http_requests_total{class="5xx"} 1`,
		`thelivu_http_request_duration_seconds_bucket{le="2.5"} 3`, `thelivu_http_request_duration_seconds_bucket{le="+Inf"} 4`,
		`thelivu_http_request_duration_seconds_count 4`} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q in\n%s", want, out)
		}
	}
	if strings.Contains(out, "/bad") || strings.Contains(out, "/ok") {
		t.Fatal("paths are never recorded")
	}
}
