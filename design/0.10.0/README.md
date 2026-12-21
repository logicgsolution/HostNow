# แบบหน้าจอ HostNow 0.10.0

[English](#en) · [งานออกแบบรุ่นปัจจุบัน](../README.md) · คอมพิวเตอร์ (ในเครื่อง `desktop.png`) · มือถือ (ในเครื่อง `mobile.png`) · [ต้นแบบสำหรับตรวจระยะ](index.html) · ภาพจากโปรแกรมจริง (ในเครื่อง `../../audit/2026-12-16-0.10.0/README.md`)

ภาพต้นแบบใช้ชื่อและค่าตัวอย่างเพื่อดูการจัดวางก่อนพัฒนา ปุ่มในต้นแบบใช้แสดงตำแหน่งเท่านั้น โปรแกรมจริงอ่านสถานะจากเครื่อง

## คนเปิดร้านตอนเช้า

เจ้าของร้านมักต้องเปิดแอปเดิม เช็กสัญญาณ แล้วหันหน้าจอให้ลูกค้าสแกน จึงวางชื่อแอปและช่องทางไว้ด้วยกันในพื้นที่แรกที่เห็น มีปุ่มเปิดโฮสต์ขนาดใหญ่เพียงจุดเดียวในแผงนั้น รายการด้านล่างให้กดเล่นได้โดยตรง และแยกคำสั่งที่กระทบข้อมูล เช่น การลบ ไปอยู่ในเมนูท้ายแถวพร้อมขั้นยืนยัน

เมื่อเริ่มงาน เปลี่ยนไปใช้พื้นเข้มเพื่อให้รหัสสีขาวดำเด่นชัด วางยอดผู้เข้าร่วมใกล้ชื่อแอป แยกหยุดโฮสต์ออกจากพักรับข้อมูล การเปิดโฮสต์ผ่านอินเทอร์เน็ตและการกู้รอบเดิมต้องได้อ่านรายละเอียดก่อนยืนยัน

## ใช้มือเดียวในงานอีเวนต์

แถบด้านล่างมีภาพรวม แอปของฉัน ตลาดแอป และเพิ่มเติม ปุ่มที่ต้องใช้กับแอปเฉพาะอยู่ในเมนู ⋯ ของแถวนั้นด้วย เมื่อจอแคบ ข้อมูลประเภทและความจุย้ายไปใต้ชื่อ เหลือพื้นที่ให้ชื่อภาษาไทย ข้อมูลเครื่องยังอยู่ใกล้ปุ่มเปิดงานและกดดูรายละเอียดได้

บนคอมพิวเตอร์ย้ายการนำทางไปด้านซ้าย แสดงแผงสถานะข้างแผงเปิดด่วน และให้เห็นดาวกับความจุแต่ละแอปพร้อมกัน เมื่อตั้งแบรนด์ใช้แบบฟอร์มด้านซ้ายกับตัวอย่างด้านขวา บนมือถือใช้ปุ่มดูตัวอย่างที่หัวหน้าและปุ่มบันทึกที่เอื้อมถึงด้านล่าง

## ภาพ สี และตัวอักษร

- ใช้พื้นขาวอมเทา #F7F8F5 แถบนำทางเขียวเข้ม #123332 และปุ่มหลัก #0D5448 พื้นผิวหลักสงบพอให้มองเห็นปุ่มกับภาพแอปได้โดยไม่ต้องอ่านข้อความทั้งหมด
- ภาพร้านกาแฟ แบบฟอร์ม เกม และห้องกิจกรรมวาดเป็น SVG ในโปรเจกต์เพื่อแยกงานที่กำลังจะเปิด ใช้สีส้มกับดาวและคำเตือน สีแดงกับคำสั่งที่กระทบข้อมูล พร้อมคำอธิบายกำกับ
- ใช้ Noto Sans Thai ในเครื่อง ระยะบรรทัดรองรับสระและวรรณยุกต์ ขนาดคอนโทรลและการตัดคำตรวจทั้งภาษาไทยและอังกฤษ
- ป้าย QR แสดงตราและชื่อด้านนอก เว้นพื้นที่ขาวรอบรหัสเสมอ หน้าต้อนรับแยกจากหน้าภายในแอปเพื่อให้ใช้แบรนด์เดียวกันได้กับหลายประเภทงาน

## สิ่งที่แก้หลังลองหน้าจอจริง

เพิ่มเส้นรอบไอคอนของแอปที่เลือก ให้ดาวหมายถึงการปักหมุดเพียงอย่างเดียว ปรับสีเมนูปัจจุบันบนมือถือให้ชัดบนพื้นขาว และแสดงสายฟ้าข้างเปอร์เซ็นต์เมื่อเสียบชาร์จ หากไม่มีข้อมูลจะไม่ใส่ตัวเลขสมมติ

<a id="en"></a>

## HostNow 0.10.0 · Design record

Desktop (local `desktop.png`) · Mobile (local `mobile.png`) · [Static prototype](index.html) · Original test captures (local `../../audit/2026-12-16-0.10.0/README.md`) · [Current design guide](../README.md)

The prototype uses sample names and values to check layout before implementation. Buttons show placement. The live app reads state from the device.

### Opening a shop

The owner typically reopens the same app, checks the connection and turns the screen toward customers. Show the app name and connection together with a single prominent start button. Rows below support direct launch. Keep consequential actions such as deletion in the row menu with confirmation.

Use a dark live screen to make the black-and-white QR stand out. Put the guest count beside the app name. Separate Stop from Freeze. Present details for review before public hosting or recovery.

### One-handed use at an event

The bottom bar has Overview, My apps, Market and More. App-specific actions also live under ⋯. On small screens move type and size below the name to leave space for Thai text. Keep device status near the launch button and allow opening details.

On desktop move navigation to the left. Place status beside Quick launch. Show the star and size together. Branding pairs a form on the left with a preview on the right. On a phone put Preview at the top and Save within reach at the bottom.

### Visual system

- Use off-white #F7F8F5, dark green navigation #123332 and primary action #0D5448. Keep the main surface quiet so controls and app art are easy to identify.
- Use project SVGs for café, form, game and event apps. Pair amber stars and alerts, and red data actions, with text.
- Use locally bundled Noto Sans Thai. Allow enough line height for vowel and tone marks. Check control sizes and wrapping in Thai and English.
- Place the name and logo outside the QR with clear white space around it. A separate welcome page carries branding across app types.

### Changes after trying the screens

Outline the selected icon and reserve the star for pinning. Improve the selected mobile menu’s contrast on white. Add a lightning symbol beside battery percentage when charging. Leave missing readings unavailable.
