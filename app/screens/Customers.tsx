import { Scroll, signal, Text, View } from "nsgo";
import { Input } from "nsgo/base";
import { Button } from "nsgo/ui";
import { getCustomer, listCustomers, saveCustomer } from "app/customers";
import { money, refreshMoneyFormat } from "../ui/money";
import { currentUserID } from "../ui/session";
import { ErrorBanner, errorText } from "../ui/ErrorBanner";

const chip = "rounded-full bg-zinc-100 px-3 py-1 text-sm text-zinc-600 dark:bg-zinc-800 dark:text-zinc-300";
const field = "rounded-lg bg-zinc-100 px-3 py-3 text-base dark:bg-zinc-800";

export function Customers() {
  refreshMoneyFormat();
  const rows = signal<any[]>([]);
  const query = signal("");
  const mode = signal<"list" | "detail" | "edit">("list");
  const detail = signal<any>(null);
  const error = signal("");
  const status = signal("");
  const advanced = signal(false);

  const cID = signal("");
  const cName = signal("");
  const cPhone = signal("");
  const cEmail = signal("");
  const cAddress = signal("");
  const cNotes = signal("");

  const search = (q: string) => {
    try {
      rows.set(listCustomers(currentUserID(), q));
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  try {
    search("");
  } catch (e: any) {
    error.set(errorText(e));
  }

  const onSearch = (value: string) => {
    query.set(value);
    error.set("");
    search(value);
  };

  const openDetail = (c: any) => {
    try {
      error.set("");
      status.set("");
      detail.set(getCustomer(currentUserID(), c.id));
      mode.set("detail");
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  const startNew = () => {
    error.set("");
    status.set("");
    cID.set("");
    cName.set("");
    cPhone.set("");
    cEmail.set("");
    cAddress.set("");
    cNotes.set("");
    advanced.set(false);
    mode.set("edit");
  };

  const startEdit = () => {
    const c = detail();
    if (!c) return;
    error.set("");
    status.set("");
    cID.set(c.id);
    cName.set(c.name || "");
    cPhone.set(c.phone || "");
    cEmail.set(c.email || "");
    cAddress.set(c.address || "");
    cNotes.set(c.notes || "");
    advanced.set(false);
    mode.set("edit");
  };

  const submit = () => {
    try {
      error.set("");
      status.set("");
      const saved = saveCustomer(currentUserID(), {
        id: cID(),
        name: cName(),
        email: cEmail(),
        phone: cPhone(),
        countryCode: "",
        address: cAddress(),
        notes: cNotes(),
      });
      search(query());
      detail.set(getCustomer(currentUserID(), String(saved.id)));
      mode.set("detail");
      status.set("Saved");
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  return (
    <View testID="customers-screen" class="flex-1 gap-4">
      <If when={status() !== ""}>
        <Text testID="customers-status" class="text-base text-zinc-500">{status()}</Text>
      </If>
      <If when={error() !== ""}>
        <ErrorBanner testID="customers-error" text={error()} />
      </If>

      <If when={mode() === "list"}>
        <View class="max-w-3xl flex-1 gap-3">
          <View class="flex-row items-center gap-3">
            <View class="flex-1">
              <Input
                class={field}
                testID="customers-search"
                value={query()}
                placeholder="Search by name, phone or email"
                onChange={({ value }: any) => onSearch(value)}
              />
            </View>
            <Button
              testID="customers-new"
              text="New customer"
              variant="primary"
              style={{ height: 48 }}
              textStyle={{ fontSize: 16 } as any}
              onPress={startNew}
            />
          </View>
          <If when={rows().length === 0}>
            <Text testID="customers-empty" class="text-base text-zinc-500">No customers found.</Text>
          </If>
          <Scroll class="flex-1">
            <View class="gap-2 pb-4 pr-1">
              <Each of={rows()} key={(c: any) => c.id}>
                {(c: any) => (
                  <View
                    role="button"
                    testID={"customer-row-" + c().id}
                    accessibilityLabel={"Open " + c().name}
                    onPress={() => openDetail(c())}
                    class="min-h-16 gap-1 rounded-xl border border-zinc-200 px-4 py-3 active:bg-zinc-100 dark:border-zinc-800 dark:active:bg-zinc-900"
                  >
                    <View class="flex-row items-center justify-between gap-2">
                      <Text class="flex-1 text-lg text-zinc-900 dark:text-zinc-100">{c().name}</Text>
                      <Text class="text-base text-zinc-500">{c().phone ? c().phone : c().email}</Text>
                    </View>
                    <View class="flex-row flex-wrap items-center gap-2">
                      <Text class={chip}>{c().visits === 1 ? "1 visit" : c().visits + " visits"}</Text>
                      <Text class={chip}>{money(c().totalSpent)}</Text>
                      <If when={c().walletBalance > 0}>
                        <Text class={chip}>{c().walletBalance} pts</Text>
                      </If>
                    </View>
                  </View>
                )}
              </Each>
            </View>
          </Scroll>
        </View>
      </If>

      <If when={mode() === "detail" && detail() !== null}>
        <View testID="customers-detail" class="max-w-3xl flex-1 gap-4 rounded-2xl border border-zinc-200 p-5 dark:border-zinc-800">
          <View class="flex-row items-start justify-between gap-3">
            <View class="flex-1 gap-1">
              <Text testID="customers-detail-name" class="text-2xl font-semibold text-zinc-900 dark:text-zinc-100">
                {detail()?.name}
              </Text>
              <Text class="text-base text-zinc-500">
                {[detail()?.phone, detail()?.email].filter((v: any) => v).join(" · ")}
              </Text>
              <If when={detail()?.address !== ""}>
                <Text class="text-base text-zinc-500">{detail()?.address}</Text>
              </If>
              <If when={detail()?.notes !== ""}>
                <Text class="text-base text-zinc-500">Notes: {detail()?.notes}</Text>
              </If>
            </View>
            <View class="flex-row gap-2">
              <Button
                testID="customers-back"
                text="Back"
                variant="secondary"
                style={{ height: 48 }}
                textStyle={{ fontSize: 16 } as any}
                onPress={() => {
                  status.set("");
                  mode.set("list");
                }}
              />
              <Button
                testID="customers-edit"
                text="Edit"
                variant="secondary"
                style={{ height: 48 }}
                textStyle={{ fontSize: 16 } as any}
                onPress={startEdit}
              />
            </View>
          </View>
          <View class="flex-row flex-wrap gap-2">
            <Text testID="customers-detail-visits" class={chip}>
              {detail()?.visits === 1 ? "1 visit" : detail()?.visits + " visits"}
            </Text>
            <Text testID="customers-detail-spent" class={chip}>{money(detail()?.totalSpent)} spent</Text>
            <Text testID="customers-detail-wallet" class={chip}>
              Points {detail()?.walletBalance ?? 0} pts · {money(detail()?.walletBalance)}
            </Text>
          </View>
          <Scroll class="flex-1">
            <View class="gap-2 pb-3 pr-1">
              <Text class="text-lg font-semibold text-zinc-900 dark:text-zinc-100">Order history</Text>
              <If when={(detail()?.recentOrders || []).length === 0}>
                <Text testID="customers-no-orders" class="text-base text-zinc-500">No orders yet.</Text>
              </If>
              <Each of={detail()?.recentOrders || []} key={(o: any) => String(o.id)}>
                {(o: any) => (
                  <View class="flex-row items-center justify-between gap-2 rounded-xl border border-zinc-200 px-4 py-3 dark:border-zinc-800">
                    <View class="flex-1 gap-1">
                      <Text class="text-base text-zinc-900 dark:text-zinc-100">{o().orderNumber || "#" + o().id}</Text>
                      <Text class="text-sm text-zinc-500">{o().createdAt} · {o().status}</Text>
                    </View>
                    <Text class="text-base text-zinc-900 dark:text-zinc-100">{money(o().total)}</Text>
                  </View>
                )}
              </Each>
              <If when={(detail()?.loyaltyHistory || []).length > 0}>
                <Text class="pt-2 text-lg font-semibold text-zinc-900 dark:text-zinc-100">Loyalty</Text>
              </If>
              <Each of={detail()?.loyaltyHistory || []} key={(e: any) => e.createdAt + e.type + String(e.amount)}>
                {(e: any) => (
                  <View class="flex-row items-center justify-between gap-2 px-1 py-2">
                    <Text class="flex-1 text-base text-zinc-600 dark:text-zinc-300">
                      {e().type} · {e().description || e().createdAt}
                    </Text>
                    <Text class="text-base text-zinc-900 dark:text-zinc-100">
                      {e().type === "credit" ? "+" : "-"}{e().amount} pts
                    </Text>
                  </View>
                )}
              </Each>
            </View>
          </Scroll>
        </View>
      </If>

      <If when={mode() === "edit"}>
        <View class="max-w-2xl flex-1 gap-4 rounded-2xl border border-zinc-200 p-5 dark:border-zinc-800">
          <Text class="text-xl font-semibold text-zinc-900 dark:text-zinc-100">
            {cID() === "" ? "New customer" : "Edit customer"}
          </Text>
          <Scroll class="flex-1">
            <View class="gap-3 pb-3 pr-1">
              <View class="gap-1">
                <Text class="text-base text-zinc-500">Name</Text>
                <Input class={field} testID="customers-name" value={cName()} onChange={({ value }: any) => cName.set(value)} />
              </View>
              <View class="gap-1">
                <Text class="text-base text-zinc-500">Phone</Text>
                <Input
                  class={field}
                  testID="customers-phone"
                  value={cPhone()}
                  placeholder="+91 98765 43210"
                  keyboardType="phone-pad"
                  onChange={({ value }: any) => cPhone.set(value)}
                />
              </View>
              <View class="gap-1">
                <Text class="text-base text-zinc-500">Email</Text>
                <Input class={field} testID="customers-email" value={cEmail()} onChange={({ value }: any) => cEmail.set(value)} />
              </View>
              <View
                role="button"
                testID="customers-advanced"
                accessibilityLabel="Advanced customer fields"
                onPress={() => advanced.set(!advanced())}
                class="min-h-11 justify-center self-start rounded-lg px-2 py-3 active:opacity-60"
              >
                <Text class="text-base font-medium text-zinc-600 dark:text-zinc-300">
                  {advanced() ? "Hide advanced" : "Advanced"}
                </Text>
              </View>
              <If when={advanced()}>
                <View class="gap-3 rounded-xl bg-zinc-50 p-3 dark:bg-zinc-900">
                  <View class="gap-1">
                    <Text class="text-base text-zinc-500">Address</Text>
                    <Input class={field} testID="customers-address" value={cAddress()} onChange={({ value }: any) => cAddress.set(value)} />
                  </View>
                  <View class="gap-1">
                    <Text class="text-base text-zinc-500">Notes</Text>
                    <Input class={field} testID="customers-notes" value={cNotes()} onChange={({ value }: any) => cNotes.set(value)} />
                  </View>
                </View>
              </If>
            </View>
          </Scroll>
          <View class="flex-row flex-wrap items-center gap-2 pt-2">
            <Button
              testID="customers-cancel"
              text="Cancel"
              variant="secondary"
              style={{ height: 48 }}
              textStyle={{ fontSize: 16 } as any}
              onPress={() => {
                error.set("");
                mode.set(cID() === "" ? "list" : "detail");
              }}
            />
            <Button
              testID="customers-save"
              text="Save customer"
              variant="primary"
              style={{ height: 48 }}
              textStyle={{ fontSize: 16 } as any}
              onPress={submit}
            />
          </View>
        </View>
      </If>
    </View>
  );
}
