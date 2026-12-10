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
