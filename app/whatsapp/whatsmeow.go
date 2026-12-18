package whatsapp

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/store/sqlstore"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
	waLog "go.mau.fi/whatsmeow/util/log"
	"google.golang.org/protobuf/proto"
)

// authDir is the app data folder subdirectory for the WhatsApp session.
// FloCafe keeps Baileys auth outside flo.db at userData/whatsapp-auth
// (main/services/whatsapp.ts:163,464-466); this port keeps whatsmeow's
// sqlite session there too, not in flo.db.
func authDir() string {
	base := os.Getenv("FLO_DATA_DIR")
	if base == "" {
		if dir, err := os.UserConfigDir(); err == nil {
			base = filepath.Join(dir, "dev.nsgo.app")
		} else {
			home, _ := os.UserHomeDir()
			base = filepath.Join(home, ".local", "share", "dev.nsgo.app")
		}
	}
	return filepath.Join(base, AuthDirName)
}

// whatsMeowSender is the real Sender: go.mau.fi/whatsmeow with the session
// store in the app data folder (authDir/whatsmeow.db), outside flo.db.
type whatsMeowSender struct {
	mu        sync.Mutex
	cli       *whatsmeow.Client
	container *sqlstore.Container
	emit      func(Event)
	cancel    context.CancelFunc
}

// NewWhatsMeowSender returns the real WhatsApp link.
func NewWhatsMeowSender() Sender { return &whatsMeowSender{} }

func (s *whatsMeowSender) Connect(ctx context.Context, emit func(Event)) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cli != nil && s.cli.IsConnected() {
		return nil
	}
	dir := authDir()
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	dbPath := filepath.Join(dir, "whatsmeow.db")
	container, err := sqlstore.New(ctx, "sqlite3",
		"file:"+dbPath+"?_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)", waLog.Noop)
	if err != nil {
		return fmt.Errorf("whatsapp session store: %w", err)
	}
	device, err := container.GetFirstDevice(ctx)
	if err != nil {
		_ = container.Close()
		return err
	}
	if device == nil {
		device = container.NewDevice()
	}
	cli := whatsmeow.NewClient(device, waLog.Noop)
	s.cli = cli
	s.container = container
	s.emit = emit
	connectCtx, cancel := context.WithCancel(context.Background())
	s.cancel = cancel

	cli.AddEventHandler(func(raw any) {
		switch evt := raw.(type) {
		case *events.Message:
			if evt.Info.IsFromMe {
				return
			}
			text := messageText(evt.Message)
			if text == "" {
				return
			}
			phone := jidPhone(evt.Info.Chat)
			if phone == "" {
				phone = jidPhone(evt.Info.Sender)
			}
			emit(Event{Kind: "incoming", Phone: phone, Body: text,
				ExternalID: string(evt.Info.ID), Group: evt.Info.IsGroup, FromMe: evt.Info.IsFromMe})
		case *events.Receipt:
			status := ""
			switch evt.Type {
			case types.ReceiptTypeDelivered:
				status = "delivered"
			case types.ReceiptTypeRead:
				status = "read"
			}
			if status == "" {
				return
			}
			for _, id := range evt.MessageIDs {
				emit(Event{Kind: "receipt", ExternalID: string(id), Status: status})
			}
		case *events.Connected:
			phone := ""
			if cli.Store != nil && cli.Store.ID != nil {
				phone = "+" + cli.Store.ID.User
			}
			emit(Event{Kind: "connected", Phone: phone})
		case *events.Disconnected:
			emit(Event{Kind: "disconnected"})
		case *events.LoggedOut:
			emit(Event{Kind: "logged_out"})
		case *events.StreamError:
			emit(Event{Kind: "error", Error: "WhatsApp stream error", Reason: "stream_error"})
		}
	})

	if cli.Store.ID == nil {
		qrChan, err := cli.GetQRChannel(connectCtx)
		if err != nil {
			cancel()
			_ = container.Close()
			s.cli, s.container, s.cancel = nil, nil, nil
			return err
		}
		if err := cli.Connect(); err != nil {
			cancel()
			_ = container.Close()
			s.cli, s.container, s.cancel = nil, nil, nil
			return err
		}
		go func() {
			for item := range qrChan {
				switch item.Event {
				case "code":
					emit(Event{Kind: "qr", Code: item.Code})
				case "success":
					return
				case "timeout":
					emit(Event{Kind: "error", Error: "QR code expired. Try again.", Reason: "qr_timeout"})
					return
				case "error":
					reason := "pair_error"
					msg := "Pairing failed."
					if item.Error != nil {
						msg = item.Error.Error()
					}
					emit(Event{Kind: "error", Error: msg, Reason: reason})
					return
				}
			}
		}()
		return nil
	}
	if err := cli.Connect(); err != nil {
		cancel()
		_ = container.Close()
		s.cli, s.container, s.cancel = nil, nil, nil
		return err
	}
	return nil
}

func messageText(msg *waE2E.Message) string {
	if msg == nil {
		return ""
	}
	if v := msg.GetConversation(); v != "" {
		return v
	}
	if v := msg.GetExtendedTextMessage().GetText(); v != "" {
		return v
	}
	if v := msg.GetImageMessage().GetCaption(); v != "" {
		return v
	}
	if v := msg.GetVideoMessage().GetCaption(); v != "" {
		return v
	}
	return ""
}

func jidPhone(jid types.JID) string {
	if jid.User == "" {
		return ""
	}
	return "+" + jid.User
}

func (s *whatsMeowSender) Disconnect(ctx context.Context, logout bool) error {
	s.mu.Lock()
	cli, container, cancel := s.cli, s.container, s.cancel
	s.cli, s.container, s.cancel = nil, nil, nil
	s.mu.Unlock()
	if cancel != nil {
		cancel()
	}
	if cli != nil {
		if logout {
			_ = cli.Logout(ctx)
		}
		cli.Disconnect()
	}
	if logout && container != nil {
		if dev, err := container.GetFirstDevice(ctx); err == nil && dev != nil {
			_ = container.DeleteDevice(ctx, dev)
		}
	}
	if container != nil {
		_ = container.Close()
	}
	return nil
}

func (s *whatsMeowSender) Send(ctx context.Context, phoneE164, body string) (string, error) {
	s.mu.Lock()
	cli := s.cli
	s.mu.Unlock()
	if cli == nil || !cli.IsConnected() {
		return "", ErrNotConnected
	}
	phone := strings.TrimPrefix(strings.TrimSpace(phoneE164), "+")
	results, err := cli.IsOnWhatsApp(ctx, []string{phone})
	if err != nil {
		return "", err
	}
	if len(results) == 0 || !results[0].IsIn {
		return "", ErrNotOnWhatsApp
	}
	resp, err := cli.SendMessage(ctx, results[0].JID, &waE2E.Message{Conversation: proto.String(body)})
	if err != nil {
		if strings.Contains(err.Error(), "429") {
			return "", fmt.Errorf("%w: %v", ErrRateLimited, err)
		}
		return "", err
	}
	if resp.ID == "" {
		return "", errors.New("WhatsApp returned no message id")
	}
	return string(resp.ID), nil
}
