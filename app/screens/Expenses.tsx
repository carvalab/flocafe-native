import { Scroll, signal, Text, View } from "nsgo";
import { Input } from "nsgo/base";
import { Button, Select } from "nsgo/ui";
import {
  getExpenseContext,
  listExpenseCategories,
  listExpenses,
  recordExpensePayment,
  saveExpense,
  saveExpenseCategory,
  summarizeExpenses,
  voidExpense,
} from "app/expenses";
import { currentUserID } from "../ui/session";
import { money, appDecimals, appSymbol, refreshMoneyFormat } from "../ui/money";
import { ErrorBanner, errorText } from "../ui/ErrorBanner";

const statuses = [
  { value: "active", label: "Active" },
  { value: "voided", label: "Voided" },
  { value: "replaced", label: "Replaced" },
  { value: "all", label: "All statuses" },
];

const paymentMethods = [
  { value: "cash", label: "Cash" },
  { value: "card", label: "Card" },
  { value: "bank_transfer", label: "Bank transfer" },
  { value: "other", label: "Other" },
];

const field = "rounded-lg bg-zinc-100 px-3 py-3 text-base dark:bg-zinc-800";
const chip = "rounded-full bg-zinc-100 px-3 py-1 text-sm text-zinc-600 dark:bg-zinc-800 dark:text-zinc-300";

function majorInput(minor: number, decimals: number): string {
  return (Number(minor || 0) / Math.pow(10, decimals)).toFixed(decimals);
}

function expenseStatusLabel(e: any): string {
  if (e.status !== "active") return e.status === "voided" ? "Voided" : "Replaced";
  if ((e.dueMinor ?? 0) === 0) return "Paid";
  if (e.paidMinor > 0) return "Partially paid";
  return "Unpaid";
}

