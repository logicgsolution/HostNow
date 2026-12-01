//go:build !android

package sqlitedb

import (
	"database/sql"
	"errors"

	"modernc.org/sqlite"
)

func open(dsn string, _ []string) (*sql.DB, error) {
	return sql.Open("sqlite", dsn)
}

func ErrorCode(err error) int {
	var sqliteErr *sqlite.Error
	if errors.As(err, &sqliteErr) {
		return sqliteErr.Code() & 0xff
	}
	return 0
}
