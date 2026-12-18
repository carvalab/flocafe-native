// Command dbcheck reads the host database and checks load-test invariants.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strings"

	"flocafe-nsgo/lan/host"
)

func main() {
	dbPath := flag.String("db", "", "SQLite path")
	expectTotal := flag.Int("expect-total", -1, "expected order count (-1 skip)")
	prefix := flag.String("client-prefix", "load", "client prefix to count")
	expectPer := flag.Int("expect-per-client", -1, "expected orders per client with the prefix (-1 skip)")
	flag.Parse()
	store, err := host.OpenStore(*dbPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "open:", err)
		os.Exit(1)
	}
	defer store.Close()
	ctx := context.Background()
	orders, err := store.ListOrders(ctx)
	if err != nil {
		fmt.Fprintln(os.Stderr, "list:", err)
		os.Exit(1)
	}
	seen := map[string]bool{}
	per := map[string]int{}
	for _, o := range orders {
		if seen[o.ID] {
			fmt.Fprintln(os.Stderr, "duplicate id in list:", o.ID)
			os.Exit(1)
		}
		seen[o.ID] = true
		if strings.HasPrefix(o.Client, *prefix) {
			per[o.Client]++
		}
	}
	n, _ := store.CountOrders(ctx)
	fmt.Printf("orders=%d distinct_ids=%d prefix_clients=%d\n", n, len(seen), len(per))
	fail := false
	if *expectTotal >= 0 && n != *expectTotal {
		fmt.Fprintf(os.Stderr, "FAIL: count %d != expected %d\n", n, *expectTotal)
		fail = true
	}
	if *expectPer >= 0 {
		for c, count := range per {
			if count != *expectPer {
				fmt.Fprintf(os.Stderr, "FAIL: client %s has %d != %d\n", c, count, *expectPer)
				fail = true
			}
		}
	}
	if fail {
		os.Exit(1)
	}
}
