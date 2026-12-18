package tables

import "app/internal/fn"

func init() {
	fn.Register("app/tables", map[string]any{
		"listTables":      fn.Actor(List),
		"getTable":        fn.Actor(getTable),
		"createTable":     fn.Actor(Create),
		"updateTable":     fn.Actor(Update),
		"deactivateTable": fn.Actor(Deactivate),
		"reactivateTable": fn.Actor(Reactivate),
		"setTableStatus":  fn.Actor(SetStatus),
		"moveTableOrder":  fn.Actor(MoveOrder),
		"renameFloor":     fn.Actor(RenameFloor),
		"deleteFloor":     fn.Actor(DeleteFloor),
		"saveHeldOrder":   fn.Actor(SaveHeldOrder),
		"listHeldOrders":  fn.Actor(ListHeldOrders),
		"deleteHeldOrder": fn.Actor(DeleteHeldOrder),
	})
}
