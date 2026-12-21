# Live Room 3 · หนึ่งห้อง หลายเกม / One room, multiple games

## เส้นทางใช้งาน / Interaction plan

- แชทยังคงเป็นหน้าหลัก เลือกตัวละครเพียงครั้งเดียว ต่อให้จบหลายเกมในห้องเดียวกัน มือถือมีแท็บ แชท เกม อันดับ และปุ่มตัวละครสำหรับดูรหัสกลับเข้าเล่น
- ผู้จัดเตรียมชุดจากคลังแล้วเปิดห้องรอ ตรวจจำนวนคนพร้อม เริ่มนับถอยหลัง 3 วินาที หยุดเกมได้โดยไม่ล็อกแชท ส่งคำถามเดี่ยวได้เมื่อไม่มีการแข่งขัน
- เมื่อจบชุด ให้เห็นผู้ชนะสามอันดับ สถิติ และเล่นซ้ำได้ทันที ชุดใหม่เริ่มที่ศูนย์ เก็บผลเดิมในประวัติ
- จอใหญ่เป็นหน้าดูอย่างเดียว ใช้พื้นที่ฉายแสดงชื่อเกม ลำดับข้อ เวลา ตัวเลือก ผลและอันดับ แยกจากแชท คลัง เฉลยล่วงหน้า และรหัสส่วนตัว

Players land in chat, with Game and Scores one tap away. The host builds reusable sets from the bank, opens a ready lobby and starts a three-second countdown. Pause leaves chat available. Finish shows the podium and statistics. Replay keeps the same room and resets the competition. The audience display shows the activity and standings only.

## ผัง / Layout

    โทรศัพท์ / Phone                 คอมผู้จัด / Host desktop
    Live Room       [ภาษา]           คลัง · ชุดเกม   | แชท · จัดการ | ข้อ 2/10 · พัก
    เกม 2  ·  ข้อ 2/10   14 วิ       [เปิดห้องรอ]    | ตัวละคร      | คำถาม
    คำถามและตัวเลือก A–D             เกมที่บันทึก     | ข้อความ       | ผลและอันดับ
    [แชท]   [เกม]   [อันดับ]          คำถามเดี่ยว     | เขียนข้อความ  | ข้อต่อไป

    จอใหญ่ / Audience
    ชื่อเกม · ลำดับข้อ                                     เวลาที่เหลือ
    คำถาม                                       สามอันดับแรก
    A               B                          คะแนน
    C               D                          จำนวนคำตอบ

คงกระดาษขาว ตัวละคร SVG และสีม่วงครามสำหรับการเล่น จอฉายใช้สีกรมเข้ม ตัดด้วยตัวอักษรขาวและป้ายเวลาสีเหลือง แสดงผลด้วยข้อความและสัญลักษณ์ควบคู่สี ปิดการเคลื่อนไหวตามการตั้งค่าเครื่อง

Keep the warm paper, SVG cast and indigo controls. Use navy, white and a yellow clock for projection. Pair color with explicit labels and respect reduced motion.

## กติกากู้เกม / Recovery

รหัสกลับเข้าเล่นผูกกับผู้เล่นในรอบโฮสต์เดียว เก็บเฉพาะค่าแฮชในข้อมูลส่วนตัว เมื่อกู้รอบที่ค้างให้เริ่มในสถานะพัก คำตอบเกมที่รับแล้วไม่ให้ส่งซ้ำ โหวตที่ยังไม่จบเริ่มรับใหม่ ล้างแชทและปฏิกิริยาเมื่อหยุดโฮสต์

A return code belongs to one player in a host run. Persist its hash privately. An interrupted question resumes paused with previously accepted quiz answers locked. Repeat unfinished polls. Chat and reactions stay in RAM.
