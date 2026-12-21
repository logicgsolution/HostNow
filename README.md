<p align="center"><img src="core/internal/adminui/ui/logo.svg" width="80" height="80" alt="HostNow"></p>

# HostNow 0.23.3

<a id="english"></a>
<a id="ภาษาไทย"></a>

**ไทย** · [English](README.en.md) · [คู่มือใช้งาน](SUBAPPS.md) · [เริ่มบน Windows](WINDOWS-QUICK-START.txt) · [Android](SUBAPPS.md#android) · [ผลทดสอบ](docs/verification.md)

HostNow เปลี่ยนคอมพิวเตอร์หรือมือถือ Android ให้เป็นโฮสต์ เก็บ Mini App ได้หลายตัวและเปิดใช้งาน **ครั้งละหนึ่งแอป** ผู้เข้าร่วมสแกน QR แล้วเข้าใช้ผ่านเบราว์เซอร์ได้เลย

**รุ่นทดลอง 0.23.3** · สาขานี้มีซอร์สโค้ดและตัวอย่าง ดูวิธี[บิลด์โปรแกรมเดสก์ท็อปหรือ APK](#build) ในเครื่อง ไฟล์ EXE ทดสอบยังไม่มีลายเซ็นผู้เผยแพร่ ส่วน APK ใช้กุญแจ Pilot ดู[ผลทดสอบ](docs/verification.md) และ[ขั้นตอนลงนามเพื่อเผยแพร่](docs/signing.md)

## เลือก Mini App ที่เหมาะกับงาน

| แอปที่มากับ HostNow | ใช้ทำอะไร |
|---|---|
| [Smart Cafe 4.0](SUBAPPS.md#smart-cafe-4) | รับออเดอร์ เลือกให้กรอกเลขโต๊ะตามต้องการหรือบังคับ จัดคิวครัวและปิดกะ |
| [Live Room 3.1](SUBAPPS.md#live-room) | แชท เปิดโหวต แข่งตอบคำถามจับเวลา และสะสมคะแนนข้ามเกม |
| [Survey Studio 1.0](SUBAPPS.md#survey-studio) | สร้างแบบสอบถาม เปิดรับคำตอบ และส่งออก CSV |
| [Moon Village 1.2](SUBAPPS.md#moon-village) | บันทึกสำรับในครั้งเดียว แจกบทบาทลับให้ผู้เล่น 4–24 คนจากไพ่สูงสุด 48 ใบ |

**สร้างแอปเอง** · เปิด[คู่มือสร้างแอป](SUBAPPS.md#builder) เพื่อดูโครงสร้างไฟล์ เลือก[พรอมป์ต์ไทย](docs/mini-app/HostNow-Prompt-TH.md) หรือ[อังกฤษ](docs/mini-app/HostNow-Prompt-EN.md) หากต้องการลองใช้งาน ให้ดาวน์โหลดไฟล์ต้นฉบับของ[แบบสอบถามตัวอย่าง](docs/mini-app/my-event-survey.hnapp) แล้วเลือก **นำเข้า** ใน HostNow

**ใหม่ใน 0.23.3** · สลับอังกฤษและไทยโดยไม่ต้องเริ่ม[ดูภาพสอนนำเข้า](SUBAPPS.md#import-demo) ใหม่ และอ่าน[ผลตรวจ 7 รายการ](SUBAPPS.md#inspector) ก่อนติดตั้ง

<a id="start"></a>

[English](README.en.md#start)

## ลองเปิดงานแรก

1. เปิด HostNow บน Windows หรือ Android ครั้งแรกจะเห็นภาษาอังกฤษ กด **ไทย** เพื่อเปลี่ยนภาษา ระบบจะจำไว้ [ดูหน้าจอภาษาไทย](docs/import-example/thai.png)
2. กด **ลองใช้แอป → Smart Cafe → ทดลองในเครื่องนี้ → เปิดโฮสต์ → เปิดแบบคนทั่วไป** หากข้ามคำแนะนำไปแล้ว เปิด **แนะนำการใช้งาน** จากแถบด้านข้าง หรือ **เพิ่มเติม** บนมือถือ เมื่อส่งออเดอร์จะมีการบันทึกจริง
3. กด **หยุดโฮสต์** ก่อนเปลี่ยนช่องทางหรือแอป เลือก **Wi-Fi เดียวกัน** เปิดโฮสต์ใหม่ แล้วลองสแกนจากเครื่องอื่นในวงเดียวกัน เครือข่ายต้องอนุญาตให้เครื่องลูกข่ายคุยกัน LAN ใช้ HTTP ควรเลือกเครือข่ายที่ไว้ใจได้
4. ถ้าอยู่คนละเครือข่าย เลือก **อินเทอร์เน็ต** และยืนยันการเปิดลิงก์สาธารณะทุกครั้ง เดสก์ท็อปต้องมี `cloudflared` ใน PATH ส่วน Android มีมาใน APK แล้ว เก็บลิงก์แดชบอร์ดและหน้าแอดมินไว้กับเจ้าของ แชร์เฉพาะ QR หรือลิงก์เข้าร่วมล่าสุด
5. ให้เครื่องโฮสต์ทำงานตลอดงาน เปิดสำรองอัตโนมัติแยกแต่ละแอปและตรวจสำเนา ก่อนลบหรือย้ายข้อมูล ให้เก็บไฟล์ `.hnbak` ไว้อีกเครื่องและแยกรหัสผ่านออกจากไฟล์ [ดูขั้นตอนกู้คืน](SUBAPPS.md#backup)

<a id="guides"></a>

[English](README.en.md#guides)

## เลือกคู่มือตามงาน

| งาน | เปิดอ่าน |
|---|---|
| เรียนรู้หน้าจอ | [เปิดครั้งแรก](SUBAPPS.md#first-host) · [ภาพสอนนำเข้า](SUBAPPS.md#import-demo) · [สถานะโฮสต์](SUBAPPS.md#monitor) |
| จัดหน้าหลักและเตรียมงาน | [ทางลัด](SUBAPPS.md#quick) · [แบรนด์](SUBAPPS.md#brand) · [ตรวจเครื่อง](SUBAPPS.md#health) |
| ขายอาหารและเครื่องดื่ม | [Smart Cafe 4](SUBAPPS.md#smart-cafe-4) · [เลขโต๊ะ](SUBAPPS.md#tables) · [รับเงินและปิดกะ](SUBAPPS.md#sales) |
| ทำแบบฟอร์ม เกม หรือห้องเรียน | [คู่มือสร้างแอป](SUBAPPS.md#builder) · [ตัวอย่างเขียนโค้ด](SUBAPPS.md#developer) |
| ส่งต่อแอปหรือย้ายเครื่อง | [เลือก .hnapp หรือ .hnbak](SUBAPPS.md#transfer) |
| แก้ปัญหา | [ดูรายงานระบบ](SUBAPPS.md#health) · [กู้รอบเดิม](SUBAPPS.md#resume) · [เครือข่ายเปลี่ยน](SUBAPPS.md#network) |
| พัฒนาและทดสอบ | [สเปก](SPEC.md) · [การไหลของข้อมูล](DFD.md) · [งานออกแบบ](design/README.md) · [ผลตรวจรุ่นปัจจุบัน](docs/verification.md) |

<a id="builds"></a>

[English](README.en.md#builds)

## เลือกบิลด์

ตรวจไฟล์ใน `dist/0.23.3/` กับ `SHA256SUMS.txt` ที่ได้จากการบิวด์ในเครื่อง โฟลเดอร์นี้สร้างด้วยสคริปต์บิวด์ ไฟล์ `.hnapp` ใช้ติดตั้งภายใน HostNow

| แพลตฟอร์ม | ไฟล์และขอบเขตที่ตรวจ |
|---|---|
| Windows x64 | `hostnow-0.23.3-windows-amd64.exe` ยังไม่มีลายเซ็นผู้เผยแพร่ ทดสอบบน Windows และ Chrome |
| Android 8.0+ | `hostnow-0.23.3-android.apk` สำหรับ arm64-v8a และ x86_64 ใช้กุญแจ Pilot เดิม รุ่นรหัส 30 [ขอบเขตทดสอบ](docs/verification.md) |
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

หากต้องการเปิดแดชบอร์ดจากซอร์สทันที ให้รัน `go -C core run ./cmd/hostnow ui --port 0 --open` หากต้องการทดสอบและบิลด์ไฟล์ Windows ให้ใช้คำสั่งด้านล่าง

```powershell
go -C core vet ./...
go -C core test -count=1 ./...
New-Item -ItemType Directory -Force -Path .\bin | Out-Null
go -C core build -o ..\bin\hostnow.exe ./cmd/hostnow
.\bin\hostnow.exe ui --port 0 --open
```

[Android](android/build.ps1) ใช้ SDK Platform 35, Build Tools 35.0.0, NDK 28.2.13676358 และ JDK ปรับพาธตามเครื่อง เลือกคำสั่งแรกเพื่อสร้าง APK อย่างเดียว หรือคำสั่งที่สองเพื่อสร้างชุดทดสอบพร้อม Android ตาม [เลขรุ่น](scripts/version.json)

```powershell
.\android\build.ps1 -SdkRoot D:\Android\Sdk -JdkRoot D:\Android\Studio\jbr
.\scripts\release.ps1 -BuildAndroid
```

เมื่อใช้ `-BuildAndroid` [สคริปต์บิลด์](scripts/release.ps1) จะใช้พาธ SDK และ JDK เริ่มต้นใน `android/build.ps1` หากไม่ระบุสวิตช์จะบิลด์เฉพาะเดสก์ท็อปตามค่าเริ่มต้น เมื่อต้องการลงนาม Windows และ Android ให้เตรียม[ค่าลงนาม](docs/signing.md) แล้วใช้ `-PublicRelease` โดยเลือกโฟลเดอร์ผลลัพธ์ใหม่ทุกครั้ง

[Core และ Dashboard](core/) · [Android](android/) · [Flutter รุ่นทดลอง](flutter_app/README.md) · [ไลบรารีภายนอก](THIRD_PARTY_NOTICES.md)

© 2026 logicgsolution · [Logic G solution](https://www.youtube.com/@LogicGsolution) · [GitHub](https://github.com/logicgsolution/HostNow) · [Apache-2.0](LICENSE) · [NOTICE](NOTICE)
