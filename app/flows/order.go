package flows

import "app/machine"

// OrderCtx holds the facts FloCafe's order status guards read.
type OrderCtx struct {
	Scheduled        bool // release_status is scheduled or blocked
	Unreleased       bool // scheduled order not released to the kitchen
	CollectedFunds   bool // any bill has collected funds
	InProgress       bool // order moved past pending or has items in progress
	PaymentSettled   bool // no unsettled payment blocks completion
	KitchenDelivered bool // no pending, preparing or ready kitchen items
	ManagerPIN       bool // a manager PIN was verified
	CanCancelItem    bool // actor has orders.item.cancel
}

func guardOrderReleased(c OrderCtx, _ machine.Event) error {
	if c.Unreleased {
		// FloCafe main/routes/orders.ts:3703,3940
		return machine.Reason{Code: "order_not_released", Message: "Scheduled order must be released to the kitchen before updating kitchen status."}
	}
	return nil
}

func guardOrderComplete(c OrderCtx, _ machine.Event) error {
	if err := guardOrderReleased(c, machine.Event{}); err != nil {
		return err
	}
	if (!c.PaymentSettled || !c.KitchenDelivered) && !c.ManagerPIN {
		// FloCafe main/routes/orders.ts:4036-4041
		return machine.Reason{Code: "manager_pin_required", Message: "Manager PIN required to complete an order with unsettled payment or undelivered kitchen items"}
	}
	return nil
}

func guardOrderCancel(c OrderCtx, _ machine.Event) error {
	if !c.CanCancelItem {
		// FloCafe main/routes/orders.ts:6490,6543
		return machine.Reason{Code: "permission_denied", Message: "Only owner or manager can cancel this item"}
	}
	if c.Scheduled && c.CollectedFunds {
		// FloCafe main/routes/orders.ts:3716,4007
		return machine.Reason{Code: "refund_required_before_cancel", Message: "Collected payment must be fully refunded before cancelling a scheduled order."}
	}
	if (c.InProgress || c.CollectedFunds) && !c.ManagerPIN {
		// FloCafe main/routes/orders.ts:4030
		return machine.Reason{Code: "manager_pin_required", Message: "Manager PIN required to cancel order in progress"}
	}
	return nil
}

func guardOrderCompleteSettled(c OrderCtx, _ machine.Event) error {
	if err := guardOrderReleased(c, machine.Event{}); err != nil {
		return err
	}
	if !c.PaymentSettled {
		// FloCafe main/routes/orders.ts:4036-4041
		return machine.Reason{Code: "unsettled_payment", Message: "Order payment is not settled"}
	}
	if !c.KitchenDelivered {
		// FloCafe main/routes/bills.ts:3406
		return machine.Reason{Code: "kitchen_undelivered", Message: "Kitchen items must be delivered before billing"}
	}
	return nil
}

func guardOrderSettleComplete(c OrderCtx, _ machine.Event) error {
	if err := guardOrderReleased(c, machine.Event{}); err != nil {
		return err
	}
	if !c.PaymentSettled {
		// FloCafe main/routes/orders.ts:4036-4041
		return machine.Reason{Code: "unsettled_payment", Message: "Order payment is not settled"}
	}
	return nil
}

