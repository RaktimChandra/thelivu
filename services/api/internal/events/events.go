// Package events ingests non-trial app events (contract:
// contracts/schemas/app-event.schema.json): block results and adaptation
// decisions, strategy answers, daily-life transfer logs, hints, readiness checks,
// break offers. Ingestion is idempotent on event_id, like trials.
package events

import (
	"github.com/RaktimChandra/thelivu/services/api/internal/appver"

	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"time"

	"github.com/jackc/pgx/v5"
)

const (
	MaxBatch    = 500
	MaxDataSize = 16 * 1024
)

var (
	uuidRe   = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[1-8][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
	moduleRe = regexp.MustCompile(`^(d[1-7]|x)_[a-z0-9_]{2,40}$`)
	Types    = map[string]bool{"block": true, "strategy_response": true, "transfer_log": true, "hint": true,
		"readiness": true, "break_offer": true, "session": true}
	strategyAnswers = map[string]bool{"helped": true, "little": true, "not_really": true, "other": true}
	transferRatings = map[string]bool{"easy": true, "ok": true, "hard": true}
	decisions       = map[string]bool{"up": true, "down": true, "stay": true, "locked": true}
)

type Event struct {
	EventID    string          `json:"event_id"`
	SessionID  string          `json:"session_id"`
	Type       string          `json:"type"`
	Data       json.RawMessage `json:"data"`
	RecordedAt string          `json:"recorded_at"`
	// ClockSkewS: seconds added to RecordedAt because the phone's clock was wrong
	// (set by the API from the upload's clock header; never read from the body).
	ClockSkewS    *int   `json:"-"`
	SchemaVersion string `json:"schema_version"`
}

type Batch struct {
	Events []Event `json:"events"`
}

// ModuleID returns data.module_id when present and well formed.
func (e *Event) ModuleID() string {
	var d struct {
		ModuleID string `json:"module_id"`
	}
	_ = json.Unmarshal(e.Data, &d)
	if moduleRe.MatchString(d.ModuleID) {
		return d.ModuleID
	}
	return ""
}

// Validate checks one event; it returns a human-readable problem or "".
func (e *Event) Validate(now time.Time) string {
	switch {
	case !uuidRe.MatchString(e.EventID):
		return "event_id must be a UUID"
	case e.SessionID != "" && !uuidRe.MatchString(e.SessionID):
		return "session_id must be a UUID or empty"
	case !Types[e.Type]:
		return "unknown event type"
	case e.SchemaVersion == "" || e.SchemaVersion[0] != '1':
		return "unsupported schema_version"
	case len(e.Data) == 0 || len(e.Data) > MaxDataSize:
		return "data missing or too large"
	}
	var data map[string]any
	if err := json.Unmarshal(e.Data, &data); err != nil {
		return "data must be a JSON object"
	}
	at, err := time.Parse(time.RFC3339, e.RecordedAt)
	if err != nil {
		return "recorded_at must be RFC 3339"
	}
	if at.After(now.Add(10*time.Minute)) || at.Before(now.AddDate(-1, 0, 0)) {
		return "recorded_at outside the accepted window"
	}
	str := func(k string) string { s, _ := data[k].(string); return s }
	switch e.Type {
	case "block":
		if e.ModuleID() == "" || !decisions[str("decision")] {
			return "block needs module_id and a decision"
		}
		if a, ok := data["accuracy"].(float64); !ok || a < 0 || a > 1 {
			return "block accuracy must be between 0 and 1"
		}
	case "strategy_response":
		if e.ModuleID() == "" || !strategyAnswers[str("answer")] {
			return "strategy_response needs module_id and a known answer"
		}
	case "transfer_log":
		if e.ModuleID() == "" || !transferRatings[str("rating")] {
			return "transfer_log needs module_id and a rating"
		}
	}
	return ""
}

func (b *Batch) Validate(now time.Time) map[int]string {
	out := map[int]string{}
	for i := range b.Events {
		if p := b.Events[i].Validate(now); p != "" {
			out[i] = p
		}
	}
	return out
}

// Insert stores the batch for one patient inside an RLS-scoped transaction and
// returns how many rows were new (duplicates are ignored).
func Insert(ctx context.Context, tx pgx.Tx, clinicID, patientID string, b *Batch) (int64, error) {
	batch := &pgx.Batch{}
	for _, e := range b.Events {
		var sess, mod any
		if e.SessionID != "" {
			sess = e.SessionID
		}
		if m := e.ModuleID(); m != "" {
			mod = m
		}
		batch.Queue(`insert into app_events (event_id, clinic_id, patient_id, session_id, type, module_id, data, recorded_at, schema_version, clock_skew_s)
			values ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10) on conflict (event_id) do nothing`,
			e.EventID, clinicID, patientID, sess, e.Type, mod, []byte(e.Data), e.RecordedAt, e.SchemaVersion, e.ClockSkewS)
	}
	res := tx.SendBatch(ctx, batch)
	defer res.Close()
	var n int64
	for range b.Events {
		tag, err := res.Exec()
		if err != nil {
			return n, fmt.Errorf("insert event: %w", err)
		}
		n += tag.RowsAffected()
	}
	return n, nil
}

// ShiftClock corrects every row's recorded_at by d (server time minus phone time).
func (b *Batch) ShiftClock(d time.Duration) {
	sec := int(d.Seconds())
	for i := range b.Events {
		b.Events[i].RecordedAt = appver.Shift(b.Events[i].RecordedAt, d)
		b.Events[i].ClockSkewS = &sec
	}
}
