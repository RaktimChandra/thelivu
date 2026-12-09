package patients

import (
	"strings"
	"testing"
)

func ip(v int) *int         { return &v }
func fp(v float64) *float64 { return &v }
func bp(v bool) *bool       { return &v }

func TestOverrideValidate(t *testing.T) {
	ok := Override{Level: ip(3), Reason: "start higher"}
	if m := ok.Validate(); m != "" {
		t.Fatal(m)
	}
	for name, o := range map[string]Override{
		"level 0":         {Level: ip(0), Reason: "abc"},
		"level 51":        {Level: ip(51), Reason: "abc"},
		"floor > ceiling": {Floor: ip(5), Ceiling: ip(2), Reason: "abc"},
		"goal too small":  {GoalScale: fp(0.4), Reason: "abc"},
		"goal too big":    {GoalScale: fp(2.1), Reason: "abc"},
		"locked no level": {Locked: true, Reason: "abc"},
		"no reason":       {Level: ip(2)},
	} {
		if o.Validate() == "" {
			t.Errorf("%s should be refused", name)
		}
	}
}

func TestConsentValidate(t *testing.T) {
	good := ConsentIn{Purpose: "research", Granted: bp(true), Version: "ICF-v1"}
	if m := good.Validate(); m != "" {
		t.Fatal(m)
	}
	rep := good
	rep.GivenBy, rep.Representative, rep.Witness = "representative", "Lakshmi, mother", "R. Kumar"
	if m := rep.Validate(); m != "" {
		t.Fatal(m)
	}
	for name, c := range map[string]ConsentIn{
		"bad purpose":      {Purpose: "marketing", Granted: bp(true), Version: "v1"},
		"no granted":       {Purpose: "care", Version: "v1"},
		"bad version":      {Purpose: "care", Granted: bp(true), Version: "v 1; drop"},
		"bad given_by":     {Purpose: "care", Granted: bp(true), Version: "v1", GivenBy: "friend"},
		"rep without name": {Purpose: "care", Granted: bp(true), Version: "v1", GivenBy: "representative"},
		"long witness":     {Purpose: "care", Granted: bp(true), Version: "v1", Witness: strings.Repeat("w", 121)},
	} {
		if c.Validate() == "" {
			t.Errorf("%s should be refused", name)
		}
	}
}

func TestEraseValidate(t *testing.T) {
	if m := (EraseIn{Mode: "all", Reason: "patient asked"}).Validate(); m != "" {
		t.Fatal(m)
	}
	for _, e := range []EraseIn{{Mode: "everything", Reason: "patient asked"}, {Mode: "identifiers", Reason: "no"}, {Mode: "all", Reason: strings.Repeat("r", 301)}} {
		if e.Validate() == "" {
			t.Errorf("%+v should be refused", e)
		}
	}
}
