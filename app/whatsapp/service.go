package whatsapp

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"

	"app/store"
)

// FloCafe constants, main/services/whatsapp.ts:163-173.
const (
	AuthDirName     = "whatsapp-auth"
	MaxBodyChars    = 4096
	rateMaxPerHour  = 4
	rateMinGap      = 30 * time.Second
	bodyRepeatWin   = 10 * time.Minute
	recentPerPhone  = 10
	cooldownDefault = 5 * time.Minute
)

// Sentinels a Sender returns.
var (
	ErrNotOnWhatsApp = errors.New("This phone is not registered on WhatsApp.")
	ErrNotConnected  = errors.New("Flo is not connected to WhatsApp.")
	ErrRateLimited   = errors.New("Send rate-limited by WhatsApp.")
)

// Event is a link event from a Sender. Real: whatsmeow. Tests: a fake.
type Event struct {
	Kind       string // qr, connected, disconnected, logged_out, incoming, receipt, error
	Code       string
	Phone      string
	Body       string
	ExternalID string
	Status     string // delivered or read for receipts
	Error      string
	Reason     string
	Group      bool
	FromMe     bool
}

// Sender is the WhatsApp link behind one Go interface.
type Sender interface {
	Connect(ctx context.Context, emit func(Event)) error
	Disconnect(ctx context.Context, logout bool) error
	Send(ctx context.Context, phoneE164, body string) (externalID string, err error)
}

// Status mirrors FloCafe's WhatsAppStatus (main/services/whatsapp.ts:194-213).
type Status struct {
	Enabled         bool   `json:"enabled"`
	State           string `json:"state"`
	ConnectedPhone  string `json:"connectedPhone"`
	LastError       string `json:"lastError"`
	LastErrorReason string `json:"lastErrorReason"`
	CooldownUntil   string `json:"cooldownUntil"`
	FilterGroups    bool   `json:"filterGroups"`
	HasQr           bool   `json:"hasQr"`
}

// SendRequest is one outbound message (main/services/whatsapp.ts:228-238).
type SendRequest struct {
	PhoneE164    string `json:"phoneE164"`
	Body         string `json:"body"`
	BillID       *int64 `json:"billId"`
	CustomerID   string `json:"customerId"`
	Kind         string `json:"kind"`
	UserID       string `json:"userId"`
	RetryMessage int64  `json:"retryMessageId"`
}

// SendResult mirrors FloCafe's SendResult (main/services/whatsapp.ts:2060-2075).
type SendResult struct {
	OK        bool   `json:"ok"`
	MessageID int64  `json:"messageId,omitempty"`
	Error     string `json:"error,omitempty"`
	Reason    string `json:"reason,omitempty"`
}

type recentBody struct {
	body string
	at   time.Time
	id   int64
}

// Service holds the link state and the send rules.
type Service struct {
	mu              sync.Mutex
	db              *sql.DB
	sender          Sender
	enabled         bool
	state           string
	connectedPhone  string
	lastError       string
	lastErrorReason string
	cooldownUntil   time.Time
	qr              string
	recent          map[string][]recentBody
	sentByPhone     map[string]time.Time
	now             func() time.Time
	sleep           func(time.Duration)
	loaded          bool
}

var defaultSvc = &Service{}

// Default returns the app-wide service, using the real whatsmeow sender.
func Default() *Service {
	defaultSvc.mu.Lock()
	defer defaultSvc.mu.Unlock()
	if defaultSvc.sender == nil {
		defaultSvc.sender = NewWhatsMeowSender()
	}
	if defaultSvc.now == nil {
		defaultSvc.now = time.Now
		defaultSvc.sleep = time.Sleep
	}
	return defaultSvc
}

// SetSenderForTest replaces the sender of s (tests only).
func (s *Service) SetSenderForTest(sender Sender) {
	s.mu.Lock()
	s.sender = sender
	s.mu.Unlock()
}

func openDB() (*sql.DB, error) { return store.Open() }

