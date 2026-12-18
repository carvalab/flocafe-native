// Package tax ports FloCafe's tax engine (main/services/tax-engine.ts at c71c7e10).
// Decimal precision is 40 significant digits, ROUND_HALF_UP, as in FloCafe.
package tax

import (
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/shopspring/decimal"
)

func init() {
	decimal.DivisionPrecision = 40
}

type RoundingMethod string

const (
	HalfUp   RoundingMethod = "half_up"
	HalfEven RoundingMethod = "half_even"
	Floor    RoundingMethod = "floor"
	Ceiling  RoundingMethod = "ceiling"
)

type TaxRounding struct {
	Scope               string         `json:"scope"`
	Method              RoundingMethod `json:"method"`
	DecimalPlaces       int            `json:"decimalPlaces"`
	RemainderAllocation string         `json:"remainderAllocation"`
}

type PayableRounding struct {
	Increment string         `json:"increment"`
	Method    RoundingMethod `json:"method"`
}

type RuleConditions struct {
	BusinessTypes         []string `json:"businessTypes,omitempty"`
	CustomerStateRelation string   `json:"customerStateRelation,omitempty"`
	CustomerExempt        *bool    `json:"customerExempt,omitempty"`
}

type TaxRule struct {
	ID          string          `json:"id"`
	Label       string          `json:"label"`
	Type        string          `json:"type"`
	CategoryIDs []string        `json:"categoryIds"`
	Rate        *string         `json:"rate,omitempty"`
	Amount      *string         `json:"amount,omitempty"`
	AppliesPer  string          `json:"appliesPer,omitempty"`
	BaseRuleIDs []string        `json:"baseRuleIds,omitempty"`
	Conditions  *RuleConditions `json:"conditions,omitempty"`
}

type TaxCategory struct {
	ID              string   `json:"id"`
	Label           string   `json:"label"`
	RuleIDs         []string `json:"ruleIds"`
	DefaultBehavior string   `json:"defaultBehavior,omitempty"`
}

type CountryPack struct {
	SchemaVersion           int               `json:"schemaVersion"`
	ID                      string            `json:"id"`
	Publisher               string            `json:"publisher"`
	Version                 string            `json:"version"`
	Country                 string            `json:"country"`
	Jurisdiction            string            `json:"jurisdiction"`
	Currency                string            `json:"currency"`
	EffectiveFrom           string            `json:"effectiveFrom"`
	InclusivePricingDefault bool              `json:"inclusivePricingDefault"`
	Categories              []TaxCategory     `json:"categories"`
	DefaultCategories       map[string]string `json:"defaultCategories"`
	UnclassifiedCategoryID  string            `json:"unclassifiedCategoryId"`
	Rules                   []TaxRule         `json:"rules"`
	TaxRounding             TaxRounding       `json:"taxRounding"`
	PayableRounding         PayableRounding   `json:"payableRounding"`
}

type Customer struct {
	RegistrationNumber string
	StateCode          string
	Exempt             bool
}

type LineInput struct {
	LineID                  string
	Kind                    string
	Quantity                string
	UnitPrice               string
	Discount                string
	TaxBehavior             string
	TransactionCategoryID   string
	TransactionExempt       bool
	MerchantCategoryID      string
	TaxCategoryID           string
	ProductCategoryID       string
	ParentProductCategoryID string
	InheritParentCategory   bool
}

type Input struct {
	Pack           CountryPack
	Currency       string
	Country        string
	BusinessType   string
	StoreStateCode string
	Customer       *Customer
	Lines          []LineInput
}

type ComponentResult struct {
	RuleID            string   `json:"ruleId"`
	Label             string   `json:"label"`
	Type              string   `json:"type"`
	Rate              *string  `json:"rate,omitempty"`
	AmountPer         *string  `json:"amountPer,omitempty"`
	BaseRuleIDs       []string `json:"baseRuleIds"`
	Amount            string   `json:"amount"`
	RoundingRemainder string   `json:"roundingRemainder"`
}

type LineResult struct {
	LineID         string            `json:"lineId"`
	CategoryID     *string           `json:"categoryId"`
	CategorySource string            `json:"categorySource"`
	TaxBehavior    string            `json:"taxBehavior"`
	GrossAmount    string            `json:"grossAmount"`
	TaxableBase    string            `json:"taxableBase"`
	TaxAmount      string            `json:"taxAmount"`
	Components     []ComponentResult `json:"components"`
}

