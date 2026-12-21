# ภาพเปิดแอป / Launch screen assets

[Flutter รุ่นทดลอง / Experimental Flutter client](../../../../README.md)

## ภาษาไทย

โฟลเดอร์นี้เก็บภาพเปิดหน้าจอ iOS ของโปรเจกต์ Flutter รุ่นทดลอง บิลด์ HostNow 0.13.0 ยังไม่มีตัวโฮสต์ iOS

เปลี่ยนภาพ `LaunchImage.png`, `LaunchImage@2x.png` และ `LaunchImage@3x.png` โดยให้ชื่อและขนาดสเกลตรงกับ [Contents.json](Contents.json) หรือเปิด Xcode จากโฟลเดอร์ `flutter_app` บน macOS ด้วยคำสั่งด้านล่าง เลือก `Runner/Assets.xcassets → LaunchImage` แล้วใส่ภาพลงในช่อง 1x, 2x และ 3x

## English

This folder holds iOS launch images for the experimental Flutter client. HostNow 0.13.0 has no iOS hosting build.

Replace `LaunchImage.png`, `LaunchImage@2x.png` and `LaunchImage@3x.png` using the filenames and scales in [Contents.json](Contents.json). Alternatively, run the following command from `flutter_app` on macOS. In Xcode select `Runner/Assets.xcassets → LaunchImage` and drop the images into the 1x, 2x and 3x slots.

```sh
open ios/Runner.xcworkspace
```
