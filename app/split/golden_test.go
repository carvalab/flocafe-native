package split

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"app/money"
	"app/tax"
)

type goldenSplit struct {
	Cases []goldenCase `json:"cases"`
}

type goldenCase struct {
	ID                  string                          `json:"id"`
	Kind                string                          `json:"kind"`
	Pack                string                          `json:"pack"`
	Tenant              money.Tenant                    `json:"tenant"`
	OrderType           string                          `json:"orderType"`
	Items               []goldenItem                    `json:"items"`
	OrderDiscount       *money.DiscountInput            `json:"orderDiscount"`
	ChargeDefinitions   []money.ChargeDefinition        `json:"chargeDefinitions"`
	ChargeTaxCategories map[string]money.ChargeCategory `json:"chargeTaxCategories"`
	Parts               struct {
		Mode    string    `json:"mode"`
		Count   int       `json:"count"`
		Amounts []float64 `json:"amounts"`
	} `json:"parts"`
	Checks     []goldenCheck `json:"checks"`
	SourceBill goldenBill    `json:"sourceBill"`
	Expected   struct {
		Bill           goldenExpectedBill `json:"bill"`
		PaymentDetails []goldenPayment    `json:"paymentDetails"`
		Steps          []struct {
			Amount        float64       `json:"amount"`
			PaidAmount    float64       `json:"paidAmount"`
			Balance       float64       `json:"balance"`
			PaymentStatus string        `json:"paymentStatus"`
			Payment       goldenPayment `json:"payment"`
		} `json:"steps"`
		Parts   []goldenPart   `json:"parts"`
		Resplit *goldenResplit `json:"resplit"`
	} `json:"expected"`
}

type goldenResplit struct {
	PartIndex         int           `json:"partIndex"`
	SourceBill        goldenPart    `json:"sourceBill"`
	SourceAllocations []goldenAlloc `json:"sourceAllocations"`
	Checks            []goldenCheck `json:"checks"`
	Expected          struct {
		Parts []goldenPart `json:"parts"`
		Group []goldenPart `json:"group"`
	} `json:"expected"`
}

type goldenAlloc struct {
	ItemIndex int `json:"itemIndex"`
	Quantity  int `json:"quantity"`
}

type goldenItem struct {
	ProductID     string  `json:"productId"`
	Name          string  `json:"name"`
	UnitPrice     float64 `json:"unitPrice"`
	Quantity      int     `json:"quantity"`
	TaxCategoryID string  `json:"taxCategoryId"`
	TaxBehavior   string  `json:"taxBehavior"`
}

type goldenCheck struct {
	Label string `json:"label"`
	Items []struct {
		ItemIndex int `json:"itemIndex"`
		Quantity  int `json:"quantity"`
	} `json:"items"`
}

type goldenBill struct {
	Subtotal         float64 `json:"subtotal"`
	TaxAmount        float64 `json:"taxAmount"`
	DiscountAmount   float64 `json:"discountAmount"`
	DeliveryCharge   float64 `json:"deliveryCharge"`
	PackagingCharge  float64 `json:"packagingCharge"`
	ServiceCharge    float64 `json:"serviceCharge"`
	RoundOff         float64 `json:"roundOff"`
	Total            float64 `json:"total"`
	ChargesBreakdown any     `json:"chargesBreakdown"`
	TaxBreakdown     any     `json:"taxBreakdown"`
}

type goldenExpectedBill struct {
	PaidAmount    float64 `json:"paidAmount"`
	Balance       float64 `json:"balance"`
	PaymentStatus string  `json:"paymentStatus"`
}

type goldenPayment struct {
	Method          string  `json:"method"`
	Amount          float64 `json:"amount"`
	RequestedAmount float64 `json:"requestedAmount"`
	AmountOmitted   bool    `json:"amountOmitted"`
	TenderedAmount  float64 `json:"tenderedAmount"`
	ChangeAmount    float64 `json:"changeAmount"`
}

