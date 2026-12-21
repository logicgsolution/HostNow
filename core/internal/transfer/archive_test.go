package transfer_test

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/uuid"
	"hostnow/core/internal/config"
	"hostnow/core/internal/engine"
	"hostnow/core/internal/importer"
	"hostnow/core/internal/registry"
	"hostnow/core/internal/storage"
	"hostnow/core/internal/transfer"
)

type rig struct {
	e  *engine.Engine
	im *importer.Importer
	p  *config.Paths
}

func newRig(t *testing.T) rig {
	t.Helper()
	p, err := config.NewPaths(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	r, err := registry.Open(p.RegistryDB())
	if err != nil {
		t.Fatal(err)
	}
	e := engine.New(p, r)
	t.Cleanup(func() { e.StopSite(context.Background()); r.Close() })
	return rig{e, importer.New(p, r), p}
}

func TestEncryptedAppRoundTrip(t *testing.T) {
	ctx := t.Context()
	src, dst := newRig(t), newRig(t)
	site, err := src.im.Stage(filepath.Join("..", "..", "..", "examples", "hello-site"))
	if err != nil {
		t.Fatal(err)
	}
	if err = src.im.Commit(site, false); err != nil {
		t.Fatal(err)
	}
	id := site.Manifest.ID
	const password = "ย้ายเครื่อง 123"
	const order = `{"customer_name":"Cafe trial","table_no":"A","items":[{"id":"latte","quantity":1}],"total":65}`
	place := func(r rig, siteID, number string) {
		t.Helper()
		_, err := r.e.StartSite(ctx, siteID, "lan", 0, "127.0.0.1")
		if err != nil {
			t.Fatal(err)
		}
		err = r.e.WithSiteStore(ctx, siteID, func(s *storage.Store, run string) error {
			who := storage.Identity{SessionID: "trial", RunID: run}
			_, err := s.Write(ctx, who, "orders", storage.Mutation{Operation: storage.Insert, Key: uuid.NewString(), Payload: []byte(order)})
			if err != nil {
				return err
			}
			page, err := s.List(ctx, who, "orders", storage.Filter{})
			if err != nil {
				return err
			}
			if len(page.Records) != 1 || !strings.Contains(string(page.Records[0].Data), number) {
				t.Fatal("counter not preserved")
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
		if err = r.e.ExportSite(ctx, siteID, true, password, &bytes.Buffer{}); !errors.Is(err, engine.ErrSiteActive) {
			t.Fatal("export allowed during run", err)
		}
		if err = r.e.StopSite(ctx); err != nil {
			t.Fatal(err)
		}
	}
	place(src, id, "#A001")
	var data, app bytes.Buffer
	if err = src.e.ExportSite(ctx, id, true, password, &data); err != nil {
		t.Fatal(err)
	}
	if err = src.e.ExportSite(ctx, id, false, "", &app); err != nil {
		t.Fatal(err)
	}
	plain := data.Bytes()
	if bytes.Contains(plain, []byte("Cafe trial")) || bytes.Contains(plain, []byte(id)) {
		t.Fatal("unexpected plaintext")
	}
	z, err := zip.NewReader(bytes.NewReader(app.Bytes()), int64(app.Len()))
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range z.File {
		if strings.HasPrefix(f.Name, "data/") {
			t.Fatal("included private data")
		}
	}
	broken := bytes.Clone(plain)
	broken[len(broken)/2] ^= 1
	for _, tc := range []struct {
		data []byte
		pw   string
	}{{plain, "incorrect password"}, {plain[:len(plain)-10], password}, {broken, password}, {append(bytes.Clone(plain), 0), password}} {
		_, err := transfer.Restore(ctx, dst.p, dst.im, bytes.NewReader(tc.data), tc.pw)
		if !errors.Is(err, transfer.ErrUnlock) {
			t.Fatal("invalid backup accepted", err)
		}
	}
	if _, err = os.Stat(dst.p.SiteDir(id)); !os.IsNotExist(err) {
		t.Fatal("unsuccessful restore wrote a site")
	}
	restore := func() string {
		t.Helper()
		p, err := transfer.Restore(ctx, dst.p, dst.im, bytes.NewReader(plain), password)
		if err != nil {
			t.Fatal(err)
		}
		defer dst.im.Abort(p)
		if p.IsUpdate || p.Restore == nil || p.Restore.Records != 2 || p.Restore.OriginalID != id {
			t.Fatalf("unexpected restore %+v", p.Restore)
		}
		if err = dst.e.InstallSite(ctx, dst.im, p, false); err != nil {
			t.Fatal(err)
		}
		return p.Manifest.ID
	}
	if restore() != id {
		t.Fatal("ID changed on clean device")
	}
	place(dst, id, "#A002")
	duplicate := restore()
	if duplicate == id {
		t.Fatal("restore overwrote previous app")
	}
	place(dst, duplicate, "#A002")
	place(dst, id, "#A003")
	if err = dst.e.WithSiteStore(ctx, id, func(s *storage.Store, _ string) error {
		var out bytes.Buffer
		if err := s.Export(ctx, &out, "orders", "", "json"); err != nil {
			return err
		}
		if strings.Count(out.String(), "Cafe trial") != 3 {
			t.Fatal("missing records")
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}
