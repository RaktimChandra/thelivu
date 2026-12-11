package patients

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"unicode"
)

// Disclosure is a statistical-disclosure check of a research export (GAP G-116):
// small groups and free text are the usual ways pseudonymised data points back to
// a person. It does not decide whether the export may be shared (that is the study
// team's and the data-sharing agreement's call); it tells them what to look at.
type Disclosure struct {
	People   int            `json:"people"`
	PerArm   map[string]int `json:"people_per_arm"`
	MinGroup int            `json:"min_group"` // the threshold used: groups smaller than this are flagged
	Warnings []string       `json:"warnings"`
}

// MinGroup: groups of fewer people than this are flagged (a common threshold for
// small-cell suppression in health statistics).
const MinGroup = 5

func CheckDisclosure(rows []ResearchTrial) Disclosure {
	d := Disclosure{PerArm: map[string]int{}, MinGroup: MinGroup, Warnings: []string{}}
	people := map[string]string{}
	freeText := 0
	for _, r := range rows {
		people[r.Pseudonym] = r.StudyArm
		if hasFreeText(r.Stimulus) || hasFreeText(r.Response) {
			freeText++
		}
	}
	d.People = len(people)
	for _, arm := range people {
		if arm == "" {
			arm = "(no arm)"
		}
		d.PerArm[arm]++
	}
	if d.People > 0 && d.People < MinGroup {
		d.Warnings = append(d.Warnings, fmt.Sprintf("only %d people in the export: anyone who knows who took part could tell them apart", d.People))
	}
	arms := make([]string, 0, len(d.PerArm))
	for a := range d.PerArm {
		arms = append(arms, a)
	}
	sort.Strings(arms)
	for _, a := range arms {
		if n := d.PerArm[a]; n < MinGroup && len(d.PerArm) > 1 {
			d.Warnings = append(d.Warnings, fmt.Sprintf("study arm %q has %d people (fewer than %d): results reported per arm could point to them", a, n, MinGroup))
		}
	}
	if freeText > 0 {
		d.Warnings = append(d.Warnings, fmt.Sprintf("%d trials hold text longer than a few words in their stimulus or response: read a sample for names or places before sharing", freeText))
	}
	return d
}

// hasFreeText: a string of four or more words anywhere in the JSON, the shape of
// typed text rather than game codes ("shelf_3", "left").
func hasFreeText(raw json.RawMessage) bool {
	if len(raw) == 0 {
		return false
	}
	var v any
	if json.Unmarshal(raw, &v) != nil {
		return false
	}
	var walk func(any) bool
	walk = func(x any) bool {
		switch t := x.(type) {
		case string:
			words := strings.FieldsFunc(t, func(r rune) bool { return unicode.IsSpace(r) })
			return len(words) >= 4
		case []any:
			for _, e := range t {
				if walk(e) {
					return true
				}
			}
		case map[string]any:
			for _, e := range t {
				if walk(e) {
					return true
				}
			}
		}
		return false
	}
	return walk(v)
}
