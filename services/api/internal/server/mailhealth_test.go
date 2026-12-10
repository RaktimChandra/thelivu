package server

import "testing"

func TestSESEvent(t *testing.T) {
	a, reason, detail := sesEvent(`{"notificationType":"Bounce","bounce":{"bounceType":"Permanent","bounceSubType":"General",
		"bouncedRecipients":[{"emailAddress":"Gone@Clinic.org","diagnosticCode":"smtp; 550 5.1.1 user unknown"},{"emailAddress":"not an address"}]}}`)
	if len(a) != 1 || a[0] != "gone@clinic.org" || reason != "bounce" || detail != "smtp; 550 5.1.1 user unknown" {
		t.Fatal(a, reason, detail)
	}
	if a, _, _ = sesEvent(`{"notificationType":"Bounce","bounce":{"bounceType":"Transient","bouncedRecipients":[{"emailAddress":"full@clinic.org"}]}}`); len(a) != 0 {
		t.Fatal("a full mailbox must not block the address", a)
	}
	a, reason, _ = sesEvent(`{"eventType":"Complaint","complaint":{"complainedRecipients":[{"emailAddress":"x@y.in"}],"complaintFeedbackType":"abuse"}}`)
	if len(a) != 1 || reason != "complaint" {
		t.Fatal(a, reason)
	}
	if a, _, _ = sesEvent(`not json`); a != nil {
		t.Fatal(a)
	}
	if a, _, _ = sesEvent(`{"notificationType":"Delivery"}`); a != nil {
		t.Fatal(a)
	}
}
