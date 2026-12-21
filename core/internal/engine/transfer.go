package engine

import (
	"context"
	"io"

	"hostnow/core/internal/config"
	"hostnow/core/internal/transfer"
)

// ExportSite runs only after the selected site stops. The mutation lock also
// prevents dashboard edits, deletion and a new run during the snapshot.
func (e *Engine) ExportSite(ctx context.Context, id string, backup bool, password string, w io.Writer) error {
	if err := config.ValidateSiteID(id); err != nil {
		return err
	}
	e.mutations.Lock()
	defer e.mutations.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	if e.siteIsActive(id) {
		return ErrSiteActive
	}
	if _, err := e.readyManifest(id); err != nil {
		return err
	}
	return transfer.Write(ctx, e.paths, id, backup, password, w)
}
