// Package money is the one place for order money math. It ports FloCafe's
// shared/charges.ts, main/services/tax.ts (document taxes, rollup) and the
// order totals pipeline from main/services/orders.ts at c71c7e10.
package money

import (
	"encoding/json"
	"fmt"
	"math"

	"app/tax"

	"github.com/shopspring/decimal"
)

type Tenant struct {
	Country      string `json:"country"`
	BusinessType string `json:"business_type"`
	StateCode    string `json:"state_code"`
	Currency     string `json:"currency"`
	TaxesEnabled bool   `json:"taxes_enabled"`
}

type ChargeDefinition struct {
	ID               string   `json:"id"`
	Name             string   `json:"name"`
	Type             string   `json:"type"`
	Value            float64  `json:"value"`
	CalculationBasis string   `json:"calculation_basis"`
	OrderTypes       []string `json:"order_types"`
	IsOptional       bool     `json:"is_optional"`
	IsDefaultActive  bool     `json:"is_default_active"`
	TaxCategoryID    string   `json:"tax_category_id,omitempty"`
	IsActive         bool     `json:"is_active"`
}

type AppliedCharge struct {
	ID               string   `json:"id"`
	Name             string   `json:"name"`
	Type             string   `json:"type"`
	Rate             *float64 `json:"rate,omitempty"`
	Amount           float64  `json:"amount"`
	CalculationBasis string   `json:"calculation_basis"`
	Waived           bool     `json:"waived"`
	TaxCategoryID    *string  `json:"tax_category_id"`
}

type ChargeCategory struct {
	CategoryID string `json:"categoryId"`
}

type DiscountInput struct {
	Type  string  `json:"type"`
	Value float64 `json:"value"`
}

type ItemAddon struct {
	Price    float64 `json:"price"`
	Quantity int     `json:"quantity"`
}

type ItemInput struct {
	LineID             string      `json:"lineId,omitempty"`
	ProductID          string      `json:"productId"`
	Name               string      `json:"name"`
	UnitPrice          float64     `json:"unitPrice"`
	Quantity           int         `json:"quantity"`
	ItemDiscount       float64     `json:"itemDiscount,omitempty"`
	TaxBehavior        string      `json:"taxBehavior,omitempty"`
	TaxCategoryID      string      `json:"taxCategoryId,omitempty"`
	MerchantCategoryID string      `json:"merchantCategoryId,omitempty"`
	Addons             []ItemAddon `json:"addons,omitempty"`
}

type Input struct {
	Tenant              Tenant                    `json:"tenant"`
	Pack                *tax.CountryPack          `json:"pack"`
	Items               []ItemInput               `json:"items"`
	OrderType           string                    `json:"orderType"`
	OrderDiscount       *DiscountInput            `json:"orderDiscount,omitempty"`
	ChargeDefinitions   []ChargeDefinition        `json:"chargeDefinitions,omitempty"`
	WaivedIDs           []string                  `json:"waivedIds,omitempty"`
	OptedInIDs          []string                  `json:"optedInIds,omitempty"`
	ChargeTaxCategories map[string]ChargeCategory `json:"chargeTaxCategories,omitempty"`
}

type TaxBreakdown struct {
	Title  string  `json:"title"`
	Rate   float64 `json:"rate"`
	Amount float64 `json:"amount"`
}

type ItemResult struct {
	LineID       string         `json:"lineId"`
	ProductID    string         `json:"productId"`
	Name         string         `json:"name"`
	UnitPrice    float64        `json:"unitPrice"`
	Quantity     int            `json:"quantity"`
	ItemDiscount float64        `json:"itemDiscount"`
	Subtotal     float64        `json:"subtotal"`
	TaxAmount    float64        `json:"taxAmount"`
	TaxType      string         `json:"taxType"`
	TaxBreakdown []TaxBreakdown `json:"taxBreakdown"`
	TaxSnapshot  string         `json:"taxSnapshot,omitempty"`
	Total        float64        `json:"total"`
}

