package main

// G20 (docs/ux/audit.md): the Server App tab shows two LAN addresses in the
// gallery, so the Refresh URLs button must stay inside the window at
// 1366x768 and 1024x768.

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
)

func TestServerAppRefreshInsideWindow(t *testing.T) {
	a, h := uxGalleryHost(t)
	rev := 0
	for _, size := range []struct{ w, height int }{{1366, 768}, {1024, 768}} {
		a.SetEnvironment(core.Environment{
			Locale: "en-US", FontScale: 1, PixelRatio: 2,
			OS: core.OSLinux, Idiom: core.IdiomDesktop,
		})
		a.Resize(core.Points(size.w), core.Points(size.height))
		rev++
		if err := h.Send("screen", map[string]any{
			"name": "ServerAppSettingsTab", "state": "dense", "scale": 100, "rev": rev,
		}); err != nil {
			t.Fatalf("send screen: %v", err)
		}
		a.WaitFor("id:server-app-section", 10*time.Second)
		a.Settle()
		win := uxFrame{X: 0, Y: 0, W: float64(size.w), H: float64(size.height)}
		found, shown := false, map[string]bool{}
		for _, v := range uxAllViews(a) {
			if v.Props.TestID == "server-app-ip-qr-192.168.1.20" || v.Props.TestID == "server-app-ip-qr-10.0.0.5" {
				shown[v.Props.TestID] = true
			}
			if v.Props.TestID != "server-app-refresh" {
				continue
			}
			found = true
			if fr := uxViewOf(v).Frame; !probeInside(fr, win) {
				t.Fatalf("%dx%d: server-app-refresh at %s is outside the window", size.w, size.height, probeRect(fr.X, fr.Y, fr.W, fr.H))
			}
		}
		if len(shown) != 2 {
			t.Fatalf("%dx%d: the two gallery addresses must render, got %v", size.w, size.height, shown)
		}
		if !found {
			t.Fatalf("%dx%d: server-app-refresh is not inside the window view tree", size.w, size.height)
		}
	}
}
