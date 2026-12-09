package patients

import (
	"context"
	"encoding/json"

	"github.com/jackc/pgx/v5"
)

// The client asks to track three outcomes separately (THL-DES-001 C12, ADR-0009):
// game performance, strategy use, and daily-life transfer. Readiness and support
// signals (hints, break offers) are reported beside them, never mixed in.

type ModuleGame struct {
	ModuleID      string    `json:"module_id"`
	Blocks        int       `json:"blocks"`
	Level         int       `json:"level"`
	NextLevel     int       `json:"next_level"`
	LastDecision  string    `json:"last_decision"`
	LastReason    string    `json:"last_reason"`
	LastAccuracy  float64   `json:"last_accuracy"`
	RecentAcc     []float64 `json:"recent_accuracy"`
	FatigueBlocks int       `json:"fatigue_blocks"`
	LastAt        string    `json:"last_at"`
}

type ModuleStrategy struct {
	ModuleID  string         `json:"module_id"`
	Answers   map[string]int `json:"answers"`
	Responses int            `json:"responses"`
}

type ModuleTransfer struct {
	ModuleID string         `json:"module_id"`
	Logs     int            `json:"logs"`
	Ratings  map[string]int `json:"ratings"`
	LastAt   string         `json:"last_at"`
}

type Outcomes struct {
	PatientID   string           `json:"patient_id"`
	Game        []ModuleGame     `json:"game"`
	Strategy    []ModuleStrategy `json:"strategy"`
	Transfer    []ModuleTransfer `json:"transfer"`
	Readiness   json.RawMessage  `json:"readiness"`
	ReadinessAt *string          `json:"readiness_at"`
	Hints       int              `json:"hints"`
	BreakOffers int              `json:"break_offers"`
}

// GetOutcomes reads the three outcomes for one patient (RLS limits it to the
// caller's clinic or the platform admin).
func GetOutcomes(ctx context.Context, tx pgx.Tx, patientID string) (Outcomes, error) {
	o := Outcomes{PatientID: patientID, Game: []ModuleGame{}, Strategy: []ModuleStrategy{}, Transfer: []ModuleTransfer{}, Readiness: json.RawMessage("null")}
	var exists bool
	if err := tx.QueryRow(ctx, `select exists(select 1 from patients where id = $1)`, patientID).Scan(&exists); err != nil {
		return o, err
	}
	if !exists {
		return o, ErrNotFound
	}
	rows, err := tx.Query(ctx, `
		with b as (
		  select module_id, recorded_at, data,
		         row_number() over (partition by module_id order by recorded_at desc, received_at desc) as rn
		  from app_events where patient_id = $1 and type = 'block')
		select module_id, count(*)::int,
		       max(case when rn = 1 then (data->>'level')::int end),
		       max(case when rn = 1 then (data->>'next_level')::int end),
		       max(case when rn = 1 then data->>'decision' end),
		       max(case when rn = 1 then data->>'reason' end),
		       max(case when rn = 1 then (data->>'accuracy')::float8 end),
		       array_agg((data->>'accuracy')::float8 order by recorded_at) filter (where rn <= 8),
		       count(*) filter (where (data->>'fatigue')::boolean)::int,
		       to_char(max(recorded_at) at time zone 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS"Z"')
		from b group by module_id order by module_id`, patientID)
	if err != nil {
		return o, err
	}
	o.Game, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (ModuleGame, error) {
		var g ModuleGame
		var lvl, next *int
		var dec, reason *string
		var acc *float64
		err := r.Scan(&g.ModuleID, &g.Blocks, &lvl, &next, &dec, &reason, &acc, &g.RecentAcc, &g.FatigueBlocks, &g.LastAt)
		if lvl != nil {
			g.Level = *lvl
		}
		if next != nil {
			g.NextLevel = *next
		}
		if dec != nil {
			g.LastDecision = *dec
		}
		if reason != nil {
			g.LastReason = *reason
		}
		if acc != nil {
			g.LastAccuracy = *acc
		}
		return g, err
	})
	if err != nil {
		return o, err
	}
	rows, err = tx.Query(ctx, `
		select module_id, jsonb_object_agg(answer, n), sum(n)::int from (
		  select module_id, data->>'answer' as answer, count(*)::int as n
		  from app_events where patient_id = $1 and type = 'strategy_response' group by 1, 2) s
		group by module_id order by module_id`, patientID)
	if err != nil {
		return o, err
	}
	o.Strategy, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (ModuleStrategy, error) {
		var s ModuleStrategy
		err := r.Scan(&s.ModuleID, &s.Answers, &s.Responses)
		return s, err
	})
	if err != nil {
		return o, err
	}
	rows, err = tx.Query(ctx, `
		select module_id, sum(n)::int, jsonb_object_agg(rating, n), to_char(max(last_at) at time zone 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS"Z"') from (
		  select module_id, data->>'rating' as rating, count(*)::int as n, max(recorded_at) as last_at
		  from app_events where patient_id = $1 and type = 'transfer_log' group by 1, 2) s
		group by module_id order by module_id`, patientID)
	if err != nil {
		return o, err
	}
	o.Transfer, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (ModuleTransfer, error) {
		var t ModuleTransfer
		err := r.Scan(&t.ModuleID, &t.Logs, &t.Ratings, &t.LastAt)
		return t, err
	})
	if err != nil {
		return o, err
	}
	err = tx.QueryRow(ctx, `select data, to_char(recorded_at at time zone 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS"Z"') from app_events where patient_id = $1 and type = 'readiness'
		order by recorded_at desc limit 1`, patientID).Scan(&o.Readiness, &o.ReadinessAt)
	if err != nil && err != pgx.ErrNoRows {
		return o, err
	}
	err = tx.QueryRow(ctx, `select count(*) filter (where type = 'hint')::int, count(*) filter (where type = 'break_offer')::int
		from app_events where patient_id = $1`, patientID).Scan(&o.Hints, &o.BreakOffers)
	return o, err
}
