// Package kitchen serves the kitchen display: the active tickets for the
// chef's stations, the station display and the item status moves. Rules are
// ported from FloCafe main/routes/kds.ts, main/services/kds.ts and main/db.ts
// (78635ea7).
package kitchen

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"app/flows"
	"app/machine"
	"app/perm"
	"app/store"
)

// KdsVoidedVisibility is how long a voided item stays on the board
// (KDS_VOIDED_ITEM_VISIBILITY_MS, main/db.ts:12502).
const KdsVoidedVisibility = 15 * time.Minute

// ValidStatuses are the KDS statuses (main/routes/kds.ts:516).
var ValidStatuses = []string{"pending", "preparing", "ready", "served"}

type Addon struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Quantity int    `json:"quantity"`
}

type Item struct {
	ID                  int64   `json:"id"`
	OrderID             int64   `json:"orderId"`
	ProductID           string  `json:"productId"`
	ProductName         string  `json:"productName"`
	Quantity            int     `json:"quantity"`
	Status              string  `json:"status"`
	SpecialInstructions string  `json:"specialInstructions"`
	VoidedAt            string  `json:"voidedAt"`
	CategoryID          string  `json:"categoryId"`
	Addons              []Addon `json:"addons"`
}

type Order struct {
	ID               int64  `json:"id"`
	OrderNumber      string `json:"orderNumber"`
	Type             string `json:"type"`
	Status           string `json:"status"`
	TableID          string `json:"tableId"`
	TableName        string `json:"tableName"`
	KitchenStationID string `json:"kitchenStationId"`
	OrderNotes       string `json:"orderNotes"`
	CreatedAt        string `json:"createdAt"`
	Items            []Item `json:"items"`
}

type OrdersView struct {
	Orders []Order        `json:"orders"`
	Counts map[string]int `json:"counts"`
}

type Station struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	CategoryIDs []string `json:"categoryIds"`
	SortOrder   int      `json:"sortOrder"`
	IsActive    bool     `json:"isActive"`
}

type DisplayView struct {
	Station Station `json:"station"`
	Orders  []Order `json:"orders"`
}

// schema says which optional columns this DB has, so the same code runs on a
// v80 DB (no kitchen routing columns) and a v161 DB.
type schema struct {
	requiresKitchen bool // order_items.requires_kitchen
	releaseStatus   bool // orders.release_status
	stationColumn   bool // tables.kitchen_station_id
}

func readSchema(db *sql.DB) schema {
	has := func(table, col string) bool {
		cols, err := store.ColumnSet(db, table)
		return err == nil && cols[col]
	}
	return schema{
		requiresKitchen: has("order_items", "requires_kitchen"),
		releaseStatus:   has("orders", "release_status"),
		stationColumn:   has("tables", "kitchen_station_id"),
	}
}

// reqKitchen is the SQL test for an item that needs kitchen work. A DB without
// the column treats every item as kitchen work (FloCafe default 1, kds.ts:641).
func (s schema) reqKitchen(col string) string {
	if !s.requiresKitchen {
		return "1"
	}
	return "COALESCE(" + col + ",1) = 1"
}

// stationExpr is t.kitchen_station_id, or NULL when the DB has no such column.
func (s schema) stationExpr() string {
	if !s.stationColumn {
		return "NULL"
	}
	return "t.kitchen_station_id"
}

// routingScope mirrors FloCafe's KdsStationRoutingScope (main/db.ts:6195).
type routingScope struct {
	tablelessCategoryIDs   []string
	categoryIDsByStation   map[string][]string
	unrestrictedByStation  map[string]bool
	hasUnrestrictedStation bool
}

type scope struct {
	userCategoryIDs []string
	stationIDs      []string
	routing         routingScope
	schema          schema
}

func isOwnerManager(role string) bool { return role == "owner" || role == "manager" }

// parseCategoryIDs reads a JSON string array column (parseCategoryIds, kds.ts:60).
func parseCategoryIDs(raw sql.NullString) []string {
	if !raw.Valid || strings.TrimSpace(raw.String) == "" {
		return []string{}
	}
	var arr []any
	if err := json.Unmarshal([]byte(raw.String), &arr); err != nil {
		return []string{}
	}
	out := []string{}
	for _, v := range arr {
		if v == nil {
			continue
		}
		if s := strings.TrimSpace(fmt.Sprint(v)); s != "" {
			out = append(out, s)
		}
	}
	return out
}

