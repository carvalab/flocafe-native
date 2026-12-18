import { Scroll, signal, Text, View } from "nsgo";
import { Input } from "nsgo/base";
import { Select } from "nsgo/ui";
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
import { look } from "../ui/look";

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

const pill = look.chip.off + " min-h-0 px-2.5 py-0.5 text-xs " + look.text.secondary;
const field = look.input + " min-h-11 py-3";
const row = look.row + " min-h-16 px-4 py-3 rounded-none";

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
    <View testID="expenses-screen" class="flex-1 gap-4">
      <If when={error() !== ""}>
        <ErrorBanner testID="expenses-error" text={error()} />
      </If>
      <If when={status() !== ""}>
        <Text testID="expenses-status" class={"text-sm " + look.text.secondary}>
          {status()}
        </Text>
      </If>

      <If when={mode() === "list"}>
        <View class="flex-row flex-wrap items-center justify-end gap-2">
          <View
            role="button"
            testID="expenses-range-month"
            accessibilityLabel="This month"
            onPress={() => setRange("month")}
            class={from() === (context()?.monthStart || "") && to() === (context()?.businessDate || "") ? look.chip.on : look.chip.off}
          >
            <Text
              class={
                "text-base font-medium " +
                (from() === (context()?.monthStart || "") && to() === (context()?.businessDate || "")
                  ? look.text.onAccent
                  : look.text.primary)
              }
            >
              This month
            </Text>
          </View>
          <View role="button" testID="expenses-range-week" accessibilityLabel="7 days" onPress={() => setRange("week")} class={look.chip.off}>
            <Text class={"text-base font-medium " + look.text.primary}>7 days</Text>
          </View>
          <View role="button" testID="expenses-range-today" accessibilityLabel="Today" onPress={() => setRange("today")} class={look.chip.off}>
            <Text class={"text-base font-medium " + look.text.primary}>Today</Text>
          </View>
          <View role="button" testID="expenses-categories" accessibilityLabel="Categories" onPress={() => startCategory()} class={look.button.secondary}>
            <Text class={"text-base font-medium " + look.text.primary}>Categories</Text>
          </View>
          <View role="button" testID="expenses-add" accessibilityLabel="Add expense" onPress={startNew} class={look.button.primary}>
            <Text class={"text-base font-medium " + look.text.onAccent}>Add expense</Text>
          </View>
        </View>

        <View class="flex-row flex-wrap items-end gap-3">
          <View class="w-40 gap-1">
            <Text class={"text-sm font-medium " + look.text.secondary}>From</Text>
            <Input class={field} testID="expenses-from" value={from()} onChange={({ value }: any) => from.set(value)} />
          </View>
          <View class="w-40 gap-1">
            <Text class={"text-sm font-medium " + look.text.secondary}>To</Text>
            <Input class={field} testID="expenses-to" value={to()} onChange={({ value }: any) => to.set(value)} />
          </View>
          <View class="w-48 gap-1">
            <Text class={"text-sm font-medium " + look.text.secondary}>Category</Text>
            <Select style={{ height: 44, fontSize: 16, width: 192 } as any} testID="expenses-category-filter" options={catOptions()} value={filterCat()} onChange={({ value }: any) => { filterCat.set(value); reload(); }} />
          </View>
          <View class="w-44 gap-1">
            <Text class={"text-sm font-medium " + look.text.secondary}>Status</Text>
            <Select style={{ height: 44, fontSize: 16, width: 176 } as any} testID="expenses-status-filter" options={statuses} value={filterStatus()} onChange={({ value }: any) => { filterStatus.set(value); reload(); }} />
          </View>
          <View role="button" testID="expenses-apply" accessibilityLabel="Apply dates" onPress={reload} class={look.button.secondary}>
            <Text class={"text-base font-medium " + look.text.primary}>Apply dates</Text>
          </View>
        </View>

        <View class={"flex-row overflow-hidden " + look.card}>
          <View class="flex-1 gap-1 p-5">
            <Text class={"text-sm " + look.text.secondary}>Total incurred</Text>
            <Text testID="expenses-total" class={"text-2xl font-semibold tabular-nums " + look.text.primary}>
              {money(major(total()?.incurred ?? 0), dec())}
            </Text>
          </View>
          <View class={look.separator + " w-px h-auto self-stretch"} />
          <View class="flex-1 gap-1 p-5">
            <Text class={"text-sm " + look.text.secondary}>Expenses</Text>
            <Text testID="expenses-count" class={"text-2xl font-semibold tabular-nums " + look.text.primary}>
              {String(total()?.count ?? 0)}
            </Text>
          </View>
          <View class={look.separator + " w-px h-auto self-stretch"} />
          <View class="flex-1 gap-1 p-5">
            <Text class={"text-sm " + look.text.secondary}>Due</Text>
            <Text testID="expenses-due" class={"text-2xl font-semibold tabular-nums " + look.text.primary}>
              {money(major(total()?.due ?? 0), dec())}
            </Text>
          </View>
        </View>

        <Scroll class="flex-1">
          <View class="max-w-4xl gap-3 pb-6">
            <If when={expenses().length === 0}>
              <Text testID="expenses-empty" class={"text-base " + look.text.secondary}>
                No expenses in this range.
              </Text>
            </If>
            <If when={expenses().length > 0}>
            <View class={"overflow-hidden " + look.card}>
              <Each of={expenses()} key={(e: any) => e.id}>
                {(e: any, i: any) => (
                  <View>
                    <If when={i() > 0}>
                      <View class={"mx-4 " + look.separator} />
                    </If>
                    <View
                      role="button"
                      testID={"expense-row-" + e().id}
                      accessibilityLabel={"Edit " + e().description}
                      onPress={() => startEdit(e())}
                      class={row + " flex-row items-center justify-between gap-3"}
                    >
                      <View class="flex-1 gap-1">
                        <Text class={"text-base font-medium " + look.text.primary}>{e().description}</Text>
                        <Text class={"text-sm " + look.text.secondary}>
                          {e().categoryName} · {e().incurredOn}
                        </Text>
                      </View>
                      <View class="items-end gap-1">
                        <Text class={"text-base font-medium tabular-nums " + look.text.primary}>
                          {money(major(e().amountMinor), dec())}
                        </Text>
                        <Text testID={"expense-paid-" + e().id} class={"text-sm tabular-nums " + look.text.secondary}>
                          Paid {money(major(e().paidMinor), dec())} · Balance {money(major(e().dueMinor ?? 0), dec())}
                        </Text>
                        <Text testID={"expense-status-" + e().id} class={pill}>{expenseStatusLabel(e())}</Text>
                      </View>
                    </View>
                  </View>
                )}
              </Each>
            </View>
            </If>
          </View>
        </Scroll>
      </If>

      <If when={mode() === "expense"}>
        <View class={"max-w-2xl flex-1 gap-4 p-5 " + look.card}>
          <Text class={"text-xl font-semibold " + look.text.primary}>
            {eID() === "" ? "New expense" : "Edit expense"}
          </Text>
          <Scroll class="flex-1">
            <View class="gap-3 pb-3 pr-1">
              <If when={expenseCatOptions().length === 0}>
                <Text testID="expense-no-categories" class={"text-base " + look.text.secondary}>
                  Add an expense category first.
                </Text>
              </If>
              <View class="gap-1">
                <Text class={"text-sm font-medium " + look.text.secondary}>Category</Text>
                <Select style={{ height: 44, fontSize: 16 } as any} testID="expense-category" options={expenseCatOptions()} value={eCat()} onChange={({ value }: any) => eCat.set(value)} />
              </View>
              <View class="gap-1">
                <Text class={"text-sm font-medium " + look.text.secondary}>Description</Text>
                <Input class={field} testID="expense-description" value={eDesc()} onChange={({ value }: any) => eDesc.set(value)} />
              </View>
              <View class="flex-row gap-3">
                <View class="flex-1 gap-1">
                  <Text class={"text-sm font-medium " + look.text.secondary}>Amount ({sym()})</Text>
                  <Input class={field} testID="expense-amount" value={eAmount()} onChange={({ value }: any) => eAmount.set(value)} />
                </View>
                <View class="flex-1 gap-1">
                  <Text class={"text-sm font-medium " + look.text.secondary}>Date</Text>
                  <Input class={field} testID="expense-date" value={eDate()} onChange={({ value }: any) => eDate.set(value)} />
                </View>
              </View>
              <View class="gap-1">
                <Text class={"text-sm font-medium " + look.text.secondary}>Payee</Text>
                <Input class={field} testID="expense-payee" value={ePayee()} onChange={({ value }: any) => ePayee.set(value)} />
              </View>
              <View class="gap-1">
                <Text class={"text-sm font-medium " + look.text.secondary}>Notes</Text>
                <Input class={field} testID="expense-notes" value={eNotes()} onChange={({ value }: any) => eNotes.set(value)} />
              </View>
              <If when={eID() !== ""}>
                <View class={"gap-2 p-4 " + look.card}>
                  <Text testID="expense-balance-note" class={"text-sm " + look.text.secondary}>
                    Paid {money(major(editExpense()?.paidMinor ?? 0), dec())} · Balance {money(major(editExpense()?.dueMinor ?? 0), dec())} · {expenseStatusLabel(editExpense() || {})}
                  </Text>
                  <If when={(editExpense()?.paidMinor ?? 0) > 0}>
                    <Text class={"text-sm " + look.text.muted}>Reverse payments before voiding or replacing.</Text>
                  </If>
                  <If when={editExpense()?.status === "active" && (editExpense()?.dueMinor ?? 0) > 0}>
                    <View
                      role="button"
                      testID="expense-record-payment"
                      accessibilityLabel="Record payment"
                      onPress={() => startPayment(editExpense())}
                      class={look.button.primary}
                    >
                      <Text class={"text-base font-medium " + look.text.onAccent}>Record payment</Text>
                    </View>
                  </If>
                </View>
                <View class="gap-1">
                  <Text class={"text-sm font-medium " + look.text.secondary}>Reason (required to edit or void)</Text>
                  <Input class={field} testID="expense-reason" value={eReason()} onChange={({ value }: any) => eReason.set(value)} />
                </View>
              </If>
            </View>
          </Scroll>
          <View class="flex-row flex-wrap items-center gap-2">
            <If when={eID() !== ""}>
              <View role="button" testID="expense-void" accessibilityLabel="Void expense" onPress={remove} class={look.button.secondary}>
                <Text class={"text-base font-medium " + look.text.primary}>Void expense</Text>
              </View>
            </If>
            <View role="button" testID="expense-cancel" accessibilityLabel="Cancel" onPress={() => mode.set("list")} class={look.button.secondary}>
              <Text class={"text-base font-medium " + look.text.primary}>Cancel</Text>
            </View>
            <View
              role="button"
              testID="expense-save"
              accessibilityLabel={eID() === "" ? "Save expense" : "Save replacement"}
              onPress={save}
              class={look.button.primary}
            >
              <Text class={"text-base font-medium " + look.text.onAccent}>{eID() === "" ? "Save expense" : "Save replacement"}</Text>
            </View>
          </View>
        </View>
      </If>

      <If when={mode() === "payment"}>
        <View class={"max-w-2xl flex-1 gap-4 p-5 " + look.card}>
          <Text class={"text-xl font-semibold " + look.text.primary}>Record payment</Text>
          <Text class={"text-sm " + look.text.secondary}>
            {editExpense()?.description} · Balance {money(major(editExpense()?.dueMinor ?? 0), dec())}
          </Text>
          <View class="gap-3">
            <View class="gap-1">
              <Text class={"text-sm font-medium " + look.text.secondary}>Amount ({sym()})</Text>
              <Input class={field} testID="expense-payment-amount" value={pAmount()} onChange={({ value }: any) => pAmount.set(value)} />
            </View>
            <View class="gap-1">
              <Text class={"text-sm font-medium " + look.text.secondary}>Method</Text>
              <Select style={{ height: 44, fontSize: 16 } as any} testID="expense-payment-method" options={paymentMethods} value={pMethod()} onChange={({ value }: any) => pMethod.set(value)} />
            </View>
            <View class="gap-1">
              <Text class={"text-sm font-medium " + look.text.secondary}>Reference (optional)</Text>
              <Input class={field} testID="expense-payment-reference" value={pReference()} onChange={({ value }: any) => pReference.set(value)} />
            </View>
          </View>
          <View class="flex-row flex-wrap items-center gap-2">
            <View role="button" testID="expense-payment-cancel" accessibilityLabel="Back" onPress={() => mode.set("expense")} class={look.button.secondary}>
              <Text class={"text-base font-medium " + look.text.primary}>Back</Text>
            </View>
            <View role="button" testID="expense-payment-save" accessibilityLabel="Record payment" onPress={submitPayment} class={look.button.primary}>
              <Text class={"text-base font-medium " + look.text.onAccent}>Record payment</Text>
            </View>
          </View>
        </View>
      </If>

      <If when={mode() === "category"}>
        <View class={"max-w-2xl flex-1 gap-4 p-5 " + look.card}>
          <Text class={"text-xl font-semibold " + look.text.primary}>
            {cID() === "" ? "New expense category" : "Edit expense category"}
          </Text>
          <Scroll class="flex-1">
            <View class="gap-3 pb-3">
              <View class="gap-1">
                <Text class={"text-sm font-medium " + look.text.secondary}>Name</Text>
                <Input class={field} testID="category-name" value={cName()} onChange={({ value }: any) => cName.set(value)} />
              </View>
              <View
                role="button"
                testID="category-active"
                accessibilityLabel="Toggle category active"
                onPress={() => cActive.set(!cActive())}
                class={(cActive() ? look.chip.on : look.chip.off) + " self-start"}
              >
                <Text class={"text-base font-medium " + (cActive() ? look.text.onAccent : look.text.primary)}>
                  {cActive() ? "Active" : "Inactive"}
                </Text>
              </View>
              <Text class={"text-sm font-medium " + look.text.secondary}>Categories</Text>
              <If when={categories().length > 0}>
              <View class={"overflow-hidden " + look.card}>
                <Each of={categories()} key={(c: any) => c.id}>
                  {(c: any, i: any) => (
                    <View>
                      <If when={i() > 0}>
                        <View class={"mx-4 " + look.separator} />
                      </If>
                      <View
                        role="button"
                        testID={"expense-cat-row-" + c().id}
                        accessibilityLabel={"Edit category " + c().name}
                        onPress={() => startCategory(c())}
                        class={look.row + " min-h-12 flex-row items-center justify-between gap-2 px-4 py-2 rounded-none"}
                      >
                        <Text class={"text-base " + look.text.primary}>{c().name}</Text>
                        <If when={!c().active}>
                          <Text class={pill}>Inactive</Text>
                        </If>
                      </View>
                    </View>
                  )}
                </Each>
              </View>
              </If>
            </View>
          </Scroll>
          <View class="flex-row flex-wrap items-center gap-2">
            <View role="button" testID="category-cancel" accessibilityLabel="Back" onPress={() => mode.set("list")} class={look.button.secondary}>
              <Text class={"text-base font-medium " + look.text.primary}>Back</Text>
            </View>
            <View role="button" testID="category-save" accessibilityLabel="Save category" onPress={saveCategory} class={look.button.primary}>
              <Text class={"text-base font-medium " + look.text.onAccent}>Save category</Text>
            </View>
          </View>
        </View>
      </If>
    </View>
  );
}
