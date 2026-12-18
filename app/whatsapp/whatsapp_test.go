package whatsapp

import (
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"strings"
	"sync"
	"testing"
	"time"

	"app/internal/testdb"
	"app/store"
)

type fakeSender struct {
	mu         sync.Mutex
	sent       []string
	connectN   int
	connectErr error
	sendErr    error
	onConnect  []Event
	emit       func(Event)
}

func (f *fakeSender) Connect(_ context.Context, emit func(Event)) error {
	f.mu.Lock()
	f.connectN++
	f.emit = emit
	events := f.onConnect
	err := f.connectErr
	f.mu.Unlock()
	if err != nil {
		return err
	}
	for _, ev := range events {
		emit(ev)
	}
	return nil
}

func (f *fakeSender) Disconnect(context.Context, bool) error { return nil }

func (f *fakeSender) Send(_ context.Context, phone, body string) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.sendErr != nil {
		return "", f.sendErr
	}
	f.sent = append(f.sent, phone+"|"+body)
	return "EXT-" + itoa(len(f.sent)), nil
}

func (f *fakeSender) sentCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.sent)
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b []byte
	for n > 0 {
		b = append([]byte{byte('0' + n%10)}, b...)
		n /= 10
	}
	return string(b)
}

func newTestService(t *testing.T, sender Sender) (*Service, *sql.DB) {
	t.Helper()
	dbPath := testdb.Copy(t)
	db, err := sql.Open("sqlite3", "file:"+dbPath+"?_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	fixed := time.Date(2026, 12, 17, 10, 0, 0, 0, time.UTC)
	s := &Service{
		sender: sender,
		now:    func() time.Time { return fixed },
		sleep:  func(time.Duration) {},
	}
	return s, db
}

func TestEnableWritesSettingsAndDisableClearsPhone(t *testing.T) {
	fake := &fakeSender{}
	s, db := newTestService(t, fake)
	if err := s.Enable("user-1"); err != nil {
		t.Fatal(err)
	}
	for key, want := range map[string]string{
		"whatsapp_enabled":                         "true",
		"whatsapp_activated_by_user_id":            "user-1",
		"whatsapp_disclosure_version_acknowledged": "1",
	} {
		if got := readSetting(db, key); got != want {
			t.Errorf("%s = %q, want %q", key, got, want)
		}
	}
	if readSetting(db, "whatsapp_activated_at") == "" {
		t.Error("whatsapp_activated_at not set")
	}
	st, err := s.Status()
	if err != nil {
		t.Fatal(err)
	}
	if !st.Enabled {
		t.Fatal("status not enabled after Enable")
	}
	s.handleEvent(Event{Kind: "connected", Phone: "+919876543210"})
	if err := s.Disable(context.Background()); err != nil {
		t.Fatal(err)
	}
	if got := readSetting(db, "whatsapp_enabled"); got != "false" {
		t.Errorf("enabled setting = %q", got)
	}
	if got := readSetting(db, "whatsapp_connected_phone"); got != "" {
		t.Errorf("connected phone setting = %q", got)
	}
}

func TestNormalizeConfigDefaultsAndClamps(t *testing.T) {
	cfg := NormalizeConfig(`{"templates":[{"id":"receipt","name":"R","body":"Hi {customer_name}"},{"id":"","name":"x","body":"y"}],
		"rules":[{"trigger":"nth_visit","enabled":true,"templateId":"receipt","nthVisit":0}],
		"safety":{"quietHoursEnabled":true,"quietHoursStart":"bad","quietHoursEnd":"09:00","maxPerCustomerPerWeek":999,"feedbackLink":"http://x.test/f"}}`)
	if len(cfg.Templates) != len(DefaultTemplates()) {
		t.Fatalf("templates = %d, want %d", len(cfg.Templates), len(DefaultTemplates()))
	}
	if cfg.Templates[0].Body != "Hi {customer_name}" {
		t.Errorf("custom template lost: %q", cfg.Templates[0].Body)
	}
	var nth *Rule
	for i := range cfg.Rules {
		if cfg.Rules[i].Trigger == "nth_visit" {
			nth = &cfg.Rules[i]
		}
	}
	if nth == nil || !nth.Enabled || nth.TemplateID != "receipt" || IntOr(nth.NthVisit, 0) != 1 {
		t.Errorf("nth_visit rule = %+v", nth)
	}
	if cfg.Safety.QuietHoursStart != "22:00" || cfg.Safety.MaxPerCustomerPerWeek != 50 {
		t.Errorf("safety = %+v", cfg.Safety)
	}
	if cfg.Safety.FeedbackLink != "https://x.test/f" {
		t.Errorf("feedback link = %q", cfg.Safety.FeedbackLink)
	}
	if cfg.Safety.AutoOptOutEnabled != true {
		t.Error("autoOptOutEnabled default must stay true")
	}
}

func TestRenderTemplateQuietHoursAndOptOut(t *testing.T) {
	body := "Hi {customer_name},\n\n\nTotal {total}  \nReply STOP"
	got := RenderTemplate(body, map[string]string{"customer_name": "{store_name}", "total": "₹10"})
	want := "Hi {store_name},\n\nTotal ₹10\nReply STOP"
	if got != want {
		t.Errorf("render = %q, want %q", got, want)
	}
	if !IsTimeWithinQuietHours("23:30", "22:00", "09:00") || IsTimeWithinQuietHours("10:00", "22:00", "09:00") {
		t.Error("overnight quiet hours wrong")
	}
	if !IsTimeWithinQuietHours("12:00", "09:00", "17:00") || IsTimeWithinQuietHours("18:00", "09:00", "17:00") {
		t.Error("same-day quiet hours wrong")
	}
	if !IsAutoOptOutText("STOP.") || !IsAutoOptOutText(" opt out ") || IsAutoOptOutText("stop please") {
		t.Error("opt-out keyword detection wrong")
	}
}

func TestSendRequiresEnabledAndConnected(t *testing.T) {
	s, _ := newTestService(t, &fakeSender{})
	if res := s.Send(context.Background(), SendRequest{PhoneE164: "+919876543210", Body: "hi"}); res.Reason != "feature_off" {
		t.Errorf("disabled send reason = %q", res.Reason)
	}
	if err := s.Enable("u"); err != nil {
		t.Fatal(err)
	}
	if res := s.Send(context.Background(), SendRequest{PhoneE164: "+919876543210", Body: "hi"}); res.Reason != "not_connected" {
		t.Errorf("unconnected send reason = %q", res.Reason)
	}
	s.handleEvent(Event{Kind: "connected", Phone: "+919876543210"})
	if res := s.Send(context.Background(), SendRequest{PhoneE164: "+919876543210", Body: "  "}); res.Reason != "content_blocked" {
		t.Errorf("empty body reason = %q", res.Reason)
	}
}

func TestSendManualReplyRecordsMessage(t *testing.T) {
	fake := &fakeSender{}
	s, db := newTestService(t, fake)
	if err := s.Enable("u"); err != nil {
		t.Fatal(err)
	}
	s.handleEvent(Event{Kind: "connected", Phone: "+919876543210"})
	res := s.Send(context.Background(), SendRequest{PhoneE164: "+919876543210", Body: "Hello there", Kind: "manual_reply"})
	if !res.OK {
		t.Fatalf("send failed: %+v", res)
	}
	if fake.sentCount() != 1 {
		t.Fatalf("fake sent %d, want 1", fake.sentCount())
	}
	var status, kind, ext, seen, typing, sentAt sql.NullString
	if err := db.QueryRow(`SELECT status, kind, external_message_id, seen_at, typing_at, sent_at
		FROM whatsapp_messages WHERE id = ?`, res.MessageID).Scan(&status, &kind, &ext, &seen, &typing, &sentAt); err != nil {
		t.Fatal(err)
	}
	if status.String != "sent" || kind.String != "manual_reply" || ext.String == "" {
		t.Errorf("row = status %q kind %q ext %q", status.String, kind.String, ext.String)
	}
	if !seen.Valid || !typing.Valid || !sentAt.Valid {
		t.Errorf("timestamps missing: seen %v typing %v sent %v", seen.Valid, typing.Valid, sentAt.Valid)
	}
	// A failed status move through app/flows is refused after sent.
	if err := statusWrite(context.Background(), db, res.MessageID, "fail"); err == nil {
		t.Error("fail after sent must be refused by the flow")
	}
}

func TestSendContentDuplicateAndBlocklistRules(t *testing.T) {
	fake := &fakeSender{}
	s, db := newTestService(t, fake)
	if err := s.Enable("u"); err != nil {
		t.Fatal(err)
	}
	s.handleEvent(Event{Kind: "connected", Phone: "+919876543210"})
	if res := s.Send(context.Background(), SendRequest{PhoneE164: "+919876543210", Body: "see http://example.com"}); res.Reason != "content_blocked" {
		t.Errorf("http link reason = %q", res.Reason)
	}
	if res := s.Send(context.Background(), SendRequest{PhoneE164: "+919876543210", Body: "see https://bit.ly/x"}); res.Reason != "content_blocked" {
		t.Errorf("shortener reason = %q", res.Reason)
	}
	if fake.sentCount() != 0 {
		t.Fatal("blocked content reached the sender")
	}
	if res := s.Send(context.Background(), SendRequest{PhoneE164: "+919876543210", Body: "Same body", Kind: "manual_reply"}); !res.OK {
		t.Fatalf("first send failed: %+v", res)
	}
	if res := s.Send(context.Background(), SendRequest{PhoneE164: "+919876543210", Body: "Same body", Kind: "manual_reply"}); res.Reason != "rate_limited" && res.Reason != "content_blocked" {
		t.Errorf("duplicate reason = %q", res.Reason)
	}
	s.handleEvent(Event{Kind: "incoming", Phone: "+919876543210", Body: "STOP"})
	var one int
	if err := db.QueryRow(`SELECT 1 FROM whatsapp_blocklist WHERE phone_e164 = ?`, "+919876543210").Scan(&one); err != nil {
		t.Fatalf("STOP did not block the number: %v", err)
	}
	if res := s.Send(context.Background(), SendRequest{PhoneE164: "+919876543210", Body: "Other text", Kind: "manual_reply"}); res.Reason != "blocked" {
		t.Errorf("blocked reason = %q", res.Reason)
	}
}

func TestQuietHoursAndWeeklyCap(t *testing.T) {
	fake := &fakeSender{}
	s, db := newTestService(t, fake)
	if err := s.Enable("u"); err != nil {
		t.Fatal(err)
	}
	s.handleEvent(Event{Kind: "connected", Phone: "+919876543210"})
	// 18:00 UTC is 23:30 in Asia/Kolkata, the seeded store timezone.
	s.now = func() time.Time { return time.Date(2026, 12, 17, 18, 0, 0, 0, time.UTC) }
	res := s.Send(context.Background(), SendRequest{PhoneE164: "+919876543210", Body: "Auto", Kind: "auto_followup", UserID: "rule:feedback_delay"})
	if res.Reason != "quiet_hours" {
		t.Errorf("quiet hours reason = %q", res.Reason)
	}
	s.now = func() time.Time { return time.Date(2026, 12, 17, 6, 0, 0, 0, time.UTC) }
	for i := 0; i < 5; i++ {
		_, err := db.Exec(`INSERT INTO whatsapp_messages (phone_e164, direction, kind, body, queued_at, created_by_user_id)
			VALUES (?, 'outbound', 'auto_followup', 'x', ?, 'rule:feedback_delay')`,
			"+919876500000", "2026-12-15 10:00:00")
		if err != nil {
			t.Fatal(err)
		}
	}
	res = s.Send(context.Background(), SendRequest{PhoneE164: "+919876500000", Body: "Auto", Kind: "auto_followup", UserID: "rule:feedback_delay"})
	if res.Reason != "weekly_cap" {
		t.Errorf("weekly cap reason = %q", res.Reason)
	}
}

func TestRateLimitPerHourAndGap(t *testing.T) {
	fake := &fakeSender{}
	s, _ := newTestService(t, fake)
	if err := s.Enable("u"); err != nil {
		t.Fatal(err)
	}
	s.handleEvent(Event{Kind: "connected", Phone: "+919876543210"})
	base := time.Date(2026, 12, 17, 10, 0, 0, 0, time.UTC)
	now := base
	s.now = func() time.Time { return now }
	if res := s.Send(context.Background(), SendRequest{PhoneE164: "+919876543210", Body: "one", Kind: "manual_reply"}); !res.OK {
		t.Fatalf("first send: %+v", res)
	}
	if res := s.Send(context.Background(), SendRequest{PhoneE164: "+919876543210", Body: "two", Kind: "manual_reply"}); res.Reason != "rate_limited" {
		t.Errorf("30s gap reason = %q", res.Reason)
	}
	for i := 0; i < 3; i++ {
		now = now.Add(31 * time.Second)
		if res := s.Send(context.Background(), SendRequest{PhoneE164: "+919876543210", Body: "msg " + itoa(i), Kind: "manual_reply"}); !res.OK {
			t.Fatalf("send %d: %+v", i, res)
		}
	}
	now = now.Add(31 * time.Second)
	if res := s.Send(context.Background(), SendRequest{PhoneE164: "+919876543210", Body: "fifth", Kind: "manual_reply"}); res.Reason != "rate_limited" {
		t.Errorf("hourly cap reason = %q", res.Reason)
	}
	if fake.sentCount() != 4 {
		t.Errorf("sent %d, want 4", fake.sentCount())
	}
}

func TestInboundFilterAndQR(t *testing.T) {
	fake := &fakeSender{onConnect: []Event{
		{Kind: "qr", Code: "2@abc,def"},
		{Kind: "incoming", Phone: "+919876543210", Body: "group hi", Group: true},
		{Kind: "incoming", Phone: "+919876543210", Body: "direct hi", ExternalID: "IN-1"},
	}}
	s, db := newTestService(t, fake)
	if err := s.Enable("u"); err != nil {
		t.Fatal(err)
	}
	if err := s.ConnectQR(context.Background()); err != nil {
		t.Fatal(err)
	}
	st, err := s.Status()
	if err != nil {
		t.Fatal(err)
	}
	if st.State != "waiting_qr" || !st.HasQr {
		t.Errorf("status after QR = %+v", st)
	}
	dataURL, err := s.QRPNG()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(dataURL, "data:image/png;base64,") {
		t.Fatalf("QR data URL = %.30s", dataURL)
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(dataURL, "data:image/png;base64,"))
	if err != nil || string(raw[:8]) != "\x89PNG\r\n\x1a\n" {
		t.Errorf("QR is not a PNG: %v", err)
	}
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM whatsapp_messages WHERE direction = 'inbound'`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Errorf("inbound rows = %d, want 1 (group filtered)", count)
	}
	var status, body string
	if err := db.QueryRow(`SELECT status, body FROM whatsapp_messages WHERE direction = 'inbound'`).Scan(&status, &body); err != nil {
		t.Fatal(err)
	}
	if status != "delivered" || body != "direct hi" {
		t.Errorf("inbound row = %q %q", status, body)
	}
}

func TestBillPaidAutomationSendsReceiptOnce(t *testing.T) {
	fake := &fakeSender{}
	s, db := newTestService(t, fake)
	if err := s.Enable("u"); err != nil {
		t.Fatal(err)
	}
	s.handleEvent(Event{Kind: "connected", Phone: "+919876543210"})
	now := store.NowDB()
	if _, err := db.Exec(`INSERT INTO orders (order_number, customer_id, status, total, created_at)
		VALUES ('ORD-WA-1', 'cust-demo-1', 'completed', 120, ?)`, now); err != nil {
		t.Fatal(err)
	}
	var orderID int64
	if err := db.QueryRow(`SELECT id FROM orders WHERE order_number = 'ORD-WA-1'`).Scan(&orderID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO order_items (order_id, product_id, product_name, unit_price, quantity,
		inventory_deducted_quantity, subtotal, total, status, created_at)
		VALUES (?, 'prod-demo-butter-chicken', 'Butter Chicken', 60, 2, 2, 120, 120, 'served', ?)`, orderID, now); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO bills (bill_number, order_id, customer_id, total, paid_amount,
		payment_status, payment_details, paid_at, created_at)
		VALUES ('INV-WA-1', ?, 'cust-demo-1', 120, 120, 'paid', '[{"method":"cash"}]', ?, ?)`, orderID, now, now); err != nil {
		t.Fatal(err)
	}
	var billID int64
	if err := db.QueryRow(`SELECT id FROM bills WHERE bill_number = 'INV-WA-1'`).Scan(&billID); err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(map[string]any{"rules": []map[string]any{{"trigger": "after_payment", "enabled": true, "templateId": "receipt"}}})
	if _, err := SaveAutomationConfig(raw); err != nil {
		t.Fatal(err)
	}
	out := s.TriggerBillPaidAutomation(context.Background(), billID, nil)
	if len(out.Triggered) != 1 || out.Triggered[0] != "after_payment" {
		t.Fatalf("triggered = %v results = %+v", out.Triggered, out.Results)
	}
	if fake.sentCount() != 1 {
		t.Fatalf("sent %d, want 1", fake.sentCount())
	}
	var kind, user, body string
	if err := db.QueryRow(`SELECT kind, created_by_user_id, body FROM whatsapp_messages WHERE bill_id = ?`, billID).Scan(&kind, &user, &body); err != nil {
		t.Fatal(err)
	}
	if kind != "bill_receipt" || user != "rule:after_payment" {
		t.Errorf("row = %q %q", kind, user)
	}
	for _, want := range []string{"Aarav Sharma", "INV-WA-1", "2x Butter Chicken", "₹120.00", "Cash"} {
		if !strings.Contains(body, want) {
			t.Errorf("receipt body missing %q:\n%s", want, body)
		}
	}
	second := s.TriggerBillPaidAutomation(context.Background(), billID, nil)
	if len(second.Triggered) != 0 {
		t.Errorf("second trigger sent again: %v", second.Triggered)
	}
}

func TestPointsThresholdReadsLoyaltyLedger(t *testing.T) {
	fake := &fakeSender{}
	s, db := newTestService(t, fake)
	if err := s.Enable("user-1"); err != nil {
		t.Fatal(err)
	}
	s.handleEvent(Event{Kind: "connected", Phone: "+919876543210"})
	if _, err := db.Exec(`INSERT INTO customers (id, name, phone, is_active, created_at, updated_at)
		VALUES ('cust-wa-pts', 'Points Tester', '+919876543299', 1, '2026-12-18 09:00:00', '2026-12-18 09:00:00')`); err != nil {
		t.Fatal(err)
	}
	res, err := db.Exec(`INSERT INTO orders (order_number, type, customer_id, subtotal, total, created_at, updated_at)
		VALUES ('ORD-WA-1', 'dine_in', 'cust-wa-pts', 30, 30, '2026-12-18 10:00:00', '2026-12-18 10:00:00')`)
	if err != nil {
		t.Fatal(err)
	}
	orderID, _ := res.LastInsertId()
	bres, err := db.Exec(`INSERT INTO bills (bill_number, order_id, customer_id, subtotal, total, paid_amount, balance, payment_status, payment_details, created_at, updated_at, paid_at)
		VALUES ('INV-WA-1', ?, 'cust-wa-pts', 30, 30, 30, 0, 'paid', '[]', '2026-12-18 10:00:00', '2026-12-18 10:00:00', '2026-12-18 10:00:00')`, orderID)
	if err != nil {
		t.Fatal(err)
	}
	billID, _ := bres.LastInsertId()
	if _, err := db.Exec(`INSERT INTO loyalty_ledger (customer_id, bill_id, type, amount, description, created_at, updated_at)
		VALUES ('cust-wa-pts', NULL, 'credit', 80, 'Opening', '2026-12-01 10:00:00', '2026-12-01 10:00:00'),
		       ('cust-wa-pts', ?, 'credit', 30, 'Cashback on bill INV-WA-1', '2026-12-18 10:00:00', '2026-12-18 10:00:00')`, billID); err != nil {
		t.Fatal(err)
	}
	ctxMap := BuildTemplateContext(billID, "cust-wa-pts", nil)
	if ctxMap["points_earned"] != "30" || ctxMap["points_balance"] != "110" {
		t.Fatalf("context points = earned %q balance %q, want 30 and 110", ctxMap["points_earned"], ctxMap["points_balance"])
	}
	if !strings.Contains(ctxMap["points_value"], "110") {
		t.Fatalf("points_value = %q", ctxMap["points_value"])
	}
	if _, err := SaveAutomationConfig(json.RawMessage(`{"rules":[{"trigger":"points_threshold","enabled":true,"templateId":"loyalty_milestone","pointsThreshold":100}],"safety":{"quietHoursEnabled":false,"maxPerCustomerPerWeek":50}}`)); err != nil {
		t.Fatal(err)
	}
	got := s.TriggerBillPaidAutomation(context.Background(), billID, nil)
	found := false
	for _, tr := range got.Triggered {
		if tr == "points_threshold" {
			found = true
		}
	}
	if !found {
		t.Fatalf("triggered = %v results = %+v", got.Triggered, got.Results)
	}
	fake.mu.Lock()
	sent := append([]string{}, fake.sent...)
	fake.mu.Unlock()
	if len(sent) == 0 || !strings.Contains(sent[0], "110") {
		t.Fatalf("sent = %v, want points balance 110", sent)
	}
}
