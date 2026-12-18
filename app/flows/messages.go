package flows

import (
	"errors"

	"app/machine"
)

// fallbackRefusalCodes are the machine and runner refusals whose own message
// is internal, so they need a user-facing fallback text.
var fallbackRefusalCodes = map[string]string{
	"unknown_state":     "The record has an unknown state",
	"event_not_allowed": "This action is not allowed now",
	"stale_state":       "This record changed since it was loaded. Try again.",
	"row_not_found":     "The record was not found",
	"guard_refused":     "The action was refused",
	"transition_failed": "The action could not be completed",
}

// RefusalMessage returns the fallback user-facing message for an internal
// refusal code, or "".
func RefusalMessage(code string) string {
	return fallbackRefusalCodes[code]
}

// ExplainRefusal returns a machine refusal as a plain user-facing error.
// Guard messages speak for themselves; the map covers internal codes only.
func ExplainRefusal(err error) error {
	var ref *machine.RefusalError
	if !errors.As(err, &ref) {
		return err
	}
	if len(ref.Reasons) == 0 {
		return errors.New("The action was refused")
	}
	r := ref.Reasons[0]
	if msg := fallbackRefusalCodes[r.Code]; msg != "" {
		return errors.New(msg)
	}
	if r.Message != "" {
		return errors.New(r.Message)
	}
	return errors.New("The action was refused")
}
