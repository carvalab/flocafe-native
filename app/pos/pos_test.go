package pos

import (
	"app/internal/testdb"
	"bytes"
	"database/sql"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"app/payments"
	"app/settings"
)

func copyDB(t *testing.T) string {
	t.Helper()
	return testdb.Copy(t)
}

func TestCreateOrderAndPayWritesFloCafeRows(t *testing.T) {
	dbFile := copyDB(t)
	created, err := CreateOrder(CreateOrderInput{
		TableID:          "tbl-1c27b5d3",
		OrderType:        "dine_in",
		Subtotal:         640,
		TaxBreakdownJSON: "",
		Total:            640,
		PayableTotal:     640,
		Items:            []OrderItemInput{{ProductID: "prod-demo-butter-chicken", ProductName: "Butter Chicken", UnitPrice: 320, Quantity: 2, Subtotal: 640, Total: 640, TaxBreakdownJSON: "[]", TaxType: "none"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(created.OrderNumber, "ORD-") || len(created.OrderNumber) < 4 {
		t.Fatalf("order number = %q", created.OrderNumber)
	}
	if !strings.HasPrefix(created.BillNumber, "INV-") || len(created.BillNumber) < 4 {
		t.Fatalf("bill number = %q", created.BillNumber)
	}
	paid, err := PayBill(created.BillID, 700)
	if err != nil {
		t.Fatal(err)
	}
	if paid.PaymentStatus != "paid" || paid.Balance != 0 || paid.PaidAmount != 640 {
		t.Fatalf("paid bill = %+v", paid)
	}
	if !strings.Contains(paid.PaymentDetails, `"change_amount":60`) || !strings.Contains(paid.PaymentDetails, `"method":"cash"`) {
		t.Fatalf("payment details = %s", paid.PaymentDetails)
	}
	db, err := sql.Open("sqlite3", "file:"+dbFile)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var orderNumber, tableID string
	var orderItems, billStatus string
	if err := db.QueryRow("SELECT order_number, table_id FROM orders WHERE id = ?", created.OrderID).Scan(&orderNumber, &tableID); err != nil {
		t.Fatal(err)
	}
	if orderNumber != created.OrderNumber || tableID != "tbl-1c27b5d3" {
		t.Fatalf("order row = %q %q", orderNumber, tableID)
	}
	if err := db.QueryRow("SELECT COUNT(*) FROM order_items WHERE order_id = ?", created.OrderID).Scan(&orderItems); err != nil {
		t.Fatal(err)
	}
	if orderItems != "1" {
		t.Fatalf("order items = %s", orderItems)
	}
	if err := db.QueryRow("SELECT payment_status FROM bills WHERE id = ?", created.BillID).Scan(&billStatus); err != nil {
		t.Fatal(err)
	}
	if billStatus != "paid" {
		t.Fatalf("bill status = %s", billStatus)
	}
	got, err := GetBill(created.BillID)
	if err != nil {
		t.Fatal(err)
	}
	if got.BillNumber != created.BillNumber || got.Total != 640 || got.PaidAt == "" {
		t.Fatalf("getBill = %+v", got)
	}
	// Second order gets the next number in the same bucket.
	second, err := CreateOrder(CreateOrderInput{TableID: "tbl-1c27b5d3", OrderType: "dine_in", Items: []OrderItemInput{}})
	if err != nil {
		t.Fatal(err)
	}
	firstNum := created.OrderNumber[strings.LastIndex(created.OrderNumber, "-")+1:]
	secondNum := second.OrderNumber[strings.LastIndex(second.OrderNumber, "-")+1:]
	if len(secondNum) != 4 || firstNum == secondNum {
		t.Fatalf("second order number = %q, first = %q", second.OrderNumber, created.OrderNumber)
	}
}

func TestPayBillRejectsShortTender(t *testing.T) {
	copyDB(t)
	created, err := CreateOrder(CreateOrderInput{TableID: "tbl-1c27b5d3", OrderType: "dine_in", PayableTotal: 100, Total: 100, Items: []OrderItemInput{}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := PayBill(created.BillID, 90); err == nil {
		t.Fatal("expected short tender error")
	}
}

func TestPayBillWithCustomMethodWritesFloCafeRow(t *testing.T) {
	copyDB(t)
	method, err := payments.Save(payments.MethodInput{Name: "UPI", Active: true})
	if err != nil {
		t.Fatal(err)
	}
	created, err := CreateOrder(CreateOrderInput{TableID: "tbl-1c27b5d3", OrderType: "dine_in", PayableTotal: 640, Total: 640, Items: []OrderItemInput{}})
	if err != nil {
		t.Fatal(err)
	}
	paid, err := PayBillWithMethod(created.BillID, "custom", method.ID, 0)
	if err != nil {
		t.Fatal(err)
	}
	if paid.PaymentStatus != "paid" || paid.Balance != 0 || paid.Change != 0 {
		t.Fatalf("paid = %+v", paid)
	}
	for _, want := range []string{`"method":"UPI"`, `"payment_method_id":` + itoa64(method.ID), `"amount":640`, `"cash_session_id":0`} {
		if !strings.Contains(paid.PaymentDetails, want) {
			t.Errorf("payment details %s missing %s", paid.PaymentDetails, want)
		}
	}
	if strings.Contains(paid.PaymentDetails, "tendered_amount") {
		t.Errorf("custom payment must not carry cash tender fields: %s", paid.PaymentDetails)
	}
	second, err := CreateOrder(CreateOrderInput{TableID: "tbl-1c27b5d3", OrderType: "dine_in", PayableTotal: 100, Total: 100, Items: []OrderItemInput{}})
	if err != nil {
		t.Fatal(err)
	}
	card, err := PayBillWithMethod(second.BillID, "card", 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(card.PaymentDetails, `"method":"card"`) || strings.Contains(card.PaymentDetails, "payment_method_id") {
		t.Fatalf("card payment details = %s", card.PaymentDetails)
	}
	third, err := CreateOrder(CreateOrderInput{TableID: "tbl-1c27b5d3", OrderType: "dine_in", PayableTotal: 100, Total: 100, Items: []OrderItemInput{}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := PayBillWithMethod(third.BillID, "custom", 99999, 0); err == nil {
		t.Fatal("expected unknown payment method error")
	}
}

func itoa64(n int64) string {
	if n == 0 {
		return "0"
	}
	var b []byte
	for n > 0 {
		b = append([]byte{byte('0' + n%10)}, b...)
		n /= 10
	}
	return string(b)
}

func TestPrintTicketWritesBytes(t *testing.T) {
	copyDB(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "sub", "ticket.bin")
	want := []byte{0x1b, 0x40, 'H', 'i', 0x0a, 0x1d, 0x56, 0x00}
	ints := make([]int, len(want))
	for i, b := range want {
		ints[i] = int(b)
	}
	if err := PrintTicket(path, ints); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("ticket bytes = %v, want %v", got, want)
	}
	if err := PrintTicket(filepath.Join(dir, "bad.bin"), []int{300}); err == nil {
		t.Fatal("expected byte range error")
	}
}

func TestQuoteAndCheckout(t *testing.T) {
	copyDB(t)
	t.Setenv("FLO_TICKET_DIR", t.TempDir())
	q, err := QuoteOrder(QuoteInput{Items: []QuoteItem{{ProductID: "prod-demo-butter-chicken", Quantity: 2}}})
	if err != nil {
		t.Fatal(err)
	}
	if q.Subtotal != 640 || q.Total != 640 || q.TaxAmount != 0 {
		t.Fatalf("quote = %+v", q)
	}
	res, err := Checkout(QuoteInput{Items: []QuoteItem{{ProductID: "prod-demo-butter-chicken", Quantity: 2}}}, "tbl-1c27b5d3", "1", 700)
	if err != nil {
		t.Fatal(err)
	}
	if res.Total != 640 || res.Change != 60 || res.TicketBytes == 0 || !strings.HasSuffix(res.TicketPath, ".bin") {
		t.Fatalf("checkout = %+v", res)
	}
	data, err := os.ReadFile(res.TicketPath)
	if err != nil {
		t.Fatal(err)
	}
	if len(data) != res.TicketBytes || data[0] != 0x1b || data[1] != 0x40 {
		t.Fatalf("ticket bytes = %d, want %d starting with ESC @", len(data), res.TicketBytes)
	}
	if !bytes.Contains(data, []byte("Demo Cafe")) || !bytes.Contains(data, []byte("640.00")) {
		t.Fatalf("ticket text missing: %q", string(data))
	}
	paid, err := GetBill(res.BillID)
	if err != nil {
		t.Fatal(err)
	}
	if paid.PaymentStatus != "paid" || paid.Balance != 0 {
		t.Fatalf("paid = %+v", paid)
	}
}

func TestCheckoutUsesSavedPrinterSettings(t *testing.T) {
	copyDB(t)
	t.Setenv("FLO_TICKET_DIR", t.TempDir())
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	got := make(chan []byte, 1)
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		conn.SetReadDeadline(time.Now().Add(300 * time.Millisecond))
		data, _ := io.ReadAll(conn)
		got <- data
	}()
	if _, err := settings.Save(settings.Settings{
		Business: settings.Business{Name: "Demo Cafe", Currency: "INR"},
		Tax:      settings.Tax{Mode: "off", Rate: "0"},
		Printer: settings.Printer{
			Target:     "tcp://" + ln.Addr().String(),
			PaperWidth: "cols-32",
			ProfileID:  "xprinter-xp-v320m-v330m",
		},
	}); err != nil {
		t.Fatal(err)
	}
	res, err := Checkout(QuoteInput{Items: []QuoteItem{{ProductID: "prod-demo-butter-chicken", Quantity: 2}}}, "tbl-1c27b5d3", "1", 700)
	if err != nil {
		t.Fatal(err)
	}
	select {
	case data := <-got:
		if len(data) < 10 || data[0] != 0x1b || data[1] != 0x40 {
			t.Fatalf("printer bytes = %v", data[:min(8, len(data))])
		}
		if !bytes.Contains(data, []byte("\x1b\x74\x00")) {
			t.Error("ticket missing cp437 page select")
		}
		if !bytes.Contains(data, []byte(strings.Repeat("-", 32)+"\n")) {
			t.Error("ticket not laid out for 32 columns")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("saved printer received no ticket")
	}
	if _, err := os.Stat(res.TicketPath); !os.IsNotExist(err) {
		t.Fatalf("fallback ticket file should not exist when a printer is saved: %v", err)
	}
}

func TestPayBillRefusesCashOnPaidBill(t *testing.T) {
	copyDB(t)
	created, err := CreateOrder(CreateOrderInput{TableID: "tbl-1c27b5d3", OrderType: "dine_in", PayableTotal: 100, Total: 100, Items: []OrderItemInput{}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := PayBill(created.BillID, 100); err != nil {
		t.Fatal(err)
	}
	if _, err := PayBill(created.BillID, 100); err == nil || !strings.Contains(err.Error(), "bill is already paid") {
		t.Fatalf("second cash payment err = %v, want bill is already paid", err)
	}
}

func TestPayBillRefusesCashOnRefundedBill(t *testing.T) {
	dbFile := copyDB(t)
	created, err := CreateOrder(CreateOrderInput{TableID: "tbl-1c27b5d3", OrderType: "dine_in", PayableTotal: 100, Total: 100, Items: []OrderItemInput{}})
	if err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite3", "file:"+dbFile)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE bills SET payment_status = 'refunded', paid_amount = 100 WHERE id = ?`, created.BillID); err != nil {
		db.Close()
		t.Fatal(err)
	}
	db.Close()
	if _, err := PayBill(created.BillID, 100); err == nil || !strings.Contains(err.Error(), "Cannot accept payment on a refunded bill") {
		t.Fatalf("refunded bill payment err = %v", err)
	}
}