func hasTable(db *sql.DB, table string) bool {
	var name string
	return db.QueryRow(`SELECT name FROM sqlite_master WHERE type = 'table' AND name = ?`, table).Scan(&name) == nil
}

func hasColumn(db *sql.DB, table, col string) bool {
	cols, err := store.ColumnSet(db, table)
	return err == nil && cols[col]
}

func readSetting(db *sql.DB, key string) string {
	var v string
	if err := db.QueryRow(`SELECT COALESCE(value, '') FROM settings WHERE key = ?`, key).Scan(&v); err != nil {
		return ""
	}
	return v
}

// writeSetting upserts one settings row like FloCafe's writeSetting
// (main/services/whatsapp.ts:468-476).
func writeSetting(db *sql.DB, key, value string) error {
	_, err := db.Exec(`INSERT INTO settings (key, value, updated_at) VALUES (?, ?, ?)
		ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at`,
		key, value, store.NowDB())
	return err
}

// load fills the in-memory state from the DB once (initFromDb,
// main/services/whatsapp.ts:3748-3786).
func (s *Service) load() error {
	if s.loaded {
		return nil
	}
	db, err := openDB()
	if err != nil {
		return err
	}
	s.enabled = readSetting(db, "whatsapp_enabled") == "true"
	s.connectedPhone = readSetting(db, "whatsapp_connected_phone")
	s.loaded = true
	return nil
}

// Enable writes the acknowledgement settings (main/services/whatsapp.ts:1753-1777).
func (s *Service) Enable(userID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if userID == "" {
		userID = "unknown"
	}
	db, err := openDB()
	if err != nil {
		return err
	}
	defer db.Close()
	for k, v := range map[string]string{
		"whatsapp_enabled":                         "true",
		"whatsapp_activated_by_user_id":            userID,
		"whatsapp_activated_at":                    store.NowDB(),
		"whatsapp_disclosure_version_acknowledged": "1",
	} {
		if err := writeSetting(db, k, v); err != nil {
			return err
		}
	}
	s.enabled = true
	s.lastError, s.lastErrorReason = "", ""
	if s.state == "" {
		s.state = "disconnected"
	}
	s.loaded = true
	return nil
}

// Disable turns WhatsApp off and clears the paired phone
// (main/services/whatsapp.go:1779-1823). The session stays in the data folder.
func (s *Service) Disable(ctx context.Context) error {
	s.mu.Lock()
	sender := s.sender
	s.enabled = false
	s.state = "disconnected"
	s.connectedPhone = ""
	s.qr = ""
	s.lastError, s.lastErrorReason = "", ""
	s.cooldownUntil = time.Time{}
	s.mu.Unlock()
	if sender != nil {
		_ = sender.Disconnect(ctx, false)
	}
	db, err := openDB()
	if err != nil {
		return err
	}
	defer db.Close()
	_ = writeSetting(db, "whatsapp_enabled", "false")
	_ = writeSetting(db, "whatsapp_connected_phone", "")
	return nil
}

// ConnectQR starts the QR link (main/services/whatsapp.ts:1825-1866).
func (s *Service) ConnectQR(ctx context.Context) error {
	s.mu.Lock()
	if !s.enabled {
		if err := s.load(); err != nil {
			s.mu.Unlock()
			return err
		}
	}
	if err := s.load(); err != nil {
		s.mu.Unlock()
		return err
	}
	if !s.enabled {
		s.mu.Unlock()
		return errors.New("WhatsApp is not enabled.")
	}
	if s.sender == nil {
		s.sender = NewWhatsMeowSender()
	}
	sender := s.sender
	s.state = "connecting"
	s.qr = ""
	s.lastError, s.lastErrorReason = "", ""
	s.mu.Unlock()
	return sender.Connect(ctx, s.handleEvent)
}

