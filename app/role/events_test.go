package role_test

import (
	"context"
	"crypto/tls"
	"database/sql"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"app/flows"
	"app/hub"
	"app/internal/testdb"
	"app/machine"
	"app/role"
)

func eventHub(t *testing.T) (string, *hub.Hub) {
	t.Helper()
	h, err := hub.New(hub.Config{DataDir: t.TempDir(), HostID: "role-events", DisableMDNS: true})
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewUnstartedServer(h.Handler())
	srv.TLS = &tls.Config{Certificates: []tls.Certificate{h.Cert()}}
	srv.StartTLS()
	t.Cleanup(func() {
		srv.Close()
		_ = h.Close()
	})
	return strings.TrimPrefix(srv.URL, "https://"), h
}

func TestNextEventGetsItemStatusEvent(t *testing.T) {
	dbFile := testdb.Copy(t)
	srvAddr, h := eventHub(t)
	seedUser(t, "u-events", "Events", "owner")
	deviceDir := t.TempDir()
	t.Setenv("FLO_DATA_DIR", deviceDir)
	t.Setenv("FLO_NO_MDNS", "1")
	if err := role.SelectRole(role.Waiter); err != nil {
		t.Fatal(err)
	}
	if err := role.SetHubAddress(srvAddr); err != nil {
		t.Fatal(err)
	}
	if _, err := role.SignIn("u-events", "1234"); err != nil {
		t.Fatal(err)
	}
	if h.Pin() == "" {
		t.Fatal("hub has no pin")
	}
	db, err := sql.Open("sqlite3", "file:"+dbFile)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	res, err := db.Exec(`INSERT INTO orders (order_number, table_id, type, status) VALUES ('ORD-EV', 'tbl-1c27b5d3', 'dine_in', 'pending')`)
	if err != nil {
		t.Fatal(err)
	}
	orderID, _ := res.LastInsertId()
	res, err = db.Exec(`INSERT INTO order_items (order_id, product_id, product_name, unit_price, quantity, subtotal, total, status)
		VALUES (?, 'prod-demo-cola', 'Cola', 60, 1, 60, 60, 'pending')`, orderID)
	if err != nil {
		t.Fatal(err)
	}
	itemID, _ := res.LastInsertId()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	type result struct {
		ev  hub.Event
		err error
	}
	ch := make(chan result, 1)
	go func() {
		ev, err := role.NextEvent(ctx, 0)
		ch <- result{ev, err}
	}()
	time.Sleep(300 * time.Millisecond)
	tx, err := db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer flows.Rollback(tx)
	if _, _, err := flows.Move(context.Background(), tx, flows.ItemFlow, itemID, flows.ItemCtx{}, machine.Event{Name: "cancel_all"}); err != nil {
		t.Fatal(err)
	}
	if err := flows.Commit(tx); err != nil {
		t.Fatal(err)
	}
	select {
	case got := <-ch:
		if got.err != nil {
			t.Fatal(got.err)
		}
		b, _ := json.Marshal(got.ev)
		t.Logf("event: %s", b)
		if got.ev.Kind != "item" || got.ev.OrderID != orderID || got.ev.Seq < 1 {
			t.Fatalf("event = %+v, want item for order %d", got.ev, orderID)
		}
	case <-time.After(8 * time.Second):
		t.Fatal("no SSE event returned by NextEvent")
	}
	role.SignOut()
}
