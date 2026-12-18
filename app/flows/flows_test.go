package flows

import (
	"encoding/json"
	"errors"
	"os"
	"reflect"
	"sort"
	"strings"
	"testing"

	"app/machine"
)

func TestDefinitionsValidate(t *testing.T) {
	cases := []struct {
		name string
		err  error
	}{
		{"order", Order.Validate()},
		{"item", Item.Validate()},
		{"bill", Bill.Validate()},
		{"cashsession", CashSession.Validate()},
		{"pairing", Pairing.Validate()},
		{"table", Table.Validate()},
	}
	for _, tc := range cases {
		if tc.err != nil {
			t.Errorf("%s: %v", tc.name, tc.err)
		}
	}
}

func TestOrderUserEdgesMatchFloCafeOracle(t *testing.T) {
	data, err := os.ReadFile("testdata/flocafe-order-transitions.json")
	if err != nil {
		t.Fatalf("read oracle: %v", err)
	}
	var want map[string][]string
	if err := json.Unmarshal(data, &want); err != nil {
		t.Fatalf("parse oracle: %v", err)
	}
	userEvents := map[string]bool{
		"prepare": true, "ready": true, "serve": true, "complete": true, "cancel": true,
	}
	got := map[string][]string{}
	for _, s := range Order.States {
		got[s] = []string{}
	}
	for _, tr := range Order.T {
		if !userEvents[tr.Event] {
			continue
		}
		for _, from := range tr.From {
			got[from] = append(got[from], tr.To)
		}
	}
	for k := range got {
		sort.Strings(got[k])
	}
	for k := range want {
		sort.Strings(want[k])
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Order user edges differ from FloCafe VALID_TRANSITIONS:\ngot  %v\nwant %v", got, want)
	}
}

