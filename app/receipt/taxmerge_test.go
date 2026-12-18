package receipt

import "testing"

// FloCafe resolveTaxComponents merges lines by title and rate
// (main/services/tax-components.ts mergeComponents), also for the nested
// per-item tax_breakdown that orders.ts:2723-2754 writes.
func TestTaxComponentsMergeNestedBreakdown(t *testing.T) {
	bill := Bill{TaxBreakdown: `[[{"title":"GST","rate":10,"amount":60.3}],[{"title":"GST","rate":10,"amount":5.4}]]`}
	got := taxComponents(bill)
	if len(got) != 1 || got[0].Title != "GST" || got[0].Rate != 10 || got[0].Amount != 65.7 {
		t.Fatalf("taxComponents = %+v, want one GST 10%% line of 65.7", got)
	}
}

func TestTaxComponentsMergeSnapshotLines(t *testing.T) {
	bill := Bill{TaxSnapshot: `[{"lines":[{"components":[{"label":"GST","rate":"10","amount":"30.85"}]},{"components":[{"label":"GST","rate":"10","amount":"5.15"}]}]}]`}
	got := taxComponents(bill)
	if len(got) != 1 || got[0].Amount != 36 {
		t.Fatalf("taxComponents = %+v, want one GST line of 36", got)
	}
}
