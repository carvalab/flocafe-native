package flows

import (
	"context"
	"database/sql"
	"fmt"
	"sync"

	"app/machine"
)

// Observer hears every status write: the table, the row id and the new status.
// It runs inside the caller's transaction context and must not block. It
// returns the work to run after the commit (such as an SSE publish), or nil.
// A write outside a transaction runs that work at once.
type Observer func(ctx context.Context, x Execer, table string, id any, status string) func()

var (
	observerMu sync.Mutex
	observer   Observer

	// after holds the work each open transaction left for after its commit.
	afterMu sync.Mutex
	after   = map[*sql.Tx][]func(){}
)

// Observe installs o as the status observer and returns a function that
// removes it when o is still the installed one.
func Observe(o Observer) (stop func()) {
	observerMu.Lock()
	observer = o
	observerMu.Unlock()
	return func() {
		observerMu.Lock()
		if observer != nil {
			observer = nil
		}
		observerMu.Unlock()
	}
}

func notify(ctx context.Context, x Execer, table string, id any, status string) {
	observerMu.Lock()
	o := observer
	observerMu.Unlock()
	if o == nil {
		return
	}
	post := o(ctx, x, table, id, status)
	if post == nil {
		return
	}
	if tx, ok := x.(*sql.Tx); ok {
		afterMu.Lock()
		after[tx] = append(after[tx], post)
		afterMu.Unlock()
		return
	}
	post()
}

// Commit commits tx and then runs the work its status writes left. A failed
// commit runs nothing.
func Commit(tx *sql.Tx) error {
	if err := tx.Commit(); err != nil {
		takeAfter(tx)
		return err
	}
	for _, f := range takeAfter(tx) {
		f()
	}
	return nil
}

// Rollback rolls tx back and drops the work its status writes left.
func Rollback(tx *sql.Tx) error {
	takeAfter(tx)
	return tx.Rollback()
}

func takeAfter(tx *sql.Tx) []func() {
	afterMu.Lock()
	defer afterMu.Unlock()
	fns := after[tx]
	delete(after, tx)
	return fns
}

// Execer fits both *sql.DB and *sql.Tx.
type Execer interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// Flow binds a machine definition to its table and columns.
type Flow[C any] struct {
	Def          machine.Def[C]
	Table        string
	IDColumn     string
	StatusColumn string
}

// Database flows ready for Move and Init.
var (
	OrderFlow       = Flow[OrderCtx]{Def: Order, Table: "orders", IDColumn: "id", StatusColumn: "status"}
	ItemFlow        = Flow[ItemCtx]{Def: Item, Table: "order_items", IDColumn: "id", StatusColumn: "status"}
	BillFlow        = Flow[BillCtx]{Def: Bill, Table: "bills", IDColumn: "id", StatusColumn: "payment_status"}
	CashSessionFlow = Flow[CashSessionCtx]{Def: CashSession, Table: "cash_sessions", IDColumn: "id", StatusColumn: "status"}
	TableFlow       = Flow[TableCtx]{Def: Table, Table: "tables", IDColumn: "id", StatusColumn: "status"}
	WhatsAppFlow    = Flow[WhatsAppCtx]{Def: WhatsAppMessage, Table: "whatsapp_messages", IDColumn: "id", StatusColumn: "status"}
)

// Move reads the current status, runs the machine, and writes the next state
// with compare-and-set. A concurrent change returns a stale_state refusal.
func Move[C any](ctx context.Context, x Execer, f Flow[C], id any, c C, e machine.Event) (string, []machine.Effect, error) {
	var current string
	sel := fmt.Sprintf("SELECT %s FROM %s WHERE %s = ?", f.StatusColumn, f.Table, f.IDColumn)
	if err := x.QueryRowContext(ctx, sel, id).Scan(&current); err != nil {
		return "", nil, err
	}
	next, _, effects, err := f.Def.Apply(current, c, e)
	if err != nil {
		return "", nil, err
	}
	upd := fmt.Sprintf("UPDATE %s SET %s = ? WHERE %s = ? AND %s = ?", f.Table, f.StatusColumn, f.IDColumn, f.StatusColumn)
	res, err := x.ExecContext(ctx, upd, next, id, current)
	if err != nil {
		return "", nil, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return "", nil, err
	}
	if n == 0 {
		return "", nil, &machine.RefusalError{Reasons: []machine.Reason{{
			Code:    "stale_state",
			Message: RefusalMessage("stale_state"),
		}}}
	}
	notify(ctx, x, f.Table, id, next)
	return next, effects, nil
}

// Init sets the Initial state right after an INSERT that omits the status column.
func Init[C any](ctx context.Context, x Execer, f Flow[C], id any) error {
	upd := fmt.Sprintf("UPDATE %s SET %s = ? WHERE %s = ?", f.Table, f.StatusColumn, f.IDColumn)
	res, err := x.ExecContext(ctx, upd, f.Def.Initial, id)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return &machine.RefusalError{Reasons: []machine.Reason{{
			Code:    "row_not_found",
			Message: RefusalMessage("row_not_found"),
		}}}
	}
	notify(ctx, x, f.Table, id, f.Def.Initial)
	return nil
}

// ---------- tax pack status (configuration rows, not a state-machine flow) ----------
// Tax pack rows carry a `status` column. Their writes live here because only
// app/flows writes a status column (app/machine/enforce_test.go). They mirror
// main/routes/tax-packs.ts persistPackArtifacts and activateInstalledPack.

func CreateTaxPack(tx *sql.Tx, id, country, now string) error {
	if _, err := tx.Exec(`INSERT INTO country_packs (id, publisher, country, jurisdiction, active_version_id, created_at, updated_at)
		VALUES (?, 'local', ?, '*', NULL, ?, ?)`, id, country, now, now); err != nil {
		return err
	}
	_, err := tx.Exec(`UPDATE country_packs SET status = 'installed' WHERE id = ?`, id)
	return err
}

func InstallTaxPackVersion(tx *sql.Tx, id, packID, version, manifestJSON, packJSON, digest, effectiveFrom, minFloVersion, publishedAt, now string) error {
	if _, err := tx.Exec(`INSERT INTO country_pack_versions (id, pack_id, version, schema_version, manifest_json, pack_json, digest, signature,
		effective_from, effective_to, min_flo_version, published_at, created_at)
		VALUES (?, ?, ?, 1, ?, ?, ?, NULL, ?, NULL, ?, ?, ?)`,
		id, packID, version, manifestJSON, packJSON, digest, effectiveFrom, minFloVersion, publishedAt, now); err != nil {
		return err
	}
	_, err := tx.Exec(`UPDATE country_pack_versions SET status = 'installed' WHERE id = ?`, id)
	return err
}

func ActivateTaxPack(tx *sql.Tx, packID, versionID, previousVersionID, country, now string) error {
	if _, err := tx.Exec(`UPDATE country_packs SET status = 'installed', updated_at = ? WHERE country = ? AND id != ?`,
		now, country, packID); err != nil {
		return err
	}
	if previousVersionID != "" && previousVersionID != versionID {
		if _, err := tx.Exec(`UPDATE country_pack_versions SET status = 'installed' WHERE id = ?`, previousVersionID); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(`UPDATE country_packs SET active_version_id = ?, status = 'active', updated_at = ? WHERE id = ?`,
		versionID, now, packID); err != nil {
		return err
	}
	_, err := tx.Exec(`UPDATE country_pack_versions SET status = 'active' WHERE id = ?`, versionID)
	return err
}
