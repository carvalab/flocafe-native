package whatsapp

import "app/internal/fn"

func init() {
	fn.Register("app/whatsapp", map[string]any{
		"getStatus":       fn.Actor(StatusAs),
		"getQR":           fn.Actor(QRAs),
		"enable":          fn.Actor(EnableAs),
		"disable":         fn.Actor(DisableAs),
		"connectQR":       fn.Actor(ConnectQRAs),
		"cancelPairing":   fn.Actor(CancelPairingAs),
		"disconnect":      fn.Actor(DisconnectAs),
		"sendMessage":     fn.Actor(SendAs),
		"retryMessage":    fn.Actor(RetryAs),
		"listMessages":    fn.Actor(ListMessagesAs),
		"listInbox":       fn.Actor(ListInboxAs),
		"replyInbox":      fn.Actor(ReplyAs),
		"getAutomation":   fn.Actor(GetAutomationAs),
		"saveAutomation":  fn.Actor(SaveAutomationAs),
		"listBlocklist":   fn.Actor(ListBlocklistAs),
		"addBlocklist":    fn.Actor(AddBlocklistAs),
		"removeBlocklist": fn.Actor(RemoveBlocklistAs),
		"setFilterGroups": fn.Actor(SetFilterGroupsAs),
	})
}
