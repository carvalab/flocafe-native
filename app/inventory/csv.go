package inventory

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"

	"app/store"
)

// --- Supplies CSV ---

const SuppliesHeader = "name,base_unit,opening_stock,low_stock_threshold,is_active"

const SuppliesTemplate = SuppliesHeader + "\nEspresso Beans,kg,5,1,yes\nWhole Milk,l,20,5,yes\nOat Milk,l,8,2,yes\nBurger Buns,each,40,10,yes"

func SuppliesTemplateCSV() string { return SuppliesTemplate }

func csvCell(v string) string {
	if strings.ContainsAny(v, ",\"\n\r") {
		return `"` + strings.ReplaceAll(v, `"`, `""`) + `"`
	}
	return v
}

func quoteV1Cell(v string) string {
	s := v
	if len(s) > 0 && (s[0] == '=' || s[0] == '+' || s[0] == '-' || s[0] == '@') {
		s = "'" + s
	}
	if strings.HasPrefix(s, "'") {
		s = "'" + s
	}
	return csvCell(s)
}

// ExportSuppliesCSV writes the same columns and quote-v1 encoding as FloCafe.
func ExportSuppliesCSV() (string, error) {
	db, err := store.Open()
	if err != nil {
		return "", err
	}
	defer db.Close()
	if err := EnsureSchema(db); err != nil {
		return "", err
	}
	rows, err := exportSupplyRows(db)
	if err != nil {
		return "", err
	}
	lines := []string{SuppliesHeader + ",flo_csv_encoding"}
	for _, s := range rows {
		thr := ""
		if s.LowStockThreshold != nil {
			thr = strconv.FormatFloat(*s.LowStockThreshold, 'f', -1, 64)
		}
		active := "no"
		if s.Active {
			active = "yes"
		}
		stock := strconv.FormatFloat(s.StockQuantity, 'f', -1, 64)
		lines = append(lines, strings.Join([]string{
			quoteV1Cell(s.Name), csvCell(s.BaseUnit), stock, csvCell(thr), active, "quote-v1",
		}, ","))
	}
	return strings.Join(lines, "\n"), nil
}

func parseCSV(text string) ([][]string, error) {
	if len(text) > 100000 {
		return nil, fmt.Errorf("CSV exceeds the 100000-byte size limit")
	}
	var rows [][]string
	var row []string
	var cell strings.Builder
	inQuotes := false
	for i := 0; i < len(text); i++ {
		ch := text[i]
		if inQuotes {
			if ch == '"' {
				if i+1 < len(text) && text[i+1] == '"' {
					cell.WriteByte('"')
					i++
				} else {
					inQuotes = false
				}
			} else {
				cell.WriteByte(ch)
			}
			continue
		}
		switch ch {
		case '"':
			inQuotes = true
		case ',':
			row = append(row, cell.String())
			cell.Reset()
		case '\n':
			row = append(row, cell.String())
			cell.Reset()
			rows = append(rows, row)
			row = nil
		case '\r':
		default:
			cell.WriteByte(ch)
		}
	}
	if inQuotes {
		return nil, fmt.Errorf("CSV has an unclosed quote")
	}
	if cell.Len() > 0 || len(row) > 0 {
		row = append(row, cell.String())
		rows = append(rows, row)
	}
	return rows, nil
}

func parseNonNegative(v, field string) (float64, error) {
	if v == "" {
		return 0, nil
	}
	n, err := strconv.ParseFloat(v, 64)
	if err != nil || math.IsNaN(n) || math.IsInf(n, 0) || n < 0 {
		return 0, fmt.Errorf("%s must be a non-negative number", field)
	}
	return n, nil
}

func reviewTokenFor(csv string) string {
	raw, _ := json.Marshal([]any{"supplies", csv})
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])[:32]
}

