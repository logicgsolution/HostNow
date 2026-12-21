// Package transfer moves user apps between hosts without exposing private
// records in the installable .hnapp package.
package transfer

import (
	"archive/zip"
	"context"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"hostnow/core/internal/config"
	"hostnow/core/internal/importer"
	"hostnow/core/internal/storage"
)

const maxHistory = 200 << 20

type limitedWriter struct {
	w         io.Writer
	remaining int64
}

func (l *limitedWriter) Write(p []byte) (int, error) {
	if int64(len(p)) > l.remaining {
		return 0, errors.New("backup exceeds size limit")
	}
	n, err := l.w.Write(p)
	l.remaining -= int64(n)
	return n, err
}

func packageOnly(ctx context.Context, paths *config.Paths, id string, dst io.Writer) error {
	root, err := os.OpenRoot(paths.SiteDir(id))
	if err != nil {
		return err
	}
	defer root.Close()
	z := zip.NewWriter(&limitedWriter{dst, importer.MaxPackageBytes})
	var count int
	var total int64
	err = fs.WalkDir(root.FS(), ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if path == "." {
			return nil
		}
		part, _, _ := strings.Cut(path, "/")
		if part != "manifest.json" && part != "public" && part != "admin" {
			if d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		count++
		total += info.Size()
		if !info.Mode().IsRegular() || count > importer.MaxFileCount || total > importer.MaxTotalBytes || !importer.IsAllowedExtension(path) {
			return errors.New("unsupported app file or package too large")
		}
		f, err := root.Open(filepath.FromSlash(path))
		if err != nil {
			return err
		}
		defer f.Close()
		entry, err := z.Create(path)
		if err != nil {
			return err
		}
		n, err := io.Copy(entry, io.LimitReader(f, info.Size()+1))
		if err == nil && n != info.Size() {
			return errors.New("app files changed during export")
		}
		return err
	})
	if err != nil {
		return err
	}
	return z.Close()
}

// Write creates a package or an encrypted, portable snapshot. Sensitive
// history is streamed directly through encryption and never put in public/.
func Write(ctx context.Context, paths *config.Paths, id string, backup bool, password string, dst io.Writer) error {
	if err := config.ValidateSiteID(id); err != nil {
		return err
	}
	if !backup {
		return packageOnly(ctx, paths, id, dst)
	}
	r, w := io.Pipe()
	done := make(chan error, 1)
	go func() {
		err := seal(&limitedWriter{dst, MaxBackup}, r, password)
		r.CloseWithError(err)
		done <- err
	}()
	err := bundle(ctx, paths, id, w)
	w.CloseWithError(err)
	cryptoErr := <-done
	if cryptoErr != nil {
		return cryptoErr
	}
	return err
}

func bundle(ctx context.Context, paths *config.Paths, id string, w io.Writer) error {
	z := zip.NewWriter(w)
	entry, err := z.CreateHeader(&zip.FileHeader{Name: "app.hnapp", Method: zip.Store})
	if err != nil {
		return err
	}
	if err = packageOnly(ctx, paths, id, entry); err != nil {
		return err
	}
	entry, err = z.Create("history.jsonl")
	if err != nil {
		return err
	}
	if err = storage.WriteHistory(ctx, paths, id, &limitedWriter{entry, maxHistory}); err != nil {
		return err
	}
	return z.Close()
}

func Restore(ctx context.Context, paths *config.Paths, im *importer.Importer, src io.Reader, password string) (*importer.ImportPreview, error) {
	return unpack(ctx, paths, im, src, password, "")
}

// RevertPackage only stages code for the original site. Data is recovered
// separately as a new copy via Restore, never overwritten by this operation.
func RevertPackage(ctx context.Context, paths *config.Paths, im *importer.Importer, src io.Reader, password, site string) (*importer.ImportPreview, error) {
	if err := config.ValidateSiteID(site); err != nil {
		return nil, err
	}
	return unpack(ctx, paths, im, src, password, site)
}

func unpack(ctx context.Context, paths *config.Paths, im *importer.Importer, src io.Reader, password, site string) (*importer.ImportPreview, error) {
	dir, err := os.MkdirTemp(paths.StagingDir(), "restore-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	archive := filepath.Join(dir, "contents.zip")
	file, err := os.OpenFile(archive, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return nil, err
	}
	err = unseal(file, io.LimitReader(src, MaxBackup+1), password)
	if err = errors.Join(err, file.Close()); err != nil {
		return nil, err
	}
	z, err := zip.OpenReader(archive)
	if err != nil {
		return nil, ErrUnlock
	}
	defer z.Close()
	if len(z.File) != 2 || z.File[0].Name != "app.hnapp" || z.File[1].Name != "history.jsonl" ||
		z.File[0].UncompressedSize64 > uint64(importer.MaxPackageBytes) || z.File[1].UncompressedSize64 > maxHistory {
		return nil, ErrUnlock
	}
	packagePath := filepath.Join(dir, "app.hnapp")
	entry, err := z.File[0].Open()
	if err != nil {
		return nil, err
	}
	defer entry.Close()
	out, err := os.OpenFile(packagePath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return nil, err
	}
	_, err = io.Copy(&limitedWriter{out, importer.MaxPackageBytes}, entry)
	if err = errors.Join(err, out.Close()); err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if site != "" {
		p, err := im.Stage(packagePath)
		if err != nil {
			return nil, err
		}
		if !p.IsUpdate || p.Manifest.ID != site {
			im.Abort(p)
			return nil, ErrUnlock
		}
		p.Rollback = true
		return p, nil
	}
	p, err := im.StageRestore(packagePath)
	if err != nil {
		return nil, err
	}
	data, err := z.File[1].Open()
	if err == nil {
		defer data.Close()
		p.Restore.Records, err = storage.RestoreHistory(ctx, p.TempDir, data)
	}
	if err != nil {
		im.Abort(p)
		return nil, err
	}
	return p, nil
}
