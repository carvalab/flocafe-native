import { Scroll, signal, Text, View } from "nsgo";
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
import { Button } from "../ui/Button";
import { Chip } from "../ui/Chip";
import { Field } from "../ui/Field";
import { ListRow } from "../ui/ListRow";
import { PageHeader } from "../ui/PageHeader";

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
      <PageHeader>Expenses</PageHeader>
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
          <Chip
            testID="expenses-range-month"
            accessibilityLabel="This month"
            selected={from() === (context()?.monthStart || "") && to() === (context()?.businessDate || "")}
            onPress={() => setRange("month")}
          >
            This month
          </Chip>
          <Chip testID="expenses-range-week" accessibilityLabel="7 days" onPress={() => setRange("week")}>
            7 days
          </Chip>
          <Chip testID="expenses-range-today" accessibilityLabel="Today" onPress={() => setRange("today")}>
            Today
          </Chip>
          <Button variant="secondary" testID="expenses-categories" accessibilityLabel="Categories" onPress={() => startCategory()}>
            Categories
          </Button>
          <Button variant="primary" testID="expenses-add" accessibilityLabel="Add expense" onPress={startNew}>
            Add expense
          </Button>
        </View>

        <View class="flex-row flex-wrap items-end gap-3">
          <View class="w-40">
            <Field label="From" testID="expenses-from" value={from()} onChange={({ value }: any) => from.set(value)} />
          </View>
          <View class="w-40">
            <Field label="To" testID="expenses-to" value={to()} onChange={({ value }: any) => to.set(value)} />
          </View>
          <View class="w-48 gap-1">
            <Text class={"text-sm font-medium " + look.text.secondary}>Category</Text>
            <Select accessibilityLabel="Category" style={{ height: 44, fontSize: 16, width: 192 } as any} testID="expenses-category-filter" options={catOptions()} value={filterCat()} onChange={({ value }: any) => { filterCat.set(value); reload(); }} />
          </View>
          <View class="w-44 gap-1">
            <Text class={"text-sm font-medium " + look.text.secondary}>Status</Text>
            <Select accessibilityLabel="Status" style={{ height: 44, fontSize: 16, width: 176 } as any} testID="expenses-status-filter" options={statuses} value={filterStatus()} onChange={({ value }: any) => { filterStatus.set(value); reload(); }} />
          </View>
          <Button variant="secondary" testID="expenses-apply" accessibilityLabel="Apply dates" onPress={reload}>
            Apply dates
          </Button>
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
                    <ListRow
                      testID={"expense-row-" + e().id}
                      accessibilityLabel={"Edit " + e().description}
                      onPress={() => startEdit(e())}
                    >
                      <View class="min-h-14 flex-1 flex-row items-center justify-between gap-3">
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
                    </ListRow>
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
                <Select accessibilityLabel="Category" style={{ height: 44, fontSize: 16 } as any} testID="expense-category" options={expenseCatOptions()} value={eCat()} onChange={({ value }: any) => eCat.set(value)} />
              </View>
              <Field label="Description" testID="expense-description" value={eDesc()} onChange={({ value }: any) => eDesc.set(value)} />
              <View class="flex-row gap-3">
                <View class="flex-1">
                  <Field label={"Amount (" + sym() + ")"} testID="expense-amount" value={eAmount()} onChange={({ value }: any) => eAmount.set(value)} />
                </View>
                <View class="flex-1">
                  <Field label="Date" testID="expense-date" value={eDate()} onChange={({ value }: any) => eDate.set(value)} />
                </View>
              </View>
              <Field label="Payee" testID="expense-payee" value={ePayee()} onChange={({ value }: any) => ePayee.set(value)} />
              <Field label="Notes" testID="expense-notes" value={eNotes()} onChange={({ value }: any) => eNotes.set(value)} />
              <If when={eID() !== ""}>
                <View class={"gap-2 p-4 " + look.card}>
                  <Text testID="expense-balance-note" class={"text-sm " + look.text.secondary}>
                    Paid {money(major(editExpense()?.paidMinor ?? 0), dec())} · Balance {money(major(editExpense()?.dueMinor ?? 0), dec())} · {expenseStatusLabel(editExpense() || {})}
                  </Text>
                  <If when={(editExpense()?.paidMinor ?? 0) > 0}>
                    <Text class={"text-sm " + look.text.muted}>Reverse payments before voiding or replacing.</Text>
                  </If>
                  <If when={editExpense()?.status === "active" && (editExpense()?.dueMinor ?? 0) > 0}>
                    <Button variant="primary" testID="expense-record-payment" accessibilityLabel="Record payment" onPress={() => startPayment(editExpense())}>
                      Record payment
                    </Button>
                  </If>
                </View>
                <Field label="Reason (required to edit or void)" testID="expense-reason" value={eReason()} onChange={({ value }: any) => eReason.set(value)} />
              </If>
            </View>
          </Scroll>
          <View class="flex-row flex-wrap items-center gap-2">
            <If when={eID() !== ""}>
              <Button variant="secondary" testID="expense-void" accessibilityLabel="Void expense" onPress={remove}>
                Void expense
              </Button>
            </If>
            <Button variant="secondary" testID="expense-cancel" accessibilityLabel="Cancel" onPress={() => mode.set("list")}>
              Cancel
            </Button>
            <Button
              variant="primary"
              testID="expense-save"
              accessibilityLabel={eID() === "" ? "Save expense" : "Save replacement"}
              onPress={save}
            >
              {eID() === "" ? "Save expense" : "Save replacement"}
            </Button>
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
            <Field label={"Amount (" + sym() + ")"} testID="expense-payment-amount" value={pAmount()} onChange={({ value }: any) => pAmount.set(value)} />
            <View class="gap-1">
              <Text class={"text-sm font-medium " + look.text.secondary}>Method</Text>
              <Select accessibilityLabel="Method" style={{ height: 44, fontSize: 16 } as any} testID="expense-payment-method" options={paymentMethods} value={pMethod()} onChange={({ value }: any) => pMethod.set(value)} />
            </View>
            <Field label="Reference (optional)" testID="expense-payment-reference" value={pReference()} onChange={({ value }: any) => pReference.set(value)} />
          </View>
          <View class="flex-row flex-wrap items-center gap-2">
            <Button variant="secondary" testID="expense-payment-cancel" accessibilityLabel="Back" onPress={() => mode.set("expense")}>
              Back
            </Button>
            <Button variant="primary" testID="expense-payment-save" accessibilityLabel="Record payment" onPress={submitPayment}>
              Record payment
            </Button>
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
              <Field label="Name" testID="category-name" value={cName()} onChange={({ value }: any) => cName.set(value)} />
              <View class="flex-row">
                <Chip testID="category-active" accessibilityLabel="Toggle category active" selected={cActive()} onPress={() => cActive.set(!cActive())}>
                  {cActive() ? "Active" : "Inactive"}
                </Chip>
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
                      <ListRow testID={"expense-cat-row-" + c().id} accessibilityLabel={"Edit category " + c().name} onPress={() => startCategory(c())}>
                        <View class="min-h-12 flex-1 flex-row items-center justify-between gap-2">
                          <Text class={"text-base " + look.text.primary}>{c().name}</Text>
                          <If when={!c().active}>
                            <Text class={pill}>Inactive</Text>
                          </If>
                        </View>
                      </ListRow>
                    </View>
                  )}
                </Each>
              </View>
              </If>
            </View>
          </Scroll>
          <View class="flex-row flex-wrap items-center gap-2">
            <Button variant="secondary" testID="category-cancel" accessibilityLabel="Back" onPress={() => mode.set("list")}>
              Back
            </Button>
            <Button variant="primary" testID="category-save" accessibilityLabel="Save category" onPress={saveCategory}>
              Save category
            </Button>
          </View>
        </View>
      </If>
    </View>
  );
}
