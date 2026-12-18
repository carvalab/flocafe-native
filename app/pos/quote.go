// Package pos owns the order flow: quote, checkout, cash payment and ticket.
package pos

import (
	"database/sql"
	"fmt"

	"app/catalog"
	"app/money"
	"app/settings"
	"app/store"
	"app/tax"
)

type QuoteItem struct {
	ProductID           string
	Quantity            int
	ItemDiscount        float64
	VariantID           string                   `json:"variantID,omitempty"`
	Addons              []catalog.AddonSelection `json:"addons,omitempty"`
	SpecialInstructions string                   `json:"specialInstructions,omitempty"`
}

type QuoteInput struct {
	Items               []QuoteItem
	OrderType           string
	CustomerID          string
	OrderDiscountType   string
	OrderDiscountValue  float64
	OrderDiscountReason string
	ApproverID          string
	ManagerPIN          string
}

type quoteContext struct {
	settings map[string]string
	tenant   money.Tenant
	pack     *tax.CountryPack
	products map[string]store.Product
	charges  []money.ChargeDefinition
	// productOverrides maps product id -> tax category id from tax_overrides
	// (FloCafe getActiveTaxOverride, main/services/tax.ts:248).
	productOverrides map[string]string
	chargeCategories map[string]money.ChargeCategory
}

func loadQuoteContext() (quoteContext, error) {
	db, err := store.Open()
	if err != nil {
		return quoteContext{}, err
	}
	defer db.Close()
	m, err := store.ReadSettings(db)
	if err != nil {
		return quoteContext{}, err
	}
	s := store.SettingsFromMap(m)
	pack, err := store.LoadPack(db, s.Country)
	if err != nil {
		return quoteContext{}, err
	}
	products, err := store.QueryProducts(db)
	if err != nil {
		return quoteContext{}, err
	}
	byID := map[string]store.Product{}
	for _, p := range products {
		byID[p.ID] = p
	}
	prodOverrides, chargeIDs := settings.TaxOverridesForActivePack(db, s.Country, s.TaxesEnabled)
	chargeCategories := map[string]money.ChargeCategory{}
	for kind, cat := range chargeIDs {
		chargeCategories[kind] = money.ChargeCategory{CategoryID: cat}
	}
	return quoteContext{
		settings: m,
		tenant: money.Tenant{
			Country: s.Country, BusinessType: s.BusinessType, StateCode: s.StateCode,
			Currency: s.Currency, TaxesEnabled: s.TaxesEnabled,
		},
		pack: pack, products: byID, charges: store.LoadChargeDefinitions(m),
		productOverrides: prodOverrides, chargeCategories: chargeCategories,
	}, nil
}

func computeQuote(qc quoteContext, input QuoteInput) (money.Result, error) {
	orderType := input.OrderType
	if orderType == "" {
		orderType = "dine_in"
	}
	items := make([]money.ItemInput, 0, len(input.Items))
	var db *sql.DB
	defer func() {
		if db != nil {
			db.Close()
		}
	}()
	for _, qi := range input.Items {
		p, ok := qc.products[qi.ProductID]
		if !ok {
			return money.Result{}, fmt.Errorf("unknown product %s", qi.ProductID)
		}
		if qi.Quantity <= 0 {
			continue
		}
		if db == nil {
			var err error
			db, err = store.Open()
			if err != nil {
				return money.Result{}, err
			}
		}
		resolved, err := catalog.ResolveSelection(db, p.ID, qi.VariantID, qi.Addons, float64(qi.Quantity))
		if err != nil {
			return money.Result{}, err
		}
		unitPrice := p.Price
		if resolved.Variant != nil {
			unitPrice = resolved.Variant.Price
		}
		var addons []money.ItemAddon
		for _, a := range resolved.Addons {
			addons = append(addons, money.ItemAddon{Price: a.Price, Quantity: a.Quantity})
		}
		items = append(items, money.ItemInput{
			ProductID: p.ID, Name: p.Name, UnitPrice: unitPrice, Quantity: qi.Quantity,
			ItemDiscount: qi.ItemDiscount, TaxBehavior: p.TaxBehavior, TaxCategoryID: p.TaxCategoryID,
			MerchantCategoryID: qc.productOverrides[p.ID], Addons: addons,
		})
	}
	// FloCafe main/routes/orders.ts:5053,5098: the saved discount mode and
	// maximum apply to every order discount, including POS checkout.
	if input.OrderDiscountType != "" || input.OrderDiscountValue != 0 {
		if err := discountErrors(qc.settings, input.OrderDiscountType, input.OrderDiscountValue,
			tax.CurrencyDecimals(qc.tenant.Currency), true); err != nil {
			return money.Result{}, err
		}
	}
	var discount *money.DiscountInput
	if input.OrderDiscountType != "" && input.OrderDiscountValue != 0 {
		discount = &money.DiscountInput{Type: input.OrderDiscountType, Value: input.OrderDiscountValue}
	}
	return money.ComputeOrder(money.Input{
		Tenant: qc.tenant, Pack: qc.pack, Items: items, OrderType: orderType,
		OrderDiscount: discount, ChargeDefinitions: qc.charges,
		ChargeTaxCategories: qc.chargeCategories,
	})
}

func QuoteOrder(input QuoteInput) (money.Result, error) {
	qc, err := loadQuoteContext()
	if err != nil {
		return money.Result{}, err
	}
	return computeQuote(qc, input)
}
