import { Scroll, signal, Text, View } from "nsgo";
import { Select } from "nsgo/ui";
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
import { look } from "../ui/look";
import { Button } from "../ui/Button";
import { Chip } from "../ui/Chip";
import { Field } from "../ui/Field";
import { ListRow } from "../ui/ListRow";
import { PageHeader } from "../ui/PageHeader";

const roleOptions = [
  { value: "owner", label: "Owner" },
  { value: "manager", label: "Manager" },
  { value: "cashier", label: "Cashier" },
  { value: "server", label: "Server" },
  { value: "chef", label: "Chef" },
];

const pill = look.chip.off + " min-h-0 px-2.5 py-0.5 text-xs " + look.text.secondary;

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

  return (
    <View testID="staff-screen" class="flex-1 gap-4">
      <PageHeader testID="staff-title">Staff</PageHeader>
      <If when={status() !== ""}>
        <Text testID="staff-status" class={"text-sm " + look.text.secondary}>{status()}</Text>
      </If>
      <If when={error() !== ""}>
        <ErrorBanner testID="staff-error" text={error()} />
      </If>

      <If when={mode() === "list"}>
        <View class="max-w-3xl flex-1 gap-3">
          <View class="flex-row items-end gap-3">
            <View class="flex-1">
              <Field
                label="Search staff"
                testID="staff-search"
                value={query()}
                placeholder="Search staff"
                onChange={({ value }: any) => query.set(value)}
              />
            </View>
            <If when={canRoles()}>
              <Button variant="secondary" testID="staff-roles" accessibilityLabel="Roles" onPress={openRoles}>
                Roles
              </Button>
            </If>
            <Button variant="primary" testID="staff-new" accessibilityLabel="New staff" onPress={startNew}>
              New staff
            </Button>
          </View>
          <If when={shown().length === 0}>
            <Text testID="staff-empty" class={"text-base " + look.text.secondary}>No staff found.</Text>
          </If>
          <Scroll class="flex-1">
            <If when={shown().length > 0}>
            <View class={"overflow-hidden pb-4 " + look.card}>
              <Each of={shown()} key={(m: any) => m.id}>
                {(m: any, i: any) => (
                  <View>
                    <If when={i() > 0}>
                      <View class={"mx-4 " + look.separator} />
                    </If>
                    <ListRow
                      testID={"staff-row-" + m().id}
                      accessibilityLabel={"Edit " + m().name}
                      onPress={() => startEdit(m())}
                    >
                      <View class="flex-1 gap-1">
                      <View class="flex-row items-center justify-between gap-2">
                        <Text class={"flex-1 text-base font-medium " + look.text.primary}>{m().name}</Text>
                        <Text class={"text-sm " + look.text.secondary}>{roleLabel(m().role)}</Text>
                      </View>
                      <Text class={"text-sm " + look.text.secondary}>{m().email}</Text>
                      <View class="flex-row flex-wrap items-center gap-2 pt-1">
                        <If when={m().hasPIN}>
                          <Text class={pill}>PIN set</Text>
                        </If>
                        <If when={m().active}>
                          <Text class={pill}>Active</Text>
                        </If>
                        <If when={!m().active}>
                          <Text class={pill}>Inactive</Text>
                        </If>
                      </View>
                      </View>
                    </ListRow>
                  </View>
                )}
              </Each>
            </View>
            </If>
          </Scroll>
        </View>
      </If>

      <If when={mode() === "edit"}>
        <View class={"max-w-2xl flex-1 gap-4 p-5 " + look.card}>
          <Text class={"text-xl font-semibold " + look.text.primary}>
            {sID() === "" ? "New staff" : "Edit staff"}
          </Text>
          <Scroll class="flex-1">
            <View class="gap-3 pb-3 pr-1">
              <Field label="Name" testID="staff-name" value={sName()} onChange={({ value }: any) => sName.set(value)} />
              <Field label="Email" testID="staff-email" value={sEmail()} onChange={({ value }: any) => sEmail.set(value)} />
              <Field
                label="PIN (4 to 6 digits)"
                testID="staff-pin"
                value={sPIN()}
                placeholder={sID() === "" ? "PIN for sign in" : sHasPIN() ? "Leave empty to keep PIN" : "Set a PIN"}
                keyboardType="number-pad"
                onChange={({ value }: any) => sPIN.set(value)}
              />
              <If when={sID() === ""}>
                <Field label="Password" testID="staff-password" value={sPassword()} onChange={({ value }: any) => sPassword.set(value)} />
              </If>

              <Button
                variant="link"
                testID="staff-advanced"
                accessibilityLabel="Advanced staff options"
                onPress={() => advanced.set(!advanced())}
              >
                {advanced() ? "Hide advanced" : "Advanced"}
              </Button>

              <If when={advanced()}>
                <View class={"gap-3 p-4 " + look.card}>
                  <View class="gap-1">
                    <Text class={"text-sm font-medium " + look.text.secondary}>Role</Text>
                    <Select
                      style={{ height: 44, fontSize: 16 } as any}
                      accessibilityLabel="Role"
                      testID="staff-role"
                      options={roleOptions}
                      value={sRole()}
                      onChange={({ value }: any) => sRole.set(value)}
                    />
                  </View>
                  <If when={sID() !== ""}>
                    <Field label="New password (optional)" testID="staff-password" value={sPassword()} onChange={({ value }: any) => sPassword.set(value)} />
                  </If>
                </View>
              </If>
            </View>
          </Scroll>
          <View class="flex-row flex-wrap items-center gap-2 pt-2">
            <If when={sID() !== ""}>
              <Button
                variant="secondary"
                testID="staff-toggle-active"
                accessibilityLabel={sActive() ? "Deactivate" : "Reactivate"}
                onPress={toggleActive}
              >
                {sActive() ? "Deactivate" : "Reactivate"}
              </Button>
            </If>
            <If when={sID() !== ""}>
              <Button
                variant="secondary"
                testID="staff-reset-pin"
                accessibilityLabel="Reset PIN"
                onPress={() => {
                  error.set("");
                  resetValue.set("");
                  mode.set("resetPin");
                }}
              >
                Reset PIN
              </Button>
              <Button
                variant="secondary"
                testID="staff-reset-password"
                accessibilityLabel="Reset password"
                onPress={() => {
                  error.set("");
                  resetValue.set("");
                  mode.set("resetPassword");
                }}
              >
                Reset password
              </Button>
              <Button variant="secondary" testID="staff-history" accessibilityLabel="History" onPress={openHistory}>
                History
              </Button>
              <Button
                variant="secondary"
                testID="staff-delete"
                accessibilityLabel={confirmDelete() ? "Confirm delete" : "Delete"}
                onPress={doDelete}
              >
                {confirmDelete() ? "Confirm delete" : "Delete"}
              </Button>
            </If>
            <Button
              variant="secondary"
              testID="staff-cancel"
              accessibilityLabel="Cancel"
              onPress={() => {
                error.set("");
                confirmDelete.set(false);
                mode.set("list");
              }}
            >
              Cancel
            </Button>
            <Button variant="primary" testID="staff-save" accessibilityLabel="Save staff" onPress={submit}>
              Save staff
            </Button>
          </View>
        </View>
      </If>

      <If when={mode() === "resetPin" || mode() === "resetPassword"}>
        <View class={"max-w-md gap-4 p-5 " + look.card}>
          <Text class={"text-xl font-semibold " + look.text.primary}>
            {mode() === "resetPin" ? "Reset PIN" : "Reset password"}
          </Text>
          <Field
            label={mode() === "resetPin" ? "New PIN (4 to 6 digits)" : "New password (at least 4 characters)"}
            testID="staff-reset-value"
            value={resetValue()}
            onChange={({ value }: any) => resetValue.set(value)}
          />
          <View class="flex-row gap-2 pt-2">
            <Button
              variant="secondary"
              testID="staff-reset-cancel"
              accessibilityLabel="Cancel"
              onPress={() => {
                error.set("");
                resetValue.set("");
                mode.set("edit");
              }}
            >
              Cancel
            </Button>
            <Button
              variant="primary"
              testID="staff-reset-save"
              accessibilityLabel={mode() === "resetPin" ? "Set PIN" : "Set password"}
              onPress={saveReset}
            >
              {mode() === "resetPin" ? "Set PIN" : "Set password"}
            </Button>
          </View>
        </View>
      </If>

      <If when={mode() === "history"}>
        <View class={"max-w-2xl flex-1 gap-3 p-5 " + look.card}>
          <Text class={"text-xl font-semibold " + look.text.primary}>Staff history</Text>
          <If when={history().length === 0}>
            <Text testID="staff-history-empty" class={"text-base " + look.text.secondary}>No history yet.</Text>
          </If>
          <Scroll class="flex-1">
            <If when={history().length > 0}>
            <View class={"overflow-hidden pb-3 " + look.card}>
              <Each of={history()} key={(e: any) => e.at + e.action}>
                {(e: any, i: any) => (
                  <View>
                    <If when={i() > 0}>
                      <View class={"mx-4 " + look.separator} />
                    </If>
                    <View class="gap-1 px-4 py-3">
                      <Text class={"text-base font-medium " + look.text.primary}>{e.action}</Text>
                      <Text class={"text-sm " + look.text.secondary}>{e.at + " · " + e.actor}</Text>
                      <If when={!!e.details}>
                        <Text class={"text-sm " + look.text.secondary}>{e.details}</Text>
                      </If>
                    </View>
                  </View>
                )}
              </Each>
            </View>
            </If>
          </Scroll>
          <Button variant="secondary" testID="staff-history-back" accessibilityLabel="Back" onPress={() => mode.set("edit")}>
            Back
          </Button>
        </View>
      </If>

      <If when={mode() === "roles"}>
        <View testID="staff-roles-view" class="max-w-3xl flex-1 gap-3">
          <View class="flex-row flex-wrap items-center gap-2">
            <Button variant="secondary" testID="staff-roles-back" accessibilityLabel="Back" onPress={() => mode.set("list")}>
              Back
            </Button>
            <Chip
              testID="staff-matrix-role"
              accessibilityLabel="Role defaults"
              selected={mMode() === "role"}
              onPress={() => {
                mMode.set("role");
                loadMatrix();
              }}
            >
              Role defaults
            </Chip>
            <Chip
              testID="staff-matrix-user"
              accessibilityLabel="Staff exceptions"
              selected={mMode() === "user"}
              onPress={() => {
                mMode.set("user");
                if (mUser() === "" && members().length > 0) mUser.set(members()[0].id);
                loadMatrix();
              }}
            >
              Staff exceptions
            </Chip>
            <If when={mStatus() !== ""}>
              <Text testID="staff-roles-status" class={"text-sm " + look.text.secondary}>{mStatus()}</Text>
            </If>
            <Button variant="primary" testID="staff-roles-save" accessibilityLabel="Save changes" onPress={saveMatrix}>
              Save changes
            </Button>
          </View>
          <If when={mMode() === "role"}>
            <Select
              style={{ height: 44, fontSize: 16 } as any}
              accessibilityLabel="Role"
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
              style={{ height: 44, fontSize: 16 } as any}
              accessibilityLabel="Staff member"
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
            <If when={(matrix() ? matrix().permissions : []).length > 0}>
            <View class={"overflow-hidden pb-4 " + look.card}>
              <Each of={matrix() ? matrix().permissions : []} key={(p: any) => p.permissionId}>
                {(p: any, i: any) => (
                  <View>
                    <If when={i() > 0}>
                      <View class={"mx-4 " + look.separator} />
                    </If>
                    <View class="flex-row items-center justify-between gap-3 px-4 py-3">
                      <View class="flex-1">
                        <Text class={"text-base " + look.text.primary}>{p().permissionId}</Text>
                        <Text class={"text-xs " + look.text.secondary}>
                          {p().area + " · " + (p().allowed ? "Allowed" : "Denied") + " · " + p().source}
                        </Text>
                      </View>
                      <Select
                        style={{ height: 40, fontSize: 14 } as any}
                        accessibilityLabel={"Override for " + p().permissionId}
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
                  </View>
                )}
              </Each>
            </View>
            </If>
          </Scroll>
        </View>
      </If>
    </View>
  );
}
