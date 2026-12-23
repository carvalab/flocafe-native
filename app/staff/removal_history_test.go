package staff_test

import (
	"database/sql"
	"testing"

	"app/internal/testdb"
	"app/staff"
)

// FloCafe archives a member who authored money, coupon or stock records
// (STAFF_ACTIVITY_COLUMNS, main/services/removal/people.ts); deleting would orphan them.
func TestRemoveMemberKeepsAuthorsOfFloCafeRecords(t *testing.T) {
	dbPath := testdb.Copy(t)
	m, err := staff.SaveMember(staff.Input{Name: "Coupon Author", Email: "author@example.com", Password: "secret123", Role: "manager"})
	if err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite3", "file:"+dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`INSERT INTO coupons (id, name, discount_type, value, created_by, created_at, updated_at)
		VALUES ('c1', 'Ten off', 'percentage', 10, ?, datetime('now'), datetime('now'))`, m.ID); err != nil {
		t.Fatal(err)
	}
	archived, err := staff.RemoveMember(m.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !archived {
		t.Fatal("member who created a coupon was deleted, want archived")
	}
}
