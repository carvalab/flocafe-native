package settings

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"app/money"
	"app/receipt"
	"app/store"
	"flocafe-nsgo/printer"
)

type Status struct {
	Reachable bool   `json:"reachable"`
	Answered  bool   `json:"answered"`
	Online    bool   `json:"online"`
	CoverOpen bool   `json:"coverOpen"`
	PaperOut  bool   `json:"paperOut"`
	Error     string `json:"error"`
}

func ListPrinters() ([]string, error) {
	list, err := printer.List(context.Background())
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(list))
	for _, p := range list {
		names = append(names, p.Name)
	}
	return names, nil
}

func PrinterStatus() (Status, error) {
	s, err := Get()
	if err != nil {
		return Status{}, err
	}
	if s.Printer.Target == "" {
		return Status{}, fmt.Errorf("no printer target saved")
	}
	res, err := printer.Status(context.Background(), s.Printer.Target)
	if err != nil {
		return Status{}, err
	}
	out := Status{
		Reachable: res.Reachable, Answered: res.Answered, Online: res.Online,
		CoverOpen: res.CoverOpen, PaperOut: res.PaperOut, Error: res.Error,
	}
	return out, nil
}

// sampleTicket builds the Settings preview ticket from real totals: the sample
// items go through app/money with the saved tax settings, so line amounts add
// up to the subtotal and the tax rows match the total.
func sampleTicket(s Settings) (receipt.Order, receipt.Bill, receipt.Business, receipt.Options, error) {
	if s.Business.Currency == "" {
		return receipt.Order{}, receipt.Bill{}, receipt.Business{}, receipt.Options{}, fmt.Errorf("business currency is empty")
	}
	db, err := store.Open()
	if err != nil {
		return receipt.Order{}, receipt.Bill{}, receipt.Business{}, receipt.Options{}, err
	}
	m, err := store.ReadSettings(db)
	if err != nil {
		db.Close()
		return receipt.Order{}, receipt.Bill{}, receipt.Business{}, receipt.Options{}, err
	}
	country := store.SettingsFromMap(m).Country
	pack, err := store.LoadPack(db, country)
	db.Close()
	if err != nil {
		return receipt.Order{}, receipt.Bill{}, receipt.Business{}, receipt.Options{}, err
	}
	taxCategory := "standard"
	if pack != nil && pack.DefaultCategories["product"] != "" {
		taxCategory = pack.DefaultCategories["product"]
	}
	if s.Tax.Mode == "off" {
		taxCategory = ""
	}
	sampleItems := []money.ItemInput{
		{ProductID: "sample-1", Name: "Tea", UnitPrice: 120, Quantity: 2, TaxCategoryID: taxCategory},
		{ProductID: "sample-2", Name: "Butter Chicken", UnitPrice: 320, Quantity: 1, TaxCategoryID: taxCategory},
	}
	res, err := money.ComputeOrder(money.Input{
		Tenant: money.Tenant{
			Country: country, BusinessType: "restaurant", Currency: s.Business.Currency,
			TaxesEnabled: s.Tax.Mode != "off",
		},
		Pack: pack, Items: sampleItems, OrderType: "dine_in",
	})
	if err != nil {
		return receipt.Order{}, receipt.Bill{}, receipt.Business{}, receipt.Options{}, err
	}
	now := store.NowDB()
	order := receipt.Order{
		OrderNumber: "TEST", CreatedAt: now, Type: "dine_in",
		Table: receipt.TableRef{Name: "1"},
	}
	for _, it := range res.Items {
		order.Items = append(order.Items, receipt.Item{
			ProductName: it.Name, Quantity: float64(it.Quantity), UnitPrice: it.UnitPrice,
			Total: it.Total, Status: "pending",
		})
	}
	tendered := res.PayableTotal
	change := 0.0
	payments, _ := json.Marshal([]receipt.Payment{{
		Method: "cash", Amount: res.PayableTotal, TenderedAmount: &tendered, ChangeAmount: &change,
	}})
	taxBreakdown, _ := json.Marshal(res.TaxBreakdown)
	if len(taxBreakdown) == 0 || string(taxBreakdown) == "null" {
		taxBreakdown = []byte("[]")
	}
	bill := receipt.Bill{
		BillNumber: "TEST", Subtotal: res.Subtotal, DiscountAmount: res.OrderDiscount,
		TaxAmount: res.TaxAmount, Total: res.PayableTotal, ServiceCharge: res.ServiceCharge,
		PackagingCharge: res.PackagingCharge, TaxBreakdown: string(taxBreakdown),
		TaxSnapshot: res.TaxSnapshot, PaymentDetails: string(payments),
	}
	business := receipt.Business{
		Name: s.Business.Name, Address: s.Business.Address, Phone: s.Business.Phone,
		Country: country, Currency: s.Business.Currency, CurrencySymbol: receipt.CurrencySymbol(s.Business.Currency),
		ShowName: true, ShowAddress: true, ShowPhone: true, ShowTable: true, ShowTax: true,
	}
	opts := receipt.Options{Columns: s.Printer.Columns, Language: "en", CutMode: "partial", CodePage: s.Printer.CodePage}
	return order, bill, business, opts, nil
}

