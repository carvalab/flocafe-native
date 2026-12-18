import { signal, Text, View } from "nsgo";
import { businessToday, closeSession, currentSession, listMovements, openSession, recordMovement, voidMovement } from "app/cashsessions";
import { currentUserID } from "../ui/session";
import { money, appDecimals, amountInput, refreshMoneyFormat } from "../ui/money";
import { ErrorBanner, errorText } from "../ui/ErrorBanner";
import { look } from "../ui/look";
import { Button } from "../ui/Button";
import { Chip } from "../ui/Chip";
import { Field } from "../ui/Field";
import { PageHeader } from "../ui/PageHeader";
import { Sheet } from "../ui/Sheet";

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
      <PageHeader>Cash shift</PageHeader>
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
          <Field
            label="Opening float in the drawer"
            testID="cash-opening-float"
            value={openingFloat()}
            keyboardType="decimal-pad"
            placeholder="0"
            onChange={({ value }: any) => openingFloat.set(amountInput(value, dec))}
          />
          <Button variant="primary" testID="cash-open" onPress={open}>Open shift</Button>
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
          <Field
            label="Counted cash"
            testID="cash-counted"
            value={counted()}
            keyboardType="decimal-pad"
            placeholder={"Counted cash, expected " + money(major(session()?.expectedCashCents), dec)}
            onChange={({ value }: any) => counted.set(amountInput(value, dec))}
          />
          <Field
            label="Notes (optional)"
            testID="cash-notes"
            value={notes()}
            onChange={({ value }: any) => notes.set(value)}
          />
          <Button variant="secondary" testID="cash-movements-open" onPress={openMovements}>Drawer movements</Button>
          <Button variant="primary" testID="cash-close" onPress={close}>Close shift</Button>
        </View>
      </If>
      <Sheet
        open={moveOpen()}
        onClose={() => moveOpen.set(false)}
        title="Drawer movements"
        testID="cash-movement-panel"
        closeTestID="cash-movement-close"
      >
        <If when={moveOpen()}>
        <View testID="cash-movement-sheet" class="gap-3">
          <View class="flex-row gap-2">
            <Chip
              testID="cash-move-pay-in"
              accessibilityLabel="Pay in"
              selected={moveType() === "pay_in"}
              onPress={() => moveType.set("pay_in")}
            >
              Pay in
            </Chip>
            <Chip
              testID="cash-move-pay-out"
              accessibilityLabel="Pay out"
              selected={moveType() === "pay_out"}
              onPress={() => moveType.set("pay_out")}
            >
              Pay out
            </Chip>
            <Chip
              testID="cash-move-safe-drop"
              accessibilityLabel="Safe drop"
              selected={moveType() === "safe_drop"}
              onPress={() => moveType.set("safe_drop")}
            >
              Safe drop
            </Chip>
          </View>
          <Field
            label="Amount"
            testID="cash-move-amount"
            value={moveAmount()}
            keyboardType="decimal-pad"
            placeholder="Amount"
            onChange={({ value }: any) => moveAmount.set(amountInput(value, dec))}
          />
          <Field
            label="Reason"
            testID="cash-move-reason"
            value={moveReason()}
            placeholder="Reason"
            onChange={({ value }: any) => moveReason.set(value)}
          />
          <Button variant="primary" testID="cash-move-record" onPress={submitMovement}>Record movement</Button>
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
                    <Button
                      variant="plain"
                      testID={"cash-move-void-" + m().id}
                      accessibilityLabel="Void movement"
                      onPress={() => voidTarget.set(m().id)}
                    >
                      <Text class={"text-base " + look.text.danger}>Void</Text>
                    </Button>
                  </If>
                </View>
                <View class={look.separator} />
              </View>
            )}
          </Each>
          <If when={voidTarget() !== 0}>
            <Field
              label="Reason for the void"
              testID="cash-move-void-reason"
              value={voidReason()}
              placeholder="Reason for the void"
              onChange={({ value }: any) => voidReason.set(value)}
            />
            <Button variant="primary" testID="cash-move-void-confirm" onPress={submitVoid}>Void movement</Button>
          </If>
        </View>
        </If>
      </Sheet>
    </View>
  );
}
