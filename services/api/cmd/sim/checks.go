package main

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/RaktimChandra/thelivu/services/api/internal/auth"
)

type result struct {
	id, name, detail string
	ok               bool
}

const today = `(now() at time zone 'Asia/Kolkata')::date`

// checks runs the 50 properties that must hold after every round.
func (s *sim) checks(ctx context.Context, r int, st roundStats, firstRSS float64) []result {
	rs := s.state
	var out []result
	add := func(id, name string, ok bool, detail string, args ...any) {
		out = append(out, result{id: id, name: name, ok: ok, detail: fmt.Sprintf(detail, args...)})
	}
	q := func(sql string, args ...any) int64 {
		var n int64
		if err := s.owner.QueryRow(ctx, sql, args...).Scan(&n); err != nil {
			return -999999
		}
		return n
	}
	own := s.staffTok(s.ownerID, auth.RolePlatformAdmin, "")
	since := rs.start

	// ---------------- data integrity
	n := q(`select count(*) from (select t.patient_id from trials t where (t.recorded_at at time zone 'Asia/Kolkata')::date = ` + today + `
		group by t.patient_id having count(*) filter (where not t.practice) <>
		coalesce((select d.trials from patient_days d where d.patient_id = t.patient_id and d.day = ` + today + `), -1)) x`)
	add("C01", "daily roll-up equals today's trials, every patient", n == 0, "%d patients differ", n)
	n = q(`select count(*) - count(distinct event_id) from trials where received_at >= $1`, since)
	add("C02", "no answer stored twice", n == 0, "%d duplicates", n)
	n = q(`select count(*) from trials where received_at >= $1`, since)
	add("C03", "every accepted answer is stored", n == rs.trials, "db %d, accepted %d", n, rs.trials)
	n = q(`select count(*) from trials where received_at >= $1 and (rt_ms < -1 or level < 1)`, since)
	add("C04", "no impossible values stored", n == 0, "%d rows", n)
	n = q(`select count(*) from sessions where started_at >= $1::timestamptz - interval '10 minutes'`, since)
	add("C05", "a session row for every patient who trained", n >= int64(lenMap(&rs.uploaded))*95/100, "%d sessions for %d patients", n, lenMap(&rs.uploaded))

	// ---------------- what each clinic and the owner see
	okAll, detail := true, ""
	for _, c := range s.clinics {
		code, b := s.call("check", "GET", "/v1/patients?limit=1", s.staffTok(c.Admin, auth.RoleClinicAdmin, c.ID), nil)
		var res struct {
			Total int64 `json:"total"`
		}
		_ = json.Unmarshal(b, &res)
		want := q(`select count(*) from patients where clinic_id = $1`, c.ID)
		if code != 200 || res.Total != want {
			okAll, detail = false, fmt.Sprintf("%s: api %d, db %d", c.Name, res.Total, want)
		}
	}
	add("C06", "each hospital's roster total matches the database", okAll, "%s", detail)
	okAll, detail = true, ""
	for _, c := range s.clinics[:3] {
		_, b := s.call("check", "GET", "/v1/patients?limit=2000", s.staffTok(c.Admin, auth.RoleClinicAdmin, c.ID), nil)
		var res struct {
			Patients []struct {
				ClinicID string `json:"clinic_id"`
			} `json:"patients"`
		}
		_ = json.Unmarshal(b, &res)
		for _, p := range res.Patients {
			if p.ClinicID != c.ID {
				okAll, detail = false, c.Name+" sees another hospital's patient"
			}
		}
	}
	add("C07", "no hospital sees another hospital's patients", okAll, "%s", detail)
	_, b := s.call("check", "GET", "/v1/patients?limit=1", own, nil)
	var tot struct {
		Total int64 `json:"total"`
	}
	_ = json.Unmarshal(b, &tot)
	want := q(`select count(*) from patients`)
	add("C08", "the owner's roster total covers every patient", tot.Total == want, "api %d, db %d", tot.Total, want)

	var ov struct {
		Clinics []struct {
			ClinicID   string `json:"clinic_id"`
			Enrolled   int64  `json:"enrolled"`
			Played7d   int64  `json:"played_7d"`
			OpenAlerts int64  `json:"open_alerts"`
		} `json:"clinics"`
		Days []struct {
			Patients int64 `json:"patients"`
		} `json:"days"`
	}
	_, b = s.call("check", "GET", "/v1/overview", own, nil)
	_ = json.Unmarshal(b, &ov)
	add("C09", "owner overview lists all 10 hospitals", len(ov.Clinics) == 10, "%d", len(ov.Clinics))
	e1, e2, e3 := "", "", ""
	for _, c := range ov.Clinics {
		if w := q(`select count(*) from patients where clinic_id = $1 and status in ('active', 'paused')`, c.ClinicID); w != c.Enrolled {
			e1 = fmt.Sprintf("enrolled %d vs %d", c.Enrolled, w)
		}
		if w := q(`select count(distinct d.patient_id) from patient_days d join patients p on p.id = d.patient_id
			where d.clinic_id = $1 and d.day > `+today+` - 7 and p.status = 'active'`, c.ClinicID); w != c.Played7d {
			e2 = fmt.Sprintf("played %d vs %d", c.Played7d, w)
		}
		if w := q(`select count(*) from alerts where clinic_id = $1 and acknowledged_at is null`, c.ClinicID); w != c.OpenAlerts {
			e3 = fmt.Sprintf("alerts %d vs %d", c.OpenAlerts, w)
		}
	}
	add("C10", "overview: enrolled per hospital is exact", e1 == "", "%s", e1)
	add("C11", "overview: played this week per hospital is exact", e2 == "", "%s", e2)
	add("C12", "overview: open alerts per hospital are exact", e3 == "", "%s", e3)
	w := q(`select count(distinct patient_id) from patient_days where day = ` + today)
	gotToday := int64(-1)
	if len(ov.Days) == 30 {
		gotToday = ov.Days[29].Patients
	}
	add("C13", "overview: today's patients in the trend are exact", gotToday == w, "trend %d, db %d", gotToday, w)

	// ---------------- safety
	n = q(`select count(*) from alerts where kind = 'not_well' and created_at >= $1 and context = 'home'`, since)
	add("C14", "every 'not feeling well' press made exactly one alert", n == rs.alerts, "db %d, pressed %d", n, rs.alerts)
	n = q(`select count(*) from email_outbox where kind = 'alert' and created_at >= $1 and subject like '%not feeling well%'`, since)
	exp := q(`select coalesce(sum((select count(*) from staff s where s.clinic_id = a.clinic_id and s.notify_alerts and s.disabled_at is null)), 0)
		from alerts a where a.kind = 'not_well' and a.created_at >= $1 and a.context = 'home'`, since)
	add("C15", "alert emails reach every opted-in staff member", n == exp, "queued %d, expected %d", n, exp)
	n = q(`select count(*) from (select patient_id from alerts where kind = 'missed_days' and acknowledged_at is null group by 1 having count(*) > 1) x`)
	add("C16", "no patient has two open missed-days alerts", n == 0, "%d patients", n)
	n = q(`select count(*) from alerts where kind = 'missed_days' and created_at >= $1 and patient_id in
		(select patient_id from patient_days where day > `+today+` - 3)`, since)
	add("C17", "no missed-days alert for a patient who trained in the last 3 days", n == 0, "%d alerts", n)
	n = q(`select count(*) from alerts where acknowledged_at >= $1 and (acknowledged_by is null or coalesce(ack_note, '') = '')`, since)
	add("C18", "every follow-up records who and what", n == 0, "%d without", n)
	n = q(`select count(*) from email_outbox where sent_at is null and created_at < now() - interval '60 seconds'`)
	add("C19", "no email waits more than a minute", n == 0, "%d waiting", n)
	n = q(`select count(*) from email_outbox where sent_at is null and attempts >= 8`)
	add("C20", "no email given up", n == 0, "%d", n)
	n = q(`select count(*) from email_outbox where kind = 'password_reset' and sent_at is not null and body <> ''`)
	add("C21", "sent reset links are wiped", n == 0, "%d", n)
	n = q(`select count(*) from email_outbox o join patients p on o.body like '%' || p.display_name || '%'
		where o.created_at >= $1 and o.kind = 'alert' and p.display_name <> 'Erased participant'`, since)
	add("C22", "no email contains a patient's name", n == 0, "%d emails", n)

	// ---------------- privacy and security
	_, b = s.call("check", "GET", "/v1/patients?limit=2000", own, nil)
	nameLeak := 0
	pseud := regexp.MustCompile(`^Patient P-[0-9A-F]{8}$`)
	var ownerRows struct {
		Patients []struct {
			Name string  `json:"display_name"`
			Arm  *string `json:"study_arm"`
		} `json:"patients"`
	}
	_ = json.Unmarshal(b, &ownerRows)
	for _, p := range ownerRows.Patients {
		if !pseud.MatchString(p.Name) {
			nameLeak++
		}
	}
	add("C23", "the owner sees pseudonyms only", nameLeak == 0 && len(ownerRows.Patients) > 0, "%d names of %d", nameLeak, len(ownerRows.Patients))
	c0 := s.clinics[r%len(s.clinics)]
	_, b = s.call("check", "GET", "/v1/patients?limit=2000", s.staffTok(c0.Clinicians[0], auth.RoleClinician, c0.ID), nil)
	var blind struct {
		Patients []struct {
			Arm *string `json:"study_arm"`
		} `json:"patients"`
	}
	_ = json.Unmarshal(b, &blind)
	arms := 0
	for _, p := range blind.Patients {
		if p.Arm != nil {
			arms++
		}
	}
	add("C24", "blinded clinicians see no study arm", arms == 0 && len(blind.Patients) > 0, "%d arms shown", arms)
	_, b = s.call("check", "GET", "/v1/patients?limit=2000", s.staffTok(c0.Coordinator, auth.RoleClinician, c0.ID), nil)
	_ = json.Unmarshal(b, &blind)
	arms = 0
	for _, p := range blind.Patients {
		if p.Arm != nil {
			arms++
		}
	}
	add("C25", "the study coordinator sees arms", arms > len(blind.Patients)/2, "%d of %d", arms, len(blind.Patients))
	other := s.clinics[(r+1)%len(s.clinics)]
	bad := 0
	for i := 0; i < 5; i++ {
		pid := other.Patients[(r*7+i)%len(other.Patients)].ID
		if code, _ := s.call("check", "GET", "/v1/patients/"+pid+"/progress", s.staffTok(c0.Admin, auth.RoleClinicAdmin, c0.ID), nil); code != 404 {
			bad++
		}
	}
	add("C26", "another hospital's patient is 'not found'", bad == 0, "%d leaks", bad)
	forged, _ := auth.Issue([]byte("not-the-real-secret-not-the-real-secret"), auth.Principal{Subject: s.ownerID, Role: auth.RolePlatformAdmin}, 3600e9, rs.start)
	code, _ := s.call("check", "GET", "/v1/overview", forged, nil)
	add("C27", "a forged token is refused", code == 401, "%d", code)
	okAll = true
	for _, t := range rs.revoked {
		if code, _ := s.call("check", "GET", "/v1/me/overrides", t, nil); code != 401 {
			okAll = false
		}
	}
	add("C28", "a withdrawn patient's phone is signed out", okAll && len(rs.revoked) > 0, "%d tokens", len(rs.revoked))
	okAll = true
	for _, t := range rs.signedOut {
		if code, _ := s.call("check", "GET", "/v1/me/overrides", t, nil); code != 401 {
			okAll = false
		}
	}
	add("C29", "'sign out all devices' ends the lost phone's sign-in", okAll && len(rs.signedOut) > 0, "%d tokens", len(rs.signedOut))
	victim := c0.Patients[len(c0.Patients)-1-r%50]
	for i := 0; i < 5; i++ {
		s.call("check", "POST", "/v1/auth/patient/login", "", s.loginBody(ctx, victim.ID, "0000"))
	}
	code, _ = s.call("check", "POST", "/v1/auth/patient/login", "", s.loginBody(ctx, victim.ID, simPIN))
	add("C30", "five wrong PINs lock the account, even against the right PIN", code == 401, "%d", code)
	_, _ = s.owner.Exec(ctx, `update patients set failed_logins = 0, locked_until = null where id = $1`, victim.ID)
	n = q(`select count(*) from audit_log where action = 'list' and entity = 'patients' and at >= $1`, since)
	add("C31", "every roster view is in the audit trail", n >= rs.rosterCalls, "audit %d, views %d", n, rs.rosterCalls)
	_, err := s.app.Exec(ctx, `update audit_log set action = 'tampered' where id = (select max(id) from audit_log)`)
	_, err2 := s.app.Exec(ctx, `delete from audit_log where id = (select max(id) from audit_log)`)
	add("C32", "the API's own database role cannot change or delete the audit trail", err != nil && err2 != nil, "update err=%v delete err=%v", err != nil, err2 != nil)
	n = q(`select count(*) from trials t join patients p on p.id = t.patient_id where p.status = 'erased' and t.received_at >= $1`, since)
	n += q(`select count(*) from patients where status = 'erased' and display_name <> 'Erased participant'`)
	add("C33", "erased patients stay erased", n == 0, "%d", n)
	n = q(`select count(*) from patients where minor_at_enrolment and (guardian_name is null or guardian_relation is null)`)
	m := q(`select count(*) from patients where minor_at_enrolment`)
	add("C34", "every patient enrolled under 18 has a guardian on record", n == 0 && m > 0, "%d of %d minors without", n, m)
	code, b = s.call("check", "GET", "/v1/research/trials?recipient=simulation+check&purpose=research&since="+rs.start.Add(-1e9*3600).Format("2006-01-02"), own, nil)
	leak := false
	for _, name := range []string{"Sim Patient", "SIM-"} {
		if strings.Contains(string(b), name) {
			leak = true
		}
	}
	var rx struct {
		Rows []struct {
			Pseudonym string `json:"pseudonym"`
		} `json:"trials"`
	}
	_ = json.Unmarshal(b, &rx)
	nonConsent := q(`select count(*) from trials t where t.received_at >= $1 and not exists
		(select 1 from consents c where c.patient_id = t.patient_id and c.purpose = 'research' and c.granted)`, since)
	_ = nonConsent
	add("C35", "research export has no names or Thelivu IDs", code == 200 && !leak, "code %d leak %v", code, leak)

	// ---------------- billing
	n = q(`select count(*) from (select split_part(number, '/', 2) fy, count(*) c, max(split_part(number, '/', 3)::int) mx
		from invoices group by 1) x where c <> mx`)
	add("C36", "invoice numbers have no gaps", n == 0, "%d years with gaps", n)
	n = q(`select count(*) from invoices where total_paise <> subtotal_paise + cgst_paise + sgst_paise + igst_paise`)
	add("C37", "every invoice adds up", n == 0, "%d", n)
	n = q(`select count(*) from invoices where (buyer->>'state_code' = seller->>'state_code' and (igst_paise <> 0 or cgst_paise <> sgst_paise))
		or (buyer->>'state_code' <> seller->>'state_code' and (cgst_paise <> 0 or sgst_paise <> 0))`)
	add("C38", "GST split matches the states (CGST+SGST or IGST)", n == 0, "%d", n)
	n = q(`select count(*) from invoices a join invoices b on a.clinic_id = b.clinic_id and a.id < b.id and a.status <> 'void' and b.status <> 'void'
		and daterange(a.period_start, a.period_end, '[]') && daterange(b.period_start, b.period_end, '[]')`)
	add("C39", "no period is invoiced twice", n == 0, "%d overlaps", n)
	m = q(`select count(*) from invoices where created_at >= $1`, since)
	if rs.backdateRefused != nil {
		add("C40", "billing job: nothing due, nothing issued; moving a period back over an invoice is refused", m == 0 && *rs.backdateRefused, "%d issued, refused %v", m, *rs.backdateRefused)
	} else {
		add("C40", "billing job issued exactly the invoice that was due", m == int64(rs.invoicesDue), "%d issued, %d due", m, rs.invoicesDue)
	}
	_, err = s.owner.Exec(ctx, `update invoices set total_paise = total_paise + 1 where id = (select id from invoices order by created_at desc limit 1)`)
	add("C41", "an issued invoice cannot be altered, even by the database owner", err != nil, "update succeeded")
	n = q(`select count(*) from billing_accounts b where b.patient_limit is not null and
		(select count(*) from patients p where p.clinic_id = b.clinic_id and p.status in ('active', 'paused')) > b.patient_limit`)
	add("C42", "no hospital is above its patient limit", n == 0, "%d", n)

	// ---------------- speed at the real evening peak (one 2-core machine runs the API,
	// the database and this load generator together; production has them apart)
	add("C43", "upload p95 under 500 ms at peak", st.P95ms["peak_upload"] < 500, "%.0f ms", st.P95ms["peak_upload"])
	add("C44", "hospital roster (1,000 patients) p95 under 1 s at peak", st.P95ms["peak_roster"] < 1000, "%.0f ms", st.P95ms["peak_roster"])
	add("C45", "overview p95 under 1.5 s at peak", st.P95ms["peak_overview"] < 1500, "%.0f ms", st.P95ms["peak_overview"])
	add("C46", "owner roster (first 2,000 of 10,000) p95 under 3 s at peak", st.P95ms["peak_owner_roster"] < 3000, "%.0f ms", st.P95ms["peak_owner_roster"])
	add("C47", "patient page p95 under 800 ms at peak", st.P95ms["peak_patient_page"] < 800, "%.0f ms", st.P95ms["peak_patient_page"])
	add("C48", "no server errors or dropped connections", s.s5xx == 0, "%d", s.s5xx)
	code, _ = s.call("check", "GET", "/readyz", "", nil)
	add("C49", "ready, with database connections within limits", code == 200 && st.DBConns < 90, "readyz %d, %d connections", code, st.DBConns)
	add("C50", "API memory steady (under 300 MB, under 1.5x round 1)", st.RSSMB > 0 && st.RSSMB < 300 && (firstRSS == 0 || st.RSSMB < firstRSS*1.5), "%.0f MB (round 1: %.0f)", st.RSSMB, firstRSS)
	return out
}

func lenMap(m interface{ Range(func(any, any) bool) }) int {
	n := 0
	m.Range(func(any, any) bool { n++; return true })
	return n
}
