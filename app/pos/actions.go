package pos

type orderActionItem struct {
	ID              int64
	ProductID       string
	ProductName     string
	ProductSKU      string
	UnitPrice       float64
	Quantity        int
	Subtotal        float64
	TaxAmount       float64
	TaxBreakdown    string
	TaxSnapshot     string
	TaxType         string
	DiscountAmount  float64
	Total           float64
	Status          string
	RequiresKitchen bool
}

type orderActionResult struct {
	OrderID        int64   `json:"orderId"`
	Subtotal       float64 `json:"subtotal"`
	TaxAmount      float64 `json:"taxAmount"`
	DiscountAmount float64 `json:"discountAmount"`
	DiscountType   string  `json:"discountType"`
	DiscountValue  float64 `json:"discountValue"`
	DiscountReason string  `json:"discountReason"`
	Total          float64 `json:"total"`
	RoundOff       float64 `json:"roundOff"`
	Status         string  `json:"status"`
	BillID         int64   `json:"billId"`
	BillTotal      float64 `json:"billTotal"`
	BillBalance    float64 `json:"billBalance"`
	BillStatus     string  `json:"billStatus"`
	ApprovedBy     string  `json:"approvedBy"`
	Changed        bool    `json:"changed"`
}

var terminalItemStatuses = map[string]bool{
	"cancelled": true, "voided": true, "void_adjustment": true, "refunded": true,
}

func isTerminal(status string) bool { return terminalItemStatuses[status] }
