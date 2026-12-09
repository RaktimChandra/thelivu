package patients

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// ErrNotWithdrawn: only a withdrawn patient can be erased, so the patient's care
// stops first and the clinic has recorded the withdrawal.
var ErrNotWithdrawn = errors.New("patient must be withdrawn before erasure")

// ErasedName replaces the name of an erased patient.
const ErasedName = "Erased participant"

type EraseIn struct {
	Mode   string `json:"mode"`   // identifiers | all
	Reason string `json:"reason"` // why (request from the patient, retention period ended, ...)
}

func (e EraseIn) Validate() string {
	if e.Mode != "identifiers" && e.Mode != "all" {
		return "mode is identifiers or all"
	}
	if n := len(strings.TrimSpace(e.Reason)); n < 5 || n > 300 {
		return "give a reason of 5 to 300 characters"
	}
	return ""
}

// Erased reports what an erasure removed.
type Erased struct {
	Mode      string    `json:"mode"`
	At        time.Time `json:"erased_at"`
	Trials    int64     `json:"trials_deleted"`
	Events    int64     `json:"events_deleted"`
	Sessions  int64     `json:"sessions_deleted"`
	Alerts    int64     `json:"alerts_deleted"`
	Overrides int64     `json:"overrides_deleted"`
}

// Erase removes what names the person (always) and, in mode "all", their training
// data. Consent and acceptance records and the audit log are kept as evidence.
// RLS limits the deletes to the clinic admin and the owner (migration 0007).
func Erase(ctx context.Context, tx pgx.Tx, patientID, mode string) (Erased, error) {
	var status string
	if err := tx.QueryRow(ctx, `select status from patients where id = $1 for update`, patientID).Scan(&status); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Erased{}, ErrNotFound
		}
		return Erased{}, err
	}
	if status != "withdrawn" {
		return Erased{}, ErrNotWithdrawn
	}
	out := Erased{Mode: mode}
	// Free text a patient or clinician might have typed is removed in both modes.
	if _, err := tx.Exec(ctx, `update alerts set context = '' where patient_id = $1`, patientID); err != nil {
		return out, err
	}
	if mode == "all" {
		for _, d := range []struct {
			table string
			n     *int64
		}{{"trials", &out.Trials}, {"app_events", &out.Events}, {"sessions", &out.Sessions}, {"alerts", &out.Alerts}, {"module_overrides", &out.Overrides}, {"patient_days", new(int64)}} {
			tag, err := tx.Exec(ctx, `delete from `+d.table+` where patient_id = $1`, patientID)
			if err != nil {
				return out, err
			}
			*d.n = tag.RowsAffected()
		}
	}
	err := tx.QueryRow(ctx, `update patients set display_name = $2, birth_year = null, sex = null, pin_hash = '!erased',
		failed_logins = 0, locked_until = null, clinician_id = null, tokens_valid_after = now(),
		status = 'erased', erased_at = now(), erase_mode = $3
		where id = $1 returning erased_at`, patientID, ErasedName, mode).Scan(&out.At)
	return out, err
}

// WithdrawnBefore lists withdrawn (not yet erased) patients whose status changed
// before the cutoff, for the retention job.
func WithdrawnBefore(ctx context.Context, tx pgx.Tx, cutoff time.Time) ([]string, error) {
	rows, err := tx.Query(ctx, `select id from patients where status = 'withdrawn' and status_changed_at < $1 order by status_changed_at`, cutoff)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}

// AuditErasure records the erasure under the patient's clinic, so the clinic admin
// sees it in their audit trail even when the owner did it.
func AuditErasure(ctx context.Context, tx pgx.Tx, actorID, role, patientID, reason string, e Erased) error {
	_, err := tx.Exec(ctx, `insert into audit_log (actor_id, actor_role, clinic_id, action, entity, entity_id, detail)
		select $1, $2, p.clinic_id, 'erase:' || $4, 'patient', p.id::text,
		       jsonb_build_object('reason', $5::text, 'trials', $6::bigint, 'events', $7::bigint, 'sessions', $8::bigint, 'alerts', $9::bigint)
		from patients p where p.id = $3`, actorID, role, patientID, e.Mode, reason, e.Trials, e.Events, e.Sessions, e.Alerts)
	return err
}
