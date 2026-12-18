package main

// G5: the kitchen board scrolls its tickets. In the dense 20-ticket cell at
// 1024x768 the last ticket's action sits below the window at rest, and
// scrolling to it brings it inside the window.
import (
	"strconv"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
)

func TestKitchenLastTicketReachable(t *testing.T) {
	// uxGalleryHost gives the app its own DB copy, so seed dense after it.
	a, h := uxGalleryHost(t)
	if err := seedGallery("dense"); err != nil {
		t.Fatalf("seed dense: %v", err)
	}
	tickets, err := galleryKitchenTickets()
	if err != nil {
		t.Fatalf("kitchen tickets: %v", err)
	}
	if len(tickets) < 20 {
		t.Fatalf("dense kitchen has %d tickets, want 20", len(tickets))
	}
	last := tickets[len(tickets)-1]
	if len(last.Items) == 0 {
		t.Fatal("last kitchen ticket has no items")
	}
	item := last.Items[len(last.Items)-1]
	action := "item-ready-" + strconv.FormatInt(item.ID, 10)
	if item.Status == "ready" {
		action = "item-served-" + strconv.FormatInt(item.ID, 10)
	}

	a.SetEnvironment(core.Environment{
		Locale: "en-US", FontScale: 1, PixelRatio: 2, OS: core.OSLinux, Idiom: core.IdiomDesktop,
	})
	a.Resize(core.Points(1024), core.Points(768))
	if err := h.Send("screen", map[string]any{
		"name": "KitchenCore", "state": "dense", "scale": 100, "rev": 1,
	}); err != nil {
		t.Fatalf("send screen: %v", err)
	}
	a.WaitFor("id:gallery-screen-KitchenCore", 10*time.Second)
	a.WaitFor("id:"+action, 10*time.Second)
	a.Settle()
	before := a.Find("id:" + action).Bounds()
	if float64(before.Origin.Y+before.Size.Height) <= 768 {
		t.Fatalf("the last ticket's action %s is already inside the window at rest (%v); this test needs it below", action, before)
	}
	a.ScrollIntoView("id:" + action)
	a.Settle()
	after := a.Find("id:" + action).Bounds()
	if after.Origin.Y < 0 || float64(after.Origin.Y+after.Size.Height) > 768 {
		t.Fatalf("after scrolling, the last ticket's action %s is outside the window: %v", action, after)
	}
}
