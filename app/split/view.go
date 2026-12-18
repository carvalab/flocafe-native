package split

import (
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"

	"app/money"
	"app/store"
	"app/tax"
)

func newUUID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

func loadCurrency(db *sql.DB) (string, string, int, int64, error) {
	settings, err := store.ReadSettings(db)
	if err != nil {
		return "", "", 0, 0, err
	}
	currency := settings["currency"]
	symbol := settings["currency_symbol"]
	decimals := tax.CurrencyDecimals(currency)
	return currency, symbol, decimals, money.MinorFactor(decimals), nil
}

func parsePaymentViews(raw string) []PaymentView {
	raw = strings.TrimSpace(raw)
	if raw == "" || raw == "null" {
		return []PaymentView{}
	}
	var out []PaymentView
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		return []PaymentView{}
	}
	if out == nil {
		out = []PaymentView{}
	}
	return out
}

func parsePaymentRecords(raw string) []PaymentRecord {
	raw = strings.TrimSpace(raw)
	if raw == "" || raw == "null" {
		return nil
	}
	var out []PaymentRecord
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		return nil
	}
	return out
}

type ItemView struct {
	ID        int64   `json:"id"`
	Name      string  `json:"name"`
	Quantity  int     `json:"quantity"`
	UnitPrice float64 `json:"unitPrice"`
	Subtotal  float64 `json:"subtotal"`
	TaxAmount float64 `json:"taxAmount"`
	Total     float64 `json:"total"`
	Status    string  `json:"status"`
}

type PaymentView struct {
	Method         string   `json:"method"`
	Amount         float64  `json:"amount"`
	TenderedAmount *float64 `json:"tenderedAmount,omitempty"`
	ChangeAmount   *float64 `json:"changeAmount,omitempty"`
	Timestamp      string   `json:"timestamp"`
}

type PartItemView struct {
	Name     string `json:"name"`
	Quantity int    `json:"quantity"`
}

type PartView struct {
	Index           int            `json:"index"`
	BillID          int64          `json:"billID"`
	BillNumber      string         `json:"billNumber"`
	Label           string         `json:"label"`
	Subtotal        float64        `json:"subtotal"`
	TaxAmount       float64        `json:"taxAmount"`
	DiscountAmount  float64        `json:"discountAmount"`
	ServiceCharge   float64        `json:"serviceCharge"`
	PackagingCharge float64        `json:"packagingCharge"`
	DeliveryCharge  float64        `json:"deliveryCharge"`
	RoundOff        float64        `json:"roundOff"`
	Total           float64        `json:"total"`
	PaidAmount      float64        `json:"paidAmount"`
	Balance         float64        `json:"balance"`
	PaymentStatus   string         `json:"paymentStatus"`
	Payments        []PaymentView  `json:"payments"`
	Items           []PartItemView `json:"items"`
}

type CheckView struct {
	BillID          int64         `json:"billID"`
	BillNumber      string        `json:"billNumber"`
	OrderID         int64         `json:"orderID"`
	OrderType       string        `json:"orderType"`
	TableNumber     string        `json:"tableNumber"`
	Currency        string        `json:"currency"`
	Symbol          string        `json:"symbol"`
	Decimals        int           `json:"decimals"`
	Subtotal        float64       `json:"subtotal"`
	TaxAmount       float64       `json:"taxAmount"`
	DiscountAmount  float64       `json:"discountAmount"`
	ServiceCharge   float64       `json:"serviceCharge"`
	PackagingCharge float64       `json:"packagingCharge"`
	DeliveryCharge  float64       `json:"deliveryCharge"`
	RoundOff        float64       `json:"roundOff"`
	Total           float64       `json:"total"`
	PaidAmount      float64       `json:"paidAmount"`
	Balance         float64       `json:"balance"`
	PaymentStatus   string        `json:"paymentStatus"`
	PaymentDetails  string        `json:"paymentDetails"`
	SplitGroupID    string        `json:"splitGroupID"`
	SplitLabel      string        `json:"splitLabel"`
	IsSplit         bool          `json:"isSplit"`
	Items           []ItemView    `json:"items"`
	Parts           []PartView    `json:"parts"`
	Payments        []PaymentView `json:"payments"`
}

type PlanItem struct {
	ItemID   int64  `json:"itemID"`
	Name     string `json:"name"`
	Quantity int    `json:"quantity"`
}

type CheckPlan struct {
	Label string     `json:"label"`
	Items []PlanItem `json:"items"`
}

type PayResult struct {
	BillID        int64   `json:"billID"`
	BillNumber    string  `json:"billNumber"`
	Applied       float64 `json:"applied"`
	Tendered      float64 `json:"tendered"`
	Change        float64 `json:"change"`
	PaidAmount    float64 `json:"paidAmount"`
	Balance       float64 `json:"balance"`
	PaymentStatus string  `json:"paymentStatus"`
	TicketPath    string  `json:"ticketPath"`
	TicketBytes   int     `json:"ticketBytes"`
}
