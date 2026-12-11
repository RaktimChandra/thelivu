package patients

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// ExportPatient returns everything held about one patient, for a data-principal
// access request (DPDP Act 2023 s.11) or for the clinic's own records. It is built
// in SQL so that every column of every row is included as stored, except secrets
// (PIN hash) and sign-in counters. Row-level security limits it to the caller's
// clinic; an unknown or foreign patient returns ErrNotFound.
func ExportPatient(ctx context.Context, tx pgx.Tx, patientID string) (json.RawMessage, error) {
	var out []byte
	err := tx.QueryRow(ctx, `
	select json_build_object(
	  'exported_at', now(),
	  'patient', (select row_to_json(p) from (
	      select id, thelivu_id, display_name, birth_year, sex, language,
		             case when app_may_see_arm() then study_arm end as study_arm, status, created_at, erased_at, erase_mode,
		             minor_at_enrolment, guardian_name, guardian_relation
	      from patients where id = $1) p),
	  'consents', coalesce((select json_agg(c order by c.recorded_at) from (
	      select purpose, granted, version, given_by, representative, witness, method, recorded_at from consents where patient_id = $1) c), '[]'),
	  'notices_acknowledged', coalesce((select json_agg(l order by l.accepted_at) from (
	      select kind, version, language, choices, accepted_at from legal_acceptances where party = 'patient' and party_id = $1) l), '[]'),
	  'sessions', coalesce((select json_agg(s order by s.started_at) from (
	      select id, started_at, ended_at, minutes, games, complete, focus_domain from sessions where patient_id = $1) s), '[]'),
	  'trials', coalesce((select json_agg(t order by t.recorded_at) from (
	      select event_id, session_id, module_id, module_version, theme_id, level, idx, practice, outcome, correct,
	             rt_ms, t_onset_ms, soft_goal_ms, stair_success, scored, n, n_correct, stimulus, response, recorded_at
	      from trials where patient_id = $1) t), '[]'),
	  'events', coalesce((select json_agg(e order by e.recorded_at) from (
	      select event_id, session_id, type, module_id, data, recorded_at from app_events where patient_id = $1) e), '[]'),
	  'difficulty_overrides', coalesce((select json_agg(o) from (
	      select module_id, level, locked, floor, ceiling, goal_scale, reason, set_at from module_overrides where patient_id = $1) o), '[]'),
	  'alerts', coalesce((select json_agg(a order by a.created_at) from (
	      select kind, context, created_at, acknowledged_at, ack_note from alerts where patient_id = $1) a), '[]')
	)::text
	where exists (select 1 from patients where id = $1)`, patientID).Scan(&out)
	if err == pgx.ErrNoRows {
		return nil, ErrNotFound
	}
	return out, err
}

// AuditEntry is one row of the audit trail as shown to a clinic or platform admin.
type AuditEntry struct {
	At        time.Time `json:"at"`
	ActorID   string    `json:"actor_id"`
	ActorName *string   `json:"actor_name"`
	ActorRole string    `json:"actor_role"`
	Action    string    `json:"action"`
	Entity    string    `json:"entity"`
	EntityID  string    `json:"entity_id"`
	IP        *string   `json:"ip"`         // where the request came from (migration 0021); null for jobs and older entries
	UserAgent *string   `json:"user_agent"` // the browser or app
	RequestID *string   `json:"request_id"` // matches the API's log line
}

// AuditFilter narrows the audit trail (GAP G-067). Q matches the person's name,
// the action, the record type or the record's ID; From and To are India dates.
type AuditFilter struct {
	Before   *time.Time
	From, To *time.Time
	Q        string
	Limit    int
}

// AuditTrail lists entries newest first. RLS: a clinic admin sees their clinic's
// rows; the owner sees all.
func AuditTrail(ctx context.Context, tx pgx.Tx, f AuditFilter) ([]AuditEntry, error) {
	q := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(strings.TrimSpace(f.Q))
	rows, err := tx.Query(ctx, `
		select a.at, a.actor_id, coalesce(s.name, case when app_may_see_identity() then p.display_name else 'Patient ' || patient_pseudonym(p.id) end), a.actor_role, a.action, a.entity, a.entity_id, a.ip, a.user_agent, a.request_id
		from audit_log a
		left join staff s on s.id::text = a.actor_id
		left join patients p on p.id::text = a.actor_id
		where ($1::timestamptz is null or a.at < $1)
		  and ($3::date is null or a.at >= ($3::date::timestamp at time zone 'Asia/Kolkata'))
		  and ($4::date is null or a.at < (($4::date + 1)::timestamp at time zone 'Asia/Kolkata'))
		  and ($5 = '' or s.name ilike '%' || $5 || '%' escape '\' or a.action ilike '%' || $5 || '%' escape '\'
		       or a.entity ilike '%' || $5 || '%' escape '\' or a.entity_id ilike '%' || $5 || '%' escape '\'
		       or a.ip = $5 or a.request_id = $5)
		order by a.at desc, a.id desc limit $2`, f.Before, f.Limit, f.From, f.To, q)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (AuditEntry, error) {
		var e AuditEntry
		err := r.Scan(&e.At, &e.ActorID, &e.ActorName, &e.ActorRole, &e.Action, &e.Entity, &e.EntityID, &e.IP, &e.UserAgent, &e.RequestID)
		return e, err
	})
}
