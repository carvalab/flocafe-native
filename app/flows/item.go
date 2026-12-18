package flows

import "app/machine"

// ItemCtx holds the facts FloCafe's order item guards read.
type ItemCtx struct {
	RequiresKitchen  bool // false for ready-made items that skip the kitchen
	ParentReleased   bool // parent order is released to the kitchen
	CanKitchenUpdate bool // actor has kitchen.status.update
	CanCancel        bool // actor has orders.item.cancel
	CanVoid          bool // actor has orders.item.void
	CanRestore       bool // actor has orders.item.restore
	CanRefund        bool // actor has refunds.initiate
	ManagerPIN       bool // manager PIN was verified for a void
	OrderTerminal    bool // parent order is completed or cancelled
	OrderPaid        bool // bill is paid or partially paid
	LateRefund       bool // refund needs owner PIN
	OwnerPIN         bool // owner PIN was verified
	CashRefund       bool // refund uses a cash tender
	OpenSession      bool // a cash session is open
}

func guardItemKDS(c ItemCtx, _ machine.Event) error {
	if !c.CanKitchenUpdate {
		// FloCafe main/services/kds.ts:563
		return machine.Reason{Code: "permission_denied", Message: "Insufficient permissions"}
	}
	if !c.ParentReleased {
		// FloCafe main/routes/order-items.ts:285 (UNRELEASED_ORDER_ITEM)
		return machine.Reason{Code: "parent_unreleased", Message: "Scheduled order must be released to the kitchen before updating kitchen status."}
	}
	if !c.RequiresKitchen {
		// FloCafe main/routes/order-items.ts:315 (NON_KITCHEN_KDS_ITEM)
		return machine.Reason{Code: "non_kitchen_item", Message: "Ready-made items do not go through the kitchen"}
	}
	return nil
}

func guardItemCancel(c ItemCtx, _ machine.Event) error {
	if !c.CanCancel {
		// FloCafe main/routes/orders.ts:6490,6543
		return machine.Reason{Code: "permission_denied", Message: "Only owner or manager can cancel this item"}
	}
	if c.OrderTerminal {
		// FloCafe main/routes/orders.ts:6534
		return machine.Reason{Code: "order_terminal", Message: "Cannot cancel items on completed or cancelled orders"}
	}
	if c.OrderPaid {
		// FloCafe main/routes/orders.ts:6527
		return machine.Reason{Code: "order_paid", Message: "Cannot cancel items on a paid or partially paid order"}
	}
	return nil
}

func guardItemVoid(c ItemCtx, _ machine.Event) error {
	if !c.CanVoid {
		// FloCafe main/routes/orders.ts:6543
		return machine.Reason{Code: "permission_denied", Message: "Only owner or manager can cancel this item"}
	}
	if !c.ManagerPIN {
		// FloCafe main/routes/orders.ts:6551
		return machine.Reason{Code: "manager_pin_required", Message: "Manager PIN required to void an item already in progress"}
	}
	return nil
}

func guardItemRestore(c ItemCtx, _ machine.Event) error {
	if !c.CanRestore {
		// FloCafe main/routes/orders.ts:7379
		return machine.Reason{Code: "permission_denied", Message: "Only owner or manager can restore items"}
	}
	if c.OrderTerminal {
		// FloCafe main/routes/orders.ts:7385
		return machine.Reason{Code: "order_terminal", Message: "Cannot restore items on completed or cancelled orders"}
	}
	if c.OrderPaid {
		// FloCafe main/routes/orders.ts:7404
		return machine.Reason{Code: "order_paid", Message: "Cannot restore items on a paid order"}
	}
	return nil
}

func guardRestorePending(c ItemCtx, _ machine.Event) error {
	if !c.RequiresKitchen {
		return machine.Reason{Code: "not_requires_kitchen", Message: "Ready-made item restores to served"}
	}
	return nil
}

func guardRestoreServed(c ItemCtx, _ machine.Event) error {
	if c.RequiresKitchen {
		return machine.Reason{Code: "requires_kitchen", Message: "Kitchen item restores to pending"}
	}
	return nil
}

