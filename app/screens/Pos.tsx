import { List, Scroll, signal, Text, View, windowSize } from "nsgo";
import { Input } from "nsgo/base";
import { deleteHeldOrder, listHeldOrders, listTables, saveHeldOrder } from "app/tables";
import { checkoutWithMethod, generateBill, listPosCategories, listPosProducts, payBillWithCustomer, quoteOrder, sendToKitchen, startOrder } from "app/pos";
import { listCustomers } from "app/customers";
import { getDiscounts, getLoyalty } from "app/settings";
import { getProductOptions } from "app/catalog";
import { getOrder, reprintTicket } from "app/orders";
import { NumPad } from "../ui/NumPad";
import { listPaymentMethods } from "app/payments";
import { Split } from "./Split";
import { money, appDecimals, amountInput, refreshMoneyFormat } from "../ui/money";
import { currentUserID } from "../ui/session";
import { ErrorBanner, errorText } from "../ui/ErrorBanner";
import { ProductOptionsSheet } from "./ProductOptionsSheet";
import { PosCustomerPicker } from "./PosCustomerPicker";
import { PosDiscountSheet } from "./PosDiscountSheet";
import { PosDiscountFields } from "./PosDiscountFields";
import { PosCartLine } from "./PosCartLine";
import { PosPaid } from "./PosPaid";
import { PosTablePicker } from "./PosTablePicker";
import { posOpenTable } from "../ui/navigation";
import { heldItemsFromCart, cartFromHeld } from "../ui/held";

type CartAddon = { id: string; name: string; price: number; quantity: number };
type CartItem = {
  key: string;
  productID: string;
  quantity: number;
  variantID?: string;
  variantName?: string;
  addons?: CartAddon[];
};

