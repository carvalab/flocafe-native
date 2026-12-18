package hub

import (
	"database/sql"

	"app/auth"
	"app/perm"
	"app/store"
)

// kdsPinUsers is FloCafe's kitchen filter for GET /api/auth/pin-users?scope=kds
// (main/routes/auth.ts:436-466): the kitchen switch must be on, the user needs
// kitchen.use (main/services/authorization.ts:164) and a usable station
// assignment (main/db.ts:6073-6088, 6283-6299).
func kdsPinUsers(users []auth.User) ([]auth.User, error) {
	db, err := store.Open()
	if err != nil {
		return nil, err
	}
	defer db.Close()
	// main/db.ts:2632: kds_enabled defaults to true; only 'false' turns it off.
	var kdsEnabled string
	if err := db.QueryRow(`SELECT value FROM settings WHERE key = 'kds_enabled'`).Scan(&kdsEnabled); err == nil && kdsEnabled == "false" {
		return []auth.User{}, nil
	}
	cols, err := store.ColumnSet(db, "users")
	if err != nil || !cols["station_assignments_configured"] {
		return []auth.User{}, nil
	}
	out := make([]auth.User, 0, len(users))
	for _, u := range users {
		if !perm.Allowed(u.ID, "kitchen.use") {
			continue
		}
		stations, err := kdsStationIDs(db, u.ID)
		if err != nil {
			continue
		}
		configured, err := kdsAssignmentsConfigured(db, u.ID)
		if err != nil {
			continue
		}
		if configured && len(stations) == 0 {
			continue
		}
		out = append(out, u)
	}
	return out, nil
}

// kdsStationIDs lists active kitchen stations assigned to the user, like
// FloCafe getUserKdsStationIds (main/db.ts:6073-6088).
func kdsStationIDs(db *sql.DB, userID string) ([]string, error) {
	rows, err := db.Query(`SELECT su.station_id FROM station_users su
		JOIN kitchen_stations ks ON ks.id = su.station_id
		WHERE su.user_id = ? AND ks.is_active = 1`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

// kdsAssignmentsConfigured is FloCafe hasUserKdsStationAssignments
// (main/db.ts:6283-6299).
func kdsAssignmentsConfigured(db *sql.DB, userID string) (bool, error) {
	var configured, assigned int
	err := db.QueryRow(`SELECT station_assignments_configured,
		EXISTS (SELECT 1 FROM station_users WHERE user_id = ?) AS assigned
		FROM users WHERE id = ?`, userID, userID).Scan(&configured, &assigned)
	if err != nil {
		return false, err
	}
	return configured == 1 || assigned == 1, nil
}
