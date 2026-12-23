import { keymap, signal, Text, View } from "nsgo";
import { listPinUsers, signIn } from "app/auth";
import { setSessionUser } from "../ui/session";
import { ErrorBanner, errorText } from "../ui/ErrorBanner";
import { look } from "../ui/look";
import { Button } from "../ui/Button";
import { ListRow } from "../ui/ListRow";
import { PageHeader } from "../ui/PageHeader";

const digits = ["1", "2", "3", "4", "5", "6", "7", "8", "9"];

export function Login(props: { onSignIn: (user: any) => void }) {
  const users = signal<any[]>([]);
  const selected = signal<any>(null);
  const pin = signal("");
  const error = signal("");
  setSessionUser(null);

  try {
    users.set(listPinUsers());
  } catch (e: any) {
    error.set(errorText(e));
  }

  const pick = (u: any) => {
    selected.set(u);
    pin.set("");
    error.set("");
  };

  const cancel = () => {
    selected.set(null);
    pin.set("");
    error.set("");
  };

  const press = (d: string) => {
    if (pin().length < 6) {
      pin.set(pin() + d);
      error.set("");
    }
  };

  const backspace = () => {
    pin.set(pin().slice(0, -1));
    error.set("");
  };

  const clear = () => {
    pin.set("");
    error.set("");
  };

  const canSignIn = () => selected() !== null && pin().length >= 4;

  const submit = () => {
    if (!canSignIn()) return;
    try {
      error.set("");
      const user = signIn(selected().id, pin());
      setSessionUser(user);
      props.onSignIn(user);
    } catch (e: any) {
      error.set(errorText(e));
      pin.set("");
    }
  };

  // The bindings live with this screen, so they end at sign-in.
  for (const d of ["0", ...digits]) keymap.bind(d, () => selected() !== null && press(d));
  keymap.bind({ backspace, enter: submit });

  return (
    <View class="flex-1 items-center justify-center">
      <View class="w-full max-w-md gap-5">
        <PageHeader>FloCafe</PageHeader>

        <If when={selected() === null}>
          <View class={"gap-2 p-5 " + look.card}>
            <Text class={"text-lg " + look.text.secondary}>Choose a staff member.</Text>
            <Each of={users()} key={(u: any) => u.id}>
              {(u: any) => (
                <ListRow
                  testID={"pin-user-" + u().id}
                  accessibilityLabel={"Sign in as " + u().name}
                  onPress={() => pick(u())}
                >
                  <View class="flex-1 flex-row items-center justify-between">
                    <Text class={"text-lg font-medium " + look.text.primary}>{u().name}</Text>
                    <Text class={"text-base " + look.text.secondary}>{u().role}</Text>
                  </View>
                </ListRow>
              )}
            </Each>
            <If when={users().length === 0}>
              <Text class={"text-base " + look.text.secondary}>No staff member has a PIN.</Text>
            </If>
          </View>
        </If>

        <If when={selected() !== null}>
          <View testID="pin-panel" class={"gap-4 p-5 " + look.card}>
            <View class="flex-row items-center justify-between">
              <View>
                <Text class={"text-xl font-semibold " + look.text.primary}>{selected()?.name}</Text>
                <Text class={"text-base " + look.text.secondary}>{selected()?.role}</Text>
              </View>
              <Button
                variant="plain"
                testID="pin-cancel"
                accessibilityLabel="Choose another user"
                onPress={cancel}
              >
                <Text class={"text-base " + look.text.secondary}>Back</Text>
              </Button>
            </View>

            <Text testID="pin-display" class={"text-center text-3xl tracking-widest " + look.text.primary}>
              {pin() === "" ? "Enter PIN" : "•".repeat(pin().length)}
            </Text>

            <View class="gap-2">
              <Each of={[["1", "2", "3"], ["4", "5", "6"], ["7", "8", "9"]]} key={(row: string[]) => row.join("")}>
                {(row: any) => (
                  <View class="flex-row gap-2">
                    <Each of={row()} key={(d: string) => d}>
                      {(d: any) => (
                        <View class="h-14 flex-1">
                          <Button
                            variant="secondary"
                            testID={"pin-digit-" + d()}
                            accessibilityLabel={"Digit " + d()}
                            onPress={() => press(d())}
                          >
                            <Text class={"text-2xl font-medium " + look.text.primary}>{d()}</Text>
                          </Button>
                        </View>
                      )}
                    </Each>
                  </View>
                )}
              </Each>
              <View class="flex-row gap-2">
                <View class="h-14 flex-1">
                  <Button
                    variant="secondary"
                    testID="pin-clear"
                    accessibilityLabel="Clear PIN"
                    onPress={clear}
                  >
                    <Text class={"text-base " + look.text.secondary}>Clear</Text>
                  </Button>
                </View>
                <View class="h-14 flex-1">
                  <Button
                    variant="secondary"
                    testID="pin-digit-0"
                    accessibilityLabel="Digit 0"
                    onPress={() => press("0")}
                  >
                    <Text class={"text-2xl font-medium " + look.text.primary}>0</Text>
                  </Button>
                </View>
                <View class="h-14 flex-1">
                  <Button
                    variant="secondary"
                    testID="pin-backspace"
                    accessibilityLabel="Delete last digit"
                    onPress={backspace}
                  >
                    <Text class={"text-base " + look.text.secondary}>Del</Text>
                  </Button>
                </View>
              </View>
            </View>

            <Button
              variant="primary"
              testID="sign-in"
              accessibilityLabel="Sign in"
              disabled={!canSignIn()}
              onPress={submit}
            >
              Sign in
            </Button>
          </View>
        </If>

        <If when={error() !== ""}>
        <ErrorBanner testID="login-error" text={error()} />
      </If>
      </View>
    </View>
  );
}
