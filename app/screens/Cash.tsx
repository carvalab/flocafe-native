import { signal, Text, View } from "nsgo";
import { Input } from "nsgo/base";
import { Button, Sheet } from "nsgo/ui";
import { businessToday, closeSession, currentSession, listMovements, openSession, recordMovement, voidMovement } from "app/cashsessions";
import { currentUserID } from "../ui/session";
import { money, appDecimals, amountInput, refreshMoneyFormat } from "../ui/money";
import { ErrorBanner, errorText } from "../ui/ErrorBanner";
import { DialogIn } from "../ui/motion";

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
      <Text class="text-3xl font-semibold text-zinc-900 dark:text-zinc-100">Cash shift</Text>
      <If when={error() !== ""}>
        <ErrorBanner testID="cash-error" text={error()} />
      </If>
      <If when={status() !== ""}>
        <Text testID="cash-status" class="text-base text-zinc-600 dark:text-zinc-300">{status()}</Text>
      </If>
      <If when={result() !== null}>
        <View class="gap-1 rounded-xl border border-zinc-200 p-4 dark:border-zinc-800">
          <Text class="text-base text-zinc-500">Z number {result()?.zNumber}</Text>
          <View class="flex-row justify-between">
            <Text class="text-base text-zinc-500">Expected</Text>
            <Text testID="cash-result-expected" class="text-base">{money(major(result()?.expectedCashCents), dec)}</Text>
          </View>
          <View class="flex-row justify-between">
            <Text class="text-base text-zinc-500">Counted</Text>
            <Text testID="cash-result-counted" class="text-base">{money(major(result()?.countedCashCents), dec)}</Text>
          </View>
          <View class="flex-row justify-between">
            <Text class="text-base text-zinc-500">Variance</Text>
            <Text testID="cash-result-variance" class="text-base">{money(major(result()?.varianceCents), dec)}</Text>
          </View>
        </View>
      </If>
      <If when={session() === null}>
        <View class="gap-3 rounded-2xl border border-zinc-200 p-5 dark:border-zinc-800">
          <Text class="text-lg font-medium text-zinc-900 dark:text-zinc-100">Open shift</Text>
          <Text class="text-base text-zinc-500">Opening float in the drawer</Text>
          <Input
            testID="cash-opening-float"
            value={openingFloat()}
            keyboardType="decimal-pad"
            placeholder="0"
            class="rounded-lg bg-zinc-100 px-3 py-3 text-base dark:bg-zinc-800"
            onChange={({ value }: any) => openingFloat.set(amountInput(value, dec))}
          />
          <Button
            testID="cash-open"
            text="Open shift"
            style={{ height: 48 }}
            textStyle={{ fontSize: 16 } as any}
            onPress={open}
          />
        </View>
      </If>
      <If when={session() !== null}>
        <View class="gap-3 rounded-2xl border border-zinc-200 p-5 dark:border-zinc-800">
          <Text testID="cash-opened-by" class="text-lg font-medium text-zinc-900 dark:text-zinc-100">
            {session()?.openedByName} · opened {String(session()?.openedAt || "").slice(11, 16)}
          </Text>
          <View class="flex-row justify-between">
            <Text class="text-base text-zinc-500">Opening float</Text>
            <Text testID="cash-float" class="text-base">{money(major(session()?.openingFloatCents), dec)}</Text>
          </View>
          <View class="flex-row justify-between">
            <Text class="text-base text-zinc-500">Expected cash</Text>
            <Text testID="cash-expected" class="text-lg font-semibold">
              {money(major(session()?.expectedCashCents), dec)}
            </Text>
          </View>
          <Text class="text-base text-zinc-500">Counted cash</Text>
          <Input
            testID="cash-counted"
            value={counted()}
            keyboardType="decimal-pad"
            placeholder={"Counted cash, expected " + money(major(session()?.expectedCashCents), dec)}
            class="rounded-lg bg-zinc-100 px-3 py-3 text-base dark:bg-zinc-800"
            onChange={({ value }: any) => counted.set(amountInput(value, dec))}
          />
          <Input
            testID="cash-notes"
            value={notes()}
            placeholder="Notes (optional)"
            class="rounded-lg bg-zinc-100 px-3 py-3 text-base dark:bg-zinc-800"
            onChange={({ value }: any) => notes.set(value)}
          />
          <Button
            testID="cash-movements-open"
            text="Drawer movements"
            variant="secondary"
            style={{ height: 48 }}
            textStyle={{ fontSize: 16 } as any}
            onPress={openMovements}
          />
          <Button
            testID="cash-close"
            text="Close shift"
            style={{ height: 48 }}
            textStyle={{ fontSize: 16 } as any}
            onPress={close}
          />
        </View>
      </If>
      <Sheet
        testID="cash-movement-sheet"
        accessibilityLabel="Drawer movements"
        open={moveOpen()}
        onClose={() => moveOpen.set(false)}
      >
        <If when={moveOpen()}>
          <DialogIn testID="cash-movement-panel" class="w-full max-w-lg gap-3 self-center pb-2">
          <View class="flex-row items-center justify-between">
            <Text class="text-2xl font-semibold text-zinc-900 dark:text-zinc-100">Drawer movements</Text>
            <View
              role="button"
              testID="cash-movement-close"
              accessibilityLabel="Close drawer movements"
              onPress={() => moveOpen.set(false)}
              class="h-11 w-11 items-center justify-center rounded-full bg-zinc-100 active:bg-zinc-200 dark:bg-zinc-800"
            >
              <Text class="text-xl text-zinc-600 dark:text-zinc-300">×</Text>
            </View>
          </View>
          <View class="flex-row gap-2">
            <Button
              testID="cash-move-pay-in"
              text="Pay in"
              variant={moveType() === "pay_in" ? "primary" : "secondary"}
              style={{ height: 44 }}
              textStyle={{ fontSize: 16 } as any}
              onPress={() => moveType.set("pay_in")}
            />
            <Button
              testID="cash-move-pay-out"
              text="Pay out"
              variant={moveType() === "pay_out" ? "primary" : "secondary"}
              style={{ height: 44 }}
              textStyle={{ fontSize: 16 } as any}
              onPress={() => moveType.set("pay_out")}
            />
            <Button
              testID="cash-move-safe-drop"
              text="Safe drop"
              variant={moveType() === "safe_drop" ? "primary" : "secondary"}
              style={{ height: 44 }}
              textStyle={{ fontSize: 16 } as any}
              onPress={() => moveType.set("safe_drop")}
            />
          </View>
          <Input
            testID="cash-move-amount"
            value={moveAmount()}
            keyboardType="decimal-pad"
            placeholder="Amount"
            class="rounded-lg bg-zinc-100 px-3 py-3 text-base dark:bg-zinc-800"
            onChange={({ value }: any) => moveAmount.set(amountInput(value, dec))}
          />
          <Input
            testID="cash-move-reason"
            value={moveReason()}
            placeholder="Reason"
            class="rounded-lg bg-zinc-100 px-3 py-3 text-base dark:bg-zinc-800"
            onChange={({ value }: any) => moveReason.set(value)}
          />
          <Button
            testID="cash-move-record"
            text="Record movement"
            style={{ height: 48 }}
            textStyle={{ fontSize: 16 } as any}
            onPress={submitMovement}
          />
          <If when={moveStatus() !== ""}>
            <Text testID="cash-move-status" class="text-base text-zinc-600 dark:text-zinc-300">{moveStatus()}</Text>
          </If>
          <If when={error() !== ""}>
            <ErrorBanner testID="cash-move-error" text={error()} />
          </If>
          <Each of={movements()} key={(m: any) => m.id}>
            {(m: any) => (
              <View testID={"cash-move-row-" + m().id} class="flex-row items-center justify-between gap-2 border-b border-zinc-100 py-2 dark:border-zinc-800">
                <View class="flex-1">
                  <Text class="text-base text-zinc-900 dark:text-zinc-100">
                    {moveLabel(m().movement_type) + " · " + money(major(m().amount_cents), dec)}
                  </Text>
                  <Text class="text-sm text-zinc-500">
                    {(m().reason || "No reason") + " · " + (m().created_by_name || "") + (m().voided_at ? " · voided" : "")}
                  </Text>
                </View>
                <If when={!m().voided_at}>
                  <View
                    role="button"
                    testID={"cash-move-void-" + m().id}
                    accessibilityLabel="Void movement"
                    onPress={() => voidTarget.set(m().id)}
                    class="min-h-11 justify-center rounded-lg px-3 py-2 active:bg-zinc-100 dark:active:bg-zinc-800"
                  >
                    <Text class="text-base text-red-600">Void</Text>
                  </View>
                </If>
              </View>
            )}
          </Each>
          <If when={voidTarget() !== 0}>
            <Input
              testID="cash-move-void-reason"
              value={voidReason()}
              placeholder="Reason for the void"
              class="rounded-lg bg-zinc-100 px-3 py-3 text-base dark:bg-zinc-800"
              onChange={({ value }: any) => voidReason.set(value)}
            />
            <Button
              testID="cash-move-void-confirm"
              text="Void movement"
              style={{ height: 48 }}
              textStyle={{ fontSize: 16 } as any}
              onPress={submitVoid}
            />
          </If>
        </DialogIn>
        </If>
      </Sheet>
    </View>
  );
}
