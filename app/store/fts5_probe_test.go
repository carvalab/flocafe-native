package store

import (
	"database/sql"
	"testing"
)

func TestFTS5Available(t *testing.T) {
	db, err := sql.Open("sqlite3", "file:"+t.TempDir()+"/x.db")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`CREATE VIRTUAL TABLE f USING fts5(a)`); err != nil {
		t.Fatal(err)
	}
}