// expandCategoryIDs adds the children of each category (main/db.ts:6093).
func expandCategoryIDs(db *sql.DB, ids []string) []string {
	seen := map[string]bool{}
	norm := []string{}
	for _, id := range ids {
		id = strings.TrimSpace(id)
		if id != "" && !seen[id] {
			seen[id] = true
			norm = append(norm, id)
		}
	}
	if len(norm) == 0 {
		return []string{}
	}
	placeholders := strings.TrimSuffix(strings.Repeat("?,", len(norm)), ",")
	args := make([]any, len(norm))
	for i, id := range norm {
		args[i] = id
	}
	rows, err := db.Query(`SELECT id FROM categories WHERE deleted_at IS NULL AND parent_id IN (`+placeholders+`)`, args...)
	if err != nil {
		return norm
	}
	defer rows.Close()
	out := append([]string{}, norm...)
	for rows.Next() {
		var id string
		if rows.Scan(&id) == nil && !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	return out
}

// otherStationCategories is the set of categories another active station
// claims (getOtherActiveStationExplicitCategories, main/db.ts:6120).
func otherStationCategories(db *sql.DB, stationID string) map[string]bool {
	out := map[string]bool{}
	rows, err := db.Query(`SELECT category_ids FROM kitchen_stations WHERE is_active = 1 AND id != ?`, stationID)
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var raw sql.NullString
		if rows.Scan(&raw) != nil || !raw.Valid {
			continue
		}
		for _, id := range parseCategoryIDs(raw) {
			out[id] = true
		}
	}
	return out
}

// stationCategoryIDs mirrors getKdsStationCategoryIds (main/db.ts:6150).
func stationCategoryIDs(db *sql.DB, stationIDs []string) []string {
	if len(stationIDs) == 0 {
		return []string{}
	}
	placeholders := strings.TrimSuffix(strings.Repeat("?,", len(stationIDs)), ",")
	args := []any{}
	for _, id := range stationIDs {
		args = append(args, id)
	}
	rows, err := db.Query(`SELECT id, category_ids FROM kitchen_stations WHERE is_active = 1 AND id IN (`+placeholders+`)`, args...)
	if err != nil {
		return []string{}
	}
	type row struct {
		id  string
		raw sql.NullString
	}
	list := []row{}
	for rows.Next() {
		var r row
		if rows.Scan(&r.id, &r.raw) == nil {
			list = append(list, r)
		}
	}
	rows.Close()
	seen := map[string]bool{}
	out := []string{}
	for _, r := range list {
		raw := parseCategoryIDs(r.raw)
		if len(raw) == 0 {
			continue
		}
		excluded := otherStationCategories(db, r.id)
		kept := []string{}
		for _, id := range raw {
			if !excluded[id] {
				kept = append(kept, id)
			}
		}
		for _, id := range expandCategoryIDs(db, kept) {
			if !seen[id] {
				seen[id] = true
				out = append(out, id)
			}
		}
	}
	return out
}

// routingScopeFor mirrors getKdsStationRoutingScope (main/db.ts:6195).
func routingScopeFor(db *sql.DB, stationIDs, userCategoryIDs []string) (routingScope, error) {
	out := routingScope{categoryIDsByStation: map[string][]string{}, unrestrictedByStation: map[string]bool{}}
	if len(stationIDs) == 0 {
		return out, nil
	}
	expandedUser := expandCategoryIDs(db, userCategoryIDs)
	placeholders := strings.TrimSuffix(strings.Repeat("?,", len(stationIDs)), ",")
	args := []any{}
	for _, id := range stationIDs {
		args = append(args, id)
	}
	rows, err := db.Query(`SELECT id, category_ids FROM kitchen_stations WHERE is_active = 1 AND id IN (`+placeholders+`)`, args...)
	if err != nil {
		return out, err
	}
	stored := map[string]sql.NullString{}
	for rows.Next() {
		var id string
		var raw sql.NullString
		if err := rows.Scan(&id, &raw); err != nil {
			rows.Close()
			return out, err
		}
		stored[id] = raw
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return out, err
	}
	rows.Close()
	tableless := map[string]bool{}
	for _, stationID := range stationIDs {
		raw, ok := stored[stationID]
		if !ok {
			// An inactive or unknown station allows nothing.
			out.categoryIDsByStation[stationID] = nil
			continue
		}
		var parsed []any
		if raw.Valid && strings.TrimSpace(raw.String) != "" {
			if json.Unmarshal([]byte(raw.String), &parsed) != nil {
				return routingScope{}, errors.New("Could not load station permissions")
			}
		}
		rawIDs := []string{}
		for _, v := range parsed {
			if v != nil {
				rawIDs = append(rawIDs, fmt.Sprint(v))
			}
		}
		excluded := otherStationCategories(db, stationID)
		kept := []string{}
		for _, id := range rawIDs {
			if !excluded[id] {
				kept = append(kept, id)
			}
		}
		stationCats := expandCategoryIDs(db, kept)
		allowed := []string{}
		switch {
		case len(stationCats) > 0:
			for _, id := range stationCats {
				if len(expandedUser) == 0 || contains(expandedUser, id) {
					allowed = append(allowed, id)
				}
			}
		case len(expandedUser) > 0:
			allowed = append(allowed, expandedUser...)
		default:
			out.unrestrictedByStation[stationID] = true
			out.hasUnrestrictedStation = true
			out.categoryIDsByStation[stationID] = nil
			continue
		}
		out.categoryIDsByStation[stationID] = allowed
		for _, id := range allowed {
			tableless[id] = true
		}
	}
	for id := range tableless {
		out.tablelessCategoryIDs = append(out.tablelessCategoryIDs, id)
	}
	return out, nil
}

