package patients

import (
	"context"
	"encoding/json"
	"time"

	"github.com/jackc/pgx/v5"
)

// Research export (platform admin only). Rows leave the clinic boundary only for
// patients whose most recent consent for the purpose is "granted", and only under
// a stable random pseudonym: no name, date of birth, Thelivu ID, PIN or clinic
// identity. Free-text fields the patient typed ("own ideas") are dropped, because
// free text can identify a person. The legal basis and data-sharing agreement are
// the operator's responsibility (docs/security/DATA-PROTECTION.md).

type ResearchTrial struct {
	Pseudonym  string          `json:"pseudonym"`
	ModuleID   string          `json:"module_id"`
	Level      int             `json:"level"`
	Practice   bool            `json:"practice"`
	Outcome    string          `json:"outcome"`
	Correct    bool            `json:"correct"`
	Scored     bool            `json:"scored"`
	RTms       *int            `json:"rt_ms"`
	SoftGoalMs *int            `json:"soft_goal_ms"`  // the time goal in force (calibration pilot, R7)
	Quick      bool            `json:"stair_success"` // correct within the time goal
	Stimulus   json.RawMessage `json:"stimulus"`
	Response   json.RawMessage `json:"response"`
	DayOffset  int             `json:"day_offset"`
	StudyArm   string          `json:"study_arm"`
}

var ResearchPurposes = map[string]bool{"research": true, "model_training": true, "product_improvement": true}

// ExportTrials returns de-identified trials recorded since `since`. Time is given
// as days since the patient's first trial, not calendar dates.
//
// A page holds whole patients, in pseudonym order, starting after the pseudonym
// `after` ("" = from the start), and stops at the first patient that brings it to
// `limit` rows or more (so a page can run past the limit by one patient's rows).
// `next` is that patient's pseudonym when more patients follow, "" when the export
// is complete. Whole patients keep per-patient summaries (the REDCap weekly rows,
// the disclosure check) right, and nothing is ever cut off silently: before
// December 2026 the export stopped mid-patient at the limit and said nothing.
func ExportTrials(ctx context.Context, tx pgx.Tx, purpose string, since time.Time, limit int, after string) (out []ResearchTrial, next string, err error) {
	if _, err := tx.Exec(ctx, `
		insert into research_pseudonyms (patient_id)
		select p.id from patients p
		where not exists (select 1 from research_pseudonyms r where r.patient_id = p.id)`); err != nil {
		return nil, "", err
	}
	// Consenting patients first, in pseudonym order, then each one's trials in the
	// window through the (patient_id, recorded_at) index, stopping at the limit.
	// One join over all trials let row-level security's estimates choose nested
	// sequential scans: 46 seconds for one day at 10,000 patients (simulation).
	prow, err := tx.Query(ctx, `
		with consented as materialized (
		  select distinct on (patient_id) patient_id, granted
		  from consents where purpose = $1 order by patient_id, recorded_at desc)
		select c.patient_id, r.pseudonym, coalesce(p.study_arm, '')
		from consented c join research_pseudonyms r on r.patient_id = c.patient_id join patients p on p.id = c.patient_id
		where c.granted and r.pseudonym > $2 order by r.pseudonym`, purpose, after)
	if err != nil {
		return nil, "", err
	}
	type pt struct{ id, pseudonym, arm string }
	pts, err := pgx.CollectRows(prow, func(r pgx.CollectableRow) (pt, error) {
		var x pt
		return x, r.Scan(&x.id, &x.pseudonym, &x.arm)
	})
	if err != nil {
		return nil, "", err
	}
	for i, p := range pts {
		rows, err := tx.Query(ctx, `
			select t.module_id, t.level, t.practice, t.outcome, t.correct, t.scored, t.rt_ms, t.soft_goal_ms, t.stair_success,
			       t.stimulus, t.response - 'own_idea',
			       (t.recorded_at::date - (select min(t1.recorded_at) from trials t1 where t1.patient_id = $1)::date)::int
			from trials t where t.patient_id = $1 and t.recorded_at >= $2 order by t.recorded_at`, p.id, since)
		if err != nil {
			return nil, "", err
		}
		got, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (ResearchTrial, error) {
			x := ResearchTrial{Pseudonym: p.pseudonym, StudyArm: p.arm}
			err := r.Scan(&x.ModuleID, &x.Level, &x.Practice, &x.Outcome, &x.Correct, &x.Scored, &x.RTms,
				&x.SoftGoalMs, &x.Quick, &x.Stimulus, &x.Response, &x.DayOffset)
			return x, err
		})
		if err != nil {
			return nil, "", err
		}
		out = append(out, got...)
		if len(out) >= limit && i < len(pts)-1 {
			return out, p.pseudonym, nil
		}
	}
	return out, "", nil
}
