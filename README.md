# HostNow — Instant Pop-up Web & Real-Time Host

HostNow lets you turn a laptop or Android phone into a secure, instant pop-up web host for events, classrooms, workshops, surveys, and party games — no cloud server or domain setup required.

Guests simply scan a **QR Code** over **LAN (Wi-Fi)** or **Cloudflare Quick Tunnel (4G/5G)** to join immediately.

---

## Key Features (v0.6.0)

- **Single Active Host & Multi-Site Library:** Import static or interactive SubApps (`.zip` / `.hnapp`) into isolated sandboxes with permission review and Safe Update rollback.
- **Dual Connection Modes:**
  - **LAN Direct (Wi-Fi):** Fast local hosting with zero external dependencies.
  - **Cloudflare Quick Tunnel (4G/5G):** Instant public HTTPS URL (`*.trycloudflare.com`) with automatic reconnect and QR refresh while preserving session data.
- **Sandboxed SQLite Storage (`store.db`):** 50 MiB hard cap, 5-tier permission scopes, atomic quota enforcement, CSRF + Idempotency protection, Freeze mode, and CSV/JSON export with Formula Injection sanitization.
- **Real-Time WebSocket Hub & SDK (`/_hostnow/sdk.js`):** Live guest presence, broadcast/targeted events, and dual role access (**App Admin** on isolated localhost port + **Open as Guest**).
- **Android Pilot + Power Guard:** Foreground service, bundled `cloudflared`, Keep Screen On toggle (`FLAG_KEEP_SCREEN_ON`), low battery alert (`< 15%`), and Wi-Fi ↔ 4G/5G switch detection.
- **Cross-Platform Ready:** Prebuilt binaries for Windows, macOS (Apple Silicon & Intel), Linux, and Android, plus a Flutter cross-platform UI shell in [`flutter_app/`](flutter_app/).

---

## Repository Structure

```text
HostNow/
├── core/                   # Go Core Engine (HTTP, SQLite, WebSocket, Tunnel, Admin UI)
├── android/                # Android Pilot app (WebView + Foreground Service + Power Guard + NDK build)
├── flutter_app/            # Flutter cross-platform UI shell (Android, Windows, macOS, Linux, iOS)
├── examples/               # Sample SubApps (event-survey, live-presence, party-quiz)
├── scripts/release.ps1     # Cross-platform release builder + SHA256SUMS generator
├── SPEC.md                 # Full System Architecture & Security Specification
├── DFD.md                  # Data Flow Diagrams (Phases 1–3 + Android Pilot)
└── WINDOWS-QUICK-START.txt # Quick-start guide for Windows users (Thai)
```

---

## Quick Start (Build from Source)

### 1. Run Go Core + Local Admin UI (Desktop)
Requires **Go 1.25+**.
```powershell
cd core
go build -o ..\bin\hostnow.exe .\cmd\hostnow
..\bin\hostnow.exe ui --open
```

### 2. Run Tests
```powershell
cd core
go vet ./...
go test ./...
```

### 3. Build Android APK
Requires Android SDK, NDK, and JDK:
```powershell
.\android\build.ps1 -SdkRoot D:\Android\Sdk -JdkRoot D:\Android\Studio\jbr
```

### 4. Build Cross-Platform Release Artifacts (`dist/`)
```powershell
.\scripts\release.ps1 -Version 0.6.0
```
Outputs `windows-amd64.exe`, `darwin-arm64`, `darwin-amd64`, `linux-amd64`, `android.apk`, and `SHA256SUMS.txt` into `dist/`.

### 5. Run Flutter UI Shell Tests
```powershell
cd flutter_app
flutter test
```

---

## Documentation
- [SPEC.md](SPEC.md) — System architecture, security boundaries, storage matrix, and roadmap
- [DFD.md](DFD.md) — Detailed data flow diagrams
- [WINDOWS-QUICK-START.txt](WINDOWS-QUICK-START.txt) — Step-by-step usage guide (Thai)

---

## License
Copyright 2026 `logicgsolution`. Licensed under the **Apache License 2.0** — see [LICENSE](LICENSE) for details. Third-party notices are in [`licenses/`](licenses/).
