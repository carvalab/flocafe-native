import { Scroll, signal, Text, View } from "nsgo";
import { equalShares, getCheck, payPartWithMethod, planItems, splitCheck } from "app/split";
import { listPaymentMethods } from "app/payments";
import { splitChecksEnabled } from "app/settings";
import { money, appDecimals, refreshMoneyFormat } from "../ui/money";
import { currentUserID } from "../ui/session";
import { ErrorBanner, errorText } from "../ui/ErrorBanner";
import { look } from "../ui/look";
import { Button } from "../ui/Button";
import { Chip } from "../ui/Chip";
import { Field } from "../ui/Field";
import { PageHeader } from "../ui/PageHeader";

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
    <Scroll testID="split-screen" class="max-w-3xl flex-1">
      <View class="gap-4 pb-6">
      <View class="flex-row items-center justify-between">
        <Button variant="plain" testID="split-back" accessibilityLabel="Back to payment" onPress={() => props.onClose()}>
          <Text class={"text-base " + look.text.secondary}>Payment</Text>
        </Button>
        <PageHeader>Split check</PageHeader>
        <View class="w-24" />
      </View>

      <If when={error() !== ""}>
        <ErrorBanner testID="split-error" text={error()} />
      </If>

      <View class="flex-row flex-wrap gap-2">
        <Each of={paymentMethods()} key={(m: any) => m.key}>
          {(m: any) => (
            <Chip
              testID={"split-method-" + m().key}
              accessibilityLabel={"Pay by " + m().label}
              selected={methodKey() === m().key}
              onPress={() => methodKey.set(m().key)}
            >
              {m().label}
            </Chip>
          )}
        </Each>
      </View>

      <View class={"gap-1 p-5 " + look.card}>
        <Text class={"text-base " + look.text.secondary}>Bill {view()?.billNumber} · Table {view()?.tableNumber}</Text>
        <View class="flex-row items-end justify-between">
          <Text class={"text-lg " + look.text.secondary}>Balance due</Text>
          <Text testID="split-balance" class={"text-4xl font-semibold " + look.text.primary}>
            {fmt(balance())}
          </Text>
        </View>
        <Text testID="split-status" class={"text-base " + look.text.secondary}>
          {paid() ? "Paid" : view()?.paymentStatus === "partial" ? "Part paid" : "Unpaid"}
        </Text>
      </View>

      <If when={receipt() !== null}>
        <View class={"gap-1 p-4 " + look.card}>
          <Text class={"text-base " + look.text.secondary}>Last part paid {fmt(receipt()?.applied ?? 0)}</Text>
          <If when={(receipt()?.change ?? 0) > 0}>
            <Text testID="split-change" class={"text-base " + look.text.primary}>
              Change {fmt(receipt()?.change ?? 0)}
            </Text>
          </If>
          <Text testID="split-ticket-path" class={"text-sm " + look.text.secondary}>{receipt()?.ticketPath}</Text>
        </View>
      </If>

      <If when={!isSplit()}>
        <View class="flex-row gap-2">
          <Chip
            testID="split-mode-equal"
            selected={mode() === "equal" && !more()}
            onPress={() => { mode.set("equal"); more.set(false); }}
          >
            Equal
          </Chip>
          <Chip testID="split-more" selected={more()} onPress={() => more.set(!more())}>
            More
          </Chip>
        </View>
      </If>

      <If when={!isSplit() && more()}>
        <View class="flex-row gap-2">
          <If when={checksEnabled()}>
            <Chip testID="split-mode-items" selected={mode() === "items"} onPress={() => mode.set("items")}>
              By item
            </Chip>
          </If>
          <Chip testID="split-mode-amount" selected={mode() === "amount"} onPress={() => mode.set("amount")}>
            By amount
          </Chip>
        </View>
      </If>

      <If when={!isSplit() && !paid() && mode() === "equal" && !more()}>
        <View class="flex-row items-center gap-3">
          <Text class={"text-base " + look.text.primary}>Equal parts</Text>
          <Button variant="secondary" testID="split-count-minus" accessibilityLabel="Fewer parts" onPress={() => stepCount(-1)}>
            <Text class={"text-2xl " + look.text.primary}>−</Text>
          </Button>
          <Text testID="split-count" class={"w-8 text-center text-lg " + look.text.primary}>{equalCount()}</Text>
          <Button variant="secondary" testID="split-count-plus" accessibilityLabel="More parts" onPress={() => stepCount(1)}>
            <Text class={"text-2xl " + look.text.primary}>+</Text>
          </Button>
        </View>
      </If>

      <If when={isSplit() && resplitID() === 0}>
        <View class="gap-3">
          <Text class={"text-base " + look.text.secondary}>Each part is its own bill. Pay a part with the selected method to print its ticket.</Text>
          <Each of={view()?.parts ?? []} key={(p: any) => String(p.billID)}>
            {(p: any) => (
              <View testID={"split-part-" + p().billID} class={"flex-row items-center justify-between gap-2 px-4 py-3 " + look.card}>
                <View class="flex-1 gap-1">
                  <Text class={"text-base font-medium " + look.text.primary}>{p().label}</Text>
                  <Text class={"text-sm " + look.text.secondary}>Bill {p().billNumber} · {p().paymentStatus === "paid" ? "Paid" : fmt(p().balance)}</Text>
                  <Each of={p().items} key={(it: any) => String(it.quantity) + "x" + it.name}>
                    {(it: any) => (
                      <Text class={"text-sm " + look.text.secondary}>{it().quantity} × {it().name}</Text>
                    )}
                  </Each>
                </View>
                <If when={canSplitAgain(p())}>
                  <Button
                    variant="secondary"
                    testID={"split-part-again-" + p().index}
                    accessibilityLabel={"Split " + p().label + " again"}
                    onPress={() => {
                      resplitID.set(p().billID);
                      resplitLabel.set(p().label);
                      count.set(2);
                      mode.set("items");
                      error.set("");
                    }}
                  >
                    Split again
                  </Button>
                </If>
                <If when={p().paymentStatus !== "paid" && p().balance > 0}>
                  <Button
                    variant="primary"
                    testID={"split-part-pay-" + p().index}
                    accessibilityLabel={"Pay " + selectedMethod().label + " " + p().label}
                    onPress={() => pay(p().billID, p().balance)}
                  >
                    {"Pay " + selectedMethod().label}
                  </Button>
                </If>
                <If when={p().paymentStatus === "paid"}>
                  <Text class={"text-base font-medium " + look.text.success}>Paid</Text>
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
              <View class={"flex-row items-center justify-between gap-2 px-4 py-3 " + look.card}>
                <View class="gap-1">
                  <Text class={"text-base font-medium " + look.text.primary}>{p().label}</Text>
                  <Text testID={"split-share-" + p().key} class={"text-lg font-semibold " + look.text.primary}>{fmt(p().amount)}</Text>
                </View>
                <Button
                  variant="primary"
                  testID={"split-pay-" + p().key}
                  accessibilityLabel={"Pay " + selectedMethod().label + " " + p().label}
                  onPress={() => pay(props.billID, p().amount)}
                >
                  {"Pay " + selectedMethod().label}
                </Button>
              </View>
            )}
          </Each>
        </View>
      </If>

      <If when={checksEnabled() && (!isSplit() || resplitID() !== 0) && !paid() && mode() === "items"}>
        <View class="gap-3">
          <If when={resplitID() !== 0}>
            <Text testID="split-again-title" class={"text-base " + look.text.primary}>
              Split {resplitLabel()} again into new checks
            </Text>
          </If>
          <View class="flex-row items-center gap-3">
            <Text class={"text-base " + look.text.primary}>Parts</Text>
            <Button variant="secondary" testID="split-count-minus" accessibilityLabel="Fewer parts" onPress={() => stepCount(-1)}>
              <Text class={"text-2xl " + look.text.primary}>−</Text>
            </Button>
            <Text testID="split-count" class={"w-8 text-center text-lg " + look.text.primary}>{count()}</Text>
            <Button variant="secondary" testID="split-count-plus" accessibilityLabel="More parts" onPress={() => stepCount(1)}>
              <Text class={"text-2xl " + look.text.primary}>+</Text>
            </Button>
          </View>
          <Each of={itemPlans()} key={(p: any) => p.label}>
            {(p: any) => (
              <View class={"gap-1 px-4 py-3 " + look.card}>
                <Text class={"text-base font-medium " + look.text.primary}>{p().label}</Text>
                <Each of={p().items} key={(it: any) => String(it.quantity) + "x" + it.name}>
                  {(it: any) => (
                    <Text class={"text-sm " + look.text.secondary}>{it().quantity} × {it().name}</Text>
                  )}
                </Each>
              </View>
            )}
          </Each>
          <Button variant="primary" testID="split-create" accessibilityLabel="Create checks" onPress={doSplitItems}>
            {"Create " + count() + " checks"}
          </Button>
          <If when={resplitID() !== 0}>
            <Button
              variant="plain"
              testID="split-again-cancel"
              accessibilityLabel="Cancel split again"
              onPress={() => { resplitID.set(0); resplitLabel.set(""); count.set(2); }}
            >
              <Text class={"text-base " + look.text.secondary}>Cancel</Text>
            </Button>
          </If>
        </View>
      </If>

      <If when={!isSplit() && !paid() && mode() === "amount"}>
        <View class="gap-3">
          <Field
            label={"Amount to pay by " + selectedMethod().label}
            testID="split-amount"
            value={amount()}
            keyboardType="decimal-pad"
            placeholder={String(balance())}
            onChange={({ value }: any) => amount.set(value)}
          />
          <Button
            variant="primary"
            testID="split-pay-amount"
            accessibilityLabel={"Pay this amount by " + selectedMethod().label}
            onPress={() => pay(props.billID, Number(amount() || "0"))}
          >
            {"Pay " + selectedMethod().label}
          </Button>
        </View>
      </If>

      <If when={isSplit() && view()?.parts?.length > 0}>
        <Button variant="plain" testID="split-done" accessibilityLabel="Back to payment" onPress={() => props.onClose()}>
          <Text class={"text-base " + look.text.secondary}>Back to payment</Text>
        </Button>
      </If>
      </View>
    </Scroll>
  );
}
