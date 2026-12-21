package storage

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"hostnow/core/internal/manifest"
)

// An initial record is installed at most once. A deliberate Clear leaves the
// catalog entry in place, so the next run never silently restores old settings.
func (s *Store) initializeRecord(ctx context.Context, tx *sql.Tx, name string, policy manifest.CollectionPolicy) error {
	var present int
	if err := tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM hostnow_catalog WHERE name=?) OR EXISTS(SELECT 1 FROM hostnow_records WHERE collection=?)", name, name).Scan(&present); err != nil || present != 0 {
		return err
	}
	data, payload, err := decodeObject(policy.Initial)
	if err != nil {
		return err
	}
	if err := s.manifest.ValidateRecord(name, data); err != nil {
		return fmt.Errorf("initial record %q: %w", name, err)
	}
	if err := s.validateCatalog(name, payload); err != nil {
		return err
	}
	if _, err = applyMutation(ctx, tx, Identity{System: true, RunID: setupRun, SessionID: "system"}, name, policy, Mutation{Operation: Insert}, payload); err != nil {
		return err
	}
	encoded, err := json.Marshal(policy)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, "INSERT INTO hostnow_catalog(name,policy) VALUES(?,?)", name, encoded)
	return err
}

type catalogItem struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Label       string `json:"label"`
	Price       int64  `json:"price"`
	Unavailable bool   `json:"sold_out"`
}

func parseCatalog(payload []byte) (map[string]catalogItem, bool, error) {
	var c struct {
		Items  []catalogItem `json:"items"`
		Paused bool          `json:"paused"`
	}
	if json.Unmarshal(payload, &c) != nil || len(c.Items) == 0 {
		return nil, false, fmt.Errorf("%w: invalid catalog", ErrBadRequest)
	}
	items := make(map[string]catalogItem, len(c.Items))
	for _, item := range c.Items {
		if item.ID == "" || item.Name == "" || item.Price < 1 || item.Price > 1000000 || items[item.ID].ID != "" {
			return nil, false, fmt.Errorf("%w: invalid or duplicate catalog item", ErrBadRequest)
		}
		items[item.ID] = item
	}
	return items, c.Paused, nil
}

func (s *Store) validateCatalog(name string, payload []byte) error {
	for _, p := range s.manifest.Collections {
		if p.Ticket != nil && p.Ticket.Catalog == name {
			_, _, err := parseCatalog(payload)
			return err
		}
	}
	return nil
}

// The client supplies a quote and quantities only. Re-check both against the
// latest host settings inside the same transaction as the number and receipt.
func priceTicket(ctx context.Context, tx *sql.Tx, catalog string, data map[string]any) error {
	var raw []byte
	err := tx.QueryRowContext(ctx, "SELECT payload FROM hostnow_records WHERE collection=? ORDER BY sequence DESC LIMIT 1", catalog).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("%w: catalog unavailable", ErrBadRequest)
	}
	if err != nil {
		return err
	}
	items, paused, err := parseCatalog(raw)
	if err != nil {
		return err
	}
	if paused {
		return fmt.Errorf("%w: requests paused", ErrBadRequest)
	}
	lines, ok := data["items"].([]any)
	if !ok || len(lines) == 0 || len(lines) > 100 {
		return ErrBadRequest
	}
	var total int64
	var summary []string
	for _, line := range lines {
		fields, ok := line.(map[string]any)
		if !ok || len(fields) != 2 {
			return ErrBadRequest
		}
		id, _ := fields["id"].(string)
		count, _ := fields["quantity"].(json.Number)
		q, err := count.Int64()
		item, exists := items[id]
		if !exists || item.Unavailable || err != nil || q < 1 || q > 99 {
			return fmt.Errorf("%w: unavailable item or quantity", ErrBadRequest)
		}
		delete(items, id)
		total += q * item.Price
		name := item.Name
		if item.Label != "" {
			name = item.Label
		}
		summary = append(summary, fmt.Sprintf("%s x%d", name, q))
	}
	quote, _ := data["total"].(json.Number)
	if n, err := quote.Int64(); err != nil || n != total {
		return fmt.Errorf("%w: price changed, review your selection", ErrBadRequest)
	}
	data["total"] = total
	data["items_summary"] = strings.Join(summary, ", ")
	return nil
}

func (s *Store) ticketPayload(ctx context.Context, tx *sql.Tx, collection string, p *manifest.TicketPolicy, change Mutation, data map[string]any) ([]byte, error) {
	switch change.Operation {
	case Insert:
		if _, ok := data["queue_no"]; ok {
			return nil, ErrBadRequest
		}
		if _, ok := data["status"]; ok {
			return nil, ErrBadRequest
		}
		if p.Retail {
			if err := retailInsert(ctx, tx, p.Catalog, data); err != nil {
				return nil, err
			}
		} else if p.Catalog != "" {
			if err := priceTicket(ctx, tx, p.Catalog, data); err != nil {
				return nil, err
			}
		}
		var number int64
		err := tx.QueryRowContext(ctx, `INSERT INTO hostnow_ticket_counters(collection,last_number) VALUES(?,1)
			ON CONFLICT(collection) DO UPDATE SET last_number=last_number+1 RETURNING last_number`, collection).Scan(&number)
		if err != nil {
			return nil, err
		}
		data["queue_no"] = fmt.Sprintf("%s%03d", p.Prefix, number)
		data["status"] = p.States[0]
	case Replace:
		next, _ := data["status"].(string)
		from, _ := data["from"].(string)
		if !p.Retail && (len(data) != 2 || next == "" || from == "") {
			return nil, ErrBadRequest
		}
		request := data
		var raw []byte
		err := tx.QueryRowContext(ctx, "SELECT payload FROM hostnow_records WHERE collection=? AND id=?", collection, change.RecordID).Scan(&raw)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		if err != nil {
			return nil, err
		}
		data, _, err = decodeObject(raw)
		if err != nil {
			return nil, err
		}
		if p.Retail {
			if err := retailUpdate(ctx, tx, p.Catalog, request, data); err != nil {
				return nil, err
			}
			break
		}
		previous, _ := data["status"].(string)
		if previous != from || slices.Contains(p.Closed, previous) || !slices.Contains(p.States, from) || slices.Index(p.States, next) <= slices.Index(p.States, previous) {
			return nil, ErrTicketState
		}
		data["status"] = next
	default:
		return nil, ErrForbidden
	}
	raw, err := json.Marshal(data)
	if err != nil {
		return nil, err
	}
	if len(raw) > s.manifest.Limits.MaxPayloadKB*1024 {
		return nil, ErrPayloadTooLarge
	}
	if err := s.manifest.ValidateRecord(collection, data); err != nil {
		return nil, fmt.Errorf("%w: ticket does not match the collection schema", ErrBadRequest)
	}
	return raw, nil
}

var ErrTicketState = errors.New("ticket state changed or transition is not allowed")
