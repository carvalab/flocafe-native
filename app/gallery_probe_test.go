package main

// The A2 layout probe (docs/spec/ux-polish.md): walks the render tree of every
// matrix cell from app/gallery_seed.go and fails on text clipped or truncated
// without an ellipsis, two pressables that overlap, a pressable outside the
// window, and a pressable smaller than 44x44. docs/ux/layout-probe.md holds
// the known failures for the audit; a failure not listed there fails this test.
// Run with GALLERY_PROBE_UPDATE=1 to rewrite the list.

import (
	"fmt"
	"os"
	"slices"
	"sort"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

type probeFailure struct {
	Screen string
	Cell   string
	Rule   string
	Detail string
	Rect   string
}

func (f probeFailure) line() string {
	return f.Screen + " | " + f.Cell + " | " + f.Rule + " | " + f.Detail + " | " + f.Rect
}

const probeDocPath = "../docs/ux/layout-probe.md"

func probeCellName(c GalleryCell) string {
	return fmt.Sprintf("%dx%d-%d-%s-%s", c.Width, c.Height, c.Scale, c.Scheme, c.State)
}

func probeLabel(v *nsgotest.View) string {
	s := v.Props.TestID
	if s == "" {
		s = v.Props.Label
	}
	if s == "" && v.Text != "" {
		s = v.Text
	}
	return s
}

func probeSanitize(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	s = strings.ReplaceAll(s, "|", "/")
	if utf8.RuneCountInString(s) > 60 {
		r := []rune(s)
		s = string(r[:60]) + "..."
	}
	return s
}

func probeRect(x, y, w, h float64) string {
	return fmt.Sprintf("%.1f,%.1f %.1fx%.1f", x, y, w, h)
}

func probeFrame(v *nsgotest.View) uxFrame {
	return uxViewOf(v).Frame
}

func probeInside(inner, outer uxFrame) bool {
	const eps = 0.5
	return inner.X >= outer.X-eps && inner.Y >= outer.Y-eps &&
		inner.X+inner.W <= outer.X+outer.W+eps && inner.Y+inner.H <= outer.Y+outer.H+eps
}

func probeOverlap(a, b uxFrame) (float64, float64) {
	x0 := max(a.X, b.X)
	y0 := max(a.Y, b.Y)
	x1 := min(a.X+a.W, b.X+b.W)
	y1 := min(a.Y+a.H, b.Y+b.H)
	if x1 <= x0 || y1 <= y0 {
		return 0, 0
	}
	return (x1 - x0) * (y1 - y0), min(x1-x0, y1-y0)
}

func probeHasAncestor(v *nsgotest.View, match func(*nsgotest.View) bool) bool {
	for p := v.Parent; p != nil; p = p.Parent {
		if match(p) {
			return true
		}
	}
	return false
}

// probeTextCut reports whether a text with MaxLines is cut by the line limit
// or width, measured with the same ApproxTextEngine headless layout uses.
func probeTextCut(v *nsgotest.View, width float64) bool {
	if v.MaxLines <= 0 || width <= 0 {
		return false
	}
	mk := func(maxLines int) core.Size {
		at := core.AttributedText{Text: v.Text, Style: v.TextStyle, Spans: v.Spans,
			MaxLines: maxLines, Ellipsize: v.Ellipsize, Shadow: v.TextShadow}
		p := core.ApproxTextEngine{}.Prepare(&at)
		defer p.Release()
		return p.Measure(core.Points(width))
	}
	limited := mk(v.MaxLines)
	full := mk(0)
	return full.Height > limited.Height+0.5 || full.Width > core.Points(width)+0.5
}

// narrowCanvasExceptions are the screens the audit allows to stay narrow
// (G11: the rule holds outside greeter and dialog screens).
var narrowCanvasExceptions = map[string]string{
	// Login: greeter screen; audit S1 says a 320 px card in a 1366 px window
	// is "acceptable for a greeter".
	"Login": "greeter (audit S1)",
	// PosDiscountSheet: dialog sheet; audit S6 describes one dialog card in a
	// bottom sheet.
	"PosDiscountSheet": "dialog sheet (audit S6)",
	// ProductOptionsSheet: dialog sheet; audit S20 describes a sheet with
	// variant and add-on lists.
	"ProductOptionsSheet": "dialog sheet (audit S20)",
}

// probeTextWidth is the single-line ink width of a text view, measured with
// the same ApproxTextEngine headless layout uses.
func probeTextWidth(v *nsgotest.View) float64 {
	at := core.AttributedText{Text: v.Text, Style: v.TextStyle, Spans: v.Spans,
		MaxLines: 0, Ellipsize: v.Ellipsize, Shadow: v.TextShadow}
	p := core.ApproxTextEngine{}.Prepare(&at)
	defer p.Release()
	return float64(p.Measure(core.Points(1e6)).Width)
}

// probeTextInk narrows a text view's frame to its drawn glyphs: the frame
// stretches to the column, so measure the text and place it where its
// alignment puts it (Align values: 1 start, 2 center, 3 end, 4 justify,
// 5 left, 6 right; nsgo v0.7.0 internal/driver/style.go).
func probeTextInk(v *nsgotest.View, fr uxFrame) uxFrame {
	w := probeTextWidth(v)
	if w <= 0 || w >= fr.W {
		return fr
	}
	x := fr.X
	switch int(v.TextStyle.Align) {
	case 2:
		x += (fr.W - w) / 2
	case 3, 6:
		x += fr.W - w
	}
	return uxFrame{X: x, Y: fr.Y, W: w, H: fr.H}
}

// probeVisible reports whether a view draws something itself: text, an input,
// an image or media, a pressable, or a surface (fill, border or shadow).
// Layout-only containers are not content.
func probeVisible(v *nsgotest.View) bool {
	switch v.Kind {
	case nsgotest.KindText:
		return v.Text != ""
	case nsgotest.KindInput, nsgotest.KindImage, nsgotest.KindCanvas,
		nsgotest.KindWeb, nsgotest.KindVideo, nsgotest.KindShader, nsgotest.KindGPU:
		return true
	}
	if uint64(v.Events)&uxPressMask != 0 {
		return true
	}
	return v.Style.Background != 0 || v.Style.BorderWidth > 0 || v.Style.ShadowColor != 0
}

// probeNarrowCanvas fails when the screen's visible content leaves more than
// 40% of the content area's width blank (G11). views are the ink frames of
// the visible views inside the content area. The blank width is the width no
// visible view covers at any height (the union of the views' x-spans).
func probeNarrowCanvas(screen string, area uxFrame, views []uxFrame) *probeFailure {
	if area.W <= 0 {
		return nil
	}
	if _, ok := narrowCanvasExceptions[screen]; ok {
		return nil
	}
	type span struct{ l, r float64 }
	var spans []span
	for _, fr := range views {
		if fr.W <= 0 || fr.H <= 0 {
			continue
		}
		l := max(fr.X, area.X)
		r := min(fr.X+fr.W, area.X+area.W)
		if r > l {
			spans = append(spans, span{l, r})
		}
	}
	sort.Slice(spans, func(i, j int) bool { return spans[i].l < spans[j].l })
	contentW, left, right := 0.0, area.X, area.X
	if len(spans) > 0 {
		left, right = spans[0].l, spans[0].r
		curL, curR := spans[0].l, spans[0].r
		for _, s := range spans[1:] {
			if s.l <= curR {
				curR = max(curR, s.r)
			} else {
				contentW += curR - curL
				curL, curR = s.l, s.r
			}
			right = max(right, s.r)
		}
		contentW += curR - curL
	}
	blank := 1 - contentW/area.W
	if blank <= 0.40 {
		return nil
	}
	return &probeFailure{
		Screen: screen,
		Rule:   "narrow-canvas",
		Detail: fmt.Sprintf("content %.0f of %.0f px (%.0f%% blank)", contentW, area.W, blank*100),
		Rect:   probeRect(left, area.Y, right-left, area.H),
	}
}

func probeCell(t *testing.T, a *nsgotest.App, c GalleryCell) []probeFailure {
	t.Helper()
	var out []probeFailure
	cellName := probeCellName(c)
	add := func(rule, detail, rect string) {
		out = append(out, probeFailure{Screen: c.Screen, Cell: cellName, Rule: rule, Detail: detail, Rect: rect})
	}
	raw := uxAllViews(a)
	win := uxFrame{X: 0, Y: 0, W: float64(c.Width), H: float64(c.Height)}
	var pressables []*nsgotest.View
	var pressFrames []uxFrame
	for _, v := range raw {
		uv := uxViewOf(v)
		fr := uv.Frame
		if v.Kind == nsgotest.KindText && v.Text != "" && fr.W > 0 {
			label := probeSanitize(v.Text)
			if v.MaxLines > 0 && (v.Ellipsize == 0 || v.Ellipsize == core.EllipsizeClip) && probeTextCut(v, fr.W) {
				add("text-truncated-no-ellipsis", label, probeRect(fr.X, fr.Y, fr.W, fr.H))
			}
			// A text cut by a clipping container (not a scroll viewport) or the window.
			clipped := false
			for p := v.Parent; p != nil; p = p.Parent {
				if p.Kind == nsgotest.KindScroll {
					break
				}
				if p.Style.Clip {
					if !probeInside(fr, probeFrame(p)) {
						clipped = true
					}
					break
				}
			}
			if !clipped && !probeHasAncestor(v, func(p *nsgotest.View) bool { return p.Kind == nsgotest.KindScroll }) &&
				!probeInside(fr, win) {
				clipped = true
			}
			if clipped {
				add("text-clipped", label, probeRect(fr.X, fr.Y, fr.W, fr.H))
			}
		}
		if uv.Pressable {
			pressables = append(pressables, v)
			pressFrames = append(pressFrames, fr)
			label := probeSanitize(probeLabel(v))
			if fr.W < 44-0.5 || fr.H < 44-0.5 {
				add("pressable-under-44", label, probeRect(fr.X, fr.Y, fr.W, fr.H))
			}
			if !probeInside(fr, win) &&
				!probeHasAncestor(v, func(p *nsgotest.View) bool { return p.Kind == nsgotest.KindScroll }) {
				add("pressable-outside-window", label, probeRect(fr.X, fr.Y, fr.W, fr.H))
			}
		}
	}
	for i := 0; i < len(pressables); i++ {
		for j := i + 1; j < len(pressables); j++ {
			area, short := probeOverlap(pressFrames[i], pressFrames[j])
			if area <= 1 || short <= 0.5 {
				continue
			}
			a1 := probeSanitize(probeLabel(pressables[i]))
			a2 := probeSanitize(probeLabel(pressables[j]))
			add("pressable-overlap", a1+" <> "+a2, probeRect(pressFrames[i].X, pressFrames[i].Y, pressFrames[i].W, pressFrames[i].H)+" / "+
				probeRect(pressFrames[j].X, pressFrames[j].Y, pressFrames[j].W, pressFrames[j].H))
		}
	}
	// The narrow-canvas rule (G11) applies at 1366 and 1920 windows.
	if c.Width == 1366 || c.Width == 1920 {
		var root *nsgotest.View
		for _, v := range raw {
			if v.Props.TestID == "gallery-screen-"+c.Screen {
				root = v
				break
			}
		}
		if root != nil {
			area := probeFrame(root)
			var frames []uxFrame
			for _, v := range raw {
				if v == root || !probeHasAncestor(v, func(p *nsgotest.View) bool { return p == root }) {
					continue
				}
				fr := probeFrame(v)
				if fr.W <= 0 || fr.H <= 0 || !probeVisible(v) {
					continue
				}
				if v.Kind == nsgotest.KindText {
					fr = probeTextInk(v, fr)
				}
				frames = append(frames, fr)
			}
			if f := probeNarrowCanvas(c.Screen, area, frames); f != nil {
				add(f.Rule, f.Detail, f.Rect)
			}
		}
	}
	return out
}

func TestGalleryLayoutProbe(t *testing.T) {
	t.Helper()
	a, h := uxGalleryHost(t)
	cells := galleryCells()
	if len(cells) == 0 {
		t.Fatal("gallery matrix has no cells")
	}
	current := ""
	rev := 0
	var failures []probeFailure
	for _, c := range cells {
		if c.State != current {
			start := time.Now()
			if err := seedGallery(c.State); err != nil {
				t.Fatalf("seed %s: %v", c.State, err)
			}
			t.Logf("gallery seed %s: %v", c.State, time.Since(start))
			current = c.State
		}
		a.SetEnvironment(core.Environment{
			Locale: "en-US", FontScale: float32(c.Scale) / 100, PixelRatio: 2,
			OS: core.OSLinux, Idiom: core.IdiomDesktop, Dark: c.Scheme == "dark",
		})
		a.Resize(core.Points(c.Width), core.Points(c.Height))
		rev++
		if err := h.Send("screen", map[string]any{
			"name": c.Screen, "state": c.State, "scale": c.Scale, "rev": rev,
		}); err != nil {
			t.Fatalf("send screen %s: %v", c.Screen, err)
		}
		a.WaitFor("id:gallery-screen-"+c.Screen, 10*time.Second)
		for _, action := range c.Actions {
			a.Press(action)
		}
		a.Settle()
		failures = append(failures, probeCell(t, a, c)...)
	}

	seen := map[string]bool{}
	var lines []string
	for _, f := range failures {
		line := f.line()
		if !seen[line] {
			seen[line] = true
			lines = append(lines, line)
		}
	}
	sort.Strings(lines)

	if os.Getenv("GALLERY_PROBE_UPDATE") == "1" {
		var b strings.Builder
		b.WriteString("# Layout probe failures (slice A2)\n\n")
		b.WriteString("Known layout failures in the gallery matrix, from `go test -run TestGalleryLayoutProbe ./...`.\n")
		b.WriteString("The probe fails on any failure not listed here; each line is:\n")
		b.WriteString("screen | cell (WxH-scale-scheme-state) | rule | view | rect.\n\n")
		b.WriteString("Matrix cells: " + fmt.Sprint(len(cells)) + ". Failures: " + fmt.Sprint(len(lines)) + ".\n\n")
		for _, l := range lines {
			b.WriteString("- " + l + "\n")
		}
		if err := os.WriteFile(probeDocPath, []byte(b.String()), 0o644); err != nil {
			t.Fatalf("write %s: %v", probeDocPath, err)
		}
		t.Logf("gallery probe: wrote %d failures to %s", len(lines), probeDocPath)
		return
	}

	data, err := os.ReadFile(probeDocPath)
	if err != nil {
		t.Fatalf("read %s: %v (run GALLERY_PROBE_UPDATE=1 go test -run TestGalleryLayoutProbe ./... once)", probeDocPath, err)
	}
	expected := map[string]bool{}
	stale := 0
	// The Windows checkout turns the file into CRLF (run 50389200387).
	for _, raw := range strings.Split(strings.ReplaceAll(string(data), "\r", ""), "\n") {
		line := strings.TrimPrefix(raw, "- ")
		if !strings.HasPrefix(raw, "- ") {
			continue
		}
		expected[line] = true
		if !seen[line] {
			stale++
		}
	}
	newCount := 0
	var newLines []string
	for _, l := range lines {
		if !expected[l] {
			newCount++
			newLines = append(newLines, l)
		}
	}
	if stale > 0 {
		t.Logf("gallery probe: %d known failures no longer fail; update %s", stale, probeDocPath)
	}
	if newCount > 0 {
		slices.Sort(newLines)
		if len(newLines) > 40 {
			newLines = append(newLines[:40], fmt.Sprintf("... and %d more", newCount-40))
		}
		t.Fatalf("gallery probe: %d new layout failures not in %s:\n%s", newCount, probeDocPath, strings.Join(newLines, "\n"))
	}
	t.Logf("gallery probe: %d cells, %d known failures", len(cells), len(lines))
}
