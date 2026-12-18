package flows

import "app/machine"

// PairingCtx holds the facts the LAN pairing guards read.
type PairingCtx struct {
	FingerprintMatch bool // TLS leaf matches the QR fingerprint pin
	HostIDValid      bool // host id from the QR is valid
	PINValid         bool // 6-digit PIN matches and is not expired
	PINRateLimited   bool // too many wrong PIN attempts
	TokenActive      bool // device token hash is present and not revoked
	RevokeAllowed    bool // caller may revoke a paired device
}

func guardPair(c PairingCtx, _ machine.Event) error {
	if !c.FingerprintMatch {
		return machine.Reason{Code: "fingerprint_mismatch", Message: "Host certificate fingerprint does not match the pinned value"}
	}
	if !c.HostIDValid {
		return machine.Reason{Code: "host_id_invalid", Message: "Pairing host id is invalid"}
	}
	if c.PINRateLimited {
		return machine.Reason{Code: "pin_rate_limited", Message: "Too many PIN attempts. Try again in 15 minutes." /* FloCafe main/routes/refunds.ts:314 */}
	}
	if !c.PINValid {
		return machine.Reason{Code: "pin_invalid", Message: "Pairing PIN is invalid or expired"}
	}
	return nil
}

func guardReconnect(c PairingCtx, _ machine.Event) error {
	if !c.FingerprintMatch {
		return machine.Reason{Code: "fingerprint_mismatch", Message: "Host certificate fingerprint does not match the pinned value"}
	}
	if !c.TokenActive {
		return machine.Reason{Code: "token_inactive", Message: "Device token is missing or revoked"}
	}
	return nil
}

func guardRevoke(c PairingCtx, _ machine.Event) error {
	if !c.RevokeAllowed {
		return machine.Reason{Code: "permission_denied", Message: "Only the host owner can revoke a paired device"}
	}
	return nil
}

func pairUpdate(c PairingCtx, _ machine.Event) (PairingCtx, []machine.Effect) {
	return c, []machine.Effect{{Kind: "issue_device_token"}}
}

// Pairing is the LAN pairing design machine from docs/intent/migration.md and
// docs/lan.md H6. It is design only and has no FloCafe oracle.
var Pairing = machine.Def[PairingCtx]{
	ID:      "pairing",
	Initial: "unpaired",
	States:  []string{"unpaired", "pairing", "paired", "revoked"},
	T: []machine.T[PairingCtx]{
		{Event: "show_pairing", From: []string{"unpaired"}, To: "pairing"},
		{Event: "show_pairing", From: []string{"revoked"}, To: "pairing"},
		{Event: "pair", From: []string{"pairing"}, To: "paired", Guard: guardPair, Update: pairUpdate},
		{Event: "reconnect", From: []string{"paired"}, To: "paired", Guard: guardReconnect},
		{Event: "rotate_pin", From: []string{"pairing"}, To: "pairing"},
		{Event: "rotate_pin", From: []string{"paired"}, To: "paired"},
		{Event: "revoke", From: []string{"paired"}, To: "revoked", Guard: guardRevoke},
	},
}
