package main

// Gate for the per-OS nsgo Theme built from app/ui/look.ts: every role the
// theme carries must equal its look.ts value, in light and dark, and the
// accent text on the accent fill must clear WCAG 2.2 AA (4.5:1).

import (
	"fmt"
	"math"
	"os"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/nsgo-dev/nsgo-tsx/pkg/compiler"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func lookColorToken(t *testing.T, objects map[string]map[string]any, osName, scheme, token, prefix string) lookRGBA {
	t.Helper()
	v, ok := lookGet(objects[osName], token)
	if !ok {
		t.Fatalf("look.ts %s: missing token %s", osName, token)
	}
	classes, ok := v.(string)
	if !ok {
		t.Fatalf("look.ts %s: token %s is not a class string", osName, token)
	}
	c, ok := lookColorOf(classes, scheme, prefix)
	if !ok {
		t.Fatalf("look.ts %s %s: no %s colour in %q", osName, scheme, prefix, classes)
	}
	return c
}

func colorNear(c core.Color, want lookRGBA) bool {
	r, g, b, a := c.Components()
	return math.Abs(r*255-want.r) <= 1 && math.Abs(g*255-want.g) <= 1 &&
		math.Abs(b*255-want.b) <= 1 && math.Abs(a-want.a) <= 0.01
}

func TestNsgoThemeMatchesLook(t *testing.T) {
	objects := lookObjects(t)
	var failures []string
	for _, osName := range []string{"macos", "windows", "linux"} {
		th, err := nsgoThemeFor(osName)
		if err != nil {
			t.Fatalf("nsgoThemeFor(%s): %v", osName, err)
		}
		for _, scheme := range []string{"light", "dark"} {
			p := th.Light
			if scheme == "dark" {
				p = th.Dark
			}
			check := func(name string, got core.Color, token, prefix string) {
				t.Helper()
				want := lookColorToken(t, objects, osName, scheme, token, prefix)
				if !colorNear(got, want) {
					failures = append(failures, fmt.Sprintf("%s %s %s: got %s, want look.ts %s = %s",
						osName, scheme, name, lookFormatColor(lookRGBA{r: colorCh(got, 0), g: colorCh(got, 1), b: colorCh(got, 2), a: colorCh(got, 3)}),
						token, lookFormatColor(want)))
				}
			}
			bg := "page"
			if osName == "linux" {
				bg = "titleBarFallback" // see nsgo_theme.go: the strip behind the window controls
			}
			check("background", p.Background, bg, "bg")
			check("surface", p.Surface, "card", "bg")
			check("text", p.Text, "text.primary", "text")
			check("textMuted", p.TextMuted, "text.muted", "text")
			check("text-secondary", p.Colors["text-secondary"], "text.secondary", "text")
			check("border", p.Border, "separatorBorder", "border")
			check("accent", p.Accent, "accent.fill", "bg")
			check("accentText", p.AccentText, "text.onAccent", "text")
			check("danger", p.Danger, "text.danger", "text")
			check("selection", p.Selection, "accent.soft", "bg")
			check("field", p.Colors["field"], "input", "bg")
			check("fieldBorder", p.Colors["fieldBorder"], "input", "border")

			focusV, ok := lookGet(objects[osName], "focusRing."+scheme)
			if !ok {
				t.Fatalf("look.ts %s: missing focusRing.%s", osName, scheme)
			}
			focusRaw, _ := focusV.(string)
			wantFocus, err := lookParseExpectedColor(focusRaw)
			if err != nil {
				t.Fatalf("look.ts %s focusRing.%s: %v", osName, scheme, err)
			}
			if !colorNear(p.Focus, wantFocus) {
				failures = append(failures, fmt.Sprintf("%s %s focus: got %x, want look.ts %s", osName, scheme, uint32(p.Focus), focusRaw))
			}
		}
		radiusV, ok := lookGet(objects[osName], "radius.control")
		if !ok {
			t.Fatalf("look.ts %s: missing radius.control", osName)
		}
		radiusClasses, _ := radiusV.(string)
		gotRadius, ok := lookMetricOf(radiusClasses, "radius")
		if !ok {
			t.Fatalf("look.ts %s: radius.control %q has no radius", osName, radiusClasses)
		}
		wantRadius, err := lookPxValue(gotRadius)
		if err != nil {
			t.Fatalf("look.ts %s radius: %v", osName, err)
		}
		if math.Abs(float64(th.Radius)-wantRadius) > 0.5 {
			failures = append(failures, fmt.Sprintf("%s radius: got %g, want look.ts %g (%s)", osName, float64(th.Radius), wantRadius, radiusClasses))
		}
		if th.Sans != "" || th.Mono != "" {
			failures = append(failures, fmt.Sprintf("%s font: got sans %q mono %q, want empty (look.ts sets no family; system font)", osName, th.Sans, th.Mono))
		}
	}
	if len(failures) > 0 {
		t.Fatalf("%d nsgo theme mismatches with look.ts:\n%s", len(failures), strings.Join(failures, "\n"))
	}
}

