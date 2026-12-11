// Package patients holds clinic-side patient queries: roster, daily activity,
// per-game progression and clinician difficulty overrides (R10, R11, R13, R16).
// Every function runs inside an RLS-scoped transaction from db.Tx.
package patients

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

var ErrNotFound = errors.New("not found")

type Summary struct {
	ID            string     `json:"id"`
	ThelivuID     string     `json:"thelivu_id"`
	DisplayName   string     `json:"display_name"`
	Language      string     `json:"language"`
	Status        string     `json:"status"`
	StudyArm      *string    `json:"study_arm"`
	LastActive    *time.Time `json:"last_active"`
	DaysActive7   int        `json:"days_active_7"`
	TrialsToday   int        `json:"trials_today"`
	SignedInToday bool       `json:"signed_in_today"`
	OpenAlerts    int        `json:"open_alerts"`
	ClinicID      string     `json:"clinic_id"`
	ClinicName    string     `json:"clinic_name"`
	EnrolledAt    time.Time  `json:"enrolled_at"`
	// AppVersion: the app version the patient last signed in with (null: before 0.3.4).
	AppVersion *string `json:"app_version"`
}

// Filter narrows the roster. With Limit 0 every matching patient is returned.
type Filter struct {
	Q      string // part of the name or Thelivu ID, any case
	Clinic string // one clinic (the owner's view); empty = every clinic the caller can see
	Limit  int
	Offset int
}

const rosterWhere = `from patients p join clinics c on c.id = p.clinic_id
		where ($1 = '' or (app_may_see_identity() and (p.display_name ilike '%' || $1 || '%' escape '\'
		                     or replace(p.thelivu_id, '-', '') ilike '%' || replace($1, '-', '') || '%' escape '\'))
		     or (not app_may_see_identity() and patient_pseudonym(p.id) ilike '%' || $1 || '%' escape '\'))
		  and ($2 = '' or p.clinic_id = nullif($2, '')::uuid)`

// Counts are the roster's headline figures over every matching patient, not just
// the page loaded (GAP G-079).
type Counts struct {
	Total         int `json:"total"`
	Active        int `json:"active"`
	SignedInToday int `json:"signed_in_today"` // active patients who trained today (India time)
	NotSeen3      int `json:"not_seen_3"`      // active, enrolled over 3 days ago, no training in the last 3 days
	OpenAlerts    int `json:"open_alerts"`
}

