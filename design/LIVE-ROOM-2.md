# Live Room 2 · ห้องเดียวสำหรับคุยและเล่น / Chat and play in one room

[งานออกแบบ / Design](README.md)

## จากสแกน QR ถึงคำตอบ / From QR to answer

1. **เลือกตัว** นักเรียนอาจถือโทรศัพท์มือเดียว เพื่อนข้าง ๆ อาจใช้ชื่อเล่นซ้ำ จึงให้เลือกหน้า SVG 24 ตัว ใส่ชื่อเล่นและยืนยันในหน้าเดียว แจ้งชื่อซ้ำตรงช่องกรอก ไม่ต้องเปิดกล้อง อัปโหลดรูป หรือสมัครบัญชี
2. **คุย** เห็นชื่อ สี ตัวละคร เวลา และข้อความล่าสุด ผู้ที่อ่านย้อนหลังอยู่ควรกลับลงมาข้างล่างได้เอง มีตัวเลขคนออนไลน์ สถานะการเชื่อมต่อ และปุ่มอันดับที่เปิดได้โดยไม่เสียข้อความที่กำลังพิมพ์
3. **เล่น** เมื่อผู้ดูแลส่งคำถาม บนมือถือให้เปิดแผ่นคำถามพร้อมแถบเวลาและปุ่ม A–D พักหน้าคำถามเพื่อคุยได้ และมีปุ่มกลับไปตอบ เมื่อส่งแล้วให้รอการยืนยันก่อนแสดงว่ารับคำตอบแล้ว
4. **จบข้อ** แสดงคำตอบที่ถูก คะแนนที่ได้ และสัดส่วนคำตอบ โหวตให้แสดงสัดส่วนอย่างเดียว กลับไปคุยได้ทันที
5. **คุมเกม** ผู้ดูแลเห็นคลังคำถามส่วนตัว แชท และอันดับในหน้าเดียวบนจอใหญ่ สลับส่วนบนจอเล็ก บันทึกคำถามไว้ก่อนได้ทั้งแบบมีเฉลยและโหวต การเปิดข้อกับการบันทึกเป็นคนละปุ่ม

Guests choose one of 24 original SVG characters and a nickname on one screen. The room combines chat, presence and a score drawer. A live question opens above the conversation. Participants may return to chat, then reopen the question while time remains. The host confirms the first answer per session. Results show the distribution and reveal quiz answers after closing. Polls award no points. The private host workspace separates editing, saving and publishing.

## ผังหน้าจอ / Layout

    มือถือ / Phone                แอดมิน / Desktop
    [Live Room • 12] [อันดับ]     [Live Room • 12]                [TH / EN]
    [กลับไปตอบคำถาม   18 วิ]       [คำถามของฉัน]  [คุยในห้อง]       [อันดับ]
    [ตัวละคร ชื่อ เวลา]             [+ สร้างคำถาม]  [ข้อความล่าสุด]   [1  780]
    [ข้อความ]                    [เกม  20 วิ]    [•••]            [2  550]
              [ข้อความของฉัน]     [โหวต 30 วิ]    [•••]            [3  380]
    [พิมพ์ข้อความ       ส่ง]       [เปิดข้อ]       [พิมพ์ข้อความ ส่ง]  [ดูรอบก่อน]

ใช้พื้นกระดาษอุ่น หมึกสีกรม และสีม่วงครามสำหรับปุ่มหลัก แยกสีสถานะโหวตและคำถามด้วยข้อความและไอคอน ใช้ภาพตัวละครเส้นเข้มที่อ่านออกแม้ย่อเหลือ 36 px บนมือถือ

Warm paper, navy ink and indigo actions keep the conversation legible. Icons and words distinguish quizzes from polls. Dark outlines keep the characters recognizable at 36 px.

## เวลา คะแนน และการเก็บข้อมูล / Time, points and retention

- โฮสต์กำหนดเวลาปิดและตรวจคำตอบแรก ตอบในเวลารับ 10 คะแนน ตอบถูกเพิ่ม 90 คะแนนและโบนัสความเร็วสูงสุด 50 คะแนน ไม่มีคะแนนจากแชทหรือโหวต
- ผู้เข้าทีหลังอ่านได้สูงสุด 150 ข้อความล่าสุดในหน่วยความจำของรอบนั้น ปิดโฮสต์แล้วล้างแชท ตัวแอปไม่เก็บเสียง วิดีโอ หรือรูปผู้ใช้
- คลังคำถามและยอดคะแนนเก็บในเครื่องเจ้าของ แยกตามรอบและผู้เล่น คะแนนที่บันทึกแล้วดูย้อนหลังได้แม้ปิดห้อง ชื่อซ้ำในคนละรอบไม่นำมาบวกกันเอง

The host sets deadlines. A timely quiz attempt earns 10 points. A correct answer adds 90 and up to 50 speed points. Chat and polls earn none. Up to 150 recent messages live in memory for the current host run. There is no voice, video, photo upload or chat archive. The private question bank and saved scores survive Stop. Score history separates runs and participants without merging identical names.
