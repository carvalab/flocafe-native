package main

// The gallery renders each settings tab inside Settings, beside its section
// list, as the real app does (docs/ux/cold-contributor-1.md item 1).

import (
	"testing"
	"time"
)

func TestGallerySettingsTabsInSettingsFrame(t *testing.T) {
	a, h := uxGalleryHost(t)
	tabs := []struct {
		screen  string
		section string
		content string
	}{
		{"AccountSettingsTab", "account", "account-section"},
		{"AppearanceSettingsTab", "appearance", "appearance-section"},
		{"CountersSettingsTab", "counters", "counters-section"},
		{"DataSettingsTab", "data", "data-section"},
		{"DiscountsSettingsTab", "discounts", "discounts-section"},
		{"LoyaltySettingsTab", "loyalty", "loyalty-section"},
		{"MobileAccessSettingsTab", "mobile-access", "mobile-access-section"},
		{"OrderFlowSettingsTab", "orderflow", "orderflow-section"},
		{"PosWorkflowSettingsTab", "pos-workflow", "pos-workflow-section"},
		{"PrivacySettingsTab", "privacy", "privacy-section"},
		{"QrMenuSettingsTab", "qr-menu", "qr-menu-section"},
		{"ServerAppSettingsTab", "server-app", "server-app-section"},
		{"UpdatesSettingsTab", "updates", "updates-section"},
	}
	for _, tab := range tabs {
		if err := h.Send("screen", tab.screen); err != nil {
			t.Fatalf("send screen %s: %v", tab.screen, err)
		}
		a.WaitFor("id:gallery-screen-"+tab.screen, 10*time.Second)
		a.Settle()
		found := map[string]bool{}
		for _, v := range uxAllViews(a) {
			if v.Props.TestID != "" {
				found[v.Props.TestID] = true
			}
		}
		if !found["settings-nav"] || !found["settings-content"] {
			t.Errorf("%s: gallery does not render it inside Settings (no settings-nav/settings-content)", tab.screen)
		}
		if !found[tab.content] {
			t.Errorf("%s: gallery does not select the %q section (no %s)", tab.screen, tab.section, tab.content)
		}
	}
}
