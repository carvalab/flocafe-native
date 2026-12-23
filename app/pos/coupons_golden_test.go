package pos_test

import (
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"app/internal/testdb"
	"app/pos"
	"app/split"
)

// testdata/golden-coupons.json comes from scripts/golden-coupons-from-flocafe.ts:
// FloCafe made each order, put a coupon on it and edited it. This app opens the
// rows FloCafe had before the edits and must end with the rows FloCafe had.

type couponGolden struct {
	Queries map[string]string `json:"queries"`
	Cases   []struct {
		ID        string                      `json:"id"`
		OrderType string                      `json:"orderType"`
		OrderID   int64                       `json:"orderID"`
		AuditMark int64                       `json:"auditMark"`
		ManagerID string                      `json:"managerID"`
		OwnerID   string                      `json:"ownerID"`
		Before    map[string][]map[string]any `json:"before"`
		After     map[string][]map[string]any `json:"after"`
		Ops       []struct {
			Kind          string  `json:"kind"`
			Items         [][]any `json:"items"`
			Index         int     `json:"index"`
			PrepareStatus string  `json:"prepareStatus"`
			Type          string  `json:"type"`
			Value         float64 `json:"value"`
		} `json:"ops"`
	} `json:"cases"`
}

// Parents first.
var couponTables = []string{"settings", "users", "categories", "products", "tables", "country_pack_versions",
	"country_packs", "coupons", "coupon_codes", "orders", "order_items", "bills", "coupon_redemptions", "order_audit_log"}

func TestGoldenCouponEditsMatchFloCafe(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "testdata", "golden-coupons.json"))
	if err != nil {
		t.Fatal(err)
	}
	var golden couponGolden
	if err := json.Unmarshal(raw, &golden); err != nil {
		t.Fatal(err)
	}
	if len(golden.Cases) < 13 {
		t.Fatalf("golden has %d cases, want 13+", len(golden.Cases))
	}
	for _, c := range golden.Cases {
		t.Run(c.ID, func(t *testing.T) {
			t.Setenv("FLO_TICKET_DIR", t.TempDir())
			db, err := sql.Open("sqlite3", "file:"+testdb.Copy(t))
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			for _, table := range []string{"country_packs", "country_pack_versions", "order_audit_log"} {
				if _, err := db.Exec("DELETE FROM " + table); err != nil {
					t.Fatal(err)
				}
			}
			for _, table := range couponTables {
				for _, row := range c.Before[table] {
					insertRow(t, db, table, row)
				}
			}
			ids := func() []int64 {
				var out []int64
				for _, row := range queryRows(t, db, "SELECT id FROM order_items WHERE order_id = ? ORDER BY id", c.OrderID) {
					out = append(out, int64(row["id"].(float64)))
				}
				return out
			}
			for i, op := range c.Ops {
				var err error
				switch op.Kind {
				case "add":
					input := pos.QuoteInput{OrderType: c.OrderType}
					for _, line := range op.Items {
						input.Items = append(input.Items, pos.QuoteItem{ProductID: line[0].(string), Quantity: int(line[1].(float64))})
					}
					_, err = pos.SendToKitchenAs(c.OwnerID, input, "", "", c.OrderID)
				case "cancelItem":
					itemID := ids()[op.Index]
					approver, pin := "", ""
					if op.PrepareStatus != "" {
						if _, err := db.Exec("UPDATE order_items SET status = ? WHERE id = ?", op.PrepareStatus, itemID); err != nil {
							t.Fatal(err)
						}
						approver, pin = c.ManagerID, "1234"
					}
					_, err = pos.RemoveOrderItem(c.OwnerID, c.OrderID, itemID, "golden", approver, pin)
				case "itemDiscount":
					_, err = pos.ApplyItemDiscount(c.OwnerID, c.OrderID, ids()[op.Index], op.Type, op.Value, "", "")
				case "orderDiscount":
					_, err = pos.ApplyOrderDiscount(c.OwnerID, c.OrderID, op.Type, op.Value, "", "", "", true)
				case "cancelOrder":
					_, err = pos.CancelOrder(c.OwnerID, c.OrderID, "golden", "", "")
				case "bill":
					_, err = pos.GenerateBill(c.OwnerID, c.OrderID)
				case "split":
					var checks []split.CheckInput
					for _, row := range queryRows(t, db, "SELECT id, quantity FROM order_items WHERE order_id = ? ORDER BY id", c.OrderID) {
						checks = append(checks, split.CheckInput{Items: []split.CheckItem{
							{ItemID: int64(row["id"].(float64)), Quantity: int(row["quantity"].(float64))}}})
					}
					billID := int64(queryRows(t, db, "SELECT id FROM bills WHERE order_id = ?", c.OrderID)[0]["id"].(float64))
					_, err = split.SplitCheck(billID, checks)
				default:
					t.Fatalf("unknown op %q", op.Kind)
				}
				if err != nil {
					t.Fatalf("op %d %s: %v", i, op.Kind, err)
				}
			}
			for name, query := range golden.Queries {
				args := []any{c.OrderID}
				if name == "audit" {
					args = append(args, c.AuditMark)
				}
				got := queryRows(t, db, query, args...)
				want := c.After[name]
				for _, rows := range [][]map[string]any{got, want} {
					for _, row := range rows {
						if s, ok := row["details_json"].(string); ok {
							var v any
							if err := json.Unmarshal([]byte(s), &v); err != nil {
								t.Fatal(err)
							}
							row["details_json"] = v
							// This app also keeps the reason for a cancelled or voided
							// item; FloCafe asks for it and does not store it in the audit.
							if m, ok := v.(map[string]any); ok && (row["action"] == "item_cancelled" || row["action"] == "item_voided") {
								delete(m, "reason")
							}
						}
					}
				}
				if len(got) != len(want) {
					t.Errorf("%s:\n got %s\nwant %s", name, asJSON(got), asJSON(want))
					continue
				}
				for i := range want {
					if !reflect.DeepEqual(got[i], want[i]) {
						t.Errorf("%s[%d]:\n got %s\nwant %s", name, i, asJSON(got[i]), asJSON(want[i]))
					}
				}
			}
		})
	}
}