type Snapshot struct {
	PackID          string          `json:"packId"`
	PackVersion     string          `json:"packVersion"`
	EffectiveFrom   string          `json:"effectiveFrom"`
	TaxRounding     TaxRounding     `json:"taxRounding"`
	PayableRounding PayableRounding `json:"payableRounding"`
	AppliedRuleIDs  []string        `json:"appliedRuleIds"`
	Lines           []LineResult    `json:"lines"`
}

type Calculation struct {
	PackID                     string
	PackVersion                string
	Lines                      []LineResult
	Subtotal                   string
	TaxAmount                  string
	TotalBeforePayableRounding string
	PayableTotal               string
	PayableRoundingAdjustment  string
	Snapshot                   Snapshot
}

// CurrencyDecimals is the ISO 4217 fraction digit table. It matches FloCafe's
// getCurrencyFractionDigits on Node, without depending on the engine's Intl.
func CurrencyDecimals(currency string) int {
	switch strings.ToUpper(strings.TrimSpace(currency)) {
	case "BIF", "CLP", "COP", "DJF", "GNF", "ISK", "JPY", "KMF", "KRW", "PYG", "RWF", "UGX", "UYI", "VND", "VUV", "XAF", "XOF", "XPF":
		return 0
	case "BHD", "IQD", "JOD", "KWD", "LYD", "OMR", "TND":
		return 3
	}
	return 2
}

func dec(s string) (decimal.Decimal, error) {
	if s == "" {
		return decimal.Zero, nil
	}
	d, err := decimal.NewFromString(s)
	if err != nil {
		return decimal.Zero, fmt.Errorf("invalid decimal value: %s", s)
	}
	return d, nil
}

func mustDec(s string) decimal.Decimal {
	d, err := dec(s)
	if err != nil {
		panic(err)
	}
	return d
}

func canonical(d decimal.Decimal) string {
	if d.IsZero() {
		return "0"
	}
	return d.String()
}

func roundPlaces(v decimal.Decimal, places int, method RoundingMethod) decimal.Decimal {
	switch method {
	case HalfEven:
		return v.RoundBank(int32(places))
	case Floor:
		return v.RoundFloor(int32(places))
	case Ceiling:
		return v.RoundCeil(int32(places))
	default:
		return v.Round(int32(places))
	}
}

func quantize(v decimal.Decimal, places int) decimal.Decimal {
	// decimal.js toFixed-style quantize to fixed places without changing value.
	return v.Round(int32(places))
}

func roundIncrement(v decimal.Decimal, increment string, method RoundingMethod) (decimal.Decimal, error) {
	inc, err := dec(increment)
	if err != nil {
		return decimal.Zero, err
	}
	if inc.LessThanOrEqual(decimal.Zero) {
		return decimal.Zero, errors.New("payableRounding.increment must be greater than zero")
	}
	q := v.Div(inc)
	var rounded decimal.Decimal
	switch method {
	case HalfEven:
		rounded = q.RoundBank(0)
	case Floor:
		rounded = q.RoundFloor(0)
	case Ceiling:
		rounded = q.RoundCeil(0)
	default:
		rounded = q.Round(0)
	}
	return rounded.Mul(inc), nil
}

func resolvePayableIncrement(pack CountryPack, currency string) string {
	configured, _ := dec(pack.PayableRounding.Increment)
	configuredDecimals := -configured.Exponent()
	if configured.Exponent() >= 0 {
		configuredDecimals = 0
	}
	if currency != "" && pack.Currency == "XXX" && CurrencyDecimals(currency) != int(configuredDecimals) {
		factor := decimal.New(1, 0)
		places := CurrencyDecimals(currency)
		if places > 0 {
			factor = decimal.New(10, int32(places))
		}
		return decimal.New(1, 0).Div(factor).String()
	}
	return pack.PayableRounding.Increment
}

type categoryResolution struct {
	categoryID string
	source     string
}

func resolveTaxCategory(pack CountryPack, line LineInput) categoryResolution {
	if line.TransactionExempt {
		return categoryResolution{"", "transaction_exemption"}
	}
	if line.TransactionCategoryID != "" {
		return categoryResolution{line.TransactionCategoryID, "transaction_override"}
	}
	if line.MerchantCategoryID != "" {
		return categoryResolution{line.MerchantCategoryID, "merchant_override"}
	}
	explicit := line.TaxCategoryID
	if explicit == "" {
		explicit = line.ProductCategoryID
	}
	if explicit != "" {
		return categoryResolution{explicit, "explicit"}
	}
	if line.Kind == "addon" && line.InheritParentCategory && line.ParentProductCategoryID != "" {
		return categoryResolution{line.ParentProductCategoryID, "parent"}
	}
	if def := pack.DefaultCategories[line.Kind]; def != "" {
		return categoryResolution{def, "charge_default"}
	}
	return categoryResolution{pack.UnclassifiedCategoryID, "unclassified"}
}

