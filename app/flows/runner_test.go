package flows

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"testing"

	"app/machine"
	_ "github.com/ncruces/go-sqlite3/driver"
)

func openRunnerDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite3", "file:"+filepath.Join(t.TempDir(), "runner.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if _, err := db.Exec(`CREATE TABLE orders (id INTEGER PRIMARY KEY, status TEXT DEFAULT 'x', note TEXT DEFAULT '')`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO orders (id) VALUES (1)`); err != nil {
		t.Fatal(err)
	}
	return db
}

func TestInitAndMove(t *testing.T) {
	db := openRunnerDB(t)
	ctx := context.Background()
	if err := Init(ctx, db, OrderFlow, 1); err != nil {
		t.Fatalf("Init: %v", err)
	}
	var status string
	if err := db.QueryRow(`SELECT status FROM orders WHERE id = 1`).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "pending" {
		t.Fatalf("after Init status = %q, want pending", status)
	}
	next, _, err := Move(ctx, db, OrderFlow, 1, OrderCtx{}, machine.Event{Name: "prepare"})
	if err != nil {
		t.Fatalf("Move: %v", err)
	}
	if next != "preparing" {
		t.Fatalf("next = %q, want preparing", next)
	}
	if err := db.QueryRow(`SELECT status FROM orders WHERE id = 1`).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "preparing" {
		t.Fatalf("stored status = %q, want preparing", status)
	}
}

func TestMoveRefusalDoesNotWrite(t *testing.T) {
	db := openRunnerDB(t)
	ctx := context.Background()
	if err := Init(ctx, db, OrderFlow, 1); err != nil {
		t.Fatal(err)
	}
	_, _, err := Move(ctx, db, OrderFlow, 1, OrderCtx{}, machine.Event{Name: "start_preparing"})
	var refusal *machine.RefusalError
	if !errors.As(err, &refusal) {
		t.Fatalf("err = %T %v, want RefusalError", err, err)
	}
	var status string
	if err := db.QueryRow(`SELECT status FROM orders WHERE id = 1`).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "pending" {
		t.Fatalf("status = %q, want pending", status)
	}
}

// raceExecer changes the row just before the compare-and-set UPDATE lands.
type raceExecer struct{ db *sql.DB }

func (r raceExecer) QueryRowContext(ctx context.Context, q string, args ...any) *sql.Row {
	return r.db.QueryRowContext(ctx, q, args...)
}

func (r raceExecer) ExecContext(ctx context.Context, q string, args ...any) (sql.Result, error) {
	if len(args) >= 2 && q[:6] == "UPDATE" {
		id := args[1]
		if _, err := r.db.ExecContext(ctx, `UPDATE orders SET status = 'ready' WHERE id = ?`, id); err != nil {
			return nil, err
		}
	}
	return r.db.ExecContext(ctx, q, args...)
}

func TestMoveStaleState(t *testing.T) {
	db := openRunnerDB(t)
	ctx := context.Background()
	if err := Init(ctx, db, OrderFlow, 1); err != nil {
		t.Fatal(err)
	}
	_, _, err := Move(ctx, raceExecer{db}, OrderFlow, 1, OrderCtx{}, machine.Event{Name: "prepare"})
	var refusal *machine.RefusalError
	if !errors.As(err, &refusal) || refusal.Code() != "stale_state" {
		t.Fatalf("err = %v, want stale_state", err)
	}
	var status string
	if err := db.QueryRow(`SELECT status FROM orders WHERE id = 1`).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "ready" {
		t.Fatalf("status = %q, want ready (the racing writer wins)", status)
	}
}

func TestMoveReturnsEffects(t *testing.T) {
	db, err := sql.Open("sqlite3", "file:"+filepath.Join(t.TempDir(), "fx.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`CREATE TABLE fx (id INTEGER PRIMARY KEY, status TEXT DEFAULT 'a')`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO fx (id) VALUES (1)`); err != nil {
		t.Fatal(err)
	}
	def := machine.Def[int]{
		ID: "fx", Initial: "a", States: []string{"a", "b"},
		T: []machine.T[int]{{
			Event: "go", From: []string{"a"}, To: "b",
			Update: func(c int, _ machine.Event) (int, []machine.Effect) {
				return c + 1, []machine.Effect{{Kind: "fx_effect", Data: 7}}
			},
		}},
	}
	flow := Flow[int]{Def: def, Table: "fx", IDColumn: "id", StatusColumn: "status"}
	if err := Init(context.Background(), db, flow, 1); err != nil {
		t.Fatal(err)
	}
	next, effects, err := Move(context.Background(), db, flow, 1, 0, machine.Event{Name: "go"})
	if err != nil || next != "b" || len(effects) != 1 || effects[0].Kind != "fx_effect" {
		t.Fatalf("Move = %q %v %v", next, effects, err)
	}
}

func TestMoveUsesTx(t *testing.T) {
	db := openRunnerDB(t)
	ctx := context.Background()
	if err := Init(ctx, db, OrderFlow, 1); err != nil {
		t.Fatal(err)
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := Move(ctx, tx, OrderFlow, 1, OrderCtx{}, machine.Event{Name: "prepare"}); err != nil {
		_ = tx.Rollback()
		t.Fatal(err)
	}
	if err := tx.Rollback(); err != nil {
		t.Fatal(err)
	}
	var status string
	if err := db.QueryRow(`SELECT status FROM orders WHERE id = 1`).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "pending" {
		t.Fatalf("rollback left status = %q, want pending", status)
	}
}
