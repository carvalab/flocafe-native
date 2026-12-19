package main

// Accessibility gate for every gallery screen (docs/ux/a11y.md, docs/spec/ux-polish.md A4):
//   - a pressable view (EventPress or EventPressDown, not a visible label
//     that forwards to its control) must have a role and an accessible name;
//   - a text field must have an accessible name;
//   - Tab order must follow reading order (top to bottom, then left to
//     right, within 8 px);
//   - a focused control must show a focus ring: a visible style change when
//     focused from the keyboard, and on a target a changed screenshot crop.
// Names are the Label nsgo v0.7.0 sends the platform (core/accessibility.go
// sentPropsWith): a plain view's text children do not become its Label; only
// a view with AccessibleYes reads the text inside it.
//
// Failures already known are listed in a11yKnown with their reason in
// docs/ux/a11y.md. Any failure not listed fails this test.

import (
	"fmt"
	"image"
	"math"
	"sort"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/nsgotest"
)

// a11yKnown lists every accepted failure as "screen|element|rule". Each
// entry is recorded in docs/ux/a11y.md. A failure not listed here fails the
// gate.
var a11yKnown = map[string]bool{
	"AppearanceSettingsTab|testID=appearance-category-sort|label":     true,
	"AppearanceSettingsTab|testID=appearance-item-sort|label":         true,
	"AppearanceSettingsTab|testID=appearance-layout-cards|focus-ring": true,
	"AppearanceSettingsTab|testID=appearance-layout-split|focus-ring": true,
	"AppearanceSettingsTab|testID=appearance-theme-dark|focus-ring":   true,
	"AppearanceSettingsTab|testID=appearance-theme-light|focus-ring":  true,
	"AppearanceSettingsTab|testID=appearance-theme-system|focus-ring": true,
	"DataSettingsTab|testID=data-create-backup|focus-ring":            true,
	"DataSettingsTab|testID=data-export|focus-ring":                   true,
	"DataSettingsTab|testID=data-local-backup-now|focus-ring":         true,
	"DiscountsSettingsTab|testID=discounts-max-pct|input-label":       true,
	"DiscountsSettingsTab|testID=discounts-mode|label":                true,
	"DiscountsSettingsTab|testID=discounts-save|focus-ring":           true,
	"LoyaltySettingsTab|testID=loyalty-apply|focus-ring":              true,
	"LoyaltySettingsTab|testID=loyalty-percent|input-label":           true,
	"LoyaltySettingsTab|testID=loyalty-save|focus-ring":               true,
	"MobileAccessSettingsTab|testID=mobile-cloud-register|focus-ring": true,
	"OrderFlowSettingsTab|testID=orderflow-order-prefix|input-label":  true,
	"OrderFlowSettingsTab|testID=orderflow-save|focus-ring":           true,
	"PaymentMethodsSection|testID=payment-add|focus-ring":             true,
	"PaymentMethodsSection|testID=payment-new-name|input-label":       true,
	"PaymentMethodsSection|testID=split-checks-toggle|focus-ring":     true,
	"PosWorkflowSettingsTab|testID=pos-auto-lock|label":               true,
	"PosWorkflowSettingsTab|testID=pos-refund-window|label":           true,
	"PrivacySettingsTab|testID=privacy-level-anonymous|focus-ring":    true,
	"PrivacySettingsTab|testID=privacy-level-full|focus-ring":         true,
	"PrivacySettingsTab|testID=privacy-level-off|focus-ring":          true,
	"QrMenuSettingsTab|testID=qr-menu-download|focus-ring":            true,
	"QrMenuSettingsTab|testID=qr-menu-print|focus-ring":               true,
	"QrMenuSettingsTab|testID=qr-menu-publish|focus-ring":             true,
	"Settings|testID=settings-address|input-label":                    true,
	"Settings|testID=settings-currency|input-label":                   true,
	"Settings|testID=settings-name|input-label":                       true,

	"Settings|testID=settings-phone|input-label":         true,
	"Settings|testID=settings-save|focus-ring":           true,
	"StationsSection|testID=kot-language|label":          true,
	"StationsSection|testID=station-add|focus-ring":      true,
	"TaxSection|testID=tax-mode-manual|focus-ring":       true,
	"TaxSection|testID=tax-mode-official|focus-ring":     true,
	"TaxSection|testID=tax-mode-off|focus-ring":          true,
	"TaxSection|testID=tax-save|focus-ring":              true,
	"UpdatesSettingsTab|testID=updates-check|focus-ring": true,
	"WhatsAppSection|testID=whatsapp-ack|focus-ring":     true,
	"WhatsAppSection|testID=whatsapp-enable|focus-ring":  true,
	"DataSettingsTab|testID=data-pin-open|focus-ring":    true,
}