func matchesRule(rule TaxRule, input Input, categoryID string) bool {
	found := false
	for _, id := range rule.CategoryIDs {
		if id == categoryID {
			found = true
			break
		}
	}
	if !found {
		return false
	}
	cond := rule.Conditions
	if cond == nil {
		return true
	}
	if len(cond.BusinessTypes) > 0 {
		ok := false
		for _, bt := range cond.BusinessTypes {
			if bt == input.BusinessType {
				ok = true
				break
			}
		}
		if !ok {
			return false
		}
	}
	if cond.CustomerExempt != nil {
		custExempt := input.Customer != nil && input.Customer.Exempt
		if custExempt != *cond.CustomerExempt {
			return false
		}
	}
	isInterstate := input.Customer != nil && input.Customer.RegistrationNumber != "" &&
		input.Customer.StateCode != "" && input.StoreStateCode != "" &&
		input.Customer.StateCode != input.StoreStateCode
	if cond.CustomerStateRelation == "interstate" && !isInterstate {
		return false
	}
	if cond.CustomerStateRelation == "intra_or_unspecified" && isInterstate {
		return false
	}
	return true
}

func topologicalRules(rules []TaxRule) ([]TaxRule, error) {
	byID := map[string]TaxRule{}
	for _, r := range rules {
		byID[r.ID] = r
	}
	visiting := map[string]bool{}
	visited := map[string]bool{}
	var result []TaxRule
	var visit func(r TaxRule) error
	visit = func(r TaxRule) error {
		if visited[r.ID] {
			return nil
		}
		if visiting[r.ID] {
			return fmt.Errorf("tax rule dependency cycle at %s", r.ID)
		}
		visiting[r.ID] = true
		if r.Type == "fixed" && len(r.BaseRuleIDs) > 0 {
			return fmt.Errorf("fixed tax rule %s cannot depend on another tax rule", r.ID)
		}
		for _, depID := range r.BaseRuleIDs {
			dep, ok := byID[depID]
			if !ok {
				return fmt.Errorf("tax rule %s has unresolved line-local dependency %s", r.ID, depID)
			}
			if err := visit(dep); err != nil {
				return err
			}
		}
		delete(visiting, r.ID)
		visited[r.ID] = true
		result = append(result, r)
		return nil
	}
	for _, r := range rules {
		if err := visit(r); err != nil {
			return nil, err
		}
	}
	return result, nil
}

func fixedAmount(rule TaxRule, quantity decimal.Decimal) (decimal.Decimal, error) {
	if rule.Type != "fixed" || rule.Amount == nil || rule.AppliesPer == "" {
		return decimal.Zero, fmt.Errorf("fixed tax rule %s requires amount and appliesPer", rule.ID)
	}
	if rule.AppliesPer != "unit" && rule.AppliesPer != "line" {
		return decimal.Zero, fmt.Errorf("fixed tax rule %s has invalid appliesPer value: %s", rule.ID, rule.AppliesPer)
	}
	amount, err := dec(*rule.Amount)
	if err != nil {
		return decimal.Zero, err
	}
	if amount.IsNegative() {
		return decimal.Zero, fmt.Errorf("fixed tax rule %s cannot be negative", rule.ID)
	}
	if rule.AppliesPer == "unit" {
		return amount.Mul(quantity), nil
	}
	return amount, nil
}

type rawComponent struct {
	lineID    string
	rule      TaxRule
	amount    decimal.Decimal
	rounded   decimal.Decimal
	remainder decimal.Decimal
}

type rawLine struct {
	input       LineInput
	resolution  categoryResolution
	behavior    string
	gross       decimal.Decimal
	taxableBase decimal.Decimal
	components  []*rawComponent
}

