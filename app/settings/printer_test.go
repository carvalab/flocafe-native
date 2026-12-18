package settings

import (
	"image/png"
	"io"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

type fakePrinter struct {
	addr string
	got  chan []byte
}

func startFakePrinter(t *testing.T) *fakePrinter {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	fp := &fakePrinter{addr: ln.Addr().String(), got: make(chan []byte, 1)}
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		conn.SetReadDeadline(time.Now().Add(300 * time.Millisecond))
		data, _ := io.ReadAll(conn)
		fp.got <- data
	}()
	return fp
}

func (fp *fakePrinter) receive(t *testing.T) []byte {
	t.Helper()
	select {
	case data := <-fp.got:
		return data
	case <-time.After(3 * time.Second):
		t.Fatal("fake printer received no connection")
		return nil
	}
}

func TestTestPrintReachesSavedPrinter(t *testing.T) {
	copyDB(t)
	fp := startFakePrinter(t)
	if _, err := Save(Settings{
		Business: Business{Name: "Demo Cafe", Currency: "INR"},
		Tax:      Tax{Mode: "off", Rate: "0"},
		Printer:  Printer{Target: "tcp://" + fp.addr, PaperWidth: "cols-32", ProfileID: "xprinter-xp-v320m-v330m"},
	}); err != nil {
		t.Fatal(err)
	}
	if err := TestPrint(); err != nil {
		t.Fatal(err)
	}
	data := fp.receive(t)
	if len(data) < 10 || data[0] != 0x1b || data[1] != 0x40 {
		t.Fatalf("test print bytes = %v", data[:min(8, len(data))])
	}
	if !strings.Contains(string(data), "Demo Cafe") {
		t.Fatalf("test print missing business name: %q", string(data))
	}
	if !strings.Contains(string(data), "Demo Cafe") || !strings.Contains(string(data), "Butter Chicken") {
		t.Fatalf("test print content: %q", string(data))
	}
}

func TestTicketPreviewRendersSavedSettings(t *testing.T) {
	copyDB(t)
	dir := t.TempDir()
	t.Setenv("FLO_TICKET_DIR", dir)
	if _, err := Save(Settings{
		Business: Business{Name: "Café Muñoz", Address: "12 Main St", Phone: "+54 11 5555 0100", Currency: "ARS"},
		Tax:      Tax{Mode: "exclusive", Rate: "21"},
		Printer:  Printer{PaperWidth: "cols-32", ProfileID: "xprinter-xp-v320m-v330m"},
	}); err != nil {
		t.Fatal(err)
	}
	preview, err := TicketPreview()
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Dir(preview.Path) != dir || filepath.Base(preview.Path) != "settings-preview.png" {
		t.Fatalf("preview path = %q", preview.Path)
	}
	if !strings.HasPrefix(preview.DataURL, "data:image/png;base64,") {
		t.Fatalf("preview data URL = %q", preview.DataURL[:min(30, len(preview.DataURL))])
	}
	f, err := os.Open(preview.Path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		t.Fatalf("decode PNG: %v", err)
	}
	if img.Bounds().Dx() == 0 || img.Bounds().Dy() == 0 {
		t.Fatalf("PNG bounds = %v", img.Bounds())
	}
}

func TestListPrintersUsesOSQueues(t *testing.T) {
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		t.Skip("OS queue list path is lpstat")
	}
	dir := t.TempDir()
	script := filepath.Join(dir, "lpstat")
	if err := os.WriteFile(script, []byte("#!/bin/sh\nprintf 'Front Counter\\nKitchen\\n'\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	names, err := ListPrinters()
	if err != nil {
		t.Fatal(err)
	}
	if len(names) != 2 || names[0] != "Front Counter" || names[1] != "Kitchen" {
		t.Fatalf("printers = %v", names)
	}
}
