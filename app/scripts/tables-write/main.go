// Command tables-write runs the MVP tables package on a DB copy and writes
// the rows FloCafe's own table and held-order routes read back.
package main

import (
	"encoding/json"
	"fmt"
	"os"

	"app/pos"
	"app/store"
	"app/tables"
)

func must(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

type activeOrderOut struct {
	ID          int64   `json:"id"`
	OrderNumber string  `json:"orderNumber"`
	Status      string  `json:"status"`
	Total       float64 `json:"total"`
}

type tableOut struct {
	ID          string          `json:"id"`
	Number      string          `json:"number"`
	Capacity    int             `json:"capacity"`
	Status      string          `json:"status"`
	Floor       string          `json:"floor"`
	Section     string          `json:"section"`
	Active      bool            `json:"active"`
	Held        bool            `json:"held"`
	ActiveOrder *activeOrderOut `json:"activeOrder"`
}

type result struct {
	Tables   []tableOut `json:"tables"`
	HeldID   string     `json:"heldID"`
	HeldTbl  string     `json:"heldTableID"`
	MoveFrom string     `json:"moveFrom"`
	MoveTo   string     `json:"moveTo"`
	OrderID  int64      `json:"orderID"`
}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: tables-write <out.json>")
		os.Exit(2)
	}
	db, err := store.Open()
	must(err)
	defer db.Close()
	var ownerID string
	must(db.QueryRow(`SELECT id FROM users WHERE role = 'owner' AND is_active = 1 AND pin_hash IS NOT NULL LIMIT 1`).Scan(&ownerID))
	var demoTable string
	must(db.QueryRow(`SELECT id FROM tables ORDER BY number LIMIT 1`).Scan(&demoTable))
	var productID string
	must(db.QueryRow(`SELECT id FROM products WHERE is_active = 1 ORDER BY id LIMIT 1`).Scan(&productID))

	// Create, update and manual status (main/routes/tables.ts:335,489,832).
	created, err := tables.Create(ownerID, tables.TableInput{
		Number: "RT-1", Capacity: 4, Floor: "Patio", Section: "A",
	})
	must(err)
	updated, err := tables.Update(ownerID, tables.TableInput{
		ID: created.ID, Number: "RT-1B", Capacity: 6, Floor: "Terrace", Section: "B",
	})
	must(err)
	must(tables.SetStatus(ownerID, updated.ID, "cleaning", ""))
	must(tables.SetStatus(ownerID, updated.ID, "available", ""))

	// Held order save and delete, then archive (held-orders.ts:250,393; tables.ts:591).
	second, err := tables.Create(ownerID, tables.TableInput{
		Number: "RT-2", Capacity: 2, Floor: "Patio",
	})
	must(err)
	heldTemp, err := tables.SaveHeldOrder(ownerID, tables.HeldInput{
		TableID: second.ID, Items: `[{"id":"line-1","product":{"id":"prod-demo-butter-chicken"},"quantity":1,"addons":[]}]`,
	})
	must(err)
	deleted, err := tables.DeleteHeldOrder(ownerID, second.ID, heldTemp)
	must(err)
	if !deleted {
		must(fmt.Errorf("held order was not deleted"))
	}
	must(tables.Deactivate(ownerID, second.ID))

	// A dine-in order occupies its table, then moving the order frees the
	// source and occupies the target (orders.ts:2864; tables.ts:685).
	third, err := tables.Create(ownerID, tables.TableInput{
		Number: "RT-3", Capacity: 4, Floor: "Patio",
	})
	must(err)
	started, err := pos.StartOrderAs(ownerID, pos.QuoteInput{
		Items:     []pos.QuoteItem{{ProductID: productID, Quantity: 1}},
		OrderType: "dine_in",
	}, third.ID, "RT-3")
	must(err)
	must(tables.MoveOrder(ownerID, third.ID, demoTable, started.OrderID))

	// Leave one held table so FloCafe's held-orders route can read it back.
	heldID, err := tables.SaveHeldOrder(ownerID, tables.HeldInput{
		TableID: created.ID, Items: `[{"id":"line-1","product":{"id":"prod-demo-butter-chicken"},"quantity":1,"addons":[]}]`,
	})
	must(err)
	heldPage, err := tables.ListHeldOrders(ownerID)
	must(err)
	foundHeld := false
	for _, ho := range heldPage.Orders {
		if ho.ID == heldID && ho.TableID == created.ID && len(ho.Items) == 1 {
			foundHeld = true
		}
	}
	if !foundHeld {
		must(fmt.Errorf("saved held order not listed by ListHeldOrders"))
	}

	rows, err := tables.List(ownerID)
	must(err)
	out := result{
		HeldID: heldID, HeldTbl: created.ID,
		MoveFrom: third.ID, MoveTo: demoTable, OrderID: started.OrderID,
	}
	for _, t := range rows {
		to := tableOut{
			ID: t.ID, Number: t.Number, Capacity: t.Capacity, Status: t.Status,
			Floor: t.Floor, Section: t.Section, Active: t.Active, Held: t.Held,
		}
		if t.ActiveOrder != nil {
			to.ActiveOrder = &activeOrderOut{
				ID: t.ActiveOrder.ID, OrderNumber: t.ActiveOrder.OrderNumber,
				Status: t.ActiveOrder.Status, Total: t.ActiveOrder.Total,
			}
		}
		out.Tables = append(out.Tables, to)
	}
	b, err := json.MarshalIndent(out, "", "  ")
	must(err)
	must(os.WriteFile(os.Args[1], append(b, '\n'), 0o644))
}