// CancelPairing stops an in-progress link without logging out
// (main/services/whatsapp.ts:1979-2013).
func (s *Service) CancelPairing(ctx context.Context) {
	s.mu.Lock()
	sender := s.sender
	if s.state != "connected" {
		s.state = "disconnected"
		s.qr = ""
	}
	s.mu.Unlock()
	if sender != nil {
		_ = sender.Disconnect(ctx, false)
	}
}

// Disconnect logs out and clears the stored session
// (main/services/whatsapp.ts:2015-2058).
func (s *Service) Disconnect(ctx context.Context) error {
	s.mu.Lock()
	sender := s.sender
	s.state = "disconnected"
	s.connectedPhone = ""
	s.qr = ""
	s.lastError, s.lastErrorReason = "", ""
	s.mu.Unlock()
	if sender != nil {
		_ = sender.Disconnect(ctx, true)
	}
	db, err := openDB()
	if err != nil {
		return err
	}
	defer db.Close()
	return writeSetting(db, "whatsapp_connected_phone", "")
}

// handleEvent applies sender events to state and the message log.
func (s *Service) handleEvent(ev Event) {
	switch ev.Kind {
	case "qr":
		s.mu.Lock()
		s.qr = ev.Code
		s.state = "waiting_qr"
		s.mu.Unlock()
	case "connected":
		s.mu.Lock()
		s.state = "connected"
		s.qr = ""
		if ev.Phone != "" {
			s.connectedPhone = ev.Phone
		}
		s.mu.Unlock()
		if db, err := openDB(); err == nil {
			_ = writeSetting(db, "whatsapp_connected_phone", ev.Phone)
			db.Close()
		}
	case "disconnected":
		s.mu.Lock()
		if s.state != "connected" && s.state != "waiting_qr" {
			s.state = "disconnected"
		} else if s.state == "connected" {
			s.state = "disconnected"
		}
		s.mu.Unlock()
	case "logged_out":
		s.mu.Lock()
		s.state = "disconnected"
		s.connectedPhone = ""
		s.qr = ""
		s.lastError = "WhatsApp logged out. Link the device again."
		s.lastErrorReason = "logged_out"
		s.mu.Unlock()
		if db, err := openDB(); err == nil {
			_ = writeSetting(db, "whatsapp_connected_phone", "")
			db.Close()
		}
	case "error":
		s.mu.Lock()
		s.lastError = ev.Error
		s.lastErrorReason = ev.Reason
		s.state = "disconnected"
		s.mu.Unlock()
	case "incoming":
		if ev.FromMe {
			return
		}
		if ev.Group && s.filterGroups() {
			return // main/services/whatsapp.ts:1441-1443
		}
		if db, err := openDB(); err == nil {
			_, _ = recordInbound(db, ev.Phone, ev.Body, ev.ExternalID)
			db.Close()
		}
	case "receipt":
		if db, err := openDB(); err == nil {
			_ = advanceByExternalID(context.Background(), db, ev.ExternalID, ev.Status)
			db.Close()
		}
	}
}

func (s *Service) filterGroups() bool {
	db, err := openDB()
	if err != nil {
		return true
	}
	defer db.Close()
	v := readSetting(db, "whatsapp_filter_groups")
	if v == "" {
		return true // main/routes/whatsapp.ts:67
	}
	return parseBool(v, true)
}

// SetFilterGroups saves whatsapp_filter_groups (main/routes/whatsapp.ts:72-79).
func SetFilterGroups(on bool) error {
	db, err := openDB()
	if err != nil {
		return err
	}
	defer db.Close()
	v := "false"
	if on {
		v = "true"
	}
	return writeSetting(db, "whatsapp_filter_groups", v)
}

// Status returns the connection status without the raw QR string
// (main/routes/whatsapp.ts:56-68).
func (s *Service) Status() (Status, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.load(); err != nil {
		return Status{}, err
	}
	state := s.state
	if state == "" {
		state = "disconnected"
	}
	if !s.cooldownUntil.IsZero() && s.cooldownUntil.After(s.nowTime()) {
		state = "cooldown"
	}
	fg := true
	if db, err := openDB(); err == nil {
		if v := readSetting(db, "whatsapp_filter_groups"); v != "" {
			fg = parseBool(v, true)
		}
		db.Close()
	}
	return Status{
		Enabled: s.enabled, State: state, ConnectedPhone: s.connectedPhone,
		LastError: s.lastError, LastErrorReason: s.lastErrorReason,
		CooldownUntil: formatCooldown(s.cooldownUntil), FilterGroups: fg,
		HasQr: s.qr != "",
	}, nil
}

