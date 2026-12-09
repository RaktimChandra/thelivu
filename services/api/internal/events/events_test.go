package events

import (
	"encoding/json"
	"testing"
	"time"
)

func ev(typ, data string) Event {
	return Event{EventID: "7c1f0f5e-2b6a-4d7e-9a43-0f3c3b1f9a01", Type: typ, Data: json.RawMessage(data),
		RecordedAt: "2026-12-09T10:00:00Z", SchemaVersion: "1.0"}
}

func TestValidate(t *testing.T) {
	now := time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC)
	cases := []struct {
		e    Event
		want bool
	}{
		{ev("block", `{"module_id":"d1_catch_your_bus","decision":"stay","accuracy":0.8}`), true},
		{ev("block", `{"module_id":"d1_catch_your_bus","decision":"sideways","accuracy":0.8}`), false},
		{ev("block", `{"module_id":"d1_catch_your_bus","decision":"up","accuracy":1.4}`), false},
		{ev("strategy_response", `{"module_id":"d4_shopping_list","answer":"helped"}`), true},
		{ev("strategy_response", `{"module_id":"d4_shopping_list","answer":"maybe"}`), false},
		{ev("transfer_log", `{"module_id":"d6_shop_budget","rating":"hard"}`), true},
		{ev("readiness", `{"text_scale":1.15,"captions":false}`), true},
		{ev("teleport", `{}`), false},
		{ev("hint", `[1,2]`), false},
		{ev("block", `{"module_id":"../etc","decision":"up","accuracy":0.5}`), false},
	}
	for i, c := range cases {
		got := c.e.Validate(now) == ""
		if got != c.want {
			t.Errorf("case %d (%s %s): valid=%v, want %v (%s)", i, c.e.Type, c.e.Data, got, c.want, c.e.Validate(now))
		}
	}
	late := ev("hint", `{"module_id":"d1_find_on_shelf"}`)
	late.RecordedAt = "2027-02-01T00:00:00Z"
	if late.Validate(now) == "" {
		t.Error("future timestamp accepted")
	}
	bad := ev("hint", `{}`)
	bad.SessionID = "not-a-uuid"
	if bad.Validate(now) == "" {
		t.Error("bad session id accepted")
	}
}
