<p align="center"><img src="core/internal/adminui/ui/logo.svg" width="80" height="80" alt="HostNow"></p>

# HostNow 0.23.3

<a id="english"></a>
<a id="ภาษาไทย"></a>

[ไทย](README.md) · **English** · [User guide](SUBAPPS.en.md) · [Windows quick start](WINDOWS-QUICK-START.txt) · [Android](SUBAPPS.en.md#android) · [Test results](docs/verification.md)

HostNow turns a computer or Android phone into a host. Keep several Mini Apps on one device and run **one at a time**. Guests scan a QR code and join in their browser.

**0.23.3 Pilot** · This branch contains source code and examples. Build the [desktop app or Android APK](#build) locally. The test EXE is unsigned and the APK uses the Pilot key. See [test coverage](docs/verification.md) and [release signing](docs/signing.md).

## Choose a Mini App

| Included app | What you can do |
|---|---|
| [Smart Cafe 4.0](SUBAPPS.en.md#smart-cafe-4) | Take orders, make table numbers optional or required, run the kitchen queue and close a shift. |
| [Live Room 3.1](SUBAPPS.en.md#live-room) | Chat, run polls and timed quizzes, and keep scores across games. |
| [Survey Studio 1.0](SUBAPPS.en.md#survey-studio) | Publish a questionnaire, collect responses and export a CSV. |
| [Moon Village 1.2](SUBAPPS.en.md#moon-village) | Save decks in one tap and deal private roles to 4–24 players from up to 48 cards. |

**Bring your own app** · Open [App guide](SUBAPPS.en.md#builder) for the file layout, [English prompt](docs/mini-app/HostNow-Prompt-EN.md), [Thai prompt](docs/mini-app/HostNow-Prompt-TH.md) and [sample survey](docs/mini-app/my-event-survey.hnapp). Download the raw package and choose **Import** in HostNow.

**New in 0.23.3** · Switch between English and Thai without losing your place in the [picture guide](SUBAPPS.en.md#import-demo). Review [seven checks](SUBAPPS.en.md#inspector) before installing a package.

<a id="start"></a>

[ไทย](README.md#start)

## Host your first session

1. Open HostNow on Windows or Android. English is the default. Select **ไทย** to switch. The dashboard remembers your choice. [See the first screen](docs/import-example/english.png).
2. Choose **Try an app → Smart Cafe → This device only → Start hosting → Open as Guest**. If you skipped the guide, open **Getting started** from the sidebar or **More** on mobile. Submitting an order saves a real record.
3. Stop hosting before switching apps or connection modes. Choose **Same Wi-Fi**, start again and scan from another device. The network must allow devices to reach each other. LAN uses HTTP, so use a trusted network.
4. For remote guests select **Internet** and confirm the public link each time. Desktop needs `cloudflared` on PATH. The APK bundles it. Keep dashboard and admin URLs private. Share only the latest guest QR or join link.
5. Keep the host running. Enable auto backup for each app, verify a copy and save a password-protected `.hnbak` on another device before deleting or moving data. [Backup and recovery](SUBAPPS.en.md#backup)

<a id="guides"></a>

[ไทย](README.md#guides)

## Find a guide

| Task | Guide |
|---|---|
| Learn the dashboard | [First launch](SUBAPPS.en.md#first-host) · [Import in pictures](SUBAPPS.en.md#import-demo) · [Host Monitor](SUBAPPS.en.md#monitor) |
| Prepare a session | [Shortcuts](SUBAPPS.en.md#quick) · [Branding](SUBAPPS.en.md#brand) · [Device health](SUBAPPS.en.md#health) |
| Run a café | [Smart Cafe 4](SUBAPPS.en.md#smart-cafe-4) · [Tables](SUBAPPS.en.md#tables) · [Payments and shifts](SUBAPPS.en.md#sales) |
| Build a form, game or classroom app | [App guide](SUBAPPS.en.md#builder) · [Code example](SUBAPPS.en.md#developer) |
| Share or move an app | [Choose .hnapp or .hnbak](SUBAPPS.en.md#transfer) |
| Troubleshoot | [Diagnostics](SUBAPPS.en.md#health) · [Resume](SUBAPPS.en.md#resume) · [Network changes](SUBAPPS.en.md#network) |
| Develop and test | [Specification](SPEC.en.md) · [Data flows](DFD.md) · [Design](design/README.md) · [Current checks](docs/verification.md) |

<a id="builds"></a>

[ไทย](README.md#builds)

## Choose a build

Local release builds go to `dist/0.23.3/`. Compare each file against the generated `SHA256SUMS.txt`. Open `.hnapp` packages inside HostNow.

| Platform | File and test scope |
|---|---|
| Windows x64 | `hostnow-0.23.3-windows-amd64.exe` has no publisher signature. Tested on Windows with Chrome. |
| Android 8.0+ | `hostnow-0.23.3-android.apk` for arm64-v8a and x86_64. Same Pilot key, versionCode 30. [Test scope](docs/verification.md). |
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

To start the dashboard directly from a checkout, run `go -C core run ./cmd/hostnow ui --port 0 --open`. To test and build a Windows executable, use the following commands.

```powershell
go -C core vet ./...
go -C core test -count=1 ./...
New-Item -ItemType Directory -Force -Path .\bin | Out-Null
go -C core build -o ..\bin\hostnow.exe ./cmd/hostnow
.\bin\hostnow.exe ui --port 0 --open
```

[Android](android/build.ps1) uses SDK Platform 35, Build Tools 35.0.0, NDK 28.2.13676358 and a JDK. Adjust the paths. The first command builds an APK only. The second builds test artifacts for desktop and Android using the [version file](scripts/version.json).

```powershell
.\android\build.ps1 -SdkRoot D:\Android\Sdk -JdkRoot D:\Android\Studio\jbr
.\scripts\release.ps1 -BuildAndroid
```

The [build script](scripts/release.ps1) uses the SDK and JDK defaults in `android/build.ps1` when invoked with `-BuildAndroid`. Without that flag the default build covers desktop targets only. For signed Windows and Android artifacts use `-PublicRelease` with the [required signing settings](docs/signing.md). Use a new output directory for each public build.

[Core and dashboard](core/) · [Android](android/) · [Experimental Flutter shell](flutter_app/README.md) · [Third-party notices](THIRD_PARTY_NOTICES.md)

© 2026 logicgsolution · [Logic G solution](https://www.youtube.com/@LogicGsolution) · [GitHub](https://github.com/logicgsolution/HostNow) · [Apache-2.0](LICENSE) · [NOTICE](NOTICE)
