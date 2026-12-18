import { effect, Scroll, signal, Text, View } from "nsgo";
import { pinUsers, selectRole, setHubAddress, signIn, signOut, status } from "app/role";
import { ErrorBanner, errorText } from "../ui/ErrorBanner";
import { Kitchen } from "./Kitchen";
import { setSessionUser } from "../ui/session";
import { Waiter } from "./Waiter";
import { look } from "../ui/look";
import { Button } from "../ui/Button";
import { Chip } from "../ui/Chip";
import { Field } from "../ui/Field";
import { PageHeader } from "../ui/PageHeader";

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
          ? "flex-1 " + look.page
          : loginMode()
            ? "flex-1 items-center p-6 " + look.page
            : "flex-1 items-center justify-center p-6 " + look.page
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
          <PageHeader>FloCafe</PageHeader>
        </If>
        <If when={error() !== ""}>
          <ErrorBanner text={error()} />
        </If>

        <If when={posSaved()}>
          <View testID="role-pos-saved" class={"gap-3 p-5 " + look.card}>
            <Text class={"text-lg " + look.text.primary}>
              POS hub selected. Restart the app to start the hub.
            </Text>
          </View>
        </If>

        <If when={role() === "" && !posSaved()}>
          <View class={"gap-3 p-5 " + look.card}>
            <Text class={"text-lg " + look.text.secondary}>Choose this device's role.</Text>
            <Button variant="primary" testID="role-pick-pos" onPress={() => pick("pos")}>POS hub</Button>
            <Button variant="secondary" testID="role-pick-waiter" onPress={() => pick("waiter")}>Waiter</Button>
            <Button variant="secondary" testID="role-pick-kitchen" onPress={() => pick("kitchen")}>Kitchen</Button>
          </View>
        </If>

        <If when={role() !== ""}>
          <View
            testID="role-device"
            class={
              role() === "waiter" && user() !== null
                ? "w-full flex-1"
                : user() === null
                  ? "w-full flex-1 gap-4 p-5 " + look.card
                  : "gap-4 p-5 " + look.card
            }
          >
            <If when={!(role() === "waiter" && user() !== null)}>
              <Text testID="role-label" class={"text-xl font-semibold " + look.text.primary}>
                {role() === "waiter" ? "Waiter" : "Kitchen"}
              </Text>
            </If>

            <If when={user() === null}>
              <View class="flex-1 gap-4">
              <Scroll class="flex-1">
              <View class="gap-4 pb-2 pr-1">
              <Field
                label="Hub address (fallback)"
                testID="role-address"
                value={address()}
                placeholder="192.0.2.20:8443"
                onChange={({ value }: any) => address.set(value)}
              />
              <View class="flex-row gap-2">
                <View class="flex-1">
                  <Button variant="secondary" testID="role-save-address" onPress={saveAddress}>Save address</Button>
                </View>
                <View class="flex-1">
                  <Button variant="secondary" testID="role-find-hub" onPress={findHub}>Find hub</Button>
                </View>
              </View>
              <If when={hub() !== null}>
                <Text testID="role-hub-status" class={"text-base " + look.text.secondary}>
                  {hub()?.error
                    ? hub()?.error
                    : (hub()?.base || "") + " (" + (hub()?.source || "") + ")"}
                </Text>
              </If>

              <If when={users().length > 0}>
                <View class="gap-2">
                  <Text class={"text-base " + look.text.secondary}>Who are you?</Text>
                  {users().map((u) => (
                    <Chip
                      testID={"role-pick-user-" + u.id}
                      selected={userID() === u.id}
                      onPress={() => {
                        userID.set(u.id);
                        error.set("");
                      }}
                    >
                      {u.name}
                    </Chip>
                  ))}
                </View>
              </If>
              <Field
                label="Staff ID"
                testID="role-user"
                value={userID()}
                placeholder="Staff user id"
                onChange={({ value }: any) => userID.set(value)}
              />
              <Field
                label="PIN"
                testID="role-pin"
                value={pin()}
                keyboardType="number-pad"
                onChange={({ value }: any) => pin.set(value)}
              />
              </View>
              </Scroll>
              <Button variant="primary" testID="role-sign-in" onPress={submit}>Sign in</Button>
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
                <Text testID="role-placeholder" class={"text-lg " + look.text.primary}>
                  {user()?.name || user()?.id}: the {role()} screen comes in slice 2.
                </Text>
                <Button variant="secondary" testID="role-sign-out" onPress={leave}>Sign out</Button>
              </If>
            </If>
          </View>
        </If>
      </View>
    </View>
  );
}