func formatCooldown(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format("2006-01-02T15:04:05.000Z")
}

// QRPNG returns a PNG data URL of the current QR string, or "" when no QR is
// waiting (main/routes/whatsapp.ts:88-102 renders the QR as a data URL).
func (s *Service) QRPNG() (string, error) {
	s.mu.Lock()
	code := s.qr
	s.mu.Unlock()
	if code == "" {
		return "", errors.New("no QR available")
	}
	return qrDataURL(code)
}

func (s *Service) nowTime() time.Time {
	if s.now != nil {
		return s.now()
	}
	return time.Now()
}

func (s *Service) sleepFor(d time.Duration) {
	if s.sleep != nil {
		s.sleep(d)
		return
	}
	time.Sleep(d)
}

// Send applies FloCafe's send rules in order
// (main/services/whatsapp.ts:2300-2707).
func (s *Service) Send(ctx context.Context, req SendRequest) SendResult {
	res := s.send(ctx, req)
	return res
}

func (s *Service) send(ctx context.Context, req SendRequest) SendResult {
	existingID := req.RetryMessage
	if existingID == 0 {
		existingID = 0
	}
	fail := func(reason, msg string) SendResult {
		return SendResult{OK: false, MessageID: existingID, Error: msg, Reason: reason}
	}
	db, err := openDB()
	if err != nil {
		return fail("send_failed", err.Error())
	}
	defer db.Close()
	s.mu.Lock()
	_ = s.loadLocked(db)
	enabled := s.enabled
	sender := s.sender
	cooldown := !s.cooldownUntil.IsZero() && s.cooldownUntil.After(s.nowTime())
	s.mu.Unlock()
	if !enabled {
		return fail("feature_off", "WhatsApp is not enabled.")
	}
	if strings.TrimSpace(req.PhoneE164) == "" {
		return fail("no_phone", "Phone number required.")
	}
	if strings.TrimSpace(req.Body) == "" {
		return fail("content_blocked", "Message must be a non-empty string.")
	}
	if IsReportKind(req.Kind) && len([]rune(req.Body)) > MaxBodyChars {
		return fail("content_blocked", fmt.Sprintf("Message must be a non-empty string of at most %d characters.", MaxBodyChars))
	}
	if req.RetryMessage != 0 {
		var status string
		err := db.QueryRow(`SELECT status FROM whatsapp_messages WHERE id = ? AND direction = 'outbound'`, req.RetryMessage).Scan(&status)
		if err == sql.ErrNoRows {
			return SendResult{OK: false, Error: "Message not found.", Reason: "not_found"}
		}
		if err != nil {
			return fail("send_failed", err.Error())
		}
		if status != "failed" {
			return SendResult{OK: false, MessageID: req.RetryMessage, Error: "Only failed messages can be retried.", Reason: "not_failed"}
		}
	}
	if isBlocked(db, req.PhoneE164) {
		return fail("blocked", "This number asked to stop receiving messages.")
	}
	config := loadConfig(db)
	automated := isAutomatedSend(req)
	if automated {
		if config.Safety.QuietHoursEnabled && s.quietHours(config.Safety) {
			return fail("quiet_hours", "Automated messages are paused during quiet hours.")
		}
		if overWeeklyCap(db, req.PhoneE164, config.Safety.MaxPerCustomerPerWeek, existingID, s.nowTime()) {
			return fail("weekly_cap", "Weekly automated message limit reached for this customer.")
		}
	}
	s.mu.Lock()
	connected := s.state == "connected" && sender != nil
	s.mu.Unlock()
	if !connected {
		return fail("not_connected", "Flo is not connected to WhatsApp.")
	}
	if cooldown {
		return fail("cooldown", "Send is temporarily paused.")
	}
	if limited := s.overRateLimit(db, req.PhoneE164, req.Kind, automated, existingID); limited {
		return fail("rate_limited", "Rate limit reached for this number.")
	}
	if contentErr := contentBlocked(req.Body); contentErr != "" {
		return fail("content_blocked", contentErr)
	}
	if s.hasDuplicateBody(req.PhoneE164, req.Body, existingID) {
		return fail("content_blocked", "Identical message sent to this number recently.")
	}

	var bill *billInfo
	if req.BillID != nil {
		bill, _ = loadBill(db, *req.BillID)
		if bill != nil && bill.PaymentStatus != "paid" {
			return fail("send_failed", "Bill is not paid.")
		}
	}
	kind := req.Kind
	customerID := req.CustomerID
	if bill != nil {
		if customerID == "" {
			customerID = bill.CustomerID
			if customerID == "" {
				customerID = bill.OrderCustomerID
			}
		}
		if kind != "auto_followup" && !IsReportKind(kind) && bill.CustomerID != "" &&
			bill.CustomerID == bill.OrderCustomerID {
			kind = "bill_receipt" // main/services/whatsapp.ts:2453-2460
		}
	}
	if kind == "" {
		kind = "manual_reply"
	}
	if IsReportKind(kind) && len([]rune(req.Body)) > MaxBodyChars {
		return fail("content_blocked", fmt.Sprintf("Message must be a non-empty string of at most %d characters.", MaxBodyChars))
	}
	if req.UserID == "rule:nth_visit" && req.BillID != nil && customerID != "" && bill != nil {
		if hasNthVisitMessage(db, *req.BillID, bill.OrderID, customerID) {
			return fail("content_blocked", "Visit milestone message already sent for this order.")
		}
	}

	var messageID int64
	if req.RetryMessage != 0 {
		if err := retryRow(ctx, db, req.RetryMessage, kind, customerID, req.UserID, s.nowTime()); err != nil {
			return SendResult{OK: false, MessageID: req.RetryMessage, Error: "Only failed messages can be retried.", Reason: "not_failed"}
		}
		messageID = req.RetryMessage
	} else {
		messageID, err = recordOutbound(ctx, db, req.PhoneE164, kind, req.Body, req.BillID, customerID, req.UserID, s.nowTime())
		if err != nil {
			return SendResult{OK: false, Error: err.Error(), Reason: "send_failed"}
		}
	}
	s.recordRecentBody(req.PhoneE164, req.Body, messageID)

	// manual_reply: mark seen before typing (main/services/whatsapp.ts:2638-2645).
	stamp := s.nowTime().UTC().Format("2006-01-02 15:04:05")
	if kind == "manual_reply" {
		_ = updateExtra(db, messageID, map[string]any{"seen_at": stamp})
		statusWrite(ctx, db, messageID, "mark_seen")
	}
	_ = updateExtra(db, messageID, map[string]any{"typing_at": stamp})
	statusWrite(ctx, db, messageID, "typing")

	// Random typing delay like FloCafe (main/services/whatsapp.ts:553-559);
	// tests set sleep to a no-op.
	delay := time.Duration(0)
	if s.now != nil && s.sleep != nil {
		delay = typingDelay(len(req.Body))
	}
	if delay > 0 {
		s.sleepFor(delay)
	}
	if isBlocked(db, req.PhoneE164) {
		s.removeRecentBody(req.PhoneE164, messageID)
		_ = updateExtra(db, messageID, map[string]any{"error": "This number asked to stop receiving messages.", "failed_at": s.nowTime().UTC().Format("2006-01-02 15:04:05")})
		statusWrite(ctx, db, messageID, "fail")
		return SendResult{OK: false, MessageID: messageID, Error: "This number asked to stop receiving messages.", Reason: "blocked"}
	}
	extID, sendErr := sender.Send(ctx, req.PhoneE164, req.Body)
	if sendErr != nil {
		_ = updateExtra(db, messageID, map[string]any{"error": sendErr.Error(), "failed_at": s.nowTime().UTC().Format("2006-01-02 15:04:05")})
		statusWrite(ctx, db, messageID, "fail")
		if errors.Is(sendErr, ErrRateLimited) {
			s.triggerCooldown("Send rate-limited by WhatsApp (429). Cooling down for 5 minutes.", cooldownDefault, "rate_limited")
		}
		reason := "send_failed"
		if errors.Is(sendErr, ErrNotOnWhatsApp) {
			reason = "not_on_whatsapp"
		}
		return SendResult{OK: false, MessageID: messageID, Error: sendErr.Error(), Reason: reason}
	}
	_ = recordAttempt(db, messageID, extID)
	// FloCafe waits for the server ACK (main/services/whatsapp.ts:2668-2671);
	// this port marks the row sent when Send returns.
	statusWrite(ctx, db, messageID, "sent")
	_ = updateExtra(db, messageID, map[string]any{"sent_at": stamp})
	s.mu.Lock()
	if s.sentByPhone == nil {
		s.sentByPhone = map[string]time.Time{}
	}
	s.sentByPhone[req.PhoneE164] = s.nowTime()
	s.mu.Unlock()
	return SendResult{OK: true, MessageID: messageID}
}

