// Package payments manages FloCafe's custom payment methods table.
package payments

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"app/store"
)

type Method struct {
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	Active     bool   `json:"active"`
	SortOrder  int    `json:"sortOrder"`
	UsageCount int    `json:"usageCount"`
}

type MethodInput struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	Active    bool   `json:"active"`
	SortOrder int    `json:"sortOrder"`
}

var reservedNames = map[string]bool{
	"cash": true, "card": true, "loyalty": true, "loyalty wallet": true, "wallet": true,
}

func normalizeName(raw string) (string, error) {
	name := strings.Join(strings.Fields(raw), " ")
	if n := utf8.RuneCountInString(name); n < 1 || n > 60 {
		return "", fmt.Errorf("Name must be between 1 and 60 characters")
	}
	if reservedNames[strings.ToLower(name)] {
		return "", fmt.Errorf("That name is reserved by a built-in payment method")
	}
	return name, nil
}

// List returns all custom payment methods, active and hidden, with usage counts.
func List() ([]Method, error) {
	db, err := store.Open()
	if err != nil {
		return nil, err
	}
	defer db.Close()
	return listMethods(db)
}

// GetActive returns one enabled custom payment method by id.
func GetActive(id int64) (Method, error) {
	db, err := store.Open()
	if err != nil {
		return Method{}, err
	}
	defer db.Close()
	return getActiveMethod(db, id)
}

// Save creates a method when ID is zero and updates it otherwise.
func Save(in MethodInput) (Method, error) {
	name, err := normalizeName(in.Name)
	if err != nil {
		return Method{}, err
	}
	if in.SortOrder < 0 {
		return Method{}, fmt.Errorf("Invalid sort order")
	}
	db, err := store.Open()
	if err != nil {
		return Method{}, err
	}
	defer db.Close()
	dup, err := nameTaken(db, name, in.ID)
	if err != nil {
		return Method{}, err
	}
	if dup {
		return Method{}, fmt.Errorf("A payment method with this name already exists")
	}
	if in.ID == 0 {
		id, err := insertMethod(db, name, in.Active)
		if err != nil {
			return Method{}, err
		}
		return methodByID(db, id)
	}
	found, err := methodExists(db, in.ID)
	if err != nil {
		return Method{}, err
	}
	if !found {
		return Method{}, fmt.Errorf("Payment method not found")
	}
	if err := updateMethod(db, in.ID, name, in.Active, in.SortOrder); err != nil {
		return Method{}, err
	}
	return methodByID(db, in.ID)
}

// Delete removes an unused method; FloCafe keeps methods that have recorded payments.
func Delete(id int64) error {
	db, err := store.Open()
	if err != nil {
		return err
	}
	defer db.Close()
	found, err := methodExists(db, id)
	if err != nil {
		return err
	}
	if !found {
		return fmt.Errorf("Payment method not found")
	}
	used, err := usageCount(db, id)
	if err != nil {
		return err
	}
	if used > 0 {
		word := "payments"
		if used == 1 {
			word = "payment"
		}
		return fmt.Errorf("This method has %d recorded %s. Hide it instead.", used, word)
	}
	return deleteMethod(db, id)
}
