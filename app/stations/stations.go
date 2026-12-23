// Package stations manages FloCafe's kitchen stations: staff-facing CRUD with
// the same validation as main/routes/kitchen-stations.ts, and where each menu
// item prints and shows (main/services/station-routing.ts, kds-station-scope.ts).
package stations

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"app/store"
)

type Station struct {
	ID          string        `json:"id"`
	Name        string        `json:"name"`
	Description string        `json:"description"`
	RoutingMode string        `json:"routingMode"` // all, selected or rest
	CategoryIDs []string      `json:"categoryIDs"`
	ProductIDs  []string      `json:"productIDs"`
	PrinterID   string        `json:"printerID"`
	PrinterPort int           `json:"printerPort"`
	IsActive    bool          `json:"isActive"`
	SortOrder   int           `json:"sortOrder"`
	Users       []StationUser `json:"users"`
}

// StationInput is the editable part of a station. ID empty creates a station.
type StationInput struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	RoutingMode string   `json:"routingMode"` // "" follows the picks
	CategoryIDs []string `json:"categoryIDs"`
	ProductIDs  []string `json:"productIDs"`
	PrinterID   string   `json:"printerID"`
	SortOrder   int      `json:"sortOrder"`
	IsActive    *bool    `json:"isActive"`
}

type PrinterOption struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Connection string `json:"connection"`
	Target     string `json:"target"`
	IsDefault  bool   `json:"isDefault"`
}

func newID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	h := hex.EncodeToString(b)
	return h[0:8] + "-" + h[8:12] + "-" + h[12:16] + "-" + h[16:20] + "-" + h[20:32]
}

// normalizeIDs trims, drops duplicates and rejects blank entries
// (normalizeIdList, main/services/station-routing-input.ts:19).
func normalizeIDs(in []string, column, kind string) ([]string, error) {
	out := []string{}
	for _, raw := range in {
		id := strings.TrimSpace(raw)
		if id == "" {
			return nil, fmt.Errorf("%s must be an array of valid %s IDs", column, kind)
		}
		if !slices.Contains(out, id) {
			out = append(out, id)
		}
	}
	return out, nil
}

func normalizeName(raw string) (string, bool) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || len([]rune(trimmed)) > 100 {
		return "", false
	}
	return trimmed, true
}

// checkNewIDs refuses an id that was not on the station before and that query does
// not find. A pick archived later stays, so the station keeps working.
func checkNewIDs(db *sql.DB, query string, ids, stored []string, refusal string) error {
	for _, id := range ids {
		if slices.Contains(stored, id) {
			continue
		}
		var found string
		if err := db.QueryRow(query, id).Scan(&found); err == sql.ErrNoRows {
			return errors.New(refusal)
		} else if err != nil {
			return err
		}
	}
	return nil
}

func printerExists(db *sql.DB, id string) (bool, error) {
	var found string
	err := db.QueryRow(`SELECT id FROM printers WHERE id = ?`, id).Scan(&found)
	if err == sql.ErrNoRows {
		return false, nil
	}
	return err == nil, err
}

func scanStation(sc interface{ Scan(...any) error }) (Station, error) {
	var s Station
	var description, savedMode, categoryIDs, productIDs sql.NullString
	var printerID sql.NullString
	var port sql.NullInt64
	var active int
	err := sc.Scan(&s.ID, &s.Name, &description, &savedMode, &categoryIDs, &productIDs, &printerID, &port, &active, &s.SortOrder)
	if err != nil {
		return Station{}, err
	}
	s.Description = description.String
	var ok bool
	s.CategoryIDs, ok = parseIDs(categoryIDs)
	s.ProductIDs, _ = parseIDs(productIDs)
	s.RoutingMode = effectiveMode(savedMode.String, s.CategoryIDs, !ok)
	s.PrinterID = printerID.String
	s.PrinterPort = int(port.Int64)
	s.IsActive = active == 1
	return s, nil
}

const stationColumns = `id, name, description, routing_mode, category_ids, product_ids, printer_id, printer_port, is_active, sort_order`

