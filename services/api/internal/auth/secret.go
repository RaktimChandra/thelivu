package auth

import "golang.org/x/crypto/bcrypt"

// HashSecret hashes a password or PIN (bcrypt, cost 12).
func HashSecret(s string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(s), 12)
	return string(b), err
}

// CheckSecret compares in constant time.
func CheckSecret(hash, s string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(s)) == nil
}

// WeakPIN reports PINs that are easy to guess across many accounts: one repeated
// digit (1111) or a straight run up or down (1234, 9876).
func WeakPIN(pin string) bool {
	if len(pin) < 2 {
		return true
	}
	same, up, down := true, true, true
	for i := 1; i < len(pin); i++ {
		d := int(pin[i]) - int(pin[i-1])
		same = same && d == 0
		up = up && d == 1
		down = down && d == -1
	}
	return same || up || down
}
