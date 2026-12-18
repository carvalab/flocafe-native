package settings

import (
	"crypto/rand"
	"fmt"
	"strings"

	"app/perm"
	"app/store"
)

// Named counters, added by FloCafe schema v161 (main/db.ts migration 161).
type Counter struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Role      string `json:"role"` // ordering, payment, combined
	IsActive  bool   `json:"isActive"`
	SortOrder int    `json:"sortOrder"`
}

type CountersState struct {
	Enabled   bool      `json:"enabled"`
	Supported bool      `json:"supported"`
	Counters  []Counter `json:"counters"`
}

func GetCounters() (CountersState, error) {
	m, err := readMap()
	if err != nil {
		return CountersState{}, err
	}
	st := CountersState{Enabled: m["multi_counter_enabled"] == "true", Counters: []Counter{}}
	db, err := store.Open()
	if err != nil {
		return CountersState{}, err
	}
	defer db.Close()
	st.Supported = true
	rows, err := db.Query(`SELECT id, name, role, is_active, COALESCE(sort_order, 0) FROM counters
		ORDER BY sort_order ASC, name ASC`)
	if err != nil {
		return CountersState{}, err
	}
	defer rows.Close()
	for rows.Next() {
		var c Counter
		var active int
		if err := rows.Scan(&c.ID, &c.Name, &c.Role, &active, &c.SortOrder); err != nil {
			return CountersState{}, err
		}
		c.IsActive = active != 0
		st.Counters = append(st.Counters, c)
	}
	return st, rows.Err()
}

// SetMultiCounter writes multi_counter_enabled like PUT /api/settings/multi_counter_enabled
// (main/routes/settings.ts:2755-2781).
func SetMultiCounter(value bool) error {
	return writeKeys(map[string]string{"multi_counter_enabled": boolString(value)})
}

func normalizeCounter(c *Counter) error {
	c.Name = strings.TrimSpace(c.Name)
	if c.Name == "" || len(c.Name) > 100 {
		return fmt.Errorf("Counter name is required (1-100 characters)")
	}
	switch c.Role {
	case "ordering", "payment", "combined":
	default:
		return fmt.Errorf("Counter role must be ordering, payment, or combined")
	}
	return nil
}

func newCounterID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("cnt_%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

// SaveCounter creates a counter when ID is empty, else updates it, with the
// validation of POST/PUT /api/counters (main/routes/counters.ts:125-215).
func SaveCounter(c Counter) (Counter, error) {
	if err := normalizeCounter(&c); err != nil {
		return Counter{}, err
	}
	db, err := store.Open()
	if err != nil {
		return Counter{}, err
	}
	defer db.Close()
	active := 0
	if c.IsActive {
		active = 1
	}
	now := store.NowDB()
	if c.ID == "" {
		c.ID = newCounterID()
		if _, err := db.Exec(`INSERT INTO counters (id, name, role, is_active, sort_order, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?)`, c.ID, c.Name, c.Role, active, c.SortOrder, now, now); err != nil {
			return Counter{}, err
		}
		return c, nil
	}
	res, err := db.Exec(`UPDATE counters SET name = ?, role = ?, is_active = ?, sort_order = ?, updated_at = ? WHERE id = ?`,
		c.Name, c.Role, active, c.SortOrder, now, c.ID)
	if err != nil {
		return Counter{}, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return Counter{}, fmt.Errorf("Counter not found")
	}
	return c, nil
}

func DeleteCounter(id string) error {
	db, err := store.Open()
	if err != nil {
		return err
	}
	defer db.Close()
	res, err := db.Exec(`DELETE FROM counters WHERE id = ?`, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return fmt.Errorf("Counter not found")
	}
	return nil
}

func ownerRequire(actorID string) error {
	a, err := perm.Require(actorID, "settings.manage")
	if err != nil {
		return err
	}
	if a.Role != "owner" {
		return fmt.Errorf("Only the store owner can modify counter configuration")
	}
	return nil
}

func GetCountersAs(actorID string) (CountersState, error) {
	if _, err := perm.Require(actorID, "settings.view"); err != nil {
		return CountersState{}, err
	}
	return GetCounters()
}

func SetMultiCounterAs(actorID string, value bool) (CountersState, error) {
	if err := ownerRequire(actorID); err != nil {
		return CountersState{}, err
	}
	if err := SetMultiCounter(value); err != nil {
		return CountersState{}, err
	}
	return GetCounters()
}

func SaveCounterAs(actorID string, c Counter) (CountersState, error) {
	if err := ownerRequire(actorID); err != nil {
		return CountersState{}, err
	}
	if _, err := SaveCounter(c); err != nil {
		return CountersState{}, err
	}
	return GetCounters()
}

func DeleteCounterAs(actorID, id string) (CountersState, error) {
	if err := ownerRequire(actorID); err != nil {
		return CountersState{}, err
	}
	if err := DeleteCounter(id); err != nil {
		return CountersState{}, err
	}
	return GetCounters()
}
