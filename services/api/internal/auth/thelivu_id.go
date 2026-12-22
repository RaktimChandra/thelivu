package auth

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"strings"
	"time"
	"unicode"
)

// Unambiguous characters: no 0/O, 1/I/L, 5/S, 8/B.
const suffixAlphabet = "ACDEFGHJKMNPQRTUVWXY234679"

// NewThelivuID derives a memorable patient login ID from name and date of birth
// (startup requirement R1), e.g. "MEE-0412-K7":
//   - 3 letters of the first name (Latin letters only; non-Latin names use "THL")
//   - day and month of birth (the year is NOT included, to limit disclosure)
//   - 2 random characters, so IDs cannot be guessed from public facts
//
// The ID is a username, not a secret: sign-in also needs the PIN.
func NewThelivuID(name string, dob time.Time) (string, error) {
	prefix := letters(name, 3)
	if len(prefix) < 3 {
		prefix = "THL"
	}
	var b strings.Builder
	for i := 0; i < 2; i++ {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(suffixAlphabet))))
		if err != nil {
			return "", err
		}
		b.WriteByte(suffixAlphabet[n.Int64()])
	}
	return fmt.Sprintf("%s-%02d%02d-%s", prefix, dob.Day(), int(dob.Month()), b.String()), nil
}

// NormalizeID makes typed IDs comparable, forgiving what patients and phone
// keyboards do: any case; spaces anywhere; dashes left out, or typed as another
// dash (some keyboards turn "-" into "–"), or as dots; and, in the four places that
// are always the day and month, the letters O, I, L, S and B for the digits they
// look like. The random part never uses those letters (suffixAlphabet), so nothing
// is guessed there.
func NormalizeID(s string) string {
	var b strings.Builder
	for _, r := range strings.ToUpper(s) {
		if (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		}
	}
	k := b.String()
	if len(k) != 9 {
		return strings.ToUpper(strings.TrimSpace(s))
	}
	digits := []byte(k[3:7])
	real := 0
	for _, c := range digits {
		if c >= '0' && c <= '9' {
			real++
		}
	}
	if real >= 2 { // a date, mistyped in places (not a word like DEMO)
		for i, c := range digits {
			if d, ok := lookalike[c]; ok {
				digits[i] = d
			}
		}
	}
	return k[:3] + "-" + string(digits) + "-" + k[7:]
}

var lookalike = map[byte]byte{'O': '0', 'I': '1', 'L': '1', 'S': '5', 'B': '8'}

func letters(name string, n int) string {
	var out []rune
	for _, r := range strings.ToUpper(name) {
		if r <= unicode.MaxASCII && unicode.IsLetter(r) {
			out = append(out, r)
			if len(out) == n {
				break
			}
		}
	}
	return string(out)
}
