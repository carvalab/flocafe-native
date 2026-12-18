// Command whatsapp-write saves WhatsApp settings and one outbound message row
// through the MVP Go package. Used by scripts/whatsapp-roundtrip.sh.
package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"

	"app/flows"
	"app/machine"
	"app/store"
	"app/whatsapp"
)

type input struct {
	FilterGroups bool            `json:"filterGroups"`
	Automation   json.RawMessage `json:"automation"`
	BlockPhone   string          `json:"blockPhone"`
	BlockReason  string          `json:"blockReason"`
	Message      map[string]any  `json:"message"`
}

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: whatsapp-write <in.json> <out.json>")
		os.Exit(2)
	}
	raw, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	var in input
	if err := json.Unmarshal(raw, &in); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	svc := whatsapp.Default()
	if err := svc.Enable("f6b9ae83-0e5e-49aa-acf9-d867be72185f"); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := whatsapp.SetFilterGroups(in.FilterGroups); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	cfg, err := whatsapp.SaveAutomationConfig(in.Automation)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := whatsapp.AddToBlocklist(in.BlockPhone, in.BlockReason, "owner-1"); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	db, err := store.Open()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer db.Close()
	ctx := context.Background()
	res, err := db.Exec(`INSERT INTO whatsapp_messages (bill_id, customer_id, phone_e164, direction, kind, body, queued_at, created_by_user_id)
		VALUES (NULL, ?, ?, 'outbound', ?, ?, ?, ?)`,
		in.Message["customerId"], in.Message["phone"], in.Message["kind"], in.Message["body"],
		store.NowDB(), "user-roundtrip")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	msgID, _ := res.LastInsertId()
	for _, ev := range []string{"mark_seen", "typing", "sent"} {
		if _, _, err := flows.Move(ctx, db, flows.WhatsAppFlow, msgID, flows.WhatsAppCtx{}, machine.Event{Name: ev}); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
	if _, err := db.Exec(`UPDATE whatsapp_messages SET sent_at = ?, external_message_id = ? WHERE id = ?`,
		store.NowDB(), "ROUNDTRIP-EXT-1", msgID); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	out, _ := json.MarshalIndent(map[string]any{
		"messageId": msgID, "filterGroups": in.FilterGroups, "automation": cfg,
		"blockPhone": in.BlockPhone, "blockReason": in.BlockReason, "message": in.Message,
	}, "", "  ")
	if err := os.WriteFile(os.Args[2], append(out, '\n'), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	_ = sql.ErrNoRows
}
