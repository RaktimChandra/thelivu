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

func AlertEmail(thelivuID, context, portal string) (subject, body string) {
	subject = "Thelivu alert: a patient pressed \"I'm not feeling well\""
	extra := ""
	if c := strings.TrimSpace(context); c != "" {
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
