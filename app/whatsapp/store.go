package whatsapp

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"app/flows"
	"app/machine"
	"app/store"
)

// ListBlocklist matches listBlocklist (main/services/whatsapp.ts:2809-2815).
func ListBlocklist() ([]map[string]any, error) {
	db, err := openDB()
	if err != nil {
		return nil, err
	}
	defer db.Close()
	if !hasTable(db, "whatsapp_blocklist") {
		return []map[string]any{}, nil
	}
	rows, err := db.Query(`SELECT phone_e164, COALESCE(reason, ''), COALESCE(blocked_at, ''), COALESCE(blocked_by_user_id, '')
		FROM whatsapp_blocklist ORDER BY blocked_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var phone, reason, blockedAt, by string
		if err := rows.Scan(&phone, &reason, &blockedAt, &by); err != nil {
			return nil, err
		}
		out = append(out, map[string]any{"phone_e164": phone, "reason": reason, "blocked_at": blockedAt, "blocked_by_user_id": by})
	}
	return out, rows.Err()
}

func addToBlocklist(db *sql.DB, phone, reason, userID, now string) error {
	_, err := db.Exec(`INSERT INTO whatsapp_blocklist (phone_e164, reason, blocked_at, blocked_by_user_id)
		VALUES (?, ?, ?, ?)
		ON CONFLICT(phone_e164) DO UPDATE SET reason = excluded.reason, blocked_at = excluded.blocked_at`,
		phone, reason, now, userID)
	return err
}

// AddToBlocklist matches main/services/whatsapp.ts:2817-2825.
func AddToBlocklist(phone, reason, userID string) error {
	db, err := openDB()
	if err != nil {
		return err
	}
	defer db.Close()
	if !hasTable(db, "whatsapp_blocklist") {
		return errors.New("whatsapp_blocklist table is missing")
	}
	return addToBlocklist(db, phone, reason, userID, store.NowDB())
}

// RemoveFromBlocklist matches main/services/whatsapp.ts:2827-2832.
func RemoveFromBlocklist(phone string) (bool, error) {
	db, err := openDB()
	if err != nil {
		return false, err
	}
	defer db.Close()
	if !hasTable(db, "whatsapp_blocklist") {
		return false, nil
	}
	res, err := db.Exec(`DELETE FROM whatsapp_blocklist WHERE phone_e164 = ?`, phone)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

func recordOutbound(ctx context.Context, db *sql.DB, phone, kind, body string, billID *int64, customerID, userID string, now time.Time) (int64, error) {
	// The status column is set only through app/flows (flows.Init sets queued).
	var bill any
	if billID != nil {
		bill = *billID
	}
	var cust any
	if customerID != "" {
		cust = customerID
	}
	var user any
	if userID != "" {
		user = userID
	}
	res, err := db.ExecContext(ctx, `INSERT INTO whatsapp_messages
		(bill_id, customer_id, phone_e164, direction, kind, body, queued_at, created_by_user_id)
		VALUES (?, ?, ?, 'outbound', ?, ?, ?, ?)`,
		bill, cust, phone, kind, body, now.UTC().Format("2006-01-02 15:04:05"), user)
	if err != nil {
		return 0, err
	}
	id, _ := res.LastInsertId()
	if err := flows.Init(ctx, db, flows.WhatsAppFlow, id); err != nil {
		return id, err
	}
	return id, nil
}

func recordInbound(db *sql.DB, phone, body, externalID string) (int64, error) {
	ctx := context.Background()
	var ext any
	if externalID != "" {
		ext = externalID
	}
	res, err := db.Exec(`INSERT INTO whatsapp_messages
		(phone_e164, direction, kind, body, external_message_id, queued_at)
		VALUES (?, 'inbound', 'manual_reply', ?, ?, ?)`,
		phone, body, ext, store.NowDB())
	if err != nil {
		return 0, err
	}
	id, _ := res.LastInsertId()
	if err := flows.Init(ctx, db, flows.WhatsAppFlow, id); err != nil {
		return id, err
	}
	// persistIncoming stores inbound rows as delivered (main/services/whatsapp.ts:1195-1204).
	statusWrite(ctx, db, id, "inbound_received")
	_ = ProcessInboundOptOut(db, phone, body)
	return id, nil
}

func retryRow(ctx context.Context, db *sql.DB, id int64, kind, customerID, userID string, now time.Time) error {
	if err := statusWrite(ctx, db, id, "retry"); err != nil {
		return err
	}
	_, err := db.ExecContext(ctx, `UPDATE whatsapp_messages
		SET queued_at = ?, seen_at = NULL, typing_at = NULL, sent_at = NULL,
			delivered_at = NULL, read_at = NULL, failed_at = NULL, error = NULL,
			kind = ?, customer_id = COALESCE(NULLIF(?, ''), customer_id),
			created_by_user_id = COALESCE(NULLIF(?, ''), created_by_user_id)
		WHERE id = ? AND direction = 'outbound'`,
		now.UTC().Format("2006-01-02 15:04:05"), kind, customerID, userID, id)
	return err
}

// statusWrite moves the row through the whatsapp_messages machine.
func statusWrite(ctx context.Context, db *sql.DB, id int64, event string) error {
	_, _, err := flows.Move(ctx, db, flows.WhatsAppFlow, id, flows.WhatsAppCtx{}, machine.Event{Name: event})
	return err
}

// updateExtra writes non-status columns. It never names the status column.
func updateExtra(db *sql.DB, id int64, fields map[string]any) error {
	if len(fields) == 0 {
		return nil
	}
	allowed := map[string]bool{"seen_at": true, "typing_at": true, "sent_at": true, "delivered_at": true, "read_at": true, "failed_at": true, "error": true, "external_message_id": true}
	var sets []string
	var args []any
	for k, v := range fields {
		if !allowed[k] {
			continue
		}
		sets = append(sets, k+" = ?")
		args = append(args, v)
	}
	if len(sets) == 0 {
		return nil
	}
	args = append(args, id)
	_, err := db.Exec(`UPDATE whatsapp_messages SET `+strings.Join(sets, ", ")+` WHERE id = ?`, args...)
	return err
}

func recordAttempt(db *sql.DB, messageID int64, externalID string) error {
	externalID = strings.TrimSpace(externalID)
	if externalID == "" {
		return nil
	}
	// whatsapp_message_attempts is missing on v80; check before using it
	// (FloCafe main/services/whatsapp.ts:1037-1059).
	if hasTable(db, "whatsapp_message_attempts") {
		_, _ = db.Exec(`INSERT OR IGNORE INTO whatsapp_message_attempts (message_id, external_message_id, created_at)
			VALUES (?, ?, ?)`, messageID, externalID, store.NowDB())
	}
	_, err := db.Exec(`UPDATE whatsapp_messages SET external_message_id = COALESCE(external_message_id, ?)
		WHERE id = ? AND direction = 'outbound'`, externalID, messageID)
	return err
}

// advanceByExternalID matches advanceStatus (main/services/whatsapp.ts:907-930).
func advanceByExternalID(ctx context.Context, db *sql.DB, externalID, latest string) error {
	if externalID == "" || (latest != "sent" && latest != "delivered" && latest != "read") {
		return nil
	}
	var id int64
	var status string
	err := db.QueryRow(`SELECT id, status FROM whatsapp_messages WHERE external_message_id = ? AND direction = 'outbound'`, externalID).Scan(&id, &status)
	if err != nil {
		return err
	}
	rank := map[string]int{"queued": 0, "seen": 1, "typing": 2, "sent": 3, "delivered": 4, "read": 5}
	if rank[status] >= rank[latest] {
		return nil
	}
	event := map[string]string{"sent": "sent", "delivered": "deliver", "read": "read"}[latest]
	if err := statusWrite(ctx, db, id, event); err != nil {
		return err
	}
	now := store.NowDB()
	fields := map[string]any{latest + "_at": now, "error": nil, "failed_at": nil}
	if latest == "read" {
		fields["delivered_at"] = now
		fields["sent_at"] = now
	} else if latest == "delivered" {
		fields["sent_at"] = now
	}
	return stampAdvance(db, id, latest, now)
}

func stampAdvance(db *sql.DB, id int64, latest, now string) error {
	col := map[string]string{"sent": "sent_at", "delivered": "delivered_at", "read": "read_at"}[latest]
	if col == "" {
		return nil
	}
	extra := ""
	args := []any{now}
	if latest == "read" {
		extra = ", delivered_at = COALESCE(delivered_at, ?), sent_at = COALESCE(sent_at, ?)"
		args = append(args, now, now)
	} else if latest == "delivered" {
		extra = ", sent_at = COALESCE(sent_at, ?)"
		args = append(args, now)
	}
	args = append(args, id)
	_, err := db.Exec(`UPDATE whatsapp_messages SET `+col+` = COALESCE(`+col+`, ?)`+extra+`, error = NULL, failed_at = NULL WHERE id = ?`, args...)
	return err
}

// RetryMessage matches retryMessage (main/services/whatsapp.ts:2089-2185).
func (s *Service) RetryMessage(ctx context.Context, messageID int64, userID string) SendResult {
	db, err := openDB()
	if err != nil {
		return SendResult{OK: false, MessageID: messageID, Error: err.Error(), Reason: "send_failed"}
	}
	var phone, body, kind, customer string
	var billID sql.NullInt64
	err = db.QueryRow(`SELECT phone_e164, body, kind, COALESCE(customer_id, ''), bill_id
		FROM whatsapp_messages WHERE id = ? AND direction = 'outbound'`, messageID).
		Scan(&phone, &body, &kind, &customer, &billID)
	db.Close()
	if err == sql.ErrNoRows {
		return SendResult{OK: false, Error: "Message not found.", Reason: "not_found"}
	}
	if err != nil {
		return SendResult{OK: false, MessageID: messageID, Error: err.Error(), Reason: "send_failed"}
	}
	req := SendRequest{PhoneE164: phone, Body: body, Kind: kind, CustomerID: customer, UserID: userID, RetryMessage: messageID}
	if billID.Valid {
		v := billID.Int64
		req.BillID = &v
	}
	return s.Send(ctx, req)
}

// ReplyInbound matches POST /inbox/:messageId/reply (main/routes/whatsapp.ts:453-489).
func (s *Service) ReplyInbound(ctx context.Context, inboundID int64, body, userID string) SendResult {
	db, err := openDB()
	if err != nil {
		return SendResult{OK: false, Error: err.Error(), Reason: "send_failed"}
	}
	var phone string
	err = db.QueryRow(`SELECT phone_e164 FROM whatsapp_messages WHERE id = ? AND direction = 'inbound'`, inboundID).Scan(&phone)
	db.Close()
	if err == sql.ErrNoRows {
		return SendResult{OK: false, Error: "inbound message not found", Reason: "inbound_not_found"}
	}
	if err != nil {
		return SendResult{OK: false, Error: err.Error(), Reason: "send_failed"}
	}
	return s.Send(ctx, SendRequest{PhoneE164: phone, Body: body, Kind: "manual_reply", UserID: userID})
}

// ListMessages matches listMessages (main/services/whatsapp.ts:2750-2800).
func ListMessages(limit, offset int, direction, status, phone string, billID int64, canViewReports bool) ([]map[string]any, error) {
	db, err := openDB()
	if err != nil {
		return nil, err
	}
	defer db.Close()
	if !hasTable(db, "whatsapp_messages") {
		return []map[string]any{}, nil
	}
	if limit < 1 || limit > 200 {
		limit = 50
	}
	var where []string
	var args []any
	if direction != "" {
		where = append(where, "direction = ?")
		args = append(args, direction)
	}
	if status != "" {
		where = append(where, "status = ?")
		args = append(args, status)
	}
	if phone != "" {
		where = append(where, "phone_e164 = ?")
		args = append(args, phone)
	}
	if billID > 0 {
		where = append(where, "bill_id = ?")
		args = append(args, billID)
	}
	if !canViewReports {
		where = append(where, "kind NOT IN ('z_report', 'daily_sales_report')")
	}
	query := `SELECT id, bill_id, COALESCE(customer_id, ''), phone_e164, direction, kind, status, body,
		COALESCE(external_message_id, ''), COALESCE(error, ''), queued_at, seen_at, typing_at,
		sent_at, delivered_at, read_at, failed_at, COALESCE(created_by_user_id, '')
		FROM whatsapp_messages`
	if len(where) > 0 {
		query += " WHERE " + strings.Join(where, " AND ")
	}
	query += " ORDER BY queued_at DESC, id DESC LIMIT ? OFFSET ?"
	args = append(args, limit, offset)
	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var id int64
		var billID sql.NullInt64
		var customer, phone, direction, kind, status, body, extID, errText, queuedAt, createdBy string
		var seen, typing, sent, delivered, read, failed sql.NullString
		if err := rows.Scan(&id, &billID, &customer, &phone, &direction, &kind, &status, &body,
			&extID, &errText, &queuedAt, &seen, &typing, &sent, &delivered, &read, &failed, &createdBy); err != nil {
			return nil, err
		}
		var bill any
		if billID.Valid {
			bill = billID.Int64
		}
		out = append(out, map[string]any{
			"id": id, "bill_id": bill, "customer_id": customer, "phone_e164": phone,
			"direction": direction, "kind": kind, "status": status, "body": body,
			"external_message_id": extID, "error": errText, "queued_at": queuedAt,
			"seen_at": nullStr(seen), "typing_at": nullStr(typing), "sent_at": nullStr(sent),
			"delivered_at": nullStr(delivered), "read_at": nullStr(read), "failed_at": nullStr(failed),
			"created_by_user_id": createdBy,
		})
	}
	return out, rows.Err()
}

func nullStr(v sql.NullString) any {
	if v.Valid {
		return v.String
	}
	return nil
}

// ListInbox matches listInbox (main/services/whatsapp.ts:2716-2726).
func ListInbox(limit, offset int) ([]map[string]any, error) {
	return ListMessages(limit, offset, "inbound", "", "", 0, true)
}
