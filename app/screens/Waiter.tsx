import { Scroll, signal, Text, View, windowSize } from "nsgo";
import { Input } from "nsgo/base";
import { nextEvent, signOut } from "app/role";
import { listCategories, listProducts, listTables } from "app/store";
import { getProductOptions } from "app/catalog";
import { sendToKitchen } from "app/pos";
import { listOpenOrders, setItemStatus } from "app/orders";
import { allowed } from "app/perm";
import { currentUserID } from "../ui/session";
import { money, appDecimals, refreshMoneyFormat } from "../ui/money";
import { ErrorBanner, errorText } from "../ui/ErrorBanner";
import { ProductOptionsSheet } from "./ProductOptionsSheet";

type CartAddon = { id: string; name: string; price: number; quantity: number };
type Line = {
  key: string;
  productID: string;
  name: string;
  unitPrice: number;
  quantity: number;
  variantID: string;
  variantName: string;
  addons: CartAddon[];
  note: string;
};

const field =
  "min-h-11 rounded-lg border border-zinc-200 bg-white px-3 py-2 text-base text-zinc-900 dark:border-zinc-800 dark:bg-zinc-900 dark:text-zinc-100";

function statusLabel(s: string): string {
  if (s === "preparing") return "Preparing";
  if (s === "ready") return "Ready";
  if (s === "served") return "Served";
  return "Pending";
}

function statusClass(s: string): string {
  if (s === "ready") return "rounded-full bg-emerald-600 px-3 py-1 text-sm font-medium text-white";
  if (s === "preparing") return "rounded-full bg-amber-100 px-3 py-1 text-sm font-medium text-amber-800 dark:bg-amber-900 dark:text-amber-100";
  if (s === "served") return "rounded-full bg-zinc-200 px-3 py-1 text-sm font-medium text-zinc-700 dark:bg-zinc-700 dark:text-zinc-100";
  return "rounded-full bg-zinc-100 px-3 py-1 text-sm font-medium text-zinc-700 dark:bg-zinc-800 dark:text-zinc-200";
}

