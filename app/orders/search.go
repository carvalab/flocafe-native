package orders

import (
	"fmt"
	"strings"

	"app/internal/fn"
	"app/perm"
	"app/store"
)

func init() {
	fn.Register("app/orders", map[string]any{
		"searchOrders": SearchAs,
	})
}

func SearchAs(actorID string, f Filter, search string) (Page, error) {
	if _, err := perm.Require(actorID, "orders.read"); err != nil {
		return Page{}, err
	}
	return Search(f, search)
}

// searchWhere matches FloCafe's order search: order number, customer name or phone.
const searchWhere = `(o.order_number LIKE ? ESCAPE '\'
	OR EXISTS (SELECT 1 FROM customers c WHERE c.id = o.customer_id AND (
		c.name LIKE ? ESCAPE '\'
		OR c.phone LIKE ? ESCAPE '\'
		OR replace(replace(replace(replace(COALESCE(c.phone,''),' ',''),'-',''),'(',''),')','') LIKE ? ESCAPE '\')))`

func likePattern(s string) string {
	s = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
	return "%" + s + "%"
}

// Search lists orders matching search (order number, customer name or phone).
func Search(f Filter, search string) (Page, error) {
	search = strings.TrimSpace(search)
	if search == "" {
		return List(f)
	}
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
	pattern := likePattern(search)
	digits := strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, search)
	wheres := []string{searchWhere}
	args := []any{pattern, pattern, pattern, pattern}
	if digits != "" && digits != search {
		args[3] = likePattern(digits)
	} else if digits == search {
		args[3] = pattern
	}
	if start != "" {
		wheres = append(wheres, "o.created_at >= ?")
		args = append(args, start)
	}
	if end != "" {
		wheres = append(wheres, "o.created_at < ?")
		args = append(args, end)
	}
	if f.Status != "" {
		wheres = append(wheres, "o.status = ?")
		args = append(args, f.Status)
	}
	if f.TableID != "" {
		wheres = append(wheres, "o.table_id = ?")
		args = append(args, f.TableID)
	}
	if cursorAt != "" {
		wheres = append(wheres, "(o.created_at < ? OR (o.created_at = ? AND o.id < ?))")
		args = append(args, cursorAt, cursorAt, cursorID)
	}
	q := listSelect + " WHERE " + strings.Join(wheres, " AND ") + " ORDER BY o.created_at DESC, o.id DESC LIMIT ?"
	args = append(args, pageLimit(f.Limit)+1)
	db, err := store.Open()
	if err != nil {
		return Page{}, err
	}
	defer db.Close()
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
