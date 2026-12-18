package flows

import "app/machine"

// CashSessionCtx holds the facts FloCafe's stale auto-close guard reads.
type CashSessionCtx struct {
	Stale       bool // older than stale_session_days
	HasActivity bool // store activity since the cutoff
}

func guardAutoClose(c CashSessionCtx, _ machine.Event) error {
	if !c.Stale {
		return machine.Reason{Code: "session_not_stale", Message: "Session is not stale"}
	}
	if c.HasActivity {
		return machine.Reason{Code: "session_has_activity", Message: "Session has store activity since the cutoff"}
	}
	return nil
}

// CashSession is the cash_sessions.status machine.
var CashSession = machine.Def[CashSessionCtx]{
	ID:      "cash_session",
	Initial: "open",
	States:  []string{"open", "closed"},
	T: []machine.T[CashSessionCtx]{
		// close: main/routes/cash-sessions.ts:181.
		{Event: "close", From: []string{"open"}, To: "closed"},
		// odd move: FloCafe main/routes/cash-sessions.ts:225-260 (stale auto-close inside open)
		{Event: "auto_close", From: []string{"open"}, To: "closed", Guard: guardAutoClose},
	},
}
