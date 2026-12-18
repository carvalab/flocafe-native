// Command data-backup creates or restores a backup through the MVP data
// package. Used by scripts/backup-roundtrip.sh.
package main

import (
	"encoding/json"
	"fmt"
	"os"

	"app/data"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: data-backup create <target> | restore <path>")
		os.Exit(2)
	}
	switch os.Args[1] {
	case "create":
		path, version, err := data.CreateBackup(os.Args[2])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		b, _ := json.Marshal(map[string]any{"path": path, "schemaVersion": version})
		fmt.Println(string(b))
	case "restore":
		res, err := data.RestoreBackup(os.Args[2])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		b, _ := json.Marshal(res)
		fmt.Println(string(b))
		if !res.Success {
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "unknown mode")
		os.Exit(2)
	}
}
