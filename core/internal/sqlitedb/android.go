//go:build android

package sqlitedb

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"

	"github.com/mattn/go-sqlite3"
)

type androidConnector struct {
	dsn    string
	driver *sqlite3.SQLiteDriver
}

func (c androidConnector) Connect(ctx context.Context) (driver.Conn, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return c.driver.Open(c.dsn)
}

func (c androidConnector) Driver() driver.Driver { return c.driver }

func open(dsn string, pragmas []string) (*sql.DB, error) {
	// Android apps must go through Bionic for filesystem operations. Apply the
	// same connection policy as desktop with SQLite compiled by the Android NDK.
	connector := androidConnector{
		dsn: dsn,
		driver: &sqlite3.SQLiteDriver{ConnectHook: func(conn *sqlite3.SQLiteConn) error {
			for _, pragma := range pragmas {
				if _, err := conn.Exec("PRAGMA "+pragma, nil); err != nil {
					return err
				}
			}
			return nil
		}},
	}
	return sql.OpenDB(connector), nil
}

func ErrorCode(err error) int {
	var sqliteErr sqlite3.Error
	if errors.As(err, &sqliteErr) {
		return int(sqliteErr.Code)
	}
	return 0
}
