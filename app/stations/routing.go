package stations

import (
	"database/sql"
	"encoding/json"
	"strconv"
	"strings"

	"app/settings"
)

// Printer is the station's printer as the KOT split needs it.
type Printer = settings.Printer

// Group is one ticket of the station split. Indexes point at the input items.
type Group struct {
	StationName string
	Printer     *Printer
	Indexes     []int
}

type routableStation struct {
	id          string
	name        string
	categoryIDs []string
	printer     *Printer
}

// parseStationCategories returns nil when the stored value is malformed;
// FloCafe drops such stations from routing (printers.ts:1422).
func parseStationCategories(raw sql.NullString) ([]string, bool) {
	if !raw.Valid || strings.TrimSpace(raw.String) == "" {
		return []string{}, true
	}
	var parsed any
	if err := json.Unmarshal([]byte(raw.String), &parsed); err != nil {
		return nil, false
	}
	arr, ok := parsed.([]any)
	if !ok {
		return nil, false
	}
	out := []string{}
	for _, v := range arr {
		if v == nil {
			continue
		}
		s := strings.TrimSpace(toText(v))
		if s != "" {
			out = append(out, s)
		}
	}
	return out, true
}

func toText(v any) string {
	switch t := v.(type) {
	case string:
		return t
	case float64:
		return strconv.FormatFloat(t, 'f', -1, 64)
	default:
		b, _ := json.Marshal(v)
		return string(b)
	}
}

// RouteItems mirrors FloCafe's routeItemsToStations (main/routes/printers.ts:1407):
// items go to the active station that owns their category, then their parent
// category, then the first station with no categories. Unmatched items land on
// a fallback "Kitchen" ticket with no printer.
func RouteItems(db *sql.DB, productIDs []string) ([]Group, error) {
	type rawStation struct {
		id, name, printerID string
		categoryIDs         sql.NullString
	}
	rows, err := db.Query(`SELECT id, name, category_ids, printer_id FROM kitchen_stations
		WHERE is_active = 1 AND printer_id IS NOT NULL`)
	if err != nil {
		return nil, err
	}
	var raw []rawStation
	for rows.Next() {
		var r rawStation
		if err := rows.Scan(&r.id, &r.name, &r.categoryIDs, &r.printerID); err != nil {
			rows.Close()
			return nil, err
		}
		raw = append(raw, r)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()
	var candidates []routableStation
	for _, r := range raw {
		ids, ok := parseStationCategories(r.categoryIDs)
		if !ok {
			continue
		}
		printer, err := settings.ReadPrinterByID(db, r.printerID)
		if err != nil {
			return nil, err
		}
		if printer == nil {
			continue
		}
		candidates = append(candidates, routableStation{id: r.id, name: r.name, categoryIDs: ids, printer: printer})
	}

	if len(candidates) == 0 {
		return []Group{{StationName: "Kitchen", Printer: nil, Indexes: allIndexes(len(productIDs))}}, nil
	}
	var restricted []routableStation
	var unrestricted *routableStation
	for i := range candidates {
		if len(candidates[i].categoryIDs) > 0 {
			restricted = append(restricted, candidates[i])
		} else if unrestricted == nil {
			unrestricted = &candidates[i]
		}
	}
	findByCategory := func(categoryID string) *routableStation {
		if categoryID == "" {
			return nil
		}
		for i := range restricted {
			for _, id := range restricted[i].categoryIDs {
				if id == categoryID {
					return &restricted[i]
				}
			}
		}
		return nil
	}

	type productCategory struct{ categoryID, parentID string }
	cache := map[string]productCategory{}
	lookup := func(productID string) (productCategory, error) {
		if pc, ok := cache[productID]; ok {
			return pc, nil
		}
		var pc productCategory
		var categoryID, parentID sql.NullString
		err := db.QueryRow(`SELECT p.category_id, c.parent_id FROM products p
			LEFT JOIN categories c ON c.id = p.category_id WHERE p.id = ?`, productID).
			Scan(&categoryID, &parentID)
		if err != nil && err != sql.ErrNoRows {
			return pc, err
		}
		pc.categoryID = categoryID.String
		pc.parentID = parentID.String
		cache[productID] = pc
		return pc, nil
	}

	order := []string{}
	groups := map[string]*Group{}
	var unrouted []int
	for index, productID := range productIDs {
		pc, err := lookup(productID)
		if err != nil {
			return nil, err
		}
		matched := findByCategory(pc.categoryID)
		if matched == nil {
			matched = findByCategory(pc.parentID)
		}
		if matched == nil {
			matched = unrestricted
		}
		if matched == nil {
			unrouted = append(unrouted, index)
			continue
		}
		g, ok := groups[matched.id]
		if !ok {
			g = &Group{StationName: matched.name, Printer: matched.printer}
			groups[matched.id] = g
			order = append(order, matched.id)
		}
		g.Indexes = append(g.Indexes, index)
	}
	result := []Group{}
	for _, id := range order {
		result = append(result, *groups[id])
	}
	if len(unrouted) > 0 {
		result = append(result, Group{StationName: "Kitchen", Printer: nil, Indexes: unrouted})
	}
	return result, nil
}

func allIndexes(n int) []int {
	out := make([]int, n)
	for i := range out {
		out[i] = i
	}
	return out
}
