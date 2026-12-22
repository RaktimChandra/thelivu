// Package legal manages versioned legal documents (patient notice, clinic agreement,
// data processing agreement, staff terms, study consent template) and the record of
// who accepted which version. Drafting and publishing is for the platform owner; the
// portal makes clinics and staff accept the current versions before they work, and
// the app shows patients the notice in their language with their optional choices.
package legal

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

//go:embed templates/*.md
var templateFS embed.FS

var (
	ErrNotFound   = errors.New("not found")
	ErrNotDraft   = errors.New("only drafts can be edited")
	ErrPlaceholds = errors.New("the document still has placeholders to fill in")
)

var Kinds = map[string]string{
	"patient_notice":            "Patient privacy notice",
	"clinic_agreement":          "Clinic subscription agreement",
	"data_processing_agreement": "Data processing agreement",
	"staff_terms":               "Terms for staff",
	"study_consent":             "Study information sheet and consent form (template)",
}

var versionRe = regexp.MustCompile(`^[A-Za-z0-9._-]{1,32}$`)
var placeholderRe = regexp.MustCompile(`\{\{[A-Z_]+\}\}`)

type Template struct {
	Kind     string `json:"kind"`
	Language string `json:"language"`
	Title    string `json:"title"`
	Body     string `json:"body"`
}

// Templates are the drafts shipped with Thelivu, to start a document from.
func Templates() ([]Template, error) {
	entries, err := templateFS.ReadDir("templates")
	if err != nil {
		return nil, err
	}
	var out []Template
	for _, e := range entries {
		name := strings.TrimSuffix(e.Name(), ".md")
		dot := strings.LastIndex(name, ".")
		if dot < 0 {
			continue
		}
		b, err := templateFS.ReadFile("templates/" + e.Name())
		if err != nil {
			return nil, err
		}
		body := string(b)
		title := Kinds[name[:dot]]
		if line, _, ok := strings.Cut(body, "\n"); ok && strings.HasPrefix(line, "# ") {
			title = strings.TrimPrefix(line, "# ")
		}
		out = append(out, Template{Kind: name[:dot], Language: name[dot+1:], Title: title, Body: body})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Kind+out[i].Language < out[j].Kind+out[j].Language })
	return out, nil
}

// Placeholders lists the {{NAME}} markers still to be filled in.
// automatic blanks are filled by Thelivu, not by the owner: the version and date at
// publishing, and the patient's own clinic each time the notice is shown (one notice
// serves every clinic).
var automatic = map[string]bool{"{{VERSION}}": true, "{{DATE}}": true, "{{CLINIC_NAME}}": true}

func Placeholders(body string) []string {
	seen := map[string]bool{}
	var out []string
	for _, m := range placeholderRe.FindAllString(body, -1) {
		if !seen[m] && !automatic[m] {
			seen[m] = true
			out = append(out, m)
		}
	}
	return out
}

