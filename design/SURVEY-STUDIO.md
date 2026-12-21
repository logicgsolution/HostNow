# Survey Studio · ออกแบบก่อนสร้าง / Interaction design

## ผู้จัด / Organizer

ผู้จัดเริ่มจากงานที่ต้องทำ เลือกเริ่มจากหน้าว่างหรือใช้ตัวอย่างงานอีเวนต์ ร้านค้า และห้องเรียน ตัวอย่างเปิดเป็นร่างส่วนตัว ไม่มีการเผยแพร่จนกดเปิดรับคำตอบ ผู้จัดเตรียมหลายร่างได้และเปิดให้ตอบทีละแบบภายใต้ QR ของโฮสต์เดียว

On desktop the library lists drafts and previous surveys beside the editor. On phones the library opens as a separate view. One question expands at a time. Choice editing, reordering and making an item required stay beside that question. Preview uses the actual guest controls. Publishing locks the questions to preserve the meaning of each result. Duplicate a survey to change it.

    จัดการ / Admin desktop
    Survey Studio       ชื่อเรื่อง · สถานะ       ดูตัวอย่าง  บันทึก  เปิดรับ
    ──────────────────────────────────────────────────────────────────
    + สร้างแบบสอบถาม      คำถาม     ผลตอบกลับ
    รายการของฉัน          ชื่อ · คำอธิบาย · ข้อความขอบคุณ
    แบบที่เปิดรับ          01    เลือกได้ข้อเดียว                ↑ ↓
    ร่าง                  02    ให้คะแนน                       ↑ ↓
    ปิดรับแล้ว             + เพิ่มคำถาม

## ผู้ตอบ / Respondent

ใช้กระดาษสีขาวนวล ตัวอักษรสีเขียวเข้ม และสีส้มอุ่นในภาพประกอบ พื้นที่แตะกว้าง ป้ายกำกับบอกจำนวนข้อและข้อบังคับ เห็นข้อผิดพลาดข้างคำถามและกลับไปแก้ได้ทันที สลับภาษาหน้าจอโดยรักษาคำตอบเดิม คำถามเป็นภาษาที่ผู้จัดพิมพ์ โฮสต์เก็บข้อมูลเอง

Use one readable column with a quiet progress indicator, native keyboard controls and a clear submission receipt. Before publication, show a waiting screen that updates when the host opens the survey. Store the completion marker on the current browser session, never the answer text.

## รายงาน / Results

สรุปจำนวนผู้ตอบ อัตราเลือกแต่ละตัวเลือก ค่าเฉลี่ย และคำตอบข้อความ พร้อมดูคำตอบทีละคน คิดเปอร์เซ็นต์จากคนที่ตอบข้อนั้น เลือกได้หลายข้อจึงรวมเกิน 100% ได้ ส่งออก CSV ที่มีคำถามจริงเป็นหัวคอลัมน์

The Mini App defines and renders questions in JavaScript. A reusable HostNow Store policy checks the active publication and its local JSON Schema before committing each response. Only the approved admin and host can review results. Ordinary guests can never fetch the draft list or submissions.
