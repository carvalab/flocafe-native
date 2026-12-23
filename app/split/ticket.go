package split

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	"app/pos"
	"app/receipt"
	"app/store"
)

type ticketItem struct {
	Name      string
	Quantity  int
	UnitPrice float64
	Total     float64
	OriginQty int
	Status    string
}

func ticketPath(billNumber string, split bool, part int) string {
	dir := os.Getenv("FLO_TICKET_DIR")
	if dir == "" {
		dir = filepath.Join("testdata", "tickets")
	}
	if split {
		return filepath.Join(dir, billNumber+".bin")
	}
	return filepath.Join(dir, fmt.Sprintf("%s-part-%d.bin", billNumber, part))
}

// printPartTicket reuses the POS receipt builder and ESC/POS printer path so
// each paid part writes its own ticket file.
func printPartTicket(db *sql.DB, billID int64, bill SourceBill, paymentCount int, paymentJSON string) (string, int, error) {
	settings, err := store.GetSettings()
	if err != nil {
		return "", 0, err
	}
	orderNumber, createdAt, orderType, tableNumber, err := ticketMeta(db, bill.OrderID)
	if err != nil {
		return "", 0, err
	}
	order := receipt.Order{OrderNumber: orderNumber, CreatedAt: createdAt, Type: orderType,
		Table: receipt.TableRef{Name: tableNumber}}
	alloc, err := loadTicketAllocItems(db, billID)
	if err != nil {
		return "", 0, err
	}
	if len(alloc) == 0 {
		alloc, err = loadTicketOrderItems(db, bill.OrderID)
		if err != nil {
			return "", 0, err
		}
	}
	for _, it := range alloc {
		total := it.Total
		if it.OriginQty > 0 {
			total = it.Total * float64(it.Quantity) / float64(it.OriginQty)
		}
		order.Items = append(order.Items, receipt.Item{
			ProductName: it.Name, Quantity: float64(it.Quantity), UnitPrice: it.UnitPrice,
			Total: total, Status: it.Status,
		})
	}
	receiptBill := receipt.Bill{
		BillNumber: bill.BillNumber, Subtotal: bill.Subtotal,
		DiscountAmount: bill.DiscountAmount, TaxAmount: bill.TaxAmount,
		Total: bill.Total, ServiceCharge: bill.ServiceCharge,
		PackagingCharge: bill.PackagingCharge, DeliveryCharge: bill.DeliveryCharge,
		TaxBreakdown: bill.TaxBreakdown, TaxSnapshot: bill.TaxSnapshot,
		PaymentDetails: paymentJSON,
	}
	_ = db.QueryRow(`SELECT COALESCE(coupon_code,'') FROM bills WHERE id = ?`, billID).Scan(&receiptBill.CouponCode)
	settingsMap, err := store.ReadSettings(db)
	if err != nil {
		return "", 0, err
	}
	business, err := pos.ReceiptBusiness(db, settings, settingsMap, bill.OrderID, orderType)
	if err != nil {
		return "", 0, err
	}
	opts := receipt.Options{Columns: 48, Language: "en", CutMode: "partial"}
	_, data, err := receipt.Build(order, receiptBill, business, opts)
	if err != nil {
		return "", 0, err
	}
	path := ticketPath(bill.BillNumber, bill.SplitGroupID != "", paymentCount)
	ints := make([]int, len(data))
	for i, b := range data {
		ints[i] = int(b)
	}
	if err := pos.PrintTicket(path, ints); err != nil {
		return "", 0, err
	}
	return path, len(data), nil
}
