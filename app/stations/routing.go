package stations

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"app/settings"
)

// Printer is the station's printer as the KOT split needs it.
type Printer = settings.Printer

// What a station takes (FloCafe main/services/station-routing-mode.ts).
const (
	ModeAll      = "all"      // every item
	ModeSelected = "selected" // its picked categories and menu items
	ModeRest     = "rest"     // what no other station picked
)

const defaultStation = "Kitchen"

type station struct {
	id, name    string
	savedMode   string // "" on a station saved before FloCafe v164
	mode        string
	categoryIDs []string
	productIDs  []string
	malformed   bool // FloCafe keeps a station with an unreadable category list out of routing
	printer     *Printer
}

type category struct {
	parent  string
	deleted bool
}

// router answers where a menu item goes: which printers, and which kitchen
// boards. It ports main/services/station-routing.ts and kds-station-scope.ts.
type router struct {
	stations   []*station
	categories map[string]category
}

// parseIDs reads a stored JSON id list; ok is false when it is malformed.
func parseIDs(raw sql.NullString) (ids []string, ok bool) {
	ids = []string{}
	if strings.TrimSpace(raw.String) == "" {
		return ids, true
	}
	var stored []any
	if err := json.Unmarshal([]byte(raw.String), &stored); err != nil || stored == nil {
		return ids, false
	}
	for _, v := range stored {
		if v == nil {
			continue
		}
		if id := toText(v); strings.TrimSpace(id) != "" && !slices.Contains(ids, id) {
			ids = append(ids, id)
		}
	}
	return ids, true
}

func toText(v any) string {
	if f, ok := v.(float64); ok {
		return strconv.FormatFloat(f, 'f', -1, 64)
	}
	return fmt.Sprint(v)
}

// effectiveMode is the saved mode, or the one an older station's categories imply.
func effectiveMode(saved string, categoryIDs []string, malformed bool) string {
	switch {
	case saved == ModeAll || saved == ModeSelected || saved == ModeRest:
		return saved
	case malformed || len(categoryIDs) > 0:
		return ModeSelected
	}
	return ModeRest
}

func loadRouter(db *sql.DB) (*router, error) {
	r := &router{categories: map[string]category{}}
	rows, err := db.Query(`SELECT id, COALESCE(parent_id, ''), deleted_at IS NOT NULL FROM categories`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		var c category
		if err := rows.Scan(&id, &c.parent, &c.deleted); err != nil {
			return nil, err
		}
		r.categories[id] = c
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	rows, err = db.Query(`SELECT id, name, COALESCE(routing_mode, ''), category_ids, product_ids, COALESCE(printer_id, '')
		FROM kitchen_stations WHERE is_active = 1`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	printerIDs := []string{}
	for rows.Next() {
		s := &station{}
		var categories, products sql.NullString
		var printerID string
		if err := rows.Scan(&s.id, &s.name, &s.savedMode, &categories, &products, &printerID); err != nil {
			return nil, err
		}
		var ok bool
		s.categoryIDs, ok = parseIDs(categories)
		s.malformed = !ok
		s.productIDs, _ = parseIDs(products)
		s.mode = effectiveMode(s.savedMode, s.categoryIDs, s.malformed)
		r.stations = append(r.stations, s)
		printerIDs = append(printerIDs, printerID)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	rows.Close()
	for i, s := range r.stations {
		if printerIDs[i] == "" {
			continue
		}
		if s.printer, err = settings.ReadPrinterByID(db, printerIDs[i]); err != nil {
			return nil, err
		}
	}
	return r, nil
}

// selecting lists the stations that route by their picks.
func (r *router) selecting() []*station {
	out := []*station{}
	for _, s := range r.stations {
		if s.mode == ModeSelected && !s.malformed {
			out = append(out, s)
		}
	}
	return out
}

// matching lists the stations that picked the item. A menu item pick adds to a
// category pick; an exact category beats its parent.
func (r *router) matching(from []*station, productID, categoryID string) []*station {
	pickedCategory := func(id string) bool {
		return id != "" && slices.ContainsFunc(from, func(s *station) bool { return slices.Contains(s.categoryIDs, id) })
	}
	if !pickedCategory(categoryID) {
		categoryID = r.categories[categoryID].parent
	}
	out := []*station{}
	for _, s := range from {
		if productID != "" && slices.Contains(s.productIDs, productID) {
			out = append(out, s)
		}
	}
	for _, s := range from {
		if categoryID != "" && slices.Contains(s.categoryIDs, categoryID) && !slices.Contains(out, s) {
			out = append(out, s)
		}
	}
	return out
}

// route lists the stations that print one item. A nil entry is the default
// ticket; a station without a printer is there only when it takes every item.
func (r *router) route(productID, categoryID string) []*station {
	out := []*station{}
	add := func(s *station) {
		if !slices.Contains(out, s) {
			out = append(out, s)
		}
	}
	var rest *station
	for _, s := range r.stations {
		if s.mode == ModeRest && s.printer != nil && rest == nil {
			rest = s
		}
	}
	for _, printing := range []bool{true, false} {
		for _, s := range r.stations {
			if s.mode == ModeAll && (s.printer != nil) == printing {
				add(s)
			}
		}
	}
	canPrint := func(s *station) bool { return s.printer != nil }
	selecting := r.selecting()
	matched := r.matching(selecting, productID, categoryID)
	printing := r.matching(slices.DeleteFunc(slices.Clone(selecting), func(s *station) bool { return !canPrint(s) }), productID, categoryID)
	for _, s := range printing {
		add(s)
	}
	// A station that cannot print hands its copy on, unless a printing station
	// already took the item through its parent category.
	lost := slices.ContainsFunc(matched, func(s *station) bool { return !canPrint(s) })
	handOn := lost && (len(printing) == 0 || slices.ContainsFunc(matched, canPrint))
	if handOn || (len(printing) == 0 && rest != nil) || len(out) == 0 {
		add(rest)
	}
	return out
}

// Group is one ticket of the station split. Indexes point at the input items.
type Group struct {
	StationName string
	Printer     *Printer
	Indexes     []int
}

// RouteItems splits order items into one ticket per station (routeItemsToStations,
// main/services/station-routing.ts:91). An item can be on several tickets.
func RouteItems(db *sql.DB, productIDs []string) ([]Group, error) {
	r, err := loadRouter(db)
	if err != nil {
		return nil, err
	}
	categoryOf := map[string]string{}
	order := []*station{}
	groups := map[*station]*Group{}
	for i, id := range productIDs {
		if _, ok := categoryOf[id]; !ok {
			var categoryID sql.NullString
			if err := db.QueryRow(`SELECT category_id FROM products WHERE id = ?`, id).Scan(&categoryID); err != nil && err != sql.ErrNoRows {
				return nil, err
			}
			categoryOf[id] = categoryID.String
		}
		for _, s := range r.route(id, categoryOf[id]) {
			g := groups[s]
			if g == nil {
				g = &Group{StationName: defaultStation}
				if s != nil {
					g.StationName, g.Printer = s.name, s.printer
				}
				groups[s] = g
				order = append(order, s)
			}
			g.Indexes = append(g.Indexes, i)
		}
	}
	// Station printers first, then "every item" stations that print on the
	// default printer, then the default ticket.
	rank := func(s *station) int {
		switch {
		case s == nil:
			return 2
		case s.printer == nil:
			return 1
		}
		return 0
	}
	slices.SortStableFunc(order, func(a, b *station) int { return rank(a) - rank(b) })
	out := []Group{}
	for _, s := range order {
		out = append(out, *groups[s])
	}
	return out, nil
}
