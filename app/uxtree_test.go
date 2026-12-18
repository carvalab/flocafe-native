package main

// Generic view-tree walk of every gallery screen, shared by the UX gates
// (a11y audit, layout probe). It mounts zz-gallery.tsx headless over the
// app's embedded TSX, exactly as app/zz-gallery.test.tsx opens it, and
// returns the shown views with the accessibility props the platform gets.

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo-tsx/pkg/compiler"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// uxScreens is the gallery's screen list (app/zz-gallery.test.tsx).
var uxScreens = []string{
	"AccountSettingsTab",
	"AppearanceSettingsTab",
	"Cash",
	"CountersSettingsTab",
	"Customers",
	"Dashboard",
	"DataSettingsTab",
	"DiscountsSettingsTab",
	"Expenses",
	"Inventory",
	"KitchenCore",
	"Kitchen",
	"Login",
	"LoyaltySettingsTab",
	"MobileAccessSettingsTab",
	"OrderFlowSettingsTab",
	"Orders",
	"PaymentMethodsSection",
	"PosCartLine",
	"PosCustomerPicker",
	"PosDiscountFields",
	"PosDiscountSheet",
	"PosPaid",
	"PosTablePicker",
	"Pos",
	"PosWorkflowSettingsTab",
	"PrivacySettingsTab",
	"ProductOptionsSheet",
	"Products",
	"QrMenuSettingsTab",
	"RecipeSection",
	"Role",
	"ServerAppSettingsTab",
	"Settings",
	"Split",
	"Staff",
	"StationsSection",
	"Tables",
	"TaxSection",
	"UpdatesSettingsTab",
	"Waiter",
	"WhatsAppSection",
}

// uxRoleNames matches driver.RoleName in nsgo v0.7.0 (internal/driver/rolenames.go).
var uxRoleNames = map[core.Role]string{
	core.RoleButton: "button", core.RoleLink: "link", core.RoleHeader: "header", core.RoleImage: "image",
	core.RoleCheckbox: "checkbox", core.RoleSwitch: "switch", core.RoleRadio: "radio", core.RoleTab: "tab",
	core.RoleText: "text", core.RoleTextField: "textbox", core.RoleAdjustable: "adjustable",
	core.RoleProgressBar: "progressbar", core.RoleRadioGroup: "radiogroup", core.RoleTabList: "tablist",
	core.RoleMenu: "menu", core.RoleMenuItem: "menuitem", core.RoleDialog: "dialog", core.RoleAlertDialog: "alertdialog",
	core.RoleAlert: "alert", core.RoleTable: "table", core.RoleGrid: "grid", core.RoleRowGroup: "rowgroup",
	core.RoleRow: "row", core.RoleColumnHeader: "columnheader", core.RoleCell: "cell", core.RoleListbox: "listbox",
	core.RoleOption: "option", core.RoleGroup: "group", core.RoleRegion: "region", core.RoleNavigation: "navigation",
	core.RoleTree: "tree", core.RoleTreeItem: "treeitem", core.RoleToolbar: "toolbar",
	core.RoleMenuItemCheckbox: "menuitemcheckbox", core.RoleMenuItemRadio: "menuitemradio",
	core.RoleSpinButton: "spinbutton", core.RoleCombobox: "combobox", core.RoleStatus: "status",
	core.RoleSearchField: "searchbox", core.RoleTreeGrid: "treegrid", core.RoleRowHeader: "rowheader",
}

// uxFrame is a view's box in surface points.
type uxFrame struct {
	X, Y, W, H float64
}

// uxView is one shown view as the platform's accessibility tree and layout
// see it. Label is the resolved name nsgo sends (core/accessibility.go
// sentPropsWith: a view with AccessibleYes and no label of its own reads
// the text inside it; a plain view with role and text children keeps an
// empty Label).
type uxView struct {
	ID         uint32
	Role       string
	Label      string
	TestID     string
	Frame      uxFrame
	Focused    bool
	Disabled   bool
	Pressable  bool
	Focusable  bool
	NoFocus    bool
	LabelPress bool
	Accessible bool
	Input      bool
	Text       string
}

