package server

import (
	"errors"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/RaktimChandra/thelivu/services/api/internal/auth"
	"github.com/RaktimChandra/thelivu/services/api/internal/httpx"
	"github.com/RaktimChandra/thelivu/services/api/internal/legal"
	"github.com/RaktimChandra/thelivu/services/api/internal/patients"
)

func (s *Server) legalRoutes(mux *http.ServeMux, req func([]string, http.HandlerFunc) http.HandlerFunc) {
	platform := []string{auth.RolePlatformAdmin}
	admins := []string{auth.RolePlatformAdmin, auth.RoleClinicAdmin}
	mux.HandleFunc("GET /v1/legal/templates", req(platform, s.legalTemplates))
	mux.HandleFunc("GET /v1/legal/documents", req(staffRoles, s.legalList))
	mux.HandleFunc("GET /v1/legal/documents/{id}", req(staffRoles, s.legalGet))
	mux.HandleFunc("POST /v1/legal/documents", req(platform, s.legalCreate))
	mux.HandleFunc("PUT /v1/legal/documents/{id}", req(platform, s.legalUpdate))
	mux.HandleFunc("POST /v1/legal/documents/{id}/publish", req(platform, s.legalPublish))
	mux.HandleFunc("GET /v1/legal/pending", req(staffRoles, s.legalPending))
	mux.HandleFunc("POST /v1/legal/accept", req(clinicRoles, s.legalAccept))
	mux.HandleFunc("GET /v1/legal/acceptances", req(admins, s.legalAcceptances))
	mux.HandleFunc("GET /v1/me/legal", req(patientRoles, s.myLegal))
	mux.HandleFunc("POST /v1/me/legal/accept", req(patientRoles, s.myLegalAccept))
}

// agreementGate: once the owner has published agreements, clinic staff can only
// read and accept them until they (and, for the clinic's documents, their clinic
// admin) have accepted the current versions.
func (s *Server) agreementGate(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		p, _ := auth.From(r.Context())
		if (p.Role != auth.RoleClinicAdmin && p.Role != auth.RoleClinician) ||
			strings.HasPrefix(r.URL.Path, "/v1/legal/") || strings.HasPrefix(r.URL.Path, "/v1/auth/") {
			h(w, r)
			return
		}
		var pending []legal.Pending
		err := s.db.Tx(r.Context(), p, func(tx pgx.Tx) (err error) {
			pending, err = legal.PendingFor(r.Context(), tx, p.Role, p.Subject, p.ClinicID)
			return
		})
		if err != nil {
			s.fail(w, r, err)
			return
		}
		if len(pending) > 0 {
			httpx.JSON(w, http.StatusForbidden, map[string]any{"type": "about:blank", "title": "Agreements to accept", "status": 403,
				"code": "agreements_required", "detail": "accept the current agreements in the portal first"})
			return
		}
		h(w, r)
	}
}

func (s *Server) legalFail(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, legal.ErrNotFound):
		httpx.Problem(w, r, http.StatusNotFound, "Not found", "")
	case errors.Is(err, legal.ErrNotDraft):
		httpx.Problem(w, r, http.StatusConflict, "Not a draft", "published documents cannot change; create a new version")
	case errors.Is(err, legal.ErrPlaceholds):
		httpx.Problem(w, r, 422, "Placeholders left", err.Error())
	default:
		s.fail(w, r, err)
	}
}

func (s *Server) legalTemplates(w http.ResponseWriter, r *http.Request) {
	t, err := legal.Templates()
	if err != nil {
		s.fail(w, r, err)
		return
	}
	httpx.JSON(w, 200, map[string]any{"templates": t, "kinds": legal.Kinds})
}

func (s *Server) legalList(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.From(r.Context())
	var out []legal.Document
	err := s.db.Tx(r.Context(), p, func(tx pgx.Tx) (err error) { out, err = legal.List(r.Context(), tx); return })
	if err != nil {
		s.fail(w, r, err)
		return
	}
	httpx.JSON(w, 200, map[string]any{"documents": nonNil(out)})
}

func (s *Server) legalGet(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.From(r.Context())
	var d legal.Document
	err := s.db.Tx(r.Context(), p, func(tx pgx.Tx) (err error) { d, err = legal.Get(r.Context(), tx, r.PathValue("id")); return })
	if err != nil {
		s.legalFail(w, r, err)
		return
	}
	httpx.JSON(w, 200, map[string]any{"document": d, "placeholders": nonNil(legal.Placeholders(d.Body))})
}

func (s *Server) legalCreate(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.From(r.Context())
	var in legal.DocumentIn
	if !httpx.Decode(w, r, &in) {
		return
	}
	if msg := in.Validate(); msg != "" {
		httpx.Problem(w, r, 422, "Invalid document", msg)
		return
	}
	var id string
	err := s.db.Tx(r.Context(), p, func(tx pgx.Tx) (err error) {
		if id, err = legal.Create(r.Context(), tx, in, p.Subject); err != nil {
			return err
		}
		return patients.Audit(r.Context(), tx, p.Subject, p.Role, "", "draft:"+in.Kind, "legal_document", id)
	})
	if err != nil {
		s.fail(w, r, err) // 23505 -> 409 when the version exists
		return
	}
	httpx.JSON(w, http.StatusCreated, map[string]string{"id": id})
}