// List returns one page of the roster and the figures for every patient matching f.
func List(ctx context.Context, tx pgx.Tx, f Filter) ([]Summary, Counts, error) {
	q := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(strings.TrimSpace(f.Q))
	var c Counts
	if err := tx.QueryRow(ctx, `
		with today as (select (now() at time zone 'Asia/Kolkata')::date d),
		m as (select p.id, p.status, p.created_at `+rosterWhere+`)
		select count(*)::int, count(*) filter (where m.status = 'active')::int,
		       count(*) filter (where m.status = 'active' and exists (select 1 from patient_days pd, today where pd.patient_id = m.id and pd.day = today.d))::int,
		       count(*) filter (where m.status = 'active' and m.created_at < now() - interval '3 days'
		                          and not exists (select 1 from patient_days pd, today where pd.patient_id = m.id and pd.day > today.d - 3))::int,
		       (select count(*) from alerts al join m m2 on m2.id = al.patient_id where al.acknowledged_at is null)::int
		from m`, q, f.Clinic).Scan(&c.Total, &c.Active, &c.SignedInToday, &c.NotSeen3, &c.OpenAlerts); err != nil {
		return nil, Counts{}, err
	}
	// One row per patient from the daily roll-up. The caller's rights (names, arms)
	// are read once, not per row.
	rows, err := tx.Query(ctx, `
		with today as (select (now() at time zone 'Asia/Kolkata')::date d),
		acc as (select app_may_see_identity() as ident, app_may_see_arm() as arm),
		page as (select p.id `+rosterWhere+`
		         order by c.name, case when app_may_see_identity() then p.display_name else patient_pseudonym(p.id) end, p.id
		         limit nullif($3, 0) offset $4)
		select p.id, case when acc.ident then p.thelivu_id else patient_pseudonym(p.id) end,
		       case when acc.ident then p.display_name else 'Patient ' || patient_pseudonym(p.id) end,
		       p.language, p.status, case when acc.arm then p.study_arm end,
		       (select pd.last_at from patient_days pd where pd.patient_id = p.id order by pd.day desc limit 1),
		       coalesce(w.days7, 0)::int, coalesce(w.today_trials, 0)::int, coalesce(w.played_today, false),
		       (select count(*) from alerts al where al.patient_id = p.id and al.acknowledged_at is null)::int,
		       p.clinic_id::text, c.name, p.created_at, p.app_version
		from page join patients p on p.id = page.id join clinics c on c.id = p.clinic_id cross join acc cross join today
		left join lateral (select count(*) as days7, max(pd.trials) filter (where pd.day = today.d) as today_trials,
		                          bool_or(pd.day = today.d) as played_today
		                   from patient_days pd where pd.patient_id = p.id and pd.day > today.d - 7) w on true
		order by c.name, case when acc.ident then p.display_name else patient_pseudonym(p.id) end, p.id`, q, f.Clinic, f.Limit, f.Offset)
	if err != nil {
		return nil, Counts{}, err
	}
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (Summary, error) {
		var s Summary
		err := r.Scan(&s.ID, &s.ThelivuID, &s.DisplayName, &s.Language, &s.Status, &s.StudyArm,
			&s.LastActive, &s.DaysActive7, &s.TrialsToday, &s.SignedInToday, &s.OpenAlerts, &s.ClinicID, &s.ClinicName, &s.EnrolledAt, &s.AppVersion)
		return s, err
	})
	return list, c, err
}

type NewPatient struct {
	DisplayName string `json:"display_name"`
	DateOfBirth string `json:"date_of_birth"` // YYYY-MM-DD; only the year is stored
	Sex         string `json:"sex"`
	Language    string `json:"language"`
	StudyArm    string `json:"study_arm"`
	PIN         string `json:"pin"`
	// Required when the patient is under 18 on the day of enrolment (DPDP: verifiable
	// consent of a parent or lawful guardian).
	GuardianName     string `json:"guardian_name"`
	GuardianRelation string `json:"guardian_relation"`
	GuardianConsent  bool   `json:"guardian_consent"`
	// The person enrolling saw the "possible duplicate" warning and goes ahead.
	ConfirmDuplicate bool `json:"confirm_duplicate"`
}

// Similar is a patient who may be the one being enrolled again (GAP G-087).
type Similar struct {
	ThelivuID   string    `json:"thelivu_id"`
	DisplayName string    `json:"display_name"`
	Status      string    `json:"status"`
	EnrolledAt  time.Time `json:"enrolled_at"`
}

// LikelyDuplicates: patients the caller can see with the same name (ignoring case,
// spaces and dots) and birth year.
func LikelyDuplicates(ctx context.Context, tx pgx.Tx, name string, birthYear int) ([]Similar, error) {
	rows, err := tx.Query(ctx, `select thelivu_id, display_name, status, enrolled_at from patients_like($1, $2)`, strings.TrimSpace(name), birthYear)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Similar, error) {
		var x Similar
		return x, r.Scan(&x.ThelivuID, &x.DisplayName, &x.Status, &x.EnrolledAt)
	})
}

func Create(ctx context.Context, tx pgx.Tx, clinicID, thelivuID, pinHash string, n NewPatient, birthYear int, minor bool) (string, error) {
	var id string
	err := tx.QueryRow(ctx, `insert into patients (clinic_id, thelivu_id, display_name, birth_year, sex, language, study_arm, pin_hash,
		minor_at_enrolment, guardian_name, guardian_relation)
		values ($1, $2, $3, $4, nullif($5, ''), coalesce(nullif($6, ''), 'ta'), nullif($7, ''), $8, $9, nullif($10, ''), nullif($11, '')) returning id`,
		clinicID, thelivuID, n.DisplayName, birthYear, n.Sex, n.Language, n.StudyArm, pinHash, minor,
		strings.TrimSpace(n.GuardianName), strings.TrimSpace(n.GuardianRelation)).Scan(&id)
	return id, err
}

