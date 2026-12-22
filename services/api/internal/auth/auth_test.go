package auth

import (
	"regexp"
	"strings"
	"testing"
	"time"
)

var secret = []byte("test-secret-test-secret-test-secret!")

func TestTokenRoundTrip(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	tok, err := Issue(secret, Principal{Subject: "u1", Role: RoleClinician, ClinicID: "c1"}, time.Hour, now)
	if err != nil {
		t.Fatal(err)
	}
	p, err := Verify(secret, tok, now.Add(30*time.Minute))
	if err != nil || p.ClinicID != "c1" || p.Role != RoleClinician {
		t.Fatalf("verify: %v %+v", err, p)
	}
	if _, err := Verify(secret, tok, now.Add(2*time.Hour)); err != ErrExpired {
		t.Fatalf("want expired, got %v", err)
	}
	if _, err := Verify([]byte("another-secret-another-secret-12345"), tok, now); err != ErrBadToken {
		t.Fatalf("want bad signature, got %v", err)
	}
	parts := strings.Split(tok, ".")
	forged := parts[0] + "." + b64.EncodeToString([]byte(`{"sub":"x","role":"platform_admin","exp":9999999999}`)) + "." + parts[2]
	if _, err := Verify(secret, forged, now); err != ErrBadToken {
		t.Fatalf("forged payload accepted: %v", err)
	}
}

func TestClinicRolesNeedClinic(t *testing.T) {
	now := time.Now()
	tok, _ := Issue(secret, Principal{Subject: "u1", Role: RoleClinician}, time.Hour, now)
	if _, err := Verify(secret, tok, now); err != ErrBadToken {
		t.Fatal("clinician token without clinic must be rejected")
	}
}

func TestThelivuID(t *testing.T) {
	dob := time.Date(1990, 12, 4, 0, 0, 0, 0, time.UTC)
	re := regexp.MustCompile(`^[A-Z]{3}-\d{4}-[` + suffixAlphabet + `]{2}$`)
	for _, tc := range []struct{ name, prefix string }{
		{"Meena Kumari", "MEE"}, {"  r. suresh", "RSU"}, {"மீனா", "THL"}, {"Al", "THL"},
	} {
		id, err := NewThelivuID(tc.name, dob)
		if err != nil || !re.MatchString(id) || !strings.HasPrefix(id, tc.prefix+"-0412-") {
			t.Errorf("%q -> %q (%v)", tc.name, id, err)
		}
	}
	for typed, want := range map[string]string{
		" mee0412k7 ":  "MEE-0412-K7",  // no dashes, lower case, spaces around
		"mee 0412 k7":  "MEE-0412-K7",  // spaces for dashes
		"MEE–0412–K7":  "MEE-0412-K7",  // en dashes (some keyboards)
		"MEE—0412—K7":  "MEE-0412-K7",  // em dashes
		"mee.0412.k7":  "MEE-0412-K7",  // dots
		"MEE-O4I2-K7":  "MEE-0412-K7",  // letters for digits in the date
		"MEE-04l2-K7":  "MEE-0412-K7",  // a lower-case L for 1
		"THL-DEMO-01":  "THL-DEMO-01",  // a word in the middle is left alone
		"MEE-0412-K7X": "MEE-0412-K7X", // wrong length: not reshaped
	} {
		if got := NormalizeID(typed); got != want {
			t.Errorf("NormalizeID(%q) = %q, want %q", typed, got, want)
		}
	}
}

func TestSecretHash(t *testing.T) {
	h, err := HashSecret("2468")
	if err != nil || !CheckSecret(h, "2468") || CheckSecret(h, "2469") {
		t.Fatal("hash/check")
	}
}

func TestWeakPIN(t *testing.T) {
	for pin, weak := range map[string]bool{"1111": true, "1234": true, "98765": true, "0123": true, "4729": false, "2468": false, "135790": false} {
		if WeakPIN(pin) != weak {
			t.Errorf("WeakPIN(%q) = %v", pin, !weak)
		}
	}
}

// RFC 6238 Appendix B test vectors (SHA1, secret "12345678901234567890"), last 6 digits.
func TestTOTPVectors(t *testing.T) {
	secret := b32.EncodeToString([]byte("12345678901234567890"))
	for unix, want := range map[int64]string{59: "287082", 1111111109: "081804", 1111111111: "050471", 1234567890: "005924", 2000000000: "279037"} {
		got, err := TOTPCode(secret, unix/30)
		if err != nil || got != want {
			t.Errorf("T=%d: got %s want %s (%v)", unix, got, want, err)
		}
	}
}

func TestCheckTOTPWindowAndReplay(t *testing.T) {
	secret, _ := NewTOTPSecret()
	now := time.Unix(1_800_000_000, 0)
	prev, _ := TOTPCode(secret, now.Unix()/30-1)
	step, ok := CheckTOTP(secret, prev, now, 0)
	if !ok || step != now.Unix()/30-1 {
		t.Fatal("code from the previous step should pass (clock drift)")
	}
	if _, ok := CheckTOTP(secret, prev, now, step); ok {
		t.Fatal("a code must not be accepted twice")
	}
	old, _ := TOTPCode(secret, now.Unix()/30-3)
	if _, ok := CheckTOTP(secret, old, now, 0); ok {
		t.Fatal("a 90-second-old code must fail")
	}
}

func TestSecretBox(t *testing.T) {
	b, _ := NewSecretBox([]byte("key one"))
	s, _ := b.Seal("JBSWY3DPEHPK3PXP")
	if got, err := b.Open(s); err != nil || got != "JBSWY3DPEHPK3PXP" {
		t.Fatalf("round trip: %q %v", got, err)
	}
	other, _ := NewSecretBox([]byte("key two"))
	if _, err := other.Open(s); err == nil {
		t.Fatal("a different key must not open it")
	}
}
