package main

// The gallery renders each settings tab inside Settings, beside its section
// list, as the real app does (docs/ux/cold-contributor-1.md item 1).

import (
	"os"
	"regexp"
	"strings"
	"testing"
	"time"
)

func TestGallerySettingsTabsInSettingsFrame(t *testing.T) {
	a, h := uxGalleryHost(t)
	// The tabs and their sections come from the gallery itself, so a new tab
	// needs no entry here; every *SettingsTab screen must be one of them.
	src, err := os.ReadFile("zz-gallery.tsx")
	if err != nil {
		t.Fatal(err)
	}
	type tabCell struct{ screen, section, content string }
	var tabs []tabCell
	inFrame := map[string]bool{}
	for _, m := range regexp.MustCompile(`name === "(\w+)"\}><Settings section="([\w-]+)"`).FindAllStringSubmatch(string(src), -1) {
		tabs = append(tabs, tabCell{m[1], m[2], m[2] + "-section"})
		inFrame[m[1]] = true
	}
	if len(tabs) == 0 {
		t.Fatal("found no <Settings section=...> cells in zz-gallery.tsx")
	}
	for _, name := range galleryScreens() {
		if strings.HasSuffix(name, "SettingsTab") && !inFrame[name] {
			t.Errorf("%s: zz-gallery.tsx must render it as <Settings section=\"<id>\" />, not alone", name)
		}
	}
	for _, tab := range tabs {
		if err := h.Send("screen", tab.screen); err != nil {
			t.Fatalf("send screen %s: %v", tab.screen, err)
		}
		a.WaitFor("id:gallery-screen-"+tab.screen, 10*time.Second)
		a.Settle()
		found := map[string]bool{}
		for _, v := range uxAllViews(a) {
			if v.Props.TestID != "" {
				found[v.Props.TestID] = true
			}
		}
		if !found["settings-nav"] || !found["settings-content"] {
			t.Errorf("%s: gallery does not render it inside Settings (no settings-nav/settings-content)", tab.screen)
		}
		if !found[tab.content] {
			t.Errorf("%s: gallery does not select the %q section (no %s)", tab.screen, tab.section, tab.content)
		}
	}
}
