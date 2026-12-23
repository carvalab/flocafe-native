package pos

import (
	"bytes"
	"io"
	"net"
	"strings"
	"testing"
	"time"

	"app/settings"
	"app/store"
)

func fakePrinter(t *testing.T, connections int) (string, <-chan []byte) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	got := make(chan []byte, connections)
	go func() {
		for i := 0; i < connections; i++ {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			conn.SetReadDeadline(time.Now().Add(2 * time.Second))
			data, _ := io.ReadAll(conn)
			conn.Close()
			got <- data
		}
	}()
	return ln.Addr().String(), got
}

func saveKOTSettings(t *testing.T, target string, kotEnabled, auto bool) {
	t.Helper()
	if _, err := settings.Save(settings.Settings{
		Business: settings.Business{Name: "Demo Cafe", Currency: "INR"},
		Tax:      settings.Tax{Mode: "off", Rate: "0"},
		Printer:  settings.Printer{Target: "tcp://" + target, PaperWidth: "cols-48", ProfileID: "xprinter-xp-v320m-v330m"},
		Kitchen:  settings.Kitchen{KDSEnabled: true, KOTPrintingEnabled: kotEnabled, AutoPrintKOT: auto},
	}); err != nil {
		t.Fatal(err)
	}
}

func TestSendToKitchenPrintsOnlyNewItems(t *testing.T) {
	copyDB(t)
	addr, got := fakePrinter(t, 2)
	saveKOTSettings(t, addr, true, false)

	first, err := SendToKitchen(QuoteInput{Items: []QuoteItem{{ProductID: "prod-demo-butter-chicken", Quantity: 2}}}, "tbl-1c27b5d3", "1", 0)
	if err != nil {
		t.Fatal(err)
	}
	if first.ItemCount != 1 || first.OrderID == 0 || !strings.HasPrefix(first.OrderNumber, "ORD-") {
		t.Fatalf("first send = %+v", first)
	}
	firstBytes := <-got
	if !bytes.Contains(firstBytes, []byte("2x  Butter Chicken")) || !bytes.Contains(firstBytes, []byte("KITCHEN ORDER TICKET")) {
		t.Fatalf("first KOT missing item:\n%s", firstBytes)
	}
	if !bytes.Contains(firstBytes, []byte("Order #"+first.OrderNumber)) {
		t.Fatalf("first KOT missing order number %s:\n%s", first.OrderNumber, firstBytes)
	}

	second, err := SendToKitchen(QuoteInput{Items: []QuoteItem{{ProductID: "prod-demo-cola", Quantity: 1}}}, "tbl-1c27b5d3", "1", first.OrderID)
	if err != nil {
		t.Fatal(err)
	}
	if second.ItemCount != 1 || second.OrderID != first.OrderID || second.OrderNumber != first.OrderNumber {
		t.Fatalf("second send = %+v, first = %+v", second, first)
	}
	secondBytes := <-got
	if !bytes.Contains(secondBytes, []byte("1x  Cola")) {
		t.Fatalf("second KOT missing new item:\n%s", secondBytes)
	}
	if bytes.Contains(secondBytes, []byte("Butter Chicken")) || bytes.Contains(secondBytes, []byte("2x")) {
		t.Fatalf("second KOT holds an earlier item:\n%s", secondBytes)
	}
}

