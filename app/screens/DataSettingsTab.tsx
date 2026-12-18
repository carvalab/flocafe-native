import { signal, Text, View } from "nsgo";
import { Input } from "nsgo/base";
import { Button, Select } from "nsgo/ui";
import {
  connectCloud,
  createBackup,
  createLocalBackup,
  deleteBackup,
  disconnectCloud,
  exportDatabase,
  getBackups,
  getCloudBackup,
  getLocalBackup,
  importDatabase,
  initializeDatabase,
  listCloudBackups,
  masterPinStatus,
  restoreBackup,
  restoreCloudBackup,
  runHealthCheck,
  backupCloudNow,
  listTables,
  setLocalBackup,
  setMasterPin,
  updateCloudPrefs,
} from "app/data";
import { currentUserID } from "../ui/session";
import { ErrorBanner, errorText } from "../ui/ErrorBanner";

const card = "gap-3 rounded-2xl border border-zinc-200 p-4 dark:border-zinc-800";
const field = "rounded-lg bg-zinc-100 px-3 py-3 text-base dark:bg-zinc-800";
const row = "flex-row items-center justify-between gap-3 border-t border-zinc-200 pt-3 dark:border-zinc-800";
const link = "min-h-11 justify-center rounded-lg px-3 py-3 active:bg-zinc-100 dark:active:bg-zinc-800";
const freqOptions = [
  { value: "daily", label: "Daily" },
  { value: "weekly", label: "Weekly" },
];

function formatSize(bytes: number): string {
  if (!Number.isFinite(bytes) || bytes < 0) return "";
  if (bytes < 1024) return bytes + " B";
  if (bytes < 1024 * 1024) return (bytes / 1024).toFixed(1) + " KB";
  return (bytes / (1024 * 1024)).toFixed(1) + " MB";
}

