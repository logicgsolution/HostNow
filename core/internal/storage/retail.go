package storage

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"
)

// Retail tickets opt in to counter orders, price-checked modifiers and a
// separate settlement. Only a GM can replace a ticket. All mutations below
// share the transaction with the receipt, the replay key and the order.
func (s *Store) retailCatalog(name string) bool {
	for _, p := range s.manifest.Collections {
		if p.Ticket != nil && p.Ticket.Retail && p.Ticket.Catalog == name {
			return true
		}
	}
	return false
}
func number(v any) int64 {
	n, _ := v.(json.Number)
	i, _ := n.Int64()
	return i
}
func textField(data map[string]any, key string) string { v, _ := data[key].(string); return v }

func checkCatalogVersion(ctx context.Context, tx *sql.Tx, name, id string, data map[string]any) error {
	var raw []byte
	if err := tx.QueryRowContext(ctx, "SELECT payload FROM hostnow_records WHERE collection=? AND id=?", name, id).Scan(&raw); err != nil {
		return err
	}
	before, _, err := decodeObject(raw)
	if err != nil {
		return err
	}
	if number(before["stock_version"]) != number(data["stock_version"]) {
		return ErrTicketState
	}
	return nil
}

type retailMenu struct {
	id    string
	data  map[string]any
	items map[string]map[string]any
	dirty bool
}

func loadRetailMenu(ctx context.Context, tx *sql.Tx, catalog string) (*retailMenu, error) {
	m := &retailMenu{items: map[string]map[string]any{}}
	var raw []byte
	if err := tx.QueryRowContext(ctx, "SELECT id,payload FROM hostnow_records WHERE collection=? ORDER BY sequence DESC LIMIT 1", catalog).Scan(&m.id, &raw); err != nil {
		return nil, fmt.Errorf("%w: shop unavailable", ErrBadRequest)
	}
	if _, _, err := parseCatalog(raw); err != nil {
		return nil, err
	}
	cfg, _, err := decodeObject(raw)
	if err != nil {
		return nil, err
	}
	m.data = cfg
	entries, _ := cfg["items"].([]any)
	for _, entry := range entries {
		product, ok := entry.(map[string]any)
		if !ok {
			return nil, ErrBadRequest
		}
		m.items[textField(product, "id")] = product
	}
	return m, nil
}

func (m *retailMenu) save(ctx context.Context, tx *sql.Tx, catalog string) error {
	if !m.dirty {
		return nil
	}
	m.data["stock_version"] = number(m.data["stock_version"]) + 1
	raw, err := json.Marshal(m.data)
	if err != nil {
		return err
	}
	if len(raw) > 64<<10 {
		return ErrPayloadTooLarge
	}
	_, err = tx.ExecContext(ctx, "UPDATE hostnow_records SET payload=?,updated_at=? WHERE id=? AND collection=?", raw, time.Now().UTC().Format(time.RFC3339Nano), m.id, catalog)
	return err
}

// Only return quantities actually reserved by this ticket. Legacy tickets
// and products which used unlimited inventory have no reservation.
func (m *retailMenu) release(data map[string]any) {
	lines, _ := data["items"].([]any)
	for _, v := range lines {
		line, _ := v.(map[string]any)
		product := m.items[textField(line, "id")]
		if line["reserved"] == true && product["stock"] != nil {
			product["stock"] = json.Number(fmt.Sprint(number(product["stock"]) + number(line["quantity"])))
			m.dirty = true
		}
	}
}

