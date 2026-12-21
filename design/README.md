# HostNow · คู่มืองานออกแบบ / Design guide

[หน้าหลัก](../README.md) · [Home](../README.en.md) · [ผลตรวจรุ่นปัจจุบัน / Current checks](../docs/verification.md)

## หน้าจอที่ใช้ตรวจ / Screens to review

| งาน / Task | แนวทาง / Design intent | ภาพและหลักฐาน / Screens and evidence |
|---|---|---|
| เกมหมาป่า / Secret roles | จัดสำรับ หยิบไพ่ และตัดสินใจลับ / Deck, private cards and timed ballots. | [Moon Village](MOON-VILLAGE.md) · ภาพหน้าจอ / Screens (ในเครื่อง `../audit/2026-12-18-moon-private/README.md`) |
| แบบสอบถาม / Surveys | สร้างแบบส่วนตัว เปิดรับและดูผล / Draft, publish and review responses. | [Survey Studio](SURVEY-STUDIO.md) · ภาพหน้าจอ / Screens (ในเครื่อง `../audit/2026-12-18-survey-studio/README.md`) |
| จัดการห้อง / Manage room | แยกการหยุดโฮสต์ ยุติห้อง และล้างคะแนน / Separate hosting, closure and deletion. | Live Room 3.1 (local `../audit/2026-12-18-live-history/README.md`) |
| การแข่งขัน / Competitions | หลายเกมต่อห้อง กู้คะแนนและฉายผล / Replay, recover and project results. | [Live Room 3](LIVE-ROOM-3.md) · ภาพหน้าจอ / Screens (ในเครื่อง `../audit/2026-12-18-live-game/screens.html`) |
| ห้องเกม / Live Room | เลือกตัวละคร สลับแชทกับเกมและดูผล / Choose a character, switch from chat to game and view scores. | [Live Room 2](LIVE-ROOM-2.md) · ภาพหน้าจอ / Screens (ในเครื่อง `../audit/2026-12-17-live-room/README.md`) |
| เลือกแอป / Select an app | ชื่อและช่องทางต้องเห็นพร้อมกัน ปักหมุดแยกจากเปิดล่าสุด / Pair the app with its connection. Keep pins separate from recent launches. | [0.10.0 ต้นแบบ / Prototype](0.10.0/README.md) · 0.11.0 ไทย (ในเครื่อง `../audit/2026-12-16-0.11.0/desktop-th.png`) · English (local `../audit/2026-12-16-0.11.0/desktop-en.png`) |
| ขายหน้าร้าน / Café service | แยกสถานะครัว ยอดรับเงิน และการตั้งโต๊ะ / Keep kitchen progress, payment and table policy distinct. | [Smart Cafe 4](SMART-CAFE-4.md) |
| ตรวจเครื่อง / Diagnostics | แสดงสถานะและเวลาให้คัดลอกได้โดยไม่เผยลิงก์ห้อง / Show copyable status and timing without the room link. | 0.13.0 มือถือ / Mobile (ในเครื่อง `../audit/2026-12-17-0.13.0/report-360.png`) · เดสก์ท็อป / Desktop (ในเครื่อง `../audit/2026-12-17-0.13.0/report-1366.png`) |
| ตรวจสำเนา / Verify backup | แยกปุ่มตรวจจากการอนุมัติกู้ / Separate verification from committing a restore. | 0.13.0 ประวัติ / History (ในเครื่อง `../audit/2026-12-17-0.13.0/backup.png`) |
| หลังโปรแกรมปิด / Interrupted round | ให้เห็นชื่อ เวลา และทางเลือกก่อนยืนยัน / Show the app, start time and choices before confirmation. | 0.13.0 กู้รอบ / Resume (ในเครื่อง `../audit/2026-12-17-0.13.0/recovery.png`) · Android (local `../audit/2026-12-17-0.13.0/android-recovery.png`) |

## รายการตรวจก่อนส่ง / Review checklist

- ทดสอบไทยและอังกฤษที่ 320, 360, 390, 768 และ 1366 พิกเซล ดูชื่อแอปยาว ตัวเลข สระ วรรณยุกต์ และปุ่มที่ต้องเลื่อนจอ / Check Thai and English at 320, 360, 390, 768 and 1366 px. Inspect long names, numbers, Thai marks and controls below the fold.
- ดูทั้งสถานะพร้อม รอเครือข่าย อ่านสถานะไม่ได้ และสำรองไม่สำเร็จ ตรวจว่าข้อความบอกขั้นตอนต่อไปและไม่พึ่งสีอย่างเดียว / Check ready, waiting for network, unavailable state and backup failure. Explain the next action in words alongside color.
- ลองใช้คีย์บอร์ด ปิดหน้าต่างย่อย ตรวจว่าจุดโฟกัสกลับมาถูกตำแหน่ง และลองใช้นิ้วเดียวบนมือถือ / Exercise keyboard navigation, focus after closing dialogs and one-handed phone use.
- ภาพแต่ละชุดแสดงรุ่นที่ระบุ ผลทดสอบจริงอยู่ใน รายงาน 0.13.0 (ในเครื่อง `../audit/2026-12-17-0.13.0/README.md`) / Each capture belongs to the stated build. See the 0.13.0 report (local `../audit/2026-12-17-0.13.0/README.en.md`) for completed checks.
