package hub

import (
	"reflect"
	"strings"
	"testing"

	"app/internal/fn"

	_ "app/catalog"
	_ "app/kitchen"
	_ "app/orders"
	_ "app/pos"
	_ "app/settings"
	_ "app/stations"
	_ "app/store"
)

// An allow-listed function whose first argument is a string must be marked
// fn.Actor; else a device could send any actorID and act as another user.
func TestAllowListedStringFirstArgIsActor(t *testing.T) {
	for role, list := range allowLists {
		for full := range list {
			i := strings.LastIndex(full, ".")
			f, ok := fn.Lookup(full[:i], full[i+1:])
			if !ok {
				t.Errorf("%s: %s is allowed but not registered", role, full)
				continue
			}
			ft := f.Value.Type()
			if ft.NumIn() > 0 && ft.In(0).Kind() == reflect.String && !f.TakesActor {
				t.Errorf("%s: %s takes a string first but is not fn.Actor", role, full)
			}
		}
	}
}
