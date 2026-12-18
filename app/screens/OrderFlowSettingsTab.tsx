import { signal, Text, View } from "nsgo";
import { Input } from "nsgo/base";
import { Button, Select } from "nsgo/ui";
import { getOrderFlow, saveOrderFlow } from "app/settings";
import { currentUserID } from "../ui/session";
import { ErrorBanner, errorText } from "../ui/ErrorBanner";

const resetPeriods = [
  { value: "daily", label: "Every day" },
  { value: "monthly", label: "Every month" },
  { value: "financial_year", label: "Every financial year" },
  { value: "never", label: "Never" },
];

const card = "gap-3 rounded-2xl border border-zinc-200 p-4 dark:border-zinc-800";
const field = "rounded-lg bg-zinc-100 px-3 py-3 text-base dark:bg-zinc-800";

export function OrderFlowSettingsTab() {
  const orderPrefix = signal("ORD");
  const includeDate = signal(true);
  const resetDaily = signal(true);
  const invoicePrefix = signal("INV");
  const includePeriod = signal(true);
  const resetPeriod = signal("daily");
  const fyMonth = signal("4");
  const fyDay = signal("1");
  const dayStart = signal("00:00");
  const advanced = signal(false);
  const status = signal("");
  const error = signal("");

  const apply = (o: any) => {
    orderPrefix.set(o.orderNumberPrefix || "ORD");
    includeDate.set(Boolean(o.orderNumberIncludeDate));
    resetDaily.set(Boolean(o.orderNumberResetDaily));
    invoicePrefix.set(o.invoiceNumberPrefix || "INV");
    includePeriod.set(Boolean(o.invoiceNumberIncludePeriod));
    resetPeriod.set(o.invoiceNumberResetPeriod || "daily");
    fyMonth.set(String(o.invoiceFinancialYearStartMonth ?? 4));
    fyDay.set(String(o.invoiceFinancialYearStartDay ?? 1));
    dayStart.set(o.businessDayStartTime || "00:00");
  };

  try {
    apply(getOrderFlow(currentUserID()));
  } catch (e: any) {
    error.set(errorText(e));
  }

  // FloCafe uppercases and strips every non-alphanumeric character as you type
  // (GeneralSettingsTab.tsx:729).
  const cleanPrefix = (raw: string) => raw.toUpperCase().replace(/[^A-Z0-9]/g, "").slice(0, 12);

  const save = () => {
    try {
      error.set("");
      status.set("");
      apply(
        saveOrderFlow(currentUserID(), {
          orderNumberPrefix: orderPrefix(),
          orderNumberIncludeDate: includeDate(),
          orderNumberResetDaily: resetDaily(),
          invoiceNumberPrefix: invoicePrefix(),
          invoiceNumberIncludePeriod: includePeriod(),
          invoiceNumberResetPeriod: resetPeriod(),
          invoiceFinancialYearStartMonth: Number(fyMonth()) || 0,
          invoiceFinancialYearStartDay: Number(fyDay()) || 0,
          businessDayStartTime: dayStart(),
        }),
      );
      status.set("Saved");
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  const toggle = (key: string) => {
    try {
      error.set("");
      status.set("");
      const next = {
        orderNumberPrefix: orderPrefix(),
        orderNumberIncludeDate: key === "date" ? !includeDate() : includeDate(),
        orderNumberResetDaily: key === "daily" ? !resetDaily() : resetDaily(),
        invoiceNumberPrefix: invoicePrefix(),
        invoiceNumberIncludePeriod: key === "period" ? !includePeriod() : includePeriod(),
        invoiceNumberResetPeriod: resetPeriod(),
        invoiceFinancialYearStartMonth: Number(fyMonth()) || 4,
        invoiceFinancialYearStartDay: Number(fyDay()) || 1,
        businessDayStartTime: dayStart(),
      };
      apply(saveOrderFlow(currentUserID(), next));
      status.set("Saved");
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  return (
    <View testID="orderflow-section" class="gap-4">
      <View class="flex-row items-center justify-end gap-3">
        <If when={status() !== ""}>
          <Text testID="orderflow-status" class="text-base text-zinc-500">{status()}</Text>
        </If>
        <Button
          testID="orderflow-save"
          text="Save changes"
          variant="primary"
          style={{ height: 48 }}
          textStyle={{ fontSize: 16 } as any}
          onPress={save}
        />
      </View>
      <If when={error() !== ""}>
        <ErrorBanner testID="orderflow-error" text={error()} />
      </If>

      <View class={card}>
        <Text class="text-xl font-semibold text-zinc-900 dark:text-zinc-100">Order numbers</Text>
        <View class="gap-1">
          <Text class="text-base text-zinc-500">Prefix</Text>
          <Input
            class={field}
            testID="orderflow-order-prefix"
            value={orderPrefix()}
            onChange={({ value }: any) => orderPrefix.set(cleanPrefix(value))}
          />
        </View>
        <View
          role="button"
          testID="orderflow-reset-daily"
          accessibilityLabel="Restart order numbers every day"
          onPress={() => toggle("daily")}
          class="min-h-12 flex-row items-center justify-between gap-3 border-t border-zinc-200 pt-3 active:bg-zinc-100 dark:border-zinc-800 dark:active:bg-zinc-900"
        >
          <View class="flex-1 gap-1">
            <Text class="text-base text-zinc-900 dark:text-zinc-100">Restart every day</Text>
            <Text class="text-sm text-zinc-500">Numbering starts again at 1 each day.</Text>
          </View>
          <Text testID="orderflow-reset-daily-state" class="text-base font-medium text-zinc-600 dark:text-zinc-300">
            {resetDaily() ? "On" : "Off"}
          </Text>
        </View>
        <If when={!resetDaily()}>
          <View
            role="button"
            testID="orderflow-include-date"
            accessibilityLabel="Put the date in order numbers"
            onPress={() => toggle("date")}
            class="min-h-12 flex-row items-center justify-between gap-3 border-t border-zinc-200 pt-3 active:bg-zinc-100 dark:border-zinc-800 dark:active:bg-zinc-900"
          >
            <View class="flex-1 gap-1">
              <Text class="text-base text-zinc-900 dark:text-zinc-100">Include the date</Text>
              <Text class="text-sm text-zinc-500">The number carries the day it was made.</Text>
            </View>
            <Text testID="orderflow-include-date-state" class="text-base font-medium text-zinc-600 dark:text-zinc-300">
              {includeDate() ? "On" : "Off"}
            </Text>
          </View>
        </If>
      </View>

      <View
        role="button"
        testID="orderflow-advanced"
        accessibilityLabel="Advanced numbering options"
        onPress={() => advanced.set(!advanced())}
        class="min-h-11 justify-center self-start rounded-lg px-2 py-3 active:opacity-60"
      >
        <Text class="text-base font-medium text-zinc-600 dark:text-zinc-300">
          {advanced() ? "Hide advanced" : "Advanced"}
        </Text>
      </View>

      <If when={advanced()}>
        <View class={card}>
          <Text class="text-xl font-semibold text-zinc-900 dark:text-zinc-100">Invoice numbers</Text>
          <View class="gap-1">
            <Text class="text-base text-zinc-500">Prefix</Text>
            <Input
              class={field}
              testID="orderflow-invoice-prefix"
              value={invoicePrefix()}
              onChange={({ value }: any) => invoicePrefix.set(cleanPrefix(value))}
            />
          </View>
          <View class="gap-1">
            <Text class="text-base text-zinc-500">Restart</Text>
            <Select
              style={{ height: 48, fontSize: 16 } as any}
              testID="orderflow-reset-period"
              options={resetPeriods}
              value={resetPeriod()}
              onChange={({ value }: any) => resetPeriod.set(value)}
            />
          </View>
          <If when={resetPeriod() === "never"}>
            <View
              role="button"
              testID="orderflow-include-period"
              accessibilityLabel="Put the period in invoice numbers"
              onPress={() => toggle("period")}
              class="min-h-12 flex-row items-center justify-between gap-3 border-t border-zinc-200 pt-3 active:bg-zinc-100 dark:border-zinc-800 dark:active:bg-zinc-900"
            >
              <View class="flex-1 gap-1">
                <Text class="text-base text-zinc-900 dark:text-zinc-100">Include the period</Text>
              </View>
              <Text testID="orderflow-include-period-state" class="text-base font-medium text-zinc-600 dark:text-zinc-300">
                {includePeriod() ? "On" : "Off"}
              </Text>
            </View>
          </If>
          <If when={resetPeriod() === "financial_year"}>
            <View class="flex-row gap-3">
              <View class="flex-1 gap-1">
                <Text class="text-base text-zinc-500">Financial year start month</Text>
                <Input
                  class={field}
                  testID="orderflow-fy-month"
                  value={fyMonth()}
                  keyboardType="number-pad"
                  onChange={({ value }: any) => fyMonth.set(value)}
                />
              </View>
              <View class="flex-1 gap-1">
                <Text class="text-base text-zinc-500">Start day</Text>
                <Input
                  class={field}
                  testID="orderflow-fy-day"
                  value={fyDay()}
                  keyboardType="number-pad"
                  onChange={({ value }: any) => fyDay.set(value)}
                />
              </View>
            </View>
          </If>
          <View class="gap-1 border-t border-zinc-200 pt-3 dark:border-zinc-800">
            <Text class="text-base text-zinc-500">Business day starts at</Text>
            <Input
              class={field}
              testID="orderflow-day-start"
              value={dayStart()}
              placeholder="00:00"
              onChange={({ value }: any) => dayStart.set(value)}
            />
            <Text class="text-sm text-zinc-500">From 00:00 to 11:59. Sales after midnight count to this day.</Text>
          </View>
        </View>
      </If>
    </View>
  );
}
