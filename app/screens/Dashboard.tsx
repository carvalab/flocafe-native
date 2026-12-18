import { Scroll, signal, Text, View } from "nsgo";
import { Button } from "nsgo/ui";
import { getDashboard } from "app/dashboard";
import { money, refreshMoneyFormat } from "../ui/money";
import { currentUserID } from "../ui/session";
import { ErrorBanner, errorText } from "../ui/ErrorBanner";

const ranges = [
  { id: "today", label: "Today" },
  { id: "7d", label: "7 days" },
  { id: "30d", label: "30 days" },
];

export function Dashboard() {
  refreshMoneyFormat();
  const range = signal("today");
  const stats = signal<any>(null);
  const error = signal("");

  const load = (id: string) => {
    range.set(id);
    try {
      error.set("");
      stats.set(getDashboard(currentUserID(), id, ""));
    } catch (e: any) {
      stats.set(null);
      error.set(errorText(e));
    }
  };

  try {
    if (stats() === null && error() === "") load("today");
  } catch (e: any) {
    error.set(errorText(e));
  }

  const maxHour = () => {
    const hours = stats()?.salesByHour || [];
    return Math.max(1, ...hours.map((h: any) => Number(h.sales || 0)));
  };
  const barHeight = (h: any) => Math.max(3, Math.round((Number(h.sales || 0) / maxHour()) * 96));

  return (
    <View testID="dashboard-screen" class="flex-1 gap-4">
      <View class="flex-row items-center justify-end gap-2">
        <Each of={ranges} key={(r: any) => r.id}>
          {(r: any) => (
            <Button
              testID={"dash-range-" + r().id}
              text={r().label}
              variant={range() === r().id ? "primary" : "secondary"}
              style={{ height: 48 }}
              textStyle={{ fontSize: 16 } as any}
              onPress={() => load(r().id)}
            />
          )}
        </Each>
      </View>

      <If when={error() !== ""}>
        <ErrorBanner testID="dashboard-error" text={error()} />
      </If>

      <If when={stats() === null && error() === ""}>
        <Text class="text-base text-zinc-500">Loading sales...</Text>
      </If>

      <If when={stats() !== null}>
        <View class="flex-1 gap-4">
          <View class="grid grid-cols-3 gap-4">
            <View class="gap-1 rounded-2xl border border-zinc-200 p-5 dark:border-zinc-800">
              <Text class="text-base text-zinc-500">Sales</Text>
              <Text testID="dash-sales" class="text-4xl font-semibold text-zinc-900 dark:text-zinc-100">
                {money(stats()?.net ?? 0)}
              </Text>
              <Text class="text-sm text-zinc-500">
                Gross {money(stats()?.gross ?? 0)} · Refunds {money(stats()?.refunded ?? 0)}
              </Text>
            </View>
            <View class="gap-1 rounded-2xl border border-zinc-200 p-5 dark:border-zinc-800">
              <Text class="text-base text-zinc-500">Orders</Text>
              <Text testID="dash-orders" class="text-4xl font-semibold text-zinc-900 dark:text-zinc-100">
                {String(stats()?.ordersCount ?? 0)}
              </Text>
              <Text class="text-sm text-zinc-500">
                {String(stats()?.paidOrders ?? 0)} paid · Tax {money(stats()?.tax ?? 0)}
              </Text>
            </View>
            <View class="gap-1 rounded-2xl border border-zinc-200 p-5 dark:border-zinc-800">
              <Text class="text-base text-zinc-500">Average ticket</Text>
              <Text testID="dash-average" class="text-4xl font-semibold text-zinc-900 dark:text-zinc-100">
                {money(stats()?.averageTicket ?? 0)}
              </Text>
              <Text class="text-sm text-zinc-500">
                {String(stats()?.billCount ?? 0)} bills · Disc {money(stats()?.discounts ?? 0)}
              </Text>
            </View>
          </View>

          <Scroll class="flex-1">
            <View class="gap-4 pb-4">
              <View class="gap-2 rounded-2xl border border-zinc-200 p-5 dark:border-zinc-800">
                <Text class="text-xl font-semibold text-zinc-900 dark:text-zinc-100">Sales by hour</Text>
                <View class="h-28 flex-row items-end gap-1" testID="dash-hours-chart">
                  <Each of={stats()?.salesByHour || []} key={(h: any) => h.hour}>
                    {(h: any) => (
                      <View class="flex-1 items-center justify-end" testID={"dash-bar-" + h().hour}>
                        <View
                          class="w-full rounded bg-zinc-800 dark:bg-zinc-200"
                          style={{ height: barHeight(h()) }}
                        />
                      </View>
                    )}
                  </Each>
                </View>
                <View class="flex-row justify-between">
                  <Text class="text-sm text-zinc-500">0h</Text>
                  <Text class="text-sm text-zinc-500">6h</Text>
                  <Text class="text-sm text-zinc-500">12h</Text>
                  <Text class="text-sm text-zinc-500">18h</Text>
                  <Text class="text-sm text-zinc-500">23h</Text>
                </View>
              </View>

              <View class="flex-row gap-4">
                <View class="flex-1 gap-2 rounded-2xl border border-zinc-200 p-5 dark:border-zinc-800">
                  <Text class="text-xl font-semibold text-zinc-900 dark:text-zinc-100">Payments</Text>
                  <If when={(stats()?.payments || []).length === 0}>
                    <Text testID="dash-no-payments" class="text-base text-zinc-500">
                      No payments in this range.
                    </Text>
                  </If>
                  <Each of={stats()?.payments || []} key={(p: any) => p.method}>
                    {(p: any) => (
                      <View class="flex-row justify-between" testID={"dash-payment-" + p().method}>
                        <Text class="text-lg text-zinc-700 dark:text-zinc-300">
                          {p().method} · {String(p().count)}
                        </Text>
                        <Text class="text-lg font-medium text-zinc-900 dark:text-zinc-100">
                          {money(p().total)}
                        </Text>
                      </View>
                    )}
                  </Each>
                </View>
                <View class="flex-1 gap-2 rounded-2xl border border-zinc-200 p-5 dark:border-zinc-800">
                  <Text class="text-xl font-semibold text-zinc-900 dark:text-zinc-100">Top products</Text>
                  <If when={(stats()?.topProducts || []).length === 0}>
                    <Text testID="dash-no-products" class="text-base text-zinc-500">
                      No products sold in this range.
                    </Text>
                  </If>
                  <Each of={stats()?.topProducts || []} key={(p: any) => p.productID}>
                    {(p: any) => (
                      <View class="flex-row justify-between" testID={"dash-top-" + p().productID}>
                        <Text class="flex-1 text-lg text-zinc-700 dark:text-zinc-300">
                          {p().productName} · {String(p().quantity)}
                        </Text>
                        <Text class="text-lg font-medium text-zinc-900 dark:text-zinc-100">
                          {money(p().revenue)}
                        </Text>
                      </View>
                    )}
                  </Each>
                </View>
              </View>
            </View>
          </Scroll>
        </View>
      </If>
    </View>
  );
}
