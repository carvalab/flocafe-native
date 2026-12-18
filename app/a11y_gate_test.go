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
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/nsgotest"
)

// a11yKnown lists every accepted failure as "screen|element|rule". Each
// entry is recorded in docs/ux/a11y.md. A failure not listed here fails the
// gate.
var a11yKnown = map[string]bool{
	"AppearanceSettingsTab|testID=appearance-category-sort|label":            true,
	"AppearanceSettingsTab|testID=appearance-item-sort|label":                true,
	"AppearanceSettingsTab|testID=appearance-layout-cards|focus-ring":        true,
	"AppearanceSettingsTab|testID=appearance-layout-split|focus-ring":        true,
	"AppearanceSettingsTab|testID=appearance-theme-dark|focus-ring":          true,
	"AppearanceSettingsTab|testID=appearance-theme-light|focus-ring":         true,
	"AppearanceSettingsTab|testID=appearance-theme-system|focus-ring":        true,
	"Cash|testID=cash-opening-float|input-label":                             true,
	"Cash|testID=cash-open|focus-ring":                                       true,
	"CountersSettingsTab|testID=counters-enabled|focus-ring":                 true,
	"Customers|testID=customer-row-cust-demo-1|focus-ring":                   true,
	"Customers|testID=customer-row-cust-demo-2|focus-ring":                   true,
	"Customers|testID=customer-row-cust-demo-3|focus-ring":                   true,
	"Customers|testID=customers-new|focus-ring":                              true,
	"Customers|testID=customers-search|input-label":                          true,
	"Dashboard|testID=dash-range-30d|focus-ring":                             true,
	"Dashboard|testID=dash-range-7d|focus-ring":                              true,
	"Dashboard|testID=dash-range-today|focus-ring":                           true,
	"DataSettingsTab|testID=data-create-backup|focus-ring":                   true,
	"DataSettingsTab|testID=data-export|focus-ring":                          true,
	"DataSettingsTab|testID=data-local-backup-now|focus-ring":                true,
	"DataSettingsTab|testID=data-local-toggle|focus-ring":                    true,
	"DiscountsSettingsTab|testID=discounts-approval|focus-ring":              true,
	"DiscountsSettingsTab|testID=discounts-max-pct|input-label":              true,
	"DiscountsSettingsTab|testID=discounts-mode|label":                       true,
	"DiscountsSettingsTab|testID=discounts-save|focus-ring":                  true,
	"Expenses|testID=expenses-add|focus-ring":                                true,
	"Expenses|testID=expenses-apply|focus-ring":                              true,
	"Expenses|testID=expenses-categories|focus-ring":                         true,
	"Expenses|testID=expenses-category-filter|label":                         true,
	"Expenses|testID=expenses-from|input-label":                              true,
	"Expenses|testID=expenses-range-month|focus-ring":                        true,
	"Expenses|testID=expenses-range-today|focus-ring":                        true,
	"Expenses|testID=expenses-range-week|focus-ring":                         true,
	"Expenses|testID=expenses-status-filter|label":                           true,
	"Expenses|testID=expenses-to|input-label":                                true,
	"Inventory|testID=inventory-add|focus-ring":                              true,
	"Inventory|testID=inventory-advanced|focus-ring":                         true,
	"KitchenCore|testID=item-prepare-2|focus-ring":                           true,
	"KitchenCore|testID=item-prepare-2|label":                                true,
	"KitchenCore|testID=item-ready-2|focus-ring":                             true,
	"KitchenCore|testID=item-ready-2|label":                                  true,
	"KitchenCore|testID=kitchen-sign-out|focus-ring":                         true,
	"KitchenCore|testID=kitchen-sign-out|label":                              true,
	"KitchenCore|testID=kitchen-station-st-demo-kitchen|focus-ring":          true,
	"KitchenCore|testID=kitchen-station-st-demo-kitchen|label":               true,
	"Kitchen|testID=item-prepare-2|focus-ring":                               true,
	"Kitchen|testID=item-prepare-2|label":                                    true,
	"Kitchen|testID=item-ready-2|focus-ring":                                 true,
	"Kitchen|testID=item-ready-2|label":                                      true,
	"Kitchen|testID=kitchen-sign-out|focus-ring":                             true,
	"Kitchen|testID=kitchen-sign-out|label":                                  true,
	"Kitchen|testID=kitchen-station-st-demo-kitchen|focus-ring":              true,
	"Kitchen|testID=kitchen-station-st-demo-kitchen|label":                   true,
	"Login|testID=pin-user-f6b9ae83-0e5e-49aa-acf9-d867be72185f|focus-ring":  true,
	"Login|testID=pin-user-user-demo-server|focus-ring":                      true,
	"LoyaltySettingsTab|testID=loyalty-apply|focus-ring":                     true,
	"LoyaltySettingsTab|testID=loyalty-enabled|focus-ring":                   true,
	"LoyaltySettingsTab|testID=loyalty-percent|input-label":                  true,
	"LoyaltySettingsTab|testID=loyalty-save|focus-ring":                      true,
	"MobileAccessSettingsTab|testID=mobile-cloud-register|focus-ring":        true,
	"OrderFlowSettingsTab|testID=orderflow-advanced|focus-ring":              true,
	"OrderFlowSettingsTab|testID=orderflow-order-prefix|input-label":         true,
	"OrderFlowSettingsTab|testID=orderflow-reset-daily|focus-ring":           true,
	"OrderFlowSettingsTab|testID=orderflow-save|focus-ring":                  true,
	"Orders|testID=orders-range-30d|focus-ring":                              true,
	"Orders|testID=orders-range-7d|focus-ring":                               true,
	"Orders|testID=orders-range-today|focus-ring":                            true,
	"Orders|testID=orders-search|input-label":                                true,
	"Orders|testID=orders-status|label":                                      true,
	"Orders|testID=orders-table|label":                                       true,
	"PaymentMethodsSection|testID=payment-add|focus-ring":                    true,
	"PaymentMethodsSection|testID=payment-new-name|input-label":              true,
	"PaymentMethodsSection|testID=split-checks-toggle|focus-ring":            true,
	"PosCartLine|testID=minus-i1|focus-ring":                                 true,
	"PosCartLine|testID=plus-i1|focus-ring":                                  true,
	"PosCustomerPicker|testID=pos-customer-cust-demo-1|focus-ring":           true,
	"PosCustomerPicker|testID=pos-customer-search|input-label":               true,
	"PosDiscountFields|testID=pos-discount-amt|focus-ring":                   true,
	"PosDiscountFields|testID=pos-discount-details|focus-ring":               true,
	"PosDiscountFields|testID=pos-discount-pct|focus-ring":                   true,
	"PosDiscountFields|testID=pos-discount-value|input-label":                true,
	"PosDiscountSheet|role=\"\" label=\"\" text=\"\" box=0,0,1280x800|label": true,
	"PosDiscountSheet|role=\"\" label=\"\" text=\"\" box=0,0,1280x800|role":  true,
	"PosDiscountSheet|testID=pos-discount-close|focus-ring":                  true,
	"PosDiscountSheet|testID=pos-discount-pin|input-label":                   true,
	"PosDiscountSheet|testID=pos-discount-reason|input-label":                true,
	"PosPaid|testID=new-order|focus-ring":                                    true,
	"PosTablePicker|testID=table-1|focus-ring":                               true,
	"PosTablePicker|testID=table-2|focus-ring":                               true,
	"PosWorkflowSettingsTab|testID=pos-auto-lock|label":                      true,
	"PosWorkflowSettingsTab|testID=pos-refund-manager|focus-ring":            true,
	"PosWorkflowSettingsTab|testID=pos-refund-window|label":                  true,
	"PosWorkflowSettingsTab|testID=pos-scheduled-orders|focus-ring":          true,
	"Pos|testID=table-1|focus-ring":                                          true,
	"PrivacySettingsTab|testID=privacy-diagnostics|focus-ring":               true,
	"PrivacySettingsTab|testID=privacy-level-anonymous|focus-ring":           true,
	"PrivacySettingsTab|testID=privacy-level-full|focus-ring":                true,
	"PrivacySettingsTab|testID=privacy-level-off|focus-ring":                 true,
	"ProductOptionsSheet|testID=option-addon-addon-demo-oat|focus-ring":      true,
	"ProductOptionsSheet|testID=option-variant-var-demo-large|focus-ring":    true,
	"ProductOptionsSheet|testID=options-add|focus-ring":                      true,
	"ProductOptionsSheet|testID=options-close|focus-ring":                    true,
	"Products|testID=category-new -> testID=product-new|tab-order":           true,
	"Products|testID=category-new|focus-ring":                                true,
	"Products|testID=category-row-all|focus-ring":                            true,
	"Products|testID=category-row-cat-demo-beverages|focus-ring":             true,
	"Products|testID=category-row-cat-demo-desserts|focus-ring":              true,
	"Products|testID=category-row-cat-demo-main|focus-ring":                  true,
	"Products|testID=category-row-cat-demo-starters|focus-ring":              true,
	"Products|testID=product-new|focus-ring":                                 true,
	"Products|testID=product-row-prod-demo-butter-chicken|focus-ring":        true,
	"Products|testID=product-row-prod-demo-cappuccino|focus-ring":            true,
	"Products|testID=product-row-prod-demo-chicken-wings|focus-ring":         true,
	"Products|testID=product-row-prod-demo-cola|focus-ring":                  true,
	"Products|testID=product-row-prod-demo-dal-makhani|focus-ring":           true,
	"Products|testID=product-row-prod-demo-gulab-jamun|focus-ring":           true,
	"Products|testID=product-row-prod-demo-jeera-rice|focus-ring":            true,
	"Products|testID=product-row-prod-demo-lemon-soda|focus-ring":            true,
	"Products|testID=product-row-prod-demo-paneer-tikka|focus-ring":          true,
	"QrMenuSettingsTab|testID=qr-menu-download|focus-ring":                   true,
	"QrMenuSettingsTab|testID=qr-menu-print|focus-ring":                      true,
	"QrMenuSettingsTab|testID=qr-menu-publish|focus-ring":                    true,
	"RecipeSection|testID=recipe-add|focus-ring":                             true,
	"RecipeSection|testID=recipe-quantity-r0|input-label":                    true,
	"RecipeSection|testID=recipe-remove-r0|focus-ring":                       true,
	"RecipeSection|testID=recipe-save|focus-ring":                            true,
	"RecipeSection|testID=recipe-supply-r0|label":                            true,
	"RecipeSection|testID=recipe-unit-r0|label":                              true,
	"Role|testID=role-pick-kitchen|focus-ring":                               true,
	"Role|testID=role-pick-kitchen|label":                                    true,
	"Role|testID=role-pick-pos|focus-ring":                                   true,
	"Role|testID=role-pick-pos|label":                                        true,
	"Role|testID=role-pick-waiter|focus-ring":                                true,
	"Role|testID=role-pick-waiter|label":                                     true,
	"ServerAppSettingsTab|testID=server-app-bill-printing|focus-ring":        true,
	"ServerAppSettingsTab|testID=server-app-enabled|focus-ring":              true,
	"ServerAppSettingsTab|testID=server-app-refresh|focus-ring":              true,
	"Settings|testID=settings-address|input-label":                           true,
	"Settings|testID=settings-currency|input-label":                          true,
	"Settings|testID=settings-name|input-label":                              true,
	"Settings|testID=settings-nav-account|focus-ring":                        true,
	"Settings|testID=settings-nav-appearance|focus-ring":                     true,
	"Settings|testID=settings-nav-business|focus-ring":                       true,
	"Settings|testID=settings-nav-counters|focus-ring":                       true,
	"Settings|testID=settings-nav-data|focus-ring":                           true,
	"Settings|testID=settings-nav-discounts|focus-ring":                      true,
	"Settings|testID=settings-nav-kitchen|focus-ring":                        true,
	"Settings|testID=settings-nav-loyalty|focus-ring":                        true,
	"Settings|testID=settings-nav-mobile-access|focus-ring":                  true,
	"Settings|testID=settings-nav-orderflow|focus-ring":                      true,
	"Settings|testID=settings-nav-payment|focus-ring":                        true,
	"Settings|testID=settings-nav-pos-workflow|focus-ring":                   true,
	"Settings|testID=settings-nav-printer|focus-ring":                        true,
	"Settings|testID=settings-nav-privacy|focus-ring":                        true,
	"Settings|testID=settings-nav-qr-menu|focus-ring":                        true,
	"Settings|testID=settings-nav-server-app|focus-ring":                     true,
	"Settings|testID=settings-nav-stations|focus-ring":                       true,
	"Settings|testID=settings-nav-tax|focus-ring":                            true,
	"Settings|testID=settings-nav-updates -> testID=settings-save|tab-order": true,
	"Settings|testID=settings-nav-updates|focus-ring":                        true,
	"Settings|testID=settings-nav-whatsapp|focus-ring":                       true,
	"Settings|testID=settings-phone|input-label":                             true,
	"Settings|testID=settings-save|focus-ring":                               true,
	"Split|testID=split-back|focus-ring":                                     true,
	"Split|testID=split-count-minus|focus-ring":                              true,
	"Split|testID=split-count-plus|focus-ring":                               true,
	"Split|testID=split-method-card|focus-ring":                              true,
	"Split|testID=split-method-cash|focus-ring":                              true,
	"Split|testID=split-mode-equal|focus-ring":                               true,
	"Split|testID=split-mode-equal|label":                                    true,
	"Split|testID=split-more|focus-ring":                                     true,
	"Split|testID=split-more|label":                                          true,
	"Staff|testID=staff-new|focus-ring":                                      true,
	"Staff|testID=staff-roles|focus-ring":                                    true,
	"Staff|testID=staff-row-f6b9ae83-0e5e-49aa-acf9-d867be72185f|focus-ring": true,
	"Staff|testID=staff-row-user-demo-cashier|focus-ring":                    true,
	"Staff|testID=staff-row-user-demo-chef|focus-ring":                       true,
	"Staff|testID=staff-row-user-demo-manager|focus-ring":                    true,
	"Staff|testID=staff-row-user-demo-server|focus-ring":                     true,
	"Staff|testID=staff-search|input-label":                                  true,
	"StationsSection|testID=kot-language|label":                              true,
	"StationsSection|testID=station-add|focus-ring":                          true,
	"Tables|testID=table-archive-tbl-1c27b5d3|focus-ring":                    true,
	"Tables|testID=table-edit-tbl-1c27b5d3|focus-ring":                       true,
	"Tables|testID=table-open-tbl-1c27b5d3|focus-ring":                       true,
	"Tables|testID=table-status-tbl-1c27b5d3|label":                          true,
	"Tables|testID=tables-add|focus-ring":                                    true,
	"Tables|testID=tables-floor-all|focus-ring":                              true,
	"Tables|testID=tables-floor-unassigned|focus-ring":                       true,
	"Tables|testID=tables-view-floor|focus-ring":                             true,
	"Tables|testID=tables-view-list|focus-ring":                              true,
	"TaxSection|testID=tax-advanced|focus-ring":                              true,
	"TaxSection|testID=tax-mode-manual|focus-ring":                           true,
	"TaxSection|testID=tax-mode-official|focus-ring":                         true,
	"TaxSection|testID=tax-mode-off|focus-ring":                              true,
	"TaxSection|testID=tax-save|focus-ring":                                  true,
	"UpdatesSettingsTab|testID=updates-auto-check|focus-ring":                true,
	"UpdatesSettingsTab|testID=updates-beta|focus-ring":                      true,
	"UpdatesSettingsTab|testID=updates-check|focus-ring":                     true,
	"Waiter|testID=waiter-category-all|focus-ring":                           true,
	"Waiter|testID=waiter-category-cat-demo-beverages|focus-ring":            true,
	"Waiter|testID=waiter-category-cat-demo-desserts|focus-ring":             true,
	"Waiter|testID=waiter-category-cat-demo-main|focus-ring":                 true,
	"Waiter|testID=waiter-category-cat-demo-starters|focus-ring":             true,
	"Waiter|testID=waiter-product-prod-demo-butter-chicken|focus-ring":       true,
	"Waiter|testID=waiter-product-prod-demo-cappuccino|focus-ring":           true,
	"Waiter|testID=waiter-product-prod-demo-chicken-wings|focus-ring":        true,
	"Waiter|testID=waiter-product-prod-demo-cola|focus-ring":                 true,
	"Waiter|testID=waiter-product-prod-demo-dal-makhani|focus-ring":          true,
	"Waiter|testID=waiter-product-prod-demo-gulab-jamun|focus-ring":          true,
	"Waiter|testID=waiter-product-prod-demo-jeera-rice|focus-ring":           true,
	"Waiter|testID=waiter-product-prod-demo-lemon-soda|focus-ring":           true,
	"Waiter|testID=waiter-product-prod-demo-paneer-tikka|focus-ring":         true,
	"Waiter|testID=waiter-search|input-label":                                true,
	"Waiter|testID=waiter-send|focus-ring":                                   true,
	"Waiter|testID=waiter-sign-out|focus-ring":                               true,
	"Waiter|testID=waiter-table-1|focus-ring":                                true,
	"WhatsAppSection|testID=whatsapp-ack|focus-ring":                         true,
	"WhatsAppSection|testID=whatsapp-enable|focus-ring":                      true,
	"DataSettingsTab|testID=data-pin-open|focus-ring":                        true,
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
	add := func(screen, element, rule, detail string) {
		key := a11yKey(screen, element, rule)
		if a11yKnown[key] {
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
						rule := ""
						if cur.Frame.Y < prev.Frame.Y-8 {
							rule = "tab-order"
						} else if math.Abs(cur.Frame.Y-prev.Frame.Y) <= 8 && cur.Frame.X < prev.Frame.X-0.5 {
							rule = "tab-order"
						}
						if rule != "" {
							add(name, a11yElement(*prev)+" -> "+a11yElement(*cur), rule,
								fmt.Sprintf("Tab goes from (%.0f,%.0f) to (%.0f,%.0f)", prev.Frame.X, prev.Frame.Y, cur.Frame.X, cur.Frame.Y))
						}
					}
				}
			}
			prev, prevFrame = cur, cur.Frame
		}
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
