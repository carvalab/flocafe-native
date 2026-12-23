package main

// Per-OS nsgo Theme built from app/ui/look.ts (docs/ux/kit-audit.md item 1).
// NSGo's ui parts (Select, Spinner, SidebarShell, TitleBar, Switch) read the
// scope's palette (nsgo-src/ui/theme.go Colors, nsgo-src/core/theme.go Palette);
// without a theme they draw DefaultTheme's neutral blue. The roles below keep
// the same values as look.ts; app/nsgo_theme_test.go fails when one drifts.
//
// There is no nsgo.Theme Run option in nsgo v0.7.0 (nsgo-src/nsgo.go: the
// Option constructors are Appearance, Window*, Fonts, Component...). The way
// to set an app theme is Scope.SetTheme at the root (nsgo-src/core/theme.go:498,
// examples/orbit/main.go:69), which applyTheme does.
//
// The roles are class names in TSX: bg-surface, text-danger, text-text-secondary
// (nsgo docs/public/en/styles.md, Classes). Text with no colour class is Text.

import (
	"fmt"
	"math"
	"strings"

	"app/internal/fn"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"
)

type nsgoPaletteSpec struct {
	Background, Surface, Text, TextMuted, Border string
	Secondary                                    string
	Accent, AccentText, Danger, Focus, Selection string
	Field, FieldBorder                           string
}

type nsgoThemeSpec struct {
	Radius      float64
	Light, Dark nsgoPaletteSpec
}

// Values copied from app/ui/look.ts (mac, win, linux), light and dark.
// Alpha colours are #rrggbbaa: look.ts writes them as Tailwind /6 etc.
var nsgoThemeSpecs = map[string]nsgoThemeSpec{
	"macos": {
		Radius: 8,
		Light: nsgoPaletteSpec{
			Background: "#f7f7f7", Surface: "#f7f7f7",
			Text: "#1d1d1f", TextMuted: "#636366", Secondary: "#636366", Border: "#0000000f",
			Accent: "#0064e1", AccentText: "#ffffff", Danger: "#c4160d",
			Focus: "#007aff", Selection: "#007aff1f",
			Field: "#ffffff", FieldBorder: "#86868b",
		},
		Dark: nsgoPaletteSpec{
			Background: "#252525", Surface: "#252525",
			Text: "#f5f5f7", TextMuted: "#a8a8ad", Secondary: "#aeaeb2", Border: "#ffffff0d",
			Accent: "#0059d1", AccentText: "#ffffff", Danger: "#ff857a",
			Focus: "#0a84ff", Selection: "#0a84ff33",
			Field: "#1c1c1e", FieldBorder: "#85858b",
		},
	},
	"windows": {
		Radius: 4,
		Light: nsgoPaletteSpec{
			Background: "#f3f3f3", Surface: "#fbfbfb",
			Text: "#1a1a1a", TextMuted: "#616161", Secondary: "#5d5d5d", Border: "#0000000f",
			Accent: "#0067c0", AccentText: "#ffffff", Danger: "#b3261a",
			Focus: "#000000", Selection: "#005fb81a",
			Field: "#ffffff", FieldBorder: "#858585",
		},
		Dark: nsgoPaletteSpec{
			Background: "#202020", Surface: "#2b2b2b",
			Text: "#ffffff", TextMuted: "#a0a0a0", Secondary: "#c9c9c9", Border: "#ffffff14",
			Accent: "#4cc2ff", AccentText: "#000000", Danger: "#ff99a4",
			Focus: "#ffffff", Selection: "#60cdff29",
			Field: "#2b2b2b", FieldBorder: "#7a7a7a",
		},
	},
	// Linux Background is look.titleBarFallback, not page: nsgo paints the
	// strip behind the window controls with it (ui/sidebarshell.go:219), and
	// our screens paint look.page over the rest of the shell content.
	"linux": {
		Radius: 9,
		Light: nsgoPaletteSpec{
			Background: "#ebebeb", Surface: "#ffffff",
			Text: "#1d1d1d", TextMuted: "#5e5c64", Secondary: "#5e5c64", Border: "#00000026",
			Accent: "#1c71d8", AccentText: "#ffffff", Danger: "#b3171f",
			Focus: "#3584e4", Selection: "#3584e41f",
			Field: "#ffffff", FieldBorder: "#888888",
		},
		Dark: nsgoPaletteSpec{
			Background: "#272727", Surface: "#303030",
			Text: "#ffffff", TextMuted: "#b0afac", Secondary: "#c0bfbc", Border: "#ffffff26",
			Accent: "#1c71d8", AccentText: "#ffffff", Danger: "#ff9580",
			Focus: "#78aeed", Selection: "#78aeed33",
			Field: "#1e1e1e", FieldBorder: "#7e7e7e",
		},
	},
}

func nsgoThemeYAML(s nsgoThemeSpec) string {
	roles := func(p nsgoPaletteSpec) string {
		var b strings.Builder
		for _, kv := range [][2]string{
			{"background", p.Background}, {"surface", p.Surface},
			{"text", p.Text}, {"textMuted", p.TextMuted}, {"text-secondary", p.Secondary}, {"border", p.Border},
			{"accent", p.Accent}, {"accentText", p.AccentText}, {"accentFill", p.Accent},
			{"danger", p.Danger}, {"focus", p.Focus}, {"selection", p.Selection},
			{"field", p.Field}, {"fieldBorder", p.FieldBorder},
		} {
			fmt.Fprintf(&b, "  %s: %q\n", kv[0], kv[1])
		}
		return b.String()
	}
	return fmt.Sprintf("radius: %g\nlight:\n%s\ndark:\n%s", s.Radius, roles(s.Light), roles(s.Dark))
}

