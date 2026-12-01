# HostNow — Software Specification (v1.0)

> **วิสัยทัศน์ (Vision):** เปลี่ยนดีไวซ์ใดก็ตาม (Android, iOS, Windows, macOS, Linux) ให้กลายเป็น **Instant Pop-up Web & Real-Time Host** แบบ **0 บาท** เพียงแค่มีอินเทอร์เน็ตมือถือหรือ Wi-Fi กดเปิดปุ๊บ แสดง **QR Code** ปั๊บ ให้คนหน้างานสแกนเข้าผ่านเบราว์เซอร์ปกติเพื่อเล่นเกมปาร์ตี้มัลติเพลเยอร์หรือเข้าร่วมอีเวนต์/ทำแบบสอบถามได้ทันที โดยข้อมูลทั้งหมดถูกจัดเก็บอย่างปลอดภัยภายในเครื่องโฮสต์เอง

**Windows และ Android Pilot 0.5.1** เปิดโฮสต์ผ่าน LAN หรือ Cloudflare รองรับ Store API และ WebSocket สำหรับผู้เล่นกับผู้คุมเกม พร้อม SDK และเกม Party Quiz ตัวอย่าง [ทดลอง Party Quiz](#ทดลอง-party-quiz) · [DFD ของ Phase 3](DFD.md#phase-3)

แดชบอร์ด Windows และ Android ใช้ภาษาอังกฤษเป็นค่าเริ่มต้นและสลับเป็นไทยได้ [Windows Quick Start](#windows-quick-start) · [Android Quick Start](#android-quick-start) · [ภาษาในแดชบอร์ดและแบบสอบถาม](#ภาษาในแดชบอร์ดและแบบสอบถาม)

---

## 1. กลุ่มเป้าหมายและกรณีการใช้งาน (Use Cases)

1. **เกมปาร์ตี้มัลติเพลเยอร์ในวง (Party Multiplayer Games):**
   - เครื่องโฮสต์ทำหน้าที่เป็นเซิร์ฟเวอร์กลาง (และอาจเป็นจอหลัก/Game Master)
   - ผู้เล่นทุกคนสแกน QR Code เข้าผ่าน Chrome/Safari บนมือถือตัวเอง เล่นร่วมกันแบบ Real-time ผ่าน WebSocket โดยไม่ต้องโหลดแอป
2. **อีเวนต์หน้างานและแบบสอบถามเฉพาะกิจ (On-site Pop-up Events & Surveys):**
   - จัดทำแบบสอบถามหน้างาน, ลงทะเบียนเข้างาน, โหวตสด (Live Poll), กล่องส่งคำถาม Q&A, จับฉลาก หรือหน้าแคตตาล็อกบูธ
   - ผู้จัดงานเปิดโฮสต์เฉพาะช่วงเวลาจัดงาน จบงานกดปิดโฮสต์และกด **Export ข้อมูล (CSV / JSON)** ได้ทันที

---

## 2. ขั้นตอนการใช้งานหลัก (Core User Flow)

1. **นำเข้าและเลือกไซต์ (Select App)** — นำเข้า `.zip` หรือ `.hnapp` ผ่านแดชบอร์ด หรือใช้ CLI นำเข้าจากโฟลเดอร์ จากนั้นเลือกไซต์ในรายการ SubApp
2. **เปิดโฮสต์ (Start Host)** — เลือก **LAN Direct** หรือ **Cloudflare Tunnel** แล้วกด **HostNow** ระบบเปิด Guest Web Server และสร้าง Room Token ใหม่สำหรับรอบนั้น
3. **แชร์ผ่าน QR (Share & Join)** — เมื่อแดชบอร์ดแสดงว่าพร้อม ให้แชร์ QR หรือ **Join Link** ที่แสดงบนหน้าจอ ในโหมด Cloudflare ลิงก์เป็นชื่อโดเมน HTTPS เช่น `https://<ชื่อ>.trycloudflare.com/join?t=<room_token>` ในโหมด LAN Direct ลิงก์ใช้ IP ของเครื่องโฮสต์บนเครือข่ายเดียวกัน
4. **เข้าร่วม (Guest Access)** — เบราว์เซอร์ส่ง Room Token ระบบตรวจสิทธิ์ ออกหรือใช้ Session เดิม แล้วเปลี่ยนเส้นทางไปที่หน้าเว็บด้วยสิทธิ์ `GUEST`
5. **ควบคุมและปิดโฮสต์ (Manage & Stop)** — ดูรายชื่อและยกเลิก Session รายคน หมุน QR โดยรักษา Session ที่ยังใช้งานอยู่ หรือเปิดหน้าเว็บตัวอย่างจากเครื่องโฮสต์ ปุ่ม **Freeze** หยุดการเขียนข้อมูลใหม่ และผู้จัดงานเปิด **จัดการข้อมูลและส่งออก** เพื่อตรวจและดาวน์โหลดข้อมูล กด **Stop** เพื่อปิด Guest Web Server หยุด Tunnel และล้าง Session คำตอบแบบสอบถามเก็บอยู่ในฐานข้อมูลของไซต์

### ภาษาในแดชบอร์ดและแบบสอบถาม

- เลือก **English** หรือ **ไทย** จากเมนูด้านบนของแดชบอร์ด ภาษาเริ่มต้นเป็นอังกฤษ การเลือกภาษามีผลกับหน้าหลัก หน้าควบคุมรอบ แบบฟอร์มนำเข้าและตั้งค่า หน้าจัดการข้อมูล และคู่มือพร้อมพรอมป์สร้าง SubApp
- HostNow บันทึกภาษาที่เลือกในโฟลเดอร์ข้อมูลของโฮสต์และใช้เมื่อเปิดใหม่ สลับภาษาได้ระหว่างเปิดรอบโดยรักษา Join Link และ Session ของรอบนั้นไว้
- **Event Feedback Survey 1.1.0** ให้ผู้เข้าร่วมเลือกภาษาจากหน้าแบบสอบถามได้เอง ภาษาเปลี่ยนทั้งคำถาม ปุ่ม ข้อความตรวจข้อมูล และข้อความยืนยัน เมื่อสลับภาษา คำตอบที่กรอกไว้ยังคงอยู่ เบราว์เซอร์จำภาษาแยกตามที่อยู่ของไซต์
- สำหรับแบบสอบถามตัวอย่างที่ติดตั้งรุ่นก่อนหน้า ให้กด **Add SubApp** แล้วเลือก [event-survey.zip](examples/event-survey.zip) จากนั้นยืนยัน **Safe Update** เพื่อรับหน้าสองภาษาและเก็บคำตอบเดิมไว้ ผู้สร้าง SubApp อื่นกำหนดภาษาของหน้าที่บรรจุในแพ็กเกจได้ตามแนวทางใน **SubApp Guide**
- บน Android การแจ้งเตือนและข้อความของ HostNow ใช้ภาษาที่เลือกในแดชบอร์ด ตัวเลือกไฟล์และกล่องอนุญาตของระบบแสดงตามภาษาที่ตั้งไว้ใน Android

ตรวจเมื่อ 30 พฤศจิกายน 2026 บน Windows และ Pixel 7 จำลอง แดชบอร์ดเริ่มเป็นภาษาอังกฤษและจำภาษาไทยเมื่อเปิดใหม่ บน Windows ทวนคู่มือและแบบฟอร์มตั้งค่าทั้งสองภาษา และสลับภาษาระหว่างเปิดรอบโดยยังใช้รอบเดิม บน Pixel 7 ทวนคู่มือไทยและการอัปเดตแบบสอบถามจาก 1.0.0 เป็น 1.1.0 พร้อมตรวจจำนวนคำตอบเดิม ทั้งสองแพลตฟอร์มรับคำตอบจากแบบสอบถามภาษาไทยได้

### Windows Quick Start

แตกชุดทดลอง Windows x64 แล้วเปิด `hostnow.exe` ในโฟลเดอร์ที่แตก ชุดนี้มีแบบสอบถาม Live Room, Party Quiz และวิธีสำรองข้อมูล [ชุดทดลอง Windows x64](bin/HostNow-Windows-x64-0.5.1.zip) · [คู่มือเริ่มใช้งาน](WINDOWS-QUICK-START.txt)

ดับเบิลคลิก `bin\hostnow.exe` เพื่อเปิดแดชบอร์ดในเบราว์เซอร์เริ่มต้น โปรแกรมเลือกพอร์ต localhost ที่ว่าง หากต้องการนำเข้าเว็บตัวอย่างผ่าน PowerShell ให้รันจากโฟลเดอร์โปรเจกต์และตอบ `y` เมื่อระบบขอยืนยัน

```powershell
.\bin\hostnow.exe import .\examples\hello-site
.\bin\hostnow.exe ui --open
```

คำสั่ง `ui` ใช้พอร์ต 7070 โดยค่าเริ่มต้น หากพอร์ตไม่ว่างให้ระบุ `ui --port 0 --open` โปรแกรมแสดง URL จริงในเทอร์มินัล [แดชบอร์ดพอร์ตเริ่มต้น](http://127.0.0.1:7070/)

- **LAN Direct** เป็นค่าเริ่มต้นของแดชบอร์ด เหมาะกับผู้เข้าร่วมบนเครือข่ายเดียวกัน หากเครื่องมีหลาย IPv4 ให้เลือก IP ของเครือข่ายที่ผู้เข้าร่วมใช้อยู่ แดชบอร์ดจะแจ้งเมื่อลิงก์ใช้ได้เฉพาะเครื่องโฮสต์
- **Cloudflare Tunnel** ต้องมี `cloudflared` ใน `PATH` เลือกโหมดนี้ในแดชบอร์ด กด **HostNow** จากนั้นแชร์ **Join Link** หรือ QR ของชื่อโดเมนชั่วคราวที่ Cloudflare ออกให้ พอร์ต localhost ที่แสดงในเทอร์มินัลใช้เปิดแดชบอร์ดควบคุม [คู่มือ Cloudflare Quick Tunnels](https://developers.cloudflare.com/tunnel/get-started/quick-tunnels/)
- หากเบราว์เซอร์บนเครื่องโฮสต์ค้นหาชื่อโดเมนไม่เจอ ให้กด **เปิดหน้าเว็บ** ในแดชบอร์ดเพื่อดูตัวอย่างในเครื่อง ผู้เข้าร่วมที่เจอปัญหาเดียวกันสามารถเลือก Cloudflare ในการตั้งค่า Secure DNS ของเบราว์เซอร์ [วิธีตั้งค่า Secure DNS ในเบราว์เซอร์](https://developers.cloudflare.com/1.1.1.1/encryption/dns-over-https/encrypted-dns-browsers/)
- **เปิดหน้าเว็บ** แสดง Guest Preview ในแดชบอร์ด **Stop** ปิดรอบปัจจุบัน และ `Ctrl+C` ในเทอร์มินัลปิดโปรเซสแดชบอร์ด

หากต้องการเปิดโฮสต์ผ่าน CLI ให้ปิดโปรแกรมแดชบอร์ดที่ใช้โฟลเดอร์ข้อมูลเดียวกันด้วย `Ctrl+C` คำสั่ง `list` อ่านทะเบียนได้ระหว่างที่แดชบอร์ดทำงาน

```powershell
.\bin\hostnow.exe list
.\bin\hostnow.exe start --mode tunnel hello-site
```

CLI ใช้ Tunnel เป็นค่าเริ่มต้นของ `start` ใช้ `--mode lan` เพื่อเปิดผ่านเครือข่ายท้องถิ่น และระบุ `--lan-ip <IPv4>` ได้เมื่อมีหลายเครือข่าย ระหว่างรันให้พิมพ์ `s` แล้วกด Enter หรือกด `Ctrl+C` เพื่อปิดโฮสต์

บน Windows ข้อมูลอยู่ที่ `%LOCALAPPDATA%\HostNow` ตามค่าเริ่มต้น หากใช้ `--data-dir` ให้ระบุพาธก่อนชื่อคำสั่งและใช้พาธเดียวกันกับไซต์ที่นำเข้า เมื่อต้องย้ายที่เก็บ ให้แก้รายการที่ค้างกู้คืนก่อน ปิด HostNow แล้วสำรองทั้งโฟลเดอร์ข้อมูลก่อนคัดลอกไปยังพาธใหม่

การสร้างโปรแกรมจากซอร์สต้องใช้ Go 1.25 ขึ้นไป ปิดโปรเซสที่ใช้ `bin/hostnow.exe` แล้วรันจากโฟลเดอร์โปรเจกต์

```powershell
go -C .\core build -o ..\bin\hostnow.exe ./cmd/hostnow
```

### แบบสอบถาม Phase 2

1. ในแดชบอร์ด กด **Add SubApp** แล้วนำเข้าแพ็กเกจ [event-survey.zip](examples/event-survey.zip) หรือนำเข้าจากโฟลเดอร์ด้วย `.\bin\hostnow.exe import .\examples\event-survey` ก่อนเปิดแดชบอร์ด
2. เลือก **Event Feedback Survey** กด **HostNow** แล้วแชร์ QR ให้ผู้เข้าร่วมเลือกคะแนนและส่งคำตอบ แต่ละ Session ส่งได้หนึ่งคำตอบ การกดส่งข้อมูลเดิมอีกครั้งเมื่อเน็ตสะดุดใช้คีย์เดิม
3. กด **Details & Logs → Manage & Export Data** เลือก `responses` และ **Latest Run** หรือ **All Runs** จากนั้นดาวน์โหลด CSV หรือ JSON หลังปิดโฮสต์ยังเปิด **Manage Data** จากรายการไซต์ได้
4. กด **Freeze** เพื่อพักการรับคำตอบใหม่ กดซ้ำเพื่อเปิดรับอีกครั้ง หน้าจัดการข้อมูลแสดงสถานะ Freeze และพักการเพิ่ม แก้ไข หรือลบทีละรายการ เจ้าของเครื่องยังอ่าน ส่งออก และล้างข้อมูลได้ตามสิทธิ์ของชุดข้อมูล

### Android Quick Start

1. ติดตั้ง [HostNow Android 0.5.1](bin/hostnow-android.apk) แล้วเปิด **HostNow** APK กำหนด Android 8.0 (API 26) เป็นขั้นต่ำและมีไลบรารีสำหรับ `arm64-v8a` และ `x86_64`
2. เลือก **Event Feedback Survey** ที่มากับแอป หรือแตะ **Add SubApp** เพื่อเลือก `.zip` หรือ `.hnapp` จากตัวเลือกไฟล์ Android ตรวจโควต้าและสิทธิ์ แล้วแตะ **Approve & Install**
3. เลือกโหมดในตาราง แล้วแตะ **HostNow** รอให้แดชบอร์ดแสดง `ONLINE` และ QR พร้อมใช้งาน ให้ผู้เข้าร่วมสแกน QR หรือแตะ **Share** เพื่อส่ง Join Link ผ่านเมนู Android
4. แตะ **Details & Logs → Manage & Export Data** เลือกชุดข้อมูลและรอบโฮสต์ แล้วบันทึก CSV หรือ JSON ผ่านตัวเลือกไฟล์ Android แตะ **Stop** เพื่อปิดรอบและยกเลิก Session คำตอบยังอยู่ในแอปและเปิดดูได้จาก **Manage Data** ในรายการ SubApp

| โหมด | ใช้เมื่อ | Join Link |
| --- | --- | --- |
| **LAN Direct** | เครื่องโฮสต์และผู้เข้าร่วมอยู่บน Wi-Fi หรือ LAN เดียวกัน | IPv4 และพอร์ตของเครื่อง Android ที่เปิดโฮสต์ |
| **Cloudflare Tunnel (4G/5G)** | ผู้เข้าร่วมอยู่คนละเครือข่ายและเครื่องโฮสต์มีอินเทอร์เน็ตผ่าน Wi-Fi หรือข้อมูลมือถือ | ชื่อโดเมน HTTPS ชั่วคราวใต้ `trycloudflare.com` จาก cloudflared ที่รวมใน APK |

ปุ่ม **Open Site** ใช้ดูหน้าของผู้เข้าร่วมจากเครื่องโฮสต์ **Rotate QR** เปลี่ยนลิงก์สำหรับการเข้าร่วมครั้งใหม่โดยรักษา Session เดิม และ **Freeze** พักการรับคำตอบจนกด **Unfreeze** หากเบราว์เซอร์ของผู้เข้าร่วมค้นหาชื่อโดเมน Cloudflare ไม่พบ ให้เลือก Cloudflare ใน Secure DNS ของเบราว์เซอร์ [วิธีตั้งค่า Secure DNS](https://developers.cloudflare.com/1.1.1.1/encryption/dns-over-https/encrypted-dns-browsers/)

แตะ **SubApp Guide** เพื่อดูโครงสร้างแพ็กเกจ คัดลอกพรอมป์ หรือคัดลอก `manifest.json` ตัวอย่าง หากต้องการแก้ SubApp ที่ติดตั้งแล้ว ให้หยุดรอบของไซต์ เลือก **SubApp Settings** แก้ manifest แตะ **Review Changes** แล้วอ่านโควต้าและสิทธิ์ก่อนแตะ **Save Settings** ปุ่มย้อนกลับของ Android ใช้ปิดหน้าต่างคู่มือหรือจัดการข้อมูลภายในแอปได้

เมื่ออนุญาตการแจ้งเตือน แตะรายการ HostNow เพื่อกลับเข้าแดชบอร์ด หรือแตะ **Stop HostNow** เพื่อหยุดเซอร์วิส ข้อมูลไซต์อยู่ในพื้นที่ส่วนตัวของแอป [ภาพหน้าหลักบน Pixel 7](bin/hostnow-pixel7.png) · [เส้นทางข้อมูลบน Android](DFD.md#android-pilot)

#### บิลด์และติดตั้งบน Pixel 7 จำลอง

บน Windows ให้สร้าง APK ด้วย Go 1.27.4 ขึ้นไป, JDK ของ Android Studio, Android SDK Platform 35, Build Tools 35.0.0 และ NDK 28.2.13676358 สคริปต์ดึงซอร์ส cloudflared รุ่น 2026.11.2 ที่ระบุ commit และตรวจ SHA-256 ก่อนคอมไพล์สำหรับ Android

```powershell
.\android\build.ps1 -SdkRoot D:\Android\Sdk -JdkRoot D:\Android\Studio\jbr
```

สคริปต์สร้าง `bin/hostnow-android.apk` และลงลายเซ็นด้วยคีย์ทดสอบใน `android/.build` เก็บคีย์เดิมไว้สำหรับอัปเดต APK บนอุปกรณ์ทดสอบ เมื่อเปิด Emulator แล้ว ให้ตรวจหมายเลขอุปกรณ์จาก ADB และแทน `emulator-5560` ด้วยหมายเลขของ Pixel 7 หากต่างจากตัวอย่าง

```powershell
$adb = 'D:\Android\Sdk\platform-tools\adb.exe'
& $adb devices -l
& $adb -s emulator-5560 emu avd name
& $adb -s emulator-5560 install -r .\bin\hostnow-android.apk
& $adb -s emulator-5560 shell am start -n app.hostnow.android/.HostActivity
```

#### ผลตรวจ Android Pilot 0.2.0

ตรวจระหว่างพัฒนาและทวนการเปิดโฮสต์ทั้งสองโหมดบน APK 0.2.0 เมื่อ 30 พฤศจิกายน 2026 โดยใช้ Pixel 7 จำลองที่รัน Android 15 (API 35, `x86_64`)

| ขอบเขต | ผลที่ตรวจยืนยัน |
| --- | --- |
| LAN Direct | Chrome บน Windows เข้าร่วมผ่านพอร์ตที่ ADB ส่งต่อไปยัง Guest Server ส่งคำตอบ และเห็นรายการในแดชบอร์ดบน Pixel 7 |
| Cloudflare Tunnel | ปิด Wi-Fi ของ Emulator แล้วเปิดโฮสต์ผ่านข้อมูลมือถือจำลอง Chrome บน Windows ใช้ A record จาก Cloudflare DNS เพื่อเปิดลิงก์ HTTPS ตามชื่อโดเมนและส่งคำตอบ Pixel 7 แสดง QR นับผู้เข้าร่วม แชร์ลิงก์ผ่านเมนู Android และปิด Tunnel เมื่อกด Stop |
| SubApp | นำเข้า `.hnapp` ผ่านตัวเลือกไฟล์ ตรวจสิทธิ์ก่อนติดตั้ง แก้ manifest หลังติดตั้ง และคัดลอกพรอมป์กับ `manifest.json` จากคู่มือ |
| ควบคุมรอบและข้อมูล | เปิด Guest Preview และโหมดจอใหญ่ หมุน QR ตรวจว่า Freeze ปฏิเสธคำตอบใหม่ ยกเลิก Freeze และส่งออก CSV/JSON ตรวจว่า Guest Server ยังตอบคำขอเมื่อสลับไปหน้าแรกของ Android |
| หน้าจอ | ตรวจขั้นตอนหลักในแนวตั้งและตรวจปุ่มเลือกโหมด ปุ่มเปิดโฮสต์ และปุ่มคัดลอกในคู่มือในแนวนอน ปุ่มย้อนกลับปิดหน้าต่างในแอปได้ |
| Windows x64 | ตรวจชุดทดสอบ Go Core และแดชบอร์ดบน Windows รวมตัวเลือก Cloudflare คู่มือ SubApp ตั้งค่าไซต์ เปิด QR ผ่าน LAN และ Stop ใช้ชุดทดลอง Windows รุ่นเดิมได้ตามคู่มือ |

การเชื่อมต่อ LAN ผ่าน Wi-Fi จริงและการใช้ Cloudflare บนเครือข่าย 4G/5G ของโทรศัพท์จริงยังรอทดสอบ การตรวจ `arm64-v8a` ครอบคลุมการบิลด์และแพ็กไลบรารี การทดสอบเปิดแอปครั้งนี้ใช้ `x86_64` บน Emulator

## 3. สถาปัตยกรรมระบบ (System Architecture)

ระบบ HostNow ประกอบด้วย 6 โมดูลหลักที่ทำงานร่วมกันภายในดีไวซ์โฮสต์:

### 3.1 Embedded Web Server & Security Gateway
- เสิร์ฟไฟล์เว็บแบบ **Read-Only** หลังตรวจ Guest Session ระบบจำกัดการเปิดไฟล์ไว้ใน `public/` ของไซต์นั้น
- Phase 1 ใช้ Gzip สำหรับไฟล์ที่บีบอัดได้เมื่อเบราว์เซอร์ยอมรับ และส่ง `Vary: Accept-Encoding` สำหรับไฟล์กลุ่มนี้ ไฟล์ที่ต้องตรวจ Session ใช้ `Cache-Control: private, no-cache` ส่วน `/join` และ Session API ใช้ `no-store` ข้อกำหนดด้านการบีบอัดของรุ่นเป้าหมายรวม Brotli
- แนบ **Security Headers** อัตโนมัติทุก Response:
  - `Content-Security-Policy (CSP)` ใช้ `default-src 'self'; style-src 'self' 'unsafe-inline'; frame-ancestors 'self' http://127.0.0.1:*` เพื่อรองรับ Guest Preview และ Projector Mode ใน Local Control UI
  - `X-Content-Type-Options: nosniff`
  - `Referrer-Policy: no-referrer`

### 3.2 Pluggable Tunnel Engine (ทะลุ CGNAT ของค่ายมือถือ)
เลือกโหมดเชื่อมต่อก่อนเปิดโฮสต์

1. **Cloudflare Quick Tunnel (`trycloudflare.com`)** — ค่าเริ่มต้นของคำสั่ง `start` ใน CLI
   - บน Windows Go Core เรียก `cloudflared` จาก `PATH` บน Android Pilot เรียก `cloudflared` ที่รวมอยู่ใน APK และใช้ HTTP/2 เชื่อมกับ Cloudflare ทั้งสองแพลตฟอร์มส่งต่อคำขอไปที่ Guest Web Server บน `127.0.0.1` Cloudflare ออกชื่อโดเมนชั่วคราวใต้ `trycloudflare.com` เมื่อเริ่มแต่ละรอบ การหมุน QR เปลี่ยน Room Token และใช้ชื่อโดเมนเดิม [คู่มือ Cloudflare Quick Tunnels](https://developers.cloudflare.com/tunnel/get-started/quick-tunnels/)
   - HostNow ให้เวลาเริ่ม Tunnel 60 วินาที และแสดง QR เมื่อคำขอ HTTPS ผ่านชื่อโดเมนถึง Guest Web Server ระบบลอง DNS ของเครื่องก่อน Android ลองเชื่อมผ่าน IPv4 แล้วจึงลองการเชื่อมต่อที่รองรับทั้ง IPv4 และ IPv6 หากยังเชื่อมต่อไม่ได้ ระบบใช้ Cloudflare DNS over HTTPS เป็นทางสำรองสำหรับการตรวจความพร้อม บน Windows จะใช้ทางสำรองเมื่อเกิดข้อผิดพลาด DNS การตรวจใบรับรองและ Join Link ใช้ชื่อโดเมนของ Tunnel [Cloudflare DNS over HTTPS](https://developers.cloudflare.com/1.1.1.1/encryption/dns-over-https/make-api-requests/)
   - หาก DNS ทั้งสองทางค้นหาชื่อแรกไม่ได้ต่อเนื่อง HostNow ขอชื่อใหม่จาก Cloudflare อีกหนึ่งครั้งภายในเวลาเริ่ม Tunnel 60 วินาที ถ้ายังค้นหาไม่สำเร็จ แดชบอร์ดแจ้งปัญหา DNS หาก `cloudflared` หยุดหลังเปิดรอบ ให้ดู [การกู้ Cloudflare Tunnel](#การกู้-cloudflare-tunnel)
   - ข้อจำกัดที่รับทราบ: สูงสุด 200 concurrent in-flight requests พร้อมกัน และผู้ให้บริการไม่รับประกัน Uptime SLA (เป้าหมายทดสอบเบื้องต้นคือเกมปาร์ตี้ ~150 คนพร้อมกันและแบบสอบถามงานอีเวนต์ ทั้งนี้จำนวนผู้เล่นจริงขึ้นกับลักษณะทราฟฟิก HTTP/WebSocket ของแต่ละแอป)
2. **LAN Direct** — ค่าเริ่มต้นของแดชบอร์ด
   - แสดง QR ของ Local IP เช่น `http://192.168.x.x:<port>` สำหรับผู้เข้าร่วมบนเครือข่ายเดียวกัน โหมดนี้ใช้ HTTP และเชื่อมต่อ Guest Web Server โดยตรง `--lan-ip` รับเฉพาะ IPv4 ที่ใช้งานบนเครื่องหรือ `127.0.0.1` เมื่อมีเพียง loopback ลิงก์และพอร์ตจะใช้ได้ในเครื่องเท่านั้น
3. **Tailscale Funnel / Custom Named Tunnel (แผนตัวเลือกเสริม)**
   - รองรับการใส่ Token/Config เผื่ออนาคตต้องการโดเมนคงที่หรือจัดอีเวนต์สเกลใหญ่เกิน 200 concurrent requests

### 3.3 Session, Trust Boundary & Access Control Manager
- **Strict Trust Boundary (แยกเส้นทาง Host และ Guest ขาดจากกัน):**
  - Request ที่เข้ามาจาก **Public Tunnel (Cloudflare / Tailscale)** หรือ **LAN Direct** จะได้รับสิทธิ์สูงสุดแค่ `GUEST` เท่านั้น **ห้าม** ยกระดับเป็น `HOST` หรือ `GM` เด็ดขาด
  - แยกสิทธิ์ฝั่งเครื่องโฮสต์ออกเป็น **2 ระดับอย่างชัดเจน** (Privilege Separation):
    1. **`System Control Token`** — สร้างใหม่เมื่อเริ่มแดชบอร์ดและส่งให้หน้า Admin บน `127.0.0.1` ซึ่งใช้พอร์ตแยกจาก Guest Web Server ใน Android Pilot การโหลดหน้าแดชบอร์ดต้องใช้ `X-HostNow-App-Key` ที่ส่งจากแอป คำขอ Admin API รวมถึงภาพ QR ใช้ `X-HostNow-System-Token` Token นี้สงวนให้ UI ควบคุมของ HostNow และเก็บแยกจาก JavaScript ของ SubApp คำสั่งควบคุมในรุ่น Flutter ใช้ช่องทาง Flutter ↔ Go Core ตามแบบเป้าหมาย
    2. **`Site-Scoped App Admin / GM Capability` (Phase 3)** — สำหรับหน้าควบคุมของ SubApp (เช่น หน้าแอดมินเรียกคิว, หน้าคัดกรอง Q&A, หรือหน้า Game Master) ที่เปิดบน `127.0.0.1` พอร์ตแยก จะได้รับสิทธิ์เฉพาะคำสั่งและ Collection ที่ประกาศไว้ใน `manifest.json` (`realtime.admin` หรือ alias เดิม `realtime.gm` พร้อม `admin_can_read`/`admin_can_write` หรือ `gm_can_read`/`gm_can_write`) และเจ้าของเครื่องกดยินยอมแล้ว สิทธิ์หมดอายุเมื่อกด Stop Host การส่งออกและคำสั่งระดับระบบสงวนให้ UI ควบคุมของ HostNow
- **Room Token & Rotate QR:** สร้าง **Room Token** (256-bit cryptographically secure random) ใหม่ทุกครั้งที่กด Start Host และรองรับปุ่ม **Rotate Room Token (รีเฟรช QR ใหม่)** โดยไม่เตะผู้เข้าร่วมที่อยู่ในห้องแล้วออก
- **Session Cookie และ CSRF สำหรับ HTTP และ WebSocket** — ใช้กับ HTTPS และ LAN HTTP โดย LINE และ Safari เป็นเบราว์เซอร์เป้าหมาย
  - เมื่อสแกน QR (`/join?t=<room_token>`) ระบบจะตรวจ Join Rate Limit ต่อ IP แล้วออก Cookie คู่กัน:
    - `Set-Cookie: hn_session=<token>; HttpOnly; SameSite=Lax; Path=/` (แนบ `Secure` อัตโนมัติเมื่อวิ่งผ่าน HTTPS/Tunnel และละไว้เมื่อเป็น LAN HTTP)
    - `Set-Cookie: hn_csrf=<csrf_token>; SameSite=Lax; Path=/` (JavaScript อ่านได้ และใช้ `Secure` เมื่อเป็น HTTPS) ค่าเดียวกันอ่านได้ผ่าน `GET /_hostnow/api/session` หลังตรวจ Session
  - **Guest Session (Phase 1)** — ตรวจ `hn_session` ก่อนเสิร์ฟไฟล์เว็บและ Session API หากเบราว์เซอร์เข้าผ่าน Room Token ที่ยังใช้ได้และมี Session ของรอบปัจจุบันอยู่แล้ว ระบบใช้ Session เดิม
  - **HTTP Write (`POST/PUT/DELETE`)** — Store API ตรวจ `hn_session` และ Header `X-HostNow-CSRF` ให้ตรงกับ Session ก่อนตรวจสิทธิ์ Collection และคีย์สำหรับการส่งซ้ำ
  - **WebSocket Handshake (Phase 3)** — `/_hostnow/ws` ตรวจ `hn_session` ร่วมกับ **`Origin` Header Allowlist** ตามข้อจำกัดของ WebSocket API ในเบราว์เซอร์
- **Session Slot Protection** — จำกัดจำนวนผู้เข้าร่วมตาม `max_sessions` Phase 1 จำกัด Join เริ่มต้นที่ 30 ครั้งต่อ IP ต่อนาที และเก็บประวัติจำกัดอัตราได้สูงสุด 4,096 IP ต่อรอบ LAN ใช้ IP ของการเชื่อมต่อโดยตรง ส่วน Tunnel รับข้อมูล IP และ HTTPS ที่ส่งต่อมาจาก loopback สำหรับชื่อโดเมนของรอบปัจจุบัน Session ที่ไม่มีการใช้งานจะหมดอายุเมื่อครบ 30 นาที และโฮสต์ยกเลิก Session รายคนผ่านแดชบอร์ดได้

### 3.4 Sandboxed Data Store Engine (SQLite, Phase 2)

ทะเบียนไซต์อยู่ใน `system/hostnow.db` ส่วน Store API ใช้ `data/store.db` ของแต่ละไซต์ การอัปเดตแพ็กเกจเว็บจะเก็บฐานข้อมูลของไซต์ไว้

- บังคับแยกฐานข้อมูลเป็นไฟล์ SQLite (`store.db`) 1 ไฟล์ต่อ 1 ไซต์ เก็บไว้ใน **App Private Storage** ของ HostNow
- HostNow กำหนดตำแหน่งไฟล์ฐานข้อมูลจากไซต์ที่ติดตั้ง และรับข้อมูลจากผู้เข้าร่วมผ่าน Store API
- ใช้ **Parameterized Queries** สำหรับค่าที่มาจากคำขอ
- **Storage Quota (`50 MiB` สำหรับ `store.db` + งบพื้นที่ WAL แยกต่างหาก) & Concurrency Guard:**
  - **Main DB Hard Cap (`50 MiB`)** — ฐานใหม่ใช้หน้า SQLite ขนาด `4096` ไบต์และเพดานสูงสุด `12800` หน้า ค่า `max_db_size_mb` ปรับลดเพดานได้ ฐานเดิมที่ใช้ขนาดหน้าอื่นคำนวณจำนวนหน้าจากเพดานไบต์เดิม
  - **WAL Soft Budget (`16 MiB`) & Checkpoint Policy:** เนื่องจากในโหมด `WAL` ไฟล์ `store.db-wal` สามารถโตแยกจาก `store.db` ได้ระหว่างที่มี Reader ค้างอยู่ ระบบจึงแยกกำหนดงบ WAL ไว้ที่ `16 MiB` ด้วย **`PRAGMA journal_size_limit = 16777216`** ร่วมกับการทำ Passive/Truncate Checkpoint เป็นระยะ และจำกัดอายุของ Read/Export Transaction (เช่น อ่านเป็น Chunk ไม่ถือ Read Snapshot ค้างนาน); หากขนาด `-wal` เกินงบก่อนเริ่มเขียนให้พยายาม Checkpoint ก่อน หากยังติด Reader ค้างอยู่ให้ตอบกลับ **`503 Service Unavailable`** พร้อม `Retry-After`
  - **Concurrency Guard:** จัดการการเขียนพร้อมกันด้วย **`PRAGMA journal_mode=WAL`**, **`PRAGMA busy_timeout=5000`**, และ **Single Writer Connection (`SetMaxOpenConns(1)` สำหรับ Writer Pool ใน Go) + `BEGIN IMMEDIATE`** เพื่อป้องกัน `SQLITE_BUSY` จากการอัปเกรด Deferred Lock
  - **พฤติกรรมเมื่อคิวเต็มหรือดิสก์เต็ม:** หากเกิด `SQLITE_BUSY` เกินเวลา Timeout หรือ WAL Checkpoint ติด Reader ให้ตอบกลับ **`503 Service Unavailable`** (พร้อม `Retry-After`) และหากเกินเพดาน `50 MiB` ของ `store.db` หรือดิสก์เครื่องเต็ม (`SQLITE_FULL` / `ENOSPC`) ให้ตอบกลับ **`507 Insufficient Storage`**
- **Atomic Quota & Idempotency (ป้องกันส่งซ้ำและรองรับ Retry แม้ห้อง Frozen หรือเต็มแล้ว):**
  - ทุกคำสั่ง Write ที่ส่งผ่าน SDK จะแนบ **`X-HostNow-Idempotency-Key`** (UUID คงที่ต่อการส่ง) โดยระบบผูกคีย์กับชุดค่า **`(run_id, session_id, collection, idempotency_key)`** และเก็บ SHA-256 ของชนิดคำสั่ง, Record ID, Session ปลายทางของ GM (ถ้าระบุ) และ JSON ที่จัดรูปแบบแล้ว
  - **ลำดับการตรวจ Idempotent Replay (Read-Only Lookup ก่อน Freeze/Storage Cap):** หลังจากตรวจ Auth และ Scope Permission ผ่านแล้ว ระบบจะค้นหาคีย์เดิมแบบ Read-Only ใน `store.db` ก่อนตรวจสถานะ Freeze หรือเพดานพื้นที่:
    - หากพบคีย์เดิมและ `request_hash` **ตรงกัน**: คืน **`200 OK` พร้อม `record_id` เดิม** ทันทีโดยไม่เขียนเพิ่ม (แม้ห้องจะถูก Freeze หรือพื้นที่เต็มไปแล้วก็ตาม)
    - หากพบคีย์เดิมแต่ `request_hash` **ต่างกัน**: ตอบกลับ **`409 Conflict`** (ป้องกันการนำคีย์เดิมไปใช้กับข้อมูลคนละชุด)
    - หากไม่พบคีย์เดิม: ตรวจ Freeze (`423 Locked`) → ตรวจพื้นที่/WAL Budget → เข้า **Single Atomic Transaction (`BEGIN IMMEDIATE ... COMMIT`)** เพื่อตรวจคีย์ซ้ำอีกรอบ (กัน Race Condition), ตรวจโควต้า `max_writes_per_session` ใน DB, บันทึกข้อมูล + บันทึกคีย์และ `request_hash` พร้อมกัน

#### Store API

| เส้นทาง | คำสั่ง | ข้อมูล |
| --- | --- | --- |
| `/_hostnow/api/store/{collection}` | `GET`, `POST` | อ่านรายการ หรือเพิ่ม JSON object |
| `/_hostnow/api/store/{collection}/{record_id}` | `GET`, `PUT`, `DELETE` | อ่านหนึ่งรายการ แทนที่ข้อมูลทั้ง object หรือลบ |
| `/api/admin/data/{site}/{collection}/export` | `GET` | ส่งออกผ่านแดชบอร์ด localhost เลือก `format` เป็น `csv` หรือ `json` และ `run` เป็น `latest` หรือ `all` |

- Guest API ใช้ Cookie ของห้อง การเขียนส่ง `X-HostNow-CSRF` และ `X-HostNow-Idempotency-Key` แบบ UUID ใช้ UUID เดิมเมื่อส่งคำขอเดิมอีกครั้ง
- `GET` แบบรายการแบ่งหน้าด้วย `limit` (1–50) และ `cursor` จาก `next_cursor` ขอบเขตการอ่านเป็นไปตาม [ตารางสิทธิ์ §5](#ตารางสิทธิ์มาตรฐาน-authoritative-permission-matrix)
- Collection สามารถกำหนด `schema` เป็น JSON Schema เพื่อบังคับรูปร่างของ JSON object การอ้างอิงอยู่ภายใน Schema ของ Collection เจ้าของเครื่องใช้แดชบอร์ดจัดการข้อมูลตามสิทธิ์ System และเลือกช่วงรอบก่อนล้างข้อมูล
- `max_payload_kb` มีค่าเริ่มต้นและเพดาน `64 KiB` ส่วน `rate_limit_per_sec` เริ่มที่ `10` และปรับได้ถึง `50` คำขอต่อวินาที นับทั้งการอ่านและเขียน ฝั่ง Guest จำกัดทั้งต่อ Session และต่อ IP ฝั่ง GM จำกัดต่อ Session [ค่าที่ใช้ใน Go Core](core/internal/manifest/manifest.go)

| รหัสตอบกลับ | ความหมาย |
| --- | --- |
| `201` | สร้างรายการสำเร็จ |
| `200` | อ่าน แทนที่ หรือลบสำเร็จ หรือส่งคำขอเดิมซ้ำและได้ `record_id` เดิม |
| `400`, `413`, `415` | คำขอไม่ถูกต้อง เกินขนาด หรือ Content-Type ไม่รองรับ |
| `403`, `404` | เซสชันหรือสิทธิ์ไม่พอ หรือไม่พบข้อมูลตามขอบเขตที่อ่านได้ |
| `409`, `423` | ใช้ UUID เดิมกับคำขอที่ต่างกัน หรือโฮสต์พักการเขียนใหม่ |
| `429` | เกินอัตราคำขอหรือโควต้าเขียนต่อ Session ระบบให้ `Retry-After` เมื่อเกินอัตราคำขอ |
| `503`, `507` | ฐานข้อมูลติดคิวพร้อม `Retry-After` หรือพื้นที่จัดเก็บเต็ม |

### 3.5 Real-Time WebSocket Hub (Phase 3)

#### ทดลอง Live Room

1. เลือก **Add SubApp** แล้วนำเข้า [live-presence.zip](examples/live-presence.zip) ในหน้า Host บน Windows หรือ Android ตรวจว่าแสดง **WebSocket presence** แล้วกดยืนยัน
2. เปิด **Live Room** ผ่าน LAN หรือ Cloudflare ให้ผู้เข้าร่วมคนละเครื่องหรือคนละโปรไฟล์เบราว์เซอร์เปิด Join Link หน้าห้องแสดง **Online now** และเลือก English หรือไทยได้
3. ปิดแท็บของผู้เข้าร่วม หรือนำผู้เข้าร่วมออกจากรายการ **Guests** ตัวเลขบนหน้าห้องอัปเดตผ่าน WebSocket และแดชบอร์ดอัปเดตรอบละประมาณ 2 วินาที หลายแท็บในเซสชันเดียวกันนับหนึ่งคน

ให้เพิ่ม `"realtime": {"enabled": true}` ใน `manifest.json` เพื่อเปิด `/_hostnow/ws` หลังผู้เข้าร่วมเข้าจาก QR ให้เปิด WebSocket ด้วย origin เดียวกับหน้าเว็บ ใช้ `ws:` สำหรับ LAN และ `wss:` สำหรับ HTTPS ระบบตรวจคุกกี้ `hn_session` และ Origin ของคำขอให้ตรงกับที่อยู่ที่เปิดรอบ

เฟรม `{"type":"presence","count":2}` ส่งเมื่อเชื่อมต่อและเมื่อยอดเปลี่ยน Presence อยู่ในหน่วยความจำและส่งเฉพาะจำนวน ผู้เข้าร่วมเปิดได้สูงสุด 4 การเชื่อมต่อต่อเซสชัน ระบบใช้ `realtime.max_ws_message_kb` เป็นเพดานขนาดข้อความ ไซต์ที่เปิดเฉพาะ Presence รับเฟรมควบคุม การหมดอายุหรือนำผู้เข้าร่วมออกปิดการเชื่อมต่อด้วย `4001` การกด Stop ส่ง `1001` แล้วรอการตอบรับช่วงสั้น ๆ ก่อนปิด Tunnel [เส้นทางข้อมูล Presence](DFD.md#phase-3)

#### ทดลอง Party Quiz

1. กด **Add SubApp** แล้วนำเข้า [party-quiz.zip](examples/party-quiz.zip) ตรวจสิทธิ์แล้วกด **Approve & Install** หากมี Party Quiz อยู่แล้ว ให้กด Stop ก่อนอัปเดตผ่าน Safe Update
2. เปิดไซต์ **Party Quiz** และให้ผู้เล่นเข้าผ่าน QR เลือก **Game Master** ในหน้า Host ตรวจรายการสิทธิ์ของรอบ แล้วกด **Approve & Open**
3. กรอกคำถาม ตัวเลือกสามข้อและเฉลย กด **Start Round** ผู้เล่นตอบจากหน้า Join Link เจ้าของเห็นจำนวนคำตอบและกด **End Round & Show Results** เพื่อประกาศผลทั้งห้อง

แพ็กเกจที่ต้องการหน้าควบคุมสำหรับผู้จัดงาน (เช่น เกมปาร์ตี้, เรียกคิวหน้างาน, โหวตสด, คัดกรอง Q&A) สามารถวางไฟล์ไว้ในโฟลเดอร์แยก `admin/` (เช่น `admin/index.html`) และประกาศ `realtime.admin.entry` (หรือ alias เดิม `realtime.gm.entry` ใน `public/`) พร้อม `guest_events`, `broadcast_events` และ `session_events` เป็นชื่อเหตุการณ์ที่อนุญาต โดย Guest Server เสิร์ฟเฉพาะ `public/` จึงไม่สามารถโหลดไฟล์ใน `admin/` ได้จากภายนอก เก็บข้อมูลลับของโฮสต์ใน Collection แบบ `host_private` หน้า App Admin / GM เปิดจากพอร์ต localhost แยกของรอบและได้รับคีย์เฉพาะรอบผ่านส่วน Fragment ของ URL โดย SDK ต้องอ่านคีย์แล้วล้าง Fragment ออกจากแถบที่อยู่ทันที (`history.replaceState`) เพื่อไม่ให้คีย์ค้างในประวัติเบราว์เซอร์หรือแสดงขณะแชร์หน้าจอ [manifest ของเกมตัวอย่าง](examples/party-quiz/manifest.json)

หลังเชื่อมต่อสำเร็จ ผู้เล่นส่ง `{"type":"event","name":"answer_submitted","payload":{...}}` ไปให้ GM ระบบแนบ `session_id` ของผู้ส่งที่ตรวจแล้ว GM ส่งเหตุการณ์ที่อยู่ในรายการ Broadcast ให้ทุกคน หรือส่งเหตุการณ์ในรายการ Session ด้วย `session_id` ของผู้รับ เจ้าของตรวจรายการเหล่านี้ก่อนเปิด GM ระบบจำกัดขนาดและอัตราข้อความตาม manifest ต่อเซสชัน และใช้เฟรม `{"type":"error","code":"rate_limited"}` เมื่ออัตราเกิน

Party Quiz 1.0.1 ใช้คีย์ส่งซ้ำเดิมสำหรับคำตอบดั้งเดิมของ Session ในรอบคำถามเดียวกัน จึงคงคำตอบแรกแม้รีเฟรชหรือเปิดหลายแท็บ เบราว์เซอร์จดจำคำตอบล่าสุดเพื่อแสดงสถานะเมื่อรีเฟรช การเข้าจาก QR ของโดเมนใหม่จะได้ Guest Session ใหม่ [การส่งคำตอบ](examples/party-quiz/public/player.js)

#### การกู้ Cloudflare Tunnel

เมื่อ Cloudflare หยุดหลังเปิดรอบ แดชบอร์ดซ่อน QR และพยายามเชื่อมต่อใหม่ เมื่อพร้อมแล้วจะแสดง QR และชื่อโดเมนใหม่พร้อมข้อความแจ้งให้แชร์อีกครั้ง เซสชันของโดเมนเดิมสิ้นสุด ผู้เล่นสแกนเข้าใหม่ได้โดยใช้ `run_id` และข้อมูลของรอบเดิม หน้า GM และหน้าเล่นจากเครื่องโฮสต์ยังทำงานระหว่างเชื่อม Tunnel ใหม่

#### ผลทดสอบรุ่น 0.5.1

- **Windows x64 ผ่าน LAN** ทดสอบ Safe Update จาก Party Quiz 1.0.0 โดยเก็บ Record ID เดิมไว้ ทดสอบคำตอบหลังรีเฟรชและหลายแท็บ ทั้งกรณีเบราว์เซอร์จำสถานะได้และกรณีปิดพื้นที่จัดเก็บในเบราว์เซอร์ เซสชันอื่นและคำถามรอบถัดไปยังตอบได้ ผลประกาศและ JSON ที่ส่งออกตรงกับข้อมูลที่บันทึก
- **Go Core และ APK** `go test` และ `go vet` ผ่าน ทดสอบว่าสิทธิ์ GM ในหน้าตรวจการตั้งค่าและหน้าเปิด GM ตรงกับ Store APK รุ่น 0.5.1 บิลด์และตรวจลายเซ็นผ่าน
- **ปัญหาที่พบใน Windows** การทดสอบบน Chrome พบว่า Stop ตอบกลับว่าหมดเวลาทั้งสองรุ่น 0.5.0 และ 0.5.1 หลังคำขอสิ้นสุด สถานะยืนยันว่าห้องปิดแล้ว

#### ผลทดสอบ Phase 3 รุ่น 0.5.0

- **Windows x64** เปิดหน้าคุมเกมจากแดชบอร์ดและเล่นจบรอบกับ Chrome สองโปรไฟล์ผ่าน LAN และ Cloudflare ทดสอบหยุด Tunnel จริงแล้วได้โดเมนกับ QR ใหม่ ผู้เล่นกลับเข้ามาเห็นผลที่บันทึกไว้และ `run_id` คงเดิม
- **Pixel 7 Emulator** ติดตั้ง APK และนำเข้า Party Quiz จากแอป ทดสอบฟอร์มเริ่มเกม รับคำตอบ ส่งข้อความตอบกลับรายคน ประกาศผล และ Stop ผ่าน LAN
- **Cloudflare บน Pixel 7 Emulator** รุ่น 0.5.0 เปิด Tunnel ได้ไม่ครบทั้งการทดลอง Wi-Fi และข้อมูลมือถือจำลอง บางรอบ `cloudflared` สิ้นสุดก่อนสร้างชื่อโดเมน รอบท้ายได้โดเมนแต่การตรวจ HTTPS ผ่านเส้นทาง IPv6 หมดเวลา รุ่น 0.4.0 ได้ Join Link ในรอบเทียบ การตรวจรับ Cloudflare ของ 0.5.0 บน Android จึงยังรอทวนบนเครื่องจริง
- **Go Core และ SDK** ทดสอบขอบเขตสิทธิ์ GM, Freeze, การส่งถึงรายคน จำกัดอัตรารวมหลายแท็บ ปิดข้อความที่เกินขนาด และส่งประกาศถึง 150 เซสชันบน loopback ทดสอบ SDK ส่งซ้ำโดยคง UUID กับข้อมูลเดิมและเปิด WebSocket ใหม่ที่อยู่เดิม ชุดทดสอบ Go กับ `go vet` ผ่าน

#### ผลทดสอบ Presence รุ่น 0.4.0

- **Windows x64** ทดสอบ Chrome สองโปรไฟล์ทั้ง LAN และชื่อโดเมน Cloudflare HTTPS ผ่านการเข้าร่วม การออก การนับหลายแท็บในเซสชันเดียว การสลับภาษา และข้อความเมื่อกด Stop
- **Pixel 7 จำลอง** ติดตั้ง APK และแพ็กเกจ Live Room จากหน้าจอแอป ผ่านการเปิด LAN การแสดงจำนวนสองผู้เข้าร่วมบนแดชบอร์ด การอัปเดตเมื่อคนออก และการแจ้งจบรอบเมื่อกด Stop ทดสอบโหมด Cloudflare ซ้ำโดยปิด Wi-Fi ในเครื่องจำลองและใช้ Cloudflare DNS เฉพาะในเบราว์เซอร์ทดสอบ ผู้เข้าร่วมสองโปรไฟล์ผ่านการเข้า ออก และได้รับ `1001` เมื่อกด Stop
- **Go Core** ชุดทดสอบเดิมและชุดทดสอบ WebSocket ผ่าน ตรวจ Origin, คุกกี้เข้าห้อง, การยกเลิกเซสชันและการหมดอายุ พร้อมตรวจโค้ดด้วย `go vet`

#### ข้อจำกัดและปัญหาที่ทราบ (Known Issues — รุ่น 0.5.1)

- **Windows Chrome (`Stop` timeout — แก้ไขและทวนผ่านแล้ว):** แก้ `HostServer.Shutdown` ให้ใช้ grace timeout 1.5 วินาทีแล้วบังคับ `Close()` โดยไม่คืน `context.DeadlineExceeded` เป็น HTTP 500 — ทดสอบสดบน Chrome พร้อม Party Quiz + Game Master + Guest Preview ยืนยัน `POST /api/admin/stop` คืน `200 OK` และกลับสู่ `OFFLINE` โดยไม่หมดเวลา
- **Android Cloudflare Tunnel บนเครื่องจริง (รอทวนบนเครื่องจริง):** บิลด์ [bin/hostnow-android.apk](bin/hostnow-android.apk) ใหม่พร้อมชุดแก้ล่าสุด (`arm64-v8a` + `x86_64` + `cloudflared`, ลายเซ็น v2/v3 ผ่าน) แล้ว รอเสียบ/ติดตั้งบนโทรศัพท์ Android จริงเพื่อทวน Wi-Fi LAN และ 4G/5G Cloudflare Tunnel (ปิดเกณฑ์ Phase 2–3)

#### ขอบเขต Phase 3

- จัดการการเชื่อมต่อ WebSocket สำหรับเกมปาร์ตี้และ Live Event
- รองรับ Event Routing (Client → Host/GM, Host/GM → Broadcast All, Host/GM → Specific Session)
- ระบบ **Presence Tracking** แจ้งจำนวนผู้เชื่อมต่อและสถานะเข้า/ออกแบบ Real-time
- บังคับตรวจ **`Origin` Header** ในขั้นตอน WebSocket Handshake ให้ตรงกับ **Active Origin Allowlist** เท่านั้น (ป้องกัน Cross-Site WebSocket Hijacking — CSWSH):
  - โดเมนของ Public Tunnel ที่กำลังเปิดใช้งาน (เมื่อเปิดโหมด Tunnel)
  - LAN Origin ที่กำลังเปิดใช้งาน เช่น `http://192.168.x.x:<port>` (เฉพาะเมื่อเปิดโหมด LAN Direct)
  - `http://127.0.0.1:<port>` (สำหรับ Local In-App WebView)
- บังคับ **Message Rate Limiting** และ **Max Message Size** ต่อ Session
- **WebSocket Lifecycle & Tunnel Reconnect Policy:**
  - **เมื่อกด Stop Host:** ส่ง Close Code `1001 Going Away` ไปยัง WebSocket Connection ทั้งหมด (ทั้ง Guest และ GM) แล้วรอการตอบรับช่วงสั้น ๆ ก่อนปิด Tunnel
  - **เมื่อ Session หมดอายุ (Idle TTL) หรือถูกยกเลิก:** ปิด WebSocket Connection ของ Session นั้นทันทีด้วย Close Code `4001 Session Expired`
  - **เมื่อ Quick Tunnel หลุดและ Reconnect ได้ URL ใหม่:** เนื่องจาก Cloudflare Quick Tunnel สุ่มโดเมนใหม่ทุกครั้ง URL และ WebSocket เดิมจะไม่สามารถ Reconnect ได้ ระบบจะอัปเดต **Active Origin Allowlist**, แจ้งเตือนบนหน้าจอโฮสต์, และแสดง **QR Code ใหม่** เพื่อให้ผู้เข้าร่วมสแกนเข้าใหม่โดยยังคง `run_id` และข้อมูลใน `store.db` ของรอบเดิมไว้

### 3.6 Host OS Lifecycle & Safe Data Exporter
- **Android Foreground Service (Android Pilot)** — Go Core ทำงานในเซอร์วิสขณะเจ้าของเครื่องสลับแอป การแจ้งเตือนมีทางกลับเข้าแดชบอร์ดและปุ่ม **หยุด HostNow** เมื่อหยุดเซอร์วิส ระบบปิดแดชบอร์ด Guest Web Server และ Tunnel แล้วเก็บข้อมูลไซต์ไว้ในแอป
- **Power Guard (Phase 4A — Android Pilot 0.6.0)** — รองรับปุ่มสลับ **Keep Screen On** (`FLAG_KEEP_SCREEN_ON`) ขณะกำลังโฮสต์และแสดง QR, แสดงระดับแบตเตอรี่สดพร้อมแจ้งเตือนเมื่อแบตเตอรี่ต่ำกว่า `15%` (ขณะไม่ได้ชาร์จ), และตรวจจับการสลับเครือข่าย (`Wi-Fi` / `4G/5G` / `Offline`) พร้อมแจ้งเตือนทันทีเมื่อสลับเป็นเน็ตมือถือระหว่างโหมด LAN หรือเมื่อสัญญาณขาดหาย
- **Safe Data Exporter (Phase 2)** — แปลง Collection ใน `store.db` เป็น **`.csv`** หรือ **`.json`** พร้อม **CSV Formula Injection Sanitizer** (Escape อักขระขึ้นต้น `=`, `+`, `-`, `@`, `\t`, `\r` ทุกเซลล์ก่อนส่งออก เพื่อความปลอดภัยเมื่อเปิดใน Excel)

---

## 4. โครงสร้างโฟลเดอร์บังคับ (Sandboxed Directory Layout)

HostNow ใช้โครงสร้างนี้ภายในโฟลเดอร์ข้อมูลของโปรแกรม โดย `data/store.db` เป็นฐานข้อมูลของไซต์ตาม Phase 2

```text
<HostNow_Private_Root>/
├── system/
│   ├── hostnow.db              # ทะเบียนไซต์ เวอร์ชัน และสถานะติดตั้งหรือกู้คืน
│   └── writer-lock.db          # ล็อกโปรเซสที่จัดการไซต์ในโฟลเดอร์ข้อมูลนี้
├── staging/                    # พื้นที่กักกันชั่วคราวสำหรับตรวจไฟล์ก่อนติดตั้ง (ลบอัตโนมัติหลังเสร็จ)
├── backups/                    # พื้นที่สำรอง public/ และ manifest.json ชั่วคราวระหว่าง Safe Update (แยกจาก staging/ เพื่อรองรับ Rollback)
└── apps/                       # เก็บไซต์ได้หลายไซต์ (Multi-Site Library) แยก Sandbox ขาดจากกัน
    └── <site_id>/
        ├── manifest.json       # ประกาศชื่อไซต์, สิทธิ์ Storage Scopes, โควต้า, และกติกา
        ├── public/             # [บังคับ] ไฟล์เว็บสำหรับคนทั่วไป (Guest) — Read-Only สำหรับ Guest Web Server
        ├── admin/              # [ไม่บังคับ] หน้าควบคุม App Admin / GM — เสิร์ฟเฉพาะพอร์ต localhost แยกเท่านั้น (Guest เข้าไม่ได้ 100%)
        └── data/
            └── store.db        # ฐานข้อมูลของไซต์ใน Phase 2 จำกัดขนาด 50 MiB
```

---

## 4.1 การจัดการหลายไซต์และท่อตรวจสอบความปลอดภัยก่อนติดตั้ง (Multi-Site & Safe Import Pipeline)

### นโยบายการจัดการไซต์ (Site Management Policy)
- **Multi-Site Library:** ผู้ใช้สามารถติดตั้งและเก็บไซต์ไว้ในโปรแกรมได้หลายไซต์พร้อมกัน โดยแต่ละไซต์แยกโฟลเดอร์ `public/` และ `data/store.db` ขาดจากกันอย่างสมบูรณ์
- **Single Active Host** — Phase 1 จำกัดการเปิดโฮสต์ทีละไซต์ต่อโฟลเดอร์ข้อมูล พร้อมจัดคิว Start, Stop, ติดตั้ง อัปเดต และลบ ผู้ใช้ต้องหยุดไซต์ก่อนอัปเดตหรือลบไซต์นั้น
- **Safe Update & Manifest Diff Guard** — เมื่ออัปเดต ระบบสำรองและสลับ `public/` กับ `manifest.json` โดยเก็บ `data/store.db` เดิมไว้ Admin API ให้เจ้าของเครื่องยืนยันคำเตือนเมื่อขยายสิทธิ์อ่าน รวมถึงกรณีนำชื่อชุดข้อมูลที่เคยเก็บถาวรกลับมาใช้อีกครั้ง
  - **Scope Widening Guard:** หากเวอร์ชันใหม่ขยายสิทธิ์การอ่านของ Collection ที่มีข้อมูลเดิมอยู่ (เช่น เปลี่ยนจาก `append_only` หรือ `host_private` ไปเป็น `room_shared` หรือ `host_only`) ต้องแสดงคำเตือนระดับสูงใน Permission Consent UI ให้เจ้าของเครื่องเลือกระหว่าง **(1) ล้างข้อมูล Collection นั้นก่อนอัปเดต**, **(2) ยืนยันเปิดสิทธิ์ข้อมูลเดิมโดยรับทราบความเสี่ยง**, หรือ **(3) ยกเลิกการอัปเดต**
  - **Quota Reduction Guard:** หากลด `max_db_size_mb` ต่ำกว่าขนาด `store.db` ปัจจุบัน ให้แจ้งเตือนและบล็อกการเขียนใหม่ (`507`) จนกว่าจะ Export/Clear Data หรือปรับโควต้า
  - **Removed Collection Preservation** — หากเวอร์ชันใหม่ตัดชื่อ Collection เดิมออก เจ้าของเครื่องยังอ่านชุดข้อมูลที่เก็บถาวรจากแดชบอร์ดได้ และส่งออกได้ตามนโยบาย `exportable` ที่บันทึกไว้กับข้อมูล

### ช่องทางการนำเข้าและเงื่อนไขการสร้าง SubApp (3 ระดับ)

การสร้าง SubApp **ไม่จำเป็นต้องมีหน้า Admin / GM เสมอไป** สามารถเลือกออกแบบได้ 3 ระดับตามลักษณะงาน:
1. **Static Public App** (เช่น แคตตาล็อกบูธ, หน้าข้อมูลงาน): มีเฉพาะ `public/` (และ `manifest.json` แบบ `collections: {}`)
2. **Survey / Event Form App** (เช่น แบบสอบถาม, ลงทะเบียน): มี `public/` + ประกาศ `collections` ใน `manifest.json` เจ้าของเครื่องดูและ Export ข้อมูลจากแดชบอร์ด HostNow ได้โดยตรง ไม่ต้องเขียนหน้า Admin เพิ่ม
3. **Interactive / Controlled App** (เช่น เกมปาร์ตี้, เรียกคิวหน้างาน, โหวตสด, คัดกรอง Q&A): เพิ่มโฟลเดอร์ `admin/` (ไม่บังคับ) สำหรับหน้าควบคุมฝั่งโฮสต์แยกจาก `public/` เพื่อให้คนนอกเข้าไม่ถึงซอร์สโค้ดหน้าแอดมิน และบนหน้าโฮสต์เจ้าของเครื่องเลือกเข้าได้ทั้งปุ่ม **App Admin (`🛠️ แอดมินแอป`)** หรือ **Open as Guest (`🌐 เปิดแบบคนทั่วไป`)**

กด **คู่มือสร้าง SubApp** ที่แถบบนของแดชบอร์ดเพื่อเปิดป๊อปอัปแสดงโครงสร้างแพ็กเกจ (`public/` + `admin/`), ตัวอย่าง `manifest.json`, โควต้า, สิทธิ์, Store API และ WebSocket ใช้ **คัดลอกพรอมป์** แล้วเติมโจทย์แอปเพื่อนำไปใช้กับ AI หรือใช้ **คัดลอก manifest.json** เพื่อเริ่มจากตัวอย่าง สำหรับ Vite ตั้ง `base: './'` และ `build.assetsInlineLimit: 0` เพื่ออ้างไฟล์ในแพ็กเกจ [พาธสัมพัทธ์ใน Vite](https://vite.dev/guide/build.html#relative-base) · [การตั้งค่าไฟล์แนบใน Vite](https://vite.dev/config/build-options.html#build-assetsinlinelimit)

1. **แพ็กเกจ (`.zip` / `.hnapp`)** — ใช้ปุ่ม **เพิ่ม SubApp** บนแดชบอร์ด Phase 1 เลือกไฟล์ ตรวจสรุป แล้วอนุมัติการติดตั้งหรืออัปเดต
2. **โฟลเดอร์สำหรับนักพัฒนา** — ใช้คำสั่ง `hostnow import <folder>` Go Core คัดลอกไฟล์ที่ผ่านการตรวจเข้ามาในโฟลเดอร์ข้อมูลของ HostNow ปุ่ม Re-sync สำหรับนำเข้าซ้ำจากหน้าจออยู่ในแบบออกแบบ
3. **เทมเพลตในตัว (เป้าหมาย)** — เลือกเทมเพลต เช่น แบบสอบถาม โหวตสด หรือเกมตอบคำถาม แล้วกรอกหัวข้อผ่าน UI

### ท่อตรวจสอบความปลอดภัย 6 ด่าน (6-Step Safe Import Pipeline)
ทั้งแดชบอร์ดและ CLI ใช้ขั้นตอนตรวจและเตรียมไฟล์ใน `staging/` ของ Go Core ก่อนติดตั้งใน `apps/<site_id>/` แดชบอร์ดแสดงชื่อชุดข้อมูล ฟิลด์ใน Schema สิทธิ์ผู้เข้าร่วม การส่งออก อายุข้อมูล และโควต้าที่ระบบจะใช้ก่อนอนุมัติ

หลังติดตั้งให้หยุดโฮสต์ เลือกไซต์ แล้วกด **ตั้งค่า SubApp** เพื่อดูสรุปและแก้ `manifest.json` กด **ตรวจสอบการเปลี่ยนแปลง** แล้วตรวจค่าและสิทธิ์ก่อน **บันทึกการตั้งค่า** การเปลี่ยนค่าใช้ Site ID เดิมและกลไกสำรองกับกู้คืนของ Safe Update ระบบตรวจว่าฉบับที่เปิดแก้ตรงกับฉบับที่ติดตั้งและขอยืนยันอีกครั้งหากขยายสิทธิ์อ่านข้อมูลเดิม

1. **Size & Count Guard** — จำกัดขนาด ZIP ที่รับไว้ที่ `110 MiB` ขนาดข้อมูลหลังแตกหรือคัดลอกที่ `100 MiB` และจำนวนไฟล์ที่นำเข้าที่ `1,000` ไฟล์ จำกัดอีกชั้นที่ `4,000` รายการรวมโฟลเดอร์ [ค่าที่ใช้ใน Importer](core/internal/importer/pipeline.go)
2. **Path Sanitizer** — จำกัดการเปิดและเขียนไฟล์ไว้ในโฟลเดอร์ต้นทางหรือปลายทางที่กำหนด ตรวจพาธแบบเต็ม `..` ลิงก์ และชื่อที่ชี้ไปยังตำแหน่งเดียวกันบน Windows ก่อนคัดลอกหรือแตกไฟล์
3. **Strict Extension Allowlist:** อนุญาตเฉพาะไฟล์เว็บมาตรฐาน (`.html`, `.css`, `.js`, `.json`, `.svg`, `.png`, `.jpg`, `.webp`, `.woff2`, `.mp3`, `.mp4`, `.wasm` ฯลฯ) และบล็อกไฟล์ปฏิบัติการฝั่ง OS (`.exe`, `.sh`, `.bat`, `.apk`, `.dll`, `.so`, `.php`)
4. **Structure & Manifest Guard** — รองรับ `public/index.html` หรือ `index.html` ที่ราก รวมถึงแพ็กเกจที่มีโฟลเดอร์ครอบหนึ่งชั้น ระบบสร้างค่าเริ่มต้นแบบ Static Read-Only เมื่อแพ็กเกจไม่มี `manifest.json` และตรวจค่าโควต้าที่ระบุใน manifest
5. **Permission Consent** — แดชบอร์ดแสดงชื่อไซต์ เวอร์ชัน จำนวนไฟล์ ขนาด โควต้า ขอบเขตสิทธิ์ของชุดข้อมูล สถานะเปิด WebSocket Presence และคำเตือนเมื่อขยายสิทธิ์ รายการนำเข้าและแก้การตั้งค่ารออนุมัติได้นาน 10 นาที สูงสุด 4 รายการรวมทุกแท็บ หากไซต์เปลี่ยนหลังจัดทำรายการให้เปิดตรวจใหม่ ส่วน CLI แสดงสรุป manifest ก่อนขอคำยืนยัน
6. **Install & Registration** — บันทึกสถานะ `installing` หรือ `updating` พร้อมตำแหน่งสำรองลงใน `hostnow.db` ก่อนย้ายหรือสลับไฟล์ เมื่อติดตั้งเสร็จทะเบียนจะเป็น `ready` การยกเลิกก่อนยืนยันจะล้างไฟล์ที่เตรียมไว้ หากการอัปเดตถูกขัดจังหวะ ระบบพยายาม Rollback เมื่อเริ่มโปรเซสครั้งถัดไป

### การกู้คืนสถานะเมื่อเปิดแอป (Startup Reconciliation — รักษา `store.db` เป็นค่าเริ่มต้น)
คำสั่ง `ui`, `import` และ `start` ขอสิทธิ์เขียนเพียงโปรเซสเดียวต่อโฟลเดอร์ข้อมูลก่อนกู้คืนและถือสิทธิ์ไว้จนปิดโปรเซส คำสั่ง `list` เปิดทะเบียนแบบอ่านอย่างเดียวได้ขณะโปรแกรมทำงาน

1. **ล้างไฟล์ชั่วคราว** — ล้าง `staging/` จากรอบก่อนเมื่อเริ่มโปรเซสที่ได้สิทธิ์เขียน หลังพยายามกู้คืนจะล้างเฉพาะชุดสำรองการอัปเดตที่ทะเบียนเลิกอ้างถึงแล้ว
2. **กู้คืนรายการค้าง** — การติดตั้งที่ค้างและมีไฟล์จะถูกเก็บไว้เป็น `needs_recovery` รายการที่ไม่มีไฟล์จะถูกล้าง เมื่ออัปเดตค้าง ระบบทำสำเนาของชุดสำรองเพื่อคืน `public/` และ `manifest.json` กลับเป็น `ready` โดยเก็บ `data/store.db` ไว้ หากคืนไม่สำเร็จ ระบบแสดง `needs_recovery` เก็บชุดสำรองเดิม และลองกู้ซ้ำเมื่อเปิดโปรแกรมครั้งถัดไป
3. **ตรวจโฟลเดอร์ที่ไม่มีทะเบียน** — โฟลเดอร์ไซต์ที่มีไฟล์จะถูกลงทะเบียนเป็น `needs_recovery` โฟลเดอร์ที่ยืนยันได้ว่าไม่มีไฟล์จะถูกล้าง เจ้าของเครื่องสามารถกด **Manage Data** บนไซต์สถานะ `needs_recovery` ที่มี `data/store.db` เพื่อตรวจและส่งออกข้อมูล CSV/JSON ก่อนลบได้ทันที

---

## 5. ระบบสิทธิ์การเข้าถึงข้อมูลแบบไดนามิก (Dynamic Scope-Based Storage, Phase 2)

แทนการบังคับผูกทุกการเขียนกับ `player_id` ตัวแอปสามารถประกาศ Collection และเลือก **Access Scope** ได้เอง 5 รูปแบบใน `manifest.json`:
- **`host_only`** *(Host-Write / Public-Read)*: ข้อมูลที่โฮสต์/GM เขียนและให้ผู้เข้าร่วมทุกคนอ่านได้ (เช่น คะแนนเกมปาร์ตี้, ประกาศหน้างาน, ตารางเวลา)
- **`host_private`**: ข้อมูลลับเฉพาะฝั่งโฮสต์/GM ที่ผู้เข้าร่วมห้ามอ่าน (เช่น เฉลยเกมตอบคำถาม, คำใบ้ลับของ GM)
- **`room_shared`**: กระดานข้อมูลที่ผู้เข้าร่วมอ่านและเขียนร่วมกันในห้อง (เช่น กระดานวาดรูป, แชตในวง, คำใบ้รวม)
- **`session_scoped`**: ข้อมูลส่วนตัวที่ผูกกับ `session_id` ของผู้เข้าร่วมแต่ละคน (เช่น ไพ่ในมือผู้เล่น, บัตรคิวส่วนตัว)
- **`append_only`**: เพิ่มข้อมูลขาเดียว (Insert Only) ผู้เข้าร่วมอ่าน/แก้/ลบของคนอื่นไม่ได้ (เช่น แบบสอบถามหน้างาน, โหวตลับ, กล่องคำถาม Q&A)

### ตารางสิทธิ์มาตรฐาน (Authoritative Permission Matrix)

สิทธิ์ในแถว GM ใช้เมื่อเจ้าของอนุมัติเปิดหน้าคุมเกมของรอบนั้นแล้ว ช่องอ่านต้องเปิด `gm_can_read` ส่วนช่องเพิ่ม แก้ไข และลบต้องเปิด `gm_can_write` ตาม Scope ที่อนุญาต แดชบอร์ดและ CLI แสดงสิทธิ์ที่ Go Core คำนวณก่อนอนุมัติ

> **กติกาสถานะ Freeze** เมื่อโฮสต์กด **Freeze** ระบบพักการเขียนใหม่ผ่าน Store API (`Insert / Update / Delete`) การอ่าน การส่งออก การล้างข้อมูลของ System Host UI และการส่งคำขอเดิมซ้ำที่มีใบรับแล้ว ยังใช้ได้ตามสิทธิ์
> **กติกา `exportable`:** `manifest.json` สามารถระบุ `"exportable": true | false` ได้ทุก Collection (ค่าเริ่มต้น: `true` สำหรับ `append_only`, `false` สำหรับ Scope อื่นหากไม่ได้ระบุ) โดย **Safe Data Exporter** จะตรวจสอบฟิลด์นี้จาก `manifest.json` ก่อนส่งออกทุกครั้ง และอนุญาตเฉพาะ **System Host UI** เท่านั้น

| Scope | บทบาท (Role) | Read | Insert | Update | Delete | Export (CSV/JSON) | เมื่ออยู่ในสถานะ Frozen |
| :--- | :--- | :---: | :---: | :---: | :---: | :---: | :--- |
| **`host_only`** | **Guest** | ได้ (ทั้งหมด) | ไม่ได้ | ไม่ได้ | ไม่ได้ | ไม่ได้ | Read ได้เท่านั้น |
| *(Host-Write / Public-Read)* | **GM WebView** *(Scoped)* | ได้ตามสิทธิ์ | ได้ตามสิทธิ์ | ได้ตามสิทธิ์ | ได้ตามสิทธิ์ | ไม่ได้ | บล็อก Write ใหม่, Read ได้ตามสิทธิ์ |
| | **System Host UI** | ได้ | ได้ | ได้ | ได้ | ได้ *(เมื่อ `exportable: true`)* | Read / Export / Clear ได้ |
| **`host_private`** | **Guest** | **ไม่ได้** | ไม่ได้ | ไม่ได้ | ไม่ได้ | ไม่ได้ | ไม่ได้ทั้งหมด |
| *(Host Secret)* | **GM WebView** *(Scoped)* | ได้ตามสิทธิ์ | ได้ตามสิทธิ์ | ได้ตามสิทธิ์ | ได้ตามสิทธิ์ | ไม่ได้ | บล็อก Write ใหม่, Read ได้ตามสิทธิ์ |
| | **System Host UI** | ได้ | ได้ | ได้ | ได้ | ได้ *(เมื่อ `exportable: true`)* | Read / Export / Clear ได้ |
| **`room_shared`** | **Guest** | ได้ (รอบปัจจุบัน) | ได้ | เฉพาะของ `session_id` ตนเอง* | เฉพาะของ `session_id` ตนเอง* | ไม่ได้ | บล็อก Write (`423`), Read ได้ |
| | **GM WebView** *(Scoped)* | ได้ตามสิทธิ์ในรอบปัจจุบัน | ได้ตามสิทธิ์ | ได้ตามสิทธิ์ | ได้ตามสิทธิ์ | ไม่ได้ | บล็อก Write ใหม่, Read ได้ตามสิทธิ์ |
| | **System Host UI** | ได้ | ได้ | ได้ | ได้ | ได้ *(เมื่อ `exportable: true`)* | Read / Export / Clear ได้ |
| **`session_scoped`** | **Guest** | เฉพาะ `session_id` ตนเอง | ได้ (ผูก `session_id`) | เฉพาะ `session_id` ตนเอง | เฉพาะของ `session_id` ตนเอง | ไม่ได้ | บล็อก Write (`423`), Read ตนเองได้ |
| | **GM WebView** *(Scoped)* | ได้ตามสิทธิ์ในรอบปัจจุบัน | ได้ตามสิทธิ์ *(ต้องระบุ `session_id` ที่ยังใช้งานอยู่)* | ได้ตามสิทธิ์ | ได้ตามสิทธิ์ | ไม่ได้ | บล็อก Write ใหม่, Read ได้ตามสิทธิ์ |
| | **System Host UI** | ได้ | ได้ | ได้ | ได้ | ได้ *(เมื่อ `exportable: true`)* | Read / Export / Clear ได้ |
| **`append_only`** | **Guest** | **ไม่ได้** | ได้ *(ตามโควต้า)* | **ไม่ได้** | **ไม่ได้** | ไม่ได้ | บล็อก Insert (`423`) |
| | **GM WebView** *(Scoped)* | ได้ตามสิทธิ์ในรอบปัจจุบัน | ไม่ได้ | ไม่ได้ | ไม่ได้ | ไม่ได้ | Read ได้ตามสิทธิ์ |
| | **System Host UI** | ได้ (ทั้งหมด) | ไม่ได้ | ไม่ได้ | ล้างทั้งรอบ / Clear Data | ได้ *(Default `exportable: true`)* | Read / Export / Clear ได้ |

*\*หมายเหตุ: ใน `room_shared` ค่าเริ่มต้นอนุญาตให้ Guest แก้ไข/ลบเฉพาะ Record ของ `session_id` ตนเอง หากแอปต้องการกระดานที่ทุกคนแก้ไขทับกันได้ต้องประกาศ `"allow_shared_mutation": true` ใน `manifest.json` อย่างชัดเจน*

### นโยบายข้อมูลข้ามรอบการใช้งาน (Run Lifecycle & Data Retention Policy)
เนื่องจาก `store.db` คงอยู่ถาวรข้ามรอบการกด **Stop Host → Start Host** ทุกครั้งที่กด **Start Host** ระบบจะสร้าง **`run_id`** ใหม่และแนบไปกับทุกแถวที่บันทึก โดยมีพฤติกรรมมาตรฐานต่อ Scope ดังนี้:
- **`append_only` (แบบสอบถาม/โหวต):** คงข้อมูลเดิมข้ามรอบและแยกตาม `run_id` — หน้า Export ของ System Host UI สามารถเลือก Export เฉพาะรอบล่าสุด (`run_id` ล่าสุด) หรือรวมทุกรอบได้
- **`host_only` / `host_private`:** คงข้อมูลเดิมข้ามรอบ (เช่น ประกาศงานหรือชุดคำถามที่เตรียมไว้)
- **`room_shared` & `session_scoped` (สถานะห้อง/เกม):** แยกการมองเห็นตาม `run_id` ปัจจุบัน (ค่าเริ่มต้น `"retention": "per_run"`) เพื่อไม่ให้ข้อมูลรอบเก่าหรือ `session_id` ที่หมดอายุแล้วมาปนกับรอบใหม่ และระบบจะทำ Auto-GC ลบข้อมูล `per_run` ของรอบเก่าที่ปิดไปแล้วอัตโนมัติ (หากต้องการเก็บข้ามรอบต้องประกาศ `"retention": "persistent"` ใน `manifest.json`)

### ตัวอย่าง `manifest.json`

- แบบสอบถามใช้ Collection `responses` แบบ `append_only` และจำกัดหนึ่งคำตอบต่อ Session ใช้แพ็กเกจ ZIP เพื่ออัปเดตไซต์เดิม [manifest ที่แจกพร้อม Event Feedback Survey](examples/event-survey/manifest.json) · [แพ็กเกจแบบสอบถาม](examples/event-survey.zip)
- เกมตอบคำถามแยกสถานะที่ผู้เล่นอ่านได้ เฉลยที่ GM เข้าถึงได้ และคำตอบที่ผู้เล่นส่งเข้า Store [manifest ที่แจกพร้อม Party Quiz](examples/party-quiz/manifest.json) · [แพ็กเกจเกม](examples/party-quiz.zip)
- เมื่อสร้างแอปใหม่ ให้กด **SubApp Guide → Copy manifest.json** ในหน้า Host แล้วตั้ง Site ID ของแอปใหม่ [แม่แบบสำหรับเริ่มสร้าง SubApp](core/internal/adminui/ui/subapp-manifest.json)

---

## 6. มาตรฐานความปลอดภัยและโควต้าทรัพยากร (Security & Quotas)

ข้อกำหนดในตารางครอบคลุมรุ่นเป้าหมาย สำหรับ Phase 1 ให้ดูขอบเขต Session และ Admin API ใน §3.3 ส่วน Store API และ WebSocket ใช้ข้อกำหนดใน Phase 2 และ Phase 3 ตามลำดับ

| หัวข้อ | ข้อกำหนดมาตรฐาน (Default Policy) |
| :--- | :--- |
| **Database Quota** | เพดานไฟล์หลัก `store.db` สูงสุด **`50 MiB`** (`PRAGMA max_page_count=12800` ที่ `page_size=4096`) + แยก **WAL Soft Budget `16 MiB`** (`PRAGMA journal_size_limit=16777216` + Checkpoint เป็นระยะ + Single Writer `BEGIN IMMEDIATE` + `busy_timeout=5000`); เต็มตอบ `507 Insufficient Storage`, คิว/WAL ค้างตอบ `503 Service Unavailable` |
| **HTTP Payload Limit & Rate Limiting** | ค่าเริ่มต้นและเพดานอยู่ใน [Store API](#store-api) ส่วน Join Rate Limit และ Idle Session TTL อยู่ใน §3.3 |
| **WebSocket Message Limit** | สูงสุด **`16 KiB`** ต่อหนึ่งข้อความ |
| **Authentication & CSRF** | Room Token 256-bit ใน QR หมุนได้และใช้ Session Cookie ตาม §3.3 ตรวจ `X-HostNow-CSRF` สำหรับ HTTP Write ใน Phase 3 ใช้ `Origin` Allowlist ใน WebSocket Handshake และแยก `Site-Scoped GM Capability` จาก `System Control Token` ของ UI ควบคุม |
| **File & Export Isolation** | ป้องกัน Path Traversal ให้อยู่ใน `public/` เท่านั้น + ตรวจ `exportable` จาก `manifest.json` + **CSV Formula Sanitization** ป้องกัน Excel Injection ตอน Export |
| **Injection & Idempotency** | บังคับ Parameterized Queries ใน SQLite, JSON Schema Validation, และ Idempotency Key `(run_id, session_id, collection, key)` + `request_hash` (Read-Only Replay ก่อน Freeze/507, คีย์ซ้ำต่างข้อมูลตอบ `409 Conflict`, และตรวจโควต้า+บันทึกแบบ Atomic ใน `BEGIN IMMEDIATE`) |
| **Freeze / Kill Switch** | Freeze หยุดการเขียนใหม่ผ่าน Store API การอ่าน การส่งออก และการส่งซ้ำที่มีใบรับอยู่แล้วยังใช้ได้ตาม §5 |

---

## 6.1 หลักการออกแบบ UX/UI แบบ Mobile-First (รองรับหน้าจอมือถือขนาดเล็ก)

แดชบอร์ดปัจจุบัน (Pilot 0.5.1 บน Windows และ Android WebView) อ่านสถานะทุก 2 วินาที ใช้ `run_id` กับรุ่น QR เพื่ออัปเดตภาพเมื่อเปลี่ยนรอบหรือหมุน QR แสดงสถานะกำลังเปิด/หยุด/ขาดการเชื่อมต่อ/Tunnel กู้คืน พร้อมซ่อน QR ที่ใช้ไม่ได้ รองรับการดูและยกเลิก Session รายคน, Manage & Export Data (รวมไซต์ `needs_recovery`), SubApp Settings, สลับภาษา EN/TH, WebSocket Presence, Projector Mode, และให้เจ้าของเครื่องเลือกบทบาทเข้าแอปได้ชัดเจนผ่าน 2 ปุ่มคือ **`🛠️ App Admin`** (เปิดหน้าควบคุม `admin/` บนพอร์ต localhost แยกเมื่อ SubApp รองรับ) และ **`🌐 Open as Guest`** (เปิดหน้า `public/` เพื่อร่วมเล่นหรือทดสอบเหมือนคนทั่วไป)

รายละเอียดต่อไปนี้เป็นหลักการออกแบบ UX เป้าหมายสำหรับรุ่น Flutter ข้ามแพลตฟอร์มใน Phase 4:

เนื่องจากอุปกรณ์หลักที่พกพาง่ายที่สุดคือ **สมาร์ทโฟนหน้าจอขนาดเล็ก (4.7"–6.7")** หน้าจอควบคุมของ Flutter UI ต้องออกแบบด้วยหลักการ **Mobile-First & One-Handed Ergonomics**:

1. **Thumb-Zone Primary Actions (ใช้งานมือเดียวได้สะดวก):**
   - วางปุ่มหลักที่ใช้บ่อย (`+ เพิ่มไซต์`, `Start / Stop Host`, `Freeze`) ไว้ในโซนด้านล่างของหน้าจอ (Bottom Bar / Floating Action) ให้กดด้วยนิ้วโป้งได้ทันที
2. **Hero QR Live View (หน้าจอโฮสต์ที่คลีนและสแกนติดง่าย):**
   - เมื่อกด Start Host หน้าจอจะโฟกัสที่ **QR Code ขนาดใหญ่เต็มความกว้าง (High Contrast + Quiet Zone ชัดเจน)** เพื่อให้คนหน้างานสแกนจากระยะไกลได้ง่าย
   - แสดงแถบสถานะกะทัดรัด (Online Badge, จำนวนผู้เข้าร่วม Real-time, แบตเตอรี่) พร้อมปุ่มลัด 4 ปุ่ม: **Rotate QR**, **Copy/Share Link**, **Freeze**, และ **Stop**
3. **Progressive Disclosure ผ่าน Bottom Sheets:**
   - ซ่อนข้อมูลรายละเอียดสูง (Access Logs, การใช้พื้นที่ `store.db`, การตั้งค่า Tunnel, Export CSV/JSON, Permission Consent) ไว้ใน **Draggable Bottom Sheet** ที่ปัดขึ้นดูได้เมื่อต้องการ เพื่อไม่ให้หน้าจอมือถือเล็กๆ แน่นหรือรก
4. **In-App Live WebView & Floating QR Mini-Bar (เล่น/ดูเว็บได้จากเครื่องโฮสต์เอง):**
   - มีปุ่ม **"เปิดหน้าเว็บ (Open Site)"** บนหน้า Hero QR เพื่อเปิดใช้งานเว็บไซต์หรือเกมผ่าน **In-App WebView** โดยเชื่อมตรงไปที่ `127.0.0.1`
   - รองรับ 2 โหมดชัดเจน: **Host / GM View** (รันบน `127.0.0.1` พอร์ตแยก โดยได้รับเฉพาะ `Site-Scoped GM Capability` ตามสิทธิ์รายคำสั่งที่ประกาศใน `manifest.json` และเจ้าของกดยินยอมแล้วเท่านั้น) และ **Local Guest Play Mode** (เข้าเป็น `GUEST` เพื่อร่วมเล่นเกมหรือทดลองกรอกแบบสอบถามเหมือนคนหน้างาน) พร้อมปุ่มสำรอง **เปิดใน Chrome / Safari**
   - มี **Floating Mini-Bar** (`🟢 จำนวนคน | QR`) ลอยที่มุมจอขณะใช้งาน WebView แตะ 1 ครั้งเพื่อเด้ง QR Bottom Sheet ให้เพื่อนสแกนเพิ่มได้ทันทีโดยไม่รีโหลดหน้าเว็บ/เกม
   - **WebView Security Sandbox:** ปิด `file://` Access ทั้งหมด (อนุญาตโหลดเฉพาะ `http://127.0.0.1:<port>`), **ห้ามส่ง `System Control Token` เข้า WebView ในทุกโหมด** (การ Export, Freeze, Stop, Clear Data ต้องกดผ่าน Flutter UI เท่านั้น), และในโหมด Guest Play จะไม่ส่ง `Site-Scoped GM Capability` ใดๆ ทั้งสิ้น
5. **Adaptive Layout สำหรับจอใหญ่ / Projector Mode:**
   - เมื่อเปิดบน Tablet / Desktop หรือกดเข้า **Projector Mode** (ต่อขึ้นทีวี/โปรเจกเตอร์หน้างาน) UI จะปรับเป็น 2 คอลัมน์อัตโนมัติ (ด้านซ้ายแสดงหน้าจอเกม/ผลโหวตสด, ด้านขวาแสดง QR Code + จำนวนคนในห้อง)

---

## 7. HostNow Client JS SDK (`window.HostNow`, Phase 3)

HostNow เสิร์ฟ SDK ที่ `/_hostnow/sdk.js` สำหรับจัดการ `X-HostNow-CSRF` ในคำขอเขียนของ Guest เชื่อม WebSocket ใหม่ที่ที่อยู่เดิม และลองส่งคำขอเขียนซ้ำด้วย `X-HostNow-Idempotency-Key` เดิม

`store.get` รองรับ `limit`, `cursor` และ `recordId` ส่วน `store.set` เพิ่มรายการหรือแทนที่เมื่อส่ง `recordId` หน้า GM ที่มีสิทธิ์เพิ่มข้อมูลแบบ `session_scoped` ต้องส่ง `sessionId` ของผู้เข้าร่วมที่ยังใช้งานอยู่ `rt.on(name, (payload, source) => {})` ส่ง `source.sessionId` ให้ GM ใช้ `rt.sendTo` ตอบรายคนตามรายการอนุญาต

ใช้ `rt.onStatus` ติดตามสถานะ `connected` ก่อนส่งเหตุการณ์ด้วย `rt.emit` หรือ `rt.sendTo` การลองส่งซ้ำของ Store ทำงานในหน่วยความจำของหน้า หลังรีเฟรชแอปยังใช้ `idempotencyKey` เดิมได้ถ้าคำนวณคีย์และส่งคำขอเดิมซ้ำใน Session เดิม

- [หน้าเล่น Party Quiz](examples/party-quiz/public/player.js) เปิด WebSocket รอสถานะพร้อม และส่งคำตอบด้วยคีย์ประจำรอบ
- [หน้าคุมเกม Party Quiz](examples/party-quiz/public/gm.js) ประกาศเริ่มและจบรอบ และตอบกลับผู้เล่นรายคน
- [แบบสอบถาม](examples/event-survey/public/app.js) แสดงตัวอย่างเรียก Store API โดยตรงพร้อม Session และคีย์ส่งซ้ำ

---

## 8. Tech Stack ที่เลือกใช้และแผนการพัฒนา (Locked Tech Stack & Roadmap)

Android Pilot ใช้ Android Activity แสดงแดชบอร์ดใน WebView และเชื่อม Go Core ผ่าน JNI เซอร์วิสของแอปใช้ไดรเวอร์ `go-sqlite3` ที่คอมไพล์ผ่าน NDK และเรียก cloudflared สำหรับ Android ตามโหมดที่ผู้จัดงานเลือก Windows ใช้ไดรเวอร์ `modernc.org/sqlite` [เส้นทางข้อมูลบน Android](DFD.md#android-pilot)

### Tech Stack เป้าหมายสำหรับรุ่นข้ามแพลตฟอร์ม (Android, iOS, Windows, macOS, Linux)
- **UI & Cross-Platform Shell:** **Flutter** (โค้ด UI ชุดเดียวรันได้ทั้ง 5 แพลตฟอร์ม จัดการหน้า My Sites, QR Code, Dashboard, Permission Consent UI, และ Android Foreground Service)
- **Core Engine (Web Server + SQLite + WebSocket + Safe Import + Tunnel):** **Go**
  - คอมไพล์เป็น Library ฝังใน Process เดียวกัน (`gomobile` สำหรับ Android `.aar` / iOS `.xcframework` และ Shared Library สำหรับ Windows/macOS/Linux) เพื่อให้ผ่านข้อจำกัด Sandbox ของ iOS และ Android รุ่นใหม่
  - ใช้ Pure-Go SQLite (`modernc.org/sqlite`) เพื่อให้ Cross-compile ข้ามทุก OS ได้สะอาด
  - เข้ากันได้โดยตรงกับ Ecosystem ของ Tunnel ที่เขียนด้วย Go (`cloudflared`, `tsnet`)

### แผนการพัฒนาและเกณฑ์ส่งมอบ (Phases & Exit Criteria)

Phase 3 เริ่มจาก Guest Presence ในรุ่น 0.4.0 และรุ่น 0.5.0 เพิ่ม Scoped GM การส่งเหตุการณ์ การกู้ Tunnel เมื่อเปลี่ยน URL และ SDK พร้อม Party Quiz ส่วนเกณฑ์ปิด Phase 2 ยังรอทดสอบแบบสอบถามบน Android เครื่องจริงทั้ง Wi-Fi และข้อมูลมือถือ
- **Phase 1 (Go Core Engine MVP บน PC)** — Static Web Server แบบอ่านอย่างเดียว ระบบทะเบียนไซต์และนำเข้าแพ็กเกจ Cloudflare Quick Tunnel และ LAN Direct, QR, Guest Session และ Local Control UI บน `127.0.0.1`
  - **เกณฑ์ทดสอบ Phase 1** — นำเข้า ZIP หรือ `.hnapp` ผ่านแดชบอร์ด หรือนำเข้าจากโฟลเดอร์ผ่าน CLI จากนั้นเปิดไซต์ตัวอย่าง เลือก LAN หรือ Tunnel เข้าผ่าน QR ทดลอง Rotate QR และตรวจสถานะ Freeze แล้วกด Stop
- **Phase 2 (Secure Storage & Survey)** — Sandboxed SQLite Engine (`50 MiB` `store.db` Hard Cap + `16 MiB` WAL Budget, 5 Scopes ตาม Permission Matrix, Atomic Quota + Idempotency + `409 Conflict`, ต่อขยายการตรวจ `manifest.json` สำหรับ Storage) + Rate Limiting + Freeze การเขียนข้อมูล + Export CSV/JSON
  - **เกณฑ์จบ Phase 2 (Exit Criteria):** เปิดเว็บแบบสอบถามตัวอย่าง, รับคำตอบจากหลายเครื่องพร้อมทดสอบ Retry/Freeze, และกด Export CSV/JSON (ผ่าน Formula Sanitization) ได้สมบูรณ์
- **Phase 3 (Party Real-Time):** WebSocket Hub (Guest + Scoped GM, Lifecycle/Close Codes, Tunnel URL Change Recovery) + Presence + `window.HostNow` JS SDK + ตัวอย่างเกมปาร์ตี้มัลติเพลเยอร์
  - **เกณฑ์จบ Phase 3 (Exit Criteria):** เล่น Party Quiz ครบวงจร (Guest + Scoped GM, Presence หลายแท็บ/หลายเครื่อง, ส่งเหตุการณ์ Broadcast/รายคน, กู้ Cloudflare Tunnel ได้ QR ใหม่โดยคง `run_id` และข้อมูลเดิม), แก้ปัญหา Stop timeout บน Windows Chrome, และทวน Cloudflare Tunnel บนอุปกรณ์ Android จริง
- **Phase 4 (Multi-Device Packaging & Flutter UI):**
  - **Phase 4A (เสร็จแล้วในรุ่น 0.6.0):** Power Guard บน Android Pilot (Keep Screen On, Low Battery `< 15%`, Network Switch Detection) + สคริปต์ Cross-Platform Release (`scripts/release.ps1`) ที่สร้างไบนารีพร้อม `SHA256SUMS.txt` สำหรับ `windows/amd64`, `darwin/arm64`, `darwin/amd64`, `linux/amd64` และ `android.apk`
  - **Phase 4B (โครงสร้างเริ่มต้นเสร็จแล้วใน `flutter_app/`):** ติดตั้ง Flutter 3.50.1 และสร้าง Flutter Cross-Platform UI Shell (`android`, `windows`, `macos`, `linux`, `ios`) พร้อม Live Signal "H" Logo, My Sites Library, Hero QR Live View, Dual Role Buttons (`App Admin` / `Open as Guest`), Sessions & Logs Bottom Sheets, Stop/Delete Confirm Dialog, EN/TH Toggle และผ่าน Widget Tests แล้ว (ขั้นตอนถัดไปคือผูก `gomobile` / FFI ฝัง Go Core และ build แพ็กเกจ Windows/Android/iOS จากโปรเจกต์ Flutter โดยตรง)
