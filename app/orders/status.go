package orders

import (
	"app/kitchen"
	"app/perm"
	"app/store"
)

// ItemStatusResult is the new state of an item and of its parent order.
type ItemStatusResult struct {
	ItemID      int64
	OrderID     int64
	Status      string
	OrderStatus string
}

// SetItemStatus moves one order item through the Item machine, like FloCafe's
// PATCH /api/order-items/:id/status (main/routes/order-items.ts:74-420). The
// item rules come from app/kitchen.UpdateItemStatus; this wrapper checks
// FloCafe's permission key (order-items.ts:76,83) instead of kitchen.use and
// reconciles the parent order status (main/services/orders.ts:361).
func SetItemStatus(actorID string, itemID int64, status, expectedStatus string) (ItemStatusResult, error) {
	a, err := perm.Require(actorID, "kitchen.status.update")
	if err != nil {
		return ItemStatusResult{}, err
	}
	db, err := store.Open()
	if err != nil {
		return ItemStatusResult{}, err
	}
	defer db.Close()
	item, err := kitchen.UpdateItemStatus(db, a, itemID, status, expectedStatus)
	if err != nil {
		return ItemStatusResult{}, err
	}
	// kitchen.UpdateItemStatus reconciles the parent order status in the item
	// move's own transaction (FloCafe main/routes/kds.ts:666-674); read the
	// status it left.
	var orderStatus string
	if err := db.QueryRow(`SELECT COALESCE(status, '') FROM orders WHERE id = ?`, item.OrderID).Scan(&orderStatus); err != nil {
		return ItemStatusResult{}, err
	}
	return ItemStatusResult{ItemID: item.ID, OrderID: item.OrderID, Status: item.Status, OrderStatus: orderStatus}, nil
}
