package adminui

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"

	"golang.org/x/sys/windows"
	"hostnow/core/internal/config"
)

// Use a fixed script. Paths and the validated app ID are data, never code.
// Reserve the file exclusively so an existing shortcut cannot be replaced.
const makeLink = `
$ErrorActionPreference='Stop'
$dir=$env:HOSTNOW_LINK_DIR
if (!$dir) { exit 2 }
$file=Join-Path $dir $env:HOSTNOW_LINK_NAME
if (Test-Path -LiteralPath $file) { exit 3 }
$link=(New-Object -ComObject WScript.Shell).CreateShortcut($file)
$link.TargetPath=$env:HOSTNOW_LINK_EXE
$link.Arguments=$env:HOSTNOW_LINK_ARGS
$link.WorkingDirectory=[IO.Path]::GetDirectoryName($env:HOSTNOW_LINK_EXE)
[IO.File]::Open($file,'CreateNew','Write','None').Dispose()
try { $link.Save() } catch { [IO.File]::Delete($file); throw }
`

func createShortcut(p *config.Paths, id string) error {
	desktop, err := windows.KnownFolderPath(windows.FOLDERID_Desktop, 0)
	if err != nil {
		return err
	}
	return linkInDirectory(p, id, desktop)
}

func linkInDirectory(p *config.Paths, id, desktop string) error {
	if err := config.ValidateSiteID(id); err != nil {
		return err
	}
	dir, err := windows.GetSystemDirectory()
	if err != nil {
		return err
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, filepath.Join(dir, "WindowsPowerShell", "v1.0", "powershell.exe"), "-NoProfile", "-NonInteractive", "-Command", makeLink)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	cmd.Env = append(os.Environ(), "HOSTNOW_LINK_DIR="+desktop, "HOSTNOW_LINK_NAME=HostNow-"+id+".lnk", "HOSTNOW_LINK_EXE="+exe,
		"HOSTNOW_LINK_ARGS=--data-dir "+syscall.EscapeArg(p.Root)+" ui --open --port 0 --quick "+id)
	if err = cmd.Run(); err != nil {
		if cmd.ProcessState != nil && cmd.ProcessState.ExitCode() == 3 {
			return errors.New("shortcut exists")
		}
		return errors.New("could not create desktop shortcut")
	}
	return nil
}
