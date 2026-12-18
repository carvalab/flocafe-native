// Command client is a Go LAN client: browse, pair, post orders, read SSE.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strconv"
	"time"

	"flocafe-nsgo/lan/client"
	"flocafe-nsgo/lan/internal/mdns"
	"flocafe-nsgo/lan/internal/wire"
)

func main() {
	qr := flag.String("qr", "", "flocafe:// pairing string (or set QR env)")
	name := flag.String("name", "go-client", "device name")
	discover := flag.Bool("discover", true, "find the host by DNS-SD (fallback to QR address if not found)")
	fallback := flag.Bool("fallback", false, "skip mDNS and use the QR address")
	browse := flag.String("browse", "", "browse this service type (e.g. _flocafe._tcp) and print results")
	browseTimeout := flag.Duration("browse-timeout", 3*time.Second, "browse timeout")
	orders := flag.Int("orders", 1, "number of orders to post")
	seqStart := flag.Int("seq-start", 0, "first sequence number in order ids")
	clientID := flag.String("client-id", "", "client id prefix (default device name)")
	wait := flag.Duration("wait", 6*time.Second, "mDNS discovery wait")
	event := flag.Bool("wait-event", false, "open SSE and wait for the first posted order event")
	flag.Parse()

	ctx := context.Background()
	if *browse != "" {
		svcs, err := mdns.Browse(ctx, *browse, *browseTimeout)
		if err != nil {
			fmt.Fprintln(os.Stderr, "browse error:", err)
			os.Exit(1)
		}
		enc := json.NewEncoder(os.Stdout)
		for _, s := range svcs {
			_ = enc.Encode(map[string]any{
				"instance": s.Instance, "addr": s.Addr.String(), "port": s.Port, "txt": s.TXT,
			})
		}
		return
	}
	rawQR := *qr
	if rawQR == "" {
		rawQR = os.Getenv("QR")
	}
	pairing, err := wire.ParsePairing(rawQR)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	c, err := client.Connect(ctx, client.Config{
		Pairing: pairing, Name: *name, Discover: *discover, DiscoverWait: *wait,
		ForceFallback: *fallback,
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, "connect error:", err)
		os.Exit(1)
	}
	defer c.Close()
	cid := *clientID
	if cid == "" {
		cid = *name
	}
	latencies := make([]time.Duration, 0, *orders)
	var eventCh <-chan error
	if *event {
		ev := make(chan error, 1)
		eventCh = ev
		go func() {
			_, err := c.WaitEvent(ctx, nil, 8*time.Second)
			ev <- err
		}()
		time.Sleep(100 * time.Millisecond)
	}
	for i := 0; i < *orders; i++ {
		seq := *seqStart + i
		o := wire.Order{
			ID:     fmt.Sprintf("%s-%d", cid, seq),
			Client: cid,
			Items: []wire.Item{
				{Name: "Coffee", Qty: 1 + (seq % 3), PriceCents: 250},
				{Name: "Croissant", Qty: 1, PriceCents: 180},
			},
		}
		ack, d, err := c.CreateOrder(ctx, o)
		if err != nil {
			fmt.Fprintf(os.Stderr, "order %s failed: %v\n", o.ID, err)
			os.Exit(1)
		}
		if ack.Duplicate {
			fmt.Fprintf(os.Stderr, "order %s was a duplicate\n", o.ID)
			os.Exit(1)
		}
		if ack.ID != o.ID || ack.Seq <= 0 {
			fmt.Fprintf(os.Stderr, "bad ack for %s: %+v\n", o.ID, ack)
			os.Exit(1)
		}
		latencies = append(latencies, d)
	}
	evErr := "skipped"
	if eventCh != nil {
		if err := <-eventCh; err != nil {
			evErr = "error: " + err.Error()
		} else {
			evErr = "ok"
		}
	}
	out := map[string]any{
		"client": *name, "source": c.Source, "base": c.Base,
		"orders": *orders, "event": evErr,
	}
	ms := make([]float64, len(latencies))
	for i, d := range latencies {
		ms[i] = float64(d.Microseconds()) / 1000
	}
	out["latency_ms"] = ms
	enc := json.NewEncoder(os.Stdout)
	if err := enc.Encode(out); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	_ = strconv.Itoa(0)
}
