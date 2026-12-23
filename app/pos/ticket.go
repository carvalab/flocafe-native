package pos

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"app/loyalty"
	"app/receipt"
	appsettings "app/settings"
	"app/store"
	"flocafe-nsgo/printer"
)

// PrintTicket sends the ESC/POS bytes to FLO_PRINTER when set (tests), else to
// the saved printer target, else to the ticket file at path.
func PrintTicket(path string, data []int) error {
	if target := os.Getenv("FLO_PRINTER"); target != "" {
		return PrintTicketTo(target, path, data)
	}
	cfg, err := appsettings.ReadPrinter()
	if err != nil {
		return err
	}
	if cfg.Target != "" {
		return PrintTicketTo(cfg.Target, path, data)
	}
	return PrintTicketTo("file://"+path, path, data)
}

// PrintTicketTo sends ESC/POS bytes to one printer target (tcp://, queue:// or
// file://), the way a station printer receives its own kitchen ticket.
func PrintTicketTo(target, path string, data []int) error {
	bytes := make([]byte, len(data))
	for i, b := range data {
		if b < 0 || b > 255 {
			return fmt.Errorf("byte out of range at %d: %d", i, b)
		}
		bytes[i] = byte(b)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return printer.Send(context.Background(), target, bytes)
}

// TicketBytes rebuilds a bill's ESC/POS ticket bytes through the receipt path.
func TicketBytes(billID int64) (string, []byte, error) {
	paid, err := GetBill(billID)
	if err != nil {
		return "", nil, err
	}
	settings, err := store.GetSettings()
	if err != nil {
		return "", nil, err
	}
	db, err := store.Open()
	if err != nil {
		return "", nil, err
	}
	defer db.Close()

	settingsMap, err := store.ReadSettings(db)
	if err != nil {
		return "", nil, err
	}
	order := receipt.Order{Type: "dine_in"}
	err = db.QueryRow(`SELECT COALESCE(o.order_number, ''), COALESCE(o.created_at, ''), COALESCE(o.type, 'dine_in'),
		COALESCE(t.number, o.table_name, '') FROM orders o LEFT JOIN tables t ON t.id = o.table_id WHERE o.id = ?`,
		paid.OrderID).Scan(&order.OrderNumber, &order.CreatedAt, &order.Type, &order.Table.Name)
	if err != nil {
		return "", nil, fmt.Errorf("load order: %w", err)
	}
	order.Items, err = loadReceiptItems(db, paid.OrderID)
	if err != nil {
		return "", nil, err
	}
	ptsEarned, ptsRedeemed, ptsBalance, _ := loyalty.BillPoints(db, billID)
	var taxBreakdown, taxSnapshot, couponCode string
	_ = db.QueryRow(`SELECT COALESCE(tax_breakdown, ''), COALESCE(tax_snapshot, ''), COALESCE(coupon_code, '') FROM bills WHERE id = ?`, billID).
		Scan(&taxBreakdown, &taxSnapshot, &couponCode)

	business, err := ReceiptBusiness(db, settings, settingsMap, paid.OrderID, order.Type)
	if err != nil {
		return "", nil, err
	}
	bill := receipt.Bill{
		BillNumber: paid.BillNumber, Subtotal: paid.Subtotal,
		DiscountAmount: paid.DiscountAmount, TaxAmount: paid.TaxAmount,
		Total: paid.Total, ServiceCharge: paid.ServiceCharge,
		PackagingCharge: paid.PackagingCharge, DeliveryCharge: paid.DeliveryCharge,
		TaxBreakdown: taxBreakdown, TaxSnapshot: taxSnapshot,
		CouponCode: couponCode, PaymentDetails: paid.PaymentDetails,
		PointsEarned: ptsEarned, PointsRedeemed: ptsRedeemed, PointsBalance: ptsBalance,
	}
	cfg, err := appsettings.ReadPrinter()
	if err != nil {
		return "", nil, err
	}
	opts := receipt.Options{Columns: cfg.Columns, Language: "en", CutMode: "partial", CodePage: cfg.CodePage}
	_, data, err := receipt.Build(order, bill, business, opts)
	if err != nil {
		return "", nil, err
	}
	return paid.BillNumber, data, nil
}

// ReceiptBusiness builds the receipt header settings for one order, with the
// customer lines and order banner (FloCafe document-classic.ts). Every receipt
// path (checkout, reprint, split part) uses it.
func ReceiptBusiness(db *sql.DB, s store.Settings, settingsMap map[string]string, orderID int64, orderType string) (receipt.Business, error) {
	var customerName, customerPhone, customerCountryCode string
	err := db.QueryRow(`SELECT COALESCE(c.name, ''), COALESCE(c.phone, ''), COALESCE(c.country_code, '')
		FROM orders o LEFT JOIN customers c ON c.id = o.customer_id WHERE o.id = ?`, orderID).
		Scan(&customerName, &customerPhone, &customerCountryCode)
	if err != nil {
		return receipt.Business{}, fmt.Errorf("load order customer: %w", err)
	}
	if customerPhone != "" && customerCountryCode != "" && !strings.HasPrefix(customerPhone, customerCountryCode) {
		customerPhone = customerCountryCode + " " + customerPhone
	}
	showCustomerPhone := settingsMap["bill_show_customer_phone"] != "false" ||
		(orderType == "delivery" && settingsMap["bill_delivery_show_customer_phone_always"] != "false")
	return receipt.Business{
		Name: s.BusinessName, Address: s.Address, Phone: s.Phone, Country: s.Country,
		Currency: s.Currency, CurrencySymbol: s.CurrencySymbol, Timezone: s.Timezone,
		TrimDecimals: s.TrimDecimals, ShowName: s.BillShowName, ShowAddress: s.BillShowAddress,
		ShowPhone: s.BillShowPhone, ShowTax: s.BillShowTax, ShowTable: s.BillShowTable,
		ShowCustomerName:     settingsMap["bill_show_customer_name"] != "false",
		ShowCustomerPhone:    showCustomerPhone,
		ShowLargeOrderNumber: s.LargeOrderNumber,
		CustomerName:         customerName,
		CustomerPhone:        customerPhone,
		FooterNote:           s.BillFooter,
	}, nil
}

// TicketPreview renders a bill's ESC/POS ticket bytes to a PNG file and returns its path.
func TicketPreview(billID int64) (string, error) {
	number, data, err := TicketBytes(billID)
	if err != nil {
		return "", err
	}
	pngBytes, err := receipt.PreviewPNG(data)
	if err != nil {
		return "", err
	}
	dir := os.Getenv("FLO_TICKET_DIR")
	if dir == "" {
		dir = filepath.Join("testdata", "tickets")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	path := filepath.Join(dir, number+".png")
	if err := os.WriteFile(path, pngBytes, 0o644); err != nil {
		return "", err
	}
	return path, nil
}