// Order is the orders.status machine.
var Order = machine.Def[OrderCtx]{
	ID:      "order",
	Initial: "pending",
	States:  []string{"pending", "preparing", "ready", "served", "completed", "cancelled"},
	T: []machine.T[OrderCtx]{
		// User-driven status moves: exactly FloCafe VALID_TRANSITIONS.
		{Event: "prepare", From: []string{"pending"}, To: "preparing", Guard: guardOrderReleased},
		// odd move: FloCafe main/routes/orders.ts:3919-3926 (pending skip)
		{Event: "ready", From: []string{"pending"}, To: "ready", Guard: guardOrderReleased},
		{Event: "ready", From: []string{"preparing"}, To: "ready", Guard: guardOrderReleased},
		// odd move: FloCafe main/routes/orders.ts:3919-3926 (pending skip)
		{Event: "serve", From: []string{"pending"}, To: "served", Guard: guardOrderReleased},
		// odd move: FloCafe main/routes/orders.ts:3919-3926 (preparing skip)
		{Event: "serve", From: []string{"preparing"}, To: "served", Guard: guardOrderReleased},
		{Event: "serve", From: []string{"ready"}, To: "served", Guard: guardOrderReleased},
		// odd move: FloCafe main/routes/orders.ts:3919-3926 (pending skip)
		{Event: "complete", From: []string{"pending"}, To: "completed", Guard: guardOrderComplete},
		// odd move: FloCafe main/routes/orders.ts:3919-3926 (preparing skip)
		{Event: "complete", From: []string{"preparing"}, To: "completed", Guard: guardOrderComplete},
		// odd move: FloCafe main/routes/orders.ts:3919-3926 (ready skip)
		{Event: "complete", From: []string{"ready"}, To: "completed", Guard: guardOrderComplete},
		{Event: "complete", From: []string{"served"}, To: "completed", Guard: guardOrderComplete},
		{Event: "cancel", From: []string{"pending"}, To: "cancelled", Guard: guardOrderCancel},
		{Event: "cancel", From: []string{"preparing"}, To: "cancelled", Guard: guardOrderCancel},
		{Event: "cancel", From: []string{"ready"}, To: "cancelled", Guard: guardOrderCancel},
		{Event: "cancel", From: []string{"served"}, To: "cancelled", Guard: guardOrderCancel},

		// System moves (not FloCafe user status moves).
		// cancel_empty: the item route cancels the order when its last active item
		// is cancelled, with no PIN guard (FloCafe main/routes/orders.ts:6692).
		// completed stays refused like main/routes/orders.ts:6478-6505.
		{Event: "cancel_empty", From: []string{"pending"}, To: "cancelled"},
		{Event: "cancel_empty", From: []string{"preparing"}, To: "cancelled"},
		{Event: "cancel_empty", From: []string{"ready"}, To: "cancelled"},
		{Event: "cancel_empty", From: []string{"served"}, To: "cancelled"},

		// KDS reconciliation moves (FloCafe main/services/orders.ts:388-482).
		{Event: "reconcile_preparing", From: []string{"pending"}, To: "preparing", Guard: guardOrderReleased},
		// odd move: FloCafe main/services/orders.ts:470-476 (backward)
		{Event: "reconcile_preparing", From: []string{"ready"}, To: "preparing", Guard: guardOrderReleased},
		// odd move: FloCafe main/services/orders.ts:470-476 (backward)
		{Event: "reconcile_preparing", From: []string{"served"}, To: "preparing", Guard: guardOrderReleased},
		{Event: "reconcile_ready", From: []string{"pending"}, To: "ready", Guard: guardOrderReleased},
		{Event: "reconcile_ready", From: []string{"preparing"}, To: "ready", Guard: guardOrderReleased},
		// odd move: FloCafe main/services/orders.ts:449-460 (backward, clears served_at)
		{Event: "reconcile_ready", From: []string{"served"}, To: "ready", Guard: guardOrderReleased},
		{Event: "reconcile_served", From: []string{"pending"}, To: "served", Guard: guardOrderReleased},
		{Event: "reconcile_served", From: []string{"preparing"}, To: "served", Guard: guardOrderReleased},
		{Event: "reconcile_served", From: []string{"ready"}, To: "served", Guard: guardOrderReleased},

		// Automatic completion paths: served + settled (main/db.ts:12701) and
		// bill settlement (main/routes/bills.ts:3192).
		{Event: "complete_settled", From: []string{"pending"}, To: "completed", Guard: guardOrderCompleteSettled},
		{Event: "complete_settled", From: []string{"preparing"}, To: "completed", Guard: guardOrderCompleteSettled},
		{Event: "complete_settled", From: []string{"ready"}, To: "completed", Guard: guardOrderCompleteSettled},
		{Event: "complete_settled", From: []string{"served"}, To: "completed", Guard: guardOrderCompleteSettled},
		{Event: "settle_complete", From: []string{"pending"}, To: "completed", Guard: guardOrderSettleComplete},
		{Event: "settle_complete", From: []string{"preparing"}, To: "completed", Guard: guardOrderSettleComplete},
		{Event: "settle_complete", From: []string{"ready"}, To: "completed", Guard: guardOrderSettleComplete},
		{Event: "settle_complete", From: []string{"served"}, To: "completed", Guard: guardOrderSettleComplete},
	},
}
