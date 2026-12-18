//go:build !wasm

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"app/hub"
	"app/internal/fn"
	"app/role"
)

var runningHub *hub.Hub

func hubListenAddr() string {
	if a := os.Getenv("FLO_HUB_LISTEN"); a != "" {
		return a
	}
	return hub.DefaultAddr
}

func startHub() error {
	h, err := hub.New(hub.Config{
		DataDir: role.DataDir(),
		Addr:    hubListenAddr(),
		Logger:  func(format string, args ...any) { fmt.Fprintf(os.Stderr, format+"\n", args...) },
	})
	if err != nil {
		return err
	}
	if err := h.Start(); err != nil {
		return err
	}
	runningHub = h
	fmt.Fprintf(os.Stderr, "hub listening on port %d (host %s)\n", h.Port(), h.HostID())
	return nil
}

// runHeadless runs the hub or a waiter/kitchen device without a window. The
// FLO_HEADLESS environment makes the two-process proof simple.
func runHeadless() error {
	switch r := role.CurrentRole(); r {
	case role.Pos:
		if runningHub == nil {
			if err := startHub(); err != nil {
				return err
			}
		}
		fmt.Printf("HUB_PORT=%d\nHUB_ID=%s\nHUB_PIN=%s\n", runningHub.Port(), runningHub.HostID(), runningHub.Pin())
		sig := make(chan os.Signal, 1)
		signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
		<-sig
		return runningHub.Close()
	case role.Waiter, role.Kitchen:
		user, err := role.SignIn(os.Getenv("FLO_STAFF_ID"), os.Getenv("FLO_PIN"))
		if err != nil {
			return err
		}
		st := role.Status()
		fmt.Printf("ROLE=%s HUB_BASE=%s HUB_SOURCE=%s SIGNED_IN=%s\n", r, st.Base, st.Source, user.ID)
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()
		tables, err := fn.Call(ctx, "app/store", "listTables")
		if err != nil {
			return err
		}
		b, _ := json.Marshal(tables)
		fmt.Printf("TABLES=%s\n", b)
		if r == role.Waiter && os.Getenv("FLO_WAITER_SEND") != "" {
			var list []struct {
				ID     string `json:"id"`
				Number string `json:"number"`
			}
			if err := json.Unmarshal(b, &list); err != nil || len(list) == 0 {
				return fmt.Errorf("no table for waiter proof")
			}
			table := list[0]
			for _, t := range list {
				if t.Number == "1" {
					table = t
				}
			}
			items := []any{map[string]any{
				"productID":           "prod-demo-cappuccino",
				"quantity":            1,
				"variantID":           "var-demo-cappuccino-large",
				"specialInstructions": "no sugar",
				"addons":              []any{map[string]any{"id": "addon-demo-oat", "quantity": 1}},
			}}
			if os.Getenv("FLO_WAITER_COLA") != "" {
				items = append(items, map[string]any{"productID": "prod-demo-cola", "quantity": 1})
			}
			input := map[string]any{"orderType": "dine_in", "items": items}
			count := 1
			if n, err := strconv.Atoi(os.Getenv("FLO_WAITER_SEND")); err == nil && n > 0 {
				count = n
			}
			var lastID int64
			for i := 1; i <= count; i++ {
				fmt.Printf("SEND_AT=%d INDEX=%d\n", time.Now().UnixMilli(), i)
				res, err := fn.Call(ctx, "app/pos", "sendToKitchen", user.ID, input, table.ID, table.Number, int64(0))
				if err != nil {
					return err
				}
				rb, _ := json.Marshal(res)
				fmt.Printf("SENT=%s\n", rb)
				var sent struct {
					OrderID int64 `json:"orderID"`
				}
				if json.Unmarshal(rb, &sent) == nil {
					lastID = sent.OrderID
				}
			}
			if os.Getenv("FLO_WAITER_SERVE") != "" {
				return serveReady(ctx, user.ID, lastID)
			}
		}
		return nil
	default:
		return fmt.Errorf("no role set")
	}
}

// serveReady waits for hub events until the order's items are ready, then
// marks each ready item served, as the waiter screen does. The order is the
// last one this process sent.
func serveReady(ctx context.Context, userID string, orderID int64) error {
	seq := int64(0)
	for {
		raw, err := fn.Call(ctx, "app/orders", "listOpenOrders", userID, "")
		if err != nil {
			return err
		}
		b, _ := json.Marshal(raw)
		var list []struct {
			ID    int64 `json:"id"`
			Items []struct {
				ID     int64  `json:"id"`
				Status string `json:"status"`
			} `json:"items"`
		}
		if err := json.Unmarshal(b, &list); err != nil {
			return err
		}
		for _, o := range list {
			if o.ID != orderID || len(o.Items) == 0 {
				continue
			}
			pending := 0
			for _, it := range o.Items {
				if it.Status == "ready" {
					if _, err := fn.Call(ctx, "app/orders", "setItemStatus", userID, it.ID, "served", "ready"); err != nil {
						return err
					}
					fmt.Printf("SERVED_ITEM=%d\n", it.ID)
				} else if it.Status != "served" {
					pending++
				}
			}
			if pending == 0 {
				fmt.Printf("SERVED_ORDER=%d\n", orderID)
				return nil
			}
		}
		ev, err := role.NextEvent(ctx, seq)
		if err != nil {
			return err
		}
		seq = ev.Seq
	}
}
