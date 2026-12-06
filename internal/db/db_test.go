package db

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"testing"

	"github.com/phani-kb/multilog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOpen(t *testing.T) {
	logger, _ := multilog.NewTestLogger(t)
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "test_open.db")

	database, err := Open(ctx, logger, dbPath, true)
	require.NoError(t, err)
	require.NotNil(t, database)
	defer database.Close() // nolint: errcheck

	_, statErr := os.Stat(dbPath)
	assert.NoError(t, statErr)
}

func TestOpen_ForceRecreate(t *testing.T) {
	logger, _ := multilog.NewTestLogger(t)
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "test_recreate.db")

	db1, err := Open(ctx, logger, dbPath, true)
	require.NoError(t, err)
	db1.Close() // nolint: errcheck

	db2, err := Open(ctx, logger, dbPath, true)
	require.NoError(t, err)
	require.NotNil(t, db2)
	defer db2.Close() // nolint: errcheck
}

func TestOpen_ExistingDB(t *testing.T) {
	logger, _ := multilog.NewTestLogger(t)
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "test_existing.db")

	db1, err := Open(ctx, logger, dbPath, true)
	require.NoError(t, err)
	db1.Close() // nolint: errcheck

	db2, err := Open(ctx, logger, dbPath, false)
	require.NoError(t, err)
	require.NotNil(t, db2)
	defer db2.Close() // nolint: errcheck
}

func TestClose(t *testing.T) {
	logger, _ := multilog.NewTestLogger(t)
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "test_close.db")

	database, err := Open(ctx, logger, dbPath, true)
	require.NoError(t, err)
	require.NotNil(t, database)

	err = database.Close()
	assert.NoError(t, err)

	database.readConn = nil
	database.writeConn = nil
	err = database.Close()
	assert.NoError(t, err)
}

func TestConn(t *testing.T) {
	logger, _ := multilog.NewTestLogger(t)
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "test_conn.db")

	database, err := Open(ctx, logger, dbPath, true)
	require.NoError(t, err)
	defer database.Close() // nolint: errcheck

	conn := database.ReadConn()
	assert.NotNil(t, conn)

	err = conn.Ping()
	assert.NoError(t, err)
}

func TestPath(t *testing.T) {
	logger, _ := multilog.NewTestLogger(t)
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "test_path.db")

	database, err := Open(ctx, logger, dbPath, true)
	require.NoError(t, err)
	defer database.Close() // nolint: errcheck

	assert.Equal(t, dbPath, database.Path())
}

func TestVacuum(t *testing.T) {
	logger, _ := multilog.NewTestLogger(t)
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "test_vacuum.db")

	database, err := Open(ctx, logger, dbPath, true)
	require.NoError(t, err)
	defer database.Close() // nolint: errcheck

	_, err = database.writeConn.Exec("CREATE TABLE IF NOT EXISTS test_table (id INTEGER PRIMARY KEY, data TEXT)")
	require.NoError(t, err)

	for i := 0; i < 100; i++ {
		_, err = database.writeConn.Exec("INSERT INTO test_table (data) VALUES (?)", "test data")
		require.NoError(t, err)
	}

	_, err = database.writeConn.Exec("DELETE FROM test_table")
	require.NoError(t, err)

	err = database.Vacuum()
	assert.NoError(t, err)
}

func TestOpenInspect(t *testing.T) {
	logger, _ := multilog.NewTestLogger(t)
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "test_inspect.db")

	db1, err := Open(ctx, logger, dbPath, true)
	require.NoError(t, err)
	db1.Close() // nolint: errcheck

	db2, err := OpenInspect(dbPath)
	require.NoError(t, err)
	require.NotNil(t, db2)
	defer db2.Close() // nolint: errcheck

	assert.NotNil(t, db2.ReadConn())
}

func TestInTransaction(t *testing.T) {
	logger, _ := multilog.NewTestLogger(t)
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "test_transaction.db")

	database, err := Open(ctx, logger, dbPath, true)
	require.NoError(t, err)
	defer database.Close() // nolint: errcheck

	_, err = database.writeConn.Exec("CREATE TABLE IF NOT EXISTS tx_test (id INTEGER PRIMARY KEY, val TEXT)")
	require.NoError(t, err)

	err = database.InTransaction(ctx, func(tx *sql.Tx) error {
		_, err := tx.Exec("INSERT INTO tx_test (val) VALUES (?)", "test")
		return err
	})
	assert.NoError(t, err)

	var count int
	err = database.readConn.QueryRow("SELECT COUNT(*) FROM tx_test").Scan(&count)
	require.NoError(t, err)
	assert.Equal(t, 1, count)

	err = database.InTransaction(ctx, func(tx *sql.Tx) error {
		_, err := tx.Exec("INSERT INTO tx_test (val) VALUES (?)", "will rollback")
		if err != nil {
			return err
		}
		return assert.AnError // trigger rollback
	})
	assert.Error(t, err)

	err = database.readConn.QueryRow("SELECT COUNT(*) FROM tx_test").Scan(&count)
	require.NoError(t, err)
	assert.Equal(t, 1, count)
}

func TestCloseLogError(t *testing.T) {
	logger, _ := multilog.NewTestLogger(t)
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "test_close_log.db")

	database, err := Open(ctx, logger, dbPath, true)
	require.NoError(t, err)

	database.CloseLogError(logger)

	// 2nd call
	database.CloseLogError(logger)

	database.readConn = nil
	database.writeConn = nil
	database.CloseLogError(logger)
}

func TestOpen_AppliesPragmas(t *testing.T) {
	logger, _ := multilog.NewTestLogger(t)
	database, err := Open(context.Background(), logger, filepath.Join(t.TempDir(), "pragmas.db"), true)
	require.NoError(t, err)
	defer database.Close() // nolint: errcheck

	for _, conn := range []*sql.DB{database.ReadConn(), database.WriteConn()} {
		var journal string
		var busy, fk, cache int
		require.NoError(t, conn.QueryRow("PRAGMA journal_mode").Scan(&journal))
		require.NoError(t, conn.QueryRow("PRAGMA busy_timeout").Scan(&busy))
		require.NoError(t, conn.QueryRow("PRAGMA foreign_keys").Scan(&fk))
		require.NoError(t, conn.QueryRow("PRAGMA cache_size").Scan(&cache))
		assert.Equal(t, "wal", journal)
		assert.Equal(t, 5000, busy)
		assert.Equal(t, 1, fk)
		assert.Equal(t, -262144, cache)
	}
}
