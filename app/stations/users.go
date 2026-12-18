package stations

import (
	"database/sql"
	"fmt"
	"strings"

	"app/store"
)

// StationUser is a staff login assigned to a station, as FloCafe returns it
// from its station detail and assignment routes (main/routes/kitchen-stations.ts:112,489).
type StationUser struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Role string `json:"role"`
}

// stationUsers reads the logins linked to one station
// (kitchen-stations.ts:112-118).
func stationUsers(db *sql.DB, stationID string) ([]StationUser, error) {
	rows, err := db.Query(`SELECT u.id, u.name, u.role FROM station_users su
		JOIN users u ON u.id = su.user_id
		WHERE su.station_id = ?`, stationID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []StationUser{}
	for rows.Next() {
		var u StationUser
		if err := rows.Scan(&u.ID, &u.Name, &u.Role); err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

func fillUsers(db *sql.DB, stations []Station) error {
	for i := range stations {
		users, err := stationUsers(db, stations[i].ID)
		if err != nil {
			return err
		}
		stations[i].Users = users
	}
	return nil
}

// SetStationUsers replaces the full set of staff logins assigned to a station,
// like FloCafe PUT /api/kitchen-stations/:id/users (kitchen-stations.ts:422-499).
// Only active chef accounts can hold a station. It marks every affected login
// with station_assignments_configured = 1 and returns the new assigned logins.
// Not ported: FloCafe's audit_log row (kitchen-stations.ts:477); the MVP does not write that table yet.
func SetStationUsers(stationID string, userIDs []string) ([]StationUser, error) {
	if userIDs == nil {
		userIDs = []string{}
	}
	if len(userIDs) > 100 {
		return nil, fmt.Errorf("user_ids must contain at most 100 valid user IDs")
	}
	for _, id := range userIDs {
		if id == "" || len(id) > 128 {
			return nil, fmt.Errorf("user_ids must contain at most 100 valid user IDs")
		}
	}

	db, err := store.Open()
	if err != nil {
		return nil, err
	}
	defer db.Close()

	var found string
	err = db.QueryRow(`SELECT id FROM kitchen_stations WHERE id = ?`, stationID).Scan(&found)
	if err == sql.ErrNoRows {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	if len(userIDs) > 0 {
		placeholders := strings.TrimSuffix(strings.Repeat("?,", len(userIDs)), ",")
		args := make([]any, len(userIDs))
		for i, id := range userIDs {
			args[i] = id
		}
		rows, err := db.Query(`SELECT id FROM users WHERE role = 'chef' AND is_active = 1 AND id IN (`+placeholders+`)`, args...)
		if err != nil {
			return nil, err
		}
		count := 0
		for rows.Next() {
			count++
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return nil, err
		}
		rows.Close()
		if count != len(userIDs) {
			return nil, fmt.Errorf("Kitchen stations can only be assigned to active chef accounts")
		}
	}

	now := store.NowDB()
	tx, err := db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	previous, err := tx.Query(`SELECT user_id FROM station_users WHERE station_id = ?`, stationID)
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	affected := []string{}
	add := func(id string) {
		if !seen[id] {
			seen[id] = true
			affected = append(affected, id)
		}
	}
	for previous.Next() {
		var id string
		if err := previous.Scan(&id); err != nil {
			previous.Close()
			return nil, err
		}
		add(id)
	}
	if err := previous.Err(); err != nil {
		previous.Close()
		return nil, err
	}
	previous.Close()
	for _, id := range userIDs {
		add(id)
	}
	if len(affected) > 0 {
		placeholders := strings.TrimSuffix(strings.Repeat("?,", len(affected)), ",")
		args := make([]any, len(affected))
		for i, id := range affected {
			args[i] = id
		}
		if _, err := tx.Exec(`UPDATE users SET station_assignments_configured = 1 WHERE id IN (`+placeholders+`)`, args...); err != nil {
			return nil, err
		}
	}
	if _, err := tx.Exec(`DELETE FROM station_users WHERE station_id = ?`, stationID); err != nil {
		return nil, err
	}
	for _, id := range userIDs {
		if _, err := tx.Exec(`INSERT INTO station_users (user_id, station_id, created_at) VALUES (?, ?, ?)`,
			id, stationID, now); err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return stationUsers(db, stationID)
}
