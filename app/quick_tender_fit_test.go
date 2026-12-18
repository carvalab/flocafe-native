package main

// G3 (docs/ux/audit.md): the quick-tender chips on the payment pad must show
// each amount inside its own chip. The label's natural width must fit the
// text box, and the text box must sit inside the pressable chip, at every
// gallery size and text scale and for long currency symbols (₹, ¥, AED).
// The check reads the view tree (app/uxtree_test.go), not pixels.

import (
	"database/sql"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

type quickCell struct {
	width, height, scale int
}

// quickCells holds the gallery positions that can change the pad: the three
// window sizes at 100 % and the two larger text scales the matrix renders.
var quickCells = []quickCell{
	{1024, 768, 100},
	{1366, 768, 100},
	{1920, 1080, 100},
	{1366, 768, 125},
	{1366, 768, 150},
}

// quickCurrencies covers the long symbols the audit names. AED has no symbol
// of its own, so the app prints the code before the amount.
var quickCurrencies = []struct{ code, symbol, country string }{
	{"INR", "₹", "IN"},
	{"JPY", "¥", "JP"},
	{"AED", "AED", "AE"},
}

func quickSetCurrency(t *testing.T, currency, symbol, country string) {
	t.Helper()
	path := os.Getenv("FLO_DB")
	db, err := sql.Open("sqlite3", "file:"+path+"?_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatalf("open %s: %v", path, err)
	}
	defer db.Close()
	for k, v := range map[string]string{"currency": currency, "currency_symbol": symbol, "country": country} {
		if _, err := db.Exec(`INSERT INTO settings (key, value) VALUES (?, ?)
			ON CONFLICT(key) DO UPDATE SET value = excluded.value`, k, v); err != nil {
			t.Fatalf("set %s=%s: %v", k, v, err)
		}
	}
}

// quickTextWidth measures a text view on one line, as the headless layout does.
func quickTextWidth(v *nsgotest.View) float64 {
	at := core.AttributedText{Text: v.Text, Style: v.TextStyle, Spans: v.Spans, Ellipsize: v.Ellipsize, Shadow: v.TextShadow}
	p := core.ApproxTextEngine{}.Prepare(&at)
	defer p.Release()
	return float64(p.Measure(core.Points(1e6)).Width)
}

func quickTexts(v *nsgotest.View, out []*nsgotest.View) []*nsgotest.View {
	for _, child := range v.Children {
		if child.Kind == nsgotest.KindText && child.Text != "" {
			out = append(out, child)
		}
		out = quickTexts(child, out)
	}
	return out
}

func TestQuickTenderLabelsFit(t *testing.T) {
	defer func() { _ = seedGallery("base") }()
	a, h := uxGalleryHost(t)
	rev := 0
	checked := 0
	var failures []string
	for _, cur := range quickCurrencies {
		if err := seedGallery("dense"); err != nil {
			t.Fatalf("seed dense: %v", err)
		}
		quickSetCurrency(t, cur.code, cur.symbol, cur.country)
		for _, c := range quickCells {
			cell := fmt.Sprintf("%s %dx%d-%d", cur.code, c.width, c.height, c.scale)
			a.SetEnvironment(core.Environment{
				Locale: "en-US", FontScale: float32(c.scale) / 100, PixelRatio: 2,
				OS: core.OSLinux, Idiom: core.IdiomDesktop,
			})
			a.Resize(core.Points(c.width), core.Points(c.height))
			rev++
			if err := h.Send("screen", map[string]any{
				"name": "PosPay", "state": "dense", "scale": c.scale, "rev": rev,
			}); err != nil {
				t.Fatalf("send screen %s: %v", cell, err)
			}
			a.WaitFor("id:gallery-screen-PosPay", 10*time.Second)
			for _, action := range galleryActions("PosPay", "dense") {
				a.Press(action)
			}
			a.Settle()
			chips := 0
			for _, v := range uxAllViews(a) {
				if !strings.HasPrefix(v.Props.TestID, "tender-quick-") {
					continue
				}
				chips++
				chip := probeFrame(v)
				for _, tv := range quickTexts(v, nil) {
					checked++
					tf := probeFrame(tv)
					width := quickTextWidth(tv)
					if width > tf.W+0.5 {
						failures = append(failures, fmt.Sprintf("%s | %s | label %q is %.1f wide in a %.1f box of a %.1f chip",
							cell, v.Props.TestID, tv.Text, width, tf.W, chip.W))
					}
					if !probeInside(tf, chip) {
						failures = append(failures, fmt.Sprintf("%s | %s | label %q rect %s leaves the chip %s",
							cell, v.Props.TestID, tv.Text, probeRect(tf.X, tf.Y, tf.W, tf.H), probeRect(chip.X, chip.Y, chip.W, chip.H)))
					}
				}
			}
			if chips == 0 {
				failures = append(failures, cell+" | no quick-tender chip on the pad")
			}
		}
	}
	for _, f := range failures {
		t.Logf("QUICK_FIT_FAILURE %s", f)
	}
	if len(failures) > 0 {
		t.Errorf("%d quick-tender labels do not fit their chip", len(failures))
	}
	t.Logf("quick-tender labels checked: %d", checked)
}
