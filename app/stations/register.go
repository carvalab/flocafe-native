package stations

import "app/internal/fn"

func init() {
	fn.Register("app/stations", map[string]any{
		"listStations":        fn.Actor(ListAs),
		"listStationPrinters": fn.Actor(ListPrintersAs),
		"saveStation":         fn.Actor(SaveAs),
		"deleteStation":       fn.Actor(DeleteAs),
		"setStationUsers":     fn.Actor(SetStationUsersAs),
	})
}
