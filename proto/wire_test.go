package proto

import (
	"encoding/json"
	"testing"
)

// TestWireGolden は主要メッセージの on-wire JSON（camelCase・省略可）を固定する。
// 3言語ミラーの整合と、うっかりのフィールド名変更を検出する。
func TestWireGolden(t *testing.T) {
	cases := []struct {
		name string
		v    any
		want string
	}{
		{
			"OrderServed",
			OrderServed{CustomerId: "c-1", ElapsedMs: 3200, MissCount: 2, ClientTimestamp: 1719900000000},
			`{"customerId":"c-1","elapsedMs":3200,"missCount":2,"clientTimestamp":1719900000000}`,
		},
		{
			"CustomerArrived(=CustomerView)",
			CustomerArrived{CustomerId: "c-1", Attribute: AttrBuzz, OrderCount: 8, Words: []string{"たこやき", "ソース"}, PatienceMaxMs: 12000},
			`{"customerId":"c-1","attribute":"Buzz","orderCount":8,"words":["たこやき","ソース"],"patienceMaxMs":12000}`,
		},
		{
			"CreditUpdate(enum reason)",
			CreditUpdate{Life: 2, Delta: -1, Reason: CreditCustomerLeft},
			`{"life":2,"delta":-1,"reason":"CustomerLeft"}`,
		},
		{
			"CustomerLeft(enum reason)",
			CustomerLeft{CustomerId: "c-9", Reason: LeaveTimeout},
			`{"customerId":"c-9","reason":"Timeout"}`,
		},
		{
			"StoreEliminated",
			StoreEliminated{StoreId: "s-3", Reason: ElimCull, FinalRank: 42},
			`{"storeId":"s-3","reason":"Cull","finalRank":42}`,
		},
		{
			"MatchmakingStatus(countdown省略)",
			MatchmakingStatus{WaitingCount: 5, MinPlayers: 20},
			`{"waitingCount":5,"minPlayers":20}`,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := json.Marshal(c.v)
			if err != nil {
				t.Fatalf("marshal: %v", err)
			}
			if string(got) != c.want {
				t.Fatalf("wire mismatch\n got=%s\nwant=%s", got, c.want)
			}
		})
	}
}

// TestCountdownPresent は countdownMs がポインタ有りで出力されることを確認。
func TestCountdownPresent(t *testing.T) {
	cd := 15000
	got, _ := json.Marshal(MatchmakingStatus{WaitingCount: 20, MinPlayers: 20, CountdownMs: &cd})
	want := `{"waitingCount":20,"minPlayers":20,"countdownMs":15000}`
	if string(got) != want {
		t.Fatalf("got=%s want=%s", got, want)
	}
}

// TestEnvelopeRoundTrip は封筒→payload→struct の往復を確認。
func TestEnvelopeRoundTrip(t *testing.T) {
	payload, _ := json.Marshal(PhaseChange{Phase: PhaseLate})
	env := Envelope{Type: TypePhaseChange, Payload: payload}
	raw, _ := json.Marshal(env)

	var back Envelope
	if err := json.Unmarshal(raw, &back); err != nil {
		t.Fatalf("unmarshal envelope: %v", err)
	}
	if back.Type != TypePhaseChange {
		t.Fatalf("type=%s", back.Type)
	}
	var pc PhaseChange
	if err := json.Unmarshal(back.Payload, &pc); err != nil {
		t.Fatalf("unmarshal payload: %v", err)
	}
	if pc.Phase != PhaseLate {
		t.Fatalf("phase=%s", pc.Phase)
	}
}