func (s *Service) loadLocked(db *sql.DB) error {
	if s.loaded {
		return nil
	}
	s.enabled = readSetting(db, "whatsapp_enabled") == "true"
	s.connectedPhone = readSetting(db, "whatsapp_connected_phone")
	s.loaded = true
	return nil
}

func typingDelay(bodyLen int) time.Duration {
	perHundred := (bodyLen + 99) / 100
	if perHundred < 1 {
		perHundred = 1
	}
	return time.Duration(800*perHundred) * time.Millisecond // main/services/whatsapp.ts:553-559 lower bound
}

func (s *Service) triggerCooldown(msg string, d time.Duration, reason string) {
	s.mu.Lock()
	s.cooldownUntil = s.nowTime().Add(d)
	s.lastError = msg
	s.lastErrorReason = reason
	s.mu.Unlock()
}

func (s *Service) quietHours(safety Safety) bool {
	db, err := openDB()
	if err != nil {
		return false
	}
	defer db.Close()
	tz := readSetting(db, "timezone")
	loc, err := time.LoadLocation(tz)
	if err != nil {
		loc = time.UTC
	}
	now := s.nowTime().In(loc).Format("15:04")
	return IsTimeWithinQuietHours(now, safety.QuietHoursStart, safety.QuietHoursEnd)
}

