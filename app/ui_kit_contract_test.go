package main

// Kit proof: mount app/zz-kit-sample.tsx (a screen built only from the
// kit) on macOS, Windows and Linux, then run the nsgo-ui contract helpers,
// our accessibility walker and our layout probe with an EMPTY known list.
// The sample's sheet is walked both closed and open.

import (
	"fmt"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo-tsx/pkg/compiler"
	"github.com/nsgo-dev/nsgo-ui/pkg/contract"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func kitSampleHost(t *testing.T, os core.OS) *nsgotest.App {
	t.Helper()
	env := core.Environment{Locale: "en-US", FontScale: 1, PixelRatio: 2, OS: os, Idiom: core.IdiomDesktop}
	a := nsgotest.Start(t, compiler.App(src, "zz-kit-sample.tsx"), nsgotest.Size(1280, 800), nsgotest.Environment(env))
	a.WaitFor("id:kit-sample-screen", 10*time.Second)
	a.Settle()
	return a
}

// kitA11yFailures runs the a11y gate rules (role, label, input label, Tab
// order, focus-ring style change) with no known failures allowed.
func kitA11yFailures(a *nsgotest.App) []string {
	var failures []string
	views := uxAllViews(a)
	byID := map[uint32]*nsgotest.View{}
	restStyle := map[uint32]a11yStyle{}
	var flat []uxView
	for _, v := range views {
		u := uxViewOf(v)
		byID[u.ID] = v
		flat = append(flat, u)
		el := a11yElement(u)
		if u.Pressable && !u.LabelPress {
			if u.Role == "" {
				failures = append(failures, el+" | role: pressable with no role")
			}
			if u.Label == "" {
				failures = append(failures, el+" | label: pressable with no accessible name")
			}
		}
		if u.Input && u.Label == "" {
			failures = append(failures, el+" | input-label: text field with no accessible name")
		}
	}
	for _, u := range a11yStops(flat) {
		restStyle[u.ID] = a11yStyleOf(a.Animated(fmt.Sprintf("view:%d", u.ID)))
	}
	seen := map[uint32]bool{}
	var prev *uxView
	prevFrame := uxFrame{}
	for k := 0; k < 200; k++ {
		a.Key("Tab")
		a.Settle()
		var cur *uxView
		for _, v := range uxAllViews(a) {
			if v.Focused {
				u := uxViewOf(v)
				cur = &u
				break
			}
		}
		if cur == nil || seen[cur.ID] {
			break
		}
		seen[cur.ID] = true
		if rest, ok := restStyle[cur.ID]; ok {
			now := a11yStyleOf(a.Animated(fmt.Sprintf("view:%d", cur.ID)))
			if now == rest {
				failures = append(failures, a11yElement(*cur)+" | focus-ring: focused control has no visible style change")
			}
		} else {
			failures = append(failures, a11yElement(*cur)+" | focus-ring: focused control has no resting style captured")
		}
		if prev != nil {
			if prevView, ok := byID[prev.ID]; ok {
				if uxViewOf(prevView).Frame == prevFrame {
					if cur.Frame.Y < prev.Frame.Y-8 {
						failures = append(failures, a11yElement(*prev)+" -> "+a11yElement(*cur)+" | tab-order")
					} else if absF(cur.Frame.Y-prev.Frame.Y) <= 8 && cur.Frame.X < prev.Frame.X-0.5 {
						failures = append(failures, a11yElement(*prev)+" -> "+a11yElement(*cur)+" | tab-order")
					}
				}
			}
		}
		prev, prevFrame = cur, cur.Frame
	}
	return failures
}

func absF(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}

// kitLayoutFailures runs the A2 layout probe with no known failures, plus
// the 44 px minimum for text inputs (the probe checks pressables).
func kitLayoutFailures(t *testing.T, a *nsgotest.App) []string {
	t.Helper()
	cell := GalleryCell{Screen: "zz-kit-sample", State: "base", Width: 1280, Height: 800, Scale: 100, Scheme: "light"}
	var out []string
	for _, f := range probeCell(t, a, cell) {
		out = append(out, f.Rule+" | "+f.Detail+" | "+f.Rect)
	}
	for _, v := range uxAllViews(a) {
		u := uxViewOf(v)
		if u.Input && (u.Frame.H < 44-0.5) {
			out = append(out, "input-under-44 | "+a11yElement(u)+" | "+probeRect(u.Frame.X, u.Frame.Y, u.Frame.W, u.Frame.H))
		}
	}
	return out
}

func TestKitSampleContract(t *testing.T) {
	for _, tc := range []struct {
		name string
		os   core.OS
	}{
		{"macos", core.OSMacOS},
		{"windows", core.OSWindows},
		{"linux", core.OSLinux},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := kitSampleHost(t, tc.os)

			// nsgo-ui contract: focus works on a TSX app; the sheet trigger and
			// content follow the disclosure pattern (expanded state and show/hide).
			a.Focus("id:sample-primary")
			contract.CheckFocus(t, a, "id:sample-primary")
			contract.CheckPattern(t, a, contract.PatternDisclosure, contract.PatternOptions{
				Trigger: "id:sample-sheet-open", Content: "id:sample-sheet",
			})
			a.Settle()

			// Disabled controls keep their name and disabled state, and hold no
			// press handler: no tap, key or platform event can run their action.
			for _, id := range []string{"sample-disabled-button", "sample-disabled-chip", "sample-disabled-row"} {
				u := uxViewOf(a.Find("id:" + id))
				if !u.Disabled {
					t.Errorf("disabled control %s has accessibilityState.disabled false", id)
				}
				if u.Label == "" {
					t.Errorf("disabled control %s lost its accessible name", id)
				}
				if u.Pressable {
					t.Errorf("disabled control %s still holds a press handler", id)
				}
			}

			// Closed sample: a11y walker and layout probe with empty known lists.
			if fails := kitA11yFailures(a); len(fails) > 0 {
				t.Errorf("closed sample a11y failures:\n%v", fails)
			}
			if fails := kitLayoutFailures(t, a); len(fails) > 0 {
				t.Errorf("closed sample layout failures:\n%v", fails)
			}

			// Open sheet: same empty known lists.
			a.Press("id:sample-sheet-open")
			a.WaitFor("id:sample-sheet", time.Second)
			a.Settle()
			if fails := kitA11yFailures(a); len(fails) > 0 {
				t.Errorf("open sheet a11y failures:\n%v", fails)
			}
			if fails := kitLayoutFailures(t, a); len(fails) > 0 {
				t.Errorf("open sheet layout failures:\n%v", fails)
			}
		})
	}
}

