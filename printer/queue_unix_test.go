//go:build !windows

package printer

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const fakeLPScript = `#!/bin/sh
if [ -n "$FAKE_LP_FAIL" ]; then
  echo "lp: The printer or class does not exist." >&2
  exit 1
fi
printf '%s\n' "$@" > "$FAKE_RECORD_DIR/args"
last=""
for a in "$@"; do last="$a"; done
printf '%s' "$last" > "$FAKE_RECORD_DIR/tmp_path"
stat -c '%a' "$last" > "$FAKE_RECORD_DIR/tmp_mode"
cp "$last" "$FAKE_RECORD_DIR/payload"
exit 0
`

const fakeLPStatScript = `#!/bin/sh
printf '%s\n' "$*" >> "$FAKE_RECORD_DIR/lpstat_calls"
case "$1" in
  -e) if [ -n "$FAKE_LPSTAT_LIST" ]; then printf '%s\n' "$FAKE_LPSTAT_LIST"; fi ;;
  -p) if [ -n "$FAKE_LPSTAT_DISABLED" ]; then printf 'printer %s disabled since Mon 01 Jan 2024 10:00:00 AM UTC -\n' "$2"; fi ;;
  -a) if [ -n "$FAKE_LPSTAT_NOT_ACCEPTING" ]; then printf 'printer %s not accepting requests since Mon 01 Jan 2024 10:00:00 AM UTC -\n' "$2"; fi ;;
esac
exit 0
`

type fakeCups struct {
	recordDir string
	tmpDir    string
}

func setupFakeCups(t *testing.T) *fakeCups {
	t.Helper()
	binDir := t.TempDir()
	recordDir := t.TempDir()
	tmpDir := t.TempDir()
	writeScript(t, binDir, "lp", fakeLPScript)
	writeScript(t, binDir, "lpstat", fakeLPStatScript)
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("FAKE_RECORD_DIR", recordDir)
	t.Setenv("TMPDIR", tmpDir)
	return &fakeCups{recordDir: recordDir, tmpDir: tmpDir}
}

func writeScript(t *testing.T, dir, name, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o755); err != nil {
		t.Fatalf("write %s: %v", name, err)
	}
}

func (f *fakeCups) read(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(f.recordDir, name))
	if err != nil {
		return ""
	}
	return string(b)
}

func TestSendQueueCallsLpWithRaw(t *testing.T) {
	cups := setupFakeCups(t)
	data := []byte{0x1b, '@', 'h', 'i', 0x0a}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := Send(ctx, "queue://TestPrinter", data); err != nil {
		t.Fatalf("Send: %v", err)
	}

	args := strings.Split(strings.TrimSuffix(cups.read(t, "args"), "\n"), "\n")
	if len(args) != 6 || args[0] != "-d" || args[1] != "TestPrinter" || args[2] != "-o" || args[3] != "raw" || args[4] != "--" {
		t.Fatalf("lp args = %q", args)
	}
	if got := []byte(cups.read(t, "payload")); string(got) != string(data) {
		t.Fatalf("lp payload = %x, want %x", got, data)
	}
	if mode := strings.TrimSpace(cups.read(t, "tmp_mode")); mode != "600" {
		t.Fatalf("temp file mode = %q, want 600", mode)
	}
	tmpPath := cups.read(t, "tmp_path")
	if _, err := os.Stat(tmpPath); !os.IsNotExist(err) {
		t.Fatalf("temp file %s still exists after Send", tmpPath)
	}
	if strings.Contains(tmpPath, "flo_print_") == false {
		t.Fatalf("temp file name = %q, want flo_print_ prefix", tmpPath)
	}
	calls := cups.read(t, "lpstat_calls")
	if !strings.Contains(calls, "-p TestPrinter") || !strings.Contains(calls, "-a TestPrinter") {
		t.Fatalf("lpstat calls = %q", calls)
	}
}

func TestSendQueueWithoutNameUsesDefaultQueue(t *testing.T) {
	cups := setupFakeCups(t)
	if err := Send(context.Background(), "queue://", []byte("x")); err != nil {
		t.Fatalf("Send: %v", err)
	}
	args := strings.Split(strings.TrimSuffix(cups.read(t, "args"), "\n"), "\n")
	if len(args) != 4 || args[0] != "-o" || args[1] != "raw" || args[2] != "--" {
		t.Fatalf("lp args = %q", args)
	}
}

func TestSendQueueRejectsUnsafeName(t *testing.T) {
	cups := setupFakeCups(t)
	for _, name := range []string{"-evil", "bad\nname"} {
		if err := Send(context.Background(), "queue://"+name, []byte("x")); err == nil {
			t.Errorf("Send(queue://%q) succeeded, want error", name)
		}
	}
	if cups.read(t, "args") != "" {
		t.Fatal("lp was invoked for an unsafe printer name")
	}
}

func TestSendQueueFailsWhenQueueDisabled(t *testing.T) {
	cups := setupFakeCups(t)
	t.Setenv("FAKE_LPSTAT_DISABLED", "1")
	err := Send(context.Background(), "queue://TestPrinter", []byte("x"))
	if err == nil || !strings.Contains(err.Error(), "disabled") {
		t.Fatalf("err = %v, want disabled error", err)
	}
	if cups.read(t, "args") != "" {
		t.Fatal("lp was invoked for a disabled queue")
	}
}

func TestSendQueueFailsWhenQueueNotAccepting(t *testing.T) {
	cups := setupFakeCups(t)
	t.Setenv("FAKE_LPSTAT_NOT_ACCEPTING", "1")
	err := Send(context.Background(), "queue://TestPrinter", []byte("x"))
	if err == nil || !strings.Contains(err.Error(), "not accepting") {
		t.Fatalf("err = %v, want not accepting error", err)
	}
	if cups.read(t, "args") != "" {
		t.Fatal("lp was invoked for a queue not accepting jobs")
	}
}

func TestSendQueueReportsLpFailureAndRemovesTempFile(t *testing.T) {
	cups := setupFakeCups(t)
	t.Setenv("FAKE_LP_FAIL", "1")
	err := Send(context.Background(), "queue://TestPrinter", []byte("x"))
	if err == nil || !strings.Contains(err.Error(), "does not exist") {
		t.Fatalf("err = %v, want lp stderr", err)
	}
	entries, err := os.ReadDir(cups.tmpDir)
	if err != nil {
		t.Fatalf("read tmp dir: %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("temp files left behind: %v", entries)
	}
}

func TestListQueuesUsesLpstatE(t *testing.T) {
	cups := setupFakeCups(t)
	t.Setenv("FAKE_LPSTAT_LIST", "Alpha\nBeta")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	printers, err := List(ctx)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(printers) != 2 || printers[0].Name != "Alpha" || printers[1].Name != "Beta" {
		t.Fatalf("printers = %+v", printers)
	}
	if !strings.Contains(cups.read(t, "lpstat_calls"), "-e") {
		t.Fatalf("lpstat calls = %q, want -e", cups.read(t, "lpstat_calls"))
	}
}
