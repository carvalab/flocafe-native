// Command orders-dashboard-read writes MVP orders and dashboard results for
// one or more date ranges, for scripts/orders-dashboard-oracle.sh.
package main

import (
	"encoding/json"
	"fmt"
	"os"

	"app/dashboard"
	"app/orders"
)

type result struct {
	StartDate string              `json:"startDate"`
	EndDate   string              `json:"endDate"`
	Stats     dashboard.Stats     `json:"stats"`
	List      orders.Page         `json:"list"`
	Detail    *orders.OrderDetail `json:"detail"`
}

func main() {
	if len(os.Args) < 4 || (len(os.Args)-2)%2 != 0 {
		fmt.Fprintln(os.Stderr, "usage: orders-dashboard-read <out.json> <start> <end> [<start> <end> ...]")
		os.Exit(2)
	}
	out := []result{}
	for i := 2; i < len(os.Args); i += 2 {
		start, end := os.Args[i], os.Args[i+1]
		stats, err := dashboard.Get(start, end)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		page, err := orders.List(orders.Filter{StartDate: start, EndDate: end, Limit: 20})
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		r := result{StartDate: start, EndDate: end, Stats: stats, List: page}
		if len(page.Orders) > 0 {
			d, err := orders.Detail(page.Orders[0].ID)
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			r.Detail = &d
		}
		out = append(out, r)
	}
	raw, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := os.WriteFile(os.Args[1], append(raw, '\n'), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
