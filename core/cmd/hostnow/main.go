package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"

	"hostnow/core/internal/adminui"
	"hostnow/core/internal/config"
	"hostnow/core/internal/engine"
	"hostnow/core/internal/importer"
	"hostnow/core/internal/qr"
	"hostnow/core/internal/registry"
	"hostnow/core/internal/tunnel"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	globalFlags := flag.NewFlagSet("hostnow", flag.ContinueOnError)
	globalFlags.Usage = printUsage
	dataDir := globalFlags.String("data-dir", "", "Override HostNow private root directory")
	if err := globalFlags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	rest := globalFlags.Args()
	if len(rest) == 0 {
		if runtime.GOOS != "windows" {
			printUsage()
			return nil
		}
		rest = []string{"ui", "--port", "0", "--open"}
	}

	cmd, cmdArgs := rest[0], rest[1:]
	switch cmd {
	case "list":
		paths, err := config.ResolvePaths(*dataDir)
		if err != nil {
			return err
		}
		return runList(paths)
	case "ui", "import", "start":
	default:
		printUsage()
		return fmt.Errorf("unknown command %q", cmd)
	}

	paths, err := config.NewPaths(*dataDir)
	if err != nil {
		return err
	}
	release, err := registry.AcquireWriter(paths.WriterLockDB())
	if err != nil {
		return err
	}
	defer release()

	reg, err := registry.Open(paths.RegistryDB())
	if err != nil {
		return err
	}
	defer reg.Close()

	// Recover only while this process owns the data directory.
	report, err := registry.Reconcile(paths, reg)
	if err != nil {
		return fmt.Errorf("startup reconciliation failed: %w", err)
	}
	if len(report.QuarantinedSites) > 0 {
		fmt.Printf("[Reconcile] Sites needing recovery: %s\n", strings.Join(report.QuarantinedSites, ", "))
	}
	for _, failure := range report.RecoveryFailures {
		fmt.Fprintf(os.Stderr, "[Reconcile] %s: %v\n", failure.SiteID, failure.Err)
	}

	switch cmd {
	case "ui":
		return runUI(paths, reg, cmdArgs)
	case "import":
		return runImport(paths, reg, cmdArgs)
	case "start":
		return runStart(paths, reg, cmdArgs)
	}
	return nil
}

func runUI(paths *config.Paths, reg *registry.Registry, args []string) error {
	fs := flag.NewFlagSet("ui", flag.ContinueOnError)
	adminPort := fs.Int("port", 7070, "Localhost admin UI port (127.0.0.1 only)")
	openBrowser := fs.Bool("open", false, "Open the control UI in the default browser on Windows")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *openBrowser && runtime.GOOS != "windows" {
		return errors.New("--open is supported on Windows")
	}

	seedBundledDemo(paths, reg)
	eng := engine.New(paths, reg)
	uiSrv, err := adminui.NewServer(paths, reg, eng, *adminPort)
	if err != nil {
		return err
	}
	uiSrv.Start()

	fmt.Printf("\n==================================================\n")
	fmt.Printf("HostNow Control UI (Mobile-First, 127.0.0.1 Only)\n")
	fmt.Printf("Open in browser: %s\n", uiSrv.LaunchURL())
	fmt.Printf("Press Ctrl+C to shut down HostNow.\n")
	fmt.Printf("==================================================\n")

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(sigCh)
	if *openBrowser {
		go func() {
			if err := exec.Command("rundll32.exe", "url.dll,FileProtocolHandler", uiSrv.LaunchURL()).Run(); err != nil {
				fmt.Fprintf(os.Stderr, "Could not open the browser: %v\nOpen %s manually.\n", err, uiSrv.LaunchURL())
			}
		}()
	}
	<-sigCh

	fmt.Println("\nShutting down HostNow...")
	shutCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	uiErr := uiSrv.Shutdown(shutCtx)
	cancel()
	if err := errors.Join(uiErr, stopHost(eng)); err != nil {
		return err
	}
	fmt.Println("HostNow stopped cleanly.")
	return nil
}

