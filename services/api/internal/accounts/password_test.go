package accounts

import "testing"

// Common and guessable passwords are refused (NIST SP 800-63B); a passphrase is not.
func TestCommonPasswordsRefused(t *testing.T) {
	for _, pw := range []string{"password1234", "Password@2026", "P@ssw0rd2026!", "Welcome@2026", "Thelivu#12345",
		"admin12345678", "qwertyuiop12", "abcdefghijkl", "1234567890ab", "aaaaaaaaaaaa", "abababababab", "letmein!!2026"} {
		if PasswordProblem(pw) == "" {
			t.Errorf("%q was accepted", pw)
		}
	}
	for _, pw := range []string{"madurai temple bells ring", "Correct horse battery staple", "my 3 cats love rain", "Idli sambar on Sunday"} {
		if p := PasswordProblem(pw); p != "" {
			t.Errorf("%q refused: %s", pw, p)
		}
	}
	for _, pw := range []string{"lakshmi2026!!", "Lakshmi@Narayanan1", "Arun@2026prakash", "arunhead#2026"} {
		name, email := "Dr. Lakshmi Narayanan", "lakshmi.head@madurai.example"
		if pw[0] == 'A' || pw[0] == 'a' {
			name, email = "Mr. Arun Prakash", "arun.head@coimbatore.example"
		}
		if PasswordProblemFor(pw, email, name) == "" {
			t.Errorf("%q, built on the person's own name, was accepted", pw)
		}
	}
	if p := PasswordProblemFor("lakshmi likes filter coffee", "lakshmi.head@madurai.example", "Dr. Lakshmi Narayanan"); p != "" {
		t.Errorf("a sentence that only mentions the name was refused: %s", p)
	}
}
