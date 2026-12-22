package mail

import (
	"fmt"
	"strings"
)

// Email wording. Emails are not a safe place for health data: they name a patient
// only by their Thelivu ID (a pseudonym) and send the reader to the portal, where
// sign-in, two-factor and the audit trail apply.

const footer = "\n\n—\nThelivu clinic portal. This is an automatic message; replies are not read.\n"

func ResetEmail(name, link string, minutes int) (subject, body string) {
	subject = "Reset your Thelivu password"
	body = fmt.Sprintf(`Hello %s,

Someone asked to reset the password of your Thelivu clinic portal account. If it was you, open this link within %d minutes and choose a new password:

%s

The link works once. Your authenticator code is still needed when you sign in.

If you did not ask for this, ignore this email: your password stays as it is. If it keeps happening, tell your clinic administrator.`, firstName(name), minutes, link) + footer
	return
}

// AlertPlace says in words where in the app a patient pressed "I'm not feeling well":
// the app sends "home", "rest" or "game:<module id>".
func AlertPlace(context string) string {
	c := strings.TrimSpace(context)
	switch {
	case c == "home":
		return "the home screen"
	case c == "rest":
		return "a break between games"
	case strings.HasPrefix(c, "game:"):
		return "during a game (" + strings.TrimPrefix(c, "game:") + ")"
	}
	return c
}

func AlertEmail(thelivuID, context, portal string) (subject, body string) {
	subject = "Thelivu alert: a patient pressed \"I'm not feeling well\""
	extra := ""
	if c := AlertPlace(context); c != "" {
		extra = "\nWhere in the app: " + c + "\n"
	}
	body = fmt.Sprintf(`Patient %s pressed "I'm not feeling well" in the Thelivu app.
%s
Please follow your clinic's procedure for this alert. Open it in the portal to see the patient and record your follow-up:

%s/#/alerts

If this is an emergency, the patient's care team must act directly; Thelivu does not contact the patient.`, thelivuID, extra, strings.TrimRight(portal, "/")) + footer
	return
}

func MissedDaysEmail(thelivuID, lastDay string, days int, portal string) (subject, body string) {
	subject = fmt.Sprintf("Thelivu: a patient has not played for %d days", days)
	when := "has not played since enrolment"
	if lastDay != "" {
		when = "last played on " + lastDay
	}
	body = fmt.Sprintf(`Patient %s %s.

You may want to check in with them or their caregiver. Open the alert in the portal and record your follow-up:

%s/#/alerts

You get this email because alerts are switched on for your account. You can switch them off under Account in the portal.`, thelivuID, when, strings.TrimRight(portal, "/")) + footer
	return
}

// PerformanceDropEmail: the clinic's performance-drop rule matched (GAP G-062). The
// figures stay in the portal; the email names only the patient's Thelivu ID.
func PerformanceDropEmail(thelivuID, portal string) (subject, body string) {
	subject = "Thelivu: a patient's results have dropped"
	body = fmt.Sprintf(`Patient %s's results in the training games have dropped, under the rule your clinic set.

This is a prompt to look, not a diagnosis: tiredness, a new phone or a change in routine can do the same. The figures are in the alert in the portal, where you can record your follow-up:

%s/#/alerts

You get this email because alerts are switched on for your account. You can switch them off under Account in the portal.`, thelivuID, strings.TrimRight(portal, "/")) + footer
	return
}

// DigestEmail: the morning summary of routine alerts (GAP G-064). Thelivu IDs only.
func DigestEmail(items []string, portal string) (subject, body string) {
	subject = fmt.Sprintf("Thelivu: %d alerts from the last day", len(items))
	if len(items) == 1 {
		subject = "Thelivu: 1 alert from the last day"
	}
	var b strings.Builder
	for _, it := range items {
		b.WriteString("  - " + oneLine(it) + "\n")
	}
	body = fmt.Sprintf(`Good morning. These routine alerts were raised in the last day and are still open:

%s
Open them in the portal and record your follow-up:

%s/#/alerts

"I'm not feeling well" alerts are not held for this summary: they still reach you at once.
You get this summary because you chose it under Account in the portal.`, b.String(), strings.TrimRight(portal, "/")) + footer
	return
}

func InvoiceEmail(clinic, number, total, due, portal string) (subject, body string) {
	subject = "Thelivu invoice " + number
	body = fmt.Sprintf(`Hello,

Invoice %s for %s has been issued.

Amount due: %s
Due by: %s

Your clinic administrator can view and print the invoice in the portal under Billing:

%s/#/billing`, number, clinic, total, due, strings.TrimRight(portal, "/")) + footer
	return
}

