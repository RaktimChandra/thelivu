package auth

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base32"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"
)

// Two-factor sign-in with an authenticator app (RFC 6238: HMAC-SHA1, 6 digits,
// 30-second steps), the scheme Google Authenticator, Microsoft Authenticator and
// most password managers support. Secrets are stored encrypted (AES-256-GCM).

const totpStep = 30

var b32 = base32.StdEncoding.WithPadding(base32.NoPadding)

// NewTOTPSecret returns a random 160-bit secret in base32, as authenticator apps expect.
func NewTOTPSecret() (string, error) {
	b := make([]byte, 20)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return b32.EncodeToString(b), nil
}

// TOTPURI is what the QR code holds.
func TOTPURI(secret, account string) string {
	label := url.PathEscape("Thelivu:" + account)
	q := url.Values{"secret": {secret}, "issuer": {"Thelivu"}, "algorithm": {"SHA1"}, "digits": {"6"}, "period": {"30"}}
	return "otpauth://totp/" + label + "?" + q.Encode()
}

// TOTPCode is the code for one time step.
func TOTPCode(secret string, step int64) (string, error) {
	key, err := b32.DecodeString(strings.ToUpper(strings.TrimSpace(secret)))
	if err != nil {
		return "", errors.New("invalid TOTP secret")
	}
	var msg [8]byte
	binary.BigEndian.PutUint64(msg[:], uint64(step))
	m := hmac.New(sha1.New, key)
	m.Write(msg[:])
	sum := m.Sum(nil)
	off := sum[len(sum)-1] & 0x0f
	v := binary.BigEndian.Uint32(sum[off:off+4]) & 0x7fffffff
	return fmt.Sprintf("%06d", v%1_000_000), nil
}

// CheckTOTP accepts the code for the current step or one step either side (clock
// drift) and returns the matched step. A step at or before lastStep is refused, so
// a code cannot be used twice.
func CheckTOTP(secret, code string, now time.Time, lastStep int64) (int64, bool) {
	code = strings.ReplaceAll(strings.TrimSpace(code), " ", "")
	if len(code) != 6 {
		return 0, false
	}
	cur := now.Unix() / totpStep
	for _, s := range []int64{cur - 1, cur, cur + 1} {
		want, err := TOTPCode(secret, s)
		if err == nil && s > lastStep && subtle.ConstantTimeCompare([]byte(want), []byte(code)) == 1 {
			return s, true
		}
	}
	return 0, false
}

// SecretBox encrypts small secrets at rest with a key derived from keyMaterial.
type SecretBox struct {
	aead cipher.AEAD
	// Previous opens values sealed before a data-key rotation (nil when none).
	Previous *SecretBox
}

func NewSecretBox(keyMaterial []byte) (*SecretBox, error) {
	k := sha256.Sum256(append([]byte("thelivu-secretbox-v1:"), keyMaterial...))
	block, err := aes.NewCipher(k[:])
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	return &SecretBox{aead: aead}, nil
}

func (b *SecretBox) Seal(plain string) (string, error) {
	nonce := make([]byte, b.aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(b.aead.Seal(nonce, nonce, []byte(plain), nil)), nil
}

// Open decrypts with the current key, or, during a data-key rotation (GAP G-043),
// with the previous one; Rotated says the value should be sealed again.
func (b *SecretBox) OpenAny(sealed string) (plain string, rotated bool, err error) {
	if plain, err = b.Open(sealed); err == nil || b.Previous == nil {
		return plain, false, err
	}
	plain, err = b.Previous.Open(sealed)
	return plain, err == nil, err
}

func (b *SecretBox) Open(sealed string) (string, error) {
	raw, err := base64.StdEncoding.DecodeString(sealed)
	if err != nil || len(raw) < b.aead.NonceSize() {
		return "", errors.New("sealed value is damaged")
	}
	n := b.aead.NonceSize()
	plain, err := b.aead.Open(nil, raw[:n], raw[n:], nil)
	if err != nil {
		return "", errors.New("sealed value is damaged or the key changed")
	}
	return string(plain), nil
}
