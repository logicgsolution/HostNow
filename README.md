<p align="center">
  <img src="core/internal/adminui/ui/logo.svg" alt="HostNow Logo" width="88" height="88" />
</p>

<h1 align="center">HostNow</h1>

<p align="center">
  <strong>Instant Pop-up Web &amp; Real-Time Host</strong><br />
  เปลี่ยนคอมพิวเตอร์หรือมือถือ Android ให้เป็นเว็บโฮสต์เฉพาะกิจ พร้อมสแกน QR เข้าใช้งานได้ทันที
</p>

<p align="center">
  <a href="#english">English Guide</a> •
  <a href="#ภาษาไทย">คู่มือภาษาไทย</a> •
  <a href="SPEC.md">SPEC</a> •
  <a href="DFD.md">DFD</a> •
  <a href="LICENSE">Apache-2.0 License</a>
</p>

<p align="center">
  📺 Created by <a href="https://www.youtube.com/@LogicGsolution"><strong>Logic G solution</strong></a> on YouTube •
  ⭐ <a href="https://github.com/logicgsolution/HostNow">Star on GitHub</a>
</p>

---

## English

**HostNow** turns any laptop (Windows / macOS / Linux) or Android phone into a secure, instant pop-up web host — no cloud server, hosting account, or domain setup required. Guests simply scan a **QR Code** over **LAN (Wi-Fi)** or **Cloudflare Quick Tunnel (4G/5G)** to join immediately.

### Real-World Use Cases
- **Events & Live Surveys:** Collect audience feedback or Q&A locally, freeze submissions on cue, and export clean CSV/JSON reports.
- **Classrooms & Workshops:** Share interactive demos, handouts, or live check-in rooms over classroom Wi-Fi — works even without internet.
- **Party Games & Quizzes:** Host multiplayer real-time games (such as the bundled `party-quiz`) where the organizer controls rounds via **App Admin** and players join from their phones.
- **Pop-up Booths & Field Ops:** Run self-contained web forms on an Android phone with **Power Guard** (Keep Screen On, low-battery & network-switch alerts).

### System Architecture Diagram (English)

```mermaid
flowchart TB
    subgraph HOST["1. Host Device — Private Localhost (127.0.0.1)"]
        direction LR
        ADMIN["HostNow Dashboard\nStart / Stop / QR / Export\n(System Token Protected)"]
        GM["App Admin / GM View\nIsolated Localhost Port\n(Optional admin/ folder)"]
        CORE["Go Core Engine\nStatic Web + WebSocket Hub\nSandboxed SQLite store.db (50 MiB cap)"]
        ADMIN --> CORE
        GM --> CORE
    end

    subgraph NET["2. Network Transport (Choose Mode)"]
        direction LR
        LAN["LAN Direct (Wi-Fi)\nLocal IP — Zero Internet Needed"]
        CF["Cloudflare Quick Tunnel (4G/5G)\nPublic HTTPS *.trycloudflare.com\nAuto-Reconnect + New QR"]
    end

    subgraph GUEST["3. Guests (Phones / Browsers)"]
        SCAN["Scan QR Code / Open Join Link\nRead-Only public/ + Session & CSRF"]
    end

    CORE -->|"LAN Mode"| LAN
    CORE -->|"Tunnel Mode"| CF
    LAN --> SCAN
    CF --> SCAN
```

### Step-by-Step User Guide (English)

