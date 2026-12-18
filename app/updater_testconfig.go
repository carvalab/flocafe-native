//go:build flo_update_test

package main

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"net/http"
	"os"

	"github.com/nsgo-dev/nsgo/updater"
	"github.com/nsgo-dev/nsgo/updater/updatehttp"
)

// Set only in test builds, with nsgo build -ldflags "-X main.updateTestFeed=...
// -X main.updateTestKey=... -X main.updateTestCA=...". A release build carries
// none of this code, so nothing at run time can redirect its updater.
var updateTestFeed, updateTestKey, updateTestCA string

// applyTestUpdateConfig points the updater at a test feed and key and trusts
// the test CA, for a local https feed on 127.0.0.1.
func applyTestUpdateConfig(cfg *updater.Config) error {
	if updateTestFeed != "" {
		cfg.Feed = updateTestFeed
	}
	if updateTestKey != "" {
		cfg.Keys = []string{updateTestKey}
	}
	if updateTestCA == "" {
		return nil
	}
	pem, err := os.ReadFile(updateTestCA)
	if err != nil {
		return fmt.Errorf("test CA: %w", err)
	}
	roots, err := x509.SystemCertPool()
	if err != nil {
		roots = x509.NewCertPool()
	}
	if !roots.AppendCertsFromPEM(pem) {
		return fmt.Errorf("test CA %s holds no certificate", updateTestCA)
	}
	updatehttp.Use(&http.Client{Transport: &http.Transport{TLSClientConfig: &tls.Config{RootCAs: roots}}})
	return nil
}
