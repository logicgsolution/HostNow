<p align="center">
  <img src="core/internal/adminui/ui/logo.svg" alt="HostNow Logo" width="88" height="88" />
</p>

<h1 align="center">HostNow</h1>

<p align="center">
  <strong>Instant Pop-up Web &amp; Real-Time Host</strong><br />
  เปลี่ยนคอมพิวเตอร์หรือมือถือ Android ให้เป็นเว็บโฮสต์เฉพาะกิจ พร้อมสแกน QR เข้าใช้งานได้ทันที
</p>

<p align="center">
  <a href="#english">English</a> •
  <a href="#ภาษาไทย">ภาษาไทย</a> •
  <a href="SPEC.md">SPEC</a> •
  <a href="DFD.md">DFD</a> •
  <a href="LICENSE">Apache-2.0 License</a>
</p>

<p align="center">
  📺 Created by <strong>Logic G solution</strong> on YouTube
</p>

---

## English

**HostNow** lets you turn a laptop or Android phone into a secure, instant pop-up web host for events, classrooms, workshops, surveys, and party games — no cloud server or domain setup required.

Guests simply scan a **QR Code** over **LAN (Wi-Fi)** or **Cloudflare Quick Tunnel (4G/5G)** to join immediately.

### Architecture Overview (EN)

```mermaid
flowchart LR
    Host["Host Device<br/>(Windows / macOS / Linux / Android)"]
    AdminUI["Local Admin UI<br/>127.0.0.1 (System Token)"]
    AppAdmin["Isolated App Admin / GM<br/>127.0.0.1 (Separate Port)"]
    Core["Go Core Engine<br/>Static + WebSocket + SQLite (store.db)"]
    LAN["LAN Direct<br/>Same Wi-Fi"]
    CF["Cloudflare Quick Tunnel<br/>HTTPS *.trycloudflare.com"]
    Guest["Guests (Phones / Browsers)<br/>Scan QR Code to Join"]

    Host --> AdminUI --> Core
    Host --> AppAdmin --> Core
    Core --> LAN --> Guest
    Core --> CF --> Guest
```

### Key Features (v0.6.0)

- **Single Active Host & Multi-Site Library:** Import static or interactive SubApps (`.zip` / `.hnapp`) into isolated sandboxes with permission review and Safe Update rollback.
- **Dual Connection Modes:**
  - **LAN Direct (Wi-Fi):** Fast local hosting with zero external dependencies.
  - **Cloudflare Quick Tunnel (4G/5G):** Instant public HTTPS URL (`*.trycloudflare.com`) with automatic reconnect and QR refresh while preserving session data.
- **Sandboxed SQLite Storage (`store.db`):** 50 MiB hard cap, 5-tier permission scopes, atomic quota enforcement, CSRF + Idempotency protection, Freeze mode, and CSV/JSON export with Formula Injection sanitization.
- **Real-Time WebSocket Hub & SDK (`/_hostnow/sdk.js`):** Live guest presence, broadcast/targeted events, and dual role access (**App Admin** on isolated localhost port + **Open as Guest**).
- **Android Pilot + Power Guard:** Foreground service, bundled `cloudflared`, Keep Screen On toggle (`FLAG_KEEP_SCREEN_ON`), low battery alert (`< 15%`), and Wi-Fi ↔ 4G/5G switch detection.
- **Cross-Platform Ready:** Prebuilt binaries for Windows, macOS (Apple Silicon & Intel), Linux, and Android, plus a Flutter cross-platform UI shell in [`flutter_app/`](flutter_app/).

---

## ภาษาไทย

**HostNow** คือเครื่องมือเปลี่ยนคอมพิวเตอร์หรือสมาร์ทโฟน Android ของคุณให้กลายเป็น **เว็บโฮสต์เฉพาะกิจแบบพกพา** สำหรับจัดงานอีเวนต์ ห้องเรียน เวิร์กช็อป ทำแบบสอบถาม หรือเล่นเกมปาร์ตี้แบบ Real-Time โดยไม่ต้องเช่าเซิร์ฟเวอร์หรือตั้งค่าโดเมน

ผู้เข้าร่วมเพียงแค่ **สแกน QR Code** ผ่านวง **LAN (Wi-Fi เดียวกัน)** หรือ **Cloudflare Quick Tunnel (4G/5G)** ก็เข้าใช้งานได้ทันที

