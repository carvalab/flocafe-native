package inventory

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"fmt"
	"math"

	"github.com/shopspring/decimal"

	"app/store"
	"app/tax"
)

type Supply struct {
	ID                string   `json:"id"`
	Name              string   `json:"name"`
	BaseUnit          string   `json:"baseUnit"`
	StockQuantity     float64  `json:"stockQuantity"`
	LowStockThreshold *float64 `json:"lowStockThreshold"`
	UnitCost          *float64 `json:"unitCost"`
	Active            bool     `json:"active"`
	IsLowStock        bool     `json:"isLowStock"`
	CreatedAt         string   `json:"createdAt"`
	UpdatedAt         string   `json:"updatedAt"`
}

type SupplyInput struct {
	ID                string   `json:"id"`
	Name              string   `json:"name"`
	BaseUnit          string   `json:"baseUnit"`
	OpeningStock      float64  `json:"openingStock"`
	LowStockThreshold *float64 `json:"lowStockThreshold"`
	LowThresholdSet   bool     `json:"lowThresholdSet"`
	UnitCost          *float64 `json:"unitCost"`
	Active            bool     `json:"active"`
}

type SupplyFilter struct {
	IncludeInactive bool   `json:"includeInactive"`
	Search          string `json:"search"`
	LowStockOnly    bool   `json:"lowStockOnly"`
}

type Movement struct {
	ID            int64    `json:"id"`
	SupplyID      string   `json:"supplyID"`
	SupplyName    string   `json:"supplyName"`
	QuantityDelta float64  `json:"quantityDelta"`
	MovementType  string   `json:"movementType"`
	Unit          string   `json:"unit"`
	StockAfter    float64  `json:"stockAfter"`
	UnitCost      *float64 `json:"unitCost"`
	TotalCost     *float64 `json:"totalCost"`
	UnitCostAfter *float64 `json:"unitCostAfter"`
	Reason        string   `json:"reason"`
	ActorUserID   string   `json:"actorUserID"`
	ActorName     string   `json:"actorName"`
	ReferenceType string   `json:"referenceType"`
	ReferenceID   string   `json:"referenceID"`
	CreatedAt     string   `json:"createdAt"`
}

type MovementInput struct {
	SupplyID      string   `json:"supplyID"`
	Type          string   `json:"type"`
	Quantity      float64  `json:"quantity"`
	Unit          string   `json:"unit"`
	UnitCost      *float64 `json:"unitCost"`
	TotalCost     *float64 `json:"totalCost"`
	Reason        string   `json:"reason"`
	ReferenceType string
	ReferenceID   string
}

type MovementFilter struct {
	SupplyID string `json:"supplyID"`
	Type     string `json:"type"`
	Search   string `json:"search"`
	BeforeID int64  `json:"beforeID"`
	PerPage  int    `json:"perPage"`
}

type MovementPage struct {
	Movements  []Movement `json:"movements"`
	NextCursor *int64     `json:"nextCursor"`
}

type ImportRow struct {
	Row               int      `json:"row"`
	Name              string   `json:"name"`
	BaseUnit          string   `json:"baseUnit"`
	OpeningStock      float64  `json:"openingStock"`
	LowStockThreshold *float64 `json:"lowStockThreshold"`
	Active            bool     `json:"active"`
}

type RowIssue struct {
	Row   int    `json:"row"`
	Error string `json:"error"`
}

type ImportPlan struct {
	DryRun          bool        `json:"dryRun"`
	ReviewToken     string      `json:"reviewToken"`
	ToCreate        []ImportRow `json:"toCreate"`
	SkippedExisting []string    `json:"skippedExisting"`
	Errors          []RowIssue  `json:"errors"`
	BatchID         string      `json:"batchID"`
	Created         int         `json:"created"`
}

const (
	qtyPrecision  = 8
	costPrecision = 10
	qtyTolerance  = 1e-8
)

var unitDimensions = map[string]string{"each": "count", "g": "mass", "kg": "mass", "ml": "volume", "l": "volume"}
var unitToBase = map[string]float64{"each": 1, "g": 1, "kg": 1000, "ml": 1, "l": 1000}