func TestPrint() error {
	s, err := Get()
	if err != nil {
		return err
	}
	if s.Printer.Target == "" {
		return fmt.Errorf("no printer target saved: set a printer target first")
	}
	order, bill, business, opts, err := sampleTicket(s)
	if err != nil {
		return err
	}
	_, data, err := receipt.Build(order, bill, business, opts)
	if err != nil {
		return err
	}
	return printer.Send(context.Background(), s.Printer.Target, data)
}

type Preview struct {
	Path    string `json:"path"`
	DataURL string `json:"dataUrl"`
}

func TicketPreview() (Preview, error) {
	s, err := Get()
	if err != nil {
		return Preview{}, err
	}
	order, bill, business, opts, err := sampleTicket(s)
	if err != nil {
		return Preview{}, err
	}
	_, data, err := receipt.Build(order, bill, business, opts)
	if err != nil {
		return Preview{}, err
	}
	pngBytes, err := receipt.PreviewPNG(data)
	if err != nil {
		return Preview{}, err
	}
	dir := os.Getenv("FLO_TICKET_DIR")
	if dir == "" {
		dir = filepath.Join("testdata", "tickets")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return Preview{}, err
	}
	path := filepath.Join(dir, "settings-preview.png")
	if err := os.WriteFile(path, pngBytes, 0o644); err != nil {
		return Preview{}, err
	}
	return Preview{Path: path, DataURL: "data:image/png;base64," + base64.StdEncoding.EncodeToString(pngBytes)}, nil
}

// KotPreview renders a sample kitchen ticket to a PNG for the Settings screen.
func KotPreview() (Preview, error) {
	s, err := Get()
	if err != nil {
		return Preview{}, err
	}
	order := receipt.KotOrder{
		OrderNumber: "ORD-TEST", CreatedAt: store.NowDB(), Type: "dine_in",
		Table: receipt.TableRef{Name: "1"},
	}
	items := []receipt.KotItem{
		{ProductName: "Butter Chicken", Quantity: 2, Status: "pending"},
		{ProductName: "Garlic Naan", Quantity: 1, Status: "pending", SpecialInstructions: "No butter"},
	}
	opts := receipt.KotOptions{Columns: s.Printer.Columns, Language: "en", CutMode: "partial", CodePage: s.Printer.CodePage}
	_, data := receipt.BuildKOT(order, items, "Kitchen", opts)
	pngBytes, err := receipt.PreviewPNG(data)
	if err != nil {
		return Preview{}, err
	}
	dir := os.Getenv("FLO_TICKET_DIR")
	if dir == "" {
		dir = filepath.Join("testdata", "tickets")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return Preview{}, err
	}
	path := filepath.Join(dir, "kot-preview.png")
	if err := os.WriteFile(path, pngBytes, 0o644); err != nil {
		return Preview{}, err
	}
	return Preview{Path: path, DataURL: "data:image/png;base64," + base64.StdEncoding.EncodeToString(pngBytes)}, nil
}
