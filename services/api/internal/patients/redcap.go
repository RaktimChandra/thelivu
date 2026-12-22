package patients

import (
	"bytes"
	"encoding/csv"
	"sort"
	"strconv"
)

// REDCap export (G-091). The study's case-report system imports one row per
// participant per training week, as a repeating instrument ("weekly_training"),
// so a classic REDCap project needs no events set up: upload RedcapDictionary()
// once as the data dictionary, then import RedcapCSV() whenever needed. The rows
// are built from the same de-identified trials as the JSON export, with the same
// consent filter, pseudonyms and disclosure check.

// The seven areas, in the order of the app's domains d1..d7.
var redcapDomains = []struct{ key, label string }{
	{"att", "Attention"}, {"spd", "Speed of processing"}, {"wm", "Working memory"}, {"vrb", "Verbal learning"},
	{"vis", "Visual learning"}, {"rsn", "Reasoning and problem solving"}, {"soc", "Social cognition"},
}

// domainOf maps a module ID ("d3_update_basket") to its area index, or -1.
func domainOf(module string) int {
	if len(module) < 3 || module[0] != 'd' || module[2] != '_' {
		return -1
	}
	d := int(module[1] - '1')
	if d < 0 || d >= len(redcapDomains) {
		return -1
	}
	return d
}

type redcapCell struct {
	trials, scored, correct, levelMax int
	rts                               []int
}

// RedcapCSV turns trials into REDCap import rows. Practice trials are left out.
func RedcapCSV(rows []ResearchTrial) []byte {
	type key struct {
		who  string
		week int
	}
	cells := map[key]*[7]redcapCell{}
	arms := map[string]string{}
	for _, t := range rows {
		d := domainOf(t.ModuleID)
		if d < 0 || t.Practice {
			continue
		}
		k := key{t.Pseudonym, t.DayOffset/7 + 1}
		c := cells[k]
		if c == nil {
			c = &[7]redcapCell{}
			cells[k] = c
		}
		x := &c[d]
		x.trials++
		if t.Scored {
			x.scored++
			if t.Correct {
				x.correct++
				if t.RTms != nil {
					x.rts = append(x.rts, *t.RTms)
				}
			}
		}
		if t.Level > x.levelMax {
			x.levelMax = t.Level
		}
		if t.StudyArm != "" {
			arms[t.Pseudonym] = t.StudyArm
		}
	}
	keys := make([]key, 0, len(cells))
	for k := range cells {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].who != keys[j].who {
			return keys[i].who < keys[j].who
		}
		return keys[i].week < keys[j].week
	})
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	head := []string{"record_id", "redcap_repeat_instrument", "redcap_repeat_instance", "study_arm", "week"}
	for _, d := range redcapDomains {
		head = append(head, d.key+"_trials", d.key+"_accuracy", d.key+"_rt_median", d.key+"_level_max")
	}
	head = append(head, "weekly_training_complete")
	_ = w.Write(head)
	// The arm belongs to the participant form: one row per participant, without repeat fields.
	done := map[string]bool{}
	for _, k := range keys {
		if !done[k.who] {
			done[k.who] = true
			row := make([]string, len(head))
			row[0], row[3] = k.who, arms[k.who]
			_ = w.Write(row)
		}
		c := cells[k]
		row := []string{k.who, "weekly_training", strconv.Itoa(k.week), "", strconv.Itoa(k.week)}
		for _, x := range c {
			if x.trials == 0 {
				row = append(row, "0", "", "", "")
				continue
			}
			acc := ""
			if x.scored > 0 {
				acc = strconv.Itoa((100*x.correct + x.scored/2) / x.scored)
			}
			lvl := ""
			if x.levelMax > 0 {
				lvl = strconv.Itoa(x.levelMax)
			}
			row = append(row, strconv.Itoa(x.trials), acc, median(x.rts), lvl)
		}
		row = append(row, "2") // REDCap: 2 = complete
		_ = w.Write(row)
	}
	w.Flush()
	return buf.Bytes()
}

func median(xs []int) string {
	if len(xs) == 0 {
		return ""
	}
	s := append([]int(nil), xs...)
	sort.Ints(s)
	if len(s)%2 == 1 {
		return strconv.Itoa(s[len(s)/2])
	}
	return strconv.Itoa((s[len(s)/2-1] + s[len(s)/2]) / 2)
}

// RedcapDictionary is the matching REDCap data dictionary (CSV), to upload once.
func RedcapDictionary() []byte {
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	_ = w.Write([]string{"Variable / Field Name", "Form Name", "Section Header", "Field Type", "Field Label",
		"Choices, Calculations, OR Slider Labels", "Field Note", "Text Validation Type OR Show Slider Number",
		"Text Validation Min", "Text Validation Max", "Identifier?", "Branching Logic (Show field only if...)",
		"Required Field?", "Custom Alignment", "Question Number (surveys only)", "Matrix Group Name", "Matrix Ranking?", "Field Annotation"})
	row := func(name, form, header, typ, label, choices, note, val, min, max string) {
		_ = w.Write([]string{name, form, header, typ, label, choices, note, val, min, max, "", "", "", "", "", "", "", ""})
	}
	row("record_id", "participant", "", "text", "Thelivu pseudonym", "", "Never the Thelivu ID or a name", "", "", "")
	row("study_arm", "participant", "", "text", "Study arm", "", "Empty when the export is blinded", "", "", "")
	row("week", "weekly_training", "", "text", "Training week", "", "1 = the participant's first 7 days", "integer", "1", "")
	for _, d := range redcapDomains {
		h := d.label
		row(d.key+"_trials", "weekly_training", h, "text", d.label+": answers", "", "Practice left out", "integer", "0", "")
		row(d.key+"_accuracy", "weekly_training", "", "text", d.label+": % correct", "", "Of scored answers", "integer", "0", "100")
		row(d.key+"_rt_median", "weekly_training", "", "text", d.label+": typical response time (ms)", "", "Median of correct scored answers", "integer", "0", "")
		row(d.key+"_level_max", "weekly_training", "", "text", d.label+": highest level", "", "", "integer", "1", "")
	}
	w.Flush()
	return buf.Bytes()
}

// RedcapFieldCount: fields per weekly row (for tests and documentation).
func RedcapFieldCount() int { return 5 + 4*len(redcapDomains) + 1 }
