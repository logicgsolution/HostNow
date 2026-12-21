# HostNow · การลงนามไฟล์เผยแพร่ / Release signing

## ภาษาไทย

ไฟล์ใน `dist/0.23.3` เป็นรุ่นทดสอบ ตรวจชื่อผู้ลงนามก่อนแจกทุกครั้ง กุญแจของ HostNow ใช้กับตัวโปรแกรม ผู้สร้าง Mini App แชร์ไฟล์ .hnapp ได้เอง

1. บนเครื่องบิลด์ Windows ที่ไว้ใจได้ ติดตั้งใบรับรอง Code Signing พร้อมสิทธิ์ใช้กุญแจใน CurrentUser หรือ LocalMachine ส่วน My ติดตั้ง Windows SDK และกำหนด `HOSTNOW_WINDOWS_THUMBPRINT` ให้ตรงกับใบรับรอง หากใช้บริการประทับเวลา RFC 3161 อื่น ให้ตั้ง `HOSTNOW_TIMESTAMP_URL` ตามผู้ให้บริการ
2. จัดเก็บ keystore เผยแพร่ Android นอกโครงการ ใส่ค่าตามตารางด้านล่างผ่านระบบจัดการความลับของเครื่องบิลด์ เก็บสำเนากุญแจแยกต่างหาก ห้ามส่งรหัสผ่านหรือกุญแจในแชตหรือ Git
3. ใช้คำสั่งด้านล่าง สคริปต์ตรวจลายเซ็น EXE ตราประทับเวลา และลายนิ้วมือของใบรับรอง APK ก่อนสร้างรายการ SHA-256 เมื่อสำเร็จให้ตรวจไฟล์ใน `dist/0.23.3-public` กระบวนการนี้ไม่อัปโหลดไฟล์
4. หากเปลี่ยนจากกุญแจ Pilot เป็นกุญแจใหม่ อย่าถอนการติดตั้งก่อนสำรองและตรวจไฟล์ .hnbak ของทุกแอปในอีกเครื่อง การเปลี่ยนผู้ลงนามอาจติดตั้งทับไม่ได้ การเซ็น macOS และการเผยแพร่ผ่านสโตร์เป็นงานแยก

## English

Use a trusted Windows build machine with the Windows SDK and a trusted code signing certificate with private key access in CurrentUser/My or LocalMachine/My. Provide these variables through the build environment. Keep production keys and passwords outside the repository and chat.

| Variable | Purpose |
|---|---|
| HOSTNOW_WINDOWS_THUMBPRINT | 40 hexadecimal digits identifying the Windows certificate |
| HOSTNOW_TIMESTAMP_URL | Optional RFC 3161 service URL, defaults to DigiCert |
| HOSTNOW_KEYSTORE | Absolute path to the dedicated Android production keystore |
| HOSTNOW_KEY_ALIAS | Release key alias |
| HOSTNOW_STORE_PASSWORD | Keystore password supplied as an environment secret |
| HOSTNOW_KEY_PASSWORD | Key password supplied as an environment secret |
| HOSTNOW_ANDROID_CERT_SHA256 | Independently verified release certificate SHA-256 fingerprint, 64 hex digits with optional colons |

```powershell
./scripts/release.ps1 -PublicRelease
```

Production mode requires a new output directory. It verifies Authenticode, the timestamp and the APK signer before generating SHA256SUMS.txt. A failed build may leave incomplete files. Keep them private. For another build set `-OutDir` to a fresh directory. Nothing is uploaded. The script covers Windows and Android signing only. Pilot APK users should export and verify encrypted backups before switching to another signer. Keep release credentials backed up separately.

[Android app signing](https://developer.android.com/studio/publish/app-signing) · [Microsoft SignTool](https://learn.microsoft.com/en-us/windows/win32/seccrypto/signtool)