// The hover fill a kit control draws comes from its look.ts token: the
// pointer over the primary Button changes its background on Windows and
// Linux to the D5 hover colour, and leaves it on macOS.
func TestKitHoverFillApplies(t *testing.T) {
	for _, tc := range []struct {
		os   core.OS
		name string
		want core.Color
	}{{core.OSWindows, "windows", 0x0067c0e6}, {core.OSLinux, "linux", 0x1966c2ff}} {
		a := kitSampleHost(t, tc.os)
		rest := a.Animated("id:sample-primary").Background
		a.Hover("id:sample-primary")
		a.Settle()
		got := a.Animated("id:sample-primary").Background
		if got == rest {
			t.Fatalf("%s: hover left the primary button at %#x", tc.name, rest)
		}
		if got != tc.want {
			t.Fatalf("linux hover = %#x, want %#x", got, tc.want)
		}
	}
	a := kitSampleHost(t, core.OSMacOS)
	rest := a.Animated("id:sample-primary").Background
	a.Hover("id:sample-primary")
	a.Settle()
	if got := a.Animated("id:sample-primary").Background; got != rest {
		t.Fatalf("macos hover = %#x, want rest %#x", got, rest)
	}
}

// D6 item 7: button label weight follows the OS toolkit. WinUI 3's Button
// sets FontWeight Normal (Button_themeresources.xaml:164,307), AppKit's
// NSButton uses the system font regular, and libadwaita's buttons set
// font-weight: bold (_buttons.scss:24).
func TestKitButtonLabelWeight(t *testing.T) {
	for _, tc := range []struct {
		os   core.OS
		name string
		want core.FontWeight
	}{
		{core.OSMacOS, "macos", core.FontWeightNormal},
		{core.OSWindows, "windows", core.FontWeightNormal},
		{core.OSLinux, "linux", core.FontWeightBold},
	} {
		a := kitSampleHost(t, tc.os)
		v := a.Find("text:Save")
		if v.TextStyle.Font.Weight != tc.want {
			t.Errorf("%s Save label weight = %v, want %v", tc.name, v.TextStyle.Font.Weight, tc.want)
		}
	}
}

// D6 item 2: at runtime the kit accent follows the system accent
// (nsgo.Env.AccentColor -> core/systemaccent.go -> token("accent")), and a
// light accent (#ffd60a) falls back to the checked look.ts accent because
// white text on it fails 4.5:1.
func TestKitAccentFollowsSystemAccent(t *testing.T) {
	a := kitSampleHost(t, core.OSLinux)
	const fallback core.Color = 0x1c71d8ff
	if got := a.Animated("id:sample-primary").Background; got != fallback {
		t.Fatalf("no system accent: primary button = %#x, want look.ts %#x", got, fallback)
	}
	a.SetAccentColor(core.RGB(0x0064e1))
	a.Settle()
	if got := a.Animated("id:sample-primary").Background; got != 0x0064e1ff {
		t.Fatalf("system accent #0064e1: primary button = %#x, want #0064e1ff", got)
	}
	a.SetAccentColor(core.RGB(0xffd60a))
	a.Settle()
	if got := a.Animated("id:sample-primary").Background; got != fallback {
		t.Fatalf("light system accent #ffd60a: primary button = %#x, want fallback %#x", got, fallback)
	}
}

