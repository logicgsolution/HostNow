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
	"hostnow/core/internal/starter"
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
	if errors.Is(err, registry.ErrDataDirInUse) && runtime.GOOS == "windows" && cmd == "ui" && len(cmdArgs) == 5 &&
		cmdArgs[0] == "--open" && cmdArgs[1] == "--port" && cmdArgs[2] == "0" && cmdArgs[3] == "--quick" {
		return sendSelection(paths, cmdArgs[4])
	}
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

// Only app IDs cross the single-writer boundary. Never persist a dashboard URL,
// an access key or an instruction to start serving.
func sendSelection(paths *config.Paths, id string) error {
	if err := config.ValidateSiteID(id); err != nil {
		return err
	}
	dir, err := os.OpenRoot(paths.SystemDir())
	if err != nil {
		return err
	}
	defer dir.Close()
	f, err := dir.OpenFile("quick-request", os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	_, err = f.WriteString(id)
	return errors.Join(err, f.Close())
}

func receiveSelections(ctx context.Context, paths *config.Paths, base string) {
	dir, err := os.OpenRoot(paths.SystemDir())
	if err != nil {
		return
	}
	defer dir.Close()
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			info, err := dir.Lstat("quick-request")
			if err != nil || !info.Mode().IsRegular() {
				continue
			}
			if time.Since(info.ModTime()) > 15*time.Second || info.Size() > 64 {
				_ = dir.Remove("quick-request")
				continue
			}
			if info.Size() == 0 {
				continue
			}
			file, err := dir.Open("quick-request")
			if err != nil {
				continue
			}
			var buf [64]byte
			n, err := file.Read(buf[:])
			file.Close()
			if err != nil || int64(n) != info.Size() || dir.Remove("quick-request") != nil {
				continue
			}
			id := string(buf[:n])
			if config.ValidateSiteID(id) == nil {
				go openDashboard(base + "#quick=" + id)
			}
		}
	}
}

func openDashboard(url string) {
	if err := exec.Command("rundll32.exe", "url.dll,FileProtocolHandler", url).Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Could not open the browser: %v\n", err)
	}
}

func runUI(paths *config.Paths, reg *registry.Registry, args []string) error {
	fs := flag.NewFlagSet("ui", flag.ContinueOnError)
	adminPort := fs.Int("port", 7070, "Localhost admin UI port (127.0.0.1 only)")
	quick := fs.String("quick", "", "Select a Mini App for review")
	openBrowser := fs.Bool("open", false, "Open the control UI in the default browser on Windows")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *quick != "" {
		if err := config.ValidateSiteID(*quick); err != nil {
			return err
		}
	}
	if *openBrowser && runtime.GOOS != "windows" {
		return errors.New("--open is supported on Windows")
	}

	if err := starter.Seed(paths, reg); err != nil {
		fmt.Fprintf(os.Stderr, "Starter library: %v\n", err)
	}
	eng := engine.New(paths, reg)
	uiSrv, err := adminui.NewServer(paths, reg, eng, *adminPort)
	if err != nil {
		return err
	}
	uiSrv.Start()

	fmt.Printf("\n==================================================\n")
	fmt.Printf("HostNow Control UI (Mobile-First, 127.0.0.1 Only)\n")
	launch := uiSrv.LaunchURL()
	if *quick != "" {
		launch += "#quick=" + *quick
	}
	fmt.Printf("Open in browser: %s\n", launch)
	fmt.Printf("Press Ctrl+C to shut down HostNow.\n")
	fmt.Printf("==================================================\n")

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(sigCh)
	if *openBrowser {
		go openDashboard(launch)
	}
	if runtime.GOOS == "windows" {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		go receiveSelections(ctx, paths, uiSrv.LaunchURL())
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

	if err := engine.New(paths, reg).InstallSite(context.Background(), im, preview, true); err != nil {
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
	resume := fs.Bool("resume", false, "Resume the interrupted round with fresh join credentials")
	mode := fs.String("mode", engine.ModeLAN, "Exposure mode: tunnel | lan")
	port := fs.Int("port", 0, "Local TCP port (0 = auto-assign)")
	lanIP := fs.String("lan-ip", "", "Override LAN IPv4 address in lan mode (useful when VPN/WSL adapters exist)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() < 1 {
		return fmt.Errorf("usage: hostnow start [--resume] [--mode tunnel|lan] [--port 0] [--lan-ip <ip>] <site_id>")
	}
	siteID := fs.Arg(0)

	if err := starter.Seed(paths, reg); err != nil {
		fmt.Fprintf(os.Stderr, "Starter library: %v\n", err)
	}
	eng := engine.New(paths, reg)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	fmt.Printf("Starting site %q in %s mode...\n", siteID, *mode)
	var resumeID string
	if *resume {
		run, err := reg.OpenRun(ctx, siteID)
		if err != nil {
			return err
		}
		if run == nil {
			return errors.New("no interrupted round for this site")
		}
		resumeID = run.RunID
	}
	info, err := eng.StartOrResume(ctx, siteID, *mode, *port, resumeID, *lanIP)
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

	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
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

		case <-ticker.C:
			snapshot := eng.Snapshot()
			if current := snapshot.Active; current != nil {
				if snapshot.HostStatus == engine.HostOnline && current.QRRevision != info.QRRevision {
					printActiveBanner(current, qrPNGPath)
				} else if current.JoinURL == "" && info.JoinURL != "" {
					fmt.Println("Disconnected. Keeping this run open. Wait for the next QR code.")
					_ = os.Remove(qrPNGPath)
				}
				info = current
			}
		case input := <-cmdCh:
			switch input {
			case "c", "copy":
				snapshot := eng.Snapshot()
				if snapshot.HostStatus != engine.HostOnline || snapshot.Active == nil {
					fmt.Println("Waiting for a network connection. The room is still open locally.")
					continue
				}
				info := snapshot.Active
				if err := copyToClipboard(info.JoinURL); err != nil {
					fmt.Printf("Copy failed: %v\nJoin URL: %s\n", err, info.JoinURL)
				} else {
					fmt.Printf("[Copied Join URL to clipboard] %s\n", info.JoinURL)
				}
			case "r", "rotate":
				_, err := eng.RotateQR()
				if err != nil {
					fmt.Printf("Rotate error: %v\n", err)
					continue
				}
				info = eng.Snapshot().Active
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
	fmt.Println("  hostnow [--data-dir <dir>] start [--resume] [--mode tunnel|lan] [--port 0] [--lan-ip <ip>] <site_id>")
}
