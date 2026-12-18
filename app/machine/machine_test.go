package machine

import (
	"errors"
	"strings"
	"testing"
)

type billCtx struct {
	Paid  int
	Total int
}

type payData struct {
	Amount int
}

func billDef() Def[billCtx] {
	return Def[billCtx]{
		ID:      "bill",
		Initial: "unpaid",
		States:  []string{"unpaid", "partial", "paid", "refunded"},
		T: []T[billCtx]{
			{
				Event: "pay", From: []string{"unpaid"}, To: "partial",
				Guard: func(c billCtx, e Event) error {
					d, ok := e.Data.(payData)
					if !ok || d.Amount <= 0 {
						return Reason{Code: "bad_amount", Message: "payment amount must be positive"}
					}
					if c.Paid+d.Amount >= c.Total {
						return Reason{Code: "not_partial", Message: "payment settles the bill"}
					}
					return nil
				},
				Update: func(c billCtx, e Event) (billCtx, []Effect) {
					d := e.Data.(payData)
					c.Paid += d.Amount
					return c, []Effect{{Kind: "receipt", Data: d}}
				},
			},
			{
				Event: "pay", From: []string{"unpaid", "partial"}, To: "paid",
				Guard: func(c billCtx, e Event) error {
					d, ok := e.Data.(payData)
					if !ok || d.Amount <= 0 {
						return Reason{Code: "bad_amount", Message: "payment amount must be positive"}
					}
					if c.Paid+d.Amount < c.Total {
						return Reason{Code: "short_payment", Message: "payment does not settle the bill"}
					}
					return nil
				},
				Update: func(c billCtx, e Event) (billCtx, []Effect) {
					d := e.Data.(payData)
					c.Paid += d.Amount
					return c, []Effect{{Kind: "bill_paid", Data: d}}
				},
			},
			{
				Event: "refund", From: []string{"paid"}, To: "refunded",
				Update: func(c billCtx, e Event) (billCtx, []Effect) {
					c.Paid = 0
					return c, []Effect{{Kind: "refund"}}
				},
			},
		},
	}
}

func TestCheckAllowsUnconditionalTransition(t *testing.T) {
	d := billDef()
	if got := d.Check("paid", billCtx{Paid: 100, Total: 100}, Event{Name: "refund"}); len(got) != 0 {
		t.Fatalf("Check returned %v, want no reasons", got)
	}
}

func TestRefusedEventIsAnErrorWithReasonCode(t *testing.T) {
	d := billDef()
	state, ctx, effects, err := d.Apply("paid", billCtx{Paid: 100, Total: 100}, Event{Name: "pay", Data: payData{Amount: 50}})
	if err == nil {
		t.Fatal("Apply allowed pay on a paid bill")
	}
	if state != "paid" || ctx.Paid != 100 || len(effects) != 0 {
		t.Fatalf("refused Apply changed result: state=%q ctx=%+v effects=%v", state, ctx, effects)
	}
	var refusal *RefusalError
	if !errors.As(err, &refusal) {
		t.Fatalf("error is %T, want *RefusalError", err)
	}
	if refusal.Code() != "event_not_allowed" {
		t.Fatalf("code = %q, want event_not_allowed", refusal.Code())
	}
}

func TestGuardRefusalIsVisibleInCheck(t *testing.T) {
	d := billDef()
	reasons := d.Check("unpaid", billCtx{Paid: 0, Total: 100}, Event{Name: "pay", Data: payData{Amount: 0}})
	if len(reasons) == 0 {
		t.Fatal("Check allowed a payment of zero")
	}
	for _, r := range reasons {
		if r.Code != "bad_amount" {
			t.Fatalf("reason code = %q, want bad_amount", r.Code)
		}
	}
}

