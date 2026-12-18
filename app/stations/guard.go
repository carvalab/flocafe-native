package stations

import "app/perm"

const permission = "kitchen.stations.manage"

// ListAs splits read from manage like FloCafe: the KDS reads stations under
// kitchen.use (main/routes/kds.ts:84,309), station edits need kitchen.stations.manage.
func ListAs(actorID string) ([]Station, error) {
	if _, err := perm.Require(actorID, "kitchen.use"); err != nil {
		if _, err := perm.Require(actorID, permission); err != nil {
			return nil, err
		}
	}
	return List()
}

func ListPrintersAs(actorID string) ([]PrinterOption, error) {
	if _, err := perm.Require(actorID, permission); err != nil {
		return nil, err
	}
	return ListPrinters()
}

func SaveAs(actorID string, in StationInput) (Station, error) {
	if _, err := perm.Require(actorID, permission); err != nil {
		return Station{}, err
	}
	return Save(in)
}

func DeleteAs(actorID, id string) error {
	if _, err := perm.Require(actorID, permission); err != nil {
		return err
	}
	return Delete(id)
}

func SetStationUsersAs(actorID, stationID string, userIDs []string) ([]StationUser, error) {
	if _, err := perm.Require(actorID, permission); err != nil {
		return nil, err
	}
	return SetStationUsers(stationID, userIDs)
}