// With no system accent, the theme's focus and accent are nsgo's default blue
// (core/theme.go), not the OS's: the kit keeps the per-OS look.ts focus ring
// (Linux #3584e4, Adwaita) and fill. With a system accent, the focus follows it.
func TestKitFocusKeepsOSRingWithoutSystemAccent(t *testing.T) {
	a := kitSampleHost(t, core.OSLinux)
	a.Focus("id:sample-primary")
	a.Settle()
	if got := a.Animated("id:sample-primary").Outline.Color; got != 0x3584e4ff {
		t.Fatalf("no system accent: focus outline = %#x, want look.ts Linux #3584e4ff", got)
	}
	a.SetAccentColor(core.RGB(0x0064e1))
	a.Settle()
	if got := a.Animated("id:sample-primary").Outline.Color; got != 0x0064e1ff {
		t.Fatalf("system accent #0064e1: focus outline = %#x, want #0064e1ff", got)
	}
}

// WinUI TextBox focus is not a focus visual ring: the Focused state sets
// TextControlBorderThemeThicknessFocused 1,1,1,2 (Common_themeresources.xaml
// L10) and TextControlElevationBorderFocusedBrush with SystemAccentColorDark1
// light / Light2 dark on the 2 px bottom border (TextBox_themeresources.xaml
// L57, L164), and the fill ControlFillColorInputActive #FFFFFF light /
// #B31E1E1E dark (Common_themeresources_any.xaml L231, L21 -> #1f1f1f over
// page #202020). The field keeps its 44 px target.
func TestKitWindowsFieldFocusIsAccentBottomLine(t *testing.T) {
	a := kitSampleHost(t, core.OSWindows)
	if h := a.Find("id:sample-name").Frame.Size.Height; h < 44-0.5 {
		t.Fatalf("windows field height = %.0f, want at least 44", h)
	}
	a.Focus("id:sample-name")
	a.Settle()
	got := a.Animated("id:sample-name")
	if got.Outline.Visible() {
		t.Errorf("windows field focus outline = %+v, want none (WinUI TextBox draws no focus ring)", got.Outline)
	}
	if got.Borders.Bottom != 2 {
		t.Errorf("windows field focus bottom border = %v px, want 2", got.Borders.Bottom)
	}
	if got.Borders.Top != 1 || got.Borders.Right != 1 || got.Borders.Left != 1 {
		t.Errorf("windows field focus borders = %+v, want 1 px on top, right and left", got.Borders)
	}
	if got.BorderColors.Bottom != 0x0067c0ff {
		t.Errorf("windows light field focus bottom colour = %#x, want #0067c0ff", got.BorderColors.Bottom)
	}
	if got.BorderColors.Top != 0x858585ff || got.BorderColors.Left != 0x858585ff || got.BorderColors.Right != 0x858585ff {
		t.Errorf("windows light field focus side colours = %+v, want the rest border #858585 on top, left and right", got.BorderColors)
	}
	a.SetEnvironment(core.Environment{Locale: "en-US", FontScale: 1, PixelRatio: 2, OS: core.OSWindows, Idiom: core.IdiomDesktop, Dark: true})
	a.Settle()
	dark := a.Animated("id:sample-name")
	if dark.BorderColors.Bottom != 0x4cc2ffff {
		t.Errorf("windows dark field focus bottom colour = %#x, want #4cc2ffff", dark.BorderColors.Bottom)
	}
	if dark.BorderColors.Top != 0x7a7a7aff || dark.BorderColors.Left != 0x7a7a7aff || dark.BorderColors.Right != 0x7a7a7aff {
		t.Errorf("windows dark field focus side colours = %+v, want the rest border #7a7a7a on top, left and right", dark.BorderColors)
	}
	if dark.Background != 0x1f1f1fff {
		t.Errorf("windows dark field focus background = %#x, want #1f1f1fff (ControlFillColorInputActive over page)", dark.Background)
	}
}

// NumPad keys are kit buttons: each one draws the kit focus ring when the
// keyboard focuses it, like Button and Chip.
func TestKitNumPadKeyFocusRing(t *testing.T) {
	env := core.Environment{Locale: "en-US", FontScale: 1, PixelRatio: 2, OS: core.OSLinux, Idiom: core.IdiomDesktop}
	a := nsgotest.Start(t, compiler.App(src, "zz-numpad-sample.tsx"), nsgotest.Size(400, 420), nsgotest.Environment(env))
	a.WaitFor("id:numpad-7", 10*time.Second)
	a.Settle()
	if rest := a.Animated("id:numpad-7").Outline; rest.Visible() {
		t.Fatalf("numpad key at rest has an outline %+v", rest)
	}
	a.Focus("id:numpad-7")
	a.Settle()
	if got := a.Animated("id:numpad-7").Outline; got.Width != 2 || got.Color != 0x3584e4ff {
		t.Errorf("numpad key focus outline = %+v, want 2 px #3584e4ff (Linux look.focusRing)", got)
	}
}
