package flows

// oddEdge is an edge that looks wrong in FloCafe but is kept to match the oracle.
type oddEdge struct {
	Flow  string
	From  string
	Event string
	To    string
	Ref   string
}

var oddEdges = []oddEdge{
	{"order", "pending", "ready", "ready", "FloCafe main/routes/orders.ts:3919-3926"},
	{"order", "pending", "serve", "served", "FloCafe main/routes/orders.ts:3919-3926"},
	{"order", "pending", "complete", "completed", "FloCafe main/routes/orders.ts:3919-3926"},
	{"order", "preparing", "serve", "served", "FloCafe main/routes/orders.ts:3919-3926"},
	{"order", "preparing", "complete", "completed", "FloCafe main/routes/orders.ts:3919-3926"},
	{"order", "ready", "complete", "completed", "FloCafe main/routes/orders.ts:3919-3926"},
	{"order", "ready", "reconcile_preparing", "preparing", "FloCafe main/services/orders.ts:470-476"},
	{"order", "served", "reconcile_preparing", "preparing", "FloCafe main/services/orders.ts:470-476"},
	{"order", "served", "reconcile_ready", "ready", "FloCafe main/services/orders.ts:449-460"},

	{"item", "preparing", "reset_pending", "pending", "FloCafe main/routes/order-items.ts:328-333"},
	{"item", "ready", "reset_pending", "pending", "FloCafe main/routes/order-items.ts:328-333"},
	{"item", "served", "reset_pending", "pending", "FloCafe main/routes/order-items.ts:328-333"},
	{"item", "ready", "start_preparing", "preparing", "FloCafe main/routes/kds.ts:652-657"},
	{"item", "served", "start_preparing", "preparing", "FloCafe main/routes/kds.ts:652-657"},
	{"item", "pending", "mark_ready", "ready", "FloCafe main/services/kds.ts:687-692"},
	{"item", "served", "mark_ready", "ready", "FloCafe main/kds-server.ts:974-983"},
	{"item", "pending", "serve", "served", "FloCafe main/routes/kds.ts:652-657"},
	{"item", "preparing", "serve", "served", "FloCafe main/routes/kds.ts:652-657"},
	{"item", "pending", "cancel_all", "cancelled", "FloCafe main/routes/orders.ts:4178-4180"},
	{"item", "preparing", "cancel_all", "cancelled", "FloCafe main/routes/orders.ts:4178-4180"},
	{"item", "ready", "cancel_all", "cancelled", "FloCafe main/routes/orders.ts:4178-4180"},
	{"item", "served", "cancel_all", "cancelled", "FloCafe main/routes/orders.ts:4178-4180"},
	{"item", "completed", "cancel", "cancelled", "FloCafe main/routes/orders.ts:6478-6480,1422"},
	{"item", "completed", "cancel_all", "cancelled", "FloCafe main/routes/orders.ts:4178-4180"},
	{"item", "pending", "serve_all", "served", "FloCafe main/routes/orders.ts:4117-4120"},
	{"item", "preparing", "serve_all", "served", "FloCafe main/routes/orders.ts:4117-4120"},
	{"item", "ready", "serve_all", "served", "FloCafe main/routes/orders.ts:4117-4120"},
	{"item", "cancelled", "restore", "pending", "FloCafe main/routes/orders.ts:7468"},
	{"item", "cancelled", "restore", "served", "FloCafe main/routes/orders.ts:7468"},
	{"item", "pending", "adjust", "void_adjustment", "FloCafe main/routes/orders.ts:6595"},

	{"bill", "paid", "recalc", "unpaid", "FloCafe main/routes/bills.ts:2065-2070"},
	{"cashsession", "open", "auto_close", "closed", "FloCafe main/routes/cash-sessions.ts:225-260"},
}
