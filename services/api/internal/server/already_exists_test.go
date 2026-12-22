package server

import (
	"strings"
	"testing"
)

// A duplicate never shows the database's constraint name.
func TestAlreadyExistsInWords(t *testing.T) {
	for _, c := range []string{"staff_email_key", "patients_thelivu_id_key", "legal_documents_kind_language_version_key", "legal_one_published", "invoices_number_key", "credit_notes_number_key", "something_new_key"} {
		m := alreadyExists(c)
		if m == "" || strings.Contains(m, "_") {
			t.Errorf("%s -> %q", c, m)
		}
	}
	if !strings.Contains(alreadyExists("staff_email_key"), "email address") {
		t.Error("staff email duplicate should say so")
	}
}
