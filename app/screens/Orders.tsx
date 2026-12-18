import { Scroll, signal, Text, View } from "nsgo";
import { Input } from "nsgo/base";
import { Button, Select, Sheet } from "nsgo/ui";
import { getOrder, listOrders, reprintTicket, searchOrders } from "app/orders";
import { applyOrderDiscount, cancelOrder, generateBill, payBillWithMethod, removeOrderItem } from "app/pos";
import { listPaymentMethods } from "app/payments";
import { createRefund } from "app/refunds";
import { listApprovers } from "app/staff";
import { listTables } from "app/store";
import { money, appDecimals, amountInput, refreshMoneyFormat } from "../ui/money";
import { currentUserID } from "../ui/session";
import { ErrorBanner, errorText } from "../ui/ErrorBanner";
import { DialogIn } from "../ui/motion";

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
      const res: any = applyOrderDiscount(currentUserID(), d.id, discountType(), Number(discountValue() || "0"), discountReason(), "", actionPin());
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
    <View testID="orders-screen" class="flex-1 gap-3">
      <View class="flex-row items-center justify-end gap-2">
        <Each of={ranges} key={(r: any) => r.id}>
          {(r: any) => (
            <Button
              testID={"orders-range-" + r().id}
              text={r().label}
              variant={range() === r().id ? "primary" : "secondary"}
              style={{ height: 48 }}
              textStyle={{ fontSize: 16 } as any}
              onPress={() => {
                range.set(r().id);
                load(true);
              }}
            />
          )}
        </Each>
      </View>

      <If when={error() !== ""}>
        <ErrorBanner testID="orders-error" text={error()} />
      </If>

      <If when={detail() === null}>
        <View class="flex-1 gap-3">
          <Input
            testID="orders-search"
            value={search()}
            placeholder="Search order number, name or phone"
            class="rounded-lg bg-zinc-100 px-4 py-3 text-base dark:bg-zinc-800"
            onChange={({ value }: any) => {
              search.set(value);
              load(true);
            }}
          />
          <View class="flex-row gap-3">
            <View class="flex-1 gap-1">
              <Text class="text-base text-zinc-500">Status</Text>
              <Select
                style={{ height: 48, fontSize: 16 } as any}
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
              <Text class="text-base text-zinc-500">Table</Text>
              <Select
                style={{ height: 48, fontSize: 16 } as any}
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
            <Text testID="orders-empty" class="text-base text-zinc-500">
              No orders match these filters.
            </Text>
          </If>
          <Scroll class="flex-1">
            <View class="max-w-4xl gap-3 pb-6">
              <Each
                of={orders().map((o: any, i: number) => ({ ...o, rowTestID: rowTestID(o, i) }))}
                key={(o: any) => o.id}
              >
                {(o: any) => (
                  <View
                    role="button"
                    testID={o().rowTestID}
                    accessibilityLabel={"Order " + o().orderNumber}
                    onPress={() => pick(o())}
                    class="min-h-16 gap-1 rounded-xl border border-zinc-200 px-4 py-3 active:bg-zinc-100 dark:border-zinc-800 dark:active:bg-zinc-900"
                  >
                    <View class="flex-row items-center justify-between">
                      <Text class="text-xl font-medium text-zinc-900 dark:text-zinc-100">
                        {o().orderNumber}
                      </Text>
                      <Text class="text-xl font-semibold text-zinc-900 dark:text-zinc-100">
                        {money(o().total)}
                      </Text>
                    </View>
                    <View class="flex-row items-center justify-between">
                      <Text class="text-sm text-zinc-500">
                        {(o().tableName ? "Table " + o().tableName + " · " : "") + o().status}
                      </Text>
                      <Text class="text-sm text-zinc-500">
                        {o().createdAt.slice(0, 16)} · {o().paymentStatus || "unpaid"}
                      </Text>
                    </View>
                  </View>
                )}
              </Each>
              <If when={hasMore()}>
                <Button
                  testID="orders-more"
                  text="Load more"
                  variant="secondary"
                  style={{ height: 48 }}
                  textStyle={{ fontSize: 16 } as any}
                  onPress={() => load(false)}
                />
              </If>
            </View>
          </Scroll>
        </View>
      </If>

      <If when={detail() !== null}>
        <View testID="order-detail" class="max-w-4xl flex-1 gap-3 rounded-2xl border border-zinc-200 p-5 dark:border-zinc-800">
          <View class="flex-row items-center justify-between">
            <View
              role="button"
              testID="orders-back"
              accessibilityLabel="Back to orders"
              onPress={() => {
                note.set("");
                refundOpen.set(false);
                detail.set(null);
              }}
              class="min-h-11 justify-center rounded-lg px-4 py-3 active:bg-zinc-100 dark:active:bg-zinc-800"
            >
              <Text class="text-base text-zinc-600 dark:text-zinc-300">Back</Text>
            </View>
            <Text testID="order-detail-number" class="text-2xl font-semibold text-zinc-900 dark:text-zinc-100">
              {detail()?.orderNumber}
            </Text>
            <View class="flex-row items-center gap-2">
              <If when={detail()?.status !== "completed" && detail()?.status !== "cancelled"}>
                <Button
                  testID="order-cancel-open"
                  text="Cancel order"
                  variant="secondary"
                  style={{ height: 48 }}
                  textStyle={{ fontSize: 16 } as any}
                  onPress={() => {
                    error.set("");
                    actionPin.set("");
                    cancelReason.set("");
                    cancelOpen.set(true);
                  }}
                />
              </If>
              <If when={refundable()}>
                <Button
                  testID="refund-open"
                  text="Refund"
                  variant="secondary"
                  style={{ height: 48 }}
                  textStyle={{ fontSize: 16 } as any}
                  onPress={() => refundOpen.set(true)}
                />
              </If>
              <Button
                testID="orders-reprint"
                text="Reprint ticket"
                variant="secondary"
                style={{ height: 48 }}
                textStyle={{ fontSize: 16 } as any}
                onPress={reprint}
              />
            </View>
          </View>
          <Text class="text-base text-zinc-500">
            {(detail()?.tableName ? "Table " + detail().tableName + " · " : "") +
              detail()?.status +
              " · " +
              detail()?.createdAt.slice(0, 16)}
          </Text>
          <If when={detail()?.status === "cancelled"}>
            <Text testID="order-cancelled-banner" class="text-base text-zinc-600 dark:text-zinc-300">
              {"Cancelled " + String(detail()?.cancelledAt || "").slice(0, 16) +
                (detail()?.cancellationReason ? " · " + detail()?.cancellationReason : "")}
            </Text>
          </If>
          <If when={note() !== ""}>
            <Text testID="orders-reprint-note" class="text-sm text-zinc-500">
              {note()}
            </Text>
          </If>
          <If when={actionStatus() !== ""}>
            <Text testID="order-action-status" class="text-sm text-zinc-600 dark:text-zinc-300">
              {actionStatus()}
            </Text>
          </If>
          <If when={error() !== ""}>
        <ErrorBanner testID="order-action-error" text={error()} />
      </If>
          <Scroll class="flex-1">
            <View class="gap-2 pb-4">
              <Each
                of={(detail()?.items || []).map((it: any, i: number) => ({ ...it, rowKey: i }))}
                key={(it: any) => it.rowKey}
              >
                {(it: any) => (
                  <View class="flex-row items-center justify-between gap-2">
                    <Text class="flex-1 text-lg text-zinc-700 dark:text-zinc-300">
                      {String(it().quantity)} × {it().productName}
                      {it().status && it().status !== "pending" ? " · " + it().status : ""}
                    </Text>
                    <Text class="text-lg text-zinc-900 dark:text-zinc-100">{money(it().total, dec)}</Text>
                    <If when={
                      detail()?.bill?.status !== "paid" &&
                      detail()?.bill?.status !== "partially_refunded" &&
                      detail()?.bill?.status !== "refunded" &&
                      it().status !== "cancelled" && it().status !== "voided" &&
                      it().status !== "void_adjustment" && it().status !== "refunded"
                    }>
                      <View
                        role="button"
                        testID={"order-item-remove-" + it().id}
                        accessibilityLabel="Remove item"
                        onPress={() => removeItem(it())}
                        class="min-h-11 justify-center rounded-lg px-3 py-2 active:bg-zinc-100 dark:active:bg-zinc-800"
                      >
                        <Text class="text-base text-red-600">
                          {it().status === "preparing" || it().status === "ready" || it().status === "served" ? "Void" : "Remove"}
                        </Text>
                      </View>
                    </If>
                  </View>
                )}
              </Each>
              <View class="gap-1 border-t border-zinc-200 pt-2 dark:border-zinc-800">
                <View class="flex-row justify-between">
                  <Text class="text-base text-zinc-500">Bill</Text>
                  <Text testID="order-detail-bill" class="text-base text-zinc-900 dark:text-zinc-100">
                    {(detail()?.bill?.billNumber || "—") + " · " + (detail()?.bill?.status || "unpaid")}
                  </Text>
                </View>
                <View class="flex-row justify-between">
                  <Text class="text-base text-zinc-500">Paid</Text>
                  <Text class="text-base text-zinc-900 dark:text-zinc-100">
                    {money(detail()?.bill?.paidAmount ?? 0, dec)} / {money(detail()?.total ?? 0, dec)}
                  </Text>
                </View>
                <View class="flex-row justify-between">
                  <Text class="text-base text-zinc-500">Tax</Text>
                  <Text class="text-base text-zinc-900 dark:text-zinc-100">
                    {money(detail()?.taxAmount ?? 0, dec)}
                  </Text>
                </View>
                <View class="flex-row justify-between">
                  <Text class="text-base text-zinc-500">Discount</Text>
                  <Text class="text-base text-zinc-900 dark:text-zinc-100">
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
                <View class="gap-2 rounded-xl border border-zinc-200 p-4 dark:border-zinc-800">
                  <Text class="text-base font-medium text-zinc-900 dark:text-zinc-100">Take payment</Text>
                  <View class="flex-row flex-wrap gap-2">
                    <Each of={paymentMethods()} key={(m: any) => m.key}>
                      {(m: any) => (
                        <View
                          role="button"
                          testID={"take-payment-method-" + m().key}
                          accessibilityLabel={"Take payment by " + m().label}
                          onPress={() => payMethodKey.set(m().key)}
                          class={
                            payMethodKey() === m().key
                              ? "rounded-full bg-zinc-900 px-5 py-3 dark:bg-zinc-100"
                              : "rounded-full bg-zinc-100 px-5 py-3 dark:bg-zinc-800"
                          }
                        >
                          <Text class={payMethodKey() === m().key ? "text-base text-white dark:text-zinc-900" : "text-base text-zinc-700 dark:text-zinc-200"}>
                            {m().label}
                          </Text>
                        </View>
                      )}
                    </Each>
                  </View>
                  <If when={payMethodKey() === "cash"}>
                    <Input
                      testID="take-payment-tendered"
                      value={payTendered()}
                      placeholder={String(billDue(detail()))}
                      keyboardType="decimal-pad"
                      class="rounded-lg bg-zinc-100 px-3 py-3 text-base dark:bg-zinc-800"
                      onChange={({ value }: any) => payTendered.set(value)}
                    />
                  </If>
                  <Button
                    testID="take-payment"
                    text={"Take payment " + money(billDue(detail()), dec)}
                    style={{ height: 48 }}
                    textStyle={{ fontSize: 16 } as any}
                    onPress={takePayment}
                  />
                </View>
              </If>
              <If when={
                detail()?.bill?.status !== "paid" &&
                detail()?.bill?.status !== "partially_refunded" &&
                detail()?.bill?.status !== "refunded"
              }>
                <View class="gap-2 rounded-xl border border-zinc-200 p-4 dark:border-zinc-800">
                  <Text class="text-base font-medium text-zinc-900 dark:text-zinc-100">Order discount</Text>
                  <View class="flex-row items-center gap-2">
                    <Button
                      testID="order-discount-pct"
                      text="%"
                      variant={discountType() === "percentage" ? "primary" : "secondary"}
                      style={{ height: 44 }}
                      textStyle={{ fontSize: 16 } as any}
                      onPress={() => discountType.set("percentage")}
                    />
                    <Button
                      testID="order-discount-amt"
                      text="Amt"
                      variant={discountType() === "amount" ? "primary" : "secondary"}
                      style={{ height: 44 }}
                      textStyle={{ fontSize: 16 } as any}
                      onPress={() => discountType.set("amount")}
                    />
                    <Input
                      testID="order-discount-value"
                      value={discountValue()}
                      placeholder="0"
                      keyboardType="decimal-pad"
                      class="flex-1 rounded-lg bg-zinc-100 px-3 py-2 text-base dark:bg-zinc-800"
                      onChange={({ value }: any) => discountValue.set(value)}
                    />
                  </View>
                  <Input
                    testID="order-discount-reason"
                    value={discountReason()}
                    placeholder="Reason (optional)"
                    class="rounded-lg bg-zinc-100 px-3 py-2 text-base dark:bg-zinc-800"
                    onChange={({ value }: any) => discountReason.set(value)}
                  />
                  <Input
                    testID="order-action-pin"
                    value={actionPin()}
                    placeholder="Manager PIN"
                    keyboardType="number-pad"
                    class="rounded-lg bg-zinc-100 px-3 py-2 text-base dark:bg-zinc-800"
                    onChange={({ value }: any) => actionPin.set(value)}
                  />
                  <Button
                    testID="order-discount-apply"
                    text="Apply discount"
                    style={{ height: 48 }}
                    textStyle={{ fontSize: 16 } as any}
                    onPress={applyDiscount}
                  />
                </View>
              </If>
            </View>
          </Scroll>
        </View>
      </If>

      <Sheet
        testID="cancel-order-sheet"
        accessibilityLabel="Cancel order"
        open={cancelOpen() && detail() !== null}
        onClose={() => cancelOpen.set(false)}
      >
        <If when={cancelOpen() && detail() !== null}>
          <DialogIn testID="cancel-order-panel" class="w-full max-w-lg gap-3 self-center pb-2">
          <View class="flex-row items-center justify-between">
            <Text class="text-2xl font-semibold text-zinc-900 dark:text-zinc-100">Cancel order</Text>
            <View
              role="button"
              testID="cancel-order-close"
              accessibilityLabel="Close cancel order"
              onPress={() => cancelOpen.set(false)}
              class="h-11 w-11 items-center justify-center rounded-full bg-zinc-100 active:bg-zinc-200 dark:bg-zinc-800"
            >
              <Text class="text-xl text-zinc-600 dark:text-zinc-300">×</Text>
            </View>
          </View>
          <Text class="text-base text-zinc-500">The order totals stay on record.</Text>
          <Input
            testID="cancel-order-reason"
            value={cancelReason()}
            placeholder="Reason (optional)"
            class="rounded-lg bg-zinc-100 px-3 py-3 text-base dark:bg-zinc-800"
            onChange={({ value }: any) => cancelReason.set(value)}
          />
          <If when={cancelNeedsPin()}>
            <Input
              testID="cancel-order-pin"
              value={actionPin()}
              placeholder="Manager PIN"
              keyboardType="number-pad"
              class="rounded-lg bg-zinc-100 px-3 py-3 text-base dark:bg-zinc-800"
              onChange={({ value }: any) => actionPin.set(value)}
            />
          </If>
          <Button
            testID="cancel-order-confirm"
            text="Cancel order"
            style={{ height: 48 }}
            textStyle={{ fontSize: 16 } as any}
            onPress={submitCancel}
          />
        </DialogIn>
        </If>
      </Sheet>

      <Sheet
        testID="refund-sheet"
        accessibilityLabel="Refund"
        open={refundOpen() && refundable()}
        onClose={() => {
          refundOpen.set(false);
        }}
      >
        <If when={refundOpen() && Boolean(refundable())}>
          <DialogIn testID="refund-panel" class="w-full max-w-lg gap-3 self-center pb-2">
            <View class="flex-row items-center justify-between">
              <Text class="text-2xl font-semibold text-zinc-900 dark:text-zinc-100">Refund</Text>
              <View
                role="button"
                testID="refund-cancel"
                accessibilityLabel="Close refund"
                onPress={() => refundOpen.set(false)}
                class="h-11 w-11 items-center justify-center rounded-full bg-zinc-100 active:bg-zinc-200 dark:bg-zinc-800"
              >
                <Text class="text-xl text-zinc-600 dark:text-zinc-300">×</Text>
              </View>
            </View>
            <View class="flex-row gap-2">
              <Button
                testID="refund-method-cash"
                text="Cash"
                variant={refundMethod() === "cash" ? "primary" : "secondary"}
                style={{ height: 44 }}
                textStyle={{ fontSize: 16 } as any}
                onPress={() => refundMethod.set("cash")}
              />
              <Button
                testID="refund-method-card"
                text="Card"
                variant={refundMethod() === "card" ? "primary" : "secondary"}
                style={{ height: 44 }}
                textStyle={{ fontSize: 16 } as any}
                onPress={() => refundMethod.set("card")}
              />
            </View>
            <Input
              testID="refund-amount"
              value={refundAmount()}
              placeholder="Amount"
              keyboardType="decimal-pad"
              class="rounded-lg bg-zinc-100 px-3 py-3 text-base dark:bg-zinc-800"
              onChange={({ value }: any) => refundAmount.set(amountInput(value, dec))}
            />
            <Input
              testID="refund-reason"
              value={refundReason()}
              placeholder="Reason"
              class="rounded-lg bg-zinc-100 px-3 py-3 text-base dark:bg-zinc-800"
              onChange={({ value }: any) => refundReason.set(value)}
            />
            <If when={approvers().length > 1}>
              <Text class="text-base text-zinc-500">Approver</Text>
              <Select
                style={{ height: 48, fontSize: 16 } as any}
                testID="refund-approver"
                options={approvers().map((m: any) => ({ value: m.id, label: m.name + " (" + m.role + ")" }))}
                value={selectedApproverID()}
                onChange={({ value }: any) => approverID.set(value)}
              />
            </If>
            <If when={approvers().length === 1}>
              <Text testID="refund-approver-name" class="text-base text-zinc-500">
                {"Approver: " + approvers()[0].name}
              </Text>
            </If>
            <If when={approvers().length === 0}>
              <Text testID="refund-approver-none" class="text-base text-amber-700 dark:text-amber-300">
                No active owner or manager with a PIN
              </Text>
            </If>
            <Input
              testID="refund-pin"
              value={actionPin()}
              placeholder="Approver PIN"
              keyboardType="number-pad"
              class="rounded-lg bg-zinc-100 px-3 py-3 text-base dark:bg-zinc-800"
              onChange={({ value }: any) => actionPin.set(value)}
            />
            <Button
              testID="refund-apply"
              text="Refund"
              style={{ height: 48 }}
              textStyle={{ fontSize: 16 } as any}
              onPress={submitRefund}
            />
            <Each of={detail()?.refunds || []} key={(r: any) => r.id}>
              {(r: any) => (
                <View class="flex-row justify-between">
                  <Text class="text-sm text-zinc-500">{r().method + " · " + (r().reason || "refund")}</Text>
                  <Text testID={"refund-row-" + r().id} class="text-base">{money(r().amount, dec)}</Text>
                </View>
              )}
            </Each>
          </DialogIn>
        </If>
      </Sheet>
    </View>
  );
}