#### Option A: Desktop (Windows / macOS / Linux)
1. **Download:** Get the latest binary for your OS from **GitHub Releases** (`v0.6.0`), or build from source below.
2. **Launch:** Run `hostnow.exe` (Windows) or `./hostnow ui --open` (macOS/Linux). The HostNow Dashboard opens automatically in your browser on `127.0.0.1`.
3. **Import a SubApp:** Click **+ Add SubApp**, pick a `.zip` / `.hnapp` package (e.g., `examples/event-survey.zip` or `examples/party-quiz.zip`), review the requested storage/WebSocket permissions, and click **Approve & Install**.
4. **Choose Connection Mode:**
   - **LAN (Wi-Fi):** Best when everyone is on the same Wi-Fi/hotspot.
   - **Cloudflare (4G/5G):** Requires [`cloudflared`](https://developers.cloudflare.com/cloudflare-one/networks/connectors/cloudflare-tunnel/downloads/) in your PATH; creates an instant public HTTPS link.
5. **Go Live:** Select your SubApp and click **HostNow**. Show the QR code (tap to expand fullscreen or open **Projector** mode).
6. **Join or Control:**
   - Click **App Admin** (if supported by the SubApp) to open the isolated organizer/GM panel.
   - Click **Open as Guest** to test or participate just like a guest.
7. **Manage & Export:** Use **Freeze** to pause submissions, **Rotate QR** to invalidate old links, **Details & Logs → Manage & Export Data** to download CSV/JSON, and **Stop** when finished.

#### Option B: Android Phone
1. Download `hostnow-0.6.3-android.apk` from **GitHub Releases** and install it on your Android device.
2. Open **HostNow** (a sample SubApp is pre-installed, and `cloudflared` is bundled inside the APK).
3. Choose **LAN (Wi-Fi)** or **Cloudflare (4G/5G)** and tap **HostNow**.
4. **Power Guard** automatically keeps your screen awake while hosting (`Screen On: ON`), monitors battery & network even in the background via the foreground notification, and alerts you if battery drops below `15%` or if your network switches from Wi-Fi to 4G/5G during LAN mode.

#### SubApp Market (Free Community Catalog)
- **Install from Market:** Tap **Market** on the bottom bar to browse free community SubApps, search or filter by category, or load a **Custom Market Catalog URL** for private school/company catalogs.
- **Zero-Trust Security:** Every Market download enforces `https://`, blocks private/loopback IPs (DNS-safe SSRF protection), verifies the exact **SHA-256 checksum**, and passes through HostNow's **6-Step Safe Import Pipeline** & **Permission Consent Sheet** before installation.
- **Edit SubApp Config Easily:** Select any installed SubApp and click **SubApp Settings** to edit limits and options via **Form Mode** or **Advanced JSON**, with automatic revision & safety review before saving.
- **Share Your Own SubApp for Free (4 Easy Steps):**
  1. Package your SubApp `.zip` (`manifest.json` + `public/index.html`, plus optional `admin/index.html`) and test it locally in HostNow.
  2. Upload your `.zip` to your own GitHub Releases and copy the direct `https://` download URL.
  3. Generate its `SHA-256` checksum (PowerShell: `(Get-FileHash .\my-subapp.zip -Algorithm SHA256).Hash.ToLowerInvariant()`).
  4. Submit via the [**Submit SubApp Issue Form**](https://github.com/logicgsolution/HostNow/issues/new?template=submit-subapp.yml) *(no Git required)* — or open a Pull Request to [`market/catalog.json`](market/catalog.json) (see [`market/README.md`](market/README.md)). GitHub Actions automatically verifies `SHA-256` and runs HostNow Safe Import, and once approved your SubApp appears live in every HostNow user's Market!

#### Creating Your Own SubApp (`.zip`)
Package a folder containing:
- `manifest.json` — Declares app name, version, max guests, optional SQLite storage scopes, and optional WebSocket/admin rules.
- `public/index.html` — Guest-facing web app (HTML/CSS/JS; can use `/_hostnow/sdk.js`).
- `admin/index.html` *(optional)* — Organizer/Admin interface served on a separate `127.0.0.1` port (unreachable by guests).
- Click **SubApp Guide** inside the HostNow Dashboard to copy ready-to-use `manifest.json` templates and AI prompts.

---

## ภาษาไทย

**HostNow** คือเครื่องมือเปลี่ยนคอมพิวเตอร์ (Windows / macOS / Linux) หรือสมาร์ทโฟน Android ให้กลายเป็น **เว็บโฮสต์เฉพาะกิจแบบพกพา** โดยไม่ต้องเช่าเซิร์ฟเวอร์หรือตั้งค่าโดเมน ผู้เข้าร่วมเพียงแค่ **สแกน QR Code** ผ่านวง **LAN (Wi-Fi)** หรือ **Cloudflare Quick Tunnel (4G/5G)** ก็เข้าใช้งานได้ทันที

### ตัวอย่างการนำไปใช้งานจริง
- **งานอีเวนต์และแบบสอบถามสด:** เก็บคำตอบหรือคำถามจากผู้ร่วมงานในเครื่องตัวเอง กด **Freeze** ปิดรับคำตอบเมื่อจบช่วง และส่งออกเป็นไฟล์ **CSV/JSON** ที่ปลอดภัยต่อ Excel
- **ห้องเรียนและเวิร์กช็อป:** แชร์หน้าเว็บสื่อการสอน แบบฝึกหัด หรือเช็กชื่อผ่าน Wi-Fi ห้องเรียน (ใช้งานได้แม้ไม่มีอินเทอร์เน็ต)
- **เกมปาร์ตี้และควิซมัลติเพลเยอร์:** เปิดเกมอย่าง `party-quiz` ที่แถมมาให้ โดยผู้จัดกดคุมรอบเกมจากปุ่ม **App Admin** และผู้เล่นสแกน QR เข้าเล่นผ่านมือถือพร้อมกัน
- **บูธหน้างานและงานภาคสนาม:** เปิดโฮสต์จากมือถือ Android พร้อมระบบ **Power Guard** (เปิดจอค้างไว้ขณะโชว์ QR, เตือนแบตต่ำ, และเตือนเมื่อสลับเครือข่าย)

### แผนภาพการทำงานของระบบ (ภาษาไทย)

```mermaid
flowchart TB
    subgraph HOST["1. เครื่องเจ้าของงาน — ทำงานเฉพาะ Localhost (127.0.0.1)"]
        direction LR
        ADMIN["หน้าควบคุม HostNow\nเปิด-ปิด / QR / ส่งออกข้อมูล\n(ป้องกันด้วย System Token)"]
        GM["หน้า App Admin / คุมเกม\nพอร์ต Localhost แยกอิสระ\n(โฟลเดอร์ admin/ ถ้ามี)"]
        CORE["Go Core Engine\nเว็บเซิร์ฟเวอร์ + WebSocket\nฐานข้อมูล SQLite store.db (สูงสุด 50 MiB)"]
        ADMIN --> CORE
        GM --> CORE
    end

    subgraph NET["2. ช่องทางเชื่อมต่อ (เลือกโหมด)"]
        direction LR
        LAN["โหมด LAN (Wi-Fi)\nใช้ IP ในวงเดียวกัน ไม่ต้องต่อเน็ต"]
        CF["โหมด Cloudflare (4G/5G)\nลิงก์ HTTPS *.trycloudflare.com\nต่อใหม่อัตโนมัติ + สร้าง QR ใหม่"]
    end

    subgraph GUEST["3. ผู้เข้าร่วมงาน (มือถือ / เบราว์เซอร์)"]
        SCAN["สแกน QR Code / เปิด Join Link\nเข้าได้เฉพาะ public/ + ป้องกัน CSRF"]
    end

    CORE -->|"โหมด LAN"| LAN
    CORE -->|"โหมด Tunnel"| CF
    LAN --> SCAN
    CF --> SCAN
```

### คู่มือการใช้งานทีละขั้นตอน (ภาษาไทย)

#### แบบที่ 1: ใช้งานบนคอมพิวเตอร์ (Windows / macOS / Linux)
1. **ดาวน์โหลด:** โหลดไฟล์ให้ตรงกับระบบปฏิบัติการจากหน้า **GitHub Releases** (`v0.6.0`) หรือคอมไพล์จากซอร์สโค้ดด้านล่าง
2. **เปิดโปรแกรม:** ดับเบิลคลิก `hostnow.exe` (Windows) หรือรัน `./hostnow ui --open` (macOS/Linux) หน้าแดชบอร์ดจะเปิดขึ้นในเบราว์เซอร์อัตโนมัติบน `127.0.0.1` (สามารถสลับภาษา **English / ไทย** ได้ที่มุมบน)
3. **นำเข้า SubApp:** กด **+ Add SubApp** เลือกไฟล์ `.zip` หรือ `.hnapp` (เช่น `examples/event-survey.zip` หรือ `examples/party-quiz.zip`) ตรวจสอบสิทธิ์และโควต้า แล้วกด **Approve & Install**
4. **เลือกโหมดการเชื่อมต่อ:**
   - **LAN (Wi-Fi):** แนะนำเมื่อทุกคนอยู่ใน Wi-Fi หรือ Hotspot เดียวกัน เร็วและเสถียรที่สุด
   - **Cloudflare (4G/5G):** สำหรับให้คนจากเน็ตมือถือเข้าได้ (ต้องติดตั้ง [`cloudflared`](https://developers.cloudflare.com/cloudflare-one/networks/connectors/cloudflare-tunnel/downloads/) บนเครื่องก่อน)
5. **เปิดโฮสต์:** เลือก SubApp ที่ต้องการแล้วกดปุ่ม **HostNow** แสดง QR Code ให้ผู้เข้าร่วมสแกน (แตะที่ QR เพื่อขยายเต็มจอ หรือกด **Projector** เพื่อขึ้นจอใหญ่)
6. **เข้าใช้งานได้ 2 บทบาท:**
   - กด **App Admin** (เมื่อ SubApp รองรับ) เพื่อเปิดหน้าควบคุมสำหรับผู้จัดงานบนพอร์ตแยกที่ปลอดภัย
   - กด **Open as Guest** เพื่อร่วมเล่นหรือทดสอบในฐานะคนทั่วไป
7. **จัดการและส่งออกข้อมูล:** ใช้ปุ่ม **Freeze** เพื่อล็อกการส่งคำตอบ, **Rotate QR** เพื่อเปลี่ยนลิงก์เข้าห้องใหม่, **Details & Logs → Manage & Export Data** เพื่อดูและดาวน์โหลด CSV/JSON และกด **Stop** เมื่อจบงาน

#### แบบที่ 2: ใช้งานบนมือถือ Android
1. ดาวน์โหลดไฟล์ `hostnow-0.6.3-android.apk` จากหน้า **GitHub Releases** แล้วติดตั้งลงเครื่อง
2. เปิดแอป **HostNow** (มีแบบสอบถามตัวอย่างติดตั้งมาให้พร้อม และฝัง `cloudflared` ไว้ในตัวแอปแล้ว ไม่ต้องลงเพิ่ม)
3. เลือกโหมด **LAN (Wi-Fi)** หรือ **Cloudflare (4G/5G)** แล้วกด **HostNow**
4. ระบบ **Power Guard** จะเปิดหน้าจอค้างไว้ให้อัตโนมัติ (`เปิดจอค้างไว้: เปิด`), คอยแจ้งเตือนแบตต่ำ (`< 15%`) หรือสัญญาณหลุดผ่าน Notification แม้พับแอปไปเบื้องหลัง, และเตือนเมื่อสลับไปใช้เน็ต 4G/5G ระหว่างโหมด LAN

#### ตลาด SubApp (SubApp Market — โหลดและแชร์ฟรี 100%)
- **ดาวน์โหลด SubApp ฟรีในแอป:** กดปุ่ม **ตลาดแอป (Market)** ที่แถบด้านล่างเพื่อค้นหาและติดตั้ง SubApp ฟรีได้ใน 1 คลิก หรือใส่ **Custom Market Catalog URL** สำหรับคลังแอปเฉพาะของโรงเรียน/องค์กร
- **ปลอดภัยทุกไฟล์ (Zero-Trust):** การติดตั้งจาก Market บังคับใช้ `https://`, ป้องกัน SSRF ระดับ DNS, **ตรวจค่า `SHA-256` ให้ตรงเป๊ะทุกไฟล์**, และผ่านขั้นตอน **6-Step Safe Import + หน้ายืนยันสิทธิ์** ก่อนติดตั้งเสมอ (SubApp ถูกขังใน Sandbox แตะไฟล์อื่นในเครื่องไม่ได้)
- **แก้ไขและบันทึก Config ง่ายๆ:** เลือก SubApp แล้วกด **ตั้งค่า SubApp** สามารถแก้ชื่อ, จำนวนผู้เข้าร่วมสูงสุด, โควต้า DB, Rate Limit, และ WebSocket ได้ทันทีใน **โหมดฟอร์ม (Form)** หรือสลับไป **JSON ขั้นสูง**
- **วิธีแจ้งส่ง SubApp ของคุณเข้า Market ฟรี (4 ขั้นตอนง่ายๆ):**
  1. สร้างไฟล์ `.zip` ของ SubApp (`manifest.json` + `public/index.html` และ `admin/index.html` ถ้ามี) แล้วลองนำเข้าทดสอบใน HostNow ของตัวเองให้เรียบร้อย
  2. อัปโหลดไฟล์ `.zip` ขึ้น **GitHub Releases** ของตัวเอง แล้วคัดลอกลิงก์ดาวน์โหลดตรง (`https://.../*.zip`)
  3. หาค่า `SHA-256` ของไฟล์ `.zip` ด้วยคำสั่ง PowerShell:
     ```powershell
     (Get-FileHash .\my-subapp.zip -Algorithm SHA256).Hash.ToLowerInvariant()
     ```
  4. เลือกส่งได้ 2 ช่องทาง:
     - **แบบง่ายสุด (ไม่ต้องเป็น Git):** กดที่ [**แบบฟอร์มส่ง SubApp บน GitHub**](https://github.com/logicgsolution/HostNow/issues/new?template=submit-subapp.yml) หรือกดปุ่ม **ตลาดแอป → ส่ง SubApp เข้า Market ↗** ในแอป แล้วกรอกรายละเอียดส่งได้เลย
     - **แบบนักพัฒนา (Pull Request):** เพิ่มรายการลงใน [`market/catalog.json`](market/catalog.json) (ดูคู่มือใน [`market/README.md`](market/README.md)) แล้วเปิด PR — บอท GitHub Actions จะตรวจ `SHA-256` และ Safe Import ให้อัตโนมัติ เมื่ออนุมัติแล้วแอปจะขึ้นใน Market ของทุกคนทันที!

#### การสร้าง SubApp ของตัวเอง (`.zip`)
สร้างโฟลเดอร์แล้วบีบอัดเป็น `.zip` โดยมีโครงสร้างดังนี้:
- `manifest.json` — ประกาศชื่อแอป เวอร์ชัน จำนวนผู้เข้าร่วมสูงสุด สิทธิ์เก็บข้อมูล SQLite และสิทธิ์ WebSocket
- `public/index.html` — หน้าเว็บสำหรับผู้เข้าร่วม (HTML/CSS/JS สามารถเรียกใช้ `/_hostnow/sdk.js` ได้)
- `admin/index.html` *(ไม่บังคับ)* — หน้าควบคุมสำหรับผู้จัดงาน/แอดมิน ซึ่งจะถูกเสิร์ฟบนพอร์ต `127.0.0.1` แยกต่างหาก (คนนอกเข้าไม่ได้ 100%)
- สามารถกดปุ่ม **SubApp Guide** ในหน้าแดชบอร์ดของ HostNow เพื่อคัดลอกตัวอย่าง `manifest.json` และ Prompt สำหรับให้ AI ช่วยสร้าง SubApp ได้ทันที

---

## Repository Structure / โครงสร้างโปรเจกต์

```text
HostNow/
├── core/                   # Go Core Engine (HTTP, SQLite, WebSocket, Tunnel, Admin UI, Market API)
├── android/                # Android Pilot app (WebView + Foreground Service + Power Guard + NDK build)
├── flutter_app/            # Flutter cross-platform UI shell (Android, Windows, macOS, Linux, iOS)
├── market/                 # Free Community SubApp Market catalog (catalog.json + submission guide)
├── examples/               # Sample SubApps (event-survey, live-presence, party-quiz)
├── .github/                # GitHub Actions Market PR validator, Issue submission form & FUNDING.yml
├── scripts/release.ps1     # Cross-platform release builder + SHA256SUMS generator
├── SPEC.md                 # Full System Architecture & Security Specification
├── DFD.md                  # Data Flow Diagrams (Phases 1–3 + Android Pilot)
└── WINDOWS-QUICK-START.txt # Quick-start guide for Windows users (Thai)
```

---

## Build from Source / คอมไพล์จากซอร์สโค้ด

### 1. Go Core + Local Admin UI (Desktop)
Requires **Go 1.25+**:
```powershell
cd core
go build -o ..\bin\hostnow.exe .\cmd\hostnow
..\bin\hostnow.exe ui --open
```

### 2. Run Go Tests / รันชุดทดสอบ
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
.\scripts\release.ps1 -Version 0.6.3 -VersionCode 8 -BuildAndroid
```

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

- **Created by:** YouTube Channel [**Logic G solution**](https://www.youtube.com/@LogicGsolution) (`logicgsolution`)
- **Support:** Subscribe on [YouTube (@LogicGsolution)](https://www.youtube.com/@LogicGsolution) and give this repo a ⭐ on [GitHub](https://github.com/logicgsolution/HostNow)!
- **License:** Copyright 2026 `logicgsolution`. Licensed under the **Apache License 2.0** — see [LICENSE](LICENSE), [NOTICE](NOTICE), and [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md) (plus [`licenses/`](licenses/)).
