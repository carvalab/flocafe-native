package flows

import (
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"unicode"

	"app/machine"
)

func TestEveryGuardMessageIsSetAndCapitalized(t *testing.T) {
	re := regexp.MustCompile(`Code:\s*"([a-z_]+)",\s*Message:\s*"([^"]*)"`)
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	seen := 0
	for _, name := range files {
		if name == "messages.go" || name == "runner.go" || strings.HasSuffix(name, "_test.go") {
			continue
		}
		raw, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range re.FindAllStringSubmatch(string(raw), -1) {
			seen++
			code, msg := m[1], m[2]
			if msg == "" {
				t.Errorf("%s: code %q has no message", name, code)
				continue
			}
			first := []rune(msg)[0]
			if !unicode.IsUpper(first) {
				t.Errorf("%s: code %q message %q must start with a capital letter", name, code, msg)
			}
		}
	}
	if seen < 20 {
		t.Fatalf("found %d guard messages, want 20+", seen)
	}
}

func TestFallbackCodesHaveMessages(t *testing.T) {
	for _, code := range []string{"unknown_state", "event_not_allowed", "stale_state", "row_not_found", "guard_refused", "transition_failed"} {
		if RefusalMessage(code) == "" {
			t.Errorf("fallback code %q has no message", code)
		}
	}
	for code := range fallbackRefusalCodes {
		switch code {
		case "unknown_state", "event_not_allowed", "stale_state", "row_not_found", "guard_refused", "transition_failed":
		default:
			t.Errorf("code %q must not be a fallback code", code)
		}
	}
}

func TestExplainRefusalReturnsGuardMessageFirst(t *testing.T) {
	err := ExplainRefusal(&machine.RefusalError{Reasons: []machine.Reason{{
		Code: "manager_pin_required", Message: "Manager PIN required to cancel order in progress",
	}}})
	if err == nil || err.Error() != "Manager PIN required to cancel order in progress" {
		t.Fatalf("explained refusal = %v, want guard message", err)
	}
	err = ExplainRefusal(&machine.RefusalError{Reasons: []machine.Reason{{
		Code: "event_not_allowed", Message: "event \"x\" is not allowed in state \"y\"",
	}}})
	if err == nil || err.Error() != "This action is not allowed now" {
		t.Fatalf("explained fallback = %v, want fallback message", err)
	}
	plain := errors.New("plain error")
	if got := ExplainRefusal(plain); got != plain {
		t.Fatalf("ExplainRefusal(plain) = %v, want same error", got)
	}
}