func runImport(paths *config.Paths, reg *registry.Registry, args []string) error {
	fs := flag.NewFlagSet("import", flag.ContinueOnError)
	autoYes := fs.Bool("yes", false, "Skip interactive permission consent prompt")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() < 1 {
		return fmt.Errorf("usage: hostnow import [--yes] <path-to-zip-or-folder>")
	}

	im := importer.New(paths, reg)
	preview, err := im.Stage(fs.Arg(0))
	if err != nil {
		return err
	}

	action := "Install"
	if preview.IsUpdate {
		action = "Safe Update (keeps existing store.db)"
	}

	fmt.Printf("\n=== Permission Consent Summary ===\n")
	fmt.Printf("Action     : %s\n", action)
	fmt.Printf("Site ID    : %s\n", preview.Manifest.ID)
	fmt.Printf("Name       : %s (v%s)\n", preview.Manifest.Name, preview.Manifest.Version)
	fmt.Printf("Type       : %s\n", preview.Manifest.Type)
	fmt.Printf("Files      : %d files (%.1f KB)\n", preview.FileCount, float64(preview.TotalBytes)/1024.0)
	fmt.Printf("Limits     : max_sessions=%d, max_db=%dMB, max_payload=%dKB\n",
		preview.Manifest.Limits.MaxSessions,
		preview.Manifest.Limits.MaxDBSizeMB,
		preview.Manifest.Limits.MaxPayloadKB,
	)
	if len(preview.Manifest.Collections) == 0 {
		fmt.Printf("Storage    : Static Read-Only (no collections)\n")
	} else {
		fmt.Printf("Collections:\n")
		for col, pol := range preview.Manifest.Collections {
			fmt.Printf("  - %s (scope=%s)\n", col, pol.Scope)
		}
	}
	if len(preview.ScopeWideningWarnings) > 0 {
		fmt.Printf("\n[WARNING] Scope Widening Detected:\n")
		for _, w := range preview.ScopeWideningWarnings {
			fmt.Printf("  ! Collection %q widened from %s -> %s\n", w.Collection, w.OldScope, w.NewScope)
		}
	}
	if preview.StoreOverNewQuota {
		fmt.Println("The existing database exceeds the new quota. New writes will be blocked until space is freed or the quota is increased.")
	}
	if gm := engine.DescribeGameMaster(preview.Manifest); gm != nil {
		fmt.Printf("Game Master page: %s\n", gm.Entry)
		fmt.Printf("  Receive: %v\n  Broadcast: %v\n  Send to one session: %v\n", gm.GuestEvents, gm.BroadcastEvents, gm.SessionEvents)
		for name, rights := range gm.Collections {
			fmt.Printf("  Collection %s: read=%t write=%t\n", name, rights.Read, rights.Write)
		}
	}

	if !*autoYes {
		fmt.Printf("\nApprove %s? [y/N]: ", strings.ToLower(action))
		reader := bufio.NewReader(os.Stdin)
		line, _ := reader.ReadString('\n')
		ans := strings.TrimSpace(strings.ToLower(line))
		if ans != "y" && ans != "yes" {
			im.Abort(preview)
			fmt.Println("Import cancelled. Staging cleaned up.")
			return nil
		}
	}

	if err := im.Commit(preview, true); err != nil {
		im.Abort(preview)
		return err
	}
	fmt.Printf("Successfully installed site %q.\n", preview.Manifest.ID)
	return nil
}

func runList(paths *config.Paths) error {
	if _, err := os.Stat(paths.RegistryDB()); os.IsNotExist(err) {
		fmt.Println("No sites installed yet. Use: hostnow import <path>")
		return nil
	} else if err != nil {
		return err
	}
	reg, err := registry.OpenReadOnly(paths.RegistryDB())
	if err != nil {
		return err
	}
	defer reg.Close()
	sites, err := reg.ListSites()
	if err != nil {
		return err
	}
	if len(sites) == 0 {
		fmt.Println("No sites installed yet. Use: hostnow import <path>")
		return nil
	}
	fmt.Printf("%-24s %-28s %-10s %-15s\n", "SITE ID", "NAME", "VERSION", "STATUS")
	fmt.Println(strings.Repeat("-", 80))
	for _, s := range sites {
		fmt.Printf("%-24s %-28s %-10s %-15s\n", s.SiteID, s.Name, s.Version, s.Status)
	}
	return nil
}

