package auth

import (
	"errors"
	"testing"
	"time"
)

func TestTokenKeyRotation(t *testing.T) {
	oldKey, newKey := []byte("old-signing-key-old-signing-key-1"), []byte("new-signing-key-new-signing-key-2")
	now := time.Now()
	p := Principal{Subject: "s1", Role: RolePlatformAdmin}
	before, _ := Issue(oldKey, p, time.Hour, now)
	after, _ := Issue(newKey, p, time.Hour, now)
	if _, err := VerifyAny([][]byte{newKey, oldKey}, before, now); err != nil {
		t.Fatal("a token signed before the rotation still works while the old key is listed", err)
	}
	if _, err := VerifyAny([][]byte{newKey, oldKey}, after, now); err != nil {
		t.Fatal(err)
	}
	if _, err := VerifyAny([][]byte{newKey}, before, now); !errors.Is(err, ErrBadToken) {
		t.Fatal("once the old key is removed, its tokens stop working", err)
	}
	expired, _ := Issue(oldKey, p, time.Minute, now.Add(-time.Hour))
	if _, err := VerifyAny([][]byte{newKey, oldKey}, expired, now); !errors.Is(err, ErrExpired) {
		t.Fatal("an expired token says so, whichever key signed it", err)
	}
	if _, err := VerifyAny([][]byte{nil, {}}, after, now); err == nil {
		t.Fatal("empty keys never verify")
	}
}

func TestDataKeyRotation(t *testing.T) {
	oldBox, _ := NewSecretBox([]byte("old-data-key-old-data-key-old-da"))
	newBox, _ := NewSecretBox([]byte("new-data-key-new-data-key-new-da"))
	sealedOld, _ := oldBox.Seal("JBSWY3DPEHPK3PXP")
	if _, _, err := newBox.OpenAny(sealedOld); err == nil {
		t.Fatal("without the previous key, an old value cannot be read")
	}
	newBox.Previous = oldBox
	plain, rotated, err := newBox.OpenAny(sealedOld)
	if err != nil || plain != "JBSWY3DPEHPK3PXP" || !rotated {
		t.Fatal("read with the previous key, and marked for sealing again", plain, rotated, err)
	}
	sealedNew, _ := newBox.Seal(plain)
	if _, rotated, err := newBox.OpenAny(sealedNew); err != nil || rotated {
		t.Fatal("a value sealed with the new key is not rotated again", rotated, err)
	}
}