func asJSON(v any) string {
	raw, _ := json.Marshal(v)
	return string(raw)
}

func insertRow(t *testing.T, db *sql.DB, table string, row map[string]any) {
	t.Helper()
	var cols []string
	for col := range row {
		cols = append(cols, col)
	}
	slices.Sort(cols)
	args := make([]any, len(cols))
	for i, col := range cols {
		args[i] = row[col]
		// JSON has one number type; SQLite keeps 2 and 2.0 apart in TEXT columns.
		if f, ok := args[i].(float64); ok && f == float64(int64(f)) {
			args[i] = int64(f)
		}
	}
	query := `INSERT OR REPLACE INTO ` + table + ` ("` + strings.Join(cols, `","`) + `") VALUES (` +
		strings.TrimSuffix(strings.Repeat("?,", len(cols)), ",") + `)`
	if _, err := db.Exec(query, args...); err != nil {
		t.Fatalf("insert into %s: %v", table, err)
	}
}

// queryRows returns rows as encoding/json would give them.
func queryRows(t *testing.T, db *sql.DB, query string, args ...any) []map[string]any {
	t.Helper()
	rows, err := db.Query(query, args...)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	cols, err := rows.Columns()
	if err != nil {
		t.Fatal(err)
	}
	out := []map[string]any{}
	for rows.Next() {
		values := make([]any, len(cols))
		pointers := make([]any, len(cols))
		for i := range values {
			pointers[i] = &values[i]
		}
		if err := rows.Scan(pointers...); err != nil {
			t.Fatal(err)
		}
		row := map[string]any{}
		for i, col := range cols {
			switch v := values[i].(type) {
			case int64:
				row[col] = float64(v)
			case []byte:
				row[col] = string(v)
			default:
				row[col] = v
			}
		}
		out = append(out, row)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}
