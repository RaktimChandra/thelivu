// Package accounts manages clinics (subscribers), staff and patient account state.
// Every query runs inside db.Tx, so row-level security decides what each caller
// can see and change: a platform admin manages clinics and any staff; a clinic
// admin manages staff of their own clinic only; clinicians manage patients of
// their clinic. Changes that should end existing sign-ins set tokens_valid_after
// (migration 0003), which db.Tx checks on every request.
package accounts

import (
	"context"
	"errors"
	"net/mail"
	"strings"
	"unicode"

	"github.com/jackc/pgx/v5"
)

var ErrNotFound = errors.New("not found")

// ---------------------------------------------------------------- clinics

type Clinic struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	City      string `json:"city"`
	Plan      string `json:"plan"`
	Status    string `json:"status"`
	Patients  int    `json:"patients"`
	Staff     int    `json:"staff"`
	CreatedAt string `json:"created_at"`
}

type ClinicIn struct {
	Name string `json:"name"`
	City string `json:"city"`
	Plan string `json:"plan"`
}

var Plans = map[string]bool{"trial": true, "standard": true, "research": true}

func (c ClinicIn) Validate() string {
	switch {
	case len(strings.TrimSpace(c.Name)) < 3 || len(c.Name) > 120:
		return "name is 3 to 120 characters"
	case len(strings.TrimSpace(c.City)) < 2 || len(c.City) > 80:
		return "city is 2 to 80 characters"
	case !Plans[c.Plan]:
		return "plan is trial, standard or research"
	}
	return ""
}

func ListClinics(ctx context.Context, tx pgx.Tx) ([]Clinic, error) {
	rows, err := tx.Query(ctx, `select c.id, c.name, c.city, c.plan, c.status,
		(select count(*) from patients p where p.clinic_id = c.id)::int,
		(select count(*) from staff s where s.clinic_id = c.id and s.disabled_at is null)::int,
		to_char(c.created_at at time zone 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS"Z"')
		from clinics c order by c.name`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Clinic, error) {
		var c Clinic
		err := r.Scan(&c.ID, &c.Name, &c.City, &c.Plan, &c.Status, &c.Patients, &c.Staff, &c.CreatedAt)
		return c, err
	})
}

func CreateClinic(ctx context.Context, tx pgx.Tx, in ClinicIn) (string, error) {
	var id string
	err := tx.QueryRow(ctx, `insert into clinics (name, city, plan) values ($1, $2, $3) returning id`,
		strings.TrimSpace(in.Name), strings.TrimSpace(in.City), in.Plan).Scan(&id)
	return id, err
}

// SetClinicStatus suspends or reactivates a subscriber. A suspended clinic's staff
// and patients are refused on their next request and cannot sign in.
func SetClinicStatus(ctx context.Context, tx pgx.Tx, id, status string) error {
	tag, err := tx.Exec(ctx, `update clinics set status = $2 where id = $1`, id, status)
	if err == nil && tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return err
}

// ---------------------------------------------------------------- staff

type Staff struct {
	ID        string  `json:"id"`
	ClinicID  *string `json:"clinic_id"`
	Email     string  `json:"email"`
	Name      string  `json:"name"`
	Role      string  `json:"role"`
	Disabled  bool    `json:"disabled"`
	TwoFactor bool    `json:"two_factor"`
	Unblinded bool    `json:"unblinded"`
	CreatedAt string  `json:"created_at"`
	// LastSignInAt is the last successful sign-in (null: never). Access reviews
	// flag people who have not signed in for 90 days (GAP G-099).
	LastSignInAt *string `json:"last_sign_in_at"`
	// InvitePending: invited by email and has not chosen a password yet.
	InvitePending bool `json:"invite_pending"`
}

// InvitedHash marks an invited account with no password yet. It is not a bcrypt
// hash, so no password can ever match it; the set-password link replaces it.
const InvitedHash = "!invited"

type StaffIn struct {
	ClinicID string `json:"clinic_id"` // platform admin only; clinic admins always create in their own clinic
	Email    string `json:"email"`
	Name     string `json:"name"`
	Role     string `json:"role"` // clinic_admin, clinician, clinic_viewer or clinic_billing; the owner may also add platform_support or platform_billing
	Password string `json:"password"`
	// Invite: email the person a link to choose their own password (GAP G-097);
	// Password must then be empty.
	Invite bool `json:"invite"`
}

func (s StaffIn) Validate() string {
	if a, err := mail.ParseAddress(s.Email); err != nil || a.Address != s.Email || len(s.Email) > 200 {
		return "email must be a plain address, e.g. name@clinic.org"
	}
	if len(strings.TrimSpace(s.Name)) < 2 || len(s.Name) > 120 {
		return "name is 2 to 120 characters"
	}
	switch s.Role {
	case "clinic_admin", "clinician", "clinic_viewer", "clinic_billing", "platform_support", "platform_billing":
	default:
		return "role is clinic_admin, clinician, clinic_viewer or clinic_billing (the owner may also add platform_support or platform_billing)"
	}
	if s.Invite {
		if s.Password != "" {
			return "leave the password empty when inviting by email: the person chooses their own"
		}
		return ""
	}
	return PasswordProblemFor(s.Password, s.Email, s.Name)
}

