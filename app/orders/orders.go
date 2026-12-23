// Package orders lists and shows order history and reprints tickets.
package orders

import (
	"database/sql"
	"encoding/base64"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"app/pos"
	"app/store"
	"app/tax"
)

type Filter struct {
	StartDate string `json:"startDate"`
	EndDate   string `json:"endDate"`
	Status    string `json:"status"`
	TableID   string `json:"tableID"`
	Cursor    string `json:"cursor"`
	Limit     int    `json:"limit"`
}

type Row struct {
	ID             int64   `json:"id"`
	OrderNumber    string  `json:"orderNumber"`
	Type           string  `json:"type"`
	Status         string  `json:"status"`
	TableID        string  `json:"tableID"`
	TableName      string  `json:"tableName"`
	CreatedAt      string  `json:"createdAt"`
	Total          float64 `json:"total"`
	Subtotal       float64 `json:"subtotal"`
	TaxAmount      float64 `json:"taxAmount"`
	DiscountAmount float64 `json:"discountAmount"`
	BillID         int64   `json:"billID"`
	BillNumber     string  `json:"billNumber"`
	PaymentStatus  string  `json:"paymentStatus"`
	PaidAmount     float64 `json:"paidAmount"`
}

type Page struct {
	Orders     []Row  `json:"orders"`
	NextCursor string `json:"nextCursor"`
}

type Item struct {
	ID             int64   `json:"id"`
	ProductID      string  `json:"productID"`
	ProductName    string  `json:"productName"`
	Quantity       int     `json:"quantity"`
	UnitPrice      float64 `json:"unitPrice"`
	Subtotal       float64 `json:"subtotal"`
	TaxAmount      float64 `json:"taxAmount"`
	DiscountAmount float64 `json:"discountAmount"`
	Total          float64 `json:"total"`
	Status         string  `json:"status"`
}

type Bill struct {
	BillNumber     string  `json:"billNumber"`
	Subtotal       float64 `json:"subtotal"`
	TaxAmount      float64 `json:"taxAmount"`
	DiscountAmount float64 `json:"discountAmount"`
	DiscountType   string  `json:"discountType"`
	DiscountValue  float64 `json:"discountValue"`
	DiscountReason string  `json:"discountReason"`
	ServiceCharge  float64 `json:"serviceCharge"`
	Total          float64 `json:"total"`
	PaidAmount     float64 `json:"paidAmount"`
	Balance        float64 `json:"balance"`
	Status         string  `json:"status"`
	PaymentDetails string  `json:"paymentDetails"`
	PaidAt         string  `json:"paidAt"`
}

type Refund struct {
	ID         int64   `json:"id"`
	Amount     float64 `json:"amount"`
	Method     string  `json:"method"`
	Reason     string  `json:"reason"`
	ApprovedBy string  `json:"approvedBy"`
	CreatedAt  string  `json:"createdAt"`
}

type OrderDetail struct {
	Row
	Items              []Item   `json:"items"`
	Bill               Bill     `json:"bill"`
	Refunds            []Refund `json:"refunds"`
	CancellationReason string   `json:"cancellationReason"`
	CancelledAt        string   `json:"cancelledAt"`
	CouponCode         string   `json:"couponCode"`
}

func pageLimit(n int) int {
	if n <= 0 {
		return 20
	}
	if n > 100 {
		return 100
	}
	return n
}

// utcDayBounds matches FloCafe's orders list route: UTC calendar day bounds.
func utcDayBounds(date string) (string, string, bool) {
	if date == "" {
		return "", "", true
	}
	d, err := time.Parse("2006-01-02", date)
	if err != nil {
		return "", "", false
	}
	start := d.UTC().Format("2006-01-02 15:04:05")
	return start, d.UTC().AddDate(0, 0, 1).Format("2006-01-02 15:04:05"), true
}

func encodeCursor(createdAt string, id int64) string {
	raw := fmt.Sprintf("%s|%d", createdAt, id)
	return base64.RawURLEncoding.EncodeToString([]byte(raw))
}

func decodeCursor(cursor string) (string, int64, error) {
	if cursor == "" {
		return "", 0, nil
	}
	raw, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil {
		return "", 0, fmt.Errorf("invalid cursor")
	}
	parts := strings.SplitN(string(raw), "|", 2)
	if len(parts) != 2 {
		return "", 0, fmt.Errorf("invalid cursor")
	}
	id, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil || parts[0] == "" {
		return "", 0, fmt.Errorf("invalid cursor")
	}
	return parts[0], id, nil
}

func scanRow(scan func(...any) error) (Row, error) {
	var r Row
	err := scan(&r.ID, &r.OrderNumber, &r.Type, &r.Status, &r.TableID, &r.TableName, &r.CreatedAt,
		&r.Total, &r.Subtotal, &r.TaxAmount, &r.DiscountAmount,
		&r.BillID, &r.BillNumber, &r.PaymentStatus, &r.PaidAmount)
	return r, err
}

