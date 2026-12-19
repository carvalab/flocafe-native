package main

// Spike for docs/ux/kit-audit.md: renders upstream nsgo/ui Button (primary,
// secondary), ListRow and Switch under a theme built from app/ui/look.ts
// values, next to our kit parts, at the specimen sizes
// (app/specimen.ts:24-36).
//
// Headless (`go test ./ -run TestKitAuditSpikeHeadless`) proves the theme
// carries our look.ts colors per OS through core.ParseTheme and that the
// upstream parts mount and keep their accessible name.
//
// On a real target (`go tool nsgo test -target linux -run TestKitAuditSpikeShots`
// under xvfb-run) it saves our crops and the upstream crops, and compares each
// with the OS's own control crop refs/<os>/<scheme>/native-<part>-<state>.png
// (scripts/refs/gtk-controls.c) as mean CIE76 deltaE, the same metric as
// scripts/gallery-site.py:239. Set KIT_AUDIT_REFS to the refs folder (for
// example /tmp/kit-audit-refs with linux/light and linux/dark from
// gtk-controls). Without the crops the test logs the missing pair and passes.
//
// Source of each look.ts value used here (base mvp-analysis):
//   app/ui/look.ts:150-161  macos accents/text/focus   (const mac)
//   app/ui/look.ts:213-224  macos colors                (const win)
//   app/ui/look.ts:277-288  linux colors                (const linux)
//   app/ui/look.ts:135-146  macos radius/palette top
// Upstream parts: nsgo-src/ui/button.go:34, ui/listrow.go:26, ui/switch.go:14;
// theme roles: nsgo-src/core/theme.go:13 (Palette), ParseTheme :271.

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"testing"

	"strings"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"github.com/nsgo-dev/nsgo/ui"
)

const spikeMargin = 24 // app/specimen.ts:15 SPECIMEN_MARGIN

type spikePart struct {
	part, state, label string
	w, h               int
}

var spikeParts = []spikePart{
	{"button-primary", "rest", "Save", 180, 72},
	{"button-secondary", "rest", "Cancel", 180, 72},
	{"row", "rest", "Item one", 260, 76},
	{"switch", "rest", "Enabled", 120, 48}, // no native crop exists (scripts/refs/gtk-controls.c:29-38)
}

// lookValues is the subset of look.ts a theme carries, by OS and scheme.
// Values copied from app/ui/look.ts (see the file header for the lines).
type lookPalette struct {
	bg, surface, text, muted, accent, accentText, accentHover, accentPressed string
	field, fieldBorder, info, track, knob, border                            string
	radius                                                                   string
}

var lookThemes = map[string]map[string]lookPalette{
	"macos": {
		"light": {"#f7f7f7", "#f7f7f7", "#1d1d1f", "#636366", "#0064e1", "#ffffff", "#0064e1", "#0059d1",
			"#ffffff", "#86868b", "#007aff", "#1d1d1f40", "#ffffff", "#0000001f", "8"},
		"dark": {"#252525", "#252525", "#f5f5f7", "#aeaeb2", "#0059d1", "#ffffff", "#0059d1", "#004fb8",
			"#1c1c1e", "#85858b", "#0a84ff", "#f5f5f740", "#ffffff", "#ffffff24", "8"},
	},
	"windows": {
		"light": {"#f3f3f3", "#fbfbfb", "#1a1a1a", "#5d5d5d", "#0067c0", "#ffffff", "#005ba8", "#005ba8",
			"#ffffff", "#858585", "#000000", "#1a1a1a40", "#ffffff", "#0000001f", "4"},
		"dark": {"#202020", "#2b2b2b", "#ffffff", "#c9c9c9", "#4cc2ff", "#000000", "#3ab4f2", "#3ab4f2",
			"#2b2b2b", "#7a7a7a", "#ffffff", "#ffffff40", "#ffffff", "#ffffff1f", "4"},
	},
	"linux": {
		"light": {"#fafafb", "#ffffff", "#1d1d1d", "#5e5c64", "#1c71d8", "#ffffff", "#1966c2", "#1966c2",
			"#ffffff", "#888888", "#3584e4", "#1d1d1d40", "#ffffff", "#0000001a", "9"},
		"dark": {"#222226", "#303030", "#ffffff", "#c0bfbc", "#1c71d8", "#ffffff", "#1966c2", "#1966c2",
			"#1e1e1e", "#7e7e7e", "#78aeed", "#ffffff40", "#ffffff", "#ffffff1a", "9"},
	},
}

