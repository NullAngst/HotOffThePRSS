package storage

import (
	"database/sql"
	"fmt"
	"net/url"
	"sync"

	_ "github.com/mattn/go-sqlite3" // SQLite driver, registered as "sqlite3"
)

// BusyTimeoutMS is how long a write waits for another writer before failing.
const BusyTimeoutMS = 15000

// Querier is what *sql.DB and *sql.Tx have in common, so state functions
// work both inside and outside a transaction.
type Querier interface {
	Exec(query string, args ...any) (sql.Result, error)
	Query(query string, args ...any) (*sql.Rows, error)
	QueryRow(query string, args ...any) *sql.Row
}

var (
	dbMu   sync.Mutex
	dbConn *sql.DB
	dbPath string
)

// DB returns the shared connection pool to prss_state.db. WAL mode lets the
// web UI read while the scheduler writes. Transactions start with BEGIN
// IMMEDIATE, so two writers queue up instead of failing halfway.
func DB() (*sql.DB, error) {
	dbMu.Lock()
	defer dbMu.Unlock()
	if dbConn != nil && dbPath == DBFile {
		return dbConn, nil
	}
	if dbConn != nil {
		dbConn.Close()
		dbConn = nil
	}
	if err := EnsureDataDir(); err != nil {
		return nil, err
	}
	dsn := fmt.Sprintf("file:%s?_busy_timeout=%d&_journal_mode=WAL&_synchronous=NORMAL&_txlock=immediate",
		(&url.URL{Path: DBFile}).EscapedPath(), BusyTimeoutMS)
	conn, err := sql.Open("sqlite3", dsn)
	if err != nil {
		return nil, err
	}
	conn.SetMaxOpenConns(8)
	conn.SetMaxIdleConns(4)
	if err := conn.Ping(); err != nil {
		conn.Close()
		return nil, err
	}
	dbConn, dbPath = conn, DBFile
	return conn, nil
}

// CloseDB closes the pool. Tests use it before switching data folders.
func CloseDB() {
	dbMu.Lock()
	defer dbMu.Unlock()
	if dbConn != nil {
		dbConn.Close()
		dbConn = nil
	}
}

// WithTx runs fn in one transaction, committed when fn returns nil.
func WithTx(fn func(tx *sql.Tx) error) error {
	conn, err := DB()
	if err != nil {
		return err
	}
	tx, err := conn.Begin()
	if err != nil {
		return err
	}
	if err := fn(tx); err != nil {
		tx.Rollback()
		return err
	}
	return tx.Commit()
}