// AgeOn returns completed years between the date of birth and day.
func AgeOn(dob, day time.Time) int {
	age := day.Year() - dob.Year()
	if day.Month() < dob.Month() || (day.Month() == dob.Month() && day.Day() < dob.Day()) {
		age--
	}
	return age
}

// MaySeeArm reports whether the caller may see and set study arms (blinding).
func MaySeeArm(ctx context.Context, tx pgx.Tx) (bool, error) {
	var ok bool
	err := tx.QueryRow(ctx, `select app_may_see_arm()`).Scan(&ok)
	return ok, err
}

type Day struct {
	Day         string   `json:"day"`
	Trials      int      `json:"trials"`
	Sessions    int      `json:"sessions"`
	Accuracy    *float64 `json:"accuracy"`
	RTMedianMs  *float64 `json:"rt_median_ms"`
	Omissions   int      `json:"omissions"`
	Commissions int      `json:"commissions"`
	Minutes     float64  `json:"minutes"`
	Complete    bool     `json:"complete"`
}

type ModulePoint struct {
	Day        string   `json:"day"`
	ModuleID   string   `json:"module_id"`
	LevelMax   int      `json:"level_max"`
	LevelEnd   int      `json:"level_end"`
	Accuracy   float64  `json:"accuracy"`
	RTMedianMs *float64 `json:"rt_median_ms"`
	Trials     int      `json:"trials"`
}

type Progress struct {
	PatientID string        `json:"patient_id"`
	Days      []Day         `json:"days"`
	Modules   []ModulePoint `json:"modules"`
}

// GetProgress returns daily activity and per-game progression for the last n days.
func GetProgress(ctx context.Context, tx pgx.Tx, patientID string, days int) (Progress, error) {
	p := Progress{PatientID: patientID}
	var exists bool
	if err := tx.QueryRow(ctx, `select exists(select 1 from patients where id = $1)`, patientID).Scan(&exists); err != nil {
		return p, err
	}
	if !exists {
		return p, ErrNotFound
	}
	rows, err := tx.Query(ctx, `
		select a.day::text, a.trials::int, a.sessions::int, a.accuracy::float8, a.rt_median_ms::float8,
		       a.omissions::int, a.commissions::int,
		       coalesce((select sum(s.minutes) from sessions s where s.patient_id = a.patient_id
		                 and (s.started_at at time zone 'Asia/Kolkata')::date = a.day), 0)::float8,
		       coalesce((select bool_or(s.complete) from sessions s where s.patient_id = a.patient_id
		                 and (s.started_at at time zone 'Asia/Kolkata')::date = a.day), false)
		from daily_activity a
		where a.patient_id = $1 and a.day > (now() at time zone 'Asia/Kolkata')::date - $2::int
		order by a.day`, patientID, days)
	if err != nil {
		return p, err
	}
	p.Days, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (Day, error) {
		var d Day
		err := r.Scan(&d.Day, &d.Trials, &d.Sessions, &d.Accuracy, &d.RTMedianMs, &d.Omissions, &d.Commissions, &d.Minutes, &d.Complete)
		return d, err
	})
	if err != nil {
		return p, err
	}
	rows, err = tx.Query(ctx, `
		select (recorded_at at time zone 'Asia/Kolkata')::date::text as day, module_id,
		       max(level)::int, (array_agg(level order by recorded_at desc))[1]::int,
		       avg(correct::int)::float8,
		       (percentile_cont(0.5) within group (order by rt_ms) filter (where correct and rt_ms >= 150))::float8,
		       count(*)::int
		from trials
		where patient_id = $1 and not practice
		  and recorded_at > now() - make_interval(days => $2::int)
		group by 1, 2 order by 1, 2`, patientID, days)
	if err != nil {
		return p, err
	}
	p.Modules, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (ModulePoint, error) {
		var m ModulePoint
		err := r.Scan(&m.Day, &m.ModuleID, &m.LevelMax, &m.LevelEnd, &m.Accuracy, &m.RTMedianMs, &m.Trials)
		return m, err
	})
	return p, err
}