// ImportSupplies follows FloCafe's two-step import: dryRun returns the plan and a
// review token; the commit must echo that token.
func ImportSupplies(csv string, dryRun bool, reviewToken string) (ImportPlan, error) {
	if csv == "" {
		return ImportPlan{}, fmt.Errorf("No CSV data provided")
	}
	table, err := parseCSV(csv)
	if err != nil {
		return ImportPlan{}, err
	}
	if len(table) == 0 {
		return ImportPlan{}, fmt.Errorf("No CSV data provided")
	}
	headers := make([]string, len(table[0]))
	for i, h := range table[0] {
		headers[i] = strings.ToLower(strings.TrimSpace(h))
	}
	col := func(name string) int {
		for i, h := range headers {
			if h == name {
				return i
			}
		}
		return -1
	}
	for _, req := range []string{"name", "base_unit"} {
		if col(req) < 0 {
			return ImportPlan{}, fmt.Errorf(`CSV is missing the "%s" column`, req)
		}
	}
	if len(table) < 2 {
		return ImportPlan{}, fmt.Errorf("CSV has no data rows")
	}
	db, err := store.Open()
	if err != nil {
		return ImportPlan{}, err
	}
	defer db.Close()
	if err := EnsureSchema(db); err != nil {
		return ImportPlan{}, err
	}
	existing, err := existingSupplyNames(db)
	if err != nil {
		return ImportPlan{}, err
	}
	plan := ImportPlan{DryRun: dryRun, ReviewToken: reviewTokenFor(csv), ToCreate: []ImportRow{}, SkippedExisting: []string{}, Errors: []RowIssue{}}
	seen := map[string]bool{}
	for i, cells := range table[1:] {
		line := i + 2
		if len(cells) > len(headers) {
			plan.Errors = append(plan.Errors, RowIssue{Row: line, Error: fmt.Sprintf("CSV row %d has %d cells; expected at most %d", line, len(cells), len(headers))})
			continue
		}
		get := func(name string) string {
			idx := col(name)
			if idx < 0 || idx >= len(cells) {
				return ""
			}
			return strings.TrimSpace(cells[idx])
		}
		name := get("name")
		key := strings.ToLower(name)
		fail := func(msg string) { plan.Errors = append(plan.Errors, RowIssue{Row: line, Error: msg}) }
		if name == "" {
			fail("name is required")
			continue
		}
		if len(name) > 200 {
			fail("name is too long")
			continue
		}
		if seen[key] {
			fail(fmt.Sprintf("duplicate supply %q in this file", name))
			continue
		}
		seen[key] = true
		unit := strings.ToLower(get("base_unit"))
		if !validUnit(unit) {
			fail("base_unit must be one of each, g, kg, ml, l")
			continue
		}
		opening, err := parseNonNegative(get("opening_stock"), "opening_stock")
		if err != nil {
			fail(err.Error())
			continue
		}
		rawThr := get("low_stock_threshold")
		var thr *float64
		if rawThr != "" {
			v, err := parseNonNegative(rawThr, "low_stock_threshold")
			if err != nil {
				fail(err.Error())
				continue
			}
			thr = &v
		}
		activeToken := strings.ToLower(get("is_active"))
		active := true
		switch activeToken {
		case "", "yes", "true", "1":
		case "no", "false", "0":
			active = false
		default:
			fail("is_active must be yes or no")
			continue
		}
		if existing[key] {
			plan.SkippedExisting = append(plan.SkippedExisting, name)
			continue
		}
		plan.ToCreate = append(plan.ToCreate, ImportRow{Row: line, Name: name, BaseUnit: unit, OpeningStock: opening, LowStockThreshold: thr, Active: active})
	}
	if dryRun {
		return plan, nil
	}
	if reviewToken != plan.ReviewToken {
		return ImportPlan{}, fmt.Errorf("Review the import first")
	}
	if len(plan.ToCreate) == 0 {
		return plan, nil
	}
	actor, err := defaultActorID(db)
	if err != nil {
		return ImportPlan{}, err
	}
	batchID := newID("batch_")
	now := store.NowDB()
	tx, err := db.Begin()
	if err != nil {
		return ImportPlan{}, err
	}
	defer tx.Rollback()
	for _, item := range plan.ToCreate {
		id := newID("sup_")
		if err := insertSupply(tx, id, item.Name, item.BaseUnit, item.LowStockThreshold, nil, item.Active, now); err != nil {
			return ImportPlan{}, err
		}
		if item.OpeningStock > 0 {
			if _, err := applyStockChange(tx, stockChange{
				SupplyID: id, Delta: item.OpeningStock, Type: "count", Unit: item.BaseUnit,
				Reason: "csv_import", ActorID: actor, RefType: "csv_import", RefID: batchID, Now: now,
			}); err != nil {
				return ImportPlan{}, err
			}
		}
	}
	payload, _ := json.Marshal(map[string]any{"created": len(plan.ToCreate)})
	if _, err := tx.Exec(`INSERT INTO inventory_csv_batches (id, kind, created_by, created_at, payload) VALUES (?, 'supplies', ?, ?, ?)`,
		batchID, actor, now, string(payload)); err != nil {
		return ImportPlan{}, err
	}
	if err := tx.Commit(); err != nil {
		return ImportPlan{}, err
	}
	plan.BatchID = batchID
	plan.Created = len(plan.ToCreate)
	return plan, nil
}