func TestFirstMatchingGuardWins(t *testing.T) {
	d := billDef()
	ctx := billCtx{Paid: 0, Total: 100}

	state, next, effects, err := d.Apply("unpaid", ctx, Event{Name: "pay", Data: payData{Amount: 40}})
	if err != nil {
		t.Fatalf("partial pay failed: %v", err)
	}
	if state != "partial" || next.Paid != 40 || len(effects) != 1 || effects[0].Kind != "receipt" {
		t.Fatalf("partial pay gave state=%q ctx=%+v effects=%v", state, next, effects)
	}

	state, next, effects, err = d.Apply("unpaid", ctx, Event{Name: "pay", Data: payData{Amount: 100}})
	if err != nil {
		t.Fatalf("full pay failed: %v", err)
	}
	if state != "paid" || next.Paid != 100 || len(effects) != 1 || effects[0].Kind != "bill_paid" {
		t.Fatalf("full pay gave state=%q ctx=%+v effects=%v", state, next, effects)
	}
}

func TestApplyIsPure(t *testing.T) {
	d := billDef()
	ctx := billCtx{Paid: 10, Total: 100}
	_, next, _, err := d.Apply("partial", ctx, Event{Name: "pay", Data: payData{Amount: 90}})
	if err != nil {
		t.Fatalf("pay failed: %v", err)
	}
	if ctx.Paid != 10 || ctx.Total != 100 {
		t.Fatalf("input context changed: %+v", ctx)
	}
	if next.Paid != 100 {
		t.Fatalf("next context = %+v, want Paid 100", next)
	}
}

func TestApplyRefusalRunsNoUpdate(t *testing.T) {
	called := false
	d := Def[int]{
		ID: "one", Initial: "a", States: []string{"a", "b"},
		T: []T[int]{{
			Event: "go", From: []string{"a"}, To: "b",
			Guard:  func(int, Event) error { return Reason{Code: "no", Message: "not now"} },
			Update: func(c int, _ Event) (int, []Effect) { called = true; return c + 1, nil },
		}},
	}
	state, ctx, _, err := d.Apply("a", 1, Event{Name: "go"})
	if err == nil || state != "a" || ctx != 1 || called {
		t.Fatalf("refusal: state=%q ctx=%d called=%v err=%v", state, ctx, called, err)
	}
	var refusal *RefusalError
	if !errors.As(err, &refusal) || refusal.Code() != "no" {
		t.Fatalf("refusal = %v, want code no", err)
	}
}

func TestRestoreFromPlainStateString(t *testing.T) {
	d := billDef()
	state, ctx, _, err := d.Apply("partial", billCtx{Paid: 40, Total: 100}, Event{Name: "pay", Data: payData{Amount: 60}})
	if err != nil {
		t.Fatalf("restore + pay failed: %v", err)
	}
	if state != "paid" || ctx.Paid != 100 {
		t.Fatalf("got state=%q ctx=%+v", state, ctx)
	}
}

func TestMermaidStartsAtInitial(t *testing.T) {
	d := billDef()
	out := d.Mermaid()
	if !strings.Contains(out, "[*] --> unpaid") {
		t.Fatalf("Mermaid does not start at Initial:\n%s", out)
	}
	if strings.Contains(out, "#") {
		t.Fatalf("Mermaid leaks internal looplab event names:\n%s", out)
	}
	if !strings.Contains(out, "unpaid --> partial: pay") {
		t.Fatalf("Mermaid misses a guarded transition:\n%s", out)
	}
	if strings.Contains(out, "[*] --> paid") {
		t.Fatalf("Mermaid starts at another state:\n%s", out)
	}
	// Applying an event must not change the diagram.
	_, _, _, _ = d.Apply("paid", billCtx{Paid: 100, Total: 100}, Event{Name: "refund"})
	if got := d.Mermaid(); got != out {
		t.Fatalf("Mermaid changed after Apply:\n%s", got)
	}
}