export function Expenses() {
  refreshMoneyFormat();
  const context = signal<any>(null);
  const categories = signal<any[]>([]);
  const expenses = signal<any[]>([]);
  const summary = signal<any>(null);
  const error = signal("");
  const status = signal("");
  const mode = signal<"list" | "expense" | "category" | "payment">("list");
  const editExpense = signal<any>(null);
  const pAmount = signal("");
  const pMethod = signal("card");
  const pReference = signal("");

  const from = signal("");
  const to = signal("");
  const filterCat = signal("");
  const filterStatus = signal("active");

  const eID = signal("");
  const eCat = signal("");
  const eDesc = signal("");
  const eAmount = signal("");
  const eDate = signal("");
  const ePayee = signal("");
  const eNotes = signal("");
  const eReason = signal("");

  const cID = signal("");
  const cName = signal("");
  const cActive = signal(true);

  const reload = () => {
    try {
      error.set("");
      expenses.set(
        listExpenses(currentUserID(), { from: from(), to: to(), categoryID: filterCat(), status: filterStatus(), limit: 50, cursor: "" })?.expenses || [],
      );
      summary.set(summarizeExpenses(currentUserID(), { from: from(), to: to(), categoryID: filterCat(), status: "active", limit: 0, cursor: "" }));
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  const loadCategories = () => {
    categories.set(listExpenseCategories(currentUserID(), true)?.categories || []);
  };

  try {
    if (context() === null) {
      const ctx: any = getExpenseContext(currentUserID());
      context.set(ctx);
      from.set(ctx.monthStart || "");
      to.set(ctx.businessDate || "");
      eDate.set(ctx.businessDate || "");
      loadCategories();
    }
  } catch (e: any) {
    error.set(errorText(e));
  }
  if (context() !== null && expenses().length === 0 && error() === "" && summary() === null) reload();

  const catOptions = () => [
    { value: "", label: "All categories" },
    ...categories().map((c: any) => ({ value: c.id, label: c.name })),
  ];
  const expenseCatOptions = () =>
    categories()
      .filter((c: any) => c.active)
      .map((c: any) => ({ value: c.id, label: c.name }));

  const setRange = (preset: string) => {
    const ctx = context();
    if (!ctx) return;
    if (preset === "month") {
      from.set(ctx.monthStart);
      to.set(ctx.businessDate);
    } else if (preset === "week") {
      from.set(ctx.weekStart);
      to.set(ctx.businessDate);
    } else {
      from.set(ctx.businessDate);
      to.set(ctx.businessDate);
    }
    reload();
  };

  const startNew = () => {
    const ctx = context();
    error.set("");
    status.set("");
    editExpense.set(null);
    eID.set("");
    const active = categories().filter((c: any) => c.active);
    eCat.set(active.length > 0 ? active[0].id : "");
    eDesc.set("");
    eAmount.set("");
    eDate.set(ctx?.businessDate || "");
    ePayee.set("");
    eNotes.set("");
    eReason.set("");
    mode.set("expense");
  };

  const startEdit = (e: any) => {
    const ctx = context();
    error.set("");
    status.set("");
    loadCategories();
    editExpense.set(e);
    eID.set(e.id);
    eCat.set(e.categoryID);
    eDesc.set(e.description);
    eAmount.set(majorInput(e.amountMinor, ctx?.decimals ?? appDecimals()));
    eDate.set(e.incurredOn);
    ePayee.set(e.payee || "");
    eNotes.set(e.notes || "");
    eReason.set("");
    mode.set("expense");
  };

  const save = () => {
    try {
      error.set("");
      status.set("");
      saveExpense(currentUserID(), {
        id: eID(),
        categoryID: eCat(),
        description: eDesc(),
        amount: eAmount(),
        currency: "",
        incurredOn: eDate(),
        payee: ePayee(),
        notes: eNotes(),
        reason: eReason(),
      });
      mode.set("list");
      status.set(eID() === "" ? "Saved" : "Replaced");
      reload();
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  const startPayment = (e: any) => {
    error.set("");
    status.set("");
    editExpense.set(e);
    pAmount.set(majorInput(e.dueMinor ?? 0, dec()));
    pMethod.set("card");
    pReference.set("");
    mode.set("payment");
  };

  const submitPayment = () => {
    const e = editExpense();
    if (!e) return;
    try {
      error.set("");
      status.set("");
      recordExpensePayment(currentUserID(), {
        expenseID: e.id,
        amount: pAmount(),
        method: pMethod(),
        reference: pReference(),
        currency: "",
      });
      mode.set("list");
      status.set("Payment recorded");
      reload();
    } catch (err: any) {
      error.set(errorText(err));
    }
  };

  const remove = () => {
    try {
      error.set("");
      status.set("");
      voidExpense(currentUserID(), eID(), eReason());
      mode.set("list");
      status.set("Voided");
      reload();
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  const startCategory = (c?: any) => {
    error.set("");
    status.set("");
    cID.set(c ? c.id : "");
    cName.set(c ? c.name : "");
    cActive.set(c ? Boolean(c.active) : true);
    mode.set("category");
  };

  const saveCategory = () => {
    try {
      error.set("");
      status.set("");
      saveExpenseCategory(currentUserID(), { id: cID(), name: cName(), active: cActive() });
      loadCategories();
      mode.set("list");
      status.set("Category saved");
      reload();
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  const sym = () => appSymbol();
  const dec = () => appDecimals();
  const major = (minor: number) => Number(minor || 0) / Math.pow(10, dec());
  const total = () => (summary()?.totals || [])[0];

  return (
    <View testID="expenses-screen" class="flex-1 gap-3">
      <If when={error() !== ""}>
        <ErrorBanner testID="expenses-error" text={error()} />
      </If>
      <If when={status() !== ""}>
        <Text testID="expenses-status" class="text-base text-zinc-500">
          {status()}
        </Text>
      </If>

      <If when={mode() === "list"}>
        <View class="flex-row flex-wrap items-center justify-end gap-2">
          <Button testID="expenses-range-month" text="This month" variant={from() === (context()?.monthStart || "") && to() === (context()?.businessDate || "") ? "primary" : "secondary"} style={{ height: 48 }} textStyle={{ fontSize: 16 } as any} onPress={() => setRange("month")} />
          <Button testID="expenses-range-week" text="7 days" variant="secondary" style={{ height: 48 }} textStyle={{ fontSize: 16 } as any} onPress={() => setRange("week")} />
          <Button testID="expenses-range-today" text="Today" variant="secondary" style={{ height: 48 }} textStyle={{ fontSize: 16 } as any} onPress={() => setRange("today")} />
          <Button testID="expenses-categories" text="Categories" variant="secondary" style={{ height: 48 }} textStyle={{ fontSize: 16 } as any} onPress={() => startCategory()} />
          <Button testID="expenses-add" text="Add expense" variant="primary" style={{ height: 48 }} textStyle={{ fontSize: 16 } as any} onPress={startNew} />
        </View>

        <View class="flex-row flex-wrap items-end gap-2">
          <View class="w-40 gap-1">
            <Text class="text-base text-zinc-500">From</Text>
            <Input class={field} testID="expenses-from" value={from()} onChange={({ value }: any) => from.set(value)} />
          </View>
          <View class="w-40 gap-1">
            <Text class="text-base text-zinc-500">To</Text>
            <Input class={field} testID="expenses-to" value={to()} onChange={({ value }: any) => to.set(value)} />
          </View>
          <View class="w-48 gap-1">
            <Text class="text-base text-zinc-500">Category</Text>
            <Select style={{ height: 48, fontSize: 16 } as any} testID="expenses-category-filter" options={catOptions()} value={filterCat()} onChange={({ value }: any) => { filterCat.set(value); reload(); }} />
          </View>
          <View class="w-44 gap-1">
            <Text class="text-base text-zinc-500">Status</Text>
            <Select style={{ height: 48, fontSize: 16 } as any} testID="expenses-status-filter" options={statuses} value={filterStatus()} onChange={({ value }: any) => { filterStatus.set(value); reload(); }} />
          </View>
          <Button testID="expenses-apply" text="Apply dates" variant="secondary" style={{ height: 48 }} textStyle={{ fontSize: 16 } as any} onPress={reload} />
        </View>

        <View class="flex-row gap-3 rounded-2xl border border-zinc-200 p-4 dark:border-zinc-800">
          <View class="flex-1 gap-1">
            <Text class="text-base text-zinc-500">Total incurred</Text>
            <Text testID="expenses-total" class="text-3xl font-semibold text-zinc-900 dark:text-zinc-100">
              {money(major(total()?.incurred ?? 0), dec())}
            </Text>
          </View>
          <View class="flex-1 gap-1">
            <Text class="text-base text-zinc-500">Expenses</Text>
            <Text testID="expenses-count" class="text-3xl font-semibold text-zinc-900 dark:text-zinc-100">
              {String(total()?.count ?? 0)}
            </Text>
          </View>
          <View class="flex-1 gap-1">
            <Text class="text-base text-zinc-500">Due</Text>
            <Text testID="expenses-due" class="text-3xl font-semibold text-zinc-900 dark:text-zinc-100">
              {money(major(total()?.due ?? 0), dec())}
            </Text>
          </View>
        </View>

        <Scroll class="flex-1">
          <View class="max-w-4xl gap-3 pb-6">
            <If when={expenses().length === 0}>
              <Text testID="expenses-empty" class="text-base text-zinc-500">
                No expenses in this range.
              </Text>
            </If>
            <Each of={expenses()} key={(e: any) => e.id}>
              {(e: any) => (
                <View
                  role="button"
                  testID={"expense-row-" + e().id}
                  accessibilityLabel={"Edit " + e().description}
                  onPress={() => startEdit(e())}
                  class="min-h-16 flex-row items-center justify-between gap-3 rounded-xl border border-zinc-200 px-4 py-3 active:bg-zinc-100 dark:border-zinc-800 dark:active:bg-zinc-900"
                >
                  <View class="flex-1 gap-1">
                    <Text class="text-lg text-zinc-900 dark:text-zinc-100">{e().description}</Text>
                    <Text class="text-sm text-zinc-500">
                      {e().categoryName} · {e().incurredOn}
                    </Text>
                  </View>
                  <View class="items-end gap-1">
                    <Text class="text-lg font-medium text-zinc-900 dark:text-zinc-100">
                      {money(major(e().amountMinor), dec())}
                    </Text>
                    <Text testID={"expense-paid-" + e().id} class="text-sm text-zinc-500">
                      Paid {money(major(e().paidMinor), dec())} · Balance {money(major(e().dueMinor ?? 0), dec())}
                    </Text>
                    <Text testID={"expense-status-" + e().id} class={chip}>{expenseStatusLabel(e())}</Text>
                  </View>
                </View>
              )}
            </Each>
          </View>
        </Scroll>
      </If>

      <If when={mode() === "expense"}>
        <View class="max-w-2xl flex-1 gap-3 rounded-2xl border border-zinc-200 p-5 dark:border-zinc-800">
          <Text class="text-xl font-semibold text-zinc-900 dark:text-zinc-100">
            {eID() === "" ? "New expense" : "Edit expense"}
          </Text>
          <Scroll class="flex-1">
            <View class="gap-3 pb-3 pr-1">
              <If when={expenseCatOptions().length === 0}>
                <Text testID="expense-no-categories" class="text-base text-zinc-500">
                  Add an expense category first.
                </Text>
              </If>
              <View class="gap-1">
                <Text class="text-base text-zinc-500">Category</Text>
                <Select style={{ height: 48, fontSize: 16 } as any} testID="expense-category" options={expenseCatOptions()} value={eCat()} onChange={({ value }: any) => eCat.set(value)} />
              </View>
              <View class="gap-1">
                <Text class="text-base text-zinc-500">Description</Text>
                <Input class={field} testID="expense-description" value={eDesc()} onChange={({ value }: any) => eDesc.set(value)} />
              </View>
              <View class="flex-row gap-3">
                <View class="flex-1 gap-1">
                  <Text class="text-base text-zinc-500">Amount ({sym()})</Text>
                  <Input class={field} testID="expense-amount" value={eAmount()} onChange={({ value }: any) => eAmount.set(value)} />
                </View>
                <View class="flex-1 gap-1">
                  <Text class="text-base text-zinc-500">Date</Text>
                  <Input class={field} testID="expense-date" value={eDate()} onChange={({ value }: any) => eDate.set(value)} />
                </View>
              </View>
              <View class="gap-1">
                <Text class="text-base text-zinc-500">Payee</Text>
                <Input class={field} testID="expense-payee" value={ePayee()} onChange={({ value }: any) => ePayee.set(value)} />
              </View>
              <View class="gap-1">
                <Text class="text-base text-zinc-500">Notes</Text>
                <Input class={field} testID="expense-notes" value={eNotes()} onChange={({ value }: any) => eNotes.set(value)} />
              </View>
              <If when={eID() !== ""}>
                <View class="gap-2 rounded-xl bg-zinc-50 p-3 dark:bg-zinc-900">
                  <Text testID="expense-balance-note" class="text-base text-zinc-600 dark:text-zinc-300">
                    Paid {money(major(editExpense()?.paidMinor ?? 0), dec())} · Balance {money(major(editExpense()?.dueMinor ?? 0), dec())} · {expenseStatusLabel(editExpense() || {})}
                  </Text>
                  <If when={(editExpense()?.paidMinor ?? 0) > 0}>
                    <Text class="text-sm text-zinc-500">Reverse payments before voiding or replacing.</Text>
                  </If>
                  <If when={editExpense()?.status === "active" && (editExpense()?.dueMinor ?? 0) > 0}>
                    <Button testID="expense-record-payment" text="Record payment" variant="primary" style={{ height: 48 }} textStyle={{ fontSize: 16 } as any} onPress={() => startPayment(editExpense())} />
                  </If>
                </View>
                <View class="gap-1">
                  <Text class="text-base text-zinc-500">Reason (required to edit or void)</Text>
                  <Input class={field} testID="expense-reason" value={eReason()} onChange={({ value }: any) => eReason.set(value)} />
                </View>
              </If>
            </View>
          </Scroll>
          <View class="flex-row flex-wrap items-center gap-2">
            <If when={eID() !== ""}>
              <Button testID="expense-void" text="Void expense" variant="secondary" style={{ height: 48 }} textStyle={{ fontSize: 16 } as any} onPress={remove} />
            </If>
            <Button testID="expense-cancel" text="Cancel" variant="secondary" style={{ height: 48 }} textStyle={{ fontSize: 16 } as any} onPress={() => mode.set("list")} />
            <Button testID="expense-save" text={eID() === "" ? "Save expense" : "Save replacement"} variant="primary" style={{ height: 48 }} textStyle={{ fontSize: 16 } as any} onPress={save} />
          </View>
        </View>
      </If>

      <If when={mode() === "payment"}>
        <View class="max-w-2xl flex-1 gap-3 rounded-2xl border border-zinc-200 p-5 dark:border-zinc-800">
          <Text class="text-xl font-semibold text-zinc-900 dark:text-zinc-100">Record payment</Text>
          <Text class="text-base text-zinc-500">
            {editExpense()?.description} · Balance {money(major(editExpense()?.dueMinor ?? 0), dec())}
          </Text>
          <View class="gap-3">
            <View class="gap-1">
              <Text class="text-base text-zinc-500">Amount ({sym()})</Text>
              <Input class={field} testID="expense-payment-amount" value={pAmount()} onChange={({ value }: any) => pAmount.set(value)} />
            </View>
            <View class="gap-1">
              <Text class="text-base text-zinc-500">Method</Text>
              <Select style={{ height: 48, fontSize: 16 } as any} testID="expense-payment-method" options={paymentMethods} value={pMethod()} onChange={({ value }: any) => pMethod.set(value)} />
            </View>
            <View class="gap-1">
              <Text class="text-base text-zinc-500">Reference (optional)</Text>
              <Input class={field} testID="expense-payment-reference" value={pReference()} onChange={({ value }: any) => pReference.set(value)} />
            </View>
          </View>
          <View class="flex-row flex-wrap items-center gap-2">
            <Button testID="expense-payment-cancel" text="Back" variant="secondary" style={{ height: 48 }} textStyle={{ fontSize: 16 } as any} onPress={() => mode.set("expense")} />
            <Button testID="expense-payment-save" text="Record payment" variant="primary" style={{ height: 48 }} textStyle={{ fontSize: 16 } as any} onPress={submitPayment} />
          </View>
        </View>
      </If>

      <If when={mode() === "category"}>
        <View class="max-w-2xl flex-1 gap-3 rounded-2xl border border-zinc-200 p-5 dark:border-zinc-800">
          <Text class="text-xl font-semibold text-zinc-900 dark:text-zinc-100">
            {cID() === "" ? "New expense category" : "Edit expense category"}
          </Text>
          <Scroll class="flex-1">
            <View class="gap-3 pb-3">
              <View class="gap-1">
                <Text class="text-base text-zinc-500">Name</Text>
                <Input class={field} testID="category-name" value={cName()} onChange={({ value }: any) => cName.set(value)} />
              </View>
              <View
                role="button"
                testID="category-active"
                accessibilityLabel="Toggle category active"
                onPress={() => cActive.set(!cActive())}
                class="min-h-11 justify-center self-start rounded-full bg-zinc-100 px-4 py-3 active:opacity-70 dark:bg-zinc-800"
              >
                <Text class="text-base text-zinc-700 dark:text-zinc-200">
                  {cActive() ? "Active" : "Inactive"}
                </Text>
              </View>
              <Text class="text-base text-zinc-500">Categories</Text>
              <Each of={categories()} key={(c: any) => c.id}>
                {(c: any) => (
                  <View
                    role="button"
                    testID={"expense-cat-row-" + c().id}
                    accessibilityLabel={"Edit category " + c().name}
                    onPress={() => startCategory(c())}
                    class="min-h-12 flex-row items-center justify-between gap-2 rounded-lg border border-zinc-200 px-4 py-2 active:bg-zinc-100 dark:border-zinc-800 dark:active:bg-zinc-900"
                  >
                    <Text class="text-base text-zinc-900 dark:text-zinc-100">{c().name}</Text>
                    <If when={!c().active}>
                      <Text class={chip}>Inactive</Text>
                    </If>
                  </View>
                )}
              </Each>
            </View>
          </Scroll>
          <View class="flex-row flex-wrap items-center gap-2">
            <Button testID="category-cancel" text="Back" variant="secondary" style={{ height: 48 }} textStyle={{ fontSize: 16 } as any} onPress={() => mode.set("list")} />
            <Button testID="category-save" text="Save category" variant="primary" style={{ height: 48 }} textStyle={{ fontSize: 16 } as any} onPress={saveCategory} />
          </View>
        </View>
      </If>
    </View>
  );
}