func calculateRawLine(input Input, line LineInput) (*rawLine, error) {
	quantity, err := dec(line.Quantity)
	if err != nil {
		return nil, err
	}
	unitPrice, err := dec(line.UnitPrice)
	if err != nil {
		return nil, err
	}
	discount, err := dec(line.Discount)
	if err != nil {
		return nil, err
	}
	if quantity.LessThanOrEqual(decimal.Zero) {
		return nil, fmt.Errorf("line %s quantity must be greater than zero", line.LineID)
	}
	if unitPrice.IsNegative() || discount.IsNegative() {
		return nil, fmt.Errorf("line %s has a negative amount", line.LineID)
	}
	grossAmount := unitPrice.Mul(quantity)
	gross := decimal.Max(decimal.Zero, grossAmount.Sub(discount))
	resolution := resolveTaxCategory(input.Pack, line)
	var category *TaxCategory
	if resolution.categoryID != "" {
		for i := range input.Pack.Categories {
			if input.Pack.Categories[i].ID == resolution.categoryID {
				category = &input.Pack.Categories[i]
				break
			}
		}
		if category == nil {
			return nil, fmt.Errorf("line %s resolved unknown tax category %s", line.LineID, resolution.categoryID)
		}
	}
	requested := line.TaxBehavior
	if requested == "" && category != nil {
		requested = category.DefaultBehavior
	}
	if requested == "" {
		requested = "country_default"
	}
	behavior := requested
	if requested == "country_default" {
		if input.Pack.InclusivePricingDefault {
			behavior = "inclusive"
		} else {
			behavior = "exclusive"
		}
	}
	if resolution.source == "transaction_exemption" || behavior == "exempt" {
		return &rawLine{input: line, resolution: resolution, behavior: "exempt", gross: gross, taxableBase: gross}, nil
	}
	ruleIDs := map[string]bool{}
	if category != nil {
		for _, id := range category.RuleIDs {
			ruleIDs[id] = true
		}
	}
	var selected []TaxRule
	for _, rule := range input.Pack.Rules {
		if ruleIDs[rule.ID] && resolution.categoryID != "" && matchesRule(rule, input, resolution.categoryID) {
			selected = append(selected, rule)
		}
	}
	ordered, err := topologicalRules(selected)
	if err != nil {
		return nil, err
	}
	var fixedRules, percentRules []TaxRule
	for _, r := range ordered {
		if r.Type == "fixed" {
			fixedRules = append(fixedRules, r)
		} else {
			percentRules = append(percentRules, r)
		}
	}
	fixedAmounts := map[string]decimal.Decimal{}
	totalFixed := decimal.Zero
	for _, r := range fixedRules {
		amt, err := fixedAmount(r, quantity)
		if err != nil {
			return nil, err
		}
		fixedAmounts[r.ID] = amt
		totalFixed = totalFixed.Add(amt)
	}
	if behavior == "inclusive" && totalFixed.GreaterThan(gross) {
		return nil, fmt.Errorf("fixed inclusive tax exceeds gross amount on line %s", line.LineID)
	}
	taxableBase := gross
	rawAmounts := map[string]decimal.Decimal{}
	for id, amt := range fixedAmounts {
		rawAmounts[id] = amt
	}
	if behavior == "inclusive" {
		remainderGross := gross.Sub(totalFixed)
		coefficients := map[string]decimal.Decimal{}
		intercepts := map[string]decimal.Decimal{}
		for _, rule := range percentRules {
			if rule.Rate == nil {
				return nil, fmt.Errorf("percent tax rule %s requires rate", rule.ID)
			}
			rateVal, err := dec(*rule.Rate)
			if err != nil {
				return nil, err
			}
			rate := rateVal.Div(decimal.NewFromInt(100))
			if rate.IsNegative() {
				return nil, fmt.Errorf("percent tax rule %s rate cannot be negative", rule.ID)
			}
			coefficientBase := decimal.NewFromInt(1)
			interceptBase := decimal.Zero
			for _, depID := range rule.BaseRuleIDs {
				var dep *TaxRule
				for i := range selected {
					if selected[i].ID == depID {
						dep = &selected[i]
						break
					}
				}
				if dep == nil {
					return nil, fmt.Errorf("tax rule %s has unresolved line-local dependency %s", rule.ID, depID)
				}
				if dep.Type == "fixed" {
					interceptBase = interceptBase.Add(fixedAmounts[depID])
				} else {
					coefficientBase = coefficientBase.Add(coefficients[depID])
					interceptBase = interceptBase.Add(intercepts[depID])
				}
			}
			coefficients[rule.ID] = coefficientBase.Mul(rate)
			intercepts[rule.ID] = interceptBase.Mul(rate)
		}
		coefficientTotal := decimal.Zero
		for _, c := range coefficients {
			coefficientTotal = coefficientTotal.Add(c)
		}
		interceptTotal := decimal.Zero
		for _, c := range intercepts {
			interceptTotal = interceptTotal.Add(c)
		}
		divisor := coefficientTotal.Add(decimal.NewFromInt(1))
		if divisor.IsZero() {
			return nil, fmt.Errorf("inclusive tax calculation divisor is zero on line %s", line.LineID)
		}
		taxableBase = remainderGross.Sub(interceptTotal).Div(divisor)
		if taxableBase.IsNegative() {
			return nil, fmt.Errorf("inclusive taxes exceed gross amount on line %s", line.LineID)
		}
		for _, rule := range percentRules {
			rawAmounts[rule.ID] = taxableBase.Mul(coefficients[rule.ID]).Add(intercepts[rule.ID])
		}
	} else {
		for _, rule := range percentRules {
			if rule.Rate == nil {
				return nil, fmt.Errorf("percent tax rule %s requires rate", rule.ID)
			}
			base := taxableBase
			for _, depID := range rule.BaseRuleIDs {
				depAmount, ok := rawAmounts[depID]
				if !ok {
					return nil, fmt.Errorf("tax rule %s has unresolved line-local dependency %s", rule.ID, depID)
				}
				base = base.Add(depAmount)
			}
			rateVal, err := dec(*rule.Rate)
			if err != nil {
				return nil, err
			}
			rawAmounts[rule.ID] = base.Mul(rateVal).Div(decimal.NewFromInt(100))
		}
	}
	var comps []*rawComponent
	for _, rule := range ordered {
		amt := rawAmounts[rule.ID]
		comps = append(comps, &rawComponent{lineID: line.LineID, rule: rule, amount: amt})
	}
	return &rawLine{input: line, resolution: resolution, behavior: behavior, gross: gross, taxableBase: taxableBase, components: comps}, nil
}

