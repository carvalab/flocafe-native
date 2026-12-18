// Package updates ports FloCafe's Updates settings tab: the automatic update
// check and beta channel preferences, sharing FloCafe's setting keys
// (main/update-state.ts:192, main/update-channel.ts:4).
package updates

import (
	"database/sql"
	"fmt"

	"app/internal/fn"
	"app/perm"
	"app/store"
	"github.com/nsgo-dev/nsgo/updater"
)

const (
	AutoCheckSettingKey   = "updates.auto_check_enabled"
	BetaChannelSettingKey = "updates.beta_channel_enabled"
)

type Updates struct {
	AutoCheck   bool `json:"autoCheck"`
	BetaChannel bool `json:"betaChannel"`
}

type ResolvedChannel struct {
	Channel         string `json:"channel"`
	AllowPrerelease bool   `json:"allowPrerelease"`
	AllowDowngrade  bool   `json:"allowDowngrade"`
}

func init() {
	fn.Register("app/updates", map[string]any{
		"getUpdates":  fn.Actor(GetAs),
		"saveUpdates": fn.Actor(SaveAs),
	})
}

func read(db *sql.DB, key string) (string, bool) {
	var v string
	if err := db.QueryRow("SELECT value FROM settings WHERE key = ?", key).Scan(&v); err != nil {
		return "", false
	}
	return v, true
}

// Get reads both preferences with FloCafe's defaults
// (main/update-state.ts:194-196, main/update-channel.ts:78-84).
func Get() (Updates, error) {
	db, err := store.Open()
	if err != nil {
		return Updates{}, err
	}
	defer db.Close()
	auto := true
	if v, ok := read(db, AutoCheckSettingKey); ok && v == "false" {
		auto = false
	}
	beta := false
	if v, ok := read(db, BetaChannelSettingKey); ok && v == "true" {
		beta = true
	}
	return Updates{AutoCheck: auto, BetaChannel: beta}, nil
}

// UpdaterConfig is the runtime updater configuration main applies before
// nsgo.Run: the automatic check follows FloCafe's auto-check setting until the
// user changes it in NSGo's Updates tab, whose saved choice wins.
func UpdaterConfig() updater.Config {
	u, err := Get()
	if err != nil {
		u = Updates{AutoCheck: true}
	}
	return updater.Config{Schedule: &updater.Schedule{Checks: u.AutoCheck}}
}

// Save stores both keys in one transaction, like upsertSettings.
func Save(u Updates) (Updates, error) {
	db, err := store.Open()
	if err != nil {
		return Updates{}, err
	}
	defer db.Close()
	tx, err := db.Begin()
	if err != nil {
		return Updates{}, err
	}
	defer tx.Rollback()
	bs := func(b bool) string {
		if b {
			return "true"
		}
		return "false"
	}
	now := store.NowDB()
	for k, v := range map[string]string{
		AutoCheckSettingKey: bs(u.AutoCheck), BetaChannelSettingKey: bs(u.BetaChannel),
	} {
		if _, err := tx.Exec(`INSERT INTO settings (key, value, updated_at) VALUES (?, ?, ?)
			ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at`, k, v, now); err != nil {
			return Updates{}, err
		}
	}
	if err := tx.Commit(); err != nil {
		return Updates{}, err
	}
	return Get()
}

// ResolveChannel ports resolveUpdateChannel (main/update-channel.ts:59-75):
// opting into beta selects the beta channel and allows prereleases.
func ResolveChannel(betaOptIn bool, runningPrerelease string) ResolvedChannel {
	if !betaOptIn {
		return ResolvedChannel{}
	}
	return ResolvedChannel{
		Channel: "beta", AllowPrerelease: true,
		AllowDowngrade: runningPrerelease == "beta",
	}
}

func GetAs(actorID string) (Updates, error) {
	if _, err := perm.Require(actorID, "settings.view"); err != nil {
		return Updates{}, err
	}
	return Get()
}

// SaveAs matches the IPC handlers: writing either toggle needs
// settings.manage (main/update-ipc.ts:143-153, 177-188).
func SaveAs(actorID string, u Updates) (Updates, error) {
	if _, err := perm.Require(actorID, "settings.manage"); err != nil {
		return Updates{}, err
	}
	return Save(u)
}

var _ = fmt.Sprint
