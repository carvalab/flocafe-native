package split

import "app/perm"

func GetCheckAs(actorID string, billID int64) (CheckView, error) {
	if _, err := perm.Require(actorID, "pos.use"); err != nil {
		return CheckView{}, err
	}
	return GetCheck(billID)
}

func EqualSharesAs(actorID string, billID int64, count int) ([]float64, error) {
	if _, err := perm.Require(actorID, "pos.use"); err != nil {
		return nil, err
	}
	return EqualShares(billID, count)
}

func PlanItemsAs(actorID string, billID int64, count int) ([]CheckPlan, error) {
	if _, err := perm.Require(actorID, "pos.use"); err != nil {
		return nil, err
	}
	return PlanItems(billID, count)
}

func SplitCheckAs(actorID string, billID int64, checks []CheckInput) (CheckView, error) {
	if _, err := perm.Require(actorID, "pos.use"); err != nil {
		return CheckView{}, err
	}
	return SplitCheck(billID, checks)
}

func PayPartAs(actorID string, billID int64, tendered float64) (PayResult, error) {
	if _, err := perm.Require(actorID, "pos.use"); err != nil {
		return PayResult{}, err
	}
	return payPartWithMethodActor(billID, "cash", 0, tendered, actorID)
}

func PayPartWithMethodAs(actorID string, billID int64, method string, paymentMethodID int64, amount float64) (PayResult, error) {
	if _, err := perm.Require(actorID, "pos.use"); err != nil {
		return PayResult{}, err
	}
	return payPartWithMethodActor(billID, method, paymentMethodID, amount, actorID)
}
