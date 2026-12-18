package settings

import (
	"app/perm"
	"app/store"
)

// SplitChecksEnabled reads the split_checks_enabled setting. FloCafe stores it
// as 'true' or 'false' (default 'false', main/routes/settings.ts:192) and the
// split-check route refuses any value other than 'true'
// (main/routes/bills.ts:2094-2096).
func SplitChecksEnabled() (bool, error) {
	db, err := store.Open()
	if err != nil {
		return false, err
	}
	defer db.Close()
	m, err := store.ReadSettings(db)
	if err != nil {
		return false, err
	}
	return m["split_checks_enabled"] == "true", nil
}

// SetSplitChecksEnabled writes the setting like PUT /api/settings/split_checks_enabled
// (main/routes/settings.ts:2369-2380).
func SetSplitChecksEnabled(value bool) error {
	db, err := store.Open()
	if err != nil {
		return err
	}
	defer db.Close()
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := upsertSetting(tx, "split_checks_enabled", boolString(value), store.NowDB()); err != nil {
		return err
	}
	return tx.Commit()
}

func SplitChecksEnabledAs(actorID string) (bool, error) {
	if _, err := perm.Require(actorID, "settings.view"); err != nil {
		return false, err
	}
	return SplitChecksEnabled()
}

func SetSplitChecksEnabledAs(actorID string, value bool) error {
	if _, err := perm.Require(actorID, "settings.manage"); err != nil {
		return err
	}
	return SetSplitChecksEnabled(value)
}
