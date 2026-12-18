package settings

import (
	"math"
	"testing"
)

// TestSampleTicketTotalsAreConsistent: the Settings preview sample is built
// through app/money, so its line amounts add up to the subtotal and the total
// matches the tax mode (docs/REPORT.md gap: 837.50 of lines vs 500.00 subtotal).
func TestSampleTicketTotalsAreConsistent(t *testing.T) {
	copyDB(t)
	cases := []struct {
		name string
		tax  Tax
	}{
		{"tax off", Tax{Mode: "off", Rate: "0"}},
		{"tax exclusive", Tax{Mode: "exclusive", Rate: "21"}},
		{"tax inclusive", Tax{Mode: "inclusive", Rate: "10"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if _, err := Save(Settings{
				Business: Business{Name: "Demo Cafe", Currency: "INR"},
				Tax:      c.tax,
				Printer:  Printer{PaperWidth: "cols-32", ProfileID: "xprinter-xp-v320m-v330m"},
			}); err != nil {
				t.Fatal(err)
			}
			s, err := Get()
			if err != nil {
				t.Fatal(err)
			}
			order, bill, _, _, err := sampleTicket(s)
			if err != nil {
				t.Fatal(err)
			}
			if len(order.Items) < 2 || bill.Subtotal <= 0 {
				t.Fatalf("sample items = %d, subtotal = %v", len(order.Items), bill.Subtotal)
			}
			lineSum := 0.0
			unitSum := 0.0
			for _, it := range order.Items {
				lineSum += it.Total
				unitSum += it.UnitPrice * it.Quantity
			}
			if math.Abs(unitSum-bill.Subtotal) > 0.005 {
				t.Errorf("sum of unit price x quantity = %.2f, bill subtotal = %.2f", unitSum, bill.Subtotal)
			}
			wantTotal := bill.Subtotal + bill.TaxAmount + bill.ServiceCharge + bill.PackagingCharge + bill.DeliveryCharge
			if c.tax.Mode == "inclusive" {
				wantTotal = bill.Subtotal + bill.ServiceCharge + bill.PackagingCharge + bill.DeliveryCharge
			}
			if math.Abs(wantTotal-bill.Total) > 0.005 {
				t.Errorf("bill total = %.2f, want %.2f (subtotal %.2f, tax %.2f)", bill.Total, wantTotal, bill.Subtotal, bill.TaxAmount)
			}
			if c.tax.Mode == "exclusive" && bill.TaxAmount <= 0 {
				t.Errorf("exclusive tax sample has tax amount %.2f", bill.TaxAmount)
			}
			if c.tax.Mode == "off" && (bill.TaxAmount != 0 || math.Abs(lineSum-bill.Total) > 0.005) {
				t.Errorf("tax off: line sum %.2f, tax %.2f, total %.2f", lineSum, bill.TaxAmount, bill.Total)
			}
			if c.tax.Mode == "inclusive" && math.Abs(lineSum-bill.Total) > 0.005 {
				t.Errorf("inclusive: line sum %.2f, total %.2f", lineSum, bill.Total)
			}
			if c.tax.Mode == "exclusive" && math.Abs(lineSum-bill.Total) > 0.005 {
				t.Errorf("exclusive: line sum %.2f, total %.2f", lineSum, bill.Total)
			}
			if bill.TaxBreakdown == "" || bill.TaxBreakdown == "[]" {
				if bill.TaxAmount != 0 {
					t.Errorf("tax breakdown missing while tax amount = %.2f", bill.TaxAmount)
				}
			}
			if bill.PaymentDetails == "" {
				t.Errorf("sample payment details are empty")
			}
		})
	}
}