### แผนภาพการทำงานของระบบ (TH)

```mermaid
flowchart LR
    Host["เครื่องเจ้าของงาน (โฮสต์)<br/>Windows / macOS / Linux / Android"]
    AdminUI["หน้าควบคุมโฮสต์<br/>127.0.0.1 (เฉพาะเครื่องโฮสต์)"]
    AppAdmin["หน้า App Admin / คุมเกม<br/>127.0.0.1 (พอร์ตแยกปลอดภัย)"]
    Core["Go Core Engine<br/>เว็บเซิร์ฟเวอร์ + WebSocket + SQLite"]
    LAN["โหมด LAN (Wi-Fi)<br/>เชื่อมต่อในวงเดียวกัน"]
    CF["โหมด Cloudflare Tunnel<br/>ลิงก์ HTTPS ผ่าน 4G/5G"]
    Guest["ผู้เข้าร่วมงาน (มือถือ/เบราว์เซอร์)<br/>สแกน QR Code เพื่อเข้าใช้งาน"]

    Host --> AdminUI --> Core
    Host --> AppAdmin --> Core
    Core --> LAN --> Guest
    Core --> CF --> Guest
```

### ฟีเจอร์เด่น (v0.6.0)

- **คลัง SubApp และระบบ Sandbox:** นำเข้าแอปย่อย (`.zip` / `.hnapp`) ได้หลายตัวในเครื่องเดียว มีหน้าตรวจสอบสิทธิ์ก่อนติดตั้ง และระบบ Safe Update ที่เก็บข้อมูลเดิมไว้ไม่หาย
- **เลือกโหมดเชื่อมต่อได้ 2 แบบ:**
  - **LAN (Wi-Fi):** เร็ว เสถียร ใช้งานได้แม้ไม่มีอินเทอร์เน็ต
  - **Cloudflare Quick Tunnel (4G/5G):** ออกลิงก์ HTTPS สาธารณะทันที พร้อมระบบต่อใหม่อัตโนมัติ (Auto-Reconnect) และสร้าง QR ใหม่โดยข้อมูลรอบเดิมยังอยู่ครบ
- **ฐานข้อมูล SQLite แยก Sandbox (`store.db`):** จำกัดขนาดสูงสุด 50 MiB, แบ่งสิทธิ์ 5 ระดับ, ป้องกันการส่งข้อมูลซ้ำ (Idempotency), ปุ่ม Freeze ล็อกการส่งคำตอบ และส่งออก CSV/JSON อย่างปลอดภัย
- **Real-Time WebSocket & JS SDK (`/_hostnow/sdk.js`):** นับจำนวนผู้เข้าร่วมแบบสด ส่งข้อความและกิจกรรมข้ามเครื่อง พร้อมปุ่มเข้าใช้งาน 2 บทบาท (**App Admin** แยกพอร์ตปลอดภัย และ **Open as Guest**)
- **Android Pilot + Power Guard:** รันเบื้องหลังด้วย Foreground Service, ฝัง `cloudflared` ในตัว, ปุ่มเปิดหน้าจอค้างไว้ (`Keep Screen On`), แจ้งเตือนเมื่อแบตเตอรี่ต่ำกว่า `15%`, และแจ้งเตือนเมื่อสลับเครือข่าย Wi-Fi ↔ 4G/5G
- **รองรับหลายแพลตฟอร์ม:** มีไฟล์พร้อมรันสำหรับ Windows, macOS (Apple Silicon & Intel), Linux, Android APK และโครงสร้าง Flutter UI ข้ามแพลตฟอร์มใน [`flutter_app/`](flutter_app/)

---

## Repository Structure / โครงสร้างโปรเจกต์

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

## Documentation / เอกสารประกอบ
- [SPEC.md](SPEC.md) — System architecture, security boundaries, storage matrix, and roadmap
- [DFD.md](DFD.md) — Detailed data flow diagrams
- [WINDOWS-QUICK-START.txt](WINDOWS-QUICK-START.txt) — คู่มือเริ่มต้นใช้งานบน Windows (ภาษาไทย)

---

## Credits & License

- **Created by:** YouTube Channel **Logic G solution** (`logicgsolution`)
- **License:** Copyright 2026 `logicgsolution`. Licensed under the **Apache License 2.0** — see [LICENSE](LICENSE) for details. Third-party notices are in [`licenses/`](licenses/).
