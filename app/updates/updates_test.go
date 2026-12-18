package updates

import (
	"testing"

	"app/internal/testdb"
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"github.com/nsgo-dev/nsgo/updater"
)

const ownerID = "f6b9ae83-0e5e-49aa-acf9-d867be72185f"

func TestUpdatesSettingsRoundTrip(t *testing.T) {
	testdb.Copy(t)
	got, err := Get()
	if err != nil {
		t.Fatal(err)
	}
	if !got.AutoCheck || got.BetaChannel {
		t.Fatalf("defaults = %+v", got)
	}
	saved, err := SaveAs(ownerID, Updates{AutoCheck: false, BetaChannel: true})
	if err != nil {
		t.Fatal(err)
	}
	if saved.AutoCheck || !saved.BetaChannel {
		t.Fatalf("saved = %+v", saved)
	}
	read, err := Get()
	if err != nil {
		t.Fatal(err)
	}
	if read != saved {
		t.Fatalf("read = %+v want %+v", read, saved)
	}
	if _, err := SaveAs("cashier-test", Updates{AutoCheck: true}); err == nil {
		t.Fatal("non-manager must not change update settings")
	}
	if rc := ResolveChannel(false, ""); rc.Channel != "" || rc.AllowPrerelease {
		t.Fatalf("stable channel = %+v", rc)
	}
	if rc := ResolveChannel(true, ""); rc.Channel != "beta" || !rc.AllowPrerelease || rc.AllowDowngrade {
		t.Fatalf("beta channel = %+v", rc)
	}
	if rc := ResolveChannel(true, "beta"); !rc.AllowDowngrade {
		t.Fatalf("beta build downgrade = %+v", rc)
	}
}

// TestUpdaterConfigFollowsAutoCheckSetting proves the runtime updater
// schedule follows FloCafe's auto-check setting until the user changes it in
// NSGo's Updates tab.
func TestUpdaterConfigFollowsAutoCheckSetting(t *testing.T) {
	testdb.Copy(t)
	cfg := UpdaterConfig()
	if cfg.Schedule == nil || !cfg.Schedule.Checks {
		t.Fatalf("default config = %+v", cfg)
	}
	if _, err := Save(Updates{AutoCheck: false, BetaChannel: false}); err != nil {
		t.Fatal(err)
	}
	cfg = UpdaterConfig()
	if cfg.Schedule == nil || cfg.Schedule.Checks {
		t.Fatalf("auto-check off config = %+v", cfg)
	}
}

// TestBetaChannelReachesFakeFeed wires the setting into NSGo's updater with a
// fake local feed (no update server). The feed reports version 0.2.0.
func TestBetaChannelReachesFakeFeed(t *testing.T) {
	testdb.Copy(t)
	seen := new(updater.State)
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		cx.Effect(func() { *seen = updater.Status(cx) })
		return core.View{Children: []core.Node{
			base.Button{OnPress: func(core.PressEvent) { updater.SetChannel(cx, "beta") }, Children: []core.Node{core.Text{Content: "beta"}}},
			base.Button{OnPress: func(core.PressEvent) { updater.SetAutomaticChecks(cx, false) }, Children: []core.Node{core.Text{Content: "auto off"}}},
			base.Button{OnPress: func(core.PressEvent) { updater.Check(cx) }, Children: []core.Node{core.Text{Content: "check"}}},
		}}
	}, nsgotest.UpdaterState(core.UpdaterState{Managed: core.UpdaterSelf, AutomaticChecks: true}))
	app.Update = func(bool) core.UpdateCheck {
		return core.UpdateCheck{App: "FloCafe", Current: "0.1.0", Version: "0.2.0"}
	}
	app.Press("text:beta")
	app.Press("text:auto off")
	app.Press("text:check")
	if seen.Channel != "beta" || seen.AutomaticChecks {
		t.Fatalf("updater state = %+v", seen)
	}
	if len(app.UpdateRequests) != 1 || app.UpdateRequests[0].Channel != "beta" {
		t.Fatalf("fake feed requests = %+v", app.UpdateRequests)
	}
	if seen.Available.Version != "0.2.0" {
		t.Fatalf("available = %q", seen.Available.Version)
	}
}