type Override struct {
	Level     *int     `json:"level"`
	Locked    bool     `json:"locked"`
	Floor     *int     `json:"floor"`
	Ceiling   *int     `json:"ceiling"`
	GoalScale *float64 `json:"goal_scale"`
	Reason    string   `json:"reason"`
}

func (o Override) Validate() string {
	in := func(v *int) bool { return v == nil || (*v >= 1 && *v <= 50) }
	switch {
	case !in(o.Level) || !in(o.Floor) || !in(o.Ceiling):
		return "levels must be between 1 and 50"
	case o.Floor != nil && o.Ceiling != nil && *o.Floor > *o.Ceiling:
		return "floor must not exceed ceiling"
	case o.GoalScale != nil && (*o.GoalScale < 0.5 || *o.GoalScale > 2.0):
		return "goal_scale must be between 0.5 and 2.0"
	case o.Locked && o.Level == nil:
		return "a locked override needs a level"
	case len(o.Reason) < 3:
		return "a reason is required (shown in the audit trail)"
	}
	return ""
}

func PutOverride(ctx context.Context, tx pgx.Tx, clinicID, patientID, moduleID, actor string, o Override) error {
	tag, err := tx.Exec(ctx, `insert into module_overrides (patient_id, module_id, clinic_id, level, locked, floor, ceiling, goal_scale, reason, set_by)
		select $1, $2, p.clinic_id, $4, $5, $6, $7, $8, $9, $10 from patients p where p.id = $1 and p.clinic_id = $3
		on conflict (patient_id, module_id) do update set level = excluded.level, locked = excluded.locked,
		  floor = excluded.floor, ceiling = excluded.ceiling, goal_scale = excluded.goal_scale,
		  reason = excluded.reason, set_by = excluded.set_by, set_at = now()`,
		patientID, moduleID, clinicID, o.Level, o.Locked, o.Floor, o.Ceiling, o.GoalScale, o.Reason, actor)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// Overrides for the signed-in patient's device (synced into the app's Store).
func OverridesFor(ctx context.Context, tx pgx.Tx, patientID string) (map[string]Override, error) {
	rows, err := tx.Query(ctx, `select module_id, level, locked, floor, ceiling, goal_scale::float8, reason
		from module_overrides where patient_id = $1`, patientID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]Override{}
	for rows.Next() {
		var id string
		var o Override
		if err := rows.Scan(&id, &o.Level, &o.Locked, &o.Floor, &o.Ceiling, &o.GoalScale, &o.Reason); err != nil {
			return nil, err
		}
		out[id] = o
	}
	return out, rows.Err()
}

// Audit appends to the audit trail (same transaction as the action).
func Audit(ctx context.Context, tx pgx.Tx, actorID, role, clinicID, action, entity, entityID string) error {
	var clinic any
	if clinicID != "" {
		clinic = clinicID
	}
	// The owner has no clinic of their own: an owner's look at a patient record is
	// filed under the patient's clinic, so that clinic's administrators see it in
	// their audit trail and in "Owner access" (GAP G-102).
	_, err := tx.Exec(ctx, `insert into audit_log (actor_id, actor_role, clinic_id, action, entity, entity_id)
		values ($1, $2, coalesce($3::uuid, case when $5 like 'patient%' and $6 ~ '^[0-9a-f-]{36}$'
		        then (select p.clinic_id from patients p where p.id = $6::uuid) end), $4, $5, $6)`,
		actorID, role, clinic, action, entity, entityID)
	return err
}

// mustSee returns ErrNotFound unless the caller can see the patient under RLS, so
// a list for another clinic's patient is a 404, not an empty list.
func mustSee(ctx context.Context, tx pgx.Tx, patientID string) error {
	var ok bool
	if err := tx.QueryRow(ctx, `select exists (select 1 from patients where id = $1)`, patientID).Scan(&ok); err != nil {
		return err
	}
	if !ok {
		return ErrNotFound
	}
	return nil
}