// PasswordProblem enforces a length-first policy (NIST SP 800-63B): at least 12
// characters, at most 128, not all one character class of digits.
func PasswordProblem(pw string) string {
	n := len([]rune(pw))
	if n < 12 || n > 128 {
		return "password must be 12 to 128 characters"
	}
	allDigits := strings.IndexFunc(pw, func(r rune) bool { return !unicode.IsDigit(r) }) < 0
	if allDigits {
		return "password must not be only digits"
	}
	return commonPassword(pw, nil)
}

// PasswordProblemFor is PasswordProblem, and also refuses a password built on the
// person's own email name or name (a guesser tries those first).
func PasswordProblemFor(pw, email, name string) string {
	if p := PasswordProblem(pw); p != "" {
		return p
	}
	var own []string
	if at := strings.IndexByte(email, '@'); at > 0 {
		own = append(own, strings.FieldsFunc(strings.ToLower(email[:at]), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })...)
	}
	own = append(own, strings.Fields(strings.ToLower(name))...)
	return commonPassword(pw, own)
}

// The words people most often build a password on (NIST SP 800-63B asks services to
// refuse common and context-specific passwords). A password whose letters are only
// one of these, with digits and symbols around it, is refused: "password1234",
// "Welcome@2026", "Thelivu#12345". A passphrase of several words is not affected.
var commonWords = map[string]bool{
	"password": true, "passw": true, "pass": true, "pwd": true, "qwerty": true, "qwertyuiop": true, "asdfgh": true,
	"asdfghjkl": true, "zxcvbnm": true, "welcome": true, "letmein": true, "iloveyou": true, "admin": true,
	"administrator": true, "login": true, "secret": true, "changeme": true, "default": true, "test": true, "testing": true,
	"thelivu": true, "clinic": true, "hospital": true, "doctor": true, "portal": true, "india": true, "monkey": true,
	"dragon": true, "sunshine": true, "princess": true, "football": true, "cricket": true, "master": true, "abc": true,
	"abcd": true, "abcdef": true, "user": true, "srm": true, "scarf": true,
}

const keyboardRuns = "abcdefghijklmnopqrstuvwxyz zyxwvutsrqponmlkjihgfedcba qwertyuiop poiuytrewq asdfghjkl lkjhgfdsa zxcvbnm mnbvcxz 01234567890 09876543210"

func commonPassword(pw string, own []string) string {
	lower := strings.ToLower(pw)
	distinct := map[rune]bool{}
	for _, r := range lower {
		distinct[r] = true
	}
	if len(distinct) < 5 {
		return "password has too few different characters; a short sentence works well"
	}
	// The word at the heart of it: digits and symbols at the ends dropped, look-alikes
	// in the middle read as letters (p@ssw0rd), then only the letters kept.
	notLetter := func(r rune) bool { return !unicode.IsLetter(r) }
	middle := strings.TrimFunc(lower, notLetter)
	middle = strings.NewReplacer("@", "a", "0", "o", "1", "i", "3", "e", "$", "s", "5", "s", "!", "i").Replace(middle)
	core := strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) {
			return r
		}
		return -1
	}, middle)
	if core == "" || commonWords[core] || (len(core) >= 3 && strings.Contains(keyboardRuns, core)) {
		return "password is too common or easy to guess; a short sentence of your own works well"
	}
	compact := strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return -1
		}
		return r
	}, lower)
	digits := strings.Map(func(r rune) rune {
		if unicode.IsDigit(r) {
			return r
		}
		return -1
	}, lower)
	if len(compact) >= 8 && strings.Contains(keyboardRuns, compact) || len(digits) >= 6 && len(core) < 4 && strings.Contains(keyboardRuns, digits) {
		return "password is a keyboard or alphabet run; a short sentence of your own works well"
	}
	rest, used := core, false
	for _, w := range own {
		w = strings.Map(func(r rune) rune {
			if unicode.IsLetter(r) {
				return r
			}
			return -1
		}, w)
		if len(w) >= 3 && strings.Contains(rest, w) {
			rest, used = strings.ReplaceAll(rest, w, ""), true
		}
	}
	if used && len(rest) < 4 {
		return "password must not be built on your own name or email; a short sentence of your own works well"
	}
	return ""
}

func ListStaff(ctx context.Context, tx pgx.Tx) ([]Staff, error) {
	rows, err := tx.Query(ctx, `select id, clinic_id::text, email::text, name, role, disabled_at is not null, totp_secret is not null, unblinded,
		to_char(created_at at time zone 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS"Z"'),
		to_char(last_sign_in_at at time zone 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS"Z"'), password_hash = $1
		from staff order by disabled_at is not null, role, name`, InvitedHash)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Staff, error) {
		var s Staff
		err := r.Scan(&s.ID, &s.ClinicID, &s.Email, &s.Name, &s.Role, &s.Disabled, &s.TwoFactor, &s.Unblinded, &s.CreatedAt,
			&s.LastSignInAt, &s.InvitePending)
		return s, err
	})
}

