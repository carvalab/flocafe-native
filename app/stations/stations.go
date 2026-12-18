// Package stations manages FloCafe's kitchen stations: staff-facing CRUD with
// the same validation as main/routes/kitchen-stations.ts, and the category
// routing rule of routeItemsToStations in main/routes/printers.ts (78635ea7).
package stations

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"

	"app/store"
)

type Station struct {
	ID          string        `json:"id"`
	Name        string        `json:"name"`
	Description string        `json:"description"`
	CategoryIDs []string      `json:"categoryIDs"`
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
	CategoryIDs []string `json:"categoryIDs"`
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

// normalizeCategoryIDs trims, drops duplicates and rejects blank entries
// (normalizeCategoryIds, kitchen-stations.ts:13).
func normalizeCategoryIDs(in []string) ([]string, error) {
	seen := map[string]bool{}
	out := []string{}
	for _, raw := range in {
		id := strings.TrimSpace(raw)
		if id == "" {
			return nil, fmt.Errorf("category_ids must be an array of valid category IDs")
		}
		if !seen[id] {
			seen[id] = true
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

func parseStoredCategoryIDs(raw sql.NullString) []string {
	if !raw.Valid {
		return []string{}
	}
	var parsed []any
	if err := json.Unmarshal([]byte(raw.String), &parsed); err != nil {
		return []string{}
	}
	out := []string{}
	for _, v := range parsed {
		if s, ok := v.(string); ok && strings.TrimSpace(s) != "" {
			out = append(out, strings.TrimSpace(s))
		}
	}
	return out
}

func categoryIDsExist(db *sql.DB, ids []string) (bool, error) {
	if len(ids) == 0 {
		return true, nil
	}
	placeholders := strings.TrimSuffix(strings.Repeat("?,", len(ids)), ",")
	args := make([]any, len(ids))
	for i, id := range ids {
		args[i] = id
	}
	rows, err := db.Query(`SELECT id FROM categories WHERE deleted_at IS NULL AND is_active = 1 AND id IN (`+placeholders+`)`, args...)
	if err != nil {
		return false, err
	}
	defer rows.Close()
	count := 0
	for rows.Next() {
		count++
	}
	return count == len(ids), rows.Err()
}

func printerExists(db *sql.DB, id string) (bool, error) {
	var found string
	err := db.QueryRow(`SELECT id FROM printers WHERE id = ?`, id).Scan(&found)
	if err == sql.ErrNoRows {
		return false, nil
	}
	return err == nil, err
}

// removeCategoriesFromOtherStations clears claimed categories from every other
// active station (removeCategoriesFromOtherStations, kitchen-stations.ts:52).
func removeCategoriesFromOtherStations(tx *sql.Tx, claimed []string, excludedID, now string) error {
	if len(claimed) == 0 {
		return nil
	}
	rows, err := tx.Query(`SELECT id, category_ids FROM kitchen_stations WHERE is_active = 1 AND id != ?`, excludedID)
	if err != nil {
		return err
	}
	type row struct {
		id       string
		category sql.NullString
	}
	var others []row
	for rows.Next() {
		var r row
		if err := rows.Scan(&r.id, &r.category); err != nil {
			rows.Close()
			return err
		}
		others = append(others, r)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}
	rows.Close()
	claimedSet := map[string]bool{}
	for _, id := range claimed {
		claimedSet[id] = true
	}
	for _, other := range others {
		assigned := parseStoredCategoryIDs(other.category)
		remaining := []string{}
		moved := false
		for _, id := range assigned {
			if claimedSet[id] {
				moved = true
				continue
			}
			remaining = append(remaining, id)
		}
		if !moved {
			continue
		}
		encoded, _ := json.Marshal(remaining)
		if _, err := tx.Exec(`UPDATE kitchen_stations SET category_ids = ?, updated_at = ? WHERE id = ?`,
			string(encoded), now, other.id); err != nil {
			return err
		}
	}
	return nil
}

func scanStation(sc interface{ Scan(...any) error }) (Station, error) {
	var s Station
	var description, categoryIDs sql.NullString
	var printerID sql.NullString
	var port sql.NullInt64
	var active int
	err := sc.Scan(&s.ID, &s.Name, &description, &categoryIDs, &printerID, &port, &active, &s.SortOrder)
	if err != nil {
		return Station{}, err
	}
	s.Description = description.String
	s.CategoryIDs = parseStoredCategoryIDs(categoryIDs)
	s.PrinterID = printerID.String
	s.PrinterPort = int(port.Int64)
	s.IsActive = active == 1
	return s, nil
}

const stationColumns = `id, name, description, category_ids, printer_id, printer_port, is_active, sort_order`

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
	ids, err := normalizeCategoryIDs(in.CategoryIDs)
	if err != nil {
		return Station{}, err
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

	var existingCategory sql.NullString
	if !creating {
		var found string
		err := db.QueryRow(`SELECT category_ids FROM kitchen_stations WHERE id = ?`, in.ID).Scan(&existingCategory)
		if err == sql.ErrNoRows {
			return Station{}, ErrNotFound
		}
		if err != nil {
			return Station{}, err
		}
		if err := db.QueryRow(`SELECT id FROM kitchen_stations WHERE id = ?`, in.ID).Scan(&found); err != nil {
			return Station{}, err
		}
	}

	// Update keeps historical category links and only requires newly routed
	// categories to be active (kitchen-stations.ts:288).
	checkIDs := ids
	if !creating {
		previous := map[string]bool{}
		for _, id := range parseStoredCategoryIDs(existingCategory) {
			previous[id] = true
		}
		checkIDs = []string{}
		for _, id := range ids {
			if !previous[id] {
				checkIDs = append(checkIDs, id)
			}
		}
	}
	okCategories, err := categoryIDsExist(db, checkIDs)
	if err != nil {
		return Station{}, err
	}
	if !okCategories {
		return Station{}, fmt.Errorf("One or more category_ids do not match an existing category")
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
	tx, err := db.Begin()
	if err != nil {
		return Station{}, err
	}
	defer tx.Rollback()
	encodedCategories, _ := json.Marshal(ids)
	categoryValue := string(encodedCategories)
	if creating && len(ids) == 0 {
		categoryValue = ""
	}
	nullable := func(v string) any {
		if v == "" {
			return nil
		}
		return v
	}
	var stationID string
	if creating {
		stationID = newID()
		if err := removeCategoriesFromOtherStations(tx, ids, stationID, now); err != nil {
			return Station{}, err
		}
		var catArg any = categoryValue
		if len(ids) == 0 {
			catArg = nil
		}
		if _, err := tx.Exec(`INSERT INTO kitchen_stations
			(id, name, description, category_ids, printer_id, printer_ip, printer_port, printer_name, is_active, sort_order, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, NULL, 9100, NULL, 1, ?, ?, ?)`,
			stationID, name, nullable(strings.TrimSpace(in.Description)), catArg, nullable(printerID), in.SortOrder, now, now); err != nil {
			return Station{}, err
		}
	} else {
		stationID = in.ID
		if err := removeCategoriesFromOtherStations(tx, ids, stationID, now); err != nil {
			return Station{}, err
		}
		active := 1
		if in.IsActive != nil && !*in.IsActive {
			active = 0
		} else if in.IsActive == nil {
			if err := tx.QueryRow(`SELECT is_active FROM kitchen_stations WHERE id = ?`, stationID).Scan(&active); err != nil {
				return Station{}, err
			}
		}
		if _, err := tx.Exec(`UPDATE kitchen_stations SET name = ?, description = ?, category_ids = ?,
			printer_id = ?, is_active = ?, sort_order = ?, updated_at = ? WHERE id = ?`,
			name, nullable(strings.TrimSpace(in.Description)), categoryValue, nullable(printerID),
			active, in.SortOrder, now, stationID); err != nil {
			return Station{}, err
		}
	}
	if err := tx.Commit(); err != nil {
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
