import { Scroll, signal, Text, View } from "nsgo";
import { Input } from "nsgo/base";
import { getCustomer, listCustomers, saveCustomer } from "app/customers";
import { money, refreshMoneyFormat } from "../ui/money";
import { currentUserID } from "../ui/session";
import { ErrorBanner, errorText } from "../ui/ErrorBanner";
import { look } from "../ui/look";

const pill = look.chip.off + " min-h-0 px-2.5 py-0.5 text-xs " + look.text.secondary;
const field = look.input + " min-h-11 py-3";
const row = look.row + " min-h-16 gap-1 px-4 py-3 rounded-none";
const action = look.row + " min-h-11 justify-center self-start px-3";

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
        <Text testID="customers-status" class={"text-sm " + look.text.secondary}>{status()}</Text>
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
            <View role="button" testID="customers-new" accessibilityLabel="New customer" onPress={startNew} class={look.button.primary}>
              <Text class={"text-base font-medium " + look.text.onAccent}>New customer</Text>
            </View>
          </View>
          <If when={rows().length === 0}>
            <Text testID="customers-empty" class={"text-base " + look.text.secondary}>No customers found.</Text>
          </If>
          <Scroll class="flex-1">
            <If when={rows().length > 0}>
            <View class={"overflow-hidden pb-4 " + look.card}>
              <Each of={rows()} key={(c: any) => c.id}>
                {(c: any, i: any) => (
                  <View>
                    <If when={i() > 0}>
                      <View class={"mx-4 " + look.separator} />
                    </If>
                    <View
                      role="button"
                      testID={"customer-row-" + c().id}
                      accessibilityLabel={"Open " + c().name}
                      onPress={() => openDetail(c())}
                      class={row}
                    >
                      <View class="flex-row items-center justify-between gap-2">
                        <Text class={"flex-1 text-base font-medium " + look.text.primary}>{c().name}</Text>
                        <Text class={"text-sm tabular-nums " + look.text.secondary}>{c().phone ? c().phone : c().email}</Text>
                      </View>
                      <View class="flex-row flex-wrap items-center gap-2 pt-1">
                        <Text class={pill}>{c().visits === 1 ? "1 visit" : c().visits + " visits"}</Text>
                        <Text class={pill + " tabular-nums"}>{money(c().totalSpent)}</Text>
                        <If when={c().walletBalance > 0}>
                          <Text class={pill + " tabular-nums"}>{c().walletBalance} pts</Text>
                        </If>
                      </View>
                    </View>
                  </View>
                )}
              </Each>
            </View>
            </If>
          </Scroll>
        </View>
      </If>

      <If when={mode() === "detail" && detail() !== null}>
        <View testID="customers-detail" class={"max-w-3xl flex-1 gap-4 p-5 " + look.card}>
          <View class="flex-row items-start justify-between gap-3">
            <View class="flex-1 gap-1">
              <Text testID="customers-detail-name" class={"text-xl font-semibold " + look.text.primary}>
                {detail()?.name}
              </Text>
              <Text class={"text-sm " + look.text.secondary}>
                {[detail()?.phone, detail()?.email].filter((v: any) => v).join(" · ")}
              </Text>
              <If when={detail()?.address !== ""}>
                <Text class={"text-sm " + look.text.secondary}>{detail()?.address}</Text>
              </If>
              <If when={detail()?.notes !== ""}>
                <Text class={"text-sm " + look.text.secondary}>Notes: {detail()?.notes}</Text>
              </If>
            </View>
            <View class="flex-row gap-2">
              <View
                role="button"
                testID="customers-back"
                accessibilityLabel="Back"
                onPress={() => {
                  status.set("");
                  mode.set("list");
                }}
                class={look.button.secondary}
              >
                <Text class={"text-base font-medium " + look.text.primary}>Back</Text>
              </View>
              <View role="button" testID="customers-edit" accessibilityLabel="Edit" onPress={startEdit} class={look.button.secondary}>
                <Text class={"text-base font-medium " + look.text.primary}>Edit</Text>
              </View>
            </View>
          </View>
          <View class="flex-row flex-wrap gap-2">
            <Text testID="customers-detail-visits" class={pill}>
              {detail()?.visits === 1 ? "1 visit" : detail()?.visits + " visits"}
            </Text>
            <Text testID="customers-detail-spent" class={pill + " tabular-nums"}>{money(detail()?.totalSpent)} spent</Text>
            <Text testID="customers-detail-wallet" class={pill + " tabular-nums"}>
              Points {detail()?.walletBalance ?? 0} pts · {money(detail()?.walletBalance)}
            </Text>
          </View>
          <Scroll class="flex-1">
            <View class="gap-3 pb-3 pr-1">
              <Text class={"text-base font-semibold " + look.text.primary}>Order history</Text>
              <If when={(detail()?.recentOrders || []).length === 0}>
                <Text testID="customers-no-orders" class={"text-base " + look.text.secondary}>No orders yet.</Text>
              </If>
              <If when={(detail()?.recentOrders || []).length > 0}>
              <View class={"overflow-hidden " + look.card}>
                <Each of={detail()?.recentOrders || []} key={(o: any) => String(o.id)}>
                  {(o: any, i: any) => (
                    <View>
                      <If when={i() > 0}>
                        <View class={"mx-4 " + look.separator} />
                      </If>
                      <View class="flex-row items-center justify-between gap-2 px-4 py-3">
                        <View class="flex-1 gap-1">
                          <Text class={"text-base font-medium " + look.text.primary}>{o().orderNumber || "#" + o().id}</Text>
                          <Text class={"text-sm " + look.text.secondary}>{o().createdAt} · {o().status}</Text>
                        </View>
                        <Text class={"text-base tabular-nums " + look.text.primary}>{money(o().total)}</Text>
                      </View>
                    </View>
                  )}
                </Each>
              </View>
              </If>
              <If when={(detail()?.loyaltyHistory || []).length > 0}>
                <Text class={"pt-1 text-base font-semibold " + look.text.primary}>Loyalty</Text>
              </If>
              <Each of={detail()?.loyaltyHistory || []} key={(e: any) => e.createdAt + e.type + String(e.amount)}>
                {(e: any) => (
                  <View class="flex-row items-center justify-between gap-2 px-1 py-2">
                    <Text class={"flex-1 text-sm " + look.text.secondary}>
                      {e().type} · {e().description || e().createdAt}
                    </Text>
                    <Text class={"text-sm tabular-nums " + look.text.primary}>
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
        <View class={"max-w-2xl flex-1 gap-4 p-5 " + look.card}>
          <Text class={"text-xl font-semibold " + look.text.primary}>
            {cID() === "" ? "New customer" : "Edit customer"}
          </Text>
          <Scroll class="flex-1">
            <View class="gap-3 pb-3 pr-1">
              <View class="gap-1">
                <Text class={"text-sm font-medium " + look.text.secondary}>Name</Text>
                <Input class={field} testID="customers-name" value={cName()} onChange={({ value }: any) => cName.set(value)} />
              </View>
              <View class="gap-1">
                <Text class={"text-sm font-medium " + look.text.secondary}>Phone</Text>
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
                <Text class={"text-sm font-medium " + look.text.secondary}>Email</Text>
                <Input class={field} testID="customers-email" value={cEmail()} onChange={({ value }: any) => cEmail.set(value)} />
              </View>
              <View
                role="button"
                testID="customers-advanced"
                accessibilityLabel="Advanced customer fields"
                onPress={() => advanced.set(!advanced())}
                class={action}
              >
                <Text class={"text-base font-medium " + look.accent.text}>
                  {advanced() ? "Hide advanced" : "Advanced"}
                </Text>
              </View>
              <If when={advanced()}>
                <View class={"gap-3 p-4 " + look.card}>
                  <View class="gap-1">
                    <Text class={"text-sm font-medium " + look.text.secondary}>Address</Text>
                    <Input class={field} testID="customers-address" value={cAddress()} onChange={({ value }: any) => cAddress.set(value)} />
                  </View>
                  <View class="gap-1">
                    <Text class={"text-sm font-medium " + look.text.secondary}>Notes</Text>
                    <Input class={field} testID="customers-notes" value={cNotes()} onChange={({ value }: any) => cNotes.set(value)} />
                  </View>
                </View>
              </If>
            </View>
          </Scroll>
          <View class="flex-row flex-wrap items-center gap-2 pt-2">
            <View
              role="button"
              testID="customers-cancel"
              accessibilityLabel="Cancel"
              onPress={() => {
                error.set("");
                mode.set(cID() === "" ? "list" : "detail");
              }}
              class={look.button.secondary}
            >
              <Text class={"text-base font-medium " + look.text.primary}>Cancel</Text>
            </View>
            <View role="button" testID="customers-save" accessibilityLabel="Save customer" onPress={submit} class={look.button.primary}>
              <Text class={"text-base font-medium " + look.text.onAccent}>Save customer</Text>
            </View>
          </View>
        </View>
      </If>
    </View>
  );
}
