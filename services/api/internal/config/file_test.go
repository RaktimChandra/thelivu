package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSecretsFromFiles(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "token")
	if err := os.WriteFile(f, []byte("  secret-from-a-file-0123456789abcdef\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("THELIVU_TEST_SECRET", "")
	t.Setenv("THELIVU_TEST_SECRET_FILE", f)
	if got := getenv("THELIVU_TEST_SECRET"); got != "secret-from-a-file-0123456789abcdef" {
		t.Fatalf("read from NAME_FILE, trimmed: %q", got)
	}
	t.Setenv("THELIVU_TEST_SECRET", "direct")
	if got := getenv("THELIVU_TEST_SECRET"); got != "direct" {
		t.Fatal("NAME wins over NAME_FILE", got)
	}
	t.Setenv("THELIVU_TEST_SECRET", "")
	t.Setenv("THELIVU_TEST_SECRET_FILE", filepath.Join(dir, "missing"))
	if got := getenv("THELIVU_TEST_SECRET"); got != "" {
		t.Fatal("a missing file is no value", got)
	}
}

func TestTokenKeys(t *testing.T) {
	c := Config{TokenSecret: []byte("new")}
	if len(c.TokenKeys()) != 1 {
		t.Fatal("one key when not rotating")
	}
	c.TokenSecretPrevious = []byte("old")
	if k := c.TokenKeys(); len(k) != 2 || string(k[0]) != "new" {
		t.Fatal("new key first", k)
	}
}
