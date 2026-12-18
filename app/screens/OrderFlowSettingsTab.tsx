import { signal, Text, View } from "nsgo";
import { Input } from "nsgo/base";
import { Button, Select } from "nsgo/ui";
import { getOrderFlow, saveOrderFlow } from "app/settings";
import { currentUserID } from "../ui/session";
import { ErrorBanner, errorText } from "../ui/ErrorBanner";
import { look } from "../ui/look";
const linkRow = "min-h-11 justify-center self-start px-3 py-3 " + look.row;

const fieldLabel = "text-sm font-medium " + look.text.secondary;

const resetPeriods = [
  { value: "daily", label: "Every day" },
  { value: "monthly", label: "Every month" },
  { value: "financial_year", label: "Every financial year" },
  { value: "never", label: "Never" },
];

const card = "gap-4 p-5 " + look.card;
const field = "py-3 " + look.input;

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
    <View testID="orderflow-section" class="max-w-2xl gap-4">
      <View class="flex-row items-center justify-end gap-3">
        <If when={status() !== ""}>
          <Text testID="orderflow-status" class={"text-base " + look.text.secondary}>{status()}</Text>
        </If>
        <View
          role="button"
          testID="orderflow-save"
          accessibilityLabel="Save changes"
          onPress={save}
          class={"min-h-12 px-4 " + look.button.primary}
        >
          <Text class={"text-base font-medium " + look.text.onAccent}>Save changes</Text>
        </View>
      </View>
      <If when={error() !== ""}>
        <ErrorBanner testID="orderflow-error" text={error()} />
      </If>

      <View class={card}>
        <Text class={"text-xl font-semibold " + look.text.primary}>Order numbers</Text>
        <View class="gap-2">
          <Text class={fieldLabel}>Prefix</Text>
          <Input
            class={field}
            testID="orderflow-order-prefix"
            value={orderPrefix()}
            onChange={({ value }: any) => orderPrefix.set(cleanPrefix(value))}
          />
        </View>
        <View class={look.separator} />
        <View
          role="button"
          testID="orderflow-reset-daily"
          accessibilityLabel="Restart order numbers every day"
          onPress={() => toggle("daily")}
          class={"min-h-12 flex-row items-center justify-between gap-3 py-3 " + look.row}
        >
          <View class="flex-1 gap-1">
            <Text class={"text-base " + look.text.primary}>Restart every day</Text>
            <Text class={"text-sm " + look.text.secondary}>Numbering starts again at 1 each day.</Text>
          </View>
          <Text testID="orderflow-reset-daily-state" class={"text-base font-medium " + (resetDaily() ? look.accent.text : look.text.muted)}>
            {resetDaily() ? "On" : "Off"}
          </Text>
        </View>
        <If when={!resetDaily()}>
          <View class={look.separator} />
          <View
            role="button"
            testID="orderflow-include-date"
            accessibilityLabel="Put the date in order numbers"
            onPress={() => toggle("date")}
            class={"min-h-12 flex-row items-center justify-between gap-3 py-3 " + look.row}
          >
            <View class="flex-1 gap-1">
              <Text class={"text-base " + look.text.primary}>Include the date</Text>
              <Text class={"text-sm " + look.text.secondary}>The number carries the day it was made.</Text>
            </View>
            <Text testID="orderflow-include-date-state" class={"text-base font-medium " + (includeDate() ? look.accent.text : look.text.muted)}>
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
        class={linkRow}
      >
        <Text class={"text-base font-medium " + look.accent.text}>
          {advanced() ? "Hide advanced" : "Advanced"}
        </Text>
      </View>

      <If when={advanced()}>
        <View class={card}>
          <Text class={"text-base font-semibold " + look.text.primary}>Invoice numbers</Text>
          <View class="gap-2">
            <Text class={fieldLabel}>Prefix</Text>
            <Input
              class={field}
              testID="orderflow-invoice-prefix"
              value={invoicePrefix()}
              onChange={({ value }: any) => invoicePrefix.set(cleanPrefix(value))}
            />
          </View>
          <View class="gap-2">
            <Text class={fieldLabel}>Restart</Text>
            <Select
              style={{ height: 48, fontSize: 16 } as any}
              testID="orderflow-reset-period"
              options={resetPeriods}
              value={resetPeriod()}
              onChange={({ value }: any) => resetPeriod.set(value)}
            />
          </View>
          <If when={resetPeriod() === "never"}>
            <View class={look.separator} />
            <View
              role="button"
              testID="orderflow-include-period"
              accessibilityLabel="Put the period in invoice numbers"
              onPress={() => toggle("period")}
              class={"min-h-12 flex-row items-center justify-between gap-3 py-3 " + look.row}
            >
              <View class="flex-1 gap-1">
                <Text class={"text-base " + look.text.primary}>Include the period</Text>
              </View>
              <Text testID="orderflow-include-period-state" class={"text-base font-medium " + (includePeriod() ? look.accent.text : look.text.muted)}>
                {includePeriod() ? "On" : "Off"}
              </Text>
            </View>
          </If>
          <If when={resetPeriod() === "financial_year"}>
            <View class="flex-row gap-3">
              <View class="flex-1 gap-1">
                <Text class={fieldLabel}>Financial year start month</Text>
                <Input
                  class={field}
                  testID="orderflow-fy-month"
                  value={fyMonth()}
                  keyboardType="number-pad"
                  onChange={({ value }: any) => fyMonth.set(value)}
                />
              </View>
              <View class="flex-1 gap-1">
                <Text class={fieldLabel}>Start day</Text>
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
          <View class={look.separator} />
          <View class="gap-2">
            <Text class={fieldLabel}>Business day starts at</Text>
            <Input
              class={field}
              testID="orderflow-day-start"
              value={dayStart()}
              placeholder="00:00"
              onChange={({ value }: any) => dayStart.set(value)}
            />
            <Text class={"text-sm " + look.text.secondary}>From 00:00 to 11:59. Sales after midnight count to this day.</Text>
          </View>
        </View>
      </If>
    </View>
  );
}
