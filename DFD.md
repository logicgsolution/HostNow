# HostNow 0.23.3 · การไหลของข้อมูล / Data flow diagrams

[ข้อกำหนดภาษาไทย](SPEC.md) · [English specification](SPEC.en.md) · [คู่มือไทย](SUBAPPS.md) · [User guide](SUBAPPS.en.md)

[ภาพรวม / Context](#context) · [การติดตั้ง / Install](#install) · [รอบงาน / Hosting](#run) · [สิทธิ์ / Access](#access) · [ข้อมูล / Store](#store) · [เหตุการณ์ / Live](#phase-3) · [Android](#android-pilot) · [สำรอง / Backup](#backup) · [แหล่งข้อมูล / Dictionary](#dictionary)

แผนภาพอ้างอิงโค้ดรุ่น 0.23.3 สี่เหลี่ยมแทนผู้ใช้หรือส่วนประกอบนอกกระบวนการ มุมมนแทนขั้นตอน ทรงกระบอกแทนที่เก็บข้อมูล ลูกศรบอกทิศทางข้อมูลหรือคำสั่ง เลข D อ้างอิงตารางท้ายเอกสาร

These diagrams describe the 0.23.3 implementation. Rectangles represent users or external components, rounded nodes represent actions and cylinders represent stores. Arrows show commands or data direction. D numbers refer to the dictionary below.

<a id="context"></a>

## 0 · ภาพรวม / Context

~~~mermaid
flowchart TB
    O["เจ้าของ / Owner"] -->|ควบคุม / Control| C("แดชบอร์ดในเครื่อง / Local dashboard")
    C --> H("Go Core")
    M["ไฟล์ในเครื่อง / Local files"] -->|แพ็กเกจ / Package| H
    H <-->|ทะเบียน / Registry| D1[("D1 · system")]
    H <-->|แอปและข้อมูล / App and records| D2[("D2 + D3 · apps")]
    H <-->|สำเนา / Backups| D5[("D5 · Local snapshots")]
    G["แขก / Guest browser"] <-->|HTTP บน LAN / LAN HTTP| S("โฮสต์ที่เปิดอยู่ / Active host")
    G <-->|HTTPS| T["ลิงก์สาธารณะ / Quick Tunnel"]
    T <--> S
    S <--> H
    O -->|อนุมัติ / Approve| A("แอดมินแอป / App Admin")
    A <-->|สิทธิ์เฉพาะแอป / App permissions| H
~~~

**ไทย** เจ้าของติดตั้งได้หลาย Mini App เปิดทีละแอปในพื้นที่ข้อมูลเดียว ใช้เฉพาะเครื่อง LAN หรือ Tunnel ตามที่เลือก เส้นทาง LAN และ Tunnel เป็นทางเลือก ลิงก์เข้าร่วมพาไปยังหน้าแขกเท่านั้น

**English** One data directory holds several Mini Apps and runs one at a time. Local only, LAN and tunnel are alternative modes. Join links lead to the guest surface. The control dashboard stays on the host.

**ไทย** หน้าแนะนำบันทึกภาษาที่เลือกและสถานะการแนะนำไว้ในเครื่อง การดูตัวอย่างนำเข้าใช้ภาพประกอบ จึงไม่อ่านไฟล์ของผู้ใช้หรือติดตั้งแอป เมื่อเริ่มโฮสต์ [Host Monitor](SUBAPPS.md#monitor) จะแสดงปริมาณข้อมูลที่เซิร์ฟเวอร์ฝั่งแขกรับส่ง รวมถึง WebSocket โดยไม่นับการใช้งานหน้าแผงควบคุมของเจ้าของเครื่อง

**English** HostNow stores the language choice and onboarding state locally. The illustrated import walkthrough reads no user files and installs nothing. During hosting, [Host Monitor](SUBAPPS.en.md#monitor) measures traffic on the guest server, including WebSocket traffic. The owner's local dashboard is excluded.

<a id="phase-1"></a>
<a id="install"></a>

## 1 · การรับแพ็กเกจ / Package admission

~~~mermaid
flowchart TB
    F["ไฟล์หรือตัวอย่าง / File or starter"] --> I("ตรวจแพ็กเกจ / Inspect package")
    B("คู่มือสองภาษา / Bilingual guide") -->|คัดลอกเอง / Copy manually| U["ผู้สร้าง / Creator"]
    U -.->|เลือกวางโจทย์เอง / Optional paste| A["AI ภายนอก / External AI"]
    A -.->|ไฟล์หรือโค้ด / Files or source| U
    U -->|ตรวจและนำเข้าไฟล์ / Review and import| I
    M["ไฟล์จากชุมชน / Shared file"] -->|นำเข้า / Import| I
    I --> D4[("D4 · staging")]
    D4 --> P("ตรวจไฟล์ ขนาด และ manifest / Check files, sizes and manifest")
    P --> V("ตรวจไฟล์โดยไม่รัน / Static inspection")
    V --> R("แสดง ID สิทธิ์และโควตา / Review ID, permissions and quotas")
    D1[("D1 · Registry")] -->|รุ่นเดิม / Existing version| R
    R -->|ยกเลิก / Abort| X("ทิ้งตัวอย่าง / Discard preview")
    R -->|ติดตั้งใหม่ / New install| C("ติดตั้งหรืออัปเดต / Install or update")
    R -->|อัปเดตหรือย้อนรุ่น / Update or revert| K("สำรองและทดสอบกู้ / Save and verify")
    K -->|ผ่าน / Verified| C
    K -->|ผิดพลาด / Failed| X
    C --> D2[("D2 · Package")]
    C --> D1
    C -->|เตรียมฐานข้อมูล / Prepare database| D3[("D3 · Store")]
~~~

**ไทย** แอปที่ ID ตรงกันเข้าสู่การตรวจอัปเดต ก่อนยอมรับให้ตรวจสิทธิ์ที่ขยายไปถึงข้อมูลเดิม กรณีกู้สำเนาเมื่อมี ID อยู่แล้วจะสร้าง ID ใหม่ โปรแกรมตรวจและจัดการการติดตั้งที่ค้างเมื่อเปิดครั้งต่อไป

**English** A matching package ID triggers update review. Check for wider access to old data before approval. Restoring a backup with an existing ID creates a separate ID. Startup reconciliation handles interrupted installs and updates.

[ตัวนำเข้า / Importer](core/internal/importer/pipeline.go) · [ตรวจตอนเปิด / Reconciliation](core/internal/registry/reconcile.go) · [การแชร์และกู้คืน / Share and restore](core/internal/adminui/workshop.go)

<a id="run"></a>

## 2 · เปิดงาน เปลี่ยนเครือข่าย และหยุด / Run lifecycle

~~~mermaid
flowchart TB
    Q["เลือกแอปหรือทางลัด / Selection or shortcut"] --> H("ตรวจเครื่องและช่องทาง / Health and connection")
    U[("D1 · รอบค้าง / Interrupted round")] -->|กู้ / Resume| H
    U -->|ไม่กู้ / Dismiss| D("ปิดข้อเสนอ / Close offer")
    H --> A("เจ้าของเริ่มหรือยืนยันกู้ / Owner starts or confirms resume")
    A --> N("เปิดรอบและออกสิทธิ์ใหม่ / Open run, issue credentials")
    N --> R[("D1 · open_runs")]
    N --> S("กำลังโฮสต์ / Hosting")
    S -->|ขาดเครือข่าย / Link lost| W("รอ LAN หรือเชื่อม Tunnel / Wait for LAN or retry tunnel")
    W -->|รอบเดิม ลิงก์ล่าสุด / Same run, latest link| S
    S -->|ปิดผิดปกติ / Unexpected exit| U
    S -->|หยุดรอบตรง ID / Stop matching run| Z("ปิดงานและสำรองตามแผน / Close round and apply backup plan")
    Z -->|ปิดรอบ / Close| R
~~~

**ไทย** LAN อัตโนมัติตาม IP ภายในที่มีอยู่ การระบุ IP เองรอที่อยู่เดิม โหมดเฉพาะเครื่องอยู่บน loopback การเปลี่ยนเป็นสาธารณะต้องให้เจ้าของเลือก การกู้หลังปิดผิดปกติใช้รหัสรอบเดิมและออกสิทธิ์เข้าใหม่ หากปฏิเสธการกู้ให้ระวังข้อมูลที่ล้างเมื่อเริ่มรอบใหม่

**English** Automatic LAN follows an available private IP. Pinned LAN waits for the same address. Local-only stays on loopback. Public sharing requires an explicit choice. Resuming after an exit preserves the run ID and issues new credentials. After dismissal, starting a new round may clear per-run records.

[เครือข่าย / Network](core/internal/engine/recovery.go) · [ทะเบียนรอบ / Run registry](core/internal/registry/continuity.go) · [การควบคุม / Control](core/internal/adminui/server.go)

<a id="access"></a>

## 3 · สิทธิ์ของแต่ละหน้า / Access boundaries

~~~mermaid
flowchart TB
    O["เจ้าของ / Owner"] --> C("แดชบอร์ด / Local control")
    C -->|System token| API("Admin API")
    API -->|อนุมัติ / Approve| A("แอดมินในเครื่อง / Local App Admin")
    A -->|App capability| P("ตรวจสิทธิ์แอป / Check app policy")
    G["แขก / Guest"] -->|QR| J("ตรวจลิงก์ / Validate join")
    J --> D6[("D6 · Sessions")]
    D6 -->|Session and CSRF| P
    P -->|อ่านหรือเขียนตามสิทธิ์ / Allowed access| S[("D3 · Store")]
    P -->|เหตุการณ์ที่อนุญาต / Allowed events| W("WebSocket hub")
    API -->|การจัดการของเจ้าของ / Owner actions| S
~~~

**ไทย** QR เปิดทางเข้าห้อง สร้างเซสชันให้แขก การเปลี่ยน QR ป้องกันการเข้าครั้งใหม่จากลิงก์เก่า เซสชันเดิมยังคงอยู่ การสั่งหยุดใช้โทเคนระบบกับ `run_id` ที่กำลังเปิดอยู่ แอดมินแอปได้เฉพาะสิทธิ์ที่อนุมัติ

**English** A QR admits a guest session. Rotating it invalidates the old link for new joins. Existing sessions remain. Stop requires the system token and current `run_id`. App Admin receives only approved app permissions.

[เซสชัน / Sessions](core/internal/auth/manager.go) · [แอดมิน / App Admin](core/internal/adminui/gamemaster.go)

<a id="phase-2"></a>
<a id="store"></a>

## 4 · คำขอ Store และการส่งซ้ำ / Store writes and retries

~~~mermaid
flowchart TB
    S["SDK"] -->|ข้อมูลและ UUID / Data and UUID| G("ตรวจเซสชัน สิทธิ์ และอัตรา / Session, scope and rate checks")
    G --> K("ตรวจคีย์และคำขอ / Check key and request")
    DB[("D3 · SQLite")] -->|ใบตอบรับ / Receipt| K
    K -->|คำขอเดิม / Same request| OLD("ส่งผลเดิม / Return receipt")
    K -->|คีย์ซ้ำ ข้อมูลต่าง / Conflicting reuse| E("409")
    K -->|คำขอใหม่ / New request| V("ตรวจสถานะ โควตา และข้อมูล / Validate state, quotas and data")
    V --> T("ธุรกรรมเดียว / One transaction")
    T -->|รายการ เลขคิว และใบตอบรับ / Record, queue number and receipt| DB
    DB -->|ยืนยันบันทึก / Committed| OK("ตอบกลับ / Respond")
    OK -->|คำตอบหาย ใช้คีย์เดิม / Lost reply, same key| S
~~~

**ไทย** การลองใหม่ใช้คีย์เดิมกับคำขอเดิมในบริบทเดิม การสั่งใหม่ต้องใช้คีย์ใหม่ หากเซสชันเปลี่ยนให้ตรวจข้อมูลก่อนสั่งซ้ำ บัตรคิวเก็บเลขและสถานะในฐานข้อมูล ส่วนงานทั่วไปไม่ต้องออกเลขคิว

**English** Retry the same operation with its original key in the same context. Give each new action a new key. Check saved data before resubmitting from a new session. Queue numbers and states apply to tickets. Ordinary records do not allocate ticket numbers.

[ธุรกรรม / Transactions](core/internal/storage/records.go) · [Store API ภาษาไทย](SPEC.md#store-api) · [Store API in English](SPEC.en.md#store-api)

<a id="phase-3"></a>

## 5 · ห้องสดและเกม / Live rooms and games

~~~mermaid
flowchart TB
    G["เบราว์เซอร์แขก / Guest tabs"] -->|เชื่อมต่อ / Connect| H("WebSocket hub")
    H <--> D6[("D6 · Peers and presence")]
    H -->|guest_events| A["ผู้คุมเกม / Game controller"]
    A -->|broadcast_events| H
    A -->|session_events| H
    H -->|ทุกคนหรือรายเซสชัน / Broadcast or direct| G
    H -->|จำนวนเซสชัน / Presence count| C["แดชบอร์ด / Dashboard"]
    H <--> R("Live Room 3.1 · เวลาและคะแนน / Timer and scoring")
    R <--> M[("RAM · 150 ข้อความ / messages")]
    R <-->|ประวัติแชทและคะแนน / Chat and scores| D[("Store · host_private")]
    A <-->|คลังคำถาม / Question bank| D
~~~

**ไทย** หลายแท็บของเซสชันเดียวกันนับเป็นผู้เข้าร่วมคนเดียว ข้อความสดอยู่ในหน่วยความจำ ให้ใช้ Store กับข้อมูลที่ต้องการเก็บข้ามการปิดโปรแกรม SDK จะตัด handshake ที่ค้างและลองใหม่เมื่อยังต้องการเชื่อมต่อ

**English** Multiple tabs of one session count as a single participant. Live traffic is transient. Persist records explicitly to Store if they must survive exit. The SDK abandons a stalled handshake and retries while the connection is wanted.

**[Moon Village](examples/moon-village/manifest.json)** · ผู้เล่น → SDK WebSocket → [ห้องเกมในหน่วยความจำ](core/internal/realtime/moon_table.go) → มุมมองเฉพาะที่นั่ง แยกสถานะกองไพ่ออกจากรายชื่อ ผู้เล่นดูได้เฉพาะไพ่ตัวเองแม้จบรอบ ผู้จัดที่ไม่ได้ลงเล่นเปิดผังได้ ข้อมูลถาวรมีเฉพาะสำรับที่บันทึกใน `decks`

Players send private actions to the in-memory host. It sends seat-specific views through the SDK. Anonymous card positions stay separate from public seat names. Only a non-playing organizer can open assignments. The recap keeps each player’s card private. Only deck recipes are stored persistently by the game.

**[Survey Studio](examples/survey-studio/manifest.json)** · แอดมินเก็บร่างใน `forms` ส่วนตัว เมื่อเปิดรับจะคัดลอกคำถามกับกติกาไปยัง `publication` แขกส่งคำตอบให้ [Store](core/internal/storage/submission.go) ตรวจและเพิ่มลง `responses` เหตุการณ์ `survey_update` และ `response_saved` แจ้งให้โหลดข้อมูลใหม่โดยไม่ส่งคำตอบไปยังผู้เข้าร่วมคนอื่น

The organizer stores drafts in private `forms`. Opening a survey publishes questions and their schema to `publication`. The Store validates guest submissions and appends them to `responses`. Realtime events trigger refreshes. The results view reads stored responses across runs with App Admin approval.

**Live Room 3.1** · [โฮสต์ / Host](core/internal/realtime/live_room.go) บันทึกแชทและคะแนนในฐานข้อมูลส่วนตัว อ่าน 150 ข้อความล่าสุดและย้อนทีละ 50 ข้อความ ยุติห้องแล้วลบแชท เก็บคะแนนไว้จนแอดมินลบ / The host persists chat and scores privately. It serves the latest 150 messages plus pages of 50. Ending the room deletes chat. Points remain until the admin deletes them.

[เกม / Game](core/internal/realtime/live_game.go) · ผู้จัดเปิดชุดเกมและหยุดเวลาได้ โฮสต์เก็บสถานะเกมกับแฮชรหัสแยกจากคะแนน จอฉายรับข้อมูลสำหรับผู้ชม ไม่รับประวัติแชทหรือรหัส / The organizer controls game sets and the clock. Private checkpoints and hashed return codes are separate from scores. The audience subscription omits chat and return codes.

[Hub](core/internal/realtime/hub.go) · [SDK](core/internal/server/sdk.js) · [Party Quiz](examples/party-quiz/manifest.json)

<a id="android-pilot"></a>

## 6 · การทำงานบน Android / Android lifecycle

~~~mermaid
flowchart TB
    O["เจ้าของ / Owner"] <--> W("HostActivity · WebView")
    W <-->|ตัวควบคุมในเครื่อง / Local control| C("Go Core")
    OS["ระบบ Android / Android OS"] -->|เครือข่ายและแบตเตอรี่ / Network and battery| F("HostService · Foreground")
    F <-->|JNI| C
    C <--> D[("D1–D5 · พื้นที่แอป / Private storage")]
    W <-->|นำเข้าหรือส่งออก / Import or export| P["ตัวเลือกไฟล์ / File picker"]
~~~

**ไทย** การออกจากหน้าจอและการหยุดโฮสต์เป็นคนละเหตุการณ์ หากระบบหยุดบริการ ให้เปิดแอปและตรวจข้อเสนอกู้รอบ ข้อมูลในพื้นที่ส่วนตัวอาจหายเมื่อถอนการติดตั้ง ส่งออกสำรองก่อนเสมอ

**English** Leaving the screen and stopping the host are separate events. If Android ends the service, reopen the app and check for a recovery offer. Export a backup before uninstalling because private data can be lost.

[HostActivity](android/src/app/hostnow/android/HostActivity.java) · [HostService](android/src/app/hostnow/android/HostService.java)

<a id="backup"></a>

## 7 · สำรอง ตรวจ และย้ายเครื่อง / Backup, verification and transfer

~~~mermaid
flowchart TB
    A[("D2 · Package")] -->|แชร์แอป / Share app| APP[".hnapp"]
    A --> B("รวมแพ็กเกจกับข้อมูล / Package and data")
    S[("D3 · Records")] --> B
    S -->|ส่งออกรายงาน / Report export| E["CSV / JSON"]
    B -->|รหัสผ่านเจ้าของ / Owner password| PORT[".hnbak"]
    B -->|กุญแจในเครื่อง / Local key| NEW("สร้างสำเนา / Write copy")
    NEW --> TRY("อ่านกลับและทดสอบกู้ / Read back and trial restore")
    TRY <--> TMP[("D4 · staging")]
    TRY -->|ผ่าน / Pass| KEEP("ใช้กฎจำนวนสำเนา / Apply retention")
    KEEP --> HIS[("D5 · Local history")]
    TRY -->|ไม่ผ่าน / Fail| FAIL("แจ้งเตือน รักษาชุดเดิม / Warn and keep previous copies")
    HIS -->|เลือกกู้ / Restore| R("ตรวจสิทธิ์และอนุมัติ / Review and approve")
    PORT -->|ป้อนรหัสผ่าน / Enter password| R
    R --> COPY("ติดตั้งแยกเมื่อ ID ซ้ำ / Separate install if ID exists")
~~~

**ไทย** ตรวจสำเนาได้ขณะโฮสต์ การตรวจใช้พื้นที่ชั่วคราวและไม่เปลี่ยนข้อมูลจริง หยุดงานก่อนกู้เพื่อใช้งาน ตรวจข้อมูลทุกรอบก่อนเริ่มรอบใหม่ `.hnapp` มีค่าเริ่มต้นที่บรรจุในแพ็กเกจ ส่วนคำตอบและบิลที่บันทึกแล้วต้องย้ายด้วย `.hnbak`

**English** Verification runs in scratch space while hosting and leaves live records intact. Stop before restoring for use. Inspect all runs before starting again. A `.hnapp` includes packaged defaults. Use `.hnbak` to transfer stored answers or orders.

[สำรอง / Backup engine](core/internal/engine/backup.go) · [โอนข้อมูล / Transfer](core/internal/transfer/)

<a id="dictionary"></a>

## แหล่งข้อมูล / Data dictionary

| ID | ที่เก็บ / Location | ข้อมูลและอายุ / Contents and lifetime |
|---|---|---|
| D1 | `system/hostnow.db` | ทะเบียนแอป โปรไฟล์ แผนสำรอง และรอบค้าง อยู่กับเครื่อง / Device-local registry, profiles, backup plans and interrupted runs |
| D2 | `apps/<site_id>/` | manifest, `public/` และ `admin/` ถ้ามี อยู่จนเปลี่ยนแพ็กเกจหรือลบแอป / Package files until update or removal |
| D3 | `apps/<site_id>/data/store.db` | ระเบียน เลขคิว และใบตอบรับ อายุขึ้นกับชนิดข้อมูลและรอบ / Records, ticket counters and receipts with scope and run rules |
| D4 | `staging/` | งานนำเข้าและกู้ชั่วคราว ล้างเมื่อเปิดใหม่ / Temporary import and restore files, cleared on startup |
| D5 | `system/snapshots-<site_id>/` | สำเนาในเครื่องตามแผน ลบพร้อมแอป / Local history subject to retention and app removal |
| D5a | `backups/` | สำเนาชั่วคราวเพื่อย้อนอัปเดต / Temporary rollback material for package updates |
| D6 | RAM | เซสชัน สิทธิ์ห้องและ WebSocket จบรอบแล้วออกใหม่ / Session, room credentials and WebSocket state are recreated each round |
| D7 | RAM | รายงานสถานะและรหัสเหตุการณ์ 32 รายการล่าสุด หายเมื่อ Core ปิด / Diagnostics and up to 32 recent event codes, lost on Core exit |

[ผลตรวจรุ่นปัจจุบัน / Current checks](docs/verification.md)
