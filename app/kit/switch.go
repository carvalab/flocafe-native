// Package kit holds the Go seam for a kit control TSX cannot adjust.
package kit

import (
	"github.com/nsgo-dev/nsgo-tsx/pkg/tsx"
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"
)

func init() {
	tsx.Register("app/kit", map[string]core.Node{"Switch": Switch{}}, tsx.Event("OnChange", "checked"))
}

// Switch is nsgo ui's Switch (nsgo ui/switch.go) with the kit's 44 px tap
// target and keyboard focus ring. ui.Switch's drawn node takes no style from
// TSX, and its hit area is 56x36 (Margin -8, Padding 8 around the 40x20
// capsule, ui/switch.go:47). On Apple platforms ui.Switch renders
// core.SystemSwitch instead, which keeps the system's own switch and ring.
type Switch struct {
	Ref       *core.Ref
	Checked   func() bool
	OnChange  func(bool)
	Disabled  func() bool
	Label     string
	LabelFunc func() string
	TestID    string
	Invalid   func() bool
}

// Render implements core.Node.
func (s Switch) Render(cx *core.Scope) core.Node {
	n := ui.Switch{Ref: s.Ref, Checked: s.Checked, OnChange: s.OnChange, Disabled: s.Disabled,
		Label: s.Label, LabelFunc: s.LabelFunc, TestID: s.TestID, Invalid: s.Invalid}.Render(cx)
	drawn, ok := n.(base.Switch)
	if !ok {
		return n
	}
	drawn.Style.MinHeight = core.Pt(44)
	drawn.Style.Width = core.Pt(56)
	drawn.Style.AlignItems = core.AlignCenter
	drawn.Style.JustifyContent = core.JustifyCenter
	drawn.StyleFunc = func() core.Style {
		ring := ui.FocusRing(cx, 2)
		return core.Style{Focus: ring, FocusVisible: ring}
	}
	return drawn
}
