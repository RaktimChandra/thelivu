package httpx

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCORS(t *testing.T) {
	ok := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) })
	h := CORS([]string{"https://portal.thelivu.in"}, ok)

	// Preflight from the portal for every method the API serves (PATCH was missing once).
	req := httptest.NewRequest(http.MethodOptions, "/v1/patients/x", nil)
	req.Header.Set("Origin", "https://portal.thelivu.in")
	req.Header.Set("Access-Control-Request-Method", "PATCH")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != 204 || rec.Header().Get("Access-Control-Allow-Origin") != "https://portal.thelivu.in" {
		t.Fatalf("preflight: %d %v", rec.Code, rec.Header())
	}
	// Every header the portal and the app send must be allowed, or the browser drops the
	// request (the app's version and clock headers were missing once).
	for _, hd := range []string{"Authorization", "Content-Type", "X-Request-ID", "X-Thelivu-App", "X-Thelivu-Device-Time", "X-Thelivu-Portal"} {
		if !strings.Contains(rec.Header().Get("Access-Control-Allow-Headers"), hd) {
			t.Errorf("header %s not allowed", hd)
		}
	}
	for _, m := range []string{"GET", "POST", "PUT", "PATCH"} {
		if !strings.Contains(rec.Header().Get("Access-Control-Allow-Methods"), m) {
			t.Errorf("method %s not allowed", m)
		}
	}

	// Any other origin gets no CORS headers, so browsers block it.
	req = httptest.NewRequest(http.MethodGet, "/v1/patients", nil)
	req.Header.Set("Origin", "https://evil.example")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Fatal("unknown origin was allowed")
	}
}
