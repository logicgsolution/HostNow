# HostNow 0.23.3 · ผลทดสอบ / Verification

[ไทย](../README.md) · [English](../README.en.md) · [การลงนาม / Signing](signing.md)

## 0.23.3 · English and Thai / ภาษาอังกฤษและภาษาไทย

| Screen / หน้าจอ | English | ไทย |
|---|---|---|
| Getting started / แนะนำการใช้งาน | [English](import-example/english.png) | [ไทย](import-example/thai.png) |
| Import walkthrough / ภาพสอนนำเข้า | [Three steps](../SUBAPPS.en.md#import-demo) | [ขั้นตอนนำเข้า](../SUBAPPS.md#import-demo) |
| Example survey / ภาพตัวอย่างแบบสอบถาม | [English](import-example/last-en.png) | [ไทย](import-example/last-th.png) |

- Windows Chrome opened a new profile in English with the browser locale set to Thai. Switching languages preserved the current picture. The selected language survived reloads. The live dashboard language control and the Pixel 7 API 35 emulator home screen switched successfully. The Go tests, go vet and verification of all 16 checksums passed.
- บน Windows และ Chrome เมื่อเริ่มใช้งานครั้งแรก ภาษาหลักเป็นอังกฤษแม้เบราว์เซอร์ใช้ภาษาไทย สลับภาษาแล้วยังคงอยู่ภาพเดิม เปิดหน้าใหม่แล้วยังจำภาษาได้ ทดสอบการเปลี่ยนภาษาขณะโฮสต์บน Windows และหน้าหลักบน Pixel 7 จำลอง API 35 แล้ว
- The sample pictures use localized labels. Each Mini App controls its own content. ภาพตัวอย่างแสดงคำกำกับตามภาษาที่เลือก ส่วนข้อความใน Mini App จริงขึ้นกับแต่ละแอป

## 0.23.2 · ดูตัวอย่างโดยไม่ต้องมีไฟล์ / Picture walkthrough

| 1 · ไฟล์ตัวอย่าง / File | 2 · สิทธิ์ / Permissions | 3 · หน้าผู้เข้าร่วม / Guest view |
|---|---|---|
| ![ตัวอย่างไฟล์แบบสอบถาม](import-example/step-1.png) | ![อ่านคำเตือนเรื่องสิทธิ์](import-example/step-2.png) | ![แบบสอบถามหลังงาน](import-example/step-3.png) |

- บน Windows และ Chrome ตรวจภาษาไทยและอังกฤษที่ความกว้าง 320, 390 และ 1,280 พิกเซล ดูย้อนกลับ ปิด และเปิดใหม่ได้ ไม่มีการเปิดหน้าต่างเลือกไฟล์ ติดตั้ง หรือเริ่มโฮสต์ จากนั้นทดสอบนำเข้าจริงและเปิดแบบสอบถามในเครื่องได้
- Windows Chrome tests covered both languages at 320, 390 and 1,280 px. The picture viewer opened no file picker and issued no install or start requests. Import and local hosting still worked afterwards.
- Go tests, go vet and 16 file checksums passed. Both APK architectures contain the images. Android runtime testing was outside the scope of that patch.

## 0.23.1 · คำแนะนำครั้งแรก / Getting started

- บน Windows และ Chrome ทดสอบภาษาไทยและอังกฤษที่ความกว้าง 320–1,280 พิกเซล ใส่โจทย์ตัวอย่าง แก้ไข ปิดและเปิดคู่มือใหม่ ตรวจข้อความพรอมป์ต์ด้วยคลิปบอร์ดจำลอง ตรวจไฟล์เสีย ยกเลิกแล้วนำเข้า [แบบสอบถามตัวอย่าง](mini-app/my-event-survey.hnapp) ยืนยันว่าระบบเลือกทดลองในเครื่องและรอการกดเปิดโฮสต์
- Pixel 7 จำลอง API 35 แสดงบทเรียนสร้างแอปและนำเข้าแอป ปุ่มเลือกไฟล์เปิดหน้าต่างระบบ Android การนำเข้าจนติดตั้งสำเร็จทดสอบบน Windows
- Windows Chrome tests covered Thai and English layouts at widths from 320 to 1,280 px, sample editing, reopening the guide, prompt copy with a clipboard stub, rejected archives, cancellation and installation of the sample survey. The guide selected a private preview and waited for an explicit start. A Pixel 7 API 35 emulator displayed both lessons and opened the Android file picker. Physical devices and external AI services were not tested.
- Go tests, go vet and all 16 package checksums passed.

## 0.23.0 · ผลทดสอบ / Verification

- ผ่านชุดทดสอบ Go และ go vet รวมการจำสถานะข้ามคำแนะนำ การนับเซสชันที่ใช้งานในนาทีล่าสุด และการรับส่ง WebSocket หลังอัปเกรดการเชื่อมต่อ
- Windows และ Chrome ที่ความกว้าง 320, 390 และ 1,250 พิกเซล ตรวจหน้าแนะนำ เลือกวิธีเข้าร่วม และเปิด Host Monitor ลองนำเข้าแพ็กเกจที่เสีย แพ็กเกจ Live Room และตัวอย่างที่มีข้อผิดพลาดใน JavaScript บรรทัดที่ 2 ตรวจข้อความรายงานสำหรับ AI โดยจำลองการเขียนคลิปบอร์ด
- ตรวจว่า QR แสดงได้และเบราว์เซอร์อีกหน้าต่างในคอมเครื่องเดียวกันเปิดลิงก์ LAN ได้ บน Pixel 7 จำลอง API 35 ตรวจหน้า Inspector และทดสอบคำแนะนำกับคลังเดิมที่มีเฉพาะ Event Feedback Survey เปิดแบบเฉพาะเครื่องและดู CPU, RAM กับพื้นที่ว่างได้
- ยังไม่ได้วัดเวลาที่ผู้ใช้ใหม่ใช้จริง ทดสอบสแกนด้วยโทรศัพท์จริง ทดสอบ Tunnel สาธารณะ หรือเปิดใช้งานนาน 24 ชั่วโมง

The Go suite and vet passed, including tests for guide dismissal, recent sessions and upgraded WebSocket traffic. Windows Chrome checks used 320, 390 and 1,250 px viewports. The tests covered guided setup, Host Monitor, rejected packages and the AI report for a syntax error on line 2 using a clipboard stub. The QR rendered and a second browser window on the same PC joined via the LAN link. A Pixel 7 API 35 emulator displayed the Inspector and ran the guide with an existing survey-only library, showing CPU, RAM and free space in local mode. Time to comprehension, a physical phone scan, a public tunnel and prolonged hosting were not tested.

## 0.22.0 · ผลทดสอบเดิม

- ชุดทดสอบ Go และ go vet ผ่าน ตรวจ Mini App ที่ติดเครื่องทั้ง 4 ตัวและแบบสอบถามตัวอย่างแล้ว
- บน Windows และ Chrome ตัดการเชื่อมต่อระหว่างใช้งานแบบสอบถาม ต่อใหม่ และย้อนรุ่นแอป พบคำตอบใน CSV เพียงหนึ่งแถว ทดสอบเกมหมาป่าที่ที่อยู่เดิมแล้วเชื่อมต่อเซสชันเดิมได้
- Android จำลอง API 35 ตอบคำขอได้ระหว่างสลับแอป เปิดโหมดประหยัดแบตเตอรี่ และดับจอระยะสั้น เมื่อระบบอัปเดต WebView จนแอปปิด ผู้ใช้กู้รอบเดิมจากแดชบอร์ดได้
- รอบนี้ยังไม่ครอบคลุมโทรศัพท์จริง เครือข่ายมือถือจริง Tunnel สาธารณะ การทดสอบระยะยาว หรือลายเซ็นเผยแพร่จริง

## 0.22.0 · Previous test coverage

- The Go suite and vet passed. Static checks covered four bundled Mini Apps and the sample survey.
- A Windows Chrome test verified a single CSV submission after a simulated interruption, reconnection and rollback. Moon Village reconnected to the original session on the same address.
- The API 35 emulator served guest requests in the background, with Battery Saver and during a brief screen-off test. After a WebView update terminated the process, manual recovery returned the dashboard to Online.
- This round did not cover physical phones, mobile networks, a public tunnel, a prolonged soak or production signing.

## Run the checks

```sh
go -C core test ./...
go -C core vet ./...
```

[Package checks](../core/internal/importer/inspect_test.go) · [Rollback](../core/internal/engine/version_test.go) · [Network recovery](../core/internal/engine/recovery_test.go)

## ขอบเขตผลทดสอบ / Test limits

การทดสอบต่อเนื่องของรุ่น 0.13.0 บน Windows หยุดที่ขั้น `state` หลังประมาณ 46 นาที ยังระบุสาเหตุไม่ได้ รุ่น 0.23.3 ยังไม่ได้ทดสอบครบ 24 ชั่วโมง ดู[ประวัติผลทดสอบ](../SPEC.md#validation)

The 0.13.0 Windows endurance test stopped at `state` after about 46 minutes. The cause remains unknown. A full 24-hour run remains unverified on 0.23.3. See [earlier results](../SPEC.en.md#validation).