func TestOddEdgesReferenceRealTransitions(t *testing.T) {
	if len(oddEdges) == 0 {
		t.Fatal("oddEdges is empty")
	}
	defs := map[string][]edgeRef{
		"order":       edgeRefs(Order),
		"item":        edgeRefs(Item),
		"bill":        edgeRefs(Bill),
		"cashsession": edgeRefs(CashSession),
		"pairing":     edgeRefs(Pairing),
		"table":       edgeRefs(Table),
	}
	for _, oe := range oddEdges {
		if !strings.HasPrefix(oe.Ref, "FloCafe ") {
			t.Errorf("odd edge %s %s->%s: ref %q must start with FloCafe", oe.Event, oe.From, oe.To, oe.Ref)
		}
		found := false
		for _, r := range defs[oe.Flow] {
			if r.Event == oe.Event && r.From == oe.From && r.To == oe.To {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("odd edge %s %s->%s (%s) is not a transition in %s", oe.Event, oe.From, oe.To, oe.Flow, oe.Flow)
		}
	}
}

type edgeRef struct{ Event, From, To string }

func edgeRefs[C any](d machine.Def[C]) []edgeRef {
	var out []edgeRef
	for _, tr := range d.T {
		for _, from := range tr.From {
			out = append(out, edgeRef{tr.Event, from, tr.To})
		}
	}
	return out
}

func TestOrderGuards(t *testing.T) {
	ctx := OrderCtx{PaymentSettled: true, KitchenDelivered: true, CanCancelItem: true}
	if reasons := Order.Check("pending", ctx, machine.Event{Name: "prepare"}); len(reasons) != 0 {
		t.Fatalf("prepare refused: %v", reasons)
	}
	// Unreleased scheduled order refuses prepare.
	reasons := Order.Check("pending", OrderCtx{Unreleased: true}, machine.Event{Name: "prepare"})
	if len(reasons) == 0 || reasons[0].Code != "order_not_released" {
		t.Fatalf("unreleased reasons = %v, want order_not_released", reasons)
	}
	// Complete with unsettled payment needs manager PIN (override allowed).
	reasons = Order.Check("served", OrderCtx{PaymentSettled: false, KitchenDelivered: true}, machine.Event{Name: "complete"})
	if len(reasons) == 0 || reasons[0].Code != "manager_pin_required" {
		t.Fatalf("complete reasons = %v, want manager_pin_required", reasons)
	}
	if reasons := Order.Check("served", OrderCtx{PaymentSettled: false, KitchenDelivered: true, ManagerPIN: true}, machine.Event{Name: "complete"}); len(reasons) != 0 {
		t.Fatalf("complete with PIN refused: %v", reasons)
	}
	// Scheduled cancel with collected funds needs a refund first, even with PIN.
	reasons = Order.Check("pending", OrderCtx{Scheduled: true, CollectedFunds: true, ManagerPIN: true, CanCancelItem: true}, machine.Event{Name: "cancel"})
	if len(reasons) == 0 || reasons[0].Code != "refund_required_before_cancel" {
		t.Fatalf("scheduled cancel reasons = %v, want refund_required_before_cancel", reasons)
	}
	// Ordinary cancel with collected funds and no PIN refuses.
	reasons = Order.Check("served", OrderCtx{CollectedFunds: true, InProgress: true, CanCancelItem: true}, machine.Event{Name: "cancel"})
	if len(reasons) == 0 || reasons[0].Code != "manager_pin_required" {
		t.Fatalf("cancel reasons = %v, want manager_pin_required", reasons)
	}
}

func TestItemGuards(t *testing.T) {
	kds := ItemCtx{RequiresKitchen: true, ParentReleased: true, CanKitchenUpdate: true}
	if reasons := Item.Check("pending", kds, machine.Event{Name: "start_preparing"}); len(reasons) != 0 {
		t.Fatalf("kds prepare refused: %v", reasons)
	}
	reasons := Item.Check("pending", ItemCtx{RequiresKitchen: false, ParentReleased: true, CanKitchenUpdate: true}, machine.Event{Name: "start_preparing"})
	if len(reasons) == 0 || reasons[0].Code != "non_kitchen_item" {
		t.Fatalf("non kitchen reasons = %v, want non_kitchen_item", reasons)
	}
	// Backward KDS move is allowed (odd move mirrored).
	if reasons := Item.Check("served", kds, machine.Event{Name: "reset_pending"}); len(reasons) != 0 {
		t.Fatalf("served->pending refused: %v", reasons)
	}
	// Restore sends kitchen items to pending and ready-made items to served.
	next, _, _, err := Item.Apply("cancelled", ItemCtx{RequiresKitchen: true, ParentReleased: true, CanRestore: true}, machine.Event{Name: "restore"})
	if err != nil || next != "pending" {
		t.Fatalf("restore kitchen = %q, %v; want pending", next, err)
	}
	next, _, _, err = Item.Apply("cancelled", ItemCtx{RequiresKitchen: false, ParentReleased: true, CanRestore: true}, machine.Event{Name: "restore"})
	if err != nil || next != "served" {
		t.Fatalf("restore ready-made = %q, %v; want served", next, err)
	}
	// Void needs permission and manager PIN.
	reasons = Item.Check("preparing", ItemCtx{CanVoid: true}, machine.Event{Name: "void"})
	if len(reasons) == 0 || reasons[0].Code != "manager_pin_required" {
		t.Fatalf("void reasons = %v, want manager_pin_required", reasons)
	}
}

func TestBillGuardsAndRefund(t *testing.T) {
	ctx := BillCtx{BalanceCents: 1000, RefundableCents: 0, KitchenDelivered: true}
	state, _, _, err := Bill.Apply("unpaid", ctx, machine.Event{Name: "pay", Data: AmountData{AmountCents: 400}})
	if err != nil || state != "partial" {
		t.Fatalf("partial pay = %q, %v", state, err)
	}
	state, _, _, err = Bill.Apply("unpaid", ctx, machine.Event{Name: "pay", Data: AmountData{AmountCents: 1000}})
	if err != nil || state != "paid" {
		t.Fatalf("full pay = %q, %v", state, err)
	}
	reasons := Bill.Check("unpaid", BillCtx{BalanceCents: 1000, KitchenDelivered: false}, machine.Event{Name: "pay", Data: AmountData{AmountCents: 1000}})
	if len(reasons) == 0 || reasons[0].Code != "kitchen_undelivered" {
		t.Fatalf("pay reasons = %v, want kitchen_undelivered", reasons)
	}
	// Refund full -> refunded, partial -> partially_refunded.
	state, _, _, err = Bill.Apply("paid", BillCtx{RefundableCents: 1000, KitchenDelivered: true}, machine.Event{Name: "refund", Data: AmountData{AmountCents: 400}})
	if err != nil || state != "partially_refunded" {
		t.Fatalf("partial refund = %q, %v", state, err)
	}
	state, _, _, err = Bill.Apply("paid", BillCtx{RefundableCents: 1000, KitchenDelivered: true}, machine.Event{Name: "refund", Data: AmountData{AmountCents: 1000}})
	if err != nil || state != "refunded" {
		t.Fatalf("full refund = %q, %v", state, err)
	}
	// Recalc reverse move paid -> unpaid is mirrored.
	state, _, _, err = Bill.Apply("paid", BillCtx{KitchenDelivered: true}, machine.Event{Name: "recalc", Data: RecalcData{ZeroTotal: true, ZeroClosed: true}})
	if err != nil || state != "unpaid" {
		t.Fatalf("recalc paid->unpaid = %q, %v", state, err)
	}
}

func TestCashSessionAndPairing(t *testing.T) {
	state, _, _, err := CashSession.Apply("open", CashSessionCtx{}, machine.Event{Name: "close"})
	if err != nil || state != "closed" {
		t.Fatalf("close = %q, %v", state, err)
	}
	reasons := CashSession.Check("open", CashSessionCtx{Stale: true, HasActivity: true}, machine.Event{Name: "auto_close"})
	if len(reasons) == 0 || reasons[0].Code != "session_has_activity" {
		t.Fatalf("auto_close reasons = %v, want session_has_activity", reasons)
	}
	state, _, _, err = CashSession.Apply("open", CashSessionCtx{Stale: true}, machine.Event{Name: "auto_close"})
	if err != nil || state != "closed" {
		t.Fatalf("auto_close = %q, %v", state, err)
	}
	// Pairing: wrong fingerprint refuses, good pair returns token effect.
	reasons = Pairing.Check("pairing", PairingCtx{HostIDValid: true, PINValid: true}, machine.Event{Name: "pair"})
	if len(reasons) == 0 || reasons[0].Code != "fingerprint_mismatch" {
		t.Fatalf("pair reasons = %v, want fingerprint_mismatch", reasons)
	}
	state, _, effects, err := Pairing.Apply("pairing", PairingCtx{FingerprintMatch: true, HostIDValid: true, PINValid: true}, machine.Event{Name: "pair"})
	if err != nil || state != "paired" || len(effects) != 1 || effects[0].Kind != "issue_device_token" {
		t.Fatalf("pair = %q effects=%v err=%v", state, effects, err)
	}
}

func TestRefusalCodeIsStable(t *testing.T) {
	_, _, _, err := Pairing.Apply("unpaired", PairingCtx{}, machine.Event{Name: "pair"})
	var refusal *machine.RefusalError
	if !errors.As(err, &refusal) || refusal.Code() != "event_not_allowed" {
		t.Fatalf("err = %v, want event_not_allowed", err)
	}
}