func listStations(db *sql.DB, where string) ([]Station, error) {
	rows, err := db.Query(`SELECT ` + stationColumns + ` FROM kitchen_stations ` + where + ` ORDER BY sort_order, name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Station{}
	for rows.Next() {
		s, err := scanStation(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	rows.Close()
	if err := fillUsers(db, out); err != nil {
		return nil, err
	}
	return out, nil
}

// List returns the active stations, ordered like FloCafe GET /api/kitchen-stations.
func List() ([]Station, error) {
	db, err := store.Open()
	if err != nil {
		return nil, err
	}
	defer db.Close()
	return listStations(db, "WHERE is_active = 1")
}

// ListPrinters returns every printer row for the station printer select.
func ListPrinters() ([]PrinterOption, error) {
	db, err := store.Open()
	if err != nil {
		return nil, err
	}
	defer db.Close()
	rows, err := db.Query(`SELECT id, name, connection_type, COALESCE(ip_address, ''), COALESCE(port, 9100), is_default
		FROM printers ORDER BY is_default DESC, name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []PrinterOption{}
	for rows.Next() {
		var p PrinterOption
		var ip string
		var port int
		var isDefault int
		if err := rows.Scan(&p.ID, &p.Name, &p.Connection, &ip, &port, &isDefault); err != nil {
			return nil, err
		}
		p.IsDefault = isDefault == 1
		switch p.Connection {
		case "network":
			if ip != "" {
				p.Target = fmt.Sprintf("tcp://%s:%d", ip, port)
			}
		case "usb":
			p.Target = "queue://" + p.Name
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

var ErrNotFound = fmt.Errorf("Kitchen station not found")

// Save creates a station when in.ID is empty, otherwise updates it.
func Save(in StationInput) (Station, error) {
	categoryIDs, err := normalizeIDs(in.CategoryIDs, "category_ids", "category")
	if err != nil {
		return Station{}, err
	}
	productIDs, err := normalizeIDs(in.ProductIDs, "product_ids", "product")
	if err != nil {
		return Station{}, err
	}
	mode := in.RoutingMode
	switch mode {
	case ModeAll, ModeRest:
		categoryIDs, productIDs = nil, nil
	case ModeSelected, "":
		if len(categoryIDs)+len(productIDs) > 0 {
			mode = ModeSelected
		} else if mode == "" {
			mode = ModeRest
		} else {
			return Station{}, errors.New("Choose at least one category or menu item for this station.")
		}
	default:
		return Station{}, errors.New("routing_mode must be one of all, selected or rest")
	}
	creating := strings.TrimSpace(in.ID) == ""
	name, ok := normalizeName(in.Name)
	if !ok {
		if creating {
			return Station{}, fmt.Errorf("Name is required (1-100 characters)")
		}
		return Station{}, fmt.Errorf("Name must be 1-100 characters")
	}
	printerID := strings.TrimSpace(in.PrinterID)

	db, err := store.Open()
	if err != nil {
		return Station{}, err
	}
	defer db.Close()

	stored := Station{}
	if !creating {
		if stored, err = scanStation(db.QueryRow(`SELECT `+stationColumns+` FROM kitchen_stations WHERE id = ?`, in.ID)); err == sql.ErrNoRows {
			return Station{}, ErrNotFound
		} else if err != nil {
			return Station{}, err
		}
	}
	if err := checkNewIDs(db, `SELECT id FROM categories WHERE deleted_at IS NULL AND is_active = 1 AND id = ?`,
		categoryIDs, stored.CategoryIDs, "One or more category_ids do not match an existing category"); err != nil {
		return Station{}, err
	}
	if err := checkNewIDs(db, `SELECT id FROM products WHERE deleted_at IS NULL AND id = ?`,
		productIDs, stored.ProductIDs, "One or more product_ids do not match an existing menu item"); err != nil {
		return Station{}, err
	}
	active := creating || stored.IsActive
	if in.IsActive != nil && !creating {
		active = *in.IsActive
	}
	// A store that already has two keeps working; only a change into a second one
	// is refused (main/routes/kitchen-stations.ts:324-333).
	if active && mode == ModeRest && !(stored.IsActive && stored.RoutingMode == ModeRest) {
		others, err := listStations(db, "WHERE is_active = 1")
		if err != nil {
			return Station{}, err
		}
		for _, o := range others {
			if o.ID != stored.ID && o.RoutingMode == ModeRest {
				return Station{}, fmt.Errorf("Only one active station can print everything else, and %q already does.", o.Name)
			}
		}
	}
	if printerID != "" {
		okPrinter, err := printerExists(db, printerID)
		if err != nil {
			return Station{}, err
		}
		if !okPrinter {
			return Station{}, fmt.Errorf("printer_id does not match an existing printer")
		}
	}

	now := store.NowDB()
	nullable := func(v string) any {
		if v == "" {
			return nil
		}
		return v
	}
	idList := func(ids []string) any {
		if len(ids) == 0 {
			return nil
		}
		encoded, _ := json.Marshal(ids)
		return string(encoded)
	}
	description := nullable(strings.TrimSpace(in.Description))
	stationID := in.ID
	if creating {
		stationID = newID()
		_, err = db.Exec(`INSERT INTO kitchen_stations
			(id, name, description, routing_mode, category_ids, product_ids, printer_id, printer_ip, printer_port, printer_name, is_active, sort_order, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, NULL, 9100, NULL, 1, ?, ?, ?)`,
			stationID, name, description, mode, idList(categoryIDs), idList(productIDs), nullable(printerID), in.SortOrder, now, now)
	} else {
		_, err = db.Exec(`UPDATE kitchen_stations SET name = ?, description = ?, routing_mode = ?, category_ids = ?,
			product_ids = ?, printer_id = ?, is_active = ?, sort_order = ?, updated_at = ? WHERE id = ?`,
			name, description, mode, idList(categoryIDs), idList(productIDs), nullable(printerID), active, in.SortOrder, now, stationID)
	}
	if err != nil {
		return Station{}, err
	}
	return Get(stationID)
}

// Get returns one station, archived or active.
func Get(id string) (Station, error) {
	db, err := store.Open()
	if err != nil {
		return Station{}, err
	}
	defer db.Close()
	row := db.QueryRow(`SELECT `+stationColumns+` FROM kitchen_stations WHERE id = ?`, id)
	s, err := scanStation(row)
	if err == sql.ErrNoRows {
		return Station{}, ErrNotFound
	}
	if err != nil {
		return Station{}, err
	}
	users, err := stationUsers(db, s.ID)
	if err != nil {
		return Station{}, err
	}
	s.Users = users
	return s, nil
}

// Delete archives the station; FloCafe refuses while tables point at it
// (kitchen-stations.ts:506).
func Delete(id string) error {
	db, err := store.Open()
	if err != nil {
		return err
	}
	defer db.Close()
	var found string
	err = db.QueryRow(`SELECT id FROM kitchen_stations WHERE id = ?`, id).Scan(&found)
	if err == sql.ErrNoRows {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	var tables int
	if err := db.QueryRow(`SELECT COUNT(*) FROM tables WHERE kitchen_station_id = ?`, id).Scan(&tables); err != nil {
		return err
	}
	if tables > 0 {
		return fmt.Errorf("Cannot delete station with assigned tables")
	}
	_, err = db.Exec(`UPDATE kitchen_stations SET is_active = 0, updated_at = ? WHERE id = ?`, store.NowDB(), id)
	return err
}