type Result struct {
	Decimals           int              `json:"decimals"`
	Items              []ItemResult     `json:"items"`
	Subtotal           float64          `json:"subtotal"`
	AppliedCharges     []AppliedCharge  `json:"appliedCharges"`
	ChargesBreakdown   string           `json:"chargesBreakdown"`
	ServiceCharge      float64          `json:"serviceCharge"`
	PackagingCharge    float64          `json:"packagingCharge"`
	OtherCharges       float64          `json:"otherCharges"`
	OrderDiscount      float64          `json:"orderDiscount"`
	DiscountedSubtotal float64          `json:"discountedSubtotal"`
	ChargeTaxAmount    float64          `json:"chargeTaxAmount"`
	TaxAmount          float64          `json:"taxAmount"`
	ExclusiveTaxAmount float64          `json:"exclusiveTaxAmount"`
	TaxBreakdown       []TaxBreakdown   `json:"taxBreakdown"`
	TaxBreakdowns      [][]TaxBreakdown `json:"taxBreakdowns,omitempty"`
	TaxSnapshot        string           `json:"taxSnapshot"`
	PreRoundTotal      float64          `json:"preRoundTotal"`
	Total              float64          `json:"total"`
	RoundOff           float64          `json:"roundOff"`
	PayableTotal       float64          `json:"payableTotal"`
}

// ---------- charges (port of shared/charges.ts) ----------

