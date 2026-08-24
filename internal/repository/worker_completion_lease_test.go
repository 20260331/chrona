package repository

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"io"
	"strings"
	"sync"
	"testing"

	"github.com/chrona/chrona/internal/domain"
)

func TestCompleteAttemptRejectsExpiredLease(t *testing.T) {
	completionLeaseDriverOnce.Do(func() { sql.Register("completion-lease-guard", completionLeaseDriver{}) })
	db, err := sql.Open("completion-lease-guard", "")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	store := &Store{DB: db}
	err = store.CompleteAttempt(context.Background(), "worker-1", "attempt-1", domain.OutcomeSuccess, "", map[string]any{}, nil)
	if !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("CompleteAttempt error = %v, want expired lease conflict", err)
	}
}

var completionLeaseDriverOnce sync.Once

type completionLeaseDriver struct{}

func (completionLeaseDriver) Open(string) (driver.Conn, error) { return completionLeaseConn{}, nil }

type completionLeaseConn struct{}

func (completionLeaseConn) Prepare(string) (driver.Stmt, error) {
	return nil, errors.New("Prepare not expected")
}
func (completionLeaseConn) Close() error              { return nil }
func (completionLeaseConn) Begin() (driver.Tx, error) { return completionLeaseTx{}, nil }
func (completionLeaseConn) BeginTx(context.Context, driver.TxOptions) (driver.Tx, error) {
	return completionLeaseTx{}, nil
}
func (completionLeaseConn) ExecContext(context.Context, string, []driver.NamedValue) (driver.Result, error) {
	return driver.RowsAffected(1), nil
}
func (completionLeaseConn) QueryContext(_ context.Context, query string, _ []driver.NamedValue) (driver.Rows, error) {
	if strings.Contains(query, "SELECT r.id,r.max_attempts,r.attempt_count,r.status") {
		if strings.Contains(query, "a.lease_until>now()") {
			return &completionLeaseRows{}, nil
		}
		return &completionLeaseRows{columns: []string{"id", "max_attempts", "attempt_count", "status"}, values: [][]driver.Value{{"run-1", int64(3), int64(1), domain.RunRunning}}}, nil
	}
	return &completionLeaseRows{columns: []string{"sequence"}, values: [][]driver.Value{{int64(1)}}}, nil
}

type completionLeaseTx struct{}

func (completionLeaseTx) Commit() error   { return nil }
func (completionLeaseTx) Rollback() error { return nil }

type completionLeaseRows struct {
	columns []string
	values  [][]driver.Value
	index   int
}

func (r *completionLeaseRows) Columns() []string {
	return r.columns
}
func (r *completionLeaseRows) Close() error { return nil }
func (r *completionLeaseRows) Next(dest []driver.Value) error {
	if r.index >= len(r.values) {
		return io.EOF
	}
	copy(dest, r.values[r.index])
	r.index++
	return nil
}
