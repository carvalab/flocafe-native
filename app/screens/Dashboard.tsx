import { Scroll, signal, Text, View } from "nsgo";
import { getDashboard } from "app/dashboard";
import { money, refreshMoneyFormat } from "../ui/money";
import { currentUserID } from "../ui/session";
import { ErrorBanner, errorText } from "../ui/ErrorBanner";
import { look } from "../ui/look";
import { Chip } from "../ui/Chip";
import { PageHeader } from "../ui/PageHeader";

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
      <PageHeader>Dashboard</PageHeader>
      <View class="flex-row items-center justify-end gap-2">
        <Each of={ranges} key={(r: any) => r.id}>
          {(r: any) => (
            <Chip
              testID={"dash-range-" + r().id}
              accessibilityLabel={"Show " + r().label}
              selected={range() === r().id}
              onPress={() => load(r().id)}
            >
              {r().label}
            </Chip>
          )}
        </Each>
      </View>

      <If when={error() !== ""}>
        <ErrorBanner testID="dashboard-error" text={error()} />
      </If>

      <If when={stats() === null && error() === ""}>
        <Text class={"text-base " + look.text.secondary}>Loading sales...</Text>
      </If>

      <If when={stats() !== null}>
        <View class="flex-1 gap-4">
          <View class={"flex-row overflow-hidden " + look.card}>
            <View class="flex-1 gap-1 p-5">
              <Text class={"text-sm " + look.text.secondary}>Sales</Text>
              <Text testID="dash-sales" class={"text-3xl font-semibold tabular-nums " + look.text.primary}>
                {money(stats()?.net ?? 0)}
              </Text>
              <Text class={"text-sm tabular-nums " + look.text.muted}>
                Gross {money(stats()?.gross ?? 0)} · Refunds {money(stats()?.refunded ?? 0)}
              </Text>
            </View>
            <View class={look.separator + " w-px h-auto self-stretch"} />
            <View class="flex-1 gap-1 p-5">
              <Text class={"text-sm " + look.text.secondary}>Orders</Text>
              <Text testID="dash-orders" class={"text-3xl font-semibold tabular-nums " + look.text.primary}>
                {String(stats()?.ordersCount ?? 0)}
              </Text>
              <Text class={"text-sm tabular-nums " + look.text.muted}>
                {String(stats()?.paidOrders ?? 0)} paid · Tax {money(stats()?.tax ?? 0)}
              </Text>
            </View>
            <View class={look.separator + " w-px h-auto self-stretch"} />
            <View class="flex-1 gap-1 p-5">
              <Text class={"text-sm " + look.text.secondary}>Average ticket</Text>
              <Text testID="dash-average" class={"text-3xl font-semibold tabular-nums " + look.text.primary}>
                {money(stats()?.averageTicket ?? 0)}
              </Text>
              <Text class={"text-sm tabular-nums " + look.text.muted}>
                {String(stats()?.billCount ?? 0)} bills · Disc {money(stats()?.discounts ?? 0)}
              </Text>
            </View>
          </View>

          <Scroll class="flex-1">
            <View class="gap-4 pb-4">
              <View class={"gap-3 p-5 " + look.card}>
                <Text class={"text-base font-semibold " + look.text.primary}>Sales by hour</Text>
                <View class="flex-row items-end gap-2">
                  <View class="h-24 justify-between items-end">
                    <Text testID="dash-hour-max" class={"text-xs tabular-nums " + look.text.secondary}>
                      {money(maxHour())}
                    </Text>
                    <Text testID="dash-hour-zero" class={"text-xs tabular-nums " + look.text.secondary}>
                      {money(0)}
                    </Text>
                  </View>
                  <View class="flex-1 gap-1">
                    <View class={look.separator} />
                    <View class="h-24 flex-row items-end gap-1" testID="dash-hours-chart">
                      <Each of={stats()?.salesByHour || []} key={(h: any) => h.hour}>
                        {(h: any) => (
                          <View class="flex-1 items-center justify-end" testID={"dash-bar-" + h().hour}>
                            <View
                              class={"w-full rounded-sm " + look.accent.fill}
                              style={{ height: barHeight(h()) }}
                            />
                          </View>
                        )}
                      </Each>
                    </View>
                    <View class={look.separator} />
                  </View>
                </View>
                <View class="gap-2">
                  <View class={look.separator} />
                  <View class="flex-row justify-between">
                    <Text class={"text-xs tabular-nums " + look.text.muted}>0h</Text>
                    <Text class={"text-xs tabular-nums " + look.text.muted}>6h</Text>
                    <Text class={"text-xs tabular-nums " + look.text.muted}>12h</Text>
                    <Text class={"text-xs tabular-nums " + look.text.muted}>18h</Text>
                    <Text class={"text-xs tabular-nums " + look.text.muted}>23h</Text>
                  </View>
                </View>
              </View>

              <View class="flex-row gap-4">
                <View testID="dash-payments-card" class={"flex-1 gap-1 p-5 " + look.card}>
                  <Text class={"text-base font-semibold " + look.text.primary}>Payments</Text>
                  <If when={(stats()?.payments || []).length === 0}>
                    <Text testID="dash-no-payments" class={"text-base " + look.text.secondary}>
                      No payments in this range.
                    </Text>
                  </If>
                  <Each of={stats()?.payments || []} key={(p: any) => p.method}>
                    {(p: any) => (
                      <View class="flex-row justify-between gap-3 py-1" testID={"dash-payment-" + p().method}>
                        <Text class={"text-base " + look.text.secondary}>
                          {p().method} · {String(p().count)}
                        </Text>
                        <Text class={"text-base font-medium tabular-nums " + look.text.primary}>
                          {money(p().total)}
                        </Text>
                      </View>
                    )}
                  </Each>
                </View>
                <View testID="dash-top-card" class={"flex-1 gap-1 p-5 " + look.card}>
                  <Text class={"text-base font-semibold " + look.text.primary}>Top products</Text>
                  <If when={(stats()?.topProducts || []).length === 0}>
                    <Text testID="dash-no-products" class={"text-base " + look.text.secondary}>
                      No products sold in this range.
                    </Text>
                  </If>
                  <Each of={stats()?.topProducts || []} key={(p: any) => p.productID}>
                    {(p: any) => (
                      <View class="flex-row justify-between gap-3 py-1" testID={"dash-top-" + p().productID}>
                        <Text class={"flex-1 text-base " + look.text.secondary}>
                          {p().productName} · {String(p().quantity)}
                        </Text>
                        <Text class={"text-base font-medium tabular-nums " + look.text.primary}>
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