func firstName(n string) string {
	if n = strings.TrimSpace(n); n == "" {
		return "there"
	}
	return n
}

// InviteEmail: a new staff member chooses their own password (GAP G-097).
func InviteEmail(name, clinic, link string, hours int) (subject, body string) {
	subject = "Your Thelivu clinic portal account"
	where := "the Thelivu clinic portal"
	if c := strings.TrimSpace(clinic); c != "" {
		where = "the Thelivu clinic portal for " + c
	}
	body = fmt.Sprintf(`Hello %s,

An account has been made for you on %s. Open this link within %d hours and choose your password:

%s

The link works once. After that, sign in at the portal with this email address and your new password. If the link has expired, ask your clinic administrator to send a new one, or use "Forgot password" on the sign-in page.

If you were not expecting this, ignore this email.`, firstName(name), where, hours, link) + footer
	return
}

// AdminLinkEmail: an administrator sent a set-password link (GAP G-019).
func AdminLinkEmail(name, link string, minutes int) (subject, body string) {
	subject = "Set a new Thelivu password"
	body = fmt.Sprintf(`Hello %s,

Your clinic administrator has sent you a link to set a new password for the Thelivu clinic portal. Open it within %d minutes:

%s

The link works once. Your authenticator code is still needed when you sign in. If you did not ask your administrator for this, tell them.`, firstName(name), minutes, link) + footer
	return
}

// EscalationEmail: an alert has not been followed up (GAP G-061). Level 1 goes to
// the clinic's administrators with the patient's Thelivu ID; level 2 to the owner
// with the patient's pseudonym only.
func EscalationEmail(level int, clinic, kind, patient string, hours int, portal string) (subject, body string) {
	what := map[string]string{
		"not_well":         `pressed "I'm not feeling well"`,
		"missed_days":      "has stopped playing",
		"performance_drop": "showed a drop in performance",
	}[kind]
	if what == "" {
		what = "raised an alert"
	}
	portal = strings.TrimRight(portal, "/")
	clinic = oneLine(clinic)
	if level >= 2 {
		subject = fmt.Sprintf("Thelivu: an alert at %s has been open for %d hours", clinic, hours)
		body = fmt.Sprintf(`An alert at %s has not been followed up for %d hours: patient %s %s.

The clinic's staff and administrators have been emailed. Please contact the clinic's administrator so that someone follows it up and records it in the portal:

%s/#/clinics`, clinic, hours, patient, what, portal) + footer
		return
	}
	subject = fmt.Sprintf("Thelivu: an alert needs follow-up (%d hours open)", hours)
	body = fmt.Sprintf(`Patient %s %s %d hours ago, and nobody has recorded a follow-up yet.

As an administrator of %s, please make sure someone follows it up today and records it in the portal:

%s/#/alerts

If nobody records a follow-up, the owner of the service is told next.`, patient, what, hours, clinic, portal) + footer
	return
}

// oneLine keeps a value that goes into a subject line on one line, and short.
func oneLine(v string) string {
	v = strings.Join(strings.Fields(v), " ")
	if r := []rune(v); len(r) > 80 {
		v = string(r[:80])
	}
	return v
}

// ReminderEmail: an invoice is overdue (GAP G-124); n is 1, 2 or 3 (7, 15, 30 days).
func ReminderEmail(clinic, number, balance, due string, daysLate, n int, portal string) (subject, body string) {
	subject = fmt.Sprintf("Reminder: Thelivu invoice %s is overdue", number)
	if n >= 3 {
		subject = fmt.Sprintf("Final reminder: Thelivu invoice %s is %d days overdue", number, daysLate)
	}
	body = fmt.Sprintf(`Hello,

Invoice %s for %s was due on %s. %s is still outstanding (%d days after the due date).

If you have already paid, thank you: please send the payment reference (UTR), and any TDS certificate, to your Thelivu contact so the payment can be matched. If something on the invoice is wrong, tell your Thelivu contact and a credit note will be issued.

Your clinic administrator can see the invoice and what has been received in the portal under Billing:

%s/#/billing

Patients' training is never stopped for an unpaid invoice.`, number, oneLine(clinic), due, balance, daysLate, strings.TrimRight(portal, "/")) + footer
	return
}