func TestMermaidEveryFlow(t *testing.T) {
	for _, d := range []Def[billCtx]{billDef()} {
		if err := d.Validate(); err != nil {
			t.Fatalf("Validate: %v", err)
		}
		if !strings.HasPrefix(d.Mermaid(), "stateDiagram-v2\n") {
			t.Fatalf("unexpected Mermaid header: %q", d.Mermaid())
		}
	}
}

func TestMermaidDoesNotLeakSuffixedEventNames(t *testing.T) {
	d := Def[int]{
		ID: "nested", Initial: "a", States: []string{"a", "b", "c"},
		T: []T[int]{
			{Event: "ready", From: []string{"a"}, To: "b"},
			{Event: "reconcile_ready", From: []string{"a"}, To: "c"},
			{Event: "reconcile_ready", From: []string{"b"}, To: "c"},
		},
	}
	if err := d.Validate(); err != nil {
		t.Fatal(err)
	}
	out := d.Mermaid()
	if strings.Contains(out, "#") || strings.Contains(out, "reconcile_ready1") {
		t.Fatalf("Mermaid leaked internal event names:\n%s", out)
	}
	if !strings.Contains(out, "a --> c: reconcile_ready") {
		t.Fatalf("Mermaid missing reconcile_ready edge:\n%s", out)
	}
}

func TestValidateAllowsReadOnlyLegacyState(t *testing.T) {
	d := Def[int]{
		ID: "legacy", Initial: "a", States: []string{"a", "b"}, Legacy: []string{"b"},
		T: []T[int]{
			{Event: "go", From: []string{"a"}, To: "a"},
			{Event: "refund", From: []string{"b"}, To: "a"},
		},
	}
	if err := d.Validate(); err != nil {
		t.Fatalf("legacy read-only state rejected: %v", err)
	}
	next, _, _, err := d.Apply("b", 0, Event{Name: "refund"})
	if err != nil || next != "a" {
		t.Fatalf("Apply from legacy = %q, %v", next, err)
	}
}

func TestValidateCatchesBadState(t *testing.T) {
	cases := []struct {
		name string
		def  Def[int]
	}{
		{"unknown target", Def[int]{ID: "x", Initial: "a", States: []string{"a"},
			T: []T[int]{{Event: "go", From: []string{"a"}, To: "b"}}}},
		{"unknown source", Def[int]{ID: "x", Initial: "a", States: []string{"a", "b"},
			T: []T[int]{{Event: "go", From: []string{"z"}, To: "b"}}}},
		{"initial not a state", Def[int]{ID: "x", Initial: "a", States: []string{"b"},
			T: []T[int]{{Event: "go", From: []string{"b"}, To: "b"}}}},
		{"unreachable state", Def[int]{ID: "x", Initial: "a", States: []string{"a", "b"},
			T: []T[int]{{Event: "go", From: []string{"a"}, To: "a"}}}},
		{"duplicate state", Def[int]{ID: "x", Initial: "a", States: []string{"a", "a"},
			T: []T[int]{{Event: "go", From: []string{"a"}, To: "a"}}}},
		{"duplicate transition", Def[int]{ID: "x", Initial: "a", States: []string{"a", "b"},
			T: []T[int]{
				{Event: "go", From: []string{"a"}, To: "b"},
				{Event: "go", From: []string{"a"}, To: "b"},
			}}},
		{"transition targets legacy", Def[int]{ID: "x", Initial: "a", States: []string{"a", "b"}, Legacy: []string{"b"},
			T: []T[int]{{Event: "go", From: []string{"a"}, To: "b"}}}},
		{"unknown legacy state", Def[int]{ID: "x", Initial: "a", States: []string{"a"}, Legacy: []string{"b"},
			T: []T[int]{{Event: "go", From: []string{"a"}, To: "a"}}}},
	}
	for _, tc := range cases {
		if err := tc.def.Validate(); err == nil {
			t.Errorf("%s: Validate accepted an invalid definition", tc.name)
		}
	}
	if err := billDef().Validate(); err != nil {
		t.Fatalf("billDef is invalid: %v", err)
	}
}