func validUnit(u string) bool { _, ok := unitDimensions[u]; return ok }

func convertQty(qty float64, from, to string) (float64, error) {
	if !validUnit(from) {
		return 0, fmt.Errorf("from_unit must be one of: each, g, kg, ml, l")
	}
	if !validUnit(to) {
		return 0, fmt.Errorf("to_unit must be one of: each, g, kg, ml, l")
	}
	if math.IsNaN(qty) || math.IsInf(qty, 0) {
		return 0, fmt.Errorf("quantity must be a finite number")
	}
	if unitDimensions[from] != unitDimensions[to] {
		return 0, fmt.Errorf("Cannot convert between units of different dimensions (%s to %s)", from, to)
	}
	return roundQty(qty * unitToBase[from] / unitToBase[to]), nil
}

func roundQty(v float64) float64 {
	r := math.Round(v*1e8) / 1e8
	if math.Abs(r) < qtyTolerance {
		return 0
	}
	return r
}

func roundCost10(v float64) float64 {
	d := decimal.NewFromFloat(v).Round(10)
	f, _ := d.Float64()
	if f == 0 {
		return 0
	}
	return f
}

func roundMoney(v float64, decimals int) float64 {
	d := decimal.NewFromFloat(v).Round(int32(decimals))
	f, _ := d.Float64()
	return f
}

func newID(prefix string) string {
	b := make([]byte, 12)
	_, _ = rand.Read(b)
	return prefix + hex.EncodeToString(b)
}

func currencyDecimals(db *sql.DB) int {
	m, err := store.ReadSettings(db)
	if err != nil || m["currency"] == "" {
		return 2
	}
	return tax.CurrencyDecimals(m["currency"])
}

func normalizeOptional(v *float64, field string, negativeOK bool) (*float64, error) {
	if v == nil {
		return nil, nil
	}
	if math.IsNaN(*v) || math.IsInf(*v, 0) {
		return nil, fmt.Errorf("%s must be a finite number", field)
	}
	if !negativeOK && *v < 0 {
		return nil, fmt.Errorf("%s must be non-negative", field)
	}
	out := *v
	return &out, nil
}

func scanSupply(sc interface{ Scan(...any) error }) (Supply, error) {
	var s Supply
	var active int
	var thr, cost sql.NullFloat64
	var deleted sql.NullString
	err := sc.Scan(&s.ID, &s.Name, &s.BaseUnit, &s.StockQuantity, &thr, &cost, &active, &deleted, &s.CreatedAt, &s.UpdatedAt)
	s.Active = active != 0
	if thr.Valid {
		v := thr.Float64
		s.LowStockThreshold = &v
	}
	if cost.Valid {
		v := cost.Float64
		s.UnitCost = &v
	}
	return s, err
}

func scanMovement(sc interface{ Scan(...any) error }) (Movement, error) {
	var m Movement
	var name, actor, reason, refType, refID sql.NullString
	var unitCost, totalCost, unitCostAfter sql.NullFloat64
	err := sc.Scan(&m.ID, &m.SupplyID, &name, &m.QuantityDelta, &m.MovementType, &m.Unit, &m.StockAfter,
		&unitCost, &totalCost, &unitCostAfter, &reason, &m.ActorUserID, &actor, &refType, &refID, &m.CreatedAt)
	m.SupplyName = name.String
	m.ActorName = actor.String
	m.Reason = reason.String
	m.ReferenceType = refType.String
	m.ReferenceID = refID.String
	if unitCost.Valid {
		v := unitCost.Float64
		m.UnitCost = &v
	}
	if totalCost.Valid {
		v := totalCost.Float64
		m.TotalCost = &v
	}
	if unitCostAfter.Valid {
		v := unitCostAfter.Float64
		m.UnitCostAfter = &v
	}
	return m, err
}

type productStock struct {
	ID          string
	Name        string
	Track       int
	Stock       float64
	LinkProduct sql.NullString
	Factor      sql.NullFloat64
}

func nullFloat(v *float64) any {
	if v == nil {
		return nil
	}
	return *v
}

func nullStr(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func boolInt(v bool) int {
	if v {
		return 1
	}
	return 0
}
