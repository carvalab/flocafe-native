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
import { look } from "../ui/look";

const fieldLabel = "text-sm font-medium " + look.text.secondary;
const linkRow = "min-h-11 justify-center self-start px-3 py-3 " + look.row;
const switchRow = "min-h-11 flex-row items-center justify-between gap-3 px-3 py-2 " + look.row;
const rule = "border-t " + look.separatorBorder;

const card = "gap-4 p-5 " + look.card;
const field = "py-3 " + look.input;
const row = "flex-row items-center justify-between gap-3 px-3 py-3 " + rule + " " + look.row;
const link = "min-h-11 justify-center px-3 py-3 " + look.row;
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
    <View testID="data-section" class="max-w-2xl gap-4">
      <If when={error() !== ""}>
        <ErrorBanner testID="data-error" text={error()} />
      </If>
      <If when={status() !== ""}>
        <Text testID="data-status" class={"text-base " + look.text.secondary}>{status()}</Text>
      </If>

      <View class={card}>
        <View class="flex-row items-center justify-between gap-3">
          <View class="flex-1 gap-1">
            <Text class={"text-xl font-semibold " + look.text.primary}>Data</Text>
            <Text class={"text-sm " + look.text.secondary}>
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
            <Text testID="data-local-toggle-state" class={"text-base font-medium " + (local().enabled ? look.accent.text : look.text.muted)}>
              {local().enabled ? "On" : "Off"}
            </Text>
          </View>
        </View>
        <Text testID="data-local-last" class={"text-sm " + look.text.secondary}>
          {local().lastBackupAt ? "Last local backup: " + local().lastBackupAt : "No local backups yet."}
        </Text>
        <View
          role="button"
          testID="data-local-backup-now"
          accessibilityLabel="Back up now"
          onPress={() => run(() => createLocalBackup(currentUserID()), "Local backup created")}
          class={"min-h-12 self-start px-4 " + look.button.secondary}
        >
          <Text class={"text-base " + look.text.primary}>Back up now</Text>
        </View>
      </View>

      <View class={card}>
        <Text class={"text-base font-semibold " + look.text.primary}>Backup</Text>
        <View class="flex-row flex-wrap gap-2">
          <View
            role="button"
            testID="data-create-backup"
            accessibilityLabel="Create backup"
            onPress={() => openPrompt("create", "")}
            class={"min-h-12 px-4 " + look.button.secondary}
          >
            <Text class={"text-base " + look.text.primary}>Create backup</Text>
          </View>
          <View
            role="button"
            testID="data-export"
            accessibilityLabel="Export to JSON"
            onPress={() =>
              run(
                () => {
                  const r = exportDatabase(currentUserID());
                  exportPath.set(r.path || "");
                },
                "Database exported",
              )
            }
            class={"min-h-12 px-4 " + look.button.secondary}
          >
            <Text class={"text-base " + look.text.primary}>Export to JSON</Text>
          </View>
        </View>
        <If when={exportPath() !== ""}>
          <Text testID="data-export-path" class={"text-sm " + look.text.secondary}>{exportPath()}</Text>
        </If>
        <If when={promptAction() !== ""}>
          <View class={"gap-2 p-3 " + look.well}>
            <Text testID="data-prompt-title" class={"text-base font-medium " + look.text.primary}>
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
              <View
                role="button"
                testID="data-prompt-cancel"
                accessibilityLabel="Cancel"
                onPress={() => promptAction.set("")}
                class={"min-h-12 px-4 " + look.button.secondary}
              >
                <Text class={"text-base " + look.text.primary}>Cancel</Text>
              </View>
              <View
                role="button"
                testID="data-prompt-confirm"
                accessibilityLabel="Confirm"
                onPress={confirmPrompt}
                class={"min-h-12 px-4 " + look.button.primary}
              >
                <Text class={"text-base font-medium " + look.text.onAccent}>Confirm</Text>
              </View>
            </View>
          </View>
        </If>

        <Text class={"text-base font-medium " + look.text.primary}>Backup history</Text>
        <If when={backups().length === 0}>
          <Text testID="data-backups-empty" class={"text-sm " + look.text.secondary}>No backups yet.</Text>
        </If>
        {backups().map((b: any, i: number) => (
          <View testID={"data-backup-row-" + i} class={row}>
            <View class="flex-1 gap-1">
              <Text class={"text-base " + look.text.primary}>{b.fileName}</Text>
              <Text class={"text-sm " + look.text.secondary}>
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
              <Text class={"text-base " + look.accent.text}>Restore</Text>
            </View>
            <View
              role="button"
              testID={"data-delete-" + i}
              accessibilityLabel="Delete backup"
              onPress={() => openPrompt("delete", b.fileName)}
              class={link}
            >
              <Text class={"text-base " + look.text.danger}>Delete</Text>
            </View>
          </View>
        ))}
      </View>

      <View class={card}>
        <Text class={"text-base font-semibold " + look.text.primary}>Cloud backup</Text>
        <Text class={"text-sm " + look.text.secondary}>
          Backups are not encrypted before upload. Safety copies stay on this computer.
        </Text>
        <View class={row}>
          <View class="flex-1 gap-1">
            <Text class={"text-base " + look.text.primary}>Google Drive</Text>
            <Text testID="data-cloud-drive-state" class={"text-sm " + look.text.secondary}>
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
              <Text class={"text-base " + look.accent.text}>Connect</Text>
            </View>
          </If>
          <If when={drive().connected}>
            <View
              role="button"
              testID="data-cloud-drive-backup"
              onPress={() => cloudAction("google_drive", "backup", false)}
              class={link}
            >
              <Text class={"text-base " + look.accent.text}>Back up now</Text>
            </View>
            <View
              role="button"
              testID="data-cloud-drive-disconnect"
              onPress={() => cloudAction("google_drive", "disconnect", false)}
              class={link}
            >
              <Text class={"text-base " + look.text.secondary}>Disconnect</Text>
            </View>
          </If>
        </View>
        <View class={row}>
          <View class="flex-1 gap-1">
            <Text class={"text-base " + look.text.primary}>Dropbox</Text>
            <Text testID="data-cloud-dropbox-state" class={"text-sm " + look.text.secondary}>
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
              <Text class={"text-base " + look.accent.text}>Connect</Text>
            </View>
          </If>
          <If when={dropbox().connected}>
            <View
              role="button"
              testID="data-cloud-dropbox-backup"
              onPress={() => cloudAction("dropbox", "backup", dropboxAck())}
              class={link}
            >
              <Text class={"text-base " + look.accent.text}>Back up now</Text>
            </View>
            <View
              role="button"
              testID="data-cloud-dropbox-disconnect"
              onPress={() => cloudAction("dropbox", "disconnect", dropboxAck())}
              class={link}
            >
              <Text class={"text-base " + look.text.secondary}>Disconnect</Text>
            </View>
          </If>
        </View>
        <If when={cloudWarn() !== ""}>
          <View class={"gap-2 rounded-lg p-4 " + look.warning.box}>
            <Text testID="data-cloud-warning" class={"text-sm " + look.warning.text}>
              Cloud backups are not encrypted before upload. Continue only if you accept this risk.
            </Text>
            <View
              role="button"
              testID="data-cloud-warning-ack"
              accessibilityLabel="Acknowledge and continue"
              onPress={() => {
                const parts = cloudWarn().split(":");
                const provider = parts[0] || "";
                const action = parts[1] || "";
                if (provider === "dropbox") dropboxAck.set(true);
                cloudAction(provider, action, true);
              }}
              class={"min-h-12 self-start px-4 " + look.button.secondary}
            >
              <Text class={"text-base " + look.text.primary}>Acknowledge and continue</Text>
            </View>
          </View>
        </If>
        <If when={drive().connected}>
          <View class="flex-row gap-3">
            <View class="flex-1 gap-1">
              <Text class={fieldLabel}>Frequency</Text>
              <Select
                style={{ height: 48, fontSize: 16 } as any}
                testID="data-cloud-frequency"
                options={freqOptions}
                value={frequency()}
                onChange={({ value }: any) => frequency.set(value)}
              />
            </View>
            <View class="w-32 gap-1">
              <Text class={fieldLabel}>Keep last</Text>
              <Input
                class={field}
                testID="data-cloud-retention"
                value={String(retention())}
                keyboardType="number-pad"
                onChange={({ value }: any) => retention.set(Number(value) || 0)}
              />
            </View>
          </View>
          <View
            role="button"
            testID="data-cloud-save-prefs"
            accessibilityLabel="Save cloud preferences"
            onPress={() =>
              run(
                () => updateCloudPrefs(currentUserID(), "google_drive", frequency(), retention()),
                "Saved",
              )
            }
            class={"min-h-12 self-start px-4 " + look.button.secondary}
          >
            <Text class={"text-base " + look.text.primary}>Save cloud preferences</Text>
          </View>
          <Text class={"text-base font-medium " + look.text.primary}>Recent Drive backups</Text>
          <If when={remote().length === 0}>
            <Text testID="data-cloud-remote-empty" class={"text-sm " + look.text.secondary}>No remote backups.</Text>
          </If>
          {remote().map((r: any, i: number) => (
            <View testID={"data-cloud-remote-" + i} class={row}>
              <View class="flex-1 gap-1">
                <Text class={"text-base " + look.text.primary}>{r.name}</Text>
                <Text class={"text-sm " + look.text.secondary}>{formatSize(r.bytes)}</Text>
              </View>
              <View
                role="button"
                testID={"data-cloud-restore-" + i}
                onPress={() => cloudRestoreID.set(r.id)}
                class={link}
              >
                <Text class={"text-base " + look.accent.text}>Restore</Text>
              </View>
            </View>
          ))}
          <If when={cloudRestoreID() !== ""}>
            <View class={"gap-2 p-3 " + look.well}>
              <Text class={"text-sm " + look.text.secondary}>
                Type RESTORE GOOGLE DRIVE BACKUP to restore this copy.
              </Text>
              <Input
                class={field}
                testID="data-cloud-phrase"
                value={cloudPhrase()}
                onChange={({ value }: any) => cloudPhrase.set(value)}
              />
              <View
                role="button"
                testID="data-cloud-restore-confirm"
                accessibilityLabel="Restore cloud backup"
                onPress={confirmCloudRestore}
                class={"min-h-12 self-start px-4 " + look.button.secondary}
              >
                <Text class={"text-base " + look.text.primary}>Restore cloud backup</Text>
              </View>
            </View>
          </If>
        </If>
      </View>

      <View class={card}>
        <View class="flex-row items-center justify-between gap-3">
          <View class="flex-1 gap-1">
            <Text class={"text-base font-semibold " + look.text.primary}>Master PIN</Text>
            <Text testID="data-pin-status" class={"text-sm " + look.text.secondary}>
              {pin().isSet ? "Master PIN is set" : "Master PIN is not set"}
            </Text>
          </View>
          <View
            role="button"
            testID="data-pin-open"
            accessibilityLabel={pin().isSet ? "Change Master PIN" : "Set Master PIN"}
            onPress={() => pinOpen.set(!pinOpen())}
            class={link}
          >
            <Text class={"text-base " + look.accent.text}>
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
            <View
              role="button"
              testID="data-pin-save"
              accessibilityLabel="Save PIN"
              onPress={savePin}
              class={"min-h-12 self-start px-4 " + look.button.primary}
            >
              <Text class={"text-base font-medium " + look.text.onAccent}>Save PIN</Text>
            </View>
          </View>
        </If>
      </View>

      <View class={card}>
        <View
          role="button"
          testID="data-advanced"
          accessibilityLabel="Advanced data options"
          onPress={() => advanced.set(!advanced())}
          class={linkRow}
        >
          <Text class={"text-base font-medium " + look.accent.text}>
            {advanced() ? "Hide advanced" : "Advanced"}
          </Text>
        </View>
        <If when={advanced()}>
          <View class="gap-3">
            <Text class={"text-base font-medium " + look.text.primary}>Restore from file</Text>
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
            <View
              role="button"
              testID="data-restore-file"
              accessibilityLabel="Restore from file"
              onPress={() =>
                run(() => {
                  const r = restoreBackup(currentUserID(), restorePath(), restorePhrase());
                  if (!r.success) throw new Error(r.error || "Restore failed");
                }, "Backup restored")
              }
              class={"min-h-12 self-start px-4 " + look.button.secondary}
            >
              <Text class={"text-base " + look.text.primary}>Restore from file</Text>
            </View>

            <Text class={"text-base font-medium " + look.text.primary}>Import JSON export</Text>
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
              class={switchRow}
            >
              <Text class={"text-base " + look.text.primary}>Replace all data</Text>
              <Text testID="data-import-overwrite-state" class={"text-base font-medium " + (importOverwrite() ? look.accent.text : look.text.muted)}>
                {importOverwrite() ? "On" : "Off"}
              </Text>
            </View>
            <View
              role="button"
              testID="data-import"
              accessibilityLabel="Import"
              onPress={() => openPrompt(importOverwrite() ? "import-overwrite" : "import", "")}
              class={"min-h-12 self-start px-4 " + look.button.secondary}
            >
              <Text class={"text-base " + look.text.primary}>Import</Text>
            </View>

            <Text class={"text-base font-medium " + look.text.primary}>Database</Text>
            <View class="flex-row gap-2">
              <View
                role="button"
                testID="data-tables"
                accessibilityLabel="View table info"
                onPress={() => run(() => tables.set(listTables(currentUserID())), "")}
                class={"min-h-12 px-4 " + look.button.secondary}
              >
                <Text class={"text-base " + look.text.primary}>View table info</Text>
              </View>
              <View
                role="button"
                testID="data-health"
                accessibilityLabel="Run health check"
                onPress={() => run(() => health.set(runHealthCheck(currentUserID())), "")}
                class={"min-h-12 px-4 " + look.button.secondary}
              >
                <Text class={"text-base " + look.text.primary}>Run health check</Text>
              </View>
            </View>
            <If when={tables() !== null}>
              <View class="gap-1">
                {(tables() || []).slice(0, 12).map((t: any, i: number) => (
                  <Text testID={"data-table-" + i} class={"text-sm " + look.text.secondary}>
                    {t.name}: {t.rows} rows
                  </Text>
                ))}
              </View>
            </If>
            <If when={health() !== null}>
              <View class="gap-1">
                <Text testID="data-health-summary" class={"text-base " + look.text.primary}>
                  {(health().findings || []).length === 0
                    ? "Database schema looks healthy."
                    : (health().summary?.safeCount || 0) +
                      " safe fix(es), " +
                      (health().summary?.manualReviewCount || 0) +
                      " need review."}
                </Text>
                {(health().findings || []).map((f: any, i: number) => (
                  <Text testID={"data-health-finding-" + i} class={"text-sm " + look.text.secondary}>
                    {f.table}
                    {f.column ? "." + f.column : ""}: {f.description}
                  </Text>
                ))}
              </View>
            </If>

            <Text class={"text-base font-semibold " + look.text.danger}>Initialize database</Text>
            <Text class={"text-sm " + look.text.secondary}>
              Erases all store data after saving a backup. Type INITIALIZE and enter the Master PIN.
            </Text>
            <View
              role="button"
              testID="data-init-open"
              accessibilityLabel="Initialize database"
              onPress={() => initOpen.set(!initOpen())}
              class={"min-h-12 self-start px-4 " + look.button.secondary}
            >
              <Text class={"text-base " + look.text.primary}>Initialize database</Text>
            </View>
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
                <View
                  role="button"
                  testID="data-init-confirm"
                  accessibilityLabel="Continue"
                  onPress={() =>
                    run(() => initializeDatabase(currentUserID(), initPhrase(), initPin()), "Database initialized")
                  }
                  class={"min-h-12 self-start px-4 " + look.button.secondary}
                >
                  <Text class={"text-base " + look.text.primary}>Continue</Text>
                </View>
              </View>
            </If>
          </View>
        </If>
      </View>
    </View>
  );
}