func rangePreset(name string) (string, string) {
	today := time.Now().UTC().Format("2006-01-02")
	t, err := time.Parse("2006-01-02", today)
	if err != nil {
		return today, today
	}
	switch name {
	case "today":
		return today, today
	case "7d":
		return t.AddDate(0, 0, -6).Format("2006-01-02"), today
	case "30d":
		return t.AddDate(0, 0, -29).Format("2006-01-02"), today
	}
	return name, ""
}

func List(f Filter) (Page, error) {
	if f.StartDate == "today" || f.StartDate == "7d" || f.StartDate == "30d" {
		f.StartDate, f.EndDate = rangePreset(f.StartDate)
	}
	start, end, ok := utcDayBounds(f.StartDate)
	if !ok {
		return Page{}, fmt.Errorf("startDate must use YYYY-MM-DD")
	}
	if f.EndDate != "" {
		_, end, ok = utcDayBounds(f.EndDate)
		if !ok {
			return Page{}, fmt.Errorf("endDate must use YYYY-MM-DD")
		}
	} else {
		end = ""
	}
	cursorAt, cursorID, err := decodeCursor(f.Cursor)
	if err != nil {
		return Page{}, err
	}
	db, err := store.Open()
	if err != nil {
		return Page{}, err
	}
	defer db.Close()

	q, args := listQuery(f, start, end, cursorAt, cursorID)
	rows, err := db.Query(q, args...)
	if err != nil {
		return Page{}, err
	}
	defer rows.Close()
	out := []Row{}
	for rows.Next() {
		r, err := scanRow(rows.Scan)
		if err != nil {
			return Page{}, err
		}
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		return Page{}, err
	}
	limit := pageLimit(f.Limit)
	page := Page{Orders: out}
	if len(out) > limit {
		page.Orders = out[:limit]
		last := page.Orders[limit-1]
		page.NextCursor = encodeCursor(last.CreatedAt, last.ID)
	}
	return page, nil
}

func Detail(id int64) (OrderDetail, error) {
	db, err := store.Open()
	if err != nil {
		return OrderDetail{}, err
	}
	defer db.Close()
	r, err := scanRow(db.QueryRow(detailOrderSQL, id).Scan)
	if err == sql.ErrNoRows {
		return OrderDetail{}, fmt.Errorf("order %d not found", id)
	}
	if err != nil {
		return OrderDetail{}, err
	}
	d := OrderDetail{Row: r, Items: []Item{}, Refunds: []Refund{}}
	_ = db.QueryRow(`SELECT COALESCE(cancellation_reason,''), COALESCE(cancelled_at,''), COALESCE(coupon_code,'') FROM orders WHERE id = ?`, id).
		Scan(&d.CancellationReason, &d.CancelledAt, &d.CouponCode)
	rows, err := db.Query(detailItemsSQL, id)
	if err != nil {
		return OrderDetail{}, err
	}
	defer rows.Close()
	for rows.Next() {
		var it Item
		if err := rows.Scan(&it.ID, &it.ProductID, &it.ProductName, &it.Quantity, &it.UnitPrice,
			&it.Subtotal, &it.TaxAmount, &it.DiscountAmount, &it.Total, &it.Status); err != nil {
			return OrderDetail{}, err
		}
		d.Items = append(d.Items, it)
	}
	if err := rows.Err(); err != nil {
		return OrderDetail{}, err
	}
	if r.BillID > 0 {
		b := &d.Bill
		if err := db.QueryRow(detailBillSQL, r.BillID).Scan(&b.BillNumber, &b.Subtotal, &b.TaxAmount,
			&b.DiscountAmount, &b.DiscountType, &b.DiscountValue, &b.DiscountReason,
			&b.ServiceCharge, &b.Total, &b.PaidAmount, &b.Balance,
			&b.Status, &b.PaymentDetails, &b.PaidAt); err != nil {
			return OrderDetail{}, err
		}
		m, _ := store.ReadSettings(db)
		factor := math.Pow(10, float64(tax.CurrencyDecimals(store.FirstNonEmpty(m["currency"], "USD"))))
		refundRows, err := db.Query(detailRefundsSQL, r.BillID)
		if err == nil {
			defer refundRows.Close()
			for refundRows.Next() {
				var rf Refund
				var cents int64
				if refundRows.Scan(&rf.ID, &cents, &rf.Method, &rf.Reason, &rf.ApprovedBy, &rf.CreatedAt) == nil {
					rf.Amount = float64(cents) / factor
					d.Refunds = append(d.Refunds, rf)
				}
			}
		}
	}
	return d, nil
}

// Reprint rebuilds the bill's ticket through the POS receipt path and sends it
// with the saved printer settings, returning the ticket file path.
func Reprint(billID int64) (string, error) {
	number, raw, err := pos.TicketBytes(billID)
	if err != nil {
		return "", err
	}
	data := make([]int, len(raw))
	for i, b := range raw {
		data[i] = int(b)
	}
	dir := os.Getenv("FLO_TICKET_DIR")
	if dir == "" {
		dir = filepath.Join("testdata", "tickets")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	path := filepath.Join(dir, number+".bin")
	if err := pos.PrintTicket(path, data); err != nil {
		return "", err
	}
	return path, nil
}
