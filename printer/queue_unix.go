//go:build !windows

package printer

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

const (
	cupsPrintTimeout   = 20 * time.Second
	cupsProbeTimeout   = 5 * time.Second
	printerListTimeout = 10 * time.Second
)

// sendQueue submits data to a CUPS queue with `lp -d <name> -o raw -- <tmp>`.
func sendQueue(ctx context.Context, name string, data []byte) error {
	if isUnsafeCupsName(name) {
		return fmt.Errorf("printer: invalid CUPS printer name")
	}
	if problem := cupsQueueProblem(ctx, name); problem != "" {
		return fmt.Errorf("printer: %s", problem)
	}
	if err := ctx.Err(); err != nil {
		return err
	}

	tmp, err := writeTempPayload(data)
	if err != nil {
		return err
	}
	defer os.Remove(tmp)

	args := []string{"-o", "raw", "--", tmp}
	if name != "" {
		args = []string{"-d", name, "-o", "raw", "--", tmp}
	}
	label := name
	if label == "" {
		label = "default"
	}

	cmdCtx, cancel := context.WithTimeout(ctx, cupsPrintTimeout)
	defer cancel()
	cmd := exec.CommandContext(cmdCtx, "lp", args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		detail := strings.TrimSpace(stderr.String())
		if detail == "" {
			detail = err.Error()
		}
		return fmt.Errorf("printer: CUPS print failed for %q: %s", label, detail)
	}
	return nil
}

// writeTempPayload mirrors FloCafe: 0600 file created with O_EXCL in the OS
// temp directory, removed by the caller after lp returns.
func writeTempPayload(data []byte) (string, error) {
	var rnd [8]byte
	if _, err := rand.Read(rnd[:]); err != nil {
		return "", fmt.Errorf("printer: random temp name: %w", err)
	}
	name := fmt.Sprintf("flo_print_%d_%d_%s.bin", os.Getpid(), time.Now().UnixMilli(), hex.EncodeToString(rnd[:]))
	path := filepath.Join(os.TempDir(), name)
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return "", fmt.Errorf("printer: create temp file: %w", err)
	}
	if _, err := f.Write(data); err != nil {
		f.Close()
		os.Remove(path)
		return "", fmt.Errorf("printer: write temp file: %w", err)
	}
	if err := f.Close(); err != nil {
		os.Remove(path)
		return "", fmt.Errorf("printer: close temp file: %w", err)
	}
	return path, nil
}

// isUnsafeCupsName matches FloCafe's isUnsafeCupsPrinterName: names starting
// with '-' would be read as lp options.
func isUnsafeCupsName(name string) bool {
	t := strings.TrimLeft(name, " \t")
	if strings.HasPrefix(t, "-") {
		return true
	}
	for _, r := range name {
		if r < 0x20 || r == 0x7f {
			return true
		}
	}
	return false
}

var (
	cupsDisabledRe      = regexp.MustCompile(`(?i)\bdisabled\b`)
	cupsDisabledSinceRe = regexp.MustCompile(`(?i)disabled since [^\n]*`)
	cupsNotAcceptingRe  = regexp.MustCompile(`(?i)not accepting`)
)

// cupsQueueProblem mirrors FloCafe's pre-flight check. An unreachable lpstat
// does not block the print.
func cupsQueueProblem(ctx context.Context, name string) string {
	if name == "" || isUnsafeCupsName(name) {
		return ""
	}
	if out, ok := runLpstat(ctx, "-p", name); ok && cupsDisabledRe.MatchString(out) {
		if since := cupsDisabledSinceRe.FindString(out); since != "" {
			return strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(since), "-"))
		}
		return "print queue is disabled"
	}
	if out, ok := runLpstat(ctx, "-a", name); ok && cupsNotAcceptingRe.MatchString(out) {
		return "print queue is not accepting jobs"
	}
	return ""
}

func runLpstat(ctx context.Context, args ...string) (string, bool) {
	cmdCtx, cancel := context.WithTimeout(ctx, cupsProbeTimeout)
	defer cancel()
	cmd := exec.CommandContext(cmdCtx, "lpstat", args...)
	cmd.Env = cLocaleEnv()
	out, err := cmd.Output()
	if err != nil {
		return "", false
	}
	return string(out), true
}

// cLocaleEnv sets LC_ALL=C so lpstat prints the English words the checks match.
func cLocaleEnv() []string {
	var env []string
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(kv, "LC_ALL=") && !strings.HasPrefix(kv, "LANG=") {
			env = append(env, kv)
		}
	}
	return append(env, "LC_ALL=C")
}

func listQueues(ctx context.Context) ([]Printer, error) {
	cmdCtx, cancel := context.WithTimeout(ctx, printerListTimeout)
	defer cancel()
	cmd := exec.CommandContext(cmdCtx, "lpstat", "-e")
	cmd.Env = cLocaleEnv()
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("printer: lpstat -e: %w", err)
	}
	var printers []Printer
	for _, line := range strings.Split(string(out), "\n") {
		if name := strings.TrimSpace(line); name != "" {
			printers = append(printers, Printer{Name: name})
		}
	}
	return printers, nil
}
