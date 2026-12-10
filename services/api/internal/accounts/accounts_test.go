package accounts

import "testing"

func TestPasswordPolicy(t *testing.T) {
	for pw, ok := range map[string]bool{
		"short": false, "123456789012": false, "correct horse": true,
		"ünïcödé pässwörd": true, string(make([]byte, 129)): false,
	} {
		if got := PasswordProblem(pw) == ""; got != ok {
			t.Errorf("PasswordProblem(%q) ok=%v, want %v", pw, got, ok)
		}
	}
}

func TestStaffValidate(t *testing.T) {
	good := StaffIn{Email: "doc@clinic.org", Name: "Dr Rao", Role: "clinician", Password: "long enough pass"}
	if msg := good.Validate(); msg != "" {
		t.Fatalf("valid staff rejected: %s", msg)
	}
	for name, s := range map[string]StaffIn{
		"display-name email": {Email: "Dr <doc@clinic.org>", Name: "Dr", Role: "clinician", Password: good.Password},
		"platform role":      {Email: good.Email, Name: good.Name, Role: "platform_admin", Password: good.Password},
		"blank name":         {Email: good.Email, Name: " ", Role: "clinician", Password: good.Password},
	} {
		if s.Validate() == "" {
			t.Errorf("%s: accepted", name)
		}
	}
}

func TestPatientPatch(t *testing.T) {
	str := func(s string) *string { return &s }
	cases := []struct {
		p  PatientPatch
		ok bool
	}{
		{PatientPatch{}, false},
		{PatientPatch{Status: str("withdrawn")}, true},
		{PatientPatch{Status: str("deleted")}, false},
		{PatientPatch{Language: str("hi")}, true},
		{PatientPatch{PIN: str("123")}, false},
		{PatientPatch{PIN: str("1234567")}, false},
		{PatientPatch{PIN: str("12a4")}, false},
		{PatientPatch{PIN: str("482193")}, true},
	}
	for i, c := range cases {
		if got := c.p.Validate() == ""; got != c.ok {
			t.Errorf("case %d: ok=%v want %v (%s)", i, got, c.ok, c.p.Validate())
		}
	}
}

func TestClinicValidate(t *testing.T) {
	if (ClinicIn{Name: "SRM MCH&RC", City: "Chennai", Plan: "research"}).Validate() != "" {
		t.Fatal("valid clinic rejected")
	}
	if (ClinicIn{Name: "SRM", City: "Chennai", Plan: "gold"}).Validate() == "" {
		t.Fatal("unknown plan accepted")
	}
}

func TestInviteNeedsNoPassword(t *testing.T) {
	base := StaffIn{Email: "new@clinic.org", Name: "New Doctor", Role: "clinician"}
	if msg := base.Validate(); msg == "" {
		t.Fatal("without an invitation a password is required")
	}
	inv := base
	inv.Invite = true
	if msg := inv.Validate(); msg != "" {
		t.Fatal(msg)
	}
	inv.Password = "typed by the admin anyway"
	if msg := inv.Validate(); msg == "" {
		t.Fatal("an invitation must not carry a password")
	}
}
