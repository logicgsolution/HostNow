# HostNow · Flutter

[ภาษาไทย](#th) · [English](#en) · [HostNow 0.13.0](../README.md)

<a id="th"></a>

## ขอบเขตของหน้าจอทดลอง

โปรเจกต์ Flutter ใช้ [HostNowClient](lib/services/hostnow_api.dart) คุยกับเซิร์ฟเวอร์ควบคุมในเครื่องที่เปิดอยู่ มีหน้าจอ ไคลเอนต์ HTTP และชุดทดสอบวิดเจ็ตของตัวเอง APK รุ่น 0.13.0 บิวด์จาก [Android](../android/) ซึ่งใช้ WebView, foreground service และ Go Core [วิธีบิวด์](../README.md#build) · [คู่มือใช้งาน](../SUBAPPS.md)

**ข้อจำกัดของรุ่นนี้** ฟังก์ชัน `stopSite()` ยังส่ง `{}` ไปที่ `/api/admin/stop` ส่วน Core 0.13.0 ต้องการ `run_id` ปัจจุบัน หากขาดค่านี้จะได้ HTTP 400 ให้ใช้แดชบอร์ดที่มากับ Core เพื่อหยุดงาน [สัญญา API](../SPEC.md#control)

ติดตั้ง Flutter SDK ที่รองรับ Dart ตาม [pubspec.yaml](pubspec.yaml) แล้วใช้คำสั่งด้านล่างในโฟลเดอร์ `flutter_app` ระหว่างพัฒนาหน้าจอให้ใช้ไคลเอนต์จำลองเหมือนใน [ชุดทดสอบ](test/) ไคลเอนต์ HTTP อ่าน `HOSTNOW_ADMIN_URL` และ `HOSTNOW_ADMIN_TOKEN` จาก [main.dart](lib/main.dart) ตอนบิวด์ ห้ามเก็บโทเคนจริงใน Git หรือแจกบิลด์ที่ฝังโทเคน

<a id="en"></a>

## Experimental UI scope

Flutter connects to an existing local control server through [HostNowClient](lib/services/hostnow_api.dart). It has separate screens, an HTTP client and widget tests. The 0.13.0 APK comes from the [Android project](../android/) using a WebView, foreground service and Go Core. [Build instructions](../README.en.md#build) · [Hosting guide](../SUBAPPS.en.md)

**Compatibility limit**. `stopSite()` still posts `{}` to `/api/admin/stop`. Core 0.13.0 requires the current `run_id` and returns HTTP 400 when it is missing. Use the bundled dashboard to stop a live host. [API contract](../SPEC.en.md#control)

Install a Flutter SDK that supports the Dart constraint in [pubspec.yaml](pubspec.yaml). Run the commands below from `flutter_app`. For UI work, inject a test client as in the [widget tests](test/). The default HTTP client gets `HOSTNOW_ADMIN_URL` and `HOSTNOW_ADMIN_TOKEN` at build time through [main.dart](lib/main.dart). Keep live tokens out of Git and distributed builds.

### ทดสอบหน้าจอ / Run widget tests

```sh
flutter pub get
flutter test
```
