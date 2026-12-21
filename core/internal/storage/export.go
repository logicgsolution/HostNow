package storage

import (
	"context"
	"database/sql"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strings"
	"unicode"

	"hostnow/core/internal/manifest"
)

// Export writes only data that the site's policy makes exportable. Pages are
// materialized one at a time so slow downloads cannot pin a WAL snapshot.
func (s *Store) Export(ctx context.Context, out io.Writer, collection, runID, format string) error {
	policy, _, err := s.policy(collection, true)
	if err != nil {
		return err
	}
	if !policy.CanExport() {
		return ErrForbidden
	}
	if format != "csv" && format != "json" {
		return fmt.Errorf("%w: format must be csv or json", ErrBadRequest)
	}

	var upperBound int64
	err = s.reader.QueryRowContext(ctx, `SELECT COALESCE(MAX(sequence), 0) FROM hostnow_records
		WHERE collection=? AND (?='' OR run_id=?)`, collection, runID, runID).Scan(&upperBound)
	if err != nil {
		return classifySQLite(err)
	}

	if format == "csv" {
		csvWriter := csv.NewWriter(out)
		fields := schemaFields(policy)
		header := []string{"record_id", "run_id", "session_id", "created_at", "updated_at", "data_json"}
		for _, field := range fields {
			header = append(header, "data."+field)
		}
		if err := writeCSVRow(csvWriter, header); err != nil {
			return err
		}
		err := s.forExport(ctx, collection, runID, upperBound, func(record Record) error {
			values := []string{record.ID, record.RunID, record.SessionID, record.CreatedAt, record.UpdatedAt, string(record.Data)}
			var data map[string]json.RawMessage
			if len(fields) > 0 {
				if err := json.Unmarshal(record.Data, &data); err != nil {
					return err
				}
			}
			for _, field := range fields {
				cell := data[field]
				var text string
				if err := json.Unmarshal(cell, &text); err != nil && len(cell) != 0 {
					text = string(cell)
				}
				values = append(values, text)
			}
			return writeCSVRow(csvWriter, values)
		})
		if err != nil {
			return err
		}
		csvWriter.Flush()
		return csvWriter.Error()
	}

	if _, err := io.WriteString(out, "["); err != nil {
		return err
	}
	first := true
	if err := s.forExport(ctx, collection, runID, upperBound, func(record Record) error {
		if !first {
			if _, err := io.WriteString(out, ","); err != nil {
				return err
			}
		}
		first = false
		return json.NewEncoder(out).Encode(record)
	}); err != nil {
		return err
	}
	_, err = io.WriteString(out, "]\n")
	return err
}

func (s *Store) forExport(ctx context.Context, collection, runID string, upperBound int64, write func(Record) error) error {
	if upperBound == 0 {
		return nil
	}
	filter := Filter{Limit: 16}
	for {
		if err := ctx.Err(); err != nil {
			return classifySQLite(err)
		}
		page, err := s.readPage(ctx, collection, runID, "", filter, upperBound)
		if err != nil {
			return err
		}
		for _, record := range page.Records {
			if err := write(record); err != nil {
				return err
			}
		}
		if page.NextCursor == 0 {
			return nil
		}
		filter.After = page.NextCursor
	}
}

func schemaFields(policy manifest.CollectionPolicy) []string {
	var schema struct {
		Properties map[string]json.RawMessage `json:"properties"`
	}
	if len(policy.Schema) == 0 || json.Unmarshal(policy.Schema, &schema) != nil {
		return nil
	}
	names := make([]string, 0, len(schema.Properties))
	for name := range schema.Properties {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

func writeCSVRow(writer *csv.Writer, values []string) error {
	for i, cell := range values {
		trimmed := strings.TrimLeftFunc(cell, func(r rune) bool { return unicode.IsSpace(r) || r == '\ufeff' })
		if (cell != "" && strings.ContainsRune("\t\r\n", rune(cell[0]))) ||
			(trimmed != "" && strings.ContainsRune("=+-@", rune(trimmed[0]))) {
			values[i] = "'" + cell
		}
	}
	return writer.Write(values)
}

// ClearForUpdate applies the approved list as one transaction while the
// installer holds the offline site's writer lock.
func (s *Store) ClearForUpdate(ctx context.Context, warnings []manifest.ScopeWideningWarning) error {
	if err := s.lock(ctx); err != nil {
		return err
	}
	defer s.unlock()
	return s.transaction(ctx, false, func(tx *sql.Tx) error {
		for _, warning := range warnings {
			if p, ok := s.manifest.Collections[warning.Collection]; !ok || p.Scope != warning.NewScope {
				return ErrBadRequest
			}
			if _, err := tx.ExecContext(ctx, "DELETE FROM hostnow_records WHERE collection=?", warning.Collection); err != nil {
				return err
			}
		}
		return nil
	})
}

type ClearResult struct {
	Deleted            int64 `json:"deleted"`
	QuotaStillExceeded bool  `json:"quota_still_exceeded,omitempty"`
}

// Clear is called only by the local System Control API.
func (s *Store) Clear(ctx context.Context, collection, runID string) (ClearResult, error) {
	if _, _, err := s.policy(collection, true); err != nil {
		return ClearResult{}, err
	}
	if err := s.lock(ctx); err != nil {
		return ClearResult{}, err
	}
	defer s.unlock()
	var cleared ClearResult
	err := s.transaction(ctx, false, func(tx *sql.Tx) error {
		result, err := tx.ExecContext(ctx, "DELETE FROM hostnow_records WHERE collection=? AND (?='' OR run_id=?)",
			collection, runID, runID)
		if err != nil {
			return err
		}
		cleared.Deleted, err = result.RowsAffected()
		return err
	})
	if err != nil {
		return ClearResult{}, err
	}
	if revision := s.ticketRevisions[collection]; revision != nil && cleared.Deleted > 0 {
		revision.Add(1)
	}
	var pages int
	if s.writer.QueryRowContext(ctx, "PRAGMA page_count").Scan(&pages) == nil && pages > s.maxPages {
		// Clear is already committed. A failed compaction cannot restore deleted rows.
		_, err := s.writer.ExecContext(ctx, "VACUUM")
		cleared.QuotaStillExceeded = err != nil ||
			s.writer.QueryRowContext(ctx, "PRAGMA page_count").Scan(&pages) != nil ||
			pages > s.maxPages
	}
	return cleared, nil
}
