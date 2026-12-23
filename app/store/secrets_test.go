package store

import (
	"database/sql"
	"testing"

	"app/internal/testdb"
)

// The FloCafe demo DB can hold local cloud and session secrets; copy-db.sh
// must keep them out of the shared test database.
func TestTestDatabaseHasNoSecrets(t *testing.T) {
	p, err := testdb.Source()
	if err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite3", "file:"+p)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	rows, err := db.Query(`SELECT key FROM settings WHERE key IN (
		'cloud_api_key', 'cloud_device_secret', 'cloud_pos_hash', 'cloud_store_id',
		'cloud_device_created_at', 'cloud_registration_status', 'cloud_connected', 'telemetry_anon_id',
		'jwt_secret', 'mobile_pairing_code', 'mobile_pairing_code_expires_at')`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var key string
		if err := rows.Scan(&key); err != nil {
			t.Fatal(err)
		}
		t.Errorf("testdata/flo.db has secret setting %q; add it to scripts/copy-db.sh", key)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
}