func runStart(paths *config.Paths, reg *registry.Registry, args []string) error {
	fs := flag.NewFlagSet("start", flag.ContinueOnError)
	mode := fs.String("mode", engine.ModeTunnel, "Exposure mode: tunnel | lan")
	port := fs.Int("port", 0, "Local TCP port (0 = auto-assign)")
	lanIP := fs.String("lan-ip", "", "Override LAN IPv4 address in lan mode (useful when VPN/WSL adapters exist)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() < 1 {
		return fmt.Errorf("usage: hostnow start [--mode tunnel|lan] [--port 0] [--lan-ip <ip>] <site_id>")
	}
	siteID := fs.Arg(0)

	seedBundledDemo(paths, reg)
	eng := engine.New(paths, reg)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	fmt.Printf("Starting site %q in %s mode...\n", siteID, *mode)
	info, err := eng.StartSite(ctx, siteID, *mode, *port, *lanIP)
	if err != nil {
		return err
	}
	if *mode == engine.ModeLAN {
		if ips := tunnel.ListLocalIPv4(); len(ips) > 1 {
			fmt.Printf("[LAN Info] Detected IPv4 interfaces: %s (use --lan-ip <ip> to switch)\n", strings.Join(ips, ", "))
		}
	}

	qrPNGPath := filepath.Join(paths.SystemDir(), "active-qr.png")
	printActiveBanner(info, qrPNGPath)

	cmdCh := make(chan string, 1)

	go func() {
		scanner := bufio.NewScanner(os.Stdin)
		for scanner.Scan() {
			cmdCh <- strings.TrimSpace(strings.ToLower(scanner.Text()))
		}
	}()

	fmt.Println("Commands: [c] Copy Link | [r] Rotate QR | [i] Active Guests | [s] Stop Host (or Ctrl+C)")

	for {
		select {
		case <-ctx.Done():
			return stopCLIHost(eng)

		case input := <-cmdCh:
			switch input {
			case "c", "copy":
				if eng.Snapshot().HostStatus != engine.HostOnline {
					fmt.Println("The share link is unavailable. The tunnel is disconnected.")
					continue
				}
				if err := copyToClipboard(info.JoinURL); err != nil {
					fmt.Printf("Copy failed: %v\nJoin URL: %s\n", err, info.JoinURL)
				} else {
					fmt.Printf("[Copied Join URL to clipboard] %s\n", info.JoinURL)
				}
			case "r", "rotate":
				newURL, err := eng.RotateQR()
				if err != nil {
					fmt.Printf("Rotate error: %v\n", err)
					continue
				}
				info.JoinURL = newURL
				fmt.Println("\n[Rotated Room Token — Active guests remain connected]")
				printActiveBanner(info, qrPNGPath)
			case "i", "info":
				state := eng.Snapshot()
				fmt.Printf("Status: %s | Active guests: %d | Run ID: %s\n", state.HostStatus, state.Active.ActiveGuests, info.RunID)
			case "s", "stop", "q", "quit":
				return stopCLIHost(eng)
			}
		}
	}
}

func stopHost(eng *engine.Engine) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return eng.StopSite(ctx)
}

func stopCLIHost(eng *engine.Engine) error {
	fmt.Println("Stopping host...")
	if err := stopHost(eng); err != nil {
		return err
	}
	fmt.Println("Host stopped. All sessions wiped.")
	return nil
}

func printActiveBanner(info *engine.ActiveHostInfo, qrPNGPath string) {
	fmt.Printf("\n==================================================\n")
	fmt.Printf("HostNow Active: %s (%s)\n", info.SiteName, info.SiteID)
	fmt.Printf("Mode    : %s\n", info.Mode)
	fmt.Printf("Run ID  : %s\n", info.RunID)
	fmt.Printf("Local   : %s\n", info.LocalURL)
	fmt.Printf("Join URL: %s\n", info.JoinURL)
	if info.LocalOnly {
		fmt.Println("This join link works on this computer only.")
	}
	if err := qr.WritePNG(info.JoinURL, qrPNGPath, 512); err == nil {
		fmt.Printf("QR PNG  : %s\n", qrPNGPath)
	}
	fmt.Printf("==================================================\n")
	if qrStr, err := qr.RenderTerminal(info.JoinURL); err == nil {
		fmt.Print(qrStr)
	}
}

func copyToClipboard(text string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("cmd", "/c", "clip")
	case "darwin":
		cmd = exec.Command("pbcopy")
	default:
		cmd = exec.Command("xclip", "-selection", "clipboard")
	}
	cmd.Stdin = strings.NewReader(text)
	return cmd.Run()
}

func printUsage() {
	fmt.Println("HostNow Core Engine (Phase 2: Site Storage and Survey)")
	fmt.Println("Usage:")
	fmt.Println("  hostnow [--data-dir <dir>] ui [--port 7070] [--open]")
	fmt.Println("  hostnow [--data-dir <dir>] import [--yes] <zip-or-folder>")
	fmt.Println("  hostnow [--data-dir <dir>] list")
	fmt.Println("  hostnow [--data-dir <dir>] start [--mode tunnel|lan] [--port 0] [--lan-ip <ip>] <site_id>")
}
