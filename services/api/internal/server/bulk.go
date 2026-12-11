package server

import (
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/RaktimChandra/thelivu/services/api/internal/auth"
	"github.com/RaktimChandra/thelivu/services/api/internal/httpx"
	"github.com/RaktimChandra/thelivu/services/api/internal/patients"
)

// Bulk enrolment from a spreadsheet (GAP G-085): up to 200 adults at once, each
// given a random PIN that is returned once, for a printed PIN sheet. All or
// nothing: one invalid row stops the whole batch, with every row's problem listed,
// so a half-imported list never has to be untangled. Patients under 18 are enrolled
// one by one (their guardian's consent is recorded on the form).

const bulkMax = 200

type bulkRow struct {
	DisplayName string `json:"display_name"`
	DateOfBirth string `json:"date_of_birth"`
	Sex         string `json:"sex"`
	Language    string `json:"language"`
	StudyArm    string `json:"study_arm"`
}

type bulkResult struct {
	Row         int    `json:"row"`
	ID          string `json:"id"`
	ThelivuID   string `json:"thelivu_id"`
	DisplayName string `json:"display_name"`
	PIN         string `json:"pin"`
}

func randomPIN() (string, error) {
	for {
		n, err := rand.Int(rand.Reader, big.NewInt(90000))
		if err != nil {
			return "", err
		}
		pin := fmt.Sprintf("%05d", n.Int64()+10000)
		if !auth.WeakPIN(pin) {
			return pin, nil
		}
	}
}

func (s *Server) bulkEnrol(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.From(r.Context())
	var in struct {
		Patients          []bulkRow `json:"patients"`
		ConfirmDuplicates bool      `json:"confirm_duplicates"`
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	if len(in.Patients) == 0 || len(in.Patients) > bulkMax {
		httpx.Problem(w, r, 422, "Invalid list", fmt.Sprintf("send 1 to %d patients", bulkMax))
		return
	}
	type rowProblem struct {
		Row     int    `json:"row"`
		Problem string `json:"problem"`
	}
	var problems []rowProblem
	dobs := make([]time.Time, len(in.Patients))
	seen := map[string]int{}
	for i, x := range in.Patients {
		n := i + 1
		name := strings.TrimSpace(x.DisplayName)
		dob, err := time.Parse("2006-01-02", strings.TrimSpace(x.DateOfBirth))
		switch {
		case len(name) < 2 || len(name) > 80:
			problems = append(problems, rowProblem{n, "name is 2 to 80 characters"})
		case err != nil || dob.After(s.now()) || dob.Year() < 1900:
			problems = append(problems, rowProblem{n, "date of birth must be YYYY-MM-DD"})
		case patients.AgeOn(dob, s.today()) < 18:
			problems = append(problems, rowProblem{n, "under 18: enrol one by one, with the guardian's consent"})
		case x.Sex != "" && x.Sex != "female" && x.Sex != "male" && x.Sex != "other" && x.Sex != "undisclosed":
			problems = append(problems, rowProblem{n, "sex is female, male, other, undisclosed or empty"})
		case x.Language != "" && x.Language != "ta" && x.Language != "hi" && x.Language != "en":
			problems = append(problems, rowProblem{n, "language is ta, hi, en or empty"})
		case x.StudyArm != "" && x.StudyArm != "intervention" && x.StudyArm != "control":
			problems = append(problems, rowProblem{n, "study arm is intervention, control or empty"})
		}
		dobs[i] = dob
		key := strings.ToLower(strings.NewReplacer(" ", "", ".", "").Replace(name)) + "|" + fmt.Sprint(dob.Year())
		if j, ok := seen[key]; ok && !in.ConfirmDuplicates {
			problems = append(problems, rowProblem{n, fmt.Sprintf("same name and birth year as row %d", j)})
		}
		seen[key] = n
	}
	if len(problems) > 0 {
		httpx.JSON(w, 422, map[string]any{"type": "about:blank", "title": "Some rows need fixing", "status": 422, "code": "rows_invalid",
			"detail": "nothing was enrolled; fix these rows and send the list again", "rows": problems})
		return
	}
	var out []bulkResult
	err := s.db.Tx(r.Context(), p, func(tx pgx.Tx) error {
		armed := false
		for _, x := range in.Patients {
			armed = armed || x.StudyArm != ""
		}
		if armed {
			if ok, e := patients.MaySeeArm(r.Context(), tx); e != nil || !ok {
				if e == nil {
					e = errBlinded
				}
				return e
			}
		}
		if !in.ConfirmDuplicates {
			for i, x := range in.Patients {
				dups, err := patients.LikelyDuplicates(r.Context(), tx, x.DisplayName, dobs[i].Year())
				if err != nil {
					return err
				}
				if len(dups) > 0 {
					problems = append(problems, rowProblem{i + 1, "already enrolled as " + dups[0].ThelivuID + " (same name and birth year)"})
				}
			}
			if len(problems) > 0 {
				return errDuplicates
			}
		}
		for i, x := range in.Patients {
			pin, err := randomPIN()
			if err != nil {
				return err
			}
			hash, err := auth.HashSecret(pin)
			if err != nil {
				return err
			}
			np := patients.NewPatient{DisplayName: strings.TrimSpace(x.DisplayName), DateOfBirth: x.DateOfBirth, Sex: x.Sex, Language: x.Language, StudyArm: x.StudyArm}
			var id, tid string
			for attempt := 0; ; attempt++ {
				if tid, err = auth.NewThelivuID(np.DisplayName, dobs[i]); err != nil {
					return err
				}
				// A savepoint per try: a rare Thelivu ID collision retries this row only.
				sp, err := tx.Begin(r.Context())
				if err != nil {
					return err
				}
				id, err = patients.Create(r.Context(), sp, p.ClinicID, tid, hash, np, dobs[i].Year(), false)
				var pg *pgconn.PgError
				if errors.As(err, &pg) && pg.Code == "23505" && attempt < 5 {
					_ = sp.Rollback(r.Context())
					continue
				}
				if err != nil {
					return err
				}
				if err := sp.Commit(r.Context()); err != nil {
					return err
				}
				break
			}
			if err := patients.Audit(r.Context(), tx, p.Subject, p.Role, p.ClinicID, "create:bulk", "patient", id); err != nil {
				return err
			}
			out = append(out, bulkResult{Row: i + 1, ID: id, ThelivuID: tid, DisplayName: np.DisplayName, PIN: pin})
		}
		return nil
	})
	if errors.Is(err, errDuplicates) {
		httpx.JSON(w, http.StatusConflict, map[string]any{"type": "about:blank", "title": "Possible duplicates", "status": 409, "code": "possible_duplicate",
			"detail": "nothing was enrolled; check these rows are not people already enrolled, then send confirm_duplicates: true", "rows": problems})
		return
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store") // the answer holds PINs
	httpx.JSON(w, http.StatusCreated, map[string]any{"enrolled": out})
}

var errDuplicates = errors.New("possible duplicates")
