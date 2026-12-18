//go:build !flo_update_test

package main

import "github.com/nsgo-dev/nsgo/updater"

// applyTestUpdateConfig keeps release builds free of the test update override.
func applyTestUpdateConfig(*updater.Config) error { return nil }
