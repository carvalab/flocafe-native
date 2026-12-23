import { Scroll, signal, Text, View } from "nsgo";
import { Select } from "nsgo/ui";
import { getOrder, listOrders, reprintTicket, searchOrders } from "app/orders";
import { applyOrderDiscount, cancelOrder, generateBill, payBillWithMethod, removeOrderItem } from "app/pos";
import { listPaymentMethods } from "app/payments";
import { createRefund } from "app/refunds";
import { listApprovers } from "app/staff";
import { listTables } from "app/store";
import { money, appDecimals, amountInput, refreshMoneyFormat } from "../ui/money";
import { currentUserID } from "../ui/session";
import { ErrorBanner, errorText } from "../ui/ErrorBanner";
import { look } from "../ui/look";
import { Button } from "../ui/Button";
import { Chip } from "../ui/Chip";
import { Field } from "../ui/Field";
import { ListRow } from "../ui/ListRow";
import { PageHeader } from "../ui/PageHeader";
import { Sheet } from "../ui/Sheet";

const ranges = [
  { id: "today", label: "Today" },
  { id: "7d", label: "7 days" },
  { id: "30d", label: "30 days" },
];

const statuses = [
  { value: "", label: "All statuses" },
  { value: "completed", label: "Completed" },
  { value: "pending", label: "Pending" },
  { value: "preparing", label: "Preparing" },
  { value: "ready", label: "Ready" },
  { value: "served", label: "Served" },
  { value: "cancelled", label: "Cancelled" },
];

const statusPill = (s: string) => {
  if (s === "completed" || s === "served" || s === "ready") return look.pill.success;
  if (s === "preparing") return look.pill.info;
  if (s === "cancelled") return look.pill.danger;
  return look.pill.warning;
};
const payPill = (s: string) => {
  if (s === "paid") return look.pill.success;
  if (s === "partial" || s === "partially_paid") return look.pill.warning;
  if (s === "refunded" || s === "partially_refunded") return look.pill.danger;
  return look.pill.neutral;
};

