import { effect, Scroll, signal, Text, View } from "nsgo";
import { Input } from "nsgo/base";
import { pinUsers, selectRole, setHubAddress, signIn, signOut, status } from "app/role";
import { ErrorBanner, errorText } from "../ui/ErrorBanner";
import { Kitchen } from "./Kitchen";
import { setSessionUser } from "../ui/session";
import { Waiter } from "./Waiter";

const field =
  "min-h-11 rounded-lg border border-zinc-200 bg-white px-3 py-2 text-base text-zinc-900 dark:border-zinc-800 dark:bg-zinc-900 dark:text-zinc-100";
const btn =
  "min-h-11 items-center justify-center rounded-xl border border-zinc-200 px-4 py-3 active:bg-zinc-100 dark:border-zinc-800 dark:active:bg-zinc-900";

export function RoleGate(props: { initial: string }) {
  const role = signal(props.initial);
  const posSaved = signal(false);
  const address = signal("");
  const userID = signal("");
  const pin = signal("");
  const user = signal<any>(null);
  const hub = signal<any>(null);
  const error = signal("");
  const users = signal<any[]>([]);

  // The PIN picker: the hub's staff names (FloCafe GET /api/auth/pin-users,
  // main/routes/auth.ts:434). A person taps a name, then types the PIN.
  effect(() => {
    try {
      const list: any = pinUsers();
      if (Array.isArray(list)) users.set(list);
    } catch {}
  });

  const pick = (r: string) => {
    try {
      error.set("");
      selectRole(r);
      if (r === "pos") {
        posSaved.set(true);
        return;
      }
      role.set(r);
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  const findHub = () => {
    try {
      error.set("");
      const s: any = status();
      hub.set(s);
      if (s.hubAddress) address.set(s.hubAddress);
      if (s.userId) userID.set(s.userId);
      if (s.error) error.set(s.error);
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  const saveAddress = () => {
    try {
      error.set("");
      setHubAddress(address());
      hub.set(null);
      findHub();
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  const submit = () => {
    try {
      error.set("");
      const u: any = signIn(userID().trim(), pin().trim());
      setSessionUser(u);
      user.set(u);
      pin.set("");
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  const leave = () => {
    try {
      signOut();
    } catch {}
    setSessionUser(null);
    user.set(null);
    hub.set(null);
  };

  const loginMode = () => role() !== "" && user() === null;
  return (
    <View
      class={
        role() === "waiter" && user() !== null
          ? "flex-1 bg-white dark:bg-zinc-950"
          : loginMode()
            ? "flex-1 items-center bg-white p-6 dark:bg-zinc-950"
            : "flex-1 items-center justify-center bg-white p-6 dark:bg-zinc-950"
      }
    >
      <View
        class={
          role() === "waiter" && user() !== null
            ? "w-full flex-1"
            : role() === "kitchen" && user() !== null
              ? "w-full max-w-5xl gap-5"
              : loginMode()
                ? "w-full max-w-md flex-1 gap-5"
                : "w-full max-w-md gap-5"
        }
      >
        <If when={!(role() === "waiter" && user() !== null)}>
          <Text role="header" class="text-center text-4xl font-semibold text-zinc-900 dark:text-zinc-100">
            FloCafe
          </Text>
        </If>
        <If when={error() !== ""}>
          <ErrorBanner text={error()} />
        </If>

        <If when={posSaved()}>
          <View testID="role-pos-saved" class="gap-3 rounded-2xl border border-zinc-200 p-5 dark:border-zinc-800">
            <Text class="text-lg text-zinc-700 dark:text-zinc-200">
              POS hub selected. Restart the app to start the hub.
            </Text>
          </View>
        </If>

        <If when={role() === "" && !posSaved()}>
          <View class="gap-3 rounded-2xl border border-zinc-200 p-5 dark:border-zinc-800">
            <Text class="text-lg text-zinc-500">Choose this device's role.</Text>
            <View role="button" testID="role-pick-pos" onPress={() => pick("pos")} class={btn}>
              <Text class="text-lg font-medium text-zinc-900 dark:text-zinc-100">POS hub</Text>
            </View>
            <View role="button" testID="role-pick-waiter" onPress={() => pick("waiter")} class={btn}>
              <Text class="text-lg font-medium text-zinc-900 dark:text-zinc-100">Waiter</Text>
            </View>
            <View role="button" testID="role-pick-kitchen" onPress={() => pick("kitchen")} class={btn}>
              <Text class="text-lg font-medium text-zinc-900 dark:text-zinc-100">Kitchen</Text>
            </View>
          </View>
        </If>

        <If when={role() !== ""}>
          <View
            testID="role-device"
            class={
              role() === "waiter" && user() !== null
                ? "w-full flex-1"
                : user() === null
                  ? "w-full flex-1 gap-4 rounded-2xl border border-zinc-200 p-5 dark:border-zinc-800"
                  : "gap-4 rounded-2xl border border-zinc-200 p-5 dark:border-zinc-800"
            }
          >
            <If when={!(role() === "waiter" && user() !== null)}>
              <Text testID="role-label" class="text-xl font-semibold text-zinc-900 dark:text-zinc-100">
                {role() === "waiter" ? "Waiter" : "Kitchen"}
              </Text>
            </If>

            <If when={user() === null}>
              <View class="flex-1 gap-4">
              <Scroll class="flex-1">
              <View class="gap-4 pb-2 pr-1">
              <View class="gap-1">
                <Text class="text-base text-zinc-500">Hub address (fallback)</Text>
                <Input
                  class={field}
                  testID="role-address"
                  value={address()}
                  placeholder="192.0.2.20:8443"
                  onChange={({ value }: any) => address.set(value)}
                />
              </View>
              <View class="flex-row gap-2">
                <View role="button" testID="role-save-address" onPress={saveAddress} class={btn + " flex-1"}>
                  <Text class="text-base text-zinc-700 dark:text-zinc-200">Save address</Text>
                </View>
                <View role="button" testID="role-find-hub" onPress={findHub} class={btn + " flex-1"}>
                  <Text class="text-base text-zinc-700 dark:text-zinc-200">Find hub</Text>
                </View>
              </View>
              <If when={hub() !== null}>
                <Text testID="role-hub-status" class="text-base text-zinc-500">
                  {hub()?.error
                    ? hub()?.error
                    : (hub()?.base || "") + " (" + (hub()?.source || "") + ")"}
                </Text>
              </If>

              <If when={users().length > 0}>
                <View class="gap-2">
                  <Text class="text-base text-zinc-500">Who are you?</Text>
                  {users().map((u) => (
                    <View
                      role="button"
                      testID={"role-pick-user-" + u.id}
                      onPress={() => {
                        userID.set(u.id);
                        error.set("");
                      }}
                      class={
                        userID() === u.id
                          ? btn + " border-zinc-900 bg-zinc-900 dark:border-zinc-100 dark:bg-zinc-100"
                          : btn
                      }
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
                  testID="role-user"
                  value={userID()}
                  placeholder="Staff user id"
                  onChange={({ value }: any) => userID.set(value)}
                />
              </View>
              <View class="gap-1">
                <Text class="text-base text-zinc-500">PIN</Text>
                <Input
                  class={field}
                  testID="role-pin"
                  value={pin()}
                  keyboardType="number-pad"
                  onChange={({ value }: any) => pin.set(value)}
                />
              </View>
              </View>
              </Scroll>
              <View role="button" testID="role-sign-in" onPress={submit} class={btn}>
                <Text class="text-lg font-medium text-zinc-900 dark:text-zinc-100">Sign in</Text>
              </View>
              </View>
            </If>

            <If when={user() !== null}>
              <If when={role() === "kitchen"}>
                <Kitchen onSignOut={leave} />
              </If>
              <If when={role() === "waiter"}>
                <Waiter onSignOut={leave} />
              </If>
              <If when={role() !== "kitchen" && role() !== "waiter"}>
                <Text testID="role-placeholder" class="text-lg text-zinc-700 dark:text-zinc-200">
                  {user()?.name || user()?.id}: the {role()} screen comes in slice 2.
                </Text>
                <View role="button" testID="role-sign-out" onPress={leave} class={btn}>
                  <Text class="text-base text-zinc-700 dark:text-zinc-200">Sign out</Text>
                </View>
              </If>
            </If>
          </View>
        </If>
      </View>
    </View>
  );
}
