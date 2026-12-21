# HostNow 0.22.0 · ประกาศซอฟต์แวร์ภายนอก / Third-party notices

HostNow ใช้ [Apache License 2.0](LICENSE) และมี [NOTICE](NOTICE) ของโครงการ ตารางด้านล่างรวมชื่อแพ็กเกจและสัญญาอนุญาตตามส่วนประกอบ ดูข้อความต้นฉบับของผู้ถือลิขสิทธิ์แต่ละรายเมื่อแจกจ่ายไฟล์

HostNow is distributed under the [Apache License 2.0](LICENSE) with its project [NOTICE](NOTICE). The tables group dependency and license names by component. Consult the original notices for each component when redistributing files.

## แบบอักษร / Bundled font

[Noto Sans Thai](https://github.com/google/fonts/tree/main/ofl/notosansthai) © 2022 The Noto Project Authors. [SIL Open Font License 1.1](licenses/OFL-NotoSansThai.txt).

แดชบอร์ด Smart Cafe, Moon Village, Survey Studio และ Live Room ใช้แบบอักษรในเครื่องเพื่อทำงานออฟไลน์

The dashboard, Smart Cafe, Moon Village, Survey Studio and Live Room use this bundled font offline.

## ระบบหลัก / Go Core Engine (`core/go.mod`)

| แพ็กเกจ / Package | สัญญาอนุญาต / License |
|---|---|
| `github.com/google/uuid` | BSD-3-Clause |
| `github.com/gorilla/websocket` | BSD-2-Clause ([licenses/gorilla-websocket.txt](licenses/gorilla-websocket.txt)) |
| `github.com/mattn/go-sqlite3` | MIT (ซอร์ส C ของ SQLite / SQLite C source — Public Domain) |
| `github.com/santhosh-tekuri/jsonschema/v6` | Apache-2.0 |
| `github.com/skip2/go-qrcode` | MIT |
| `github.com/tdewolff/parse/v2` | MIT ([licenses/parse.txt](licenses/parse.txt)) |
| `modernc.org/sqlite` (+ `libc`, `mathutil`, `memory`) | BSD-3-Clause |
| `github.com/dustin/go-humanize` | MIT |
| `github.com/mattn/go-isatty` | MIT |
| `github.com/ncruces/go-strftime` | MIT |
| `github.com/remyoudompheng/bigfft` | BSD-3-Clause |
| `golang.org/x/sys`, `golang.org/x/text` | BSD-3-Clause |

## โปรแกรมที่รวมใน APK / Android Pilot bundled binary (`android/build.ps1`)

APK รวม cloudflared 2026.11.2 และข้อความสัญญาอนุญาตใน `assets/licenses/cloudflared.txt` บนเดสก์ท็อปให้ติดตั้ง cloudflared แยกเมื่อต้องการเปิดผ่านอินเทอร์เน็ต

The APK bundles cloudflared 2026.11.2 and its license at `assets/licenses/cloudflared.txt`. Desktop hosts install cloudflared separately for Internet mode.

| ส่วนประกอบ / Component | สัญญาอนุญาต / License |
|---|---|
| `cloudflare/cloudflared` | Apache-2.0 |

## หน้าจอทดลอง / Experimental Flutter UI shell (`flutter_app/pubspec.yaml`)

| แพ็กเกจ / Package | สัญญาอนุญาต / License |
|---|---|
| `flutter` SDK & `material_ui` | BSD-3-Clause |
| `http` | BSD-3-Clause |
| `qr_flutter` (`qr`) | BSD-3-Clause |
| `cupertino_icons` | MIT |
| `flutter_lints` (เฉพาะการพัฒนา / dev only) | BSD-3-Clause |