// a11yElement names a view for the report: its testID, else its role, label,
// text and box.
func a11yElement(v uxView) string {
	if v.TestID != "" {
		return "testID=" + v.TestID
	}
	return fmt.Sprintf("role=%q label=%q text=%q box=%.0f,%.0f,%.0fx%.0f", v.Role, v.Label, v.Text, v.Frame.X, v.Frame.Y, v.Frame.W, v.Frame.H)
}

// a11yKey is the known-list key: screen, element, rule.
func a11yKey(screen, element, rule string) string {
	return screen + "|" + element + "|" + rule
}

// a11yStyle is the visible part of a view's resolved style: a focus ring
// changes at least one of these.
type a11yStyle struct {
	Background   any
	BorderWidth  any
	BorderColor  any
	Borders      any
	BorderColors any
	Outline      any
	Opacity      any
	ShadowColor  any
	ShadowOffset any
	ShadowRadius any
	CornerRadius any
	Corners      any
	Transform    any
	Effects      any
}

func a11yStyleOf(s nsgotest.ViewStyle) a11yStyle {
	return a11yStyle{
		Background: s.Background, BorderWidth: s.BorderWidth, BorderColor: s.BorderColor,
		Borders: s.Borders, BorderColors: s.BorderColors, Outline: s.Outline, Opacity: s.Opacity,
		ShadowColor: s.ShadowColor, ShadowOffset: s.ShadowOffset, ShadowRadius: s.ShadowRadius,
		CornerRadius: s.CornerRadius, Corners: s.Corners, Transform: s.Transform, Effects: s.Effects != nil,
	}
}

// a11yStops returns the focusable views of a screen in the order their
// styles are captured (baseline before any focus).
func a11yStops(views []uxView) []uxView {
	var out []uxView
	for _, v := range views {
		if v.Input || (v.Pressable && !v.LabelPress && !v.NoFocus) || v.Focusable {
			out = append(out, v)
		}
	}
	return out
}

func TestA11yGallery(t *testing.T) {
	a, h := uxGalleryHost(t)
	var failures []string
	seenKnown := map[string]bool{}
	add := func(screen, element, rule, detail string) {
		key := a11yKey(screen, element, rule)
		if a11yKnown[key] {
			seenKnown[key] = true
			return
		}
		failures = append(failures, key+" :: "+detail)
	}

	for i, name := range uxScreens {
		if i > 0 {
			if err := h.Send("screen", name); err != nil {
				t.Fatalf("send screen %s: %v", name, err)
			}
		}
		a.WaitFor("id:gallery-screen-"+name, 10*time.Second)
		a.Settle()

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
					add(name, el, "role", "pressable with no role")
				}
				if u.Label == "" {
					add(name, el, "label", "pressable with no accessible name")
				}
			}
			if u.Input && u.Label == "" {
				add(name, el, "input-label", "text field with no accessible name")
			}
		}
		for _, u := range a11yStops(flat) {
			restStyle[u.ID] = a11yStyleOf(a.Animated(fmt.Sprintf("view:%d", u.ID)))
		}

		// Tab sequence: each stop must show a focus ring (a visible style
		// change from its resting style), and each pair must follow reading
		// order. A pair where the layout scrolled between the stops is not
		// a reading-order move, so it is skipped.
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
					add(name, a11yElement(*cur), "focus-ring", "focused control has no visible style change")
				}
			} else {
				add(name, a11yElement(*cur), "focus-ring", "focused control has no resting style captured")
			}
			if prev != nil {
				if prevView, ok := byID[prev.ID]; ok {
					if uxViewOf(prevView).Frame == prevFrame {
						if tabOrderBroken(prev.Frame, cur.Frame) {
							add(name, a11yElement(*prev)+" -> "+a11yElement(*cur), "tab-order",
								fmt.Sprintf("Tab goes from (%.0f,%.0f) to (%.0f,%.0f)", prev.Frame.X, prev.Frame.Y, cur.Frame.X, cur.Frame.Y))
						}
					}
				}
			}
			prev, prevFrame = cur, cur.Frame
		}
	}
	var stale []string
	for key := range a11yKnown {
		if !seenKnown[key] {
			stale = append(stale, key)
		}
	}
	sort.Strings(stale)
	for _, key := range stale {
		t.Errorf("fixed: remove it from a11yKnown and docs/ux/a11y.md: %s", key)
	}
	for _, f := range failures {
		t.Logf("A11Y_FAILURE %s", f)
	}
	if len(failures) > 0 {
		t.Errorf("%d accessibility failures not in docs/ux/a11y.md known list", len(failures))
	}
}

