package appver

import (
	"net/http/httptest"
	"testing"
	"time"
)

func TestLess(t *testing.T) {
	for _, c := range []struct {
		a, b string
		less bool
	}{{"0.3.3", "0.3.4", true}, {"0.3.10", "0.3.9", false}, {"0.10.0", "0.9.9", false}, {"1.0.0", "1.0.0", false}, {"bad", "0.0.1", true}} {
		if Less(c.a, c.b) != c.less {
			t.Errorf("Less(%s, %s) = %v", c.a, c.b, !c.less)
		}
	}
}

func TestTooOld(t *testing.T) {
	r := httptest.NewRequest("GET", "/", nil)
	if TooOld(r, "0.3.4") {
		t.Fatal("no header: an older app that cannot be told; let it through")
	}
	r.Header.Set(Header, "0.3.3")
	if !TooOld(r, "0.3.4") || TooOld(r, "") || TooOld(r, "0.3.3") {
		t.Fatal("compare against the minimum")
	}
	r.Header.Set(Header, "0.3.3; drop table")
	if From(r) != "" {
		t.Fatal("only a plain version is read")
	}
}

func TestSkewAndShift(t *testing.T) {
	now := time.Date(2026, 12, 11, 6, 0, 0, 0, time.UTC)
	r := httptest.NewRequest("POST", "/", nil)
	if _, ok := Skew(r, now); ok {
		t.Fatal("no header")
	}
	r.Header.Set(ClockHeader, now.Add(-30*time.Second).Format(time.RFC3339))
	if _, ok := Skew(r, now); ok {
		t.Fatal("small differences are not corrected")
	}
	r.Header.Set(ClockHeader, now.Add(26*time.Hour).Format(time.RFC3339)) // phone a day fast
	d, ok := Skew(r, now)
	if !ok || d != -26*time.Hour {
		t.Fatal(d, ok)
	}
	if got := Shift("2026-12-12T08:00:00Z", d); got != "2026-12-11T06:00:00Z" {
		t.Fatal(got)
	}
	r.Header.Set(ClockHeader, "1970-01-01T00:00:00Z")
	if _, ok := Skew(r, now); ok {
		t.Fatal("a phone with no idea of the date is not trusted to correct anything")
	}
	if Shift("not a time", time.Hour) != "not a time" {
		t.Fatal("left for validation to report")
	}
}