type goldenPart struct {
	Label            string          `json:"label"`
	Subtotal         float64         `json:"subtotal"`
	TaxAmount        float64         `json:"taxAmount"`
	DiscountAmount   float64         `json:"discountAmount"`
	DeliveryCharge   float64         `json:"deliveryCharge"`
	PackagingCharge  float64         `json:"packagingCharge"`
	ServiceCharge    float64         `json:"serviceCharge"`
	RoundOff         float64         `json:"roundOff"`
	Total            float64         `json:"total"`
	Balance          float64         `json:"balance"`
	PaymentStatus    string          `json:"paymentStatus"`
	ChargesBreakdown any             `json:"chargesBreakdown"`
	TaxBreakdown     json.RawMessage `json:"taxBreakdown"`
	TaxSnapshot      string          `json:"taxSnapshot"`
	Items            []struct {
		ItemIndex int `json:"itemIndex"`
		Quantity  int `json:"quantity"`
	} `json:"items"`
}

func sameMoney(t *testing.T, label string, got, want float64, decimals int) {
	t.Helper()
	g := strconv.FormatFloat(got, 'f', decimals, 64)
	w := strconv.FormatFloat(want, 'f', decimals, 64)
	if g != w {
		t.Errorf("%s = %s, want %s", label, g, w)
	}
}

func inputFromCase(c goldenCase) money.Input {
	items := make([]money.ItemInput, len(c.Items))
	for i, it := range c.Items {
		items[i] = money.ItemInput{
			ProductID: it.ProductID, Name: it.Name, UnitPrice: it.UnitPrice, Quantity: it.Quantity,
			TaxCategoryID: it.TaxCategoryID, TaxBehavior: it.TaxBehavior,
		}
	}
	tenant := c.Tenant
	if tenant.BusinessType == "" {
		tenant.BusinessType = "restaurant"
	}
	return money.Input{
		Tenant: tenant, Items: items, OrderType: c.OrderType,
		OrderDiscount: c.OrderDiscount, ChargeDefinitions: c.ChargeDefinitions,
		ChargeTaxCategories: c.ChargeTaxCategories,
	}
}

func flattenTaxBreakdown(raw any, out *[]money.TaxBreakdown) {
	switch v := raw.(type) {
	case []any:
		for _, e := range v {
			flattenTaxBreakdown(e, out)
		}
	case map[string]any:
		amount, _ := v["amount"].(float64)
		rate, _ := v["rate"].(float64)
		title, _ := v["title"].(string)
		*out = append(*out, money.TaxBreakdown{Title: title, Rate: rate, Amount: amount})
	}
}

func mergeTax(list []money.TaxBreakdown) map[string]float64 {
	out := map[string]float64{}
	for _, b := range list {
		key := b.Title + "@" + strconv.FormatFloat(b.Rate, 'f', -1, 64)
		out[key] += b.Amount
	}
	return out
}

func chargeMap(raw any) map[string]map[string]any {
	out := map[string]map[string]any{}
	arr, _ := raw.([]any)
	for _, e := range arr {
		m, _ := e.(map[string]any)
		id, _ := m["id"].(string)
		out[id] = m
	}
	return out
}