func guardItemRefund(c ItemCtx, _ machine.Event) error {
	if !c.CanRefund {
		// FloCafe main/routes/refunds.ts:144 (requirePermission refunds.initiate)
		return machine.Reason{Code: "permission_denied", Message: "Insufficient permissions"}
	}
	if c.LateRefund && !c.OwnerPIN {
		// FloCafe main/routes/refunds.ts:306
		return machine.Reason{Code: "approver_pin_required", Message: "Owner PIN required to process a refund on a completed order"}
	}
	if c.CashRefund && !c.OpenSession {
		// FloCafe main/services/shift-session-gate.ts:117
		return machine.Reason{Code: "session_required", Message: "No open shift: open a shift before taking cash"}
	}
	return nil
}

// Item is the order_items.status machine. completed is a legacy read-only
// state: no FloCafe code writes it, but old rows may hold it. FloCafe allows
// refund, single cancel and bulk cancel from it.
var Item = machine.Def[ItemCtx]{
	ID:      "item",
	Initial: "pending",
	States:  []string{"pending", "preparing", "ready", "served", "completed", "cancelled", "voided", "void_adjustment", "refunded"},
	Legacy:  []string{"completed"},
	T: []machine.T[ItemCtx]{
		// KDS moves: any of the 4 kitchen statuses from any non-terminal state.
		// FloCafe main/routes/order-items.ts:103-115,328-333; main/routes/kds.ts:520-528,652-657;
		// main/services/kds.ts:579-595,687-692; main/kds-server.ts:820-830,974-983.
		{Event: "reset_pending", From: []string{"pending"}, To: "pending", Guard: guardItemKDS},
		// odd move: FloCafe main/routes/order-items.ts:328-333 (KDS accepts any status)
		{Event: "reset_pending", From: []string{"preparing"}, To: "pending", Guard: guardItemKDS},
		// odd move: FloCafe main/routes/order-items.ts:328-333 (KDS accepts any status)
		{Event: "reset_pending", From: []string{"ready"}, To: "pending", Guard: guardItemKDS},
		// odd move: FloCafe main/routes/order-items.ts:328-333 (KDS accepts any status)
		{Event: "reset_pending", From: []string{"served"}, To: "pending", Guard: guardItemKDS},
		{Event: "start_preparing", From: []string{"pending"}, To: "preparing", Guard: guardItemKDS},
		{Event: "start_preparing", From: []string{"preparing"}, To: "preparing", Guard: guardItemKDS},
		// odd move: FloCafe main/routes/kds.ts:652-657 (KDS accepts any status)
		{Event: "start_preparing", From: []string{"ready"}, To: "preparing", Guard: guardItemKDS},
		// odd move: FloCafe main/routes/kds.ts:652-657 (KDS accepts any status)
		{Event: "start_preparing", From: []string{"served"}, To: "preparing", Guard: guardItemKDS},
		// odd move: FloCafe main/services/kds.ts:687-692 (KDS accepts any status)
		{Event: "mark_ready", From: []string{"pending"}, To: "ready", Guard: guardItemKDS},
		{Event: "mark_ready", From: []string{"preparing"}, To: "ready", Guard: guardItemKDS},
		{Event: "mark_ready", From: []string{"ready"}, To: "ready", Guard: guardItemKDS},
		// odd move: FloCafe main/kds-server.ts:974-983 (KDS accepts any status)
		{Event: "mark_ready", From: []string{"served"}, To: "ready", Guard: guardItemKDS},
		// odd move: FloCafe main/routes/kds.ts:652-657 (KDS accepts any status)
		{Event: "serve", From: []string{"pending"}, To: "served", Guard: guardItemKDS},
		// odd move: FloCafe main/routes/kds.ts:652-657 (KDS accepts any status)
		{Event: "serve", From: []string{"preparing"}, To: "served", Guard: guardItemKDS},
		{Event: "serve", From: []string{"ready"}, To: "served", Guard: guardItemKDS},
		{Event: "serve", From: []string{"served"}, To: "served", Guard: guardItemKDS},

		// Single item cancel: orders.ts:1422 (pending or served ready-made).
		{Event: "cancel", From: []string{"pending"}, To: "cancelled", Guard: guardItemCancel},
		{Event: "cancel", From: []string{"served"}, To: "cancelled", Guard: guardItemCancel},
		// odd move: FloCafe main/routes/orders.ts:6478-6480,1422 (completed is not in the terminal list)
		{Event: "cancel", From: []string{"completed"}, To: "cancelled", Guard: guardItemCancel},
		// odd move: FloCafe main/routes/orders.ts:4178-4180 (bulk cancel all non-terminal)
		{Event: "cancel_all", From: []string{"pending"}, To: "cancelled"},
		// odd move: FloCafe main/routes/orders.ts:4178-4180 (bulk cancel all non-terminal)
		{Event: "cancel_all", From: []string{"preparing"}, To: "cancelled"},
		// odd move: FloCafe main/routes/orders.ts:4178-4180 (bulk cancel all non-terminal)
		{Event: "cancel_all", From: []string{"ready"}, To: "cancelled"},
		// odd move: FloCafe main/routes/orders.ts:4178-4180 (bulk cancel all non-terminal)
		{Event: "cancel_all", From: []string{"served"}, To: "cancelled"},
		// odd move: FloCafe main/routes/orders.ts:4178-4180 (NOT IN list excludes completed)
		{Event: "cancel_all", From: []string{"completed"}, To: "cancelled"},

		// Void a started item: main/routes/orders.ts:6595-6621,7103.
		{Event: "void", From: []string{"preparing"}, To: "voided", Guard: guardItemVoid},
		{Event: "void", From: []string{"ready"}, To: "voided", Guard: guardItemVoid},
		{Event: "void", From: []string{"served"}, To: "voided", Guard: guardItemVoid},

		// odd move: FloCafe main/routes/orders.ts:4117-4120 (order complete bulk serves)
		{Event: "serve_all", From: []string{"pending"}, To: "served"},
		// odd move: FloCafe main/routes/orders.ts:4117-4120 (order complete bulk serves)
		{Event: "serve_all", From: []string{"preparing"}, To: "served"},
		// odd move: FloCafe main/routes/orders.ts:4117-4120 (order complete bulk serves)
		{Event: "serve_all", From: []string{"ready"}, To: "served"},

		// odd move: FloCafe main/routes/orders.ts:7468 (restore resets status)
		{Event: "restore", From: []string{"cancelled"}, To: "pending", Guard: itemRestorePendingGuard},
		// odd move: FloCafe main/routes/orders.ts:7468 (restore resets status)
		{Event: "restore", From: []string{"cancelled"}, To: "served", Guard: itemRestoreServedGuard},

		// Refund eligible items (main/services/refund.ts:36,510,710).
		{Event: "refund", From: []string{"preparing"}, To: "refunded", Guard: guardItemRefund},
		{Event: "refund", From: []string{"ready"}, To: "refunded", Guard: guardItemRefund},
		{Event: "refund", From: []string{"served"}, To: "refunded", Guard: guardItemRefund},
		{Event: "refund", From: []string{"completed"}, To: "refunded", Guard: guardItemRefund},

		// odd move: FloCafe main/routes/orders.ts:6595 and main/services/refund.ts:675
		// insert adjustment rows already in void_adjustment; the house flow
		// inserts with the default status, calls Init, then moves here.
		{Event: "adjust", From: []string{"pending"}, To: "void_adjustment"},
	},
}

func itemRestorePendingGuard(c ItemCtx, e machine.Event) error {
	if err := guardItemRestore(c, e); err != nil {
		return err
	}
	return guardRestorePending(c, e)
}

func itemRestoreServedGuard(c ItemCtx, e machine.Event) error {
	if err := guardItemRestore(c, e); err != nil {
		return err
	}
	return guardRestoreServed(c, e)
}