func applyTaxRounding(pack CountryPack, lines []*rawLine, places int) error {
	policy := pack.TaxRounding
	quantum := decimal.New(1, int32(-places))
	if policy.Scope == "unit" {
		for _, line := range lines {
			quantity, _ := dec(line.input.Quantity)
			for _, c := range line.components {
				if c.rule.Type == "fixed" && c.rule.AppliesPer == "line" {
					c.rounded = roundPlaces(c.amount, places, policy.Method)
				} else {
					c.rounded = roundPlaces(c.amount.Div(quantity), places, policy.Method).Mul(quantity)
				}
				c.remainder = c.amount.Sub(c.rounded)
			}
		}
		return nil
	}
	if policy.Scope == "line" {
		for _, line := range lines {
			for _, c := range line.components {
				c.rounded = roundPlaces(c.amount, places, policy.Method)
				c.remainder = c.amount.Sub(c.rounded)
			}
		}
		return nil
	}
	var comps []*rawComponent
	for _, line := range lines {
		comps = append(comps, line.components...)
	}
	sum := decimal.Zero
	for _, c := range comps {
		sum = sum.Add(c.amount)
	}
	target := roundPlaces(sum, places, policy.Method)
	for _, c := range comps {
		c.rounded = c.amount.RoundFloor(int32(places))
		c.remainder = c.amount.Sub(c.rounded)
	}
	sumRounded := decimal.Zero
	for _, c := range comps {
		sumRounded = sumRounded.Add(c.rounded)
	}
	units := target.Sub(sumRounded).Div(quantum).Round(0)
	ordered := append([]*rawComponent(nil), comps...)
	sort.SliceStable(ordered, func(i, j int) bool {
		cmp := ordered[j].remainder.Cmp(ordered[i].remainder)
		if cmp != 0 {
			return cmp < 0
		}
		rc := strings.Compare(ordered[i].rule.ID, ordered[j].rule.ID)
		if rc != 0 {
			return rc < 0
		}
		return ordered[i].lineID < ordered[j].lineID
	})
	idx := 0
	for units.GreaterThan(decimal.Zero) && len(ordered) > 0 {
		item := ordered[idx%len(ordered)]
		item.rounded = item.rounded.Add(quantum)
		units = units.Sub(decimal.NewFromInt(1))
		idx++
	}
	return nil
}