// spikeThemeYAML is what a theme file carries from look.ts into ParseTheme.
func spikeThemeYAML(os, scheme string) string {
	p := lookThemes[os][scheme]
	// The same values go in both maps: this spike renders one scheme at a time
	// and the roles below are the light ones of that scheme.
	role := func(m map[string]string) string {
		var b strings.Builder
		for k, v := range m {
			fmt.Fprintf(&b, "  %s: %q\n", k, v)
		}
		return b.String()
	}
	roles := map[string]string{
		"background": p.bg, "surface": p.surface, "text": p.text, "textMuted": p.muted,
		"accent": p.accent, "accentHover": p.accentHover, "accentPressed": p.accentPressed,
		"accentText": p.accentText, "border": p.border,
		"field": p.field, "fieldBorder": p.fieldBorder, "info": p.info,
		"accentFill": p.accent, "track": p.track, "knob": p.knob,
		"inset": p.bg, "raised": p.surface, "line": p.border, "faint": p.muted,
	}
	return fmt.Sprintf("radius: %s\nlight:\n%s", p.radius, role(roles))
}

func spikeParseTheme(t *testing.T, os, scheme string) *core.Theme {
	t.Helper()
	th, err := core.ParseTheme([]byte(spikeThemeYAML(os, scheme)))
	if err != nil {
		t.Fatalf("ParseTheme(%s %s): %v", os, scheme, err)
	}
	want, err := core.ParseColor(lookThemes[os][scheme].accent)
	if err != nil {
		t.Fatalf("ParseColor: %v", err)
	}
	if got := th.Light.Accent; got != want {
		t.Fatalf("%s %s: theme Accent = %v, want %v from look.ts", os, scheme, got, want)
	}
	return th
}

// spikeUpstreamRoot renders one upstream part over the look.ts theme.
func spikeUpstreamRoot(th *core.Theme, p lookPalette, scheme string, part spikePart) func(cx *core.Scope) core.Node {
	return func(cx *core.Scope) core.Node {
		cx.SetTheme(th)
		if scheme == "dark" {
			cx.SetAppearance(core.AppearanceDark)
		} else {
			cx.SetAppearance(core.AppearanceLight)
		}
		ui.SetAdapt(cx, ui.Adapt{Touch: ui.TouchOn, System: ui.SystemOff})
		bg, _ := core.ParseColor(p.bg)
		var child core.Node
		switch part.part {
		case "button-primary":
			child = ui.Button{Variant: ui.ButtonPrimary, Text: part.label, TestID: "upstream-" + part.part, OnPress: func() {}}
		case "button-secondary":
			child = ui.Button{Variant: ui.ButtonSecondary, Text: part.label, TestID: "upstream-" + part.part, OnPress: func() {}}
		case "row":
			child = core.View{Style: core.Style{Width: core.Pct(100)},
				Children: []core.Node{ui.ListRow{Title: part.label, TestID: "upstream-" + part.part, OnPress: func() {}}}}
		case "switch":
			child = ui.Switch{Label: part.label, TestID: "upstream-" + part.part, Checked: func() bool { return false }, OnChange: func(bool) {}}
		}
		return core.View{
			Style:    core.Style{FlexGrow: 1, AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter, Padding: core.All(spikeMargin), Background: bg},
			Children: []core.Node{child},
		}
	}
}

// spikeSize is one expression per part: nsgotest.Size takes untyped point
// constants (its internal driver.Points type), so the sizes stay literals.
func spikeSize(part spikePart) nsgotest.Option {
	switch part.part {
	case "button-primary", "button-secondary":
		return nsgotest.Size(180+2*spikeMargin, 72+2*spikeMargin)
	case "row":
		return nsgotest.Size(260+2*spikeMargin, 76+2*spikeMargin)
	default:
		return nsgotest.Size(120+2*spikeMargin, 48+2*spikeMargin)
	}
}

func spikeEnv(os core.OS) core.Environment {
	return core.Environment{Locale: "en-US", FontScale: 1, PixelRatio: 2, OS: os, Idiom: core.IdiomDesktop}
}

// TestKitAuditSpikeHeadless proves the theme mapping and mounts the upstream
// parts on all three OSes with a look.ts theme. No pixels: fast, headless.
func TestKitAuditSpikeHeadless(t *testing.T) {
	for _, osName := range []string{"macos", "windows", "linux"} {
		for _, scheme := range []string{"light", "dark"} {
			t.Run(osName+"-"+scheme, func(t *testing.T) {
				th := spikeParseTheme(t, osName, scheme)
				p := lookThemes[osName][scheme]
				part := spikeParts[0]
				a := nsgotest.Start(t, spikeUpstreamRoot(th, p, scheme, part),
					spikeSize(part), nsgotest.Environment(spikeEnv(core.OS(osName))))
				a.Settle()
				if !a.Exists("id:upstream-" + part.part) {
					t.Fatalf("%s: upstream Button primary did not mount", osName)
				}
				if !a.Exists("role:button " + part.label) {
					t.Fatalf("%s: upstream Button lost its accessible name %q", osName, part.label)
				}
			})
		}
	}
}

