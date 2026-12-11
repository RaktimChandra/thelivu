package server

import (
	"strings"
	"testing"
)

func TestScrubRemovesIdentifiers(t *testing.T) {
	in := "Failed for patient SRM-0412-K7 (3f2b8c1e-9a4d-4e2f-b1c3-0d9e8f7a6b5c) mail priya.r@example.org " +
		"phone 9876543210 Bearer eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiIxMjM0NTY3ODkwIn0.abcdefghijk at /storage/emulated/0/Android/x.log " +
		"token=abcdef123456 C:\\Users\\Raktim\\app.js"
	out := Scrub(in, 500)
	for _, leak := range []string{"SRM-0412-K7", "3f2b8c1e", "priya", "9876543210", "eyJhbGci", "emulated", "abcdef123456", "Raktim"} {
		if strings.Contains(out, leak) {
			t.Errorf("scrubbed text still has %q: %s", leak, out)
		}
	}
	for _, kept := range []string{"Failed for patient", "<thelivu-id>", "<id>", "<email>", "<n>", "<token>", "<path>"} {
		if !strings.Contains(out, kept) {
			t.Errorf("scrubbed text lost %q: %s", kept, out)
		}
	}
}

func TestScrubKeepsUsefulTextAndCaps(t *testing.T) {
	if got := Scrub("Invalid call. Nonexistent function 'start' in base 'Nil'.  res://games/d5/game.gd:120", 500); got !=
		"Invalid call. Nonexistent function 'start' in base 'Nil'. res://games/d5/game.gd:120" {
		t.Fatalf("useful text changed: %q", got)
	}
	if got := Scrub(strings.Repeat("é", 900), 500); len([]rune(got)) != 500 {
		t.Fatalf("cap not applied: %d runes", len([]rune(got)))
	}
	if got := Scrub("bad \xff\xfe utf8", 50); got != "bad utf8" {
		t.Fatalf("invalid utf-8 not dropped: %q", got)
	}
}
