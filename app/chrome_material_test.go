package main

// D6 item 1: shell chrome over the window material. Where the window shows
// its material (desktop.ShowsMaterial, nsgo ui/shell.go Chrome), the sidebar
// and title bar draw no fill and no CSS blur; where it does not (Linux
// without a compositor, test captures) the OS fills stay.

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo-tsx/pkg/compiler"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func startShellApp(t *testing.T, material core.WindowMaterial) *nsgotest.App {
	t.Helper()
	env := core.Environment{
		Locale: "en-US", FontScale: 1, PixelRatio: 2, OS: core.OSMacOS, Idiom: core.IdiomDesktop,
		WindowMaterial: material,
	}
	a := nsgotest.Start(t, compiler.App(src, "App.tsx"), nsgotest.Size(1280, 800), nsgotest.Environment(env))
	a.WaitFor("id:pin-user-f6b9ae83-0e5e-49aa-acf9-d867be72185f", 20*time.Second)
	a.Press("id:pin-user-f6b9ae83-0e5e-49aa-acf9-d867be72185f")
	for _, d := range "1234" {
		a.Press("id:pin-digit-" + string(d))
	}
	a.Press("id:sign-in")
	a.WaitFor("id:shell", 20*time.Second)
	a.Settle()
	return a
}

func backdropCount(s nsgotest.ViewStyle) int {
	if s.Effects == nil {
		return 0
	}
	return len(s.Effects.BackdropFilters)
}

func TestShellChromeOverWindowMaterial(t *testing.T) {
	withMaterial := startShellApp(t, core.WindowMaterialSidebar)
	for _, id := range []string{"id:sidebar", "id:title-bar"} {
		s := withMaterial.Animated(id)
		if s.Background&0xff != 0 {
			t.Errorf("%s with material: background %#x shows a fill, want clear", id, s.Background)
		}
		if n := backdropCount(s); n != 0 {
			t.Errorf("%s with material: %d CSS backdrop filters, want none", id, n)
		}
	}

	withoutMaterial := startShellApp(t, core.WindowMaterialNone)
	for _, id := range []string{"id:sidebar", "id:title-bar"} {
		s := withoutMaterial.Animated(id)
		if s.Background&0xff == 0 {
			t.Errorf("%s without material: background %#x is clear, want the OS fill", id, s.Background)
		}
		if n := backdropCount(s); n == 0 {
			t.Errorf("%s without material: no CSS backdrop blur, want the fallback blur", id)
		}
	}
}