func TestPrintKOTSkipsServedItems(t *testing.T) {
	copyDB(t)
	addr, got := fakePrinter(t, 1)
	saveKOTSettings(t, addr, true, false)
	created, err := CreateOrder(CreateOrderInput{
		TableID: "tbl-1c27b5d3", OrderType: "dine_in", PayableTotal: 740, Total: 740,
		Items: []OrderItemInput{
			{ProductID: "prod-demo-butter-chicken", ProductName: "Butter Chicken", UnitPrice: 320, Quantity: 2, Subtotal: 640, Total: 640, TaxBreakdownJSON: "[]", TaxType: "none"},
			{ProductID: "prod-demo-cola", ProductName: "Cola", UnitPrice: 100, Quantity: 1, Subtotal: 100, Total: 100, TaxBreakdownJSON: "[]", TaxType: "none"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	db, err := store.Open()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("UPDATE order_items SET status = 'served' WHERE order_id = ? AND product_name = 'Butter Chicken'", created.OrderID); err != nil {
		t.Fatal(err)
	}
	db.Close()
	res, err := PrintKOT(created.OrderID, nil)
	if err != nil {
		t.Fatal(err)
	}
	if res.ItemCount != 1 {
		t.Fatalf("item count = %d, want 1", res.ItemCount)
	}
	data := <-got
	if !bytes.Contains(data, []byte("Cola")) || bytes.Contains(data, []byte("Butter Chicken")) {
		t.Fatalf("KOT should hold only the pending item:\n%s", data)
	}
	db, err = store.Open()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("UPDATE order_items SET status = 'ready' WHERE order_id = ?", created.OrderID); err != nil {
		t.Fatal(err)
	}
	db.Close()
	res, err = PrintKOT(created.OrderID, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !res.Skipped || res.ItemCount != 0 {
		t.Fatalf("print when nothing is pending = %+v", res)
	}
}

func TestCheckoutAutoPrintsKOTWhenEnabled(t *testing.T) {
	copyDB(t)
	t.Setenv("FLO_TICKET_DIR", t.TempDir())
	addr, got := fakePrinter(t, 2)
	saveKOTSettings(t, addr, true, true)
	if _, err := Checkout(QuoteInput{Items: []QuoteItem{{ProductID: "prod-demo-butter-chicken", Quantity: 2}}}, "tbl-1c27b5d3", "1", 700); err != nil {
		t.Fatal(err)
	}
	first := <-got
	second := <-got
	if !bytes.Contains(first, []byte("KITCHEN ORDER TICKET")) || !bytes.Contains(first, []byte("Butter Chicken")) {
		t.Fatalf("auto KOT not printed first:\n%s", first)
	}
	if bytes.Contains(first, []byte("TOTAL")) {
		t.Fatalf("first print should be the KOT, not the receipt")
	}
	if !bytes.Contains(second, []byte("TOTAL")) {
		t.Fatalf("receipt missing after KOT")
	}
}

func TestKOTDisabledDoesNotPrint(t *testing.T) {
	copyDB(t)
	t.Setenv("FLO_TICKET_DIR", t.TempDir())
	saveKOTSettings(t, "127.0.0.1:1", false, true)
	if _, err := SendToKitchen(QuoteInput{Items: []QuoteItem{{ProductID: "prod-demo-butter-chicken", Quantity: 1}}}, "tbl-1c27b5d3", "1", 0); err == nil || !strings.Contains(err.Error(), "disabled") {
		t.Fatalf("SendToKitchen error = %v, want disabled", err)
	}
}

// FloCafe main/routes/orders.ts:1288 and main/printers/kot-source-items.ts: a
// ready-made product is served at once and never prints for the kitchen.
func TestReadyMadeItemSkipsTheKitchen(t *testing.T) {
	copyDB(t)
	addr, _ := fakePrinter(t, 1)
	saveKOTSettings(t, addr, true, false)
	db, err := store.Open()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`UPDATE products SET requires_kitchen = 0 WHERE id = 'prod-demo-cola'`); err != nil {
		t.Fatal(err)
	}
	res, err := SendToKitchen(QuoteInput{OrderType: "dine_in", Items: []QuoteItem{
		{ProductID: "prod-demo-butter-chicken", Quantity: 1}, {ProductID: "prod-demo-cola", Quantity: 1},
	}}, "tbl-1c27b5d3", "1", 0)
	if err != nil {
		t.Fatal(err)
	}
	if res.ItemCount != 1 {
		t.Fatalf("ticket items = %d, want only the cooked one", res.ItemCount)
	}
	var status string
	var kitchen int
	if err := db.QueryRow(`SELECT status, requires_kitchen FROM order_items WHERE order_id = ? AND product_id = 'prod-demo-cola'`, res.OrderID).
		Scan(&status, &kitchen); err != nil || status != "served" || kitchen != 0 {
		t.Fatalf("cola = %q, %d, %v; want served, 0", status, kitchen, err)
	}
}