func ComputeOrder(input Input) (Result, error) {
	tenant := input.Tenant
	currency := tenant.Currency
	decimals := tax.CurrencyDecimals(currency)
	minor := minorFactor(decimals)
	pack := input.Pack

	type preparedLine struct {
		item         ItemInput
		lineID       string
		itemDiscount float64
		lineSubtotal float64
	}
	prepared := make([]preparedLine, len(input.Items))
	subtotal := 0.0
	for i, item := range input.Items {
		lineID := item.LineID
		if lineID == "" {
			lineID = fmt.Sprintf("line-%04d", i+1)
		}
		// FloCafe adds each add-on to the line subtotal before the line
		// discount and tax (main/routes/orders.ts:1241, 1246).
		lineSubtotal := item.UnitPrice * float64(item.Quantity)
		for _, addon := range item.Addons {
			qty := addon.Quantity
			if qty <= 0 {
				qty = 1
			}
			lineSubtotal += addon.Price * float64(qty) * float64(item.Quantity)
		}
		itemDiscount := math.Max(0, item.ItemDiscount)
		lineSubtotal = math.Max(0, lineSubtotal-itemDiscount)
		subtotal += lineSubtotal
		prepared[i] = preparedLine{item: item, lineID: lineID, itemDiscount: itemDiscount, lineSubtotal: lineSubtotal}
	}
	subtotal = roundToFixed(subtotal, 10)
	orderDiscount := 0.0
	if input.OrderDiscount != nil && subtotal > 0 {
		v := input.OrderDiscount.Value
		if input.OrderDiscount.Type == "percentage" && v > 0 {
			orderDiscount = math.Min(subtotal, roundToFixed(subtotal*v/100, decimals))
		} else {
			orderDiscount = math.Min(subtotal, roundToFixed(v, decimals))
		}
	}
	discountedSubtotal := math.Max(0, roundToFixed(subtotal-orderDiscount, 10))

	appliedCharges, err := calculateAppliedCharges(input.ChargeDefinitions, input.OrderType, subtotal, orderDiscount, input.WaivedIDs, input.OptedInIDs, decimals)
	if err != nil {
		return Result{}, err
	}
	columns := toStandardChargeColumns(appliedCharges, decimals)
	serviceCharge := columns.Service
	packagingCharge := columns.Packaging
	otherCharges := columns.Other
	chargesBreakdown, _ := json.Marshal(appliedCharges)

	chargeContext := map[string]any{
		"service_charge":                 serviceCharge,
		"packaging_charge":               packagingCharge,
		"delivery_charge":                0.0,
		"packaging_tax_category_id":      nil,
		"delivery_tax_category_id":       nil,
		"service_charge_tax_category_id": nil,
	}
	for kind, cat := range input.ChargeTaxCategories {
		chargeContext[kind+"_tax_category_id"] = cat.CategoryID
	}
	lineSubtotals := make([]float64, len(prepared))
	for i := range prepared {
		lineSubtotals[i] = prepared[i].lineSubtotal
	}
	itemTaxResults, chargeTaxes, err := calculateDocumentTaxes(tenant, pack, input.Items, lineSubtotals, chargeContext)
	if err != nil {
		return Result{}, err
	}

	taxRatio := computeDiscountTaxRatio(discountedSubtotal, subtotal)
	rollupItems := make([]rollupItem, len(prepared))
	for i := range prepared {
		r := itemTaxResults[i]
		rollupItems[i] = rollupItem{
			TaxAmount: r.TaxAmount, TaxType: r.TaxType, Breakdown: r.TaxBreakdown,
			Snapshot: r.Snapshot, LineIDOverride: prepared[i].lineID,
		}
	}
	_, _, rolled, err := rollupOrderTaxes(rollupItems, chargeTaxes, currency, decimals, minor, taxRatio, tenant.TaxesEnabled)
	if err != nil {
		return Result{}, err
	}
	preRound := decimal.NewFromFloat(discountedSubtotal).
		Add(decimal.NewFromFloat(rolled.ExclusiveTaxAmount)).
		Add(decimal.NewFromFloat(serviceCharge)).
		Add(decimal.NewFromFloat(packagingCharge)).
		Add(decimal.NewFromFloat(otherCharges)).InexactFloat64()
	preRound = roundToFixed(preRound, 10)
	total := roundToFixed(preRound, decimals)
	roundOff := 0.0
	payableTotal := total
	if pack != nil {
		pt, adj, err := tax.ApplyPayableRounding(decimal.NewFromFloat(total), *pack, currency)
		if err != nil {
			return Result{}, err
		}
		payableTotal = pt.InexactFloat64()
		roundOff = adj.InexactFloat64()
	}

	ratioFloat := taxRatio.InexactFloat64()
	itemsOut := make([]ItemResult, len(prepared))
	for i := range prepared {
		r := itemTaxResults[i]
		scaledTax := roundToFixed(r.TaxAmount*ratioFloat, decimals)
		lineTotal := prepared[i].lineSubtotal
		if r.TaxType != "inclusive" {
			lineTotal = roundToFixed(lineTotal+scaledTax, decimals)
		}
		itemsOut[i] = ItemResult{
			LineID: prepared[i].lineID, ProductID: prepared[i].item.ProductID, Name: prepared[i].item.Name,
			UnitPrice: prepared[i].item.UnitPrice, Quantity: prepared[i].item.Quantity,
			ItemDiscount: prepared[i].itemDiscount, Subtotal: prepared[i].lineSubtotal,
			TaxAmount: scaledTax, TaxType: r.TaxType, TaxBreakdown: r.TaxBreakdown,
			TaxSnapshot: r.Snapshot, Total: lineTotal,
		}
	}
	snapshotJSON := rolled.SnapshotJSON
	if snapshotJSON == "" {
		snapshotJSON = "null"
	}
	return Result{
		Decimals: decimals, Items: itemsOut, Subtotal: subtotal,
		AppliedCharges: appliedCharges, ChargesBreakdown: string(chargesBreakdown),
		ServiceCharge: serviceCharge, PackagingCharge: packagingCharge, OtherCharges: otherCharges,
		OrderDiscount: orderDiscount, DiscountedSubtotal: discountedSubtotal,
		ChargeTaxAmount: chargeTaxes.TaxAmount, TaxAmount: rolled.TaxAmount,
		ExclusiveTaxAmount: rolled.ExclusiveTaxAmount,
		TaxBreakdown:       aggregateTaxBreakdown(rolled.Breakdowns, minor),
		TaxBreakdowns:      rolled.Breakdowns,
		TaxSnapshot:        snapshotJSON,
		PreRoundTotal:      preRound, Total: total, RoundOff: roundOff, PayableTotal: payableTotal,
	}, nil
}
