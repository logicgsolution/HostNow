package config

import (
	"net/url"
	"path/filepath"
)

// SQLiteURI keeps characters such as # and % in a Windows data directory from
// being interpreted as URI delimiters by SQLite.
func SQLiteURI(path string, params url.Values) (string, error) {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	uriPath := filepath.ToSlash(absPath)
	if volume := filepath.VolumeName(absPath); len(volume) == 2 && volume[1] == ':' {
		uriPath = "/" + uriPath
	}
	uri := url.URL{Scheme: "file", Path: uriPath, RawQuery: params.Encode()}
	return uri.String(), nil
}
