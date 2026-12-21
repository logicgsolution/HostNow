package registry

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"hostnow/core/internal/brand"
)

type Profile struct {
	Pinned   bool   `json:"pinned"`
	Mode     string `json:"mode"`
	LANIP    string `json:"lan_ip"`
	LastUsed string `json:"last_used,omitempty"`
	Revision string `json:"revision,omitempty"`
	Name     string `json:"brand_name,omitempty"`
}

// The polling response carries a revision, never the potentially large images.
func (r *Registry) Profiles(ctx context.Context) (map[string]Profile, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT s.site_id,coalesce(p.pinned,0),coalesce(p.mode,'lan'),
        coalesce(p.lan_ip,''),coalesce(p.last_used,''),coalesce(b.revision,''),b.settings FROM sites s
        LEFT JOIN host_profiles p USING(site_id) LEFT JOIN host_brands b USING(site_id)`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make(map[string]Profile)
	for rows.Next() {
		var id string
		var raw []byte
		var p Profile
		if err = rows.Scan(&id, &p.Pinned, &p.Mode, &p.LANIP, &p.LastUsed, &p.Revision, &raw); err != nil {
			return nil, err
		}
		if len(raw) > 0 {
			var b brand.Brand
			if err = json.Unmarshal(raw, &b); err != nil {
				return nil, err
			}
			p.Name = b.Name
		}
		result[id] = p
	}
	return result, rows.Err()
}

func (r *Registry) Pin(ctx context.Context, id string, pinned bool) error {
	_, err := r.db.ExecContext(ctx, `INSERT INTO host_profiles(site_id,pinned) VALUES(?,?)
        ON CONFLICT(site_id) DO UPDATE SET pinned=excluded.pinned`, id, pinned)
	return err
}

// A remembered tunnel is a preference, never permission to publish.
func (r *Registry) RememberConnection(ctx context.Context, id, mode, ip string) error {
	if mode == "tunnel" {
		ip = ""
	}
	_, err := r.db.ExecContext(ctx, `INSERT INTO host_profiles(site_id,mode,lan_ip,last_used) VALUES(?,?,?,?)
        ON CONFLICT(site_id) DO UPDATE SET mode=excluded.mode,lan_ip=excluded.lan_ip,last_used=excluded.last_used`,
		id, mode, ip, time.Now().UTC().Format(time.RFC3339Nano))
	return err
}

func (r *Registry) Brand(ctx context.Context, id string) (*brand.Brand, error) {
	var raw []byte
	var b brand.Brand
	err := r.db.QueryRowContext(ctx, "SELECT settings,logo,cover FROM host_brands WHERE site_id=?", id).Scan(&raw, &b.Logo, &b.Cover)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if err = json.Unmarshal(raw, &b); err != nil {
		return nil, err
	}
	return &b, nil
}

func (r *Registry) SaveBrand(ctx context.Context, id string, b *brand.Brand) error {
	if b == nil {
		_, err := r.db.ExecContext(ctx, "DELETE FROM host_brands WHERE site_id=?", id)
		return err
	}
	if err := b.Normalize(); err != nil {
		return err
	}
	fields := *b
	fields.Logo, fields.Cover = nil, nil
	raw, err := json.Marshal(fields)
	if err != nil {
		return err
	}
	_, err = r.db.ExecContext(ctx, `INSERT INTO host_brands(site_id,revision,settings,logo,cover) VALUES(?,?,?,?,?)
        ON CONFLICT(site_id) DO UPDATE SET revision=excluded.revision,settings=excluded.settings,logo=excluded.logo,cover=excluded.cover`,
		id, rand.Text(), raw, b.Logo, b.Cover)
	return err
}