func TestGoldenSplitMatchesFloCafe(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "testdata", "golden-split.json"))
	if err != nil {
		t.Fatal(err)
	}
	var gf goldenSplit
	if err := json.Unmarshal(raw, &gf); err != nil {
		t.Fatal(err)
	}
	if len(gf.Cases) < 10 {
		t.Fatalf("golden has %d cases, want 10+", len(gf.Cases))
	}
	kinds := map[string]int{}
	for _, c := range gf.Cases {
		c := c
		kinds[c.Kind]++
		t.Run(c.ID, func(t *testing.T) {
			var pack *tax.CountryPack
			if c.Pack != "" {
				packRaw, err := os.ReadFile(filepath.Join("..", "testdata", "packs", c.Pack+".json"))
				if err != nil {
					t.Fatal(err)
				}
				pack = &tax.CountryPack{}
				if err := json.Unmarshal(packRaw, pack); err != nil {
					t.Fatal(err)
				}
			}
			in := inputFromCase(c)
			in.Pack = pack
			res, err := money.ComputeOrder(in)
			if err != nil {
				t.Fatal(err)
			}
			sb := c.SourceBill
			d := res.Decimals
			sameMoney(t, "source subtotal", res.Subtotal, sb.Subtotal, d)
			sameMoney(t, "source tax", res.TaxAmount, sb.TaxAmount, d)
			sameMoney(t, "source discount", res.OrderDiscount, sb.DiscountAmount, d)
			sameMoney(t, "source service", res.ServiceCharge, sb.ServiceCharge, d)
			sameMoney(t, "source packaging", res.PackagingCharge, sb.PackagingCharge, d)
			sameMoney(t, "source roundOff", res.RoundOff, sb.RoundOff, d)
			sameMoney(t, "source total", res.PayableTotal, sb.Total, d)

			if c.Kind == "payments" {
				testPaymentsGolden(t, c, res)
				return
			}
			testChecksGolden(t, c, res)
			if c.Kind == "resplit" {
				testResplitGolden(t, c, res)
			}
		})
	}
	if kinds["payments"] == 0 || kinds["checks"] == 0 || kinds["resplit"] < 2 {
		t.Fatalf("golden kinds = %v", kinds)
	}
}

func testPaymentsGolden(t *testing.T, c goldenCase, res money.Result) {
	d := res.Decimals
	factor := money.MinorFactor(d)
	amounts := c.Parts.Amounts
	if c.Parts.Mode == "equal" {
		got := EqualShareAmounts(res.PayableTotal, factor, c.Parts.Count)
		if len(got) != len(amounts) {
			t.Fatalf("equal shares = %v, want %v", got, amounts)
		}
		for i := range got {
			sameMoney(t, "equal share "+strconv.Itoa(i), got[i], amounts[i], d)
		}
	}
	state := PaymentState{
		BillID: 1, BillNumber: "INV-TEST", Total: res.PayableTotal,
		PaidAmount: 0, Balance: res.PayableTotal, PaymentStatus: "unpaid", PaymentDetails: "[]",
	}
	now := "2026-01-01 00:00:00"
	var rows []PaymentRecord
	for i, step := range c.Expected.Steps {
		next, rec, err := ApplyPayment(state, step.Amount, factor, now)
		if err != nil {
			t.Fatalf("step %d: %v", i, err)
		}
		state = next
		rows = append(rows, rec)
		sameMoney(t, "step paid", state.PaidAmount, step.PaidAmount, d)
		sameMoney(t, "step balance", state.Balance, step.Balance, d)
		if state.PaymentStatus != step.PaymentStatus {
			t.Errorf("step %d status = %s, want %s", i, state.PaymentStatus, step.PaymentStatus)
		}
	}
	sameMoney(t, "final paid", state.PaidAmount, c.Expected.Bill.PaidAmount, d)
	sameMoney(t, "final balance", state.Balance, c.Expected.Bill.Balance, d)
	if state.PaymentStatus != c.Expected.Bill.PaymentStatus {
		t.Errorf("final status = %s, want %s", state.PaymentStatus, c.Expected.Bill.PaymentStatus)
	}
	if len(rows) != len(c.Expected.PaymentDetails) {
		t.Fatalf("payment rows = %d, want %d", len(rows), len(c.Expected.PaymentDetails))
	}
	for i, want := range c.Expected.PaymentDetails {
		got := rows[i]
		sameMoney(t, "payment amount", got.Amount, want.Amount, d)
		sameMoney(t, "payment requested", got.RequestedAmount, want.RequestedAmount, d)
		sameMoney(t, "payment tendered", got.TenderedAmount, want.TenderedAmount, d)
		sameMoney(t, "payment change", got.ChangeAmount, want.ChangeAmount, d)
		if got.Method != want.Method || got.AmountOmitted != want.AmountOmitted {
			t.Errorf("payment %d = %+v, want %+v", i, got, want)
		}
	}
}

