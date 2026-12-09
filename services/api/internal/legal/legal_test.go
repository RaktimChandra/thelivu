package legal

import (
	"strings"
	"testing"
)

func TestTemplatesShipForEveryKind(t *testing.T) {
	ts, err := Templates()
	if err != nil {
		t.Fatal(err)
	}
	have := map[string]bool{}
	for _, x := range ts {
		have[x.Kind+"."+x.Language] = true
		if !strings.HasPrefix(x.Body, "# ") || len(x.Title) < 5 {
			t.Errorf("%s.%s: needs a '# Title' first line", x.Kind, x.Language)
		}
		if in := (DocumentIn{Kind: x.Kind, Language: x.Language, Version: "v1", Title: x.Title, Body: x.Body}); in.Validate() != "" {
			t.Errorf("%s.%s does not validate: %s", x.Kind, x.Language, in.Validate())
		}
	}
	for _, k := range []string{"patient_notice.en", "patient_notice.ta", "patient_notice.hi", "clinic_agreement.en",
		"data_processing_agreement.en", "staff_terms.en", "study_consent.en"} {
		if !have[k] {
			t.Errorf("missing template %s", k)
		}
	}
}

func TestNoticeCoversRule3(t *testing.T) {
	// DPDP Rules 2025, rule 3: itemised data, purposes and what they enable, how to
	// withdraw, rights, and how to complain to the Data Protection Board.
	ts, _ := Templates()
	for _, x := range ts {
		if x.Kind != "patient_notice" || x.Language != "en" {
			continue
		}
		for _, must := range []string{"What we collect", "Why, and what each use makes possible", "Taking back a choice is as easy as giving it",
			"Data Protection Board of India", "{{GRIEVANCE_CONTACT}}", "copy of your information", "Name a person"} {
			if !strings.Contains(x.Body, must) {
				t.Errorf("patient notice lacks %q", must)
			}
		}
	}
}

func TestPlaceholders(t *testing.T) {
	got := Placeholders("Hi {{OWNER_NAME}}, v{{VERSION}} on {{DATE}} at {{CLINIC_NAME}}; {{OWNER_NAME}} and {{PLAN}}")
	if strings.Join(got, ",") != "{{OWNER_NAME}},{{PLAN}}" {
		t.Fatalf("got %v", got)
	}
	if (DocumentIn{Kind: "staff_terms", Language: "ta", Version: "v1", Title: "Terms", Body: strings.Repeat("x", 30)}).Validate() == "" {
		t.Fatal("agreements are English only")
	}
}
