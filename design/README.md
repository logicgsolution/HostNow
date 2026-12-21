# HostNow · คู่มืองานออกแบบ / Design guide

[หน้าหลัก](../README.md) · [Home](../README.en.md) · [ผลตรวจรุ่นปัจจุบัน / Current checks](../docs/verification.md)

## หน้าจอที่ใช้ตรวจ / Screens to review

| งาน / Task | แนวทาง / Design intent | เอกสารอ้างอิง / Reference |
|---|---|---|
| เปิดครั้งแรก / First launch | ผู้ใช้เลือกลอง สร้าง หรือนำเข้า สลับภาษาแล้วคงขั้นตอนเดิม / Try, create or import an app. Changing language keeps the current picture. | [ไทย](../SUBAPPS.md#first-host) · [English](../SUBAPPS.en.md#first-host) |
| สถานะโฮสต์ / Host Monitor | แยกจำนวนคนออนไลน์จากเซสชันที่ใช้งานในนาทีล่าสุด / Distinguish online guests from sessions active in the past minute. | [ไทย](../SUBAPPS.md#monitor) · [English](../SUBAPPS.en.md#monitor) |
| เกมหมาป่า / Secret roles | จัดสำรับ หยิบไพ่ และตัดสินใจลับ / Deck, private cards and timed ballots. | [Moon Village](MOON-VILLAGE.md) |
| แบบสอบถาม / Surveys | สร้างแบบส่วนตัว เปิดรับและดูผล / Draft, publish and review responses. | [Survey Studio](SURVEY-STUDIO.md) |
| จัดการห้อง / Manage room | แยกการหยุดโฮสต์ ยุติห้อง และล้างคะแนน / Separate hosting, closure and deletion. | [Live Room 3.1](../SUBAPPS.md#live-room) · [English](../SUBAPPS.en.md#live-room) |
| การแข่งขัน / Competitions | หลายเกมต่อห้อง กู้คะแนนและฉายผล / Replay, recover and project results. | [Live Room 3](LIVE-ROOM-3.md) |
| ห้องเกม / Live Room | เลือกตัวละคร สลับแชทกับเกมและดูผล / Choose a character, switch from chat to game and view scores. | [Live Room 2](LIVE-ROOM-2.md) |
| เลือกแอป / Select an app | ชื่อและช่องทางต้องเห็นพร้อมกัน ปักหมุดแยกจากเปิดล่าสุด / Pair the app with its connection. Keep pins separate from recent launches. | [0.10.0 ต้นแบบ / Prototype](0.10.0/README.md) |
| ขายหน้าร้าน / Café service | แยกสถานะครัว ยอดรับเงิน และการตั้งโต๊ะ / Keep kitchen progress, payment and table policy distinct. | [Smart Cafe 4](SMART-CAFE-4.md) |
| ตรวจเครื่อง / Diagnostics | แสดงสถานะและเวลาให้คัดลอกได้โดยไม่เผยลิงก์ห้อง / Show copyable status and timing without the room link. | [สถานะเครื่อง](../SUBAPPS.md#health) · [Diagnostics](../SUBAPPS.en.md#health) |
| ตรวจสำเนา / Verify backup | แยกปุ่มตรวจจากการอนุมัติกู้ / Separate verification from committing a restore. | [สำรองข้อมูล](../SUBAPPS.md#backup) · [Backups](../SUBAPPS.en.md#backup) |
| หลังโปรแกรมปิด / Interrupted round | ให้เห็นชื่อ เวลา และทางเลือกก่อนยืนยัน / Show the app, start time and choices before confirmation. | [กู้รอบ](../SUBAPPS.md#resume) · [Resume](../SUBAPPS.en.md#resume) |
| ตรวจแพ็กเกจ / Inspect | แยกคำเตือนจากข้อผิดพลาดที่ติดตั้งไม่ได้ / Distinguish advisory findings from failed imports. | [ตัวตรวจ / Inspector](../core/internal/importer/inspect.go) |
| ย้อนรุ่น / Revert | แสดงรุ่นเดิม รุ่นปลายทาง และผลต่อข้อมูลก่อนอนุมัติ / Show both versions and the impact on records before approval. | [ย้อนรุ่น](../SUBAPPS.md#protection) · [Revert](../SUBAPPS.en.md#protection) |
| เชื่อมต่อใหม่ / Reconnect | ให้ผู้เข้าร่วมลองที่อยู่เดิมและให้เจ้าของแชร์ลิงก์ใหม่เมื่อจำเป็น / Offer retry to guests and a new link to the host when the address changes. | [เครือข่าย](../SUBAPPS.md#network) · [Network](../SUBAPPS.en.md#network) |

## รายการตรวจก่อนส่ง / Review checklist

- ทดสอบไทยและอังกฤษที่ 320, 360, 390, 768 และ 1366 พิกเซล ดูชื่อแอปยาว ตัวเลข สระ วรรณยุกต์ และปุ่มที่ต้องเลื่อนจอ / Check Thai and English at 320, 360, 390, 768 and 1366 px. Inspect long names, numbers, Thai marks and controls below the fold.
- ดูทั้งสถานะพร้อม รอเครือข่าย อ่านสถานะไม่ได้ และสำรองไม่สำเร็จ ตรวจว่าข้อความบอกขั้นตอนต่อไปและไม่พึ่งสีอย่างเดียว / Check ready, waiting for network, unavailable state and backup failure. Explain the next action in words alongside color.
- ลองใช้คีย์บอร์ด ปิดหน้าต่างย่อย ตรวจว่าจุดโฟกัสกลับมาถูกตำแหน่ง และลองใช้นิ้วเดียวบนมือถือ / Exercise keyboard navigation, focus after closing dialogs and one-handed phone use.
- ลองย้อนรุ่นและกู้สำเนาด้วยข้อมูลตัวอย่าง ตรวจว่าผู้ใช้แยกผลลัพธ์สองแบบได้ / Try both recovery actions on sample data. Check whether users can predict which action creates a copy.
