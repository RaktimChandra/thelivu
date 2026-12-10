// Package appver compares patient-app versions ("0.3.4") and reads the phone's
// clock from upload requests.
//
// API versioning policy (docs/architecture/API-VERSIONING.md, GAP G-053): every
// app from 0.3.4 sends X-Thelivu-App with its version on each request. The API
// keeps working with every app version at or above THELIVU_MIN_APP_VERSION and
// answers 426 "update_required" to older ones, which then ask the patient to update
// while their training keeps working offline and stays queued on the phone.
package appver

import (
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const Header = "X-Thelivu-App"

// ClockHeader carries the phone's own time when it sent an upload (RFC 3339).
const ClockHeader = "X-Thelivu-Device-Time"

var semver = regexp.MustCompile(`^([0-9]{1,3})\.([0-9]{1,3})\.([0-9]{1,3})$`)

// Valid reports a plain "major.minor.patch" version.
func Valid(v string) bool { return semver.MatchString(v) }

// Less reports a < b. Invalid versions compare as 0.0.0.
func Less(a, b string) bool {
	pa, pb := parts(a), parts(b)
	for i := range pa {
		if pa[i] != pb[i] {
			return pa[i] < pb[i]
		}
	}
	return false
}

func parts(v string) [3]int {
	var out [3]int
	m := semver.FindStringSubmatch(strings.TrimSpace(v))
	if m == nil {
		return out
	}
	for i := 0; i < 3; i++ {
		out[i], _ = strconv.Atoi(m[i+1])
	}
	return out
}

// From returns the app version the request declares, or "" (older apps, staff).
func From(r *http.Request) string {
	v := strings.TrimSpace(r.Header.Get(Header))
	if !Valid(v) {
		return ""
	}
	return v
}

// TooOld: the request declares a version below min. Requests without a version
// (apps before 0.3.4) are let through: they cannot be told to update.
func TooOld(r *http.Request, min string) bool {
	v := From(r)
	return min != "" && v != "" && Less(v, min)
}

// Skew is how far the phone's clock is behind the server's (server minus phone),
// from the upload's clock header. Differences under two minutes, a missing or
// unreadable header, or one off by more than a year (a phone with no idea of the
// date at all) give 0, false: nothing is corrected.
func Skew(r *http.Request, now time.Time) (time.Duration, bool) {
	v := r.Header.Get(ClockHeader)
	if v == "" {
		return 0, false
	}
	dev, err := time.Parse(time.RFC3339, v)
	if err != nil {
		return 0, false
	}
	d := now.Sub(dev).Round(time.Second)
	abs := d
	if abs < 0 {
		abs = -abs
	}
	if abs < 2*time.Minute || abs > 366*24*time.Hour {
		return 0, false
	}
	return d, true
}

// Shift moves an RFC 3339 time by d; an unreadable value is returned unchanged
// (validation then reports it).
func Shift(at string, d time.Duration) string {
	t, err := time.Parse(time.RFC3339, at)
	if err != nil {
		return at
	}
	return t.Add(d).UTC().Format(time.RFC3339Nano)
}
