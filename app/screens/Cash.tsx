import { signal, Text, View } from "nsgo";
import { Input } from "nsgo/base";
import { Sheet } from "nsgo/ui";
import { businessToday, closeSession, currentSession, listMovements, openSession, recordMovement, voidMovement } from "app/cashsessions";
import { currentUserID } from "../ui/session";
import { money, appDecimals, amountInput, refreshMoneyFormat } from "../ui/money";
import { ErrorBanner, errorText } from "../ui/ErrorBanner";
import { DialogIn } from "../ui/motion";
import { look } from "../ui/look";

const field = "py-3 " + look.input;
const chipClass = (on: boolean) => "px-4 py-2 " + (on ? look.chip.on : look.chip.off);

// A token button with the same roles and test IDs as the nsgo Button it replaces.
function Btn(props: { testID: string; text: string; primary?: boolean; onPress: () => void }) {
  const on = props.primary === true;
  return (
    <View
      role="button"
      testID={props.testID}
      accessibilityLabel={props.text}
      onPress={props.onPress}
      class={on ? look.button.primary : look.button.secondary}
    >
      <Text class={"text-base font-medium " + (on ? look.text.onAccent : look.text.primary)}>{props.text}</Text>
    </View>
  );
}

export function Cash() {
  refreshMoneyFormat();
  const dec = appDecimals();
  const factor = Math.pow(10, dec);
  const minor = (text: string) => Math.round(Number(text || "0") * factor);
  const major = (cents: number) => Number(cents || 0) / factor;
  const session = signal<any>(null);
  const openingFloat = signal("");
  const counted = signal("");
  const notes = signal("");
  const status = signal("");
  const error = signal("");
  const result = signal<any>(null);
  const moveOpen = signal(false);
  const moveType = signal("pay_out");
  const moveAmount = signal("");
  const moveReason = signal("");
  const moveDate = signal("");
  const movements = signal<any[]>([]);
  const voidTarget = signal<number>(0);
  const voidReason = signal("");
  const moveStatus = signal("");

  const load = () => {
    try {
      error.set("");
      const s: any = currentSession(currentUserID(), 0);
      if (s && s.id > 0) {
        session.set(s);
      } else {
        session.set(null);
      }
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  try {
    load();
  } catch (e: any) {
    error.set(errorText(e));
  }

  const open = () => {
    try {
      error.set("");
      status.set("");
      result.set(null);
      openSession(currentUserID(), minor(openingFloat()));
      openingFloat.set("");
      counted.set("");
      load();
      status.set("Shift opened");
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  const moveLabel = (type: string) =>
    type === "pay_in" ? "Pay in" : type === "pay_out" ? "Pay out" : type === "safe_drop" ? "Safe drop" : "Opening float";

  const loadMovements = () => {
    try {
      const res: any = listMovements(currentUserID(), moveDate());
      movements.set(res.movements || []);
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  const openMovements = () => {
    try {
      error.set("");
      moveStatus.set("");
      moveAmount.set("");
      moveReason.set("");
      voidTarget.set(0);
      voidReason.set("");
      moveType.set("pay_out");
      moveDate.set(businessToday(currentUserID()));
      loadMovements();
      moveOpen.set(true);
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  const submitMovement = () => {
    try {
      error.set("");
      moveStatus.set("");
      if (moveReason().trim() === "") {
        error.set("Reason is required");
        return;
      }
      recordMovement(currentUserID(), moveDate(), moveType(), minor(moveAmount()), moveReason(), 0);
      moveAmount.set("");
      moveReason.set("");
      loadMovements();
      load();
      moveStatus.set("Movement recorded");
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  const submitVoid = () => {
    try {
      error.set("");
      moveStatus.set("");
      if (voidReason().trim() === "") {
        error.set("Reason is required");
        return;
      }
      voidMovement(currentUserID(), voidTarget(), voidReason());
      voidTarget.set(0);
      voidReason.set("");
      loadMovements();
      load();
      moveStatus.set("Movement voided");
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  const close = () => {
    try {
      error.set("");
      status.set("");
      if (counted().trim() === "") {
        error.set("Enter the counted cash before closing the shift");
        return;
      }
      const res: any = closeSession(currentUserID(), session().id, minor(counted()), notes());
      result.set(res);
      notes.set("");
      load();
      status.set("Shift closed");
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  return (
    <View testID="cash-screen" class="max-w-2xl flex-1 gap-4">
      <Text role="header" class={"text-3xl font-semibold " + look.text.primary}>Cash shift</Text>
      <If when={error() !== ""}>
        <ErrorBanner testID="cash-error" text={error()} />
      </If>
      <If when={status() !== ""}>
        <Text testID="cash-status" class={"text-base " + look.accent.text}>{status()}</Text>
      </If>
      <If when={result() !== null}>
        <View class={"gap-1 p-4 " + look.card}>
          <Text class={"text-base " + look.text.secondary}>Z number {result()?.zNumber}</Text>
          <View class="flex-row justify-between">
            <Text class={"text-base " + look.text.secondary}>Expected</Text>
            <Text testID="cash-result-expected" class={"text-base " + look.text.primary}>{money(major(result()?.expectedCashCents), dec)}</Text>
          </View>
          <View class="flex-row justify-between">
            <Text class={"text-base " + look.text.secondary}>Counted</Text>
            <Text testID="cash-result-counted" class={"text-base " + look.text.primary}>{money(major(result()?.countedCashCents), dec)}</Text>
          </View>
          <View class="flex-row justify-between">
            <Text class={"text-base " + look.text.secondary}>Variance</Text>
            <Text testID="cash-result-variance" class={"text-base " + look.text.primary}>{money(major(result()?.varianceCents), dec)}</Text>
          </View>
        </View>
      </If>
      <If when={session() === null}>
        <View class={"gap-3 p-5 " + look.card}>
          <Text class={"text-lg font-semibold " + look.text.primary}>Open shift</Text>
          <Text class={"text-base " + look.text.secondary}>Opening float in the drawer</Text>
          <Input
            testID="cash-opening-float"
            value={openingFloat()}
            keyboardType="decimal-pad"
            placeholder="0"
            class={field}
            onChange={({ value }: any) => openingFloat.set(amountInput(value, dec))}
          />
          <Btn testID="cash-open" text="Open shift" primary onPress={open} />
        </View>
      </If>
      <If when={session() !== null}>
        <View class={"gap-3 p-5 " + look.card}>
          <Text testID="cash-opened-by" class={"text-lg font-semibold " + look.text.primary}>
            {session()?.openedByName} · opened {String(session()?.openedAt || "").slice(11, 16)}
          </Text>
          <View class="flex-row justify-between">
            <Text class={"text-base " + look.text.secondary}>Opening float</Text>
            <Text testID="cash-float" class={"text-base " + look.text.primary}>{money(major(session()?.openingFloatCents), dec)}</Text>
          </View>
          <View class="flex-row justify-between">
            <Text class={"text-base " + look.text.secondary}>Expected cash</Text>
            <Text testID="cash-expected" class={"text-lg font-semibold " + look.text.primary}>
              {money(major(session()?.expectedCashCents), dec)}
            </Text>
          </View>
          <Text class={"text-base " + look.text.secondary}>Counted cash</Text>
          <Input
            testID="cash-counted"
            value={counted()}
            keyboardType="decimal-pad"
            placeholder={"Counted cash, expected " + money(major(session()?.expectedCashCents), dec)}
            class={field}
            onChange={({ value }: any) => counted.set(amountInput(value, dec))}
          />
          <Input
            testID="cash-notes"
            value={notes()}
            placeholder="Notes (optional)"
            class={field}
            onChange={({ value }: any) => notes.set(value)}
          />
          <Btn testID="cash-movements-open" text="Drawer movements" onPress={openMovements} />
          <Btn testID="cash-close" text="Close shift" primary onPress={close} />
        </View>
      </If>
      <Sheet
        testID="cash-movement-sheet"
        accessibilityLabel="Drawer movements"
        open={moveOpen()}
        onClose={() => moveOpen.set(false)}
      >
        <If when={moveOpen()}>
          <DialogIn testID="cash-movement-panel" class={"w-full max-w-lg gap-3 self-center p-4 " + look.sheet}>
          <View class="flex-row items-center justify-between">
            <Text class={"text-2xl font-semibold " + look.text.primary}>Drawer movements</Text>
            <View
              role="button"
              testID="cash-movement-close"
              accessibilityLabel="Close drawer movements"
              onPress={() => moveOpen.set(false)}
              class={"h-11 w-11 px-0 " + look.button.secondary}
            >
              <Text class={"text-xl " + look.text.secondary}>×</Text>
            </View>
          </View>
          <View class="flex-row gap-2">
            <View
              role="button"
              testID="cash-move-pay-in"
              accessibilityLabel="Pay in"
              onPress={() => moveType.set("pay_in")}
              class={chipClass(moveType() === "pay_in")}
            >
              <Text class={"text-base " + (moveType() === "pay_in" ? look.text.onAccent : look.text.primary)}>Pay in</Text>
            </View>
            <View
              role="button"
              testID="cash-move-pay-out"
              accessibilityLabel="Pay out"
              onPress={() => moveType.set("pay_out")}
              class={chipClass(moveType() === "pay_out")}
            >
              <Text class={"text-base " + (moveType() === "pay_out" ? look.text.onAccent : look.text.primary)}>Pay out</Text>
            </View>
            <View
              role="button"
              testID="cash-move-safe-drop"
              accessibilityLabel="Safe drop"
              onPress={() => moveType.set("safe_drop")}
              class={chipClass(moveType() === "safe_drop")}
            >
              <Text class={"text-base " + (moveType() === "safe_drop" ? look.text.onAccent : look.text.primary)}>Safe drop</Text>
            </View>
          </View>
          <Input
            testID="cash-move-amount"
            value={moveAmount()}
            keyboardType="decimal-pad"
            placeholder="Amount"
            class={field}
            onChange={({ value }: any) => moveAmount.set(amountInput(value, dec))}
          />
          <Input
            testID="cash-move-reason"
            value={moveReason()}
            placeholder="Reason"
            class={field}
            onChange={({ value }: any) => moveReason.set(value)}
          />
          <Btn testID="cash-move-record" text="Record movement" primary onPress={submitMovement} />
          <If when={moveStatus() !== ""}>
            <Text testID="cash-move-status" class={"text-base " + look.accent.text}>{moveStatus()}</Text>
          </If>
          <If when={error() !== ""}>
            <ErrorBanner testID="cash-move-error" text={error()} />
          </If>
          <Each of={movements()} key={(m: any) => m.id}>
            {(m: any) => (
              <View testID={"cash-move-row-" + m().id} class="gap-2">
                <View class="flex-row items-center justify-between gap-2 py-1">
                  <View class="flex-1">
                    <Text class={"text-base " + look.text.primary}>
                      {moveLabel(m().movement_type) + " · " + money(major(m().amount_cents), dec)}
                    </Text>
                    <Text class={"text-sm " + look.text.secondary}>
                      {(m().reason || "No reason") + " · " + (m().created_by_name || "") + (m().voided_at ? " · voided" : "")}
                    </Text>
                  </View>
                  <If when={!m().voided_at}>
                    <View
                      role="button"
                      testID={"cash-move-void-" + m().id}
                      accessibilityLabel="Void movement"
                      onPress={() => voidTarget.set(m().id)}
                      class={"min-h-11 justify-center px-3 py-2 " + look.row}
                    >
                      <Text class={"text-base " + look.text.danger}>Void</Text>
                    </View>
                  </If>
                </View>
                <View class={look.separator} />
              </View>
            )}
          </Each>
          <If when={voidTarget() !== 0}>
            <Input
              testID="cash-move-void-reason"
              value={voidReason()}
              placeholder="Reason for the void"
              class={field}
              onChange={({ value }: any) => voidReason.set(value)}
            />
            <Btn testID="cash-move-void-confirm" text="Void movement" primary onPress={submitVoid} />
          </If>
        </DialogIn>
        </If>
      </Sheet>
    </View>
  );
}
