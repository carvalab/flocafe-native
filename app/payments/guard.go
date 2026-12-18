package payments

import "app/perm"

func ListAs(actorID string) ([]Method, error) {
	if _, err := perm.Require(actorID, "payment-methods.view"); err != nil {
		return nil, err
	}
	return List()
}

func SaveAs(actorID string, in MethodInput) (Method, error) {
	if _, err := perm.Require(actorID, "payment-methods.manage"); err != nil {
		return Method{}, err
	}
	return Save(in)
}

func DeleteAs(actorID string, id int64) error {
	if _, err := perm.Require(actorID, "payment-methods.manage"); err != nil {
		return err
	}
	return Delete(id)
}