// a11yCropDiff counts pixels that differ between two crops of img at rect.
func a11yCropDiff(a, b image.Image, x0, y0, x1, y1 int) int {
	n := 0
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			r1, g1, b1, _ := a.At(x, y).RGBA()
			r2, g2, b2, _ := b.At(x, y).RGBA()
			dr := int(r1>>8) - int(r2>>8)
			dg := int(g1>>8) - int(g2>>8)
			db := int(b1>>8) - int(b2>>8)
			if dr < 0 {
				dr = -dr
			}
			if dg < 0 {
				dg = -dg
			}
			if db < 0 {
				db = -db
			}
			if dr > 8 || dg > 8 || db > 8 {
				n++
			}
		}
	}
	return n
}

// TestA11yFocusRingPixels compares a screenshot crop around each focused
// control, from the keyboard Tab order, before and after focus on a target.
// Stops that scroll between the resting capture and the focused capture are
// checked by the style rule in TestA11yGallery only. Headless runs skip it:
// headless nsgotest has no pixels.
func TestA11yFocusRingPixels(t *testing.T) {
	if nsgotest.Target() == "" {
		t.Skip("focus-ring pixel comparison needs a rendered target: go tool nsgo test -target linux -run TestA11yFocusRingPixels")
	}
	a, h := uxGalleryHost(t)
	var failures []string
	add := func(screen, element, detail string) {
		key := a11yKey(screen, element, "focus-ring")
		if a11yKnown[key] {
			return
		}
		failures = append(failures, key+" :: "+detail)
	}
	checked, skipped := 0, 0
	for i, name := range uxScreens {
		if i > 0 {
			if err := h.Send("screen", name); err != nil {
				t.Fatalf("send screen %s: %v", name, err)
			}
		}
		a.WaitFor("id:gallery-screen-"+name, 10*time.Second)
		a.Settle()
		base := a.Capture()
		vw := float64(base.Bounds().Dx())
		vh := float64(base.Bounds().Dy())
		scaleX, scaleY := vw/1280, vh/800
		restFrames := map[uint32]uxFrame{}
		for _, v := range uxAllViews(a) {
			u := uxViewOf(v)
			restFrames[u.ID] = u.Frame
		}
		seen := map[uint32]bool{}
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
			rest, ok := restFrames[cur.ID]
			if !ok || rest != cur.Frame {
				skipped++
				continue
			}
			shot := a.Capture()
			x0 := int(math.Floor((cur.Frame.X - 4) * scaleX))
			y0 := int(math.Floor((cur.Frame.Y - 4) * scaleY))
			x1 := int(math.Ceil((cur.Frame.X + cur.Frame.W + 4) * scaleX))
			y1 := int(math.Ceil((cur.Frame.Y + cur.Frame.H + 4) * scaleY))
			if x0 < 0 {
				x0 = 0
			}
			if y0 < 0 {
				y0 = 0
			}
			if x1 > shot.Bounds().Dx() {
				x1 = shot.Bounds().Dx()
			}
			if y1 > shot.Bounds().Dy() {
				y1 = shot.Bounds().Dy()
			}
			checked++
			if x1 <= x0 || y1 <= y0 {
				add(name, a11yElement(*cur), "control box is outside the captured window")
				continue
			}
			if a11yCropDiff(base, shot, x0, y0, x1, y1) == 0 {
				add(name, a11yElement(*cur), fmt.Sprintf("focused crop at %.0f,%.0f %.0fx%.0f is pixel-identical to resting", cur.Frame.X, cur.Frame.Y, cur.Frame.W, cur.Frame.H))
			}
		}
	}
	t.Logf("focus-ring pixel crops checked=%d skipped-scrolled=%d", checked, skipped)
	for _, f := range failures {
		t.Logf("A11Y_PIXEL_FAILURE %s", f)
	}
	if len(failures) > 0 {
		t.Errorf("%d focus-ring pixel failures not in docs/ux/a11y.md known list", len(failures))
	}
}

// tabOrderBroken says whether Tab from prev to cur leaves reading order: up in
// the same column, or left in the same row. Up to the top of the next column,
// which starts right of prev, is reading order (a sidebar, then its content).
func tabOrderBroken(prev, cur uxFrame) bool {
	if cur.Y < prev.Y-8 {
		return cur.X < prev.X+prev.W
	}
	return math.Abs(cur.Y-prev.Y) <= 8 && cur.X < prev.X-0.5
}
