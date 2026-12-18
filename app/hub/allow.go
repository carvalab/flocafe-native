package hub

// Remote roles and their allow lists. The hub's own UI calls local functions
// directly and keeps everything. Slice 2 adds the kitchen order and item
// status functions to the kitchen list, and mark-served to the waiter list.
const (
	RoleWaiter  = "waiter"
	RoleKitchen = "kitchen"
)

var allowLists = map[string]map[string]bool{
	RoleWaiter: {
		"app/store.listTables":          true,
		"app/store.listCategories":      true,
		"app/store.listProducts":        true,
		"app/store.getSettings":         true,
		"app/catalog.getProductOptions": true,
		"app/pos.createOrder":           true,
		"app/pos.quoteOrder":            true,
		"app/pos.sendToKitchen":         true,
		"app/orders.listOrders":         true,
		"app/orders.getOrder":           true,
		"app/orders.listOpenOrders":     true,
		"app/orders.setItemStatus":      true,
		"app/perm.allowed":              true,
	},
	RoleKitchen: {
		"app/orders.listOrders":        true,
		"app/orders.getOrder":          true,
		"app/stations.listStations":    true,
		"app/kitchen.listOrders":       true,
		"app/kitchen.getDisplay":       true,
		"app/kitchen.updateItemStatus": true,
	},
}

func allowed(role, fullName string) bool {
	list, ok := allowLists[role]
	if !ok {
		return false
	}
	return list[fullName]
}
