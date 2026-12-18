package customers

import "app/perm"

func ListCustomersAs(actorID, search string) ([]Customer, error) {
	if _, err := perm.Require(actorID, "customers.view"); err != nil {
		return nil, err
	}
	return ListCustomers(search)
}

func GetCustomerAs(actorID, id string) (Detail, error) {
	if _, err := perm.Require(actorID, "customers.view"); err != nil {
		return Detail{}, err
	}
	return GetCustomer(id)
}

func SaveCustomerAs(actorID string, in Input) (Customer, error) {
	permission := "customers.create"
	if in.ID != "" {
		permission = "customers.edit"
	}
	if _, err := perm.Require(actorID, permission); err != nil {
		return Customer{}, err
	}
	return SaveCustomer(in)
}
