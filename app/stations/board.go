package stations

import (
	"database/sql"
	"errors"
	"slices"
)

// Board says which order items a kitchen display shows: the items of its
// stations, within the chef's own categories (main/services/kds-station-scope.ts).
type Board struct {
	router          *router
	stationIDs      []string
	userCategoryIDs []string
}

// LoadBoard reads the routing once. No stations means every item; no user
// categories means no limit of the chef's own.
func LoadBoard(db *sql.DB, stationIDs, userCategoryIDs []string) (Board, error) {
	r, err := loadRouter(db)
	if err != nil {
		return Board{}, err
	}
	b := Board{router: r, userCategoryIDs: userCategoryIDs}
	return b.For(stationIDs...)
}

// For is the same board for other stations.
func (b Board) For(stationIDs ...string) (Board, error) {
	b.stationIDs = stationIDs
	for _, id := range stationIDs {
		if s := b.router.byID(id); s != nil && s.mode == ModeSelected && s.malformed {
			return Board{}, errors.New("Could not load station permissions")
		}
	}
	return b, nil
}

func (r *router) byID(id string) *station {
	for _, s := range r.stations {
		if s.id == id {
			return s
		}
	}
	return nil
}

// Shows reports whether the item is on the board (isKdsStationItemAllowed).
// orderStationID is the station of the order's table, "" when it has none.
func (b Board) Shows(orderStationID, productID, categoryID string) bool {
	if len(b.userCategoryIDs) > 0 && !slices.Contains(b.userCategoryIDs, categoryID) {
		return false
	}
	if len(b.stationIDs) == 0 {
		return true
	}
	if orderStationID != "" {
		return slices.Contains(b.stationIDs, orderStationID) && b.takes(orderStationID, true, productID, categoryID)
	}
	return slices.ContainsFunc(b.stationIDs, func(id string) bool { return b.takes(id, false, productID, categoryID) })
}

func (b Board) takes(stationID string, ownTable bool, productID, categoryID string) bool {
	r := b.router
	s := r.byID(stationID)
	switch {
	case s == nil:
		return true
	case s.mode == ModeSelected:
		return slices.Contains(s.productIDs, productID) || r.holds(s, categoryID, true) || r.backsUp(s, productID, categoryID)
	case s.savedMode == ModeRest && !ownTable:
		// Only a saved "everything else" leaves picked items out; an older station
		// without categories keeps showing all.
		return !r.picked(productID, categoryID) || r.backsUp(s, productID, categoryID)
	}
	return true
}

// SharesCategory reports whether a chef limited to categories has any of the
// station's (main/routes/kds.ts:407-414).
func (b Board) SharesCategory(stationID string) bool {
	s := b.router.byID(stationID)
	if len(b.userCategoryIDs) == 0 || s == nil || s.mode != ModeSelected || len(s.categoryIDs) == 0 {
		return true
	}
	return slices.ContainsFunc(b.userCategoryIDs, func(id string) bool {
		return b.router.holds(s, id, true) || b.router.backsUp(s, "", id)
	})
}

// holds reports whether the station picked the category or its parent. With
// respectOthers, a subcategory that another station picked by name is not included.
func (r *router) holds(s *station, categoryID string, respectOthers bool) bool {
	if categoryID == "" {
		return false
	}
	if slices.Contains(s.categoryIDs, categoryID) {
		return true
	}
	c := r.categories[categoryID]
	if c.parent == "" || c.deleted || !slices.Contains(s.categoryIDs, c.parent) {
		return false
	}
	return !respectOthers || !slices.ContainsFunc(r.selecting(), func(o *station) bool {
		return o != s && slices.Contains(o.categoryIDs, categoryID)
	})
}

func (r *router) picked(productID, categoryID string) bool {
	return slices.ContainsFunc(r.selecting(), func(s *station) bool {
		return slices.Contains(s.productIDs, productID) || r.holds(s, categoryID, false)
	})
}

// backsUp reports whether s prints the item for a station that picked it but
// cannot print (backupProductIdsByStation, main/services/station-routing.ts:176).
func (r *router) backsUp(s *station, productID, categoryID string) bool {
	if s.mode == ModeAll || s.printer == nil {
		return false
	}
	parent := r.categories[categoryID].parent
	return slices.ContainsFunc(r.selecting(), func(o *station) bool {
		return o.printer == nil && (slices.Contains(o.productIDs, productID) ||
			slices.Contains(o.categoryIDs, categoryID) || (parent != "" && slices.Contains(o.categoryIDs, parent)))
	}) && slices.Contains(r.route(productID, categoryID), s)
}
