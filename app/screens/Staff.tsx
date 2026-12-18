import { Scroll, signal, Text, View } from "nsgo";
import { Input } from "nsgo/base";
import { Button, Select } from "nsgo/ui";
import {
  getStaffHistory,
  listStaff,
  removeStaff,
  resetStaffPassword,
  resetStaffPin,
  saveStaff,
  setStaffActive,
} from "app/staff";
import { allowed, getRoleMatrix, getUserMatrix, setRoleOverrides, setUserOverrides } from "app/perm";
import { currentUserID } from "../ui/session";
import { ErrorBanner, errorText } from "../ui/ErrorBanner";

const roleOptions = [
  { value: "owner", label: "Owner" },
  { value: "manager", label: "Manager" },
  { value: "cashier", label: "Cashier" },
  { value: "server", label: "Server" },
  { value: "chef", label: "Chef" },
];

const chip = "rounded-full bg-zinc-100 px-3 py-1 text-sm text-zinc-600 dark:bg-zinc-800 dark:text-zinc-300";

function roleLabel(role: string) {
  const found = roleOptions.find((r) => r.value === role);
  return found ? found.label : role;
}

export function Staff() {
  const members = signal<any[]>([]);
  const query = signal("");
  const mode = signal<"list" | "edit" | "resetPin" | "resetPassword" | "history" | "roles">("list");
  const error = signal("");
  const status = signal("");
  const advanced = signal(false);
  const resetValue = signal("");
  const history = signal<any[]>([]);
  const confirmDelete = signal(false);
  const matrix = signal<any>(null);
  const mMode = signal<"role" | "user">("role");
  const mRole = signal("manager");
  const mUser = signal("");
  const overrideMap = signal<Record<string, string>>({});
  const mStatus = signal("");

  const canRoles = () => {
    try {
      return Boolean(allowed(currentUserID(), "authorization.manage"));
    } catch {
      return false;
    }
  };

  const loadMatrix = () => {
    try {
      mStatus.set("");
      const m: any =
        mMode() === "role"
          ? getRoleMatrix(currentUserID(), mRole())
          : getUserMatrix(currentUserID(), mUser());
      matrix.set(m);
      const map: Record<string, string> = {};
      for (const o of m.overrides || []) map[o.permissionId] = o.effect;
      overrideMap.set(map);
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  const openRoles = () => {
    error.set("");
    status.set("");
    mode.set("roles");
    if (mMode() === "user" && mUser() === "" && members().length > 0) {
      mUser.set(members()[0].id);
    }
    loadMatrix();
  };

  const setOverride = (id: string, effect: string) => {
    const next: Record<string, string> = { ...overrideMap() };
    if (effect === "") delete next[id];
    else next[id] = effect;
    overrideMap.set(next);
  };

  const saveMatrix = () => {
    try {
      error.set("");
      mStatus.set("");
      const list = Object.keys(overrideMap()).map((id) => ({
        permissionId: id,
        effect: overrideMap()[id],
      }));
      const m: any =
        mMode() === "role"
          ? setRoleOverrides(currentUserID(), mRole(), list)
          : setUserOverrides(currentUserID(), mUser(), list);
      matrix.set(m);
      const map: Record<string, string> = {};
      for (const o of m.overrides || []) map[o.permissionId] = o.effect;
      overrideMap.set(map);
      status.set("Saved");
      mStatus.set("Saved");
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  const saveReset = () => {
    try {
      error.set("");
      status.set("");
      if (mode() === "resetPin") {
        resetStaffPin(currentUserID(), sID(), resetValue());
        status.set("PIN reset");
      } else {
        resetStaffPassword(currentUserID(), sID(), resetValue());
        status.set("Password reset");
      }
      resetValue.set("");
      load();
      mode.set("list");
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  const openHistory = () => {
    try {
      error.set("");
      status.set("");
      history.set(getStaffHistory(currentUserID(), sID()) || []);
      mode.set("history");
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  const doDelete = () => {
    if (!confirmDelete()) {
      confirmDelete.set(true);
      return;
    }
    try {
      error.set("");
      status.set("");
      removeStaff(currentUserID(), sID());
      confirmDelete.set(false);
      load();
      mode.set("list");
      status.set("Deleted");
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  const sID = signal("");
  const sName = signal("");
  const sEmail = signal("");
  const sPIN = signal("");
  const sPassword = signal("");
  const sRole = signal("server");
  const sActive = signal(true);
  const sHasPIN = signal(false);

  const load = () => {
    try {
      members.set(listStaff(currentUserID()));
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  try {
    load();
  } catch (e: any) {
    error.set(errorText(e));
  }

  const shown = () => {
    const q = query().trim().toLowerCase();
    if (q === "") return members();
    return members().filter(
      (m: any) =>
        m.name.toLowerCase().includes(q) ||
        m.email.toLowerCase().includes(q) ||
        m.role.toLowerCase().includes(q),
    );
  };

  const startNew = () => {
    error.set("");
    status.set("");
    sID.set("");
    sName.set("");
    sEmail.set("");
    sPIN.set("");
    sPassword.set("");
    sRole.set("server");
    sActive.set(true);
    sHasPIN.set(false);
    advanced.set(false);
    confirmDelete.set(false);
    mode.set("edit");
  };

  const startEdit = (m: any) => {
    error.set("");
    status.set("");
    sID.set(m.id);
    sName.set(m.name || "");
    sEmail.set(m.email || "");
    sPIN.set("");
    sPassword.set("");
    sRole.set(m.role || "server");
    sActive.set(Boolean(m.active));
    sHasPIN.set(Boolean(m.hasPIN));
    advanced.set(false);
    confirmDelete.set(false);
    mode.set("edit");
  };

  const submit = () => {
    try {
      error.set("");
      status.set("");
      if (sID() === "" && sPassword().trim().length < 4) {
        throw new Error("Password must be at least 4 characters long.");
      }
      saveStaff(currentUserID(), {
        id: sID(),
        name: sName(),
        email: sEmail(),
        password: sPassword(),
        role: sRole(),
        pin: sPIN(),
      });
      load();
      mode.set("list");
      status.set("Saved");
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  const toggleActive = () => {
    try {
      error.set("");
      status.set("");
      setStaffActive(currentUserID(), sID(), !sActive());
      load();
      sActive.set(!sActive());
      status.set(sActive() ? "Reactivated" : "Deactivated");
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  const field = "rounded-lg bg-zinc-100 px-3 py-3 text-base dark:bg-zinc-800";

  return (
    <View testID="staff-screen" class="flex-1 gap-4">
      <If when={status() !== ""}>
        <Text testID="staff-status" class="text-base text-zinc-500">{status()}</Text>
      </If>
      <If when={error() !== ""}>
        <ErrorBanner testID="staff-error" text={error()} />
      </If>

      <If when={mode() === "list"}>
        <View class="max-w-3xl gap-3">
          <View class="flex-row items-center gap-3">
            <View class="flex-1">
              <Input
                class={field}
                testID="staff-search"
                value={query()}
                placeholder="Search staff"
                onChange={({ value }: any) => query.set(value)}
              />
            </View>
            <If when={canRoles()}>
              <Button
                testID="staff-roles"
                text="Roles"
                variant="secondary"
                style={{ height: 48 }}
                textStyle={{ fontSize: 16 } as any}
                onPress={openRoles}
              />
            </If>
            <Button
              testID="staff-new"
              text="New staff"
              variant="primary"
              style={{ height: 48 }}
              textStyle={{ fontSize: 16 } as any}
              onPress={startNew}
            />
          </View>
          <If when={shown().length === 0}>
            <Text testID="staff-empty" class="text-base text-zinc-500">No staff found.</Text>
          </If>
          <Scroll class="flex-1">
            <View class="gap-2 pb-4 pr-1">
              <Each of={shown()} key={(m: any) => m.id}>
                {(m: any) => (
                  <View
                    role="button"
                    testID={"staff-row-" + m().id}
                    accessibilityLabel={"Edit " + m().name}
                    onPress={() => startEdit(m())}
                    class="min-h-16 gap-1 rounded-xl border border-zinc-200 px-4 py-3 active:bg-zinc-100 dark:border-zinc-800 dark:active:bg-zinc-900"
                  >
                    <View class="flex-row items-center justify-between gap-2">
                      <Text class="flex-1 text-lg text-zinc-900 dark:text-zinc-100">{m().name}</Text>
                      <Text class="text-base text-zinc-500">{roleLabel(m().role)}</Text>
                    </View>
                    <Text class="text-sm text-zinc-500">{m().email}</Text>
                    <View class="flex-row flex-wrap items-center gap-2">
                      <If when={m().hasPIN}>
                        <Text class={chip}>PIN set</Text>
                      </If>
                      <If when={m().active}>
                        <Text class={chip}>Active</Text>
                      </If>
                      <If when={!m().active}>
                        <Text class={chip}>Inactive</Text>
                      </If>
                    </View>
                  </View>
                )}
              </Each>
            </View>
          </Scroll>
        </View>
      </If>

      <If when={mode() === "edit"}>
        <View class="max-w-2xl flex-1 gap-4 rounded-2xl border border-zinc-200 p-5 dark:border-zinc-800">
          <Text class="text-xl font-semibold text-zinc-900 dark:text-zinc-100">
            {sID() === "" ? "New staff" : "Edit staff"}
          </Text>
          <Scroll class="flex-1">
            <View class="gap-3 pb-3 pr-1">
              <View class="gap-1">
                <Text class="text-base text-zinc-500">Name</Text>
                <Input class={field} testID="staff-name" value={sName()} onChange={({ value }: any) => sName.set(value)} />
              </View>
              <View class="gap-1">
                <Text class="text-base text-zinc-500">Email</Text>
                <Input class={field} testID="staff-email" value={sEmail()} onChange={({ value }: any) => sEmail.set(value)} />
              </View>
              <View class="gap-1">
                <Text class="text-base text-zinc-500">PIN (4 to 6 digits)</Text>
                <Input
                  class={field}
                  testID="staff-pin"
                  value={sPIN()}
                  placeholder={sID() === "" ? "PIN for sign in" : sHasPIN() ? "Leave empty to keep PIN" : "Set a PIN"}
                  keyboardType="number-pad"
                  onChange={({ value }: any) => sPIN.set(value)}
                />
              </View>
              <If when={sID() === ""}>
                <View class="gap-1">
                  <Text class="text-base text-zinc-500">Password</Text>
                  <Input class={field} testID="staff-password" value={sPassword()} onChange={({ value }: any) => sPassword.set(value)} />
                </View>
              </If>

              <View
                role="button"
                testID="staff-advanced"
                accessibilityLabel="Advanced staff options"
                onPress={() => advanced.set(!advanced())}
                class="min-h-11 justify-center self-start rounded-lg px-2 py-3 active:opacity-60"
              >
                <Text class="text-base font-medium text-zinc-600 dark:text-zinc-300">
                  {advanced() ? "Hide advanced" : "Advanced"}
                </Text>
              </View>

              <If when={advanced()}>
                <View class="gap-3 rounded-xl bg-zinc-50 p-3 dark:bg-zinc-900">
                  <View class="gap-1">
                    <Text class="text-base text-zinc-500">Role</Text>
                    <Select
                      style={{ height: 48, fontSize: 16 } as any}
                      testID="staff-role"
                      options={roleOptions}
                      value={sRole()}
                      onChange={({ value }: any) => sRole.set(value)}
                    />
                  </View>
                  <If when={sID() !== ""}>
                    <View class="gap-1">
                      <Text class="text-base text-zinc-500">New password (optional)</Text>
                      <Input class={field} testID="staff-password" value={sPassword()} onChange={({ value }: any) => sPassword.set(value)} />
                    </View>
                  </If>
                </View>
              </If>
            </View>
          </Scroll>
          <View class="flex-row flex-wrap items-center gap-2 pt-2">
            <If when={sID() !== ""}>
              <Button
                testID="staff-toggle-active"
                text={sActive() ? "Deactivate" : "Reactivate"}
                variant="secondary"
                style={{ height: 48 }}
                textStyle={{ fontSize: 16 } as any}
                onPress={toggleActive}
              />
            </If>
            <If when={sID() !== ""}>
              <Button
                testID="staff-reset-pin"
                text="Reset PIN"
                variant="secondary"
                style={{ height: 44 }}
                textStyle={{ fontSize: 15 } as any}
                onPress={() => {
                  error.set("");
                  resetValue.set("");
                  mode.set("resetPin");
                }}
              />
              <Button
                testID="staff-reset-password"
                text="Reset password"
                variant="secondary"
                style={{ height: 44 }}
                textStyle={{ fontSize: 15 } as any}
                onPress={() => {
                  error.set("");
                  resetValue.set("");
                  mode.set("resetPassword");
                }}
              />
              <Button
                testID="staff-history"
                text="History"
                variant="secondary"
                style={{ height: 44 }}
                textStyle={{ fontSize: 15 } as any}
                onPress={openHistory}
              />
              <Button
                testID="staff-delete"
                text={confirmDelete() ? "Confirm delete" : "Delete"}
                variant="secondary"
                style={{ height: 44 }}
                textStyle={{ fontSize: 15 } as any}
                onPress={doDelete}
              />
            </If>
            <Button
              testID="staff-cancel"
              text="Cancel"
              variant="secondary"
              style={{ height: 48 }}
              textStyle={{ fontSize: 16 } as any}
              onPress={() => {
                error.set("");
                confirmDelete.set(false);
                mode.set("list");
              }}
            />
            <Button
              testID="staff-save"
              text="Save staff"
              variant="primary"
              style={{ height: 48 }}
              textStyle={{ fontSize: 16 } as any}
              onPress={submit}
            />
          </View>
        </View>
      </If>

      <If when={mode() === "resetPin" || mode() === "resetPassword"}>
        <View class="max-w-md gap-4 rounded-2xl border border-zinc-200 p-5 dark:border-zinc-800">
          <Text class="text-xl font-semibold text-zinc-900 dark:text-zinc-100">
            {mode() === "resetPin" ? "Reset PIN" : "Reset password"}
          </Text>
          <Text class="text-base text-zinc-500">
            {mode() === "resetPin" ? "New PIN (4 to 6 digits)" : "New password (at least 4 characters)"}
          </Text>
          <Input
            class={field}
            testID="staff-reset-value"
            value={resetValue()}
            onChange={({ value }: any) => resetValue.set(value)}
          />
          <View class="flex-row gap-2 pt-2">
            <Button
              testID="staff-reset-cancel"
              text="Cancel"
              variant="secondary"
              style={{ height: 48 }}
              textStyle={{ fontSize: 16 } as any}
              onPress={() => {
                error.set("");
                resetValue.set("");
                mode.set("edit");
              }}
            />
            <Button
              testID="staff-reset-save"
              text={mode() === "resetPin" ? "Set PIN" : "Set password"}
              variant="primary"
              style={{ height: 48 }}
              textStyle={{ fontSize: 16 } as any}
              onPress={saveReset}
            />
          </View>
        </View>
      </If>

      <If when={mode() === "history"}>
        <View class="max-w-2xl flex-1 gap-3 rounded-2xl border border-zinc-200 p-5 dark:border-zinc-800">
          <Text class="text-xl font-semibold text-zinc-900 dark:text-zinc-100">Staff history</Text>
          <If when={history().length === 0}>
            <Text testID="staff-history-empty" class="text-base text-zinc-500">No history yet.</Text>
          </If>
          <Scroll class="flex-1">
            <View class="gap-2 pb-3 pr-1">
              <Each of={history()} key={(e: any) => e.at + e.action}>
                {(e: any) => (
                  <View class="gap-1 rounded-xl border border-zinc-200 px-3 py-2 dark:border-zinc-800">
                    <Text class="text-base text-zinc-900 dark:text-zinc-100">{e.action}</Text>
                    <Text class="text-sm text-zinc-500">{e.at + " · " + e.actor}</Text>
                    <If when={!!e.details}>
                      <Text class="text-sm text-zinc-500">{e.details}</Text>
                    </If>
                  </View>
                )}
              </Each>
            </View>
          </Scroll>
          <Button
            testID="staff-history-back"
            text="Back"
            variant="secondary"
            style={{ height: 48 }}
            textStyle={{ fontSize: 16 } as any}
            onPress={() => mode.set("edit")}
          />
        </View>
      </If>

      <If when={mode() === "roles"}>
        <View testID="staff-roles-view" class="max-w-3xl flex-1 gap-3">
          <View class="flex-row flex-wrap items-center gap-2">
            <Button
              testID="staff-roles-back"
              text="Back"
              variant="secondary"
              style={{ height: 44 }}
              textStyle={{ fontSize: 15 } as any}
              onPress={() => mode.set("list")}
            />
            <Button
              testID="staff-matrix-role"
              text="Role defaults"
              variant={mMode() === "role" ? "primary" : "secondary"}
              style={{ height: 44 }}
              textStyle={{ fontSize: 15 } as any}
              onPress={() => {
                mMode.set("role");
                loadMatrix();
              }}
            />
            <Button
              testID="staff-matrix-user"
              text="Staff exceptions"
              variant={mMode() === "user" ? "primary" : "secondary"}
              style={{ height: 44 }}
              textStyle={{ fontSize: 15 } as any}
              onPress={() => {
                mMode.set("user");
                if (mUser() === "" && members().length > 0) mUser.set(members()[0].id);
                loadMatrix();
              }}
            />
            <If when={mStatus() !== ""}>
              <Text testID="staff-roles-status" class="text-base text-zinc-500">{mStatus()}</Text>
            </If>
            <Button
              testID="staff-roles-save"
              text="Save changes"
              variant="primary"
              style={{ height: 44 }}
              textStyle={{ fontSize: 15 } as any}
              onPress={saveMatrix}
            />
          </View>
          <If when={mMode() === "role"}>
            <Select
              style={{ height: 48, fontSize: 16 } as any}
              testID="staff-matrix-role-select"
              options={roleOptions}
              value={mRole()}
              onChange={({ value }: any) => {
                mRole.set(value);
                loadMatrix();
              }}
            />
          </If>
          <If when={mMode() === "user"}>
            <Select
              style={{ height: 48, fontSize: 16 } as any}
              testID="staff-matrix-user-select"
              options={members().map((m: any) => ({ value: m.id, label: m.name + " · " + roleLabel(m.role) }))}
              value={mUser()}
              onChange={({ value }: any) => {
                mUser.set(value);
                loadMatrix();
              }}
            />
          </If>
          <Scroll class="flex-1">
            <View class="gap-2 pb-4 pr-1">
              <Each of={matrix() ? matrix().permissions : []} key={(p: any) => p.permissionId}>
                {(p: any) => (
                  <View class="flex-row items-center justify-between gap-2 rounded-lg border border-zinc-200 px-3 py-2 dark:border-zinc-800">
                    <View class="flex-1">
                      <Text class="text-base text-zinc-900 dark:text-zinc-100">{p().permissionId}</Text>
                      <Text class="text-xs text-zinc-500">
                        {p().area + " · " + (p().allowed ? "Allowed" : "Denied") + " · " + p().source}
                      </Text>
                    </View>
                    <Select
                      style={{ height: 40, fontSize: 14 } as any}
                      testID={"perm-" + p().permissionId}
                      options={[
                        { value: "", label: "Default" },
                        { value: "allow", label: "Allow" },
                        { value: "deny", label: "Deny" },
                      ]}
                      value={overrideMap()[p().permissionId] || ""}
                      onChange={({ value }: any) => setOverride(p().permissionId, value)}
                    />
                  </View>
                )}
              </Each>
            </View>
          </Scroll>
        </View>
      </If>
    </View>
  );
}
