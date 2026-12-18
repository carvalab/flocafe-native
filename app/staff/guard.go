package staff

import (
	"errors"

	"app/perm"
	"app/store"
)

func requireAny(actorID string, permissions ...string) error {
	var last error = errors.New("Insufficient permissions")
	for _, p := range permissions {
		if _, err := perm.Require(actorID, p); err == nil {
			return nil
		} else {
			last = err
		}
	}
	return last
}

func requirePrivilegedTarget(actorID, role string) error {
	if role == "owner" || role == "manager" {
		if _, err := perm.Require(actorID, "staff.privileged.manage"); err != nil {
			return errors.New("This account cannot modify privileged staff accounts")
		}
	}
	return nil
}

func ListStaffAs(actorID string) ([]Member, error) {
	if _, err := perm.Require(actorID, "staff.view"); err != nil {
		return nil, err
	}
	return ListMembers()
}

func SaveStaffAs(actorID string, in Input) (Member, error) {
	if err := requireAny(actorID, "staff.operational.manage", "staff.privileged.manage"); err != nil {
		return Member{}, err
	}
	if in.ID != "" {
		role, err := memberRole(in.ID)
		if err != nil {
			return Member{}, err
		}
		if err := requirePrivilegedTarget(actorID, role); err != nil {
			return Member{}, err
		}
		if in.Role != "" && in.Role != role {
			if _, err := perm.Require(actorID, "staff.privileged.manage"); err != nil {
				return Member{}, errors.New("Only owners can change roles")
			}
		}
		// FloCafe main/routes/staff.ts:436-443: a PIN or password change on an
		// existing account needs staff.credentials.reset.
		if trim(in.PIN) != "" || in.Password != "" {
			if _, err := perm.Require(actorID, "staff.credentials.reset"); err != nil {
				return Member{}, err
			}
		}
	} else if in.Role == "owner" || in.Role == "manager" {
		if _, err := perm.Require(actorID, "staff.privileged.manage"); err != nil {
			return Member{}, errors.New("This account can only create operational staff accounts (cashier, server, chef)")
		}
	}
	before, _ := ListMembers()
	oldRole := ""
	for _, m := range before {
		if m.ID == in.ID {
			oldRole = m.Role
		}
	}
	saved, err := SaveMember(in)
	if err != nil {
		return Member{}, err
	}
	action := "staff.updated"
	switch {
	case in.ID == "":
		action = "staff.created"
	case in.Role != "" && oldRole != "" && in.Role != oldRole:
		action = "staff.role_changed"
	case trim(in.PIN) != "" || in.Password != "":
		action = "staff.credentials_changed"
	}
	recordStaffAudit(actorID, action, saved, map[string]any{"role": saved.Role})
	return saved, nil
}

func SetStaffActiveAs(actorID, id string, active bool) error {
	if err := requireAny(actorID, "staff.operational.manage", "staff.privileged.manage"); err != nil {
		return err
	}
	role, err := memberRole(id)
	if err != nil {
		return err
	}
	if role == "owner" || role == "manager" {
		if _, err := perm.Require(actorID, "staff.privileged.manage"); err != nil {
			return errors.New("This account cannot deactivate or reactivate privileged staff accounts")
		}
	}
	if err := SetActive(id, active); err != nil {
		return err
	}
	m, err := getMemberByID(id)
	if err == nil {
		action := "staff.archived"
		if active {
			action = "staff.restored"
		}
		recordStaffAudit(actorID, action, m, map[string]any{"role": m.Role})
	}
	return nil
}

func ResetStaffPINAs(actorID, id, pin string) (Member, error) {
	if _, err := perm.Require(actorID, "staff.credentials.reset"); err != nil {
		return Member{}, err
	}
	role, err := memberRole(id)
	if err != nil {
		return Member{}, err
	}
	if err := requirePrivilegedTarget(actorID, role); err != nil {
		return Member{}, err
	}
	m, err := ResetPIN(id, pin)
	if err != nil {
		return Member{}, err
	}
	recordStaffAudit(actorID, "staff.credentials_changed", m, map[string]any{"pin_changed": true})
	return m, nil
}

func ResetStaffPasswordAs(actorID, id, password string) (Member, error) {
	if _, err := perm.Require(actorID, "staff.credentials.reset"); err != nil {
		return Member{}, err
	}
	role, err := memberRole(id)
	if err != nil {
		return Member{}, err
	}
	if err := requirePrivilegedTarget(actorID, role); err != nil {
		return Member{}, err
	}
	m, err := ResetPassword(id, password)
	if err != nil {
		return Member{}, err
	}
	recordStaffAudit(actorID, "staff.credentials_changed", m, map[string]any{"password_changed": true})
	return m, nil
}

func RemoveStaffAs(actorID, id string) error {
	if err := requireAny(actorID, "staff.operational.manage", "staff.privileged.manage"); err != nil {
		return err
	}
	if actorID == id {
		return errors.New("You cannot delete your own account")
	}
	role, err := memberRole(id)
	if err != nil {
		return err
	}
	if role == "owner" || role == "manager" {
		if _, err := perm.Require(actorID, "staff.privileged.manage"); err != nil {
			return errors.New("This account cannot change privileged staff accounts")
		}
	}
	before, _ := getMemberByID(id)
	archived, err := RemoveMember(id)
	if err != nil {
		return err
	}
	action := "staff.deleted"
	if archived {
		action = "staff.archived"
	}
	recordStaffAudit(actorID, action, before, map[string]any{"role": before.Role})
	return nil
}

func StaffHistoryAs(actorID, id string) ([]HistoryEntry, error) {
	if _, err := perm.Require(actorID, "staff.view"); err != nil {
		return nil, err
	}
	return StaffHistory(id)
}

// ListApproversAs allows the same callers as FloCafe's approver directory
// (main/routes/staff.ts:199-214); orders.read covers every Orders screen user.
func ListApproversAs(actorID string) ([]Member, error) {
	if _, err := perm.Require(actorID, "orders.read"); err != nil {
		return nil, err
	}
	return ListApprovers()
}

func getMemberByID(id string) (Member, error) {
	db, err := store.Open()
	if err != nil {
		return Member{}, err
	}
	defer db.Close()
	return getMember(db, id)
}
