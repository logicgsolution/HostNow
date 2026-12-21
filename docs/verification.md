# HostNow 0.22.0 · ผลทดสอบ / Verification

[ไทย](../README.md) · [English](../README.en.md) · [การลงนาม / Signing](signing.md)

## ผลทดสอบ

- ชุดทดสอบ Go และ go vet ผ่าน ตรวจ Mini App ที่ติดเครื่องทั้ง 4 ตัวและแบบสอบถามตัวอย่างแล้ว
- บน Windows และ Chrome ตัดการเชื่อมต่อระหว่างใช้งานแบบสอบถาม ต่อใหม่ และย้อนรุ่นแอป พบคำตอบใน CSV เพียงหนึ่งแถว ทดสอบเกมหมาป่าที่ที่อยู่เดิมแล้วเชื่อมต่อเซสชันเดิมได้
- Android จำลอง API 35 ตอบคำขอได้ระหว่างสลับแอป เปิดโหมดประหยัดแบตเตอรี่ และดับจอระยะสั้น เมื่อระบบอัปเดต WebView จนแอปปิด ผู้ใช้กู้รอบเดิมจากแดชบอร์ดได้
- รอบนี้ยังไม่ครอบคลุมโทรศัพท์จริง เครือข่ายมือถือจริง Tunnel สาธารณะ การทดสอบระยะยาว หรือลายเซ็นเผยแพร่จริง

## Test coverage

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

การทดสอบต่อเนื่องของรุ่น 0.13.0 บน Windows หยุดที่ขั้น `state` หลังประมาณ 46 นาที ยังระบุสาเหตุไม่ได้ รุ่น 0.22.0 ยังไม่ได้ทดสอบครบ 24 ชั่วโมง ดู[ประวัติผลทดสอบ](../SPEC.md#validation)

The 0.13.0 Windows endurance test stopped at `state` after about 46 minutes. The cause remains unknown. A full 24-hour run remains unverified on 0.22.0. See [earlier results](../SPEC.en.md#validation).