export function Pos() {
  refreshMoneyFormat();
  const tables = signal<any[]>([]);
  const heldOrders = signal<any[]>([]);
  const categories = signal<any[]>([]);
  const products = signal<any[]>([]);
  const screen = signal<"tables" | "pos" | "pay" | "split" | "done">("tables");
  const billID = signal<number>(0);
  const table = signal<any>(null);
  const categoryId = signal<string>("");
  const cart = signal<CartItem[]>([]);
  const quote = signal<any>(null);
  const tendered = signal<string>("");
  const result = signal<any>(null);
  const error = signal<string>("");
  const paymentMethods = signal<any[]>([]);
  const basePaymentMethods = signal<any[]>([]);
  const customers = signal<any[]>([]);
  const customerQuery = signal("");
  const selectedCustomer = signal<any>(null);
  const loyaltyOn = signal(false);
  const methodKey = signal("cash");
  const paidMethod = signal("Cash");
  const discountType = signal("percentage");
  const discountValue = signal("");
  const discountReason = signal("");
  const discountPin = signal("");
  const discountApproval = signal(false);
  const discountOpen = signal(false);
  const holdNote = signal("");
  const openOrderID = signal<number>(0);
  const openOrderNumber = signal("");
  const openBillID = signal<number>(0);
  const openBillTotal = signal<number>(0);
  const payTarget = signal<"new" | "open">("new");
  const tenderedEdited = signal(false);
  const search = signal("");
  const kitchenNote = signal("");
  const optionsSheet = signal<any>(null);
  const narrow = () => windowSize().width < 700;

  const refreshTables = () => {
    tables.set(listTables(currentUserID()));
    heldOrders.set(listHeldOrders(currentUserID()).orders || []);
  };
  const heldFor = (id: string) => heldOrders().find((h: any) => h.tableID === id);
  const tableStatus = (t: any) => (t.activeOrder ? "occupied" : t.status);

  try {
    refreshTables();
    categories.set(listPosCategories(currentUserID()));
    products.set(listPosProducts(currentUserID()));
    // FloCafe lists all products first; a category chip narrows them.
    categoryId.set("");
  } catch (e: any) {
    error.set(errorText(e));
  }
  const refreshMethods = () => {
    const list = [...basePaymentMethods()];
    const c = selectedCustomer();
    if (loyaltyOn() && c && Number(c.walletBalance || 0) > 0) {
      list.push({ key: "wallet", label: "Loyalty Wallet", method: "wallet", methodID: 0 });
    }
    paymentMethods.set(list);
  };
  try {
    const custom = listPaymentMethods(currentUserID())
      .filter((m: any) => m.active)
      .map((m: any) => ({ key: "custom-" + m.id, label: m.name, method: "custom", methodID: m.id }));
    basePaymentMethods.set([
      { key: "cash", label: "Cash", method: "cash", methodID: 0 },
      { key: "card", label: "Card", method: "card", methodID: 0 },
      ...custom,
    ]);
    paymentMethods.set(basePaymentMethods());
  } catch (e: any) {
    basePaymentMethods.set([{ key: "cash", label: "Cash", method: "cash", methodID: 0 }]);
    paymentMethods.set(basePaymentMethods());
  }
  try {
    loyaltyOn.set(Boolean(getLoyalty(currentUserID()).loyaltyEnabled));
  } catch (e: any) {
    loyaltyOn.set(false);
  }
  try {
    discountApproval.set(Boolean(getDiscounts(currentUserID()).requiresApproval));
  } catch (e: any) {
    discountApproval.set(false);
  }

  const searchCustomers = (value: string) => {
    customerQuery.set(value);
    try {
      customers.set(listCustomers(currentUserID(), value).slice(0, 6));
    } catch (e: any) {
      customers.set([]);
    }
  };
  const selectCustomer = (c: any) => {
    selectedCustomer.set(c);
    customers.set([]);
    customerQuery.set("");
    refreshMethods();
  };
  const clearCustomer = () => {
    selectedCustomer.set(null);
    customers.set([]);
    customerQuery.set("");
    refreshMethods();
  };

  const discountInput = () => (Number(discountValue() || "0") > 0 ? Number(discountValue() || "0") : 0);
  const discountPayload = () => ({
    orderDiscountType: discountInput() > 0 ? discountType() : "",
    orderDiscountValue: discountInput(),
    orderDiscountReason: discountInput() > 0 ? discountReason() : "",
    managerPIN: discountInput() > 0 ? discountPin() : "",
  });
  const itemsPayload = (list: CartItem[]) =>
    list.map((c) => ({
      productID: c.productID,
      quantity: c.quantity,
      itemDiscount: 0,
      ...(c.variantID ? { variantID: c.variantID } : {}),
      ...((c.addons || []).length > 0
        ? { addons: (c.addons || []).map((a) => ({ id: a.id, quantity: a.quantity })) }
        : {}),
    }));
  const refreshQuote = (next: CartItem[]) => {
    try {
      error.set("");
      const orderType = "dine_in";
      const q = quoteOrder(currentUserID(), {
        items: itemsPayload(next),
        orderType,
        ...discountPayload(),
      });
      quote.set(q);
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  const openTable = (t: any, order: any = null) => {
    table.set(t);
    cart.set([]);
    quote.set(null);
    tendered.set("");
    error.set("");
    methodKey.set("cash");
    paidMethod.set("Cash");
    discountType.set("percentage");
    discountValue.set("");
    discountReason.set("");
    discountPin.set("");
    openOrderID.set(0);
    openOrderNumber.set("");
    openBillID.set(0);
    openBillTotal.set(0);
    payTarget.set("new");
    tenderedEdited.set(false);
    kitchenNote.set("");
    optionsSheet.set(null);
    selectedCustomer.set(null);
    customers.set([]);
    customerQuery.set("");
    refreshMethods();
    if (order && order.id) {
      // Open the table's existing order (FloCafe POS table picker resumes it).
      openOrderID.set(Number(order.id) || 0);
      openOrderNumber.set(order.orderNumber || "");
      try {
        const detail: any = getOrder(currentUserID(), Number(order.id));
        openBillID.set(detail.billID || 0);
        const bill = detail?.bill || {};
        const balance = Number(bill.balance ?? 0);
        openBillTotal.set(
          balance > 0 ? balance : Math.max(0, Number(detail?.total ?? 0) - Number(bill.paidAmount ?? 0)),
        );
      } catch (e: any) {
        openBillID.set(0);
        openBillTotal.set(0);
      }
    }
    screen.set("pos");
  };

  const pendingOpen = posOpenTable();
  if (pendingOpen && pendingOpen.table) {
    const pending = pendingOpen;
    posOpenTable.set(null);
    openTable(pending.table, pending.order || pending.table.activeOrder || null);
  }

  const selectedMethod = () => paymentMethods().find((m: any) => m.key === methodKey()) || paymentMethods()[0] || { key: "cash", label: "Cash", method: "cash", methodID: 0 };

  const addLine = (p: any, variant: any | null, addons: CartAddon[]) => {
    const variantID = variant ? variant.id : "";
    const addonKey = (addons || []).map((a) => a.id + "x" + a.quantity).join(",");
    const key = p.id + (variantID ? "|" + variantID : "") + (addonKey ? "|" + addonKey : "");
    const item: CartItem = {
      key,
      productID: p.id,
      quantity: 1,
      variantID: variantID || undefined,
      variantName: variant ? variant.name : undefined,
      addons: addons || [],
    };
    const current = cart();
    const found = current.find((c) => c.key === key);
    const next = found
      ? current.map((c) => (c.key === key ? { ...c, quantity: c.quantity + 1 } : c))
      : [...current, item];
    cart.set(next);
    refreshQuote(next);
  };
  const addProduct = (p: any) => addLine(p, null, []);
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
    try {
      error.set("");
      addLine(p, sel.variant, sel.addons || []);
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  const changeQty = (key: string, delta: number) => {
    const next = cart()
      .map((c) => (c.key === key ? { ...c, quantity: c.quantity + delta } : c))
      .filter((c) => c.quantity > 0);
    cart.set(next);
    refreshQuote(next);
  };

  const productName = (id: string) => {
    const p = products().find((x) => x.id === id);
    return p ? p.name : id;
  };

  const total = () => (quote() ? quote().payableTotal : 0);
  const visibleProducts = () => {
    const q = search().trim().toLowerCase();
    return products().filter(
      (p: any) => (categoryId() === "" || p.categoryID === categoryId()) && (q === "" || String(p.name).toLowerCase().includes(q)),
    );
  };
  const tenderedNumber = () => Number(tendered() || "0");

  const sendKot = () => {
    try {
      error.set("");
      kitchenNote.set("");
      const res: any = sendToKitchen(
        currentUserID(),
        {
          items: itemsPayload(cart()),
          orderType: "dine_in",
          orderDiscountType: "",
          orderDiscountValue: 0,
        },
        table().id,
        table().number,
        openOrderID(),
      );
      const oid = res.orderID || openOrderID();
      openOrderID.set(oid);
      openOrderNumber.set(res.orderNumber || "");
      try {
        const detail: any = getOrder(currentUserID(), oid);
        openBillID.set(detail.billID || 0);
        openBillTotal.set(openBillDue(detail));
      } catch (e: any) {
        openBillID.set(0);
        openBillTotal.set(0);
      }
      const count = res.itemCount || 0;
      kitchenNote.set(
        res.skipped
          ? "Nothing new for the kitchen"
          : "KOT sent · " + count + (count === 1 ? " item" : " items") + " · " + res.orderNumber,
      );
      cart.set([]);
      quote.set(null);
      refreshTables();
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  const openBillDue = (detail: any) => {
    const bill = detail?.bill || {};
    const balance = Number(bill.balance ?? 0);
    if (balance > 0) return balance;
    return Math.max(0, Number(detail?.total ?? 0) - Number(bill.paidAmount ?? 0));
  };
  const fallbackDecimals = appDecimals();
  const decimals = () => quote()?.decimals ?? fallbackDecimals;
  const amountText = (n: number) => String(Number(Number(n).toFixed(decimals())));
  const dueTotal = () => (payTarget() === "open" ? openBillTotal() : total());
  const openPayOrder = () => {
    const detail: any = getOrder(currentUserID(), openOrderID());
    openBillID.set(detail.billID || 0);
    openBillTotal.set(openBillDue(detail));
    payTarget.set("open");
    methodKey.set("cash");
    tendered.set(amountText(openBillDue(detail)));
    tenderedEdited.set(false);
    screen.set("pay");
  };
  const goPay = () => {
    try {
      error.set("");
      if (openOrderID() !== 0) {
        // Items added after a kitchen send join the open order, then pay its bill.
        if (cart().length > 0) {
          sendKot();
        }
        if (openBillID() === 0) {
          const detail: any = getOrder(currentUserID(), openOrderID());
          openBillID.set(detail.billID || 0);
          openBillTotal.set(openBillDue(detail));
        }
        payTarget.set("open");
        methodKey.set("cash");
        tendered.set(amountText(openBillTotal()));
        tenderedEdited.set(false);
        screen.set("pay");
        return;
      }
      if (!quote() || cart().length === 0) return;
      payTarget.set("new");
      methodKey.set("cash");
      tendered.set(amountText(total()));
      tenderedEdited.set(false);
      screen.set("pay");
    } catch (e: any) {
      error.set(errorText(e));
    }
  };
  const padKey = (key: string) => {
    let v = tendered();
    if (key.startsWith("set:")) {
      tendered.set(key.slice(4));
      tenderedEdited.set(true);
      return;
    }
    if (!tenderedEdited()) v = "";
    if (key === "back") v = v.slice(0, -1);
    else if (key === "clear") v = "";
    else if (key === "exact") {
      tendered.set(amountText(dueTotal()));
      tenderedEdited.set(false);
      return;
    } else if (key === ".") {
      if (decimals() > 0 && !v.includes(".")) v = (v || "0") + ".";
    } else {
      v = v + key;
    }
    if (v.startsWith("0") && v.length > 1 && !v.startsWith("0.")) v = v.replace(/^0+/, "") || "0";
    tendered.set(v);
    tenderedEdited.set(true);
  };
  const quickTenders = () => {
    const due = dueTotal();
    if (due <= 0) return [];
    const out: { label: string; value: string; caption?: string }[] = [
      { label: money(due, decimals()), value: amountText(due), caption: "Exact" },
    ];
    for (const step of [50, 100, 500]) {
      const up = Math.ceil((due + 0.001) / step) * step;
      if (up > due && !out.some((q) => q.value === amountText(up))) {
        out.push({ label: money(up, decimals()), value: amountText(up) });
      }
    }
    return out;
  };

  const completePayment = () => {
    try {
      error.set("");
      const sel = selectedMethod();
      if (payTarget() === "open") {
        const tender = sel.method === "cash" ? tenderedNumber() : 0;
        let billID = openBillID();
        if (billID === 0) {
          const generated: any = generateBill(currentUserID(), openOrderID());
          billID = generated.billID;
          openBillID.set(billID);
        }
        const paid: any = payBillWithCustomer(currentUserID(), billID, sel.method, sel.methodID, tender, selectedCustomer()?.id || "");
        let ticketPath = "";
        let ticketBytes = 0;
        try {
          ticketPath = reprintTicket(currentUserID(), billID);
          ticketBytes = 1;
        } catch (e: any) {
          ticketPath = "";
        }
        paidMethod.set(sel.label);
        result.set({
          billNumber: paid.billNumber,
          total: paid.total,
          tendered: sel.method === "cash" ? tender : paid.total,
          change: sel.method === "cash" ? Math.max(0, tender - Number(paid.total)) : 0,
          ticketPath,
          ticketBytes,
          loyaltyPointsEarned: paid.loyaltyPointsEarned || 0,
        });
        openOrderID.set(0);
        openOrderNumber.set("");
        openBillID.set(0);
        openBillTotal.set(0);
        refreshTables();
        screen.set("done");
        return;
      }
      const res = checkoutWithMethod(
        currentUserID(),
        {
          items: itemsPayload(cart()),
          orderType: "dine_in",
          customerID: selectedCustomer()?.id || "",
          ...discountPayload(),
        },
        table().id,
        table().number,
        sel.method,
        sel.methodID,
        sel.method === "cash" ? tenderedNumber() : 0,
      );
      paidMethod.set(sel.label);
      result.set(res);
      refreshTables();
      screen.set("done");
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  const resumeHeld = (t: any, held: any) => {
    try {
      error.set("");
      const deleted = deleteHeldOrder(currentUserID(), t.id, held.id);
      refreshTables();
      if (!deleted) {
        holdNote.set("");
        error.set("Could not load held order");
        return;
      }
      openTable(t);
      const items = cartFromHeld(held.items || []);
      cart.set(items);
      refreshQuote(items);
    } catch (e: any) {
      error.set(errorText(e));
      refreshTables();
    }
  };

  const tapTable = (t: any) => {
    if (t.status === "cleaning") return;
    const held = heldFor(t.id);
    if (held) {
      resumeHeld(t, held);
      return;
    }
    const st = tableStatus(t);
    if (st === "occupied") {
      openTable(t, t.activeOrder);
      return;
    }
    if (st === "available" || st === "reserved") openTable(t);
  };

  const holdOrder = () => {
    try {
      error.set("");
      saveHeldOrder(currentUserID(), {
        tableID: table().id,
        items: JSON.stringify(heldItemsFromCart(cart(), products())),
        customerID: "",
        guestCount: 1,
        orderNotes: "",
        waivedChargeIDs: [],
        optedInChargeIDs: [],
      });
      holdNote.set("Order held for Table " + table().number);
      cart.set([]);
      quote.set(null);
      discountValue.set("");
      refreshTables();
      screen.set("tables");
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  const startSplit = () => {
    try {
      error.set("");
      const res = startOrder(
        currentUserID(),
        {
          items: itemsPayload(cart()),
          orderType: "dine_in",
          ...discountPayload(),
        },
        table().id,
        table().number,
      );
      const generated: any = generateBill(currentUserID(), res.orderID);
      billID.set(generated.billID);
      screen.set("split");
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  const startOver = () => {
    try {
      refreshTables();
    } catch (e: any) {
      error.set(errorText(e));
    }
    table.set(null);
    cart.set([]);
    quote.set(null);
    tendered.set("");
    result.set(null);
    error.set("");
    methodKey.set("cash");
    paidMethod.set("Cash");
    discountType.set("percentage");
    discountValue.set("");
    discountReason.set("");
    discountPin.set("");
    openOrderID.set(0);
    openOrderNumber.set("");
    openBillID.set(0);
    openBillTotal.set(0);
    payTarget.set("new");
    tenderedEdited.set(false);
    kitchenNote.set("");
    optionsSheet.set(null);
    selectedCustomer.set(null);
    customers.set([]);
    customerQuery.set("");
    refreshMethods();
    screen.set("tables");
  };

  return (
    <View class="flex-1">
      <If when={error() !== ""}>
        <ErrorBanner testID="error" text={error()} />
      </If>

      <If when={screen() === "tables"}>
        <PosTablePicker
          tables={tables()}
          holdNote={holdNote()}
          narrow={narrow()}
          heldFor={heldFor}
          tableStatus={tableStatus}
          onTap={tapTable}
        />
      </If>

      <If when={screen() === "pos" && optionsSheet() !== null}>
        <ProductOptionsSheet
          product={optionsSheet().product}
          options={optionsSheet().options}
          decimals={decimals()}
          onAdd={(sel: any) => {
            addSelection(optionsSheet().product, sel);
            optionsSheet.set(null);
          }}
          onClose={() => optionsSheet.set(null)}
        />
      </If>

      <If when={screen() === "pos" && optionsSheet() === null}>
        <View class="flex-1 gap-5">
          <View class="flex-row flex-wrap items-center justify-between gap-3">
            <View
              role="button"
              accessibilityLabel="Back to tables"
              onPress={() => screen.set("tables")}
              class="min-h-11 justify-center rounded-lg px-4 py-3 active:bg-zinc-100 dark:active:bg-zinc-800"
            >
              <Text class="text-base text-zinc-600 dark:text-zinc-300">Tables</Text>
            </View>
            <Text class="text-3xl font-semibold text-zinc-900 dark:text-zinc-100">Table {table()?.number}</Text>
            <Input
              testID="pos-search"
              value={search()}
              placeholder="Search products"
              class={narrow() ? "flex-1 rounded-lg bg-zinc-100 px-4 py-2 text-base dark:bg-zinc-800" : "w-64 rounded-lg bg-zinc-100 px-4 py-2 text-base dark:bg-zinc-800"}
              onChange={({ value }: any) => search.set(value)}
            />
          </View>

          {/* FloCafe's POS: the cart column runs the full height and its rows
              scroll inside it (frontend/src/components/pos/CartPanel.tsx:931-938),
              so the totals, Hold and Pay stay in the window. */}
          <View class={narrow() ? "flex-col flex-1 gap-4" : "flex-1 flex-row gap-5"}>
            <View class={narrow() ? "w-full gap-4" : "flex-1 gap-5"}>
              <PosCustomerPicker
                selected={selectedCustomer()}
                customers={customers()}
                query={customerQuery()}
                narrow={narrow()}
                onSearch={searchCustomers}
                onSelect={selectCustomer}
                onClear={clearCustomer}
              />

              <View class="flex-row flex-wrap gap-2">
                <View
                  role="button"
                  testID="category-all"
                  accessibilityLabel="All categories"
                  onPress={() => categoryId.set("")}
                  class={
                    categoryId() === ""
                      ? "rounded-full bg-zinc-900 px-5 py-3 dark:bg-zinc-100"
                      : "rounded-full bg-zinc-100 px-5 py-3 dark:bg-zinc-800"
                  }
                >
                  <Text class={categoryId() === "" ? "text-base text-white dark:text-zinc-900" : "text-base text-zinc-700 dark:text-zinc-200"}>
                    All
                  </Text>
                </View>
                <Each of={categories()} key={(c: any) => c.id}>
                  {(c: any) => (
                    <View
                      role="button"
                      testID={"category-" + c().id}
                      onPress={() => categoryId.set(c().id)}
                      class={
                        categoryId() === c().id
                          ? "rounded-full bg-zinc-900 px-5 py-3 dark:bg-zinc-100"
                          : "rounded-full bg-zinc-100 px-5 py-3 dark:bg-zinc-800"
                      }
                    >
                      <Text class={categoryId() === c().id ? "text-base text-white dark:text-zinc-900" : "text-base text-zinc-700 dark:text-zinc-200"}>
                        {c().name}
                      </Text>
                    </View>
                  )}
                </Each>
              </View>

              <Scroll class={narrow() ? "" : "flex-1"}>
                <View class={narrow() ? "grid grid-cols-2 gap-3" : "grid grid-cols-4 gap-3"}>
                  <Each of={visibleProducts()} key={(p: any) => p.id}>
                    {(p: any) => (
                      <View
                        role="button"
                        testID={"product-" + p().id}
                        accessibilityLabel={"Add " + p().name}
                        onPress={() => productTap(p())}
                        class="min-h-32 justify-center gap-1 rounded-xl border border-zinc-200 px-5 py-4 active:bg-zinc-100 dark:border-zinc-800 dark:active:bg-zinc-900"
                      >
                        <Text class="text-lg font-medium text-zinc-900 dark:text-zinc-100">{p().name}</Text>
                        <Text class="text-lg text-zinc-500">{money(p().price, decimals())}</Text>
                      </View>
                    )}
                  </Each>
                </View>
              </Scroll>
            </View>

          <View class={narrow() ? "w-full gap-2 self-start rounded-2xl border border-zinc-200 p-4 dark:border-zinc-800" : "w-80 min-h-0 gap-2 rounded-2xl border border-zinc-200 p-4 dark:border-zinc-800"}>
            <If when={cart().length === 0}>
              <Text class="text-lg text-zinc-500">Tap a product to add it.</Text>
            </If>
            {/* FloCafe scrolls the cart rows so the totals and checkout stay put
                (frontend/src/components/pos/CartPanel.tsx:931-938), and the list
                follows a new line so it shows. */}
            <List
              testID="cart-lines"
              class={narrow() ? "max-h-128" : "flex-1"}
              contentClass="gap-2"
              each={cart()}
              keyExtractor={(c: CartItem) => c.key}
              alignment="bottom"
            >
              {(c: any) => (
                <PosCartLine
                  item={c()}
                  name={productName(c().productID)}
                  onChangeQty={changeQty}
                />
              )}
            </List>
            <If when={quote() !== null}>
              <View class="mt-2 gap-1 border-t border-zinc-200 pt-3 dark:border-zinc-800">
                <View class="flex-row justify-between">
                  <Text class="text-base text-zinc-500">Subtotal</Text>
                  <Text testID="subtotal" class="text-base">{money(quote().subtotal, quote().decimals)}</Text>
                </View>
                <View class="flex-row justify-between">
                  <Text class="text-base text-zinc-500">Tax</Text>
                  <Text testID="tax" class="text-base">{money(quote().taxAmount, quote().decimals)}</Text>
                </View>
                <View class="flex-row justify-between">
                  <Text class="text-base text-zinc-500">Charges</Text>
                  <Text testID="charges" class="text-base">{money((quote().serviceCharge + quote().packagingCharge + quote().otherCharges), quote().decimals)}</Text>
                </View>
                <View class="flex-row items-center justify-between pt-2">
                  <Text class="text-xl font-semibold">Total</Text>
                  <Text testID="total" class="text-2xl font-semibold">{money(total(), quote().decimals)}</Text>
                </View>
              </View>
            </If>
            <PosDiscountFields
              type={discountType()}
              value={discountValue()}
              hasValue={discountInput() > 0}
              approval={discountApproval()}
              pinEmpty={discountPin() === ""}
              discount={quote()?.orderDiscount ?? 0}
              decimals={decimals()}
              onType={(t: string) => { discountType.set(t); refreshQuote(cart()); }}
              onValue={(raw: string) => {
                discountValue.set(discountType() === "amount" ? amountInput(raw, decimals()) : raw);
                refreshQuote(cart());
              }}
              onOpen={() => discountOpen.set(true)}
            />
            <If when={kitchenNote() !== ""}>
              <Text testID="kot-status" class="text-base text-zinc-600 dark:text-zinc-300">
                {kitchenNote()}
              </Text>
            </If>
            <If when={openOrderNumber() !== ""}>
              <Text testID="open-order" class="text-sm text-zinc-500">
                Open order {openOrderNumber()}
              </Text>
            </If>
            <View
              role="button"
              testID="hold-order"
              accessibilityLabel="Hold order"
              onPress={() => quote() && cart().length > 0 && holdOrder()}
              class="min-h-11 items-center justify-center rounded-xl border border-zinc-300 py-2 active:bg-zinc-100 dark:border-zinc-700 dark:active:bg-zinc-900"
            >
              <Text class="text-base font-medium text-zinc-900 dark:text-zinc-100">Hold order</Text>
            </View>
            <View
              role="button"
              testID="send-kitchen"
              accessibilityLabel="Send to kitchen"
              onPress={() => cart().length > 0 && sendKot()}
              class={
                cart().length > 0
                  ? "min-h-11 items-center justify-center rounded-xl border border-zinc-300 py-2 active:bg-zinc-100 dark:border-zinc-700 dark:active:bg-zinc-900"
                  : "min-h-11 items-center justify-center rounded-xl border border-zinc-200 py-2 dark:border-zinc-800"
              }
            >
              <Text class={cart().length > 0 ? "text-base font-medium text-zinc-900 dark:text-zinc-100" : "text-base text-zinc-400"}>
                Send to kitchen
              </Text>

            </View>
            <If when={openOrderID() !== 0 && cart().length === 0}>
              <View
                role="button"
                testID="pay-open-order"
                accessibilityLabel="Pay open order"
                onPress={() => openPayOrder()}
                class="mt-1 min-h-12 items-center justify-center rounded-xl bg-zinc-900 py-3 active:opacity-80 dark:bg-zinc-100"
              >
                <Text class="text-center text-lg font-medium text-white dark:text-zinc-900">
                  Pay open order {openOrderNumber()} · {money(openBillTotal(), decimals())}
                </Text>
              </View>
            </If>
            <View
              role="button"
              testID="pay"
              accessibilityLabel="Pay"
              onPress={() => quote() && cart().length > 0 && goPay()}
              class={
                quote() && cart().length > 0
                  ? "mt-1 min-h-12 items-center justify-center rounded-xl bg-zinc-900 py-3 active:opacity-80 dark:bg-zinc-100"
                  : "mt-1 min-h-12 items-center justify-center rounded-xl bg-zinc-200 py-3 dark:bg-zinc-800"
              }
            >
              <Text class={quote() && cart().length > 0 ? "text-lg font-medium text-white dark:text-zinc-900" : "text-lg text-zinc-500"}>
                Pay
              </Text>
            </View>
          </View>
          </View>
        </View>
      </If>

      <If when={screen() === "pay"}>
        <View class="max-w-4xl flex-1 flex-row gap-6">
          <View class="max-w-lg flex-1 gap-4">
          <Text class="text-3xl font-semibold text-zinc-900 dark:text-zinc-100">Payment</Text>
          <View class="gap-1">
            <Text class="text-lg text-zinc-500">Amount due</Text>
            <Text testID="due" class="text-4xl font-semibold text-zinc-900 dark:text-zinc-100">
              {money(dueTotal(), decimals())}
            </Text>
          </View>
          <View class="flex-row flex-wrap gap-2">
            <Each of={paymentMethods()} key={(m: any) => m.key}>
              {(m: any) => (
                <View
                  role="button"
                  testID={"method-" + m().key}
                  accessibilityLabel={"Pay with " + m().label}
                  onPress={() => methodKey.set(m().key)}
                  class={
                    methodKey() === m().key
                      ? "rounded-full bg-zinc-900 px-5 py-3 dark:bg-zinc-100"
                      : "rounded-full bg-zinc-100 px-5 py-3 active:opacity-80 dark:bg-zinc-800"
                  }
                >
                  <Text class={methodKey() === m().key ? "text-base text-white dark:text-zinc-900" : "text-base text-zinc-700 dark:text-zinc-200"}>
                    {m().label}
                  </Text>
                </View>
              )}
            </Each>
          </View>
          <If when={methodKey() === "cash"}>
            <View class="gap-2">
              <Text class="text-lg text-zinc-700 dark:text-zinc-200">Cash received</Text>
              <Input
                testID="tendered"
                value={tendered()}
                keyboardType="decimal-pad"
                placeholder={amountText(dueTotal())}
                class="rounded-lg bg-zinc-100 px-3 py-3 text-xl dark:bg-zinc-800"
                onChange={({ value }: any) => {
                  tenderedEdited.set(true);
                  tendered.set(amountInput(value, decimals()));
                }}
              />
            </View>
          </If>
          <If when={methodKey() === "cash" && tenderedNumber() > 0}>
            <View class="flex-row justify-between rounded-xl bg-zinc-100 px-4 py-3 dark:bg-zinc-900">
              <Text class="text-lg text-zinc-700 dark:text-zinc-200">Change</Text>
              <Text testID="change" class="text-lg font-medium">
                {money(Math.max(0, tenderedNumber() - dueTotal()), decimals())}
              </Text>
            </View>
          </If>
          <If when={methodKey() === "wallet"}>
            <Text testID="wallet-note" class="text-lg text-zinc-700 dark:text-zinc-200">
              Pay {money(dueTotal(), decimals())} with {selectedCustomer()?.walletBalance ?? 0} points.
            </Text>
          </If>
          <If when={methodKey() !== "cash" && methodKey() !== "wallet"}>
            <Text testID="charge-method" class="text-lg text-zinc-700 dark:text-zinc-200">
              Charge the full amount by {selectedMethod().label}.
            </Text>
          </If>
          <View
            role="button"
            testID="complete-payment"
            accessibilityLabel="Complete payment"
            onPress={completePayment}
            class="min-h-16 items-center justify-center rounded-xl bg-zinc-900 py-5 active:opacity-80 dark:bg-zinc-100"
          >
            <Text class="text-center text-xl font-medium text-white dark:text-zinc-900">
              Complete payment · {money(dueTotal(), decimals())}
            </Text>
          </View>
          <If when={payTarget() === "new"}>
            <View
              role="button"
              testID="split"
              accessibilityLabel="Split check"
              onPress={startSplit}
              class="min-h-12 items-center justify-center rounded-xl border border-zinc-300 py-3 active:bg-zinc-100 dark:border-zinc-700 dark:active:bg-zinc-900"
            >
              <Text class="text-lg font-medium text-zinc-900 dark:text-zinc-100">Split</Text>
            </View>
          </If>
          <View
            role="button"
            accessibilityLabel="Back to order"
            onPress={() => screen.set("pos")}
            class="min-h-11 items-center justify-center py-2 active:opacity-60"
          >
            <Text class="text-base text-zinc-500">Back to order</Text>
          </View>
          </View>
          <If when={methodKey() === "cash"}>
            <View class="w-80">
              <NumPad
                onKey={padKey}
                quick={quickTenders()}
                exactLabel="Exact"
                exactAmount={money(dueTotal(), decimals())}
                allowDecimal={decimals() > 0}
              />
            </View>
          </If>
        </View>
      </If>

      <If when={screen() === "split"}>
        <Split billID={billID()} onClose={() => screen.set("pay")} />
      </If>

      <If when={screen() === "done"}>
        <PosPaid result={result()} paidMethod={paidMethod()} decimals={decimals()} onNew={startOver} />
      </If>

      <PosDiscountSheet
        open={discountOpen()}
        approval={discountApproval()}
        reason={discountReason()}
        pin={discountPin()}
        onChangeReason={(v: string) => discountReason.set(v)}
        onChangePin={(v: string) => discountPin.set(v)}
        onClose={() => discountOpen.set(false)}
      />
    </View>
  );
}