func (s *Server) legalUpdate(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.From(r.Context())
	var in legal.DocumentIn
	if !httpx.Decode(w, r, &in) {
		return
	}
	id := r.PathValue("id")
	err := s.db.Tx(r.Context(), p, func(tx pgx.Tx) error {
		cur, err := legal.Get(r.Context(), tx, id)
		if err != nil {
			return err
		}
		in.Kind, in.Language = cur.Kind, cur.Language
		if msg := in.Validate(); msg != "" {
			return errInvalid(msg)
		}
		if err := legal.Update(r.Context(), tx, id, in); err != nil {
			return err
		}
		return patients.Audit(r.Context(), tx, p.Subject, p.Role, "", "edit:"+cur.Kind, "legal_document", id)
	})
	var inv errInvalid
	if errors.As(err, &inv) {
		httpx.Problem(w, r, 422, "Invalid document", string(inv))
		return
	}
	if err != nil {
		s.legalFail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

type errInvalid string

func (e errInvalid) Error() string { return string(e) }

func (s *Server) legalPublish(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.From(r.Context())
	id := r.PathValue("id")
	err := s.db.Tx(r.Context(), p, func(tx pgx.Tx) error {
		if err := legal.Publish(r.Context(), tx, id, s.now()); err != nil {
			return err
		}
		return patients.Audit(r.Context(), tx, p.Subject, p.Role, "", "publish", "legal_document", id)
	})
	if err != nil {
		s.legalFail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) legalPending(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.From(r.Context())
	var out []legal.Pending
	err := s.db.Tx(r.Context(), p, func(tx pgx.Tx) (err error) {
		out, err = legal.PendingFor(r.Context(), tx, p.Role, p.Subject, p.ClinicID)
		return
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	httpx.JSON(w, 200, map[string]any{"pending": nonNil(out)})
}

func (s *Server) legalAccept(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.From(r.Context())
	var in struct {
		DocumentID string `json:"document_id"`
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	err := s.db.Tx(r.Context(), p, func(tx pgx.Tx) error {
		d, err := legal.Get(r.Context(), tx, in.DocumentID)
		if err != nil {
			return err
		}
		party, partyID := "staff", p.Subject
		switch d.Kind {
		case "staff_terms":
		case "clinic_agreement", "data_processing_agreement":
			if p.Role != auth.RoleClinicAdmin {
				return errInvalid("only a clinic administrator can accept this for the clinic")
			}
			party, partyID = "clinic", p.ClinicID
		default:
			return errInvalid("this document is not accepted in the portal")
		}
		if err := legal.Accept(r.Context(), tx, d, party, partyID, p.ClinicID, p.Subject, nil); err != nil {
			return err
		}
		return patients.Audit(r.Context(), tx, p.Subject, p.Role, p.ClinicID, "accept:"+d.Kind+":"+d.Version, "legal_document", d.ID)
	})
	var inv errInvalid
	if errors.As(err, &inv) {
		httpx.Problem(w, r, http.StatusForbidden, "Not allowed", string(inv))
		return
	}
	if err != nil {
		s.legalFail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) legalAcceptances(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.From(r.Context())
	var out []legal.Acceptance
	err := s.db.Tx(r.Context(), p, func(tx pgx.Tx) (err error) { out, err = legal.Acceptances(r.Context(), tx, 500); return })
	if err != nil {
		s.fail(w, r, err)
		return
	}
	httpx.JSON(w, 200, map[string]any{"acceptances": nonNil(out)})
}

// myLegal: the notice in the patient's language, whether they acknowledged this
// version, and their current optional choices.
func (s *Server) myLegal(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.From(r.Context())
	var st legal.PatientState
	err := s.db.Tx(r.Context(), p, func(tx pgx.Tx) error {
		var lang string
		if err := tx.QueryRow(r.Context(), `select language from patients where id = $1`, p.PatientID).Scan(&lang); err != nil {
			return err
		}
		var err error
		st, err = legal.ForPatient(r.Context(), tx, p.PatientID, lang)
		return err
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	httpx.JSON(w, 200, st)
}

func (s *Server) myLegalAccept(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.From(r.Context())
	var in struct {
		DocumentID string          `json:"document_id"`
		Choices    map[string]bool `json:"choices"`
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	for k := range in.Choices {
		if k != "research" && k != "product_improvement" && k != "model_training" {
			httpx.Problem(w, r, 422, "Invalid choices", "choices are research, product_improvement and model_training")
			return
		}
	}
	err := s.db.Tx(r.Context(), p, func(tx pgx.Tx) error {
		d, err := legal.Get(r.Context(), tx, in.DocumentID)
		if err != nil {
			return err
		}
		if d.Kind != "patient_notice" {
			return legal.ErrNotFound
		}
		var lang string
		if err := tx.QueryRow(r.Context(), `select language from patients where id = $1`, p.PatientID).Scan(&lang); err != nil {
			return err
		}
		cur, err := legal.ForPatient(r.Context(), tx, p.PatientID, lang)
		if err != nil {
			return err
		}
		if err := legal.RecordPatientChoices(r.Context(), tx, d, p.PatientID, p.ClinicID, in.Choices, cur.Choices); err != nil {
			return err
		}
		return patients.Audit(r.Context(), tx, p.Subject, p.Role, p.ClinicID, "acknowledge:patient_notice:"+d.Version, "patient", p.PatientID)
	})
	if err != nil {
		s.legalFail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
