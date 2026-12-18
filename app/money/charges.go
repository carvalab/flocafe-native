package money

import (
	"errors"
	"fmt"
	"math"
	"math/big"
	"strconv"
	"strings"

	"github.com/shopspring/decimal"
)

func minorFactor(decimals int) int64 {
	f := int64(1)
	for i := 0; i < decimals; i++ {
		f *= 10
	}
	return f
}

func toMinorUnits(amount, factor float64) (int64, error) {
	if math.IsNaN(amount) || math.IsInf(amount, 0) {
		return 0, errors.New("Charge amount must be a finite number")
	}
	m := math.Round(amount * factor)
	if math.Abs(m) > 9007199254740991 {
		return 0, errors.New("Charge amount exceeds the supported currency precision")
	}
	return int64(m), nil
}

func percentageMinorUnits(basisMinor int64, percentage float64) (int64, error) {
	// JS: percentage.toString() -> coefficient/exponent, BigInt half-up.
	s := strconv.FormatFloat(percentage, 'f', -1, 64)
	if strings.ContainsAny(s, "eE") {
		d, err := decimal.NewFromString(strconv.FormatFloat(percentage, 'g', -1, 64))
		if err != nil {
			return 0, err
		}
		s = d.StringFixed(10)
	}
	whole := s
	frac := ""
	if i := strings.IndexByte(s, '.'); i >= 0 {
		whole, frac = s[:i], s[i+1:]
	}
	numStr := strings.TrimPrefix(whole+frac, "-")
	numerator, ok := new(big.Int).SetString(numStr, 10)
	if !ok {
		return 0, fmt.Errorf("invalid percentage %v", percentage)
	}
	denom := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(len(frac))), nil)
	divisor := new(big.Int).Mul(denom, big.NewInt(100))
	product := new(big.Int).Mul(big.NewInt(basisMinor), numerator)
	half := new(big.Int).Div(divisor, big.NewInt(2))
	product.Add(product, half)
	product.Div(product, divisor)
	if !product.IsInt64() {
		return 0, errors.New("Charge amount exceeds the supported currency precision")
	}
	return product.Int64(), nil
}

func calculateAppliedCharges(defs []ChargeDefinition, orderType string, subtotal, discountAmount float64, waivedIDs, optedInIDs []string, decimals int) ([]AppliedCharge, error) {
	factor := math.Pow(10, float64(decimals))
	waived := map[string]bool{}
	for _, id := range waivedIDs {
		waived[id] = true
	}
	optedIn := map[string]bool{}
	for _, id := range optedInIDs {
		optedIn[id] = true
	}
	grossMinor, err := toMinorUnits(subtotal, factor)
	if err != nil {
		return nil, err
	}
	if grossMinor < 0 {
		grossMinor = 0
	}
	discountMinor, err := toMinorUnits(discountAmount, factor)
	if err != nil {
		return nil, err
	}
	if discountMinor < 0 {
		discountMinor = 0
	}
	netMinor := grossMinor - discountMinor
	if netMinor < 0 {
		netMinor = 0
	}
	out := []AppliedCharge{}
	for _, def := range defs {
		if !def.IsActive {
			continue
		}
		if !def.IsDefaultActive && !optedIn[def.ID] {
			continue
		}
		match := false
		for _, ot := range def.OrderTypes {
			if ot == orderType {
				match = true
				break
			}
		}
		if !match {
			continue
		}
		isWaived := def.IsOptional && waived[def.ID]
		basis := grossMinor
		if def.CalculationBasis == "net" {
			basis = netMinor
		}
		var amountMinor int64
		if isWaived {
			amountMinor = 0
		} else if def.Type == "percentage" {
			amountMinor, err = percentageMinorUnits(basis, def.Value)
			if err != nil {
				return nil, err
			}
		} else {
			v, err := toMinorUnits(def.Value, factor)
			if err != nil {
				return nil, err
			}
			if v < 0 {
				v = 0
			}
			amountMinor = v
		}
		charge := AppliedCharge{
			ID: def.ID, Name: def.Name, Type: def.Type,
			Amount:           float64(amountMinor) / factor,
			CalculationBasis: def.CalculationBasis, Waived: isWaived,
			TaxCategoryID: nil,
		}
		if def.TaxCategoryID != "" {
			v := def.TaxCategoryID
			charge.TaxCategoryID = &v
		}
		if def.Type == "percentage" {
			v := def.Value
			charge.Rate = &v
		}
		out = append(out, charge)
	}
	return out, nil
}

type chargeColumns struct {
	Service   float64
	Packaging float64
	Other     float64
}

func toStandardChargeColumns(charges []AppliedCharge, decimals int) chargeColumns {
	factor := math.Pow(10, float64(decimals))
	var service, packaging, other int64
	for _, c := range charges {
		amt := c.Amount
		if amt < 0 {
			amt = 0
		}
		m := int64(math.Round(amt * factor))
		switch c.ID {
		case "service_charge":
			service += m
		case "packaging_charge":
			packaging += m
		default:
			other += m
		}
	}
	return chargeColumns{
		Service:   float64(service) / factor,
		Packaging: float64(packaging) / factor,
		Other:     float64(other) / factor,
	}
}

// ---------- snapshot types (compatible with FloCafe tax snapshots) ----------
