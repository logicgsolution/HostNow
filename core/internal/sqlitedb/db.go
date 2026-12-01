package sqlitedb

import (
	"database/sql"
	"net/url"

	"hostnow/core/internal/config"
)

// Primary SQLite result codes, shared by both drivers.
const (
	Busy   = 5
	Locked = 6
	Full   = 13
	NotADB = 26
)

func Open(path string, options url.Values) (*sql.DB, error) {
	dsn, err := config.SQLiteURI(path, options)
	if err != nil {
		return nil, err
	}
	return open(dsn, options["_pragma"])
}
