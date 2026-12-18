package dashboard

import "app/perm"

// GetAs is the TSX entry: FloCafe's dashboard needs dashboard.view, owner-only
// by default (shared/permissions.ts:400).
func GetAs(actorID, startDate, endDate string) (Stats, error) {
	if _, err := perm.Require(actorID, "dashboard.view"); err != nil {
		return Stats{}, err
	}
	return Get(startDate, endDate)
}