func Calculate(input Input) (Calculation, error) {
	raw := make([]*rawLine, 0, len(input.Lines))
	for _, line := range input.Lines {
		rl, err := calculateRawLine(input, line)
		if err != nil {
			return Calculation{}, err
		}
		raw = append(raw, rl)
	}
	places := input.Pack.TaxRounding.DecimalPlaces
	if input.Currency != "" {
		places = CurrencyDecimals(input.Currency)
	}
	if err := applyTaxRounding(input.Pack, raw, places); err != nil {
		return Calculation{}, err
	}
	lines := make([]LineResult, 0, len(raw))
	for _, line := range raw {
		components := make([]ComponentResult, 0, len(line.components))
		lineTax := decimal.Zero
		for _, c := range line.components {
			lineTax = lineTax.Add(c.rounded)
			rate := c.rule.Rate
			amountPer := c.rule.Amount
			base := c.rule.BaseRuleIDs
			if base == nil {
				base = []string{}
			}
			components = append(components, ComponentResult{
				RuleID: c.rule.ID, Label: c.rule.Label, Type: c.rule.Type,
				Rate: rate, AmountPer: amountPer, BaseRuleIDs: base,
				Amount:            c.rounded.StringFixed(int32(places)),
				RoundingRemainder: canonical(c.amount.Sub(c.rounded)),
			})
		}
		var catID *string
		if line.resolution.categoryID != "" {
			v := line.resolution.categoryID
			catID = &v
		}
		lines = append(lines, LineResult{
			LineID: line.input.LineID, CategoryID: catID, CategorySource: line.resolution.source,
			TaxBehavior: line.behavior,
			GrossAmount: line.gross.StringFixed(int32(places)),
			TaxableBase: line.taxableBase.StringFixed(int32(places)),
			TaxAmount:   lineTax.StringFixed(int32(places)),
			Components:  components,
		})
	}
	subtotal := decimal.Zero
	taxAmount := decimal.Zero
	totalBefore := decimal.Zero
	for i, line := range raw {
		subtotal = subtotal.Add(line.gross)
		lineTax, _ := dec(lines[i].TaxAmount)
		taxAmount = taxAmount.Add(lineTax)
		if line.behavior == "inclusive" {
			totalBefore = totalBefore.Add(line.gross)
		} else {
			totalBefore = totalBefore.Add(line.gross.Add(lineTax))
		}
	}
	payableTotal, err := roundIncrement(totalBefore, resolvePayableIncrement(input.Pack, input.Currency), input.Pack.PayableRounding.Method)
	if err != nil {
		return Calculation{}, err
	}
	ruleSet := map[string]bool{}
	for _, line := range lines {
		for _, c := range line.Components {
			ruleSet[c.RuleID] = true
		}
	}
	ruleIDs := make([]string, 0, len(ruleSet))
	for id := range ruleSet {
		ruleIDs = append(ruleIDs, id)
	}
	sort.Strings(ruleIDs)
	snapshot := Snapshot{
		PackID: input.Pack.ID, PackVersion: input.Pack.Version, EffectiveFrom: input.Pack.EffectiveFrom,
		TaxRounding: input.Pack.TaxRounding, PayableRounding: input.Pack.PayableRounding,
		AppliedRuleIDs: ruleIDs, Lines: lines,
	}
	return Calculation{
		PackID: input.Pack.ID, PackVersion: input.Pack.Version, Lines: lines,
		Subtotal: subtotal.StringFixed(int32(places)), TaxAmount: taxAmount.StringFixed(int32(places)),
		TotalBeforePayableRounding: totalBefore.StringFixed(int32(places)),
		PayableTotal:               canonical(payableTotal),
		PayableRoundingAdjustment:  canonical(payableTotal.Sub(totalBefore)),
		Snapshot:                   snapshot,
	}, nil
}

func ApplyPayableRounding(exactTotal decimal.Decimal, pack CountryPack, currency string) (total decimal.Decimal, adjustment decimal.Decimal, err error) {
	places := pack.TaxRounding.DecimalPlaces
	if currency != "" {
		places = CurrencyDecimals(currency)
	}
	cleaned := roundPlaces(exactTotal, places, HalfUp)
	rounded, err := roundIncrement(cleaned, resolvePayableIncrement(pack, currency), pack.PayableRounding.Method)
	if err != nil {
		return decimal.Zero, decimal.Zero, err
	}
	return rounded, rounded.Sub(cleaned), nil
}

// RoundSignificant rounds d to sig significant digits, HALF_UP (decimal.js toSignificantDigits).
func RoundSignificant(d decimal.Decimal, sig int32) decimal.Decimal {
	if d.IsZero() {
		return d
	}
	coeff := d.Abs().Coefficient()
	n := int32(len(coeff.String()))
	places := sig - n - d.Exponent()
	return d.Round(places)
}