// uxScreen is one gallery screen's flat view list in tree order.
type uxScreen struct {
	Name  string
	Views []uxView
}

// uxGalleryHost mounts zz-gallery.tsx at 1280x800 on the Linux desktop
// environment the app runs in. Send "screen" with a name from uxScreens to
// switch screens.
func uxGalleryHost(t *testing.T) (*nsgotest.App, *core.Host) {
	t.Helper()
	// Every gallery app gets its own DB copy, so no app of it holds the shared DB.
	if err := seedGallery("base"); err != nil {
		t.Fatalf("gallery DB copy: %v", err)
	}
	t.Cleanup(func() { _ = seedGallery("shared") })
	h := core.NewHost()
	if err := h.SetParams(map[string]any{"screen": uxScreens[0]}); err != nil {
		t.Fatalf("host params: %v", err)
	}
	env := core.Environment{Locale: "en-US", FontScale: 1, PixelRatio: 2, OS: core.OSLinux, Idiom: core.IdiomDesktop}
	a := nsgotest.Start(t, compiler.App(src, "zz-gallery.tsx"),
		nsgotest.Host(h), nsgotest.Size(1280, 800), nsgotest.Environment(env))
	return a, h
}

// uxAllViews returns every shown view: unselected views first, then
// selected views, each part in layer order (the topmost modal's views
// first, then tree order). state:unselected and state:selected partition
// every view (nsgotest/selector.go matchesState), so together they walk
// what shows.
func uxAllViews(a *nsgotest.App) []*nsgotest.View {
	return append(a.Query("state:unselected"), a.Query("state:selected")...)
}

// EventPress is bit 1 and EventPressDown bit 2 of View.Events in nsgo
// v0.7.0 (internal/driver/events.go, iota+1 from 1); nsgotest's pressable
// check is those two bits (nsgotest/steps.go).
const uxPressMask = uint64(1<<1 | 1<<2)

// uxViewOf copies a view's props for the gates.
func uxViewOf(v *nsgotest.View) uxView {
	b := v.Bounds()
	return uxView{
		ID:         uint32(v.ID),
		Role:       uxRoleNames[v.Props.Role],
		Label:      v.Props.Label,
		TestID:     v.Props.TestID,
		Frame:      uxFrame{X: float64(b.Origin.X), Y: float64(b.Origin.Y), W: float64(b.Size.Width), H: float64(b.Size.Height)},
		Focused:    v.Focused,
		Disabled:   v.Props.Disabled,
		Pressable:  uint64(v.Events)&uxPressMask != 0,
		Focusable:  v.Props.Focusable,
		NoFocus:    v.Props.NoFocus,
		LabelPress: v.Props.LabelPress,
		Accessible: v.Props.Accessible == core.AccessibleYes,
		Input:      v.Kind == nsgotest.KindInput,
		Text:       v.Text,
	}
}

// uxWalkGallery mounts the gallery once and returns every screen's views.
func uxWalkGallery(t *testing.T) []uxScreen {
	t.Helper()
	a, h := uxGalleryHost(t)
	out := make([]uxScreen, 0, len(uxScreens))
	for i, name := range uxScreens {
		if i > 0 {
			if err := h.Send("screen", name); err != nil {
				t.Fatalf("send screen %s: %v", name, err)
			}
		}
		a.WaitFor("id:gallery-screen-"+name, 10*time.Second)
		a.Settle()
		views := uxAllViews(a)
		screen := uxScreen{Name: name, Views: make([]uxView, 0, len(views))}
		for _, v := range views {
			screen.Views = append(screen.Views, uxViewOf(v))
		}
		out = append(out, screen)
	}
	return out
}
