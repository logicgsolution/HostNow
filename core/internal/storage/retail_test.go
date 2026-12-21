package storage

import (
	"encoding/json"
	"errors"
	"github.com/google/uuid"
	"hostnow/core/internal/config"
	"hostnow/core/internal/manifest"
	"os"
	"path/filepath"
	"testing"
)

func TestRetailCheckout(t *testing.T) {
	ctx := t.Context()
	m, err := manifest.LoadFile(filepath.Join("..", "..", "..", "examples", "hello-site", "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	paths, _ := config.NewPaths(t.TempDir())
	if err := os.Mkdir(paths.SiteDir(m.ID), 0700); err != nil {
		t.Fatal(err)
	}
	s, err := Open(ctx, paths, m)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err := s.BeginRun(ctx, "one"); err != nil {
		t.Fatal(err)
	}
	gm := Identity{RunID: "one", SessionID: "admin", GameMaster: true}
	a := Identity{RunID: "one", SessionID: "a"}
	b := Identity{RunID: "one", SessionID: "b"}
	mutation := func(id string, body any) Mutation {
		op := Insert
		if id != "" {
			op = Replace
		}
		raw, _ := json.Marshal(body)
		return Mutation{Key: uuid.NewString(), RecordID: id, Operation: op, Payload: raw}
	}
	read := func(collection string) (Record, map[string]any) {
		page, err := s.List(ctx, gm, collection, Filter{})
		if err != nil || len(page.Records) == 0 {
			t.Fatal(collection, err)
		}
		r := page.Records[0]
		data, _, err := decodeObject(r.Data)
		if err != nil {
			t.Fatal(err)
		}
		return r, data
	}
	cfg, d := read("store_config")
	d["table_mode"] = "required"
	d["tables"] = []string{"8", "9"}
	d["items"].([]any)[0].(map[string]any)["stock"] = 1
	original := mutation(cfg.ID, d)
	if _, err = s.Write(ctx, gm, "store_config", original); err != nil {
		t.Fatal(err)
	}
	order := map[string]any{"items": []any{map[string]any{"id": "latte", "quantity": 1, "size": "ใหญ่", "topping": "เพิ่มช็อต"}}, "customer_name": "guest", "service": "dine", "note": "", "total": 85}
	reject := func(who Identity, coll string, ch Mutation, expected error) {
		t.Helper()
		if _, e := s.Write(ctx, who, coll, ch); !errors.Is(e, expected) {
			t.Fatalf("expected %v got %v", expected, e)
		}
	}
	reject(a, "orders", mutation("", order), ErrBadRequest)
	order["table_no"] = "7"
	reject(a, "orders", mutation("", order), ErrBadRequest)
	order["table_no"] = "8"
	order["total"] = 65
	reject(a, "orders", mutation("", order), ErrBadRequest)
	order["total"] = 85
	order["payment"] = "cash"
	reject(a, "orders", mutation("", order), ErrBadRequest)
	delete(order, "payment")
	type attempt struct {
		person Identity
		change Mutation
		result WriteResult
		err    error
	}
	out := make(chan attempt, 2)
	for _, person := range []Identity{a, b} {
		go func() {
			ch := mutation("", order)
			r, e := s.Write(ctx, person, "orders", ch)
			out <- attempt{person, ch, r, e}
		}()
	}
	first, other := <-out, <-out
	if first.err != nil {
		first, other = other, first
	}
	if first.err != nil || !errors.Is(other.err, ErrBadRequest) {
		t.Fatal(first.err, other.err)
	}
	if r, e := s.Write(ctx, first.person, "orders", first.change); e != nil || !r.Replayed {
		t.Fatal("replay", e)
	}
	reject(gm, "store_config", mutation(cfg.ID, d), ErrTicketState)
	stock := func(n int64) {
		t.Helper()
		_, v := read("store_config")
		if number(v["items"].([]any)[0].(map[string]any)["stock"]) != n {
			t.Fatal("unexpected stock", n)
		}
	}
	stock(0)
	id := first.result.RecordID
	pay := mutation(id, map[string]any{"from": "waiting", "action": "pay", "method": "cash"})
	reject(first.person, "orders", pay, ErrForbidden)
	order["action"] = "edit"
	order["from"] = "waiting"
	order["total"] = 20
	reject(gm, "orders", mutation(id, order), ErrBadRequest)
	stock(0)
	order["total"] = 85
	if _, e := s.Write(ctx, gm, "orders", mutation(id, order)); e != nil {
		t.Fatal(e)
	}
	stock(0)
	reject(gm, "orders", pay, ErrTicketState)
	cancel := mutation(id, map[string]any{"from": "waiting", "status": "cancelled", "revision": 1})
	if _, err := s.Write(ctx, gm, "orders", cancel); err != nil {
		t.Fatal(err)
	}
	stock(1)
	delete(order, "action")
	delete(order, "from")
	order["service"] = "takeaway"
	order["table_no"] = ""
	counter, e := s.Write(ctx, gm, "orders", mutation("", order))
	if e != nil {
		t.Fatal(e)
	}
	stock(0)
	payment := mutation(counter.RecordID, map[string]any{"from": "waiting", "action": "pay", "method": "promptpay"})
	if _, e := s.Write(ctx, gm, "orders", payment); e != nil {
		t.Fatal(e)
	}
	payment.Key = uuid.NewString()
	reject(gm, "orders", payment, ErrTicketState)
	reject(gm, "orders", mutation(counter.RecordID, map[string]any{"from": "waiting", "status": "cancelled", "revision": 1}), ErrTicketState)
	_, d = read("store_config")
	d["table_mode"] = "hidden"
	if _, err := s.Write(ctx, gm, "store_config", mutation(cfg.ID, d)); err != nil {
		t.Fatal(err)
	}
	order["service"] = "dine"
	order["table_no"] = "8"
	order["items"] = []any{map[string]any{"id": "americano", "quantity": 1}}
	order["total"] = 55
	if _, e := s.Write(ctx, other.person, "orders", mutation("", order)); e != nil {
		t.Fatal(e)
	}
	page, e := s.List(ctx, other.person, "orders", Filter{})
	if e != nil || len(page.Records) != 1 || page.Records[0].Ahead == nil || *page.Records[0].Ahead != 1 {
		t.Fatal("ahead / private queue", e)
	}
	hidden, _, _ := decodeObject(page.Records[0].Data)
	if textField(hidden, "table_no") != "" {
		t.Fatal("unexpected table")
	}
	if _, e := s.List(ctx, a, "shop_log", Filter{}); !errors.Is(e, ErrForbidden) {
		t.Fatal(e)
	}
}
