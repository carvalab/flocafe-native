package flows

import "app/machine"

// WhatsAppCtx holds facts for the whatsapp_messages.status guards. No guard
// reads it today: FloCafe allows every listed move (main/services/whatsapp.ts).
type WhatsAppCtx struct{}

// WhatsAppMessage is the whatsapp_messages.status machine. States follow
// FloCafe's STATUS_RANK (main/services/whatsapp.ts:255-263): queued, seen,
// typing, sent, delivered, read, failed.
var WhatsAppMessage = machine.Def[WhatsAppCtx]{
	ID:      "whatsapp_message",
	Initial: "queued",
	States:  []string{"queued", "seen", "typing", "sent", "delivered", "read", "failed"},
	T: []machine.T[WhatsAppCtx]{
		// mark_seen: a manual reply is marked seen before typing (main/services/whatsapp.ts:2638-2645).
		{Event: "mark_seen", From: []string{"queued"}, To: "seen"},
		// typing: main/services/whatsapp.ts:2653.
		{Event: "typing", From: []string{"queued"}, To: "typing"},
		{Event: "typing", From: []string{"seen"}, To: "typing"},
		// sent: a successful send is recorded as sent (main/services/whatsapp.ts:907-930).
		{Event: "sent", From: []string{"queued", "seen", "typing"}, To: "sent"},
		// deliver/read: receipts advance status and backfill stamps (main/services/whatsapp.ts:907-930).
		{Event: "deliver", From: []string{"queued", "seen", "typing", "sent"}, To: "delivered"},
		{Event: "read", From: []string{"queued", "seen", "typing", "sent", "delivered"}, To: "read"},
		// fail: only rows not yet sent can fail (main/services/whatsapp.ts:885-890 guardAlreadySent).
		{Event: "fail", From: []string{"queued", "seen", "typing"}, To: "failed"},
		// retry: only failed outbound rows return to queued (main/services/whatsapp.ts:2496-2514).
		{Event: "retry", From: []string{"failed"}, To: "queued"},
		// inbound_received: incoming messages are stored as delivered (main/services/whatsapp.ts:1195-1204).
		{Event: "inbound_received", From: []string{"queued"}, To: "delivered"},
	},
}