func contains(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

// stationItemAllowed mirrors isKdsStationItemAllowed (main/db.ts:6262).
func stationItemAllowed(stationIDs, stationCategories []string, orderStation string,
	itemCategory string, orderStationAllowed []string, orderStationKnown, hasUnrestricted bool) bool {
	if len(stationIDs) == 0 {
		return true
	}
	if orderStation != "" {
		if !contains(stationIDs, orderStation) {
			return false
		}
		if !orderStationKnown || orderStationAllowed == nil {
			return true
		}
		return itemCategory != "" && contains(orderStationAllowed, itemCategory)
	}
	return hasUnrestricted || (itemCategory != "" && contains(stationCategories, itemCategory))
}

func userStationIDs(db *sql.DB, userID string) ([]string, error) {
	rows, err := db.Query(`SELECT su.station_id FROM station_users su
		JOIN kitchen_stations ks ON ks.id = su.station_id
		WHERE su.user_id = ? AND ks.is_active = 1`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []string{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

func hasStationAssignments(db *sql.DB, userID string) (bool, error) {
	var configured int
	var assigned int
	err := db.QueryRow(`SELECT COALESCE(station_assignments_configured,0),
		(SELECT COUNT(*) FROM station_users WHERE user_id = ?) FROM users WHERE id = ?`, userID, userID).
		Scan(&configured, &assigned)
	if err == sql.ErrNoRows {
		return false, errors.New("User account is not active")
	}
	if err != nil {
		return false, err
	}
	return configured == 1 || assigned > 0, nil
}

// loadScope resolves the chef's categories, stations and routing scope the way
// the KDS routes do (main/routes/kds.ts:60-73,116-144).
func loadScope(db *sql.DB, a perm.Actor) (scope, error) {
	var categoryIDs sql.NullString
	var active int
	if err := db.QueryRow(`SELECT category_ids, is_active FROM users WHERE id = ?`, a.ID).Scan(&categoryIDs, &active); err != nil {
		return scope{}, err
	}
	if active != 1 {
		return scope{}, errors.New("User account is not active")
	}
	s := scope{schema: readSchema(db)}
	if !isOwnerManager(a.Role) {
		s.userCategoryIDs = expandCategoryIDs(db, parseCategoryIDs(categoryIDs))
	}
	stations, err := userStationIDs(db, a.ID)
	if err != nil {
		return scope{}, err
	}
	assigned, err := hasStationAssignments(db, a.ID)
	if err != nil {
		return scope{}, err
	}
	if assigned && len(stations) == 0 {
		return scope{}, errors.New("No active kitchen station is assigned to this user")
	}
	s.stationIDs = stations
	if s.routing, err = routingScopeFor(db, stations, s.userCategoryIDs); err != nil {
		return scope{}, err
	}
	return s, nil
}

// activeOrdersSQL is FloCafe's ACTIVE_RELEASED_KDS_ORDER_IDS_SQL (main/db.ts:12518).
// A DB without the v161 columns has no release or kitchen-work split, so every
// open order is active.
func activeOrdersSQL(sc schema) string {
	if !sc.releaseStatus && !sc.requiresKitchen {
		return `SELECT id FROM orders WHERE status IN ('pending','preparing','ready','served')
			UNION
			SELECT o.id FROM orders o JOIN order_items oi ON oi.order_id = o.id
			WHERE oi.status NOT IN ('served','completed','cancelled','void_adjustment','refunded')
			AND o.status NOT IN ('pending','preparing','ready','served','cancelled')`
	}
	req := sc.reqKitchen("kitchen_oi.requires_kitchen")
	reqReady := "ready_oi.requires_kitchen = 0"
	if !sc.requiresKitchen {
		reqReady = "0"
	}
	voided := "oi.status != 'voided' OR oi.voided_at IS NULL OR oi.voided_at > datetime('now','-" +
		fmt.Sprint(int(KdsVoidedVisibility/time.Minute)) + " minutes')"
	return `SELECT o.id FROM orders o
		WHERE o.release_status = 'released' AND o.status IN ('pending','preparing','ready','served')
		AND (EXISTS (SELECT 1 FROM order_items kitchen_oi WHERE kitchen_oi.order_id = o.id AND ` + req + `)
			OR NOT EXISTS (SELECT 1 FROM order_items ready_oi WHERE ready_oi.order_id = o.id AND ` + reqReady + `))
		UNION
		SELECT o.id FROM orders o JOIN order_items oi ON oi.order_id = o.id
		WHERE o.status NOT IN ('pending','preparing','ready','served','cancelled')
		AND ` + sc.reqKitchen("oi.requires_kitchen") + `
		AND oi.status NOT IN ('served','completed','cancelled','void_adjustment','refunded')
		AND (` + voided + `)`
}

func voidedVisible(voidedAt sql.NullString, now time.Time) bool {
	if !voidedAt.Valid || strings.TrimSpace(voidedAt.String) == "" {
		return true
	}
	t, err := time.ParseInLocation("2006-01-02 15:04:05", strings.TrimSpace(voidedAt.String), time.Local)
	if err != nil {
		return true
	}
	return now.Sub(t) < KdsVoidedVisibility
}

// addons loads the snapshots of the selected addons for a set of items.
func addons(db *sql.DB, itemIDs []int64) (map[int64][]Addon, error) {
	out := map[int64][]Addon{}
	if len(itemIDs) == 0 {
		return out, nil
	}
	placeholders := strings.TrimSuffix(strings.Repeat("?,", len(itemIDs)), ",")
	args := make([]any, len(itemIDs))
	for i, id := range itemIDs {
		args[i] = id
	}
	rows, err := db.Query(`SELECT order_item_id, COALESCE(addon_id,''), addon_name, COALESCE(quantity,1)
		FROM order_item_addons WHERE order_item_id IN (`+placeholders+`) ORDER BY id`, args...)
	if err != nil {
		return out, nil
	}
	defer rows.Close()
	for rows.Next() {
		var itemID int64
		var a Addon
		if rows.Scan(&itemID, &a.ID, &a.Name, &a.Quantity) == nil {
			out[itemID] = append(out[itemID], a)
		}
	}
	return out, nil
}

type itemRow struct {
	Item
	voided          sql.NullString
	RequiresKitchen bool
}

// loadItems reads the kitchen lines of the given orders.
func loadItems(db *sql.DB, sc schema, orderIDs []int64) (map[int64][]itemRow, error) {
	out := map[int64][]itemRow{}
	if len(orderIDs) == 0 {
		return out, nil
	}
	placeholders := strings.TrimSuffix(strings.Repeat("?,", len(orderIDs)), ",")
	args := []any{}
	for _, id := range orderIDs {
		args = append(args, id)
	}
	reqExpr := "1"
	if sc.requiresKitchen {
		reqExpr = "COALESCE(oi.requires_kitchen,1)"
	}
	q := `SELECT oi.id, oi.order_id, COALESCE(oi.product_id,''), COALESCE(oi.product_name,''),
		COALESCE(oi.quantity,1), COALESCE(oi.status,'pending'), COALESCE(oi.special_instructions,''),
		oi.voided_at, COALESCE(p.category_id,''), ` + reqExpr + `
		FROM order_items oi LEFT JOIN products p ON p.id = oi.product_id
		WHERE oi.order_id IN (` + placeholders + `) AND ` + sc.reqKitchen("oi.requires_kitchen") + `
		ORDER BY oi.order_id, oi.created_at ASC`
	rows, err := db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var r itemRow
		if err := rows.Scan(&r.ID, &r.OrderID, &r.ProductID, &r.ProductName, &r.Quantity,
			&r.Status, &r.SpecialInstructions, &r.voided, &r.CategoryID, &r.RequiresKitchen); err != nil {
			return nil, err
		}
		r.VoidedAt = r.voided.String
		out[r.OrderID] = append(out[r.OrderID], r)
	}
	return out, rows.Err()
}

func (s scope) itemVisible(it itemRow, orderStation string, now time.Time) bool {
	if it.Status == "void_adjustment" || it.Status == "completed" || it.Status == "cancelled" || it.Status == "refunded" {
		return false
	}
	if it.Status == "voided" && !voidedVisible(it.voided, now) {
		return false
	}
	if len(s.userCategoryIDs) > 0 && !contains(s.userCategoryIDs, it.CategoryID) {
		return false
	}
	var stationAllowed []string
	known := false
	if orderStation != "" {
		if list, ok := s.routing.categoryIDsByStation[orderStation]; ok {
			stationAllowed = list
			known = true
		}
	}
	return stationItemAllowed(s.stationIDs, s.routing.tablelessCategoryIDs, orderStation, it.CategoryID,
		stationAllowed, known, s.routing.hasUnrestrictedStation)
}

// stationFilter builds the station clause of the KDS orders query
// (main/routes/kds.ts:177-190).
func (s scope) stationFilter(alias string) (string, []any) {
	if len(s.stationIDs) == 0 {
		return "", nil
	}
	args := []any{}
	in := strings.TrimSuffix(strings.Repeat("?,", len(s.stationIDs)), ",")
	for _, id := range s.stationIDs {
		args = append(args, id)
	}
	clause := " AND (" + alias + " IN (" + in + ")"
	if len(s.routing.tablelessCategoryIDs) > 0 {
		catIn := strings.TrimSuffix(strings.Repeat("?,", len(s.routing.tablelessCategoryIDs)), ",")
		clause += ` OR EXISTS (SELECT 1 FROM order_items routed_oi JOIN products routed_p ON routed_p.id = routed_oi.product_id
			WHERE routed_oi.order_id = o.id AND ` + s.schema.reqKitchen("routed_oi.requires_kitchen") + ` AND ` + s.schema.stationExpr() + ` IS NULL
			AND routed_p.category_id IN (` + catIn + `))`
		for _, id := range s.routing.tablelessCategoryIDs {
			args = append(args, id)
		}
	}
	if s.routing.hasUnrestrictedStation {
		clause += " OR " + s.schema.stationExpr() + " IS NULL"
	}
	return clause + ")", args
}

func loadActiveOrders(db *sql.DB, s scope) ([]Order, error) {
	station := s.schema.stationExpr()
	q := `WITH active_ids AS (` + activeOrdersSQL(s.schema) + `)
		SELECT o.id, COALESCE(o.order_number,''), COALESCE(o.type,''), COALESCE(o.status,''),
		COALESCE(o.table_id,''), COALESCE(t.number,''), COALESCE(` + station + `,''),
		COALESCE(o.special_instructions,''), COALESCE(o.created_at,'')
		FROM orders o LEFT JOIN tables t ON o.table_id = t.id
		WHERE o.id IN active_ids`
	clause, args := s.stationFilter(station)
	q += clause + " ORDER BY o.created_at ASC"
	rows, err := db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Order{}
	for rows.Next() {
		o := Order{Items: []Item{}}
		if err := rows.Scan(&o.ID, &o.OrderNumber, &o.Type, &o.Status, &o.TableID, &o.TableName,
			&o.KitchenStationID, &o.OrderNotes, &o.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, o)
	}
	return out, rows.Err()
}

func attach(db *sql.DB, orders []Order) ([]Order, error) {
	ids := []int64{}
	for _, o := range orders {
		ids = append(ids, o.ID)
	}
	itemIDs := []int64{}
	for i := range orders {
		for _, it := range orders[i].Items {
			itemIDs = append(itemIDs, it.ID)
		}
	}
	byItem, err := addons(db, itemIDs)
	if err != nil {
		return nil, err
	}
	for i := range orders {
		for j := range orders[i].Items {
			if a, ok := byItem[orders[i].Items[j].ID]; ok {
				orders[i].Items[j].Addons = a
			} else {
				orders[i].Items[j].Addons = []Addon{}
			}
		}
	}
	return orders, nil
}

// ListOrders returns the active kitchen tickets for the chef's stations
// (GET /api/kds/orders, main/routes/kds.ts:114).
func ListOrders(db *sql.DB, a perm.Actor) (OrdersView, error) {
	s, err := loadScope(db, a)
	if err != nil {
		return OrdersView{}, err
	}
	orders, err := loadActiveOrders(db, s)
	if err != nil {
		return OrdersView{}, err
	}
	ids := []int64{}
	for _, o := range orders {
		ids = append(ids, o.ID)
	}
	items, err := loadItems(db, s.schema, ids)
	if err != nil {
		return OrdersView{}, err
	}
	now := time.Now()
	kept := []Order{}
	for _, o := range orders {
		visible := []Item{}
		for _, it := range items[o.ID] {
			if s.itemVisible(it, o.KitchenStationID, now) {
				visible = append(visible, it.Item)
			}
		}
		if len(visible) > 0 {
			o.Items = visible
			kept = append(kept, o)
		}
	}
	kept, err = attach(db, kept)
	if err != nil {
		return OrdersView{}, err
	}
	counts := map[string]int{}
	for _, o := range kept {
		for _, it := range o.Items {
			counts[it.Status]++
		}
	}
	return OrdersView{Orders: kept, Counts: counts}, nil
}

// GetDisplay returns one station's board (GET /api/kds/display, main/routes/kds.ts:387).
func GetDisplay(db *sql.DB, a perm.Actor, stationID string) (DisplayView, error) {
	stationID = strings.TrimSpace(stationID)
	if stationID == "" {
		return DisplayView{}, errors.New("station_id is required")
	}
	s, err := loadScope(db, a)
	if err != nil {
		return DisplayView{}, err
	}
	var st Station
	var categories sql.NullString
	var active int
	err = db.QueryRow(`SELECT id, name, COALESCE(description,''), category_ids, COALESCE(sort_order,0), is_active
		FROM kitchen_stations WHERE id = ? AND is_active = 1`, stationID).
		Scan(&st.ID, &st.Name, &st.Description, &categories, &st.SortOrder, &active)
	if err == sql.ErrNoRows {
		return DisplayView{}, errors.New("Kitchen station not found")
	}
	if err != nil {
		return DisplayView{}, err
	}
	st.IsActive = active == 1
	st.CategoryIDs = parseCategoryIDs(categories)
	if len(s.stationIDs) > 0 && !contains(s.stationIDs, stationID) {
		return DisplayView{}, errors.New("You are not assigned to this kitchen station")
	}
	stationCats := stationCategoryIDs(db, []string{stationID})
	if len(s.userCategoryIDs) > 0 && len(stationCats) > 0 {
		ok := false
		for _, id := range stationCats {
			if contains(s.userCategoryIDs, id) {
				ok = true
				break
			}
		}
		if !ok {
			return DisplayView{}, errors.New("You are not assigned to this kitchen station")
		}
	}
	itemCats := stationCats
	switch {
	case len(stationCats) == 0 && len(s.userCategoryIDs) > 0:
		itemCats = s.userCategoryIDs
	case len(s.userCategoryIDs) > 0:
		filtered := []string{}
		for _, id := range stationCats {
			if contains(s.userCategoryIDs, id) {
				filtered = append(filtered, id)
			}
		}
		itemCats = filtered
	}
	if len(s.userCategoryIDs) > 0 {
		// projectKdsStation narrows the station's categories to the chef's own.
		kept := []string{}
		for _, id := range st.CategoryIDs {
			if contains(s.userCategoryIDs, id) {
				kept = append(kept, id)
			}
		}
		st.CategoryIDs = kept
	}

	args := []any{}
	q := `SELECT oi.id, oi.order_id, COALESCE(oi.product_id,''), COALESCE(oi.product_name,''),
		COALESCE(oi.quantity,1), COALESCE(oi.status,'pending'), COALESCE(oi.special_instructions,''),
		oi.voided_at, COALESCE(p.category_id,''), COALESCE(o.order_number,''), COALESCE(o.type,''),
		COALESCE(o.status,''), COALESCE(o.table_id,''), COALESCE(t.number,''),
		COALESCE(o.special_instructions,''), COALESCE(o.created_at,'')
		FROM order_items oi JOIN orders o ON oi.order_id = o.id
		LEFT JOIN tables t ON o.table_id = t.id
		LEFT JOIN products p ON p.id = oi.product_id
		WHERE oi.status NOT IN ('completed','cancelled','served','void_adjustment','refunded')
		AND ` + s.schema.reqKitchen("oi.requires_kitchen") + `
		AND (oi.status != 'voided' OR oi.voided_at IS NULL OR oi.voided_at > datetime('now','-` +
		fmt.Sprint(int(KdsVoidedVisibility/time.Minute)) + ` minutes'))
		AND o.status != 'cancelled'`
	if s.schema.releaseStatus {
		q += ` AND COALESCE(o.release_status,'released') = 'released'`
	}
	station := s.schema.stationExpr()
	clause := " AND (" + station + " = ?"
	args = append(args, stationID)
	if len(itemCats) > 0 {
		catIn := strings.TrimSuffix(strings.Repeat("?,", len(itemCats)), ",")
		clause += ` OR EXISTS (SELECT 1 FROM products routed_p WHERE ` + station + ` IS NULL
			AND routed_p.id = oi.product_id AND routed_p.category_id IN (` + catIn + `))`
		for _, id := range itemCats {
			args = append(args, id)
		}
	} else if len(itemCats) == 0 && len(s.userCategoryIDs) > 0 && len(stationCats) == 0 {
		clause += ` OR ` + station + ` IS NULL`
	}
	q += clause + ")"
	if len(itemCats) > 0 {
		catIn := strings.TrimSuffix(strings.Repeat("?,", len(itemCats)), ",")
		q += ` AND EXISTS (SELECT 1 FROM products p2 WHERE p2.id = oi.product_id AND p2.category_id IN (` + catIn + `))`
		for _, id := range itemCats {
			args = append(args, id)
		}
	}
	q += ` ORDER BY oi.created_at ASC`

	rows, err := db.Query(q, args...)
	if err != nil {
		return DisplayView{}, err
	}
	defer rows.Close()
	now := time.Now()
	byOrder := map[int64]int{}
	out := DisplayView{Station: st, Orders: []Order{}}
	for rows.Next() {
		var it Item
		var oid int64
		var o Order
		var voided sql.NullString
		if err := rows.Scan(&it.ID, &oid, &it.ProductID, &it.ProductName, &it.Quantity, &it.Status,
			&it.SpecialInstructions, &voided, &it.CategoryID, &o.OrderNumber, &o.Type, &o.Status,
			&o.TableID, &o.TableName, &o.OrderNotes, &o.CreatedAt); err != nil {
			return DisplayView{}, err
		}
		it.VoidedAt = voided.String
		if it.Status == "voided" && !voidedVisible(voided, now) {
			continue
		}
		if len(s.userCategoryIDs) > 0 && !contains(s.userCategoryIDs, it.CategoryID) {
			continue
		}
		it.OrderID = oid
		idx, ok := byOrder[oid]
		if !ok {
			o.ID = oid
			o.Items = []Item{}
			out.Orders = append(out.Orders, o)
			idx = len(out.Orders) - 1
			byOrder[oid] = idx
		}
		out.Orders[idx].Items = append(out.Orders[idx].Items, it)
	}
	if err := rows.Err(); err != nil {
		return DisplayView{}, err
	}
	attached, err := attach(db, out.Orders)
	if err != nil {
		return DisplayView{}, err
	}
	out.Orders = attached
	return out, nil
}

// UpdateItemStatus moves one item through the Item flow, like FloCafe's
// PATCH /api/kds/items/:id/status (main/routes/kds.ts:508). expectedStatus,
// when set, refuses the move if another screen changed the item first.
func UpdateItemStatus(db *sql.DB, a perm.Actor, itemID int64, status, expectedStatus string) (Item, error) {
	if status == "" {
		return Item{}, errors.New("Status is required")
	}
	if !contains(ValidStatuses, status) {
		return Item{}, fmt.Errorf("Invalid status. Use: %s", strings.Join(ValidStatuses, ", "))
	}
	if expectedStatus != "" && !contains(ValidStatuses, expectedStatus) {
		return Item{}, fmt.Errorf("Invalid expected status. Use: %s", strings.Join(ValidStatuses, ", "))
	}
	s, err := loadScope(db, a)
	if err != nil {
		return Item{}, err
	}
	events := map[string]string{
		"pending":   "reset_pending",
		"preparing": "start_preparing",
		"ready":     "mark_ready",
		"served":    "serve",
	}
	tx, err := db.BeginTx(context.Background(), nil)
	if err != nil {
		return Item{}, err
	}
	defer flows.Rollback(tx)

	var it itemRow
	var orderID int64
	var orderStation sql.NullString
	var productCategory sql.NullString
	err = tx.QueryRow(`SELECT oi.id, oi.order_id, COALESCE(oi.product_id,''), COALESCE(oi.product_name,''),
		COALESCE(oi.quantity,1), COALESCE(oi.status,'pending'), COALESCE(oi.special_instructions,''),
		oi.voided_at, `+s.schema.reqKitchen("oi.requires_kitchen")+`
		FROM order_items oi WHERE oi.id = ?`, itemID).
		Scan(&it.ID, &orderID, &it.ProductID, &it.ProductName, &it.Quantity, &it.Status,
			&it.SpecialInstructions, &it.voided, &it.RequiresKitchen)
	if err == sql.ErrNoRows {
		return Item{}, errors.New("Order item not found")
	}
	if err != nil {
		return Item{}, err
	}
	it.OrderID = orderID
	// main/routes/kds.ts:599-614
	switch it.Status {
	case "voided":
		return Item{}, errors.New("This item has been voided and can no longer be updated")
	case "void_adjustment":
		return Item{}, errors.New("This bill adjustment cannot be updated from KDS")
	case "completed", "cancelled", "refunded":
		return Item{}, errors.New("This terminal item cannot be updated from KDS")
	}
	if err := tx.QueryRow(`SELECT category_id FROM products WHERE id = ?`, it.ProductID).Scan(&productCategory); err != nil && err != sql.ErrNoRows {
		return Item{}, err
	}
	it.CategoryID = productCategory.String
	// main/routes/kds.ts:606-614
	if len(s.userCategoryIDs) > 0 && !contains(s.userCategoryIDs, it.CategoryID) {
		return Item{}, errors.New("Not authorized to update this item")
	}
	// main/routes/kds.ts:615-628, db.ts:12539
	var release sql.NullString
	if s.schema.releaseStatus {
		err = tx.QueryRow(`SELECT release_status FROM orders WHERE id = ?`, orderID).Scan(&release)
		if err == sql.ErrNoRows {
			return Item{}, errors.New("Order item is not attached to an order")
		}
		if err != nil {
			return Item{}, err
		}
		if release.Valid && release.String != "" && release.String != "released" {
			return Item{}, errors.New("Scheduled order has not been released to the kitchen yet")
		}
	} else {
		var id int64
		err = tx.QueryRow(`SELECT id FROM orders WHERE id = ?`, orderID).Scan(&id)
		if err == sql.ErrNoRows {
			return Item{}, errors.New("Order item is not attached to an order")
		}
		if err != nil {
			return Item{}, err
		}
	}
	// main/routes/kds.ts:618-634
	if s.schema.stationColumn {
		var st sql.NullString
		if err := tx.QueryRow(`SELECT t.kitchen_station_id FROM orders o LEFT JOIN tables t ON t.id = o.table_id WHERE o.id = ?`, orderID).Scan(&st); err != nil && err != sql.ErrNoRows {
			return Item{}, err
		}
		orderStation = st
	}
	if len(s.stationIDs) > 0 {
		var allowed []string
		known := false
		if orderStation.String != "" {
			if list, ok := s.routing.categoryIDsByStation[orderStation.String]; ok {
				allowed, known = list, true
			}
		}
		if !stationItemAllowed(s.stationIDs, s.routing.tablelessCategoryIDs, orderStation.String, it.CategoryID,
			allowed, known, s.routing.hasUnrestrictedStation) {
			return Item{}, errors.New("Not authorized to update this item")
		}
	}
	// main/routes/kds.ts:635-637
	if !it.RequiresKitchen {
		return Item{}, errors.New("Ready-made items do not go through the kitchen and cannot be updated from KDS")
	}
	// PATCH expected_status (main/routes/kds.ts:649-659)
	if expectedStatus != "" && it.Status != expectedStatus {
		return Item{}, errConflict
	}
	ctx := flows.ItemCtx{RequiresKitchen: true, ParentReleased: true, CanKitchenUpdate: true}
	if _, _, err := flows.Move(context.Background(), tx, flows.ItemFlow, itemID, ctx, machine.Event{Name: events[status]}); err != nil {
		var refusal *machine.RefusalError
		if errors.As(err, &refusal) && refusal.Code() == "stale_state" {
			return Item{}, errConflict
		}
		return Item{}, err
	}
	// main/routes/kds.ts:661-673, in the item move's own transaction.
	if err := recordItemStatusChange(tx, orderID, itemID, it.ProductName, it.Status, status, a.ID); err != nil {
		return Item{}, err
	}
	it.Status = status
	// main/routes/kds.ts:666-670: the parent order follows its items.
	parentReleased := !s.schema.releaseStatus || !release.Valid || release.String == "" || release.String == "released"
	if _, err := flows.ReconcileOrderStatusFromItems(context.Background(), tx, orderID, parentReleased); err != nil {
		return Item{}, err
	}
	// main/routes/kds.ts:671-674: a served item may close a paid order.
	if status == "served" {
		if _, err := completeSettledReleasedOrderIfServed(tx, s.schema, orderID, store.NowDB()); err != nil {
			return Item{}, err
		}
	}
	if err := flows.Commit(tx); err != nil {
		return Item{}, err
	}
	return it.Item, nil
}

var errConflict = errors.New("Item status changed; refresh and try again")
