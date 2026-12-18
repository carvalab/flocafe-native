package kitchen

import (
	"database/sql"

	"app/perm"
	"app/store"
)

// ListOrdersAs checks kitchen.use and lists the active tickets
// (main/routes/kds.ts:103,114).
func ListOrdersAs(actorID string) (OrdersView, error) {
	a, err := perm.Require(actorID, "kitchen.use")
	if err != nil {
		return OrdersView{}, err
	}
	db, err := store.Open()
	if err != nil {
		return OrdersView{}, err
	}
	defer db.Close()
	return ListOrders(db, a)
}

// GetDisplayAs checks kitchen.use and returns one station's board
// (main/routes/kds.ts:103,387).
func GetDisplayAs(actorID, stationID string) (DisplayView, error) {
	a, err := perm.Require(actorID, "kitchen.use")
	if err != nil {
		return DisplayView{}, err
	}
	db, err := store.Open()
	if err != nil {
		return DisplayView{}, err
	}
	defer db.Close()
	return GetDisplay(db, a, stationID)
}

// UpdateItemStatusAs checks kitchen.use and kitchen.status.update
// (main/routes/kds.ts:103,508-510; shared/permissions.ts:378).
func UpdateItemStatusAs(actorID string, itemID int64, status, expectedStatus string) (Item, error) {
	if _, err := perm.Require(actorID, "kitchen.use"); err != nil {
		return Item{}, err
	}
	a, err := perm.Require(actorID, "kitchen.status.update")
	if err != nil {
		return Item{}, err
	}
	db, err := store.Open()
	if err != nil {
		return Item{}, err
	}
	defer db.Close()
	if db == nil {
		return Item{}, sql.ErrConnDone
	}
	return UpdateItemStatus(db, a, itemID, status, expectedStatus)
}
