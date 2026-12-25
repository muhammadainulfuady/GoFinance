package database

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type txRecorder struct {
	mu         sync.Mutex
	begun      int
	committed  int
	rolledBack int
}

type fakeDriver struct {
	rec *txRecorder
}

func (d *fakeDriver) Open(string) (driver.Conn, error) {
	return &fakeConn{rec: d.rec}, nil
}

type fakeConn struct {
	rec *txRecorder
}

func (c *fakeConn) Prepare(string) (driver.Stmt, error) { return nil, nil }
func (c *fakeConn) Close() error                        { return nil }
func (c *fakeConn) Begin() (driver.Tx, error)           { return c.BeginTx(context.Background(), driver.TxOptions{}) }
func (c *fakeConn) BeginTx(context.Context, driver.TxOptions) (driver.Tx, error) {
	c.rec.mu.Lock()
	c.rec.begun++
	c.rec.mu.Unlock()
	return &fakeTx{rec: c.rec}, nil
}

type fakeTx struct {
	rec *txRecorder
}

func (t *fakeTx) Commit() error {
	t.rec.mu.Lock()
	t.rec.committed++
	t.rec.mu.Unlock()
	return nil
}

func (t *fakeTx) Rollback() error {
	t.rec.mu.Lock()
	t.rec.rolledBack++
	t.rec.mu.Unlock()
	return nil
}

var registerOnce sync.Once
var sharedRecorder = &txRecorder{}

func openFakeDB(t *testing.T) (*sql.DB, *txRecorder) {
	t.Helper()
	registerOnce.Do(func() {
		sql.Register("gofinance_fake_tx", &fakeDriver{rec: sharedRecorder})
	})

	sharedRecorder.mu.Lock()
	sharedRecorder.begun = 0
	sharedRecorder.committed = 0
	sharedRecorder.rolledBack = 0
	sharedRecorder.mu.Unlock()

	db, err := sql.Open("gofinance_fake_tx", "")
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	return db, sharedRecorder
}

func TestWithTx_CommitOnSuccess(t *testing.T) {
	db, rec := openFakeDB(t)

	err := WithTx(context.Background(), db, func(tx *sql.Tx) error {
		require.NotNil(t, tx)
		return nil
	})

	require.NoError(t, err)
	assert.Equal(t, 1, rec.begun)
	assert.Equal(t, 1, rec.committed)
	assert.Equal(t, 0, rec.rolledBack)
}

func TestWithTx_RollbackOnError(t *testing.T) {
	db, rec := openFakeDB(t)
	sentinel := errors.New("insufficient balance")

	err := WithTx(context.Background(), db, func(tx *sql.Tx) error {
		return sentinel
	})

	require.ErrorIs(t, err, sentinel)
	assert.Equal(t, 1, rec.begun)
	assert.Equal(t, 0, rec.committed)
	assert.Equal(t, 1, rec.rolledBack)
}

func TestWithTx_RollbackAndRepanicOnPanic(t *testing.T) {
	db, rec := openFakeDB(t)

	assert.PanicsWithValue(t, "unexpected bug", func() {
		_ = WithTx(context.Background(), db, func(tx *sql.Tx) error {
			panic("unexpected bug")
		})
	})

	assert.Equal(t, 1, rec.begun)
	assert.Equal(t, 0, rec.committed)
	assert.Equal(t, 1, rec.rolledBack)
}

func TestWithTx_NilGuards(t *testing.T) {
	db, _ := openFakeDB(t)

	err := WithTx(context.Background(), nil, func(tx *sql.Tx) error { return nil })
	require.Error(t, err)
	assert.Contains(t, err.Error(), "db is required")

	err = WithTx(context.Background(), db, nil)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "transaction callback is required")
}