func CreateStaff(ctx context.Context, tx pgx.Tx, clinicID string, in StaffIn, hash string) (string, error) {
	var id string
	err := tx.QueryRow(ctx, `insert into staff (clinic_id, email, name, role, password_hash, invited_at)
		values (nullif($1, '')::uuid, $2, $3, $4, $5, case when $5 = $6 then now() end) returning id`,
		clinicID, strings.ToLower(in.Email), strings.TrimSpace(in.Name), in.Role, hash, InvitedHash).Scan(&id)
	return id, err
}

// DisableStaff ends the person's access at once; their audit history stays.
func DisableStaff(ctx context.Context, tx pgx.Tx, id string) error {
	tag, err := tx.Exec(ctx, `update staff set disabled_at = now(), tokens_valid_after = now() where id = $1 and disabled_at is null`, id)
	if err == nil && tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return err
}

// ChangePassword for the signed-in staff member (their own row only, enforced in
// the database); every other session of theirs ends.
func ChangePassword(ctx context.Context, tx pgx.Tx, hash string) error {
	var ok bool
	if err := tx.QueryRow(ctx, `select staff_set_own_password($1)`, hash).Scan(&ok); err != nil {
		return err
	}
	if !ok {
		return ErrNotFound
	}
	return nil
}

func OwnPasswordHash(ctx context.Context, tx pgx.Tx) (string, error) {
	var h *string
	if err := tx.QueryRow(ctx, `select staff_own_password_hash()`).Scan(&h); err != nil {
		return "", err
	}
	if h == nil {
		return "", ErrNotFound
	}
	return *h, nil
}

// ---------------------------------------------------------------- patient accounts

type PatientPatch struct {
	Status   *string `json:"status"`    // active | paused | withdrawn
	Language *string `json:"language"`  // en | ta | hi
	PIN      *string `json:"pin"`       // reset by the clinic when the patient forgets it
	StudyArm *string `json:"study_arm"` // intervention | control | none; unblinded staff only (migration 0011)
}

func (p PatientPatch) Validate() string {
	if p.Status == nil && p.Language == nil && p.PIN == nil && p.StudyArm == nil {
		return "send at least one of status, language, pin, study_arm"
	}
	if p.StudyArm != nil && *p.StudyArm != "intervention" && *p.StudyArm != "control" && *p.StudyArm != "none" {
		return "study_arm is intervention, control or none"
	}
	if p.Status != nil && *p.Status != "active" && *p.Status != "paused" && *p.Status != "withdrawn" {
		return "status is active, paused or withdrawn"
	}
	if p.Language != nil && *p.Language != "en" && *p.Language != "ta" && *p.Language != "hi" {
		return "language is en, ta or hi"
	}
	if p.PIN != nil && (len(*p.PIN) < 4 || len(*p.PIN) > 6 || strings.Trim(*p.PIN, "0123456789") != "") {
		return "pin must be 4 to 6 digits"
	}
	return ""
}

// UpdatePatient applies the patch. A new PIN or a status other than active ends
// the patient's existing sign-ins; a new PIN also clears any lockout.
func UpdatePatient(ctx context.Context, tx pgx.Tx, id string, p PatientPatch, pinHash *string) error {
	tag, err := tx.Exec(ctx, `update patients set
		status = coalesce($2, status),
		language = coalesce($3, language),
		pin_hash = coalesce($4, pin_hash),
		failed_logins = case when $4::text is null then failed_logins else 0 end,
		locked_until = case when $4::text is null then locked_until else null end,
		tokens_valid_after = case when $4::text is not null or coalesce($2, 'active') <> 'active'
		                          then date_trunc('second', now()) else tokens_valid_after end,
		study_arm = coalesce($5, study_arm)
		where id = $1`, id, p.Status, p.Language, pinHash, p.StudyArm)
	if err == nil && tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return err
}

// SignOutDevices ends every current sign-in of the patient (lost or shared phone).
func SignOutDevices(ctx context.Context, tx pgx.Tx, id string) error {
	tag, err := tx.Exec(ctx, `update patients set tokens_valid_after = date_trunc('second', now()) + interval '1 second' where id = $1`, id)
	if err == nil && tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return err
}

// SetUnblinded marks a clinic staff member as allowed (or not) to see study arms.
// Row-level security limits a clinic admin to their own clinic's staff.
func SetUnblinded(ctx context.Context, tx pgx.Tx, id string, on bool) error {
	tag, err := tx.Exec(ctx, `update staff set unblinded = $2 where id = $1 and role <> 'platform_admin'`, id, on)
	if err == nil && tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return err
}