// nsgoThemeFor builds the theme for a look.ts OS name (macos, windows, linux).
func nsgoThemeFor(osName string) (*core.Theme, error) {
	s, ok := nsgoThemeSpecs[osName]
	if !ok {
		return nil, fmt.Errorf("no nsgo theme for %q", osName)
	}
	th, err := core.ParseTheme([]byte(nsgoThemeYAML(s)))
	if err != nil {
		return nil, err
	}
	for _, p := range []*core.Palette{&th.Light, &th.Dark} {
		// Hover, pressed and the remaining ui roles derive from the roles
		// above, with DefaultTheme's weights (nsgo-src/core/theme.go:175).
		p.SurfaceHover = p.Text.Faded(0.08)
		p.SurfacePressed = p.Text.Faded(0.14)
		p.SetColor("line", p.Border)
		p.SetColor("faint", p.TextMuted)
		p.SetColor("info", p.Focus)
	}
	// nsgo's accent state weights (nsgo-src/core/systemaccent.go:24-35).
	th.Light.AccentHover = core.RGB(0x000000).Faded(0.12).Over(th.Light.Accent)
	th.Light.AccentPressed = core.RGB(0x000000).Faded(0.25).Over(th.Light.Accent)
	th.Dark.AccentHover = core.RGB(0xffffff).Faded(0.12).Over(th.Dark.Accent)
	th.Dark.AccentPressed = core.RGB(0x000000).Faded(0.12).Over(th.Dark.Accent)
	return th, nil
}

// withSystemAccent keeps the behaviour systemDefaultTheme has (nsgo-src/
// core/theme.go:549): a reported OS accent replaces the theme's accent family.
// A theme set with Scope.SetTheme otherwise bypasses it. unlike nsgo's flip at
// luminance 0.36, the ink is chosen by 4.5:1 contrast and an accent that no
// ink passes keeps the checked look.ts accent, as app/ui/accent.ts does.
func withSystemAccent(t *core.Theme, accent core.Color) *core.Theme {
	if accent == 0 {
		return t
	}
	accent |= 0xff
	white, ink := core.RGB(0xffffff), core.RGB(0x1f1f1f)
	var fg core.Color
	switch {
	case contrastRatio(white, accent) >= 4.5:
		fg = white
	case contrastRatio(ink, accent) >= 4.5:
		fg = ink
	default:
		return t
	}
	c := t.Clone()
	for _, a := range []struct {
		p    *core.Palette
		dark bool
	}{{&c.Light, false}, {&c.Dark, true}} {
		p := a.p
		p.Accent, p.AccentText = accent, fg
		if a.dark {
			p.AccentHover = core.RGB(0xffffff).Faded(0.12).Over(accent)
			p.AccentPressed = core.RGB(0x000000).Faded(0.12).Over(accent)
			p.Selection = accent.Faded(0.24)
			p.Focus = accent.Faded(0.8)
		} else {
			p.AccentHover = core.RGB(0x000000).Faded(0.12).Over(accent)
			p.AccentPressed = core.RGB(0x000000).Faded(0.25).Over(accent)
			p.Selection = accent.Faded(0.22)
			p.Focus = accent.Faded(0.55)
		}
		p.SetColor("accentFill", accent)
	}
	return c
}

func contrastRatio(a, b core.Color) float64 {
	la, lb := colorLuminance(a), colorLuminance(b)
	hi, lo := math.Max(la, lb), math.Min(la, lb)
	return (hi + 0.05) / (lo + 0.05)
}

func colorLuminance(c core.Color) float64 {
	r, g, b, _ := c.Components()
	lin := func(v float64) float64 {
		if v <= 0.04045 {
			return v / 12.92
		}
		return math.Pow((v+0.055)/1.055, 2.4)
	}
	return 0.2126*lin(r) + 0.7152*lin(g) + 0.0722*lin(b)
}

// ui/look.ts calls applyTheme(look.os) when it loads, so the app, the TSX tests
// and the gallery all draw with the same theme.
func init() {
	fn.RegisterLocal("app/theme", map[string]any{"applyTheme": applyTheme})
}

// applyTheme sets the look.ts theme of osName and follows the OS accent.
func applyTheme(cx *core.Scope, osName string) error {
	th, err := nsgoThemeFor(osName)
	if err != nil {
		return err
	}
	accent := cx.Env().AccentColor()
	cx.SetTheme(withSystemAccent(th, accent))
	// A set theme bypasses nsgo's live system accent, so follow it here.
	cx.Effect(func() {
		if a := cx.Env().AccentColor(); a != accent {
			accent = a
			cx.SetTheme(withSystemAccent(th, a))
		}
	})
	return nil
}

// withSystemControls uses the OS's own controls where it has them: a Switch is
// AppKit's on macOS (nsgo ui/adapt.go SystemAuto, ui/switch.go).
func withSystemControls(root func(cx *core.Scope) core.Node) func(cx *core.Scope) core.Node {
	return func(cx *core.Scope) core.Node {
		ui.SetAdapt(cx, ui.Adapt{System: ui.SystemAuto})
		return root(cx)
	}
}