// isAutomatedSend matches main/services/whatsapp.ts:651-657.
func isAutomatedSend(req SendRequest) bool {
	if IsReportKind(req.Kind) {
		return false
	}
	return req.Kind == "auto_followup" || strings.HasPrefix(req.UserID, "rule:")
}

// contentBlocked matches hasShortenerOrNonHttps (main/services/whatsapp.ts:659-677).
var linkRe = regexp.MustCompile(`\bhttps?://[^\s)]+`)

var shortenerHosts = map[string]bool{
	"bit.ly": true, "tinyurl.com": true, "t.co": true, "goo.gl": true, "ow.ly": true,
	"is.gd": true, "buff.ly": true, "shorturl.at": true, "rb.gy": true, "cutt.ly": true,
	"rebrand.ly": true,
}

func contentBlocked(body string) string {
	for _, raw := range linkRe.FindAllString(body, -1) {
		if !strings.HasPrefix(strings.ToLower(raw), "https://") {
			return "Refusing non-HTTPS link: " + sliceRunes(raw, 80)
		}
		u, err := url.Parse(raw)
		if err != nil {
			return "Refusing unparseable URL: " + sliceRunes(raw, 80)
		}
		if shortenerHosts[strings.ToLower(u.Hostname())] {
			return "Refusing URL shortener link: " + strings.ToLower(u.Hostname())
		}
	}
	return ""
}

