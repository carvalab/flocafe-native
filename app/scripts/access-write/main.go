// Command access-write saves the Server App settings through the MVP access
// package and writes the values the MVP reads back. Used by
// scripts/access-roundtrip.sh.
package main

import (
	"encoding/json"
	"fmt"
	"os"

	"app/access"
)

type input struct {
	ServerApp *struct {
		Enabled      bool `json:"enabled"`
		BillPrinting bool `json:"billPrinting"`
	} `json:"serverApp"`
}

type output struct {
	ServerApp struct {
		Enabled      bool `json:"enabled"`
		BillPrinting bool `json:"billPrinting"`
	} `json:"serverApp"`
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: access-write <in.json> <out.json>")
		os.Exit(2)
	}
	raw, err := os.ReadFile(os.Args[1])
	if err != nil {
		fail(err)
	}
	var in input
	if err := json.Unmarshal(raw, &in); err != nil {
		fail(err)
	}
	if in.ServerApp != nil {
		if _, err := access.SaveServerAppSettings(access.ServerAppSettings{
			Enabled: in.ServerApp.Enabled, BillPrinting: in.ServerApp.BillPrinting,
		}); err != nil {
			fail(err)
		}
	}
	cur, err := access.GetServerAppSettings()
	if err != nil {
		fail(err)
	}
	var out output
	out.ServerApp.Enabled = cur.Enabled
	out.ServerApp.BillPrinting = cur.BillPrinting
	encoded, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		fail(err)
	}
	if err := os.WriteFile(os.Args[2], append(encoded, '\n'), 0o644); err != nil {
		fail(err)
	}
}
