package payments

import "testing"

func TestAppendLineKeepsEarlierLines(t *testing.T) {
	line := map[string]any{"method": "cash"}
	StampCollector(line, " u1 ")
	const added = `{"collected_by":"u1","method":"cash"}`
	for details, want := range map[string]string{
		"":     "[" + added + "]",
		"null": "[" + added + "]",
		"{bad": "[" + added + "]",
		`[{"method":"UPI","transaction_id":"T9","collected_by":"u0"}]`: `[{"method":"UPI","transaction_id":"T9","collected_by":"u0"},` + added + "]",
		`{"method":"card","amount":1.50}`:                              `[{"method":"card","amount":1.50},` + added + "]",
	} {
		if got, err := AppendLine(details, line); err != nil || got != want {
			t.Errorf("AppendLine(%q) = %s, %v, want %s", details, got, err, want)
		}
	}
	unknown := map[string]any{}
	StampCollector(unknown, "  ")
	if len(unknown) != 0 {
		t.Errorf("a blank actor wrote %v", unknown)
	}
}
