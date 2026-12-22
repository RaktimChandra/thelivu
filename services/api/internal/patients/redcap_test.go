package patients

import (
	"encoding/csv"
	"strings"
	"testing"
)

func TestRedcapCSV(t *testing.T) {
	rt := func(ms int) *int { return &ms }
	rows := []ResearchTrial{
		{Pseudonym: "P-AAA", ModuleID: "d1_catch_your_bus", Level: 2, Scored: true, Correct: true, RTms: rt(900), DayOffset: 0, StudyArm: "A"},
		{Pseudonym: "P-AAA", ModuleID: "d1_catch_your_bus", Level: 3, Scored: true, Correct: false, RTms: rt(2000), DayOffset: 1},
		{Pseudonym: "P-AAA", ModuleID: "d1_catch_your_bus", Level: 3, Scored: true, Correct: true, RTms: rt(1100), DayOffset: 2},
		{Pseudonym: "P-AAA", ModuleID: "d1_catch_your_bus", Practice: true, Scored: true, Correct: true, DayOffset: 2},
		{Pseudonym: "P-AAA", ModuleID: "d7_emotion_context", Level: 1, Scored: true, Correct: true, RTms: rt(4000), DayOffset: 8},
		{Pseudonym: "P-BBB", ModuleID: "x_unknown", DayOffset: 0},
	}
	recs, err := csv.NewReader(strings.NewReader(string(RedcapCSV(rows)))).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	head := recs[0]
	if len(head) != RedcapFieldCount() {
		t.Fatalf("%d columns, want %d", len(head), RedcapFieldCount())
	}
	col := func(row []string, name string) string {
		for i, h := range head {
			if h == name {
				return row[i]
			}
		}
		t.Fatalf("no column %s", name)
		return ""
	}
	// participant row, week 1, week 2; nothing for an unknown module.
	if len(recs) != 4 {
		t.Fatalf("%d rows: %v", len(recs), recs)
	}
	if col(recs[1], "study_arm") != "A" || col(recs[1], "redcap_repeat_instrument") != "" {
		t.Fatal("participant row", recs[1])
	}
	w1 := recs[2]
	if col(w1, "redcap_repeat_instance") != "1" || col(w1, "att_trials") != "3" || col(w1, "att_accuracy") != "67" ||
		col(w1, "att_rt_median") != "1000" || col(w1, "att_level_max") != "3" || col(w1, "soc_trials") != "0" {
		t.Fatal("week 1", w1)
	}
	if w2 := recs[3]; col(w2, "week") != "2" || col(w2, "soc_accuracy") != "100" || col(w2, "att_trials") != "0" {
		t.Fatal("week 2", w2)
	}
	dict, _ := csv.NewReader(strings.NewReader(string(RedcapDictionary()))).ReadAll()
	// Every import column except REDCap's own is defined in the dictionary.
	defined := map[string]bool{}
	for _, d := range dict[1:] {
		defined[d[0]] = true
	}
	for _, h := range head {
		if !defined[h] && !strings.HasPrefix(h, "redcap_") && h != "weekly_training_complete" {
			t.Errorf("column %s is not in the dictionary", h)
		}
	}
}