export function Orders() {
  refreshMoneyFormat();
  const dec = appDecimals();
  const range = signal("today");
  const status = signal("");
  const tableID = signal("");
  const orders = signal<any[]>([]);
  const cursor = signal("");
  const hasMore = signal(false);
  const detail = signal<any>(null);
  const tables = signal<any[]>([]);
  const error = signal("");
  const note = signal("");
  const discountType = signal("percentage");
  const discountValue = signal("");
  const discountReason = signal("");
  const actionPin = signal("");
  const approvers = signal<any[]>([]);
  const approverID = signal("");
  const refundAmount = signal("");
  const refundMethod = signal("cash");
  const refundReason = signal("");
  const refundOpen = signal(false);
  const cancelOpen = signal(false);
  const cancelReason = signal("");
  const actionStatus = signal("");
  const search = signal("");
  const payMethodKey = signal("cash");
  const payTendered = signal("");
  const paymentMethods = signal<any[]>([{ key: "cash", label: "Cash", method: "cash", methodID: 0 }]);

  const load = (reset: boolean) => {
    try {
      error.set("");
      const filter = {
        startDate: range(),
        endDate: "",
        status: status(),
        tableID: tableID(),
        cursor: reset ? "" : cursor(),
        limit: 20,
      };
      const page: any = search().trim() === ""
        ? listOrders(currentUserID(), filter)
        : searchOrders(currentUserID(), filter, search());
      const rows = page.orders || [];
      orders.set(reset ? rows : [...orders(), ...rows]);
      cursor.set(page.nextCursor || "");
      hasMore.set(Boolean(page.nextCursor));
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  const pick = (row: any) => {
    try {
      error.set("");
      note.set("");
      actionStatus.set("");
      discountReason.set("");
      discountValue.set("");
      actionPin.set("");
      refundReason.set("");
      refundOpen.set(false);
      cancelReason.set("");
      cancelOpen.set(false);
      const d: any = getOrder(currentUserID(), row.id);
      detail.set(d);
      const refunded = (d.refunds || []).reduce((sum: number, r: any) => sum + Number(r.amount || 0), 0);
      refundAmount.set(String(Math.max(0, Number(d.bill?.paidAmount || 0) - refunded).toFixed(dec)));
      payMethodKey.set("cash");
      payTendered.set(String(billDue(d)));
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  const reloadDetail = () => {
    const d = detail();
    if (!d) return;
    const fresh: any = getOrder(currentUserID(), d.id);
    detail.set(fresh);
    load(true);
    const refunded = (fresh.refunds || []).reduce((sum: number, r: any) => sum + Number(r.amount || 0), 0);
    refundAmount.set(String(Math.max(0, Number(fresh.bill?.paidAmount || 0) - refunded).toFixed(dec)));
  };

  const removeItem = (item: any) => {
    try {
      error.set("");
      const d = detail();
      const res: any = removeOrderItem(currentUserID(), d.id, item.id, "", "", actionPin());
      actionPin.set("");
      reloadDetail();
      actionStatus.set(res.status === "cancelled" ? "Order cancelled" : "Item removed");
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  const applyDiscount = () => {
    try {
      error.set("");
      const d = detail();
      const res: any = applyOrderDiscount(currentUserID(), d.id, discountType(), Number(discountValue() || "0"), discountReason(), "", actionPin(), !!d.couponCode);
      actionPin.set("");
      reloadDetail();
      actionStatus.set("Discount " + money(Number(res.discountAmount || 0), dec));
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  const selectedApproverID = () =>
    approvers().some((m: any) => m.id === approverID())
      ? approverID()
      : approvers().length === 1 ? approvers()[0].id : "";

  const submitRefund = () => {
    try {
      error.set("");
      const d = detail();
      const res: any = createRefund(currentUserID(), {
        billID: d.billID,
        orderItemID: 0,
        amount: Number(refundAmount() || "0"),
        method: refundMethod(),
        reason: refundReason(),
        approverID: selectedApproverID(),
        pin: actionPin(),
      });
      actionPin.set("");
      refundReason.set("");
      reloadDetail();
      actionStatus.set("Refunded " + money(Number(res.refund?.amount || 0), dec));
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  // FloCafe OrderDetailPanel.tsx:256: a cancel needs a manager PIN once the
  // order moved past pending, has items in progress, or has collected funds.
  const cancelNeedsPin = () => {
    const d = detail();
    if (!d) return false;
    if (d.status !== "pending") return true;
    if ((d.items || []).some((i: any) => ["preparing", "ready", "served", "completed"].includes(i.status))) return true;
    return Number(d.bill?.paidAmount ?? 0) > 0;
  };

  const submitCancel = () => {
    try {
      error.set("");
      const d = detail();
      cancelOrder(currentUserID(), d.id, cancelReason(), selectedApproverID(), actionPin());
      actionPin.set("");
      cancelReason.set("");
      cancelOpen.set(false);
      reloadDetail();
      actionStatus.set("Order cancelled");
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  const billDue = (d: any) => {
    const balance = Number(d?.bill?.balance ?? 0);
    if (balance > 0) return balance;
    return Math.max(0, Number(d?.total ?? 0) - Number(d?.bill?.paidAmount ?? 0));
  };

  const takePayment = () => {
    try {
      error.set("");
      const d = detail();
      if (!d) return;
      let billID = Number(d.billID || 0);
      if (billID === 0) {
        const generated: any = generateBill(currentUserID(), d.id);
        billID = generated.billID;
      }
      const sel = paymentMethods().find((m: any) => m.key === payMethodKey()) || paymentMethods()[0];
      const tender = sel.method === "cash" ? Number(payTendered() || "0") : 0;
      const paid: any = payBillWithMethod(currentUserID(), billID, sel.method, sel.methodID, tender);
      reloadDetail();
      actionStatus.set("Paid " + money(Number(paid.total || 0), dec));
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  const reprint = () => {
    try {
      error.set("");
      const d = detail();
      if (!d || !d.billID) return;
      const path = reprintTicket(currentUserID(), d.billID);
      note.set("Ticket sent · " + path);
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  try {
    if (tables().length === 0) tables.set(listTables());
  } catch (e: any) {
    error.set(errorText(e));
  }
  try {
    const list: any[] = listApprovers(currentUserID());
    approvers.set(list);
    const me = list.find((m: any) => m.id === currentUserID());
    approverID.set(me ? me.id : list.length === 1 ? list[0].id : "");
  } catch (e: any) {
    approvers.set([]);
  }
  try {
    const custom = listPaymentMethods(currentUserID())
      .filter((m: any) => m.active)
      .map((m: any) => ({ key: "custom-" + m.id, label: m.name, method: "custom", methodID: m.id }));
    paymentMethods.set([
      { key: "cash", label: "Cash", method: "cash", methodID: 0 },
      { key: "card", label: "Card", method: "card", methodID: 0 },
      ...custom,
    ]);
  } catch (e: any) {
    paymentMethods.set([{ key: "cash", label: "Cash", method: "cash", methodID: 0 }]);
  }
  if (orders().length === 0 && error() === "") load(true);

  const tableOptions = () => [
    { value: "", label: "All tables" },
    ...tables().map((t: any) => ({ value: t.id, label: "Table " + t.number })),
  ];

  const rowTestID = (o: any, i: number) => (i === 0 ? "order-latest" : "order-row-" + o.id);
  const refundable = () => detail()?.bill?.status === "paid" || detail()?.bill?.status === "partially_refunded";

  return (
    <View testID="orders-screen" class="flex-1 gap-4">
      <If when={detail() === null}>
        <PageHeader testID="orders-title">Orders</PageHeader>
        <View class="flex-row items-center justify-end gap-2">
          <Each of={ranges} key={(r: any) => r.id}>
            {(r: any) => (
              <Chip
                testID={"orders-range-" + r().id}
                accessibilityLabel={"Show " + r().label}
                selected={range() === r().id}
                onPress={() => {
                  range.set(r().id);
                  load(true);
                }}
              >
                {r().label}
              </Chip>
            )}
          </Each>
        </View>
      </If>
      <If when={detail() !== null}>
        <PageHeader testID="order-detail-number">{detail()?.orderNumber}</PageHeader>
      </If>

      <If when={error() !== ""}>
        <ErrorBanner testID="orders-error" text={error()} />
      </If>

      <If when={detail() === null}>
        <View class="flex-1 gap-3">
          <Field
            label="Search orders"
            testID="orders-search"
            value={search()}
            placeholder="Search order number, name or phone"
            onChange={({ value }: any) => {
              search.set(value);
              load(true);
            }}
          />
          <View class="flex-row gap-3">
            <View class="flex-1 gap-1">
              <Text class={"text-sm font-medium " + look.text.secondary}>Status</Text>
              <Select
                style={{ height: 44, fontSize: 16 } as any}
                accessibilityLabel="Status"
                testID="orders-status"
                options={statuses}
                value={status()}
                onChange={({ value }: any) => {
                  status.set(value);
                  load(true);
                }}
              />
            </View>
            <View class="flex-1 gap-1">
              <Text class={"text-sm font-medium " + look.text.secondary}>Table</Text>
              <Select
                style={{ height: 44, fontSize: 16 } as any}
                accessibilityLabel="Table"
                testID="orders-table"
                options={tableOptions()}
                value={tableID()}
                onChange={({ value }: any) => {
                  tableID.set(value);
                  load(true);
                }}
              />
            </View>
          </View>
          <If when={orders().length === 0}>
            <Text testID="orders-empty" class={"text-base " + look.text.secondary}>
              No orders match these filters.
            </Text>
          </If>
          <Scroll class="flex-1">
            <View class="max-w-4xl gap-3 pb-6">
              <If when={orders().length > 0}>
              <View class={"overflow-hidden " + look.card}>
                <Each
                  of={orders().map((o: any, i: number) => ({ ...o, rowTestID: rowTestID(o, i) }))}
                  key={(o: any) => o.id}
                >
                  {(o: any, i: any) => (
                    <View>
                      <If when={i() > 0}>
                        <View class={"mx-4 " + look.separator} />
                      </If>
                      <ListRow
                        testID={o().rowTestID}
                        accessibilityLabel={"Order " + o().orderNumber}
                        onPress={() => pick(o())}
                      >
                        <View class="flex-1 gap-1">
                          <View class="flex-row items-center justify-between gap-2">
                            <Text class={"text-base font-medium " + look.text.primary}>
                              {o().orderNumber}
                            </Text>
                            <Text class={"text-base font-semibold tabular-nums " + look.text.primary}>
                              {money(o().total)}
                            </Text>
                          </View>
                          <View class="flex-row items-center justify-between gap-2">
                            <View class="flex-row items-center gap-1">
                              <Text class={"text-sm " + look.text.secondary}>
                                {(o().tableName ? "Table " + o().tableName + " · " : "")}
                              </Text>
                              <Text class={"rounded-full px-2 py-0.5 text-xs font-medium " + statusPill(o().status)}>
                                {o().status}
                              </Text>
                            </View>
                            <View class="flex-row items-center gap-1">
                              <Text class={"text-sm " + look.text.secondary}>{o().createdAt.slice(0, 16)}</Text>
                              <Text class={"text-sm " + look.text.secondary}>·</Text>
                              <Text class={"rounded-full px-2 py-0.5 text-xs font-medium " + payPill(o().paymentStatus)}>
                                {o().paymentStatus || "unpaid"}
                              </Text>
                            </View>
                          </View>
                        </View>
                      </ListRow>
                    </View>
                  )}
                </Each>
              </View>
              </If>
              <If when={hasMore()}>
                <Button variant="secondary" testID="orders-more" accessibilityLabel="Load more" onPress={() => load(false)}>
                  Load more
                </Button>
              </If>
            </View>
          </Scroll>
        </View>
      </If>

      <If when={detail() !== null}>
        <View testID="order-detail" class={"flex-1 gap-4 p-5 " + look.card}>
          <View class="flex-row items-center justify-between gap-3">
            <Button
              variant="secondary"
              testID="orders-back"
              accessibilityLabel="Back to orders"
              onPress={() => {
                note.set("");
                refundOpen.set(false);
                detail.set(null);
              }}
            >
              Back
            </Button>
            <View class="flex-row items-center gap-2">
              <If when={detail()?.status !== "completed" && detail()?.status !== "cancelled"}>
                <Button
                  variant="secondary"
                  testID="order-cancel-open"
                  accessibilityLabel="Cancel order"
                  onPress={() => {
                    error.set("");
                    actionPin.set("");
                    cancelReason.set("");
                    cancelOpen.set(true);
                  }}
                >
                  Cancel order
                </Button>
              </If>
              <If when={refundable()}>
                <Button variant="secondary" testID="refund-open" accessibilityLabel="Refund" onPress={() => refundOpen.set(true)}>
                  Refund
                </Button>
              </If>
              <Button variant="secondary" testID="orders-reprint" accessibilityLabel="Reprint ticket" onPress={reprint}>
                Reprint ticket
              </Button>
            </View>
          </View>
          <Text class={"text-sm " + look.text.secondary}>
            {(detail()?.tableName ? "Table " + detail().tableName + " · " : "") +
              detail()?.status +
              " · " +
              detail()?.createdAt.slice(0, 16)}
          </Text>
          <If when={detail()?.status === "cancelled"}>
            <Text testID="order-cancelled-banner" class={"text-sm " + look.text.secondary}>
              {"Cancelled " + String(detail()?.cancelledAt || "").slice(0, 16) +
                (detail()?.cancellationReason ? " · " + detail()?.cancellationReason : "")}
            </Text>
          </If>
          <If when={note() !== ""}>
            <Text testID="orders-reprint-note" class={"text-sm " + look.text.secondary}>
              {note()}
            </Text>
          </If>
          <If when={actionStatus() !== ""}>
            <Text testID="order-action-status" class={"text-sm " + look.accent.text}>
              {actionStatus()}
            </Text>
          </If>
          <If when={error() !== ""}>
            <ErrorBanner testID="order-action-error" text={error()} />
          </If>
          <Scroll class="flex-1">
            <View class="gap-4 pb-4">
              <View class={"overflow-hidden " + look.card}>
                <Each
                  of={(detail()?.items || []).map((it: any, i: number) => ({ ...it, rowKey: i }))}
                  key={(it: any) => it.rowKey}
                >
                  {(it: any, i: any) => (
                    <View>
                      <If when={i() > 0}>
                        <View class={"mx-4 " + look.separator} />
                      </If>
                      <View class="flex-row items-center justify-between gap-3 px-4 py-3">
                        <Text class={"flex-1 text-base " + look.text.primary}>
                          {String(it().quantity)} × {it().productName}
                          {it().status && it().status !== "pending" ? " · " + it().status : ""}
                        </Text>
                        <Text class={"text-base font-medium tabular-nums " + look.text.primary}>{money(it().total, dec)}</Text>
                        <If when={
                          detail()?.bill?.status !== "paid" &&
                          detail()?.bill?.status !== "partially_refunded" &&
                          detail()?.bill?.status !== "refunded" &&
                          it().status !== "cancelled" && it().status !== "voided" &&
                          it().status !== "void_adjustment" && it().status !== "refunded"
                        }>
                          <Button
                            variant="plain"
                            testID={"order-item-remove-" + it().id}
                            accessibilityLabel="Remove item"
                            onPress={() => removeItem(it())}
                          >
                            <Text class={"text-base " + look.text.danger}>
                              {it().status === "preparing" || it().status === "ready" || it().status === "served" ? "Void" : "Remove"}
                            </Text>
                          </Button>
                        </If>
                      </View>
                    </View>
                  )}
                </Each>
              </View>
              <View class="gap-2">
                <View class={look.separator} />
                <View class="flex-row justify-between gap-3">
                  <Text class={"text-sm " + look.text.secondary}>Bill</Text>
                  <Text testID="order-detail-bill" class={"text-sm tabular-nums " + look.text.primary}>
                    {(detail()?.bill?.billNumber || "—") + " · " + (detail()?.bill?.status || "unpaid")}
                  </Text>
                </View>
                <View class="flex-row justify-between gap-3">
                  <Text class={"text-sm " + look.text.secondary}>Paid</Text>
                  <Text class={"text-sm tabular-nums " + look.text.primary}>
                    {money(detail()?.bill?.paidAmount ?? 0, dec)} / {money(detail()?.total ?? 0, dec)}
                  </Text>
                </View>
                <View class="flex-row justify-between gap-3">
                  <Text class={"text-sm " + look.text.secondary}>Tax</Text>
                  <Text class={"text-sm tabular-nums " + look.text.primary}>
                    {money(detail()?.taxAmount ?? 0, dec)}
                  </Text>
                </View>
                <View class="flex-row justify-between gap-3">
                  <Text class={"text-sm " + look.text.secondary}>Discount</Text>
                  <Text class={"text-sm tabular-nums " + look.text.primary}>
                    {money(detail()?.discountAmount ?? 0, dec)}
                  </Text>
                </View>
              </View>
              <If when={
                (detail()?.billID > 0 ||
                  ["pending", "preparing", "ready", "served"].includes(detail()?.status || "")) &&
                detail()?.bill?.status !== "paid" &&
                detail()?.bill?.status !== "partially_refunded" &&
                detail()?.bill?.status !== "refunded"
              }>
                <View class={"gap-3 p-4 " + look.card}>
                  <Text class={"text-base font-semibold " + look.text.primary}>Take payment</Text>
                  <View class="flex-row flex-wrap gap-2">
                    <Each of={paymentMethods()} key={(m: any) => m.key}>
                      {(m: any) => (
                        <Chip
                          testID={"take-payment-method-" + m().key}
                          accessibilityLabel={"Take payment by " + m().label}
                          selected={payMethodKey() === m().key}
                          onPress={() => payMethodKey.set(m().key)}
                        >
                          {m().label}
                        </Chip>
                      )}
                    </Each>
                  </View>
                  <If when={payMethodKey() === "cash"}>
                    <Field
                      label="Cash tendered"
                      testID="take-payment-tendered"
                      value={payTendered()}
                      placeholder={String(billDue(detail()))}
                      keyboardType="decimal-pad"
                      onChange={({ value }: any) => payTendered.set(value)}
                    />
                  </If>
                  <Button variant="primary" testID="take-payment" accessibilityLabel="Take payment" onPress={takePayment}>
                    {"Take payment " + money(billDue(detail()), dec)}
                  </Button>
                </View>
              </If>
              <If when={
                detail()?.bill?.status !== "paid" &&
                detail()?.bill?.status !== "partially_refunded" &&
                detail()?.bill?.status !== "refunded"
              }>
                <View class={"gap-3 p-4 " + look.card}>
                  <Text class={"text-base font-semibold " + look.text.primary}>Order discount</Text>
                  <If when={!!detail()?.couponCode}>
                    <View class={"rounded-lg p-3 " + look.warning.box}>
                      <Text testID="order-discount-coupon" class={"text-sm " + look.warning.text}>
                        {"This order has coupon " + (detail()?.couponCode ?? "") + ". A manual discount replaces it."}
                      </Text>
                    </View>
                  </If>
                  <View class="flex-row items-end gap-2">
                    <Chip
                      testID="order-discount-pct"
                      accessibilityLabel="Percentage discount"
                      selected={discountType() === "percentage"}
                      onPress={() => discountType.set("percentage")}
                    >
                      %
                    </Chip>
                    <Chip
                      testID="order-discount-amt"
                      accessibilityLabel="Amount discount"
                      selected={discountType() === "amount"}
                      onPress={() => discountType.set("amount")}
                    >
                      Amt
                    </Chip>
                    <View class="flex-1">
                      <Field
                        label="Discount value"
                        testID="order-discount-value"
                        value={discountValue()}
                        placeholder="0"
                        keyboardType="decimal-pad"
                        onChange={({ value }: any) => discountValue.set(value)}
                      />
                    </View>
                  </View>
                  <Field
                    label="Discount reason"
                    testID="order-discount-reason"
                    value={discountReason()}
                    placeholder="Reason (optional)"
                    onChange={({ value }: any) => discountReason.set(value)}
                  />
                  <Field
                    label="Manager PIN"
                    testID="order-action-pin"
                    value={actionPin()}
                    placeholder="Manager PIN"
                    keyboardType="number-pad"
                    onChange={({ value }: any) => actionPin.set(value)}
                  />
                  <Button variant="primary" testID="order-discount-apply" accessibilityLabel="Apply discount" onPress={applyDiscount}>
                    Apply discount
                  </Button>
                </View>
              </If>
            </View>
          </Scroll>
        </View>
      </If>

      <Sheet
        open={cancelOpen() && detail() !== null}
        onClose={() => cancelOpen.set(false)}
        title="Cancel order"
        testID="cancel-order-sheet"
        closeTestID="cancel-order-close"
      >
        <View testID="cancel-order-panel" class="gap-3">
          <Text class={"text-base " + look.text.secondary}>The order totals stay on record.</Text>
          <Field
            label="Cancellation reason"
            testID="cancel-order-reason"
            value={cancelReason()}
            placeholder="Reason (optional)"
            onChange={({ value }: any) => cancelReason.set(value)}
          />
          <If when={cancelNeedsPin()}>
            <Field
              label="Manager PIN"
              testID="cancel-order-pin"
              value={actionPin()}
              placeholder="Manager PIN"
              keyboardType="number-pad"
              onChange={({ value }: any) => actionPin.set(value)}
            />
          </If>
          <Button variant="destructive" testID="cancel-order-confirm" accessibilityLabel="Cancel order" onPress={submitCancel}>
            Cancel order
          </Button>
        </View>
      </Sheet>

      <Sheet
        open={refundOpen() && refundable()}
        onClose={() => {
          refundOpen.set(false);
        }}
        title="Refund"
        testID="refund-sheet"
        closeTestID="refund-cancel"
      >
        <View testID="refund-panel" class="gap-3">
          <View class="flex-row gap-2">
            <Chip
              testID="refund-method-cash"
              accessibilityLabel="Cash"
              selected={refundMethod() === "cash"}
              onPress={() => refundMethod.set("cash")}
            >
              Cash
            </Chip>
            <Chip
              testID="refund-method-card"
              accessibilityLabel="Card"
              selected={refundMethod() === "card"}
              onPress={() => refundMethod.set("card")}
            >
              Card
            </Chip>
          </View>
          <Field
            label="Refund amount"
            testID="refund-amount"
            value={refundAmount()}
            placeholder="Amount"
            keyboardType="decimal-pad"
            onChange={({ value }: any) => refundAmount.set(amountInput(value, dec))}
          />
          <Field
            label="Refund reason"
            testID="refund-reason"
            value={refundReason()}
            placeholder="Reason"
            onChange={({ value }: any) => refundReason.set(value)}
          />
          <If when={approvers().length > 1}>
            <Text class={"text-sm font-medium " + look.text.secondary}>Approver</Text>
            <Select
              style={{ height: 44, fontSize: 16 } as any}
              accessibilityLabel="Approver"
              testID="refund-approver"
              options={approvers().map((m: any) => ({ value: m.id, label: m.name + " (" + m.role + ")" }))}
              value={selectedApproverID()}
              onChange={({ value }: any) => approverID.set(value)}
            />
          </If>
          <If when={approvers().length === 1}>
            <Text testID="refund-approver-name" class={"text-base " + look.text.secondary}>
              {"Approver: " + approvers()[0].name}
            </Text>
          </If>
          <If when={approvers().length === 0}>
            <Text testID="refund-approver-none" class={"text-base " + look.text.danger}>
              No active owner or manager with a PIN
            </Text>
          </If>
          <Field
            label="Approver PIN"
            testID="refund-pin"
            value={actionPin()}
            placeholder="Approver PIN"
            keyboardType="number-pad"
            onChange={({ value }: any) => actionPin.set(value)}
          />
          <Button variant="primary" testID="refund-apply" accessibilityLabel="Refund" onPress={submitRefund}>
            Refund
          </Button>
          <Each of={detail()?.refunds || []} key={(r: any) => r.id}>
            {(r: any) => (
              <View class="flex-row justify-between gap-3">
                <Text class={"text-sm " + look.text.secondary}>{r().method + " · " + (r().reason || "refund")}</Text>
                <Text testID={"refund-row-" + r().id} class={"text-sm tabular-nums " + look.text.primary}>{money(r().amount, dec)}</Text>
              </View>
            )}
          </Each>
        </View>
      </Sheet>
    </View>
  );
}
