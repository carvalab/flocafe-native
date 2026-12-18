// Package dashboard reads sales, orders, payment mix, top products and hourly
// sales for a date range from FloCafe's tables.
package dashboard

import (
	"database/sql"
	"math"
	"regexp"
	"sync"
	"time"

	"app/store"
	"app/tax"
)

type PaymentMethod struct {
	Method string  `json:"method"`
	Count  int     `json:"count"`
	Total  float64 `json:"total"`
}

type Product struct {
	ProductID   string  `json:"productID"`
	ProductName string  `json:"productName"`
	Quantity    float64 `json:"quantity"`
	Revenue     float64 `json:"revenue"`
}

type HourStat struct {
	Hour   int     `json:"hour"`
	Orders int     `json:"orders"`
	Sales  float64 `json:"sales"`
}

type Stats struct {
	StartDate     string          `json:"startDate"`
	EndDate       string          `json:"endDate"`
	OrdersCount   int             `json:"ordersCount"`
	OrdersTotal   float64         `json:"ordersTotal"`
	PaidOrders    int             `json:"paidOrders"`
	BillCount     int             `json:"billCount"`
	Gross         float64         `json:"gross"`
	Refunded      float64         `json:"refunded"`
	Net           float64         `json:"net"`
	AverageTicket float64         `json:"averageTicket"`
	Tax           float64         `json:"tax"`
	Discounts     float64         `json:"discounts"`
	Payments      []PaymentMethod `json:"payments"`
	TopProducts   []Product       `json:"topProducts"`
	SalesByHour   []HourStat      `json:"salesByHour"`
}

type tenant struct {
	loc       *time.Location
	startHH   int
	startMM   int
	timezone  string
	startTime string
}

var dayStartRE = regexp.MustCompile(`^(?:0\d|1[01]):[0-5]\d$`)

func loadTenant(db *sql.DB) (tenant, map[string]string) {
	m, err := store.ReadSettings(db)
	if err != nil {
		m = map[string]string{}
	}
	tz := m["timezone"]
	loc, err := time.LoadLocation(tz)
	if err != nil || tz == "" {
		tz, loc = "UTC", time.UTC
	}
	st := "00:00"
	if dayStartRE.MatchString(m["business_day_start_time"]) {
		st = m["business_day_start_time"]
	}
	hh := int(st[0]-'0')*10 + int(st[1]-'0')
	mm := int(st[3]-'0')*10 + int(st[4]-'0')
	return tenant{loc: loc, startHH: hh, startMM: mm, timezone: tz, startTime: st}, m
}

func (t tenant) bounds(startDate, endDate string) (string, string, bool) {
	start, err := time.Parse("2006-01-02", startDate)
	if err != nil {
		return "", "", false
	}
	end, err := time.Parse("2006-01-02", endDate)
	if err != nil {
		return "", "", false
	}
	s := time.Date(start.Year(), start.Month(), start.Day(), t.startHH, t.startMM, 0, 0, t.loc).UTC()
	e := time.Date(end.Year(), end.Month(), end.Day()+1, t.startHH, t.startMM, 0, 0, t.loc).UTC()
	return s.Format("2006-01-02 15:04:05"), e.Format("2006-01-02 15:04:05"), true
}

func (t tenant) today() string {
	now := time.Now().In(t.loc)
	today := now.Format("2006-01-02")
	if t.startHH != 0 || t.startMM != 0 {
		if now.Hour()*60+now.Minute() < t.startHH*60+t.startMM {
			today = now.AddDate(0, 0, -1).Format("2006-01-02")
		}
	}
	return today
}

func shiftDate(date string, days int) string {
	d, err := time.Parse("2006-01-02", date)
	if err != nil {
		return date
	}
	return d.AddDate(0, 0, days).Format("2006-01-02")
}

func round6(v float64) float64 { return math.Round(v*1e6) / 1e6 }