func colorCh(c core.Color, i int) float64 {
	r, g, b, a := c.Components()
	return []float64{r * 255, g * 255, b * 255, a}[i]
}

func themeContrast(a, b core.Color) float64 {
	la, lb := themeLuminance(a), themeLuminance(b)
	hi, lo := math.Max(la, lb), math.Min(la, lb)
	return (hi + 0.05) / (lo + 0.05)
}

func themeLuminance(c core.Color) float64 {
	r, g, b, _ := c.Components()
	lin := func(v float64) float64 {
		if v <= 0.04045 {
			return v / 12.92
		}
		return math.Pow((v+0.055)/1.055, 2.4)
	}
	return 0.2126*lin(r) + 0.7152*lin(g) + 0.0722*lin(b)
}

func TestNsgoThemeAccentContrastAA(t *testing.T) {
	for _, osName := range []string{"macos", "windows", "linux"} {
		th, err := nsgoThemeFor(osName)
		if err != nil {
			t.Fatalf("nsgoThemeFor(%s): %v", osName, err)
		}
		for _, scheme := range []string{"light", "dark"} {
			p := th.Light
			if scheme == "dark" {
				p = th.Dark
			}
			if r := themeContrast(p.AccentText, p.Accent); r < 4.5 {
				t.Errorf("%s %s accent text on fill is %.2f:1, want >= 4.5", osName, scheme, r)
			}
		}
		// A reported OS accent wins only when its text clears AA; else the
		// checked look.ts accent family stays.
		for _, hex := range []uint32{0x007aff, 0x0064e1, 0x34c759, 0xffcc00, 0x5856d6, 0xff375f} {
			got := withSystemAccent(th, core.RGB(hex))
			for _, scheme := range []string{"light", "dark"} {
				p := got.Light
				if scheme == "dark" {
					p = got.Dark
				}
				if r := themeContrast(p.AccentText, p.Accent); r < 4.5 {
					t.Errorf("%s %s system accent #%06x ink %x: %.2f:1, want >= 4.5", osName, scheme, hex, uint32(p.AccentText), r)
				}
			}
		}
	}
}

// ui/look.ts sets the theme when it loads, so every entry gets it: the app, a
// TSX test and the gallery. Text with no colour class is primary text, and
// text-text-secondary is a class name like any other.
func TestLookSetsThemeForEveryEntry(t *testing.T) {
	look, err := os.ReadFile("ui/look.ts")
	if err != nil {
		t.Fatalf("read ui/look.ts: %v", err)
	}
	src := fstest.MapFS{
		"ui/look.ts": {Data: look},
		"entry.tsx": {Data: []byte(`import { mount, Text, View } from "nsgo";
import "./ui/look";
mount(() => <View>
  <Text testID="primary">a</Text>
  <Text testID="secondary" class="text-text-secondary">b</Text>
  <Text testID="muted" class="text-text-muted">c</Text>
</View>);
`)},
	}
	for _, osName := range []core.OS{core.OSMacOS, core.OSWindows, core.OSLinux} {
		th, err := nsgoThemeFor(string(osName))
		if err != nil {
			t.Fatalf("nsgoThemeFor: %v", err)
		}
		for _, dark := range []bool{false, true} {
			p := th.Light
			if dark {
				p = th.Dark
			}
			a := nsgotest.Start(t, compiler.App(src, "entry.tsx"), nsgotest.Size(200, 200),
				nsgotest.Environment(core.Environment{Locale: "en-US", FontScale: 1, PixelRatio: 2, OS: osName, Idiom: core.IdiomDesktop, Dark: dark}))
			a.WaitFor("id:primary", 5*time.Second)
			for id, want := range map[string]core.Color{"primary": p.Text, "secondary": p.Colors["text-secondary"], "muted": p.TextMuted} {
				if got := a.Find("id:" + id).TextStyle.Color; got != want || got == 0 {
					t.Errorf("%s dark=%v %s = %08x, want theme %08x", osName, dark, id, uint32(got), uint32(want))
				}
			}
		}
	}
}

// Both run entry points turn on the OS's own controls: the desktop app
// (main.go) and the web kitchen (kds_web.go, wasm).
func TestEntryPointsUseSystemControls(t *testing.T) {
	for _, file := range []string{"main.go", "kds_web.go"} {
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatalf("read %s: %v", file, err)
		}
		if !strings.Contains(string(data), "nsgo.Run(withSystemControls(") {
			t.Errorf("%s: must run its root with withSystemControls(root)", file)
		}
	}
}
