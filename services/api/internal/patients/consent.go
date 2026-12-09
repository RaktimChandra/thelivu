package patients

import (
	"context"
	"regexp"
	"strings"

	"github.com/jackc/pgx/v5"
)

// Consent is append-only: every grant or withdrawal is a new row, and the latest
// row per purpose is the one in force. "care" covers use of the data by the
// patient's own clinic; the other purposes decide whether de-identified rows may
// leave the clinic (ExportTrials).

var ConsentPurposes = map[string]bool{"care": true, "research": true, "product_improvement": true, "model_training": true}

var consentVersion = regexp.MustCompile(`^[A-Za-z0-9._-]{1,32}$`)

type ConsentIn struct {
	Purpose        string `json:"purpose"`
	Granted        *bool  `json:"granted"`
	Version        string `json:"version"`        // version of the consent form the patient read, e.g. "SCARF-ICF-v2"
	GivenBy        string `json:"given_by"`       // participant (default) or representative (ICMR: LAR / nominated representative)
	Representative string `json:"representative"` // name and relationship, when given by a representative
	Witness        string `json:"witness"`        // impartial witness, when the person cannot read
}

func (c ConsentIn) Validate() string {
	switch {
	case !ConsentPurposes[c.Purpose]:
		return "purpose must be care, research, product_improvement or model_training"
	case c.Granted == nil:
		return "granted is required (true or false)"
	case !consentVersion.MatchString(c.Version):
		return "version is the consent form version: 1-32 letters, digits, '.', '_' or '-'"
	case c.GivenBy != "" && c.GivenBy != "participant" && c.GivenBy != "representative":
		return "given_by is participant or representative"
	case c.GivenBy == "representative" && len(strings.TrimSpace(c.Representative)) < 3:
		return "name the representative and their relationship to the patient"
	case len(c.Representative) > 120 || len(c.Witness) > 120:
		return "representative and witness are at most 120 characters"
	}
	return ""
}

type Consent struct {
	Purpose        string  `json:"purpose"`
	Granted        bool    `json:"granted"`
	Version        string  `json:"version"`
	RecordedBy     *string `json:"recorded_by"`
	RecordedAt     string  `json:"recorded_at"`
	GivenBy        string  `json:"given_by"`
	Representative *string `json:"representative"`
	Witness        *string `json:"witness"`
	Method         string  `json:"method"` // portal (from the signed form) or app (the patient's own choice)
}

func RecordConsent(ctx context.Context, tx pgx.Tx, clinicID, patientID, actor string, c ConsentIn) error {
	givenBy := c.GivenBy
	if givenBy == "" {
		givenBy = "participant"
	}
	tag, err := tx.Exec(ctx, `insert into consents (clinic_id, patient_id, purpose, granted, version, recorded_by, given_by, representative, witness, method)
		select p.clinic_id, p.id, $3, $4, $5, $6::uuid, $7, nullif($8, ''), nullif($9, ''), 'portal' from patients p where p.id = $1 and p.clinic_id = $2`,
		patientID, clinicID, c.Purpose, *c.Granted, c.Version, actor, givenBy, strings.TrimSpace(c.Representative), strings.TrimSpace(c.Witness))
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// ConsentHistory returns every consent row for the patient, newest first; the
// first row seen for each purpose is the one in force.
func ConsentHistory(ctx context.Context, tx pgx.Tx, patientID string) ([]Consent, error) {
	if err := mustSee(ctx, tx, patientID); err != nil {
		return nil, err
	}
	rows, err := tx.Query(ctx, `select purpose, granted, version, recorded_by::text,
		to_char(recorded_at at time zone 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS"Z"'), given_by, representative, witness, method
		from consents where patient_id = $1 order by recorded_at desc, id desc limit 200`, patientID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Consent, error) {
		var c Consent
		err := r.Scan(&c.Purpose, &c.Granted, &c.Version, &c.RecordedBy, &c.RecordedAt, &c.GivenBy, &c.Representative, &c.Witness, &c.Method)
		return c, err
	})
}