func (s *Service) hasDuplicateBody(phone, body string, excludeID int64) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	cutoff := s.nowTime().Add(-bodyRepeatWin)
	fresh := s.recent[phone][:0]
	for _, r := range s.recent[phone] {
		if !r.at.Before(cutoff) {
			fresh = append(fresh, r)
		}
	}
	if len(fresh) > 0 {
		s.recent[phone] = fresh
	} else if s.recent != nil {
		delete(s.recent, phone)
	}
	for _, r := range s.recent[phone] {
		if r.body == body && (excludeID == 0 || r.id != excludeID) {
			return true
		}
	}
	return false
}

func (s *Service) recordRecentBody(phone, body string, id int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.recent == nil {
		s.recent = map[string][]recentBody{}
	}
	cutoff := s.nowTime().Add(-bodyRepeatWin)
	var fresh []recentBody
	for _, r := range s.recent[phone] {
		if !r.at.Before(cutoff) && r.id != id {
			fresh = append(fresh, r)
		}
	}
	fresh = append(fresh, recentBody{body: body, at: s.nowTime(), id: id})
	if len(fresh) > recentPerPhone {
		fresh = fresh[len(fresh)-recentPerPhone:]
	}
	s.recent[phone] = fresh
}

func (s *Service) removeRecentBody(phone string, id int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var kept []recentBody
	for _, r := range s.recent[phone] {
		if r.id != id {
			kept = append(kept, r)
		}
	}
	if len(kept) > 0 {
		s.recent[phone] = kept
	} else {
		delete(s.recent, phone)
	}
}

// overRateLimit matches isOverRateLimit (main/services/whatsapp.ts:722-771):
// one hour window per phone and a 30 second minimum gap between sends.
func (s *Service) overRateLimit(db *sql.DB, phone, kind string, skipGap bool, excludeID int64) bool {
	if !skipGap {
		s.mu.Lock()
		last := s.sentByPhone[phone]
		s.mu.Unlock()
		var lastTS sql.NullString
		_ = db.QueryRow(`SELECT MAX(COALESCE(sent_at, typing_at)) FROM whatsapp_messages
			WHERE phone_e164 = ? AND direction = 'outbound' AND (sent_at IS NOT NULL OR typing_at IS NOT NULL)`, phone).Scan(&lastTS)
		if lastTS.Valid && lastTS.String != "" {
			if t, ok := parseDBTime(lastTS.String); ok && t.After(last) {
				last = t
			}
		}
		if !last.IsZero() && s.nowTime().Sub(last) < rateMinGap {
			return true
		}
	}
	oneHourAgo := s.nowTime().Add(-time.Hour).UTC().Format("2006-01-02 15:04:05")
	var count int
	_ = db.QueryRow(`SELECT COUNT(*) FROM whatsapp_messages
		WHERE phone_e164 = ? AND direction = 'outbound' AND queued_at >= ?
		AND (? = 0 OR id != ?)`, phone, oneHourAgo, excludeID, excludeID).Scan(&count)
	return count >= rateMaxPerHour
}

