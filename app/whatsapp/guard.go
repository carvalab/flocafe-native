package whatsapp

import (
	"context"
	"encoding/json"

	"app/perm"
)

// FloCafe permissions: whatsapp.use allows reading status and sending
// (main/routes/whatsapp.ts:56,168); whatsapp.manage allows settings and the
// link (main/routes/whatsapp.ts:72,92,109,135).

func StatusAs(actorID string) (Status, error) {
	if _, err := perm.Require(actorID, "whatsapp.use"); err != nil {
		return Status{}, err
	}
	return Default().Status()
}

func QRAs(actorID string) (string, error) {
	if _, err := perm.Require(actorID, "whatsapp.manage"); err != nil {
		return "", err
	}
	return Default().QRPNG()
}

func EnableAs(actorID string) error {
	if _, err := perm.Require(actorID, "whatsapp.manage"); err != nil {
		return err
	}
	return Default().Enable(actorID)
}

func DisableAs(actorID string) error {
	if _, err := perm.Require(actorID, "whatsapp.manage"); err != nil {
		return err
	}
	return Default().Disable(context.Background())
}

func ConnectQRAs(actorID string) error {
	if _, err := perm.Require(actorID, "whatsapp.manage"); err != nil {
		return err
	}
	svc := Default()
	go func() { _ = svc.ConnectQR(context.Background()) }()
	return nil
}

func CancelPairingAs(actorID string) error {
	if _, err := perm.Require(actorID, "whatsapp.manage"); err != nil {
		return err
	}
	Default().CancelPairing(context.Background())
	return nil
}

func DisconnectAs(actorID string) error {
	if _, err := perm.Require(actorID, "whatsapp.manage"); err != nil {
		return err
	}
	return Default().Disconnect(context.Background())
}

func SendAs(actorID string, req SendRequest) (SendResult, error) {
	if _, err := perm.Require(actorID, "whatsapp.use"); err != nil {
		return SendResult{}, err
	}
	if IsReportKind(req.Kind) {
		if _, err := perm.Require(actorID, "reports.view"); err != nil {
			return SendResult{}, err
		}
	}
	req.UserID = actorID
	return Default().Send(context.Background(), req), nil
}

func RetryAs(actorID string, messageID int64) (SendResult, error) {
	if _, err := perm.Require(actorID, "whatsapp.use"); err != nil {
		return SendResult{}, err
	}
	return Default().RetryMessage(context.Background(), messageID, actorID), nil
}

func ListMessagesAs(actorID string, limit, offset int, direction, status, phone string, billID int64) ([]map[string]any, error) {
	actor, err := perm.Require(actorID, "whatsapp.use")
	if err != nil {
		return nil, err
	}
	canViewReports := perm.Allowed(actor.ID, "reports.view")
	return ListMessages(limit, offset, direction, status, phone, billID, canViewReports)
}

func ListInboxAs(actorID string, limit, offset int) ([]map[string]any, error) {
	if _, err := perm.Require(actorID, "whatsapp.manage"); err != nil {
		return nil, err
	}
	return ListInbox(limit, offset)
}

func ReplyAs(actorID string, inboundID int64, body string) (SendResult, error) {
	if _, err := perm.Require(actorID, "whatsapp.manage"); err != nil {
		return SendResult{}, err
	}
	return Default().ReplyInbound(context.Background(), inboundID, body, actorID), nil
}

func GetAutomationAs(actorID string) (Config, error) {
	if _, err := perm.Require(actorID, "whatsapp.use"); err != nil {
		return Config{}, err
	}
	return GetAutomationConfig()
}

func SaveAutomationAs(actorID string, raw json.RawMessage) (Config, error) {
	if _, err := perm.Require(actorID, "whatsapp.manage"); err != nil {
		return Config{}, err
	}
	return SaveAutomationConfig(raw)
}

func ListBlocklistAs(actorID string) ([]map[string]any, error) {
	if _, err := perm.Require(actorID, "whatsapp.manage"); err != nil {
		return nil, err
	}
	return ListBlocklist()
}

func AddBlocklistAs(actorID, phone, reason string) error {
	if _, err := perm.Require(actorID, "whatsapp.manage"); err != nil {
		return err
	}
	return AddToBlocklist(phone, reason, actorID)
}

func RemoveBlocklistAs(actorID, phone string) (bool, error) {
	if _, err := perm.Require(actorID, "whatsapp.manage"); err != nil {
		return false, err
	}
	return RemoveFromBlocklist(phone)
}

func SetFilterGroupsAs(actorID string, on bool) error {
	if _, err := perm.Require(actorID, "whatsapp.manage"); err != nil {
		return err
	}
	return SetFilterGroups(on)
}
