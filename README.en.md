<p align="center"><img src="core/internal/adminui/ui/logo.svg" width="80" height="80" alt="HostNow"></p>

# HostNow 0.22.0

<a id="english"></a>
<a id="ภาษาไทย"></a>

[ไทย](README.md) · **English** · [User guide](SUBAPPS.en.md) · [Windows quick start](WINDOWS-QUICK-START.txt) · [Android](SUBAPPS.en.md#android) · [Test results](docs/verification.md)

Run a shop, check people into an event or host a classroom game from a computer or Android phone. Install several Mini Apps and host **one at a time per data directory**. Guests scan a QR code and use their browser.

**New in 0.22.0 Pilot** · [Inspect apps, back up before updates and revert versions](SUBAPPS.en.md#protection). Recover guest connections and keep hosting with the Android screen off. [Release signing](docs/signing.md)

Open **App guide** for the package layout and a reusable prompt for your preferred AI. [English](docs/mini-app/HostNow-Prompt-EN.md) · [ไทย](docs/mini-app/HostNow-Prompt-TH.md) · [Get the sample survey](docs/mini-app/my-event-survey.hnapp). Moon Village 1.2 saves decks in one click.

[Moon Village](SUBAPPS.en.md#moon-village) lets 4–24 players draw from up to 48 cards. Each player sees only their own card, even after the game.

[Survey Studio](SUBAPPS.en.md#survey-studio) lets you create surveys, share a QR code and review responses on the host. Existing libraries can add it via **My apps → Included apps**. Checks (local `audit/2026-12-18-survey-studio/README.md`)

[Live Room 3.1](SUBAPPS.en.md#live-room) keeps chat and cumulative scores across restarts. Members can read older messages. The host can clear chat, end the room or delete scores separately. Checks (local `audit/2026-12-18-live-history/README.md`)

> **Earlier 0.13.0 pilot · 17 December 2026** The Windows 24-hour test failed in `state` after about 46 minutes. The cause is unknown. A one-core Android emulator completed nine cycles. The two-core emulator exited before the final stop could be confirmed. Physical phones and a live public tunnel were outside this round. Evidence and limits (local `audit/2026-12-17-0.13.0/README.en.md`)

<a id="start"></a>

[ไทย](README.md#start)

## Host your first session

1. Open the Windows EXE or the Android app and select Thai or English. New installations include Smart Cafe, Live Room, Survey Studio and Moon Village. Find missing starters in **My apps → Included apps**.
2. Select **Smart Cafe** in **Quick launch**. Choose **This device only**, confirm, then **Start hosting → Open as Guest**. Browse the menu. Submitting an order saves a real record.
3. Stop hosting before switching apps or connection modes. Choose **Same Wi-Fi**, start again and scan from another device. The network must allow devices to reach each other. LAN uses HTTP, so use a trusted network.
4. For remote guests select **Internet** and confirm the public link each time. Desktop needs `cloudflared` on PATH. The APK bundles it. Keep dashboard and admin URLs private. Share only the latest guest QR or join link.
5. Keep the host running. Enable auto backup for each app, verify a copy and save a password-protected `.hnbak` on another device before deleting or moving data. [Backup and recovery](SUBAPPS.en.md#backup)

<a id="guides"></a>

[ไทย](README.md#guides)

## Find a guide

| Task | Guide |
|---|---|
| Prepare a session | [Shortcuts](SUBAPPS.en.md#quick) · [Branding](SUBAPPS.en.md#brand) · [Device health](SUBAPPS.en.md#health) |
| Run a café | [Smart Cafe 4](SUBAPPS.en.md#smart-cafe-4) · [Tables](SUBAPPS.en.md#tables) · [Payments and shifts](SUBAPPS.en.md#sales) |
| Build a form, game or classroom app | [App guide](SUBAPPS.en.md#builder) · [Code example](SUBAPPS.en.md#developer) |
| Share or move an app | [Choose .hnapp or .hnbak](SUBAPPS.en.md#transfer) |
| Troubleshoot | [Diagnostics](SUBAPPS.en.md#health) · [Resume](SUBAPPS.en.md#resume) · [Network changes](SUBAPPS.en.md#network) |
| Develop and test | [Specification](SPEC.en.md) · [Data flows](DFD.md) · [Design](design/README.md) · [ผลตรวจรุ่นปัจจุบัน / Current checks](docs/verification.md) |

<a id="builds"></a>

[ไทย](README.md#builds)

## Choose a build

Local release builds go to `dist/0.22.0/`. Compare each file against the generated `SHA256SUMS.txt`. Open `.hnapp` packages inside HostNow.

| Platform | File and test scope |
|---|---|
| Windows x64 | `hostnow-0.22.0-windows-amd64.exe` has no publisher signature. Tested on Windows with Chrome. |
| Android 8.0+ | `hostnow-0.22.0-android.apk` for arm64-v8a and x86_64. Same Pilot key, versionCode 26. [Test scope](docs/verification.md). |
| macOS / Linux | `darwin-arm64`, `darwin-amd64` and `linux-amd64`. Build and checksum checks only. Run `./filename ui --port 0` and use the private URL printed in the terminal. |
| Smart Cafe | `smart-cafe-4.0.0.hnapp` requires HostNow 0.12.0 or newer. [Upgrade an existing shop](SUBAPPS.en.md#upgrade). |
| Moon Village | `moon-village-1.2.0.hnapp` requires HostNow 0.19.0 or newer. [Play a round](SUBAPPS.en.md#moon-village). |
| Survey Studio | `survey-studio-1.0.0.hnapp` requires HostNow 0.17.0 or newer. [Create a survey](SUBAPPS.en.md#survey-studio). |
| Live Room | `live-room-3.1.0.hnapp` requires HostNow 0.16.0 or newer. [Host a game](SUBAPPS.en.md#live-room). |

<a id="build-from-source--คอมไพล์จากซอร์สโค้ด"></a>

<a id="build"></a>

[ไทย](README.md#build)

## Build from source

Use PowerShell at the repository root. The [Go module](core/go.mod) specifies Go 1.25.0 and toolchain go1.27.5. After editing [examples](examples/), run `.\scripts\package-examples.ps1` before testing to refresh embedded starters.

```powershell
go -C core vet ./...
go -C core test -count=1 ./...
go -C core build -o ..\bin\hostnow.exe ./cmd/hostnow
.\bin\hostnow.exe ui --port 0 --open
```

[Android](android/build.ps1) uses SDK Platform 35, Build Tools 35.0.0, NDK 28.2.13676358 and a JDK. Adjust the paths. The first command builds an APK only. The second builds a full release including Android using the [version file](scripts/version.json).

```powershell
.\android\build.ps1 -SdkRoot D:\Android\Sdk -JdkRoot D:\Android\Studio\jbr
.\scripts\release.ps1 -BuildAndroid
```

Without `-BuildAndroid` the [release script](scripts/release.ps1) excludes APKs from that run’s checksums. Use a separate `-OutDir` per build. To use a dedicated Android key, configure `HOSTNOW_KEYSTORE`, `HOSTNOW_KEY_ALIAS`, `HOSTNOW_STORE_PASSWORD` and `HOSTNOW_KEY_PASSWORD` in the build environment. Keep secrets out of Git. Changing keys can prevent in-place upgrades.

[Core and dashboard](core/) · [Android](android/) · [Experimental Flutter shell](flutter_app/README.md) · [Third-party notices](THIRD_PARTY_NOTICES.md)

© 2026 logicgsolution · [Logic G solution](https://www.youtube.com/@LogicGsolution) · [GitHub](https://github.com/logicgsolution/HostNow) · [Apache-2.0](LICENSE) · [NOTICE](NOTICE)