func testChecksGolden(t *testing.T, c goldenCase, res money.Result) {
	d := res.Decimals
	items := make([]SourceItem, len(res.Items))
	for i, it := range res.Items {
		items[i] = SourceItem{
			ID: int64(i + 1), Name: it.Name, Quantity: it.Quantity,
			Subtotal: it.Subtotal, Total: it.Total, TaxAmount: it.TaxAmount,
			Status: "pending",
		}
	}
	bill := SourceBill{
		ID: 1, OrderID: 1, Decimals: d, OrderType: c.OrderType, PaymentStatus: "unpaid",
		Subtotal: res.Subtotal, TaxAmount: res.TaxAmount, DiscountAmount: res.OrderDiscount,
		DeliveryCharge: 0, PackagingCharge: res.PackagingCharge, ServiceCharge: res.ServiceCharge,
		ChargesBreakdown: res.ChargesBreakdown, TaxBreakdown: mustJSON(res.TaxBreakdown),
		TaxSnapshot: res.TaxSnapshot, RoundOff: res.RoundOff, Total: res.PayableTotal,
	}
	checks := make([]CheckInput, len(c.Checks))
	for i, ch := range c.Checks {
		ci := CheckInput{Label: ch.Label}
		for _, it := range ch.Items {
			ci.Items = append(ci.Items, CheckItem{ItemID: int64(it.ItemIndex + 1), Quantity: it.Quantity})
		}
		checks[i] = ci
	}
	parts, err := SplitParts(bill, items, checks)
	if err != nil {
		t.Fatal(err)
	}
	sumTotal := compareParts(t, d, parts, c.Expected.Parts)
	if math.Abs(sumTotal-res.PayableTotal) > 0.000001 {
		t.Errorf("parts total %.6f, want %.6f", sumTotal, res.PayableTotal)
	}
}

func compareParts(t *testing.T, d int, parts []Part, want []goldenPart) float64 {
	t.Helper()
	if len(parts) != len(want) {
		t.Fatalf("parts = %d, want %d", len(parts), len(want))
	}
	sumTotal := 0.0
	for i, w := range want {
		got := parts[i]
		if got.Label != w.Label {
			t.Errorf("part %d label = %q, want %q", i, got.Label, w.Label)
		}
		sameMoney(t, "part subtotal", got.Subtotal, w.Subtotal, d)
		sameMoney(t, "part tax", got.TaxAmount, w.TaxAmount, d)
		sameMoney(t, "part discount", got.DiscountAmount, w.DiscountAmount, d)
		sameMoney(t, "part service", got.ServiceCharge, w.ServiceCharge, d)
		sameMoney(t, "part packaging", got.PackagingCharge, w.PackagingCharge, d)
		sameMoney(t, "part delivery", got.DeliveryCharge, w.DeliveryCharge, d)
		sameMoney(t, "part roundOff", got.RoundOff, w.RoundOff, d)
		sameMoney(t, "part total", got.Total, w.Total, d)
		sameMoney(t, "part balance", got.Balance, w.Balance, d)
		if got.PaymentStatus != w.PaymentStatus {
			t.Errorf("part %d status = %s, want %s", i, got.PaymentStatus, w.PaymentStatus)
		}
		if len(got.Items) != len(w.Items) {
			t.Fatalf("part %d items = %d, want %d", i, len(got.Items), len(w.Items))
		}
		for j, wi := range w.Items {
			if got.Items[j].ItemID != int64(wi.ItemIndex+1) || got.Items[j].Quantity != wi.Quantity {
				t.Errorf("part %d item %d = %+v, want index %d qty %d", i, j, got.Items[j], wi.ItemIndex, wi.Quantity)
			}
		}
		wantCharges := chargeMap(w.ChargesBreakdown)
		gotCharges := parseChargeMaps(t, i, got.ChargesBreakdown)
		if len(gotCharges) != len(wantCharges) {
			t.Errorf("part %d charges = %s, want %v", i, got.ChargesBreakdown, wantCharges)
		}
		for _, gc := range gotCharges {
			id, _ := gc["id"].(string)
			wc, ok := wantCharges[id]
			if !ok {
				t.Errorf("part %d unexpected charge %s", i, id)
				continue
			}
			ga, _ := gc["amount"].(float64)
			wa, _ := wc["amount"].(float64)
			sameMoney(t, "part charge "+id, ga, wa, d)
		}
		var wantBreakdownRaw any
		_ = json.Unmarshal(w.TaxBreakdown, &wantBreakdownRaw)
		var wantBreakdown []money.TaxBreakdown
		flattenTaxBreakdown(wantBreakdownRaw, &wantBreakdown)
		wantMerged := mergeTax(wantBreakdown)
		gotMerged := mergeTax(got.TaxBreakdown)
		if len(wantMerged) != len(gotMerged) {
			t.Errorf("part %d tax breakdown = %v, want %v", i, gotMerged, wantMerged)
		}
		for k, wv := range wantMerged {
			sameMoney(t, "tax breakdown "+k, gotMerged[k], wv, d)
		}
		sumTotal += got.Total
	}
	return sumTotal
}