// Get returns the dashboard numbers for a date range. StartDate may be "today",
// "7d" or "30d" (with an empty EndDate) for quick ranges.
func Get(startDate, endDate string) (Stats, error) {
	db, err := store.OpenRead()
	if err != nil {
		return Stats{}, err
	}
	defer db.Close()
	tn, m := loadTenant(db)
	switch startDate {
	case "", "today":
		startDate, endDate = tn.today(), ""
	case "7d":
		endDate = tn.today()
		startDate = shiftDate(endDate, -6)
	case "30d":
		endDate = tn.today()
		startDate = shiftDate(endDate, -29)
	}
	if endDate == "" {
		endDate = startDate
	}
	start, end, ok := tn.bounds(startDate, endDate)
	if !ok {
		return Stats{}, sql.ErrNoRows
	}
	s := Stats{
		StartDate:   startDate,
		EndDate:     endDate,
		Payments:    []PaymentMethod{},
		TopProducts: []Product{},
		SalesByHour: make([]HourStat, 24),
	}
	for i := range s.SalesByHour {
		s.SalesByHour[i].Hour = i
	}
	factor := math.Pow(10, float64(tax.CurrencyDecimals(m["currency"])))

	var (
		billDiscounts, itemDiscounts, taxTotal float64
		refunded                               float64
		ordersCount                            int
		ordersTotal                            float64
		payments                               = []PaymentMethod{}
		topProducts                            = []Product{}
		errs                                   [6]error
		wg                                     sync.WaitGroup
	)
	wg.Add(6)
	go func() {
		defer wg.Done()
		errs[0] = db.QueryRow(billsSQL, start, end).
			Scan(&s.BillCount, &s.PaidOrders, &s.Gross, &billDiscounts)
	}()
	go func() {
		defer wg.Done()
		if err := db.QueryRow(refundsSQL, factor, start, end).Scan(&refunded); err != nil {
			errs[1] = err
			return
		}
		errs[1] = db.QueryRow(taxSQL, start, end).Scan(&taxTotal)
	}()
	go func() {
		defer wg.Done()
		errs[2] = db.QueryRow(discountsSQL, start, end).Scan(&itemDiscounts)
	}()
	go func() {
		defer wg.Done()
		rows, err := db.Query(paymentsSQL, end, start, end, factor, start, end)
		if err != nil {
			errs[3] = err
			return
		}
		defer rows.Close()
		for rows.Next() {
			var p PaymentMethod
			if err := rows.Scan(&p.Method, &p.Count, &p.Total); err != nil {
				errs[3] = err
				return
			}
			p.Total = round6(p.Total)
			payments = append(payments, p)
		}
		errs[3] = rows.Err()
	}()
	go func() {
		defer wg.Done()
		rows, err := db.Query(topProductsSQL, start, end)
		if err != nil {
			errs[4] = err
			return
		}
		defer rows.Close()
		for rows.Next() {
			var p Product
			if err := rows.Scan(&p.ProductID, &p.ProductName, &p.Quantity, &p.Revenue); err != nil {
				errs[4] = err
				return
			}
			p.Revenue = round6(p.Revenue)
			topProducts = append(topProducts, p)
		}
		errs[4] = rows.Err()
	}()
	go func() {
		defer wg.Done()
		rows, err := db.Query(hourlySQL, start, end)
		if err != nil {
			errs[5] = err
			return
		}
		defer rows.Close()
		for rows.Next() {
			var ts string
			var total float64
			if err := rows.Scan(&ts, &total); err != nil {
				errs[5] = err
				return
			}
			ordersCount++
			ordersTotal += total
			at, err := parseDBTime(ts)
			if err != nil {
				continue
			}
			h := at.In(tn.loc).Hour()
			s.SalesByHour[h].Orders++
			s.SalesByHour[h].Sales += total
		}
		errs[5] = rows.Err()
	}()
	wg.Wait()
	for _, err := range errs {
		if err != nil {
			return Stats{}, err
		}
	}
	s.Payments = payments
	s.TopProducts = topProducts
	s.OrdersCount = ordersCount
	s.OrdersTotal = ordersTotal
	s.Refunded = refunded
	s.Net = s.Gross - s.Refunded
	if s.BillCount > 0 {
		s.AverageTicket = s.Net / float64(s.BillCount)
	}
	s.Tax = taxTotal
	s.Discounts = billDiscounts + itemDiscounts
	for i := range s.SalesByHour {
		s.SalesByHour[i].Sales = round6(s.SalesByHour[i].Sales)
	}

	s.OrdersTotal = round6(s.OrdersTotal)
	s.Gross = round6(s.Gross)
	s.Refunded = round6(s.Refunded)
	s.Net = round6(s.Net)
	s.AverageTicket = round6(s.AverageTicket)
	s.Tax = round6(s.Tax)
	s.Discounts = round6(s.Discounts)
	return s, nil
}

func parseDBTime(ts string) (time.Time, error) {
	if len(ts) >= 19 && ts[4] == '-' && ts[10] == ' ' {
		return time.ParseInLocation("2006-01-02 15:04:05", ts[:19], time.UTC)
	}
	return time.Parse(time.RFC3339, ts)
}
