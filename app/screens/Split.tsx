import { signal, Text, View } from "nsgo";
import { Input } from "nsgo/base";
import { equalShares, getCheck, payPartWithMethod, planItems, splitCheck } from "app/split";
import { listPaymentMethods } from "app/payments";
import { splitChecksEnabled } from "app/settings";
import { money, appDecimals, refreshMoneyFormat } from "../ui/money";
import { currentUserID } from "../ui/session";
import { ErrorBanner, errorText } from "../ui/ErrorBanner";

export function Split(props: { billID: number; onClose: () => void }) {
  refreshMoneyFormat();
  const view = signal<any>(null);
  const mode = signal<"equal" | "items" | "amount">("equal");
  const more = signal(false);
  const count = signal(2);
  const equalCount = signal(2);
  const amount = signal("");
  const error = signal("");
  const receipt = signal<any>(null);
  const paymentMethods = signal<any[]>([]);
  const methodKey = signal("cash");
  const resplitID = signal(0);
  const resplitLabel = signal("");
  const checksEnabled = signal(true);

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

  try {
    checksEnabled.set(Boolean(splitChecksEnabled(currentUserID())));
  } catch (e: any) {
    // A failed lookup keeps split checks visible, like FloCafe PaymentModal.tsx:1073-1074.
    checksEnabled.set(true);
  }

  const selectedMethod = () =>
    paymentMethods().find((m: any) => m.key === methodKey()) ||
    paymentMethods()[0] || { key: "cash", label: "Cash", method: "cash", methodID: 0 };

  const reload = () => {
    try {
      view.set(getCheck(currentUserID(), props.billID));
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  try {
    if (view() === null) reload();
  } catch (e: any) {
    error.set(errorText(e));
  }

  const fmt = (n: number) => money(n, view()?.decimals ?? appDecimals());
  const balance = () => view()?.balance ?? 0;
  const isSplit = () => Boolean(view()?.isSplit);
  const paid = () => view()?.paymentStatus === "paid";

  const equalParts = () => {
    const v = view();
    if (!v || v.isSplit || v.balance <= 0) return [];
    if (equalCount() <= 1) return [{ key: "0", label: "Last part", amount: v.balance }];
    try {
      return equalShares(currentUserID(), props.billID, equalCount()).map((a: number, i: number) => ({
        key: String(i),
        label: "Part " + (i + 1),
        amount: a,
      }));
    } catch (e: any) {
      return [];
    }
  };

  const canSplitAgain = (p: any) => {
    const units = (p.items || []).reduce((sum: number, it: any) => sum + it.quantity, 0);
    return checksEnabled() && p.paymentStatus !== "paid" && p.paidAmount === 0 &&
      (p.payments || []).length === 0 && units >= 2;
  };

  const itemPlans = () => {
    if (!checksEnabled()) return [];
    if (!view() || (view().isSplit && resplitID() === 0)) return [];
    try {
      const plans = planItems(currentUserID(), resplitID() || props.billID, count());
      if (resplitID() === 0) return plans;
      return plans.map((p: any, i: number) => ({
        ...p,
        label: (resplitLabel() + " (" + (i + 1) + ")").slice(0, 40),
      }));
    } catch (e: any) {
      return [];
    }
  };

  const pay = (billID: number, tendered: number) => {
    try {
      error.set("");
      const sel = selectedMethod();
      const res = payPartWithMethod(currentUserID(), billID, sel.method, sel.methodID, tendered);
      receipt.set(res);
      reload();
      if (mode() === "equal" && !isSplit() && res.paymentStatus !== "paid" && equalCount() > 1) {
        equalCount.set(equalCount() - 1);
      }
      if (mode() === "amount") amount.set("");
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  const doSplitItems = () => {
    try {
      error.set("");
      const checks = itemPlans().map((p: any) => ({
        label: p.label,
        items: p.items.map((it: any) => ({ itemID: it.itemID, quantity: it.quantity })),
      }));
      view.set(splitCheck(currentUserID(), resplitID() || props.billID, checks));
      resplitID.set(0);
      resplitLabel.set("");
      count.set(2);
      mode.set("equal");
      more.set(false);
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  const stepCount = (delta: number) => {
    const next = Math.min(20, Math.max(2, count() + delta));
    count.set(next);
    if (mode() === "equal") equalCount.set(next);
  };

  return (
    <View testID="split-screen" class="max-w-3xl flex-1 gap-4">
      <View class="flex-row items-center justify-between">
        <View
          role="button"
          testID="split-back"
          accessibilityLabel="Back to payment"
          onPress={() => props.onClose()}
          class="min-h-11 justify-center rounded-lg px-4 py-3 active:bg-zinc-100 dark:active:bg-zinc-800"
        >
          <Text class="text-base text-zinc-600 dark:text-zinc-300">Payment</Text>
        </View>
        <Text role="header" class="text-3xl font-semibold text-zinc-900 dark:text-zinc-100">Split check</Text>
        <View class="w-24" />
      </View>

      <If when={error() !== ""}>
        <ErrorBanner testID="split-error" text={error()} />
      </If>

      <View class="flex-row flex-wrap gap-2">
        <Each of={paymentMethods()} key={(m: any) => m.key}>
          {(m: any) => (
            <View
              role="button"
              testID={"split-method-" + m().key}
              accessibilityLabel={"Pay by " + m().label}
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

      <View class="gap-1 rounded-2xl border border-zinc-200 p-5 dark:border-zinc-800">
        <Text class="text-base text-zinc-500">Bill {view()?.billNumber} · Table {view()?.tableNumber}</Text>
        <View class="flex-row items-end justify-between">
          <Text class="text-lg text-zinc-500">Balance due</Text>
          <Text testID="split-balance" class="text-4xl font-semibold text-zinc-900 dark:text-zinc-100">
            {fmt(balance())}
          </Text>
        </View>
        <Text testID="split-status" class="text-base text-zinc-500">
          {paid() ? "Paid" : view()?.paymentStatus === "partial" ? "Part paid" : "Unpaid"}
        </Text>
      </View>

      <If when={receipt() !== null}>
        <View class="gap-1 rounded-xl bg-zinc-100 px-4 py-3 dark:bg-zinc-900">
          <Text class="text-base text-zinc-500">Last part paid {fmt(receipt()?.applied ?? 0)}</Text>
          <If when={(receipt()?.change ?? 0) > 0}>
            <Text testID="split-change" class="text-base text-zinc-700 dark:text-zinc-200">
              Change {fmt(receipt()?.change ?? 0)}
            </Text>
          </If>
          <Text testID="split-ticket-path" class="text-sm text-zinc-600">{receipt()?.ticketPath}</Text>
        </View>
      </If>

      <If when={!isSplit()}>
        <View class="flex-row gap-2">
          <View
            role="button"
            testID="split-mode-equal"
            onPress={() => { mode.set("equal"); more.set(false); }}
            class={mode() === "equal" && !more() ? "rounded-full bg-zinc-900 px-5 py-3 dark:bg-zinc-100" : "rounded-full bg-zinc-100 px-5 py-3 dark:bg-zinc-800"}
          >
            <Text class={mode() === "equal" && !more() ? "text-white dark:text-zinc-900" : "text-zinc-700 dark:text-zinc-200"}>Equal</Text>
          </View>
          <View
            role="button"
            testID="split-more"
            onPress={() => more.set(!more())}
            class={more() ? "rounded-full bg-zinc-900 px-5 py-3 dark:bg-zinc-100" : "rounded-full bg-zinc-100 px-5 py-3 dark:bg-zinc-800"}
          >
            <Text class={more() ? "text-white dark:text-zinc-900" : "text-zinc-700 dark:text-zinc-200"}>More</Text>
          </View>
        </View>
      </If>

      <If when={!isSplit() && more()}>
        <View class="flex-row gap-2">
          <If when={checksEnabled()}>
            <View
              role="button"
              testID="split-mode-items"
              onPress={() => mode.set("items")}
              class={mode() === "items" ? "rounded-full bg-zinc-900 px-5 py-3 dark:bg-zinc-100" : "rounded-full bg-zinc-100 px-5 py-3 dark:bg-zinc-800"}
            >
              <Text class={mode() === "items" ? "text-white dark:text-zinc-900" : "text-zinc-700 dark:text-zinc-200"}>By item</Text>
            </View>
          </If>
          <View
            role="button"
            testID="split-mode-amount"
            onPress={() => mode.set("amount")}
            class={mode() === "amount" ? "rounded-full bg-zinc-900 px-5 py-3 dark:bg-zinc-100" : "rounded-full bg-zinc-100 px-5 py-3 dark:bg-zinc-800"}
          >
            <Text class={mode() === "amount" ? "text-white dark:text-zinc-900" : "text-zinc-700 dark:text-zinc-200"}>By amount</Text>
          </View>
        </View>
      </If>

      <If when={!isSplit() && !paid() && mode() === "equal" && !more()}>
        <View class="flex-row items-center gap-3">
          <Text class="text-base text-zinc-700 dark:text-zinc-200">Equal parts</Text>
          <View
            role="button"
            testID="split-count-minus"
            accessibilityLabel="Fewer parts"
            onPress={() => stepCount(-1)}
            class="h-11 w-11 items-center justify-center rounded-full bg-zinc-100 active:bg-zinc-200 dark:bg-zinc-800"
          >
            <Text class="text-2xl">−</Text>
          </View>
          <Text testID="split-count" class="w-8 text-center text-lg">{equalCount()}</Text>
          <View
            role="button"
            testID="split-count-plus"
            accessibilityLabel="More parts"
            onPress={() => stepCount(1)}
            class="h-11 w-11 items-center justify-center rounded-full bg-zinc-100 active:bg-zinc-200 dark:bg-zinc-800"
          >
            <Text class="text-2xl">+</Text>
          </View>
        </View>
      </If>

      <If when={isSplit() && resplitID() === 0}>
        <View class="gap-3">
          <Text class="text-base text-zinc-500">Each part is its own bill. Pay a part with the selected method to print its ticket.</Text>
          <Each of={view()?.parts ?? []} key={(p: any) => String(p.billID)}>
            {(p: any) => (
              <View testID={"split-part-" + p().billID} class="flex-row items-center justify-between rounded-xl border border-zinc-200 px-4 py-3 dark:border-zinc-800">
                <View class="flex-1 gap-1">
                  <Text class="text-base font-medium text-zinc-900 dark:text-zinc-100">{p().label}</Text>
                  <Text class="text-sm text-zinc-500">Bill {p().billNumber} · {p().paymentStatus === "paid" ? "Paid" : fmt(p().balance)}</Text>
                  <Each of={p().items} key={(it: any) => String(it.quantity) + "x" + it.name}>
                    {(it: any) => (
                      <Text class="text-sm text-zinc-500">{it().quantity} × {it().name}</Text>
                    )}
                  </Each>
                </View>
                <If when={canSplitAgain(p())}>
                  <View
                    role="button"
                    testID={"split-part-again-" + p().index}
                    accessibilityLabel={"Split " + p().label + " again"}
                    onPress={() => {
                      resplitID.set(p().billID);
                      resplitLabel.set(p().label);
                      count.set(2);
                      mode.set("items");
                      error.set("");
                    }}
                    class="mr-2 min-h-11 justify-center rounded-xl border border-zinc-300 px-4 py-3 active:opacity-80 dark:border-zinc-700"
                  >
                    <Text class="text-base font-medium text-zinc-700 dark:text-zinc-200">Split again</Text>
                  </View>
                </If>
                <If when={p().paymentStatus !== "paid" && p().balance > 0}>
                  <View
                    role="button"
                    testID={"split-part-pay-" + p().index}
                    accessibilityLabel={"Pay " + selectedMethod().label + " " + p().label}
                    onPress={() => pay(p().billID, p().balance)}
                    class="min-h-11 justify-center rounded-xl bg-zinc-900 px-5 py-3 active:opacity-80 dark:bg-zinc-100"
                  >
                    <Text class="text-base font-medium text-white dark:text-zinc-900">Pay {selectedMethod().label}</Text>
                  </View>
                </If>
                <If when={p().paymentStatus === "paid"}>
                  <Text class="text-base font-medium text-green-700">Paid</Text>
                </If>
              </View>
            )}
          </Each>
        </View>
      </If>

      <If when={!isSplit() && !paid() && mode() === "equal" && !more()}>
        <View class="gap-3">
          <Each of={equalParts()} key={(p: any) => p.key}>
            {(p: any) => (
              <View class="flex-row items-center justify-between rounded-xl border border-zinc-200 px-4 py-3 dark:border-zinc-800">
                <View class="gap-1">
                  <Text class="text-base font-medium text-zinc-900 dark:text-zinc-100">{p().label}</Text>
                  <Text testID={"split-share-" + p().key} class="text-lg font-semibold">{fmt(p().amount)}</Text>
                </View>
                <View
                  role="button"
                  testID={"split-pay-" + p().key}
                  accessibilityLabel={"Pay " + selectedMethod().label + " " + p().label}
                  onPress={() => pay(props.billID, p().amount)}
                  class="min-h-11 justify-center rounded-xl bg-zinc-900 px-5 py-3 active:opacity-80 dark:bg-zinc-100"
                >
                  <Text class="text-base font-medium text-white dark:text-zinc-900">Pay {selectedMethod().label}</Text>
                </View>
              </View>
            )}
          </Each>
        </View>
      </If>

      <If when={checksEnabled() && (!isSplit() || resplitID() !== 0) && !paid() && mode() === "items"}>
        <View class="gap-3">
          <If when={resplitID() !== 0}>
            <Text testID="split-again-title" class="text-base text-zinc-700 dark:text-zinc-200">
              Split {resplitLabel()} again into new checks
            </Text>
          </If>
          <View class="flex-row items-center gap-3">
            <Text class="text-base text-zinc-700 dark:text-zinc-200">Parts</Text>
            <View
              role="button"
              testID="split-count-minus"
              accessibilityLabel="Fewer parts"
              onPress={() => stepCount(-1)}
              class="h-11 w-11 items-center justify-center rounded-full bg-zinc-100 active:bg-zinc-200 dark:bg-zinc-800"
            >
              <Text class="text-2xl">−</Text>
            </View>
            <Text testID="split-count" class="w-8 text-center text-lg">{count()}</Text>
            <View
              role="button"
              testID="split-count-plus"
              accessibilityLabel="More parts"
              onPress={() => stepCount(1)}
              class="h-11 w-11 items-center justify-center rounded-full bg-zinc-100 active:bg-zinc-200 dark:bg-zinc-800"
            >
              <Text class="text-2xl">+</Text>
            </View>
          </View>
          <Each of={itemPlans()} key={(p: any) => p.label}>
            {(p: any) => (
              <View class="gap-1 rounded-xl border border-zinc-200 px-4 py-3 dark:border-zinc-800">
                <Text class="text-base font-medium text-zinc-900 dark:text-zinc-100">{p().label}</Text>
                <Each of={p().items} key={(it: any) => String(it.quantity) + "x" + it.name}>
                  {(it: any) => (
                    <Text class="text-sm text-zinc-500">{it().quantity} × {it().name}</Text>
                  )}
                </Each>
              </View>
            )}
          </Each>
          <View
            role="button"
            testID="split-create"
            accessibilityLabel="Create checks"
            onPress={doSplitItems}
            class="min-h-14 items-center justify-center rounded-xl bg-zinc-900 py-4 active:opacity-80 dark:bg-zinc-100"
          >
            <Text class="text-lg font-medium text-white dark:text-zinc-900">Create {count()} checks</Text>
          </View>
          <If when={resplitID() !== 0}>
            <View
              role="button"
              testID="split-again-cancel"
              accessibilityLabel="Cancel split again"
              onPress={() => { resplitID.set(0); resplitLabel.set(""); count.set(2); }}
              class="min-h-11 items-center justify-center py-3 active:opacity-60"
            >
              <Text class="text-base text-zinc-500">Cancel</Text>
            </View>
          </If>
        </View>
      </If>

      <If when={!isSplit() && !paid() && mode() === "amount"}>
        <View class="gap-3">
          <Text class="text-base text-zinc-700 dark:text-zinc-200">
            Amount to pay by {selectedMethod().label}
          </Text>
          <Input
            class="rounded-lg bg-zinc-100 px-3 py-3 text-xl dark:bg-zinc-800"
            testID="split-amount"
            value={amount()}
            keyboardType="decimal-pad"
            placeholder={String(balance())}
            onChange={({ value }: any) => amount.set(value)}
          />
          <View
            role="button"
            testID="split-pay-amount"
            accessibilityLabel={"Pay this amount by " + selectedMethod().label}
            onPress={() => pay(props.billID, Number(amount() || "0"))}
            class="min-h-14 items-center justify-center rounded-xl bg-zinc-900 py-4 active:opacity-80 dark:bg-zinc-100"
          >
            <Text class="text-lg font-medium text-white dark:text-zinc-900">Pay {selectedMethod().label}</Text>
          </View>
        </View>
      </If>

      <If when={isSplit() && view()?.parts?.length > 0}>
        <View
          role="button"
          testID="split-done"
          accessibilityLabel="Back to payment"
          onPress={() => props.onClose()}
          class="min-h-11 items-center justify-center py-3 active:opacity-60"
        >
          <Text class="text-base text-zinc-500">Back to payment</Text>
        </View>
      </If>
    </View>
  );
}
