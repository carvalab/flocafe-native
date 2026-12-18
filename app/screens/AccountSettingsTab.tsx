import { signal, Text, View } from "nsgo";
import { listStaff } from "app/staff";
import { currentUser, currentUserID } from "../ui/session";
import { errorText } from "../ui/ErrorBanner";
import { look } from "../ui/look";

const card = "gap-4 p-5 " + look.card;
const kvRow = "min-h-11 flex-row items-center justify-between gap-3 py-2 " + look.row;

// AccountSettingsTab.tsx shows the signed-in user; its other cards are FloCafe
// cloud account controls, which have no part in the MVP.
export function AccountSettingsTab() {
  const name = signal("");
  const email = signal("");
  const role = signal("");
  const error = signal("");

  try {
    const me = currentUser() || {};
    name.set(me.name || "");
    role.set(me.role || "");
    const row = (listStaff(currentUserID()) as any[]).find((m: any) => m.id === me.id);
    email.set(row ? row.email || "" : "");
  } catch (e: any) {
    error.set(errorText(e));
  }

  return (
    <View testID="account-section" class="max-w-2xl gap-4">
      <View class={card}>
        <Text class={"text-xl font-semibold " + look.text.primary}>Account</Text>
        <If when={error() !== ""}>
          <Text testID="account-error" class={"text-base " + look.text.danger}>{error()}</Text>
        </If>
        <View>
          <View class={kvRow}>
            <Text class={"text-base " + look.text.secondary}>Name</Text>
            <Text testID="account-name" class={"text-base " + look.text.primary}>{name()}</Text>
          </View>
          <View class={look.separator} />
          <View class={kvRow}>
            <Text class={"text-base " + look.text.secondary}>Email</Text>
            <Text testID="account-email" class={"text-base " + look.text.primary}>{email()}</Text>
          </View>
          <View class={look.separator} />
          <View class={kvRow}>
            <Text class={"text-base " + look.text.secondary}>Role</Text>
            <Text testID="account-role" class={"text-base capitalize " + look.text.primary}>{role() || "—"}</Text>
          </View>
        </View>
      </View>
    </View>
  );
}