type Document struct {
	ID          string     `json:"id"`
	Kind        string     `json:"kind"`
	Language    string     `json:"language"`
	Version     string     `json:"version"`
	Title       string     `json:"title"`
	Body        string     `json:"body,omitempty"`
	Status      string     `json:"status"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	PublishedAt *time.Time `json:"published_at"`
}

type DocumentIn struct {
	Kind     string `json:"kind"`
	Language string `json:"language"`
	Version  string `json:"version"`
	Title    string `json:"title"`
	Body     string `json:"body"`
}

func (d DocumentIn) Validate() string {
	switch {
	case Kinds[d.Kind] == "":
		return "kind is patient_notice, clinic_agreement, data_processing_agreement, staff_terms or study_consent"
	case d.Language != "en" && d.Language != "ta" && d.Language != "hi":
		return "language is en, ta or hi"
	case d.Kind != "patient_notice" && d.Language != "en":
		return "only the patient notice has Tamil and Hindi versions; agreements are in English"
	case !versionRe.MatchString(d.Version):
		return "version: 1-32 letters, digits, '.', '_' or '-' (e.g. 2026-12 or v1)"
	case len(strings.TrimSpace(d.Title)) < 3 || len(d.Title) > 200:
		return "title is 3 to 200 characters"
	case len(strings.TrimSpace(d.Body)) < 20 || len(d.Body) > 100000:
		return "body is 20 to 100,000 characters"
	}
	return ""
}

const docCols = `id, kind, language, version, title, body, status, created_at, updated_at, published_at`

func scanDoc(r pgx.Row, withBody bool) (Document, error) {
	var d Document
	err := r.Scan(&d.ID, &d.Kind, &d.Language, &d.Version, &d.Title, &d.Body, &d.Status, &d.CreatedAt, &d.UpdatedAt, &d.PublishedAt)
	if !withBody {
		d.Body = ""
	}
	return d, err
}

// List returns documents visible to the caller (RLS: everything for the platform
// owner, published ones for others), newest first, without bodies.
func List(ctx context.Context, tx pgx.Tx) ([]Document, error) {
	rows, err := tx.Query(ctx, `select `+docCols+` from legal_documents order by kind, language, created_at desc`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Document, error) { return scanDoc(r, false) })
}

func Get(ctx context.Context, tx pgx.Tx, id string) (Document, error) {
	d, err := scanDoc(tx.QueryRow(ctx, `select `+docCols+` from legal_documents where id = $1`, id), true)
	if errors.Is(err, pgx.ErrNoRows) {
		return d, ErrNotFound
	}
	return d, err
}

func Create(ctx context.Context, tx pgx.Tx, in DocumentIn, actor string) (string, error) {
	var id string
	err := tx.QueryRow(ctx, `insert into legal_documents (kind, language, version, title, body, created_by)
		values ($1, $2, $3, $4, $5, $6::uuid) returning id`, in.Kind, in.Language, in.Version, strings.TrimSpace(in.Title), in.Body, actor).Scan(&id)
	return id, err
}

func Update(ctx context.Context, tx pgx.Tx, id string, in DocumentIn) error {
	var status string
	if err := tx.QueryRow(ctx, `select status from legal_documents where id = $1`, id).Scan(&status); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		return err
	}
	if status != "draft" {
		return ErrNotDraft
	}
	_, err := tx.Exec(ctx, `update legal_documents set version = $2, title = $3, body = $4, updated_at = now() where id = $1`,
		id, in.Version, strings.TrimSpace(in.Title), in.Body)
	return err
}

// Publish makes a draft the current version of its kind and language (the previous
// one is retired). Placeholders must all be filled; {{VERSION}} and {{DATE}} are
// filled in here.
func Publish(ctx context.Context, tx pgx.Tx, id string, now time.Time) error {
	d, err := Get(ctx, tx, id)
	if err != nil {
		return err
	}
	if d.Status != "draft" {
		return ErrNotDraft
	}
	if len(Placeholders(d.Body)) > 0 {
		return fmt.Errorf("%w: %s", ErrPlaceholds, strings.Join(Placeholders(d.Body), ", "))
	}
	body := strings.ReplaceAll(strings.ReplaceAll(d.Body, "{{VERSION}}", d.Version), "{{DATE}}", now.Format("2 January 2006"))
	if _, err := tx.Exec(ctx, `update legal_documents set status = 'retired', updated_at = now()
		where kind = $1 and language = $2 and status = 'published'`, d.Kind, d.Language); err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `update legal_documents set status = 'published', body = $2, published_at = now(), updated_at = now() where id = $1`, id, body)
	return err
}

// Current returns the published document of a kind in the requested language, else
// English, else any published language (a notice in another language is better than
// none); nil when none is published.
func Current(ctx context.Context, tx pgx.Tx, kind, language string) (*Document, error) {
	d, err := scanDoc(tx.QueryRow(ctx, `select `+docCols+` from legal_documents
		where kind = $1 and status = 'published'
		order by (language = $2) desc, (language = 'en') desc, language limit 1`, kind, language), true)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &d, nil
}

type Pending struct {
	Document
	Party   string `json:"party"`    // staff (you) or clinic (on behalf of your clinic)
	CanSign bool   `json:"can_sign"` // a clinician cannot accept for the clinic
}

// PendingFor lists the published documents the staff member (and their clinic) has
// not accepted in their current version. Platform admins have none.
func PendingFor(ctx context.Context, tx pgx.Tx, role, userID, clinicID string) ([]Pending, error) {
	switch role {
	case "clinic_admin", "clinician", "clinic_viewer", "clinic_billing":
	default:
		return nil, nil
	}
	rows, err := tx.Query(ctx, `
		select `+docCols+`, case when d.kind = 'staff_terms' then 'staff' else 'clinic' end as party
		from legal_documents d
		where d.status = 'published' and d.language = 'en'
		  and d.kind in ('staff_terms', 'clinic_agreement', 'data_processing_agreement')
		  and not exists (
		    select 1 from legal_acceptances a
		    where a.document_id = d.id
		      and ((d.kind = 'staff_terms' and a.party = 'staff' and a.party_id = $1::uuid)
		        or (d.kind <> 'staff_terms' and a.party = 'clinic' and a.party_id = $2::uuid)))
		order by d.kind`, userID, clinicID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Pending, error) {
		var p Pending
		err := r.Scan(&p.ID, &p.Kind, &p.Language, &p.Version, &p.Title, &p.Body, &p.Status, &p.CreatedAt, &p.UpdatedAt, &p.PublishedAt, &p.Party)
		p.CanSign = p.Party == "staff" || role == "clinic_admin"
		return p, err
	})
}

// Accept records that the caller accepted a published document. RLS checks the party.
func Accept(ctx context.Context, tx pgx.Tx, d Document, party, partyID, clinicID, by string, choices map[string]bool) error {
	if d.Status != "published" {
		return ErrNotFound
	}
	if choices == nil {
		choices = map[string]bool{}
	}
	_, err := tx.Exec(ctx, `insert into legal_acceptances (document_id, kind, version, language, party, party_id, clinic_id, accepted_by, choices)
		values ($1, $2, $3, $4, $5, $6::uuid, $7::uuid, $8::uuid, $9)`,
		d.ID, d.Kind, d.Version, d.Language, party, partyID, clinicID, by, choices)
	return err
}

type Acceptance struct {
	Kind       string          `json:"kind"`
	Version    string          `json:"version"`
	Language   string          `json:"language"`
	Party      string          `json:"party"`
	PartyName  *string         `json:"party_name"`
	ClinicName *string         `json:"clinic_name"`
	AcceptedBy *string         `json:"accepted_by_name"`
	AcceptedAt time.Time       `json:"accepted_at"`
	Choices    map[string]bool `json:"choices"`
}

// Acceptances, newest first (RLS: platform all; clinic staff their clinic).
func Acceptances(ctx context.Context, tx pgx.Tx, limit int) ([]Acceptance, error) {
	rows, err := tx.Query(ctx, `
		select a.kind, a.version, a.language, a.party,
		       case a.party when 'patient' then p.thelivu_id when 'staff' then s.name else c.name end,
		       c.name, coalesce(s2.name, p2.thelivu_id), a.accepted_at, a.choices
		from legal_acceptances a
		left join patients p on a.party = 'patient' and p.id = a.party_id
		left join staff s on a.party = 'staff' and s.id = a.party_id
		left join clinics c on c.id = a.clinic_id
		left join staff s2 on s2.id = a.accepted_by
		left join patients p2 on p2.id = a.accepted_by
		order by a.accepted_at desc limit $1`, limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Acceptance, error) {
		var x Acceptance
		err := r.Scan(&x.Kind, &x.Version, &x.Language, &x.Party, &x.PartyName, &x.ClinicName, &x.AcceptedBy, &x.AcceptedAt, &x.Choices)
		return x, err
	})
}

// OptionalPurposes are the consent purposes a patient chooses in the app.
var OptionalPurposes = []string{"research", "product_improvement", "model_training"}

// PatientState is what the app needs: the current notice, whether this version was
// acknowledged, and the patient's current optional choices.
type PatientState struct {
	Notice       *Document       `json:"notice"`
	Acknowledged bool            `json:"acknowledged"`
	Choices      map[string]bool `json:"choices"`
}

func ForPatient(ctx context.Context, tx pgx.Tx, patientID, language string) (PatientState, error) {
	st := PatientState{Choices: map[string]bool{}}
	n, err := Current(ctx, tx, "patient_notice", language)
	if err != nil {
		return st, err
	}
	st.Notice = n
	if n != nil {
		var clinic string
		if err := tx.QueryRow(ctx, `select c.name from clinics c join patients p on p.clinic_id = c.id where p.id = $1`, patientID).Scan(&clinic); err != nil {
			return st, err
		}
		n.Body = strings.ReplaceAll(n.Body, "{{CLINIC_NAME}}", clinic)
		if err := tx.QueryRow(ctx, `select exists (select 1 from legal_acceptances where document_id = $1 and party = 'patient' and party_id = $2::uuid)`,
			n.ID, patientID).Scan(&st.Acknowledged); err != nil {
			return st, err
		}
	}
	rows, err := tx.Query(ctx, `select distinct on (purpose) purpose, granted from consents where patient_id = $1
		order by purpose, recorded_at desc, id desc`, patientID)
	if err != nil {
		return st, err
	}
	defer rows.Close()
	for rows.Next() {
		var p string
		var g bool
		if err := rows.Scan(&p, &g); err != nil {
			return st, err
		}
		st.Choices[p] = g
	}
	return st, rows.Err()
}

// RecordPatientChoices stores the acknowledgement and one consent row per optional
// purpose whose answer changed (method 'app', the notice version as form version).
func RecordPatientChoices(ctx context.Context, tx pgx.Tx, d Document, patientID, clinicID string, choices map[string]bool, current map[string]bool) error {
	clean := map[string]bool{}
	for _, p := range OptionalPurposes {
		clean[p] = choices[p]
	}
	if err := Accept(ctx, tx, d, "patient", patientID, clinicID, patientID, clean); err != nil {
		return err
	}
	for _, p := range OptionalPurposes {
		old, had := current[p]
		if (had && old == clean[p]) || (!had && !clean[p]) {
			continue // unchanged, or never given and still not given: nothing to record
		}
		if _, err := tx.Exec(ctx, `insert into consents (clinic_id, patient_id, purpose, granted, version, recorded_by, method, given_by)
			values ($1, $2, $3, $4, $5, null, 'app', 'participant')`, clinicID, patientID, p, clean[p], "app-"+d.Version); err != nil {
			return err
		}
	}
	return nil
}
