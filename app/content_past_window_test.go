package main

// The content-past-window rule: a screen whose laid-out content is taller or
// wider than the window, with no scroll view that can reach the overflow, hides
// controls the user cannot reach. nsgo does not show a fully clipped pressable,
// so the probe must read the content size, not only the shown views.

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
)

func probeCellForTest(t *testing.T, screen, state string, w, h int) []probeFailure {
	t.Helper()
	defer func() { _ = seedGallery("base") }()
	a, host := uxGalleryHost(t)
	if err := seedGallery(state); err != nil {
		t.Fatalf("seed %s: %v", state, err)
	}
	a.SetEnvironment(core.Environment{
		Locale: "en-US", FontScale: 1, PixelRatio: 2,
		OS: core.OSLinux, Idiom: core.IdiomDesktop,
	})
	a.Resize(core.Points(w), core.Points(h))
	if err := host.Send("screen", map[string]any{
		"name": screen, "state": state, "scale": 100, "rev": 1,
	}); err != nil {
		t.Fatalf("send screen %s: %v", screen, err)
	}
	a.WaitFor("id:gallery-screen-"+screen, 10*time.Second)
	a.Settle()
	c := GalleryCell{Screen: screen, State: state, Width: w, Height: h, Scale: 100, Scheme: "light"}
	return probeCell(t, a, c)
}

func contentPastWindowFailures(fails []probeFailure) []probeFailure {
	var out []probeFailure
	for _, f := range fails {
		if f.Rule == "content-past-window" {
			out = append(out, f)
		}
	}
	return out
}

// ProbeOverflow (a zz-gallery.tsx fixture, not in the matrix) is taller than
// the 1366x768 window and has no scroll view, so its lower part is hidden.
func TestContentPastWindowCatchesOverflow(t *testing.T) {
	fails := contentPastWindowFailures(probeCellForTest(t, "ProbeOverflow", "dense", 1366, 768))
	if len(fails) == 0 {
		t.Fatal("want a content-past-window failure for ProbeOverflow dense 1366x768, got none")
	}
}

// The real Server App tab, in the Settings Scroll as the app shows it: no failure.
func TestContentPastWindowAllowsServerAppInScroll(t *testing.T) {
	if fails := contentPastWindowFailures(probeCellForTest(t, "ServerAppSettingsTab", "dense", 1366, 768)); len(fails) != 0 {
		t.Fatalf("ServerAppSettingsTab in its Scroll: want no content-past-window failure, got %v", fails)
	}
}

// A tall screen whose content sits in a vertical scroll view can be reached by
// scrolling: no content-past-window failure.
func TestContentPastWindowAllowsScrollView(t *testing.T) {
	for _, screen := range []string{"Settings", "Products"} {
		t.Run(screen, func(t *testing.T) {
			fails := contentPastWindowFailures(probeCellForTest(t, screen, "dense", 1366, 768))
			if len(fails) != 0 {
				for _, f := range fails {
					t.Logf("%s", f.line())
				}
				t.Fatalf("want no content-past-window failure for %s, got %d", screen, len(fails))
			}
		})
	}
}
