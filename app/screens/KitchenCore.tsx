// The kitchen board: tickets by station for the chef's stations, the elapsed
// time of each ticket that ticks, and the preparing/ready buttons. It takes a
// hub object so the native device and the web page share it.
import { effect, signal, Text, View } from "nsgo";
import { ErrorBanner, errorText } from "../ui/ErrorBanner";

export type KitchenItem = {
  id: number;
  productName: string;
  quantity: number;
  status: string;
  specialInstructions: string;
  addons?: { id: string; name: string; quantity: number }[];
};

export type KitchenOrder = {
  id: number;
  orderNumber: string;
  tableName: string;
  orderNotes: string;
  createdAt: string;
  items: KitchenItem[];
};

export type KitchenStation = { id: string; name: string; isActive?: boolean };

export type KitchenHub = {
  userName: () => string;
  listStations: () => Promise<KitchenStation[]> | KitchenStation[];
  display: (stationID: string) => Promise<{ station: any; orders: KitchenOrder[] }> | { station: any; orders: KitchenOrder[] };
  updateItem: (itemID: number, status: string, expected: string) => Promise<any> | any;
  events: (afterSeq: number) => Promise<{ seq: number; reconnected: boolean }>;
  signOut: () => void;
};

// hubBaseFrom picks the hub origin for the web kitchen. The web build runs in
// a hidden about:blank iframe realm: its location.origin is "null", but
// document.baseURI is the page's URL and parent.location.origin is the hub.
// The hub is always the page origin. Only the TSX test runtime, which has no
// location and no base URL, uses the stub base the test injects.
export function hubBaseFrom(env: any, injected: any): string {
  if (typeof injected === "string" && injected !== "") return injected;
  const origin = (v: any) => {
    const m = /^(https?:\/\/[^\/?#]+)/.exec(String(v ?? ""));
    return m ? m[1] : "";
  };
  const g = env || {};
  const loc = g.location;
  if (loc && origin(loc.origin)) return origin(loc.origin);
  const base = g.document && g.document.baseURI;
  if (origin(base)) return origin(base);
  try {
    if (g.parent && origin(g.parent.location.origin)) return origin(g.parent.location.origin);
  } catch {}
  if (typeof loc !== "undefined") return "";
  return "https://hub.test";
}

// FloCafe stores created_at as UTC "YYYY-MM-DD HH:MM:SS".
export function createdMs(raw: string): number {
  const m = /^(\d{4})-(\d{2})-(\d{2})[ T](\d{2}):(\d{2})(?::(\d{2}))?/.exec(String(raw || "").trim());
  if (!m) return 0;
  return Date.UTC(+m[1], +m[2] - 1, +m[3], +m[4], +m[5], +(m[6] || "0"));
}

export function elapsedText(createdAt: string, now: number): string {
  const start = createdMs(createdAt);
  if (start === 0) return "0m";
  const mins = Math.max(0, Math.floor((now - start) / 60000));
  if (mins < 60) return mins + "m";
  const h = Math.floor(mins / 60);
  const m = mins % 60;
  return h + "h " + (m < 10 ? "0" + m : "" + m) + "m";
}

const chip =
  "min-h-11 items-center justify-center rounded-xl border border-zinc-200 px-4 py-2 active:bg-zinc-100 dark:border-zinc-800 dark:active:bg-zinc-900";
const chipOn =
  "min-h-11 items-center justify-center rounded-xl border border-zinc-900 bg-zinc-900 px-4 py-2 dark:border-zinc-100 dark:bg-zinc-100";
const statusText: Record<string, string> = {
  pending: "Pending",
  preparing: "Preparing",
  ready: "Ready",
  served: "Served",
};
const statusBadge: Record<string, string> = {
  pending: "rounded-lg bg-amber-100 px-2 py-1 text-amber-900 dark:bg-amber-950 dark:text-amber-200",
  preparing: "rounded-lg bg-blue-100 px-2 py-1 text-blue-900 dark:bg-blue-950 dark:text-blue-200",
  ready: "rounded-lg bg-emerald-100 px-2 py-1 text-emerald-900 dark:bg-emerald-950 dark:text-emerald-200",
  served: "rounded-lg bg-zinc-100 px-2 py-1 text-zinc-700 dark:bg-zinc-800 dark:text-zinc-200",
};

function Ticket(props: {
  order: KitchenOrder;
  now: number;
  busy: boolean;
  onMove: (item: KitchenItem, status: string) => void;
}) {
  const minutes = props.now - createdMs(props.order.createdAt);
  const late = minutes >= 15 * 60000;
  return (
    <View
      testID={"ticket-" + props.order.id}
      class="w-full gap-2 rounded-2xl border border-zinc-200 bg-white p-4 dark:border-zinc-800 dark:bg-zinc-900"
    >
      <View class="flex-row items-center justify-between gap-2">
        <Text class="text-xl font-semibold text-zinc-900 dark:text-zinc-100">
          {(props.order.tableName || "No table") + " · " + props.order.orderNumber}
        </Text>
        <Text
          testID={"ticket-time-" + props.order.id}
          class={
            "text-lg font-semibold " + (late ? "text-red-600 dark:text-red-400" : "text-zinc-600 dark:text-zinc-300")
          }
        >
          {elapsedText(props.order.createdAt, props.now)}
        </Text>
      </View>
      <If when={!!props.order.orderNotes}>
        <Text class="text-base text-zinc-600 dark:text-zinc-300">{"Note: " + props.order.orderNotes}</Text>
      </If>
      {props.order.items.map((it) => (
        <View class="gap-1 border-t border-zinc-100 pt-2 dark:border-zinc-800">
          <View class="flex-row items-center justify-between gap-2">
            <Text class="text-lg font-medium text-zinc-900 dark:text-zinc-100">
              {it.quantity + "× " + it.productName}
            </Text>
            <View class={statusBadge[it.status] || statusBadge.served}>
              <Text testID={"item-status-" + it.id} class="text-sm font-medium">
                {statusText[it.status] || it.status}
              </Text>
            </View>
          </View>
          {(it.addons || []).map((a) => (
            <Text class="text-base text-zinc-600 dark:text-zinc-300">
              {"+ " + (a.quantity > 1 ? a.quantity + "× " : "") + a.name}
            </Text>
          ))}
          <If when={!!it.specialInstructions}>
            <Text class="text-base text-zinc-600 dark:text-zinc-300">{"Note: " + it.specialInstructions}</Text>
          </If>
          <View class="flex-row gap-2 pt-1">
            <If when={it.status === "pending"}>
              <View
                role="button"
                testID={"item-prepare-" + it.id}
                onPress={() => props.onMove(it, "preparing")}
                class={chip + " flex-1"}
              >
                <Text class="text-base font-medium text-zinc-900 dark:text-zinc-100">Preparing</Text>
              </View>
            </If>
            <If when={it.status === "pending" || it.status === "preparing"}>
              <View
                role="button"
                testID={"item-ready-" + it.id}
                onPress={() => props.onMove(it, "ready")}
                class={chip + " flex-1"}
              >
                <Text class="text-base font-medium text-zinc-900 dark:text-zinc-100">Ready</Text>
              </View>
            </If>
            <If when={it.status === "ready"}>
              <View
                role="button"
                testID={"item-served-" + it.id}
                onPress={() => props.onMove(it, "served")}
                class={chip + " flex-1"}
              >
                <Text class="text-base font-medium text-zinc-900 dark:text-zinc-100">Served</Text>
              </View>
            </If>
          </View>
        </View>
      ))}
    </View>
  );
}

export function KitchenCore(props: { hub: KitchenHub }) {
  const stations = signal<KitchenStation[]>([]);
  const stationID = signal("");
  const orders = signal<KitchenOrder[]>([]);
  const now = signal(Date.now());
  const error = signal("");
  const seq = signal(0);
  const loaded = signal(false);

  const load = async () => {
    try {
      let list = stations();
      if (list.length === 0) {
        const all: any = await props.hub.listStations();
        list = (Array.isArray(all) ? all : []).filter((s: any) => s.isActive !== false);
        stations.set(list);
        if (list.length > 0 && stationID() === "") stationID.set(list[0].id);
      }
      const id = stationID();
      if (id === "") {
        orders.set([]);
        loaded.set(true);
        return;
      }
      const view: any = await props.hub.display(id);
      orders.set((view && view.orders) || []);
      loaded.set(true);
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  const pickStation = (id: string) => {
    error.set("");
    stationID.set(id);
    orders.set([]);
    load();
  };

  const move = async (it: KitchenItem, status: string) => {
    try {
      error.set("");
      // The expected status is what this screen shows, as FloCafe's KDS does
      // (main/routes/kds.ts:508,649-659), so two screens cannot overwrite each other.
      await props.hub.updateItem(it.id, status, it.status);
      await load();
    } catch (e: any) {
      error.set(errorText(e));
      await load();
    }
  };

  const signOut = () => {
    try {
      props.hub.signOut();
    } catch {}
  };

  effect(() => {
    let alive = true;
    // Elapsed time ticks once a second.
    const timer = (globalThis as any).setInterval(() => {
      if (alive) now.set(Date.now());
    }, 1000);
    const loop = async () => {
      await load();
      while (alive) {
        try {
          const res = await props.hub.events(seq());
          if (!alive) return;
          seq.set(res.seq);
          // After a reconnect, or when a change arrives, read the full list again.
          if (res.reconnected || res.seq > 0) await load();
        } catch (e: any) {
          if (!alive) return;
          error.set(errorText(e));
          // A broken stream reconnects and reads the list again.
          try {
            await load();
          } catch {}
        }
      }
    };
    loop();
    return () => {
      alive = false;
      (globalThis as any).clearInterval(timer);
    };
  });

  return (
    <View class="flex-1 gap-4 bg-zinc-50 p-4 dark:bg-zinc-950">
      <View class="flex-row items-center justify-between gap-3">
        <Text role="header" testID="kitchen-title" class="text-2xl font-semibold text-zinc-900 dark:text-zinc-100">
          Kitchen
        </Text>
        <View class="flex-row items-center gap-3">
          <Text testID="kitchen-user" class="text-base text-zinc-600 dark:text-zinc-300">
            {props.hub.userName()}
          </Text>
          <View role="button" testID="kitchen-sign-out" onPress={signOut} class={chip}>
            <Text class="text-base text-zinc-700 dark:text-zinc-200">Sign out</Text>
          </View>
        </View>
      </View>

      <If when={error() !== ""}>
        <ErrorBanner testID="kitchen-error" text={error()} />
      </If>

      <View class="flex-row flex-wrap gap-2">
        {stations().map((s) => (
          <View
            role="button"
            testID={"kitchen-station-" + s.id}
            onPress={() => pickStation(s.id)}
            class={stationID() === s.id ? chipOn : chip}
          >
            <Text
              class={
                stationID() === s.id
                  ? "text-base font-medium text-white dark:text-zinc-900"
                  : "text-base font-medium text-zinc-900 dark:text-zinc-100"
              }
            >
              {s.name}
            </Text>
          </View>
        ))}
      </View>

      <If when={loaded() && orders().length === 0}>
        <Text testID="kitchen-empty" class="py-10 text-center text-lg text-zinc-500">
          No tickets for this station.
        </Text>
      </If>

      <View class="flex-row flex-wrap gap-4">
        {orders().map((o) => (
          <View class="w-full gap-4 md:w-1/2 lg:w-1/3">
            <Ticket order={o} now={now()} busy={false} onMove={move} />
          </View>
        ))}
      </View>
    </View>
  );
}
