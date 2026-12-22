package mail

import (
	"strings"
	"testing"
	"time"
)

func TestCompose(t *testing.T) {
	raw, err := Compose("Thelivu <no-reply@thelivu.in>", Message{To: "a@srm.in", Subject: "மீனா test", Body: "line one\nஅ"}, time.Unix(0, 0))
	if err != nil {
		t.Fatal(err)
	}
	s := string(raw)
	for _, want := range []string{"From: \"Thelivu\" <no-reply@thelivu.in>\r\n", "To: a@srm.in\r\n", "Subject: =?utf-8?q?", "@thelivu.in>\r\n",
		"Content-Transfer-Encoding: quoted-printable", "line one\r\n"} {
		if !strings.Contains(s, want) {
			t.Errorf("missing %q in\n%s", want, s)
		}
	}
	for _, bad := range []Message{{To: "a@srm.in", Subject: "x\r\nBcc: evil@x.in"}, {To: "Name <a@srm.in>", Subject: "x"}, {To: "a@srm.in\r\nBcc: e@x.in", Subject: "x"}} {
		if _, err := Compose("no-reply@thelivu.in", bad, time.Now()); err == nil {
			t.Errorf("header injection accepted: %+v", bad)
		}
	}
}

func TestTemplatesKeepHealthDataOut(t *testing.T) {
	_, body := AlertEmail("MEE-0412-K7", "home", "https://portal.in/")
	if !strings.Contains(body, "MEE-0412-K7") || !strings.Contains(body, "https://portal.in/#/alerts") {
		t.Fatal(body)
	}
	_, body = ResetEmail("", "https://portal.in/reset-password#token=x", 30)
	if !strings.HasPrefix(body, "Hello there,") || !strings.Contains(body, "30 minutes") {
		t.Fatal(body)
	}
	if s, _ := MissedDaysEmail("X", "", 3, "https://p.in"); s != "Thelivu: a patient has not played for 3 days" {
		t.Fatal(s)
	}
}

func TestInviteAndEscalationWording(t *testing.T) {
	s, b := InviteEmail("Asha", "SRM MCH&RC", "https://p.in/#/reset-password?token=abc", 72)
	if s != "Your Thelivu clinic portal account" || !strings.Contains(b, "72 hours") || !strings.Contains(b, "for SRM MCH&RC") || !strings.HasPrefix(b, "Hello Asha,") {
		t.Fatal(b)
	}
	if _, b = AdminLinkEmail("", "https://p.in/x", 30); !strings.HasPrefix(b, "Hello there,") || !strings.Contains(b, "30 minutes") {
		t.Fatal(b)
	}
	s, b = EscalationEmail(1, "Clinic A", "not_well", "MEE-0412-K7", 25, "https://p.in/")
	if !strings.Contains(s, "25 hours") || !strings.Contains(b, "MEE-0412-K7") || !strings.Contains(b, "https://p.in/#/alerts") {
		t.Fatal(s, b)
	}
	if s, _ = EscalationEmail(2, "Bad\r\nBcc: x@y", "not_well", "P", 1, "p"); strings.ContainsAny(s, "\r\n") {
		t.Fatal("subject spans lines")
	}
	s, b = EscalationEmail(2, "Clinic A", "missed_days", "P-1a2b3c4d", 49, "https://p.in")
	if !strings.Contains(s, "Clinic A") || !strings.Contains(b, "P-1a2b3c4d") || strings.Contains(b, "MEE-") || !strings.Contains(b, "/#/clinics") {
		t.Fatal(s, b)
	}
	if _, b = EscalationEmail(1, "C", "unknown_kind", "X", 1, "p"); !strings.Contains(b, "raised an alert") {
		t.Fatal(b)
	}
	for _, sub := range []string{s} {
		if strings.ContainsAny(sub, "\r\n") {
			t.Fatal("header injection")
		}
	}
}

func TestReminderEmail(t *testing.T) {
	s, b := ReminderEmail("SRM", "TLV/2627/00004", "₹11,800.00", "2026-12-01", 7, 1, "https://p.in/")
	if !strings.HasPrefix(s, "Reminder:") || !strings.Contains(b, "₹11,800.00") || !strings.Contains(b, "7 days after") || !strings.Contains(b, "https://p.in/#/billing") {
		t.Fatal(s, b)
	}
	if s, _ = ReminderEmail("SRM", "TLV/2627/00004", "₹1", "2026-12-01", 31, 3, "p"); !strings.HasPrefix(s, "Final reminder") || !strings.Contains(s, "31 days") {
		t.Fatal(s)
	}
}

func TestComposeWithAttachment(t *testing.T) {
	pdf := []byte("%PDF-1.4 " + strings.Repeat("x", 200))
	raw, err := Compose("Thelivu <no-reply@thelivu.in>", Message{To: "a@srm.in", Subject: "Invoice", Body: "See attached.",
		Attachments: []Attachment{{Name: "Thelivu-TLV-2026-27-0001.pdf", Type: "application/pdf", Data: pdf}}}, time.Unix(0, 0))
	if err != nil {
		t.Fatal(err)
	}
	s := string(raw)
	for _, want := range []string{"Content-Type: multipart/mixed; boundary=\"thelivu-", "Content-Type: text/plain; charset=utf-8",
		`Content-Disposition: attachment; filename="Thelivu-TLV-2026-27-0001.pdf"`, "Content-Transfer-Encoding: base64", "JVBERi0xLjQg"} {
		if !strings.Contains(s, want) {
			t.Errorf("missing %q", want)
		}
	}
	for _, line := range strings.Split(s, "\r\n") {
		if len(line) > 998 {
			t.Fatal("a line longer than SMTP allows")
		}
	}
	if !strings.HasSuffix(strings.TrimSpace(s), "--") {
		t.Fatal("the multipart message is closed")
	}
	if _, err := Compose("x@thelivu.in", Message{To: "a@srm.in", Subject: "s", Body: "b", Attachments: []Attachment{{Name: "a\r\nBcc: x", Type: "application/pdf"}}}, time.Unix(0, 0)); err == nil {
		t.Fatal("header injection through a file name is refused")
	}
}

// The alert email says where the patient was in words, not the app's codes.
func TestAlertPlaceInWords(t *testing.T) {
	for in, want := range map[string]string{
		"home": "the home screen", "rest": "a break between games",
		"game:d1_watch_the_door": "during a game (d1_watch_the_door)", "": "", "other": "other",
	} {
		if got := AlertPlace(in); got != want {
			t.Errorf("AlertPlace(%q) = %q, want %q", in, got, want)
		}
	}
	if _, body := AlertEmail("MEE-0412-K7", "game:d2_sort_deliveries", "https://p.in"); !strings.Contains(body, "Where in the app: during a game (d2_sort_deliveries)") {
		t.Fatal(body)
	}
}
