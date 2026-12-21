# Smart Cafe 4 · จากหน้าร้านถึงปิดกะ

[English](#en) · [ภาพหน้าจอ / Gallery](#gallery) · [วิธีเปิดร้าน](../SUBAPPS.md#smart-cafe-4) · [Design](README.md)

<a id="th"></a>

คนซื้อควรสั่งด้วยมือเดียวได้ พนักงานต้องเห็นรายการที่รออยู่ทันที เจ้าของร้านแยกเงินที่เก็บได้ออกจากมูลค่าออเดอร์ได้ตลอดเวลา ทั้งสามหน้าทำงานใน Mini App เดียว ใช้ฐานข้อมูลเดิม

## แบบร่างหน้าจอ

    ลูกค้า 360 px                 ครัว 1,024 px
    ชื่อร้าน        เรียก / EN    ชื่อร้าน   ครัว   เคาน์เตอร์   โต๊ะ   จัดการร้าน
    ข้อความร้าน                   รอทำ 3      กำลังทำ 2      พร้อมรับ 1
    บัตรคิวของฉัน (เมื่อมี)         [เลข • เวลา • โต๊ะ]   [เลข • เวลา • โต๊ะ]
    ค้นหาเมนู                     จำนวน • รายการ     จำนวน • รายการ
    ทั้งหมด  กาแฟ  ชา  ขนม        คำสั่งพิเศษ           คำสั่งพิเศษ
    [รูป] ชื่อ • คำอธิบาย  +      [รับทำ]  ตัวเลือก     [เรียกคิว]  ตัวเลือก
          ราคา
    ดูตะกร้า 2           ฿120     เจ้าของร้าน
                                  เงินที่รับแล้ว    ยังไม่รับเงิน    ต้นทุน
                                  กะงาน / เมนูและสต็อก / ตั้งค่าร้าน / รายงาน

- ใช้พื้นอุ่นสีข้าวโอ๊ต เส้นสีทราย ตัวอักษรเข้ม ปุ่มหลักสีเขียวสน สีน้ำตาลส้มสำหรับสิ่งที่ต้องตรวจสอบ สีแดงใช้เฉพาะคำเตือน ใช้ Noto Sans Thai ในเครื่อง มีป้ายข้อความกำกับทุกสถานะ เป้ากดอย่างน้อย 44 พิกเซล
- ให้เลือกความหวาน น้ำแข็ง ขนาด และท็อปปิงตอนเพิ่มสินค้า แยกแต่ละแก้วในตะกร้า คงชื่อผู้สั่งและเลขโต๊ะ แต่ล้างหมายเหตุหลังส่งสำเร็จ มีทางย้อนกลับก่อนยืนยันเสมอ
- ร้านเลือกซ่อนโต๊ะ กรอกตามสะดวก หรือบังคับเมื่อทานที่ร้าน กลับบ้านข้ามเลขโต๊ะเสมอ ค่าเริ่มต้นเป็นกรอกตามสะดวก เลขจาก QR ต้องตรวจเทียบกับการตั้งค่าปัจจุบัน
- แยกสถานะครัวและการเงิน การกดเสร็จสิ้นไม่เปลี่ยนยอดรับ จ่ายเงินสดหรือสแกน QR ของร้านแล้วให้พนักงานตรวจและยืนยันก่อนบันทึก ยกเลิกต้องมีจอยืนยัน แสดงต้นทุนเฉพาะหน้าร้านที่ได้รับอนุญาต
- รักษาบัตรเดิมกับเมนูรุ่น 3 อัปเกรดโดยเจ้าของกดยืนยัน เก็บคำขอเรียกพนักงานและเก็บเงินไว้แม้ปิดหน้าครัว ไม่ตัดสต็อกซ้ำเมื่อส่งคำสั่งเดิมอีกครั้ง

<a id="en"></a>

## Smart Cafe 4 · From order to closing a shift

[ภาษาไทย](#th) · [Operating guide](../SUBAPPS.en.md#smart-cafe-4)

Customers should be able to order one-handed. Staff need the waiting queue at a glance. Owners need to distinguish receipts from the value of orders. The three views share one Mini App and database.

### Screen sketch

    Customer · 360 px                Kitchen · 1,024 px
    Shop name       Call / EN        Kitchen   Counter   Tables   Manage
    Shop message                     Waiting 3   Preparing 2   Ready 1
    My tickets when available        [No • Time • Table] [No • Time • Table]
    Search the menu                  Quantity and item   Quantity and item
    All   Coffee   Tea   Snacks      Instructions        Instructions
    [Image] Name and detail  +       [Prepare] Options   [Call] Options
            Price
    View cart 2         ฿120         Owner
                                     Received   Unpaid   Costs
                                     Shifts / Menu & stock / Settings / Reports

- Use warm off-white surfaces, sand borders, dark text, pine green for primary actions, amber for review and red for warnings. Bundle Noto Sans Thai, label every state and aim for touch targets of at least 44 px.
- Offer sweetness, ice, size and toppings while adding an item. Keep drinks separate in the cart. Remember customer and table, clear notes after a successful order and allow review before confirmation.
- Let shops hide the table field, leave it optional by default or require it for dine-in. Takeaway always skips it. Validate a QR selection against the current policy.
- Keep kitchen progress independent of money received. Staff check cash or the shop’s QR payment before recording it. Confirm cancellations and restrict cost details to authorized staff.
- Preserve existing tickets and the v3 menu on an owner-approved upgrade. Keep service and payment requests when the kitchen tab closes. Replaying the same operation must not deduct stock twice.

<a id="gallery"></a>

## ภาพประกอบ / Illustrated walkthrough

ภาพมาจาก HostNow 0.12.0 และ Smart Cafe 4.0.0 ใช้ชื่อปุ่มภาษาไทยตามหน้าร้าน ต้นฉบับ (ในเครื่อง `../audit/2026-12-16-0.12.0/guide.html`) · ผลทวนรุ่น 0.13.0 (ในเครื่อง `../audit/2026-12-17-0.13.0/README.md`)

These screens were captured with HostNow 0.12.0 and Smart Cafe 4.0.0. Staff labels are in Thai. 0.13.0 retest (local `../audit/2026-12-17-0.13.0/README.en.md`).

| ภาพ / Screen | งาน | What to check |
|---|---|---|
| 01 · โหมดโต๊ะ / Table mode | เลือกซ่อน ตามต้องการ หรือบังคับ | Choose hidden, optional or required for dine-in. |
| 02 · ตั้งค่าร้าน / Settings | บันทึกและเปิดซ้ำเพื่อตรวจค่า | Save and reopen the setting. |
| 03 · โต๊ะ / Tables | ตรวจชื่อโต๊ะและลิงก์ปัจจุบัน | Check table names and current join link. |
| 04 · เมนู / Menu | ตรวจราคาและสต็อก | Check prices and inventory. |
| 05 · ตัวเลือก / Options | เลือกรายละเอียดแต่ละแก้ว | Customize one drink at a time. |
| 06 · ตะกร้า / Cart | ตรวจโต๊ะและยอดก่อนสั่ง | Review table and total before ordering. |
| 07 · บัตรคิว / Ticket | ดูเลขคิวและสถานะ | Find the queue number and current state. |
| 08 · ครัว / Kitchen | ตรวจรายการก่อนส่งมอบ | Check items before handover. |
| 09 · รายงาน / Reports | ตรวจยอดที่ยืนยันรับเงินจริง | Reconcile confirmed receipts. |
