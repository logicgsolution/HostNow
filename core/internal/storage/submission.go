package storage

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"hostnow/core/internal/manifest"
)

// A submission is an immutable guest insert against the current publication.
// The Mini App supplies the key and standard JSON Schema. The store handles
// validation generically and never executes code supplied by the Mini App.
type submissionRule struct {
	source    string
	payload   []byte
	key       string
	validator *manifest.Manifest
}

var ErrPublication = errors.New("this publication is closed or has changed")

func (s *Store) checkSubmission(ctx context.Context, tx *sql.Tx, source string, data map[string]any) error {
	// Read inside the same write transaction as the response. A stale browser
	// cannot submit a previous version or race a successful close.
	var raw []byte
	err := tx.QueryRowContext(ctx, `SELECT payload FROM hostnow_records WHERE collection=?
 AND (SELECT count(*) FROM (SELECT 1 FROM hostnow_records WHERE collection=? LIMIT 2))=1`, source, source).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrPublication
	}
	if err != nil {
		return err
	}
	rule := s.submission
	if rule == nil || rule.source != source || !bytes.Equal(raw, rule.payload) {
		var gate struct {
			Open   bool            `json:"open"`
			Key    string          `json:"key"`
			Schema json.RawMessage `json:"schema"`
		}
		if json.Unmarshal(raw, &gate) != nil || !gate.Open || gate.Key == "" || len(gate.Schema) == 0 {
			return ErrPublication
		}
		// Reuse the same size cap and local-only schema loader as the manifest.
		validator := &manifest.Manifest{Collections: map[string]manifest.CollectionPolicy{
			"submission": {Scope: manifest.ScopeSubmission, Schema: gate.Schema},
		}}
		if err := validator.CompileSchemas(); err != nil {
			return ErrPublication
		}
		rule = &submissionRule{source: source, payload: raw, key: gate.Key, validator: validator}
		s.submission = rule
	}
	if key, ok := data["key"].(string); !ok || key != rule.key {
		return ErrPublication
	}
	if err := rule.validator.ValidateRecord("submission", data); err != nil {
		return fmt.Errorf("%w: submission does not match the publication", ErrBadRequest)
	}
	return nil
}
