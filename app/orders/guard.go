package orders

import "app/perm"

func ListAs(actorID string, f Filter) (Page, error) {
	if _, err := perm.Require(actorID, "orders.read"); err != nil {
		return Page{}, err
	}
	return List(f)
}

func DetailAs(actorID string, id int64) (OrderDetail, error) {
	if _, err := perm.Require(actorID, "orders.read"); err != nil {
		return OrderDetail{}, err
	}
	return Detail(id)
}

func ReprintAs(actorID string, billID int64) (string, error) {
	if _, err := perm.Require(actorID, "printing.execute"); err != nil {
		return "", err
	}
	return Reprint(billID)
}
