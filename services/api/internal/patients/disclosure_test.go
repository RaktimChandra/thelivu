package patients

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestDisclosureCheck(t *testing.T) {
	row := func(p, arm, resp string) ResearchTrial {
		return ResearchTrial{Pseudonym: p, StudyArm: arm, Stimulus: json.RawMessage(`{"items":["shelf_1","left"]}`), Response: json.RawMessage(resp)}
	}
	var rows []ResearchTrial
	for i := 0; i < 7; i++ {
		rows = append(rows, row(string(rune('A'+i)), "intervention", `{"choice":"b"}`))
	}
	for i := 0; i < 2; i++ {
		rows = append(rows, row(string(rune('a'+i)), "control", `{"choice":"c"}`))
	}
	rows = append(rows, row("A", "intervention", `{"text":"my brother Ravi took me to Tambaram"}`))
	d := CheckDisclosure(rows)
	if d.People != 9 || d.PerArm["intervention"] != 7 || d.PerArm["control"] != 2 {
		t.Fatal(d)
	}
	joined := strings.Join(d.Warnings, " | ")
	if !strings.Contains(joined, `study arm "control" has 2 people`) || strings.Contains(joined, `"intervention"`) || !strings.Contains(joined, "1 trials hold text") {
		t.Fatal(joined)
	}
	if w := CheckDisclosure(rows[:7]).Warnings; len(w) != 0 {
		t.Fatal("seven people in one arm, codes only: nothing to flag", w)
	}
	if w := CheckDisclosure(rows[:3]).Warnings; len(w) != 1 || !strings.Contains(w[0], "only 3 people") {
		t.Fatal(w)
	}
}
