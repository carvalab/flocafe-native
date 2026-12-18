package money

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"

	"app/tax"

	"github.com/shopspring/decimal"
)

type snapshotComponent struct {
	RuleID            string   `json:"ruleId"`
	Label             string   `json:"label"`
	Type              string   `json:"type"`
	Rate              *string  `json:"rate,omitempty"`
	AmountPer         *string  `json:"amountPer,omitempty"`
	BaseRuleIDs       []string `json:"baseRuleIds"`
	Amount            string   `json:"amount"`
	RoundingRemainder string   `json:"roundingRemainder"`
}

type snapshotLine struct {
	LineID         string              `json:"lineId"`
	CategoryID     *string             `json:"categoryId"`
	CategorySource string              `json:"categorySource"`
	TaxBehavior    string              `json:"taxBehavior"`
	GrossAmount    string              `json:"grossAmount"`
	TaxableBase    string              `json:"taxableBase"`
	TaxAmount      string              `json:"taxAmount"`
	Components     []snapshotComponent `json:"components"`
}

type snapshotData struct {
	PackID               string              `json:"packId"`
	PackVersion          string              `json:"packVersion"`
	EffectiveFrom        string              `json:"effectiveFrom"`
	TaxRounding          tax.TaxRounding     `json:"taxRounding"`
	PayableRounding      tax.PayableRounding `json:"payableRounding"`
	AppliedRuleIDs       []string            `json:"appliedRuleIds"`
	Lines                []snapshotLine      `json:"lines"`
	Country              string              `json:"country,omitempty"`
	Currency             string              `json:"currency,omitempty"`
	ChargeKind           string              `json:"chargeKind,omitempty"`
	ConfiguredCategoryID string              `json:"configuredCategoryId,omitempty"`
}

type itemTaxResult struct {
	TaxAmount    float64
	TaxBreakdown []TaxBreakdown
	TaxType      string
	Snapshot     string
}

type chargeTaxSummary struct {
	TaxAmount          float64
	ExclusiveTaxAmount float64
	Breakdowns         [][]TaxBreakdown
	SnapshotJSON       []string
}

func toSnapshot(s tax.Snapshot, country, currency, lineIDOverride string) snapshotData {
	lines := make([]snapshotLine, 0, len(s.Lines))
	for _, l := range s.Lines {
		comps := make([]snapshotComponent, 0, len(l.Components))
		for _, c := range l.Components {
			comps = append(comps, snapshotComponent{
				RuleID: c.RuleID, Label: c.Label, Type: c.Type, Rate: c.Rate, AmountPer: c.AmountPer,
				BaseRuleIDs: c.BaseRuleIDs, Amount: c.Amount, RoundingRemainder: c.RoundingRemainder,
			})
		}
		lineID := l.LineID
		if lineIDOverride != "" {
			lineID = lineIDOverride
		}
		lines = append(lines, snapshotLine{
			LineID: lineID, CategoryID: l.CategoryID, CategorySource: l.CategorySource,
			TaxBehavior: l.TaxBehavior, GrossAmount: l.GrossAmount, TaxableBase: l.TaxableBase,
			TaxAmount: l.TaxAmount, Components: comps,
		})
	}
	return snapshotData{
		PackID: s.PackID, PackVersion: s.PackVersion, EffectiveFrom: s.EffectiveFrom,
		TaxRounding: s.TaxRounding, PayableRounding: s.PayableRounding,
		AppliedRuleIDs: s.AppliedRuleIDs, Lines: lines, Country: country, Currency: currency,
	}
}

func breakdownFrom(line tax.LineResult) []TaxBreakdown {
	out := []TaxBreakdown{}
	for _, c := range line.Components {
		rate, _ := strconv.ParseFloat(valueOrZero(c.Rate), 64)
		amount, _ := strconv.ParseFloat(c.Amount, 64)
		out = append(out, TaxBreakdown{Title: c.Label, Rate: rate, Amount: amount})
	}
	return out
}

func valueOrZero(p *string) string {
	if p == nil {
		return "0"
	}
	return *p
}

