# HostNow — Data Flow Diagrams (DFD Level 0 – Level 3)

แผนภาพ Phase 1 อ้างอิง Go Core และเว็บแดชบอร์ดที่ใช้บน Windows ในโปรเจกต์นี้ แผนภาพ Level 0–3 อธิบายสถาปัตยกรรมเป้าหมายของ HostNow ตามแผนพัฒนาในสเปก

วิธีเปิดโปรแกรมและเลือกลิงก์ LAN หรือ Tunnel อยู่ใน [Windows Quick Start](SPEC.md#windows-quick-start) และ [Android Quick Start](SPEC.md#android-quick-start)

ดูส่วน [Android Pilot](#android-pilot) สำหรับขอบเขตหน้า Admin การทำงานในเซอร์วิส และการส่งออกไฟล์บน Android

### สัญลักษณ์ที่ใช้ในแผนภาพ (Notation)
- **External Entity (เอนทิตีภายนอก):** กล่องสี่เหลี่ยม `[Entity]`
- **Process (กระบวนการทำงาน):** กล่องมุมโค้ง `(["Process"])`
- **Data Store (แหล่งจัดเก็บข้อมูล):** รูปทรงกระบอก `[("Data Store")]`

---

## Phase 1

แดชบอร์ดควบคุมและ Guest Web Server ใช้คนละพอร์ต ด้านควบคุมใช้ `127.0.0.1` และ System Control Token สำหรับ Admin API ส่วนเบราว์เซอร์ของผู้เข้าร่วมส่ง Room Token ตอนเข้าห้องและใช้ Guest Session สำหรับคำขอหลังจากนั้น

```mermaid
flowchart LR
    Owner["เจ้าของเครื่อง"]
    Dashboard["Local Control UI บน localhost"]
    CLI["HostNow CLI"]
    Guest["เบราว์เซอร์ผู้เข้าร่วม"]
    Tunnel["Cloudflare Quick Tunnel via cloudflared"]

    subgraph Core["Go Core"]
        Admin(["Admin API บนพอร์ตควบคุม localhost"])
        Import(["นำเข้าและกู้คืนไซต์"])
        Host(["เปิดและปิดโฮสต์ จัดการ QR และสถานะห้อง"])
        Server(["Guest Web Server บนพอร์ตของไซต์"])
        Auth(["ตรวจ Room Token และ Guest Session"])
    end

    D1[("D1 system/hostnow.db")]
    D2[("D2 ไซต์ที่ติดตั้งแล้ว")]
    D3[("D3 สถานะโฮสต์และ Session ใน RAM")]
    D5[("D5 staging/ และ backups/")]

    Owner --> Dashboard
    Owner --> CLI
    Dashboard <-->|"คำสั่ง สถานะ และภาพ QR ผ่าน Admin API พร้อม Token ใน Header"| Admin
    Dashboard <-->|"Local Guest Preview ผ่าน localhost"| Server
    Admin <-->|"นำเข้า ZIP หรือ HNAPP, สรุปแพ็กเกจ, อนุมัติหรือยกเลิก"| Import
    CLI -->|"import และ Startup Reconciliation ของโปรเซสที่ได้สิทธิ์เขียน"| Import
    CLI -->|"list อ่านทะเบียน"| D1
    Admin <-->|"Start, Stop, Rotate QR, Freeze, รายชื่อ Session และ Kick"| Host
    CLI <-->|"start, คำสั่งในเทอร์มินัล และ Join Link"| Host
    Import <-->|"เตรียมและสำรองไฟล์"| D5
    Import <-->|"ทะเบียนและสถานะติดตั้ง"| D1
    Import -->|"ติดตั้ง สลับ หรือกู้คืนไฟล์ไซต์"| D2
    Admin -->|"อ่านทะเบียนสำหรับรายการ SubApp"| D1
    Host -->|"ตรวจสถานะ ready ในทะเบียน"| D1
    Host -->|"อ่าน manifest ของไซต์"| D2
    Host <-->|"run_id, Room Token และ Freeze flag"| D3
    Host -->|"เปิดและปิด Guest Listener"| Server
    Host <-->|"รับชื่อ DNS ตรวจ HTTPS แล้วเปิด QR"| Tunnel

    Guest <-->|"LAN Direct บน HTTP"| Server
    Guest <-->|"เข้าห้องและเปิดหน้าเว็บผ่าน HTTPS ที่ *.trycloudflare.com"| Tunnel
    Tunnel <-->|"ส่งต่อไปยัง Guest Listener บน localhost"| Server
    Server <-->|"ตรวจ /join และตรวจ Session ก่อนเสิร์ฟหน้าเว็บ"| Auth
    Auth <-->|"ออกหรือใช้ Session ของรอบเดิม"| D3
    Server -->|"อ่านไฟล์ใน public/ หลังตรวจ Session"| D2
```

- **เข้าห้องและอ่านข้อมูล** — `GET /join` ตรวจ Room Token และส่ง Cookie พร้อมเปลี่ยนเส้นทางไป `/` โดยใช้ `Cache-Control: no-store` ทั้งไฟล์ใน `public/` และ `GET /_hostnow/api/session` ต้องผ่าน Guest Session ในแดชบอร์ด ปุ่ม **เปิดหน้าเว็บ** ใช้เส้นทางเดียวกันผ่าน localhost
- **ชื่อโดเมน Cloudflare** — Cloudflare ออกชื่อ DNS ชั่วคราวให้แต่ละรอบ HostNow ตรวจว่าคำขอ HTTPS ผ่านชื่อนั้นถึง Guest Web Server ก่อนส่ง Join Link และ QR ให้แดชบอร์ด การตรวจความพร้อมใช้ DNS ของเครื่อง และใช้ Cloudflare DNS over HTTPS เมื่อค้นหาชื่อไม่ได้ หากยังค้นหาชื่อแรกไม่พบ ระบบขอชื่อใหม่หนึ่งครั้งภายในเวลาเริ่ม Tunnel 60 วินาที หากครบเวลาแล้วยังไม่พร้อม แดชบอร์ดแสดงข้อผิดพลาดและคงสถานะ `OFFLINE`
- **สถานะและข้อมูลบนเครื่อง** — แดชบอร์ดอ่านรายชื่อ Session และสถานะโฮสต์จาก Admin API ทุก 2 วินาที และอ่านภาพ QR ตามรอบและรุ่น QR Freeze เป็นสถานะของรอบใน RAM ส่วน SQLite ใน Phase 1 เก็บทะเบียนไซต์ใน `system/hostnow.db` และใช้ `system/writer-lock.db` ให้แต่ละโฟลเดอร์ข้อมูลมีโปรเซสที่กู้คืนหรือติดตั้งไซต์ได้ทีละตัว
- **นำเข้าและกู้คืน** — รายการรออนุมัติบนแดชบอร์ดหมดอายุใน 10 นาที Admin API ตรวจว่ารับทราบคำเตือนการขยายสิทธิ์แล้ว และตรวจว่าทะเบียนยังตรงกับรอบที่เตรียมแพ็กเกจ ชุดสำรองยังถูกอ้างไว้เมื่อกู้คืนค้าง

อ้างอิง [Admin API](core/internal/adminui/server.go), [Guest Web Server](core/internal/server/server.go) และ [Host Lifecycle](core/internal/engine/engine.go)

---

## Phase 2

```mermaid
flowchart LR
    Guest["ผู้เข้าร่วมเปิดแบบสอบถาม"]
    Dashboard["เจ้าของเครื่องในแดชบอร์ด localhost"]
    Auth(["ตรวจ Session และ CSRF"])
    Store(["ตรวจสิทธิ์ คีย์ส่งซ้ำ Freeze และโควต้า"])
    Export(["อ่านตามรอบและเตรียม CSV / JSON"])
    Policy[("manifest.json ของไซต์")]
    Database[("data/store.db ของไซต์")]

    Guest -->|"ส่ง JSON และคีย์ส่งซ้ำ"| Auth
    Auth --> Store
    Policy --> Store
    Store <-->|"บันทึกข้อมูล โควต้า และใบรับในธุรกรรมเดียว"| Database
    Store -->|"record_id หรือข้อผิดพลาด"| Guest
    Dashboard -->|"Freeze"| Store
    Dashboard -->|"System Control Token และรอบที่เลือก"| Export
    Policy --> Export
    Database -->|"อ่านเป็นหน้า"| Export
    Export -->|"ไฟล์ดาวน์โหลด"| Dashboard
```

สำหรับ `append_only` ผู้เข้าร่วมเพิ่มคำตอบได้ตามโควต้า เจ้าของเครื่องเปิดดูและส่งออกจากแดชบอร์ดตามสิทธิ์ `exportable` การปิดโฮสต์จะปิด Session และคืนการเชื่อมต่อ SQLite คำตอบแบบสอบถามคงอยู่ข้ามรอบ

เจ้าของเครื่องเปิด **ตั้งค่า SubApp** เพื่ออ่าน `manifest.json` และตัวระบุฉบับที่ติดตั้ง แดชบอร์ดส่งการแก้ไขผ่าน Admin API ในเครื่อง ระบบตรวจฉบับเดิมและ Schema แล้วเก็บฉบับใหม่ใน staging เพื่อแสดงโควต้าและขอบเขตสิทธิ์ก่อนอนุมัติ เมื่อยืนยันแล้ว Safe Update สำรองแพ็กเกจและบันทึก manifest กับทะเบียนไซต์ ระบบตรวจฉบับเดิมและสถานะโฮสต์อีกครั้งก่อนบันทึก

## Android Pilot

Android Pilot รัน Go Core ใน `HostService` ผู้จัดงานควบคุมจาก `HostActivity` ซึ่งแสดงแดชบอร์ดใน WebView ส่วนผู้เข้าร่วมใช้ Guest Web Server ของรอบที่กำลังเปิดอยู่ [ชุดติดตั้งและวิธีใช้ Android](SPEC.md#android-quick-start)

```mermaid
flowchart LR
    Owner["ผู้จัดงาน"] --> UI
    Guest["เบราว์เซอร์ผู้เข้าร่วม"]
    Relay["Cloudflare Quick Tunnel"]
    Picker["ตัวเลือกไฟล์ Android"]

    subgraph Phone["แอป HostNow บน Android"]
        UI["HostActivity และ WebView"]
        Admin["แดชบอร์ดและ Admin API บน loopback"]
        Core["HostService และ Go Core"]
        Server["Guest Web Server"]
        Tunnel["cloudflared ใน APK"]
        Data[("ทะเบียนไซต์และ SQLite ในพื้นที่ส่วนตัวของแอป")]

        UI <-->|"App Key สำหรับโหลดหน้า และ System Control Token สำหรับ API"| Admin
        Admin -->|"เริ่มหรือหยุดรอบ ตั้งค่า และส่งออก"| Core
        Core -->|"เปิดหรือปิดพอร์ตของรอบ"| Server
        Core -->|"เริ่มหรือหยุด Tunnel"| Tunnel
        Core <-->|"ทะเบียน ภาษาของโฮสต์ และส่งออกข้อมูล"| Data
        Server <-->|"อ่านหรือเขียนตามสิทธิ์ Guest"| Data
        Tunnel <-->|"HTTP ผ่าน loopback ของ Guest"| Server
    end

    UI <-->|"เลือกแพ็กเกจ หรือเลือกตำแหน่งบันทึก CSV / JSON"| Picker
    Guest <-->|"LAN Direct ผ่าน Wi-Fi หรือ LAN เดียวกัน"| Server
    Guest <-->|"HTTPS ผ่านชื่อโดเมน trycloudflare.com"| Relay
    Tunnel <-->|"การเชื่อมต่อ Tunnel แบบ HTTP/2"| Relay
```

เมื่อรอบหยุด ระบบปิด Guest Web Server และ Tunnel พร้อมยกเลิก Guest Session ข้อมูลยังอยู่ใน SQLite ของไซต์ การส่งออกใช้ Admin API ในเครื่องและให้ผู้จัดงานเลือกตำแหน่งบันทึกผ่าน Android [โค้ด HostService](android/src/app/hostnow/android/HostService.java) · [โค้ด HostActivity](android/src/app/hostnow/android/HostActivity.java) · [ตัวจัดการ Cloudflare](core/internal/tunnel/cloudflare.go)

เมื่อผู้จัดงานเลือกภาษา แดชบอร์ดส่งคำขอผ่าน Admin API ไปยังตาราง `ui_language` ใน `system/hostnow.db` และปรับข้อความในแอปทันที แบบสอบถามตัวอย่างบันทึกภาษาที่ผู้เข้าร่วมเลือกในเบราว์เซอร์ของผู้เข้าร่วมเอง [โค้ด Admin API](core/internal/adminui/server.go) · [โค้ดแบบสอบถาม](examples/event-survey/public/app.js)

## Phase 3

```mermaid
flowchart LR
    Owner["เจ้าของเครื่อง (Dashboard)"]
    GM["หน้า Game Master (localhost พอร์ตแยก)"]
    Guest["เบราว์เซอร์ผู้เล่น"]
    Tunnel["Cloudflare Quick Tunnel"]

    subgraph Core["Go Core (Phase 3)"]
        Admin(["Admin API"])
        Engine(["Host Lifecycle & Tunnel Recovery"])
        WS(["WebSocket Hub (Presence & Event Router)"])
        Store(["Store API (5 Scopes + Idempotency)"])
    end

    Policy[("manifest.json (realtime, gm, scopes)")]
    Runtime[("D3 Sessions, Presence, Origin Allowlist")]
    DB[("D4 data/store.db")]

    Owner -->|"อนุมัติสิทธิ์รอบ -> เปิด GM"| Admin
    Admin -->|"เปิดพอร์ต GM + ออกคีย์ใน URL Fragment"| Engine
    Engine -->|"URL + Fragment Key (ล้างหลังอ่าน)"| GM

    Guest <-->|"LAN HTTP/WS หรือ HTTPS/WSS ผ่าน Tunnel"| Tunnel
    Tunnel <-->|"Origin + hn_session Check -> /_hostnow/ws"| WS
    GM <-->|"GM Key -> Store API & WS Hub"| WS
    GM <-->|"GM Key -> Store API (host_only/host_private)"| Store
    Guest <-->|"Guest Session + CSRF + Idempotency Key"| Store

    Policy --> WS
    Policy --> Store
    WS <-->|"นับเซสชัน (หลายแท็บนับ 1), ส่ง 4001/1001"| Runtime
    Store <-->|"คง run_id & ข้อมูลข้ามการกู้ Tunnel"| DB

    Tunnel -.->|"Tunnel หยุด -> ปิดเซสชันโดเมนเดิม -> ออกโดเมน & QR ใหม่"| Engine
    Engine -->|"อัปเดต Origin Allowlist & QR Revision"| Runtime
    Engine -->|"แจ้ง QR ใหม่บนแดชบอร์ด"| Owner
```

เบราว์เซอร์เข้าร่วมจาก QR แล้วเปิด `/_hostnow/ws` กับ Guest Server ของรอบนั้น เฉพาะไซต์ที่เปิด `realtime.enabled` ระบบตรวจ Origin ให้ตรงกับทางเข้าปัจจุบันและตรวจ Guest Session ก่อนเชื่อมต่อ Hub จะนับเซสชันที่ยังมี WebSocket เปิดอยู่ แล้วส่งจำนวนกลับไปยังผู้เข้าร่วมทุกคน ผู้จัดงานอ่านจำนวนผ่าน Admin API ในแดชบอร์ดบน localhost เมื่อหมดอายุหรือนำเซสชันออก Hub ปิดการเชื่อมต่อของเซสชันนั้น เมื่อ Stop Hub ส่ง `1001` แล้วรอการตอบรับช่วงสั้น ๆ ก่อนปิด Tunnel [โค้ด Presence](core/internal/realtime/hub.go) · [วิธีทดลอง](SPEC.md#ทดลอง-live-room)

หน้า Host ส่งคำขอเปิด GM หลังเจ้าของอนุมัติสิทธิ์ของรอบ Engine เปิดพอร์ต localhost แยกและส่ง URL ที่มีคีย์เฉพาะรอบให้แดชบอร์ด SDK ในหน้า GM ใช้คีย์นั้นกับ Store API และ WebSocket Hub เดียวกับ Guest การอ่านและเขียนใช้สิทธิ์ Collection ตาม manifest และตาราง §5 เหตุการณ์ใช้รายการอนุญาตตามผู้ส่งและปลายทาง [เส้นทางเปิด GM](core/internal/adminui/gamemaster.go) · [ทิศทางเหตุการณ์](core/internal/realtime/events.go)

เมื่อ Tunnel หยุด Engine รักษารอบและ Store ปิดเซสชันโดเมนเดิมและรอเชื่อมต่อใหม่ เมื่อได้โดเมนที่พร้อมใช้งาน Engine ตรวจ Origin ใหม่และเพิ่มรุ่นของ QR ผู้เล่นเข้าผ่าน QR ใหม่ ส่วนแดชบอร์ดและ GM ในเครื่องใช้รอบเดิม [การกู้ Tunnel](core/internal/engine/recovery.go)

## สถาปัตยกรรมเป้าหมาย

Level 0–3 รวม Store API และ Export ใน Phase 2, WebSocket และ Scoped GM ใน Phase 3 และ Flutter UI ใน Phase 4

### DFD Level 0 — Context Diagram (ภาพรวมระดับบริบท)

แสดงขอบเขตทั้งหมดของระบบ **HostNow** และข้อมูลที่ไหลเข้า-ออกระหว่างบุคคล/ระบบภายนอก 3 กลุ่ม ได้แก่ เจ้าของเครื่องโฮสต์ (Host Owner), ผู้เข้าร่วมหน้างาน/ผู้เล่น (Guest / Player ทั้งผ่าน Public Tunnel และ LAN Direct), และผู้ให้บริการ Tunnel ภายนอก (External Tunnel Service)

```mermaid
flowchart LR
    Host["Host Owner / Event Organizer (Local App UI)"]
    Guest["Guest / Player Browser"]
    Tunnel["External Tunnel Relay (Cloudflare / Tailscale)"]

    System(["0.0 HostNow Hosting System"])

    Host -->|"App Package (.zip), Start/Stop/Freeze/Rotate QR, In-App WebView Play/Scoped GM Actions, Export"| System
    System -->|"QR Code, In-App Live Site View, Live Stats, Permission Consent, Exported CSV/JSON"| Host

    Guest -->|"QR Join Request, Web/Game Actions, Survey Submissions (Public)"| Tunnel
    Tunnel -->|"Encrypted Public HTTP/WS Traffic (Guest Only)"| System

    System -->|"Outbound Tunnel Stream, HTTP/WS Responses"| Tunnel
    Tunnel -->|"HTTPS Web Pages, Real-Time Game Events, Session Cookie"| Guest

    Guest <-->|"LAN Direct HTTP/WS Traffic (Local Wi-Fi, Guest Only)"| System
```

---

### DFD Level 1 — System Overview (แตกองค์ประกอบหลักและ Trust Boundary)

แตกกระบวนการ `0.0 HostNow Hosting System` ออกเป็น **6 กระบวนการหลัก (1.0 – 6.0)** และ **Data Stores 5 แหล่ง (`D1`–`D5`)** โดยแยกเส้นทาง **System Control Token (Flutter/Go เท่านั้น)**, **Site-Scoped GM Capability (`127.0.0.1`)**, และ **Guest Traffic (Public Tunnel / LAN Direct)** ออกจากกันอย่างชัดเจน โดยคำขอ API และ WebSocket ของ Guest ทั้งหมดต้องผ่านการตรวจ Session ที่ `3.0` ก่อนเข้าสู่ `5.0` และ `6.0`

```mermaid
flowchart TD
    Host["Host Owner (Flutter UI / Local WebView)"]
    Guest["Guest / Player Browser"]
    Tunnel["External Tunnel Relay"]

    P1(["1.0 App Safe Import, Reconciliation & Lifecycle Manager"])
    P2(["2.0 Tunnel, LAN & QR Gateway (Guest Only)"])
    P3(["3.0 Auth, Trust Boundary & Session Manager"])
    P4(["4.0 Sandboxed Web Server"])
    P5(["5.0 Secure Storage Engine"])
    P6(["6.0 Real-Time WebSocket Hub"])

    D1[("D1: system/hostnow.db")]
    D2[("D2: apps/<site_id>/manifest.json & public/")]
    D3[("D3: Active Sessions, Run State & Freeze Flag (Memory)")]
    D4[("D4: apps/<site_id>/data/store.db (<= 50MiB) + -wal (16MiB budget)")]
    D5[("D5: staging/ และ backups/")]

    Host -->|"System Control Token: Import/Update .zip, Start/Stop/Freeze/Rotate QR, Export"| P1
    Host -->|"In-App WebView: Scoped GM (127.0.0.1 + GM Capability) or Local Guest Play"| P3
    Host <-->|"In-App WebView: Direct Local Web Assets (127.0.0.1, No Tunnel)"| P4
    P1 -->|"Dashboard Status / Consent UI / Exported CSV & JSON"| Host
    P1 <-->|"Read/Write Site Registry, Install State & Reconciliation"| D1
    P1 <-->|"Quarantine Extract, 6-Step Audit & Cleanup"| D5
    P1 -->|"Atomic Move / Swap Approved Site"| D2
    P1 -->|"Trigger Export (System Control Only)"| P5

    P1 -->|"Start/Stop/Rotate Command + Room Token + run_id"| P2
    P2 -->|"QR Code + Public/LAN URL"| Host
    P2 <-->|"Encrypted Reverse Tunnel"| Tunnel
    Guest <-->|"HTTPS / WSS Requests & Responses (Public Tunnel)"| Tunnel
    Guest <-->|"HTTP / WS Requests & Responses (LAN Direct Mode)"| P2

    P2 -->|"Incoming /join?t=token (Guest Only)"| P3
    P2 -->|"Verify Guest Session for static and HTTP API, CSRF for writes, Origin for WS"| P3
    P3 -->|"Set Session Cookie + CSRF Token / Verified GUEST Session Context"| P2
    P2 -->|"Static Asset Request + Verified GUEST Context"| P4
    P2 -->|"Store API Request + Verified GUEST Context"| P5
    P2 -->|"WS Upgrade/Frames + Verified GUEST Context"| P6

    P3 <-->|"Create/Verify Room, Scoped GM & Session Tokens"| D3
    P3 -->|"Read GM Capability Policy"| D2
    P3 -->|"Verified Scoped GM Context (127.0.0.1 Only)"| P5
    P3 -->|"Verified Scoped GM Context (127.0.0.1 Only)"| P6

    P4 -->|"Read Static Files (Read-Only)"| D2
    P4 -->|"Compressed Assets + Security Headers"| P2

    P5 -->|"Read Freeze Flag & Active run_id"| D3
    P5 -->|"Read Collection Policy, Exportable & Limits"| D2
    P5 <-->|"Atomic Read/Write + Quota & Idempotency (BEGIN IMMEDIATE)"| D4
    P5 -->|"JSON Response / HTTP Error (Public / LAN)"| P2
    P5 -->|"Local JSON Response (127.0.0.1)"| Host
    P5 -->|"Sanitized CSV / JSON Export"| P1

    P6 <-->|"Track Presence & Active WS Connections"| D3
    P6 -->|"Read WS Limits"| D2
    P6 -->|"Broadcast / Emit Real-Time Events (Public / LAN)"| P2
    P6 -->|"Local WS Events (127.0.0.1)"| Host
```

---

### DFD Level 2 — Decomposition of Core Processes (ขยายกระบวนการหลัก)

#### 2A. ขยายกระบวนการ 1.0 — Safe Site Import, Update & Startup Reconciliation

เพดานขนาดและจำนวนไฟล์อยู่ใน [ขั้นตอนนำเข้า SubApp](SPEC.md#ท่อตรวจสอบความปลอดภัย-6-ด่าน-6-step-safe-import-pipeline)

```mermaid
flowchart TD
    Host["Host Owner (Flutter UI)"]
    AppBoot["App Startup Trigger"]

    P1_1(["1.1 Size & Count Guard"])
    P1_2(["1.2 Path Sanitizer (Block .. / Abs / Symlink)"])
    P1_3(["1.3 Strict Extension Allowlist"])
    P1_4(["1.4 Structure, Manifest & Scope-Widening Diff Guard"])
    P1_5(["1.5 Permission Consent, Crash-Safe Install & Swap"])
    P1_6(["1.6 Startup Reconciliation (Preserve store.db by Default)"])

    D5[("D5: staging/ และ backups/")]
    D2[("D2: apps/<site_id>/")]
    D1[("D1: system/hostnow.db")]

    Host -->|"Select .zip / Folder / Template (New or Update)"| P1_1
    P1_1 -->|"Within Limits"| P1_2
    P1_1 -->|"Reject: File Too Large / Zip Bomb"| Host

    P1_2 -->|"Safe Paths"| P1_3
    P1_2 -->|"Reject: Zip Slip / Symlink Detected"| Host

    P1_3 -->|"Extract Allowed Web Assets"| D5
    P1_3 -->|"Reject: Blocked Executable File"| Host

    D5 -->|"Inspect index.html & manifest.json"| P1_4
    D2 -->|"Existing manifest.json (On Update)"| P1_4
    P1_4 -->|"Normalized Package + Permissions & Scope-Widening Warnings"| P1_5

    P1_5 -->|"Show Permission Consent / Scope-Widening Warning"| Host
    Host -->|"Approve Install / Choose Data Policy"| P1_5
    P1_5 -->|"1. Mark installing/updating"| D1
    P1_5 -->|"2. Atomic Move / Backup-Swap public & manifest"| D2
    P1_5 -->|"3. Mark ready + Site Metadata"| D1
    P1_5 -->|"Cleanup Temp Files on Error/Cancel"| D5

    AppBoot -->|"Run On App Launch"| P1_6
    P1_6 -->|"Purge Leftover Temp Files"| D5
    P1_6 <-->|"Check installing/updating & Mark needs_recovery"| D1
    P1_6 -->|"Rollback Failed Updates (Keep store.db) / Delete Empty installing Only"| D2
    P1_6 -->|"Quarantine Unregistered Site With store.db -> needs_recovery UI"| Host
```

#### 2B. ขยายกระบวนการ 3.0 — Auth, Trust Boundary & Session Manager

```mermaid
flowchart LR
    P2["2.0 Tunnel & LAN Gateway (Guest Only)"]
    HostLocal["Host Local WebView (127.0.0.1)"]
    P1["1.0 Lifecycle Manager"]

    P3_1(["3.1 Room Token & Scoped GM Capability Generator"])
    P3_2(["3.2 IP Join Rate Limit & Token Verifier"])
    P3_3(["3.3 Session Cookie & CSRF Issuer"])
    P3_4A(["3.4a HTTP API Guard (Cookie + X-HostNow-CSRF + Idle TTL)"])
    P3_4B(["3.4b WS Handshake Guard (Cookie + Origin Allowlist)"])
    P3_5(["3.5 Local Scoped GM Verifier (Per-Command Policy)"])

    D2[("D2: manifest.json (max_sessions & GM Permissions)")]
    D3[("D3: Active Sessions, Active Origins & IP Rate Table")]

    P1 -->|"Start / Rotate QR Trigger (System Control)"| P3_1
    P3_1 -->|"Save Room Token, Active Origins & Scoped GM Capability"| D3
    P3_1 -->|"Room Token for QR URL"| P2

    P2 -->|"GET /join?t=room_token"| P3_2
    D3 -->|"Current Room Token, IP Join Rate & Active Count"| P3_2
    D2 -->|"max_sessions Limit"| P3_2
    P3_2 -->|"Valid Join Approval"| P3_3
    P3_2 -->|"403 Invalid / 429 Join Flood / Room Full"| P2

    P3_3 -->|"Store session_id, Role=GUEST & CSRF Token"| D3
    P3_3 -->|"Set-Cookie hn_session (HttpOnly) + hn_csrf (SameSite=Lax, Cond. Secure) + Redirect"| P2

    P2 -->|"HTTP API Request + Cookie + X-HostNow-CSRF"| P3_4A
    D3 <-->|"Verify Session, CSRF (on Write) & Evict Idle Sessions"| P3_4A
    P3_4A -->|"Verified GUEST Session Context / 403 Bad CSRF"| P2

    P2 -->|"WS Upgrade + Cookie + Origin Header"| P3_4B
    D3 -->|"Verify Session & Origin (Tunnel / Active LAN / 127.0.0.1)"| P3_4B
    P3_4B -->|"Verified GUEST WS Context / 403 Bad Origin"| P2

    HostLocal -->|"GM WebView Request (127.0.0.1 + Scoped GM Capability)"| P3_5
    HostLocal -->|"Local Guest Play (127.0.0.1, No GM Capability)"| P3_3
    D3 -->|"Verify Scoped GM Capability"| P3_5
    D2 -->|"Allowed GM Commands / Collections"| P3_5
    P3_5 -->|"Verified Scoped GM Context (No System Control)"| HostLocal
```

#### 2C. ขยายกระบวนการ 5.0 — Secure Storage Engine (SQLite Sandbox & Safe Export)

รหัสตอบกลับและข้อจำกัดคำขอใช้ตาราง [Store API ใน SPEC](SPEC.md#store-api)

```mermaid
flowchart TD
    P2["2.0 Tunnel & LAN Gateway"]
    P3["3.0 Auth & Session Manager (Scoped GM)"]
    P1["1.0 Lifecycle Manager (System Control)"]

    P5_1(["5.1 Rate Limit & Payload Size Guard"])
    P5_2(["5.2 Role, Scope, Canonical JSON, Idempotent Replay & Freeze"])
    P5_3(["5.3 Collection JSON Schema Validator"])
    P5_4(["5.4 Atomic SQLite Executor (Single Writer + BEGIN IMMEDIATE)"])
    P5_5(["5.5 Safe Data Exporter (Exportable Policy + CSV Sanitizer)"])

    D2[("D2: manifest.json (Scopes, Exportable & Limits)")]
    D3[("D3: Rate Counters, Active run_id & Freeze Flag")]
    D4[("D4: store.db & WAL")]

    P2 -->|"Store API Request + Verified GUEST Context"| P5_1
    P3 -->|"Store API Request + Verified Scoped GM Context"| P5_1
    D3 -->|"Current Request Rate"| P5_1
    D2 -->|"max_payload_kb & rate_limit_per_sec"| P5_1
    P5_1 -->|"Pass Guard"| P5_2
    P5_1 -->|"Payload or Rate Limit Error"| P2

    D2 -->|"Collection Scope, Retention & GM Policy"| P5_2
    D3 -->|"Freeze Flag & Active run_id"| P5_2
    D4 -->|"Read-Only Idempotency Lookup (Before Freeze/Cap)"| P5_2
    P5_2 -->|"Authorized New Operation + Quota Policy"| P5_3
    P5_2 -->|"Idempotent Replay or Request Error"| P2

    P5_3 -->|"Validated JSON Object + Idempotency Key + Hash"| P5_4
    P5_3 -->|"Schema Validation Error"| P2

    P5_4 <-->|"Atomic Tx: Key + Quota + SQL"| D4
    P5_4 -->|"Mutation Result, Replay or Store Error"| P2

    P1 -->|"Export Request + run_id Filter (System Control Only)"| P5_5
    D2 -->|"Check exportable Policy"| P5_5
    D4 -->|"Collection Rows (Chunked Read, Filtered by run_id or All)"| P5_5
    P5_5 -->|"Sanitized CSV, JSON or Export Denied"| P1
```

#### 2D. ขยายกระบวนการ 6.0 — Real-Time WebSocket Hub (เกมปาร์ตี้มัลติเพลเยอร์)

```mermaid
flowchart LR
    P2["2.0 Tunnel & LAN Gateway (Guest)"]
    P3["3.0 Auth & Session Manager (Scoped GM / TTL)"]
    P1["1.0 Lifecycle Manager (Stop / Tunnel URL Change)"]
    HostGM["Host Local GM WebView (127.0.0.1)"]

    P6_1(["6.1 WS Connection, Lifecycle & Presence Manager"])
    P6_2(["6.2 WS Frame Size & Rate Guard"])
    P6_3(["6.3 Event Router & Broadcaster"])

    D2[("D2: manifest.json (WS Limits & GM WS Perms)")]
    D3[("D3: Active WS Connections & Presence")]

    P2 -->|"WS Upgrade + Verified GUEST Context (Session & Origin Passed 3.4b)"| P6_1
    P3 -->|"WS Upgrade + Verified Scoped GM Context (127.0.0.1)"| P6_1
    P1 -->|"Stop Host Trigger (Close All 1001) / Tunnel URL Changed"| P6_1
    P3 -->|"Session Expired / Revoked (Close Session 4001)"| P6_1
    P6_1 <-->|"Register/Remove Connection"| D3
    P6_1 -->|"Presence Count Update"| P6_3

    P2 -->|"Incoming Guest WS Event Frame"| P6_2
    HostGM -->|"Incoming Scoped GM WS Event Frame (127.0.0.1)"| P6_2
    D2 -->|"max_ws_message_kb, msg_per_sec & GM WS Policy"| P6_2
    P6_2 -->|"Validated Event + Sender Context (Guest / Scoped GM)"| P6_3
    P6_2 -->|"Drop / Throttle Error Frame"| P2
    P6_2 -->|"Drop / Throttle Error Frame (Local)"| HostGM

    D3 -->|"Target Connections (GM / All / Session)"| P6_3
    P6_3 -->|"Outbound WS Event Frames (Guest)"| P2
    P6_3 -->|"Outbound WS Event Frames (Local GM 127.0.0.1)"| HostGM
```

---

### DFD Level 3 — Detailed Sub-Process Flows (ระดับละเอียดเชิงตรรกะ)

#### 3A. ขยายกระบวนการ 5.2 — Role, Scope, Idempotent Replay & Freeze Evaluator

ตรวจสิทธิ์จาก Role และ Scope ตาม [ตารางสิทธิ์ใน SPEC](SPEC.md#ตารางสิทธิ์มาตรฐาน-authoritative-permission-matrix) เมื่อคำขอเขียนผ่านการตรวจเบื้องต้น ระบบจัดรูปแบบ JSON คำนวณ hash และค้นหาใบรับเดิมก่อนตรวจ Freeze คำขอเดิมที่เคยบันทึกแล้วจึงได้ `record_id` เดิมแม้ห้องอยู่ในสถานะ Freeze

```mermaid
flowchart TD
    In["Verified Request (Operation: READ/INSERT/UPDATE/DELETE, Collection, Session Context, Idempotency Key + Hash)"]

    P5_2_1(["5.2.1 Load Collection Policy & Active run_id"])
    P5_2_2(["5.2.2 Evaluate Role & 5 Scope Rules (2-Layer Check for GM)"])
    P5_2_3(["5.2.3 Read-Only Idempotency Lookup (run_id, session_id, collection, key)"])
    P5_2_4(["5.2.4 Check Freeze Flag (For New Writes Only)"])

    D2[("D2: manifest.json (Scope, GM Approved Perms, Retention, max_writes)")]
    D3[("D3: Freeze Flag & Active run_id")]
    D4[("D4: store.db (hostnow_idempotency)")]

    OutRead["Read Rows Allowed by the Scope"]
    OutWrite["Forward New Write for Schema Validation"]
    OutReplay["Return Existing Record ID"]
    OutConflict["Reject: Same Key, Different Request Hash"]
    OutFrozen["Reject: Room Frozen"]
    OutDenied["Reject: Permission Denied"]

    In --> P5_2_1
    D2 -->|"Scope, GM Approved Perms, Retention, max_writes"| P5_2_1
    D3 -->|"Active run_id"| P5_2_1
    P5_2_1 --> P5_2_2

    P5_2_2 -->|"Read Allowed by the Permission Matrix"| OutRead
    P5_2_2 -->|"Write Allowed by the Permission Matrix"| P5_2_3
    P5_2_2 -->|"Role or Collection Scope Denied"| OutDenied

    P5_2_3 <-->|"Lookup (run_id, session_id, collection, key)"| D4
    P5_2_3 -->|"Found & request_hash Matches"| OutReplay
    P5_2_3 -->|"Found & request_hash Differs"| OutConflict
    P5_2_3 -->|"Not Found (New Write)"| P5_2_4

    D3 -->|"Is Frozen?"| P5_2_4
    P5_2_4 -->|"Frozen = true"| OutFrozen
    P5_2_4 -->|"Frozen = false"| OutWrite
```

#### 3B. ขยายกระบวนการ 5.3 & 5.4 — Schema Validation & Atomic SQLite Transaction

Store ตรวจ Schema ของ Collection สำหรับการเขียนใหม่ แล้วใช้ธุรกรรมเดียวตรวจคีย์ซ้ำ โควต้า และบันทึกข้อมูล ดูค่าพื้นที่ใน [SPEC §6](SPEC.md#6-มาตรฐานความปลอดภัยและโควต้าทรัพยากร-security--quotas) และรหัสตอบกลับใน [Store API](SPEC.md#store-api)

```mermaid
flowchart TD
    In["Authorized New Write Request (Collection, JSON Payload, session_id, run_id, Idempotency Key + Hash)"]

    P5_3_1(["5.3 Validate Against the Declared Collection Schema"])
    P5_4_1(["5.4.1 Check Storage and WAL Budget & Begin Single-Writer Transaction"])
    P5_4_2(["5.4.2 Re-check Key and Hash, Check Quota, Apply Mutation, Save Receipt, Commit"])

    D4[("D4: store.db & WAL")]

    OutOK["Return Mutation Result"]
    OutReplay["Return Existing Record ID"]
    OutConflict["Reject: Key Hash Mismatch"]
    OutQuota["Reject: Write Quota Exceeded"]
    OutBusy["Reject: SQLite Busy or WAL Blocked"]
    OutFull["Reject: Storage Limit or Disk Full"]
    OutInvalid["Reject: Schema Validation Error"]

    In --> P5_3_1
    P5_3_1 -->|"Schema Rejected"| OutInvalid
    P5_3_1 -->|"Schema Accepted or Omitted"| P5_4_1

    P5_4_1 -->|"Busy / Checkpoint Blocked"| OutBusy
    P5_4_1 -->|"Storage Limit Exceeded"| OutFull
    P5_4_1 -->|"Writer Lock Acquired"| P5_4_2

    P5_4_2 <-->|"Single Atomic Transaction"| D4
    P5_4_2 -->|"Key Exists & Hash Matches"| OutReplay
    P5_4_2 -->|"Key Exists & Hash Differs"| OutConflict
    P5_4_2 -->|"Session Write Quota Exceeded"| OutQuota
    P5_4_2 -->|"SQLITE_FULL / ENOSPC"| OutFull
    P5_4_2 -->|"COMMIT Success"| OutOK
```

---

## สรุปตาราง Data Stores (Data Dictionary)

| รหัส | ชื่อ Data Store | ที่ตั้งในระบบ | ขอบเขตการเข้าถึง |
| :--- | :--- | :--- | :--- |
| **D1** | `hostnow.db` & `writer-lock.db` | `<Private_Root>/system/hostnow.db`, `<Private_Root>/system/writer-lock.db` | เฉพาะระบบ HostNow (System Control) เท่านั้น `hostnow.db` เก็บทะเบียนไซต์, สถานะ `installing`/`updating`/`ready`/`needs_recovery`, และตาราง `ui_language`; `writer-lock.db` ล็อกสิทธิ์เขียนโปรเซสเดียวต่อโฟลเดอร์ข้อมูล |
| **D2** | Site Package (`manifest.json`, `public/`, optional `admin/`) | `<Private_Root>/apps/<site_id>/` | Guest Web Server เสิร์ฟเฉพาะ `public/` หลังตรวจ Guest Session ส่วนโฟลเดอร์ `admin/` (ถ้ามี) เสิร์ฟเฉพาะพอร์ต localhost แยกของ App Admin / GM เท่านั้น (คนนอกเข้าถึงไม่ได้ 100%) นโยบาย Scope, Exportable และสิทธิ์ App Admin มาจาก `manifest.json` |
| **D3** | Runtime Session, Origin, Freeze & Presence | In-Memory (RAM) | สร้างใหม่ทุกครั้งที่เปิดโฮสต์พร้อม `run_id`, Active Origin Allowlist และ Idle TTL ล้างเมื่อกด Stop Host และเก็บ Presence ตามเซสชันของไซต์ที่เปิด WebSocket |
| **D4** | Site Data Store ใน Phase 2 (`store.db` + `-wal` + `-shm`) | `<Private_Root>/apps/<site_id>/data/store.db` | SQLite (WAL + Single Writer `BEGIN IMMEDIATE`) แยกต่อไซต์ บังคับเพดานไฟล์หลัก `50 MiB` (`PRAGMA max_page_count=12800` ที่ `page_size=4096`) + แยก WAL Soft Budget `16 MiB` (`journal_size_limit`) พร้อมตาราง Idempotency Keys (`request_hash`) และคอลัมน์ `run_id` |
| **D5** | Import Quarantine & Update Backups (`staging/`, `backups/`) | `<Private_Root>/staging/`, `<Private_Root>/backups/` | `staging/` ใช้ตรวจ 6 ด่านก่อนย้ายเข้า `apps/` ส่วน `backups/` เก็บชุดสำรองของ Safe Update สำหรับ Rollback การกู้คืนจะเก็บชุดสำรองที่ทะเบียนยังอ้างถึง |