func (m *retailMenu) price(data map[string]any) error {
	if m.data["paused"] == true {
		return fmt.Errorf("%w: paused", ErrBadRequest)
	}
	table := strings.TrimSpace(textField(data, "table_no"))
	service := textField(data, "service")
	if service == "" {
		service = "dine"
		if table == "Takeaway" {
			service = "takeaway"
		}
	}
	if service != "dine" && service != "takeaway" {
		return ErrBadRequest
	}
	mode := textField(m.data, "table_mode")
	if service == "takeaway" || mode == "hidden" {
		table = ""
	}
	if service == "dine" && mode == "required" && table == "" {
		return fmt.Errorf("%w: table required", ErrBadRequest)
	}
	if configured, _ := m.data["tables"].([]any); len(configured) > 0 && table != "" && !slices.Contains(configured, any(table)) {
		return fmt.Errorf("%w: unknown table", ErrBadRequest)
	}
	data["table_no"], data["service"] = table, service
	if strings.TrimSpace(textField(data, "customer_name")) == "" {
		return ErrBadRequest
	}
	lines, _ := data["items"].([]any)
	if len(lines) == 0 || len(lines) > 40 {
		return ErrBadRequest
	}
	var total int64
	summary := []string{}
	for _, v := range lines {
		line, ok := v.(map[string]any)
		if !ok {
			return ErrBadRequest
		}
		product := m.items[textField(line, "id")]
		count := number(line["quantity"])
		if product == nil || product["sold_out"] == true || count < 1 || count > 99 {
			return fmt.Errorf("%w: unavailable item", ErrBadRequest)
		}
		delete(line, "reserved")
		if product["stock"] != nil {
			stock := number(product["stock"])
			if stock < count {
				return fmt.Errorf("%w: insufficient stock", ErrBadRequest)
			}
			product["stock"] = json.Number(fmt.Sprint(stock - count))
			line["reserved"] = true
			m.dirty = true
		}
		name := textField(product, "label")
		if name == "" {
			name = textField(product, "name")
		}
		price := number(product["price"])
		if price <= 0 || price > 1000000 {
			return ErrBadRequest
		}
		line["label"] = name
		mods := []string{}
		for _, key := range []string{"size", "sweet", "ice", "topping"} {
			option := textField(line, key)
			if option == "" {
				continue
			}
			if product["drink"] == false {
				return ErrBadRequest
			}
			mods = append(mods, option)
			if key == "size" || key == "topping" {
				extra := int64(10)
				if m.data[key+"_extra"] != nil {
					extra = number(m.data[key+"_extra"])
				}
				if extra < 0 || extra > 10000 {
					return ErrBadRequest
				}
				price += extra
			}
		}
		if memo := textField(line, "memo"); memo != "" {
			mods = append(mods, memo)
		}
		line["unit"] = price
		total += count * price
		if len(mods) > 0 {
			name += " (" + strings.Join(mods, " · ") + ")"
		}
		summary = append(summary, fmt.Sprintf("%s x%d", name, count))
	}
	if number(data["total"]) != total {
		return fmt.Errorf("%w: price changed", ErrBadRequest)
	}
	data["items_summary"] = strings.Join(summary, ", ")
	return nil
}

func retailInsert(ctx context.Context, tx *sql.Tx, catalog string, data map[string]any) error {
	for _, k := range []string{"paid_at", "payment", "revision", "cancel_reason"} {
		if _, ok := data[k]; ok {
			return ErrBadRequest
		}
	}
	menu, err := loadRetailMenu(ctx, tx, catalog)
	if err != nil {
		return err
	}
	if err := menu.price(data); err != nil {
		return err
	}
	return menu.save(ctx, tx, catalog)
}

func retailUpdate(ctx context.Context, tx *sql.Tx, catalog string, req, data map[string]any) error {
	prev := textField(data, "status")
	if prev == "" || prev == "cancelled" || textField(req, "from") != prev || number(req["revision"]) != number(data["revision"]) {
		return ErrTicketState
	}
	paid := textField(data, "payment") != ""
	switch textField(req, "action") {
	case "pay":
		method := textField(req, "method")
		if paid || (method != "cash" && method != "promptpay") {
			return ErrTicketState
		}
		data["payment"], data["paid_at"] = method, time.Now().UTC().Format(time.RFC3339Nano)
	case "edit":
		if paid || prev != "waiting" {
			return ErrTicketState
		}
		menu, err := loadRetailMenu(ctx, tx, catalog)
		if err != nil {
			return err
		}
		menu.release(data)
		for _, key := range []string{"customer_name", "items", "table_no", "service", "note", "total"} {
			data[key] = req[key]
		}
		if err := menu.price(data); err != nil {
			return err
		}
		if err := menu.save(ctx, tx, catalog); err != nil {
			return err
		}
	case "":
		for k := range req {
			if k != "from" && k != "status" && k != "revision" && k != "reason" {
				return ErrBadRequest
			}
		}
		next := textField(req, "status")
		steps := []string{"waiting", "preparing", "ready", "done", "cancelled"}
		if prev == "done" || slices.Index(steps, next) <= slices.Index(steps, prev) {
			return ErrTicketState
		}
		if next == "cancelled" {
			if paid {
				return ErrTicketState
			}
			menu, err := loadRetailMenu(ctx, tx, catalog)
			if err != nil {
				return err
			}
			menu.release(data)
			if err := menu.save(ctx, tx, catalog); err != nil {
				return err
			}
			data["cancel_reason"] = strings.TrimSpace(textField(req, "reason"))
		}
		data["status"] = next
	default:
		return ErrBadRequest
	}
	data["revision"] = number(data["revision"]) + 1
	return nil
}

// Report counts only, without exposing another customer's record or identity.
func (s *Store) queueAhead(ctx context.Context, collection string, records []Record) error {
	for i, r := range records {
		var ticket struct {
			Status string `json:"status"`
		}
		if json.Unmarshal(r.Data, &ticket) != nil || ticket.Status != "waiting" {
			continue
		}
		var n int
		if err := s.reader.QueryRowContext(ctx, `SELECT COUNT(*) FROM hostnow_records WHERE collection=? AND sequence<? AND json_extract(CAST(payload AS TEXT),'$.status') IN ('waiting','preparing')`, collection, r.sequence).Scan(&n); err != nil {
			return err
		}
		records[i].Ahead = &n
	}
	return nil
}
