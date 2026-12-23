package payments

import (
	"encoding/json"
	"strings"
)

// StampCollector records who took a payment on its new payment line. An unknown
// actor leaves the key out (paymentAttribution, main/services/shift-session-gate.ts:122).
func StampCollector(line map[string]any, actorID string) {
	if id := strings.TrimSpace(actorID); id != "" {
		line["collected_by"] = id
	}
}

// AppendLine adds one payment line to bills.payment_details and keeps the
// earlier lines byte for byte, with every field another app wrote. A lone
// object becomes a list and unreadable JSON is dropped (main/routes/bills.ts:2720-2729).
func AppendLine(details string, line any) (string, error) {
	lines := []json.RawMessage{}
	raw := json.RawMessage(strings.TrimSpace(details))
	if json.Valid(raw) && string(raw) != "null" {
		if json.Unmarshal(raw, &lines) != nil {
			lines = []json.RawMessage{raw}
		}
	}
	added, err := json.Marshal(line)
	if err != nil {
		return "", err
	}
	out, err := json.Marshal(append(lines, added))
	return string(out), err
}
