// Seeds the add-on fixture product into a scratch DB for the waiter proof.
package main

import (
	"fmt"
	"os"

	"app/internal/testdb"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: waiter-seed <db file>")
		os.Exit(2)
	}
	if err := testdb.SeedAddonFixture(os.Args[1]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
