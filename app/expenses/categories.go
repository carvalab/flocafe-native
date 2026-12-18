package expenses

import (
	"fmt"
	"strings"
	"time"

	"app/store"
)

// Context reports the store currency and business date for expense entry.
func GetContext() (Context, error) {
	db, err := store.Open()
	if err != nil {
		return Context{}, err
	}
	defer db.Close()
	currency, symbol, tz, dayStart, decimals := storeSettings(db)
	day := businessDate(tz, dayStart)
	weekStart := day
	if t, err := time.Parse("2006-01-02", day); err == nil {
		weekStart = t.AddDate(0, 0, -6).Format("2006-01-02")
	}
	return Context{CurrencyCode: currency, CurrencySymbol: symbol, Decimals: decimals, BusinessDate: day, MonthStart: day[:8] + "01", WeekStart: weekStart}, nil
}

// ListCategories returns active categories, or all with inactive ones first.
func ListCategories(includeInactive bool) (CategoryList, error) {
	db, err := store.Open()
	if err != nil {
		return CategoryList{}, err
	}
	defer db.Close()
	if err := EnsureSchema(db); err != nil {
		return CategoryList{}, err
	}
	list, truncated, err := listCategoryRows(db, includeInactive)
	if err != nil {
		return CategoryList{}, err
	}
	return CategoryList{Categories: list, Truncated: truncated}, nil
}

// SaveCategory creates a category when ID is empty and edits it otherwise.
func SaveCategory(in CategoryInput) (Category, error) {
	name, err := requireText(in.Name, "name", maxCategoryName)
	if err != nil {
		return Category{}, err
	}
	nameKey := strings.ToLower(name)
	db, err := store.Open()
	if err != nil {
		return Category{}, err
	}
	defer db.Close()
	if err := EnsureSchema(db); err != nil {
		return Category{}, err
	}
	actor, err := defaultActorID(db)
	if err != nil {
		return Category{}, err
	}
	taken, err := categoryNameTaken(db, nameKey, in.ID)
	if err != nil {
		return Category{}, err
	}
	if taken {
		return Category{}, fmt.Errorf("An expense category with this name already exists")
	}
	now := store.NowDB()
	if in.ID == "" {
		id := newID("expcat_")
		if err := insertCategory(db, id, name, nameKey, actor, now, in.Active); err != nil {
			return Category{}, err
		}
		return getCategoryRow(db, id)
	}
	c, err := getCategoryRow(db, in.ID)
	if err != nil {
		return Category{}, err
	}
	if err := updateCategoryRow(db, in.ID, name, nameKey, actor, now, in.Active, name != c.Name); err != nil {
		return Category{}, err
	}
	return getCategoryRow(db, in.ID)
}