func parseDBTime(v string) (time.Time, bool) {
	for _, layout := range []string{"2006-01-02 15:04:05", time.RFC3339} {
		if t, err := time.Parse(layout, v); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}

// overWeeklyCap matches isOverWeeklyAutomatedCap (main/services/whatsapp.ts:624-649).
func overWeeklyCap(db *sql.DB, phone string, max int, excludeID int64, now time.Time) bool {
	if max <= 0 {
		return false
	}
	sevenDaysAgo := now.Add(-7 * 24 * time.Hour).UTC().Format("2006-01-02 15:04:05")
	var count int
	_ = db.QueryRow(`SELECT COUNT(*) FROM whatsapp_messages
		WHERE phone_e164 = ? AND direction = 'outbound'
		AND kind NOT IN ('z_report', 'daily_sales_report')
		AND (kind = 'auto_followup' OR created_by_user_id LIKE 'rule:%')
		AND queued_at >= ? AND (? = 0 OR id != ?)`, phone, sevenDaysAgo, excludeID, excludeID).Scan(&count)
	return count >= max
}

func isBlocked(db *sql.DB, phone string) bool {
	if !hasTable(db, "whatsapp_blocklist") {
		return false
	}
	var one int
	return db.QueryRow(`SELECT 1 FROM whatsapp_blocklist WHERE phone_e164 = ?`, phone).Scan(&one) == nil
}

func loadConfig(db *sql.DB) Config {
	return NormalizeConfig(readSetting(db, AutomationSettingKey))
}

// GetAutomationConfig reads and normalizes the stored automation config
// (main/services/whatsapp.ts:561-564).
func GetAutomationConfig() (Config, error) {
	db, err := openDB()
	if err != nil {
		return Config{}, err
	}
	defer db.Close()
	return loadConfig(db), nil
}

// SaveAutomationConfig merges the patch into the stored config
// (main/services/whatsapp.ts:566-595): rules are replaced per trigger.
func SaveAutomationConfig(raw json.RawMessage) (Config, error) {
	db, err := openDB()
	if err != nil {
		return Config{}, err
	}
	defer db.Close()
	current := loadConfig(db)
	var patch struct {
		Templates *[]Template `json:"templates"`
		Rules     *[]Rule     `json:"rules"`
		Safety    *safetyIn   `json:"safety"`
	}
	_ = json.Unmarshal(raw, &patch)
	merged := current
	if patch.Templates != nil {
		merged.Templates = *patch.Templates
	}
	if patch.Rules != nil {
		provided := map[string]bool{}
		for _, r := range *patch.Rules {
			t := r.Trigger
			if t == "" {
				t = r.ID
			}
			if validTrigger(t) {
				provided[t] = true
			}
		}
		var rules []Rule
		rules = append(rules, *patch.Rules...)
		for _, r := range current.Rules {
			if !provided[r.Trigger] {
				rules = append(rules, r)
			}
		}
		merged.Rules = rules
	}
	if s := patch.Safety; s != nil {
		if s.AutoOptOutEnabled != nil {
			merged.Safety.AutoOptOutEnabled = *s.AutoOptOutEnabled
		}
		if s.QuietHoursEnabled != nil {
			merged.Safety.QuietHoursEnabled = *s.QuietHoursEnabled
		}
		if s.QuietHoursStart != nil {
			merged.Safety.QuietHoursStart = *s.QuietHoursStart
		}
		if s.QuietHoursEnd != nil {
			merged.Safety.QuietHoursEnd = *s.QuietHoursEnd
		}
		if s.MaxPerCustomerPerWeek != nil {
			merged.Safety.MaxPerCustomerPerWeek = *s.MaxPerCustomerPerWeek
		}
		if s.FeedbackLink != nil {
			merged.Safety.FeedbackLink = *s.FeedbackLink
		}
	}
	mergedJSON, _ := json.Marshal(merged)
	normalized := NormalizeConfig(string(mergedJSON))
	out, _ := json.Marshal(normalized)
	if err := writeSetting(db, AutomationSettingKey, string(out)); err != nil {
		return Config{}, err
	}
	return normalized, nil
}

// ProcessInboundOptOut matches processInboundOptOut (main/services/whatsapp.ts:1171-1178).
func ProcessInboundOptOut(db *sql.DB, phone, body string) bool {
	if phone == "" || !IsAutoOptOutText(body) {
		return false
	}
	if !loadConfig(db).Safety.AutoOptOutEnabled {
		return false
	}
	keyword := sliceRunes(strings.ToUpper(strings.TrimSpace(body)), 40)
	_ = addToBlocklist(db, phone, "Auto opt-out: "+keyword, "system:auto_opt_out", store.NowDB())
	return true
}