export function DataSettingsTab() {
  const error = signal("");
  const status = signal("");
  const pin = signal<any>({ available: false, isSet: false });
  const local = signal<any>({ enabled: true, directory: "", retention: 5, lastBackupAt: null });
  const backups = signal<any[]>([]);
  const cloud = signal<any>({ providers: {} });
  const remote = signal<any[]>([]);
  const advanced = signal(false);
  const tables = signal<any[] | null>(null);
  const health = signal<any>(null);
  const exportPath = signal("");

  const pinOpen = signal(false);
  const pinCurrent = signal("");
  const pinNew = signal("");
  const pinConfirm = signal("");
  const promptAction = signal("");
  const promptTarget = signal("");
  const promptPin = signal("");

  const restorePath = signal("");
  const restorePhrase = signal("");
  const importPath = signal("");
  const importOverwrite = signal(false);
  const initOpen = signal(false);
  const initPhrase = signal("");
  const initPin = signal("");
  const cloudWarn = signal("");
  const cloudPhrase = signal("");
  const cloudRestoreID = signal("");
  const frequency = signal("daily");
  const retention = signal(7);
  const dropboxAck = signal(false);

  const load = () => {
    try {
      pin.set(masterPinStatus(currentUserID()));
      local.set(getLocalBackup(currentUserID()));
      backups.set(getBackups(currentUserID()).backups || []);
      const c: any = getCloudBackup(currentUserID());
      cloud.set(c);
      const drive = c.providers?.google_drive;
      if (drive) {
        frequency.set(drive.frequency || "daily");
        retention.set(drive.retentionCount || 7);
      }
      if (drive?.connected) {
        remote.set(listCloudBackups(currentUserID(), "google_drive") || []);
      } else {
        remote.set([]);
      }
    } catch (e: any) {
      error.set(errorText(e));
    }
  };
  load();

  const run = (act: () => any, note: string, after?: () => void) => {
    try {
      error.set("");
      status.set("");
      act();
      if (after) after();
      load();
      if (note) status.set(note);
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  const savePin = () => {
    try {
      error.set("");
      status.set("");
      setMasterPin(currentUserID(), pinCurrent(), pinNew(), pinConfirm());
      pinNew.set("");
      pinConfirm.set("");
      pinCurrent.set("");
      load();
      status.set("Master PIN saved");
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  const openPrompt = (action: string, target: string) => {
    promptPin.set("");
    promptTarget.set(target);
    promptAction.set(action);
  };

  const confirmPrompt = () => {
    const action = promptAction();
    const target = promptTarget();
    const p = promptPin();
    try {
      error.set("");
      status.set("");
      if (action === "create") {
        const r = createBackup(currentUserID(), p);
        status.set("Backup created: " + r.filename);
      } else if (action === "delete") {
        deleteBackup(currentUserID(), target, p);
        status.set("Backup deleted");
      } else if (action === "restore") {
        const r = restoreBackup(currentUserID(), target, "RESTORE BACKUP");
        if (!r.success) {
          error.set(r.error || "Restore failed");
          return;
        }
        status.set("Backup restored");
      } else if (action === "import" || action === "import-overwrite") {
        const r = importDatabase(currentUserID(), importPath(), action === "import-overwrite", p);
        if (!r.success) {
          error.set("Import failed");
          return;
        }
        status.set("Database imported");
      }
      promptAction.set("");
      load();
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  const cloudAction = (provider: string, action: string, acknowledged: boolean) => {
    try {
      error.set("");
      status.set("");
      if (action === "connect") {
        connectCloud(currentUserID(), provider, acknowledged);
        status.set(provider === "dropbox" ? "Dropbox connected" : "Google Drive connected");
      } else if (action === "disconnect") {
        disconnectCloud(currentUserID(), provider);
        status.set(provider === "dropbox" ? "Dropbox disconnected" : "Google Drive disconnected");
      } else if (action === "backup") {
        backupCloudNow(currentUserID(), provider, acknowledged);
        status.set("Backup sent to " + (provider === "dropbox" ? "Dropbox" : "Google Drive"));
      }
      cloudWarn.set("");
      load();
    } catch (e: any) {
      const msg = errorText(e);
      if (msg.includes("warning_acknowledgement_required")) {
        cloudWarn.set(provider + ":" + action);
        error.set("");
      } else {
        error.set(msg);
      }
    }
  };

  const confirmCloudRestore = () => {
    try {
      error.set("");
      status.set("");
      const r = restoreCloudBackup(
        currentUserID(),
        "google_drive",
        cloudRestoreID(),
        cloudPhrase(),
      );
      if (!r.success) {
        error.set(r.error || "Restore failed");
        return;
      }
      cloudRestoreID.set("");
      cloudPhrase.set("");
      status.set("Cloud backup restored");
      load();
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  const drive = () => cloud().providers?.google_drive || {};
  const dropbox = () => cloud().providers?.dropbox || {};

  return (
    <View testID="data-section" class="gap-4">
      <If when={error() !== ""}>
        <ErrorBanner testID="data-error" text={error()} />
      </If>
      <If when={status() !== ""}>
        <Text testID="data-status" class="text-base text-zinc-500">{status()}</Text>
      </If>

      <View class={card}>
        <View class="flex-row items-center justify-between gap-3">
          <View class="flex-1 gap-1">
            <Text class="text-xl font-semibold text-zinc-900 dark:text-zinc-100">Data</Text>
            <Text class="text-base text-zinc-500">
              Keep backups in {local().directory || "Documents/FloCafe/Backups"} (last {local().retention} kept).
            </Text>
          </View>
          <View
            role="button"
            testID="data-local-toggle"
            accessibilityLabel="Automatic local backups"
            onPress={() => run(() => setLocalBackup(currentUserID(), !local().enabled), "Saved")}
            class={link}
          >
            <Text testID="data-local-toggle-state" class="text-base font-medium text-zinc-600 dark:text-zinc-300">
              {local().enabled ? "On" : "Off"}
            </Text>
          </View>
        </View>
        <Text testID="data-local-last" class="text-sm text-zinc-500">
          {local().lastBackupAt ? "Last local backup: " + local().lastBackupAt : "No local backups yet."}
        </Text>
        <Button
          testID="data-local-backup-now"
          text="Back up now"
          variant="secondary"
          style={{ height: 44 }}
          textStyle={{ fontSize: 15 } as any}
          onPress={() => run(() => createLocalBackup(currentUserID()), "Local backup created")}
        />
      </View>

      <View class={card}>
        <Text class="text-xl font-semibold text-zinc-900 dark:text-zinc-100">Backup</Text>
        <View class="flex-row flex-wrap gap-2">
          <Button
            testID="data-create-backup"
            text="Create backup"
            variant="secondary"
            style={{ height: 44 }}
            textStyle={{ fontSize: 15 } as any}
            onPress={() => openPrompt("create", "")}
          />
          <Button
            testID="data-export"
            text="Export to JSON"
            variant="secondary"
            style={{ height: 44 }}
            textStyle={{ fontSize: 15 } as any}
            onPress={() =>
              run(
                () => {
                  const r = exportDatabase(currentUserID());
                  exportPath.set(r.path || "");
                },
                "Database exported",
              )
            }
          />
        </View>
        <If when={exportPath() !== ""}>
          <Text testID="data-export-path" class="text-sm text-zinc-500">{exportPath()}</Text>
        </If>
        <If when={promptAction() !== ""}>
          <View class="gap-2 rounded-xl bg-zinc-50 p-3 dark:bg-zinc-900">
            <Text testID="data-prompt-title" class="text-base font-medium text-zinc-900 dark:text-zinc-100">
              {promptAction() === "create"
                ? "Enter Master PIN to create a backup"
                : promptAction() === "delete"
                  ? "Enter Master PIN to delete this backup"
                  : promptAction() === "restore"
                    ? "Enter Master PIN to restore this backup"
                    : "Enter Master PIN to import this export"}
            </Text>
            <Input
              class={field}
              testID="data-prompt-pin"
              value={promptPin()}
              onChange={({ value }: any) => promptPin.set(value)}
            />
            <View class="flex-row justify-end gap-2">
              <Button
                testID="data-prompt-cancel"
                text="Cancel"
                variant="secondary"
                style={{ height: 44 }}
                textStyle={{ fontSize: 15 } as any}
                onPress={() => promptAction.set("")}
              />
              <Button
                testID="data-prompt-confirm"
                text="Confirm"
                variant="primary"
                style={{ height: 44 }}
                textStyle={{ fontSize: 15 } as any}
                onPress={confirmPrompt}
              />
            </View>
          </View>
        </If>

        <Text class="text-base font-medium text-zinc-900 dark:text-zinc-100">Backup history</Text>
        <If when={backups().length === 0}>
          <Text testID="data-backups-empty" class="text-base text-zinc-500">No backups yet.</Text>
        </If>
        {backups().map((b: any, i: number) => (
          <View testID={"data-backup-row-" + i} class={row}>
            <View class="flex-1 gap-1">
              <Text class="text-base text-zinc-900 dark:text-zinc-100">{b.fileName}</Text>
              <Text class="text-sm text-zinc-500">
                {formatSize(b.sizeBytes)}
                {b.schemaVersion != null ? " · Schema v" + b.schemaVersion : ""}
                {b.kind === "auto" ? " · Automatic" : ""}
              </Text>
            </View>
            <View
              role="button"
              testID={"data-restore-" + i}
              accessibilityLabel="Restore backup"
              onPress={() => openPrompt("restore", b.path)}
              class={link}
            >
              <Text class="text-base text-zinc-700 dark:text-zinc-200">Restore</Text>
            </View>
            <View
              role="button"
              testID={"data-delete-" + i}
              accessibilityLabel="Delete backup"
              onPress={() => openPrompt("delete", b.fileName)}
              class={link}
            >
              <Text class="text-base text-red-600">Delete</Text>
            </View>
          </View>
        ))}
      </View>

      <View class={card}>
        <Text class="text-xl font-semibold text-zinc-900 dark:text-zinc-100">Cloud backup</Text>
        <Text class="text-sm text-zinc-500">
          Backups are not encrypted before upload. Safety copies stay on this computer.
        </Text>
        <View class={row}>
          <View class="flex-1 gap-1">
            <Text class="text-base text-zinc-900 dark:text-zinc-100">Google Drive</Text>
            <Text testID="data-cloud-drive-state" class="text-sm text-zinc-500">
              {!drive().configured
                ? "Not configured"
                : drive().connected
                  ? drive().accountEmail || "Connected"
                  : "Disconnected"}
            </Text>
          </View>
          <If when={drive().configured && !drive().connected}>
            <View
              role="button"
              testID="data-cloud-drive-connect"
              onPress={() => cloudAction("google_drive", "connect", false)}
              class={link}
            >
              <Text class="text-base text-blue-600">Connect</Text>
            </View>
          </If>
          <If when={drive().connected}>
            <View
              role="button"
              testID="data-cloud-drive-backup"
              onPress={() => cloudAction("google_drive", "backup", false)}
              class={link}
            >
              <Text class="text-base text-blue-600">Back up now</Text>
            </View>
            <View
              role="button"
              testID="data-cloud-drive-disconnect"
              onPress={() => cloudAction("google_drive", "disconnect", false)}
              class={link}
            >
              <Text class="text-base text-zinc-600">Disconnect</Text>
            </View>
          </If>
        </View>
        <View class={row}>
          <View class="flex-1 gap-1">
            <Text class="text-base text-zinc-900 dark:text-zinc-100">Dropbox</Text>
            <Text testID="data-cloud-dropbox-state" class="text-sm text-zinc-500">
              {!dropbox().configured
                ? "Not configured"
                : dropbox().connected
                  ? dropbox().accountEmail || "Connected"
                  : "Disconnected"}
            </Text>
          </View>
          <If when={dropbox().configured && !dropbox().connected}>
            <View
              role="button"
              testID="data-cloud-dropbox-connect"
              onPress={() => cloudAction("dropbox", "connect", dropboxAck())}
              class={link}
            >
              <Text class="text-base text-blue-600">Connect</Text>
            </View>
          </If>
          <If when={dropbox().connected}>
            <View
              role="button"
              testID="data-cloud-dropbox-backup"
              onPress={() => cloudAction("dropbox", "backup", dropboxAck())}
              class={link}
            >
              <Text class="text-base text-blue-600">Back up now</Text>
            </View>
            <View
              role="button"
              testID="data-cloud-dropbox-disconnect"
              onPress={() => cloudAction("dropbox", "disconnect", dropboxAck())}
              class={link}
            >
              <Text class="text-base text-zinc-600">Disconnect</Text>
            </View>
          </If>
        </View>
        <If when={cloudWarn() !== ""}>
          <View class="gap-2 rounded-xl bg-amber-50 p-3 dark:bg-amber-950">
            <Text testID="data-cloud-warning" class="text-sm text-amber-800 dark:text-amber-300">
              Cloud backups are not encrypted before upload. Continue only if you accept this risk.
            </Text>
            <Button
              testID="data-cloud-warning-ack"
              text="Acknowledge and continue"
              variant="secondary"
              style={{ height: 44 }}
              textStyle={{ fontSize: 15 } as any}
              onPress={() => {
                const parts = cloudWarn().split(":");
                const provider = parts[0] || "";
                const action = parts[1] || "";
                if (provider === "dropbox") dropboxAck.set(true);
                cloudAction(provider, action, true);
              }}
            />
          </View>
        </If>
        <If when={drive().connected}>
          <View class="flex-row gap-3">
            <View class="flex-1 gap-1">
              <Text class="text-base text-zinc-500">Frequency</Text>
              <Select
                style={{ height: 48, fontSize: 16 } as any}
                testID="data-cloud-frequency"
                options={freqOptions}
                value={frequency()}
                onChange={({ value }: any) => frequency.set(value)}
              />
            </View>
            <View class="w-32 gap-1">
              <Text class="text-base text-zinc-500">Keep last</Text>
              <Input
                class={field}
                testID="data-cloud-retention"
                value={String(retention())}
                keyboardType="number-pad"
                onChange={({ value }: any) => retention.set(Number(value) || 0)}
              />
            </View>
          </View>
          <Button
            testID="data-cloud-save-prefs"
            text="Save cloud preferences"
            variant="secondary"
            style={{ height: 44 }}
            textStyle={{ fontSize: 15 } as any}
            onPress={() =>
              run(
                () => updateCloudPrefs(currentUserID(), "google_drive", frequency(), retention()),
                "Saved",
              )
            }
          />
          <Text class="text-base font-medium text-zinc-900 dark:text-zinc-100">Recent Drive backups</Text>
          <If when={remote().length === 0}>
            <Text testID="data-cloud-remote-empty" class="text-base text-zinc-500">No remote backups.</Text>
          </If>
          {remote().map((r: any, i: number) => (
            <View testID={"data-cloud-remote-" + i} class={row}>
              <View class="flex-1 gap-1">
                <Text class="text-base text-zinc-900 dark:text-zinc-100">{r.name}</Text>
                <Text class="text-sm text-zinc-500">{formatSize(r.bytes)}</Text>
              </View>
              <View
                role="button"
                testID={"data-cloud-restore-" + i}
                onPress={() => cloudRestoreID.set(r.id)}
                class={link}
              >
                <Text class="text-base text-zinc-700 dark:text-zinc-200">Restore</Text>
              </View>
            </View>
          ))}
          <If when={cloudRestoreID() !== ""}>
            <View class="gap-2 rounded-xl bg-zinc-50 p-3 dark:bg-zinc-900">
              <Text class="text-sm text-zinc-600 dark:text-zinc-300">
                Type RESTORE GOOGLE DRIVE BACKUP to restore this copy.
              </Text>
              <Input
                class={field}
                testID="data-cloud-phrase"
                value={cloudPhrase()}
                onChange={({ value }: any) => cloudPhrase.set(value)}
              />
              <Button
                testID="data-cloud-restore-confirm"
                text="Restore cloud backup"
                variant="secondary"
                style={{ height: 44 }}
                textStyle={{ fontSize: 15 } as any}
                onPress={confirmCloudRestore}
              />
            </View>
          </If>
        </If>
      </View>

      <View class={card}>
        <View class="flex-row items-center justify-between gap-3">
          <View class="flex-1 gap-1">
            <Text class="text-xl font-semibold text-zinc-900 dark:text-zinc-100">Master PIN</Text>
            <Text testID="data-pin-status" class="text-sm text-zinc-500">
              {pin().isSet ? "Master PIN is set" : "Master PIN is not set"}
            </Text>
          </View>
          <View
            role="button"
            testID="data-pin-open"
            onPress={() => pinOpen.set(!pinOpen())}
            class={link}
          >
            <Text class="text-base text-zinc-700 dark:text-zinc-200">
              {pin().isSet ? "Change" : "Set PIN"}
            </Text>
          </View>
        </View>
        <If when={pinOpen()}>
          <View class="gap-2">
            <If when={pin().isSet}>
              <Input
                class={field}
                testID="data-pin-current"
                value={pinCurrent()}
                placeholder="Current PIN"
                onChange={({ value }: any) => pinCurrent.set(value)}
              />
            </If>
            <Input
              class={field}
              testID="data-pin-new"
              value={pinNew()}
              placeholder="New 4-digit PIN"
              onChange={({ value }: any) => pinNew.set(value)}
            />
            <Input
              class={field}
              testID="data-pin-confirm-input"
              value={pinConfirm()}
              placeholder="Confirm new PIN"
              onChange={({ value }: any) => pinConfirm.set(value)}
            />
            <Button
              testID="data-pin-save"
              text="Save PIN"
              variant="primary"
              style={{ height: 44 }}
              textStyle={{ fontSize: 15 } as any}
              onPress={savePin}
            />
          </View>
        </If>
      </View>

      <View class={card}>
        <View
          role="button"
          testID="data-advanced"
          accessibilityLabel="Advanced data options"
          onPress={() => advanced.set(!advanced())}
          class="min-h-11 justify-center self-start"
        >
          <Text class="text-base font-medium text-zinc-600 dark:text-zinc-300">
            {advanced() ? "Hide advanced" : "Advanced"}
          </Text>
        </View>
        <If when={advanced()}>
          <View class="gap-3">
            <Text class="text-base font-medium text-zinc-900 dark:text-zinc-100">Restore from file</Text>
            <Input
              class={field}
              testID="data-restore-path"
              value={restorePath()}
              placeholder="Path to flo-backup-….db"
              onChange={({ value }: any) => restorePath.set(value)}
            />
            <Input
              class={field}
              testID="data-restore-phrase"
              value={restorePhrase()}
              placeholder="Type RESTORE BACKUP"
              onChange={({ value }: any) => restorePhrase.set(value)}
            />
            <Button
              testID="data-restore-file"
              text="Restore from file"
              variant="secondary"
              style={{ height: 44 }}
              textStyle={{ fontSize: 15 } as any}
              onPress={() =>
                run(() => {
                  const r = restoreBackup(currentUserID(), restorePath(), restorePhrase());
                  if (!r.success) throw new Error(r.error || "Restore failed");
                }, "Backup restored")
              }
            />

            <Text class="text-base font-medium text-zinc-900 dark:text-zinc-100">Import JSON export</Text>
            <Input
              class={field}
              testID="data-import-path"
              value={importPath()}
              placeholder="Path to flo-export-….json"
              onChange={({ value }: any) => importPath.set(value)}
            />
            <View
              role="button"
              testID="data-import-overwrite"
              onPress={() => importOverwrite.set(!importOverwrite())}
              class="min-h-11 flex-row items-center justify-between"
            >
              <Text class="text-base text-zinc-900 dark:text-zinc-100">Replace all data</Text>
              <Text testID="data-import-overwrite-state" class="text-base font-medium text-zinc-600 dark:text-zinc-300">
                {importOverwrite() ? "On" : "Off"}
              </Text>
            </View>
            <Button
              testID="data-import"
              text="Import"
              variant="secondary"
              style={{ height: 44 }}
              textStyle={{ fontSize: 15 } as any}
              onPress={() => openPrompt(importOverwrite() ? "import-overwrite" : "import", "")}
            />

            <Text class="text-base font-medium text-zinc-900 dark:text-zinc-100">Database</Text>
            <View class="flex-row gap-2">
              <Button
                testID="data-tables"
                text="View table info"
                variant="secondary"
                style={{ height: 44 }}
                textStyle={{ fontSize: 15 } as any}
                onPress={() => run(() => tables.set(listTables(currentUserID())), "")}
              />
              <Button
                testID="data-health"
                text="Run health check"
                variant="secondary"
                style={{ height: 44 }}
                textStyle={{ fontSize: 15 } as any}
                onPress={() => run(() => health.set(runHealthCheck(currentUserID())), "")}
              />
            </View>
            <If when={tables() !== null}>
              <View class="gap-1">
                {(tables() || []).slice(0, 12).map((t: any, i: number) => (
                  <Text testID={"data-table-" + i} class="text-sm text-zinc-500">
                    {t.name}: {t.rows} rows
                  </Text>
                ))}
              </View>
            </If>
            <If when={health() !== null}>
              <View class="gap-1">
                <Text testID="data-health-summary" class="text-base text-zinc-700 dark:text-zinc-200">
                  {(health().findings || []).length === 0
                    ? "Database schema looks healthy."
                    : (health().summary?.safeCount || 0) +
                      " safe fix(es), " +
                      (health().summary?.manualReviewCount || 0) +
                      " need review."}
                </Text>
                {(health().findings || []).map((f: any, i: number) => (
                  <Text testID={"data-health-finding-" + i} class="text-sm text-zinc-500">
                    {f.table}
                    {f.column ? "." + f.column : ""}: {f.description}
                  </Text>
                ))}
              </View>
            </If>

            <Text class="text-base font-medium text-red-600">Initialize database</Text>
            <Text class="text-sm text-zinc-500">
              Erases all store data after saving a backup. Type INITIALIZE and enter the Master PIN.
            </Text>
            <Button
              testID="data-init-open"
              text="Initialize database"
              variant="secondary"
              style={{ height: 44 }}
              textStyle={{ fontSize: 15 } as any}
              onPress={() => initOpen.set(!initOpen())}
            />
            <If when={initOpen()}>
              <View class="gap-2">
                <Input
                  class={field}
                  testID="data-init-phrase"
                  value={initPhrase()}
                  placeholder="INITIALIZE"
                  onChange={({ value }: any) => initPhrase.set(value)}
                />
                <Input
                  class={field}
                  testID="data-init-pin"
                  value={initPin()}
                  placeholder="Master PIN"
                  onChange={({ value }: any) => initPin.set(value)}
                />
                <Button
                  testID="data-init-confirm"
                  text="Continue"
                  variant="secondary"
                  style={{ height: 44 }}
                  textStyle={{ fontSize: 15 } as any}
                  onPress={() =>
                    run(() => initializeDatabase(currentUserID(), initPhrase(), initPin()), "Database initialized")
                  }
                />
              </View>
            </If>
          </View>
        </If>
      </View>
    </View>
  );
}
