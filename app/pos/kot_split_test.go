package pos

import (
	"bytes"
	"net"
	"strconv"
	"strings"
	"testing"
	"time"

	"app/settings"
	"app/store"
)

func splitHostPort(t *testing.T, addr string) (string, int) {
	t.Helper()
	host, portStr, err := net.SplitHostPort(addr)
	if err != nil {
		t.Fatal(err)
	}
	port, err := strconv.Atoi(portStr)
	if err != nil {
		t.Fatal(err)
	}
	return host, port
}

func TestPrintKOTSplitsPerStationPrinterAndLanguage(t *testing.T) {
	copyDB(t)
	t.Setenv("FLO_PRINTER", "")
	grillAddr, grillGot := fakePrinter(t, 1)
	barAddr, barGot := fakePrinter(t, 1)
	saveKOTSettings(t, grillAddr, true, false)
	if _, err := settings.SetKOTLanguage("es"); err != nil {
		t.Fatal(err)
	}

	db, err := store.Open()
	if err != nil {
		t.Fatal(err)
	}
	now := store.NowDB()
	for _, p := range []struct {
		id, name, addr string
	}{
		{"pr-grill", "Grill Printer", grillAddr},
		{"pr-bar", "Bar Printer", barAddr},
	} {
		host, port := splitHostPort(t, p.addr)
		if _, err := db.Exec(`INSERT INTO printers (id, name, connection_type, ip_address, port,
			cash_drawer_pulse_enabled, paper_width, profile_id, created_at, updated_at)
			VALUES (?, ?, 'network', ?, ?, 0, 'cols-48', 'xprinter-xp-v320m-v330m', ?, ?)`,
			p.id, p.name, host, port, now, now); err != nil {
			db.Close()
			t.Fatal(err)
		}
	}
	for _, s := range []struct {
		id, name, cat, printer string
	}{
		{"stn-grill", "Grill", "cat-demo-main", "pr-grill"},
		{"stn-bar", "Bar", "cat-demo-beverages", "pr-bar"},
	} {
		if _, err := db.Exec(`INSERT INTO kitchen_stations
			(id, name, category_ids, printer_id, is_active, sort_order, created_at, updated_at)
			VALUES (?, ?, ?, ?, 1, 1, ?, ?)`, s.id, s.name, `["`+s.cat+`"]`, s.printer, now, now); err != nil {
			db.Close()
			t.Fatal(err)
		}
	}
	db.Close()

	created, err := CreateOrder(CreateOrderInput{
		TableID: "tbl-1c27b5d3", OrderType: "dine_in", Subtotal: 420, Total: 420, PayableTotal: 420,
		Items: []OrderItemInput{
			{ProductID: "prod-demo-butter-chicken", ProductName: "Butter Chicken", UnitPrice: 320, Quantity: 1, Subtotal: 320, Total: 320, TaxBreakdownJSON: "[]", TaxType: "none"},
			{ProductID: "prod-demo-cola", ProductName: "Cola", UnitPrice: 100, Quantity: 1, Subtotal: 100, Total: 100, TaxBreakdownJSON: "[]", TaxType: "none"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	res, err := PrintKOT(created.OrderID, nil)
	if err != nil {
		t.Fatal(err)
	}
	if res.ItemCount != 2 || res.Bytes == 0 {
		t.Fatalf("result = %+v", res)
	}
	grill := <-grillGot
	bar := <-barGot
	if !bytes.Contains(grill, []byte("COMANDA DE COCINA")) || !bytes.Contains(grill, []byte("Estaci")) ||
		!bytes.Contains(grill, []byte("Grill")) || !bytes.Contains(grill, []byte("Butter Chicken")) {
		t.Fatalf("grill ticket missing Spanish label or item:\n%s", grill)
	}
	if bytes.Contains(grill, []byte("Cola")) || bytes.Contains(grill, []byte("Bar")) {
		t.Fatalf("grill ticket holds another station's item:\n%s", grill)
	}
	if !bytes.Contains(bar, []byte("Estaci")) || !bytes.Contains(bar, []byte("Bar")) || !bytes.Contains(bar, []byte("Cola")) {
		t.Fatalf("bar ticket missing Spanish label or item:\n%s", bar)
	}
	if bytes.Contains(bar, []byte("Butter Chicken")) || bytes.Contains(bar, []byte("COMANDA DE COCINA")) == false {
		t.Fatalf("bar ticket wrong:\n%s", bar)
	}
	if !strings.Contains(res.Path, "-1.bin") && !strings.Contains(res.Path, "-2.bin") {
		t.Fatalf("multi-station path = %s", res.Path)
	}

	// The grill printer is gone now: the bar still prints, and the error shows.
	barAgain, barGot := fakePrinter(t, 1)
	_, port := splitHostPort(t, barAgain)
	if db, err = store.Open(); err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec(`UPDATE printers SET port = CASE id WHEN 'pr-bar' THEN ? ELSE 1 END`, port)
	db.Close()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := PrintKOT(created.OrderID, nil); err == nil {
		t.Fatal("a dead station printer must be reported")
	}
	select {
	case bar := <-barGot:
		if !bytes.Contains(bar, []byte("Cola")) {
			t.Fatalf("bar ticket = %s", bar)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the bar ticket was not printed after the grill printer failed")
	}
}