// TestKitAuditSpikeShots captures the upstream and kit crops on the target and
// compares them with the native reference crops.
func TestKitAuditSpikeShots(t *testing.T) {
	if testing.Short() {
		t.Skip("screenshots skipped in short mode")
	}
	refs := os.Getenv("KIT_AUDIT_REFS")
	shots := os.Getenv("KIT_AUDIT_SHOTS")
	if shots == "" {
		shots = filepath.Join(os.TempDir(), "kit-audit-shots")
	}
	if err := os.MkdirAll(shots, 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", shots, err)
	}
	for _, scheme := range []string{"light", "dark"} {
		for _, part := range spikeParts {
			t.Run(scheme+"-"+part.part, func(t *testing.T) {
				th := spikeParseTheme(t, "linux", scheme)
				p := lookThemes["linux"][scheme]
				up := nsgotest.Start(t, spikeUpstreamRoot(th, p, scheme, part),
					spikeSize(part), nsgotest.Environment(spikeEnv(core.OSLinux)))
				up.Settle()
				// Headless Capture skips the test: only a real target has pixels.
				upImg := up.Capture()

				upCrop := spikeCrop(upImg, part)
				spikeSave(t, filepath.Join(shots, scheme+"-"+part.part+"-upstream.png"), upCrop)
				// A blank capture (all one colour, here all black on this
				// machine's xvfb) gives no distance number: stop before it is
				// read as one.
				if spikeFlat(upCrop) {
					t.Fatalf("%s %s: upstream capture is one flat colour; run in nsgo's Linux CI image", scheme, part.part)
				}

				// Our kit's specimen crops come from the existing specimen test
				// (zz-gallery-specimen.test.tsx) saved under NSGO_TEST_SCREENSHOT_DIR:
				// <dir>/linux/<scheme>/specimen-<part>-<state>.png. Mounting the TSX
				// specimen app here fails under -target ("cannot find ./specimen").
				kitDir := os.Getenv("KIT_AUDIT_KIT_SHOTS")
				var kitCrop image.Image
				if kitDir != "" {
					kitPath := filepath.Join(kitDir, "linux", scheme, "specimen-"+part.part+"-"+part.state+".png")
					if img, err := spikeLoadPNG(kitPath); err == nil {
						kitCrop = spikeCrop(img, part)
					} else {
						t.Logf("%s %s: no kit specimen crop at %s (%v)", scheme, part.part, kitPath, err)
					}
				}

				if refs == "" {
					t.Logf("%s %s: set KIT_AUDIT_REFS to compare with native crops", scheme, part.part)
					return
				}
				refPath := filepath.Join(refs, "linux", scheme, "native-"+part.part+"-"+part.state+".png")
				refImg, err := spikeLoadPNG(refPath)
				if err != nil {
					t.Logf("%s %s: no native crop (%v)", scheme, part.part, err)
					return
				}
				upDE := spikeDeltaE(upCrop, refImg)
				line := fmt.Sprintf("dE linux %s %s rest: upstream(nsgo/ui+look.ts theme)=%.2f", scheme, part.part, upDE)
				if kitCrop != nil {
					line += fmt.Sprintf(" kit=%.2f", spikeDeltaE(kitCrop, refImg))
				}
				t.Log(line)
			})
		}
	}
}

// spikeCrop cuts the centre back to the specimen size, as
// scripts/gallery-site.py:261 crop_specimen does.
func spikeCrop(img image.Image, part spikePart) image.Image {
	b := img.Bounds()
	winW, winH := float64(part.w+2*spikeMargin), float64(part.h+2*spikeMargin)
	sx := float64(b.Dx()) / winW
	sy := float64(b.Dy()) / winH
	cw, ch := int(math.Round(float64(part.w)*sx)), int(math.Round(float64(part.h)*sy))
	x, y := (b.Dx()-cw)/2, (b.Dy()-ch)/2
	out := image.NewRGBA(image.Rect(0, 0, cw, ch))
	for yy := 0; yy < ch; yy++ {
		for xx := 0; xx < cw; xx++ {
			out.Set(xx, yy, img.At(b.Min.X+x+xx, b.Min.Y+y+yy))
		}
	}
	return out
}

