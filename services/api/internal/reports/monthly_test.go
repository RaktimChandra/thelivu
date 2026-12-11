package reports

import (
	"bytes"
	"testing"
)

func TestMonthlyPDF(t *testing.T) {
	m, err := Parse([]byte(`{"clinic":"SRM MCH&RC","month":"2026-12","patients_active":40,"patients_enrolled_in_month":6,"patients_trained":31,
		"training_days":402,"median_days_per_patient":13,"patients_12_plus_days":17,"scored_answers":91822,"alerts":{"not_well":3,"missed_days":5},
		"alerts_followed_up":7,"median_hours_to_follow_up":4.5,"still_training":{"week_1":{"eligible":30,"active":27},"week_4":{"eligible":22,"active":15},"week_8":{"eligible":12,"active":7}}}`))
	if err != nil {
		t.Fatal(err)
	}
	b := m.PDF()
	for _, want := range []string{"(Monthly report) Tj", "(SRM MCH&RC \xb7 2026-12) Tj", "(17 of 31 \\(55%\\)) Tj", "(15 of 22 \\(68%\\)) Tj", "(7 of 8 \\(88%\\)) Tj", "(4.5 hours) Tj"} {
		if !bytes.Contains(b, []byte(want)) {
			t.Errorf("missing %q", want)
		}
	}
}
