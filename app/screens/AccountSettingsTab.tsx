import { signal, Text, View } from "nsgo";
import { listStaff } from "app/staff";
import { currentUser, currentUserID } from "../ui/session";
import { errorText } from "../ui/ErrorBanner";

const card = "gap-3 rounded-2xl border border-zinc-200 p-4 dark:border-zinc-800";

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
    <View testID="account-section" class="gap-4">
      <View class={card}>
        <Text class="text-xl font-semibold text-zinc-900 dark:text-zinc-100">Account</Text>
        <If when={error() !== ""}>
          <Text testID="account-error" class="text-base text-red-600">{error()}</Text>
        </If>
        <View class="gap-1">
          <Text class="text-base text-zinc-500">Name</Text>
          <Text testID="account-name" class="text-base text-zinc-900 dark:text-zinc-100">{name()}</Text>
        </View>
        <View class="gap-1">
          <Text class="text-base text-zinc-500">Email</Text>
          <Text testID="account-email" class="text-base text-zinc-900 dark:text-zinc-100">{email()}</Text>
        </View>
        <View class="gap-1">
          <Text class="text-base text-zinc-500">Role</Text>
          <Text testID="account-role" class="text-base capitalize text-zinc-900 dark:text-zinc-100">{role() || "—"}</Text>
        </View>
      </View>
    </View>
  );
}
