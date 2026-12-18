// Kds is the web kitchen entry: the hub serves this page at /kds, the page
// origin is the hub, and the person logs in with their staff PIN. It talks to
// the hub over fetch and EventSource, so it needs no DB code in the browser.
import { effect, mount, signal, Text, View } from "nsgo";
import { Input } from "nsgo/base";
import { ErrorBanner, errorText } from "./ui/ErrorBanner";
import { KitchenCore, KitchenHub, hubBaseFrom } from "./screens/KitchenCore";

const field =
  "min-h-11 rounded-lg border border-zinc-200 bg-white px-3 py-2 text-base text-zinc-900 dark:border-zinc-800 dark:bg-zinc-900 dark:text-zinc-100";
const btn =
  "min-h-11 items-center justify-center rounded-xl border border-zinc-200 px-4 py-3 active:bg-zinc-100 dark:border-zinc-800 dark:active:bg-zinc-900";

// hubBase is the hub origin: the page origin (KitchenCore.hubBaseFrom).
function hubBase(): string {
  const g = globalThis as any;
  return hubBaseFrom(g, g.__kdsBase);
}

type PinUser = { id: string; name: string };

async function call(token: string, pkg: string, name: string, args: any[]): Promise<any> {
  const res = await fetch(hubBase() + "/api/fn/" + pkg + "/" + name, {
    method: "POST",
    headers: { "Content-Type": "application/json", Authorization: "Bearer " + token },
    body: JSON.stringify({ args }),
  });
  const text = await res.text();
  let body: any = {};
  try {
    body = JSON.parse(text);
  } catch {}
  if (!res.ok) throw new Error(body.error || "The hub refused the call (" + res.status + ")");
  return body.result;
}

// waitEvent waits for the next hub change after the sequence number the board
// has seen. A closed stream asks the board to read the full list again.
function waitEvent(token: string, after: number): Promise<{ seq: number; reconnected: boolean }> {
  const ES = (globalThis as any).EventSource;
  const timers = globalThis as any;
  if (typeof ES !== "function") {
    return new Promise((resolve) => {
      timers.setTimeout(() => resolve({ seq: after, reconnected: true }), 3000);
    });
  }
  return new Promise((resolve) => {
    let done = false;
    let es: any = null;
    let timer: any = null;
    const finish = (r: { seq: number; reconnected: boolean }) => {
      if (done) return;
      done = true;
      try {
        if (es) es.close();
      } catch {}
      if (timer) timers.clearTimeout(timer);
      resolve(r);
    };
    timer = timers.setTimeout(() => finish({ seq: after, reconnected: false }), 25000);
    try {
      es = new ES(hubBase() + "/events?token=" + encodeURIComponent(token) + "&after=" + after);
      es.onmessage = (m: any) => {
        try {
          const ev = JSON.parse(m.data);
          if (ev && typeof ev.seq === "number" && ev.seq > after) finish({ seq: ev.seq, reconnected: false });
        } catch {}
      };
      es.onerror = () => finish({ seq: after, reconnected: true });
    } catch (e: any) {
      finish({ seq: after, reconnected: true });
    }
  });
}

export function webHub(token: string, name: string): KitchenHub {
  return {
    userName: () => name || "Kitchen",
    listStations: () => call(token, "app/stations", "listStations", [""]),
    display: (stationID: string) => call(token, "app/kitchen", "getDisplay", ["", stationID]),
    updateItem: (itemID: number, status: string, expected: string) =>
      call(token, "app/kitchen", "updateItemStatus", ["", itemID, status, expected]),
    events: (afterSeq: number) => waitEvent(token, afterSeq),
    signOut: () => {
      fetch(hubBase() + "/api/logout", { method: "POST", headers: { Authorization: "Bearer " + token } }).catch(() => {});
    },
  };
}

function Kds() {
  const token = signal("");
  const name = signal("");
  const userID = signal("");
  const pin = signal("");
  const error = signal("");
  const users = signal<PinUser[]>([]);

  // The PIN picker: kitchen staff with a PIN, by name (FloCafe
  // GET /api/auth/pin-users?scope=kds, main/routes/auth.ts:434).
  effect(() => {
    let alive = true;
    fetch(hubBase() + "/api/pin-users?scope=kds")
      .then((res) => (res.ok ? res.json() : { users: [] }))
      .then((body: any) => {
        if (alive && body && Array.isArray(body.users)) users.set(body.users);
      })
      .catch(() => {});
    return () => {
      alive = false;
    };
  });

  const submit = async () => {
    try {
      error.set("");
      const res = await fetch(hubBase() + "/api/login", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ user_id: userID().trim(), pin: pin().trim(), role: "kitchen" }),
      });
      const body: any = await res.json().catch(() => ({}));
      if (!res.ok) throw new Error(body.error || "Sign in failed");
      pin.set("");
      name.set(body.user && body.user.name ? body.user.name : "");
      token.set(body.token || "");
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  const leave = () => {
    try {
      if (token()) webHub(token(), name()).signOut();
    } catch {}
    token.set("");
    name.set("");
  };

  return (
    <View class="flex-1 bg-zinc-50 dark:bg-zinc-950">
      <If
        when={token() === ""}
        else={
          <View class="flex-1 gap-2">
            <KitchenCore hub={webHub(token(), name())} />
          </View>
        }
      >
        <View class="flex-1 items-center justify-center p-6">
          <View class="w-full max-w-md gap-4 rounded-2xl border border-zinc-200 bg-white p-6 dark:border-zinc-800 dark:bg-zinc-900">
            <Text role="header" class="text-3xl font-semibold text-zinc-900 dark:text-zinc-100">
              FloCafe Kitchen
            </Text>
            <If when={error() !== ""}>
              <ErrorBanner text={error()} />
            </If>
            <If when={users().length > 0}>
              <View class="gap-2">
                <Text class="text-base text-zinc-500">Who are you?</Text>
                {users().map((u) => (
                  <View
                    role="button"
                    testID={"kds-pick-" + u.id}
                    onPress={() => {
                      userID.set(u.id);
                      error.set("");
                    }}
                    class={userID() === u.id ? btn + " border-zinc-900 bg-zinc-900 dark:border-zinc-100 dark:bg-zinc-100" : btn}
                  >
                    <Text
                      class={
                        userID() === u.id
                          ? "text-lg font-medium text-white dark:text-zinc-900"
                          : "text-lg font-medium text-zinc-900 dark:text-zinc-100"
                      }
                    >
                      {u.name}
                    </Text>
                  </View>
                ))}
              </View>
            </If>
            <View class="gap-1">
              <Text class="text-base text-zinc-500">Staff ID</Text>
              <Input
                class={field}
                testID="kds-user"
                value={userID()}
                placeholder="Staff user id"
                onChange={({ value }: any) => userID.set(value)}
              />
            </View>
            <View class="gap-1">
              <Text class="text-base text-zinc-500">PIN</Text>
              <Input
                class={field}
                testID="kds-pin"
                value={pin()}
                keyboardType="number-pad"
                onChange={({ value }: any) => pin.set(value)}
              />
            </View>
            <View role="button" testID="kds-sign-in" onPress={submit} class={btn}>
              <Text class="text-lg font-medium text-zinc-900 dark:text-zinc-100">Sign in</Text>
            </View>
          </View>
        </View>
      </If>
    </View>
  );
}

mount(Kds);
