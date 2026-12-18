package fn_test

import (
	"testing"

	"app/internal/fn"
)

func TestActorMarkerIsExplicit(t *testing.T) {
	fn.Register("app/fnprobe", map[string]any{
		"plain": func(id string) string { return id },
		"actor": fn.Actor(func(actorID, id string) string { return actorID + "|" + id }),
		"none":  func() string { return "" },
	})
	plain, ok := fn.Lookup("app/fnprobe", "plain")
	if !ok {
		t.Fatal("plain not registered")
	}
	if plain.TakesActor {
		t.Fatal("a plain function must not be marked as an actor function")
	}
	actor, ok := fn.Lookup("app/fnprobe", "actor")
	if !ok {
		t.Fatal("actor not registered")
	}
	if !actor.TakesActor {
		t.Fatal("an Actor function must be marked as taking the actor")
	}
	if res, err := fn.Call(t.Context(), "app/fnprobe", "actor", "alice", "x"); err != nil || res != "alice|x" {
		t.Fatalf("Call actor = %v, %v", res, err)
	}
}

func TestActorMarkerNeedsStringFirst(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("fn.Actor must refuse a function whose first argument is not a string")
		}
	}()
	fn.Register("app/fnprobe2", map[string]any{
		"bad": fn.Actor(func(n int) int { return n }),
	})
}
