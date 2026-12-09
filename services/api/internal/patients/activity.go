package patients

import (
	"context"
	"encoding/json"
	"time"

	"github.com/jackc/pgx/v5"
)

// ActivityItem is one entry of a patient's timeline for the care team and the owner.
type ActivityItem struct {
	At     time.Time       `json:"at"`
	Kind   string          `json:"kind"` // session | block | strategy_response | transfer_log | readiness | break_offer | hint | alert | consent | override | staff_action | legal
	Module *string         `json:"module_id"`
	Detail json.RawMessage `json:"detail"`
}

// Activity merges what happened for one patient over the last `days` days, newest
// first: training sessions and game blocks, strategy and everyday-practice answers,
// comfort checks, "not feeling well" presses, consent changes, difficulty overrides
// and, for admins, staff actions on the patient (RLS hides the audit from clinicians).
func Activity(ctx context.Context, tx pgx.Tx, patientID string, days, limit int) ([]ActivityItem, error) {
	var ok bool
	if err := tx.QueryRow(ctx, `select exists (select 1 from patients where id = $1)`, patientID).Scan(&ok); err != nil {
		return nil, err
	}
	if !ok {
		return nil, ErrNotFound
	}
	rows, err := tx.Query(ctx, `
	with since as (select now() - make_interval(days => $2) t)
	select at, kind, module_id, detail from (
	  select s.started_at at, 'session' kind, null::text module_id,
	         jsonb_build_object('minutes', s.minutes, 'games', s.games, 'complete', s.complete, 'focus_domain', s.focus_domain, 'ended_at', s.ended_at) detail
	  from sessions s, since where s.patient_id = $1 and s.started_at > since.t
	  union all
	  select e.recorded_at, e.type, e.module_id,
	         jsonb_strip_nulls(jsonb_build_object('decision', e.data->'decision', 'accuracy', e.data->'accuracy', 'level_start', e.data->'level_start',
	           'level_end', e.data->'level_end', 'answer', e.data->'answer', 'rating', e.data->'rating', 'text_scale', e.data->'text_scale',
	           'motor_factor', e.data->'motor_factor', 'accepted', e.data->'accepted'))
	  from app_events e, since where e.patient_id = $1 and e.recorded_at > since.t and e.type <> 'session'
	  union all
	  select a.created_at, 'alert', null, jsonb_build_object('alert', a.kind, 'context', a.context, 'acknowledged_at', a.acknowledged_at)
	  from alerts a, since where a.patient_id = $1 and a.created_at > since.t
	  union all
	  select c.recorded_at, 'consent', null, jsonb_build_object('purpose', c.purpose, 'granted', c.granted, 'version', c.version, 'method', c.method, 'given_by', c.given_by)
	  from consents c, since where c.patient_id = $1 and c.recorded_at > since.t
	  union all
	  select o.set_at, 'override', o.module_id, jsonb_build_object('level', o.level, 'locked', o.locked, 'floor', o.floor, 'ceiling', o.ceiling, 'reason', o.reason)
	  from module_overrides o, since where o.patient_id = $1 and o.set_at > since.t
	  union all
	  select l.accepted_at, 'legal', null, jsonb_build_object('document', l.kind, 'version', l.version, 'choices', l.choices)
	  from legal_acceptances l, since where l.party = 'patient' and l.party_id = $1 and l.accepted_at > since.t
	  union all
	  select g.at, 'staff_action', null, jsonb_build_object('action', g.action, 'by', coalesce(st.name, g.actor_id), 'role', g.actor_role)
	  from audit_log g left join staff st on st.id::text = g.actor_id, since
	  where g.entity = 'patient' and g.entity_id = $1::text and g.at > since.t and g.action not in ('read', 'list')
	) x
	order by at desc
	limit $3`, patientID, days, limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (ActivityItem, error) {
		var a ActivityItem
		err := r.Scan(&a.At, &a.Kind, &a.Module, &a.Detail)
		return a, err
	})
}
