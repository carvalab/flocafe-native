package host

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"

	_ "github.com/ncruces/go-sqlite3/driver"

	"flocafe-nsgo/lan/internal/wire"
)

// Store is the single SQLite writer. One connection and one mutex mean every
// write is serialised; the order id UNIQUE key makes retries idempotent.
type Store struct {
	db      *sql.DB
	writeMu sync.Mutex
}

func OpenStore(path string) (*Store, error) {
	dsn := "file:" + path + "?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=synchronous(NORMAL)&_pragma=foreign_keys(1)"
	db, err := sql.Open("sqlite3", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	s := &Store{db: db}
	if err := s.migrate(); err != nil {
		db.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) Close() error { return s.db.Close() }

func (s *Store) migrate() error {
	_, err := s.db.Exec(`
CREATE TABLE IF NOT EXISTS devices (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  name TEXT NOT NULL,
  token_hash TEXT NOT NULL UNIQUE,
  created_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS orders (
  seq INTEGER PRIMARY KEY AUTOINCREMENT,
  id TEXT NOT NULL UNIQUE,
  client TEXT NOT NULL,
  items_json TEXT NOT NULL,
  total_cents INTEGER NOT NULL,
  created_at TEXT NOT NULL
);`)
	return err
}

func (s *Store) AddDevice(ctx context.Context, name, tokenHash string) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	_, err := s.db.ExecContext(ctx, `INSERT INTO devices(name, token_hash, created_at) VALUES (?,?,?)`,
		name, tokenHash, time.Now().UTC().Format(time.RFC3339Nano))
	return err
}

func (s *Store) HasDevice(ctx context.Context, tokenHash string) bool {
	var one int
	err := s.db.QueryRowContext(ctx, `SELECT 1 FROM devices WHERE token_hash = ?`, tokenHash).Scan(&one)
	return err == nil
}

// CreateOrder inserts once. A retry of the same order id returns the stored
// ack with Duplicate=true instead of adding a row.
func (s *Store) CreateOrder(ctx context.Context, o wire.Order) (wire.Ack, error) {
	items, err := json.Marshal(o.Items)
	if err != nil {
		return wire.Ack{}, err
	}
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO orders(id, client, items_json, total_cents, created_at) VALUES (?,?,?,?,?)
		 ON CONFLICT(id) DO NOTHING`,
		o.ID, o.Client, string(items), o.TotalCents, time.Now().UTC().Format(time.RFC3339Nano))
	if err != nil {
		return wire.Ack{}, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return wire.Ack{}, err
	}
	if n == 0 {
		var ack wire.Ack
		err := s.db.QueryRowContext(ctx, `SELECT seq, id, total_cents FROM orders WHERE id = ?`, o.ID).
			Scan(&ack.Seq, &ack.ID, &ack.TotalCents)
		if err != nil {
			return wire.Ack{}, err
		}
		ack.Duplicate = true
		return ack, nil
	}
	seq, err := res.LastInsertId()
	if err != nil {
		return wire.Ack{}, err
	}
	return wire.Ack{ID: o.ID, TotalCents: o.TotalCents, Seq: seq}, nil
}

func (s *Store) ListOrders(ctx context.Context) ([]wire.Order, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT seq, id, client, items_json, total_cents FROM orders ORDER BY seq`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []wire.Order
	for rows.Next() {
		var (
			seq     int64
			id      string
			client  string
			itemsJS string
			total   int64
		)
		if err := rows.Scan(&seq, &id, &client, &itemsJS, &total); err != nil {
			return nil, err
		}
		var items []wire.Item
		if err := json.Unmarshal([]byte(itemsJS), &items); err != nil {
			return nil, fmt.Errorf("order %d: %w", seq, err)
		}
		out = append(out, wire.Order{ID: id, Client: client, Items: items, TotalCents: total})
	}
	return out, rows.Err()
}

func (s *Store) CountOrders(ctx context.Context) (int, error) {
	var n int
	err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM orders`).Scan(&n)
	return n, err
}

var errNoStore = errors.New("no store")
