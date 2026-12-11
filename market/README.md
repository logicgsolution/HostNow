# HostNow SubApp Market (Community Catalog)

Share your free HostNow SubApps with everyone around the world — zero server cost, 100% open-source!

แชร์ SubApp ฟรีของคุณให้ผู้ใช้ HostNow ทุกคนดาวน์โหลดได้ทันทีจากปุ่ม **Market** ในแอป

---

## How to Submit a Free SubApp / วิธีส่ง SubApp เข้า Market ฟรี

1. **Build & test your SubApp** (`.zip` or `.hnapp`) locally in HostNow (use **SubApp Guide** inside the dashboard for `manifest.json` templates).
2. **Host your `.zip` on GitHub Releases** (free on any public GitHub repository) and copy the direct `https://` download URL.
3. **Compute its SHA-256 checksum:**
   ```powershell
   (Get-FileHash .\my-subapp.zip -Algorithm SHA256).Hash.ToLowerInvariant()
   ```
4. **Choose how to submit / เลือกช่องทางส่งได้ 2 แบบ:**
   - **Easy Form (No Git required / ไม่ต้องเป็น Git):** Fill out the [**Submit SubApp Issue Form**](https://github.com/logicgsolution/HostNow/issues/new?template=submit-subapp.yml) directly on GitHub.
   - **Developer PR (Pull Request):** Add your JSON entry to [`market/catalog.json`](catalog.json) and open a Pull Request (GitHub Actions automatically validates `SHA-256` and runs HostNow Safe Import!).
5. Once reviewed and merged by the maintainer (**Logic G solution**), your SubApp will appear automatically inside HostNow's **Market** for all users!

---

## Security Policy / มาตรฐานความปลอดภัย
- Every download URL **must use `https://`**.
- Every package **must include an exact `sha256` hash** — HostNow verifies the SHA-256 checksum before staging.
- Every Market install still goes through HostNow's **6-Step Safe Import Pipeline** and **Permission Consent Sheet** (showing storage scopes, WebSocket rules, and every file in `public/`).