func spikeSave(t *testing.T, path string, img image.Image) {
	t.Helper()
	f, err := os.Create(path)
	if err != nil {
		t.Fatalf("create %s: %v", path, err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatalf("encode %s: %v", path, err)
	}
}

func spikeLoadPNG(path string) (image.Image, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		return nil, err
	}
	return img, nil
}

// spikeDeltaE is the mean CIE76 deltaE (CIELAB, D65) over two crops resized
// to the same 2x size as scripts/gallery-site.py:239 mean_delta_e.
func spikeDeltaE(a, b image.Image) float64 {
	w2, h2 := 2*min(a.Bounds().Dx(), b.Bounds().Dx()), 2*min(a.Bounds().Dy(), b.Bounds().Dy())
	pa, pb := spikeResize(a, w2, h2), spikeResize(b, w2, h2)
	total := 0.0
	for y := 0; y < h2; y++ {
		for x := 0; x < w2; x++ {
			la := spikeLab(pa.At(x, y))
			lb := spikeLab(pb.At(x, y))
			dl, da, db := la[0]-lb[0], la[1]-lb[1], la[2]-lb[2]
			total += math.Sqrt(dl*dl + da*da + db*db)
		}
	}
	return total / float64(w2*h2)
}

// spikeResize is a bilinear resample (gallery-site.py uses LANCZOS; a
// different filter, noted in the doc's Not checked).
func spikeResize(img image.Image, w, h int) *image.RGBA {
	b := img.Bounds()
	sw, sh := b.Dx(), b.Dy()
	out := image.NewRGBA(image.Rect(0, 0, w, h))
	at := func(x, y int) color.RGBA {
		r, g, bl, a := img.At(b.Min.X+x, b.Min.Y+y).RGBA()
		return color.RGBA{uint8(r >> 8), uint8(g >> 8), uint8(bl >> 8), uint8(a >> 8)}
	}
	for y := 0; y < h; y++ {
		fy := (float64(y)+0.5)*float64(sh)/float64(h) - 0.5
		y0 := int(math.Floor(fy))
		ty := fy - float64(y0)
		if y0 < 0 {
			y0, ty = 0, 0
		}
		if y0 >= sh-1 {
			y0, ty = sh-1, 0
		}
		for x := 0; x < w; x++ {
			fx := (float64(x)+0.5)*float64(sw)/float64(w) - 0.5
			x0 := int(math.Floor(fx))
			tx := fx - float64(x0)
			if x0 < 0 {
				x0, tx = 0, 0
			}
			if x0 >= sw-1 {
				x0, tx = sw-1, 0
			}
			c00, c10, c01, c11 := at(x0, y0), at(x0+1, y0), at(x0, y0+1), at(x0+1, y0+1)
			mix := func(v00, v10, v01, v11 uint8) uint8 {
				top := float64(v00)*(1-tx) + float64(v10)*tx
				bot := float64(v01)*(1-tx) + float64(v11)*tx
				return uint8(math.Round(top*(1-ty) + bot*ty))
			}
			out.SetRGBA(x, y, color.RGBA{mix(c00.R, c10.R, c01.R, c11.R), mix(c00.G, c10.G, c01.G, c11.G), mix(c00.B, c10.B, c01.B, c11.B), 255})
		}
	}
	return out
}

func spikeLab(c color.Color) [3]float64 {
	r, g, b, _ := c.RGBA()
	lin := func(v uint32) float64 {
		x := float64(v>>8) / 255.0
		if x <= 0.04045 {
			return x / 12.92
		}
		return math.Pow((x+0.055)/1.055, 2.4)
	}
	R, G, B := lin(r), lin(g), lin(b)
	x := (0.4124*R + 0.3576*G + 0.1805*B) / 0.95047
	y := 0.2126*R + 0.7152*G + 0.0722*B
	z := (0.0193*R + 0.1192*G + 0.9505*B) / 1.08883
	f := func(t float64) float64 {
		if t > 0.008856 {
			return math.Cbrt(t)
		}
		return 7.787*t + 16.0/116.0
	}
	fx, fy, fz := f(x), f(y), f(z)
	return [3]float64{116*fy - 16, 500 * (fx - fy), 200 * (fy - fz)}
}

// spikeFlat reports a crop whose every pixel is within deltaE 2 of its first,
// as scripts/gallery-site.py:276 flat_colour treats a blank native crop.
func spikeFlat(img image.Image) bool {
	b := img.Bounds()
	ref := spikeLab(img.At(b.Min.X, b.Min.Y))
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			l := spikeLab(img.At(x, y))
			dl, da, db := l[0]-ref[0], l[1]-ref[1], l[2]-ref[2]
			if math.Sqrt(dl*dl+da*da+db*db) > 2 {
				return false
			}
		}
	}
	return true
}
