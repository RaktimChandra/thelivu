package httpx

import (
	"fmt"
	"io"
	"net/http"
	"sync/atomic"
	"time"
)

// Metrics counts requests by status class and records their duration, for the
// Prometheus-format /metrics endpoint (GAP G-046). Paths are not recorded: they
// can hold patient IDs, and their number would grow without limit.
type Metrics struct {
	byClass [6]atomic.Int64 // index 1..5: 1xx..5xx
	buckets [len(Buckets) + 1]atomic.Int64
	sumMs   atomic.Int64
	count   atomic.Int64
	started time.Time
}

// Buckets are the latency bounds in seconds.
var Buckets = [...]float64{0.05, 0.1, 0.25, 0.5, 1, 2.5, 5}

func NewMetrics() *Metrics { return &Metrics{started: time.Now()} }

func (m *Metrics) Observe(status int, d time.Duration) {
	if c := status / 100; c >= 1 && c <= 5 {
		m.byClass[c].Add(1)
	}
	s := d.Seconds()
	i := 0
	for i < len(Buckets) && s > Buckets[i] {
		i++
	}
	m.buckets[i].Add(1)
	m.sumMs.Add(d.Milliseconds())
	m.count.Add(1)
}

func (m *Metrics) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sw := &statusWriter{ResponseWriter: w, status: 200}
		start := time.Now()
		defer func() { m.Observe(sw.status, time.Since(start)) }()
		next.ServeHTTP(sw, r)
	})
}

// Write prints the counters in the Prometheus text format.
func (m *Metrics) Write(w io.Writer) {
	fmt.Fprintln(w, "# HELP thelivu_http_requests_total HTTP requests by status class.")
	fmt.Fprintln(w, "# TYPE thelivu_http_requests_total counter")
	for c := 1; c <= 5; c++ {
		fmt.Fprintf(w, "thelivu_http_requests_total{class=\"%dxx\"} %d\n", c, m.byClass[c].Load())
	}
	fmt.Fprintln(w, "# HELP thelivu_http_request_duration_seconds HTTP request duration.")
	fmt.Fprintln(w, "# TYPE thelivu_http_request_duration_seconds histogram")
	var cum int64
	for i, b := range Buckets {
		cum += m.buckets[i].Load()
		fmt.Fprintf(w, "thelivu_http_request_duration_seconds_bucket{le=\"%g\"} %d\n", b, cum)
	}
	cum += m.buckets[len(Buckets)].Load()
	fmt.Fprintf(w, "thelivu_http_request_duration_seconds_bucket{le=\"+Inf\"} %d\n", cum)
	fmt.Fprintf(w, "thelivu_http_request_duration_seconds_sum %g\n", float64(m.sumMs.Load())/1000)
	fmt.Fprintf(w, "thelivu_http_request_duration_seconds_count %d\n", m.count.Load())
	fmt.Fprintln(w, "# TYPE thelivu_uptime_seconds gauge")
	fmt.Fprintf(w, "thelivu_uptime_seconds %d\n", int64(time.Since(m.started).Seconds()))
}
