package main

// Audit gaps fixed in slice C1-b (docs/ux/audit.md): G19 Tables status
// control (named, 44 px, one status display) and G12/G13 Dashboard (page
// title, labelled chart scale, level bottom cards).

import (
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
)

func c1bViews(t *testing.T, screen string, dense bool) []uxView {
	t.Helper()
	a, h := uxGalleryHost(t)
	state := "base"
	if dense {
		state = "dense"
		if err := seedGallery("dense"); err != nil {
			t.Fatalf("seed dense: %v", err)
		}
	}
	a.SetEnvironment(core.Environment{Locale: "en-US", FontScale: 1, PixelRatio: 2, OS: core.OSLinux, Idiom: core.IdiomDesktop})
	a.Resize(core.Points(1366), core.Points(768))
	if err := h.Send("screen", map[string]any{"name": screen, "state": state, "scale": 100, "rev": 1}); err != nil {
		t.Fatalf("send screen %s: %v", screen, err)
	}
	a.WaitFor("id:gallery-screen-"+screen, 10*time.Second)
	a.Settle()
	views := uxAllViews(a)
	out := make([]uxView, 0, len(views))
	for _, v := range views {
		out = append(out, uxViewOf(v))
	}
	return out
}

func viewsByTestID(views []uxView) map[string]uxView {
	m := map[string]uxView{}
	for _, v := range views {
		if v.TestID != "" {
			m[v.TestID] = v
		}
	}
	return m
}

func TestTablesStatusControlIsNamedAndTall(t *testing.T) {
	views := c1bViews(t, "Tables", false)
	st, ok := viewsByTestID(views)["table-status-tbl-1c27b5d3"]
	if !ok {
		t.Fatal("Tables has no table-status-tbl-1c27b5d3 control")
	}
	if strings.TrimSpace(st.Label) == "" {
		t.Error("Tables status control has no accessible name")
	}
	if st.Frame.H < 44-0.5 {
		t.Errorf("Tables status control is %.0f px high, want at least 44", st.Frame.H)
	}
	pills := 0
	for _, v := range views {
		if v.Role == "button" && (v.Label == "Available" || v.Label == "Occupied") {
			pills++
		}
	}
	if pills > 0 {
		t.Errorf("Tables still shows %d separate status pill(s) beside the status control", pills)
	}
}

func TestDashboardTitleChartScaleAndLevelCards(t *testing.T) {
	views := c1bViews(t, "Dashboard", true)
	headers := 0
	titleOK := false
	for _, v := range views {
		if v.Role == "header" {
			headers++
			if strings.TrimSpace(v.Text) == "Dashboard" || strings.TrimSpace(v.Label) == "Dashboard" {
				titleOK = true
			}
		}
	}
	if headers != 1 || !titleOK {
		t.Errorf("Dashboard page title: got %d header(s), named Dashboard=%v", headers, titleOK)
	}
	byID := viewsByTestID(views)
	maxTick, ok := byID["dash-hour-max"]
	if !ok || strings.TrimSpace(maxTick.Text) == "" {
		t.Error("Dashboard sales chart has no labelled maximum scale tick (dash-hour-max)")
	}
	zeroTick, ok := byID["dash-hour-zero"]
	if !ok || strings.TrimSpace(zeroTick.Text) == "" {
		t.Error("Dashboard sales chart has no labelled zero scale tick (dash-hour-zero)")
	}
	pay, okPay := byID["dash-payments-card"]
	top, okTop := byID["dash-top-card"]
	if !okPay || !okTop {
		t.Fatal("Dashboard bottom cards need testIDs dash-payments-card and dash-top-card")
	}
	payBottom := pay.Frame.Y + pay.Frame.H
	topBottom := top.Frame.Y + top.Frame.H
	if d := payBottom - topBottom; d < -1 || d > 1 {
		t.Errorf("Dashboard bottom cards end at different heights: Payments %.0f, Top products %.0f", payBottom, topBottom)
	}
}
