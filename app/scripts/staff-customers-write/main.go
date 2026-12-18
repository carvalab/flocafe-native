// Command staff-customers-write exercises the MVP staff, customers and auth
// packages on a DB copy and writes the values they saved. Used by
// scripts/staff-customers-roundtrip.sh.
package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"

	"app/auth"
	"app/customers"
	"app/flows"
	"app/machine"
	"app/staff"
	"app/store"
)

type auditRow struct {
	UserID  string         `json:"user_id"`
	Event   string         `json:"event_type"`
	Outcome string         `json:"outcome"`
	IP      string         `json:"ip_address"`
	Details map[string]any `json:"details"`
}

type result struct {
	Staff          staff.Member       `json:"staff"`
	Deactivated    staff.Member       `json:"deactivated"`
	LockoutStaff   staff.Member       `json:"lockoutStaff"`
	Customer       customers.Customer `json:"customer"`
	SecondCustomer customers.Customer `json:"secondCustomer"`
	SearchIDs      []string           `json:"searchIDs"`
	SearchPhoneIDs []string           `json:"searchPhoneIDs"`
	Detail         customers.Detail   `json:"detail"`
}

type lockoutResult struct {
	SuccessRow  auditRow   `json:"successRow"`
	Rows        []auditRow `json:"rows"`
	AttemptErrs []string   `json:"attemptErrs"`
}

func must[T any](v T, err error) T {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	return v
}

func writeJSON(path string, v any) {
	raw, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := os.WriteFile(path, append(raw, '\n'), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func readAudit(db *sql.DB, userID string, limit int) []auditRow {
	rows := must(db.Query(`SELECT COALESCE(user_id, ''), event_type, outcome,
		COALESCE(ip_address, ''), COALESCE(details_json, '{}')
		FROM auth_audit_log WHERE user_id = ? ORDER BY id DESC LIMIT ?`, userID, limit))
	defer rows.Close()
	out := []auditRow{}
	for rows.Next() {
		var r auditRow
		var details string
		if err := rows.Scan(&r.UserID, &r.Event, &r.Outcome, &r.IP, &details); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		_ = json.Unmarshal([]byte(details), &r.Details)
		out = append(out, r)
	}
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	return out
}

func roundtrip(outPath string) {
	out := result{}

	a := must(staff.SaveMember(staff.Input{
		Name: "Roundtrip Cashier", Email: "roundtrip.cashier@example.com",
		Password: "secret1", Role: "cashier", PIN: "2468",
	}))
	a = must(staff.SaveMember(staff.Input{
		ID: a.ID, Name: "Roundtrip Manager", Email: "roundtrip.manager@example.com",
		Role: "manager", PIN: "13579",
	}))
	out.Staff = a

	b := must(staff.SaveMember(staff.Input{
		Name: "Roundtrip Deactivated", Email: "roundtrip.away@example.com",
		Password: "secret1", Role: "server", PIN: "1111",
	}))
	if err := staff.SetActive(b.ID, false); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	list := must(staff.ListMembers())
	for _, m := range list {
		if m.ID == b.ID {
			out.Deactivated = m
		}
	}

	out.LockoutStaff = must(staff.SaveMember(staff.Input{
		Name: "Lockout Tester", Email: "lockout.tester@example.com",
		Password: "secret1", Role: "cashier", PIN: "9999",
	}))

	c1 := must(customers.SaveCustomer(customers.Input{
		Name: "Roundtrip Customer", Phone: "+91 90001 00001",
		Email: "roundtrip.customer@example.com", Address: "12 Roundtrip Lane", Notes: "window seat",
	}))
	c1 = must(customers.SaveCustomer(customers.Input{
		ID: c1.ID, Name: "Roundtrip Customer Edited", Phone: "+91 90001 00002",
		Email: "roundtrip.edited@example.com", Address: "14 Roundtrip Lane", Notes: "",
	}))
	out.Customer = c1
	c2 := must(customers.SaveCustomer(customers.Input{
		Name: "Roundtrip Second", Phone: "+91 90001 00003",
		Email: "roundtrip.second@example.com",
	}))
	out.SecondCustomer = c2

	db := must(store.Open())
	defer db.Close()
	res, err := db.Exec(`INSERT INTO orders (order_number, type, customer_id, total, created_at, updated_at)
		VALUES ('RT-9001', 'dine_in', ?, 250, '2026-12-15 10:00:00', '2026-12-15 10:00:00')`, c1.ID)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	orderID, err := res.LastInsertId()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	// The order is a past sale: Init sets pending, then complete moves it. The
	// order has no items and no bill, so payment is settled and the kitchen delivered.
	if err := flows.Init(context.Background(), db, flows.OrderFlow, orderID); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	_, _, err = flows.Move(context.Background(), db, flows.OrderFlow, orderID,
		flows.OrderCtx{PaymentSettled: true, KitchenDelivered: true, CanCancelItem: true},
		machine.Event{Name: "complete"})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if _, err := db.Exec(`INSERT INTO loyalty_ledger (customer_id, type, amount, description, created_at, updated_at)
		VALUES (?, 'credit', 50, 'Roundtrip bonus', '2026-12-15 10:00:00', '2026-12-15 10:00:00'),
		       (?, 'debit', 20, 'Roundtrip redeem', '2026-12-15 11:00:00', '2026-12-15 11:00:00')`, c1.ID, c1.ID); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	for _, c := range must(customers.ListCustomers("Roundtrip")) {
		out.SearchIDs = append(out.SearchIDs, c.ID)
	}
	for _, c := range must(customers.ListCustomers("90001 00002")) {
		out.SearchPhoneIDs = append(out.SearchPhoneIDs, c.ID)
	}
	out.Detail = must(customers.GetCustomer(c1.ID))
	writeJSON(outPath, out)
}

func lockout(outPath string, staffJSON string) {
	raw, err := os.ReadFile(staffJSON)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	var r result
	if err := json.Unmarshal(raw, &r); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	out := lockoutResult{}
	if _, err := auth.SignIn(r.Staff.ID, "13579"); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	for i := 0; i < 6; i++ {
		_, err := auth.SignIn(r.LockoutStaff.ID, "0000")
		if err == nil {
			err = fmt.Errorf("unexpected success")
		}
		out.AttemptErrs = append(out.AttemptErrs, err.Error())
	}
	db := must(store.Open())
	defer db.Close()
	successRows := readAudit(db, r.Staff.ID, 1)
	if len(successRows) == 1 {
		out.SuccessRow = successRows[0]
	}
	out.Rows = readAudit(db, r.LockoutStaff.ID, 6)
	writeJSON(outPath, out)
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: staff-customers-write roundtrip <out.json> | lockout <roundtrip.json> <out.json>")
		os.Exit(2)
	}
	switch os.Args[1] {
	case "roundtrip":
		if len(os.Args) != 3 {
			os.Exit(2)
		}
		roundtrip(os.Args[2])
	case "lockout":
		if len(os.Args) != 4 {
			os.Exit(2)
		}
		lockout(os.Args[3], os.Args[2])
	default:
		os.Exit(2)
	}
}