// Waiter screen for a phone or tablet: tables, menu with options, order items
// with live kitchen status from the hub's SSE stream, and mark served. There is
// no payment here: guests pay at the counter (spec docs/intent/kds-waiter.md).
export function Waiter(props: { onSignOut: () => void }) {
  refreshMoneyFormat();
  const decimals = appDecimals();
  const tables = signal<any[]>([]);
  const categories = signal<any[]>([]);
  const products = signal<any[]>([]);
  const openOrders = signal<any[]>([]);
  const selectedTable = signal<any>(null);
  const categoryID = signal("");
  const search = signal("");
  const draft = signal<Line[]>([]);
  const optionsSheet = signal<any>(null);
  const error = signal("");
  const note = signal("");
  const canServe = signal(false);
  let stopped = false;
  let lastSeq = 0;

  const loadOrders = () => {
    try {
      const list: any = listOpenOrders(currentUserID(), "");
      openOrders.set(Array.isArray(list) ? list : []);
    } catch (e: any) {
      error.set(errorText(e));
    }
    // The hub decides who has kitchen.status.update; the hub refuses the
    // write too (app/orders/status.go). Hide the button when the call fails.
    try {
      canServe.set(!!allowed(currentUserID(), "kitchen.status.update"));
    } catch {
      canServe.set(false);
    }
  };

  try {
    tables.set(listTables());
    categories.set(listCategories());
    products.set(listProducts());
    loadOrders();
    if (windowSize().width >= 760 && tables().length > 0 && selectedTable() === null) {
      selectedTable.set(tables()[0]);
    }
  } catch (e: any) {
    error.set(errorText(e));
  }

  const watch = async () => {
    try {
      const ev: any = await nextEvent(lastSeq);
      if (stopped) return;
      if (ev && ev.seq) lastSeq = ev.seq;
      const orderID = ev ? ev.orderID : 0;
      if (orderID) loadOrders();
      watch();
    } catch (e: any) {
      if (stopped) return;
      setTimeout(() => {
        if (!stopped) watch();
      }, 1000);
    }
  };
  watch();

  const leave = () => {
    stopped = true;
    try {
      signOut();
    } catch {}
    props.onSignOut();
  };

  const openForTable = (tableID: string) => {
    const list = openOrders();
    for (const o of list) {
      if (o.tableID === tableID) return o;
    }
    return null;
  };
  const currentOrder = () => {
    const t = selectedTable();
    return t ? openForTable(t.id) : null;
  };

  const openTable = (t: any) => {
    error.set("");
    optionsSheet.set(null);
    draft.set([]);
    categoryID.set("");
    search.set("");
    note.set("");
    selectedTable.set(t);
    loadOrders();
  };

  const backToTables = () => {
    error.set("");
    optionsSheet.set(null);
    draft.set([]);
    selectedTable.set(null);
    loadOrders();
  };

  const visibleProducts = () => {
    const q = search().trim().toLowerCase();
    return products().filter(
      (p: any) =>
        (categoryID() === "" || p.categoryID === categoryID()) &&
        (q === "" || String(p.name).toLowerCase().includes(q)),
    );
  };

  const addLine = (line: Line) => {
    const cur = draft();
    const found = cur.find((c: Line) => c.key === line.key);
    if (found) {
      draft.set(cur.map((c: Line) => (c.key === line.key ? { ...c, quantity: c.quantity + line.quantity } : c)));
    } else {
      draft.set([...cur, line]);
    }
  };

  const addProduct = (p: any) => {
    addLine({
      key: p.id,
      productID: p.id,
      name: p.name,
      unitPrice: Number(p.price || 0),
      quantity: 1,
      variantID: "",
      variantName: "",
      addons: [],
      note: "",
    });
  };

  const productTap = (p: any) => {
    try {
      error.set("");
      const opts: any = getProductOptions(currentUserID(), p.id);
      if ((opts.variants || []).length === 0 && (opts.addonGroups || []).length === 0) {
        addProduct(p);
        return;
      }
      optionsSheet.set({ product: p, options: opts });
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  const addSelection = (p: any, sel: any) => {
    const quantity = Number(sel.quantity || 1);
    const lineNote = String(sel.note || "").trim();
    const variantID = sel.variant ? String(sel.variant.id) : "";
    const addons: CartAddon[] = (sel.addons || []).map((a: any) => ({
      id: a.id,
      name: a.name,
      price: Number(a.price || 0),
      quantity: Number(a.quantity || 1),
    }));
    const addonKey = addons.map((a: CartAddon) => a.id + "x" + a.quantity).join(",");
    const key = p.id + (variantID ? "|" + variantID : "") + (addonKey ? "|" + addonKey : "") + (lineNote ? "|" + lineNote : "");
    addLine({
      key,
      productID: p.id,
      name: p.name,
      unitPrice: Number(sel.variant ? sel.variant.price : p.price) || 0,
      quantity,
      variantID,
      variantName: sel.variant ? sel.variant.name : "",
      addons,
      note: lineNote,
    });
    optionsSheet.set(null);
  };

  const changeQty = (key: string, delta: number) => {
    draft.set(
      draft()
        .map((c: Line) => (c.key === key ? { ...c, quantity: c.quantity + delta } : c))
        .filter((c: Line) => c.quantity > 0),
    );
  };
  const removeLine = (key: string) => {
    draft.set(draft().filter((c: Line) => c.key !== key));
  };
  const changeNote = (key: string, value: string) => {
    draft.set(draft().map((c: Line) => (c.key === key ? { ...c, note: value } : c)));
  };

  const lineTotal = (c: Line) => {
    const addonTotal = (c.addons || []).reduce((sum: number, a: CartAddon) => sum + a.price * a.quantity, 0);
    return (c.unitPrice + addonTotal) * c.quantity;
  };
  const draftTotal = () => draft().reduce((sum: number, c: Line) => sum + lineTotal(c), 0);

  const send = () => {
    try {
      error.set("");
      if (!selectedTable() || draft().length === 0) return;
      const order = currentOrder();
      const payload = {
        items: draft().map((c: Line) => ({
          productID: c.productID,
          quantity: c.quantity,
          itemDiscount: 0,
          ...(c.variantID ? { variantID: c.variantID } : {}),
          ...(c.addons.length > 0
            ? { addons: c.addons.map((a: CartAddon) => ({ id: a.id, quantity: a.quantity })) }
            : {}),
          ...(c.note.trim() !== "" ? { specialInstructions: c.note.trim() } : {}),
        })),
        orderType: "dine_in",
        orderDiscountType: "",
        orderDiscountValue: 0,
      };
      const res: any = sendToKitchen(
        currentUserID(),
        payload,
        selectedTable().id,
        selectedTable().number,
        order ? order.id : 0,
      );
      draft.set([]);
      optionsSheet.set(null);
      note.set(
        res && res.skipped
          ? "Nothing new for the kitchen"
          : "Sent to kitchen" + (res && res.orderNumber ? " · " + res.orderNumber : ""),
      );
      loadOrders();
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  const markServed = (item: any) => {
    try {
      error.set("");
      setItemStatus(currentUserID(), item.id, "served", "ready");
      note.set("Marked served");
      loadOrders();
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  const wide = () => windowSize().width >= 760;
  const tableCols = () =>
    wide() ? "grid grid-cols-1 gap-2" : "grid grid-cols-2 gap-3";
  const productCols = () =>
    wide() ? "grid grid-cols-4 gap-3" : "grid grid-cols-2 gap-3";

  return (
    <View class="flex-1 gap-2 bg-white dark:bg-zinc-950">
      <View class="flex-row items-center justify-between gap-3 border-b border-zinc-200 px-4 py-2 dark:border-zinc-800">
        <View class="flex-row items-center gap-2">
          <If when={!wide() && selectedTable() !== null}>
            <View
              role="button"
              testID="waiter-tables"
              accessibilityLabel="Back to tables"
              onPress={backToTables}
              class="min-h-11 justify-center rounded-lg px-3 py-2 active:bg-zinc-100 dark:active:bg-zinc-800"
            >
              <Text class="text-base text-zinc-600 dark:text-zinc-300">Tables</Text>
            </View>
          </If>
          <Text role="header" testID="waiter-title" class="text-2xl font-semibold text-zinc-900 dark:text-zinc-100">
            {selectedTable() !== null && !wide() ? "Table " + selectedTable().number : "Waiter"}
          </Text>
        </View>
        <View
          role="button"
          testID="waiter-sign-out"
          accessibilityLabel="Sign out"
          onPress={leave}
          class="min-h-11 justify-center rounded-lg border border-zinc-200 px-3 py-2 active:bg-zinc-100 dark:border-zinc-800 dark:active:bg-zinc-900"
        >
          <Text class="text-base text-zinc-700 dark:text-zinc-200">Sign out</Text>
        </View>
      </View>

      <If when={error() !== ""}>
        <View class="px-4">
          <ErrorBanner testID="waiter-error" text={error()} />
        </View>
      </If>

      <If when={selectedTable() !== null && optionsSheet() !== null}>
        <View class="flex-1 p-3">
          <ProductOptionsSheet
            product={optionsSheet().product}
            options={optionsSheet().options}
            decimals={decimals}
            withQtyNote={true}
            onAdd={(sel: any) => addSelection(optionsSheet().product, sel)}
            onClose={() => optionsSheet.set(null)}
          />
        </View>
      </If>

      <If when={optionsSheet() === null}>
        <View class={wide() ? "flex-1 flex-row" : "flex-1"}>
          <If when={wide() || selectedTable() === null}>
            <Scroll class={wide() ? "w-60 border-r border-zinc-200 dark:border-zinc-800" : "flex-1"}>
              <View class="gap-3 p-3">
                <If when={!wide()}>
                  <Text class="text-base text-zinc-500">Tap a table to open its order.</Text>
                </If>
                <View class={tableCols()}>
                  <Each of={tables()} key={(t: any) => t.id}>
                    {(t: any) => (
                      <View
                        role="button"
                        testID={"waiter-table-" + t().number}
                        accessibilityLabel={"Table " + t().number}
                        onPress={() => openTable(t())}
                        class={
                          selectedTable() !== null && selectedTable().id === t().id
                            ? "min-h-20 justify-center gap-1 rounded-2xl border border-zinc-900 bg-zinc-50 px-4 py-3 active:bg-zinc-100 dark:border-zinc-100 dark:bg-zinc-900"
                            : "min-h-20 justify-center gap-1 rounded-2xl border border-zinc-200 px-4 py-3 active:bg-zinc-100 dark:border-zinc-800 dark:active:bg-zinc-900"
                        }
                      >
                        <Text class="text-xl font-medium text-zinc-900 dark:text-zinc-100">
                          Table {t().number}
                        </Text>
                        <If when={openForTable(t().id) !== null}>
                          <Text testID={"waiter-table-state-" + t().number} class="text-base text-amber-700 dark:text-amber-300">
                            Open · {statusLabel(openForTable(t().id).status)} · {money(Number(openForTable(t().id).total || 0), decimals)}
                          </Text>
                        </If>
                        <If when={openForTable(t().id) === null}>
                          <Text testID={"waiter-table-state-" + t().number} class="text-base text-zinc-500">
                            Available
                          </Text>
                        </If>
                      </View>
                    )}
                  </Each>
                </View>
              </View>
            </Scroll>
          </If>

          <If when={selectedTable() !== null}>
            <View class="flex-1">
          <Scroll class="flex-1">
            <View class="gap-3 p-3 pb-6">
              <If when={currentOrder() !== null}>
                <View testID="waiter-order" class="gap-2 rounded-2xl border border-zinc-200 p-3 dark:border-zinc-800">
                  <View class="flex-row items-center justify-between">
                    <Text class="text-lg font-semibold text-zinc-900 dark:text-zinc-100">
                      Order {currentOrder().orderNumber}
                    </Text>
                    <Text testID="waiter-order-status" class={statusClass(currentOrder().status)}>
                      {statusLabel(currentOrder().status)}
                    </Text>
                  </View>
                  <Each of={currentOrder().items || []} key={(it: any) => it.id}>
                    {(it: any) => (
                      <View testID={"waiter-item-" + it().id} class="gap-1 border-t border-zinc-100 pt-2 dark:border-zinc-800">
                        <View class="flex-row items-center justify-between gap-2">
                          <Text class="flex-1 text-base font-medium text-zinc-900 dark:text-zinc-100">
                            {String(it().quantity)} × {it().productName}
                            {it().variantName ? " (" + it().variantName + ")" : ""}
                          </Text>
                          <Text testID={"waiter-item-status-" + it().id} class={statusClass(it().status)}>
                            {statusLabel(it().status)}
                          </Text>
                          <If when={it().status === "ready" && canServe()}>
                            <View
                              role="button"
                              testID={"waiter-served-" + it().id}
                              accessibilityLabel={"Mark " + it().productName + " served"}
                              onPress={() => markServed(it())}
                              class="min-h-11 justify-center rounded-xl bg-zinc-900 px-4 py-2 active:opacity-80 dark:bg-zinc-100"
                            >
                              <Text class="text-base font-medium text-white dark:text-zinc-900">Served</Text>
                            </View>
                          </If>
                        </View>
                        <Each of={it().addons || []} key={(a: string) => a}>
                          {(a: any) => <Text class="text-sm text-zinc-500">+ {a()}</Text>}
                        </Each>
                        <If when={it().specialInstructions}>
                          <Text testID={"waiter-item-note-" + it().id} class="text-sm italic text-zinc-500">
                            {it().specialInstructions}
                          </Text>
                        </If>
                      </View>
                    )}
                  </Each>
                </View>
              </If>

              <View class="gap-2">
                <Input
                  testID="waiter-search"
                  value={search()}
                  placeholder="Search menu"
                  class={field}
                  onChange={({ value }: any) => search.set(value)}
                />
                <View class="flex-row flex-wrap gap-2">
                  <View
                    role="button"
                    testID="waiter-category-all"
                    accessibilityLabel="All categories"
                    onPress={() => categoryID.set("")}
                    class={
                      categoryID() === ""
                        ? "rounded-full bg-zinc-900 px-4 py-2 dark:bg-zinc-100"
                        : "rounded-full bg-zinc-100 px-4 py-2 dark:bg-zinc-800"
                    }
                  >
                    <Text class={categoryID() === "" ? "text-base text-white dark:text-zinc-900" : "text-base text-zinc-700 dark:text-zinc-200"}>
                      All
                    </Text>
                  </View>
                  <Each of={categories()} key={(c: any) => c.id}>
                    {(c: any) => (
                      <View
                        role="button"
                        testID={"waiter-category-" + c().id}
                        accessibilityLabel={c().name}
                        onPress={() => categoryID.set(c().id)}
                        class={
                          categoryID() === c().id
                            ? "rounded-full bg-zinc-900 px-4 py-2 dark:bg-zinc-100"
                            : "rounded-full bg-zinc-100 px-4 py-2 dark:bg-zinc-800"
                        }
                      >
                        <Text class={categoryID() === c().id ? "text-base text-white dark:text-zinc-900" : "text-base text-zinc-700 dark:text-zinc-200"}>
                          {c().name}
                        </Text>
                      </View>
                    )}
                  </Each>
                </View>
                <View class={productCols()}>
                  <Each of={visibleProducts()} key={(p: any) => p.id}>
                    {(p: any) => (
                      <View
                        role="button"
                        testID={"waiter-product-" + p().id}
                        accessibilityLabel={"Add " + p().name}
                        onPress={() => productTap(p())}
                        class="min-h-24 justify-center gap-1 rounded-xl border border-zinc-200 px-4 py-3 active:bg-zinc-100 dark:border-zinc-800 dark:active:bg-zinc-900"
                      >
                        <Text class="text-base font-medium text-zinc-900 dark:text-zinc-100">{p().name}</Text>
                        <Text class="text-base text-zinc-500">{money(Number(p().price || 0), decimals)}</Text>
                      </View>
                    )}
                  </Each>
                </View>
              </View>

              <If when={draft().length > 0}>
                <View class="gap-2 rounded-2xl border border-zinc-200 p-3 dark:border-zinc-800">
                  <Text class="text-base font-semibold text-zinc-900 dark:text-zinc-100">New items</Text>
                  <Each of={draft()} key={(c: Line) => c.key}>
                    {(c: any) => (
                      <View class="gap-2 border-t border-zinc-100 pt-2 dark:border-zinc-800">
                        <Text class="text-base text-zinc-900 dark:text-zinc-100">
                          {c().name}
                          {c().variantName ? " (" + c().variantName + ")" : ""}
                        </Text>
                        <Each of={c().addons || []} key={(a: CartAddon) => a.id}>
                          {(a: any) => (
                            <Text class="text-sm text-zinc-500">
                              + {a().name}
                              {a().quantity > 1 ? " x" + a().quantity : ""}
                            </Text>
                          )}
                        </Each>
                        <Input
                          testID={"waiter-note-" + c().key}
                          value={c().note}
                          placeholder="Note for the kitchen"
                          class={field}
                          onChange={({ value }: any) => changeNote(c().key, value)}
                        />
                        <View class="flex-row items-center justify-between">
                          <View class="flex-row items-center gap-2">
                            <View
                              role="button"
                              testID={"waiter-minus-" + c().key}
                              accessibilityLabel="Decrease quantity"
                              onPress={() => changeQty(c().key, -1)}
                              class="h-12 w-12 items-center justify-center rounded-full bg-zinc-100 active:bg-zinc-200 dark:bg-zinc-800"
                            >
                              <Text class="text-2xl text-zinc-900 dark:text-zinc-100">−</Text>
                            </View>
                            <Text testID={"waiter-qty-" + c().key} class="w-8 text-center text-lg text-zinc-900 dark:text-zinc-100">
                              {c().quantity}
                            </Text>
                            <View
                              role="button"
                              testID={"waiter-plus-" + c().key}
                              accessibilityLabel="Increase quantity"
                              onPress={() => changeQty(c().key, 1)}
                              class="h-12 w-12 items-center justify-center rounded-full bg-zinc-100 active:bg-zinc-200 dark:bg-zinc-800"
                            >
                              <Text class="text-2xl text-zinc-900 dark:text-zinc-100">+</Text>
                            </View>
                          </View>
                          <Text class="text-base font-medium text-zinc-900 dark:text-zinc-100">
                            {money(lineTotal(c()), decimals)}
                          </Text>
                          <View
                            role="button"
                            testID={"waiter-remove-" + c().key}
                            accessibilityLabel={"Remove " + c().name}
                            onPress={() => removeLine(c().key)}
                            class="min-h-11 justify-center rounded-lg px-3 py-2 active:bg-zinc-100 dark:active:bg-zinc-800"
                          >
                            <Text class="text-base text-red-600">Remove</Text>
                          </View>
                        </View>
                      </View>
                    )}
                  </Each>
                </View>
              </If>

              <If when={note() !== ""}>
                <Text testID="waiter-status" class="text-base text-zinc-600 dark:text-zinc-300">
                  {note()}
                </Text>
              </If>
            </View>
          </Scroll>

          <View class="gap-2 border-t border-zinc-200 px-3 py-3 dark:border-zinc-800">
            <View class="flex-row items-center justify-between">
              <Text class="text-base text-zinc-500">New items · {money(draftTotal(), decimals)}</Text>
              <Text class="text-base font-medium text-zinc-600 dark:text-zinc-300">Pay at the counter</Text>
            </View>
            <View
              role="button"
              testID="waiter-send"
              accessibilityLabel="Send to kitchen"
              onPress={send}
              class={
                draft().length > 0
                  ? "min-h-14 items-center justify-center rounded-xl bg-zinc-900 py-3 active:opacity-80 dark:bg-zinc-100"
                  : "min-h-14 items-center justify-center rounded-xl bg-zinc-200 py-3 dark:bg-zinc-800"
              }
            >
              <Text class={draft().length > 0 ? "text-lg font-medium text-white dark:text-zinc-900" : "text-lg text-zinc-500"}>
                Send to kitchen
              </Text>
            </View>
          </View>
        </View>
          </If>
        </View>
      </If>
    </View>
  );
}