func parseChargeMaps(t *testing.T, part int, raw string) []map[string]any {
	t.Helper()
	var out []map[string]any
	if strings.TrimSpace(raw) == "" || raw == "null" {
		return out
	}
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		t.Fatalf("part %d charges json: %v", part, err)
	}
	return out
}

// testResplitGolden divides a split child again with the projected items
// FloCafe derives from its bill_items rows, and compares the bills the
// re-split returns with FloCafe's POST /api/bills/:id/split-check output.
func testResplitGolden(t *testing.T, c goldenCase, res money.Result) {
	t.Helper()
	rs := c.Expected.Resplit
	if rs == nil {
		t.Fatal("resplit golden missing")
	}
	d := res.Decimals
	rawItems := make([]SourceItem, len(res.Items))
	for i, it := range res.Items {
		rawItems[i] = SourceItem{
			ID: int64(i + 1), Name: it.Name, Quantity: it.Quantity,
			Subtotal: it.Subtotal, Total: it.Total, Status: "pending",
		}
	}
	allocs := make([]PartItem, len(rs.SourceAllocations))
	for i, a := range rs.SourceAllocations {
		allocs[i] = PartItem{ItemID: int64(a.ItemIndex + 1), Quantity: a.Quantity}
	}
	projected, err := projectSourceItems(rawItems, allocs, d)
	if err != nil {
		t.Fatal(err)
	}
	src := rs.SourceBill
	source := SourceBill{
		ID: 99, OrderID: 1, Decimals: d, OrderType: c.OrderType, PaymentStatus: "unpaid",
		Subtotal: src.Subtotal, TaxAmount: src.TaxAmount, DiscountAmount: src.DiscountAmount,
		DeliveryCharge: src.DeliveryCharge, PackagingCharge: src.PackagingCharge,
		ServiceCharge: src.ServiceCharge, RoundOff: src.RoundOff, Total: src.Total,
		ChargesBreakdown: mustJSON(src.ChargesBreakdown), TaxBreakdown: mustJSON(src.TaxBreakdown),
		TaxSnapshot: src.TaxSnapshot,
	}
	checks := make([]CheckInput, len(rs.Checks))
	for i, ch := range rs.Checks {
		ci := CheckInput{Label: ch.Label}
		for _, it := range ch.Items {
			ci.Items = append(ci.Items, CheckItem{ItemID: int64(it.ItemIndex + 1), Quantity: it.Quantity})
		}
		checks[i] = ci
	}
	parts, err := SplitParts(source, projected, checks)
	if err != nil {
		t.Fatal(err)
	}
	sum := compareParts(t, d, parts, rs.Expected.Parts)
	if math.Abs(sum-src.Total) > 0.000001 {
		t.Errorf("re-split parts total %.6f, want source total %.6f", sum, src.Total)
	}
}

func mustJSON(v any) string {
	b, _ := json.Marshal(v)
	if len(b) == 0 || string(b) == "null" {
		return "[]"
	}
	return string(b)
}
