// Package sitefiles copies and replaces only the installed web package.
package sitefiles

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

// CopyPackage makes an independent copy of public/ and manifest.json.
func CopyPackage(source *os.Root, destinationDir string) error {
	public, err := source.Lstat("public")
	if err != nil {
		return err
	}
	if !public.IsDir() {
		return errors.New("public is not a regular directory")
	}
	index, err := source.Lstat("public/index.html")
	if err != nil {
		return err
	}
	if !index.Mode().IsRegular() {
		return errors.New("public/index.html is not a regular file")
	}
	destination, err := os.OpenRoot(destinationDir)
	if err != nil {
		return err
	}
	defer destination.Close()

	copyFile := func(name string) error {
		info, err := source.Lstat(name)
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("package entry %q is not a regular file", name)
		}
		in, err := source.Open(name)
		if err != nil {
			return err
		}
		defer in.Close()
		out, err := destination.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
		if err != nil {
			return err
		}
		_, copyErr := io.Copy(out, in)
		return errors.Join(copyErr, out.Close())
	}

	if err := copyFile("manifest.json"); err != nil {
		return err
	}
	if err := fs.WalkDir(source.FS(), "public", func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return destination.Mkdir(name, 0o700)
		}
		return copyFile(name)
	}); err != nil {
		return err
	}
	// Copy optional admin/ directory if present
	if adminInfo, err := source.Lstat("admin"); err == nil && adminInfo.IsDir() {
		if err := fs.WalkDir(source.FS(), "admin", func(name string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if entry.IsDir() {
				return destination.Mkdir(name, 0o700)
			}
			return copyFile(name)
		}); err != nil {
			return err
		}
	}
	return nil
}

// ReplacePackage swaps the staged package into an inactive site's directory.
// The caller keeps a complete backup until the registry commit succeeds.
func ReplacePackage(destinationDir, stagedDir string) error {
	installed, err := os.Lstat(destinationDir)
	if err != nil {
		return err
	}
	if !installed.IsDir() {
		return fmt.Errorf("installed site directory is invalid")
	}
	public, err := os.Lstat(filepath.Join(stagedDir, "public"))
	if err != nil {
		return err
	}
	manifest, err := os.Lstat(filepath.Join(stagedDir, "manifest.json"))
	if err != nil {
		return err
	}
	if !public.IsDir() || !manifest.Mode().IsRegular() {
		return fmt.Errorf("staged package is incomplete")
	}

	for _, name := range []string{"public", "manifest.json"} {
		destination := filepath.Join(destinationDir, name)
		if err := os.RemoveAll(destination); err != nil {
			return fmt.Errorf("remove old %s: %w", name, err)
		}
		if err := os.Rename(filepath.Join(stagedDir, name), destination); err != nil {
			return fmt.Errorf("replace %s: %w", name, err)
		}
	}

	// Replace or remove optional admin/ directory
	dstAdmin := filepath.Join(destinationDir, "admin")
	if err := os.RemoveAll(dstAdmin); err != nil {
		return fmt.Errorf("remove old admin: %w", err)
	}
	srcAdmin := filepath.Join(stagedDir, "admin")
	if info, err := os.Lstat(srcAdmin); err == nil && info.IsDir() {
		if err := os.Rename(srcAdmin, dstAdmin); err != nil {
			return fmt.Errorf("replace admin: %w", err)
		}
	}
	return nil
}