// calculateDocumentTaxes mirrors main/services/tax.ts calculateDocumentTaxes.
func calculateDocumentTaxes(tenant Tenant, pack *tax.CountryPack, items []ItemInput, lineSubtotals []float64, chargeContext map[string]any) ([]itemTaxResult, chargeTaxSummary, error) {
	itemResults := make([]itemTaxResult, len(items))
	for i := range itemResults {
		itemResults[i] = itemTaxResult{TaxType: "none", TaxBreakdown: []TaxBreakdown{}}
	}
	chargeTaxes := chargeTaxSummary{Breakdowns: [][]TaxBreakdown{}, SnapshotJSON: []string{}}
	if !tenant.TaxesEnabled || (len(items) == 0 && chargeContext == nil) {
		return itemResults, chargeTaxes, nil
	}
	if pack == nil {
		return nil, chargeTaxes, errors.New("Tax calculation failed: no active tax pack for country " + tenant.Country)
	}
	type itemEntry struct {
		itemIndex int
		taxable   float64
		line      tax.LineInput
	}
	var itemEntries []itemEntry
	for idx, item := range items {
		taxCategoryID := item.TaxCategoryID
		if taxCategoryID == "" && item.MerchantCategoryID == "" {
			continue
		}
		if lineSubtotals[idx] < 0 {
			continue
		}
		lineID := item.LineID
		if lineID == "" {
			lineID = fmt.Sprintf("line-%04d", idx+1)
		}
		behavior := item.TaxBehavior
		if behavior == "" {
			behavior = "country_default"
		}
		itemEntries = append(itemEntries, itemEntry{
			itemIndex: idx, taxable: lineSubtotals[idx],
			line: tax.LineInput{
				LineID: lineID, Kind: "product", Quantity: "1",
				UnitPrice: jsNumberString(lineSubtotals[idx]), MerchantCategoryID: item.MerchantCategoryID,
				ProductCategoryID: taxCategoryID, TaxBehavior: behavior,
			},
		})
	}
	type chargeEntry struct {
		kind       string
		amount     float64
		categoryID string
	}
	var activeCharges []chargeEntry
	if chargeContext != nil {
		for _, kind := range []string{"packaging", "delivery", "service_charge"} {
			amountKey := kind + "_charge"
			if kind == "service_charge" {
				amountKey = "service_charge"
			}
			amount := numberOf(chargeContext[amountKey])
			cat := stringOf(chargeContext[kind+"_tax_category_id"])
			if amount > 0 && cat != "" {
				activeCharges = append(activeCharges, chargeEntry{kind: kind, amount: amount, categoryID: cat})
			}
		}
	}
	if len(activeCharges) > 0 && pack == nil {
		return nil, chargeTaxes, errors.New("Tax calculation failed: no active tax pack for country " + tenant.Country)
	}
	allLines := make([]tax.LineInput, 0, len(itemEntries)+len(activeCharges))
	for _, e := range itemEntries {
		allLines = append(allLines, e.line)
	}
	for _, c := range activeCharges {
		allLines = append(allLines, tax.LineInput{
			LineID: "charge:" + c.kind, Kind: c.kind, Quantity: "1",
			UnitPrice: jsNumberString(c.amount), MerchantCategoryID: c.categoryID,
			TaxBehavior: "country_default",
		})
	}
	if len(allLines) == 0 {
		return itemResults, chargeTaxes, nil
	}
	var customer *tax.Customer
	calc, err := tax.Calculate(tax.Input{
		Pack: *pack, Currency: tenant.Currency, Country: tenant.Country,
		BusinessType: tenant.BusinessType, StoreStateCode: tenant.StateCode,
		Customer: customer, Lines: allLines,
	})
	if err != nil {
		return nil, chargeTaxes, fmt.Errorf("Tax calculation failed: %w", err)
	}
	for k, entry := range itemEntries {
		line := calc.Lines[k]
		if line.TaxBehavior != "exempt" && len(line.Components) == 0 {
			return nil, chargeTaxes, fmt.Errorf("Tax calculation failed: no tax rules apply to category %s for business type %s", valueOrZero(line.CategoryID), tenant.BusinessType)
		}
		taxAmount, _ := strconv.ParseFloat(line.TaxAmount, 64)
		taxType := line.TaxBehavior
		if taxType == "exempt" {
			taxType = "none"
		}
		snap := toSnapshot(calc.Snapshot, tenant.Country, tenant.Currency, "")
		snap.Lines = []snapshotLine{snap.Lines[k]}
		snapJSON, _ := json.Marshal(snap)
		itemResults[entry.itemIndex] = itemTaxResult{
			TaxAmount: taxAmount, TaxBreakdown: breakdownFrom(line),
			TaxType: taxType, Snapshot: string(snapJSON),
		}
	}
	var chargeAmount, chargeExclusive decimal.Decimal
	for idx, c := range activeCharges {
		k := len(itemEntries) + idx
		line := calc.Lines[k]
		if line.TaxBehavior != "exempt" && len(line.Components) == 0 {
			return nil, chargeTaxes, fmt.Errorf("Tax calculation failed: no tax rules apply to %s category %s", c.kind, valueOrZero(line.CategoryID))
		}
		lineTax, _ := decimal.NewFromString(line.TaxAmount)
		chargeAmount = chargeAmount.Add(lineTax)
		if line.TaxBehavior != "inclusive" {
			chargeExclusive = chargeExclusive.Add(lineTax)
		}
		chargeTaxes.Breakdowns = append(chargeTaxes.Breakdowns, breakdownFrom(line))
		snap := toSnapshot(calc.Snapshot, "", "", "")
		snap.Lines = []snapshotLine{snap.Lines[k]}
		snap.ChargeKind = c.kind
		snap.ConfiguredCategoryID = c.categoryID
		snapJSON, _ := json.Marshal(snap)
		chargeTaxes.SnapshotJSON = append(chargeTaxes.SnapshotJSON, string(snapJSON))
	}
	chargeTaxes.TaxAmount = chargeAmount.InexactFloat64()
	chargeTaxes.ExclusiveTaxAmount = chargeExclusive.InexactFloat64()
	return itemResults, chargeTaxes, nil
}

func numberOf(v any) float64 {
	switch x := v.(type) {
	case float64:
		return x
	case float32:
		return float64(x)
	case int:
		return float64(x)
	case int64:
		return float64(x)
	case decimal.Decimal:
		f, _ := x.Float64()
		return f
	case nil:
		return 0
	default:
		return 0
	}
}

func stringOf(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}
