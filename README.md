<p align="center"><img src="core/internal/adminui/ui/logo.svg" width="80" height="80" alt="HostNow"></p>

# HostNow 0.22.0

<a id="english"></a>
<a id="ภาษาไทย"></a>

**ไทย** · [English](README.en.md) · [คู่มือใช้งาน](SUBAPPS.md) · [เริ่มบน Windows](WINDOWS-QUICK-START.txt) · [Android](SUBAPPS.md#android) · [ผลทดสอบ](docs/verification.md)

ใช้คอมพิวเตอร์หรือมือถือ Android เปิดร้าน รับลงทะเบียน หรือจัดเกมในห้องเรียนได้ เก็บ Mini App ได้หลายตัวในเครื่องเดียว แต่ละพื้นที่ข้อมูลเปิดโฮสต์ได้ **ครั้งละหนึ่งแอป** ผู้เข้าร่วมสแกน QR แล้วใช้เว็บเบราว์เซอร์ได้เลย

**ใหม่ใน 0.22.0 รุ่นทดลอง** · ตรวจ Mini App ก่อนติดตั้ง สำรองก่อนอัปเดตและ[ย้อนรุ่น](SUBAPPS.md#protection) ช่วยเชื่อมต่อเมื่อเน็ตสะดุด และดูแลการเปิดโฮสต์ขณะดับจอ Android [การลงนามไฟล์เผยแพร่](docs/signing.md)

เปิด **คู่มือสร้างแอป** เพื่อดูโครงสร้างไฟล์หรือคัดลอกพรอมป์ต์ไปใช้กับ AI ที่เลือก [ไทย](docs/mini-app/HostNow-Prompt-TH.md) · [English](docs/mini-app/HostNow-Prompt-EN.md) · [ดาวน์โหลดตัวอย่างแบบสอบถาม](docs/mini-app/my-event-survey.hnapp) ส่วน Moon Village 1.2 บันทึกสำรับได้ในคลิกเดียว

[Moon Village](SUBAPPS.md#moon-village) รองรับผู้เล่น 4–24 คน จัดสำรับได้ถึง 48 ใบ ผู้เล่นเห็นเฉพาะไพ่ตัวเองแม้จบเกม

[Survey Studio](SUBAPPS.md#survey-studio) สร้างแบบสอบถาม แชร์ QR และดูผลจากเครื่องโฮสต์ หากใช้คลังเดิมให้ติดตั้งจาก **แอปของฉัน → แอปที่มากับ HostNow** ผลตรวจ (ในเครื่อง `audit/2026-12-18-survey-studio/README.md`)

[Live Room 3.1](SUBAPPS.md#live-room) เก็บแชทและคะแนนสะสมเมื่อหยุดโฮสต์ เปิดย้อนหลังได้ แอดมินเลือกลบแชท ยุติห้อง หรือลบคะแนนแยกกัน ผลตรวจ (ในเครื่อง `audit/2026-12-18-live-history/README.md`)

> **ผลรุ่นก่อนหน้า 0.13.0 · 17 ธันวาคม 2569** การทดสอบ Windows ที่ตั้งไว้ 24 ชั่วโมงหยุดที่ขั้น `state` หลังประมาณ 46 นาที ยังระบุสาเหตุไม่ได้ เครื่องจำลอง Android แบบ 1 คอร์ผ่าน 9 รอบ ส่วนแบบ 2 คอร์ปิดก่อนยืนยันผลหลังหยุดโฮสต์ ยังไม่ได้ทดสอบมือถือจริงหรือ Tunnel สาธารณะในรอบนี้ อ่านผลและข้อจำกัด (ในเครื่อง `audit/2026-12-17-0.13.0/README.md`)

<a id="start"></a>

[English](README.en.md#start)

## ลองเปิดงานแรก

1. เปิด EXE บน Windows หรือเปิดแอป HostNow บน Android เลือกภาษาไทยหรืออังกฤษ เครื่องใหม่มี Smart Cafe, Live Room, Survey Studio และ Moon Village หากไม่พบแอปให้เปิด **แอปของฉัน → แอปที่มากับ HostNow**
2. เลือก **Smart Cafe** ในแผง **เปิดด่วน** เลือก **ทดลองในเครื่องนี้** ยืนยัน แล้วกด **เปิดโฮสต์ → เปิดแบบคนทั่วไป** ลองดูเมนูร้าน หากส่งออเดอร์ ระบบจะบันทึกข้อมูลจริง
3. กด **หยุดโฮสต์** ก่อนเปลี่ยนช่องทางหรือแอป เลือก **Wi-Fi เดียวกัน** เปิดโฮสต์ใหม่ แล้วลองสแกนจากเครื่องอื่นในวงเดียวกัน เครือข่ายต้องอนุญาตให้เครื่องลูกข่ายคุยกัน LAN ใช้ HTTP ควรเลือกเครือข่ายที่ไว้ใจได้
4. ถ้าอยู่คนละเครือข่าย เลือก **อินเทอร์เน็ต** และยืนยันการเปิดลิงก์สาธารณะทุกครั้ง เดสก์ท็อปต้องมี `cloudflared` ใน PATH ส่วน Android มีมาใน APK แล้ว เก็บลิงก์แดชบอร์ดและหน้าแอดมินไว้กับเจ้าของ แชร์เฉพาะ QR หรือลิงก์เข้าร่วมล่าสุด
5. ให้เครื่องโฮสต์ทำงานตลอดงาน เปิดสำรองอัตโนมัติแยกแต่ละแอปและตรวจสำเนา ก่อนลบหรือย้ายข้อมูล ให้เก็บไฟล์ `.hnbak` ไว้อีกเครื่องและแยกรหัสผ่านออกจากไฟล์ [ดูขั้นตอนกู้คืน](SUBAPPS.md#backup)

<a id="guides"></a>

[English](README.en.md#guides)

## เลือกคู่มือตามงาน

| งาน | เปิดอ่าน |
|---|---|
| จัดหน้าหลักและเตรียมงาน | [ทางลัด](SUBAPPS.md#quick) · [แบรนด์](SUBAPPS.md#brand) · [ตรวจเครื่อง](SUBAPPS.md#health) |
| ขายอาหารและเครื่องดื่ม | [Smart Cafe 4](SUBAPPS.md#smart-cafe-4) · [เลขโต๊ะ](SUBAPPS.md#tables) · [รับเงินและปิดกะ](SUBAPPS.md#sales) |
| ทำแบบฟอร์ม เกม หรือห้องเรียน | [คู่มือสร้างแอป](SUBAPPS.md#builder) · [ตัวอย่างเขียนโค้ด](SUBAPPS.md#developer) |
| ส่งต่อแอปหรือย้ายเครื่อง | [เลือก .hnapp หรือ .hnbak](SUBAPPS.md#transfer) |
| แก้ปัญหา | [ดูรายงานระบบ](SUBAPPS.md#health) · [กู้รอบเดิม](SUBAPPS.md#resume) · [เครือข่ายเปลี่ยน](SUBAPPS.md#network) |
| พัฒนาและทดสอบ | [สเปก](SPEC.md) · [การไหลของข้อมูล](DFD.md) · [งานออกแบบ](design/README.md) · [ผลตรวจรุ่นปัจจุบัน / Current checks](docs/verification.md) |

<a id="builds"></a>

[English](README.en.md#builds)

## เลือกบิลด์

ตรวจไฟล์ใน `dist/0.22.0/` กับ `SHA256SUMS.txt` ที่ได้จากการบิวด์ในเครื่อง โฟลเดอร์นี้สร้างด้วยสคริปต์บิวด์ ไฟล์ `.hnapp` ใช้ติดตั้งภายใน HostNow

| แพลตฟอร์ม | ไฟล์และขอบเขตที่ตรวจ |
|---|---|
| Windows x64 | `hostnow-0.22.0-windows-amd64.exe` ยังไม่มีลายเซ็นผู้เผยแพร่ ทดสอบบน Windows และ Chrome |
| Android 8.0+ | `hostnow-0.22.0-android.apk` สำหรับ arm64-v8a และ x86_64 ใช้กุญแจ Pilot เดิม รุ่นรหัส 26 [ขอบเขตทดสอบ](docs/verification.md) |
| macOS / Linux | `darwin-arm64`, `darwin-amd64` และ `linux-amd64` ตรวจการบิวด์และแฮชเท่านั้น เปิดด้วย `./ชื่อไฟล์ ui --port 0` แล้วใช้ลิงก์ควบคุมในเทอร์มินัล |
| Smart Cafe | `smart-cafe-4.0.0.hnapp` ต้องใช้ HostNow 0.12.0 ขึ้นไป [วิธีอัปเกรดร้านเดิม](SUBAPPS.md#upgrade) |
| Moon Village | `moon-village-1.2.0.hnapp` ใช้กับ HostNow 0.19.0 ขึ้นไป [เล่นเกมหมาป่า](SUBAPPS.md#moon-village) |
| Survey Studio | `survey-studio-1.0.0.hnapp` ใช้กับ HostNow 0.17.0 ขึ้นไป [สร้างแบบสอบถาม](SUBAPPS.md#survey-studio) |
| Live Room | `live-room-3.1.0.hnapp` ใช้กับ HostNow 0.16.0 ขึ้นไป [เปิดห้องเกม](SUBAPPS.md#live-room) |

<a id="build-from-source--คอมไพล์จากซอร์สโค้ด"></a>

<a id="build"></a>

[English](README.en.md#build)

## บิวด์จากซอร์สโค้ด

รัน PowerShell ที่รากโครงการ [Go module](core/go.mod) ระบุ Go 1.25.0 และ toolchain go1.27.5 หากแก้ไฟล์ใน [examples](examples/) ให้รัน `.\scripts\package-examples.ps1` ก่อนทดสอบ เพื่ออัปเดตตัวอย่างที่ฝังใน Core

```powershell
go -C core vet ./...
go -C core test -count=1 ./...
go -C core build -o ..\bin\hostnow.exe ./cmd/hostnow
.\bin\hostnow.exe ui --port 0 --open
```

[Android](android/build.ps1) ใช้ SDK Platform 35, Build Tools 35.0.0, NDK 28.2.13676358 และ JDK ปรับพาธตามเครื่อง เลือกคำสั่งแรกเพื่อสร้าง APK อย่างเดียว หรือคำสั่งที่สองเพื่อสร้างชุดแจกพร้อม Android ตาม [เลขรุ่น](scripts/version.json)

```powershell
.\android\build.ps1 -SdkRoot D:\Android\Sdk -JdkRoot D:\Android\Studio\jbr
.\scripts\release.ps1 -BuildAndroid
```

ถ้าไม่ระบุ `-BuildAndroid` [สคริปต์แจกจ่าย](scripts/release.ps1) จะไม่รวม APK ในรายการแฮชรอบนั้น ใช้ `-OutDir` แยกแต่ละรอบ สำหรับกุญแจ Android เฉพาะให้ตั้ง `HOSTNOW_KEYSTORE`, `HOSTNOW_KEY_ALIAS`, `HOSTNOW_STORE_PASSWORD` และ `HOSTNOW_KEY_PASSWORD` ในสภาพแวดล้อมบิวด์ เก็บข้อมูลลับนอก Git การเปลี่ยนกุญแจอาจทำให้ติดตั้งทับรุ่นเดิมไม่ได้

[Core และ Dashboard](core/) · [Android](android/) · [Flutter รุ่นทดลอง](flutter_app/README.md) · [ไลบรารีภายนอก](THIRD_PARTY_NOTICES.md)

© 2026 logicgsolution · [Logic G solution](https://www.youtube.com/@LogicGsolution) · [GitHub](https://github.com/logicgsolution/HostNow) · [Apache-2.0](LICENSE) · [NOTICE](NOTICE)
